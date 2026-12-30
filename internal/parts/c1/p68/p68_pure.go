//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p67"
	"unsafe"
)

func Fn354(m *base.Module, l0 int32) int32 {
	a := m.M
	var dB, e, dC, aY, dD, dE, dF, aZ, a0, al, ay, a1, a2, a3, a4, a5 int32
	var a6, az, dG, dH, dI, dJ, aA, a7, aB, a8, dK, a9, aC, dL, ba, dM int32
	var bb, bc, bd, be, bf, bg, bh, aD, h, J, bi, bj, aE, dN, dO, C int32
	var am, o, dP, dQ, bk, bl, dR, bm, bn, aF, K, dS, dT, aG, an, aH int32
	var aI, ao, ap, aJ, aK, aq, aL, dU, dV, bo, bp, ar, dW, as, bq, br int32
	var dX, bs, bt, aM, at, bu, dY, bv, bw, aN, aO, bx, by, bz, bA, bB int32
	var aP, L, dZ, d0, d1, bC, N, d2, bD, d3, bE, d4, bF, d5, bG, bH int32
	var d6, O, P, bI, bJ, bK, bL, bM, d7, bN, d8, d9, ea, eb, bO, Q int32
	var bP, bQ, bR, bS, ec, ed, bT, ee, ef, eg, eh, aQ, ei, ej, ek, el int32
	var aR, em, en, bU, eo, ep, eq, er, bV, es, bW, et, eu, R, ev, ew int32
	var ex, ey, ez, d, D, bX, eA, eB, eC, bY, bZ, E, b0, eD, eE, eF int32
	var b1, b2, S, eG, eH, eI, eJ, i, eK, eL, aS, b3, b4, eM, eN, eO int32
	var b5, b6, T, eP, eQ, eR, eS, p, eT, b7, eU, eV, eW, b8, b9, U int32
	var eX, eY, eZ, e0, q, e1, ca, e2, e3, e4, cb, cc, V, e5, e6, j int32
	var e7, e8, W, cd, au, ce, cf, cg, ch, ci, cj, X, e9, fa, fb, fc int32
	var r, fd, ck, fe, ff, fg, cl, cm, Y, fh, fi, k, fj, fk, l, fl int32
	var fm, Z, fn, av, cn, co, cp, cq, cr, cs, ct, cu, aa, fo, fp, fq int32
	var fr, s, fs, cv, ft, fu, fv, cw, cx, ab, fw, fx, n, fy, fz, ac int32
	var fA, fB, aw, cy, cz, cA, cB, cC, cD, ad, fC, fD, fE, fF, t, fG int32
	var cE, fH, fI, fJ, cF, cG, aT, fK, fL, fM, fN, fO, cH, fP, fQ, cI int32
	var fR, fS, fT, fU, u, cJ, fV, fW, fX, fY, cK, cL, ae, fZ, f0, f1 int32
	var f2, v, f3, cM, f4, f5, f6, cN, cO, af, f7, f8, f9, ga, w, gb int32
	var cP, gc, gd, ge, cQ, cR, ag, gf, gg, gh, gi, x, gj, cS, gk, gl int32
	var gm, cT, cU, ah, gn, gp, gq, gr, y, gs, cV, gt, gu, gv, cW, cX int32
	var F, cY, gw, gx, gy, cZ, c0, G, c1, gz, gA, gB, c2, c3, H, c4 int32
	var gC, gD, gE, c5, c6, ai, gF, gG, gH, gI, z, gJ, c7, gK, gL, gM int32
	var c8, c9, aj, gN, gO, gP, gQ, A, gR, da, gS, gT, gU, db, dc, ak int32
	var gV, gW, gX, gY, B, gZ, dd, g0, g1, g2, de, df, I, dg, g3, g4 int32
	var g5, dh, di, dj, dk, dl, dm, dn, do, dp, dq, f, g, dr, ds, dt int32
	var g6, g7, g8, aU, aV, du, dv, b, c, g9, dw, ha, hb, aW, dx, ax int32
	var hc, dy, dz, hd, he, hf, hg, hh, hi, dA, aX int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dK, eK, eT, e1, fd, fs, fG, f3, gb, gj, gs, gJ, gR, gZ
	dB = m.G0
	e = dB - 256
	m.G0 = e
	dC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[0])))
	if aY == 0 {
		goto R
	}
	if aY != l0 {
		goto S
	}
	aX = 0
g:
	m.G0 = e + 256
	return aX
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + 1
T:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[0]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1]))) = al
	ay = 0
	if al != 0 {
		goto U
	}
	b = 1
	c = ay
a:
	g9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[0])))
	if dw == 0 {
		goto V
	}
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[1])))
	if c^1|base.B2i32(hb == 0) != 0 {
		ax = dw
		goto W
	}
	aW = m.G1
	Fn363(m, aW+52309, b, aW+2861)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	if dx == 0 {
		goto d
	}
	ax = dx
W:
	hc = m.G1
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[0]))) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dy {
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz
	if dz != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
d:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[0])))
	if hi != 0 {
		goto X
	}
	dA = -1
Y:
	aX = dA
	goto g
S:
	dD = m.G1
	dE = m.G6
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetString(m, dF, dD+96403)
	a = m.M
	aX = -1
	goto g
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + 1
Z:
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[2]))) = a3
	if a3 == 0 {
		b = 1
		c = ay
		goto a
	}
	a4 = m.G1
	a5 = m.Env.PyImport_AddModuleRef(m, a4+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3]))) = a5
	if a5 == 0 {
		b = 1
		c = ay
		goto a
	}
	a6 = 0
	az = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	dI = m.Env.PyObject_SetAttrString(m, dG, az+79331, dH)
	a = m.M
	if !(a6 <= dI) {
		b = 1
		c = a6
		goto a
	}
	dJ = m.G7
	aA = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if aA&-65536 == 51314688 {
		goto aa
	}
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(aA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(aA)>>(uint(a7)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aB + 52314
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aB + 50919
	a8 = e + 48
	dK = m.Env.PyOS_snprintf(m, a8, int32(200), aB+70480, e+a7)
	a = m.M
	a9 = 1
	aC = 0
	dL = m.Env.PyErr_WarnEx(m, aC, a8, a9)
	a = m.M
	if dL < aC {
		b = a9
		c = aC
		goto a
	}
aa:
	ba = 0
	dM = m.G1
	bb = m.Env.PyTuple_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[4]))) = bb
	if bb == 0 {
		b = 1
		c = ba
		goto a
	}
	bc = 0
	bd = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, bd+99017, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5]))) = be
	if be == 0 {
		b = 1
		c = bc
		goto a
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyUnicode_FromStringAndSize(m, bg+99017, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[6]))) = bh
	if bh == 0 {
		b = 1
		c = bf
		goto a
	}
	aD = 0
	h = m.Env.PyBytes_FromStringAndSize(m, aD, int32(2135))
	a = m.M
	if h == aD {
		b = 1
		c = aD
		goto a
	}
	J = h + 16
	bi = 0
	bj = bi
	aE = bi
ab:
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+104736+aE))))
	C = bj
	am = dO | 65280
	o = aE + 1
ac:
	if am&1 == 0 {
		goto ad
	}
	dP = m.G1
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+104736+o))))
	*(*uint8)(unsafe.Add(a, uint32(J+C))) = uint8(dQ)
	bk = 1
	ao = C + bk
	ap = o + bk
ae:
	if 2135 <= uint32(ao) {
		goto af
	}
	if am&512 == 0 {
		bj = ao
		aE = ap
		goto ab
	}
	C = ao
	am = int32(uint32(am) >> 1)
	o = ap
	goto ac
af:
	if ap != 1536 {
		goto ag
	}
	aJ = 0
	aK = aJ
	aq = aJ
	aL = aJ
ah:
	dU = m.G1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+104256+aq))))
	bo = dV & 127
	bp = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, J+aK, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ar
	if ar == bp {
		as = ar
		goto h
	}
	if uint32(aL) < 14 {
		as = ar
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	as = dW
h:
	if as != 0 {
		goto ai
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	b = 1
	c = 0
	goto a
ad:
	bl = o + 2
	dR = m.G1
	bm = dR + 104736 + o
	bn = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	aF = bn & 255
	K = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if bn <= -1 {
		goto aj
	}
	aG = bl
	an = K
	aH = aF
j:
	aI = an + 3
	if aI == 0 {
		goto ak
	}
	base.MemoryCopy(m, J+C, J+(C-(aH+an))+-3, aI)
ak:
	ao = aI + C
	ap = aG
	goto ae
aj:
	if !(base.I32_extend8_s(K) < 0) {
		aG = bl
		an = K & 31
		aH = K<<2&384 + aF
		goto j
	}
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+104736+o+2))))
	aG = o + 3
	an = dT
	aH = K<<7&16256 + aF
	goto j
ag:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+69012)
	a = m.M
	aU = 1
	aV = 0
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		b = aU
		c = aV
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		b = aU
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aU
	c = aV
	goto a
al:
	aM = bs
	at = -52
am:
	bu = m.G1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bu+104672+at+52))))
	bv = dY & 511
	bw = m.Env.PyBytes_FromStringAndSize(m, J+aM, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu+878164+at+600))) = bw
	if bw != 0 {
		goto an
	}
	aN = 1
	aO = 0
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		b = aN
		c = aO
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		b = aN
		c = aO
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = aN
	c = aO
	goto a
ai:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX+878164+aq+140))) = as
	bs = aK + bo
	bt = aL + 1
	if bt != 102 {
		aK = bs
		aq = aq + 4
		aL = bt
		goto ah
	}
	goto al
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aP = 140
ap:
	L = 0
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+878164+aP)))
	d1 = m.Env.PyObject_Hash(m, d0)
	a = m.M
	if d1 == -1 {
		goto aq
	}
	bC = aP + 4
	if bC == 600 {
		goto ar
	}
	aP = bC
	goto ap
an:
	bz = at + 4
	if bz != 0 {
		aM = aM + bv
		at = bz
		goto am
	}
	goto ao
ar:
	N = 1
	d2 = m.G1
	bD = m.Env.PyLong_FromLong(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[7]))) = bD
	if bD == 0 {
		b = N
		c = L
		goto a
	}
	d3 = m.G1
	bE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[8]))) = bE
	if bE == 0 {
		b = N
		c = L
		goto a
	}
	d4 = m.G1
	bF = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[9]))) = bF
	if bF == 0 {
		b = N
		c = L
		goto a
	}
	d5 = m.G1
	bG = m.Env.PyLong_FromLong(m, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[10]))) = bG
	if bG == 0 {
		b = N
		c = L
		goto a
	}
	bH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bH == 0 {
		goto e
	}
	d6 = m.G1
	O = m.Env.PyUnicode_FromStringAndSize(m, d6+86372, int32(9))
	a = m.M
	if O == 0 {
		goto e
	}
	P = m.Env.PyObject_GetItem(m, bH, O)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	if P == 0 {
		goto e
	}
	bK = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	if bK == -1 {
		goto e
	}
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[11]))) = bK
as:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea != 0 {
		goto c
	}
	eb = m.G10
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	bO = 1
	Q = m.Env.PyTuple_Pack(m, bO, e)
	a = m.M
	if Q == 0 {
		goto at
	}
	bP = m.G1
	bQ = Fn355(m, 0, bP+693040, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[12]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		bT = bQ
		goto au
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
av:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[12])))
	bT = ed
au:
	if bT != 0 {
		goto n
	}
at:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto n
	}
	b = 1
	c = bO
	goto a
aq:
	b = 1
	c = L
	goto a
e:
	bN = 1
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[11]))) = bN
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto as
	}
	b = 1
	c = bN
	goto a
c:
	dt = 1
	b = dt
	c = dt
	goto a
n:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef != 0 {
		goto c
	}
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[13])))
	if eh == 0 {
		goto aw
	}
	aQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[14])))
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	el = m.Env.PyObject_SetAttr(m, ei, ej, ek)
	a = m.M
	if el < 0 {
		goto c
	}
aw:
	aR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aR == 0 {
		goto c
	}
	em = m.G1
	en = m.Env.PyDict_GetItemString(m, aR, em+52314)
	a = m.M
	if en != 0 {
		goto ax
	}
	bU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[0])))
	ep = m.Env.PyDict_SetItemString(m, aR, bU+52314, eo)
	a = m.M
	if ep < 0 {
		goto c
	}
ax:
	eq = Fn356(m)
	a = m.M
	if eq < 0 {
		goto c
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = er
	bV = 1
	es = m.G1
	bW = m.Env.PyTuple_FromArray(m, e+48, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[16]))) = bW
	if bW == 0 {
		b = 1
		c = bV
		goto a
	}
	et = Fn357(m)
	a = m.M
	if et < 0 {
		goto c
	}
	eu = Fn358(m)
	a = m.M
	if eu < 0 {
		goto c
	}
	R = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ez
	d = 1
	D = Fn359(m, e+48)
	a = m.M
	if D == 0 {
		b = 7
		c = d
		goto a
	}
	bX = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[22])))
	eC = m.Env.PyDict_SetItem(m, eA, eB, D)
	a = m.M
	if 0 <= eC {
		goto ay
	}
	f = 7
	g = D
b:
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		b = f
		c = d
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		b = f
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = f
	c = d
	goto a
ay:
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		b = 10
		c = d
		goto a
	}
	b0 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[1])))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[23])))
	eF = m.Env.PyDict_SetItem(m, eD, eE, E)
	a = m.M
	if !(0 <= eF) {
		f = 10
		g = E
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	S = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	eH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	eI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	eJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	i = Fn360(m, S+692832, eG, eH, eI, eJ)
	a = m.M
	if i == 0 {
		b = 12
		c = d
		goto a
	}
	eK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	eL = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = aS
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b3 + 1
az:
	b4 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[1])))
	eN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	eO = m.Env.PyDict_SetItem(m, eM, eN, i)
	a = m.M
	if !(0 <= eO) {
		f = 12
		g = i
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	T = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[18])))
	eQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	eR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[1])))
	eS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	p = Fn360(m, T+692848, eP, eQ, eR, eS)
	a = m.M
	if p == 0 {
		b = 22
		c = d
		goto a
	}
	eT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	b7 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[1])))
	eV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[18])))
	eW = m.Env.PyDict_SetItem(m, eU, eV, p)
	a = m.M
	if !(0 <= eW) {
		f = 22
		g = p
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	U = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	eY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	e0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	q = Fn360(m, U+692864, eX, eY, eZ, e0)
	a = m.M
	if q == 0 {
		b = 28
		c = d
		goto a
	}
	e1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ca = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[27])))
	e4 = m.Env.PyDict_SetItem(m, e2, e3, q)
	a = m.M
	if !(0 <= e4) {
		f = 28
		g = q
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	V = 31
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[17])))
	j = Fn361(m, e6)
	a = m.M
	if j == 0 {
		b = V
		c = d
		goto a
	}
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[27])))
	W = Fn361(m, e8)
	a = m.M
	if W == 0 {
		goto aA
	}
	cd = m.G14
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = W
	au = Fn362(m, j, e+48|4, -2147483645)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if au == 0 {
		b = V
		c = d
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	X = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
	fa = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[24])))
	fb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[1])))
	fc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	r = Fn360(m, X+692880, e9, fa, fb, fc)
	a = m.M
	if r != 0 {
		goto aB
	}
	b = 33
	c = d
	goto a
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		b = ab
		c = d
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dq
	if dq != 0 {
		b = ab
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = ab
	c = d
	goto a
aA:
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		b = V
		c = d
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		b = V
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = V
	c = d
	goto a
aB:
	fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ck = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[1])))
	ff = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[29])))
	fg = m.Env.PyDict_SetItem(m, fe, ff, r)
	a = m.M
	if !(0 <= fg) {
		f = 33
		g = r
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	Y = 37
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[17])))
	k = Fn361(m, fi)
	a = m.M
	if k == 0 {
		b = Y
		c = d
		goto a
	}
	fj = m.G15
	fk = m.G11
	l = m.Env.PyNumber_Or(m, fk, fj)
	a = m.M
	if l == 0 {
		goto f
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[29])))
	Z = Fn361(m, fm)
	a = m.M
	if Z == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = Z
	fn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fn
	av = Fn362(m, k, e+52, -2147483646)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if av == 0 {
		b = Y
		c = d
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	aa = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[24])))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	s = Fn360(m, aa+692896, fo, fp, fq, fr)
	a = m.M
	if s != 0 {
		goto aE
	}
	b = 39
	c = d
	goto a
f:
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		b = Y
		c = d
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		b = Y
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = Y
	c = d
	goto a
aD:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
aE:
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	cv = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	fu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[31])))
	fv = m.Env.PyDict_SetItem(m, ft, fu, s)
	a = m.M
	if !(0 <= fv) {
		f = 39
		g = s
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ab = 42
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[17])))
	n = Fn361(m, fx)
	a = m.M
	if n == 0 {
		b = ab
		c = d
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[31])))
	ac = Fn361(m, fz)
	a = m.M
	if ac == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fB
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ac
	aw = Fn362(m, n, e+52, -2147483646)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto D
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aw == 0 {
		b = ab
		c = d
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cC {
		goto E
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cD
	if cD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[24])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[35])))
	t = Fn360(m, ad+692912, fC, fD, fE, fF)
	a = m.M
	if t == 0 {
		b = 46
		c = d
		goto a
	}
	fG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cE = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	fI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[34])))
	fJ = m.Env.PyDict_SetItem(m, fH, fI, t)
	a = m.M
	if !(0 <= fJ) {
		f = 46
		g = t
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	aT = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	fL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	fM = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[9])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 55
		c = d
		goto a
	}
	fO = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[37])))
	fP = m.G11
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cI == 0 {
		goto aF
	}
	fR = m.G11
	fS = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, fR, cH)
	a = m.M
	u = fS
aG:
	if u != 0 {
		goto aH
	}
	b = 56
	c = d
	goto a
aF:
	fT = m.G11
	fU = m.Env.PyObject_GetAttr(m, fT, cH)
	a = m.M
	u = fU
	goto aG
aH:
	cJ = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	fW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[38])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fY = m.Env.PyDict_SetItem(m, fV, fW, fX)
	a = m.M
	if !(0 <= fY) {
		f = 56
		g = u
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	ae = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	v = Fn360(m, ae+692928, fZ, f0, f1, f2)
	a = m.M
	if v == 0 {
		b = 60
		c = d
		goto a
	}
	f3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cM = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[39])))
	f6 = m.Env.PyDict_SetItem(m, f4, f5, v)
	a = m.M
	if !(0 <= f6) {
		f = 60
		g = v
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	af = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[41])))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[42])))
	w = Fn360(m, af+692944, f7, f8, f9, ga)
	a = m.M
	if w == 0 {
		b = 103
		c = d
		goto a
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[41])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, w)
	a = m.M
	if !(0 <= ge) {
		f = 103
		g = w
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto I
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ag = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	gg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[44])))
	x = Fn360(m, ag+692960, gf, gg, gh, gi)
	a = m.M
	if x == 0 {
		b = 106
		c = d
		goto a
	}
	gj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cS = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	gm = m.Env.PyDict_SetItem(m, gk, gl, x)
	a = m.M
	if !(0 <= gm) {
		f = 106
		g = x
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	ah = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[45])))
	gp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[24])))
	gq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	gr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[46])))
	y = Fn360(m, ah+692976, gn, gp, gq, gr)
	a = m.M
	if y == 0 {
		b = 112
		c = d
		goto a
	}
	gs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cV = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	gu = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[45])))
	gv = m.Env.PyDict_SetItem(m, gt, gu, y)
	a = m.M
	if !(0 <= gv) {
		f = 112
		g = y
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		b = 172
		c = d
		goto a
	}
	cY = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	gx = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[47])))
	gy = m.Env.PyDict_SetItem(m, gw, gx, F)
	a = m.M
	if !(0 <= gy) {
		f = 172
		g = F
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto L
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b = 173
		c = d
		goto a
	}
	c1 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[48])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, G)
	a = m.M
	if !(0 <= gB) {
		f = 173
		g = G
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c2 {
		goto M
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c3
	if c3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		b = 174
		c = d
		goto a
	}
	c4 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	gD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[49])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, H)
	a = m.M
	if !(0 <= gE) {
		f = 174
		g = H
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	ai = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	gG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	gH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	gI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[50])))
	z = Fn360(m, ai+692992, gF, gG, gH, gI)
	a = m.M
	if z == 0 {
		b = 178
		c = d
		goto a
	}
	gJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	c7 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	gL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[19])))
	gM = m.Env.PyDict_SetItem(m, gK, gL, z)
	a = m.M
	if !(0 <= gM) {
		f = 178
		g = z
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	aj = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[24])))
	gP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[1])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[51])))
	A = Fn360(m, aj+693008, gN, gO, gP, gQ)
	a = m.M
	if A == 0 {
		b = 196
		c = d
		goto a
	}
	gR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	da = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	gT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[20])))
	gU = m.Env.PyDict_SetItem(m, gS, gT, A)
	a = m.M
	if !(0 <= gU) {
		f = 196
		g = A
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ak = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[52])))
	B = Fn360(m, ak+693024, gV, gW, gX, gY)
	a = m.M
	if B == 0 {
		b = 208
		c = d
		goto a
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	dd = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[21])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, B)
	a = m.M
	if !(0 <= g2) {
		f = 208
		g = B
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto Q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto c
	}
	dg = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, I)
	a = m.M
	if !(0 <= g5) {
		f = 1
		g = I
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dh {
		goto d
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = di
	if di != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
V:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto d
	}
	he = m.G1
	hf = m.G3
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+52309)
	a = m.M
	goto d
X:
	dA = 0
	goto Y
}
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fy, b, fz, bn, bo, bZ, bp, fA, fB, x, aJ, fC, fD, fE, aK int32
	var b0, i, b1, b2, fF, bq, fG, Y, b3, aL, fH, fI, fJ, b4, b5, b6 int32
	var fK, fL, fM, b7, q, fN, fO, br, bs, b8, b9, ca, cb, Z, cc, H int32
	var cd, ce, c, cf, cg, ch, ci, cj, fP, bt, fQ, aa, ck, cl, fR, fS int32
	var fT, cm, r, fU, fV, bu, bv, cn, co, cp, cq, ab, cr, I, cs, g int32
	var ct, cu, cv, cw, cx, fW, fX, cy, cz, aM, cA, fY, cB, bw, cC, cD int32
	var ac, fZ, f0, f1, f2, bx, cE, cF, cG, f3, f4, f5, aN, cH, by, cI int32
	var bz, cJ, cK, ad, ae, cL, cM, k, cN, cO, f6, bA, w, af, cP, f7 int32
	var f8, cQ, cR, cS, cT, cU, d, e, cV, cW, f9, ga, cX, aO, cY, gb int32
	var gc, gd, ge, cZ, aP, c0, c1, gf, gg, gh, gi, c2, c3, c4, ag, f int32
	var gj, c5, gk, gl, gm, gn, ah, bB, c6, c7, gp, c8, gq, gr, gs, gt int32
	var gu, c9, gv, da, gw, ai, db, gx, dc, aQ, dd, de, gy, df, gz, dg int32
	var gA, gB, j, dh, gC, bC, gD, aj, di, dj, gE, gF, gG, dk, s, gH int32
	var dl, gI, dm, gJ, gK, t, bD, dn, do, gL, gM, bE, bF, dp, dq, dr int32
	var ds, ak, J, dt, du, gN, gO, n, dv, dw, dx, dy, gP, gQ, dz, aR int32
	var dA, gR, dB, gS, gT, gU, dC, aS, dD, dE, dF, dG, dH, dI, dJ, aT int32
	var dK, dL, dM, gV, bG, gW, al, dN, dO, gX, gY, gZ, dP, u, g0, dQ int32
	var g1, dR, bH, g2, g3, bI, dS, g4, g5, g6, g7, dT, dU, o, dV, dW int32
	var g8, g9, dX, aU, dY, ha, dZ, hb, hc, hd, bJ, aV, d0, d1, d2, d3 int32
	var d4, he, bK, hf, am, d5, d6, hg, hh, hi, d7, p, d8, d9, ea, hj int32
	var hk, hl, hm, hn, ho, hp, an, hq, hr, bL, bM, eb, ec, ed, ee, K int32
	var ef, eg, ao, h, eh, ei, ej, ek, el, em, en, hs, ht, eo, ep, aW int32
	var eq, hu, er, bN, es, et, ap, hv, hw, hx, hy, bO, eu, ev, ew, hz int32
	var hA, hB, aX, ex, bP, ey, ez, eA, bQ, aq, ar, eB, eC, l, eD, eE int32
	var hC, bR, y, as, eF, hD, hE, eG, eH, eI, eJ, eK, z, v, eL, eM int32
	var eN, eO, hF, aY, eP, eQ, eR, eS, eT, eU, hG, eV, eW, hH, hI, hJ int32
	var bS, bT, eX, aZ, a0, bU, bV, a1, a2, a3, L, eY, eZ, e0, hK, e1 int32
	var e2, hL, hM, hN, N, e3, at, au, av, aw, ax, ay, az, e4, e5, bW int32
	var bX, e6, aA, aB, aC, aD, aE, aF, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, O, P, Q, R, S, T, a4, a5, a6, a7, a8, a9, fh, fi int32
	var A, B, C, D, E, fj, fk, U, V, W, X, ba, bb, bc, bd, fl int32
	var fm, be, bf, bg, fn, bh, bi, bj, fo, aG, aH, F, fp, fq, fr, fs int32
	var bk, bl, ft, fu, G, bm, fv, fw, fx, aI int32
	var hO int64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f2, f5, hn, hy, hB, hJ, hN
	bY = 0
	fy = m.G0
	b = fy - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	fz = m.G1
	hO = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hO
	if l3 == bY {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 70820
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 99017
	fH = m.G26
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aL+98397, b+112)
	a = m.M
