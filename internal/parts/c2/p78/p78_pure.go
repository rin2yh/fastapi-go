//go:build !arm64 && !amd64

package p78

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p77"
	"unsafe"
)

func Fn1756(m *base.Module, l0 int32) int32 {
	a := m.M
	var dG, c, dH, a2, dI, dJ, dK, a3, a4, ak, ax, a5, a6, a7, a8, a9 int32
	var ba, ay, dL, dM, dN, dO, az, bb, aA, bc, dP, bd, aB, dQ, be, dR int32
	var bf, bg, bh, bi, bj, bk, bl, aC, k, O, bm, bn, aD, dS, dT, I int32
	var al, w, dU, dV, bo, bp, dW, bq, br, aE, P, dX, dY, aF, am, aG int32
	var aH, an, ao, aI, ap, aJ, aK, dZ, d0, bs, bt, aq, d1, ar, bu, bv int32
	var d2, bw, bx, d3, J, by, d4, bz, bA, d5, bB, d6, bC, d7, bD, d8 int32
	var bE, bF, bG, aL, d9, ea, eb, bH, ec, bI, Q, bJ, bK, bL, bM, ed int32
	var ee, bN, ef, eg, eh, ei, aM, ej, ek, el, em, aN, en, eo, bO, ep int32
	var eq, er, bP, bQ, es, et, bR, eu, x, ev, y, bS, ew, bT, K, bU int32
	var ex, ey, ez, bV, bW, bX, bY, bZ, eA, eB, z, b0, eC, b1, L, b2 int32
	var eD, eE, eF, b3, b4, b5, b6, aO, eG, eH, eI, b, A, j, b7, b8 int32
	var eJ, eK, eL, b9, ca, eM, eN, eO, cb, cc, eP, eQ, eR, aP, cd, eS int32
	var eT, eU, R, eV, eW, eX, eY, n, eZ, e0, aQ, ce, S, e1, e2, e3 int32
	var cf, e4, e5, cg, ch, ci, cj, as, u, ck, cl, e6, e7, e8, T, e9 int32
	var fa, fb, fc, B, fd, U, cm, fe, ff, C, cn, co, fg, fh, fi, cp int32
	var fj, fk, cq, cr, cs, ct, V, o, aR, cu, fl, fm, fn, W, fo, fp int32
	var fq, fr, D, fs, X, cv, ft, fu, E, cw, cx, fv, fw, fx, cy, fy int32
	var fz, cz, cA, cB, cC, at, v, cD, cE, fA, fB, fC, Y, fD, fE, fF int32
	var fG, F, fH, Z, cF, fI, fJ, G, cG, cH, fK, fL, fM, cI, fN, fO int32
	var cJ, cK, cL, cM, aa, l, cN, cO, fP, fQ, fR, aS, cP, fS, fT, fU int32
	var ab, fV, fW, fX, fY, p, fZ, ac, f0, f1, f2, cQ, f3, f4, cR, cS int32
	var cT, cU, au, q, aT, cV, f5, f6, f7, ad, f8, f9, ga, gb, r, gc int32
	var ae, gd, ge, gf, cW, gg, gh, cX, cY, cZ, c0, c1, c2, gi, gj, H int32
	var gk, c3, c4, gl, gm, gn, c5, c6, c7, c8, N, c9, da, gp, gq, gr int32
	var db, dc, dd, aU, aV, s, t, de, d, e, f, g, df, dg, dh, di int32
	var dj, af, ag, ah, av, ai, aj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, aW, aX, dv, dw, gs, gt, gu, aY, aZ, dx, dy, dz, dA, h int32
	var i, gv, dB, gw, gx, a0, dC, aw, gy, dD, dE, gz, gA, gB, gC, gD int32
	var gE, dF, a1 int32
	var gF int64
	_, _, _, _, _, _, _, _ = dP, eZ, fd, fs, fH, fZ, gc, gk
	dG = m.G0
	c = dG - 256
	m.G0 = c
	dH = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[0])))
	if a2 == 0 {
		goto R
	}
	if a2 != l0 {
		goto S
	}
	a1 = 0
r:
	m.G0 = c + 256
	return a1
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
T:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0]))) = l0
	ak = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1]))) = ak
	ax = 0
	if ak != 0 {
		goto U
	}
	h = ax
	i = 1
b:
	gv = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[0])))
	if dB == 0 {
		goto V
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[1])))
	if h^1|base.B2i32(gx == 0) != 0 {
		aw = dB
		goto W
	}
	a0 = m.G1
	Fn1767(m, a0+48336, i, a0+3080)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	if dC == 0 {
		goto e
	}
	aw = dC
W:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[0]))) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
e:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[0])))
	if gE != 0 {
		goto X
	}
	dF = -1
Y:
	a1 = dF
	goto r
S:
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+122403)
	a = m.M
	a1 = -1
	goto r
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
Z:
	a6 = m.G1
	a7 = m.Env.PyImport_AddModuleRef(m, a6+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[2]))) = a7
	if a7 == 0 {
		h = ax
		i = 1
		goto b
	}
	a8 = m.G1
	a9 = m.Env.PyImport_AddModuleRef(m, a8+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3]))) = a9
	if a9 == 0 {
		h = ax
		i = 1
		goto b
	}
	ba = 0
	ay = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	dN = m.Env.PyObject_SetAttrString(m, dL, ay+95811, dM)
	a = m.M
	if !(ba <= dN) {
		h = ba
		i = 1
		goto b
	}
	dO = m.G7
	az = *(*int32)(unsafe.Add(a, uint32(dO)))
	if az&-65536 == 51314688 {
		goto aa
	}
	bb = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(az) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(az)>>(uint(bb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA + 48341
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA + 54375
	bc = c + 48
	dP = m.Env.PyOS_snprintf(m, bc, int32(200), aA+72655, c+bb)
	a = m.M
	bd = 1
	aB = 0
	dQ = m.Env.PyErr_WarnEx(m, aB, bc, bd)
	a = m.M
	if dQ < aB {
		h = aB
		i = bd
		goto b
	}
aa:
	be = 0
	dR = m.G1
	bf = m.Env.PyTuple_New(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[4]))) = bf
	if bf == 0 {
		h = be
		i = 1
		goto b
	}
	bg = 0
	bh = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, bh+125320, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5]))) = bi
	if bi == 0 {
		h = bg
		i = 1
		goto b
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyUnicode_FromStringAndSize(m, bk+125320, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6]))) = bl
	if bl == 0 {
		h = bj
		i = 1
		goto b
	}
	aC = 0
	k = m.Env.PyBytes_FromStringAndSize(m, aC, int32(1114))
	a = m.M
	if k == aC {
		h = aC
		i = 1
		goto b
	}
	O = k + 16
	bm = 0
	bn = bm
	aD = bm
ab:
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+220096+aD))))
	I = bn
	al = dT | 65280
	w = aD + 1
ac:
	if al&1 == 0 {
		goto ad
	}
	dU = m.G1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+220096+w))))
	*(*uint8)(unsafe.Add(a, uint32(O+I))) = uint8(dV)
	bo = 1
	an = I + bo
	ao = w + bo
ae:
	if 1114 <= uint32(an) {
		goto af
	}
	if al&512 == 0 {
		bn = an
		aD = ao
		goto ab
	}
	I = an
	al = int32(uint32(al) >> 1)
	w = ao
	goto ac
af:
	if ao != 747 {
		goto ag
	}
	aI = 0
	ap = aI
	aJ = aI
	aK = aI
ah:
	dZ = m.G1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ+219856+ap))))
	bs = d0 & 511
	bt = 0
	aq = m.Env.PyUnicode_DecodeUTF8(m, O+aJ, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	if aq == bt {
		ar = aq
		goto s
	}
	if uint32(aK) < 10 {
		ar = aq
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = d1
s:
	if ar != 0 {
		goto ai
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	h = 0
	i = 1
	goto b
ad:
	bp = w + 2
	dW = m.G1
	bq = dW + 220096 + w
	br = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	aE = br & 255
	P = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br <= -1 {
		goto aj
	}
	aF = bp
	am = P
	aG = aE
t:
	aH = am + 3
	if aH == 0 {
		goto ak
	}
	base.MemoryCopy(m, O+I, O+(I-(aG+am))+-3, aH)
ak:
	an = aH + I
	ao = aF
	goto ae
aj:
	if !(base.I32_extend8_s(P) < 0) {
		aF = bp
		am = P & 31
		aG = P<<2&384 + aE
		goto t
	}
	dX = m.G1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+220096+w+2))))
	aF = w + 3
	am = dY
	aG = P<<7&16256 + aE
	goto t
u:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = dz
	i = dA
	goto b
ag:
	gs = m.G1
	gt = m.G6
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	m.Env.PyErr_SetString(m, gu, gs+71636)
	a = m.M
	aY = 1
	aZ = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		h = aZ
		i = aY
		goto b
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		h = aZ
		i = aY
		goto b
	}
	dz = aZ
	dA = aY
	goto u
al:
	d3 = m.G1
	J = O + bw
	by = m.Env.PyBytes_FromStringAndSize(m, J, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[7]))) = by
	if by == 0 {
		goto f
	}
	d4 = m.G1
	bz = 12
	bA = m.Env.PyBytes_FromStringAndSize(m, J+bz, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[8]))) = bA
	if bA == 0 {
		goto f
	}
	d5 = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+24, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[9]))) = bB
	if bB == 0 {
		goto f
	}
	d6 = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+36, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[10]))) = bC
	if bC == 0 {
		goto f
	}
	d7 = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, J+75, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[11]))) = bD
	if bD == 0 {
		goto f
	}
	d8 = m.G1
	bE = m.Env.PyBytes_FromStringAndSize(m, J+109, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[12]))) = bE
	if bE == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aL = 112
am:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9+966340+aL)))
	eb = m.Env.PyObject_Hash(m, ea)
	a = m.M
	if eb == -1 {
		goto g
	}
	bH = aL + 4
	if bH != 368 {
		aL = bH
		goto am
	}
	ec = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	bI = 1
	Q = m.Env.PyTuple_Pack(m, bI, c)
	a = m.M
	if Q == 0 {
		goto an
	}
	bJ = m.G1
	bK = Fn1757(m, 0, bJ+793936, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[13]))) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		bN = bK
		goto ao
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[13])))
	bN = ee
ao:
	if bN != 0 {
		goto w
	}
an:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto w
	}
	h = bI
	i = 1
	goto b
ai:
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d2+966340+ap+112))) = ar
	bw = aJ + bs
	bx = aK + 1
	if bx != 58 {
		ap = ap + 4
		aJ = bw
		aK = bx
		goto ah
	}
	goto al
f:
	aW = 1
	aX = 0
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		h = aX
		i = aW
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw == 0 {
		dz = aX
		dA = aW
		goto u
	}
	h = aX
	i = aW
	goto b
w:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg != 0 {
		goto c
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[14])))
	if ei == 0 {
		goto aq
	}
	aM = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[15])))
	el = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16])))
	em = m.Env.PyObject_SetAttr(m, ej, ek, el)
	a = m.M
	if em < 0 {
		goto c
	}
aq:
	aN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aN == 0 {
		goto c
	}
	en = m.G1
	eo = m.Env.PyDict_GetItemString(m, aN, en+48341)
	a = m.M
	if eo != 0 {
		goto ar
	}
	bO = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[0])))
	eq = m.Env.PyDict_SetItemString(m, aN, bO+48341, ep)
	a = m.M
	if eq < 0 {
		goto c
	}
ar:
	er = Fn1758(m)
	a = m.M
	if er < 0 {
		goto c
	}
	bP = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gF
	bQ = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[18]))) = bQ
	if bQ == 0 {
		goto c
	}
	es = Fn1759(m)
	a = m.M
	if es < 0 {
		goto c
	}
	et = Fn1760(m)
	a = m.M
	if et < 0 {
		goto c
	}
	bR = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eu
	x = 1
	ev = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[20])))
	y = Fn1761(m, ev, c+48)
	a = m.M
	if y != 0 {
		goto as
	}
	h = x
	i = 5
	goto b
c:
	du = 1
	h = du
	i = du
	goto b
as:
	bS = 5
	ew = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[19])))
	K = Fn1762(m, y, bT)
	a = m.M
	if K == 0 {
		s = bS
		t = y
		goto d
	}
	bU = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	ez = m.Env.PyDict_SetItem(m, ey, bT, K)
	a = m.M
	if ez < bU {
		d = K
		e = bS
		f = bU
		g = y
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	bZ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[22])))
	z = Fn1761(m, eB, c+48)
	a = m.M
	if z != 0 {
		goto at
	}
	h = x
	i = 6
	goto b
z:
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto A
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	if af == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	if ah == 0 {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto i
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	if ai == 0 {
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dq {
		goto j
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dr
	if dr != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
j:
	if aj == 0 {
		h = x
		i = ag
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		h = x
		i = ag
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		h = x
		i = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	h = x
	i = ag
	goto b
B:
	af = df
	ag = dg
	ah = dh
	av = di
	ai = dj
	aj = 0
	goto z
a:
	df = d
	dg = e
	dh = f
	di = g
	dj = 0
	goto B
d:
	de = 0
	d = de
	e = s
	f = de
	g = t
	goto a
at:
	b0 = 6
	eC = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[21])))
	L = Fn1762(m, z, b1)
	a = m.M
	if L == 0 {
		s = b0
		t = z
		goto d
	}
	b2 = 0
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	eF = m.Env.PyDict_SetItem(m, eE, b1, L)
	a = m.M
	if eF < b2 {
		d = L
		e = b0
		f = b2
		g = z
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto C
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto D
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	aO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[23])))
	eH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
	eI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[25])))
	b = Fn1763(m, eG, eH, eI)
	a = m.M
	if b == 0 {
		h = x
		i = 9
		goto b
	}
	A = 20
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		s = A
		t = b
		goto d
	}
	b7 = 0
	b8 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[26])))
	eK = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[27])))
	eL = m.Env.PyDict_SetItem(m, j, eJ, eK)
	a = m.M
	if eL < b7 {
		d = j
		e = A
		f = b7
		g = b
		goto a
	}
	b9 = 0
	ca = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	eN = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[21])))
	eO = m.Env.PyDict_SetItem(m, j, eM, eN)
	a = m.M
	if eO < b9 {
		d = j
		e = A
		f = b9
		g = b
		goto a
	}
	cb = 0
	cc = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[29])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[30])))
	eR = m.Env.PyDict_SetItem(m, j, eP, eQ)
	a = m.M
	if eR < cb {
		d = j
		e = A
		f = cb
		g = b
		goto a
	}
	aP = 0
	cd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[31])))
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[32])))
	eU = m.Env.PyDict_SetItem(m, j, eS, eT)
	a = m.M
	if eU < aP {
		d = j
		e = A
		f = aP
		g = b
		goto a
	}
	R = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	eW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	eX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	eY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	n = Fn1764(m, R+793840, eV, eW, eX, eY)
	a = m.M
	if n == 0 {
		d = j
		e = A
		f = aP
		g = b
		goto a
	}
	eZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	e0 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = aQ
	ce = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ce {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ce + 1
au:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = j
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	if S == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e2 = m.G16
	e3 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[35])))
	if e1 != e2 {
		goto av
	}
	e4 = m.Env.PyDict_SetItem(m, b, cf, n)
	a = m.M
	cg = e4
aw:
	ch = 0
	if ch <= cg {
		goto ax
	}
	d = ch
	e = A
	f = n
	g = b
	goto a
av:
	e5 = m.Env.PyObject_SetItem(m, b, cf, n)
	a = m.M
	cg = e5
	goto aw
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	as = 30
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		s = as
		t = b
		goto d
	}
	ck = 0
	cl = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[31])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[36])))
	e8 = m.Env.PyDict_SetItem(m, u, e6, e7)
	a = m.M
	if e8 < ck {
		goto F
	}
	T = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[37])))
	fa = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	fc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	B = Fn1764(m, T+793856, e9, fa, fb, fc)
	a = m.M
	if B == 0 {
		goto F
	}
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = u
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
	if U == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cm
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	C = Fn1765(m, ff, c+52, -2147483647)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if C == 0 {
		aU = cm
		aV = as
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fh = m.G16
	fi = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[26])))
	if fg != fh {
		goto ay
	}
	fj = m.Env.PyDict_SetItem(m, b, cp, C)
	a = m.M
	cq = fj
az:
	cr = 0
	if cq < cr {
		d = cr
		e = as
		f = C
		g = b
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	V = 34
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		s = V
		t = b
		goto d
	}
	aR = 0
	cu = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[31])))
	fm = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[21])))
	fn = m.Env.PyDict_SetItem(m, o, fl, fm)
	a = m.M
	if fn < aR {
		d = o
		e = V
		f = aR
		g = b
		goto a
	}
	W = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	fp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[24])))
	fq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	fr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[41])))
	D = Fn1764(m, W+793872, fo, fp, fq, fr)
	a = m.M
	if D == 0 {
		d = o
		e = V
		f = aR
		g = b
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = o
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	if X == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cv
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = D
	E = Fn1765(m, fu, c+52, -2147483647)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto I
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	if E == 0 {
		aU = cv
		aV = V
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fw = m.G16
	fx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[28])))
	if fv != fw {
		goto aA
	}
	fy = m.Env.PyDict_SetItem(m, b, cy, E)
	a = m.M
	cz = fy
aB:
	cA = 0
	if cz < cA {
		d = cA
		e = V
		f = E
		g = b
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto J
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	at = 38
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		s = at
		t = b
		goto d
	}
	cD = 0
	cE = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[31])))
	fB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[30])))
	fC = m.Env.PyDict_SetItem(m, v, fA, fB)
	a = m.M
	if fC < cD {
		goto K
	}
	Y = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	fE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[24])))
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	fG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	F = Fn1764(m, Y+793888, fD, fE, fF, fG)
	a = m.M
	if F == 0 {
		goto K
	}
	fH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	if Z == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cF
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	G = Fn1765(m, fJ, c+52, -2147483647)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto L
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if G == 0 {
		aU = cF
		aV = at
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fL = m.G16
	fM = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[29])))
	if fK != fL {
		goto aC
	}
	fN = m.Env.PyDict_SetItem(m, b, cI, G)
	a = m.M
	cJ = fN
aD:
	cK = 0
	if cJ < cK {
		d = cK
		e = at
		f = G
		g = b
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	aa = 42
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		s = aa
		t = b
		goto d
	}
	cN = 0
	cO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[44])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[45])))
	fR = m.Env.PyDict_SetItem(m, l, fP, fQ)
	a = m.M
	if fR < cN {
		d = cN
		e = aa
		f = l
		g = b
		goto a
	}
	aS = 0
	cP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[31])))
	fT = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[46])))
	fU = m.Env.PyDict_SetItem(m, l, fS, fT)
	a = m.M
	if fU < aS {
		d = aS
		e = aa
		f = l
		g = b
		goto a
	}
	ab = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
	fW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	fX = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	fY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[48])))
	p = Fn1764(m, ab+793904, fV, fW, fX, fY)
	a = m.M
	if p == 0 {
		d = aS
		e = aa
		f = l
		g = b
		goto a
	}
	fZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = l
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	if ac == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = m.G16
	f2 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[49])))
	if f0 != f1 {
		goto aE
	}
	f3 = m.Env.PyDict_SetItem(m, b, cQ, p)
	a = m.M
	cR = f3
aF:
	cS = 0
	if cS <= cR {
		goto aG
	}
	d = p
	e = aa
	f = cS
	g = b
	goto a
F:
	df = ck
	dg = as
	dh = 0
	di = b
	dj = u
	goto B
m:
	d = aU
	e = aV
	f = 0
	g = b
	goto a
ay:
	fk = m.Env.PyObject_SetItem(m, b, cp, C)
	a = m.M
	cq = fk
	goto az
aA:
	fz = m.Env.PyObject_SetItem(m, b, cy, E)
	a = m.M
	cz = fz
	goto aB
K:
	dd = 0
	af = cD
	ag = at
	ah = dd
	av = b
	ai = dd
	aj = v
	goto z
aC:
	fO = m.Env.PyObject_SetItem(m, b, cI, G)
	a = m.M
	cJ = fO
	goto aD
aE:
	f4 = m.Env.PyObject_SetItem(m, b, cQ, p)
	a = m.M
	cR = f4
	goto aF
aG:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	au = 50
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		s = au
		t = b
		goto d
	}
	aT = 0
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[31])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[50])))
	f7 = m.Env.PyDict_SetItem(m, q, f5, f6)
	a = m.M
	if f7 < aT {
		d = q
		e = au
		f = aT
		g = b
		goto a
	}
	ad = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	ga = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[52])))
	r = Fn1764(m, ad+793920, f8, f9, ga, gb)
	a = m.M
	if r == 0 {
		d = q
		e = au
		f = aT
		g = b
		goto a
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = q
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	if ae == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = m.G16
	gf = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[53])))
	if gd != ge {
		goto aH
	}
	gg = m.Env.PyDict_SetItem(m, b, cW, r)
	a = m.M
	cX = gg
aI:
	cY = 0
	if cY <= cX {
		goto aJ
	}
	d = cY
	e = au
	f = r
	g = b
	goto a
aH:
	gh = m.Env.PyObject_SetItem(m, b, cW, r)
	a = m.M
	cX = gh
	goto aI
aJ:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	c1 = 9
	c2 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[23])))
	gj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[4])))
	H = Fn1766(m, gi, gj, b)
	a = m.M
	if H == 0 {
		s = c1
		t = b
		goto d
	}
	gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c3 = 0
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	gm = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[23])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, H)
	a = m.M
	if gn < c3 {
		d = c3
		e = c1
		f = H
		g = b
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto P
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	if c8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Q:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto c
	}
	c9 = 0
	da = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	gq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[54])))
	gr = m.Env.PyDict_SetItem(m, gp, gq, N)
	a = m.M
	if !(c9 <= gr) {
		d = c9
		e = 1
		f = 0
		g = N
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
V:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz != 0 {
		goto e
	}
	gA = m.G1
	gB = m.G3
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	m.Env.PyErr_SetString(m, gC, gA+48336)
	a = m.M
	goto e
X:
	dF = 0
	goto Y
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, r, dV, aZ, z, R, ae, a0, af, a1, ag, a2, ah, a3, ai int32
	var a4, aj, a5, ak, a6, al, a7, am, a8, dW, dX, an, a9, ao, ap, aq int32
	var ba, bb, ar, as, bc, dY, bd, be, dZ, d0, at, bf, au, bg, d1, bh int32
	var d2, d3, bi, d4, bj, d5, bk, S, d6, av, bl, d7, d8, bm, d9, ea int32
	var eb, ec, bn, ed, ee, ef, eg, bo, eh, ei, ej, ek, bp, el, em, en int32
	var eo, bq, ep, eq, er, es, br, et, eu, bs, aw, bt, ax, ev, bu, bv int32
	var ay, s, t, ew, ex, ey, ez, bw, c, az, bx, by, aA, bz, bA, bB int32
	var aB, bC, bD, bE, bF, aC, bG, bH, bI, bJ, bK, aD, bL, bM, bN, bO int32
	var bP, bQ, aE, bR, bS, bT, bU, bV, bW, bX, T, bY, aF, bZ, b0, b1 int32
	var b2, b3, b4, aG, b5, aH, b6, eA, b7, eB, b8, b9, aI, ca, eC, cb int32
	var eD, eE, eF, cc, eG, eH, eI, cd, eJ, eK, eL, ce, eM, eN, eO, cf int32
	var eP, eQ, eR, cg, eS, eT, U, ch, eU, aJ, eV, A, ci, B, eW, cj int32
	var ck, eX, eY, eZ, cl, e0, e1, e2, cm, j, e3, e4, aK, aL, cn, co int32
	var cp, cq, cr, u, C, cs, e, ct, cu, cv, cw, cx, e5, aM, e6, D int32
	var cy, cz, e7, e8, e9, cA, o, cB, cC, cD, V, cE, cF, fa, fb, d int32
	var cG, cH, fc, cI, fd, aN, fe, E, cJ, cK, ff, fg, fh, cL, cM, p int32
	var cN, cO, cP, cQ, fi, aO, fj, F, cR, cS, fk, fl, fm, cT, cU, fn int32
	var aP, fo, G, cV, cW, fp, fq, fr, cX, k, fs, ft, aQ, aR, cY, cZ int32
	var c0, c1, c2, n, c3, h, fu, q, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, i, fv, dh, fw, di, fx, fy, l, W, dj, fz int32
	var fA, aS, aT, dk, dl, dm, dn, H, v, do, dp, fB, fC, X, dq, dr int32
	var ds, dt, du, dv, dw, fD, aU, fE, I, dx, dy, fF, fG, fH, dz, dA int32
	var dB, Y, Z, aa, dC, dD, dE, dF, dG, w, x, dH, f, g, dI, aV int32
	var J, K, fI, L, N, aW, dJ, dK, dL, y, aX, ab, dM, dN, dO, O int32
	var ac, fJ, fK, fL, P, aY, ad, dP, dQ, dR, dS, dT int32
	var Q, fM, fN, fO, fP, fQ int64
	_, _, _ = eW, eZ, fL
	dU = m.G0
	b = dU - 160
	m.G0 = b
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	r = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	fM = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto s
	}
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < z {
		P = z
		goto f
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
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
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	eW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	cj = B + 6745
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if l2 < 2 {
		goto an
	}
	ck = 9
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, B+124861, b)
	a = m.M
	P = 0
f:
	aY = P
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(b+112+aY)))
	if ad == 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto h
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dQ
	if dQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	dR = aY + 4
	if dR != 40 {
		aY = dR
		goto ap
	}
	dS = m.G1
	Fn2093(m, dS+50002, 475, dS+4405)
	a = m.M
	dT = 0
aq:
	m.G0 = b + 160
	return dT
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 50071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27635
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, ac+124861, b+32)
	a = m.M
	P = z
	goto f
ar:
	O = s + 2
	goto d
as:
	O = s + 3
	goto d
b:
	aX = 0
at:
	ab = *(*int32)(unsafe.Add(a, uint32(b+112+aX)))
	if ab == 0 {
		goto i
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	dO = aX + 4
	if dO != 40 {
		aX = dO
		goto at
	}
	dT = y
	goto aq
C:
	if 1073741823 < aW {
		goto D
	}
	dJ = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if N == 0 {
		y = L
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		y = L
		goto b
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		y = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = L
	goto b
e:
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	L = J
	N = K
	aW = fI
	goto C
j:
	J = 0
	K = aV
	goto e
a:
	dI = m.G1
	Fn2093(m, dI+50002, g, dI+4405)
	a = m.M
	aV = f
	goto j
E:
	f = 0
	g = 490
	goto a
c:
	dH = m.G1
	Fn2093(m, dH+50002, w, dH+4405)
	a = m.M
	aV = x
	goto j
F:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	w = dE
	x = dF
	goto c
G:
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		w = Y
		x = Z
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		w = Y
		x = Z
		goto c
	}
	dE = Y
	dF = Z
	dG = aa
	goto F
k:
	fv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[61])))
	fw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if di == 0 {
		goto au
	}
	fx = m.T0[di].(func(*base.Module, int32, int32) int32)(m, i, dh)
	a = m.M
	l = fx
av:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aw
	}
	if 1073741823 < W {
		goto H
	}
	dj = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	fz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fA = m.G12
	if fz == fA {
		goto ax
	}
	H = l
	v = 0
	do = b + 64 | 4
	dp = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	X = Fn2079(m, H, do, dp)
	a = m.M
	if v == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if X != 0 {
		goto az
	}
	f = d
	g = 494
	goto a
J:
	cU = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[63])))
	aP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[64])))
	fo = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, fn, aP, fo)
	a = m.M
	if G == 0 {
		goto aA
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		k = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cV + 1
	k = G
K:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ft = m.G12
	if fs == ft {
		goto aB
	}
	c2 = b + 68
	n = k
	c3 = -2147483648
	h = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	fu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[65])))
	if q == 0 {
		goto aD
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c4 + 1
aE:
	c5 = m.Env.PyObject_Vectorcall(m, n, c2, c3, q)
	a = m.M
	if h == 0 {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto M
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if c5 != 0 {
		J = c5
		K = d
		goto e
	}
	w = 501
	x = d
	goto c
n:
	cN = m.Env.PyObject_IsInstance(m, d, p)
	a = m.M
	if cN != -1 {
		goto aF
	}
	Y = 493
	Z = d
	aa = p
	goto G
o:
	cM = m.G1
	Fn2093(m, cM+50002, 489, cM+4405)
	a = m.M
	y = 0
	goto b
p:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = m.G12
	if e3 == e4 {
		goto aG
	}
	cr = b + 68
	u = 0
	C = j
	cs = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	e = Fn2079(m, C, cr, cs)
	a = m.M
	if u == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if e == 0 {
		goto o
	}
	cx = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[64])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, e5, aM, e6)
	a = m.M
	if D == 0 {
		goto aI
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		o = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cy + 1
	o = D
O:
	cB = m.Env.PyObject_IsInstance(m, e, o)
	a = m.M
	if cB != -1 {
		goto aJ
	}
	Y = 490
	Z = 0
	aa = o
	goto G
aK:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aL
	}
	e0 = m.G22
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cl, e1)
	a = m.M
	if e2 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	cm = Fn2096(m, aJ)
	a = m.M
	if cm == 0 {
		goto o
	}
	j = cm
	goto p
g:
	ch = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[63])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[66])))
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aJ, eV)
	a = m.M
	if A == 0 {
		goto aK
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ci {
		j = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ci + 1
	j = A
	goto p
s:
	c = 1
	switch l2 + -2 {
	case 0:
		aF = 0
		bZ = c
		b0 = c
		b1 = c
		b2 = c
		b3 = c
		b4 = c
		goto P
	case 1:
		bS = c
		bT = c
		bU = c
		bV = c
		bW = c
		bX = c
		goto Q
	case 2:
		bM = c
		bN = c
		bO = c
		bP = c
		bQ = c
		goto R
	case 3:
		bH = c
		bI = c
		bJ = c
		bK = c
		goto S
	case 4:
		bD = c
		bE = c
		bF = c
		goto T
	case 5:
		bA = c
		bB = c
		goto U
	case 6:
		by = c
		goto V
	case 7:
		goto aM
	default:
		goto ak
	}
t:
	dW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+87)))
	if dX&4 == 0 {
		goto aN
	}
	an = l2 << 2
	a9 = l1 + an
	ao = b + 64 + an
	ap = 0
aO:
	aq = ap << 2
	ba = *(*int32)(unsafe.Add(a, uint32(l3+16+aq)))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bb == 0 {
		goto aP
	}
	ar = ao + 4
	as = b + 112 + an
	bc = bb
aQ:
	dY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if dY == ba {
		goto aR
	}
	bd = 4
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	if be != 0 {
		ar = ar + bd
		as = as + bd
		bc = be
		goto aQ
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dZ = m.G1
	d0 = Fn2197(m, ba, b+64, ao, b+156, dZ+50071)
	a = m.M
	switch d0 + 1 {
	case 0:
		P = z
		goto f
	default:
	case 2:
		goto aS
	}
W:
	bh = ap + 1
	if bh != R {
		ap = bh
		goto aO
	}
aT:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bi != 0 {
		S = bi
		goto aU
	}
	d4 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bj {
		goto aV
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bj + 1
aV:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	S = bk
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d6 != 0 {
		goto aW
	}
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bl + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d7 != 0 {
		goto aY
	}
	d8 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < bm {
		goto aZ
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = bm + 1
aZ:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ea
aY:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eb != 0 {
		goto a0
	}
	ec = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < bn {
		goto a1
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = bn + 1
a1:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ee
a0:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ef != 0 {
		goto a2
	}
	eg = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bo {
		goto a3
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bo + 1
a3:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
a2:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ej != 0 {
		goto a4
	}
	ek = m.G18
	bp = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bp {
		goto a5
	}
	el = m.G18
	*(*int32)(unsafe.Add(a, uint32(el))) = bp + 1
a5:
	em = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = em
a4:
	en = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if en != 0 {
		goto a6
	}
	eo = m.G18
	bq = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bq {
		goto a7
	}
	ep = m.G18
	*(*int32)(unsafe.Add(a, uint32(ep))) = bq + 1
a7:
	eq = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eq
a6:
	er = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if er != 0 {
		goto a8
	}
	es = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < br {
		goto a9
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = br + 1
a9:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eu
a8:
	if 1 < l2 {
		U = S
		goto g
	}
	bs = (2 - l2) & 3
	if bs == 0 {
		ay = l2
		goto ba
	}
	aw = l2
	bt = bs
	ax = b + 112 + l2<<2
bb:
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ev == 0 {
		O = aw
		goto d
	}
	bu = aw + 1
	bv = bt + -1
	if bv != 0 {
		aw = bu
		bt = bv
		ax = ax + 4
		goto bb
	}
	ay = bu
ba:
	if uint32(l2+1) < 3 {
		U = S
		goto g
	}
	s = ay
	t = b + 112 + ay<<2
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(t)))
	if ew == 0 {
		O = s
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ex != 0 {
		goto bd
	}
	O = s + 1
	goto d
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	goto t
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	goto u
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	goto v
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto w
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto x
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto A
aj:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	goto B
aN:
	d2 = m.G1
	d3 = Fn2199(m, l3, b+64, b+112, l2, R, d2+50071, 1)
	a = m.M
	if d3 < 0 {
		P = z
		goto f
	}
	goto aT
aS:
	au = *(*int32)(unsafe.Add(a, uint32(a9+aq)))
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
bn:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+d1<<2))) = au
	goto W
aR:
	at = *(*int32)(unsafe.Add(a, uint32(a9+aq)))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	goto W
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ey == 0 {
		goto ar
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if ez == 0 {
		goto as
	}
	bw = s + 4
	if bw != 2 {
		s = bw
		t = t + 16
		goto bc
	}
	U = S
	goto g
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	if aF != 0 {
		b9 = aF
		goto br
	}
	eA = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < b7 {
		goto bs
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = b7 + 1
bs:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = b8
br:
	if b1 == 0 {
		goto bt
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ca {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ca + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
bt:
	if b3 == 0 {
		goto bv
	}
	eC = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < cb {
		goto bw
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = cb + 1
bw:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eE
bv:
	if b2 == 0 {
		goto bx
	}
	eF = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < cc {
		goto by
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = cc + 1
by:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
bx:
	if bZ == 0 {
		goto bz
	}
	eI = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < cd {
		goto bA
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cd + 1
bA:
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eK
bz:
	if b0 == 0 {
		goto bB
	}
	eL = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < ce {
		goto bC
	}
	eM = m.G18
	*(*int32)(unsafe.Add(a, uint32(eM))) = ce + 1
bC:
	eN = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eN
bB:
	if b4 == 0 {
		goto bD
	}
	eO = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < cf {
		goto bE
	}
	eP = m.G18
	*(*int32)(unsafe.Add(a, uint32(eP))) = cf + 1
bE:
	eQ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eQ
bD:
	eR = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < cg {
		goto bF
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = cg + 1
bF:
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eT
	U = b9
	goto g
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bY + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	aF = T
	bZ = bV
	b0 = bT
	b1 = bW
	b2 = bS
	b3 = bU
	b4 = bX
	goto P
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	bS = bP
	bT = bM
	bU = bQ
	bV = bO
	bW = 0
	bX = bN
	goto Q
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bL {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bL + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aD
	bM = bI
	bN = bH
	bO = bJ
	bP = bK
	bQ = 0
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bG {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bH = bD
	bI = bE
	bJ = bF
	bK = 0
	goto S
U:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bC + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	bD = bA
	bE = bB
	bF = 0
	goto T
V:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	bA = by
	bB = 0
	goto U
aM:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bx {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	by = 0
	goto V
al:
	cj = B + 7219
	goto am
an:
	ck = 2
	goto ao
aG:
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
bN:
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = co + 1
bO:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto X
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cr = b + 64
	u = aL
	C = aK
	cs = 2
	goto aH
aI:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bP
	}
	e7 = m.G22
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cz, e8)
	a = m.M
	if e9 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	cA = Fn2096(m, aM)
	a = m.M
	if cA == 0 {
		goto E
	}
	o = cA
	goto O
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if cB == 0 {
		goto bQ
	}
	if V <= 1073741823 {
		goto bR
	}
	y = e
	goto b
bQ:
	if 1073741823 < V {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
bS:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fb, b+64, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if d != 0 {
		goto bT
	}
	f = 0
	g = 492
	goto a
bR:
	cE = V + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	L = e
	N = 0
	aW = cE
	goto C
bT:
	fc = m.G5
	if d == fc {
		goto J
	}
	cI = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[68])))
	fe = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aN, fe)
	a = m.M
	if E == 0 {
		goto bU
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		p = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ + 1
	p = E
	goto n
bU:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto aa
	}
	ff = m.G22
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cK, fg)
	a = m.M
	if fh != 0 {
		goto bV
	}
	f = d
	g = 493
	goto a
aa:
	cL = Fn2096(m, aN)
	a = m.M
	if cL != 0 {
		p = cL
		goto n
	}
	f = d
	g = 493
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	if cN != 0 {
		goto J
	}
	cQ = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[63])))
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[69])))
	fj = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aO, fj)
	a = m.M
	if F == 0 {
		goto bW
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		i = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cR + 1
	i = F
	goto k
bW:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ac
	}
	fk = m.G22
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cS, fl)
	a = m.M
	if fm != 0 {
		goto bX
	}
	f = d
	g = 494
	goto a
ac:
	cT = Fn2096(m, aO)
	a = m.M
	if cT != 0 {
		i = cT
		goto k
	}
	f = d
	g = 494
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aA:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ad
	}
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cW, fq)
	a = m.M
	if fr != 0 {
		goto bY
	}
	f = d
	g = 501
	goto a
ad:
	cX = Fn2096(m, aP)
	a = m.M
	if cX != 0 {
		k = cX
		goto K
	}
	f = d
	g = 501
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aB:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cY + 1
bZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cZ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cZ + 1
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	c2 = b + 64
	n = aQ
	c3 = 1
	h = aR
	goto aC
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	if h == 0 {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto r
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	dg = m.G1
	Fn2093(m, dg+50002, 501, dg+4405)
	a = m.M
	aV = d
	goto j
au:
	fy = m.Env.PyObject_GetAttr(m, i, dh)
	a = m.M
	l = fy
	goto av
aw:
	if W <= 1073741823 {
		goto b1
	}
	w = 494
	x = d
	goto c
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dk {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dk + 1
b2:
	dl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dl {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dl + 1
b3:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	H = aS
	v = aT
	do = b + 64
	dp = 4
	goto ay
az:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto ah
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	dw = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[63])))
	aU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[70])))
	fE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, fD, aU, fE)
	a = m.M
	if I == 0 {
		goto b4
	}
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		J = I
		K = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dx + 1
	J = I
	K = d
	goto e
b4:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto ai
	}
	fF = m.G22
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, dy, fG)
	a = m.M
	if fH != 0 {
		goto b5
	}
	f = d
	g = 499
	goto a
ai:
	dz = Fn2096(m, aU)
	a = m.M
	if dz != 0 {
		J = dz
		K = d
		goto e
	}
	f = d
	g = 499
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
b1:
	dA = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	dB = 494
	if dA != 0 {
		w = dB
		x = d
		goto c
	}
	dE = dB
	dF = d
	dG = i
	goto F
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, eU, b, bT, bl, bm, bU, bn, bV, bo, eV, eW, bW, eX, bX, eY int32
	var bY, aK, eZ, bp, e0, bq, bZ, br, b0, e1, b1, e2, b2, aL, e3, e4 int32
	var e5, T, u, f, b3, j, b4, A, b5, e6, b6, e7, b7, e8, e9, U int32
	var b8, b9, bs, k, ca, cb, cc, cd, ce, cf, fa, fb, cg, ch, ci, aM int32
	var aN, fc, cj, aO, fd, bt, aP, aQ, aR, ck, aS, c, aq, fe, ff, fg int32
	var cl, B, l, fh, fi, cm, fj, bu, cn, bv, co, cp, bw, bx, cq, cr int32
	var fk, fl, fm, aT, cs, ct, fn, cu, aU, fo, fp, fq, cv, p, fr, cw int32
	var by, aV, fs, ft, fu, cx, C, cy, fv, fw, cz, fx, fy, cA, cB, cC int32
	var cD, cE, ar, cF, cG, cH, cI, cJ, fz, fA, as, cK, cL, aW, cM, cN int32
	var cO, aj, d, bz, cP, cQ, cR, fB, fC, q, cS, cT, cU, g, fD, fE int32
	var fF, fG, cV, cW, cX, cY, cZ, c0, c1, c2, fH, v, aX, fI, fJ, fK int32
	var c3, r, fL, aY, fM, fN, fO, c4, D, fP, fQ, c5, fR, fS, c6, c7 int32
	var c8, c9, da, at, db, dc, dd, de, bA, fT, fU, au, df, dg, av, dh int32
	var di, fV, dj, fW, dk, fX, fY, h, bB, fZ, aw, f0, f1, bC, f2, f3 int32
	var f4, w, dl, f5, f6, f7, f8, f9, bD, dm, dn, do, ga, ax, dp, dq int32
	var gb, dr, aZ, gc, gd, ge, ds, E, dt, gf, gg, gh, du, ay, dv, dw int32
	var bE, gi, gj, az, dx, dy, a0, aA, dz, dA, dB, a1, gk, a2, dC, gl int32
	var gm, dD, dE, gn, dF, gp, dG, gq, gr, e, x, gs, dH, gt, dI, gu int32
	var gv, i, a3, dJ, dK, dL, dM, gw, dN, gx, dO, gy, gz, V, dP, dQ int32
	var dR, dS, bF, gA, aB, dT, aC, dU, dV, gB, n, dW, dX, dY, dZ, gC int32
	var gD, d0, d1, d2, gE, bG, a4, d3, F, s, d4, d5, d6, d7, gF, d8 int32
	var bH, gG, gH, W, X, Y, bI, d9, gI, gJ, gK, gL, ea, eb, a5, ec int32
	var ed, ee, ef, gM, gN, gO, gP, gQ, ak, Z, aa, G, ab, ac, ad, eg int32
	var eh, aD, H, I, J, K, ei, y, z, bJ, ej, ek, el, em, L, N int32
	var O, t, P, Q, R, en, eo, bK, bL, bM, bN, bO, bP, a6, a7, a8 int32
	var a9, ba, bb, ep, eq, aE, aF, aG, aH, ae, er, es, al, am, an, ao int32
	var et, eu, bc, bd, af, ev, ew, ex, bQ, bR, ey, ez, eA, eB, ag, ah int32
	var ai, ap, eC, eD, eE, eF, S, o, be, eG, eH, bf, eI, eJ, bg, eK int32
	var eL, eM, bh, gR, gS, gT, bi, eN, eO, bj, eP, eQ, bk, eR, eS, eT int32
	var aI, aJ int32
	var gU, gV int64
	_, _, _ = e5, gQ, gT
	bS = 0
	eU = m.G0
	b = eU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gV
	if l3 == bS {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto o
	}
	if bl == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 46100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 27635
	e3 = m.G15
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aL+124861, b+16)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bj == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bk == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
q:
	eT = m.G1
	Fn3936(m, eT+46072, 237, eT+2454)
	a = m.M
	aI = 0
	aJ = b
i:
	m.G0 = aJ + 112
	return aI
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh + 46100
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh + 27635
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, bh+124861, b+48)
	a = m.M
	goto o
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b3 = 0
	j = m.Env.PyList_New(m, b3)
	a = m.M
	if j != 0 {
		goto ax
	}
	b4 = m.G1
	Fn3936(m, b4+46072, 245, b4+2454)
	a = m.M
	S = 0
	o = b
k:
	be = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if be == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if bf == 0 {
		goto s
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eI {
		goto s
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eJ
	if eJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+80))
	if bg == 0 {
		aI = S
		aJ = o
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eK {
		aI = S
		aJ = o
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eL
	if eL != 0 {
		aI = S
		aJ = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = S
	aJ = o
	goto i
C:
	if l2 != 2 {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < bZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = bZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	e1 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < b1 {
		goto aA
	}
	e2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(e2))) = b1 + 1
aA:
	b2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	T = b2
	goto j
D:
	bo = 0
	eV = m.G1
	eW = Fn4020(m, l3, l1+l2<<2, b+96, bo, b+72, l2, bl, eV+46100, bo)
	a = m.M
	if eW < bo {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW != 0 {
		aK = bW
		goto aB
	}
	eX = m.G17
	bX = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < bX {
		goto aC
	}
	eY = m.G17
	*(*int32)(unsafe.Add(a, uint32(eY))) = bX + 1
aC:
	bY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	aK = bY
aB:
	if 1 < uint32(l2) {
		T = aK
		goto j
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if eZ == 0 {
		eM = l2
		goto F
	}
	bp = l2 + 1
	if bp == 2 {
		T = aK
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b+72+bp<<2)))
	if e0 == 0 {
		eM = bp
		goto F
	}
	T = aK
	goto j
E:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	goto D
av:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bU + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto E
ax:
	A = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if A != 0 {
		goto aF
	}
	bQ = b3
	bR = 246
G:
	ey = m.G1
	Fn3936(m, ey+46072, bR, ey+2454)
	a = m.M
	ez = bQ
	eA = b
	eB = j
aG:
	ag = 0
	ah = ez
	ai = eA
	ap = eB
t:
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eC {
		goto H
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eD
	if eD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	if ah == 0 {
		S = ag
		o = ai
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		S = ag
		o = ai
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		S = ag
		o = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = ag
	o = ai
	goto k
aF:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = u
	e6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[73])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if b7 == 0 {
		goto aI
	}
	e8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, u, b6)
	a = m.M
	U = e8
aJ:
	b8 = 246
	b9 = 0
	if U != 0 {
		goto aK
	}
	bs = 0
	Z = bs
	aa = bs
	G = A
	ab = bs
	ac = b8
	ad = b9
g:
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	aD = 0
	if ab == aD {
		bK = aD
		bL = Z
		bM = aa
		bN = ac
		bO = ad
		bP = aD
		goto aL
	}
	L = Z
	N = aa
	O = aD
	t = ab
	P = ac
	Q = ad
	R = aD
c:
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto J
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	bK = O
	bL = L
	bM = N
	bN = P
	bO = Q
	bP = R
aL:
	if bL == 0 {
		aE = bK
		aF = bM
		aG = bN
		aH = bO
		ae = bP
		goto u
	}
	a6 = bK
	a7 = bL
	a8 = bM
	a9 = bN
	ba = bO
	bb = bP
aM:
	ep = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ep {
		aE = a6
		aF = a8
		aG = a9
		aH = ba
		ae = bb
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eq
	if eq != 0 {
		aE = a6
		aF = a8
		aG = a9
		aH = ba
		ae = bb
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aE = a6
	aF = a8
	aG = a9
	aH = ba
	ae = bb
u:
	if ae == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if aE == 0 {
		bc = aF
		bd = aG
		af = aH
		goto w
	}
	al = aE
	am = aF
	an = aG
	ao = aH
x:
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		bc = am
		bd = an
		af = ao
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		bc = am
		bd = an
		af = ao
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bc = am
	bd = an
	af = ao
w:
	if af == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ev {
		goto y
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ew
	if ew != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	ex = m.G1
	Fn3936(m, ex+46072, bd, ex+2454)
	a = m.M
	ez = bc
	eA = b
	eB = j
	goto aG
aI:
	e9 = m.Env.PyObject_GetAttr(m, u, b6)
	a = m.M
	U = e9
	goto aJ
K:
	em = 0
	L = ej
	N = d
	O = em
	t = c
	P = ek
	Q = em
	R = el
	goto c
a:
	bJ = 0
	L = bJ
	N = d
	O = bJ
	t = c
	P = y
	Q = bJ
	R = z
	goto c
b:
	ei = 0
	L = ei
	N = d
	O = ei
	t = H
	P = I
	Q = J
	R = K
	goto c
aK:
	k = m.Env.PyNumber_Add(m, A, U)
	a = m.M
	if k == 0 {
		ca = 0
		Z = ca
		aa = ca
		G = A
		ab = U
		ac = b8
		ad = b9
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fa = m.G14
	if cf == fa {
		goto aN
	}
	fb = m.G13
	if cf != fb {
		goto aO
	}
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if cg <= 1073741823 {
		goto aP
	}
	aS = 0
	c = k
	aq = 0
z:
	fe = m.G5
	ff = m.G17
	fg = m.G18
	cl = base.B2i32(T == fg)
	B = aS
	l = 0
N:
	if aq != 0 {
		goto aQ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G14
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fh != fi {
		goto aR
	}
	if cm <= B {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fj+B<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cn < 1073741824 {
		cp = cn
		bw = bu
		goto O
	}
	bx = bu
P:
	d = bx
	bz = B + 1
aS:
	if l == 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	q = m.Env.PyObject_VectorcallMethod(m, fC, b+96, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto Q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	cU = 247
	g = 0
	if q == g {
		W = c
		X = cU
		Y = g
		goto d
	}
	fD = m.G18
	if q == fD {
		goto R
	}
	fE = m.G17
	if q == fE {
		goto R
	}
	fF = m.G5
	if q != fF {
		goto aU
	}
R:
	fG = m.G18
	cX = base.B2i32(q == fG)
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto S
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if cX != 0 {
		goto aW
	}
	if cl|(base.B2i32(T == ff)|base.B2i32(T == fe)) != 0 {
		c2 = cl
		goto T
	}
	c0 = 0
	c1 = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if c0 <= c1 {
		c2 = c1
		goto T
	}
	y = 249
	z = c0
	goto a
U:
	if 1073741823 < bt {
		aS = aP
		c = aQ
		aq = aR
		goto z
	}
	ck = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		aS = aP
		c = aQ
		aq = aR
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = aP
	c = aQ
	aq = aR
	goto z
aO:
	aM = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aM != 0 {
		goto aX
	}
	aN = 0
	a6 = aN
	a7 = k
	a8 = aN
	a9 = 246
	ba = aN
	bb = aN
	goto aM
aP:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	ci = 0
	bt = ch
	aP = ci
	aQ = k
	aR = ci
	goto U
aX:
	fc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fc)+112))
	if cj == 0 {
		aO = 0
		L = k
		N = aO
		O = aO
		t = aM
		P = 246
		Q = aO
		R = aO
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = fd
	aP = -1
	aQ = aM
	aR = cj
	goto U
e:
	Z = ak
	aa = d
	G = x
	ab = e
	ac = a3
	ad = 0
	goto g
V:
	gM = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	gN = m.G1
	gO = m.G15
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, gN+65850, b)
	a = m.M
	ak = i
	goto e
W:
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		ag = a5
		ah = d
		ai = b
		ap = j
		goto t
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		ag = a5
		ah = d
		ai = b
		ap = j
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ag = a5
	ah = d
	ai = b
	ap = j
	goto t
aY:
	ea = 0
	eb = m.Env.PyObject_Call(m, e, s, ea)
	a = m.M
	if eb != 0 {
		a5 = eb
		goto W
	}
	H = e
	I = 257
	J = s
	K = ea
	goto b
aZ:
	bI = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, e, s, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		a5 = d9
		goto W
	}
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		H = e
		I = bH
		J = s
		K = bI
		goto b
	}
	gJ = m.G1
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetString(m, gL, gJ+51519)
	a = m.M
	H = e
	I = bH
	J = s
	K = bI
	goto b
d:
	H = W
	I = X
	J = Y
	K = 0
	goto b
a0:
	gw = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[75])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dO == 0 {
		goto a1
	}
	gy = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, d, dN)
	a = m.M
	V = gy
a2:
	if V == 0 {
		ak = i
		goto e
	}
	dP = m.Env.PyObject_Size(m, V)
	a = m.M
	if dP == -1 {
		Z = i
		aa = d
		G = x
		ab = e
		ac = a3
		ad = V
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto Y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dS)+56))
	if bF == 0 {
		goto V
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if gA == 0 {
		goto V
	}
	aB = m.Env.PyLong_FromSsize_t(m, dP)
	a = m.M
	if aB == 0 {
		ak = i
		goto e
	}
	dT = m.G5
	aC = m.Env.PySlice_New(m, aB, dT, dT)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dU {
		goto Z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dV
	if dV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Z:
	if aC == 0 {
		ak = i
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	n = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, i, aC)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	if n == 0 {
		ak = i
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	gC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gD = m.G13
	if gC != gD {
		goto a3
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d0 <= 1073741823 {
		goto a4
	}
	F = n
B:
	s = m.Env.PyNumber_Add(m, x, F)
	a = m.M
	if s == 0 {
		ak = F
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d4 {
		goto ac
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d5
	if d5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ad
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	if d8 == 0 {
		goto aY
	}
	bH = 257
	gG = m.G1
	gH = m.Env.Py_EnterRecursiveCall(m, gG+12782)
	a = m.M
	if gH == 0 {
		goto aZ
	}
	W = e
	X = bH
	Y = s
	goto d
ae:
	dM = 0
	Z = dM
	aa = d
	G = dJ
	ab = dK
	ac = dL
	ad = dM
	goto g
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	gn = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[76])))
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dG == 0 {
		goto a5
	}
	gq = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, f, dF)
	a = m.M
	e = gq
a6:
	if e != 0 {
		goto a7
	}
	bQ = d
	bR = 257
	goto G
a8:
	H = c
	I = 254
	J = g
	K = 0
	goto b
l:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	fn = m.G1
	cu = 256
	aU = m.Env.PyObject_Repr(m, f)
	a = m.M
	if aU == 0 {
		aj = cu
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[77])))
	fp = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fq = m.G27
	if fp == fq {
		p = aU
		goto a9
	}
	cv = Fn4064(m, aU, fo)
	a = m.M
	if cv == 0 {
		aj = cu
		goto f
	}
	p = cv
a9:
	fr = m.G1
	cw = 0
	by = 256
	aV = m.Env.PyObject_Repr(m, u)
	a = m.M
	if aV != 0 {
		goto ba
	}
	al = p
	am = l
	an = by
	ao = cw
	goto x
aQ:
	cq = m.T0[aq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cq != 0 {
		d = cq
		bz = B
		goto aS
	}
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto l
	}
	fk = m.G25
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn3958(m, cr, fl)
	a = m.M
	if fm != 0 {
		goto bb
	}
	aT = 0
	L = aT
	N = l
	O = aT
	t = c
	P = 246
	Q = aT
	R = aT
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cp + 1
	bx = bw
	goto P
aR:
	if cm <= B {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+16+B<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < co {
		bx = bv
		goto P
	}
	cp = co
	bw = bv
	goto O
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
f:
	bQ = l
	bR = aj
	goto G
ba:
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[77])))
	ft = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fu = m.G27
	if ft == fu {
		C = aV
		goto ah
	}
	cx = Fn4064(m, aV, fs)
	a = m.M
	if cx != 0 {
		C = cx
		goto ah
	}
	al = p
	am = l
	an = by
	ao = cw
	goto x
ah:
	cy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	fx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cB = 25
	cC = 31
	cD = 2
	cE = 7
	ar = Fn4076(m, b+96, 4, fx+fy+28, cA<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cA)>>(uint(cD)%32))&cE|(cz<<(uint(cB)%32)>>(uint(cC)%32)+int32(uint32(cz)>>(uint(cD)%32))&cE))
	a = m.M
	if ar == 0 {
		al = p
		am = l
		an = by
		ao = C
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto ai
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	fz = m.G9
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	as = Fn3935(m, fA, b+92, -2147483647, cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ak:
	aW = 256
	if as == 0 {
		aj = aW
		goto f
	}
	cM = 0
	Fn3969(m, as, cM, cM)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		aj = aW
		goto f
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		aj = aW
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aj = aW
	goto f
aU:
	cV = 0
	cW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cW < cV {
		ej = q
		ek = cU
		el = cV
		goto K
	}
	cX = cW
	goto aV
T:
	if c2 != 0 {
		goto bc
	}
	fH = m.G1
	v = 250
	aX = m.Env.PyObject_Repr(m, f)
	a = m.M
	if aX == 0 {
		W = c
		X = v
		Y = g
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[77])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fK = m.G27
	if fJ == fK {
		r = aX
		goto bd
	}
	c3 = Fn4064(m, aX, fI)
	a = m.M
	if c3 == 0 {
		W = c
		X = v
		Y = g
		goto d
	}
	r = c3
bd:
	fL = m.G1
	aY = m.Env.PyObject_Repr(m, u)
	a = m.M
	if aY == 0 {
		H = c
		I = v
		J = g
		K = r
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[77])))
	fN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fO = m.G27
	if fN == fO {
		D = aY
		goto be
	}
	c4 = Fn4064(m, aY, fM)
	a = m.M
	if c4 == 0 {
		H = c
		I = v
		J = g
		K = r
		goto b
	}
	D = c4
be:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	fR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c7 = 25
	c8 = 31
	c9 = 2
	da = 7
	at = Fn4076(m, b+96, 3, fR+fS+26, c6<<(uint(c7)%32)>>(uint(c8)%32)+int32(uint32(c6)>>(uint(c9)%32))&da|(c5<<(uint(c7)%32)>>(uint(c8)%32)+int32(uint32(c5)>>(uint(c9)%32))&da))
	a = m.M
	if at != 0 {
		goto bf
	}
	L = 0
	N = d
	O = D
	t = c
	P = v
	Q = g
	R = r
	goto c
bc:
	fV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[81])))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dk == 0 {
		goto bg
	}
	fX = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, d, dj)
	a = m.M
	h = fX
bh:
	bB = 251
	if h == 0 {
		W = c
		X = bB
		Y = g
		goto d
	}
	fZ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[82])))
	f0 = m.G5
	if aw != f0 {
		goto bi
	}
	f1 = m.G5
	if h != f1 {
		goto m
	}
	ax = 1
n:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	if ax == 0 {
		goto bj
	}
	gb = m.G1
	dr = 252
	aZ = m.Env.PyObject_Repr(m, u)
	a = m.M
	if aZ == 0 {
		W = c
		X = dr
		Y = g
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[77])))
	gd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ge = m.G27
	if gd == ge {
		E = aZ
		goto bk
	}
	ds = Fn4064(m, aZ, gc)
	a = m.M
	if ds == 0 {
		W = c
		X = dr
		Y = g
		goto d
	}
	E = ds
bk:
	dt = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	gh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	du = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ay = Fn4076(m, b+96, 3, gh+33, du<<25>>31+int32(uint32(du)>>2)&7)
	a = m.M
	if ay != 0 {
		goto bl
	}
	dJ = E
	dK = c
	dL = 252
	goto ae
bf:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fT = m.G9
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	au = Fn3935(m, fU, b+92, -2147483647, bA)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if au == 0 {
		y = v
		z = bA
		goto a
	}
	av = 0
	Fn3969(m, au, av, av)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		y = v
		z = av
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		y = v
		z = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	y = v
	z = av
	goto a
bg:
	fY = m.Env.PyObject_GetAttr(m, d, dj)
	a = m.M
	h = fY
	goto bh
bm:
	ga = m.Env.PyUnicode_Equal(m, h, aw)
	a = m.M
	ax = base.B2i32(ga != 0)
	goto n
m:
	w = m.Env.PyObject_RichCompare(m, h, aw, int32(2))
	a = m.M
	if w != 0 {
		goto bn
	}
	dl = 0
	L = h
	N = d
	O = dl
	t = c
	P = bB
	Q = g
	R = dl
	goto c
bi:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f2 = m.G10
	if bC == f2 {
		goto m
	}
	f3 = m.G26
	if bC != f3 {
		goto bo
	}
	if h != aw {
		goto m
	}
	ax = 1
	goto n
bo:
	f4 = m.G27
	if bC != f4 {
		goto m
	}
	if h != aw {
		goto bm
	}
	ax = 1
	goto n
bn:
	f5 = m.G18
	if w == f5 {
		goto ap
	}
	f6 = m.G17
	if w == f6 {
		goto ap
	}
	f7 = m.G5
	if w != f7 {
		goto bp
	}
ap:
	f8 = m.G18
	bD = base.B2i32(w == f8)
bq:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	do = 0
	if bD < do {
		ej = h
		ek = bB
		el = do
		goto K
	}
	ax = bD
	goto n
bp:
	f9 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bD = f9
	goto bq
bj:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gk = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[82])))
	if dB <= a1 {
		goto ar
	}
	if a1 <= dB>>1 {
		goto ar
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a1 + 1
	gl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gl+a1<<2))) = a2
	B = bz
	l = d
	goto N
bl:
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	gi = m.G9
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	az = Fn3935(m, gj, b+92, -2147483647, bE)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	a0 = 252
	if az == 0 {
		y = a0
		z = bE
		goto a
	}
	aA = 0
	Fn3969(m, az, aA, aA)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dz {
		y = a0
		z = aA
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dA
	if dA != 0 {
		y = a0
		z = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	y = a0
	z = aA
	goto a
ar:
	gm = m.Env.PyList_Append(m, j, a2)
	a = m.M
	if gm != -1 {
		B = bz
		l = d
		goto N
	}
	goto a8
a5:
	gr = m.Env.PyObject_GetAttr(m, f, dF)
	a = m.M
	e = gr
	goto a6
a7:
	x = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if x == 0 {
		H = e
		I = 257
		J = g
		K = 0
		goto b
	}
	gs = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[75])))
	gt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dI == 0 {
		goto bs
	}
	gu = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, f, dH)
	a = m.M
	i = gu
bt:
	a3 = 257
	if i != 0 {
		goto a0
	}
	dJ = x
	dK = e
	dL = a3
	goto ae
bs:
	gv = m.Env.PyObject_GetAttr(m, f, dH)
	a = m.M
	i = gv
	goto bt
a1:
	gz = m.Env.PyObject_GetAttr(m, d, dN)
	a = m.M
	V = gz
	goto a2
au:
	if 1073741823 < bG {
		F = a4
		goto B
	}
	d3 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		F = a4
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = a4
	goto B
a3:
	d2 = m.Env.PySequence_Tuple(m, n)
	a = m.M
	if d2 != 0 {
		goto bu
	}
	Z = 0
	aa = d
	G = x
	ab = e
	ac = a3
	ad = n
	goto g
a4:
	d1 = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	bG = d1
	a4 = n
	goto au
bu:
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = gE
	a4 = d2
	goto au
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, eb, b, aE, aF, aG, be, ec, ed, bf, ee, bg, ef, bh, h, eg int32
	var ac, d, bi, aH, bj, aI, aJ, eh, aK, ei, ej, ek, el, ad, em, en int32
	var eo, ae, ep, eq, er, bk, bl, es, aL, et, K, bm, bn, eu, ev, ew int32
	var ex, ey, bo, f, ez, bp, eA, bq, eB, eC, i, af, br, eD, eE, aM int32
	var aN, bs, bt, bu, bv, bw, C, L, bx, by, bz, bA, bB, bC, eF, eG int32
	var eH, aO, ag, bD, D, bE, eI, aP, eJ, N, bF, bG, eK, eL, eM, bH int32
	var j, eN, eO, aQ, aR, bI, bJ, bK, bL, bM, O, bN, E, s, bO, bP int32
	var bQ, bR, eP, bS, eQ, eR, P, Q, bT, bU, aS, aT, bV, bW, ah, p int32
	var t, ai, bX, bY, bZ, b0, b1, b2, b3, u, b4, eS, aU, eT, R, b5 int32
	var b6, eU, eV, eW, b7, k, eX, eY, aV, aW, b8, b9, ca, cb, v, F int32
	var cc, cd, eZ, e0, w, ce, e, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, e1, e2, cr, e3, aX, e4, S, cs, ct, e5, e6, e7, cu int32
	var l, e8, e9, aY, aZ, cv, cw, cx, cy, cz, T, G, cA, c, cB, cC int32
	var cD, cE, cF, fa, a0, fb, U, cG, cH, fc, fd, fe, cI, q, cJ, aj int32
	var cK, cL, ff, a1, fg, V, cM, cN, fh, fi, fj, cO, g, fk, cP, fl int32
	var cQ, fm, fn, H, fo, fp, a2, a3, cR, cS, cT, cU, I, cV, W, cW int32
	var ak, cX, cY, cZ, c0, c1, c2, c3, c4, n, r, c5, fq, a4, fr, X int32
	var c6, c7, fs, ft, fu, c8, c9, da, db, fv, o, fw, fx, a5, a6, dc int32
	var dd, de, df, J, dg, x, dh, fy, y, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, Y, a7, a8, a9, ba, dt, du, al, am, an, ao, dv int32
	var dw, ap, aq, ar, dx, dy, dz, z, A, B, dA, dB, dC, dD, as, Z int32
	var dE, dF, dG, dH, bb, dI, dJ, dK, dL, aa, at, dM, dN, au, dO, dP int32
	var av, dQ, dR, aw, dS, dT, ax, dU, dV, ay, dW, dX, bc, dY, fz, fA int32
	var fB, fC, fD, az, dZ, d0, aA, d1, d2, aB, d3, d4, aC, d5, d6, aD int32
	var d7, d8, d9, ab int32
	var ea, fE, fF, fG int64
	_, _, _, _ = el, eo, er, fD
	bd = 0
	eb = m.G0
	b = eb - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ea
	aE = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fG
	if l3 == bd {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto b
	}
	if aF == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 125320
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ad+124861, b+16)
	a = m.M
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto h
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto i
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d5 {
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6
	if d6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d7 {
		goto k
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d8
	if d8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
k:
	d9 = m.G1
	Fn5020(m, d9+69841, 230, d9+1555)
	a = m.M
	ab = 0
d:
	m.G0 = b + 160
	return ab
b:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto c
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto c
l:
	dY = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(bc)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dY + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA
	fB = m.G15
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, dY+109862, b+80)
	a = m.M
	goto b
H:
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto p
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		ab = aa
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		ab = aa
		goto d
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = aa
	goto d
J:
	aa = 0
	at = dL
	goto H
K:
	dK = m.G1
	Fn5020(m, dK+69841, dI, dK+1555)
	a = m.M
	dL = dJ
	goto J
q:
	dI = 252
	dJ = bb
	goto K
r:
	dI = 254
	dJ = D
	goto K
L:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	if Z == 0 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dG {
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dH
	if dH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	aa = dD
	at = D
	goto H
N:
	dD = 0
	as = dB
	Z = dC
	goto L
a:
	dA = m.G1
	Fn5020(m, dA+69841, A, dA+1555)
	a = m.M
	dB = z
	dC = B
	goto N
O:
	z = dy
	A = dz
	B = 0
	goto a
P:
	dy = u
	dz = 257
	goto O
t:
	z = e
	A = 261
	B = 0
	goto a
Q:
	z = e
	A = 262
	B = c
	goto a
u:
	z = e
	A = 263
	B = c
	goto a
e:
	dx = m.G1
	Fn5020(m, dx+69841, ap, dx+1555)
	a = m.M
	dB = aq
	dC = ar
	goto N
R:
	dv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dv {
		ap = al
		aq = am
		ar = ao
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dw
	if dw != 0 {
		ap = al
		aq = am
		ar = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ap = al
	aq = am
	ar = ao
	goto e
S:
	if Y == 0 {
		goto v
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dt {
		goto v
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = du
	if du != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	if a9 == 0 {
		ap = a7
		aq = a8
		ar = ba
		goto e
	}
	al = a7
	am = a8
	an = a9
	ao = ba
	goto R
w:
	fw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fx = m.G12
	if fw == fx {
		goto aA
	}
	J = o
	dg = b + 128 | 4
	x = 0
	dh = -2147483648
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	fy = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[89])))
	if y == 0 {
		dr = J
		ds = x
		goto aC
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < di {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = di + 1
aD:
	dj = m.Env.PyObject_Vectorcall(m, J, dg, dh, y)
	a = m.M
	if x == 0 {
		goto x
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		goto x
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dl
	if dl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto T
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	if dj != 0 {
		dD = dj
		as = n
		Z = r
		goto L
	}
	dq = 0
	dr = dq
	ds = dq
aC:
	Y = dr
	a7 = 264
	a8 = n
	a9 = ds
	ba = r
	goto S
aE:
	if 1073741823 < af {
		goto V
	}
	da = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	db = m.G1
	Fn5020(m, db+69841, 252, db+1555)
	a = m.M
	fv = m.G5
	dL = fv
	goto J
f:
	bE = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[90])))
	aP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aP, eJ)
	a = m.M
	if N == 0 {
		goto aF
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		j = N
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bF + 1
	j = N
W:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eO = m.G12
	if eN == eO {
		goto aG
	}
	bM = -2147483646
	O = j
	bN = b + 132
	E = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	s = Fn5014(m, O, bN, bM)
	a = m.M
	if E == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto X
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if s == 0 {
		goto r
	}
	eP = m.G5
	if d == eP {
		u = s
		goto Y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bS + 1
aI:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G12
	if eQ == eR {
		goto aJ
	}
	ah = b + 132
	p = 0
	t = d
	ai = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	bX = Fn5014(m, t, ah, ai)
	a = m.M
	if p == 0 {
		goto A
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto A
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto Z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if bX != 0 {
		goto aK
	}
	dy = s
	dz = 256
	goto O
aa:
	if 1073741823 < aO {
		D = ag
		goto f
	}
	bD = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		D = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = ag
	goto f
aL:
	bl = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[90])))
	aL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[92])))
	et = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, es, aL, et)
	a = m.M
	if K == 0 {
		goto aM
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		f = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bm + 1
	f = K
ab:
	ez = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[93])))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bq == 0 {
		goto aN
	}
	eB = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, f, bp)
	a = m.M
	i = eB
aO:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto aE
	}
	if 1073741823 < af {
		goto ac
	}
	br = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eE = m.G12
	if eD == eE {
		goto aP
	}
	bw = b + 132
	C = 0
	L = i
	bx = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	by = Fn5014(m, L, bw, bx)
	a = m.M
	if C == 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto ad
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	eF = m.G5
	if by == 0 {
		bb = eF
		goto q
	}
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aO = eH
	ag = by
	goto aa
aR:
	bk = aI + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	aO = bk
	ag = h
	goto aa
aS:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 69957
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 125320
	ep = m.G15
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ae+124861, b+48)
	a = m.M
	goto b
F:
	if l2 != 1 {
		goto az
	}
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 69957
	ei = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ei
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, aK+109862, b)
	a = m.M
	goto b
G:
	ec = m.G1
	ed = Fn5123(m, l3, l1+l2<<2, b+128, b+96, l2, aF, ec+69957)
	a = m.M
	if ed < 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf != 0 {
		h = bf
		goto aT
	}
	ee = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bg {
		goto aU
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bg + 1
aU:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	h = bh
aT:
	if l2 != 0 {
		goto aV
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eg == 0 {
		goto aS
	}
aV:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac != 0 {
		goto aW
	}
	bc = b + 128 | 4
	goto l
ay:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < be {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = be + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	goto G
aW:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d == 0 {
		bc = b + 128 | 8
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		bc = b + 128 | 12
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aH {
		aI = aH
		goto aY
	}
	bj = aH + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	aI = bj
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eh = m.G5
	if h == eh {
		goto aL
	}
	if aI <= 1073741823 {
		goto aR
	}
	D = h
	goto f
aM:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aZ
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.G5
	ex = m.Env.PyErr_GivenExceptionMatches(m, bn, ev)
	a = m.M
	if ex == 0 {
		bb = ew
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	ey = m.G5
	bo = Fn5023(m, aL)
	a = m.M
	if bo == 0 {
		bb = ey
		goto q
	}
	f = bo
	goto ab
aN:
	eC = m.Env.PyObject_GetAttr(m, f, bp)
	a = m.M
	i = eC
	goto aO
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bt + 1
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto ae
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	bw = b + 128
	C = aN
	L = aM
	bx = 2
	goto aQ
aF:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto a2
	}
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bG, eL)
	a = m.M
	if eM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bH = Fn5023(m, aP)
	a = m.M
	if bH == 0 {
		goto r
	}
	j = bH
	goto W
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bJ + 1
a4:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto af
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	bM = 3
	O = aQ
	bN = b + 128
	E = aR
	goto aH
Y:
	b4 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[90])))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[94])))
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aU, eT)
	a = m.M
	if R == 0 {
		goto a5
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b5 {
		k = R
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b5 + 1
	k = R
ag:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eY = m.G12
	if eX == eY {
		goto a6
	}
	v = 0
	F = k
	cc = b + 132
	cd = -2147483647
a7:
	eZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	e0 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[95])))
	if w == 0 {
		cm = v
		cn = F
		goto a8
	}
	ce = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ce {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ce + 1
a9:
	e = m.Env.PyObject_Vectorcall(m, F, cc, cd, w)
	a = m.M
	if v == 0 {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto ah
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto ai
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if e != 0 {
		goto ba
	}
	cl = 0
	cm = cl
	cn = cl
a8:
	Y = cm
	a7 = 257
	a8 = u
	a9 = cn
	ba = 0
	goto S
aJ:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT + 1
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
bc:
	aS = 2
	aT = b + 128
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		ah = aT
		p = Q
		t = P
		ai = aS
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		ah = aT
		p = Q
		t = P
		ai = aS
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = aT
	p = Q
	t = P
	ai = aS
	goto z
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aj
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	u = bX
	goto Y
a5:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bd
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b6, eV)
	a = m.M
	if eW == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	b7 = Fn5023(m, aU)
	a = m.M
	if b7 == 0 {
		goto P
	}
	k = b7
	goto ag
a6:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b8 + 1
be:
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b9 + 1
bf:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto ak
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	v = aW
	F = aV
	cc = b + 128
	cd = 2
	goto a7
ba:
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < co {
		goto al
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cp
	if cp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	cq = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+64))
	if e2 == cq {
		goto bg
	}
	n = e
	r = cq
g:
	c5 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[90])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[96])))
	fr = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fq, a4, fr)
	a = m.M
	if X == 0 {
		goto bh
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		o = X
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c6 + 1
	o = X
	goto w
bi:
	if 1073741823 < aj {
		goto am
	}
	c9 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	z = e
	A = 262
	B = c
	goto a
bg:
	cr = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[97])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aX, e4)
	a = m.M
	if S == 0 {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		l = S
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cs + 1
	l = S
an:
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e9 = m.G12
	if e8 == e9 {
		goto bk
	}
	cz = -2147483646
	T = l
	G = 0
	cA = b + 132
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	c = Fn5014(m, T, cA, cz)
	a = m.M
	if G == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	if c == 0 {
		goto t
	}
	cF = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[90])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[98])))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a0, fb)
	a = m.M
	if U == 0 {
		goto bm
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		q = U
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cG + 1
	q = U
ap:
	cJ = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cJ == -1 {
		goto bi
	}
	if 1073741823 < aj {
		goto aq
	}
	cK = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	if cJ != 0 {
		goto bn
	}
	n = e
	r = c
	goto g
bj:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bo
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, ct, e6)
	a = m.M
	if e7 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cu = Fn5023(m, aX)
	a = m.M
	if cu == 0 {
		goto t
	}
	l = cu
	goto an
bk:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cv + 1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto ar
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cz = 3
	T = aY
	G = aZ
	cA = b + 128
	goto bl
bm:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto br
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cH, fd)
	a = m.M
	if fe == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cI = Fn5023(m, a0)
	a = m.M
	if cI == 0 {
		goto Q
	}
	q = cI
	goto ap
bn:
	cL = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[90])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[94])))
	fg = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ff, a1, fg)
	a = m.M
	if V == 0 {
		goto bs
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		g = V
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cM + 1
	g = V
as:
	fk = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[99])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cQ == 0 {
		goto bt
	}
	fm = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	H = fm
bu:
	if H != 0 {
		goto bv
	}
	al = 263
	am = e
	an = g
	ao = c
	goto R
bs:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bw
	}
	fh = m.G22
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, cN, fi)
	a = m.M
	if fj == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cO = Fn5023(m, a1)
	a = m.M
	if cO == 0 {
		goto u
	}
	g = cO
	goto as
bt:
	fn = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	H = fn
	goto bu
bv:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = m.G12
	if fo == fp {
		goto bx
	}
	I = 0
	cV = b + 132
	W = g
	cW = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	ak = Fn5014(m, W, cV, cW)
	a = m.M
	if I == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto at
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	if c0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c1 {
		goto au
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c2
	if c2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	if ak == 0 {
		goto u
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		n = ak
		r = c
		goto g
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		n = ak
		r = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = ak
	r = c
	goto g
bx:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cR + 1
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cS {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cS + 1
bA:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto av
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	I = a3
	cV = b + 128
	W = a2
	cW = 2
	goto by
bh:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto aw
	}
	fs = m.G22
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_GivenExceptionMatches(m, c7, ft)
	a = m.M
	if fu != 0 {
		goto bB
	}
	z = n
	A = 264
	B = r
	goto a
aw:
	c8 = Fn5023(m, a4)
	a = m.M
	if c8 != 0 {
		o = c8
		goto w
	}
	z = n
	A = 264
	B = r
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dc {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dc + 1
bC:
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dd + 1
bD:
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto ax
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	J = a5
	dg = b + 128
	x = a6
	dh = 1
	goto aB
}
func Fn6101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, a, d int32
	c = m.Env.PyDict_GetItemWithError(m, l0, l1)
	b = m.M
	if c != 0 {
		a = c
		goto a
	}
	e = m.G5
	f = m.Env.PyErr_Occurred(m)
	b = m.M
	if f == 0 {
		a = e
		goto a
	}
	return 0
a:
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
b:
	return a
}
func Fn7329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, ee, b, ef, bf, bg, bQ, eg, eh, N, aL, ei, ej, ek, aM, bR int32
	var r, bS, el, bh, em, ai, bT, aN, en, eo, ep, bU, bV, bW, eq, er int32
	var es, bX, u, et, eu, bi, bj, bY, bZ, b0, b1, ae, aj, b2, b3, f int32
	var b4, b5, b6, b7, ev, ew, ex, ey, b8, b9, bk, ca, cb, O, cc, cd int32
	var d, ez, ce, eA, cf, eB, eC, aO, cg, eD, eE, bl, ch, eF, eG, aP int32
	var eH, ci, eI, cj, eJ, c, ck, eK, bm, eL, ak, cl, cm, eM, eN, eO int32
	var cn, v, eP, co, eQ, cp, eR, eS, y, cq, cr, cs, eT, eU, w, ct int32
	var eV, eW, eX, eY, eZ, bn, cu, cv, bo, cw, cx, af, e0, cy, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, aQ, fc, cz, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, aR, i, fo, cA, fp, cB, fq, fr, g int32
	var cC, al, cD, cE, cF, cG, bp, fs, cH, cI, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, aS, fE, bq, aT, cJ, o, fF, fG, br, j, bs int32
	var fH, cK, cL, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, aU, fT int32
	var bt, aV, cM, s, cN, fU, fV, cO, fW, fX, fY, aW, cP, bu, bv, bw int32
	var cQ, aX, cR, cS, cT, cU, cV, cW, k, fZ, cX, f0, cY, f1, f2, h int32
	var bx, by, f3, cZ, c0, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var aY, c1, c2, c3, c4, gf, aZ, bz, c5, p, gg, gh, bA, l, bB, gi int32
	var c6, c7, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, a0, gv, bC int32
	var a1, c8, t, c9, gw, gx, da, gy, gz, gA, a2, db, bD, bE, bF, dc int32
	var a3, dd, de, df, dg, dh, di, dj, dk, e, dl, gB, bG, gC, am, dm int32
	var dn, gD, gE, gF, do, q, dp, gG, bH, gH, an, dq, dr, gI, gJ, gK int32
	var ds, x, gL, gM, bI, bJ, dt, du, dv, dw, ag, ao, dx, dy, ap, dz int32
	var dA, dB, dC, gN, gO, bK, bL, dD, dE, dF, dG, aq, dH, ah, dI, n int32
	var dJ, dK, dL, dM, dN, dO, bM, gP, dP, dQ, gQ, gR, gS, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, a4, g1, a5, bN, dR, z, a6, dS, dT, A, B int32
	var C, D, E, dU, dV, ar, as, at, au, av, aw, F, G, H, I, J int32
	var K, dW, dX, ax, ay, az, aA, aB, bO, a7, a8, a9, ba, bb, bc, dY int32
	var dZ, aC, aD, aE, aF, aG, P, Q, R, S, T, d0, d1, aH, aI, bd int32
	var aJ, d2, d3, U, V, W, d4, X, Y, Z, aa, d5, d6, ab, ac, ad int32
	var d7, d8, d9, ea, L, be, eb, ec, ed, aK int32
	var g2 int64
	_, _ = ek, ep
	bP = 0
	ee = m.G0
	b = ee - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	ef = m.G1
	g2 = *(*int64)(unsafe.Add(a, uint32(ef)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g2
	if l3 == bP {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto b
	}
	if bf == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 57667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 125320
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aN+124861, b)
	a = m.M
b:
	ed = m.G1
	Fn7263(m, ed+57637, 115, ed+2193)
	a = m.M
	aK = 0
i:
	m.G0 = b + 96
	return aK
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == 0 {
		aK = L
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eb {
		aK = L
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ec
	if ec != 0 {
		aK = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aK = L
	goto i
j:
	if ab == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	if ad == 0 {
		L = ac
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d9 {
		L = ac
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ea
	if ea != 0 {
		L = ac
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = ac
	goto d
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		ab = X
		ac = Z
		ad = aa
		goto j
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		ab = X
		ac = Z
		ad = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ab = X
	ac = Z
	ad = aa
	goto j
a:
	d4 = m.G1
	Fn7263(m, d4+57637, U, d4+2193)
	a = m.M
	X = V
	Y = d
	Z = 0
	aa = W
	goto e
F:
	U = 123
	V = c
	W = 0
	goto a
k:
	d2 = m.G1
	Fn7263(m, d2+57637, bd, d2+2193)
	a = m.M
	d3 = 0
	if aI != 0 {
		X = aH
		Y = aI
		Z = d3
		aa = aJ
		goto e
	}
	ab = aH
	ac = d3
	ad = aJ
	goto j
f:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		aH = Q
		aI = R
		bd = S
		aJ = T
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		aH = Q
		aI = R
		bd = S
		aJ = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aH = Q
	aI = R
	bd = S
	aJ = T
	goto k
l:
	if aC == 0 {
		aH = aD
		aI = aE
		bd = aF
		aJ = aG
		goto k
	}
	P = aC
	Q = aD
	R = aE
	S = aF
	T = aG
	goto f
G:
	dY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dY {
		aC = a7
		aD = a8
		aE = ba
		aF = bb
		aG = bc
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dZ
	if dZ != 0 {
		aC = a7
		aD = a8
		aE = ba
		aF = bb
		aG = bc
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aC = a7
	aD = a8
	aE = ba
	aF = bb
	aG = bc
	goto l
m:
	bO = 0
	if az == bO {
		aC = ax
		aD = ay
		aE = aA
		aF = aB
		aG = bO
		goto l
	}
	a7 = ax
	a8 = ay
	a9 = az
	ba = aA
	bb = aB
	bc = bO
	goto G
c:
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dW {
		ax = F
		ay = H
		az = I
		aA = J
		aB = K
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dX
	if dX != 0 {
		ax = F
		ay = H
		az = I
		aA = J
		aB = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ax = F
	ay = H
	az = I
	aA = J
	aB = K
	goto m
n:
	if as == 0 {
		ax = ar
		ay = at
		az = au
		aA = av
		aB = aw
		goto m
	}
	F = ar
	G = as
	H = at
	I = au
	J = av
	K = aw
	goto c
H:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb != 0 {
		goto aw
	}
	if 1073741823 < O {
		goto I
	}
	cc = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		d = r
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cd + 1
	d = r
J:
	ez = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[103])))
	eA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cf == 0 {
		goto ax
	}
	eB = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, r, ce)
	a = m.M
	aO = eB
ay:
	if aO != 0 {
		goto az
	}
	cg = 0
	U = 119
	V = cg
	W = cg
	goto a
q:
	ca = m.G1
	Fn7263(m, ca+57637, 117, ca+2193)
	a = m.M
	L = 0
	goto d
r:
	et = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eu = m.G12
	if et == eu {
		goto aA
	}
	ae = 0
	aj = u
	b2 = b + 68
	b3 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	f = Fn7260(m, aj, b2, b3)
	a = m.M
	if ae == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if f == 0 {
		goto q
	}
	ev = m.G18
	if f == ev {
		goto L
	}
	ew = m.G17
	if f == ew {
		goto L
	}
	ex = m.G5
	if f != ex {
		goto aC
	}
L:
	ey = m.G18
	cb = base.B2i32(f == ey)
	goto H
aD:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto aE
	}
	eq = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bW, er)
	a = m.M
	if es == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bX = Fn7265(m, bh)
	a = m.M
	if bX == 0 {
		goto q
	}
	u = bX
	goto r
aF:
	if N == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
t:
	bS = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101])))
	bh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[102])))
	em = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, el, bh, em)
	a = m.M
	if ai == 0 {
		goto aD
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bT {
		u = ai
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bT + 1
	u = ai
	goto r
D:
	if l2 != 1 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	r = aM
	goto t
E:
	eg = m.G1
	eh = Fn7309(m, l3, l1+l2<<2, b+64, b+52, l2, bf, eg+57667)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eh < 0 {
		goto aF
	}
	if l2 != 0 {
		r = N
		goto t
	}
	if N != 0 {
		r = N
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 57667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 125320
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, aL+124861, b+32)
	a = m.M
	goto b
au:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bQ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	goto E
aA:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bY {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bY + 1
aI:
	bZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bZ + 1
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	ae = bj
	aj = bi
	b2 = b + 64
	b3 = 2
	goto aB
aC:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b8 <= b9 {
		cb = b9
		goto H
	}
	bk = 0
	ar = bk
	as = f
	at = bk
	au = bk
	av = b8
	aw = 117
	goto n
aw:
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	if O == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	d = f
	goto J
ax:
	eC = m.Env.PyObject_GetAttr(m, r, ce)
	a = m.M
	aO = eC
	goto ay
az:
	eD = m.G5
	if aO != eD {
		c = aO
		goto v
	}
	eE = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[104])))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		aP = bl
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[104])))
	aP = eG