a:
	fx = m.G1
	Fn1009(m, fx+70793, 1686, fx+2354)
	a = m.M
	aI = 0
f:
	m.G0 = b + 176
	return aI
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bm == 0 {
		aI = G
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fv {
		aI = G
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fw
	if fw != 0 {
		aI = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aI = G
	goto f
L:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		G = bl
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		G = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	G = bl
	goto g
h:
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto M
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if F == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if aG == 0 {
		G = aH
		goto g
	}
	bk = aG
	bl = aH
	goto L
i:
	fo = m.G1
	Fn1009(m, fo+70793, bj, fo+2354)
	a = m.M
	aG = bh
	aH = 0
	F = bi
	goto h
t:
	bh = i
	bi = 0
	bj = 1691
	goto i
j:
	fn = m.G1
	Fn1009(m, fn+70793, bg, fn+2354)
	a = m.M
	aG = be
	aH = 0
	F = bf
	goto h
N:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fl {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fm
	if fm != 0 {
		be = ba
		bf = bb
		bg = bd
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	be = ba
	bf = bb
	bg = bd
	goto j
c:
	if W == 0 {
		be = U
		bf = V
		bg = X
		goto j
	}
	ba = U
	bb = V
	bc = W
	bd = X
	goto N
k:
	if B == 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		U = A
		V = C
		W = D
		X = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = A
	V = C
	W = D
	X = E
	goto c
O:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = a5
	B = a6
	C = a7
	D = a8
	E = a9
	goto k
d:
	if O == 0 {
		A = P
		B = Q
		C = R
		D = S
		E = T
		goto k
	}
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
	a9 = T
	goto O
P:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	O = fa
	P = fb
	Q = fc
	R = fe
	S = ff
	T = fg
	goto d
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = 0
		T = aF
		goto d
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	e9 = 0
	if e8 != 0 {
		O = aA
		P = aB
		Q = aC
		R = aE
		S = e9
		T = aF
		goto d
	}
	fa = aA
	fb = aB
	fc = aC
	fd = aD
	fe = aE
	ff = e9
	fg = aF
	goto P
v:
	e6 = 0
	aA = e6
	aB = i
	aC = e6
	aD = g
	aE = bW
	aF = bX
	goto u
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e4 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e5
	if e5 != 0 {
		O = at
		P = au
		Q = av
		R = ax
		S = ay
		T = az
		goto d
	}
	fa = at
	fb = au
	fc = av
	fd = aw
	fe = ax
	ff = ay
	fg = az
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e0
	if e0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	hK = Fn1263(m)
	a = m.M
	if hK != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eY
	e1 = m.G1
	if w != 0 {
		goto aS
	}
	e2 = 26280
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1 + e2
	hL = m.G39
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, e1+49410, b+96)
	a = m.M
aR:
	N = 0
	e3 = 1691
	if w == N {
		bh = i
		bi = N
		bj = e3
		goto i
	}
	at = N
	au = i
	av = N
	aw = w
	ax = N
	ay = N
	az = e3
	goto w
b:
	bh = d
	bi = e
	bj = L
	goto i
S:
	L = 1692
	goto b
l:
	aA = 0
	aB = d
	aC = a1
	aD = a2
	aE = e
	aF = a3
	goto u
x:
	a1 = bU
	a2 = j
	a3 = bV
	goto l
T:
	bU = 0
	bV = 1694
	goto x
aU:
	dM = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
	bG = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[57])))
	gW = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bG, gW)
	a = m.M
	if al == 0 {
		goto aV
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dN {
		u = al
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dN + 1
	u = al
U:
	g0 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[58])))
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g1)+64))
	if dR == 0 {
		goto aW
	}
	bH = 1697
	g2 = m.G1
	g3 = m.Env.Py_EnterRecursiveCall(m, g2+12836)
	a = m.M
	if g3 == 0 {
		goto aX
	}
	aZ = 0
	a0 = bH
y:
	a4 = u
	a5 = d
	a6 = aZ
	a7 = e
	a8 = 0
	a9 = a0
	goto O
V:
	gy = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[59])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dg == 0 {
		goto aY
	}
	gA = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	j = gA
aZ:
	if j != 0 {
		goto a0
	}
	L = 1694
	goto b
m:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if aQ == 0 {
		goto aU
	}
	goto V
a1:
	db = 0
	gx = m.Env.PyObject_RichCompare(m, f, c5, int32(3))
	a = m.M
	dc = Fn1191(m, gx)
	a = m.M
	if db <= dc {
		aQ = dc
		goto m
	}
	a1 = db
	a2 = f
	a3 = 1693
	goto l
z:
	aQ = 1
	goto m
e:
	if ai == 64 {
		aQ = ag
		goto m
	}
	goto z
a2:
	if bB == 0 {
		goto a3
	}
	if ah&64 != 0 {
		goto a4
	}
	c9 = 28
a5:
	da = f + c9
a6:
	gw = *(*int32)(unsafe.Add(a, uint32(da)))
	ai = gw
	goto e
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
	ai = gu
	goto e
a8:
	if bB == 0 {
		goto a9
	}
	if ah&64 != 0 {
		goto ba
	}
	c8 = 28
bb:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f+c8))))
	ai = gq
	goto e
X:
	L = 1693
	goto b
Y:
	if c4 == 0 {
		goto V
	}
	ag = 0
	f = Fn1176(m, d, ag, ag)
	a = m.M
	if f == ag {
		goto X
	}
	gj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[60])))
	if f == c5 {
		aQ = ag
		goto m
	}
	gk = m.G5
	if f == gk {
		goto z
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gm = m.G15
	if gl != gm {
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gn != 1 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bB = ah & 32
	c6 = int32(uint32(ah)>>2) & 7
	if c6 == 1 {
		goto a8
	}
	if c6 != 2 {
		goto a2
	}
	if bB == 0 {
		goto a7
	}
	if ah&64 != 0 {
		goto bc
	}
	c7 = 28
bd:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(f+c7))))
	ai = gp
	goto e
A:
	c3 = m.G1
	Fn1009(m, c3+70793, 1690, c3+2354)
	a = m.M
	bk = i
	bl = 0
	goto L
B:
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fO = m.G32
	if fN == fO {
		goto be
	}
	Z = q
	cc = b + 172
	H = 0
	cd = -2147483648
bf:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	c = Fn1001(m, Z, cc, cd)
	a = m.M
	if H == ce {
		goto C
	}
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	if c == 0 {
		goto A
	}
	cj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[55])))
	bt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[61])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bt, fQ)
	a = m.M
	if aa == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		r = aa
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	r = aa
aa:
	fU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fV = m.G32
	if fU == fV {
		goto bh
	}
	ab = r
	cr = b + 172
	I = 0
	cs = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	g = Fn1001(m, ab, cr, cs)
	a = m.M
	if I == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		goto ab
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cw
	if cw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if g == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G16
	if cx == fW {
		goto bj
	}
	fX = m.G22
	if cx != fX {
		goto bk
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cy != 2 {
		ac = cy
		goto ac
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		cB = cz
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cB = fY
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if cC <= 1073741823 {
		bz = bw
		cJ = cC
		cK = aM
		goto ad
	}
	ad = bw
	ae = aM
ae:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		d = ad
		e = ae
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM == 0 {
		cS = ad
		cT = g
		cU = ae
		goto af
	}
	d = ad
	e = ae
n:
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G22
	if f9 != ga {
		goto bm
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX <= aO {
		goto ah
	}
	if aO <= cX>>1 {
		goto ah
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gb+aO<<2))) = e
o:
	gf = m.G33
	if d == gf {
		goto ai
	}
	gg = m.G34
	if d == gg {
		goto ai
	}
	gh = m.G5
	if d != gh {
		goto bo
	}
ai:
	gi = m.G33
	c4 = base.B2i32(d == gi)
	goto Y
bp:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bq
	}
	fK = m.G8
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, b6, fL)
	a = m.M
	if fM == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	b7 = Fn1012(m, bq)
	a = m.M
	if b7 == 0 {
		goto A
	}
	q = b7
	goto B
br:
	if x == 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
bs:
	b2 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[55])))
	bq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[56])))
	fG = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bq, fG)
	a = m.M
	if Y == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		q = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3 + 1
	q = Y
	goto B
J:
	if l2 != 1 {
		goto aQ
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	i = aK
	goto E
K:
	bp = 0
	fA = m.G1
	fB = Fn1155(m, l3, l1+l2<<2, b+168, bp, b+164, l2, bn, fA+70820, bp)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fB < bp {
		goto br
	}
	if l2 != 0 {
		i = x
		goto E
	}
	if x != 0 {
		i = x
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ + 70820
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ + 99017
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aJ+98397, b+144)
	a = m.M
	goto a
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	goto K
be:
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = b8 + 1
bv:
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
bw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	Z = br
	cc = b + 168
	H = bs
	cd = 1
	goto bf
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bx
	}
	fR = m.G8
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cl, fS)
	a = m.M
	if fT == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cm = Fn1012(m, bt)
	a = m.M
	if cm == 0 {
		goto t
	}
	r = cm
	goto aa
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
by:
	co = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = co + 1
bz:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ak
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	ab = bu
	cr = b + 168
	I = bv
	cs = 2
	goto bi
af:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	d = cS
	e = cU
	goto n
bA:
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	w = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto bB
	}
	eY = 0
	goto Q
am:
	bW = 0
	bX = 1691
	goto v
bk:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bA
	}
	goto am
ad:
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
	ad = bz
	ae = cK
	goto ae
bC:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cH + 1
bD:
	by = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= cI {
		ad = by
		ae = aN
		goto ae
	}
	bz = by
	cJ = cI
	cK = aN
	goto ad
ac:
	if ac < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	fZ = m.G1
	f0 = m.G39
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+98481, b+64)
	a = m.M
	goto am
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cD == 2 {
		goto bC
	}
	ac = cD
	goto ac
bE:
	bx = 0
	cE = 1691
	if ac < bx {
		bW = bx
		bX = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	cF = m.G1
	if ac == 1 {
		goto bF
	}
	cG = 26280
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF + cG
	f3 = m.G39
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, cF+49410, b+80)
	a = m.M
	bW = bx
	bX = cE
	goto v
bF:
	cG = 99017
	goto bG
bB:
	af = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if af == 0 {
		eY = 1
		goto Q
	}
	cP = 0
	f7 = m.T0[bA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	f8 = Fn1266(m, f7, 2)
	a = m.M
	if !(cP <= f8) {
		at = af
		au = i
		av = k
		aw = w
		ax = cP
		ay = 0
		az = 1691
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		d = af
		e = w
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		d = af
		e = w
		goto n
	}
	cS = af
	cT = k
	cU = w
	goto af
bm:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cZ = 0
	aP = m.Env.PyObject_VectorcallMethod(m, ge, b+168, int32(-2147483646), cZ)
	a = m.M
	if aP == cZ {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c0 {
		goto o
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1
	if c1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ah:
	gc = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= gc {
		goto o
	}
	goto S
bo:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c4 = c2
		goto Y
	}
	goto X
bc:
	c7 = 20
	goto bd
a9:
	gr = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	ai = gs
	goto e
ba:
	c8 = 20
	goto bb
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	da = gv
	goto a6
a4:
	c9 = 20
	goto a5
aY:
	gB = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	j = gB
	goto aZ
a0:
	dh = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[55])))
	bC = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[63])))
	gD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bC, gD)
	a = m.M
	if aj == 0 {
		goto bH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		s = aj
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = di + 1
	s = aj
an:
	gH = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[64])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dm == 0 {
		goto bI
	}
	gJ = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, s, dl)
	a = m.M
	t = gJ
bJ:
	bD = 1694
	if t == 0 {
		bU = s
		bV = bD
		goto x
	}
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gM = m.G32
	if gL == gM {
		goto bK
	}
	ak = t
	J = 0
	dt = b + 172
	du = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	n = Fn1001(m, ak, dt, du)
	a = m.M
	if J == 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ap
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	if n != 0 {
		goto bM
	}
	bU = 0
	bV = bD
	goto x
bH:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bN
	}
	gE = m.G8
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dj, gF)
	a = m.M
	if gG == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dk = Fn1012(m, bC)
	a = m.M
	if dk == 0 {
		goto T
	}
	s = dk
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, s, dl)
	a = m.M
	t = gK
	goto bJ
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
bO:
	dq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dq {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dq + 1
bP:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	ak = bE
	J = bF
	dt = b + 168
	du = 2
	goto bL
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G22
	if gP != gQ {
		goto bQ
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dz <= aR {
		goto ar
	}
	if aR <= dz>>1 {
		goto ar
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dA + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	gR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(gR+aR<<2))) = n
p:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aT != 0 {
		goto bS
	}
	L = 1696
	goto b
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
au:
	aA = n
	aB = d
	aC = dD
	aD = j
	aE = e
	aF = bD
	goto u
bQ:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	dC = 0
	aS = m.Env.PyObject_VectorcallMethod(m, gU, b+168, int32(-2147483646), dC)
	a = m.M
	if aS != 0 {
		goto bT
	}
	dD = dC
	goto au
ar:
	dB = 0
	gS = m.Env.PyList_Append(m, j, n)
	a = m.M
	if gS < dB {
		dD = dB
		goto au
	}
	goto p
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = c
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = d
	aG = d
	aH = aT
	F = e
	goto h
av:
	L = 1697
	goto b
aV:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bW
	}
	gX = m.G8
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dO, gY)
	a = m.M
	if gZ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dP = Fn1012(m, bG)
	a = m.M
	if dP == 0 {
		goto av
	}
	u = dP
	goto U
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g9 = m.G22
	if g8 != g9 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dX <= aU {
		goto ay
	}
	if aU <= dX>>1 {
		goto ay
	}
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+aU<<2))) = o
q:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	d4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[55])))
	bK = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[66])))
	hf = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, he, bK, hf)
	a = m.M
	if am == 0 {
		goto bZ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		p = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = d5 + 1
	p = am
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if d9 == 0 {
		goto b0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea != 0 {
		goto b1
	}
b0:
	hj = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = m.G1
	hl = m.G26
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+62991, b)
	a = m.M
b2:
	ba = d
	bb = e
	bc = p
	bd = 1698
	goto N
aW:
	dT = 0
	dU = m.Env.PyObject_Call(m, u, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto aw
	}
	aZ = dT
	a0 = 1697
	goto y
aX:
	bI = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, u, dQ, bI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto aw
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		aZ = bI
		a0 = bH
		goto y
	}
	g5 = m.G1
	g6 = m.G28
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.Env.PyErr_SetString(m, g7, g5+47128)
	a = m.M
	aZ = bI
	a0 = bH
	goto y
aB:
	a1 = eX
	a2 = o
	a3 = 1697
	goto l
bX:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bJ = 0
	aV = m.Env.PyObject_VectorcallMethod(m, hd, b+168, int32(-2147483646), bJ)
	a = m.M
	if aV == bJ {
		eX = bJ
		goto aB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto q
ay:
	dZ = 0
	hb = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dZ <= hb {
		goto q
	}
	eX = dZ
	goto aB
G:
	L = 1698
	goto b
bZ:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b3
	}
	hg = m.G8
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, d6, hh)
	a = m.M
	if hi == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	d7 = Fn1012(m, bK)
	a = m.M
	if d7 == 0 {
		goto G
	}
	p = d7
	goto aA
b4:
	hq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hr = m.G32
	if hq == hr {
		goto b5
	}
	K = 0
	ef = b + 172
	eg = -2147483647
	ao = p
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	h = Fn1001(m, ao, ef, eg)
	a = m.M
	if K == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto aD
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = em
	if em != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	if h == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G16
	if en == hs {
		goto b7
	}
	ht = m.G22
	if en != ht {
		goto b8
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eo != 2 {
		ap = eo
		goto aE
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eq {
		er = ep
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eq + 1
	hu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	er = hu
b9:
	bN = *(*int32)(unsafe.Add(a, uint32(er)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bN)))
	if es <= 1073741823 {
		ez = es
		eA = aW
		bQ = bN
		goto aF
	}
	aq = aW
	ar = bN
aG:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		z = aq
		v = ar
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC == 0 {
		eI = h
		eJ = aq
		eK = ar
		goto aH
	}
	z = aq
	v = ar
r:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	hF = Fn1254(m, c, z)
	a = m.M
	if hF != -1 {
		goto ca
	}
	eR = 1699
cb:
	bh = v
	bi = z
	bj = eR
	goto i
b1:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[67])))
	an = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, hp)
	a = m.M
	if an != 0 {
		goto b4
	}
	goto b2
b5:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eb + 1
cc:
	ec = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto aK
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	K = bM
	ef = b + 168
	eg = 2
	ao = bL
	goto b6
I:
	a1 = bS
	a2 = h
	a3 = bT
	goto l
aL:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	hG = Fn1263(m)
	a = m.M
	if hG != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eV = m.G1
	if y != 0 {
		goto cf
	}
	eW = 26280
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV + eW
	hH = m.G39
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eV+49410, b+48)
	a = m.M
ce:
	U = d
	V = e
	W = y
	X = 1698
	goto c
aH:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	z = eJ
	v = eK
	goto r
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	y = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		goto ci
	}
	eS = 0
	goto aL
aO:
	bS = 0
	bT = 1698
	goto I
b8:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l != 0 {
		goto ch
	}
	goto aO
aF:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ez + 1
	aq = eA
	ar = bQ
	goto aG
cj:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
ck:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= ey {
		aq = aX
		ar = bP
		goto aG
	}
	ez = ey
	eA = aX
	bQ = bP
	goto aF
aE:
	if ap < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	hv = m.G1
	hw = m.G39
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+98481, b+16)
	a = m.M
	goto aO
b7:
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if et == 2 {
		goto cj
	}
	ap = et
	goto aE
cl:
	bO = 0
	eu = 1698
	if ap < bO {
		bS = bO
		bT = eu
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	ev = m.G1
	if ap == 1 {
		goto cm
	}
	ew = 26280
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ev + ew
	hz = m.G39
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ev+49410, b+32)
	a = m.M
	bS = bO
	bT = eu
	goto I
cm:
	ew = 99017
	goto cn
ci:
	as = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if as == 0 {
		eS = 1
		goto aL
	}
	eF = 0
	hD = m.T0[bR].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hE = Fn1266(m, hD, 2)
	a = m.M
	if !(eF <= hE) {
		at = l
		au = d
		av = eF
		aw = as
		ax = e
		ay = y
		az = 1698
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eG {
		z = y
		v = as
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		z = y
		v = as
		goto r
	}
	eI = l
	eJ = y
	eK = as
	goto aH
ca:
	aY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aY == 0 {
		eR = 1700
		goto cb
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
co:
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = v
	aG = v
	aH = aY
	F = z
	goto h
cf:
	eW = 99017
	goto cg
aS:
	e2 = 99017
	goto aT
}
func Fn1980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, A, fs, ag, aX, aY, bL, aZ, bM, a0, bN, a1, bO, a2, bP int32
	var a3, bQ, a4, bR, a5, bS, a6, bT, a7, bU, a8, ft, fu, fv, fw, a9 int32
	var bV, bW, fx, ah, bX, ai, bY, fy, bZ, fz, b0, aj, b1, fA, b2, fB int32
	var b3, ak, b4, fC, b5, fD, b6, al, b7, fE, b8, fF, b9, am, ca, fG int32
	var cb, fH, cc, an, cd, fI, ce, fJ, cf, ao, fK, ba, fL, bb, cg, bc int32
	var ch, bd, ci, be, cj, bf, ck, bg, cl, bh, cm, bi, cn, bj, co, bk int32
	var cp, fM, fN, bl, cq, cr, fO, ap, cs, bm, ct, fP, cu, fQ, cv, bn int32
	var cw, fR, cx, fS, cy, bo, cz, fT, cA, fU, cB, bp, cC, fV, cD, fW int32
	var cE, bq, cF, fX, cG, fY, cH, br, cI, fZ, cJ, f0, cK, J, f1, cL int32
	var cM, f2, f3, f4, g, c, K, L, N, O, P, f5, f6, d, cN, cO int32
	var cP, f7, bs, f8, Q, cQ, cR, f9, ga, gb, cS, o, gc, gd, bt, bu int32
	var cT, cU, cV, cW, R, B, cX, cY, ge, gf, aq, cZ, c0, c1, c2, c3 int32
	var c4, c5, gg, bv, gh, S, c6, c7, gi, gj, gk, c8, p, gl, c9, gm int32
	var da, gn, gp, l, ar, db, dc, dd, gq, gr, h, de, bw, df, dg, dh int32
	var gs, di, gt, dj, gu, gv, f, dk, dl, dm, gw, bx, gx, T, dn, do int32
	var gy, gz, gA, dp, n, gB, dq, gC, dr, gD, gE, C, ds, gF, gG, by int32
	var bz, dt, du, dv, dw, dx, U, D, dy, e, dz, dA, dB, dC, dD, dE int32
	var dF, gH, gI, dG, dH, as, dI, gJ, dJ, bA, dK, dL, V, gK, gL, gM int32
	var gN, dM, dN, gO, gP, gQ, at, dO, bB, dP, dQ, bC, dR, W, X, dS int32
	var dT, i, dU, dV, gR, bD, r, Y, dW, gS, gT, dX, dY, dZ, d0, d1 int32
	var j, k, d2, d3, d4, gU, gV, au, d5, d6, d7, d8, d9, gW, ea, gX int32
	var x, eb, gY, gZ, av, ec, ed, ee, ef, eg, eh, ei, g0, g1, g2, ej int32
	var g3, bE, g4, Z, ek, el, g5, g6, g7, em, q, g8, g9, bF, bG, en int32
	var eo, ep, eq, aa, E, er, es, aw, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ax, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, bH, eV, ha, eW, eX, hb, hc, hd, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, eY, eZ, ab, ac, ad int32
	var aM, ae, y, e0, e1, e2, bI, e3, e4, e5, e6, F, G, H, I, e7 int32
	var s, t, u, v, w, e8, e9, aN, aO, z, aP, fa, fb, aQ, fc, aR int32
	var aS, fd, fe, ff, fg, fh, bJ, aT, fi, fj, fk, fl, aU, he, hf, hg int32
	var aV, bK, aW, fm, fn, fo, fp, fq int32
	var af, hh, hi, hj, hk, hl int64
	_, _, _, _, _, _ = f1, f4, gN, gQ, hd, hg
	fr = m.G0
	b = fr - 208
	m.G0 = b
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = af
	A = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fs
	hh = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	if l3 == 0 {
		goto t
	}
	ag = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < ag {
		aV = ag
		goto g
	}
	if aX == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 8775
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 26280
	f1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	cL = J + 7019
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if l2 < 2 {
		goto aB
	}
	cM = 10
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	f2 = m.G26
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, J+98397, b)
	a = m.M
	aV = 0
g:
	bK = aV
aD:
	aW = *(*int32)(unsafe.Add(a, uint32(b+160+bK)))
	if aW == 0 {
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fm {
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fn
	if fn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
h:
	fo = bK + 4
	if fo != 40 {
		bK = fo
		goto aD
	}
	fp = m.G1
	Fn1886(m, fp+8754, 172, fp+2462)
	a = m.M
	fq = 0
aE:
	m.G0 = b + 208
	return fq
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU + 8775
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU + 26280
	he = m.G26
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, aU+98397, b+80)
	a = m.M
	aV = ag
	goto g
b:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cO + 1
aG:
	cP = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	bs = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[77])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bs, f8)
	a = m.M
	if Q == 0 {
		goto aH
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		o = Q
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ + 1
	o = Q
F:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gd = m.G32
	if gc == gd {
		goto aI
	}
	R = o
	B = 0
	cX = b + 112 | 4
	cY = -2147483644
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f5
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	aq = Fn1885(m, R, cX, cY)
	a = m.M
	if B == 0 {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if aq == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto H
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	c5 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[76])))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[79])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if S == 0 {
		goto aK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		p = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c6 + 1
	p = S
I:
	gl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[80])))
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if da == 0 {
		goto aL
	}
	gn = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, c9)
	a = m.M
	l = gn
aM:
	if l != 0 {
		goto aN
	}
	ar = 0
	eJ = g
	eK = c
	ax = p
	eL = ar
	eM = 177
	eN = ar
	eO = ar
	eP = ar
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ay = eK
	az = eN
	aA = eL
	aB = eO
	aC = eM
	aD = eJ
	aE = eP
K:
	if az == 0 {
		ab = ay
		ac = aA
		ad = aB
		aM = aC
		ae = aD
		y = aE
		goto k
	}
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = aD
	aL = aE
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		ab = aF
		ac = aH
		ad = aI
		aM = aJ
		ae = aK
		y = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aF
	ac = aH
	ad = aI
	aM = aJ
	ae = aK
	y = aL
k:
	if y == 0 {
		goto l
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto l
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	e2 = m.G1
	Fn1886(m, e2+8754, aM, e2+2462)
	a = m.M
	bI = 0
	if ac == bI {
		aN = ab
		aO = bI
		z = ad
		aP = ae
		goto m
	}
	s = ab
	t = bI
	u = ac
	v = ad
	w = ae
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		aN = s
		aO = t
		z = v
		aP = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aN = s
	aO = t
	z = v
	aP = w
m:
	if z == 0 {
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto n
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aR = aP
	aS = aN
	fd = aO
aQ:
	fe = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fe {
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ff
	if ff != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto M
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	bJ = 0
aR:
	aT = *(*int32)(unsafe.Add(a, uint32(b+160+bJ)))
	if aT == 0 {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fi {
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj
	if fj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	fk = bJ + 4
	if fk != 40 {
		bJ = fk
		goto aR
	}
	fq = fd
	goto aE
t:
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto aS
	default:
		goto ay
	}
u:
	a8 = 0
	ft = m.G1
	fu = Fn1932(m, l3, l1+l2<<2, b+112, a8, b+160, l2, aX, ft+8775, a8)
	a = m.M
	if fu < a8 {
		aV = ag
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fv != 0 {
		goto aT
	}
	fw = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[74])))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW != 0 {
		ai = bW
		goto aV
	}
	fx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[75])))
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ah
	ai = ah
aV:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bY != 0 {
		aj = bY
		goto aX
	}
	fy = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bZ {
		goto aY
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bZ + 1
aY:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	aj = b0
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b1 != 0 {
		ak = b1
		goto aZ
	}
	fA = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < b2 {
		goto a0
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = b2 + 1
a0:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b3
	ak = b3
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b4 != 0 {
		al = b4
		goto a1
	}
	fC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < b5 {
		goto a2
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = b5 + 1
a2:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b6
	al = b6
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 != 0 {
		am = b7
		goto a3
	}
	fE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < b8 {
		goto a4
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = b8 + 1
a4:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	am = b9
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ca != 0 {
		an = ca
		goto a5
	}
	fG = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cb {
		goto a6
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cb + 1
a6:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cc
	an = cc
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd != 0 {
		ao = cd
		goto a7
	}
	fI = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ce {
		goto a8
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ce + 1
a8:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	ao = cf
a7:
	if 1 < uint32(l2) {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if fK == 0 {
		fl = l2
		goto E
	}
	ba = l2 + 1
	if ba == 2 {
		g = ai
		c = aj
		K = ao
		L = ak
		N = al
		O = am
		P = an
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+160+ba<<2)))
	if fL == 0 {
		fl = ba
		goto E
	}
	g = ai
	c = aj
	K = ao
	L = ak
	N = al
	O = am
	P = an
	goto b
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto u
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto v
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto w
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto x
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto y
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	goto z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bO + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	goto A
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a0
	goto B
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bM {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bM + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	goto C
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bL + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	goto D
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fM != 0 {
		goto bl
	}
	fN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[74])))
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cr != 0 {
		bm = cr
		goto bn
	}
	fO = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[75])))
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cs + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	bm = ap
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct != 0 {
		bn = ct
		goto bp
	}
	fP = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cu {
		goto bq
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cu + 1
bq:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	bn = cv
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cw != 0 {
		bo = cw
		goto br
	}
	fR = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cx {
		goto bs
	}
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx + 1
bs:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cy
	bo = cy
br:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cz != 0 {
		bp = cz
		goto bt
	}
	fT = m.G5
	cA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cA {
		goto bu
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cA + 1
bu:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cB
	bp = cB
bt:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cC != 0 {
		bq = cC
		goto bv
	}
	fV = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < cD {
		goto bw
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = cD + 1
bw:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	bq = cE
bv:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cF != 0 {
		br = cF
		goto bx
	}
	fX = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cG {
		goto by
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = cG + 1
by:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cH
	br = cH
bx:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cI != 0 {
		g = bm
		c = bn
		K = cI
		L = bo
		N = bp
		O = bq
		P = br
		goto b
	}
	fZ = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cJ {
		goto bz
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cK
	g = bm
	c = bn
	K = cK
	L = bo
	N = bp
	O = bq
	P = br
	goto b
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cn + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	goto N
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bh
	goto O
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	goto P
R:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ck {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	goto Q
S:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	goto R
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ci {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ci + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	goto S
U:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ch {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ch + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	goto T
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	goto U
az:
	cL = J + 7679
	goto aA
aB:
	cM = 2
	goto aC
d:
	fc = m.G1
	Fn1886(m, fc+8754, aQ, fc+2462)
	a = m.M
	aR = g
	aS = c
	fd = 0
	goto aQ
j:
	aQ = 175
	goto d
aH:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bI
	}
	f9 = m.G8
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cR, ga)
	a = m.M
	if gb == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cS = Fn1892(m, bs)
	a = m.M
	if cS == 0 {
		goto j
	}
	o = cS
	goto F
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cT + 1
bJ:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cU + 1
bK:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	R = bt
	B = bu
	cX = b + 112
	cY = 5
	goto aJ
aK:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto W
	}
	gi = m.G8
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c7, gj)
	a = m.M
	if gk != 0 {
		goto bL
	}
	aQ = 177
	goto d
W:
	c8 = Fn1892(m, bv)
	a = m.M
	if c8 != 0 {
		p = c8
		goto I
	}
	aQ = 177
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aL:
	gp = m.Env.PyObject_GetAttr(m, p, c9)
	a = m.M
	l = gp
	goto aM
a:
	e7 = m.G1
	Fn1886(m, e7+8754, F, e7+2462)
	a = m.M
	s = G
	t = 0
	u = h
	v = H
	w = I
	goto c
X:
	F = 179
	G = c
	H = 0
	I = f
	goto a
e:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	e5 = m.G1
	Fn1886(m, e5+8754, 179, e5+2462)
	a = m.M
	e6 = 0
	s = c
	t = e6
	u = h
	v = e6
	w = f
	goto c
Z:
	eT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	bH = 0
	eV = 179
	ha = Fn1965(m)
	a = m.M
	if ha == bH {
		goto bM
	}
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
p:
	F = 183
	G = j
	H = k
	I = f
	goto a
aN:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = m.Env.PyObject_VectorcallMethod(m, gr, b+112, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto q
	}
	bw = de + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dg = bw
		goto bO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < df {
		goto q
	}
	dg = df
bO:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if h == 0 {
		aQ = 177
		goto d
	}
	gs = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[82])))
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dj == 0 {
		goto bP
	}
	gu = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	f = gu
bQ:
	if f != 0 {
		goto bR
	}
	F = 178
	G = c
	H = 0
	I = g
	goto a
bP:
	gv = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	f = gv
	goto bQ
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ac
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	dm = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[76])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[83])))
	gx = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bx, gx)
	a = m.M
	if T == 0 {
		goto bS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dn {
		n = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dn + 1
	n = T
ad:
	gB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[84])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dr == 0 {
		goto bT
	}
	gD = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, d, dq)
	a = m.M
	C = gD
bU:
	if C != 0 {
		goto bV
	}
	ds = 0
	aF = c
	aG = n
	aH = h
	aI = ds
	aJ = 179
	aK = f
	aL = ds
	goto aP
bS:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bW
	}
	gy = m.G8
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, do, gz)
	a = m.M
	if gA == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dp = Fn1892(m, bx)
	a = m.M
	if dp == 0 {
		goto X
	}
	n = dp
	goto ad
bT:
	gE = m.Env.PyObject_GetAttr(m, d, dq)
	a = m.M
	C = gE
	goto bU
bV:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gG = m.G32
	if gF == gG {
		goto bX
	}
	dx = b + 112 | 4
	U = n
	D = 0
	dy = -2147483644
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	e = Fn1885(m, U, dx, dy)
	a = m.M
	if D == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	dD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dD {
		goto af
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dE
	if dE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if e != 0 {
		goto bZ
	}
	F = 179
	G = c
	H = 0
	I = f
	goto a
bX:
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dt {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt + 1
b0:
	du = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	dx = b + 112
	U = by
	D = bz
	dy = 5
	goto bY
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gH = m.G16
	if dF == gH {
		goto b2
	}
	gI = m.G22
	if dF != gI {
		goto b3
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dG != 2 {
		V = dG
		goto ah
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		dJ = dH
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = gJ
b4:
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if dK <= 1073741823 {
		dQ = as
		bC = bA
		dR = dK
		goto ai
	}
	W = as
	X = bA
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		j = W
		k = X
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT == 0 {
		dZ = e
		d0 = W
		d1 = X
		goto ak
	}
	j = W
	k = X
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	au = m.Env.PyObject_VectorcallMethod(m, gV, b+112, int32(-2147483646), int32(0))
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto am
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	if au != 0 {
		goto b6
	}
	F = 180
	G = j
	H = k
	I = f
	goto a
an:
	eJ = f
	eK = eD
	ax = eE
	eL = h
	eM = eF
	eN = eG
	eO = eH
	eP = eI
	goto aO
ak:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	j = d0
	k = d1
	goto f
b3:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	r = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if r != 0 {
		goto b7
	}
	eS = 0
	goto Z
ai:
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
	W = dQ
	X = bC
	goto aj
b8:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
b9:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741824 <= dP {
		W = at
		X = bB
		goto aj
	}
	dQ = at
	bC = bB
	dR = dP
	goto ai
ah:
	if V < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gK = m.G1
	gL = m.G39
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, gK+98481, b+32)
	a = m.M
	goto e
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dL == 2 {
		goto b8
	}
	V = dL
	goto ah
ca:
	if V < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	dM = m.G1
	if V == 1 {
		goto cb
	}
	dN = 26280
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM + dN
	gO = m.G39
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, dM+49410, b+48)
	a = m.M
	goto e
cb:
	dN = 99017
	goto cc
b7:
	Y = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y == 0 {
		eS = 1
		goto Z
	}
	dW = 0
	gS = m.T0[bD].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gT = Fn1968(m, gS)
	a = m.M
	if !(dW <= gT) {
		eD = c
		eE = Y
		eF = 179
		eG = r
		eH = dW
		eI = i
		goto an
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		j = r
		k = Y
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		j = r
		k = Y
		goto f
	}
	dZ = i
	d0 = r
	d1 = Y
	goto ak
b6:
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	gW = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	ea = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gX
	x = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[86])))
	if x == 0 {
		goto ce
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
cf:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[87])))
	av = m.Env.PyObject_VectorcallMethod(m, gZ, b+112, int32(-2147483645), x)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if av != 0 {
		goto cg
	}
	eg = m.G1
	Fn1886(m, eg+8754, 181, eg+2462)
	a = m.M
	s = j
	t = 0
	u = h
	v = k
	w = f
	goto c
ce:
	eC = 0
	eD = j
	eE = d
	eF = 181
	eG = eC
	eH = k
	eI = eC
	goto an
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[88])))
	g2 = m.Env.PyObject_SetItem(m, d, g1, j)
	a = m.M
	if !(0 <= g2) {
		F = 182
		G = j
		H = k
		I = f
		goto a
	}
	ej = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[76])))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[89])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if Z == 0 {
		goto ch
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		q = Z
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ek + 1
	q = Z
at:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G32
	if g8 == g9 {
		goto ci
	}
	aa = q
	E = 0
	er = -2147483643
	es = b + 112 | 4
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aw = Fn1885(m, aa, es, er)
	a = m.M
	if E == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto s
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	if aw == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ex {
		goto av
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ey
	if ey != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA <= 1073741823 {
		goto ck
	}
	s = j
	t = ez
	u = h
	v = k
	w = f
	goto c
ch:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cl
	}
	g5 = m.G8
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, el, g6)
	a = m.M
	if g7 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	em = Fn1892(m, bE)
	a = m.M
	if em == 0 {
		goto p
	}
	q = em
	goto at
ci:
	bF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < en {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = en + 1
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eo + 1
cn:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	aa = bF
	E = bG
	er = 6
	es = b + 112
	goto cj
ck:
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	s = j
	t = eB
	u = h
	v = k
	w = f
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if r != 0 {
		goto co
	}
	eX = 26280
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hb = m.G39
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, eW+49410, b+64)
	a = m.M
	ay = c
	az = r
	aA = h
	aB = 0
	aC = eV
	aD = f
	aE = bH
	goto K
co:
	eX = 99017
	goto cp
}
func Fn3743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eW, b, eX, aW, aX, bs, eY, eZ, z, ao, e0, e1, e2, ap, bt int32
	var aY, bu, aq, A, e3, aZ, B, e4, bv, a0, ar, e5, e6, e7, bw, bx int32
	var by, a1, bz, e8, C, d, e, bA, bB, e9, a2, fa, Z, bC, bD, fb int32
	var fc, fd, bE, q, fe, bF, ff, bG, fg, fh, k, bH, bI, fi, fj, J int32
	var K, bJ, bK, a3, a4, bL, bM, t, D, as, at, bN, L, bO, bP, au int32
	var bQ, bR, bS, fk, bT, bU, E, fl, bV, bW, bX, bY, c, bZ, fm, b0 int32
	var b1, F, a5, b2, b3, a6, fn, u, a7, fo, av, a8, b4, b5, b6, b7 int32
	var b8, aa, b9, ca, cb, fp, aw, cc, cd, ce, cf, ax, cg, ch, a9, ci int32
	var cj, ay, fq, ba, G, fr, ck, bb, cl, bc, cm, fs, H, f, g, cn int32
	var co, ft, bd, fu, ab, cp, cq, fv, fw, fx, cr, fy, fz, be, cs, ct int32
	var fA, fB, l, fC, cu, fD, cv, fE, fF, n, az, cw, fG, fH, aA, aB int32
	var cx, cy, cz, cA, N, ac, cB, cC, fI, fJ, fK, fL, ad, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, fM, fN, O, fO, fP, o, ae, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, fQ, cU, fR, cV, fS, cW, cX, aC, aD, cY, cZ int32
	var p, c0, aE, c1, c2, c3, c4, c5, c6, P, aF, c7, c8, c9, Q, R int32
	var S, T, fT, da, fU, fV, fW, db, fX, fY, fZ, f0, i, dc, dd, de int32
	var df, f1, f2, f3, f4, f5, bf, dg, dh, f6, bg, di, aG, dj, dk, dl int32
	var dm, af, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aH, dy, dz int32
	var dA, dB, dC, bh, dD, dE, bi, f7, f8, dF, f9, ga, gb, gc, U, dG int32
	var dH, dI, dJ, dK, dL, h, dM, dN, dO, dP, dQ, dR, dS, dT, gd, bj int32
	var ge, ag, dU, dV, gf, gg, gh, bk, v, dW, gi, gj, gk, gl, dX, gm int32
	var dY, gn, gp, V, gq, gr, aI, aJ, dZ, d0, d1, d2, ah, d3, W, d4 int32
	var bl, d5, d6, d7, d8, d9, ea, eb, j, X, w, aK, ec, ed, ee, aL int32
	var ef, eg, eh, ei, ej, aM, ek, el, em, ai, gs, I, x, gt, en, gu int32
	var gv, gw, gx, gy, bm, eo, ep, bn, gz, eq, bo, er, gA, gB, bp, gC int32
	var aN, es, aO, et, eu, gD, ev, gE, ew, aP, ex, ey, ez, eA, gF, eB int32
	var gG, eC, gH, gI, aj, eD, aQ, eE, eF, eG, eH, aR, eI, eJ, r, s int32
	var aS, eK, eL, ak, Y, aT, eM, eN, aU, eO, eP, eQ, bq, al, am, eR int32
	var eS, y, aV, eT, eU, eV, an int32
	var gJ int64
	_, _, _ = e2, e7, gk
	br = 0
	eW = m.G0
	b = eW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	eX = m.G1
	gJ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	if l3 == br {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto b
	}
	if aW == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 16632
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 99017
	e5 = m.G26
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+98397, b+16)
	a = m.M
b:
	eV = m.G1
	Fn3615(m, eV+16609, 198, eV+3112)
	a = m.M
	an = 0
h:
	m.G0 = b + 96
	return an
Z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[91])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[92])))
	fa = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a2, fa)
	a = m.M
	if Z == bA {
		goto aL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bC {
		q = Z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC + 1
	q = Z
aa:
	fe = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[93])))
	ff = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bG == 0 {
		goto aM
	}
	fg = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, q, bF)
	a = m.M
	k = fg
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		j = q
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ab
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G32
	if fi == fj {
		goto aO
	}
	t = 0
	D = k
	as = aq
	at = -2147483648
l:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	L = Fn3612(m, D, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == bN {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto ac
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	if L == bS {
		j = au
		goto a
	}
	fk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[94])))
	E = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if E == 0 {
		goto aP
	}
	fl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fl)+136))
	if bV != 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		c = E
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bW + 1
	c = E
ad:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	fm = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[95])))
	F = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if F == bZ {
		goto aR
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+136))
	if b2 != 0 {
		goto aS
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		u = F
		a7 = a5
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b3 + 1
	u = F
	a7 = a5
ae:
	fo = m.G32
	if a7 == fo {
		goto aT
	}
	b8 = 0
	aa = u
	b9 = aq
	ca = -2147483648
aU:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	fp = Fn3612(m, aa, b9, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fp
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == cb {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto af
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ci {
		goto ah
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj
	if cj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	ba = fq
aV:
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	if G == 0 {
		goto aW
	}
	fr = m.G5
	if G != fr {
		goto aX
	}
aW:
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ck != 0 {
		ba = ck
		goto aV
	}
	bb = 0
	H = bb
	f = bb
	g = bb
aY:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[91])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[92])))
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bd, fu)
	a = m.M
	if ab == cn {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		l = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
	l = ab
ai:
	fC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[96])))
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cv == 0 {
		goto a0
	}
	fE = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, l, cu)
	a = m.M
	n = fE
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto a2
	}
	if 1073741823 < az {
		goto aj
	}
	cw = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	fG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fH = m.G32
	if fG == fH {
		goto a3
	}
	N = 0
	ac = n
	cB = aq
	cC = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	fI = m.G63
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fJ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	ad = Fn3612(m, ac, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if N == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if ad == cH {
		goto a5
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto al
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	cK = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[99])))
	O = Fn3609(m, fN, b+72, 1)
	a = m.M
	if O != 0 {
		goto a6
	}
	p = 204
c:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == c0 {
		P = p
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		P = p
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2
	if c2 == 0 {
		c5 = aE
		c6 = p
		goto am
	}
	P = p
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	c9 = m.G1
	Fn3615(m, c9+16609, P, c9+3112)
	a = m.M
	Fn3714(m, ay, b+92, b+88, b+84)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if da != 0 {
		goto a7
	}
	fU = m.Env.PyObject_Call(m, c, T, int32(0))
	a = m.M
	i = fU
an:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	if i == 0 {
		goto r
	}
	f1 = m.G33
	if i == f1 {
		goto aq
	}
	f2 = m.G34
	if i == f2 {
		goto aq
	}
	f3 = m.G5
	if i != f3 {
		goto a8
	}
aq:
	f4 = m.G33
	bf = base.B2i32(i == f4)
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if bf < 0 {
		goto r
	}
	if bf != 0 {
		goto ba
	}
	f6 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3640(m, f6, Q, R, S)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
r:
	di = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	if aG == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	af = 0
	if f == af {
		j = af
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		j = af
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		j = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = af
a:
	X = j
	w = 0
as:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ec {
		goto u
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ed
	if ed != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL == ee {
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto v
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	if X == eh {
		goto w
	}
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto w
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ej
	if ej != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ek {
		goto x
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = el
	if el != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	ai = *(*int32)(unsafe.Add(a, uint32(A)+88))
	gs = m.G3
	if ai == em {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gs)))
	if I != x {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	aO = ai
bc:
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	gD = m.G34
	ev = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ev {
		goto bd
	}
	gE = m.G34
	*(*int32)(unsafe.Add(a, uint32(gE))) = ev + 1
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = C
	if aP == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ex {
		goto z
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ey
	if ey != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		goto A
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	gF = m.G34
	if e == 0 {
		aj = gF
		goto B
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = m.G34
	if 1073741823 < eB {
		aj = gG
		goto B
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	gH = m.G34
	if eC != 0 {
		aj = gH
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gI = m.G34
	aj = gI
B:
	if w != 0 {
		al = aj
		am = w
		goto C
	}
	y = aj
j:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		an = y
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eT {
		an = y
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eU
	if eU != 0 {
		an = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	an = y
	goto h
be:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = by + 1
bf:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bz + 1
bg:
	e8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	d = a1
	e = e8
	goto Z
bh:
	if z == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
D:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	aq = b + 76
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aZ = e3
bi:
	B = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if B == 0 {
		goto bj
	}
	e4 = m.G5
	if B != e4 {
		goto be
	}
bj:
	bv = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bv != 0 {
		aZ = bv
		goto bi
	}
	a0 = 0
	C = a0
	d = a0
	e = a0
	goto Z
X:
	if l2 != 1 {
		goto aK
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bt {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aY = ap
	goto D
Y:
	eY = m.G1
	eZ = Fn3716(m, l3, l1+l2<<2, b+72, b+68, l2, aW, eY+16632)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eZ < 0 {
		goto bh
	}
	if l2 != 0 {
		aY = z
		goto D
	}
	if z != 0 {
		aY = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 16632
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 99017
	e0 = m.G26
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+98397, b+48)
	a = m.M
	goto b
aJ:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	goto Y
C:
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eR {
		y = al
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eS
	if eS != 0 {
		y = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = al
	goto j
g:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto E
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	eQ = m.G1
	Fn3615(m, eQ+16609, ak, eQ+3112)
	a = m.M
	bq = 0
	if Y == bq {
		y = bq
		goto j
	}
	al = bq
	am = Y
	goto C
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		ak = r
		Y = s
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		ak = r
		Y = s
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eL
	if eL != 0 {
		ak = r
		Y = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ak = r
	Y = s
	goto g
at:
	j = 0
	goto a
aL:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto bm
	}
	fb = m.G8
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bD, fc)
	a = m.M
	if fd == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	bE = Fn3618(m, a2)
	a = m.M
	if bE == 0 {
		goto at
	}
	q = bE
	goto aa
aM:
	fh = m.Env.PyObject_GetAttr(m, q, bF)
	a = m.M
	k = fh
	goto aN
aO:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
bn:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	a3 = 1
	a4 = b + 72
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		t = J
		D = K
		as = a4
		at = a3
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		t = J
		D = K
		as = a4
		at = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = J
	D = K
	as = a4
	at = a3
	goto l
e:
	if d == 0 {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto H
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dP
	if dP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	dT = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[91])))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[100])))
	ge = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bj, ge)
	a = m.M
	if ag == dS {
		goto bp
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dU {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	v = ag
br:
	if h != 0 {
		goto bs
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 89190
	gi = m.G50
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dW+9653, b)
	a = m.M
	r = 207
	s = 0
	goto d
au:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	h = dK
	goto e
J:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if U != 0 {
		goto bt
	}
	X = 0
	w = o
	goto as
bu:
	f7 = m.G1
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+12836)
	a = m.M
	if f8 != 0 {
		goto aw
	}
	dF = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, c, cU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		U = dF
		goto J
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto aw
	}
	ga = m.G1
	gb = m.G28
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+47128)
	a = m.M
aw:
	U = 0
	goto J
am:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	P = c6
	goto f
a2:
	if 1073741823 < az {
		P = 203
		goto f
	}
	c3 = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	c4 = 203
	if c3 != 0 {
		P = c4
		goto f
	}
	c5 = l
	c6 = c4
	goto am
aP:
	fA = m.G4
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetObject(m, fB, bU)
	a = m.M
	j = au
	goto a
aQ:
	bX = 0
	bY = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, E, L, bT)
	a = m.M
	if bY == bX {
		X = au
		w = bX
		goto as
	}
	c = bY
	goto ad
o:
	be = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		j = be
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		j = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = be
	goto a
aR:
	fy = m.G4
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	m.Env.PyErr_SetObject(m, fz, b1)
	a = m.M
	goto o
aS:
	a6 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, F, L, b0)
	a = m.M
	if a6 == 0 {
		goto o
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	u = a6
	a7 = fn
	goto ae
aT:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b4 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4 + 1
bv:
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
bw:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto ax
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	b8 = av
	aa = a8
	b9 = b + 72
	ca = 1
	goto aU
aX:
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cl + 1
bx:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cm + 1
by:
	fs = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	f = fs
	g = bc
	goto aY
aZ:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto ay
	}
	fv = m.G8
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cq, fw)
	a = m.M
	if fx != 0 {
		goto bz
	}
	p = 203
	goto c
ay:
	cr = Fn3618(m, bd)
	a = m.M
	if cr != 0 {
		l = cr
		goto ai
	}
	p = 203
	goto c
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
a0:
	fF = m.Env.PyObject_GetAttr(m, l, cu)
	a = m.M
	n = fF
	goto a1
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx + 1
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		goto az
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	N = aA
	ac = aB
	cB = b + 72
	cC = 3
	goto a4
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		p = aD
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	if cZ != 0 {
		p = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	p = aD
	goto c
a5:
	cW = 203
	cX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cX == 0 {
		p = cW
		goto c
	}
	aC = cX
	aD = cW
	goto aA
a6:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[98])))
	o = Fn3610(m, O, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o == 0 {
		aC = O
		aD = 204
		goto aA
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	if ae == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto aB
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if g == cN {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	fQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[101])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if cV != 0 {
		goto bu
	}
	fS = m.Env.PyObject_Call(m, c, cU, int32(0))
	a = m.M
	U = fS
	goto J
ba:
	if Q == 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dr
	if R == dr {
		goto P
	}
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	if S == du {
		goto Q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = H
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dy
	if aH == dy {
		goto R
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bh = 0
	if f == bh {
		h = bh
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		h = bh
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	bi = 0
	if dE == bi {
		dK = bi
		dL = f
		goto au
	}
	h = bi
	goto e
a7:
	fV = m.G1
	fW = m.Env.Py_EnterRecursiveCall(m, fV+12836)
	a = m.M
	if fW != 0 {
		goto aC
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		i = db
		goto an
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto aC
	}
	fY = m.G1
	fZ = m.G28
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+47128)
	a = m.M
aC:
	i = 0
	goto an
a8:
	f5 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	bf = f5
	goto a9
bt:
	dI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dI {
		h = o
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dJ
	if dJ != 0 {
		h = o
		goto e
	}
	dK = o
	dL = U
	goto au
T:
	ak = 207
	Y = h
	goto g
bp:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto aD
	}
	gf = m.G8
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, dV, gg)
	a = m.M
	if gh != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto T
aD:
	bk = Fn3618(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	if bk == 0 {
		goto T
	}
	v = bk
	goto br
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bs:
	gl = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[102])))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if dY == 0 {
		goto bD
	}
	gn = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, h, dX)
	a = m.M
	V = gn
bE:
	if V != 0 {
		goto bF
	}
	r = 207
	s = h
	goto d
bD:
	gp = m.Env.PyObject_GetAttr(m, h, dX)
	a = m.M
	V = gp
	goto bE
bF:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gr = m.G32
	if gq == gr {
		goto bG
	}
	ah = v
	d3 = -2147483646
	W = 0
	d4 = aq
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	bl = Fn3612(m, ah, d4, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	if W == 0 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto aE
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	if bl == eb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	al = bl
	am = h
	goto C
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ + 1
bI:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto aG
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ah = aJ
	d3 = 3
	W = aI
	d4 = b + 72
	goto bH
i:
	eD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = C
	if aQ == 0 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto V
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto W
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	aR = 202
	if e == 0 {
		r = aR
		s = w
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		r = aR
		s = w
		goto d
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		r = aR
		s = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = aR
	s = w
	goto d
bb:
	gt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gt)+84))
	if en&67108864 == 0 {
		goto bK
	}
	gu = Fn3723(m, I, x)
	a = m.M
	bp = gu