aK:
	eH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ci {
		c = aP
		goto v
	}
	eI = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = cj
	if cj != 0 {
		c = aP
		goto v
	}
	eJ = m.G5
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	c = aP
v:
	ck = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[101])))
	bm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[105])))
	eL = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eK, bm, eL)
	a = m.M
	if ak == 0 {
		goto aL
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		v = ak
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl + 1
	v = ak
N:
	eP = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[106])))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cp == 0 {
		goto aM
	}
	eR = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, v, co)
	a = m.M
	y = eR
aN:
	if y != 0 {
		goto aO
	}
	cD = 0
	cE = v
	cF = 123
aP:
	cG = 0
	A = cD
	B = cE
	C = cG
	D = cG
	E = cF
g:
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dU {
		ar = A
		as = C
		at = c
		au = D
		av = d
		aw = E
		goto n
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dV
	if dV != 0 {
		ar = A
		as = C
		at = c
		au = D
		av = d
		aw = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ar = A
	as = C
	at = c
	au = D
	av = d
	aw = E
	goto n
aL:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto aQ
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cm, eN)
	a = m.M
	if eO == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cn = Fn7265(m, bm)
	a = m.M
	if cn == 0 {
		goto F
	}
	v = cn
	goto N
aM:
	eS = m.Env.PyObject_GetAttr(m, v, co)
	a = m.M
	y = eS
	goto aN
h:
	dl = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[101])))
	bG = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[107])))
	gC = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bG, gC)
	a = m.M
	if am == 0 {
		goto aR
	}
	dm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dm {
		q = am
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dm + 1
	q = am
O:
	dp = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[101])))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[108])))
	gH = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bH, gH)
	a = m.M
	if an == 0 {
		goto aS
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		x = an
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
	x = an
P:
	gL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gM = m.G12
	if gL == gM {
		goto aT
	}
	ag = 0
	ao = x
	dx = b + 60
	dy = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ap = Fn7260(m, ao, dx, dy)
	a = m.M
	if ag == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dz {
		goto w
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dA
	if dA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	dB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	if ap != 0 {
		goto aV
	}
	P = q
	Q = c
	R = d
	S = 128
	T = e
	goto f
R:
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	e = dj
	goto h
o:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	l = Fn7260(m, gh, b+68, -2147483647)
	a = m.M
	if l == bA {
		F = p
		G = k
		H = c
		I = bA
		J = d
		K = bx
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gi = m.G27
	if bB != gi {
		goto aW
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c6 <= 1073741823 {
		goto aX
	}
	t = l
x:
	c9 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	da = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	gy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a2 = 2
	db = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bD = 25
	bE = 31
	bF = 7
	dc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a3 = Fn7311(m, b+64, 5, gy+gz+gA+a2, db<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(db)>>(uint(a2)%32))&bF|(da<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(da)>>(uint(a2)%32))&bF)|(dc<<(uint(bD)%32)>>(uint(bE)%32)+int32(uint32(dc)>>(uint(a2)%32))&bF))
	a = m.M
	if a3 != 0 {
		goto aY
	}
	F = p
	G = k
	H = c
	I = t
	J = d
	K = bx
	goto c
S:
	if 1073741823 < bz {
		p = aZ
		goto o
	}
	c5 = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	if c5 != 0 {
		p = aZ
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = aZ
	goto o
aZ:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = aY
	bz = gf
	goto S
T:
	A = c1
	B = c2
	C = c3
	D = 0
	E = c4
	goto g
y:
	fZ = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[112])))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cY == 0 {
		goto a0
	}
	f1 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, d, cX)
	a = m.M
	h = f1
a1:
	bx = 124
	if h != 0 {
		goto a2
	}
	F = bo
	G = k
	H = c
	I = 0
	J = d
	K = bx
	goto c
a3:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fs = m.G27
	if bp != fs {
		goto a4
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto a5
	}
	o = g
z:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	j = Fn7260(m, fG, b+68, -2147483647)
	a = m.M
	if j != 0 {
		goto a6
	}
	c1 = o
	c2 = i
	c3 = br
	c4 = al
	goto T
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto U
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cs = 123
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[113])))
	w = m.Env.PyObject_RichCompare(m, y, eU, int32(5))
	a = m.M
	if w == 0 {
		ct = 0
		F = ct
		G = y
		H = c
		I = ct
		J = d
		K = cs
		goto c
	}
	eV = m.G18
	if w == eV {
		goto V
	}
	eW = m.G17
	if w == eW {
		goto V
	}
	eX = m.G5
	if w != eX {
		goto a7
	}
V:
	eY = m.G18
	bn = base.B2i32(w == eY)
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto W
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bo = 0
	if bo <= bn {
		goto a9
	}
	F = bo
	G = y
	H = c
	I = 0
	J = d
	K = cs
	goto c
a7:
	eZ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bn = eZ
	goto a8
a9:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn == 0 {
		goto ba
	}
	e0 = m.G27
	if af != e0 {
		goto bb
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		k = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
	k = c
	goto y
ba:
	fc = m.G27
	if af != fc {
		goto bc
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		i = c
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cz + 1
	i = c
Y:
	fo = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[114])))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cB == 0 {
		goto bd
	}
	fq = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	g = fq
be:
	cC = 0
	al = 126
	if g != 0 {
		goto a3
	}
	cD = cC
	cE = i
	cF = al
	goto aP
bb:
	e1 = m.G26
	if af != e1 {
		goto bf
	}
	e2 = m.G26
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+44))
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aQ = e4
Z:
	if aQ != 0 {
		k = aQ
		goto y
	}
	U = 124
	V = c
	W = 0
	goto a
bf:
	e5 = m.G10
	if af == e5 {
		e6 = m.G10
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
		e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aQ = e8
		goto Z
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[115])))
	fb = m.Env.PyObject_Format(m, c, fa)
	a = m.M
	aQ = fb
	goto Z
bc:
	fd = m.G26
	if af != fd {
		goto bg
	}
	fe = m.G26
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aR = fg
aa:
	if aR != 0 {
		i = aR
		goto Y
	}
	U = 126
	V = c
	W = 0
	goto a
bg:
	fh = m.G10
	if af == fh {
		fi = m.G10
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aR = fk
		goto aa
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[115])))
	fn = m.Env.PyObject_Format(m, c, fm)
	a = m.M
	aR = fn
	goto aa
bd:
	fr = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	g = fr
	goto be
ab:
	if 1073741823 < bq {
		o = aT
		goto z
	}
	cJ = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		o = aT
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = aT
	goto z
a4:
	ft = m.G26
	if bp != ft {
		goto bh
	}
	fu = m.G26
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aS = fw
ac:
	if aS != 0 {
		goto bi
	}
	A = cC
	B = i
	C = 0
	D = g
	E = al
	goto g
a5:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	bq = cI
	aT = g
	goto ab
bh:
	fx = m.G10
	if bp == fx {
		fy = m.G10
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aS = fA
		goto ac
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[115])))
	fD = m.Env.PyObject_Format(m, g, fC)
	a = m.M
	aS = fD
	goto ac
bi:
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = fE
	aT = aS
	goto ab
a6:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fH = m.G27
	if bs != fH {
		goto bj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if cK <= 1073741823 {
		goto bk
	}
	s = j
A:
	cN = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = 2
	cP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bu = 25
	bv = 31
	bw = 7
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = Fn7311(m, b+64, 5, fW+fX+fY+aW, cP<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(cP)>>(uint(aW)%32))&bw|(cO<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(cO)>>(uint(aW)%32))&bw)|(cQ<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(cQ)>>(uint(aW)%32))&bw))
	a = m.M
	if aX != 0 {
		goto bl
	}
	A = o
	B = i
	C = s
	D = 0
	E = al
	goto g
ad:
	if 1073741823 < bt {
		s = aV
		goto A
	}
	cM = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		s = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = aV
	goto A
bj:
	fI = m.G26
	if bs != fI {
		goto bm
	}
	fJ = m.G26
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
	fL = m.T0[fK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aU = fL
ae:
	if aU != 0 {
		goto bn
	}
	A = o
	B = i
	C = br
	D = j
	E = al
	goto g
bk:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	bt = cL
	aV = j
	goto ad
bm:
	fM = m.G10
	if bs == fM {
		fN = m.G10
		fO = *(*int32)(unsafe.Add(a, uint32(fN)+44))
		fP = m.T0[fO].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aU = fP
		goto ae
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[115])))
	fS = m.Env.PyObject_Format(m, j, fR)
	a = m.M
	aU = fS
	goto ae
bn:
	fT = *(*int32)(unsafe.Add(a, uint32(j)))
	bt = fT
	aV = aU
	goto ad
bl:
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		e = aX
		goto h
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cW
	if cW != 0 {
		e = aX
		goto h
	}
	dj = aX
	dk = s
	goto R
a0:
	f2 = m.Env.PyObject_GetAttr(m, d, cX)
	a = m.M
	h = f2
	goto a1
a2:
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f3 = m.G27
	if by != f3 {
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cZ <= 1073741823 {
		goto bp
	}
	p = h
	goto o
bo:
	f4 = m.G26
	if by != f4 {
		goto bq
	}
	f5 = m.G26
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
	f7 = m.T0[f6].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aY = f7
ah:
	if aY != 0 {
		goto aZ
	}
	c1 = 0
	c2 = h
	c3 = k
	c4 = 124
	goto T
bp:
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	aZ = h
	bz = c0
	goto S
bq:
	f8 = m.G10
	if by == f8 {
		f9 = m.G10
		ga = *(*int32)(unsafe.Add(a, uint32(f9)+44))
		gb = m.T0[ga].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aY = gb
		goto ah
	}
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[115])))
	ge = m.Env.PyObject_Format(m, h, gd)
	a = m.M
	aY = ge
	goto ah
ai:
	if 1073741823 < bC {
		t = a1
		goto x
	}
	c8 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		t = a1
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = a1
	goto x
aW:
	gj = m.G26
	if bB != gj {
		goto br
	}
	gk = m.G26
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
	gm = m.T0[gl].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a0 = gm
aj:
	if a0 != 0 {
		goto bs
	}
	A = p
	B = l
	C = k
	D = 0
	E = 124
	goto g
aX:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	bC = c7
	a1 = l
	goto ai
br:
	gn = m.G10
	if bB == gn {
		gp = m.G10
		gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
		gr = m.T0[gq].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		a0 = gr
		goto aj
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[115])))
	gu = m.Env.PyObject_Format(m, l, gt)
	a = m.M
	a0 = gu
	goto aj
bs:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	bC = gv
	a1 = a0
	goto ai
aY:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	dh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dh {
		e = a3
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = di
	if di != 0 {
		e = a3
		goto h
	}
	dj = a3
	dk = t
	goto R
aR:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto am
	}
	gD = m.G22
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, dn, gE)
	a = m.M
	if gF != 0 {
		goto bt
	}
	U = 128
	V = c
	W = e
	goto a
am:
	do = Fn7265(m, bG)
	a = m.M
	if do != 0 {
		q = do
		goto O
	}
	U = 128
	V = c
	W = e
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aS:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto an
	}
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, dr, gJ)
	a = m.M
	if gK != 0 {
		goto bu
	}
	P = q
	Q = c
	R = d
	S = 128
	T = e
	goto f
an:
	ds = Fn7265(m, bH)
	a = m.M
	if ds != 0 {
		x = ds
		goto P
	}
	P = q
	Q = c
	R = d
	S = 128
	T = e
	goto f
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dt {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dt + 1
bv:
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < du {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = du + 1
bw:
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	ag = bJ
	ao = bI
	dx = b + 56
	dy = 2
	goto aU
aV:
	gN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gO = m.G12
	if gN == gO {
		goto bx
	}
	aq = q
	dH = b + 60
	ah = 0
	dI = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	n = Fn7260(m, aq, dH, dI)
	a = m.M
	if ah == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	if n != 0 {
		goto bz
	}
	U = 128
	V = c
	W = e
	goto a
bx:
	bK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dD + 1
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dE + 1
bB:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	aq = bK
	dH = b + 56
	ah = bL
	dI = 2
	goto by
bz:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gP = m.G27
	if bM != gP {
		goto bC
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)))
	if dP <= 1073741823 {
		goto bD
	}
	z = n
C:
	a6 = m.Env.PyUnicode_Concat(m, e, z)
	a = m.M
	if a6 != 0 {
		goto bE
	}
	P = z
	Q = c
	R = d
	S = 128
	T = e
	goto f
as:
	if 1073741823 < bN {
		z = a5
		goto C
	}
	dR = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dR
	if dR != 0 {
		z = a5
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = a5
	goto C
bC:
	gQ = m.G26
	if bM != gQ {
		goto bF
	}
	gR = m.G26
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+44))
	gT = m.T0[gS].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	a4 = gT
at:
	if a4 != 0 {
		goto bG
	}
	a7 = 0
	a8 = c
	a9 = n
	ba = d
	bb = 128
	bc = e
	goto G
bD:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dQ
	a5 = n
	bN = dQ
	goto as
bF:
	gU = m.G10
	if bM == gU {
		gV = m.G10
		gW = *(*int32)(unsafe.Add(a, uint32(gV)+44))
		gX = m.T0[gW].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		a4 = gX
		goto at
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[115])))
	g0 = m.Env.PyObject_Format(m, n, gZ)
	a = m.M
	a4 = g0
	goto at
bG:
	g1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a5 = a4
	bN = g1
	goto as
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		X = c
		Y = d
		Z = a6
		aa = e
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		X = c
		Y = d
		Z = a6
		aa = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	X = c
	Y = d
	Z = a6
	aa = e
	goto e
}
func Fn8088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, eW, b, eX, a8, a9, bX, eY, eZ, s, aC, e0, e1, e2, aD, bY int32
	var i, e3, aE, e4, e5, e6, bZ, b0, b1, aF, b2, e7, b3, b4, t, e8 int32
	var e9, b5, b6, b7, b8, b9, ca, cb, cc, fa, fb, fc, fd, fe, ff, fg int32
	var j, cd, aG, ce, fh, cf, cg, u, fi, fj, ch, ci, cj, ck, fk, fl int32
	var E, fm, fn, W, cl, cm, ba, bb, cn, co, v, cp, fo, X, fp, fq int32
	var fr, fs, ft, c, cq, cr, cs, ct, cu, fu, fv, cv, cw, aH, cx, fw int32
	var bc, aI, cy, fx, cz, bd, cA, Y, aJ, cB, be, cC, cD, cE, Z, fy int32
	var fz, fA, fB, bf, cF, cG, cH, fC, fD, fE, aK, cI, aL, cJ, bg, cK int32
	var cL, cM, bh, cN, aa, ab, ac, cO, cP, e, cQ, cR, fF, fG, aM, w int32
	var cS, fH, F, fI, ad, fJ, fK, cT, cU, cV, cW, cX, cY, l, n, o int32
	var cZ, fL, bi, fM, ae, c0, c1, fN, fO, fP, c2, g, c3, fQ, bj, fR int32
	var af, c4, c5, fS, fT, fU, c6, k, c7, c8, ag, fV, fW, bk, bl, c9 int32
	var da, db, dc, G, ah, dd, de, ai, df, dg, dh, di, dj, dk, fX, fY int32
	var bm, bn, dl, dm, dn, do, H, dp, aj, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, bo, aN, bp, dA, dB, fZ, f0, f1, f2, f3, dC, aO, aP int32
	var aQ, aR, x, dD, f4, ak, f5, f6, f7, f8, f9, d, dE, dF, dG, ga int32
	var gb, dH, dI, aS, dJ, gc, bq, aT, dK, gd, dL, br, dM, al, aU, dN int32
	var dO, dP, dQ, am, ge, gf, gg, gh, bs, dR, dS, dT, gi, gj, gk, aV int32
	var dU, aW, dV, bt, dW, dX, dY, bu, dZ, an, ao, ap, d0, d1, f, d2 int32
	var d3, gl, d4, gm, aX, I, gn, J, gp, aq, gq, gr, d5, d6, d7, d8 int32
	var d9, ea, y, z, A, eb, gs, bv, gt, ar, ec, ed, gu, gv, gw, ee int32
	var p, gx, gy, bw, bx, ef, eg, eh, ei, as, ej, K, ek, gz, el, em int32
	var en, eo, ep, h, eq, er, es, et, eu, ev, by, bz, bA, ew, ex, gA int32
	var gB, gC, gD, gE, L, N, O, ey, at, bB, bC, bD, bE, ez, eA, bF int32
	var bG, bH, bI, bJ, aY, aZ, a0, a1, a2, eB, eC, au, av, aw, ax, a3 int32
	var a4, a5, a6, eD, eE, P, Q, R, q, bK, ay, bL, bM, bN, bO, bP int32
	var eF, eG, bQ, bR, az, bS, eH, aA, eI, eJ, eK, eL, eM, bT, S, T int32
	var U, V, eN, eO, B, C, D, eP, eQ, eR, eS, r, a7, eT, eU, eV int32
	var aB int32
	var gF, bU, bV int64
	_, _, _, _, _, _, _, _, _, _, _ = e2, e6, e8, fe, fi, fB, fE, f3, gh, gk, gE
	bW = 0
	eW = m.G0
	b = eW - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	eX = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gF
	if l3 == bW {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto b
	}
	if a8 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE + 65130
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE + 125320
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aE+124861, b+112)
	a = m.M
b:
	eV = m.G1
	Fn7921(m, eV+65085, 259, eV+2740)
	a = m.M
	aB = 0
h:
	m.G0 = b + 208
	return aB
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a7 == 0 {
		aB = r
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		aB = r
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		aB = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aB = r
	goto h
i:
	if B == 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto m
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if D == 0 {
		r = C
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		r = C
		goto d
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		r = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = C
	goto d
j:
	eN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eN {
		B = T
		C = U
		D = V
		goto i
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eO
	if eO != 0 {
		B = T
		C = U
		D = V
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = T
	C = U
	D = V
	goto i
F:
	if aA == 0 {
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eI {
		goto n
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eJ
	if eJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	if az == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	eM = m.G1
	Fn7921(m, eM+65085, eH, eM+2740)
	a = m.M
	bT = 0
	if bQ == bT {
		B = bR
		C = bT
		D = bS
		goto i
	}
	S = bQ
	T = bR
	U = bT
	V = bS
	goto j
p:
	eF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eF {
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eG
	if eG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	bQ = bK
	bR = bN
	az = bL
	bS = bP
	eH = bM
	aA = bO
	goto F
e:
	q = 0
	if P == q {
		bQ = q
		bR = q
		az = q
		bS = q
		eH = Q
		aA = R
		goto F
	}
	bK = q
	ay = P
	bL = q
	bM = Q
	bN = q
	bO = R
	bP = q
	goto p
H:
	eD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eD {
		P = a4
		Q = a5
		R = a6
		goto e
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eE
	if eE != 0 {
		P = a4
		Q = a5
		R = a6
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a4
	Q = a5
	R = a6
	goto e
k:
	if au == 0 {
		P = av
		Q = aw
		R = ax
		goto e
	}
	a3 = au
	a4 = av
	a5 = aw
	a6 = ax
	goto H
I:
	eB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eB {
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto k
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eC
	if eC != 0 {
		au = aZ
		av = a0
		aw = a1
		ax = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	au = aZ
	av = a0
	aw = a1
	ax = a2
	goto k
J:
	if bF == 0 {
		au = bG
		av = bH
		aw = bI
		ax = bJ
		goto k
	}
	aY = bF
	aZ = bG
	a0 = bH
	a1 = bI
	a2 = bJ
	goto I
q:
	ez = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ez {
		goto K
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	if eA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	bF = bE
	bG = 0
	bH = bB
	bI = bD
	bJ = bC
	goto J
c:
	ey = 0
	at = L
	bB = ey
	bC = ey
	bD = N
	bE = O
	goto q
r:
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	gA = Fn7931(m)
	a = m.M
	if gA != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	gB = m.G1
	gC = m.G9
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, gB+53039, b+96)
	a = m.M
au:
	bF = I
	bG = by
	bH = 0
	bI = 272
	bJ = 0
	goto J
M:
	ev = m.G1
	Fn7921(m, ev+65085, et, ev+2740)
	a = m.M
	S = er
	T = es
	U = 0
	V = eu
	goto j
s:
	er = y
	es = z
	et = 273
	eu = A
	goto M
a:
	eq = m.G1
	Fn7921(m, eq+65085, h, eq+2740)
	a = m.M
	r = 0
	goto d
f:
	eb = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[117])))
	bv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[118])))
	gt = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bv, gt)
	a = m.M
	if ar == 0 {
		goto av
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		p = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec + 1
	p = ar
N:
	gx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gy = m.G12
	if gx == gy {
		goto aw
	}
	as = p
	ej = b + 176 | 4
	K = 0
	ek = -2147483644
ax:
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	el = Fn7914(m, as, ej, ek)
	a = m.M
	if K == 0 {
		goto t
	}
	em = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < em {
		goto t
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = en
	if en != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto O
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ep
	if ep != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	if el == 0 {
		goto s
	}
	S = y
	T = z
	U = el
	V = A
	goto j
P:
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	y = d7
	z = d8
	A = ea
	goto f
ay:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	gl = m.G1
	d4 = 0
	gm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(gm)+112))
	I = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if I != 0 {
		goto az
	}
	by = d4
	bz = gl + 27635
	bA = 0
	goto r
R:
	L = d
	N = 272
	O = 0
	goto c
aA:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ay
	}
	goto R
u:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		y = an
		z = ao
		A = ap
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d1
	if d1 == 0 {
		d7 = an
		d8 = ao
		d9 = d
		ea = ap
		goto P
	}
	y = an
	z = ao
	A = ap
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(bu))) = dZ + 1
	an = dX
	ao = dY
	ap = bu
	goto u
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU + 1
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dV + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= dW {
		an = aV
		ao = aW
		ap = bt
		goto u
	}
	dX = aV
	dY = aW
	bu = bt
	dZ = dW
	goto S
T:
	if am < 4 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	ge = m.G1
	gf = m.G9
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+124945, b+64)
	a = m.M
	goto R
aF:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dQ == 3 {
		goto aB
	}
	am = dQ
	goto T
v:
	aU = 272
	dN = m.G1
	Fn7921(m, dN+34286, aU, dN+2740)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dO {
		h = aU
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dP
	if dP != 0 {
		h = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	h = aU
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dD + 1
aG:
	f4 = m.G2
	ak = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[120])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[123])))
	d = Fn8067(m, f5, f4+4292, f6, x, f7, f8, f9)
	a = m.M
	if d == 0 {
		al = x
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G13
	if dG == ga {
		goto aF
	}
	gb = m.G14
	if dG != gb {
		goto aA
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH != 3 {
		am = dH
		goto T
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dJ {
		bq = dI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dJ + 1
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = gc
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		dL = bq
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dK + 1
	gd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = gd
aI:
	br = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(br)))
	if dM <= 1073741823 {
		dX = aS
		dY = aT
		bu = br
		dZ = dM
		goto S
	}
	an = aS
	ao = aT
	ap = br
	goto u
aJ:
	b9 = m.Env.PyObject_Size(m, i)
	a = m.M
	if b9 == 4 {
		goto aK
	}
	if b9 != -1 {
		goto aL
	}
	h = 274
	goto a
aM:
	b1 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[124])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[125])))
	if b2 < 1 {
		goto W
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if e7 != 28 {
		goto W
	}
	b3 = m.G1
	b4 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[125]))) = b4
	t = *(*int32)(unsafe.Add(a, uint32(b3+1023236+b4<<2)+3304))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bU
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(t))) = bU
	e8 = m.Env.PyObject_Init(m, t, aF)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	x = t
	goto U
aN:
	if s == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
w:
	e3 = m.Env.PyObject_Size(m, i)
	a = m.M
	switch e3 + 1 {
	case 0:
		h = 271
		goto a
	default:
		goto aJ
	case 4:
		goto aM
	}
D:
	if l2 != 1 {
		goto at
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	i = aD
	goto w
E:
	eY = m.G1
	eZ = Fn8050(m, l3, l1+l2<<2, b+176, b+172, l2, a8, eY+65130)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eZ < 0 {
		goto aN
	}
	if l2 != 0 {
		i = s
		goto w
	}
	if s != 0 {
		i = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC + 65130
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC + 125320
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aC+124861, b+144)
	a = m.M
	goto b
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bX + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	goto E
W:
	e9 = *(*int32)(unsafe.Add(a, uint32(aF)+152))
	b5 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, aF, 0)
	a = m.M
	if b5 != 0 {
		x = b5
		goto U
	}
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		al = b6
		goto v
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	al = b8
	goto v
l:
	a3 = aP
	a4 = aQ
	a5 = aR
	a6 = 0
	goto H
x:
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	fZ = Fn7931(m)
	a = m.M
	if fZ != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	f0 = m.G1
	f1 = m.G9
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+53039, b+48)
	a = m.M
aQ:
	dC = 275
	aO = 0
	if w == aO {
		P = aN
		Q = dC
		R = aO
		goto e
	}
	at = w
	bB = aN
	bC = aO
	bD = dC
	bE = aO
	goto q
g:
	cZ = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[117])))
	bi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[118])))
	fM = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fL, bi, fM)
	a = m.M
	if ae == 0 {
		goto aR
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c0 {
		g = ae
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c0 + 1
	g = ae
Y:
	c3 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[117])))
	bj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[126])))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bj, fR)
	a = m.M
	if af == 0 {
		goto aS
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c4 {
		k = af
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c4 + 1
	k = af
Z:
	c7 = 0
	c8 = 276
	ag = Fn8045(m, i, 3, c7)
	a = m.M
	if ag != 0 {
		goto aT
	}
	bK = l
	ay = g
	bL = k
	bM = c8
	bN = o
	bO = c7
	bP = n
	goto p
aa:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	l = cW
	n = cX
	o = cY
	goto g
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	w = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w != 0 {
		goto aV
	}
	cS = 0
	bo = fF + 27635
	aN = cS
	bp = cS
	goto x
ac:
	aP = c
	aQ = 0
	aR = 275
	goto l
aW:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto aU
	}
	goto ac
y:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		l = aa
		n = ab
		o = ac
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP == 0 {
		cV = c
		cW = aa
		cX = ab
		cY = ac
		goto aa
	}
	l = aa
	n = ab
	o = ac
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(bh))) = cM + 1
	aa = cL
	ab = bh
	ac = cN
	goto y
aX:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cI + 1
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cJ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cJ + 1
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741824 <= cK {
		aa = aK
		ab = bg
		ac = aL
		goto y
	}
	cL = aK
	cM = cK
	bh = bg
	cN = aL
	goto ad
ae:
	if Z < 4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	fy = m.G1
	fz = m.G9
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, fy+124945, b+16)
	a = m.M
	goto ac
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 3 {
		goto aX
	}
	Z = cE
	goto ae