aH:
	if bp == 0 {
		goto i
	}
	gC = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aN = gC
aI:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = es
	if aN == es {
		goto y
	}
	aO = aN
	goto bc
bK:
	gv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+84))
	if -1 < gw {
		goto k
	}
	if -1 < en {
		goto k
	}
	gx = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gx&1073741824 == 0 {
		goto k
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gy&64 == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bm == 0 {
		goto bL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if eo < 1 {
		goto i
	}
	ep = eo
	bn = bm + 16
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gz == x {
		aN = ai
		goto aI
	}
	eq = ep + -1
	if eq == 0 {
		goto i
	}
	ep = eq
	bn = bn + 4
	goto bM
k:
	gB = m.Env.PyErr_GivenExceptionMatches(m, I, x)
	a = m.M
	bp = gB
	goto aH
bL:
	bo = I
bN:
	if bo == 0 {
		goto bO
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if er != x {
		bo = er
		goto bN
	}
	aN = ai
	goto aI
bO:
	gA = m.G30
	bp = base.B2i32(x == gA)
	goto aH
}
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, ao, bR, aa, ap, bS, bT, c, aq, ar, as, bU, bV, bW, bX int32
	var bY, at, au, ab, bZ, b0, b1, b2, av, b3, ac, b4, x, aw, ax, b5 int32
	var b6, b7, ay, j, b8, az, b9, aA, ca, cb, e, y, ad, aB, aC, aD int32
	var cc, ae, cd, z, aE, aF, ce, cf, cg, aG, f, ch, ci, af, ag, aH int32
	var aI, aJ, aK, k, aL, g, aM, ah, cj, ck, n, aN, I, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, cl, aY, cm, aZ, cn, co, d, cp, cq int32
	var cr, cs, a0, a1, a2, a3, ct, J, cu, a4, cv, cw, ai, cx, a5, cy int32
	var cz, o, a6, cA, aj, cB, A, a7, a8, cC, cD, cE, a9, h, cF, ba int32
	var cG, bb, cH, cI, p, cJ, cK, ak, al, bc, bd, be, bf, w, bg, q int32
	var bh, cL, r, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, am, bt int32
	var bu, K, bv, L, bw, bx, s, l, t, u, v, by, bz, N, cM, cN int32
	var cO, bA, O, P, Q, R, bB, bC, B, C, D, S, T, U, bD, bE int32
	var V, E, bF, an, F, G, bG, bH, W, bI, i, X, bJ, bK, Y, bL int32
	var bM, Z, bN, bO, bP, H int32
	var cP int64
	_, _, _ = bY, b2, cO
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cP = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto o
	}
	if l2 != 0 {
		goto p
	}
	ap = 0
	bS = m.G1
	bT = Fn5760(m, l3, l1+l2<<2, b+64, b+56, ap, aa, bS+67739)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT < ap {
		goto K
	}
	if c != 0 {
		goto L
	}
	ar = b + 64
M:
	as = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 67739
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	bW = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, as+88246, b+48)
	a = m.M
K:
	if c == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	bP = m.G1
	Fn5664(m, bP+67717, 258, bP+1996)
	a = m.M
	H = 0
d:
	m.G0 = b + 80
	return H
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		H = i
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		H = i
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		H = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	H = i
	goto d
e:
	bI = m.G1
	Fn5664(m, bI+67717, W, bI+1996)
	a = m.M
	i = 0
	goto a
q:
	W = 261
	goto e
j:
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		i = F
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		i = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	goto a
f:
	bF = m.G1
	Fn5664(m, bF+67717, V, bF+1996)
	a = m.M
	an = 0
	if E == an {
		i = an
		goto a
	}
	F = an
	G = E
	goto j
r:
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		V = T
		E = U
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		V = T
		E = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	V = T
	E = U
	goto f
g:
	if B == 0 {
		V = C
		E = D
		goto f
	}
	S = B
	T = C
	U = D
	goto r
s:
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		B = O
		C = Q
		D = R
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		B = O
		C = Q
		D = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = O
	C = Q
	D = R
	goto g
t:
	bA = 0
	O = bA
	P = e
	Q = 264
	R = bA
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N + 67739
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N + 26280
	cM = m.G26
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+98397, b+16)
	a = m.M
	goto b
N:
	av = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[106])))
	ac = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[107])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ac, b4)
	a = m.M
	if x == 0 {
		goto O
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		j = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	j = x
u:
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto P
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, j, az)
	a = m.M
	e = ca
Q:
	y = 261
	if e != 0 {
		goto R
	}
	ad = 0
	s = ad
	l = j
	t = ad
	u = y
	v = ad
c:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if t == 0 {
		B = s
		C = u
		D = v
		goto g
	}
	O = s
	P = t
	Q = u
	R = v
	goto s
o:
	if l2 != 0 {
		goto p
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 67739
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, ab+88246, b)
	a = m.M
	goto b
L:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq != 0 {
		goto N
	}
	ar = b + 64 | 4
	goto M
O:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto S
	}
	b5 = m.G8
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, ax, b6)
	a = m.M
	if b7 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ay = Fn5667(m, ac)
	a = m.M
	if ay == 0 {
		goto q
	}
	j = ay
	goto u
P:
	cb = m.Env.PyObject_GetAttr(m, j, az)
	a = m.M
	e = cb
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[106])))
	ae = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	cd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ae, cd)
	a = m.M
	if z == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		f = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	f = z
x:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G32
	if ch == ci {
		goto U
	}
	k = e
	aL = b + 64 | 4
	g = 0
	aM = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	ah = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	n = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
	if n == 0 {
		goto W
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN + 1
X:
	I = m.Env.PyObject_Vectorcall(m, k, aL, aM, n)
	a = m.M
	if g == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if I != 0 {
		goto Y
	}
	K = 261
l:
	bv = m.G1
	Fn5664(m, bv+67717, K, bv+1996)
	a = m.M
	i = 0
	goto a
T:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto Z
	}
	ce = m.G8
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aF, cf)
	a = m.M
	if cg == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aG = Fn5667(m, ae)
	a = m.M
	if aG == 0 {
		goto t
	}
	f = aG
	goto x
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	k = af
	aL = b + 64
	g = ag
	aM = 1
	goto V
ac:
	s = w
	l = p
	t = q
	u = 270
	v = o
	goto c
W:
	L = 0
	if g != 0 {
		goto ad
	}
	s = 0
	l = f
	t = k
	u = y
	v = L
	goto c
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	cl = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[113])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aZ == 0 {
		goto ae
	}
	cn = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	d = cn
af:
	if d != 0 {
		goto ag
	}
	W = 267
	goto e
ae:
	co = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	d = co
	goto af
ag:
	cp = m.G33
	if d == cp {
		goto D
	}
	cq = m.G34
	if d == cq {
		goto D
	}
	cr = m.G5
	if d != cr {
		goto ah
	}
D:
	cs = m.G33
	a1 = base.B2i32(d == cs)
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a1 == 0 {
		goto aj
	}
	cu = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113])))
	if J == 0 {
		goto ak
	}
	cv = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	ai = cv
al:
	if ai != 0 {
		i = ai
		goto a
	}
	W = 268
	goto e
am:
	am = 267
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		K = am
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		K = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = am
	goto l
ah:
	a0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a0 < 0 {
		goto am
	}
	a1 = a0
	goto ai
aj:
	cx = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[114])))
	if J == 0 {
		goto an
	}
	cy = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	o = cy
ao:
	if o != 0 {
		goto ap
	}
	W = 269
	goto e
ak:
	cw = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	ai = cw
	goto al
an:
	cz = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	o = cz
	goto ao
ap:
	a6 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[106])))
	aj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[115])))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, aj, cB)
	a = m.M
	if A == 0 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		h = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 + 1
	h = A
F:
	cF = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[116])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bb == 0 {
		goto ar
	}
	cH = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	p = cH
as:
	if p != 0 {
		goto at
	}
	S = h
	T = 270
	U = o
	goto r
m:
	bs = m.G1
	Fn5664(m, bs+67717, 270, bs+1996)
	a = m.M
	F = 0
	G = o
	goto j
aq:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto au
	}
	cC = m.G8
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, a8, cD)
	a = m.M
	if cE == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a9 = Fn5667(m, aj)
	a = m.M
	if a9 == 0 {
		goto m
	}
	h = a9
	goto F
ar:
	cI = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	p = cI
	goto as
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G32
	if cJ == cK {
		goto av
	}
	w = h
	bg = b + 64 | 4
	q = 0
	bh = -2147483648
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cL = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[117])))
	if r == 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bi + 1
ax:
	bj = m.Env.PyObject_Vectorcall(m, w, bg, bh, r)
	a = m.M
	if q == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bj != 0 {
		F = bj
		G = o
		goto j
	}
	goto m
av:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
ay:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
az:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	w = ak
	bg = b + 64
	q = al
	bh = 1
	goto aw
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(bw <= 1073741823) {
		s = 0
		l = f
		t = k
		u = y
		v = L
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		s = 0
		l = f
		t = k
		u = y
		v = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = 0
	l = f
	t = k
	u = y
	v = L
	goto c
}
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fz, b, fA, c, fB, b7, fC, fD, fE, bj, b8, fF, fG, b9, fH, fI int32
	var fJ, l, fK, aj, fL, fM, bk, fN, fO, fP, ca, z, fQ, fR, fS, fT int32
	var fU, bl, cb, cc, cd, fV, ak, ce, cf, fW, j, fX, cg, bm, fY, ch int32
	var fZ, f0, p, aR, D, f1, ci, f2, cj, f3, f4, bn, ck, f5, f6, f7 int32
	var f8, bo, cl, q, cm, cn, co, f9, ga, cp, cq, cr, aS, cs, gb, ct int32
	var cu, gc, bp, aT, aU, aV, cv, i, aW, al, E, gd, ge, cw, gf, bq int32
	var cx, br, cy, cz, bs, bt, cA, cB, gg, gh, gi, cC, cD, cE, cF, gj int32
	var bu, gk, am, cG, cH, gl, gm, gn, cI, k, gp, gq, cJ, gr, gs, gt int32
	var bv, cK, v, bw, cL, gu, gv, cM, gw, gx, gy, O, cN, gz, gA, gB int32
	var cO, cP, cQ, gC, gD, gE, gF, gG, gH, an, ao, cR, cS, bx, by, cT int32
	var cU, F, P, aX, aY, gI, gJ, gK, gL, cV, aZ, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, h, bz, c4, gM, gN, c5, c6, a0, c7, gO, c8, bA, c9 int32
	var da, ap, gP, gQ, gR, gS, bB, db, dc, gT, gU, gV, a1, dd, bC, de int32
	var bD, df, dg, aq, ar, dh, di, r, dj, dk, gW, bE, G, as, dl, gX int32
	var gY, dm, dn, do, dp, dq, at, au, a2, dr, ds, a3, dt, du, Y, dv int32
	var dw, gZ, g0, a4, dx, dy, av, Z, dz, dA, g1, g2, bF, dB, dC, H int32
	var dD, g3, bG, g4, g5, dE, dF, bH, dG, g6, g7, dH, g8, g9, ha, n int32
	var hb, aw, hc, hd, bI, he, hf, hg, dI, A, hh, hi, hj, hk, hl, bJ int32
	var dJ, dK, dL, hm, ax, dM, dN, hn, dO, bK, ho, dP, hp, hq, s, hr int32
	var dQ, hs, dR, bL, ht, hu, bM, dS, hv, bN, bO, bP, hw, hx, hy, dT int32
	var dU, o, dV, dW, dX, hz, hA, hB, hC, dY, dZ, d0, d1, d2, d3, hD int32
	var bQ, hE, ay, d4, d5, hF, hG, hH, d6, w, hI, hJ, d7, hK, hL, hM int32
	var hN, hO, bR, bS, d8, d9, ea, eb, az, aa, ec, ed, hP, hQ, hR, hS int32
	var hT, hU, ee, a5, ef, eg, eh, ei, ej, ek, hV, el, bT, hW, em, hX int32
	var hY, t, hZ, en, h0, eo, bU, h1, h2, bV, ep, h3, h4, h5, h6, eq int32
	var er, x, es, et, h7, h8, h9, ia, eu, ev, ew, ex, ey, ez, ib, eA int32
	var ic, id, B, ie, ig, eB, ih, ii, ij, eC, ik, il, bW, bX, eD, eE int32
	var eF, eG, bY, eH, eI, aA, im, in, io, ip, a6, eJ, eK, eL, eM, iq int32
	var a7, eN, ir, is, it, iu, eO, iv, eP, iw, ix, u, eQ, eR, eS, iy int32
	var iz, a8, eT, bZ, eU, eV, eW, eX, eY, eZ, e0, e1, e2, Q, R, S int32
	var e3, e4, e5, e6, iA, e7, e8, iB, iC, iD, b0, b1, e9, aB, aC, fa int32
	var b2, b3, a9, ba, bb, fb, b4, b5, fc, ab, ac, ad, ae, fd, fe, ff int32
	var fg, fh, fi, fj, I, J, K, L, C, N, y, fk, fl, fm, fn, bc int32
	var bd, be, bf, bg, fo, fp, aD, aE, aF, aG, af, ag, ah, ai, fq, fr int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, fs, ft, T, U, V, W, X int32
	var fu, fv, d, f, e, g, b6, iE, fw, aQ, bh, bi, fx, fy int32
	_, _, _, _, _, _, _ = gt, gS, gV, hM, ij, it, iD
	fz = m.G0
	b = fz - 144
	m.G0 = b
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if fA != 0 {
		fx = b
		fy = 0
		goto aB
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fB = m.G5
	if l2 == fB {
		goto aC
	}
	b7 = 150
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = b7
		goto a
	}
	fC = m.G1
	fD = m.G26
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+60006)
	a = m.M
	d = l0
	f = l1
	e = b
	g = b7
a:
	b6 = 0
	iE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if iE == b6 {
		aQ = d
		bh = e
		bi = b6
		goto s
	}
	fw = m.G1
	Fn7449(m)
	a = m.M
	Fn7271(m, fw+66751, g, fw+1091)
	a = m.M
	aQ = d
	bh = e
	bi = b6
s:
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = -1
	Fn7282(m, aQ)
	a = m.M
	fx = bh
	fy = bi
aB:
	m.G0 = fx + 144
	return fy
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = m.G23
	fG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[118])))
	if b8 == fF {
		goto aD
	}
	fH = m.G18
	if b8 != fH {
		goto aE
	}
aD:
	fI = Fn7456(m, bj, b9)
	a = m.M
	l = fI
aF:
	if l != 0 {
		goto aG
	}
	d = l0
	f = l1
	e = b
	g = 152
	goto a
aE:
	fJ = m.Env.PyObject_GetItem(m, bj, b9)
	a = m.M
	l = fJ
	goto aF
aG:
	fK = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[119])))
	fL = m.G5
	if aj != fL {
		goto aH
	}
	fM = m.G5
	if l != fM {
		goto g
	}
	ak = 1
h:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	if ak == 0 {
		goto aI
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fW)+52)) = 1
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j != 0 {
		goto aJ
	}
	d = l0
	f = l1
	e = b
	g = 154
	goto a
i:
	if X == 0 {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fu {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fv
	if fv != 0 {
		d = T
		f = U
		e = V
		g = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = T
	f = U
	e = V
	g = W
	goto a
t:
	fs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fs {
		T = aK
		U = aL
		V = aN
		W = aO
		X = aP
		goto i
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft
	if ft != 0 {
		T = aK
		U = aL
		V = aN
		W = aO
		X = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	T = aK
	U = aL
	V = aN
	W = aO
	X = aP
	goto i
j:
	if aH == 0 {
		T = l0
		U = l1
		V = b
		W = aI
		X = aJ
		goto i
	}
	aK = l0
	aL = l1
	aM = aH
	aN = b
	aO = aI
	aP = aJ
	goto t
k:
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		aH = af
		aI = ag
		aJ = ai
		goto j
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		aH = af
		aI = ag
		aJ = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aH = af
	aI = ag
	aJ = ai
	goto j
l:
	if aF == 0 {
		aH = aD
		aI = aE
		aJ = aG
		goto j
	}
	af = aD
	ag = aE
	ah = aF
	ai = aG
	goto k
H:
	fo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fo {
		aD = bc
		aE = be
		aF = bf
		aG = bg
		goto l
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fp
	if fp != 0 {
		aD = bc
		aE = be
		aF = bf
		aG = bg
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aD = bc
	aE = be
	aF = bf
	aG = bg
	goto l
c:
	fk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if y == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if J == 0 {
		aD = I
		aE = K
		aF = L
		aG = N
		goto l
	}
	bc = I
	bd = J
	be = K
	bf = L
	bg = N
	goto H
J:
	I = fe
	J = ff
	K = fg
	L = fh
	C = fi
	N = fj
	y = 0
	goto c
e:
	fd = 0
	fe = ab
	ff = fd
	fg = ac
	fh = fd
	fi = ad
	fj = ae
	goto J
v:
	fc = 0
	ab = fc
	ac = b4
	ad = b5
	ae = fc
	goto e
m:
	fb = 0
	I = a9
	J = fb
	K = D
	L = fb
	C = j
	N = ba
	y = bb
	goto c
w:
	a9 = 0
	ba = b2
	bb = b3
	goto m
f:
	fa = 0
	I = fa
	J = aB
	K = D
	L = fa
	C = j
	N = aC
	y = i
	goto c
x:
	e9 = 0
	I = e9
	J = e9
	K = D
	L = b0
	C = j
	N = b1
	y = i
	goto c
K:
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	e6 = 0
	iA = Fn7457(m)
	a = m.M
	if iA != 0 {
		b0 = G
		b1 = e6
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e3
	e7 = m.G1
	if G != 0 {
		goto aK
	}
	e8 = 26280
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7 + e8
	iB = m.G39
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, e7+49410, b+80)
	a = m.M
	b0 = G
	b1 = e6
	goto x
d:
	af = 0
	ag = Q
	ah = R
	ai = S
	goto k
b:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		aQ = l0
		bh = b
		bi = e0
		goto s
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	aQ = l0
	bh = b
	bi = e2
	goto s
M:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto b
N:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	hz = m.G33
	if o == hz {
		goto P
	}
	hA = m.G34
	if o == hA {
		goto P
	}
	hB = m.G5
	if o != hB {
		goto aN
	}
P:
	hC = m.G33
	d0 = base.B2i32(o == hC)
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if d0 == 0 {
		goto n
	}
	d3 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[120])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[121])))
	hE = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bQ, hE)
	a = m.M
	if ay == 0 {
		goto aP
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d4 {
		w = ay
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4 + 1
	w = ay
R:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+36))
	if hJ != 0 {
		goto aQ
	}
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d7 + 67581
	hK = m.G9
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, d7+59457, b+32)
	a = m.M
	aK = l0
	aL = l1
	aM = w
	aN = b
	aO = 158
	aP = 0
	goto t
aR:
	dT = 0
	dU = m.Env.PyObject_Call(m, s, dQ, dT)
	a = m.M
	if dU != 0 {
		o = dU
		goto N
	}
	ab = 0
	ac = 157
	ad = s
	ae = dT
	goto e
aS:
	hw = m.G1
	hx = m.G28
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	m.Env.PyErr_SetString(m, hy, hw+47128)
	a = m.M
	ab = 0
	ac = bL
	ad = s
	ae = bM
	goto e
y:
	ab = 0
	ac = bN
	ad = bO
	ae = bP
	goto e
aT:
	fV = m.Env.PyUnicode_Equal(m, l, aj)
	a = m.M
	ak = base.B2i32(fV != 0)
	goto h
g:
	ca = 152
	z = m.Env.PyObject_RichCompare(m, l, aj, int32(2))
	a = m.M
	if z == 0 {
		b4 = ca
		b5 = l
		goto v
	}
	fQ = m.G33
	if z == fQ {
		goto S
	}
	fR = m.G34
	if z == fR {
		goto S
	}
	fS = m.G5
	if z != fS {
		goto aU
	}
S:
	fT = m.G33
	bl = base.B2i32(z == fT)
aV:
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	cd = 0
	if cd <= bl {
		ak = bl
		goto h
	}
	bN = ca
	bO = l
	bP = cd
	goto y
aH:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fN = m.G12
	if bk == fN {
		goto g
	}
	fO = m.G11
	if bk != fO {
		goto aW
	}
	if l != aj {
		goto g
	}
	ak = 1
	goto h
aW:
	fP = m.G15
	if bk != fP {
		goto g
	}
	if l != aj {
		goto aT
	}
	ak = 1
	goto h
aU:
	fU = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bl = fU
	goto aV
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g6 = m.G23
	g7 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[118])))
	if dG == g6 {
		goto aX
	}
	g8 = m.G18
	if dG != g8 {
		goto aY
	}
aX:
	g9 = Fn7456(m, bH, dH)
	a = m.M
	n = g9
aZ:
	if n != 0 {
		goto a0
	}
	d = l0
	f = l1
	e = b
	g = 156
	goto a
aJ:
	fX = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[122])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if ch == 0 {
		goto a1
	}
	fZ = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, bm, cg)
	a = m.M
	p = fZ
a2:
	aR = 0
	D = 154
	if p != 0 {
		goto a3
	}
	ab = aR
	ac = D
	ad = j
	ae = 0
	goto e
a1:
	f0 = m.Env.PyObject_GetAttr(m, bm, cg)
	a = m.M
	p = f0
	goto a2
a3:
	f1 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[123])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(f2)+64))
	if cj == 0 {
		goto a4
	}
	f3 = m.G1
	f4 = m.Env.Py_EnterRecursiveCall(m, f3+12836)
	a = m.M
	if f4 == 0 {
		goto a5
	}
	a9 = aR
	ba = 0
	bb = p
	goto m
U:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	co = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f9 = m.G22
	if co == f9 {
		goto a6
	}
	ga = m.G16
	if co != ga {
		goto a7
	}
a6:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if cp <= 1073741823 {
		goto a8
	}
	i = q
	aW = 0
	al = 0
z:
	E = aW
W:
	if al != 0 {
		goto a9
	}
	gd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ge = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gd != ge {
		goto ba
	}
	if cw <= E {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(gf+E<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cx < 1073741824 {
		cz = cx
		bs = bq
		goto X
	}
	bt = bq
Y:
	h = bt
	bz = E + 1
bb:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gM = m.G16
	if c4 == gM {
		goto bc
	}
	gN = m.G22
	if c4 != gN {
		goto bd
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c5 != 2 {
		ap = c5
		goto Z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		c8 = c6
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
	gO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = gO
be:
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if c9 <= 1073741823 {
		bD = bA
		df = a0
		dg = c9
		goto aa
	}
	aq = bA
	ar = a0
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		at = aq
		au = ar
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di == 0 {
		do = aq
		dp = h
		dq = ar
		goto ac
	}
	at = aq
	au = ar
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	if a2 == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	if a3 == 0 {
		goto B
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dt {
		goto B
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = du
	if du != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dv {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv + 1
bf:
	dw = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	a4 = m.Env.PyObject_VectorcallMethod(m, g0, b+112, int32(-2147483646), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dx {
		goto ad
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dy
	if dy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	av = 0
	if a4 == av {
		b2 = av
		b3 = i
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz + 1
bg:
	dA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	bF = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ae:
	if bF == 0 {
		aB = a4
		aC = av
		goto f
	}
	H = m.Env.PyList_New(m, int32(2))
	a = m.M
	if H != 0 {
		goto bh
	}
	I = bF
	J = a4
	K = D
	L = 0
	C = j
	N = av
	y = i
	goto c
a4:
	bo = 0
	cl = m.Env.PyObject_Call(m, p, ci, bo)
	a = m.M
	if cl == bo {
		b2 = bo
		b3 = p
		goto w
	}
	q = cl
	goto U
a5:
	bn = 0
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, p, ci, bn)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		q = ck
		goto U
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 != 0 {
		b2 = bn
		b3 = p
		goto w
	}
	f6 = m.G1
	f7 = m.G28
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.Env.PyErr_SetString(m, f8, f6+47128)
	a = m.M
	a9 = 0
	ba = bn
	bb = p
	goto m
af:
	if 1073741823 < bp {
		i = aT
		aW = aU
		al = aV
		goto z
	}
	cv = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		i = aT
		aW = aU
		al = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = aT
	aW = aU
	al = aV
	goto z
a7:
	aS = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if aS != 0 {
		goto bi
	}
	cs = 0
	fe = aR
	ff = q
	fg = D
	fh = cs
	fi = j
	fj = cs
	goto J
a8:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	cr = 0
	bp = cq
	aT = q
	aU = cr
	aV = cr
	goto af
bi:
	gb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	if ct == 0 {
		cu = 0
		I = aR
		J = q
		K = D
		L = cu
		C = j
		N = cu
		y = aS
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = gc
	aT = aS
	aU = -1
	aV = ct
	goto af
o:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	cF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[120])))
	bu = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[121])))
	gk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bu, gk)
	a = m.M
	if am == 0 {
		goto bj
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		k = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	k = am
ah:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+36))
	if gq != 0 {
		goto bk
	}
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ + 67581
	gr = m.G9
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, cJ+59457, b+96)
	a = m.M
	Q = 155
	R = k
	S = 0
	goto d
a9:
	cA = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cA != 0 {
		h = cA
		bz = E
		goto bb
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto o
	}
	gg = m.G37
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn7305(m, cB, gh)
	a = m.M
	if gi != 0 {
		goto bl
	}
	cC = 0
	a9 = cC
	ba = cC
	bb = i
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
	bt = bs
	goto Y
ba:
	if cw <= E {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		bt = br
		goto Y
	}
	cz = cy
	bs = br
	goto X
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto ai
	}
	gl = m.G8
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cH, gm)
	a = m.M
	if gn != 0 {
		goto bm
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
ai:
	cI = Fn7274(m, bu)
	a = m.M
	if cI != 0 {
		k = cI
		goto ah
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bk:
	bv = 0
	cK = 155
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == bv {
		Q = cK
		R = k
		S = bv
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gu = m.G23
	gv = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[126])))
	if cL == gu {
		goto bn
	}
	gw = m.G18
	if cL != gw {
		goto bo
	}
bn:
	gx = Fn7456(m, bw, cM)
	a = m.M
	O = gx
bp:
	if O == 0 {
		af = v
		ag = cK
		ah = k
		ai = bv
		goto k
	}
	cN = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[126])))
	gB = m.Env.PyDict_SetItem(m, v, gA, O)
	a = m.M
	if cN <= gB {
		goto bq
	}
	bc = v
	bd = O
	be = 155
	bf = k
	bg = cN
	goto H
bo:
	gy = m.Env.PyObject_GetItem(m, bw, cM)
	a = m.M
	O = gy
	goto bp
bq:
	cO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cO {
		goto aj
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cP
	if cP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cQ = 0
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[127])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = m.Env.PyDict_SetItem(m, v, gD, gE)
	a = m.M
	if !(cQ <= gF) {
		af = v
		ag = 155
		ah = k
		ai = cQ
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gH = m.G32
	if gG == gH {
		goto br
	}
	F = 0
	P = k
	aX = -2147483645
	aY = b + 112 | 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	cV = 0
	aZ = Fn7264(m, P, aY, aX, cV)
	a = m.M
	if F == cV {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if aZ != 0 {
		goto bs
	}
	d = l0
	f = l1
	e = b
	g = 155
	goto a
br:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cR + 1
bt:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cS + 1
bu:
	bx = 4
	by = b + 112
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		F = ao
		P = an
		aX = bx
		aY = by
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		F = ao
		P = an
		aX = bx
		aY = by
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = ao
	P = an
	aX = bx
	aY = by
	goto C
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c2 {
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c3
	if c3 == 0 {
		eZ = aZ
		goto M
	}
	goto b
ac:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	at = do
	au = dq
	goto p
bd:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto bv
	}
	aB = h
	aC = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dg + 1
	aq = bD
	ar = df
	goto ab
bw:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dd {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dd + 1
bx:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= de {
		aq = bC
		ar = a1
		goto ab
	}
	bD = bC
	df = a1
	dg = de
	goto aa
Z:
	if ap < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gP = m.G1
	gQ = m.G39
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+98481, b+48)
	a = m.M
	aB = h
	aC = 0
	goto f
bc:
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if da == 2 {
		goto bw
	}
	ap = da
	goto Z
by:
	bB = 0
	if ap < bB {
		aB = h
		aC = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	db = m.G1
	if ap == 1 {
		goto bz
	}
	dc = 26280
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db + dc
	gT = m.G39
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, db+49410, b+64)
	a = m.M
	aB = h
	aC = bB
	goto f
bz:
	dc = 99017
	goto bA
bv:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	G = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if G == 0 {
		e3 = 0
		goto K
	}
	as = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		e3 = 1
		goto K
	}
	dl = 0
	gX = m.T0[bE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gY = Fn7454(m, gX, 2)
	a = m.M
	if gY < dl {
		I = as
		J = dl
		K = D
		L = G
		C = j
		N = r
		y = i
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		at = as
		au = G
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		at = as
		au = G
		goto p
	}
	do = as
	dp = r
	dq = G
	goto ac
bh:
	dD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(dD))) = a4
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if !(g3 <= bG) {
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG + 1
		g4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
		*(*int32)(unsafe.Add(a, uint32(g4+bG<<2))) = H
		E = bz
		goto W
	}
	g5 = m.Env.PyList_Append(m, j, H)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		goto an
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	if g5 == 0 {
		E = bz
		goto W
	}
	b0 = H
	b1 = av
	goto x
aY:
	ha = m.Env.PyObject_GetItem(m, bH, dH)
	a = m.M
	n = ha
	goto aZ
a0:
	hb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[129])))
	hc = m.G5
	if aw != hc {
		goto bB
	}
	hd = m.G5
	if n != hd {
		goto q
	}
	ax = 1
r:
	dM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if ax == 0 {
		goto b
	}
	hn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[122])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if dP == 0 {
		goto bC
	}
	hp = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, bK, dO)
	a = m.M
	s = hp
bD:
	if s != 0 {
		goto bE
	}
	d = l0
	f = l1
	e = b
	g = 157
	goto a
bF:
	hm = m.Env.PyUnicode_Equal(m, n, aw)
	a = m.M
	ax = base.B2i32(hm != 0)
	goto r
q:
	dI = 156
	A = m.Env.PyObject_RichCompare(m, n, aw, int32(2))
	a = m.M
	if A == 0 {
		b4 = dI
		b5 = n
		goto v
	}
	hh = m.G33
	if A == hh {
		goto ap
	}
	hi = m.G34
	if A == hi {
		goto ap
	}
	hj = m.G5
	if A != hj {
		goto bG
	}
ap:
	hk = m.G33
	bJ = base.B2i32(A == hk)
bH:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto aq
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	dL = 0
	if dL <= bJ {
		ax = bJ
		goto r
	}
	bN = dI
	bO = n
	bP = dL
	goto y
bB:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	he = m.G12
	if bI == he {
		goto q
	}
	hf = m.G11
	if bI != hf {
		goto bI
	}
	if n != aw {
		goto q
	}
	ax = 1
	goto r
bI:
	hg = m.G15
	if bI != hg {
		goto q
	}
	if n != aw {
		goto bF
	}
	ax = 1
	goto r
bG:
	hl = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bJ = hl
	goto bH
bC:
	hq = m.Env.PyObject_GetAttr(m, bK, dO)
	a = m.M
	s = hq
	goto bD
bE:
	hr = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[130])))
	hs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dR == 0 {
		goto aR
	}
	bL = 157
	ht = m.G1
	hu = m.Env.Py_EnterRecursiveCall(m, ht+12836)
	a = m.M
	if hu != 0 {
		b4 = bL
		b5 = s
		goto v
	}
	bM = 0
	dS = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, s, dQ, bM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dS != 0 {
		o = dS
		goto N
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto aS
	}
	bN = bL
	bO = s
	bP = bM
	goto y
aN:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto aO
	}
	Q = 157
	R = o
	S = dY
	goto d
n:
	hV = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[122])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hW = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if em == 0 {
		goto bJ
	}
	hX = m.T0[em].(func(*base.Module, int32, int32) int32)(m, bT, el)
	a = m.M
	t = hX
bK:
	if t != 0 {
		goto bL
	}
	d = l0
	f = l1
	e = b
	g = 159
	goto a
aP:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ar
	}
	hF = m.G8
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, d5, hG)
	a = m.M
	if hH != 0 {
		goto bM
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
ar:
	d6 = Fn7274(m, bQ)
	a = m.M
	if d6 != 0 {
		w = d6
		goto R
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
aQ:
	hN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hO = m.G32
	if hN == hO {
		goto bN
	}
	az = w
	aa = 0
	ec = b + 112 | 4
	ed = -2147483644
bO:
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hU
	ee = 0
	a5 = Fn7264(m, az, ec, ed, ee)
	a = m.M
	if aa == ee {
		goto E
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto E
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
as:
	if a5 != 0 {
		goto bP
	}
	d = l0
	f = l1
	e = b
	g = 158
	goto a
bN:
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d8 + 1
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d9 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d9 + 1
bR:
	ea = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	az = bR
	aa = bS
	ec = b + 112
	ed = 5
	goto bO
bP:
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto n
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto n
bJ:
	hY = m.Env.PyObject_GetAttr(m, bT, el)
	a = m.M
	t = hY
	goto bK
bL:
	hZ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[132])))
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+64))
	if eo == 0 {
		goto bS
	}
	bU = 159
	h1 = m.G1
	h2 = m.Env.Py_EnterRecursiveCall(m, h1+12836)
	a = m.M
	if h2 == 0 {
		goto bT
	}
	Q = bU
	R = t
	S = 0
	goto d
au:
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < es {
		goto av
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	h7 = m.G33
	if x == h7 {
		goto aw
	}
	h8 = m.G34
	if x == h8 {
		goto aw
	}
	h9 = m.G5
	if x != h9 {
		goto bU
	}
aw:
	ia = m.G33
	ew = base.B2i32(x == ia)
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if ew != 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	if ib != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = 1
	eA = 161
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[121])))
	B = Fn7263(m, id)
	a = m.M
	if B == 0 {
		d = l0
		f = l1
		e = b
		g = eA
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+36))
	if ig != 0 {
		goto bW
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB + 67581
	ih = m.G9
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, eB+59457, b)
	a = m.M
	eC = 0
	ab = eC
	ac = 161
	ad = B
	ae = eC
	goto e
bS:
	eq = 0
	er = m.Env.PyObject_Call(m, t, en, eq)
	a = m.M
	if er != 0 {
		x = er
		goto au
	}
	Q = 159
	R = t
	S = eq
	goto d
bT:
	bV = 0
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, t, en, bV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ep != 0 {
		x = ep
		goto au
	}
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 != 0 {
		Q = bU
		R = t
		S = bV
		goto d
	}
	h4 = m.G1
	h5 = m.G28
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.Env.PyErr_SetString(m, h6, h4+47128)
	a = m.M
	Q = bU
	R = t
	S = bV
	goto d
bU:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eu <= ev {
		ew = ev
		goto bV
	}
	aK = l0
	aL = l1
	aM = x
	aN = b
	aO = 159
	aP = eu
	goto t
bW:
	ik = *(*int32)(unsafe.Add(a, uint32(B)+4))
	il = m.G32
	if ik == il {
		goto bX
	}
	bY = 0
	eH = b + 116
	eI = -2147483646
	aA = B
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = in
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ip
	a6 = Fn7264(m, aA, eH, eI, 0)
	a = m.M
	Fn7241(m, bY)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	if a6 == 0 {
		d = l0
		f = l1
		e = b
		g = eA
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eL {
		goto az
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM
	if eM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
az:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(iq)+32))
	if a7 != 0 {
		goto bZ
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eN + 40739
	ir = m.G9
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, eN+59457, b+16)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 162
	goto a
bX:
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eE + 1
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	bY = bX
	eH = b + 112
	eI = 3
	aA = bW
	goto bY
bZ:
	iu = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[134])))
	iv = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eP == 0 {
		goto b2
	}
	iw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, a7, eO)
	a = m.M
	u = iw
b3:
	eQ = 162
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = eQ
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eR + 1
b4:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eS
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	a8 = m.Env.PyObject_VectorcallMethod(m, iz, b+112, int32(-2147483647), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eT {
		goto F
	}
	bZ = eT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ
	if bZ != 0 {
		eV = bZ
		goto b5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eU {
		goto F
	}
	eV = eU
b5:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if a8 == 0 {
		d = l0
		f = l1
		e = b
		g = eQ
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eX {
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eY
	if eY != 0 {
		goto b
	}
	eZ = a8
	goto M
b2:
	ix = m.Env.PyObject_GetAttr(m, a7, eO)
	a = m.M
	u = ix
	goto b3
aK:
	e8 = 99017
	goto aL
}
func Fn7636(m *base.Module) int32 {
	a := m.M
	var bf, b, ai, c, L, bg, bh, bi, bj, aj, N, bk, bl, bm, bn, ak int32
	var z, bo, bp, bq, br, bs, al, A, bt, bu, bv, bw, bx, am, p, by int32
	var bz, bA, bB, bC, bD, bE, bF, an, l, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ao, k, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ap int32
	var g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, B int32
	var cd, ce, cf, cg, ch, ar, C, ci, cj, ck, cl, cm, as, u, cn, co int32
	var cp, cq, cr, cs, at, s, ct, cu, cv, cw, cx, cy, cz, au, O, cA int32
	var cB, cC, cD, av, P, cE, cF, cG, cH, aw, f, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, Q, cW, cX, cY, cZ, ay int32
	var R, c0, c1, c2, c3, az, S, c4, c5, c6, c7, aA, T, c8, c9, da int32
	var db, aB, e, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, aC, d, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, af, d1, d2, d3, aD, v, d4, d5 int32
	var d6, d7, d8, d9, aE, q, ea, eb, ec, aF, aG, ed, ee, ef, aH, h int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, aI, i, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aJ, n, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, aK, j, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, aL, D, e0, e1, e2, e3, e4, aM, r, e5, e6, e7 int32
	var e8, e9, fa, fb, aN, w, fc, fd, fe, ff, fg, aO, t, fh, fi, fj int32
	var fk, fl, fm, fn, aP, x, fo, fp, fq, fr, fs, ft, aQ, U, fu, fv int32
	var fw, fx, aR, V, fy, fz, fA, fB, aS, W, fC, fD, fE, fF, aT, E int32
	var fG, fH, fI, fJ, fK, aU, X, fL, fM, fN, fO, aV, Y, fP, fQ, fR int32
	var fS, aW, Z, fT, fU, fV, fW, aX, o, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, aY, aa, f6, f7, f8, f9, aZ, F, ga, gb, gc, gd, ge, a0 int32
	var y, gf, gg, gh, gi, gj, gk, a1, G, gl, gm, gn, gp, gq, a2, H int32
	var gr, gs, gt, gu, gv, a3, I, gw, gx, gy, gz, gA, a4, J, gB, gC int32
	var gD, gE, gF, a5, ab, gG, gH, gI, gJ, a6, ac, gK, gL, gM, gN, a7 int32
	var ad, gO, gP, gQ, gR, a8, K, gS, gT, gU, gV, gW, a9, ba, bb, ag int32
	var bc, ah, bd, be, ae int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ int64
	bf = m.G0
	b = bf - 576
	m.G0 = b
	ai = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ae = ai
		goto b
	}
	L = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bg
	gX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gX
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[138])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	aj = Fn7661(m, b+408, b+416, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141]))) = aj
	if aj == 0 {
		goto a
	}
	N = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	bl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[143])))
	ak = Fn7661(m, b+400, b+416, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bp
	gZ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	al = Fn7661(m, b+392, b+416, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bu
	g0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[138])))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	am = Fn7661(m, b+384, b+416, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bC
	g1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	an = Fn7661(m, b+376, b+416, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163]))) = an
	if an == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	g2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	ao = Fn7661(m, b+368, b+416, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174]))) = ao
	if ao == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = g3
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	g4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g4
	ap = Fn7661(m, b+360, b+416, bZ, bY, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[182]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b9
	g5 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g5
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	aq = Fn7661(m, b+352, b+416, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ce
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g6
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	ar = Fn7661(m, b+344, b+416, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cj
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	ck = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	as = Fn7661(m, b+336, b+416, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cp
	g8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g8
	cq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	at = Fn7661(m, b+328, b+416, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209]))) = at
	if at == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g9
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	au = Fn7661(m, b+320, b+416, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cA
	ha = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	av = Fn7661(m, b+312, b+416, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hb
	cF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[138])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[220])))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[221])))
	aw = Fn7661(m, b+304, b+416, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[222]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cS
	hc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hc
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	ax = Fn7661(m, b+296, b+416, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = ax
	if ax == 0 {
		goto a
	}
	Q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cW
	hd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hd
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[235])))
	ay = Fn7661(m, b+288, b+416, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c0
	he = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = he
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[138])))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	az = Fn7661(m, b+280, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[238]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	hf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hf
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[240])))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[241])))
	aA = Fn7661(m, b+272, b+416, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[242]))) = aA
	if aA == 0 {
		goto a
	}
	T = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c8
	hg = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hg
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[138])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[244])))
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[245])))
	aB = Fn7661(m, b+264, b+416, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dp
	hh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	aC = Fn7661(m, b+256, b+416, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d0
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = af
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	hi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hi
	aD = Fn7661(m, b+248, b+416, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283]))) = aD
	if aD == 0 {
		goto a
	}
	v = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = d6
	hj = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	aE = Fn7661(m, b+240, b+416, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[288]))) = aE
	if aE == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ec
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aG
	hk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hk
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	aH = Fn7661(m, b+232, b+416, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295]))) = aH
	if aH == 0 {
		goto a
	}
	h = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	hl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hl
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	aI = Fn7661(m, b+224, b+416, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306]))) = aI
	if aI == 0 {
		goto a
	}
	i = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eC
	hm = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hm
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	aJ = Fn7661(m, b+216, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	hn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hn
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[312])))
	ho = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	aK = Fn7661(m, b+208, b+416, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[314]))) = aK
	if aK == 0 {
		goto a
	}
	j = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eU
	hp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hp
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eW
	hq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hq
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	aL = Fn7661(m, b+200, b+416, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318]))) = aL
	if aL == 0 {
		goto a
	}
	D = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e1
	hr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hr
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[320])))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[321])))
	aM = Fn7661(m, b+192, b+416, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[322]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	hs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hs
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e8
	ht = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	fa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	fb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327])))
	aN = Fn7661(m, b+184, b+416, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[328]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	hu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[330])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
	aO = Fn7661(m, b+176, b+416, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[332]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fk
	hw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[336])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[337])))
	aP = Fn7661(m, b+168, b+416, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[338]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fq
	hx = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hx
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	aQ = Fn7661(m, b+160, b+416, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342]))) = aQ
	if aQ == 0 {
		goto a
	}
	U = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	hy = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hy
	fv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	fw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[344])))
	fx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[345])))
	aR = Fn7661(m, b+152, b+416, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[346]))) = aR
	if aR == 0 {
		goto a
	}
	V = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fy
	hz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hz
	fz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[348])))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[349])))
	aS = Fn7661(m, b+144, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[350]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	hA = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hA
	fD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	fE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[352])))
	fF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[353])))
	aT = Fn7661(m, b+136, b+416, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[354]))) = aT
	if aT == 0 {
		goto a
	}
	E = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	hB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[357])))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[358])))
	aU = Fn7661(m, b+128, b+416, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[359]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fL
	hC = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hC
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[361])))
	fO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[362])))
	aV = Fn7661(m, b+120, b+416, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[363]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fP
	hD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[365])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[366])))
	aW = Fn7661(m, b+112, b+416, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[367]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fT
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hE
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[369])))
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[370])))
	aX = Fn7661(m, b+104, b+416, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[371]))) = aX
	if aX == 0 {
		goto a
	}
	o = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f2
	hF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[377])))
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[378])))
	aY = Fn7661(m, b+96, b+416, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[379]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f6
	hG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[138])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[381])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[382])))
	aZ = Fn7661(m, b+88, b+416, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[383]))) = aZ
	if aZ == 0 {
		goto a
	}
	F = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gb
	hH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hH
	gc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[385])))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[386])))
	a0 = Fn7661(m, b+80, b+416, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[387]))) = a0
	if a0 == 0 {
		goto a
	}
	y = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gh
	hI = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	gi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[391])))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[392])))
	a1 = Fn7661(m, b+72, b+416, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[393]))) = a1
	if a1 == 0 {
		goto a
	}
	G = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gm
	hJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hJ
	gn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[395])))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[396])))
	a2 = Fn7661(m, b+64, b+416, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[397]))) = a2
	if a2 == 0 {
		goto a
	}
	H = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gs
	hK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hK
	gt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[399])))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[396])))
	a3 = Fn7661(m, b+56, b+416, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[400]))) = a3
	if a3 == 0 {
		goto a
	}
	I = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gx
	hL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hL
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[402])))
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[396])))
	a4 = Fn7661(m, b+48, b+416, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[403]))) = a4
	if a4 == 0 {
		goto a
	}
	J = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gC
	hM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	gE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[405])))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[396])))
	a5 = Fn7661(m, b+40, b+416, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[406]))) = a5
	if a5 == 0 {
		goto a
	}
	ab = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gG
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138])))
	gI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[408])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[409])))
	a6 = Fn7661(m, b+32, b+416, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[410]))) = a6
	if a6 == 0 {
		goto a
	}
	ac = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gK
	hO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[412])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[413])))
	a7 = Fn7661(m, b+24, b+416, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[414]))) = a7
	if a7 == 0 {
		goto a
	}
	ad = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gO
	hP = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hP
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[416])))
	gR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[417])))
	a8 = Fn7661(m, b+16, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[418]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gT
	hQ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	gU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[421])))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[417])))
	a9 = Fn7661(m, b+8, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[422]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		ae = 0
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ag = 0
	if bb == ag {
		be = ag
		goto c
	}
	ae = ag
b:
	m.G0 = b + 576
	return ae
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = be
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		ae = ai
		goto b
	}
	ah = -1
	bd = bc + ah
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		ae = ah
		goto b
	}
	be = ah
	goto c
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, f6, b, cc, cd, g, ce, f7, bw, bx, cf, by, cg, ch, ci, f8 int32
	var cj, f9, ck, bz, bA, cl, ga, cm, cn, bB, aa, ab, gb, gc, gd, ge int32
	var co, bC, cp, bD, cq, a3, gf, gg, gh, h, cr, w, cs, gi, ct, gj int32
	var cu, gk, gl, T, cv, gm, bE, gn, aA, cw, cx, gp, gq, gr, cy, U int32
	var cz, cA, cB, cC, cD, cE, cF, gs, gt, C, gu, gv, bF, bG, cG, cH int32
	var cI, cJ, aB, cK, bH, cL, cM, aC, cN, cO, a4, cP, cQ, ac, cR, aD int32
	var gw, gx, gy, cS, cT, gz, gA, cU, cV, cW, cX, cY, cZ, e, c0, gB int32
	var bI, gC, aE, c1, c2, gD, gE, gF, c3, x, gG, gH, bJ, bK, c4, c5 int32
	var c6, c7, aF, c8, ad, c9, da, s, db, dc, dd, de, aG, gI, gJ, gK int32
	var gL, df, dg, dh, di, dj, gM, dk, a5, gN, gO, gP, dl, ae, gQ, gR int32
	var aH, af, dm, dn, bL, gS, gT, aI, do, dp, dq, a6, dr, ds, V, dt int32
	var d, du, dv, gU, bM, dw, gV, gW, a7, dx, gX, gY, dy, dz, dA, dB int32
	var dC, a8, dD, dE, dF, dG, dH, gZ, dI, bN, i, a9, dJ, j, bO, k int32
	var bP, c, bQ, W, bR, g0, g1, dK, g2, bS, dL, bT, dM, dN, bU, bV int32
	var dO, dP, g3, g4, g5, dQ, dR, dS, dT, g6, g7, ag, g8, g9, ah, ba int32
	var bb, dU, dV, dW, dX, dY, ha, hb, bc, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, f, d7, d8, d9, ea, eb, ec, ed, hc, hd, ai, bW, ee, ef, eg int32
	var he, hf, hg, hh, hi, hj, hk, hl, eh, ei, hm, aj, bd, t, ej, ek int32
	var D, hn, ho, hp, el, em, hq, hr, ak, en, eo, hs, ep, eq, er, ht int32
	var hu, es, et, X, al, eu, ev, ew, hv, ex, ey, ez, eA, eB, hw, bX int32
	var hx, aJ, eC, eD, hy, hz, hA, eE, u, eF, eG, eH, eI, hB, hC, hD int32
	var hE, Y, bY, hF, hG, bZ, b0, eJ, eK, eL, eM, eN, aK, am, eO, eP int32
	var v, eQ, eR, eS, eT, eU, eV, aL, hH, hI, hJ, hK, eW, eX, eY, eZ int32
	var e0, e1, b1, Z, hL, be, hM, hN, hO, e2, an, e3, e4, hP, hQ, aM int32
	var e5, e6, b2, hR, hS, aN, e7, e8, bf, ao, e9, fa, aO, aP, E, F int32
	var G, fb, b3, y, z, A, fc, fd, fe, ff, fg, fh, fi, fj, fk, ap int32
	var bg, bh, bi, bj, bk, bl, bm, fl, fm, aQ, aR, aS, aT, aU, aV, aW int32
	var H, I, J, K, L, B, N, O, P, Q, R, S, fn, fo, bn, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aq, ar, as, at, au, av int32
	var aw, ax, ay, fA, fB, fC, fD, fE, fF, b4, b5, b6, b7, b8, b9, ca int32
	var l, n, o, p, q, r, fG, az, bo, aX, aY, aZ, bp, bq, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, br, fR, fS, bs, fT, fU, fV, fW int32
	var a0, bt, hT, hU, hV, bu, fX, fY, bv, fZ, f0, f1, f2, f3, a1, a2 int32
	var hW, hX, hY, f4, f5 int64
	var hZ float64
	_, _ = gh, hV
	cb = 0
	f6 = m.G0
	b = f6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = 2
	if cc < l2 {
		goto aH
	}
	cd = cc