z:
	aJ = 275
	cB = m.G1
	Fn7921(m, cB+34286, aJ, cB+2740)
	a = m.M
	be = 0
	cC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cC {
		L = j
		N = aJ
		O = be
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cD
	if cD != 0 {
		L = j
		N = aJ
		O = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = j
	N = aJ
	O = be
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cp + 1
a2:
	fo = m.G2
	X = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[119])))
	fq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[127])))
	fr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	fs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[122])))
	ft = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	c = Fn8067(m, fp, fo+4291, fq, v, fr, fs, ft)
	a = m.M
	if c == 0 {
		Y = v
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto ah
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = m.G13
	if cu == fu {
		goto a1
	}
	fv = m.G14
	if cu != fv {
		goto aW
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != 3 {
		Z = cv
		goto ae
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cx {
		bc = cw
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cx + 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = fw
a3:
	aI = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		cz = bc
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = fx
a4:
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cA <= 1073741823 {
		cL = aH
		cM = cA
		bh = bd
		cN = aI
		goto ad
	}
	aa = aH
	ab = bd
	ac = aI
	goto y
aL:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[128])))
	E = Fn7908(m, fl)
	a = m.M
	if E != 0 {
		goto a5
	}
	h = 278
	goto a
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if cb == 0 {
		goto a6
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc != 0 {
		goto a7
	}
a6:
	fa = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	fb = m.G1
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, fb+65850, b)
	a = m.M
	h = 275
	goto a
a7:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[129])))
	j = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, i, fg)
	a = m.M
	if j == 0 {
		h = 275
		goto a
	}
	cd = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[130])))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[131])))
	if ce < 1 {
		goto a8
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if fh == 28 {
		cf = m.G1
		cg = ce + -1
		*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[131]))) = cg
		u = *(*int32)(unsafe.Add(a, uint32(cf+1023236+cg<<2)+3340))
		*(*int32)(unsafe.Add(a, uint32(u)+24)) = 0
		bV = 0
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = bV
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = bV
		*(*int64)(unsafe.Add(a, uint32(u))) = bV
		fi = m.Env.PyObject_Init(m, u, aG)
		a = m.M
		m.Env.PyObject_GC_Track(m, u)
		a = m.M
		v = u
		goto af
	}
a8:
	fj = *(*int32)(unsafe.Add(a, uint32(aG)+152))
	ch = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, aG, 0)
	a = m.M
	if ch != 0 {
		v = ch
		goto af
	}
	ci = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < cj {
		Y = ci
		goto z
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj + 1
	Y = ck
	goto z
a5:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[132])))
	W = Fn7960(m, E, fn)
	a = m.M
	if W == 0 {
		aP = E
		aQ = 0
		aR = 278
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	ba = 0
	Fn7959(m, W, ba, ba, ba)
	a = m.M
	bb = 278
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cn {
		h = bb
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = co
	if co != 0 {
		h = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	h = bb
	goto a
a0:
	bf = 0
	cF = 275
	if Z < bf {
		aP = c
		aQ = bf
		aR = cF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	cG = m.G1
	if Z == 1 {
		goto a9
	}
	cH = 27635
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	fC = m.G9
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, cG+53039, b+32)
	a = m.M
	aP = c
	aQ = bf
	aR = cF
	goto l
a9:
	cH = 125320
	goto ba
aV:
	fH = m.G1
	F = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if F == 0 {
		bo = fH + 125320
		aN = 0
		bp = 1
		goto x
	}
	fI = m.G1
	ad = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ad == 0 {
		bo = fI + 27635
		aN = F
		bp = 2
		goto x
	}
	fJ = m.T0[aM].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	fK = Fn8074(m, fJ, 3)
	a = m.M
	if !(0 <= fK) {
		at = w
		bB = F
		bC = e
		bD = 275
		bE = ad
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		l = w
		n = ad
		o = F
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		l = w
		n = ad
		o = F
		goto g
	}
	cV = e
	cW = w
	cX = ad
	cY = F
	goto aa
A:
	er = l
	es = o
	et = 276
	eu = n
	goto M
aR:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bb
	}
	fN = m.G22
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, c1, fO)
	a = m.M
	if fP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c2 = Fn7926(m, bi)
	a = m.M
	if c2 == 0 {
		goto A
	}
	g = c2
	goto Y
aj:
	dz = 0
	bK = l
	ay = g
	bL = dz
	bM = dy
	bN = o
	bO = dz
	bP = n
	goto p
ak:
	dy = 276
	goto aj
aS:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bc
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, c5, fT)
	a = m.M
	if fU == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	c6 = Fn7926(m, bj)
	a = m.M
	if c6 == 0 {
		goto ak
	}
	k = c6
	goto Z
aT:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fW = m.G12
	if fV == fW {
		goto bd
	}
	G = 0
	ah = k
	dd = b + 180
	de = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	ai = Fn7914(m, ah, dd, de)
	a = m.M
	if G == 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
al:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	if ai == 0 {
		dy = c8
		goto aj
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = m.G12
	if fX == fY {
		goto bf
	}
	H = 0
	dp = b + 176 | 4
	aj = g
	dq = -2147483644
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	dr = Fn7914(m, aj, dp, dq)
	a = m.M
	if H == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto an
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	dw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dw {
		goto ao
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	if dr == 0 {
		goto A
	}
	S = l
	T = o
	U = dr
	V = n
	goto j
bd:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c9 + 1
bh:
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < da {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = da + 1
bi:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto ap
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	G = bl
	ah = bk
	dd = b + 176
	de = 2
	goto be
bf:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dl + 1
bj:
	dm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dm + 1
bk:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	H = bn
	dp = b + 176
	aj = bm
	dq = 5
	goto bg
aE:
	bs = 0
	dR = 272
	if am < bs {
		L = d
		N = dR
		O = bs
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	dS = m.G1
	if am == 1 {
		goto bl
	}
	dT = 27635
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS + dT
	gi = m.G9
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dS+53039, b+80)
	a = m.M
	L = d
	N = dR
	O = bs
	goto c
bl:
	dT = 125320
	goto bm
az:
	gn = m.G1
	J = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if J == 0 {
		by = d4
		bz = gn + 125320
		bA = 1
		goto r
	}
	gp = m.G1
	aq = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aq == 0 {
		by = J
		bz = gp + 27635
		bA = 2
		goto r
	}
	gq = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	gr = Fn8074(m, gq, 3)
	a = m.M
	if !(0 <= gr) {
		aY = I
		aZ = J
		a0 = aq
		a1 = 272
		a2 = f
		goto I
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d5 {
		y = I
		z = J
		A = aq
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d6
	if d6 != 0 {
		y = I
		z = J
		A = aq
		goto f
	}
	d7 = I
	d8 = J
	d9 = f
	ea = aq
	goto P
av:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bn
	}
	gu = m.G22
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, ed, gv)
	a = m.M
	if gw == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	ee = Fn7926(m, bv)
	a = m.M
	if ee == 0 {
		goto s
	}
	p = ee
	goto N
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ef {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ef + 1
bo:
	eg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eg {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eg + 1
bp:
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	as = bw
	ej = b + 176
	K = bx
	ek = 5
	goto ax
}
func Fn8542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dX, b, c, a2, a3, dY, aB, dZ, U, a4, a5, d0, d1, d2, a6, s int32
	var d3, a7, d4, a8, d5, d6, t, a9, ba, bb, d7, d8, aC, aD, bc, bd int32
	var be, bf, J, V, bg, bh, bi, d, bj, bk, bl, bm, bn, bo, d9, ea int32
	var eb, ec, ed, bp, ee, bq, ef, eg, f, br, eh, ei, ej, ek, bs, bt int32
	var bu, bv, bw, bx, el, aE, em, W, by, bz, en, eo, ep, bA, u, eq int32
	var bB, er, bC, es, et, j, bD, bE, eu, bF, ev, bG, ew, ex, K, bH int32
	var bI, bJ, bK, bL, ey, ez, aF, aG, bM, bN, bO, bP, X, L, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, ar, b0, b1, b2, b3, eA, eB, eC int32
	var eD, aH, eE, eF, eG, eH, b4, eI, b5, eJ, eK, aI, as, b6, b7, b8 int32
	var eL, aJ, eM, Y, b9, ca, eN, eO, eP, cb, v, eQ, cc, eR, cd, eS int32
	var eT, w, ce, cf, eU, eV, aK, aL, cg, ch, ci, cj, Z, N, ck, cl int32
	var cm, e, cn, co, cp, cq, O, cr, cs, ct, cu, eW, eX, eY, eZ, P int32
	var cv, e0, e1, e2, e3, e4, e5, e6, cw, cx, cy, cz, cA, cB, aM, cC int32
	var e7, cD, aa, at, cE, cF, ab, cG, e8, e9, fa, fb, cH, fc, aN, fd int32
	var ac, cI, cJ, fe, ff, fg, cK, x, fh, fi, aO, aP, cL, cM, cN, cO int32
	var Q, cP, cQ, C, fj, D, cR, k, cS, cT, cU, cV, cW, cX, fk, fl int32
	var fm, fn, cY, cZ, fo, c0, c1, c2, c3, fp, fq, ad, c4, l, c5, fr int32
	var aQ, fs, ae, c6, c7, ft, fu, fv, c8, n, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, aR, aS int32
	var c9, da, db, dc, dd, R, af, de, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, df, ag, dg, dh, di, dj, dk, f0, aT, f1, ah, dl, dm, f2 int32
	var f3, f4, dn, y, f5, do, f6, dp, f7, f8, z, dq, dr, f9, ga, aU int32
	var aV, ds, dt, du, dv, dw, ai, S, dx, dy, dz, dA, dB, dC, dD, aW int32
	var au, aj, av, aw, ax, T, dE, dF, dG, dH, dI, dJ, A, B, gb, gc int32
	var gd, ge, aX, ak, aY, aZ, dK, dL, a0, ay, az, aA, a1, dM, dN, g int32
	var h, i, o, p, q, r, dO, al, am, an, ao, ap, dP, dQ, E, F int32
	var G, H, dR, dS, dT, dU, aq, I, dV, dW int32
	_, _, _, _, _, _ = eb, eC, eY, e2, fa, ge
	dX = m.G0
	b = dX - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2 + 1
an:
	a3 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[133])))
	aB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[134])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aB, dZ)
	a = m.M
	if U == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a4 {
		s = U
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a4 + 1
	s = U
x:
	d3 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[135])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if a8 == 0 {
		goto ap
	}
	d5 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, s, a7)
	a = m.M
	t = d5
aq:
	if t != 0 {
		goto ar
	}
	a9 = 0
	bH = 2029
	bI = s
	bJ = a9
	bK = a9
as:
	bL = 0
	aW = bH
	au = l1
	aj = bI
	av = bJ
	aw = bK
	ax = bL
	T = bL
y:
	dE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	if T == 0 {
		goto i
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto i
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	dI = m.G1
	Fn8325(m, dI+73978, aW, dI+2515)
	a = m.M
	dJ = 0
	if av != 0 {
		al = dJ
		am = au
		an = av
		ao = aw
		ap = ax
		goto j
	}
	E = dJ
	F = au
	G = aw
	H = ax
k:
	if G == 0 {
		goto l
	}
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto l
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dS
	if dS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if H == 0 {
		aq = E
		I = F
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		aq = E
		I = F
		goto g
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		aq = E
		I = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aq = E
	I = F
g:
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		goto A
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dW
	if dW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	m.G0 = b + 160
	return aq
j:
	dP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dP {
		E = al
		F = am
		G = ao
		H = ap
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dQ
	if dQ != 0 {
		E = al
		F = am
		G = ao
		H = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	E = al
	F = am
	G = ao
	H = ap
	goto k
b:
	dO = m.G1
	Fn8325(m, dO+73978, p, dO+2515)
	a = m.M
	al = 0
	am = o
	an = d
	ao = q
	ap = r
	goto j
a:
	o = g
	p = h
	q = 0
	r = i
	goto b
B:
	a1 = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dM {
		g = ay
		h = az
		i = a1
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dN
	if dN != 0 {
		g = ay
		h = az
		i = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	g = ay
	h = az
	i = a1
	goto a
C:
	g = l1
	h = 2032
	i = br
	goto a
D:
	g = l1
	h = 2038
	i = 0
	goto a
m:
	o = e
	p = 2042
	q = 0
	r = a0
	goto b
E:
	o = e
	p = 2046
	q = l
	r = O
	goto b
n:
	dK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dK {
		goto F
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dL
	if dL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	o = aZ
	p = aX
	q = aY
	r = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	gb = m.G1
	gc = m.G11
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+62705, b+64)
	a = m.M
	aX = B
	ak = n
	aY = l
	aZ = e
	goto n
o:
	o = e
	p = 2060
	q = l
	r = ag
	goto b
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b2 != 0 {
		goto at
	}
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 71126
	eA = m.G11
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, b3+62705, b+16)
	a = m.M
	g = l1
	h = 2034
	i = 0
	goto a
au:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ez = m.G12
	if ey == ez {
		goto av
	}
	X = j
	L = 0
	bQ = b + 100
	bR = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	bS = 0
	bT = Fn8310(m, X, bQ, bR, bS)
	a = m.M
	if L == bS {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	if bT != 0 {
		goto ax
	}
	g = l1
	h = 2032
	i = 0
	goto a
I:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if bu == 0 {
		goto d
	}
	bx = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[133])))
	aE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[136])))
	em = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, el, aE, em)
	a = m.M
	if W == 0 {
		goto ay
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		u = W
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = by + 1
	u = W
K:
	eq = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[137])))
	er = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bC == 0 {
		goto az
	}
	es = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, u, bB)
	a = m.M
	j = es
aA:
	if j != 0 {
		goto aB
	}
	aX = 2032
	ak = u
	aY = 0
	aZ = l1
	goto n
q:
	bt = m.G1
	Fn8325(m, bt+73978, 2029, bt+2515)
	a = m.M
	aq = 0
	I = l1
	goto g
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aC
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, a5, d1)
	a = m.M
	if d2 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a6 = Fn8328(m, aB)
	a = m.M
	if a6 == 0 {
		goto q
	}
	s = a6
	goto x
ap:
	d6 = m.Env.PyObject_GetAttr(m, s, a7)
	a = m.M
	t = d6
	goto aq
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d8 = m.G12
	if d7 == d8 {
		goto aD
	}
	J = 0
	V = t
	bg = b + 100
	bh = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bi = 0
	d = Fn8310(m, V, bg, bh, bi)
	a = m.M
	if J == bi {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	if d == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bn != 0 {
		goto aF
	}
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 47555
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, bo+62705, b)
	a = m.M
	g = l1
	h = 2031
	i = 0
	goto a
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto N
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	J = aD
	V = aC
	bg = b + 96
	bh = 2
	goto aE
aF:
	ec = m.G5
	if bn != ec {
		goto d
	}
	ed = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[138])))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bq == 0 {
		goto aI
	}
	ef = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	f = ef
aJ:
	br = 0
	if f != 0 {
		goto aK
	}
	g = l1
	h = 2031
	i = br
	goto a
aI:
	eg = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	f = eg
	goto aJ
aK:
	eh = m.G18
	if f == eh {
		goto O
	}
	ei = m.G17
	if f == ei {
		goto O
	}
	ej = m.G5
	if f != ej {
		goto aL
	}
O:
	ek = m.G18
	bu = base.B2i32(f == ek)
	goto I
aL:
	bs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bs {
		bu = bs
		goto I
	}
	ay = l1
	az = 2031
	aA = f
	goto B
ay:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aM
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bz, eo)
	a = m.M
	if ep == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bA = Fn8328(m, aE)
	a = m.M
	if bA == 0 {
		goto C
	}
	u = bA
	goto K
az:
	et = m.Env.PyObject_GetAttr(m, u, bB)
	a = m.M
	j = et
	goto aA
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	eu = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[138])))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bG == 0 {
		goto aN
	}
	ew = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, d, bF)
	a = m.M
	K = ew
aO:
	if K != 0 {
		goto au
	}
	bH = 2032
	bI = j
	bJ = d
	bK = 0
	goto as
aN:
	ex = m.Env.PyObject_GetAttr(m, d, bF)
	a = m.M
	K = ex
	goto aO
av:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
aP:
	bN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	X = aF
	L = aG
	bQ = b + 96
	bR = 2
	goto aw
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	if ar == 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1
	if b1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
at:
	eD = m.G5
	if b2 != eD {
		goto e
	}
	aH = 0
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[139])))
	eG = m.Env.PyObject_HasAttrWithError(m, d, eF)
	a = m.M
	switch eG + 1 {
	case 0:
		o = l1
		p = 2034
		q = aH
		r = aH
		goto b
	case 1:
		goto e
	default:
	}
	eH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[139])))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if b5 == 0 {
		goto aR
	}
	eJ = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	aI = eJ
aS:
	if aI != 0 {
		goto aT
	}
	g = l1
	h = 2035
	i = aH
	goto a
e:
	b8 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[133])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[134])))
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aJ, eM)
	a = m.M
	if Y == 0 {
		goto aU
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		v = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9 + 1
	v = Y
R:
	eQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[140])))
	eR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cd == 0 {
		goto aV
	}
	eS = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, v, cc)
	a = m.M
	w = eS
aW:
	if w != 0 {
		goto aX
	}
	aX = 2038
	ak = v
	aY = 0
	aZ = l1
	goto n
aR:
	eK = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	aI = eK
	goto aS
aT:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	if as == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b7
	if b7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
aU:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aY
	}
	eN = m.G22
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, ca, eO)
	a = m.M
	if eP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cb = Fn8328(m, aJ)
	a = m.M
	if cb == 0 {
		goto D
	}
	v = cb
	goto R
aV:
	eT = m.Env.PyObject_GetAttr(m, v, cc)
	a = m.M
	w = eT
	goto aW
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eV = m.G12
	if eU == eV {
		goto aZ
	}
	Z = w
	N = 0
	ck = b + 100
	cl = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	cm = 0
	e = Fn8310(m, Z, ck, cl, cm)
	a = m.M
	if N == cm {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	O = 0
	if e != 0 {
		goto a1
	}
	g = l1
	h = 2038
	i = O
	goto a
aZ:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cg + 1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch + 1
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	Z = aK
	N = aL
	ck = b + 96
	cl = 2
	goto a0
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
V:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct != 0 {
		goto a4
	}
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu + 27397
	eW = m.G11
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, cu+62705, b+32)
	a = m.M
W:
	o = e
	p = 2039
	q = 0
	r = O
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if at == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cE {
		goto t
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab != 0 {
		goto a5
	}
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG + 36027
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+62705, b+48)
	a = m.M
	o = e
	p = 2041
	q = 0
	r = O
	goto b
a4:
	eZ = m.G5
	if ct == eZ {
		goto a6
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != 0 {
		goto a7
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv + 209
	e0 = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, cv+62705, b+80)
	a = m.M
	goto W
X:
	if cB == 0 {
		goto a8
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cC {
		aa = aM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cC + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = e7
	goto f
a6:
	cy = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < cz {
		aa = cy
		goto f
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = cz + 1
	aa = cA
	goto f
a7:
	e3 = m.G18
	if P == e3 {
		goto Y
	}
	e4 = m.G17
	if P == e4 {
		goto Y
	}
	e5 = m.G5
	if P != e5 {
		goto a9
	}
Y:
	e6 = m.G18
	cB = base.B2i32(P == e6)
	goto X
a9:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if cw <= cx {
		cB = cx
		goto X
	}
	o = e
	p = 2039
	q = cw
	r = 0
	goto b
a8:
	cD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if cD != 0 {
		aa = cD
		goto f
	}
	goto W
a5:
	fb = m.G5
	if ab != fb {
		goto ba
	}
	cH = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[133])))
	aN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[141])))
	fd = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aN, fd)
	a = m.M
	if ac == 0 {
		goto bb
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		x = ac
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cI + 1
	x = ac
Z:
	fh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fi = m.G12
	if fh == fi {
		goto bc
	}
	Q = x
	cP = b + 100
	cQ = -2147483648
	C = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	fj = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[142])))
	if D == 0 {
		goto be
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cR + 1
bf:
	k = m.Env.PyObject_Vectorcall(m, Q, cP, cQ, D)
	a = m.M
	if C == 0 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	if k != 0 {
		goto bg
	}
	a0 = 0
	goto m
h:
	c5 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[133])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[143])))
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fr, aQ, fs)
	a = m.M
	if ae == 0 {
		goto bh
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c6 {
		n = ae
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6 + 1
	n = ae
ac:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fx != 0 {
		goto bi
	}
	A = fw + 61690
	B = 2048
	goto c
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	fp = m.G18
	fq = m.G17
	if c1 != 0 {
		goto bj
	}
	ad = fp
bk:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c4 {
		l = ad
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c4 + 1
	l = ad
	goto h
be:
	c0 = 0
	aW = 2042
	au = e
	aj = Q
	av = d
	aw = c0
	ax = c0
	T = C
	goto y
ba:
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cZ {
		l = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ + 1
	fo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = fo
	goto h
bb:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bl
	}
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cJ, ff)
	a = m.M
	if fg == 0 {
		a0 = O
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cK = Fn8328(m, aN)
	a = m.M
	if cK == 0 {
		a0 = O
		goto m
	}
	x = cK
	goto Z
bc:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cL {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cL + 1
bm:
	cM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cM {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cM + 1
bn:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto af
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	Q = aO
	cP = b + 96
	cQ = 1
	C = aP
	goto bd
bg:
	fk = m.G18
	if k == fk {
		goto ag
	}
	fl = m.G17
	if k == fl {
		goto ag
	}
	fm = m.G5
	if k != fm {
		goto bo
	}
ag:
	fn = m.G18
	c1 = base.B2i32(k == fn)
	goto ad
bo:
	cY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cY {
		c1 = cY
		goto ad
	}
	ay = e
	az = 2042
	aA = k
	goto B
bj:
	ad = fq
	goto bk
bh:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bp
	}
	ft = m.G22
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, c7, fu)
	a = m.M
	if fv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c8 = Fn8328(m, aQ)
	a = m.M
	if c8 == 0 {
		goto E
	}
	n = c8
	goto ac
bi:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fz == 0 {
		A = fy + 27397
		B = 2049
		goto c
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if fB == 0 {
		A = fA + 57045
		B = 2051
		goto c
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if fD == 0 {
		A = fC + 64843
		B = 2052
		goto c
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fF == 0 {
		A = fE + 36490
		B = 2053
		goto c
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if fH == 0 {
		A = fG + 47555
		B = 2054
		goto c
	}
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fJ == 0 {
		A = fI + 71126
		B = 2055
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if fL == 0 {
		A = fK + 25075
		B = 2056
		goto c
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fN == 0 {
		A = fM + 75310
		B = 2057
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fP = m.G12
	if fO == fP {
		goto bq
	}
	dd = b + 96 | 4
	R = 0
	af = n
	de = -2147483636
br:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fS
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fZ
	df = 0
	ag = Fn8310(m, af, dd, de, df)
	a = m.M
	if R == df {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < di {
		goto ah
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dj
	if dj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	if ag != 0 {
		goto bs
	}
	o = e
	p = 2046
	q = l
	r = 0
	goto b
bq:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9 + 1
bt:
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = da + 1
bu:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	dd = b + 96
	R = aS
	af = aR
	de = 13
	goto br
bs:
	dk = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[133])))
	aT = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[134])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, aT, f1)
	a = m.M
	if ah == 0 {
		goto bv
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dl {
		y = ah
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dl + 1
	y = ah
aj:
	f5 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[144])))
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dp == 0 {
		goto bw
	}
	f7 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, y, do)
	a = m.M
	z = f7
bx:
	if z != 0 {
		goto by
	}
	aW = 2060
	au = e
	aj = y
	av = d
	aw = l
	ax = ag
	T = 0
	goto y
bv:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bz
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dm, f3)
	a = m.M
	if f4 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dn = Fn8328(m, aT)
	a = m.M
	if dn == 0 {
		goto o
	}
	y = dn
	goto aj
bw:
	f8 = m.Env.PyObject_GetAttr(m, y, do)
	a = m.M
	z = f8
	goto bx
by:
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ga = m.G12
	if f9 == ga {
		goto bA
	}
	dw = b + 100
	ai = z
	S = 0
	dx = -2147483646
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	dy = 0
	dz = Fn8310(m, ai, dw, dx, dy)
	a = m.M
	if S == dy {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	if dz == 0 {
		goto o
	}
	al = dz
	am = e
	an = d
	ao = l
	ap = ag
	goto j
bA:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ds + 1
bC:
	dt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto am
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	dw = b + 96
	ai = aU
	S = aV
	dx = 3
	goto bB
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bC, es, ap, bD, aR, bE, aS, bF, et, eu, aT, bG, aU, bH int32
	var aq, ev, ew, ex, ey, ez, bI, aV, aW, bJ, eA, bK, bL, aX, E, F int32
	var eB, eC, eD, eE, bM, aY, e, bN, l, bO, eF, aZ, bP, eG, eH, Z int32
	var bQ, eI, eJ, bR, eK, eL, eM, h, aa, bS, eN, eO, bT, bU, bV, bW int32
	var bX, ar, as, eP, bY, a0, eQ, a1, at, au, av, bZ, aw, f, ab, ax int32
	var ay, az, aA, aB, d, aC, s, p, i, z, g, eR, eS, b0, eT, a2 int32
	var b1, a3, b2, a4, b3, a5, b4, b5, eU, eV, eW, a6, b6, b7, n, b8 int32
	var b9, eX, eY, eZ, ca, e0, e1, e2, e3, e4, e5, e6, e7, e8, cb, cc int32
	var G, cd, e9, fa, fb, ce, cf, cg, ch, aD, ci, cj, ck, cl, cm, c int32
	var ac, cn, co, cp, fc, fd, cq, fe, ff, fg, v, cr, cs, ct, fh, cu int32
	var fi, cv, fj, fk, q, fl, fm, fn, fo, cw, cx, cy, cz, cA, cB, fp int32
	var fq, A, cC, cD, cE, cF, fr, fs, cG, cH, cI, o, r, cJ, cK, ft int32
	var fu, cL, fv, fw, fx, H, a7, fy, fz, t, cM, cN, cO, cP, cQ, cR int32
	var fA, fB, j, cS, a8, cT, cU, cV, cW, cX, a9, cY, fC, fD, cZ, c0 int32
	var c1, fE, fF, c2, fG, fH, fI, I, fJ, fK, u, c3, c4, c5, c6, fL int32
	var fM, fN, fO, c7, c8, c9, da, db, fP, fQ, J, dc, dd, fR, fS, fT int32
	var de, df, dg, aE, dh, fU, fV, di, fW, fX, dj, fY, fZ, f0, w, dk int32
	var f1, f2, dl, f3, f4, f5, k, dm, dn, f6, ad, f7, f8, ba, f9, ga int32
	var gb, do, x, gc, gd, ge, gf, gg, bb, dp, dq, dr, gh, ae, ds, dt int32
	var du, gi, gj, K, bc, dv, dw, dx, gk, gl, gm, gn, gp, gq, gr, gs int32
	var dy, dz, gt, L, af, dA, dB, bd, be, N, O, bf, bg, bh, bi, bj int32
	var bk, bl, dC, dD, dE, dF, dG, dH, P, ag, ah, ai, aj, ak, al, am int32
	var dI, dJ, Q, dK, bm, bn, bo, bp, bq, br, bs, bt, bu, B, C, aF int32
	var aG, aH, aI, aJ, aK, R, aL, D, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bv, bw, bx, by, bz, bA, bB, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var S, T, U, V, W, X, Y, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, y, aM, eg, eh, aN, ei, ej, an, aO, gu, gv int32
	var gw, aP, ek, el, aQ, em, en, eo, ao int32
	var gx, gy, gz, ep, eq int64
	var gA float64
	_, _ = ex, gw
	er = m.G0
	b = er - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bC = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	gx = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gx
	if l3 == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto e
	}
	if ap == 0 {
		goto I
	}
	bD = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto J
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 83535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 27635
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, aq+124861, b)
	a = m.M
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto n
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
n:
	eo = m.G1
	Fn8765(m, eo+83495, 2004, eo+3787)
	a = m.M
	ao = 0
g:
	m.G0 = b + 80
	return ao
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ek {
		goto f
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = el
	if el != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 83535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO + 27635
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, aO+124861, b+32)
	a = m.M
	goto e
ax:
	an = E + 2
	goto b
ay:
	an = E + 3
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bN = 0
	l = m.Env.PyList_New(m, bN)
	a = m.M
	if l != 0 {
		goto az
	}
	bO = m.G1
	Fn8765(m, bO+83495, 2013, bO+3787)
	a = m.M
	y = bN
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN == 0 {
		ao = y
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		ao = y
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		ao = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ao = y
	goto g
K:
	bI = (2 - l2) & 3
	if bI == 0 {
		aX = l2
		goto aA
	}
	aV = l2
	aW = b + 72 + l2<<2
	bJ = bI
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eA == 0 {
		an = aV
		goto b
	}
	bK = aV + 1
	bL = bJ + -1
	if bL != 0 {
		aV = bK
		aW = aW + 4
		bJ = bL
		goto aB
	}
	aX = bK
aA:
	if uint32(l2+1) < 3 {
		goto h
	}
	E = aX
	F = b + 72 + aX<<2
aC:
	eB = *(*int32)(unsafe.Add(a, uint32(F)))
	if eB == 0 {
		an = E
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if eC != 0 {
		goto aD
	}
	an = E + 1
	goto b
au:
	ey = m.G1
	ez = Fn8903(m, l3, bD, b+56, b+72, l2, ap, ey+83535)
	a = m.M
	if ez < 0 {
		goto e
	}
	goto K
I:
	if l2 != 2 {
		goto aw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bG + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bH + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	goto h
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bF + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	et = m.G1
	eu = Fn8903(m, l3, bD, b+56, b+72, l2, ap, et+83535)
	a = m.M
	if eu < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto K
av:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	goto J
aD:
	eD = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if eD == 0 {
		goto ax
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if eE == 0 {
		goto ay
	}
	bM = E + 4
	if bM != 2 {
		E = bM
		F = F + 16
		goto aC
	}
	goto h
az:
	eF = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[147])))
	bP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bP {
		Z = aZ
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bP + 1
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[147])))
	Z = eH
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	eI = m.G16
	eJ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[148])))
	if bQ == eI {
		goto aJ
	}
	eK = m.G35
	if bQ != eK {
		goto aK
	}