aI:
	g = m.Env.PyTuple_FromArray(m, l1+8, cd+-2)
	a = m.M
	if g == 0 {
		a1 = b
		a2 = cb
		goto h
	}
	ce = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	hW = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	if l3 == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto F
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
aK:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cg + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
aJ:
	ch = 2
	if l2 < ch {
		goto aN
	}
	ci = ch
aO:
	f8 = m.G1
	cj = 0
	f9 = Fn9199(m, l3, l1+l2<<2, b+56, 0, b+72, ci, bw, f8+39758, cj)
	a = m.M
	if f9 < cj {
		goto F
	}
	if 1 < l2 {
		goto i
	}
	ck = (2 - l2) & 3
	if ck == 0 {
		bB = l2
		goto aP
	}
	bz = b + 72 + l2<<2
	bA = l2
	cl = ck
aQ:
	ga = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ga == 0 {
		a0 = bA
		goto j
	}
	cm = bA + 1
	cn = cl + -1
	if cn != 0 {
		bz = bz + 4
		bA = cm
		cl = cn
		goto aQ
	}
	bB = cm
aP:
	if uint32(l2+1) < 3 {
		goto i
	}
	aa = b + 72 + bB<<2
	ab = bB
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gb == 0 {
		a0 = ab
		goto j
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gc != 0 {
		goto aS
	}
	a0 = ab + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 39758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 26280
	hT = m.G26
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bt+98397, b+32)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bu == 0 {
		goto k
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fX {
		goto k
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fY
	if fY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	f3 = m.G1
	Fn9099(m, f3+39731, 1354, f3+1117)
	a = m.M
	a1 = b
	a2 = cb
h:
	m.G0 = a1 + 80
	return a2
aH:
	cd = l2
	goto aI
aT:
	a0 = ab + 2
	goto j
aU:
	a0 = ab + 3
	goto j
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cr + 1
aV:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
aW:
	gi = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[425])))
	gj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cu == 0 {
		goto aX
	}
	gk = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, w, ct)
	a = m.M
	T = gk
aY:
	if T != 0 {
		goto aZ
	}
	y = 0
	z = h
	A = 1359
b:
	fc = 0
	fd = y
	fe = z
	ff = A
a0:
	l = fc
	n = 0
	o = fd
	p = fe
	q = ff
	r = g
a:
	fG = m.G1
	Fn9099(m, fG+39731, q, fG+1117)
	a = m.M
	az = b
	bo = 0
	aX = l
	aY = n
	aZ = o
	bp = p
	bq = r
a1:
	fH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	if aY == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	if aX == 0 {
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fL {
		goto q
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fM
	if fM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aZ == 0 {
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
I:
	br = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if br == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if bs == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= fV {
		a1 = az
		a2 = bo
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		a1 = az
		a2 = bo
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a1 = az
	a2 = bo
	goto h
E:
	if l2 < 2 {
		goto a2
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto i
aN:
	ci = l2
	goto aO
aS:
	gd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if gd == 0 {
		goto aT
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if ge == 0 {
		goto aU
	}
	co = ab + 4
	if co != 2 {
		aa = aa + 16
		ab = co
		goto aR
	}
	goto i
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 39758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 26280
	gf = m.G26
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, a3+98397, b)
	a = m.M
	goto k
aX:
	gl = m.Env.PyObject_GetAttr(m, w, ct)
	a = m.M
	T = gl
	goto aY
u:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = b4
	n = b5
	o = b6
	p = b7
	q = b8
	r = ca
	goto a
v:
	if aw == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if aq == 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto x
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	if ax == 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	b4 = ar
	b5 = as
	b6 = at
	b7 = au
	b8 = av
	b9 = ax
	ca = ay
	goto u
J:
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fy {
		goto K
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fz
	if fz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
K:
	aq = fp
	ar = fr
	as = fq
	at = fw
	au = fs
	av = ft
	aw = fu
	ax = fx
	ay = fv
	goto v
c:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fn {
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fo
	if fo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if I == 0 {
		aq = J
		ar = L
		as = K
		at = R
		au = N
		av = O
		aw = P
		ax = S
		ay = Q
		goto v
	}
	bn = I
	fp = J
	fq = K
	fr = L
	fs = N
	ft = O
	fu = P
	fv = Q
	fw = R
	fx = S
	goto J
l:
	H = 0
	if aR == H {
		aq = H
		ar = aQ
		as = aS
		at = H
		au = aT
		av = aU
		aw = aV
		ax = H
		ay = aW
		goto v
	}
	I = H
	J = H
	K = aS
	L = aQ
	B = aR
	N = aT
	O = aU
	P = aV
	Q = aW
	R = H
	S = H
	goto c
m:
	fl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	aQ = bh
	aR = bi
	aS = bg
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	goto l
N:
	fk = 0
	ap = T
	bg = fk
	bh = fk
	bi = fh
	bj = h
	bk = fi
	bl = fj
	bm = g
	goto m
O:
	fg = 0
	fh = fg
	fi = 1359
	fj = fg
	goto N
aZ:
	cv = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[426])))
	bE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[427])))
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bE, gn)
	a = m.M
	if aA == 0 {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		U = aA
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
	U = aA
P:
	cz = 0
	cA = Fn9235(m, T, U)
	a = m.M
	if cz <= cA {
		goto a6
	}
	fh = U
	fi = 1359
	fj = cz
	goto N
a5:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a7
	}
	gp = m.G8
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cx, gq)
	a = m.M
	if gr == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cy = Fn9102(m, bE)
	a = m.M
	if cy == 0 {
		goto O
	}
	U = cy
	goto P
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if cA == 0 {
		goto a8
	}
	cF = 1360
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[428])))
	C = Fn9080(m, gt)
	a = m.M
	if C == 0 {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gv = m.G32
	if gu == gv {
		goto a9
	}
	aB = C
	cK = b + 60
	bH = 0
	cL = -2147483648
ba:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	aC = Fn9083(m, aB, cK, cL, cM)
	a = m.M
	Fn9066(m, bH)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto T
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	if cO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if aC == 0 {
		goto S
	}
	a4 = 0
	Fn9136(m, aC, a4, a4, a4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cP {
		y = a4
		z = h
		A = cF
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cQ
	ac = 0
	cR = 1360
	if cQ != 0 {
		l = ac
		n = ac
		o = ac
		p = h
		q = cR
		r = g
		goto a
	}
	b4 = ac
	b5 = ac
	b6 = ac
	b7 = h
	b8 = cR
	b9 = aC
	ca = g
	goto u
S:
	y = 0
	z = h
	A = cF
	goto b
a8:
	aD = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[429])))
	gy = m.Env.PyObject_HasAttrWithError(m, h, gx)
	a = m.M
	switch gy + 1 {
	case 0:
		l = aD
		n = aD
		o = aD
		p = h
		q = 1362
		r = g
		goto a
	case 1:
		e = h
		goto U
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cS + 1
bb:
	cT = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cU = 0
	cV = m.Env.PyObject_VectorcallMethod(m, gA, b+56, int32(-2147483646), cU)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if cV != 0 {
		goto bc
	}
	fc = cU
	fd = 0
	fe = h
	ff = 1363
	goto a0
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cG + 1
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cH + 1
be:
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aB = bF
	cK = b + 56
	bH = bG
	cL = 1
	goto ba
U:
	c0 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[426])))
	bI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[431])))
	gC = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bI, gC)
	a = m.M
	if aE == 0 {
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		x = aE
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1 + 1
	x = aE
X:
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gH = m.G32
	if gG == gH {
		goto bg
	}
	aF = x
	c8 = b + 60
	ad = 0
	c9 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	da = 0
	s = Fn9083(m, aF, c8, c9, da)
	a = m.M
	if ad == da {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	aG = 0
	if s == aG {
		b3 = aG
		goto z
	}
	gI = m.G33
	if s == gI {
		goto Z
	}
	gJ = m.G34
	if s == gJ {
		goto Z
	}
	gK = m.G5
	if s != gK {
		goto bi
	}
Z:
	gL = m.G33
	dh = base.B2i32(s == gL)
bj:
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dh != 0 {
		goto bk
	}
	gM = m.G1
	dk = 1366
	a5 = m.Env.PyObject_Repr(m, e)
	a = m.M
	if a5 == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[432])))
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gP = m.G15
	if gO == gP {
		ae = a5
		goto bl
	}
	dl = Fn9201(m, a5, gN)
	a = m.M
	if dl == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	ae = dl
bl:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[433])))
	aH = m.Env.PyUnicode_Concat(m, gR, ae)
	a = m.M
	if aH != 0 {
		goto bm
	}
	af = 0
	bn = ae
	fp = af
	fq = af
	fr = af
	fs = e
	ft = 1366
	fu = af
	fv = g
	fw = af
	fx = af
	goto J
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	e = cV
	goto U
z:
	y = b3
	z = e
	A = 1365
	goto b
bf:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bn
	}
	gD = m.G8
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c2, gE)
	a = m.M
	if gF == 0 {
		b3 = aD
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c3 = Fn9102(m, bI)
	a = m.M
	if c3 == 0 {
		b3 = aD
		goto z
	}
	x = c3
	goto X
bg:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c4 + 1
bo:
	c5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c5 + 1
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aF = bJ
	c8 = b + 56
	ad = bK
	c9 = 2
	goto bh
A:
	dJ = 0
	bO = dJ
	bP = dJ
	bQ = a7
	bR = bN
	j = bO
	k = bP
	c = bQ
	W = bR
bq:
	if a9 != 0 {
		goto br
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g1 = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g0 != g1 {
		goto bs
	}
	if dK <= W {
		goto n
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g2+W<<2)))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dL < 1073741824 {
		dN = dL
		bU = bS
		goto ad
	}
	bV = bS
ae:
	f = bV
	d7 = W + 1
bt:
	if k == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bu:
	if j == 0 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G11
	hd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[434])))
	if ed != hc {
		goto bv
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW&1 == 0 {
		goto bw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		t = ai
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ee + 1
	t = ai
af:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	D = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[429])))
	hp = m.Env.PyObject_HasAttrWithError(m, f, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		I = D
		J = D
		K = c
		L = f
		B = t
		N = e
		O = 1370
		P = i
		Q = d
		R = D
		S = D
		goto c
	case 1:
		goto bx
	default:
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = el + 1
by:
	em = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = m.Env.PyObject_VectorcallMethod(m, hr, b+56, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	if ak != 0 {
		goto bz
	}
	E = 0
	F = 1371
	G = D
d:
	fb = 0
	I = fb
	J = E
	K = c
	L = f
	B = t
	N = e
	O = F
	P = i
	Q = d
	R = fb
	S = G
	goto c
bA:
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gZ)+112))
	if dI != 0 {
		bN = -1
		i = a8
		a9 = dI
		goto A
	}
	aQ = 0
	aR = a7
	aS = dC
	aT = e
	aU = dB
	aV = a8
	aW = d
	goto l
ai:
	dH = 0
	aQ = dH
	aR = dD
	aS = dE
	aT = e
	aU = dF
	aV = dH
	aW = dG
	goto l
bi:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if df <= dg {
		dh = dg
		goto bj
	}
	dD = s
	dE = df
	dF = 1365
	dG = g
	goto ai
bk:
	d = m.Env.PySequence_List(m, g)
	a = m.M
	if d != 0 {
		goto bB
	}
	y = aG
	z = e
	A = 1368
	goto b
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto aj
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	gS = m.G39
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aI = Fn9083(m, gT, b+60, -2147483647, bL)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	dq = 1366
	if aI == 0 {
		y = bL
		z = e
		A = dq
		goto b
	}
	a6 = 0
	Fn9136(m, aI, a6, a6, a6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		y = a6
		z = e
		A = dq
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ds
	V = 0
	dt = 1366
	if ds == V {
		b4 = V
		b5 = V
		b6 = V
		b7 = e
		b8 = dt
		b9 = aI
		ca = g
		goto u
	}
	l = V
	n = V
	o = V
	p = e
	q = dt
	r = g
	goto a
bB:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[436])))
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dw {
		a7 = bM
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw + 1
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[436])))
	a7 = gW
bC:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G22
	if dx == gX {
		goto bD
	}
	gY = m.G16
	if dx != gY {
		goto bE
	}
bD:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		bN = dy
		i = d
		a9 = dy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
	dA = 0
	bN = dA
	i = d
	a9 = dA
	goto A
bE:
	dB = 1369
	dC = 0
	a8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if a8 != 0 {
		goto bA
	}
	dD = a7
	dE = dC
	dF = dB
	dG = d
	goto ai
am:
	E = 0
	F = 1375
	G = D
	goto d
f:
	E = aO
	F = aP
	G = 0
	goto d
bF:
	b1 = 1376
	Z = Fn9337(m, d, c)
	a = m.M
	if Z == 0 {
		aO = aL
		aP = b1
		goto f
	}
	hL = m.G1
	be = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if be == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[432])))
	hN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hO = m.G15
	if hN == hO {
		an = be
		goto bG
	}
	e2 = Fn9201(m, be, hM)
	a = m.M
	if e2 == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	an = e2
bG:
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e4
	if e4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[437])))
	aM = m.Env.PyUnicode_Concat(m, hQ, an)
	a = m.M
	if aM != 0 {
		goto bH
	}
	ap = an
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1376
	bl = i
	bm = d
	goto m
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[438])))
	ag = m.Env.PyBytes_Join(m, g7, d)
	a = m.M
	if ag != 0 {
		goto bI
	}
	l = k
	n = j
	o = 0
	p = e
	q = 1378
	r = d
	goto a
br:
	dO = m.T0[a9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dO != 0 {
		f = dO
		d7 = W
		goto bt
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	g3 = m.G37
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = Fn9127(m, dP, g4)
	a = m.M
	if g5 != 0 {
		goto bJ
	}
	aQ = k
	aR = c
	aS = j
	aT = e
	aU = 1369
	aV = i
	aW = d
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
	bV = bU
	goto ae
bs:
	if dK <= W {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i+16+W<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		bV = bT
		goto ae
	}
	dN = dM
	bU = bT
	goto ad
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bI:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[439])))
	ah = m.Env.PyNumber_Add(m, e, g9)
	a = m.M
	if ah == 0 {
		l = k
		n = j
		o = ag
		p = e
		q = 1379
		r = d
		goto a
	}
	ba = m.Env.PyNumber_Add(m, ah, ag)
	a = m.M
	if ba == 0 {
		bb = 0
		I = bb
		J = bb
		K = j
		L = k
		B = ah
		N = e
		O = 1379
		P = bb
		Q = d
		R = ag
		S = bb
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bc = m.Env.PyObject_VectorcallMethod(m, hb, b+56, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	if bc == 0 {
		l = k
		n = j
		o = ag
		p = ba
		q = 1380
		r = d
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		d6 = d3
		goto bL
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	d6 = d5
bL:
	az = b
	bo = d6
	aX = k
	aY = j
	aZ = ag
	bp = ba
	bq = d
	goto a1
g:
	if aj != 0 {
		t = aj
		goto af
	}
	bd = 0
	I = bd
	J = bd
	K = c
	L = f
	B = c
	N = e
	O = 1369
	P = i
	Q = d
	R = bd
	S = bd
	goto c
bM:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ef != 0 {
		goto bN
	}
	ei = eh
bO:
	hm = m.Env.PyLong_FromLong(m, ei+1)
	a = m.M
	aj = hm
	goto g
bv:
	hj = m.G12
	if ed != hj {
		goto bP
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_add(hZ, float64(1)))
	a = m.M
	aj = hk
	goto g
bw:
	ef = bW & 2
	eg = int32(uint32(bW) >> 3)
	if eg == 1 {
		goto bM
	}
	if eg != 2 {
		goto bQ
	}
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f4 = hX<<30 | hY
	if ef != 0 {
		goto bR
	}
	f5 = f4
bS:
	he = m.Env.PyLong_FromLongLong(m, f5+1)
	a = m.M
	aj = he
	goto g
bQ:
	hf = m.G11
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	aj = hi
	goto g
bR:
	f5 = 0 - f4
	goto bS
bP:
	hl = m.Env.PyNumber_Add(m, c, ai)
	a = m.M
	aj = hl
	goto g
bN:
	ei = 0 - eh
	goto bO
e:
	eB = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[426])))
	bX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[441])))
	hx = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bX, hx)
	a = m.M
	if aJ == 0 {
		goto bT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		u = aJ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eC + 1
	u = aJ
au:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(eF)+56))
	if eH == 0 {
		goto av
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto av
	}
	hB = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	Y = hB
aw:
	bY = 1375
	if Y == 0 {
		E = u
		F = bY
		G = D
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hG = m.G32
	if hF == hG {
		goto bU
	}
	eN = -2147483647
	aK = u
	am = 0
	eO = b + 60
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	eP = 0
	v = Fn9083(m, aK, eO, eN, eP)
	a = m.M
	if am == eP {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	aL = 0
	if v == aL {
		aO = aL
		aP = bY
		goto f
	}
	hH = m.G33
	if v == hH {
		goto az
	}
	hI = m.G34
	if v == hI {
		goto az
	}
	hJ = m.G5
	if v != hJ {
		goto bW
	}
az:
	hK = m.G33
	eZ = base.B2i32(v == hK)
bX:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	if eZ == 0 {
		bO = c
		bP = f
		bQ = t
		bR = d7
		j = bO
		k = bP
		c = bQ
		W = bR
		goto bq
	}
	goto bF
aB:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto e
bx:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(er)+87)))
	if ht&1 == 0 {
		goto e
	}
	hu = m.G15
	if er != hu {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		X = f
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = es + 1
	X = f
aC:
	al = m.Env.PyUnicode_AsASCIIString(m, X)
	a = m.M
	if al != 0 {
		goto bZ
	}
	ap = X
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1373
	bl = i
	bm = d
	goto m
bz:
	hs = m.Env.PyObject_SetItem(m, d, c, ak)
	a = m.M
	if !(0 <= hs) {
		ap = ak
		bg = c
		bh = f
		bi = t
		bj = e
		bk = 1371
		bl = i
		bm = d
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq == 0 {
		eA = ak
		goto aB
	}
	goto e
bY:
	et = m.Env.PyObject_Str(m, f)
	a = m.M
	if et != 0 {
		X = et
		goto aC
	}
	E = 0
	F = 1373
	G = D
	goto d
bZ:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	ew = 0
	hv = m.Env.PyObject_SetItem(m, d, c, al)
	a = m.M
	if !(ew <= hv) {
		ex = 0
		I = al
		J = ew
		K = c
		L = f
		B = t
		N = e
		O = 1373
		P = i
		Q = d
		R = ex
		S = ex
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto e
	}
	eA = al
	goto aB
bT:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	hy = m.G8
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, eD, hz)
	a = m.M
	if hA == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn9102(m, bX)
	a = m.M
	if eE == 0 {
		goto am
	}
	u = eE
	goto au
av:
	if eG == 0 {
		goto b1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hC != 0 {
		hD = Fn9335(m, d, c)
		a = m.M
		Y = hD
		goto aw
	}
b1:
	hE = Fn9336(m, d, c)
	a = m.M
	Y = hE
	goto aw
bU:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eJ + 1
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eK {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eK + 1
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eN = 2
	aK = bZ
	am = b0
	eO = b + 56
	goto bV
bW:
	eW = 0
	eX = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bX
	}
	eY = 0
	I = v
	J = eY
	K = c
	L = f
	B = t
	N = e
	O = bY
	P = i
	Q = d
	R = eY
	S = eW
	goto c
bH:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	hR = m.G39
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aN = Fn9083(m, hS, b+60, -2147483647, b2)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	bf = 1376
	if aN == 0 {
		aO = b2
		aP = bf
		goto f
	}
	ao = 0
	Fn9136(m, aN, ao, ao, ao)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e9 {
		aO = ao
		aP = bf
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa
	if fa != 0 {
		aO = ao
		aP = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	E = ao
	F = bf
	G = 0
	goto d
}
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, bm, dY, ah, bn, aI, bo, aJ, bp, dZ, d0, aK, bq, aL, br int32
	var ai, d1, d2, d3, d4, d5, bs, aM, aN, bt, d6, bu, bv, aO, D, E int32
	var d7, d8, d9, ea, bw, h, i, bx, P, eb, aP, B, ec, by, aQ, bz int32
	var aR, bA, ed, aS, F, G, ee, bB, ef, bC, eg, eh, s, aT, aU, ei int32
	var bD, ej, bE, ek, el, C, bF, bG, bH, bI, bJ, bK, bL, aV, em, bM int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, aj, ey, bN, ez, bO int32
	var eA, eB, f, Q, R, eC, bP, eD, bQ, eE, eF, d, S, eG, bR, eH int32
	var eI, eJ, aW, eK, eL, eM, bS, eN, eO, eP, eQ, bT, eR, T, aX, eS int32
	var bU, aY, bV, bW, bX, bY, U, eT, bZ, aZ, a0, a1, eU, eV, a2, b0 int32
	var eW, a3, eX, eY, eZ, b1, e0, e1, e2, e3, e4, e5, b2, e6, e7, e8 int32
	var b3, e9, ak, a4, al, fa, fb, fc, a5, b4, fd, am, fe, b5, ff, fg int32
	var fh, fi, fj, b6, fk, fl, fm, fn, fo, fp, b7, fq, fr, b8, V, fs int32
	var b9, ca, ft, fu, w, cb, c, cc, cd, ce, cf, fv, fw, fx, fy, cg int32
	var ch, ci, an, cj, fz, ck, fA, cl, fB, fC, g, cm, fD, cn, co, fE int32
	var cp, fF, cq, fG, fH, e, a6, cr, W, fI, cs, fJ, fK, fL, a7, fM int32
	var fN, fO, ct, fP, fQ, fR, fS, cu, fT, X, a8, cv, a9, cw, fU, cx int32
	var cy, cz, Y, fV, cA, ba, bb, bc, fW, fX, bd, cB, fY, be, fZ, f0 int32
	var f1, cC, f2, f3, f4, f5, f6, f7, f8, cD, f9, cE, ga, gb, cF, gc int32
	var gd, cG, ge, gf, gg, gh, gi, gj, cH, gk, gl, gm, gn, gp, gq, bf int32
	var Z, gr, cI, cJ, gs, gt, x, cK, j, ao, cL, cM, cN, cO, cP, gu int32
	var aa, cQ, cR, cS, t, cT, ap, aq, cU, cV, cW, cX, cY, cZ, p, bg int32
	var gv, c0, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, ar, u, c1 int32
	var gH, gI, c2, gJ, gK, c3, c4, c5, c6, c7, H, bh, c8, c9, da, db int32
	var bi, gL, gM, I, dc, dd, de, as, df, dg, at, au, dh, av, aw, di int32
	var l, n, k, o, gN, bj, gO, gP, gQ, gR, dj, bk, gS, dk, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, ax, q, bl, g4, dl, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, ay, v, dm, hg, hh, dn, do int32
	var hi, hj, dp, dq, dr, ds, dt, ab, du, dv, dw, dx, dy, hk, hl, ac int32
	var dz, dA, J, dB, dC, az, y, ad, z, aA, dD, dE, aB, dF, dG, aC int32
	var dH, dI, dJ, dK, dL, dM, dN, A, r, aD, dO, dP, aE, dQ, dR, ae int32
	var aF, hm, hn, ho, aG, dS, dT, aH, dU, dV, dW, af, ag int32
	var hp int64
	var hq, hr, K, L, hs, ht, N, O float64
	_, _ = d3, ho
	dX = m.G0
	b = dX - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bm = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	hp = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hp
	if l3 == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto l
	}
	if ah == 0 {
		goto F
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto G
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 52431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 26280
	d1 = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+98397, b)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	dW = m.G1
	Fn10864(m, dW+52408, 1027, dW+1359)
	a = m.M
	af = 0
	ag = b
n:
	m.G0 = ag + 112
	return af
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dS {
		goto m
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dT
	if dT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 52431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 26280
	hm = m.G26
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, aF+98397, b+32)
	a = m.M
	goto l
aq:
	ae = D + 2
	goto h
ar:
	ae = D + 3
	goto h
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aP = eb
as:
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	if B == 0 {
		goto at
	}
	ec = m.G5
	if B != ec {
		goto au
	}
at:
	by = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if by != 0 {
		aP = by
		goto as
	}
	aQ = 0
	aS = aQ
	F = aQ
	G = aQ
av:
	ee = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[444])))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bC == 0 {
		goto aw
	}
	eg = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	s = eg
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aT = 1031
	aU = 0
	if s != 0 {
		goto ay
	}
	av = 0
	aw = aT
t:
	di = 0
	l = di
	n = av
	k = aw
	o = di
d:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10823(m, gN)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	Fn10823(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	gO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10823(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn10823(m, o)
	a = m.M
	Fn10823(m, l)
	a = m.M
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = Fn11063(m, P, gQ)
	a = m.M
	if gR != 0 {
		goto az
	}
	y = 0
	ad = k
	z = aU
p:
	Fn11057(m, P, F, aS, G)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto u
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto u
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto v
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto v
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto w
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto x
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	dN = m.G1
	Fn10864(m, dN+52408, ad, dN+1359)
	a = m.M
	A = 0
	r = b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if aD == 0 {
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dP
	if dP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aE == 0 {
		af = A
		ag = r
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dQ {
		af = A
		ag = r
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dR
	if dR != 0 {
		af = A
		ag = r
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = A
	ag = r
	goto n
H:
	bs = (2 - l2) & 3
	if bs == 0 {
		aO = l2
		goto aA
	}
	aM = l2
	aN = b + 56 + l2<<2
	bt = bs
aB:
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d6 == 0 {
		ae = aM
		goto h
	}
	bu = aM + 1
	bv = bt + -1
	if bv != 0 {
		aM = bu
		aN = aN + 4
		bt = bv
		goto aB
	}
	aO = bu
aA:
	if uint32(l2+1) < 3 {
		goto o
	}
	D = aO
	E = b + 56 + aO<<2
aC:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d7 == 0 {
		ae = D
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d8 != 0 {
		goto aD
	}
	ae = D + 1
	goto h
an:
	d4 = m.G1
	d5 = Fn11049(m, l3, bn, b+80, b+56, l2, ah, d4+52431)
	a = m.M
	if d5 < 0 {
		goto l
	}
	goto H
F:
	if l2 != 2 {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto o
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	dZ = m.G1
	d0 = Fn11049(m, l3, bn, b+80, b+56, l2, ah, dZ+52431)
	a = m.M
	if d0 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto H
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto G
aD:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d9 == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ea == 0 {
		goto ar
	}
	bw = D + 4
	if bw != 2 {
		D = bw
		E = E + 16
		goto aC
	}
	goto o
au:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aJ:
	ed = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	aS = B
	F = aR
	G = ed
	goto av
aw:
	eh = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	s = eh
	goto ax
ay:
	ei = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[444])))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bE == 0 {
		goto aK
	}
	ek = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, h, bD)
	a = m.M
	C = ek
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		av = s
		aw = aT
		goto t
	}
	bF = 0
	bG = Fn11070(m, s, C)
	a = m.M
	if bF <= bG {
		goto aM
	}
	l = 0
	n = s
	k = aT
	o = bF
	goto d
aK:
	el = m.Env.PyObject_GetAttr(m, h, bD)
	a = m.M
	C = el
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if bG == bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	em = m.G15
	if aV != em {
		goto aO
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		p = i
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bM + 1
	p = i
K:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gv = m.G15
	if bg != gv {
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		u = h
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 + 1
	u = h
L:
	c1 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c4 = 25
	c5 = 31
	c6 = 2
	c7 = 7
	H = Fn11093(m, b+80, 4, gJ+gK+33, c3<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c3)>>(uint(c6)%32))&c7|(c2<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c2)>>(uint(c6)%32))&c7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bh = 1032
	if H != 0 {
		goto aQ
	}
	l = u
	n = 0
	k = bh
	o = p
	goto d
r:
	dh = 0
	l = dh
	n = dh
	k = at
	o = au
	goto d
aN:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[447])))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto aR
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, h, bN)
	a = m.M
	f = eA
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	Q = 1033
	R = 0
	if f == R {
		at = Q
		au = R
		goto r
	}
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[447])))
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto aT
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	d = eE
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d == 0 {
		at = Q
		au = R
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eG = m.G12
	if S != eG {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = m.G12
	if bR != eH {
		goto aW
	}
	hq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hr = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eI = m.G33
	if base.F64_le(hr, hq) == 0 {
		goto c
	}
	c = eI
a:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fv = m.G33
	if c == fv {
		goto O
	}
	fw = m.G34
	if c == fw {
		goto O
	}
	fx = m.G5
	if c != fx {
		goto aX
	}
O:
	fy = m.G33
	ci = base.B2i32(c == fy)
aY:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci == 0 {
		goto aZ
	}
	if 1073741823 < an {
		goto P
	}
	cj = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	fz = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[448])))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cl == 0 {
		goto a0
	}
	fB = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, h, ck)
	a = m.M
	g = fB
a1:
	if g != 0 {
		goto a2
	}
	cm = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = cm
	n = fD
	k = 1034
	o = cm
	goto d
aO:
	en = m.G11
	if aV != en {
		goto a3
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+44))
	eq = m.T0[ep].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aj = eq
Q:
	if aj != 0 {
		p = aj
		goto K
	}
	av = 0
	aw = 1032
	goto t
a3:
	er = m.G12
	if aV == er {
		es = m.G12
		et = *(*int32)(unsafe.Add(a, uint32(es)+44))
		eu = m.T0[et].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aj = eu
		goto Q
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[449])))
	ex = m.Env.PyObject_Format(m, i, ew)
	a = m.M
	aj = ex
	goto Q
aR:
	eB = m.Env.PyObject_GetAttr(m, h, bN)
	a = m.M
	f = eB
	goto aS
aT:
	eF = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	d = eF
	goto aU
i:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cb + 1
	c = w
	goto a
R:
	fu = m.G34
	w = fu
	goto i
S:
	ft = m.G33
	if ca < 1 {
		w = ft
		goto i
	}
	goto R
A:
	fs = m.G33
	if V == 0 {
		w = fs
		goto i
	}
	if T&2 != 0 {
		goto a4
	}
	b9 = V
a5:
	ca = b9
	goto S
e:
	b8 = m.Env.PyObject_RichCompare(m, f, d, int32(1))
	a = m.M
	if b8 != 0 {
		c = b8
		goto a
	}
	l = 0
	n = d
	k = Q
	o = R
	goto d
a6:
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = fq - fr
	goto A
T:
	fo = m.G34
	fp = m.G33
	if b2 < 1 {
		goto a7
	}
	b7 = fo
a8:
	c = b7
	goto a
a9:
	fi = m.G25
	if S != fi {
		goto e
	}
	fj = m.G33
	if f == d {
		c = fj
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = m.G25
	if b6 != fk {
		goto ba
	}
	fl = Fn11206(m, f, d)
	a = m.M
	c = fl
	goto a
bb:
	fg = m.G25
	if b3 != fg {
		goto e
	}
	fh = Fn11205(m, f, d)
	a = m.M
	c = fh
	goto a
c:
	ff = m.G34
	c = ff
	goto a
aV:
	eP = m.G11
	if S != eP {
		goto bc
	}
	eQ = m.G33
	if f == d {
		c = eQ
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G11
	if bT != eR {
		goto bd
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != aX {
		goto be
	}
	U = int32(uint32(T) >> 3)
bf:
	eT = m.G33
	if U == 0 {
		w = eT
		goto i
	}
	if U == 1 {
		goto a6
	}
	bZ = U<<2 + 8
	aZ = f + bZ
	a0 = U
	a1 = d + bZ
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eV = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = eU - eV
	if uint32(a0) < 2 {
		V = a2
		goto A
	}
	b0 = -4
	if a2 == 0 {
		aZ = aZ + b0
		a0 = a0 + -1
		a1 = a1 + b0
		goto bg
	}
	V = a2
	goto A
aW:
	eJ = m.G11
	if bR != eJ {
		goto e
	}
	K = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aW) {
		goto bh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eL = m.G33
	if base.F64_le(K, base.F64_convert_i32_s(eK*(1-aW&3))) == 0 {
		goto c
	}
	c = eL
	goto a
bh:
	if uint64(base.I64_reinterpret_f64(K)<<1) < 18437736874454810624 {
		goto bi
	}
	eM = m.G33
	if base.F64_le(K, float64(0)) == 0 {
		goto c
	}
	c = eM
	goto a
bi:
	bS = aW & 3
	if base.F64_ge(K, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(bS) {
		goto c
	}
	eN = m.G33
	if base.F64_lt(K, float64(1.073741824e+09)) == 0 {
		goto e
	}
	c = eN
	goto a
bj:
	eO = m.G33
	if bS == 0 {
		c = eO
		goto a
	}
	if base.F64_gt(K, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
bc:
	e2 = m.G15
	if S != e2 {
		goto bk
	}
	e3 = m.G33
	if f == d {
		c = e3
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e5 = m.G15
	if e4 != e5 {
		goto e
	}
	b2 = m.Env.PyUnicode_Compare(m, f, d)
	a = m.M
	if b2 != -1 {
		goto T
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto T
	}
	l = 0
	n = d
	k = Q
	o = R
	goto d
bd:
	eW = m.G12
	if bT != eW {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(a3) {
		goto bl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eY = m.G33
	if base.F64_ge(L, base.F64_convert_i32_s(eX*(1-a3&3))) == 0 {
		goto c
	}
	c = eY
	goto a
be:
	eS = m.G33
	bU = 3
	aY = T & bU
	bV = aX & bU
	if uint32(bV) < uint32(aY) {
		w = eS
		goto i
	}
	if uint32(aY) < uint32(bV) {
		goto R
	}
	bW = 3
	bX = int32(uint32(T) >> (uint(bW) % 32))
	bY = (bX - int32(uint32(aX)>>(uint(bW)%32))) * (1 - aY)
	if bY != 0 {
		ca = bY
		goto S
	}
	U = bX
	goto bf
bl:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto bm
	}
	eZ = m.G33
	if base.F64_ge(L, float64(0)) == 0 {
		goto c
	}
	c = eZ
	goto a
bm:
	b1 = a3 & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto bn
	}
	e0 = m.G33
	if 1 < uint32(b1) {
		c = e0
		goto a
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto e
bn:
	if b1 == 0 {
		goto c
	}
	e1 = m.G33
	if base.F64_gt(L, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	c = e1
	goto a
bk:
	e7 = m.G17
	if S != e7 {
		goto a9
	}
	e8 = m.G33
	if f == d {
		c = e8
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = m.G17
	if b3 != e9 {
		goto bb
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak < a4 {
		goto bo
	}
	al = a4
bp:
	if al != 0 {
		goto bq
	}
	fa = m.G33
	if ak != 0 {
		goto c
	}
	c = fa
	goto a
bq:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a5 = fb - fc
	if al < 2 {
		am = a5
		goto U
	}
	if a5 != 0 {
		am = a5
		goto U
	}
	b4 = 16
	fd = m.Env.Memcmp(m, f+b4, d+b4, al)
	a = m.M
	am = fd
U:
	fe = m.G33
	if am != 0 {
		goto br
	}
	b5 = ak - a4
bs:
	if b5 < 1 {
		c = fe
		goto a
	}
	goto c
bo:
	al = ak
	goto bp
br:
	b5 = am
	goto bs
ba:
	fm = m.G17
	if b6 != fm {
		goto e
	}
	fn = Fn11207(m, f, d)
	a = m.M
	c = fn
	goto a
a7:
	b7 = fp
	goto a8
a4:
	b9 = 0 - V
	goto a5
aX:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aY
	}
	l = c
	n = cg
	k = Q
	o = 0
	goto d
j:
	cT = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	aq = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if ap == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if G == 0 {
		A = aq
		r = t
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cY {
		A = aq
		r = t
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ
	if cZ != 0 {
		A = aq
		r = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = aq
	r = t
	goto q
V:
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	t = b
	goto j
a2:
	fE = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[448])))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cq == 0 {
		goto bt
	}
	fG = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, i, cp)
	a = m.M
	e = fG
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	a6 = 1034
	cr = 0
	if e != 0 {
		goto bv
	}
	l = g
	n = 0
	k = a6
	o = cr
	goto d
aZ:
	if 1073741823 < an {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		t = b
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co == 0 {
		cS = c
		goto V
	}
	t = b
	goto j
a0:
	fC = m.Env.PyObject_GetAttr(m, h, ck)
	a = m.M
	g = fC
	goto a1
bt:
	fH = m.Env.PyObject_GetAttr(m, i, cp)
	a = m.M
	e = fH
	goto bu
bv:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fI = m.G12
	if W != fI {
		goto bx
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = m.G12
	if cs != fJ {
		goto by
	}
	hs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ht = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fK = m.G33
	if base.F64_ge(ht, hs) == 0 {
		goto g
	}
	j = fK
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ao = j
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto W
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		aa = ao
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP + 1
	gu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = gu
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		t = b
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		t = b
		goto j
	}
	cS = aa
	goto V
k:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		j = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cK + 1
	j = x
	goto b
Y:
	gt = m.G34
	x = gt
	goto k
Z:
	gs = m.G33
	if -1 < cJ {
		x = gs
		goto k
	}
	goto Y
D:
	gr = m.G33
	if Z == 0 {
		x = gr
		goto k
	}
	if X&2 != 0 {
		goto bB
	}
	cI = Z
bC:
	cJ = cI
	goto Z
f:
	bf = m.Env.PyObject_RichCompare(m, g, e, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	if bf == 0 {
		l = g
		n = e
		k = a6
		o = cr
		goto d
	}
	ao = bf
	goto bz
bD:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = gp - gq
	goto D
bE:
	f5 = m.G15
	if W != f5 {
		goto bF
	}
	f6 = m.G33
	if g == e {
		j = f6
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = m.G15
	if f7 != f8 {
		goto f
	}
	cD = m.Env.PyUnicode_Compare(m, g, e)
	a = m.M
	if cD != -1 {
		goto aa
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aa
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	l = g
	n = e
	k = a6
	o = cE
	goto d
g:
	f4 = m.G34
	j = f4
	goto b
bx:
	fR = m.G11
	if W != fR {
		goto bE
	}
	fS = m.G33
	if g == e {
		j = fS
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G11
	if cu != fT {
		goto bG
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X != a8 {
		goto bH
	}
	Y = int32(uint32(X) >> 3)
bI:
	fV = m.G33
	if Y == 0 {
		x = fV
		goto k
	}
	if Y == 1 {
		goto bD
	}
	cA = Y<<2 + 8
	ba = g + cA
	bb = Y
	bc = e + cA
bJ:
	fW = *(*int32)(unsafe.Add(a, uint32(ba)))
	fX = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = fW - fX
	if uint32(bb) < 2 {
		Z = bd
		goto D
	}
	cB = -4
	if bd == 0 {
		ba = ba + cB
		bb = bb + -1
		bc = bc + cB
		goto bJ
	}
	Z = bd
	goto D
by:
	fL = m.G11
	if cs != fL {
		goto f
	}
	N = *(*float64)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a7) {
		goto bK
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fN = m.G33
	if base.F64_ge(N, base.F64_convert_i32_s(fM*(1-a7&3))) == 0 {
		goto g
	}
	j = fN
	goto b
bK:
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto bL
	}
	fO = m.G33
	if base.F64_ge(N, float64(0)) == 0 {
		goto g
	}
	j = fO
	goto b
bL:
	ct = a7 & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto bM
	}
	fP = m.G33
	if 1 < uint32(ct) {
		j = fP
		goto b
	}
	if base.F64_lt(N, float64(1.073741824e+09)) == 0 {
		goto f
	}
	goto g
bM:
	if ct == 0 {
		goto g
	}
	fQ = m.G33
	if base.F64_gt(N, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	j = fQ
	goto b
bG:
	fY = m.G12
	if cu != fY {
		goto f
	}
	O = *(*float64)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(be) {
		goto bN
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f0 = m.G33
	if base.F64_le(O, base.F64_convert_i32_s(fZ*(1-be&3))) == 0 {
		goto g
	}
	j = f0
	goto b
bH:
	cv = 3
	a9 = X & cv
	cw = a8 & cv
	if uint32(cw) < uint32(a9) {
		goto Y
	}
	fU = m.G33
	if uint32(a9) < uint32(cw) {
		x = fU
		goto k
	}
	cx = 3
	cy = int32(uint32(X) >> (uint(cx) % 32))
	cz = (cy - int32(uint32(a8)>>(uint(cx)%32))) * (1 - a9)
	if cz != 0 {
		cJ = cz
		goto Z
	}
	Y = cy
	goto bI
bN:
	if uint64(base.I64_reinterpret_f64(O)<<1) < 18437736874454810624 {
		goto bO
	}
	f1 = m.G33
	if base.F64_le(O, float64(0)) == 0 {
		goto g
	}
	j = f1
	goto b
bO:
	cC = be & 3
	if base.F64_ge(O, float64(0)) == 0 {
		goto bP
	}
	if 1 < uint32(cC) {
		goto g
	}
	f2 = m.G33
	if base.F64_lt(O, float64(1.073741824e+09)) != 0 {
		j = f2
		goto b
	}
	goto f
bP:
	f3 = m.G33
	if cC == 0 {
		j = f3
		goto b
	}
	if base.F64_gt(O, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	goto g
bF:
	gc = m.G17
	if W != gc {
		goto bQ
	}
	gd = m.G33
	if g == e {
		j = gd
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G17
	if cG != ge {
		goto bR
	}
	gf = Fn11208(m, g, e)
	a = m.M
	j = gf
	goto b
aa:
	ga = m.G34
	gb = m.G33
	if -1 < cD {
		goto bS
	}
	cF = ga
bT:
	j = cF
	goto b
bS:
	cF = gb
	goto bT
bQ:
	gi = m.G25
	if W != gi {
		goto f
	}
	gj = m.G33
	if g == e {
		j = gj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gk = m.G25
	if cH != gk {
		goto bU
	}
	gl = Fn11210(m, g, e)
	a = m.M
	j = gl
	goto b
bR:
	gg = m.G25
	if cG != gg {
		goto f
	}
	gh = Fn11209(m, g, e)
	a = m.M
	j = gh
	goto b
bU:
	gm = m.G17
	if cH != gm {
		goto f
	}
	gn = Fn11211(m, g, e)
	a = m.M
	j = gn
	goto b
bB:
	cI = 0 - Z
	goto bC
aP:
	gw = m.G11
	if bg != gw {
		goto bV
	}
	gx = m.G11
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
	gz = m.T0[gy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ar = gz
ab:
	if ar != 0 {
		u = ar
		goto L
	}
	at = 1032
	au = p
	goto r
bV:
	gA = m.G12
	if bg == gA {
		gB = m.G12
		gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
		gD = m.T0[gC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ar = gD
		goto ab
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[449])))
	gG = m.Env.PyObject_Format(m, h, gF)
	a = m.M
	ar = gG
	goto ab
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	gL = m.G26
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	I = Fn10857(m, gM, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	if I == de {
		at = bh
		au = bi
		goto r
	}
	as = 0
	Fn10898(m, I, as, as, as)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	av = as
	aw = bh
	goto t
az:
	dj = m.G1
	Fn10864(m, dj+52408, k, dj+1359)
	a = m.M
	Fn11062(m, P, b+104, b+76, b+108)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G15
	if bk != gS {
		goto bW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		q = i
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
	q = i
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g4 = m.G15
	if bl != g4 {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		v = h
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dl + 1
	v = h
ah:
	dm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	do = 1036
	hi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = 25
	dr = 31
	ds = 2
	dt = 7
	ab = Fn11093(m, b+80, 4, hi+hj+47, dp<<(uint(dq)%32)>>(uint(dr)%32)+int32(uint32(dp)>>(uint(ds)%32))&dt|(dn<<(uint(dq)%32)>>(uint(dr)%32)+int32(uint32(dn)>>(uint(ds)%32))&dt))
	a = m.M
	if ab != 0 {
		goto bY
	}
	y = q
	ad = do
	z = v
	goto p
bW:
	gT = m.G11
	if bk != gT {
		goto bZ
	}
	gU = m.G11
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ax = gW
ai:
	if ax != 0 {
		q = ax
		goto ag
	}
	y = 0
	ad = 1037
	z = aU
	goto p
bZ:
	gX = m.G12
	if bk == gX {
		gY = m.G12
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
		g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ax = g0
		goto ai
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[449])))
	g3 = m.Env.PyObject_Format(m, i, g2)
	a = m.M
	ax = g3
	goto ai
bX:
	g5 = m.G11
	if bl != g5 {
		goto b0
	}
	g6 = m.G11
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ay = g8
aj:
	if ay != 0 {
		v = ay
		goto ah
	}
	y = q
	ad = 1037
	z = aU
	goto p
b0:
	g9 = m.G12
	if bl == g9 {
		ha = m.G12
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ay = hc
		goto aj
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[449])))
	hf = m.Env.PyObject_Format(m, h, he)
	a = m.M
	ay = hf
	goto aj
bY:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto ak
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	hk = m.G26
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	ac = Fn10857(m, hl, b+72, -2147483647)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	if ac == 0 {
		az = dy
		goto E
	}
	J = 0
	Fn10898(m, ac, J, J, J)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		az = J
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		az = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	az = J
E:
	y = az
	ad = do
	z = 0
	goto p
}
func Fn11320(m *base.Module, l0 int32) int32 {
	a := m.M
	var dq, d, dr, a1, ds, dt, du, a2, a3, al, aw, a4, a5, a6, a7, a8 int32
	var a9, ax, dv, dw, dx, dy, ay, ba, az, bb, dz, bc, aA, dA, bd, dB int32
	var be, bf, bg, bh, bi, bj, bk, aB, n, U, bl, bm, aC, dC, dD, I int32
	var am, C, dE, dF, bn, bo, dG, bp, bq, aD, V, dH, dI, aE, an, aF int32
	var aG, ao, ap, aH, aq, aI, aJ, dJ, dK, br, bs, ar, dL, as, bt, bu int32
	var dM, bv, bw, dN, J, bx, dO, by, dP, bz, dQ, bA, dR, bB, dS, bC int32
	var bD, bE, aK, at, dT, dU, dV, bF, W, dW, bG, dX, bH, dY, bI, dZ int32
	var d0, bJ, X, bK, bL, bM, bN, d1, d2, bO, d3, d4, d5, d6, aL, d7 int32
	var d8, d9, ea, aM, eb, ec, bP, ed, ee, v, aN, ef, eg, D, eh, Y int32
	var ei, ej, ek, K, bQ, bR, el, em, en, bS, bT, aO, eo, ep, eq, er int32
	var aP, es, et, s, bU, bV, au, bW, L, eu, ev, ew, bX, bY, N, ex int32
	var ey, ez, bZ, b0, b1, b2, aQ, eA, eB, b3, eC, E, b4, eD, b5, O int32
	var eE, eF, eG, b6, b7, b8, b9, Z, eH, eI, P, ca, eJ, eK, eL, cb int32
	var cc, cd, eM, eN, Q, aR, aS, eO, ce, eP, F, cf, R, cg, ch, ci int32
	var cj, ck, cl, eQ, eR, eS, cm, cn, h, co, t, eT, eU, eV, eW, cp int32
	var eX, eY, eZ, e0, cq, e1, e2, e3, e4, cr, e5, e6, e7, e8, cs, e9 int32
	var fa, fb, fc, ct, fd, fe, ff, fg, cu, fh, fi, fj, fk, cv, fl, fm int32
	var fn, fo, aT, fp, fq, fr, fs, aa, ft, fu, fv, fw, w, fx, ab, cw int32
	var fy, fz, fA, cx, cy, i, u, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, ac, gb, gc, gd, ge int32
	var x, gf, ad, cz, cA, gg, gh, gi, cB, cC, cD, gj, gk, ae, S, cE int32
	var cF, cG, cH, gl, gm, gn, cI, cJ, af, gp, gq, gr, gs, G, gt, cK int32
	var cL, gu, gv, gw, cM, cN, j, cO, y, gx, gy, gz, gA, cP, gB, gC int32
	var gD, gE, cQ, gF, gG, gH, gI, cR, gJ, gK, gL, gM, cS, gN, gO, gP int32
	var gQ, cT, gR, gS, gT, gU, aU, gV, gW, gX, gY, ag, gZ, g0, g1, g2 int32
	var z, g3, ah, cU, g4, g5, g6, cV, cW, k, A, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, ai, hz, hA, hB, hC, B, hD, aj, cX int32
	var cY, hE, hF, hG, cZ, c0, ak, hH, hI, hJ, hK, H, hL, c1, c2, hM int32
	var hN, hO, c3, c4, T, c5, c6, hP, hQ, hR, c7, c8, o, p, c9, da int32
	var q, r, db, dc, b, e, c, dd, de, df, dg, l, aV, aW, dh, di int32
	var hS, hT, hU, aX, aY, dj, dk, f, g, hV, dl, hW, hX, aZ, dm, av int32
	var hY, dn, do, hZ, h0, h1, h2, h3, h4, dp, a0 int32
	var h5, h6, h7 int64
	_, _, _, _, _, _, _ = dz, fx, gf, gt, g3, hD, hL
	dq = m.G0
	d = dq - 256
	m.G0 = d
	dr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[451])))
	if a1 == 0 {
		goto K
	}
	if a1 != l0 {
		goto L
	}
	a0 = 0
m:
	m.G0 = d + 256
	return a0
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a2 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
M:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[451]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[452]))) = al
	aw = 0
	if al != 0 {
		goto N
	}
	f = aw
	g = 1
b:
	hV = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[451])))
	if dl == 0 {
		goto O
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[452])))
	if f^1|base.B2i32(hX == 0) != 0 {
		av = dl
		goto P
	}
	aZ = m.G1
	Fn11331(m, aZ+42737, g, aZ+3453)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[451])))
	if dm == 0 {
		goto f
	}
	av = dm
P:
	hY = m.G1
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[451]))) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[451])))
	if h4 != 0 {
		goto Q
	}
	dp = -1