aJ:
	eL = Fn8924(m, aY, bR)
	a = m.M
	h = eL
aL:
	if h != 0 {
		goto aM
	}
	aa = 0
	dU = 2016
	dV = aa
	dW = aa
	dX = Z
	dY = aa
	dZ = aa
	d0 = aa
aN:
	d1 = m.G1
	Fn8765(m, d1+83495, dU, d1+3787)
	a = m.M
	S = dV
	T = dW
	U = 0
	V = dX
	W = dY
	X = dZ
	Y = d0
L:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if V == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	if T == 0 {
		goto r
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ea {
		goto s
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eb
	if eb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if Y == 0 {
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ec {
		goto t
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ed
	if ed != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	if S == 0 {
		y = U
		goto i
	}
	ee = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ee {
		y = U
		goto i
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ef
	if ef != 0 {
		y = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	y = U
	goto i
aK:
	eM = m.Env.PyObject_GetItem(m, aY, bR)
	a = m.M
	h = eM
	goto aL
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eN = m.G14
	if bS == eN {
		goto aO
	}
	eO = m.G13
	if bS != eO {
		goto aP
	}
aO:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT <= 1073741823 {
		goto aQ
	}
	aw = 0
	f = h
	ab = 0
u:
	ax = 0
	ay = ax
	az = ax
	aA = ax
	aB = aw
	d = Z
	aC = ax
v:
	s = ay
	p = az
	i = aA
	z = aB
	g = aC
aR:
	if ab != 0 {
		goto aS
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = m.G14
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eR != eS {
		goto aT
	}
	if b0 <= z {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(eT+z<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if b1 < 1073741824 {
		a4 = a2
		b3 = b1
		goto N
	}
	a5 = a2
O:
	c = a5
	ac = z + 1
aU:
	if s == 0 {
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto w
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G16
	fd = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[149])))
	if cp == fc {
		goto aV
	}
	fe = m.G35
	if cp != fe {
		goto aW
	}
aV:
	ff = Fn8924(m, c, cq)
	a = m.M
	v = ff
aX:
	cr = 0
	if v != 0 {
		goto aY
	}
	bj = p
	bk = g
	bl = 2017
P:
	dC = 0
	dD = dC
	dE = bj
	dF = bk
	dG = bl
	dH = dC
aZ:
	bn = cr
	bo = dD
	bp = 0
	bq = dE
	br = dF
	bs = i
	bt = dG
	bu = dH
Q:
	B = bn
	C = bo
	aF = bp
	aG = bq
	aH = d
	aI = c
	aJ = br
	aK = bs
	R = f
	aL = bt
	D = bu
x:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if B == 0 {
		goto y
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto z
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	if dQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	bv = aF
	bw = aG
	bx = aH
	by = aI
	bz = aJ
	bA = aK
	bB = aL
S:
	dT = m.G1
	Fn8765(m, dT+83495, bB, dT+3787)
	a = m.M
	S = bv
	T = bw
	U = 0
	V = bx
	W = by
	X = bz
	Y = bA
	goto L
T:
	bm = 0
	bn = cr
	bo = bm
	bp = bm
	bq = v
	br = g
	bs = i
	bt = dK
	bu = bm
	goto Q
k:
	dI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dI {
		goto U
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dJ
	if dJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	Q = 0
	if al == Q {
		bv = Q
		bw = ag
		bx = ah
		by = ai
		bz = aj
		bA = ak
		bB = am
		goto S
	}
	B = Q
	C = Q
	aF = Q
	aG = ag
	aH = ah
	aI = ai
	aJ = aj
	aK = ak
	R = al
	aL = am
	D = Q
	goto x
V:
	if 1073741823 < a1 {
		aw = at
		f = au
		ab = av
		goto u
	}
	bZ = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		aw = at
		f = au
		ab = av
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aw = at
	f = au
	ab = av
	goto u
aP:
	bW = 2016
	bX = 0
	ar = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ar != 0 {
		goto a0
	}
	as = 0
	P = h
	ag = as
	ah = Z
	ai = bX
	aj = as
	ak = as
	al = as
	am = bW
	goto k
aQ:
	bU = bT + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	bV = 0
	a1 = bU
	at = bV
	au = h
	av = bV
	goto V
a0:
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	if bY == 0 {
		a0 = 0
		P = h
		ag = a0
		ah = Z
		ai = bX
		aj = a0
		ak = a0
		al = ar
		am = bW
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	a1 = eQ
	at = -1
	au = ar
	av = bY
	goto V
B:
	bn = bf
	bo = bg
	bp = 0
	bq = o
	br = r
	bs = j
	bt = bh
	bu = bi
	goto Q
a:
	bf = N
	bg = 0
	bh = O
	bi = a9
	goto B
W:
	N = 0
	O = cY
	goto a
a1:
	P = bd
	ag = o
	ah = d
	ai = c
	aj = r
	ak = j
	al = f
	am = be
	goto k
C:
	goto a1
a2:
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G26
	gj = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[150])))
	if du != gi {
		goto a3
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc&1 == 0 {
		goto a4
	}
	dv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dv {
		af = K
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dv + 1
	af = K
X:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		ay = c
		az = o
		aA = j
		aB = ac
		d = af
		aC = r
		goto v
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		ay = c
		az = o
		aA = j
		aB = ac
		d = af
		aC = r
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ay = c
	az = o
	aA = j
	aB = ac
	d = af
	aC = r
	goto v
Y:
	B = ci
	C = cj
	aF = 0
	aG = p
	aH = d
	aI = s
	aJ = g
	aK = i
	R = ck
	aL = cl
	D = cm
	goto x
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto a5
	}
	bv = 0
	bw = p
	bx = d
	by = s
	bz = g
	bA = i
	bB = 2033
	goto S
aS:
	b4 = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if b4 != 0 {
		c = b4
		ac = z
		goto aU
	}
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto j
	}
	eU = m.G25
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = Fn8789(m, b5, eV)
	a = m.M
	if eW != 0 {
		goto a6
	}
	a6 = 0
	ci = a6
	cj = a6
	ck = f
	cl = 2016
	cm = a6
	goto Y
N:
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
	a5 = a4
	goto O
aT:
	if b0 <= z {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+16+z<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		a5 = a3
		goto O
	}
	a4 = a3
	b3 = b2
	goto N
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a5:
	b8 = 0
	b9 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[151])))
	eY = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[152])))
	eZ = m.Env.PyDict_SetItem(m, n, eX, eY)
	a = m.M
	if !(b8 <= eZ) {
		ca = 0
		ci = b8
		cj = ca
		ck = n
		cl = 2033
		cm = ca
		goto Y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if e0 == 0 {
		goto aa
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[153])))
	e3 = m.Env.PyDict_SetItem(m, n, e2, l)
	a = m.M
	if 0 <= e3 {
		goto aa
	}
	aD = 2035
D:
	dU = aD
	dV = n
	dW = p
	dX = d
	dY = s
	dZ = g
	d0 = i
	goto aN
aa:
	e4 = m.G5
	if d == e4 {
		goto ab
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e5&1 != 0 {
		goto ab
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[154])))
	e8 = m.Env.PyDict_SetItem(m, n, e7, d)
	a = m.M
	if !(0 <= e8) {
		aD = 2037
		goto D
	}
ab:
	cb = 2038
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cc == -1 {
		aD = cb
		goto D
	}
	G = m.Env.PyLong_FromSsize_t(m, cc)
	a = m.M
	if G == 0 {
		aD = cb
		goto D
	}
	cd = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[155])))
	fb = m.Env.PyDict_SetItem(m, n, fa, G)
	a = m.M
	if !(cd <= fb) {
		ce = 0
		B = cd
		C = ce
		aF = n
		aG = p
		aH = d
		aI = s
		aJ = g
		aK = i
		R = G
		aL = 2038
		D = ce
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ch + 1
a7:
	S = n
	T = p
	U = n
	V = d
	W = s
	X = g
	Y = i
	goto L
aW:
	fg = m.Env.PyObject_GetItem(m, c, cq)
	a = m.M
	v = fg
	goto aX
aY:
	if p == 0 {
		goto E
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	fh = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[156])))
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cv == 0 {
		goto a8
	}
	fj = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, e, cu)
	a = m.M
	q = fj
a9:
	if q != 0 {
		goto ba
	}
	dK = 2018
	goto T
a8:
	fk = m.Env.PyObject_GetAttr(m, e, cu)
	a = m.M
	q = fk
	goto a9
ba:
	fl = m.G18
	if q == fl {
		goto ad
	}
	fm = m.G17
	if q == fm {
		goto ad
	}
	fn = m.G5
	if q != fn {
		goto bb
	}
ad:
	fo = m.G18
	cx = base.B2i32(q == fo)
bc:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	if cx != 0 {
		goto bd
	}
	o = v
	r = g
af:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
be:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = m.G16
	fu = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[157])))
	if cK == ft {
		goto bf
	}
	fv = m.G35
	if cK != fv {
		goto bg
	}
bf:
	fw = Fn8924(m, c, cL)
	a = m.M
	H = fw
bh:
	a7 = 2023
	if H != 0 {
		goto bi
	}
	dD = 0
	dE = o
	dF = r
	dG = a7
	dH = e
	goto aZ
bb:
	cw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bc
	}
	P = q
	ag = v
	ah = d
	ai = c
	aj = g
	ak = i
	al = f
	am = 2018
	goto k
bd:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cA + 1
bj:
	cB = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	A = m.Env.PyObject_VectorcallMethod(m, fq, b+56, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if A == 0 {
		dK = 2019
		goto T
	}
	if g == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto F
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+87)))
	if fs&16 == 0 {
		o = v
		r = A
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cG + 1
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto ah
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	o = A
	r = A
	goto af
bg:
	fx = m.Env.PyObject_GetItem(m, c, cL)
	a = m.M
	H = fx
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	t = m.Env.PyObject_VectorcallMethod(m, fz, b+56, int32(-2147483646), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if t == 0 {
		bj = o
		bk = r
		bl = a7
		goto P
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ + 1
bl:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	j = m.Env.PyObject_VectorcallMethod(m, fB, b+56, int32(-2147483647), cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto G
	}
	a8 = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		cU = a8
		goto bm
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto G
	}
	cU = cT
bm:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if j == 0 {
		bj = o
		bk = r
		bl = a7
		goto P
	}
	if i == 0 {
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	a9 = 0
	cY = 2024
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[162])))
	cZ = m.Env.PySequence_Contains(m, j, fD)
	a = m.M
	if cZ < a9 {
		goto W
	}
	if cZ != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c0 + 1
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = m.G16
	fF = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[157])))
	if c1 == fE {
		goto bo
	}
	fG = m.G35
	if c1 != fG {
		goto bp
	}
bo:
	fH = Fn8924(m, c, c2)
	a = m.M
	I = fH
bq:
	if I != 0 {
		goto br
	}
	bf = 0
	bg = e
	bh = cY
	bi = a9
	goto B
c:
	dg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dg <= aE {
		goto ak
	}
	if aE <= dg>>1 {
		goto ak
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aE + 1
	fU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aE<<2))) = j
bt:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = m.G16
	fX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[157])))
	if di == fW {
		goto bu
	}
	fY = m.G35
	if di != fY {
		goto bv
	}
bu:
	fZ = Fn8924(m, c, dj)
	a = m.M
	w = fZ
bw:
	if w != 0 {
		goto bx
	}
	N = 0
	O = 2028
	goto a
bp:
	fI = m.Env.PyObject_GetItem(m, c, c2)
	a = m.M
	I = fI
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	u = m.Env.PyObject_VectorcallMethod(m, fK, b+56, int32(-2147483646), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
am:
	if u == 0 {
		goto W
	}
	fL = m.G18
	if u == fL {
		goto an
	}
	fM = m.G17
	if u == fM {
		goto an
	}
	fN = m.G5
	if u != fN {
		goto by
	}
an:
	fO = m.G18
	c8 = base.B2i32(u == fO)
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	if c8 == 0 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = db + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = m.Env.PyObject_VectorcallMethod(m, fQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto ap
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if J != 0 {
		goto bB
	}
	N = 0
	O = 2025
	goto a
by:
	c7 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bz
	}
	bd = u
	be = 2024
	goto C
bB:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[162])))
	fT = m.Env.PyObject_SetItem(m, j, fS, J)
	a = m.M
	if !(0 <= fT) {
		bd = J
		be = 2025
		goto C
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
ak:
	fV = m.Env.PyList_Append(m, l, j)
	a = m.M
	if fV != -1 {
		goto bt
	}
	N = 0
	O = 2026
	goto a
bv:
	f0 = m.Env.PyObject_GetItem(m, c, dj)
	a = m.M
	w = f0
	goto bw
bx:
	dk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f1 = m.G16
	f2 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[151])))
	if dk == f1 {
		goto bC
	}
	f3 = m.G35
	if dk != f3 {
		goto bD
	}
bC:
	f4 = Fn8924(m, w, dl)
	a = m.M
	k = f4
bE:
	if k != 0 {
		goto bF
	}
	bd = w
	be = 2028
	goto C
bD:
	f5 = m.Env.PyObject_GetItem(m, w, dl)
	a = m.M
	k = f5
	goto bE
bF:
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	f6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[165])))
	f7 = m.G5
	if ad != f7 {
		goto bG
	}
	f8 = m.G5
	if k != f8 {
		goto l
	}
	ae = 0
m:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if ae == 0 {
		s = c
		p = o
		i = j
		z = ac
		g = r
		goto aR
	}
	goto a2
bH:
	gh = m.Env.PyUnicode_Equal(m, k, ad)
	a = m.M
	ae = base.B2i32(gh == 0)
	goto m
l:
	do = 2028
	x = m.Env.PyObject_RichCompare(m, k, ad, int32(3))
	a = m.M
	if x == 0 {
		N = k
		O = do
		goto a
	}
	gc = m.G18
	if x == gc {
		goto as
	}
	gd = m.G17
	if x == gd {
		goto as
	}
	ge = m.G5
	if x != ge {
		goto bI
	}
as:
	gf = m.G18
	bb = base.B2i32(x == gf)
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	dr = 0
	if dr <= bb {
		ae = bb
		goto m
	}
	bf = k
	bg = dr
	bh = do
	bi = 0
	goto B
bG:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f9 = m.G10
	if ba == f9 {
		goto l
	}
	ga = m.G26
	if ba != ga {
		goto bK
	}
	if k != ad {
		goto l
	}
	ae = 0
	goto m
bK:
	gb = m.G27
	if ba != gb {
		goto l
	}
	if k != ad {
		goto bH
	}
	ae = 0
	goto m
bI:
	gg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bb = gg
	goto bJ
d:
	if L != 0 {
		af = L
		goto X
	}
	N = 0
	O = 2031
	goto a
bL:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dw != 0 {
		goto bM
	}
	dz = dy
bN:
	gt = m.Env.PyLong_FromLong(m, dz+1)
	a = m.M
	L = gt
	goto d
a3:
	gq = m.G10
	if du != gq {
		goto bO
	}
	gA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(gA, float64(1)))
	a = m.M
	L = gr
	goto d
a4:
	dw = bc & 2
	dx = int32(uint32(bc) >> 3)
	if dx == 1 {
		goto bL
	}
	if dx != 2 {
		goto bP
	}
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ep = gy<<30 | gz
	if dw != 0 {
		goto bQ
	}
	eq = ep
bR:
	gk = m.Env.PyLong_FromLongLong(m, eq+1)
	a = m.M
	L = gk
	goto d
bP:
	gl = m.G26
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, K)
	a = m.M
	L = gp
	goto d
bQ:
	eq = 0 - ep
	goto bR
bO:
	gs = m.Env.PyNumber_InPlaceAdd(m, d, K)
	a = m.M
	L = gs
	goto d
bM:
	dz = 0 - dy
	goto bN
}
func Fn9844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, bJ, eq, ay, bK, bd, bL, be, bM, er, es, bf, bN, bg, bO int32
	var az, et, eu, ev, ew, ex, bP, bh, bi, bQ, ey, bR, bS, bj, V, W int32
	var ez, eA, eB, eC, bT, E, z, bU, eD, eE, bV, bW, bk, X, eF, bl int32
	var aA, bX, w, aB, bY, bZ, aj, eG, eH, eI, eJ, b0, eK, b1, b2, b3 int32
	var b4, ak, b5, eL, eM, eN, b6, b7, b8, C, bm, b9, eO, eP, ca, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, bn, al, cb, L, cc, eY, eZ, cd, e0 int32
	var ce, aC, F, am, e1, cf, cg, e2, e3, e4, e5, e6, e7, e8, e9, ch int32
	var ci, cj, fa, G, e, c, Y, aD, fb, Z, ck, cl, t, fc, bo, cm int32
	var cn, co, bp, cp, cq, K, aE, f, aa, cr, fd, fe, cs, ff, fg, g int32
	var ct, cu, cv, cw, cx, cy, cz, fh, fi, fj, fk, u, N, fl, fm, cA int32
	var cB, cC, fn, bq, aF, cD, r, cE, cF, cG, fo, fp, fq, cH, cI, cJ int32
	var cK, fr, fs, ft, fu, fv, fw, fx, fy, an, D, fz, fA, fB, aG, br int32
	var cL, cM, cN, cO, cP, ao, cQ, cR, bs, bt, bu, fC, fD, cS, cT, fE int32
	var fF, O, cU, cV, cW, fG, fH, cX, bv, cY, cZ, c0, c1, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, ap, fQ, bw, aH, c2, d, fR, fS, ab, fT, aq int32
	var bx, c3, by, c4, c5, c6, c7, ar, c8, c9, bz, bA, bB, fU, fV, bC int32
	var da, H, fW, fX, fY, fZ, f0, bD, db, dc, f1, f2, as, dd, aI, de int32
	var df, f3, f4, dg, bE, f5, dh, di, f6, f7, f8, f9, ga, gb, gc, gd int32
	var dj, dk, ge, I, dl, dm, h, gf, gg, dn, gh, do, dp, dq, gi, dr int32
	var ds, gj, gk, dt, gl, du, dv, gm, gn, dw, dx, gp, dy, gq, dz, gr int32
	var dA, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, x, dB, dC, bF int32
	var A, y, B, dD, gD, gE, gF, dE, dF, dG, gG, gH, ac, gI, gJ, v int32
	var dH, dI, gK, gL, gM, gN, dJ, dK, dL, gO, gP, ad, gQ, gR, at, dM int32
	var dN, au, bG, dO, dP, dQ, dR, ae, af, ag, ah, ai, bH, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, dS, dT, aR, aS, aT, aU, aV, aW, aX, aY, k int32
	var j, l, n, s, o, p, q, i, aZ, dU, dV, dW, dX, dY, bI, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, dZ, d0, P, J, Q, R, S, T, U int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, a8, eb, ec, a9, ed, ee int32
	var av, ba, gS, gT, gU, bb, ef, eg, bc, eh, ei, ej, aw, ax int32
	var gV, gW, gX, gY, ek, el, gZ, g0, g1, em, en int64
	var g2, eo, g3 float64
	_, _, _ = ev, gA, gU
	ep = m.G0
	b = ep - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bJ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	gV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gV
	if l3 == 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto i
	}
	if ay == 0 {
		goto L
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az + 10727
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az + 27635
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, az+124861, b+16)
	a = m.M
j:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	ej = m.G1
	Fn9657(m, ej+10694, 2013, ej+2429)
	a = m.M
	aw = b
	ax = 0
k:
	m.G0 = aw + 112
	return ax
i:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bb == 0 {
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ef {
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eg
	if eg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba + 10727
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba + 27635
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, ba+124861, b+48)
	a = m.M
	goto i
ar:
	av = V + 2
	goto e
as:
	av = V + 3
	goto e
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = Fn9654(m, E, -1, 1)
	a = m.M
	if z != 0 {
		goto at
	}
	bU = 0
	b1 = bU
	b2 = 2016
	b3 = bU
au:
	b4 = 0
	ae = b4
	af = b1
	ag = b2
	ah = b3
	ai = b4
f:
	bH = 0
	k = bH
	j = b
	l = ae
	n = af
	s = ag
	o = ah
	p = bH
	q = ai
	i = bH
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if aZ == 0 {
		goto t
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dU {
		goto t
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dV
	if dV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		goto u
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	dY = m.G1
	Fn9657(m, dY+10694, s, dY+2429)
	a = m.M
	bI = 0
	if n == bI {
		P = k
		J = j
		Q = l
		R = bI
		S = o
		T = p
		U = q
		goto v
	}
	a0 = k
	a1 = j
	a2 = l
	a3 = n
	a4 = bI
	a5 = o
	a6 = p
	a7 = q
av:
	dZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dZ {
		P = a0
		J = a1
		Q = a2
		R = a4
		S = a5
		T = a6
		U = a7
		goto v
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d0
	if d0 != 0 {
		P = a0
		J = a1
		Q = a2
		R = a4
		S = a5
		T = a6
		U = a7
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a0
	J = a1
	Q = a2
	R = a4
	S = a5
	T = a6
	U = a7
v:
	if S == 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d1 {
		goto w
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if Q == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if P == 0 {
		goto z
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d7 {
		goto z
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d8
	if d8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d9 {
		goto A
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ea
	if ea != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+96))
	if a8 == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+100))
	if a9 == 0 {
		aw = J
		ax = R
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ed {
		aw = J
		ax = R
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ee
	if ee != 0 {
		aw = J
		ax = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aw = J
	ax = R
	goto k
N:
	bP = (2 - l2) & 3
	if bP == 0 {
		bj = l2
		goto aw
	}
	bh = l2
	bi = b + 96 + l2<<2
	bQ = bP
ax:
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ey == 0 {
		av = bh
		goto e
	}
	bR = bh + 1
	bS = bQ + -1
	if bS != 0 {
		bh = bR
		bi = bi + 4
		bQ = bS
		goto ax
	}
	bj = bR
aw:
	if uint32(l2+1) < 3 {
		goto l
	}
	V = bj
	W = b + 96 + bj<<2
ay:
	ez = *(*int32)(unsafe.Add(a, uint32(W)))
	if ez == 0 {
		av = V
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if eA != 0 {
		goto az
	}
	av = V + 1
	goto e
ao:
	ew = m.G1
	ex = Fn9762(m, l3, bK, b+80, b+96, l2, ay, ew+10727)
	a = m.M
	if ex < 0 {
		goto i
	}
	goto N
L:
	if l2 != 2 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto l
M:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bM + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	er = m.G1
	es = Fn9762(m, l3, bK, b+80, b+96, l2, ay, er+10727)
	a = m.M
	if es < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto N
ap:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bL + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	goto M
az:
	eB = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if eB == 0 {
		goto ar
	}
	eC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if eC == 0 {
		goto as
	}
	bT = V + 4
	if bT != 2 {
		V = bT
		W = W + 16
		goto ay
	}
	goto l
m:
	k = aR
	j = aS
	l = aU
	n = aT
	s = aV
	o = aW
	p = aX
	q = aY
	i = 0
	goto a
O:
	dS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dS {
		aR = aJ
		aS = b
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aP
		aY = aQ
		goto m
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dT
	if dT != 0 {
		aR = aJ
		aS = b
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aP
		aY = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aR = aJ
	aS = b
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	goto m
P:
	dR = 0
	ae = aB
	af = w
	ag = bY
	ah = dR
	ai = dR
	goto f
g:
	Y = 2019
	if G == 0 {
		ae = aB
		af = w
		ag = Y
		ah = e
		ai = c
		goto f
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	fb = m.G46
	Z = Fn9643(m, fb, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto Q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if Z == 0 {
		ae = aD
		af = w
		ag = Y
		ah = e
		ai = c
		goto f
	}
	t = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if t == 0 {
		ae = aD
		af = w
		ag = Y
		ah = e
		ai = c
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(fc)+112))
	if bo != 0 {
		goto aE
	}
	cm = 0
	k = cm
	j = b
	l = aD
	n = w
	s = Y
	o = e
	p = cm
	q = c
	i = t
	goto a
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cf != 0 {
		goto aG
	}
	cj = ci
aH:
	fa = m.Env.PyLong_FromLong(m, cj+-1)
	a = m.M
	G = fa
	e = F
	c = am
	goto g
aI:
	e7 = m.G10
	if cc != e7 {
		goto aJ
	}
	g2 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	e8 = m.Env.PyFloat_FromDouble(m, base.F64_add(g2, float64(-1)))
	a = m.M
	ch = e8
aK:
	G = ch
	e = L
	c = al
	goto g
R:
	if aC&1 == 0 {
		goto aL
	}
	e1 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	G = e1
	e = F
	c = am
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if al != 0 {
		goto aM
	}
	ae = aB
	af = w
	ag = 2018
	ah = L
	ai = 0
	goto f
C:
	al = bn
	cb = b8
	L = C
	goto S
aN:
	eW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eX = m.Env.PyLong_FromLong(m, eW&1)
	a = m.M
	bn = eX
	goto C
aO:
	eV = m.Env.PyNumber_Remainder(m, ak, b6)
	a = m.M
	al = eV
	cb = b5
	L = ak
	goto S
T:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bm&1 == 0 {
		goto aP
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[168])))
	ce = eP
	aC = bm
	F = C
	am = C
	goto R
aR:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = ak + 4
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eM = m.G26
	eN = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[169])))
	if eL != eM {
		goto aO
	}
	b7 = b6
	b8 = b5
	C = ak
	goto T
at:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eE = m.G26
	if eD != eE {
		goto aS
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if bV <= 1073741823 {
		goto aT
	}
	w = z
D:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	bY = 2017
	bZ = m.Env.PyObject_Size(m, E)
	a = m.M
	if bZ == -1 {
		goto P
	}
	aj = m.Env.PyLong_FromSsize_t(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	if aj == 0 {
		goto P
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eH = m.G26
	if eG != eH {
		goto aU
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[169])))
	b7 = eJ
	b8 = aj + 4
	C = aj
	goto T
U:
	if 1073741823 < bl {
		w = aA
		goto D
	}
	bX = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		w = aA
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	w = aA
	goto D
aS:
	bk = m.Env.PyNumber_Long(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	if bk != 0 {
		goto aV
	}
	X = 0
	aJ = X
	aK = z
	aL = X
	aM = X
	aN = 2016
	aO = X
	aP = X
	aQ = X
	goto O
aT:
	bW = bV + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	bl = bW
	aA = z
	goto U
aV:
	eF = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = eF
	aA = bk
	goto U
aU:
	b0 = 0
	eK = Fn9841(m, b+108)
	a = m.M
	if b0 <= eK {
		goto aR
	}
	b1 = w
	b2 = bY
	b3 = b0
	goto au
aP:
	ca = int32(uint32(bm) >> 3)
	if ca == 1 {
		goto aN
	}
	if ca == 2 {
		gW = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
		eQ = m.Env.PyLong_FromLongLong(m, gW&1)
		a = m.M
		bn = eQ
		goto C
	}
	eR = m.G26
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+48))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, C, b7)
	a = m.M
	bn = eU
	goto C
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	eY = m.G26
	eZ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[168])))
	if cc != eY {
		goto aI
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ce = cd
	aC = e0
	F = L
	am = al
	goto R
aL:
	cf = aC & 2
	cg = int32(uint32(aC) >> 3)
	if cg == 1 {
		goto aF
	}
	if cg != 2 {
		goto aW
	}
	gX = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	gY = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	ek = gX<<30 | gY
	if cf != 0 {
		goto aX
	}
	el = ek
aY:
	e2 = m.Env.PyLong_FromLongLong(m, el+-1)
	a = m.M
	G = e2
	e = F
	c = am
	goto g
aW:
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e6 = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, F, ce)
	a = m.M
	G = e6
	e = F
	c = am
	goto g
aX:
	el = 0 - ek
	goto aY
aJ:
	e9 = m.Env.PyNumber_Subtract(m, L, cd)
	a = m.M
	ch = e9
	goto aK
aG:
	cj = 0 - ci
	goto aH
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		goto aZ
	}
	cp = 0
	A = cp
	y = w
	B = cp
a0:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto W
	}
	gD = m.G25
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = Fn9687(m, dD, gE)
	a = m.M
	if gF != 0 {
		goto a1
	}
	k = A
	j = b
	l = B
	n = y
	s = Y
	o = e
	p = 0
	q = c
	i = t
	goto a
aZ:
	cq = 0
	K = cq
	aE = bp
	f = w
	aa = cq
a2:
	cr = m.G5
	if aE == cr {
		g = cr
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fe = m.G26
	if fd == fe {
		g = aE
		goto E
	}
	cs = 0
	ff = Fn9841(m, b+108)
	a = m.M
	if cs <= ff {
		goto a3
	}
	k = K
	j = b
	l = aa
	n = f
	s = Y
	o = e
	p = cs
	q = c
	i = t
	goto a
a4:
	k = h
	j = b
	l = g
	n = f
	s = 2025
	o = e
	p = N
	q = c
	i = t
	goto a
E:
	if aa == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto F
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cy == cv {
		goto X
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto X
	}
	fh = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, E, g)
	a = m.M
	u = fh
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	N = 0
	if u != 0 {
		goto a5
	}
	k = K
	j = b
	l = g
	n = f
	s = 2020
	o = e
	p = N
	q = c
	i = t
	goto a
a3:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = fg
	goto E
X:
	if cx == 0 {
		goto a6
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	if fi != 0 {
		fj = Fn9665(m, E, g)
		a = m.M
		u = fj
		goto Y
	}
a6:
	fk = Fn9666(m, E, g)
	a = m.M
	u = fk
	goto Y
a5:
	fl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fm = m.G26
	if fl != fm {
		goto a7
	}
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if cA <= 1073741823 {
		goto a8
	}
	r = u
G:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	if K == cE {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto H
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = m.G26
	fq = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[169])))
	if fo != fp {
		goto a9
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cI&1 == 0 {
		goto ba
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		D = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
	D = g
Z:
	fz = m.G5
	if D != fz {
		goto bb
	}
	fA = m.G5
	if c != fA {
		goto I
	}
	O = 0
c:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if O == 0 {
		goto bc
	}
	d = r
n:
	fR = m.G5
	fS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[170])))
	if d == fR {
		goto ab
	}
	fT = m.G5
	if ab == fT {
		goto ab
	}
	if d != ab {
		goto bd
	}
	h = d