R:
	a0 = dp
	goto m
L:
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+95597)
	a = m.M
	a0 = -1
	goto m
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
S:
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[453]))) = a6
	if a6 == 0 {
		f = aw
		g = 1
		goto b
	}
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[454]))) = a8
	if a8 == 0 {
		f = aw
		g = 1
		goto b
	}
	a9 = 0
	ax = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[451])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[453])))
	dx = m.Env.PyObject_SetAttrString(m, dv, ax+79331, dw)
	a = m.M
	if !(a9 <= dx) {
		f = a9
		g = 1
		goto b
	}
	dy = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ay&-65536 == 51314688 {
		goto T
	}
	ba = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ay)>>(uint(ba)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az + 42742
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az + 50919
	bb = d + 48
	dz = m.Env.PyOS_snprintf(m, bb, int32(200), az+70480, d+ba)
	a = m.M
	bc = 1
	aA = 0
	dA = m.Env.PyErr_WarnEx(m, aA, bb, bc)
	a = m.M
	if dA < aA {
		f = aA
		g = bc
		goto b
	}
T:
	bd = 0
	dB = m.G1
	be = m.Env.PyTuple_New(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[455]))) = be
	if be == 0 {
		f = bd
		g = 1
		goto b
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, bg+99017, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[456]))) = bh
	if bh == 0 {
		f = bf
		g = 1
		goto b
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+99017, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[457]))) = bk
	if bk == 0 {
		f = bi
		g = 1
		goto b
	}
	aB = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aB, int32(1924))
	a = m.M
	if n == aB {
		f = aB
		g = 1
		goto b
	}
	U = n + 16
	bl = 0
	bm = bl
	aC = bl
U:
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+621808+aC))))
	I = bm
	am = dD | 65280
	C = aC + 1
V:
	if am&1 == 0 {
		goto W
	}
	dE = m.G1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+621808+C))))
	*(*uint8)(unsafe.Add(a, uint32(U+I))) = uint8(dF)
	bn = 1
	ao = I + bn
	ap = C + bn
X:
	if 1924 <= uint32(ao) {
		goto Y
	}
	if am&512 == 0 {
		bm = ao
		aC = ap
		goto U
	}
	I = ao
	am = int32(uint32(am) >> 1)
	C = ap
	goto V
Y:
	if ap != 1512 {
		goto Z
	}
	aH = 0
	aq = aH
	aI = aH
	aJ = aH
aa:
	dJ = m.G1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+621424+aq))))
	br = dK & 63
	bs = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, U+aI, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	if ar == bs {
		as = ar
		goto n
	}
	if uint32(aJ) < 20 {
		as = ar
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	as = dL
n:
	if as != 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	f = 0
	g = 1
	goto b
W:
	bo = C + 2
	dG = m.G1
	bp = dG + 621808 + C
	bq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	aD = bq & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if bq <= -1 {
		goto ac
	}
	aE = bo
	an = V
	aF = aD
p:
	aG = an + 3
	if aG == 0 {
		goto ad
	}
	base.MemoryCopy(m, U+I, U+(I-(aF+an))+-3, aG)
ad:
	ao = aG + I
	ap = aE
	goto X
ac:
	if !(base.I32_extend8_s(V) < 0) {
		aE = bo
		an = V & 31
		aF = V<<2&384 + aD
		goto p
	}
	dH = m.G1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+621808+C+2))))
	aE = C + 3
	an = dI
	aF = V<<7&16256 + aD
	goto p
Z:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+69012)
	a = m.M
	aX = 0
	aY = 1
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		f = aX
		g = aY
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		f = aX
		g = aY
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aX
	g = aY
	goto b
ae:
	dN = m.G1
	J = U + bv
	bx = m.Env.PyBytes_FromStringAndSize(m, J, int32(55))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[458]))) = bx
	if bx == 0 {
		goto h
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, J+55, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[459]))) = by
	if by == 0 {
		goto h
	}
	dP = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, J+241, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[460]))) = bz
	if bz == 0 {
		goto h
	}
	dQ = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, J+313, int32(332))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[461]))) = bA
	if bA == 0 {
		goto h
	}
	dR = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+645, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[462]))) = bB
	if bB == 0 {
		goto h
	}
	dS = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+817, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[463]))) = bC
	if bC == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aK = 120
af:
	at = 1
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT+990532+aK)))
	dV = m.Env.PyObject_Hash(m, dU)
	a = m.M
	if dV == -1 {
		goto ag
	}
	bF = aK + 4
	if bF != 516 {
		aK = bF
		goto af
	}
	W = 0
	dW = m.G1
	bG = m.Env.PyLong_FromLong(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[464]))) = bG
	if bG == W {
		f = W
		g = at
		goto b
	}
	dX = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[465]))) = bH
	if bH == 0 {
		f = W
		g = at
		goto b
	}
	dY = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[466]))) = bI
	if bI == 0 {
		f = W
		g = at
		goto b
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto g
	}
	d0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	bJ = 1
	X = m.Env.PyTuple_Pack(m, bJ, d)
	a = m.M
	if X == 0 {
		goto ah
	}
	bK = m.G1
	bL = Fn11321(m, 0, bK+863648, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[467]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		bO = bL
		goto ai
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[467])))
	bO = d2
ai:
	if bO != 0 {
		goto ak
	}
ah:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		l = bJ
		goto c
	}
ak:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto g
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[468])))
	if d6 == 0 {
		goto al
	}
	aL = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[451])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[469])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[470])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto g
	}
al:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto g
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aM, eb+42742)
	a = m.M
	if ec != 0 {
		goto am
	}
	bP = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[451])))
	ee = m.Env.PyDict_SetItemString(m, aM, bP+42742, ed)
	a = m.M
	if ee < 0 {
		goto g
	}
am:
	v = m.G1
	aN = m.G23
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[471]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[472]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[473]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[474]))) = v + 991012
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[475]))) = v + 990972
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[476]))) = v + 990916
	ef = Fn11322(m)
	a = m.M
	if ef < 0 {
		goto g
	}
	eg = Fn11323(m)
	a = m.M
	if eg < 0 {
		goto g
	}
	D = 1
	eh = Fn11324(m)
	a = m.M
	if 0 <= eh {
		goto an
	}
	f = D
	g = 1
	goto b
ab:
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(dM+990532+aq+120))) = as
	bv = aI + br
	bw = aJ + 1
	if bw != 93 {
		aq = aq + 4
		aI = bv
		aJ = bw
		goto aa
	}
	goto ae
h:
	aV = 0
	aW = 1
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		f = aV
		g = aW
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = di
	if di != 0 {
		f = aV
		g = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aV
	g = aW
	goto b
c:
	f = 1
	g = l
	goto b
g:
	l = 1
	goto c
a:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		f = D
		g = b
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		f = D
		g = b
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		f = D
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	g = b
	goto b
e:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		l = q
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto c
ag:
	f = 0
	g = at
	goto b
an:
	Y = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h6
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ek
	K = Fn11325(m, d+48, 7)
	a = m.M
	if K == 0 {
		f = D
		g = 98
		goto b
	}
	bQ = 0
	bR = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[452])))
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[482])))
	en = m.Env.PyDict_SetItem(m, el, em, K)
	a = m.M
	if !(bQ <= en) {
		b = 98
		e = K
		c = bQ
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	aO = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[452])))
	ep = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[483])))
	eq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[484])))
	er = m.Env.PyDict_SetItem(m, eo, ep, eq)
	a = m.M
	if !(0 <= er) {
		f = D
		g = 103
		goto b
	}
	aP = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_rotl(h7, int64(32))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[485])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[486])))
	s = Fn11326(m, es, d+48, 2, et, 1)
	a = m.M
	if s == 0 {
		l = 105
		goto c
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[480])))
	au = 105
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[479])))
	L = Fn11327(m, s, bW)
	a = m.M
	if L == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[452])))
	ew = m.Env.PyDict_SetItem(m, ev, bW, L)
	a = m.M
	if ew < 0 {
		b = au
		e = s
		c = L
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = Fn11327(m, s, bV)
	a = m.M
	if N == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[452])))
	ez = m.Env.PyDict_SetItem(m, ey, bV, N)
	a = m.M
	if ez < 0 {
		b = au
		e = s
		c = N
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[487])))
	b3 = 1
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[488])))
	E = Fn11326(m, eB, d+48, b3, eC, b3)
	a = m.M
	if E == 0 {
		l = 106
		goto c
	}
	b4 = 106
	eD = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[481])))
	O = Fn11327(m, E, b5)
	a = m.M
	if O == 0 {
		b = b4
		e = E
		c = 0
		goto a
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[452])))
	eG = m.Env.PyDict_SetItem(m, eF, b5, O)
	a = m.M
	if eG < 0 {
		b = b4
		e = E
		c = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	Z = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[489])))
	P = Fn11326(m, eI, Z, Z, Z, Z)
	a = m.M
	if P == 0 {
		l = 107
		goto c
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[452])))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[489])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, P)
	a = m.M
	if !(0 <= eL) {
		b = 107
		e = P
		c = Z
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cd = 109
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[481])))
	Q = Fn11328(m, eN)
	a = m.M
	if Q == 0 {
		l = cd
		goto c
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aR
	aS = m.G33
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aS
	eO = m.G34
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eO
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ce
	eP = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[490])))
	if F == ce {
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cf + 1
ap:
	R = m.Env.PyObject_Vectorcall(m, Q, d+48|4, int32(-2147483648), F)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if R == 0 {
		l = cd
		goto c
	}
	ck = 0
	cl = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[452])))
	eR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[491])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, R)
	a = m.M
	if ck <= eS {
		goto aq
	}
	b = 109
	e = R
	c = ck
	goto a
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		l = o
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
ao:
	o = 109
	p = Q
	goto d
aq:
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	h = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if h == 0 {
		l = 119
		goto c
	}
	co = 0
	t = 119
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[492])))
	eV = m.G34
	eW = m.Env.PyDict_SetItem(m, h, eU, eV)
	a = m.M
	if eW < co {
		b = t
		e = h
		c = co
		goto a
	}
	cp = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[493])))
	eZ = m.G33
	e0 = m.Env.PyDict_SetItem(m, h, eY, eZ)
	a = m.M
	if e0 < cp {
		b = t
		e = h
		c = cp
		goto a
	}
	cq = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[494])))
	e3 = m.G33
	e4 = m.Env.PyDict_SetItem(m, h, e2, e3)
	a = m.M
	if e4 < cq {
		b = t
		e = h
		c = cq
		goto a
	}
	cr = 0
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[495])))
	e7 = m.G33
	e8 = m.Env.PyDict_SetItem(m, h, e6, e7)
	a = m.M
	if e8 < cr {
		b = t
		e = h
		c = cr
		goto a
	}
	cs = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[496])))
	fb = m.G5
	fc = m.Env.PyDict_SetItem(m, h, fa, fb)
	a = m.M
	if fc < cs {
		b = t
		e = h
		c = cs
		goto a
	}
	ct = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[497])))
	ff = m.G5
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < ct {
		b = t
		e = h
		c = ct
		goto a
	}
	cu = 0
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[498])))
	fj = m.G5
	fk = m.Env.PyDict_SetItem(m, h, fi, fj)
	a = m.M
	if fk < cu {
		b = t
		e = h
		c = cu
		goto a
	}
	cv = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[499])))
	fn = m.G5
	fo = m.Env.PyDict_SetItem(m, h, fm, fn)
	a = m.M
	if fo < cv {
		b = t
		e = h
		c = cv
		goto a
	}
	aT = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[500])))
	fr = m.G34
	fs = m.Env.PyDict_SetItem(m, h, fq, fr)
	a = m.M
	if fs < aT {
		b = t
		e = h
		c = aT
		goto a
	}
	aa = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[477])))
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[501])))
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[452])))
	fw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[502])))
	w = Fn11329(m, aa+863552, ft, fu, fv, fw)
	a = m.M
	if w == 0 {
		b = t
		e = h
		c = aT
		goto a
	}
	fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	if ab == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cw = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[452])))
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[477])))
	fA = m.Env.PyDict_SetItem(m, fy, fz, w)
	a = m.M
	if !(0 <= fA) {
		o = 119
		p = w
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	i = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if i == 0 {
		l = 184
		goto c
	}
	u = 184
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[492])))
	fD = m.G34
	fE = m.Env.PyDict_SetItem(m, i, fC, fD)
	a = m.M
	if fE < 0 {
		o = u
		p = i
		goto d
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[493])))
	fH = m.G33
	fI = m.Env.PyDict_SetItem(m, i, fG, fH)
	a = m.M
	if fI < 0 {
		o = u
		p = i
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[494])))
	fL = m.G33
	fM = m.Env.PyDict_SetItem(m, i, fK, fL)
	a = m.M
	if fM < 0 {
		o = u
		p = i
		goto d
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[495])))
	fP = m.G33
	fQ = m.Env.PyDict_SetItem(m, i, fO, fP)
	a = m.M
	if fQ < 0 {
		o = u
		p = i
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[496])))
	fT = m.G5
	fU = m.Env.PyDict_SetItem(m, i, fS, fT)
	a = m.M
	if fU < 0 {
		o = u
		p = i
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[497])))
	fX = m.G5
	fY = m.Env.PyDict_SetItem(m, i, fW, fX)
	a = m.M
	if fY < 0 {
		o = u
		p = i
		goto d
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[498])))
	f1 = m.G5
	f2 = m.Env.PyDict_SetItem(m, i, f0, f1)
	a = m.M
	if f2 < 0 {
		o = u
		p = i
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[499])))
	f5 = m.G5
	f6 = m.Env.PyDict_SetItem(m, i, f4, f5)
	a = m.M
	if f6 < 0 {
		o = u
		p = i
		goto d
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[500])))
	f9 = m.G34
	ga = m.Env.PyDict_SetItem(m, i, f8, f9)
	a = m.M
	if ga < 0 {
		o = u
		p = i
		goto d
	}
	ac = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[503])))
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[501])))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[452])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[504])))
	x = Fn11329(m, ac+863568, gb, gc, gd, ge)
	a = m.M
	if x == 0 {
		o = u
		p = i
		goto d
	}
	gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	if ad == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	cz = 0
	cA = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[452])))
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[503])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, x)
	a = m.M
	if !(cz <= gi) {
		b = 184
		e = x
		c = cz
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cD = 244
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[479])))
	ae = Fn11328(m, gk)
	a = m.M
	if ae == 0 {
		l = cD
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	S = Fn11330(m, ae, d+52, -2147483648, 0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if S == 0 {
		l = cD
		goto c
	}
	cG = 0
	cH = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[452])))
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[505])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, S)
	a = m.M
	if !(cG <= gn) {
		b = 244
		e = S
		c = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	af = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[506])))
	gq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[501])))
	gr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[452])))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[507])))
	G = Fn11329(m, af+863584, gp, gq, gr, gs)
	a = m.M
	if G == 0 {
		l = 247
		goto c
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = 0
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[452])))
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[506])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, G)
	a = m.M
	if !(cK <= gw) {
		b = 247
		e = G
		c = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = 277
		goto c
	}
	cO = 0
	y = 277
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[496])))
	gz = m.G5
	gA = m.Env.PyDict_SetItem(m, j, gy, gz)
	a = m.M
	if gA < cO {
		b = y
		e = j
		c = cO
		goto a
	}
	cP = 0
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[508])))
	gD = m.G5
	gE = m.Env.PyDict_SetItem(m, j, gC, gD)
	a = m.M
	if gE < cP {
		b = y
		e = j
		c = cP
		goto a
	}
	cQ = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[509])))
	gH = m.G5
	gI = m.Env.PyDict_SetItem(m, j, gG, gH)
	a = m.M
	if gI < cQ {
		b = y
		e = j
		c = cQ
		goto a
	}
	cR = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[510])))
	gL = m.G5
	gM = m.Env.PyDict_SetItem(m, j, gK, gL)
	a = m.M
	if gM < cR {
		b = y
		e = j
		c = cR
		goto a
	}
	cS = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[511])))
	gP = m.G5
	gQ = m.Env.PyDict_SetItem(m, j, gO, gP)
	a = m.M
	if gQ < cS {
		b = y
		e = j
		c = cS
		goto a
	}
	cT = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[512])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, j, gS, gT)
	a = m.M
	if gU < cT {
		b = y
		e = j
		c = cT
		goto a
	}
	aU = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[513])))
	gX = m.G5
	gY = m.Env.PyDict_SetItem(m, j, gW, gX)
	a = m.M
	if gY < aU {
		b = y
		e = j
		c = aU
		goto a
	}
	ag = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[478])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[501])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[452])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[514])))
	z = Fn11329(m, ag+863600, gZ, g0, g1, g2)
	a = m.M
	if z == 0 {
		b = y
		e = j
		c = aU
		goto a
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	if ah == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[452])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[478])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, z)
	a = m.M
	if !(0 <= g6) {
		q = 277
		r = z
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = 313
		goto c
	}
	A = 313
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[496])))
	g9 = m.G5
	ha = m.Env.PyDict_SetItem(m, k, g8, g9)
	a = m.M
	if ha < 0 {
		q = A
		r = k
		goto e
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[508])))
	hd = m.G5
	he = m.Env.PyDict_SetItem(m, k, hc, hd)
	a = m.M
	if he < 0 {
		q = A
		r = k
		goto e
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[509])))
	hh = m.G5
	hi = m.Env.PyDict_SetItem(m, k, hg, hh)
	a = m.M
	if hi < 0 {
		q = A
		r = k
		goto e
	}
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[510])))
	hl = m.G5
	hm = m.Env.PyDict_SetItem(m, k, hk, hl)
	a = m.M
	if hm < 0 {
		q = A
		r = k
		goto e
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[511])))
	hp = m.G5
	hq = m.Env.PyDict_SetItem(m, k, ho, hp)
	a = m.M
	if hq < 0 {
		q = A
		r = k
		goto e
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[512])))
	ht = m.G5
	hu = m.Env.PyDict_SetItem(m, k, hs, ht)
	a = m.M
	if hu < 0 {
		q = A
		r = k
		goto e
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[513])))
	hx = m.G5
	hy = m.Env.PyDict_SetItem(m, k, hw, hx)
	a = m.M
	if hy < 0 {
		q = A
		r = k
		goto e
	}
	ai = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[515])))
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[501])))
	hB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[452])))
	hC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[516])))
	B = Fn11329(m, ai+863616, hz, hA, hB, hC)
	a = m.M
	if B == 0 {
		q = A
		r = k
		goto e
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	cX = 0
	cY = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[452])))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[515])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, B)
	a = m.M
	if !(cX <= hG) {
		b = 313
		e = B
		c = cX
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto I
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ak = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[517])))
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[501])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[452])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[518])))
	H = Fn11329(m, ak+863632, hH, hI, hJ, hK)
	a = m.M
	if H == 0 {
		l = 389
		goto c
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c1 = 0
	c2 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[452])))
	hN = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[517])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, H)
	a = m.M
	if !(c1 <= hO) {
		b = 389
		e = H
		c = c1
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto g
	}
	c5 = 0
	c6 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[452])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[519])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, T)
	a = m.M
	if !(c5 <= hR) {
		b = 1
		e = T
		c = c5
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
O:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto f
	}
	h0 = m.G1
	h1 = m.G3
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+42737)
	a = m.M
	goto f
Q:
	dp = 0
	goto R
}