d:
	gf = m.G5
	if f == gf {
		goto be
	}
	gg = m.G5
	if h == gg {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dn) {
		goto bf
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	do = gh * (1 - dn&3)
	if do != 0 {
		goto bg
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		x = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dp + 1
	x = h
b:
	if x == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	bF = m.T0[bo].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF == 0 {
		A = h
		y = x
		B = g
		goto a0
	}
	K = h
	aE = bF
	f = x
	aa = g
	goto a2
ae:
	if 1073741823 < bq {
		r = aF
		goto G
	}
	cD = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		r = aF
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = aF
	goto G
a7:
	cC = m.Env.PyNumber_Long(m, u)
	a = m.M
	if cC != 0 {
		goto bh
	}
	k = K
	j = b
	l = g
	n = f
	s = 2020
	o = e
	p = N
	q = c
	i = t
	goto a
a8:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	bq = cB
	aF = u
	goto ae
bh:
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	bq = fn
	aF = cC
	goto ae
o:
	if an != 0 {
		D = an
		goto Z
	}
	k = r
	j = b
	l = g
	n = f
	s = 2021
	o = e
	p = N
	q = c
	i = t
	goto a
bi:
	fx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fy = m.Env.PyLong_FromLong(m, fx&1)
	a = m.M
	an = fy
	goto o
a9:
	fw = m.Env.PyNumber_Remainder(m, g, cH)
	a = m.M
	an = fw
	goto o
ba:
	cK = int32(uint32(cI) >> 3)
	if cK == 1 {
		goto bi
	}
	if cK == 2 {
		gZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
		fr = m.Env.PyLong_FromLongLong(m, gZ&1)
		a = m.M
		an = fr
		goto o
	}
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, g, cH)
	a = m.M
	an = fv
	goto o
bj:
	fE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(fE-fF != 0)
	goto c
I:
	O = 1
	goto c
bb:
	fB = m.G5
	if c == fB {
		goto I
	}
	if D == c {
		O = 0
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != br {
		goto bk
	}
	ao = int32(uint32(aG) >> 3)
bl:
	cQ = 0
	if ao == cQ {
		O = cQ
		goto c
	}
	if ao == 1 {
		goto bj
	}
	cR = ao << 2
	bs = c + 8 + cR
	bt = ao
	bu = D + cR + 8
bm:
	fC = *(*int32)(unsafe.Add(a, uint32(bu)))
	fD = *(*int32)(unsafe.Add(a, uint32(bs)))
	cS = fC - fD
	if uint32(bt) < 2 {
		goto bn
	}
	cT = -4
	if cS == 0 {
		bs = bs + cT
		bt = bt + -1
		bu = bu + cT
		goto bm
	}
bn:
	O = base.B2i32(cS != 0)
	goto c
bk:
	cL = 3
	cM = aG & cL
	if cM != br&cL {
		goto I
	}
	cN = 1
	cO = 3
	cP = int32(uint32(aG) >> (uint(cO) % 32))
	if base.B2i32(cP-int32(uint32(br)>>(uint(cO)%32)) != 0)&base.B2i32(cM != cN) != 0 {
		O = cN
		goto c
	}
	ao = cP
	goto bl
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fG = m.G26
	fH = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[169])))
	if cW != fG {
		goto bo
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bv&1 == 0 {
		goto bp
	}
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if cY <= 1073741823 {
		goto bq
	}
	d = r
	goto n
af:
	if 1073741823 < bw {
		d = aH
		goto n
	}
	c2 = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		d = aH
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = aH
	goto n
p:
	if ap != 0 {
		goto br
	}
	k = r
	j = b
	l = g
	n = f
	s = 2022
	o = e
	p = N
	q = c
	i = t
	goto a
bo:
	fN = m.G10
	if cW != fN {
		goto bs
	}
	eo = *(*float64)(unsafe.Add(a, uint32(r)+8))
	fO = m.Env.PyFloat_FromDouble(m, base.F64_add(eo, eo))
	a = m.M
	ap = fO
	goto p
bp:
	if bv&-8 != 8 {
		goto bt
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bv&2 != 0 {
		goto bu
	}
	c1 = c0
bv:
	fI = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c1)<<1)
	a = m.M
	ap = fI
	goto p
bq:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cZ
	bw = cZ
	aH = r
	goto af
bt:
	fJ = m.G26
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	fM = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, r, cX)
	a = m.M
	ap = fM
	goto p
bu:
	c1 = 0 - c0
	goto bv
bs:
	fP = m.Env.PyNumber_InPlaceMultiply(m, r, cX)
	a = m.M
	ap = fP
	goto p
br:
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	bw = fQ
	aH = ap
	goto af
ag:
	if de != 0 {
		goto bw
	}
	h = d
	goto d
q:
	de = base.B2i32(0 < aI)
	goto ag
K:
	if as != 0 {
		goto bx
	}
	h = d
	goto d
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	as = f1 - f2
	goto K
ab:
	H = m.Env.PyObject_RichCompare(m, d, ab, int32(4))
	a = m.M
	if H != 0 {
		goto bz
	}
	k = d
	j = b
	l = g
	n = f
	s = 2023
	o = e
	p = N
	q = c
	i = t
	goto a
bd:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aq != bx {
		goto bA
	}
	ar = int32(uint32(aq) >> 3)
bB:
	if ar != 0 {
		goto bC
	}
	h = d
	goto d
bA:
	c3 = 3
	by = aq & c3
	c4 = bx & c3
	if !(uint32(by) <= uint32(c4)) {
		aI = -1
		goto q
	}
	if !(uint32(c4) <= uint32(by)) {
		aI = 1
		goto q
	}
	c5 = 3
	c6 = int32(uint32(aq) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bx)>>(uint(c5)%32))) * (1 - by)
	if c7 != 0 {
		aI = c7
		goto q
	}
	ar = c6
	goto bB
bC:
	if ar == 1 {
		goto by
	}
	c8 = ar << 2
	c9 = 8
	bz = d + c8 + c9
	bA = ar
	bB = ab + c8 + c9
bD:
	fU = *(*int32)(unsafe.Add(a, uint32(bz)))
	fV = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = fU - fV
	if uint32(bA) < 2 {
		as = bC
		goto K
	}
	da = -4
	if bC == 0 {
		bz = bz + da
		bA = bA + -1
		bB = bB + da
		goto bD
	}
	as = bC
	goto K
bz:
	fW = m.G18
	if H == fW {
		goto ah
	}
	fX = m.G17
	if H == fX {
		goto ah
	}
	fY = m.G5
	if H != fY {
		goto bE
	}
ah:
	fZ = m.G18
	bD = base.B2i32(H == fZ)
bF:
	db = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ai:
	if 0 <= bD {
		de = bD
		goto ag
	}
	k = d
	j = b
	l = g
	n = f
	s = 2023
	o = e
	p = 0
	q = c
	i = t
	goto a
bE:
	f0 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bD = f0
	goto bF
bx:
	if aq&2 != 0 {
		goto bG
	}
	dd = as
bH:
	aI = dd
	goto q
bG:
	dd = 0 - as
	goto bH
bw:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G26
	f4 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[170])))
	if df != f3 {
		goto bI
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bE&1 == 0 {
		goto bJ
	}
	f5 = m.Env.PyLong_FromLong(m, int32(-9))
	a = m.M
	I = f5
h:
	if I != 0 {
		goto bK
	}
	k = d
	j = b
	l = g
	n = f
	s = 2024
	o = e
	p = N
	q = c
	i = t
	goto a
bL:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dh != 0 {
		goto bM
	}
	dk = dj
bN:
	ge = m.Env.PyLong_FromLong(m, dk+-9)
	a = m.M
	I = ge
	goto h
bI:
	gb = m.G10
	if df != gb {
		goto bO
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gc = m.Env.PyFloat_FromDouble(m, base.F64_add(g3, float64(-9)))
	a = m.M
	I = gc
	goto h
bJ:
	dh = bE & 2
	di = int32(uint32(bE) >> 3)
	if di == 1 {
		goto bL
	}
	if di != 2 {
		goto bP
	}
	g0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	em = g0<<30 | g1
	if dh != 0 {
		goto bQ
	}
	en = em
bR:
	f6 = m.Env.PyLong_FromLongLong(m, en+-9)
	a = m.M
	I = f6
	goto h
bP:
	f7 = m.G26
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+48))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	ga = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, d, dg)
	a = m.M
	I = ga
	goto h
bQ:
	en = 0 - em
	goto bR
bO:
	gd = m.Env.PyNumber_InPlaceSubtract(m, d, dg)
	a = m.M
	I = gd
	goto h
bM:
	dk = 0 - dj
	goto bN
bK:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		h = I
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		h = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = I
	goto d
ac:
	goto a4
be:
	gB = m.G5
	gC = m.Env.PyNumber_InPlaceAdd(m, gB, h)
	a = m.M
	x = gC
	goto b
J:
	gn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	if dw == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto r
	}
	gp = m.G33
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	if gp != dy {
		x = dy
		goto b
	}
	gq = m.G33
	dz = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < dz {
		goto r
	}
	gr = m.G33
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = dA
	if dA != 0 {
		goto r
	}
	gs = m.G33
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15659
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gu
	gx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 80
	gy = m.G15
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, gx+125165, b)
	a = m.M
	goto ac
aj:
	gl = m.G26
	du = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	if du == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto J
	}
	gm = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	x = gm
	goto b
bf:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if gk&1 == 0 {
		goto aj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dt + 1
	x = f
	goto b
bg:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(dq) {
		goto aj
	}
	gi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dr = gi * (1 - dq&3)
	if dr != 0 {
		goto bS
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
	x = f
	goto b
bS:
	gj = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	x = gj
	goto b
W:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ak
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	dG = 2026
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[171])))
	ac = Fn9845(m, y, gH, 10)
	a = m.M
	if ac != 0 {
		goto bT
	}
	k = A
	j = b
	l = B
	n = y
	s = dG
	o = e
	p = 0
	q = c
	i = 0
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bT:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[172])))
	v = Fn9846(m, ac, gJ)
	a = m.M
	if v == 0 {
		k = A
		j = b
		l = B
		n = y
		s = dG
		o = e
		p = 0
		q = c
		i = ac
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dH {
		goto al
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dI
	if dI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	gK = m.G18
	if v == gK {
		goto am
	}
	gL = m.G17
	if v == gL {
		goto am
	}
	gM = m.G5
	if v != gM {
		goto bU
	}
am:
	gN = m.G18
	dL = base.B2i32(v == gN)
bV:
	if dL != 0 {
		goto bW
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[173])))
	ad = Fn9642(m, gP)
	a = m.M
	if ad != 0 {
		goto bX
	}
	aR = A
	aS = b
	aT = y
	aU = B
	aV = 2028
	aW = e
	aX = v
	aY = c
	goto m
bU:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dJ <= dK {
		dL = dK
		goto bV
	}
	k = A
	j = b
	l = B
	n = y
	s = 2027
	o = e
	p = v
	q = c
	i = dJ
	goto a
bW:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ + 1
bY:
	a0 = A
	a1 = b
	a2 = B
	a3 = y
	a4 = E
	a5 = e
	a6 = v
	a7 = c
	goto av
bX:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[174])))
	at = Fn9655(m, ad, gR, 0)
	a = m.M
	if at == 0 {
		aJ = A
		aK = ad
		aL = y
		aM = B
		aN = 2028
		aO = e
		aP = v
		aQ = c
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dM {
		goto an
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dN
	if dN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	au = 0
	Fn9698(m, at, au, au)
	a = m.M
	bG = 2028
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if !(dO <= 1073741823) {
		k = A
		j = b
		l = B
		n = y
		s = bG
		o = e
		p = v
		q = c
		i = au
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dP
	if dP != 0 {
		k = A
		j = b
		l = B
		n = y
		s = bG
		o = e
		p = v
		q = c
		i = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	k = A
	j = b
	l = B
	n = y
	s = bG
	o = e
	p = v
	q = c
	i = au
	goto a
}
func Fn11699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d2, b, bi, d3, aj, bj, aJ, bk, aK, bl, aL, d4, d5, aM, bm, aN int32
	var bn, ak, d6, d7, d8, aO, d9, ea, bo, aP, aQ, bp, eb, bq, br, aR int32
	var L, N, ec, ed, ee, ef, bs, h, t, V, eg, bt, eh, ei, ej, aS int32
	var bu, ek, el, bv, em, bw, bx, by, bz, z, bA, bB, en, eo, aT, aU int32
	var bC, bD, ep, al, am, W, aV, aW, bE, bF, aX, x, bG, bH, an, l int32
	var n, i, eq, d, bI, bJ, bK, j, bL, bM, X, er, aY, A, es, bN int32
	var aZ, bO, a0, bP, et, B, p, q, eu, ev, ew, bQ, ex, ey, c, Y int32
	var ez, eA, eB, bR, bS, bT, eC, bU, eD, bV, eE, eF, k, bW, bX, eG int32
	var eH, eI, O, bY, a1, bZ, b0, b1, r, b2, b3, eJ, eK, Z, eL, eM int32
	var a2, eN, eO, eP, b4, u, eQ, eR, eS, eT, eU, eV, a3, b5, b6, b7 int32
	var b8, b9, eW, a4, eX, aa, ca, eY, ab, eZ, e0, cb, e1, e2, e3, cc int32
	var a5, C, e4, cd, e5, ce, e6, e7, v, a6, cf, cg, ch, e8, e9, P int32
	var ac, ci, cj, a7, a8, ck, cl, D, ao, ap, aq, cm, fa, ar, cn, co int32
	var cp, cq, Q, fb, cr, fc, cs, fd, fe, ct, cu, cv, cw, a9, ff, fg int32
	var fh, cx, w, fi, fj, fk, fl, fm, fn, ba, cy, cz, cA, cB, fo, bb int32
	var fp, ad, cC, cD, fq, fr, fs, cE, bc, E, ft, cF, fu, cG, fv, fw int32
	var s, as, cH, cI, fx, fy, at, bd, cJ, cK, cL, cM, ae, F, cN, cO int32
	var fz, fA, y, cP, cQ, cR, cS, cT, cU, cV, cW, be, fB, cX, af, fC int32
	var cY, fD, fE, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bf, da int32
	var fF, db, fG, fH, o, dc, dd, fI, fJ, au, de, bg, df, dg, dh, di int32
	var dj, fK, bh, fL, fM, dk, dl, dm, dn, do, dp, dq, e, f, g, dr int32
	var av, ds, dt, du, dv, dw, dx, G, H, I, J, K, dy, dz, aw, ax int32
	var ay, az, aA, aB, dA, dB, dC, dD, dE, dF, ag, aC, dG, dH, aD, dI int32
	var dJ, dK, dL, dM, R, S, T, U, dN, dO, dP, dQ, dR, dS, aE, dT int32
	var dU, aF, dV, dW, ah, aG, fN, fO, fP, aH, dX, dY, aI, dZ, d0, d1 int32
	var ai int32
	var fQ int64
	_, _, _ = d8, ej, fP
	d2 = m.G0
	b = d2 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	fQ = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	if l3 == 0 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto L
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto M
	case 2:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 56387
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 27635
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+124861, b+16)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	d1 = m.G1
	Fn11546(m, d1+56358, 197, d1+2541)
	a = m.M
	ai = 0
f:
	m.G0 = b + 112
	return ai
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dX {
		goto e
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dY
	if dY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 56387
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 27635
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aG+124861, b+48)
	a = m.M
	goto d
at:
	ah = L + 2
	goto b
au:
	ah = L + 3
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	eg = m.G5
	if t != eg {
		goto av
	}
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 20102
	eh = m.G4
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, bt+125025, b)
	a = m.M
	aS = 0
	aw = V
	ax = aS
	ay = 201
	az = aS
	aA = aS
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	dC = aw
	dD = az
	dE = ax
	dF = ay
	ag = aA
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dI {
		goto r
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dJ
	if dJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if ag == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dK {
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dL
	if dL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	dM = m.G1
	Fn11546(m, dM+56358, dF, dM+2541)
	a = m.M
	R = dC
	S = dD
	T = 0
	U = dE
N:
	if R == 0 {
		goto t
	}
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto t
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto w
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aF == 0 {
		ai = T
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		ai = T
		goto f
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW
	if dW != 0 {
		ai = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ai = T
	goto f
O:
	bo = (2 - l2) & 3
	if bo == 0 {
		aR = l2
		goto ax
	}
	aP = l2
	aQ = b + 72 + l2<<2
	bp = bo
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eb == 0 {
		ah = aP
		goto b
	}
	bq = aP + 1
	br = bp + -1
	if br != 0 {
		aP = bq
		aQ = aQ + 4
		bp = br
		goto ay
	}
	aR = bq
ax:
	if uint32(l2+1) < 3 {
		goto g
	}
	L = aR
	N = b + 72 + aR<<2
az:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if ec == 0 {
		ah = L
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if ed != 0 {
		goto aA
	}
	ah = L + 1
	goto b
aq:
	aO = 0
	d9 = m.G1
	ea = Fn11665(m, l3, bj, b+80, aO, b+72, l2, aj, d9+56387, aO)
	a = m.M
	if ea < aO {
		goto d
	}
	goto O
L:
	if l2 != 2 {
		goto as
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	goto g
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = 0
	d4 = m.G1
	d5 = Fn11665(m, l3, bj, b+80, aL, b+72, l2, aj, d4+56387, aL)
	a = m.M
	if d5 < aL {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto O
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	goto M
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if ee == 0 {
		goto at
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if ef == 0 {
		goto au
	}
	bs = L + 4
	if bs != 2 {
		L = bs
		N = N + 16
		goto az
	}
	goto g
av:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ek = m.G16
	el = m.G1
	if bu == ek {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[177])))
	em = m.G35
	if bu != em {
		goto aG
	}
aF:
	bw = m.Env.PyDict_Size(m, t)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		W = t
		aV = bw
		aW = 1
		goto P
	}
	by = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + by
	W = t
	aV = bw
	aW = by
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	if W != 0 {
		x = W
		bG = aV
		bH = aW
		goto Q
	}
	bE = 201
	bF = 0
aH:
	aX = 0
	dC = aX
	dD = aX
	dE = aX
	dF = bE
	ag = bF
	goto aw
Q:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	l = an
	n = an
	i = an
h:
	eq = Fn11696(m, x, bG, b+108, b+104, b+100, bH)
	a = m.M
	switch eq + 1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto x
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == bK {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(X)+92))
	aY = er
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aY)))
	if A == 0 {
		goto aL
	}
	es = m.G5
	if A != es {
		goto aM
	}
aL:
	bN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if bN != 0 {
		aY = bN
		goto aK
	}
	aZ = 0
	B = aZ
	p = aZ
	q = aZ
aN:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&16 == 0 {
		goto R
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bQ == 0 {
		goto R
	}
	ex = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, h, d)
	a = m.M
	c = ex
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	if c != 0 {
		goto aP
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	ez = m.G4
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn11700(m, X, eA)
	a = m.M
	if eB != 0 {
		goto aQ
	}
	e = i
	f = 203
	g = Y
a:
	dr = *(*int32)(unsafe.Add(a, uint32(X)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = B
	if av == 0 {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto A
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if q == 0 {
		G = d
		H = e
		I = f
		J = j
		K = g
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		G = d
		H = e
		I = f
		J = j
		K = g
		goto i
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		G = d
		H = e
		I = f
		J = j
		K = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	G = d
	H = e
	I = f
	J = j
	K = g
i:
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		aw = G
		ax = H
		ay = I
		az = J
		aA = K
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		aw = G
		ax = H
		ay = I
		az = J
		aA = K
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aw = G
	ax = H
	ay = I
	az = J
	aA = K
	goto o
S:
	x = z
	bG = 0
	bH = bz
	goto Q
aG:
	if bv == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	bz = 0
	z = m.Env.PyObject_VectorcallMethod(m, bv, b+80, int32(-2147483647), bz)
	a = m.M
	if z != 0 {
		goto aS
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	bE = 201
	bF = bA
	goto aH
j:
	W = al
	aV = am
	aW = 0
	goto P
aR:
	ep = m.Env.PyObject_GetIter(m, t)
	a = m.M
	al = ep
	am = 0
	goto j
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	en = m.G13
	if bB == en {
		goto S
	}
	eo = m.G14
	if bB == eo {
		goto S
	}
	aT = m.Env.PyObject_GetIter(m, z)
	a = m.M
	aU = 0
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		al = aT
		am = aU
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		al = aT
		am = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	al = aT
	am = aU
	goto j
T:
	e = c
	f = 214
	g = dq
	goto a
aI:
	G = l
	H = i
	I = 201
	J = n
	K = 0
	goto i
aJ:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto U
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		R = l
		S = n
		T = dn
		U = i
		goto N
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	R = l
	S = n
	T = dp
	U = i
	goto N
aM:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
aT:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bP + 1
aU:
	et = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	p = a0
	q = et
	goto aN
R:
	ey = m.Env.PyObject_GetAttr(m, h, d)
	a = m.M
	c = ey
	goto aO
V:
	l = d
	n = j
	i = dk
	goto h
aQ:
	bf = m.G1
	Fn11546(m, bf+56358, 203, bf+2541)
	a = m.M
	Fn11693(m, X, b+100, b+104, b+96)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[178])))
	fF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if db == 0 {
		goto aV
	}
	fG = m.T0[db].(func(*base.Module, int32, int32) int32)(m, h, da)
	a = m.M
	o = fG
aW:
	dc = 207
	if o != 0 {
		goto aX
	}
	e = i
	f = dc
	g = Y
	goto a
aP:
	if i == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	eC = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[179])))
	eD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bV == bT {
		goto aY
	}
	eE = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, h, bU)
	a = m.M
	k = eE
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	bW = 209
	if k != 0 {
		goto a0
	}
	e = c
	f = bW
	g = 0
	goto a
aY:
	eF = m.Env.PyObject_GetAttr(m, h, bU)
	a = m.M
	k = eF
	goto aZ
a0:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
a1:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	O = m.Env.PyObject_VectorcallMethod(m, eI, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY < 1073741824 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	if O == r {
		e = c
		f = bW
		g = r
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if c != O {
		goto a3
	}
	eJ = m.Env.PyObject_SetAttr(m, h, d, j)
	a = m.M
	if eJ != -1 {
		goto D
	}
	e = c
	f = 210
	g = r
	goto a
a2:
	a1 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	b0 = a1
a5:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto C
a4:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto C
	}
	b0 = bZ
	goto a5
D:
	if p == 0 {
		goto E
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto E
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c6 {
		goto F
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c7
	if c7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if q == 0 {
		l = d
		n = j
		i = c
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c8 {
		l = d
		n = j
		i = c
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c9
	if c9 != 0 {
		l = d
		n = j
		i = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dk = c
	goto V
a3:
	eK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[181])))
	eL = m.G5
	if Z != eL {
		goto a6
	}
	eM = m.G5
	if d != eM {
		goto k
	}
G:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[182])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[183])))
	eX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a4, eX)
	a = m.M
	if aa == b8 {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	C = aa
a9:
	e4 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[184])))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if ce == 0 {
		goto ba
	}
	e6 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, C, cd)
	a = m.M
	v = e6
bb:
	a6 = 212
	if v == 0 {
		e = c
		f = a6
		g = r
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e9 = m.G12
	if e8 == e9 {
		goto bc
	}
	D = v
	ao = ch
	ap = -2147483646
	aq = b + 84
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	cm = 0
	fa = Fn11533(m, D, aq, ap, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == cm {
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		goto I
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = co
	if co != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q != 0 {
		goto bd
	}
	e = c
	f = a6
	g = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto D
Z:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto c
aa:
	ft = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[184])))
	fu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cG == 0 {
		goto be
	}
	fv = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, E, cF)
	a = m.M
	s = fv
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	as = 214
	if s == 0 {
		e = c
		f = as
		g = r
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	fx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fy = m.G12
	if fx == fy {
		goto bg
	}
	ae = s
	F = 0
	cN = -2147483646
	cO = b + 80 | 4
bh:
	fz = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	fA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	if y == 0 {
		e = c
		f = as
		g = F
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cP + 1
bi:
	cQ = m.Env.PyObject_Vectorcall(m, ae, cO, cN, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	if F == 0 {
		goto J
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto J
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cV {
		goto ad
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW
	if cW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if cQ == be {
		e = c
		f = as
		g = be
		goto a
	}
	fB = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[186])))
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cY == 0 {
		goto bj
	}
	fD = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, h, cX, af)
	a = m.M
	cZ = fD
bk:
	c0 = 0
	if cZ < c0 {
		e = c
		f = as
		g = c0
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c2
	if c2 != 0 {
		goto c
	}
	c3 = af
	goto Z
bl:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto ae
	}
	fq = m.G22
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cD, fr)
	a = m.M
	if fs != 0 {
		goto bm
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cE
	dq = cE
	goto T
bn:
	e = c
	f = cx
	g = 0
	goto a
l:
	cB = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[182])))
	bb = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[183])))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bb, fp)
	a = m.M
	if ad == 0 {
		goto bl
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	E = ad
	goto aa
af:
	if cA == 0 {
		goto D
	}
	goto l
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if ba < 0 {
		goto bn
	}
	cA = ba
	goto af
bp:
	fn = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ba = fn
	goto ag
bq:
	if d == ab {
		goto l
	}
	fm = m.Env.PyUnicode_Equal(m, d, ab)
	a = m.M
	cA = base.B2i32(fm != 0)
	goto af
m:
	cx = 213
	w = m.Env.PyObject_RichCompare(m, d, ab, int32(2))
	a = m.M
	if w == 0 {
		e = c
		f = cx
		g = r
		goto a
	}
	fi = m.G18
	if w == fi {
		goto ai
	}
	fj = m.G17
	if w == fj {
		goto ai
	}
	fk = m.G5
	if w != fk {
		goto bp
	}
ai:
	fl = m.G18
	ba = base.B2i32(w == fl)
	goto ag
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G10
	if a9 == ff {
		goto m
	}
	fg = m.G26
	if a9 != fg {
		goto bs
	}
	if d == ab {
		goto l
	}
	goto m
ba:
	e7 = m.Env.PyObject_GetAttr(m, C, cd)
	a = m.M
	v = e7
	goto bb
bt:
	e = c
	f = 212
	g = r
	goto a
a7:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aj
	}
	e1 = m.G22
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cb, e2)
	a = m.M
	if e3 != 0 {
		goto bu
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	e = c
	f = 212
	g = cc
	goto a
bv:
	e = c
	f = b4
	g = 0
	goto a
bw:
	eY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[186])))
	eZ = m.G5
	if ab != eZ {
		goto br
	}
	e0 = m.G5
	if d != e0 {
		goto m
	}
	goto l
ak:
	if b7 == 0 {
		goto bw
	}
	goto G
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto am
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	if a3 < 0 {
		goto bv
	}
	b7 = a3
	goto ak
bx:
	eV = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	a3 = eV
	goto al
by:
	if d == Z {
		goto G
	}
	eU = m.Env.PyUnicode_Equal(m, d, Z)
	a = m.M
	b7 = base.B2i32(eU != 0)
	goto ak
k:
	b4 = 211
	u = m.Env.PyObject_RichCompare(m, d, Z, int32(2))
	a = m.M
	if u == 0 {
		e = c
		f = b4
		g = r
		goto a
	}
	eQ = m.G18
	if u == eQ {
		goto an
	}
	eR = m.G17
	if u == eR {
		goto an
	}
	eS = m.G5
	if u != eS {
		goto bx
	}
an:
	eT = m.G18
	a3 = base.B2i32(u == eT)
	goto al
a6:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eN = m.G10
	if a2 == eN {
		goto k
	}
	eO = m.G26
	if a2 != eO {
		goto bz
	}
	if d == Z {
		goto G
	}
	goto k
bz:
	eP = m.G27
	if a2 == eP {
		goto by
	}
	goto k
aj:
	a5 = Fn11549(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	if a5 == 0 {
		goto bt
	}
	C = a5
	goto a9
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bc:
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	ac = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ci {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ci + 1
bA:
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj + 1
bB:
	a7 = 3
	a8 = b + 80
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		D = ac
		ao = P
		ap = a7
		aq = a8
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		D = ac
		ao = P
		ap = a7
		aq = a8
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = ac
	ao = P
	ap = a7
	aq = a8
	goto H
bd:
	fb = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[181])))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if cs == 0 {
		goto bC
	}
	fd = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, h, cr, Q)
	a = m.M
	ct = fd
bD:
	cu = 0
	if ct < cu {
		e = c
		f = a6
		g = cu
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw == 0 {
		c3 = Q
		goto Z
	}
	goto c
bC:
	fe = m.Env.PyObject_SetAttr(m, h, cr, Q)
	a = m.M
	ct = fe
	goto bD
bs:
	fh = m.G27
	if a9 == fh {
		goto bq
	}
	goto m
ae:
	bc = Fn11549(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	if bc == 0 {
		dq = r
		goto T
	}
	E = bc
	goto aa
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
be:
	fw = m.Env.PyObject_GetAttr(m, E, cF)
	a = m.M
	s = fw
	goto bf
bg:
	at = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cJ + 1
bE:
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	ae = at
	F = bd
	cN = 3
	cO = b + 80
	goto bh
bj:
	fE = m.Env.PyObject_SetAttr(m, h, cX, af)
	a = m.M
	cZ = fE
	goto bk
aV:
	fH = m.Env.PyObject_GetAttr(m, h, da)
	a = m.M
	o = fH
	goto aW
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dd + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	au = m.Env.PyObject_VectorcallMethod(m, fJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto K
	}
	bg = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		dg = bg
		goto bH
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto K
	}
	dg = df
bH:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if au == 0 {
		e = i
		f = dc
		g = Y
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn11515(m, fK)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	fL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11515(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	fM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11515(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	Fn11701(m, X, p, B, q)
	a = m.M
	dk = i
	goto V
}
func Fn11705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, eZ, b, j, e0, br, aN, aO, aP, bs, e1, e2, e3, aQ, bt, bu int32
	var e4, bv, e5, bw, r, bx, e6, by, e7, bz, s, bA, e8, bB, e9, bC int32
	var t, bD, fa, bE, fb, bF, u, bG, fc, bH, fd, bI, v, bJ, fe, bK int32
	var ff, bL, w, bM, fg, bN, fh, bO, x, bP, fi, bQ, fj, bR, y, bS int32
	var fk, bT, fl, bU, z, bV, fm, bW, fn, bX, A, bY, fo, bZ, fp, b0 int32
	var B, b1, fq, b2, fr, b3, C, b4, fs, b5, ft, b6, D, b7, fu, b8 int32
	var fv, b9, E, ca, fw, cb, fx, cc, F, cd, fy, ce, fz, cf, G, cg int32
	var fA, ch, fB, ci, H, cj, fC, ck, fD, cl, I, cm, fE, cn, fF, co int32
	var J, cp, fG, cq, fH, cr, K, cs, fI, ct, fJ, cu, L, cv, fK, cw int32
	var fL, cx, N, cy, fM, cz, fN, cA, O, cB, fO, cC, fP, aR, cD, aS int32
	var cE, aT, cF, aU, cG, fQ, cH, fR, cI, P, cJ, fS, cK, fT, cL, Q int32
	var cM, fU, cN, fV, cO, R, cP, fW, cQ, fX, cR, S, cS, fY, cT, fZ int32
	var cU, T, cV, f0, cW, f1, cX, U, cY, f2, cZ, f3, c0, V, c1, f4 int32
	var c2, f5, c3, W, c4, f6, c5, f7, c6, X, c7, f8, c8, f9, c9, Y int32
	var da, ga, db, gb, dc, Z, dd, gc, de, gd, df, aa, dg, ge, dh, gf int32
	var di, ab, dj, gg, dk, gh, dl, ac, dm, gi, dn, gj, do, ad, dp, gk int32
	var dq, gl, dr, ae, ds, gm, dt, gn, du, af, dv, gp, dw, gq, dx, ag int32
	var dy, gr, dz, gs, dA, ah, dB, gt, dC, gu, dD, ai, dE, gv, dF, gw int32
	var dG, aj, dH, gx, dI, gy, dJ, ak, dK, gz, dL, gA, dM, al, dN, gB int32
	var dO, gC, l, gD, dP, dQ, gE, gF, gG, aV, aW, am, dR, dS, dT, dU int32
	var dV, dW, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, dX, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, dY, gH, gI, bl, gJ, n, dZ, d0, gK, gL, gM, d1, i, g int32
	var c, d2, d3, gN, gO, gP, d4, gQ, gR, gS, d5, gT, gU, gV, d6, gW int32
	var gX, gY, d7, gZ, g0, g1, d8, g2, g3, g4, d9, g5, g6, g7, ea, g8 int32
	var g9, ha, eb, hb, hc, hd, ec, he, hf, hg, ed, hh, hi, hj, ee, hk int32
	var hl, hm, ef, hn, ho, hp, eg, hq, hr, hs, eh, ht, hu, hv, ei, hw int32
	var hx, hy, ej, hz, hA, hB, ek, hC, hD, hE, el, hF, hG, hH, em, hI int32
	var hJ, hK, en, hL, hM, hN, eo, hO, hP, hQ, ep, hR, hS, hT, eq, hU int32
	var hV, hW, er, hX, hY, hZ, bm, bn, es, et, eu, ev, ew, ex, o, bo int32
	var h, ey, ez, eA, eB, eC, eD, h0, h1, aK, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, h2, bp, aL, eM, d, e, f, eN, eO, eP, eQ, eR, eS, eT int32
	var k, bq, aM, eU, eV, eW, eX, eY, p int32
	_ = gG
	q = 0
	eZ = m.G0
	b = eZ - 256
	m.G0 = b
	base.MemoryFill(m, b+144, q, int32(100))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == q {
		p = q
		goto c
	}
	e0 = m.G1
	base.MemoryCopy(m, b+32, e0+943248, int32(104))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < aN {
		aV = aN
		goto m
	}
	if aO == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70634
	gD = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gD
	if -1 < l2 {
		goto A
	}
	dP = l + 7219
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dP
	if -1 < l2 {
		goto C
	}
	dQ = l + 27635
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dQ
	gE = m.G15
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, l+124861, b)
	a = m.M
	aV = 0
m:
	aW = aV
E:
	am = *(*int32)(unsafe.Add(a, uint32(b+144+aW)))
	if am == 0 {
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
e:
	dT = aW + 4
	if dT != 100 {
		aW = dT
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	dW = m.G1
	Fn11546(m, dW+70615, 221, dW+2541)
	a = m.M
	p = q
c:
	m.G0 = b + 256
	return p
f:
	dY = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gI = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[182])))
	bl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[188])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bl, gJ)
	a = m.M
	if n == 0 {
		goto F
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dZ {
		i = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ + 1
	i = n
p:
	g = 303
	c = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if c != 0 {
		goto G
	}
	d2 = 0
	d = d2
	e = d2
	f = g
a:
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eS
	if eS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	eT = m.G1
	Fn11546(m, eT+70615, f, eT+2541)
	a = m.M
	k = 0
b:
	bq = 0
H:
	aM = *(*int32)(unsafe.Add(a, uint32(b+144+bq)))
	if aM == 0 {
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eU {
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	if eV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
i:
	eW = bq + 4
	if eW != 100 {
		bq = eW
		goto H
	}
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		p = k
		goto c
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY != 0 {
		p = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = k
	goto c
d:
	dX = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dX
	aX = an
	aY = ao
	aZ = ap
	a0 = aq
	a1 = ar
	a2 = as
	a3 = at
	a4 = au
	a5 = av
	a6 = aw
	a7 = ax
	a8 = ay
	a9 = az
	ba = aA
	bb = aB
	bc = aC
	bd = aD
	be = aE
	bf = aF
	bg = aG
	bh = aH
	bi = aI
	bj = aJ
	bk = dX
	goto f
l:
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto z
	}
n:
	e1 = m.G1
	e2 = Fn11665(m, l3, l1+l2<<2, b+32, j, b+144, l2, aO, e1+70634, 1)
	a = m.M
	if e2 < 0 {
		aV = aN
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if e3 != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bt {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bt + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
K:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bu != 0 {
		r = bu
		goto M
	}
	e4 = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bv {
		goto N
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bv + 1
N:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	r = bw
M:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		s = bx
		goto O
	}
	e6 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < by {
		goto P
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = by + 1
P:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	s = bz
O:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA != 0 {
		t = bA
		goto Q
	}
	e8 = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bB {
		goto R
	}
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = bB + 1
R:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	t = bC
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bD != 0 {
		u = bD
		goto S
	}
	fa = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bE {
		goto T
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = bE + 1
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	u = bF
S:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bG != 0 {
		v = bG
		goto U
	}
	fc = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bH {
		goto V
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = bH + 1
V:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bI
	v = bI
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bJ != 0 {
		w = bJ
		goto W
	}
	fe = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bK {
		goto X
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = bK + 1
X:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	w = bL
W:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bM != 0 {
		x = bM
		goto Y
	}
	fg = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bN {
		goto Z
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bN + 1
Z:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	x = bO
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bP != 0 {
		y = bP
		goto aa
	}
	fi = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bQ {
		goto ab
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bQ + 1
ab:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	y = bR
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bS != 0 {
		z = bS
		goto ac
	}
	fk = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bT {
		goto ad
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = bT + 1
ad:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bU
	z = bU
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bV != 0 {
		A = bV
		goto ae
	}
	fm = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bW {
		goto af
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bW + 1
af:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bX
	A = bX
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bY != 0 {
		B = bY
		goto ag
	}
	fo = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bZ {
		goto ah
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bZ + 1
ah:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0
	B = b0
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if b1 != 0 {
		C = b1
		goto ai
	}
	fq = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < b2 {
		goto aj
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = b2 + 1
aj:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	C = b3
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b4 != 0 {
		D = b4
		goto ak
	}
	fs = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < b5 {
		goto al
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = b5 + 1
al:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b6
	D = b6
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 != 0 {
		E = b7
		goto am
	}
	fu = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < b8 {
		goto an
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = b8 + 1
an:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b9
	E = b9
am:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ca != 0 {
		F = ca
		goto ao
	}
	fw = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < cb {
		goto ap
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = cb + 1
ap:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cc
	F = cc
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cd != 0 {
		G = cd
		goto aq
	}
	fy = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ce {
		goto ar
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = ce + 1
ar:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cf
	G = cf
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cg != 0 {
		H = cg
		goto as
	}
	fA = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ch {
		goto at
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = ch + 1
at:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ci
	H = ci
as:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cj != 0 {
		I = cj
		goto au
	}
	fC = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < ck {
		goto av
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = ck + 1
av:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cl
	I = cl
au:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cm != 0 {
		J = cm
		goto aw
	}
	fE = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < cn {
		goto ax
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = cn + 1
ax:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = co
	J = co
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cp != 0 {
		K = cp
		goto ay
	}
	fG = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cq {
		goto az
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cq + 1
az:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cr
	K = cr
ay:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cs != 0 {
		L = cs
		goto aA
	}
	fI = m.G18
	ct = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ct {
		goto aB
	}
	fJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ct + 1
aB:
	cu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cu
	L = cu
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cv != 0 {
		N = cv
		goto aC
	}
	fK = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cw {
		goto aD
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cw + 1
aD:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cx
	N = cx
aC:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy != 0 {
		O = cy
		goto aE
	}
	fM = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cz {
		goto aF
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = cz + 1
aF:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cA
	O = cA
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cB != 0 {
		aX = s
		aY = r
		aZ = t
		a0 = u
		a1 = v
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		ba = E
		bb = F
		bc = G
		bd = H
		be = I
		bf = J
		bg = K
		bh = L
		bi = N
		bj = O
		bk = cB
		goto f
	}
	fO = m.G18
	cC = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cC {
		an = s
		ao = r
		ap = t
		aq = u
		ar = v
		as = w
		at = x
		au = y
		av = z
		aw = A
		ax = B
		ay = C
		az = D
		aA = E
		aB = F
		aC = G
		aD = H
		aE = I
		aF = J
		aG = K
		aH = L
		aI = N
		aJ = O
		goto d
	}
	fP = m.G18
	*(*int32)(unsafe.Add(a, uint32(fP))) = cC + 1
	an = s
	ao = r
	ap = t
	aq = u
	ar = v
	as = w
	at = x
	au = y
	av = z
	aw = A
	ax = B
	ay = C
	az = D
	aA = E
	aB = F
	aC = G
	aD = H
	aE = I
	aF = J
	aG = K
	aH = L
	aI = N
	aJ = O
	goto d
y:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cG != 0 {
		P = cG
		goto aH
	}
	fQ = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cH {
		goto aI
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cH + 1
aI:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	P = cI
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cJ != 0 {
		Q = cJ
		goto aJ
	}
	fS = m.G5
	cK = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cK {
		goto aK
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cK + 1
aK:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	Q = cL
aJ:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cM != 0 {
		R = cM
		goto aL
	}
	fU = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cN {
		goto aM
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = cN + 1
aM:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	R = cO
aL:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cP != 0 {
		S = cP
		goto aN
	}
	fW = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < cQ {
		goto aO
	}
	fX = m.G5
	*(*int32)(unsafe.Add(a, uint32(fX))) = cQ + 1
aO:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	S = cR
aN:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cS != 0 {
		T = cS
		goto aP
	}
	fY = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < cT {
		goto aQ
	}
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cT + 1
aQ:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	T = cU
aP:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cV != 0 {
		U = cV
		goto aR
	}
	f0 = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < cW {
		goto aS
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = cW + 1
aS:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	U = cX
aR:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cY != 0 {
		V = cY
		goto aT
	}
	f2 = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < cZ {
		goto aU
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = cZ + 1
aU:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c0
	V = c0
aT:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if c1 != 0 {
		W = c1
		goto aV
	}
	f4 = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < c2 {
		goto aW
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = c2 + 1
aW:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c3
	W = c3
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if c4 != 0 {
		X = c4
		goto aX
	}
	f6 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < c5 {
		goto aY
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = c5 + 1
aY:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c6
	X = c6
aX:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if c7 != 0 {
		Y = c7
		goto aZ
	}
	f8 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < c8 {
		goto a0
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = c8 + 1
a0:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	Y = c9
aZ:
	da = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if da != 0 {
		Z = da
		goto a1
	}
	ga = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < db {
		goto a2
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = db + 1
a2:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	Z = dc
a1:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dd != 0 {
		aa = dd
		goto a3
	}
	gc = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < de {
		goto a4
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = de + 1
a4:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	aa = df
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dg != 0 {
		ab = dg
		goto a5
	}
	ge = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < dh {
		goto a6
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = dh + 1
a6:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = di
	ab = di
a5:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dj != 0 {
		ac = dj
		goto a7
	}
	gg = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < dk {
		goto a8
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = dk + 1
a8:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dl
	ac = dl
a7:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dm != 0 {
		ad = dm
		goto a9
	}
	gi = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < dn {
		goto ba
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = dn + 1
ba:
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = do
	ad = do
a9:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dp != 0 {
		ae = dp
		goto bb
	}
	gk = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < dq {
		goto bc
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = dq + 1
bc:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dr
	ae = dr
bb:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ds != 0 {
		af = ds
		goto bd
	}
	gm = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < dt {
		goto be
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = dt + 1
be:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = du
	af = du
bd:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dv != 0 {
		ag = dv
		goto bf
	}
	gp = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < dw {
		goto bg
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = dw + 1
bg:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dx
	ag = dx
bf:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dy != 0 {
		ah = dy
		goto bh
	}
	gr = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < dz {
		goto bi
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = dz + 1
bi:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dA
	ah = dA
bh:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dB != 0 {
		ai = dB
		goto bj
	}
	gt = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < dC {
		goto bk
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = dC + 1
bk:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dD
	ai = dD
bj:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dE != 0 {
		aj = dE
		goto bl
	}
	gv = m.G18
	dF = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < dF {
		goto bm
	}
	gw = m.G18
	*(*int32)(unsafe.Add(a, uint32(gw))) = dF + 1
bm:
	dG = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	aj = dG
bl:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dH != 0 {
		ak = dH
		goto bn
	}
	gx = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < dI {
		goto bo
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = dI + 1
bo:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dJ
	ak = dJ
bn:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dK != 0 {
		al = dK
		goto bp
	}
	gz = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < dL {
		goto bq
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = dL + 1
bq:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dM
	al = dM
bp:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN != 0 {
		aX = Q
		aY = P
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = Y
		a7 = Z
		a8 = aa
		a9 = ab
		ba = ac
		bb = ad
		bc = ae
		bd = af
		be = ag
		bf = ah
		bg = ai
		bh = aj
		bi = ak
		bj = al
		bk = dN
		goto f
	}
	gB = m.G18
	dO = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < dO {
		an = Q
		ao = P
		ap = R
		aq = S
		ar = T
		as = U
		at = V
		au = W
		av = X
		aw = Y
		ax = Z
		ay = aa
		az = ab
		aA = ac
		aB = ad
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = ak
		aJ = al
		goto d
	}
	gC = m.G18
	*(*int32)(unsafe.Add(a, uint32(gC))) = dO + 1
	an = Q
	ao = P
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = W
	av = X
	aw = Y
	ax = Z
	ay = aa
	az = ab
	aA = ac
	aB = ad
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = ak
	aJ = al
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cF + 1
	aU = aT
	goto j
I:
	aS = *(*int32)(unsafe.Add(a, uint32(br)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cE {
		aU = aS
		goto j
	}
	aT = aS
	cF = cE
	goto r
J:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cD < 1073741824 {
		aT = aR
		cF = cD
		goto r
	}
	aU = aR
	goto j
A:
	dP = l + 6745
	goto B
C:
	dQ = l + 125320
	goto D
s:
	if 1073741823 < bp {
		k = aL
		goto b
	}
	eM = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eM
	if eM != 0 {
		k = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = aL
	goto b
br:
	eL = m.G1
	Fn11546(m, eL+70615, 329, eL+2541)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = h2
	aL = 0
	goto s
k:
	eK = m.G1
	Fn11546(m, eK+70615, 301, eK+2541)
	a = m.M
	k = 0
	goto b
F:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bs
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, d0, gL)
	a = m.M
	if gM == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	d1 = Fn11549(m, bl)
	a = m.M
	if d1 == 0 {
		goto k
	}
	i = d1
	goto p
G:
	d3 = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[189])))
	gP = m.Env.PyDict_SetItem(m, c, gO, aY)
	a = m.M
	if !(d3 <= gP) {
		d = d3
		e = c
		f = g
		goto a
	}
	d4 = 0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[190])))
	gS = m.Env.PyDict_SetItem(m, c, gR, aX)
	a = m.M
	if !(d4 <= gS) {
		d = d4
		e = c
		f = g
		goto a
	}
	d5 = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[191])))
	gV = m.Env.PyDict_SetItem(m, c, gU, aZ)
	a = m.M
	if !(d5 <= gV) {
		d = d5
		e = c
		f = g
		goto a
	}
	d6 = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[192])))
	gY = m.Env.PyDict_SetItem(m, c, gX, a0)
	a = m.M
	if !(d6 <= gY) {
		d = d6
		e = c
		f = g
		goto a
	}
	d7 = 0
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[181])))
	g1 = m.Env.PyDict_SetItem(m, c, g0, a1)
	a = m.M
	if !(d7 <= g1) {
		d = d7
		e = c
		f = g
		goto a
	}
	d8 = 0
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[186])))
	g4 = m.Env.PyDict_SetItem(m, c, g3, a2)
	a = m.M
	if !(d8 <= g4) {
		d = d8
		e = c
		f = g
		goto a
	}
	d9 = 0
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[193])))
	g7 = m.Env.PyDict_SetItem(m, c, g6, a3)
	a = m.M
	if !(d9 <= g7) {
		d = d9
		e = c
		f = g
		goto a
	}
	ea = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[194])))
	ha = m.Env.PyDict_SetItem(m, c, g9, a4)
	a = m.M
	if !(ea <= ha) {
		d = ea
		e = c
		f = g
		goto a
	}
	eb = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[195])))
	hd = m.Env.PyDict_SetItem(m, c, hc, a5)
	a = m.M
	if !(eb <= hd) {
		d = eb
		e = c
		f = g
		goto a
	}
	ec = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[196])))
	hg = m.Env.PyDict_SetItem(m, c, hf, a6)
	a = m.M
	if !(ec <= hg) {
		d = ec
		e = c
		f = g
		goto a
	}
	ed = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[197])))
	hj = m.Env.PyDict_SetItem(m, c, hi, a7)
	a = m.M
	if !(ed <= hj) {
		d = ed
		e = c
		f = g
		goto a
	}
	ee = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[198])))
	hm = m.Env.PyDict_SetItem(m, c, hl, a8)
	a = m.M
	if !(ee <= hm) {
		d = ee
		e = c
		f = g
		goto a
	}
	ef = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[199])))
	hp = m.Env.PyDict_SetItem(m, c, ho, a9)
	a = m.M
	if !(ef <= hp) {
		d = ef
		e = c
		f = g
		goto a
	}
	eg = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[200])))
	hs = m.Env.PyDict_SetItem(m, c, hr, ba)
	a = m.M
	if !(eg <= hs) {
		d = eg
		e = c
		f = g
		goto a
	}
	eh = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[201])))
	hv = m.Env.PyDict_SetItem(m, c, hu, bb)
	a = m.M
	if !(eh <= hv) {
		d = eh
		e = c
		f = g
		goto a
	}
	ei = 0
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[202])))
	hy = m.Env.PyDict_SetItem(m, c, hx, bc)
	a = m.M
	if !(ei <= hy) {
		d = ei
		e = c
		f = g
		goto a
	}
	ej = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[203])))
	hB = m.Env.PyDict_SetItem(m, c, hA, bd)
	a = m.M
	if !(ej <= hB) {
		d = ej
		e = c
		f = g
		goto a
	}
	ek = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[204])))
	hE = m.Env.PyDict_SetItem(m, c, hD, be)
	a = m.M
	if !(ek <= hE) {
		d = ek
		e = c
		f = g
		goto a
	}
	el = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[205])))
	hH = m.Env.PyDict_SetItem(m, c, hG, bf)
	a = m.M
	if !(el <= hH) {
		d = el
		e = c
		f = g
		goto a
	}
	em = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[206])))
	hK = m.Env.PyDict_SetItem(m, c, hJ, bg)
	a = m.M
	if !(em <= hK) {
		d = em
		e = c
		f = g
		goto a
	}
	en = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[207])))
	hN = m.Env.PyDict_SetItem(m, c, hM, bh)
	a = m.M
	if !(en <= hN) {
		d = en
		e = c
		f = g
		goto a
	}
	eo = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[208])))
	hQ = m.Env.PyDict_SetItem(m, c, hP, bi)
	a = m.M
	if !(eo <= hQ) {
		d = eo
		e = c
		f = g
		goto a
	}
	ep = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[209])))
	hT = m.Env.PyDict_SetItem(m, c, hS, bj)
	a = m.M
	if !(ep <= hT) {
		d = ep
		e = c
		f = g
		goto a
	}
	eq = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[210])))
	hW = m.Env.PyDict_SetItem(m, c, hV, bk)
	a = m.M
	if !(eq <= hW) {
		d = eq
		e = c
		f = g
		goto a
	}
	er = 0
	hX = Fn11706(m, c, j)
	a = m.M
	if !(er <= hX) {
		d = c
		e = er
		f = 327
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hZ = m.G12
	if hY == hZ {
		goto bt
	}
	ew = b + 36
	ex = -2147483647
	o = i
	bo = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	h = Fn11533(m, o, ew, ex, c)
	a = m.M
	Fn11515(m, bo)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto t
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto u
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if h == 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eC {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eC + 1
bv:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eD
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aK = m.Env.PyObject_VectorcallMethod(m, h1, b+32, int32(-2147483647), eD)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eE {
		goto v
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eF
	if eF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aK == 0 {
		goto br
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	eI = *(*int32)(unsafe.Add(a, uint32(h)))
	if eI <= 1073741823 {
		goto bw
	}
	k = h
	goto b
bt:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < es {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = es + 1
bx:
	et = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < et {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = et + 1
by:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto x
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	ew = b + 32
	ex = 2
	o = bm
	bo = bn
	goto bu
bw:
	eJ = eI + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ
	bp = eJ
	aL = h
	goto s
}
