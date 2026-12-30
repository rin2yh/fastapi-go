//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p61"
	"unsafe"
)

func Fn369(m *base.Module, l0 int32) int32 {
	a := m.M
	var cU, b, cV, aU, cW, cX, cY, aV, aW, P, af, aX, aY, aZ, a0, a1 int32
	var a2, ag, cZ, c0, c1, c2, ah, a3, ai, a4, c3, a5, aj, c4, a6, c5 int32
	var a7, a8, a9, ba, bb, bc, bd, ak, i, H, be, bf, al, c6, c7, y int32
	var Q, p, c8, c9, bg, bh, da, bi, bj, am, I, db, dc, an, R, ao int32
	var ap, S, T, dd, de, df, aq, ar, bk, bl, bm, bn, as, dg, U, at int32
	var dh, di, bo, bp, bq, br, dj, bs, bt, bu, au, dk, dl, dm, bv, bw int32
	var V, av, aw, dn, do, dp, bx, by, bz, dq, dr, ds, ax, dt, du, dv int32
	var dw, ay, dx, dy, bA, dz, dA, dB, bB, j, dC, dD, q, bC, dE, z int32
	var bD, bE, bF, dF, dG, dH, bG, bH, bI, d, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, r, bJ, ex int32
	var A, bK, bL, bM, ey, ez, eA, bN, bO, bP, c, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, s, bQ, gA, B, bR, bS, bT, gB, gC, gD, bU int32
	var bV, bW, az, gE, gF, gG, gH, aA, gI, gJ, gK, gL, C, bX, gM, gN int32
	var gO, bY, bZ, D, E, aB, b0, b1, b2, b3, b4, f, e, gP, gQ, gR int32
	var gS, gT, J, K, gU, W, b5, gV, X, aC, L, aD, aE, aF, gW, gX int32
	var gY, gZ, g0, b6, b7, aG, b8, g1, Y, b9, l, aH, t, ca, k, cb int32
	var cc, aI, cd, ce, cf, cg, ch, ci, g2, g3, cj, ck, cl, F, g, G int32
	var Z, cm, cn, co, cp, cq, cr, g4, u, aa, cs, ct, g5, n, cu, g6 int32
	var ab, aJ, N, aK, aL, aM, g7, cv, cw, O, aN, g8, aO, cx, cy, cz int32
	var v, g9, ha, cA, aP, aQ, hb, o, ac, aR, ad, cB, cC, aS, w, cD int32
	var cE, cF, cG, cH, hc, hd, cI, he, cJ, cK, h, hf, hg, cL, x, hh int32
	var cM, cN, cO, cP, cQ, hi, ae, hj, cR, cS, hk, hl, cT, aT int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8 int64
	_, _, _ = c3, g3, hh
	cU = m.G0
	b = cU - 656
	m.G0 = b
	cV = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[0])))
	if aU == 0 {
		goto D
	}
	if aU != l0 {
		goto E
	}
	aT = 0
o:
	m.G0 = b + 656
	return aT
D:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aV {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV + 1
F:
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1]))) = P
	af = 0
	if P != 0 {
		goto G
	}
	f = af
	e = 1
a:
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	if gQ == 0 {
		goto H
	}
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[1])))
	if f^1|base.B2i32(gS == 0) != 0 {
		goto c
	}
	gT = m.G1
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[2])))
	if K == 0 {
		goto g
	}
	gU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[3])))
	if W < 1 {
		goto p
	}
	b5 = W + -1
	gV = *(*int32)(unsafe.Add(a, uint32(K+b5<<3)+4))
	if gV < e {
		goto g
	}
	if W == 1 {
		goto p
	}
	X = 0
	aC = b5
I:
	L = int32(uint32(aC-X)>>1) + X
	aD = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+4))
	if e < aD {
		aE = X
		aF = L
		goto J
	}
	if e <= aD {
		aG = L
		goto K
	}
	aE = L + 1
	aF = aC
J:
	if aE < aF {
		X = aE
		aC = aF
		goto I
	}
	b6 = L
	b7 = aD
L:
	aG = b6 + base.B2i32(b7 < e)
K:
	if W <= aG {
		goto g
	}
	b8 = K + aG<<3
	g1 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if g1 != e {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		h = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b9 + 1
	h = Y
b:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[1])))
	cL = 0
	x = m.Env.PyFrame_New(m, J, h, hg, cL)
	a = m.M
	if x == cL {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = e
	hh = m.Env.PyTraceBack_Here(m, x)
	a = m.M
M:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if x == 0 {
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto c
	}
	cQ = x
N:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
c:
	hi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[0])))
	if ae == 0 {
		goto d
	}
	hj = m.G1
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[0]))) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto d
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
d:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[0])))
	if hl != 0 {
		goto O
	}
	cT = -1
P:
	aT = cT
	goto o
E:
	cW = m.G1
	cX = m.G6
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetString(m, cY, cW+97983)
	a = m.M
	aT = -1
	goto o
G:
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
Q:
	aY = m.G1
	aZ = m.Env.PyImport_AddModuleRef(m, aY+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4]))) = aZ
	if aZ == 0 {
		f = af
		e = 1
		goto a
	}
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5]))) = a1
	if a1 == 0 {
		f = af
		e = 1
		goto a
	}
	a2 = 0
	ag = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	c1 = m.Env.PyObject_SetAttrString(m, cZ, ag+83040, c0)
	a = m.M
	if !(a2 <= c1) {
		f = a2
		e = 1
		goto a
	}
	c2 = m.G7
	ah = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ah&-65536 == 51314688 {
		goto R
	}
	a3 = 16
	*(*int32)(unsafe.Add(a, uint32(b+a3))) = int32(uint32(ah) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(ah)>>(uint(a3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai + 75886
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 50801
	a4 = b + 32
	c3 = m.Env.PyOS_snprintf(m, a4, int32(200), ai+74492, b)
	a = m.M
	a5 = 1
	aj = 0
	c4 = m.Env.PyErr_WarnEx(m, aj, a4, a5)
	a = m.M
	if c4 < aj {
		f = aj
		e = a5
		goto a
	}
R:
	a6 = 0
	c5 = m.G1
	a7 = m.Env.PyTuple_New(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[6]))) = a7
	if a7 == 0 {
		f = a6
		e = 1
		goto a
	}
	a8 = 0
	a9 = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, a9+98896, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7]))) = ba
	if ba == 0 {
		f = a8
		e = 1
		goto a
	}
	bb = 0
	bc = m.G1
	bd = m.Env.PyUnicode_FromStringAndSize(m, bc+98896, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8]))) = bd
	if bd == 0 {
		f = bb
		e = 1
		goto a
	}
	ak = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ak, int32(4043))
	a = m.M
	if i == ak {
		f = ak
		e = 1
		goto a
	}
	H = i + 16
	be = 0
	bf = be
	al = be
S:
	c6 = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+106048+al))))
	y = bf
	Q = c7 | 65280
	p = al + 1
T:
	if Q&1 == 0 {
		goto U
	}
	c8 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+106048+p))))
	*(*uint8)(unsafe.Add(a, uint32(H+y))) = uint8(c9)
	bg = 1
	S = y + bg
	T = p + bg
V:
	if 4043 <= uint32(S) {
		goto W
	}
	if Q&512 == 0 {
		bf = S
		al = T
		goto S
	}
	y = S
	Q = int32(uint32(Q) >> 1)
	p = T
	goto T
W:
	if T == 1996 {
		goto X
	}
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+73750)
	a = m.M
	aq = 1
	ar = 0
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		f = ar
		e = aq
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		f = ar
		e = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = ar
	e = aq
	goto a
U:
	bh = p + 2
	da = m.G1
	bi = da + 106048 + p
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	am = bj & 255
	I = int32(*(*uint8)(unsafe.Add(a, uint32(bi+1))))
	if bj <= -1 {
		goto Y
	}
	an = bh
	R = I
	ao = am
r:
	ap = R + 3
	if ap == 0 {
		goto Z
	}
	base.MemoryCopy(m, H+y, H+(y-(ao+R))+-3, ap)
Z:
	S = ap + y
	T = an
	goto V
Y:
	if !(base.I32_extend8_s(I) < 0) {
		an = bh
		R = I & 31
		ao = I<<2&384 + am
		goto r
	}
	db = m.G1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+106048+p+2))))
	an = p + 3
	R = dc
	ao = I<<7&16256 + am
	goto r
X:
	bm = 1
	bn = 0
	as = m.Env.PyUnicode_DecodeUTF8(m, H, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	if as == bn {
		goto h
	}
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[9]))) = as
	U = 112
	at = bm
aa:
	dh = m.G1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+105008+U+-108))))
	bo = di & 63
	bp = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, H+at, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bq == bp {
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if br == 0 {
		goto h
	}
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(dj+770228+U))) = br
	bs = U + 4
	if bs != 1140 {
		U = bs
		at = at + bo
		goto aa
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	au = 108
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk+770228+au)))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		goto f
	}
	bv = au + 4
	if bv != 1140 {
		au = bv
		goto ab
	}
	bw = m.G1
	V = 0
	av = bw + 771368
	aw = bw + 107936
ac:
	if 119 < uint32(V) {
		goto ad
	}
	dn = m.G1
	do = int32(*(*int8)(unsafe.Add(a, uint32(dn+108048+V))))
	bx = do
ae:
	by = m.Env.PyLong_FromLong(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = by
	if by == 0 {
		goto f
	}
	bz = V + 1
	if bz != 245 {
		V = bz
		av = av + 4
		aw = aw + 2
		goto ac
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq != 0 {
		goto e
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[10])))
	if ds == 0 {
		goto af
	}
	ax = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[11])))
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[12])))
	dw = m.Env.PyObject_SetAttr(m, dt, du, dv)
	a = m.M
	if dw < 0 {
		goto e
	}
af:
	ay = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ay == 0 {
		goto e
	}
	dx = m.G1
	dy = m.Env.PyDict_GetItemString(m, ay, dx+75886)
	a = m.M
	if dy != 0 {
		goto ag
	}
	bA = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[0])))
	dA = m.Env.PyDict_SetItemString(m, ay, bA+75886, dz)
	a = m.M
	if dA < 0 {
		goto e
	}
ag:
	dB = Fn370(m)
	a = m.M
	if dB < 0 {
		goto e
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB
	j = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dC
	hm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hr
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dD
	hs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ht
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if q == bB {
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bC + 1
ai:
	dE = m.G28
	z = m.Env.PyObject_Vectorcall(m, dE, b+32|4, int32(-2147483648), q)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto t
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if z != 0 {
		goto aj
	}
ah:
	f = 1
	e = 5
	goto a
f:
	f = 0
	e = 1
	goto a
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
ad:
	dp = int32(*(*int16)(unsafe.Add(a, uint32(aw))))
	bx = dp
	goto ae
e:
	b2 = 1
	f = b2
	e = b2
	goto a
aj:
	bF = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	dG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	dH = m.Env.PyDict_SetItem(m, dF, dG, z)
	a = m.M
	if 0 <= dH {
		goto ak
	}
	D = 5
	E = z
i:
	aB = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		f = aB
		e = D
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		f = aB
		e = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = aB
	e = D
	goto a
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI
	d = m.G1
	hu = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = hv
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dI
	hw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hz
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
	hA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hG
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dM
	hH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hN
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = em
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ew
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	if r == bI {
		goto al
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
am:
	ex = m.G28
	A = m.Env.PyObject_Vectorcall(m, ex, b+32|4, int32(-2147483648), r)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if A != 0 {
		goto an
	}
al:
	f = 1
	e = 135
	goto a
an:
	bM = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	ez = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[97])))
	eA = m.Env.PyDict_SetItem(m, ey, ez, A)
	a = m.M
	if !(0 <= eA) {
		D = 135
		E = A
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP
	c = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	hO = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = hQ
	eF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	hR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = hU
	eH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	hV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hW
	eI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	hX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h3
	eK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gz
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	if s == bP {
		goto ao
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ + 1
ap:
	gA = m.G28
	B = m.Env.PyObject_Vectorcall(m, gA, b+32|4, int32(-2147483648), s)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if B != 0 {
		goto aq
	}
ao:
	f = 1
	e = 229
	goto a
aq:
	bT = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	gC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[237])))
	gD = m.Env.PyDict_SetItem(m, gB, gC, B)
	a = m.M
	if !(0 <= gD) {
		D = 229
		E = B
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bW = 1
	az = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	gF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[238])))
	gG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[126])))
	gH = m.Env.PyDict_SetItem(m, gE, gF, gG)
	a = m.M
	if !(0 <= gH) {
		f = bW
		e = 386
		goto a
	}
	aA = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[239])))
	gK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[205])))
	gL = m.Env.PyDict_SetItem(m, gI, gJ, gK)
	a = m.M
	if !(0 <= gL) {
		f = bW
		e = 387
		goto a
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		goto e
	}
	bX = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	gN = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[240])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, C)
	a = m.M
	if !(0 <= gO) {
		D = 1
		E = C
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
g:
	l = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = aH
	if l == aH {
		goto ar
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ca + 1
as:
	k = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if k == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cb + 1
z:
	cc = m.G1
	aI = m.Env.PyCode_NewEmpty(m, cc+2225, cc+75881, e)
	a = m.M
	if aI != 0 {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if k == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci == 0 {
		cQ = k
		goto N
	}
	goto c
p:
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b6 = 0
	b7 = g0
	goto L
H:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto d
	}
	gX = m.G1
	gY = m.G3
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+75881)
	a = m.M
	goto d
j:
	Z = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = l
	if Z == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cm {
		goto k
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn
	if cn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	g4 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[2])))
	if u != 0 {
		goto au
	}
	aa = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aa == 0 {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(aa))) = g
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2]))) = aa
	*(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[3]))) = 274877906945
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
	h = g
	goto b
ar:
	cj = 0
	ck = m.G1
	cl = m.Env.PyCode_NewEmpty(m, ck+2225, ck+75881, e)
	a = m.M
	if cl == cj {
		goto c
	}
	F = cj
	g = cl
	G = aH
	goto j
at:
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if g2 == k {
		F = k
		g = aI
		G = t
		goto j
	}
	g3 = m.Env.PyException_SetTraceback(m, l, k)
	a = m.M
	F = k
	g = aI
	G = t
	goto j
au:
	g5 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[3])))
	if n < 1 {
		goto C
	}
	cu = n + -1
	g6 = *(*int32)(unsafe.Add(a, uint32(u+cu<<3)+4))
	if g6 < e {
		v = n
		goto n
	}
	if n == 1 {
		goto C
	}
	ab = 0
	aJ = cu
av:
	N = int32(uint32(aJ-ab)>>1) + ab
	aK = *(*int32)(unsafe.Add(a, uint32(u+N<<3)+4))
	if e < aK {
		aL = ab
		aM = N
		goto aw
	}
	if e <= aK {
		O = N
		goto ax
	}
	aL = N + 1
	aM = aJ
aw:
	if aL < aM {
		ab = aL
		aJ = aM
		goto av
	}
	cv = N
	cw = aK
ay:
	O = cv + base.B2i32(cw < e)
ax:
	if n <= O {
		v = O
		goto n
	}
	aN = u + O<<3
	g8 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if g8 != e {
		v = O
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = g
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + 1
az:
	cy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cy {
		h = g
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz
	if cz != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	h = g
	goto b
n:
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[241])))
	if n != ha {
		o = n
		ac = u
		goto aA
	}
	cA = n + 64
	aP = m.Env.PyMem_Realloc(m, u, cA<<3)
	a = m.M
	if aP == 0 {
		h = g
		goto b
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[241]))) = cA
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2]))) = aP
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[3])))
	o = hb
	ac = aP
aA:
	if o <= v {
		cI = o
		goto aB
	}
	aR = (o - v) & 3
	if aR == 0 {
		aS = o
		goto aC
	}
	ad = o<<3 + ac + -8
	cB = aR
aD:
	h4 = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(ad+8))) = h4
	cC = cB + -1
	if cC != 0 {
		ad = ad + -8
		cB = cC
		goto aD
	}
	aS = o - aR
aC:
	if 4294967292 < uint32(v-o) {
		goto aE
	}
	w = aS<<3 + ac + -32
	cD = aS
aF:
	cE = w + 24
	h5 = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = h5
	cF = w + 16
	h6 = *(*int64)(unsafe.Add(a, uint32(cF)))
	cG = w + 8
	h7 = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(cF))) = h7
	*(*int64)(unsafe.Add(a, uint32(cE))) = h6
	h8 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = h8
	cH = cD + -4
	if v < cH {
		w = w + -32
		cD = cH
		goto aF
	}
aE:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[3])))
	cI = hd
aB:
	he = m.G1
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[3]))) = cI + 1
	cJ = ac + v<<3
	*(*int32)(unsafe.Add(a, uint32(cJ))) = g
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
	h = g
	goto b
C:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cv = 0
	cw = g7
	goto ay
O:
	cT = 0
	goto P
}
func Fn775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, eW, b, bA, a6, a7, bB, a8, bC, a9, bD, ba, eX, eY, bE, eZ int32
	var bF, e0, bG, aj, e1, bb, e2, ak, bH, bc, bd, bI, be, bJ, e3, bK int32
	var e4, bL, G, e5, bM, bN, e6, e7, e8, p, t, bO, e, bP, bQ, e9 int32
	var bf, fa, H, bR, bS, fb, fc, fd, bT, r, fe, ff, bg, bh, bU, bV int32
	var bW, bX, B, bY, v, bZ, fg, fh, w, b0, g, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, fi, cd, fj, bi, fk, I, ce, cf, fl int32
	var fm, fn, fo, fp, cg, s, fq, fr, bj, bk, ch, ci, cj, ck, cl, J int32
	var C, cm, cn, co, cp, cq, cr, cs, fs, ft, ct, fu, cu, fv, c, cv int32
	var fw, fx, cw, f, cx, cy, fy, fz, fA, fB, cz, cA, cB, cC, cD, cE int32
	var fC, fD, cF, h, cG, cH, fE, cI, cJ, fF, fG, fH, fI, cK, bl, cL int32
	var fJ, fK, cM, cN, cO, fL, fM, cP, al, fN, fO, am, cQ, cR, cS, cT int32
	var fP, fQ, an, cU, cV, cW, cX, cY, d, cZ, c0, fR, fS, q, c1, c2 int32
	var fT, fU, fV, fW, c3, c4, c5, c6, c7, c8, fX, fY, D, fZ, c9, f0 int32
	var da, f1, f2, E, db, f3, f4, ao, dc, dd, de, df, dg, dh, di, dj int32
	var dk, f5, f6, K, f7, f8, ap, dl, dm, dn, do, dp, dq, dr, f9, ga int32
	var L, gb, gc, aq, ds, dt, du, dv, dw, dx, dy, dz, gd, ge, x, dA int32
	var dB, gf, dC, gg, dD, gh, gi, y, dE, dF, dG, dH, dI, dJ, dK, gj int32
	var gk, N, gl, gm, ar, dL, dM, dN, dO, dP, dQ, dR, gn, gp, O, gq int32
	var gr, as, dS, dT, dU, dV, dW, dX, dY, gs, gt, P, gu, gv, at, dZ int32
	var d0, d1, d2, d3, d4, d5, gw, gx, Q, gy, gz, au, d6, d7, d8, d9 int32
	var ea, eb, gA, gB, gC, gD, ec, ed, ee, gE, gF, R, gG, gH, av, ef int32
	var eg, eh, ei, ej, ek, el, em, en, bm, bn, F, aw, ax, eo, ep, i int32
	var S, bo, eq, er, es, bp, bq, br, bs, bt, bu, bv, ay, az, aA, aB int32
	var aC, aD, aE, et, eu, T, U, V, W, X, Y, Z, aF, aG, aH, aI int32
	var aJ, aK, ev, ew, aL, aM, aN, aO, aP, aQ, ex, ey, ez, j, k, l int32
	var n, o, eA, aR, bw, bx, by, bz, gI, aS, aT, aa, ab, ac, ad, eB int32
	var ae, af, ag, ah, aU, aV, aW, aX, eC, eD, z, A, u, eE, eF, eG int32
	var eH, aY, eI, eJ, aZ, eK, eL, a0, eM, eN, eO, a1, gJ, gK, gL, a2 int32
	var eP, eQ, a3, eR, eS, a4, eT, eU, eV, ai int32
	var gM, gN int64
	var gO float64
	_, _, _ = e5, e8, gL
	a5 = 0
	eW = m.G0
	b = eW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bA = m.G1
	gM = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gN
	if l3 == a5 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto k
	}
	if a6 == 0 {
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
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 69801
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 24710
	e5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aI
	}
	bM = G + 5792
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 2 {
		goto aK
	}
	bN = 3
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	e6 = m.G10
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, G+98279, b)
	a = m.M
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a3 == 0 {
		goto l
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eR {
		goto l
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eS
	if eS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4 == 0 {
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eT {
		goto m
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eU
	if eU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
m:
	eV = m.G1
	Fn393(m, eV+69782, 3621, eV+1936)
	a = m.M
	ai = 0
h:
	m.G0 = b + 96
	return ai
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a2 == 0 {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 69801
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 24710
	gJ = m.G10
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, a1+98279, b+32)
	a = m.M
	goto k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bO + 1
aM:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bP + 1
aN:
	bQ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[244])))
	bf = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[245])))
	fa = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bf, fa)
	a = m.M
	if H == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		r = H
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bR + 1
	r = H
D:
	fe = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ff = m.G43
	if fe == ff {
		goto aP
	}
	B = r
	bY = b + 84
	v = 0
	bZ = -2147483647
aQ:
	fg = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	fh = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[246])))
	if w == 0 {
		b8 = B
		b9 = v
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b0 + 1
aS:
	g = m.Env.PyObject_Vectorcall(m, B, bY, bZ, w)
	a = m.M
	if v == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto E
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		goto F
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if g != 0 {
		goto aT
	}
	b7 = 0
	b8 = b7
	b9 = b7
aR:
	ca = 0
	bp = b8
	bq = p
	br = 3630
	bs = t
	bt = b9
	bu = ca
	bv = ca
aU:
	if bt == 0 {
		T = bp
		U = bq
		V = br
		W = bs
		X = bu
		Y = bv
		goto o
	}
	ay = bp
	az = bq
	aA = br
	aB = bs
	aC = bt
	aD = bu
	aE = bv
aV:
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		T = ay
		U = az
		V = aA
		W = aB
		X = aD
		Y = aE
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		T = ay
		U = az
		V = aA
		W = aB
		X = aD
		Y = aE
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	T = ay
	U = az
	V = aA
	W = aB
	X = aD
	Y = aE
o:
	if T != 0 {
		goto aW
	}
	j = Y
	k = U
	l = V
	n = W
	o = X
a:
	eA = m.G1
	Fn393(m, eA+69782, l, eA+1936)
	a = m.M
	aR = j
	bw = k
	bx = n
	by = o
	bz = 0
aX:
	if aR != 0 {
		goto aY
	}
	ae = bx
	af = bw
	ag = by
	ah = bz
p:
	if ag == 0 {
		z = ae
		A = af
		u = ah
		goto i
	}
	aU = ae
	aV = af
	aW = ag
	aX = ah
aZ:
	eC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eC {
		z = aU
		A = aV
		u = aX
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eD
	if eD != 0 {
		z = aU
		A = aV
		u = aX
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	z = aU
	A = aV
	u = aX
i:
	eE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	eG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eG {
		goto H
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ == 0 {
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eK {
		goto r
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL
	if eL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		ai = u
		goto h
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		ai = u
		goto h
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		ai = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ai = u
	goto h
y:
	switch l2 + -2 {
	case 0:
		bc = a5
		goto I
	case 1:
		goto a0
	default:
		goto aH
	}
z:
	ba = 0
	eX = m.G1
	eY = Fn529(m, l3, l1+l2<<2, b+80, ba, b+64, l2, a6, eX+69801, ba)
	a = m.M
	if eY < ba {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bE != 0 {
		aj = bE
		goto a1
	}
	eZ = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bF {
		goto a2
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bF + 1
a2:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	aj = bG
a1:
	if 1 < uint32(l2) {
		p = aj
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if e1 == 0 {
		eO = l2
		goto C
	}
	bb = l2 + 1
	if bb == 2 {
		p = aj
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b+64+bb<<2)))
	if e2 == 0 {
		eO = bb
		goto C
	}
	p = aj
	goto d
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bD {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bD + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	goto z
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bC {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bC + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	goto A
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bB {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bB + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	goto B
I:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bI {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bI + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bJ + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	if bc != 0 {
		p = bc
		goto d
	}
	e3 = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < bK {
		goto a8
	}
	e4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e4))) = bK + 1
a8:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	p = bL
	goto d
a0:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	bc = ak
	goto I
aI:
	bM = G + 6863
	goto aJ
aK:
	bN = 2
	goto aL
s:
	if 1073741823 < aS {
		ae = aa
		af = ab
		ag = ac
		ah = ad
		goto p
	}
	eB = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		ae = aa
		af = ab
		ag = ac
		ah = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ae = aa
	af = ab
	ag = ac
	ah = ad
	goto p
J:
	ez = 0
	j = ez
	k = p
	l = 3630
	n = t
	o = ez
	goto a
aO:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ba
	}
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bS, fc)
	a = m.M
	if fd == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bT = Fn415(m, bf)
	a = m.M
	if bT == 0 {
		goto J
	}
	r = bT
	goto D
aP:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bU + 1
bb:
	bV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bV {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bV + 1
bc:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	B = bg
	bY = b + 80
	v = bh
	bZ = 2
	goto aQ
L:
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ex {
		j = aL
		k = aM
		l = aN
		n = aO
		o = aP
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ey
	if ey != 0 {
		j = aL
		k = aM
		l = aN
		n = aO
		o = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	j = aL
	k = aM
	l = aN
	n = aO
	o = aP
	goto a
t:
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	if aK == 0 {
		j = aF
		k = aG
		l = aH
		n = aI
		o = aJ
		goto a
	}
	aL = aF
	aM = aG
	aN = aH
	aO = aI
	aP = aJ
	aQ = aK
	goto L
aT:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	fi = m.G5
	if p != fi {
		c = p
		goto bd
	}
	cd = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[244])))
	bi = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[247])))
	fk = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, fj, bi, fk)
	a = m.M
	if I == 0 {
		goto be
	}
	ce = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ce {
		s = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ce + 1
	s = I
O:
	fq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fr = m.G43
	if fq == fr {
		goto bf
	}
	cl = b + 84
	J = s
	C = 0
	cm = -2147483648
bg:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	co = Fn404(m, J, cl, cm)
	a = m.M
	if C == cn {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	fs = m.G5
	if co == 0 {
		bo = fs
		goto v
	}
	ft = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ct {
		goto Q
	}
	fu = m.G5
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = cu
	if cu != 0 {
		goto Q
	}
	fv = m.G5
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
Q:
	c = co
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cw = 0
	f = m.Env.PyObject_VectorcallMethod(m, fx, b+80, int32(-2147483645), cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto R
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if f != 0 {
		goto bi
	}
	eq = c
	er = 3635
	es = cw
bj:
	j = 0
	k = eq
	l = er
	n = g
	o = es
	goto a
v:
	eq = bo
	er = 3633
	es = 0
	goto bj
be:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bk
	}
	fl = m.G11
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.G5
	fo = m.Env.PyErr_GivenExceptionMatches(m, cf, fm)
	a = m.M
	if fo == 0 {
		bo = fn
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	fp = m.G5
	cg = Fn415(m, bi)
	a = m.M
	if cg == 0 {
		bo = fp
		goto v
	}
	s = cg
	goto O
bf:
	bj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ch + 1
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ci + 1
bm:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	cl = b + 80
	J = bj
	C = bk
	cm = 1
	goto bg
bi:
	fy = m.G31
	if f == fy {
		goto T
	}
	fz = m.G30
	if f == fz {
		goto T
	}
	fA = m.G5
	if f != fA {
		goto bn
	}
T:
	fB = m.G31
	cB = base.B2i32(f == fB)
bo:
	if cB == 0 {
		goto bp
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if cC <= 1073741823 {
		goto bq
	}
	z = g
	A = c
	u = f
	goto i
bn:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cz <= cA {
		cB = cA
		goto bo
	}
	j = f
	k = c
	l = 3636
	n = g
	o = cz
	goto a
bp:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cE + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cF = 0
	h = m.Env.PyObject_VectorcallMethod(m, fD, b+80, int32(-2147483646), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if h != 0 {
		goto bs
	}
	j = f
	k = c
	l = 3639
	n = g
	o = cF
	goto a
bq:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cD
	aS = cD
	aT = f
	aa = g
	ab = c
	ac = 0
	ad = f
	goto s
bs:
	fE = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[250])))
	if h == cI {
		goto bt
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fF = m.G36
	if cJ != fF {
		goto bu
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = fG & 1
V:
	if bl == 0 {
		goto bv
	}
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cL + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cM = m.Env.PyObject_VectorcallMethod(m, fK, b+80, int32(-2147483646), int32(0))
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto W
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if cM == 0 {
		goto bx
	}
	aR = f
	bw = c
	bx = g
	by = h
	bz = cM
	goto aX
e:
	j = f
	k = c
	l = S
	n = g
	o = h
	goto a
bv:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[252])))
	cP = Fn551(m, h, fM, -1)
	a = m.M
	if 0 <= cP {
		goto by
	}
	S = 3643
	goto e
bu:
	fH = m.G35
	if cJ == fH {
		gO = *(*float64)(unsafe.Add(a, uint32(h)+8))
		bl = base.F64_eq(gO, float64(0))
		goto V
	}
	fI = m.Env.PyObject_RichCompare(m, h, cI, int32(2))
	a = m.M
	cK = Fn428(m, fI)
	a = m.M
	if 0 <= cK {
		bl = cK
		goto V
	}
	S = 3640
	goto e
bx:
	S = 3641
	goto e
by:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if cP == 0 {
		goto bz
	}
	if 1073741823 < al {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	am = m.Env.PyObject_VectorcallMethod(m, fO, b+80, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if am != 0 {
		goto bB
	}
	S = 3644
	goto e
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ + 1
bC:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	q = m.Env.PyObject_VectorcallMethod(m, fS, b+80, int32(-2147483647), c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto Y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if q != 0 {
		goto bD
	}
	i = 3649
b:
	j = d
	k = c
	l = i
	n = g
	o = h
	goto a
Z:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = cY
	goto f
bz:
	if 1073741823 < al {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	an = m.Env.PyObject_VectorcallMethod(m, fQ, b+80, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if an != 0 {
		goto bF
	}
	S = 3646
	goto e
bB:
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		d = am
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT == 0 {
		cY = am
		goto Z
	}
	d = am
	goto f
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		d = an
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		d = an
		goto f
	}
	cY = an
	goto Z
bD:
	fT = m.G31
	if q == fT {
		goto ab
	}
	fU = m.G30
	if q == fU {
		goto ab
	}
	fV = m.G5
	if q != fV {
		goto bG
	}
ab:
	fW = m.G31
	c5 = base.B2i32(q == fW)
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	if c5 == 0 {
		goto bI
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bJ:
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[256])))
	D = Fn387(m, fY)
	a = m.M
	if D != 0 {
		goto bK
	}
	aL = d
	aM = c
	aN = 3650
	aO = g
	aP = h
	aQ = c
	goto L
j:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto ad
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	bp = 0
	bq = c
	br = aw
	bs = g
	bt = ax
	bu = h
	bv = d
	goto aU
bG:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto bH
	}
	F = q
	aw = 3649
	ax = c3
	goto j
w:
	Z = c
	aF = d
	aG = c
	aH = bn
	aI = g
	aJ = h
	aK = 0
	goto t
x:
	F = c
	aw = bm
	ax = 0
	goto j
c:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		aU = g
		aV = c
		aW = h
		aX = d
		goto aZ
	}
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	aS = en
	aT = d
	aa = g
	ab = c
	ac = h
	ad = d
	goto s
ae:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	goto c
bI:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bL:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dz
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	x = m.Env.PyObject_VectorcallMethod(m, ge, b+80, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto af
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if x != 0 {
		goto bM
	}
	i = 3655
	goto b
bK:
	fZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[258])))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	da = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if da == 0 {
		goto bN
	}
	f1 = m.T0[da].(func(*base.Module, int32, int32) int32)(m, d, c9)
	a = m.M
	E = f1
bO:
	if E != 0 {
		goto bP
	}
	Z = D
	aF = d
	aG = c
	aH = 3652
	aI = g
	aJ = h
	aK = c
	goto t
bN:
	f2 = m.Env.PyObject_GetAttr(m, d, c9)
	a = m.M
	E = f2
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	db = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, f4, b+80, int32(-2147483644), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto ag
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if ao == 0 {
		i = 3650
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
bQ:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[261])))
	K = Fn387(m, f6)
	a = m.M
	if K == 0 {
		ay = 0
		az = c
		aA = 3653
		aB = g
		aC = c
		aD = h
		aE = d
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, f8, b+80, int32(-2147483646), int32(0))
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	dn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	if ap == 0 {
		i = 3653
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
bR:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[262])))
	L = Fn387(m, ga)
	a = m.M
	if L == 0 {
		bn = 3654
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, gc, b+80, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	if aq == 0 {
		i = 3654
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx == 0 {
		el = aq
		goto ae
	}
	goto c
bM:
	gf = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[263])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dD == 0 {
		goto bS
	}
	gh = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	y = gh
bT:
	dE = 3655
	if y != 0 {
		goto bU
	}
	F = x
	aw = dE
	ax = 0
	goto j
bS:
	gi = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	y = gi
	goto bT
bU:
	dF = Fn578(m, x, y)
	a = m.M
	if dF < 0 {
		F = x
		aw = dE
		ax = y
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto ap
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	dI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dI {
		goto aq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dJ
	if dJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	if dF == 0 {
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dK + 1
bV:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[264])))
	N = Fn387(m, gk)
	a = m.M
	if N == 0 {
		bm = 3656
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, gm, b+80, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	if ar == 0 {
		i = 3656
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dR + 1
bW:
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[265])))
	O = Fn387(m, gp)
	a = m.M
	if O == 0 {
		bn = 3657
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	as = m.Env.PyObject_VectorcallMethod(m, gr, b+80, int32(-2147483646), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if as == 0 {
		i = 3657
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dY + 1
bX:
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[261])))
	P = Fn387(m, gt)
	a = m.M
	if P == 0 {
		bm = 3658
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	at = m.Env.PyObject_VectorcallMethod(m, gv, b+80, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto ax
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d1 {
		goto ay
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	if d2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	if at == 0 {
		i = 3658
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto az
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d5 + 1
bY:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[262])))
	Q = Fn387(m, gx)
	a = m.M
	if Q == 0 {
		bn = 3659
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	au = m.Env.PyObject_VectorcallMethod(m, gz, b+80, int32(-2147483646), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto aA
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d8 {
		goto aB
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d9
	if d9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	if au == 0 {
		i = 3659
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto aC
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	gA = m.G31
	if d == gA {
		goto aD
	}
	gB = m.G30
	if d == gB {
		goto aD
	}
	gC = m.G5
	if d != gC {
		goto bZ
	}
aD:
	gD = m.G31
	ed = base.B2i32(d == gD)
b0:
	if ed != 0 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ee {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ee + 1
b1:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[266])))
	R = Fn387(m, gF)
	a = m.M
	if R != 0 {
		goto b2
	}
	bm = 3663
	goto x
bZ:
	ec = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ec {
		ed = ec
		goto b0
	}
	i = 3662
	goto b
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483646), int32(0))
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	if av == 0 {
		i = 3663
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto c
	}
	el = av
	goto ae
aW:
	Z = T
	aF = Y
	aG = U
	aH = V
	aI = W
	aJ = X
	aK = 0
	goto t
aY:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = gI
	aT = aR
	aa = bx
	ab = bw
	ac = by
	ad = bz
	goto s
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, gA, b, cW, bi, cX, bW, cY, bX, cZ, bY, c0, bZ, gB, gC, b0 int32
	var c1, b1, c2, b2, c3, bj, gD, gE, gF, b3, gG, gH, c4, c5, b4, b5 int32
	var gI, b6, b7, S, T, gJ, gK, gL, gM, c6, j, c7, c8, v, c9, gN int32
	var gO, U, b8, da, db, dc, gP, gQ, gR, gS, gT, gU, gV, gW, dd, de int32
	var gX, V, x, df, dg, gY, gZ, dh, di, y, dj, dk, dl, W, k, dm int32
	var dn, do, g0, g1, dp, b9, g2, dq, dr, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, ds, dt, hb, g, w, du, dv, ca, cb, X, dw, dx, z, dy, dz int32
	var dA, dB, dC, dD, cc, hc, t, cd, dE, at, d, dF, f, dG, c, dH int32
	var dI, ce, cf, hd, he, dJ, hf, hg, hh, Y, dK, bk, dL, dM, Z, hi int32
	var hj, hk, aa, au, dN, dO, bl, dP, dQ, dR, dS, e, dT, hl, cg, hm int32
	var av, dU, dV, hn, ho, hp, dW, u, hq, hr, ch, ci, dX, dY, dZ, d0 int32
	var aw, d1, ab, d2, ac, d3, d4, d5, d6, d7, h, cj, d8, d9, ea, hs int32
	var ht, eb, ec, bm, ed, hu, ee, ck, ef, eg, ax, hv, hw, hx, hy, cl int32
	var eh, ei, ej, hz, hA, hB, bn, ek, cm, el, cn, em, en, ay, az, eo int32
	var ep, n, eq, er, hC, co, A, aA, es, hD, hE, et, eu, ev, ew, ex int32
	var ey, p, i, ez, hF, cp, hG, aB, eA, eB, hH, hI, hJ, eC, q, hK int32
	var hL, hM, aC, hN, hO, cq, cr, eD, eE, eF, eG, aD, ad, eH, eI, r int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, hP, cs, hQ, aE, eS, eT, hR int32
	var hS, hT, eU, o, eV, hU, ct, hV, aF, eW, eX, hW, hX, hY, eY, s int32
	var eZ, hZ, h0, h1, aG, h2, h3, cu, cv, e0, e1, e2, e3, ae, aH, e4 int32
	var e5, aI, e6, e7, e8, e9, fa, fb, h4, h5, cw, cx, fc, fd, fe, ff int32
	var af, fg, fh, aJ, h6, h7, aK, fi, fj, fk, fl, fm, fn, fo, fp, l int32
	var fq, h8, h9, ag, cy, fr, fs, ft, ia, ib, ic, id, ie, ig, ih, ii int32
	var fu, fv, ij, ah, bo, fw, fx, bp, fy, fz, fA, fB, ik, fC, fD, il int32
	var im, in, cz, cA, cB, fE, fF, fG, cC, fH, aL, aM, aN, aO, aP, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, cD, bq, br, bs, bt, bu, bv, aQ, ai int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, fQ, fR, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, B, C, D, E, F, G, H, I, J, K int32
	var fS, fT, aR, aS, aT, aU, aV, aW, aX, aY, aZ, aj, ak, al, am, an int32
	var ao, ap, aq, ar, fU, fV, a0, a1, a2, a3, a4, a5, a6, a7, bG, L int32
	var bH, bI, bJ, bK, as, bL, bM, fW, fX, fY, fZ, cO, cP, cQ, cR, cS int32
	var cT, f0, f1, cU, a8, a9, ba, bb, bc, bd, be, f2, f3, N, O, P int32
	var Q, R, bN, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bO, bf, ge int32
	var gf, bP, gg, gh, bQ, gi, gj, bR, gk, gl, bg, bS, io, ip, iq, bT int32
	var gm, gn, bU, gp, gq, bV, gr, gs, gt, bh int32
	var ir, is, it, iu, gu, gv, iv, iw, gw, gx, ix, iy, gy, gz int64
	var iz, iA, iB float64
	_, _, _, _, _ = gF, hy, hB, in, iq
	cV = 0
	gA = m.G0
	b = gA - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cW = m.G1
	ir = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = is
	if l3 == cV {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto f
	}
	if bi == 0 {
		goto L
	}
	cX = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj + 36538
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj + 24710
	gD = m.G10
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, bj+98279, b+48)
	a = m.M
g:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bU == 0 {
		goto q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gp {
		goto q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gq
	if gq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
q:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bV == 0 {
		goto r
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gr {
		goto r
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gs
	if gs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
r:
	gt = m.G1
	Fn393(m, gt+36527, 6007, gt+1936)
	a = m.M
	bh = 0
h:
	m.G0 = b + 144
	return bh
f:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bT == 0 {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gm {
		goto g
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gn
	if gn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS + 36538
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS + 24710
	io = m.G10
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, bS+98279, b+80)
	a = m.M
	goto f
aQ:
	bg = T + 2
	goto a
aR:
	bg = T + 3
	goto a
aS:
	bg = l2 + b5
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7 + 1
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gN = m.G36
	gO = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[269])))
	if c9 != gN {
		goto aU
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if b8&1 == 0 {
		goto aV
	}
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		x = U
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = da + 1
	x = U
O:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	gY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gZ = m.G17
	if gY != gZ {
		goto aW
	}
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		y = v
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dh + 1
	y = v
Q:
	dj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dj == -1 {
		fM = y
		goto R
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	W = m.Env.PyLong_FromSsize_t(m, dj)
	a = m.M
	if W == 0 {
		goto T
	}
	k = Fn630(m, c8, W)
	a = m.M
	if k == 0 {
		fM = W
		goto R
	}
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g0 = m.G36
	g1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[270])))
	if do != g0 {
		goto aX
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b9&1 == 0 {
		goto aY
	}
	g2 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	g = g2
b:
	if g != 0 {
		goto aZ
	}
	w = 0
	B = w
	C = w
	D = k
	E = w
	F = w
	G = w
	H = 6025
	I = w
	J = w
	K = w
j:
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		aR = B
		aS = C
		aT = E
		aU = F
		aV = G
		aW = H
		aX = I
		aY = J
		aZ = K
		goto s
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		aR = B
		aS = C
		aT = E
		aU = F
		aV = G
		aW = H
		aX = I
		aY = J
		aZ = K
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aR = B
	aS = C
	aT = E
	aU = F
	aV = G
	aW = H
	aX = I
	aY = J
	aZ = K
s:
	if aT == 0 {
		a0 = aR
		a1 = aS
		a2 = aU
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		goto t
	}
	aj = aR
	ak = aS
	al = aT
	am = aU
	an = aV
	ao = aW
	ap = aX
	aq = aY
	ar = aZ
u:
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fU {
		a0 = aj
		a1 = ak
		a2 = am
		a3 = an
		a4 = ao
		a5 = ap
		a6 = aq
		a7 = ar
		goto t
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fV
	if fV != 0 {
		a0 = aj
		a1 = ak
		a2 = am
		a3 = an
		a4 = ao
		a5 = ap
		a6 = aq
		a7 = ar
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	a0 = aj
	a1 = ak
	a2 = am
	a3 = an
	a4 = ao
	a5 = ap
	a6 = aq
	a7 = ar
t:
	if a5 != 0 {
		goto a0
	}
	cO = a0
	cP = a1
	cQ = a7
	cR = a2
	cS = a3
	cT = a6
	f0 = a4
a1:
	f1 = m.G1
	Fn393(m, f1+36527, f0, f1+1936)
	a = m.M
	cU = 0
	if cP == cU {
		N = cO
		O = cQ
		P = cR
		Q = cS
		R = cT
		bN = cU
		goto v
	}
	a8 = cO
	a9 = cP
	ba = cQ
	bb = cR
	bc = cS
	bd = cT
	be = cU
V:
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		N = a8
		O = ba
		P = bb
		Q = bc
		R = bd
		bN = be
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		N = a8
		O = ba
		P = bb
		Q = bc
		R = bd
		bN = be
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	N = a8
	O = ba
	P = bb
	Q = bc
	R = bd
	bN = be
v:
	if Q == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f6 {
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f7
	if f7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if P == 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f8 {
		goto y
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f9
	if f9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	bO = x
	bf = bN
a2:
	ge = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ge {
		goto W
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf
	if gf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
W:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bP == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bQ == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
C:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bR == 0 {
		bh = bf
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gk {
		bh = bf
		goto h
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gl
	if gl != 0 {
		bh = bf
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bh = bf
	goto h
X:
	c4 = 3
	c5 = l2 & c4
	if c5 == c4 {
		b7 = l2
		goto a3
	}
	b4 = b + 128 + l2<<2
	b5 = 0
a4:
	gI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if gI == 0 {
		goto aS
	}
	b6 = b5 + 1
	if c5^b6 != 3 {
		b4 = b4 + 4
		b5 = b6
		goto a4
	}
	b7 = l2 + b6
a3:
	if uint32(l2) < 3 {
		goto i
	}
	S = b + 128 + b7<<2
	T = b7
a5:
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if gJ == 0 {
		bg = T
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gK != 0 {
		goto a6
	}
	bg = T + 1
	goto a
aN:
	b3 = 0
	gG = m.G1
	gH = Fn529(m, l3, cX, b+112, b3, b+128, l2, bi, gG+36538, b3)
	a = m.M
	if gH < b3 {
		goto f
	}
	goto X
L:
	if l2 != 3 {
		goto aP
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c1 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c1 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c3 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c3 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	goto i
M:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = 0
	gB = m.G1
	gC = Fn529(m, l3, cX, b+112, bZ, b+128, l2, bi, gB+36538, bZ)
	a = m.M
	if gC < bZ {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto X
N:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	goto M
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cY + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bW
	goto N
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gL == 0 {
		goto aQ
	}
	gM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gM == 0 {
		goto aR
	}
	c6 = T + 4
	if c6 != 3 {
		S = S + 16
		T = c6
		goto a5
	}
	goto i
k:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	if L == 0 {
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fY {
		goto D
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fZ
	if fZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	cO = bM
	cP = bG
	cQ = bL
	cR = bH
	cS = bI
	cT = bJ
	f0 = bK
	goto a1
Z:
	if cG == 0 {
		aR = cE
		aS = cF
		aT = cH
		aU = cI
		aV = cJ
		aW = cK
		aX = cL
		aY = cM
		aZ = cN
		goto s
	}
	B = cE
	C = cF
	D = cG
	E = cH
	F = cI
	G = cJ
	H = cK
	I = cL
	J = cM
	K = cN
	goto j
l:
	fQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fQ {
		goto aa
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fR
	if fR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aa:
	cE = bE
	cF = bw
	cG = bA
	cH = by
	cI = bx
	cJ = bz
	cK = bB
	cL = bF
	cM = bC
	cN = bD
	goto Z
m:
	aQ = 0
	ai = bq
	bw = br
	bx = bs
	by = aQ
	bz = bt
	bA = aQ
	bB = bu
	bC = aQ
	bD = bv
	bE = aQ
	bF = aQ
	goto l
ab:
	cD = 0
	bq = fN
	br = fO
	bs = cD
	bt = cD
	bu = fP
	bv = cD
	goto m
R:
	fN = fM
	fO = 0
	fP = 6025
	goto ab
ac:
	fL = m.G1
	Fn393(m, fL+36527, fK, fL+1936)
	a = m.M
	bO = fJ
	bf = 0
	goto a2
c:
	if V != 0 {
		x = V
		goto O
	}
	fJ = j
	fK = 6022
	goto ac
bd:
	dd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if db != 0 {
		goto be
	}
	de = dd
bf:
	gX = m.Env.PyLong_FromLong(m, de+2)
	a = m.M
	V = gX
	goto c
aU:
	gU = m.G35
	if c9 != gU {
		goto bg
	}
	iz = *(*float64)(unsafe.Add(a, uint32(j)+8))
	gV = m.Env.PyFloat_FromDouble(m, base.F64_add(iz, float64(2)))
	a = m.M
	V = gV
	goto c
aV:
	db = b8 & 2
	dc = int32(uint32(b8) >> 3)
	if dc == 1 {
		goto bd
	}
	if dc != 2 {
		goto bh
	}
	it = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	gu = it<<30 | iu
	if db != 0 {
		goto bi
	}
	gv = gu
bj:
	gP = m.Env.PyLong_FromLongLong(m, gv+2)
	a = m.M
	V = gP
	goto c
bh:
	gQ = m.G36
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, j, U)
	a = m.M
	V = gT
	goto c
bi:
	gv = 0 - gu
	goto bj
bg:
	gW = m.Env.PyNumber_InPlaceAdd(m, j, U)
	a = m.M
	V = gW
	goto c
be:
	de = 0 - dd
	goto bf
T:
	fJ = x
	fK = 6025
	goto ac
aW:
	di = m.Env.PyObject_Str(m, v)
	a = m.M
	if di == 0 {
		goto T
	}
	y = di
	goto Q
bk:
	ds = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dq != 0 {
		goto bl
	}
	dt = ds
bm:
	hb = m.Env.PyLong_FromLong(m, dt+-1)
	a = m.M
	g = hb
	goto b
aX:
	g8 = m.G35
	if do != g8 {
		goto bn
	}
	iA = *(*float64)(unsafe.Add(a, uint32(k)+8))
	g9 = m.Env.PyFloat_FromDouble(m, base.F64_add(iA, float64(-1)))
	a = m.M
	g = g9
	goto b
aY:
	dq = b9 & 2
	dr = int32(uint32(b9) >> 3)
	if dr == 1 {
		goto bk
	}
	if dr != 2 {
		goto bo
	}
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	gw = iv<<30 | iw
	if dq != 0 {
		goto bp
	}
	gx = gw
bq:
	g3 = m.Env.PyLong_FromLongLong(m, gx+-1)
	a = m.M
	g = g3
	goto b
bo:
	g4 = m.G36
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g7 = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, k, dp)
	a = m.M
	g = g7
	goto b
bp:
	gx = 0 - gw
	goto bq
bn:
	ha = m.Env.PyNumber_Subtract(m, k, dp)
	a = m.M
	g = ha
	goto b
bl:
	dt = 0 - ds
	goto bm
aZ:
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < du {
		goto ad
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dv
	if dv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	ca = 6025
	cb = 0
	X = m.Env.PyLong_FromLong(m, cb)
	a = m.M
	if X == cb {
		fN = g
		fO = cb
		fP = ca
		goto ab
	}
	dw = 0
	dx = Fn407(m, g, X)
	a = m.M
	if !(dw <= dx) {
		z = 0
		ai = g
		bw = dw
		bx = z
		by = X
		bz = z
		bA = z
		bB = ca
		bC = z
		bD = z
		bE = z
		bF = z
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dy {
		goto ae
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dz
	if dz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	if dx == 0 {
		goto br
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if dA <= 1073741823 {
		goto bs
	}
	d = g
n:
	dF = 0
	f = Fn595(m, x, d, dF)
	a = m.M
	if f != 0 {
		goto bt
	}
	dH = 0
	dI = 6026
bu:
	ce = 0
	aL = ce
	aM = dH
	aN = dI
	aO = ce
	aP = ce
o:
	fI = m.G1
	Fn393(m, fI+36527, aN, fI+1936)
	a = m.M
	a8 = aL
	a9 = d
	ba = aM
	bb = aO
	bc = f
	bd = aP
	be = dF
	goto V
af:
	if 1073741823 < cd {
		goto ag
	}
	dE = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	if dE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		d = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	if at == 1073741823 {
		d = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		d = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = t
	goto n
br:
	dC = 0
	dD = m.Env.PyLong_FromLong(m, dC)
	a = m.M
	if dD != 0 {
		goto bv
	}
	cc = 0
	bq = g
	br = cc
	bs = cc
	bt = cc
	bu = ca
	bv = dC
	goto m
bs:
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dB
	t = g
	cd = dB
	goto af
bv:
	hc = *(*int32)(unsafe.Add(a, uint32(g)))
	t = dD
	cd = hc
	goto af
bw:
	cf = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[250])))
	dJ = Fn600(m, c, he)
	a = m.M
	if cf <= dJ {
		goto bx
	}
	cC = 6031
ah:
	fH = 0
	aL = fH
	aM = c
	aN = cC
	aO = fH
	aP = cf
	goto o
bt:
	dG = 0
	c = Fn595(m, c8, f, dG)
	a = m.M
	if c != 0 {
		goto bw
	}
	dH = dG
	dI = 6030
	goto bu
bx:
	if dJ == 0 {
		goto by
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[271])))
	hh = m.G5
	Y = m.Env.PyNumber_Power(m, hg, c, hh)
	a = m.M
	if Y != 0 {
		goto bz
	}
	cC = 6032
	goto ah
d:
	dT = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[244])))
	cg = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[272])))
	hm = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hl, cg, hm)
	a = m.M
	if av == 0 {
		goto bA
	}
	dU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dU {
		u = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dU + 1
	u = av
ai:
	hq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hr = m.G43
	if hq == hr {
		goto bB
	}
	aw = u
	d1 = b + 116
	ab = 0
	d2 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = Fn404(m, aw, d1, d2)
	a = m.M
	if ab == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d3 {
		goto E
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d4
	if d4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	if ac != 0 {
		goto bD
	}
	fF = 6035
	fG = 0
bE:
	aL = 0
	aM = c
	aN = fF
	aO = e
	aP = fG
	goto o
ak:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	e = dS
	goto d
by:
	Z = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if Z != 0 {
		goto bF
	}
	cC = 6034
	goto ah
bz:
	dK = 0
	bk = Fn577(m, v, Y, dK)
	a = m.M
	if bk == 0 {
		bq = Y
		br = d
		bs = dK
		bt = f
		bu = 6032
		bv = c
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		e = bk
		goto d
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM
	if dM == 0 {
		dR = Y
		dS = bk
		goto ak
	}
	e = bk
	goto d
bF:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[271])))
	hk = m.G5
	aa = m.Env.PyNumber_Power(m, hj, Z, hk)
	a = m.M
	if aa == 0 {
		au = 0
		B = au
		C = d
		D = Z
		E = au
		F = au
		G = f
		H = 6034
		I = au
		J = au
		K = c
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	bl = m.Env.PyNumber_FloorDivide(m, v, aa)
	a = m.M
	if bl == 0 {
		bq = aa
		br = d
		bs = 0
		bt = f
		bu = 6034
		bv = c
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dP {
		e = bl
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dQ
	if dQ != 0 {
		e = bl
		goto d
	}
	dR = aa
	dS = bl
	goto ak
am:
	fF = 6035
	fG = cf
	goto bE
bA:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bG
	}
	hn = m.G11
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dV, ho)
	a = m.M
	if hp == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dW = Fn415(m, cg)
	a = m.M
	if dW == 0 {
		goto am
	}
	u = dW
	goto ai
bB:
	ch = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dX + 1
bH:
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dY {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dY + 1
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dZ {
		goto an
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d0
	if d0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	aw = ch
	d1 = b + 112
	ab = ci
	d2 = 2
	goto bC
bD:
	d7 = 0
	h = m.Env.PyNumber_Divmod(m, e, ac)
	a = m.M
	if h == 0 {
		cj = 0
		B = cj
		C = d
		D = ac
		E = cj
		F = e
		G = f
		H = 6035
		I = d7
		J = cj
		K = c
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hs = m.G21
	if ea == hs {
		goto bJ
	}
	ht = m.G20
	if ea != ht {
		goto bK
	}
	eb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eb != 2 {
		ax = eb
		goto ap
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ed {
		ee = ec
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ed + 1
	hu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ee = hu
bL:
	ck = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ck)))
	if ef <= 1073741823 {
		cn = ck
		em = ef
		en = bm
		goto aq
	}
	ay = ck
	az = bm
ar:
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		p = ay
		i = az
		goto p
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep == 0 {
		ew = ay
		ex = h
		ey = az
		goto as
	}
	p = ay
	i = az
p:
	ez = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[244])))
	cp = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[273])))
	hG = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hF, cp, hG)
	a = m.M
	if aB == 0 {
		goto bM
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eA {
		q = aB
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eA + 1
	q = aB
at:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[271])))
	hM = m.G5
	aC = m.Env.PyNumber_Power(m, hL, d, hM)
	a = m.M
	if aC != 0 {
		goto bN
	}
	B = p
	C = d
	D = q
	E = 0
	F = e
	G = f
	H = 6038
	I = d7
	J = i
	K = c
	goto j
F:
	fE = 0
	aj = fE
	ak = d
	al = h
	am = e
	an = f
	ao = cA
	ap = fE
	aq = cB
	ar = c
	goto u
au:
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fA {
		goto av
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fB
	if fB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	ik = Fn558(m)
	a = m.M
	if ik != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fz
	fC = m.G1
	if A != 0 {
		goto bP
	}
	fD = 24710
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC + fD
	il = m.G25
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, fC+49421, b+32)
	a = m.M
bO:
	cz = 0
	cE = cz
	cF = d
	cG = A
	cH = cz
	cI = e
	cJ = f
	cK = 6035
	cL = cz
	cM = 0
	cN = c
	goto Z
as:
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
	p = ew
	i = ey
	goto p
bR:
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eq {
		goto aw
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = er
	if er != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	hC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hC)+112))
	A = m.T0[co].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if A != 0 {
		goto bS
	}
	fz = 0
	goto au
ax:
	cA = 6035
	cB = 0
	goto F
bK:
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto bR
	}
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(cn))) = em + 1
	ay = cn
	az = en
	goto ar
bT:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ek {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ek + 1
bU:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	el = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741824 <= el {
		ay = cm
		az = bn
		goto ar
	}
	cn = cm
	em = el
	en = bn
	goto aq
ap:
	if ax < 3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hv = m.G1
	hw = m.G25
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+98363, b)
	a = m.M
	goto ax
bJ:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eg == 2 {
		goto bT
	}
	ax = eg
	goto ap
bV:
	cl = 0
	eh = 6035
	if ax < cl {
		cA = eh
		cB = cl
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	ei = m.G1
	if ax == 1 {
		goto bW
	}
	ej = 24710
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei + ej
	hz = m.G25
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ei+49421, b+16)
	a = m.M
	cA = eh
	cB = cl
	goto F
bW:
	ej = 98896
	goto bX
bS:
	aA = m.T0[co].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aA == 0 {
		fz = 1
		goto au
	}
	es = 0
	hD = m.T0[co].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hE = Fn561(m, hD)
	a = m.M
	if !(es <= hE) {
		et = 0
		ai = aA
		bw = d
		bx = e
		by = et
		bz = f
		bA = A
		bB = 6035
		bC = es
		bD = c
		bE = et
		bF = n
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		p = aA
		i = A
		goto p
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		p = aA
		i = A
		goto p
	}
	ew = aA
	ex = n
	ey = A
	goto as
G:
	aL = p
	aM = c
	aN = 6038
	aO = e
	aP = i
	goto o
bM:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bY
	}
	hH = m.G11
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, eB, hI)
	a = m.M
	if hJ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eC = Fn415(m, cp)
	a = m.M
	if eC == 0 {
		goto G
	}
	q = eC
	goto at
bN:
	hN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hO = m.G43
	if hN == hO {
		goto bZ
	}
	aD = q
	ad = 0
	eH = b + 116
	eI = -2147483646
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	r = Fn404(m, aD, eH, eI)
	a = m.M
	if ad == 0 {
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eK
	if eK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto ay
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		goto az
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eO
	if eO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
az:
	if r == 0 {
		goto G
	}
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aA
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	eR = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[244])))
	cs = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[273])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hP, cs, hQ)
	a = m.M
	if aE == 0 {
		goto b1
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eS {
		o = aE
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eS + 1
	o = aE
aB:
	eV = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[244])))
	ct = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[274])))
	hV = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hU, ct, hV)
	a = m.M
	if aF == 0 {
		goto b2
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		s = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW + 1
	s = aF
aC:
	eZ = 6041
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[271])))
	h1 = m.G5
	aG = m.Env.PyNumber_Power(m, h0, x, h1)
	a = m.M
	if aG == 0 {
		bG = d
		L = s
		bH = e
		bI = f
		bJ = i
		bK = eZ
		as = o
		bL = c
		bM = r
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h3 = m.G43
	if h2 == h3 {
		goto b3
	}
	ae = 0
	aH = s
	e4 = b + 116
	e5 = -2147483646
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	aI = Fn404(m, aH, e4, e5)
	a = m.M
	if ae == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e6 {
		goto I
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e7
	if e7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	e8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e8 {
		goto aD
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e9
	if e9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aD:
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto aE
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aE:
	if aI != 0 {
		goto b5
	}
	bG = d
	L = 0
	bH = e
	bI = f
	bJ = i
	bK = eZ
	as = o
	bL = c
	bM = r
	goto k
bZ:
	cq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eD + 1
b6:
	eE = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eE {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eE + 1
b7:
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto aF
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eG
	if eG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aF:
	aD = cq
	ad = cr
	eH = b + 112
	eI = 3
	goto b0
J:
	aL = r
	aM = c
	aN = 6041
	aO = e
	aP = i
	goto o
b1:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto b8
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, eT, hS)
	a = m.M
	if hT == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	eU = Fn415(m, cs)
	a = m.M
	if eU == 0 {
		goto J
	}
	o = eU
	goto aB
aG:
	bG = d
	L = 0
	bH = e
	bI = f
	bJ = i
	bK = 6041
	as = o
	bL = c
	bM = r
	goto k
b2:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto b9
	}
	hW = m.G11
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, eX, hX)
	a = m.M
	if hY == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eY = Fn415(m, ct)
	a = m.M
	if eY == 0 {
		goto aG
	}
	s = eY
	goto aC
b3:
	cu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e0 + 1
ca:
	e1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = e1 + 1
cb:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto aH
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	ae = cv
	aH = cu
	e4 = b + 112
	e5 = 3
	goto b4
b5:
	h4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h5 = m.G43
	if h4 == h5 {
		goto cc
	}
	af = 0
	fg = b + 116
	fh = -2147483646
	aJ = o
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h7
	aK = Fn404(m, aJ, fg, fh)
	a = m.M
	if af == 0 {
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto K
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fk {
		goto aI
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aI:
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aJ:
	if aK == 0 {
		goto J
	}
	fo = 0
	fp = 6041
	l = Fn399(m, i, x, fo)
	a = m.M
	if l != 0 {
		goto ce
	}
	aj = r
	ak = d
	al = aK
	am = e
	an = f
	ao = fp
	ap = fo
	aq = i
	ar = c
	goto u
cc:
	cw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fc + 1
cf:
	fd = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fd {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fd + 1
cg:
	fe = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aK:
	af = cx
	fg = b + 112
	fh = 3
	aJ = cw
	goto cd
ce:
	fq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h8 = m.G36
	h9 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[276])))
	if fq != h8 {
		goto ch
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cy&1 == 0 {
		goto ci
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fr {
		bo = ag
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr + 1
	bo = ag
aL:
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		goto aM
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fx
	if fx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	bp = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bp != 0 {
		goto cj
	}
	fy = 0
	ai = bo
	bw = d
	bx = e
	by = aK
	bz = f
	bA = fy
	bB = 6041
	bC = i
	bD = c
	bE = r
	bF = fy
	goto l
e:
	if ah != 0 {
		bo = ah
		goto aL
	}
	aj = r
	ak = d
	al = aK
	am = e
	an = f
	ao = fp
	ap = l
	aq = i
	ar = c
	goto u
ck:
	fu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fs != 0 {
		goto cl
	}
	fv = fu
cm:
	ij = m.Env.PyLong_FromLong(m, fv+3)
	a = m.M
	ah = ij
	goto e
ch:
	ig = m.G35
	if fq != ig {
		goto cn
	}
	iB = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ih = m.Env.PyFloat_FromDouble(m, base.F64_add(iB, float64(3)))
	a = m.M
	ah = ih
	goto e
ci:
	fs = cy & 2
	ft = int32(uint32(cy) >> 3)
	if ft == 1 {
		goto ck
	}
	if ft != 2 {
		goto co
	}
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	iy = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	gy = ix<<30 | iy
	if fs != 0 {
		goto cp
	}
	gz = gy
cq:
	ia = m.Env.PyLong_FromLongLong(m, gz+3)
	a = m.M
	ah = ia
	goto e
co:
	ib = m.G36
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+48))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.T0[id].(func(*base.Module, int32, int32) int32)(m, l, ag)
	a = m.M
	ah = ie
	goto e
cp:
	gz = 0 - gy
	goto cq
cn:
	ii = m.Env.PyNumber_Add(m, l, ag)
	a = m.M
	ah = ii
	goto e
cl:
	fv = 0 - fu
	goto cm
cj:
	*(*int32)(unsafe.Add(a, uint32(bp)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = aK
	a8 = r
	a9 = d
	ba = c
	bb = e
	bc = f
	bd = i
	be = bp
	goto V
bP:
	fD = 98896
	goto bQ
a0:
	bG = a1
	L = 0
	bH = a2
	bI = a3
	bJ = a6
	bK = a4
	as = a5
	bL = a7
	bM = a0
	goto k
}
func Fn3223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, fc, b, c, fd, fe, bB, aS, ff, fg, fh, fi, bC, aT, fj, bD int32
	var fk, fl, o, aU, bE, fm, fn, fo, fp, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, fq, bN, aV, fr, bO, fs, ft, C, bP, bQ, fu, fv, bR, aW, fw int32
	var bS, fx, fy, v, aX, bT, ar, bU, fz, bV, bW, ab, fA, fB, bX, bY int32
	var bZ, b0, D, b1, fC, ac, fD, fE, fF, fG, fH, r, b2, b3, b4, b5 int32
	var fI, fJ, aY, b6, fK, fL, fM, fN, b7, ad, b8, b9, ca, cb, aZ, as int32
	var fO, fP, s, cc, cd, fQ, fR, fS, fT, ce, cf, cg, ch, ci, cj, fU int32
	var ck, a0, fV, cl, fW, fX, fY, fZ, cm, cn, f0, co, f1, f2, f3, cp int32
	var a1, f4, cq, f5, f6, E, cr, cs, f7, ct, cu, f8, a2, f9, ae, cv int32
	var cw, ga, gb, gc, cx, w, gd, cy, ge, cz, gf, gg, t, a3, cA, cB int32
	var gh, gi, at, au, cC, cD, cE, cF, cG, N, af, cH, cI, F, cJ, cK int32
	var cL, cM, cN, cO, gj, cP, a4, gk, cQ, gl, gm, cR, cS, cT, cU, O int32
	var cV, a5, gn, gp, p, cW, cX, cY, cZ, c0, gq, gr, a6, c1, a7, c2 int32
	var c3, c4, a8, gs, c5, a9, gt, c6, gu, gv, f, gw, gx, ag, c7, av int32
	var c8, gy, c9, gz, gA, gB, ba, aw, da, db, dc, dd, gC, bb, G, gD int32
	var de, bc, df, bd, dg, gE, ax, ay, az, gF, dh, be, di, dj, H, I int32
	var J, gG, dk, bf, gH, dl, gI, aA, dm, dn, gJ, g, do, dp, gK, gL int32
	var gM, ah, dq, bg, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, gN, dE, bh, gO, dF, gP, gQ, gR, gS, dG, dH, dI, dJ, dK, P int32
	var Q, gT, dL, bi, gU, dM, gV, gW, u, dN, gX, gY, gZ, dO, ai, dP int32
	var dQ, dR, dS, dT, bj, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, dU int32
	var ha, hb, dV, aB, h, aC, bk, R, S, z, bl, dW, T, dX, U, dY int32
	var x, d, dZ, hc, bm, hd, aj, d0, d1, he, hf, hg, d2, y, hh, d3 int32
	var hi, d4, hj, hk, e, d5, d6, hl, hm, hn, ho, d7, hp, d8, bn, d9 int32
	var bo, bp, ea, eb, bq, ec, hq, ak, ed, br, bs, ee, hr, ef, bt, V int32
	var hs, ht, hu, aD, bu, eg, bv, eh, hv, ei, bw, ej, hw, ek, al, bx int32
	var hx, aE, el, em, hy, hz, aF, en, eo, ep, eq, er, es, W, by, et int32
	var bz, hA, eu, hB, hC, q, ev, hD, hE, hF, hG, ew, ex, ey, ez, eA int32
	var X, eB, bA, hH, hI, aG, eC, eD, eE, eF, eG, Y, aH, aI, hJ, hK int32
	var aJ, eH, eI, eJ, eK, eL, eM, aK, hL, aL, eN, hM, hN, eO, eP, Z int32
	var aa, am, an, ao, eQ, aM, eR, eS, eT, eU, eV, eW, eX, eY, aN, aO int32
	var K, L, i, j, k, l, aP, eZ, e0, ap, A, aq, B, aQ, e1, e2 int32
	var e3, e4, aR, e5, e6, e7, e8, hO, e9, hP, fa int32
	var fb int64
	_, _, _, _ = fA, fP, hz, hK
	n = 0
	fc = m.G0
	b = fc - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fd {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
		fa = n
	}
aF:
	m.G0 = b + 48
	return fa
K:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fa = hP
	goto aF
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	goto K
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aQ == 0 {
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto l
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e3 {
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	if e4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aR == 0 {
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto n
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e7 {
		goto o
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e8
	if e8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	hO = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if hO == 0 {
		goto b
	}
	e9 = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, e9+62310, aq, e9+1449)
	a = m.M
	goto b
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aP == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	ap = i
	A = j
	aq = l
	B = k
	goto e
c:
	i = l1
	j = 0
	k = K
	l = L
	goto a
i:
	ap = l1
	A = aN
	aq = aO
	B = 0
	goto e
L:
	eY = 0
	i = l1
	j = eY
	k = eY
	l = 104
	goto a
M:
	i = l1
	j = 0
	k = eX
	l = 106
	goto a
N:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bk
	if aM == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if S == 0 {
		i = h
		j = am
		k = an
		l = ao
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eV {
		i = h
		j = am
		k = an
		l = ao
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eW
	if eW != 0 {
		i = h
		j = am
		k = an
		l = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = h
	j = am
	k = an
	l = ao
	goto a
d:
	am = 0
	an = Z
	ao = aa
	goto N
O:
	Z = 0
	aa = 113
	goto d
aG:
	hL = m.G31
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < eN {
		goto aH
	}
	hM = m.G31
	*(*int32)(unsafe.Add(a, uint32(hM))) = eN + 1
aH:
	hN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hN
	if aL == 0 {
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto b
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eP
	if eP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto b
s:
	z = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	if z != 0 {
		goto aI
	}
	dW = 0
	x = dW
	d = dW
t:
	dZ = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[277])))
	bm = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[278])))
	hd = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bm, hd)
	a = m.M
	if aj == 0 {
		goto aJ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d0 {
		y = aj
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0 + 1
	y = aj
P:
	hh = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[279])))
	hi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if d4 == 0 {
		goto aK
	}
	hj = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, y, d3)
	a = m.M
	e = hj
aL:
	if e != 0 {
		goto aM
	}
	Z = y
	aa = 113
	goto d
Q:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	Fn2999(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn2999(m, Q)
	a = m.M
	Fn2999(m, Q)
	a = m.M
	Fn3225(m, P, b+8, b+4, b)
	a = m.M
	Fn3215(m, P, b+20, b+16, b+12)
	a = m.M
	gT = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[280])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dM == Q {
		goto aN
	}
	gV = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, bi, dL)
	a = m.M
	u = gV
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	if u == 0 {
		goto R
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dN + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	gX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gX
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[281])))
	dO = 0
	ai = m.Env.PyObject_VectorcallMethod(m, gZ, b+40, int32(-2147483646), dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn2999(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto S
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dR
	if ai == dR {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dS {
		goto T
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dT
	if dT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
T:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn3226(m, P, g0, g1, g2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3061(m, P, g3, g4, g5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	dV = 110
aQ:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	h = P
	aC = dV
	bk = dI
	R = dJ
	S = dK
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	do = 112
	if g == 0 {
		h = l1
		aC = do
		bk = H
		R = I
		S = J
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dp + 1
aR:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	ah = m.Env.PyObject_VectorcallMethod(m, gM, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if dq < 1073741824 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
u:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	if ah == du {
		h = l1
		aC = do
		bk = H
		R = I
		S = J
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto V
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	if I == dx {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	gN = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[282])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if dF == 0 {
		goto aT
	}
	gP = m.G31
	gQ = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, bh, dE, gP)
	a = m.M
	dG = gQ
aU:
	dH = 0
	if dH <= dG {
		goto aG
	}
	i = l1
	j = 0
	k = dH
	l = 124
	goto a
aV:
	gJ = m.Env.PyObject_GetAttr(m, bf, dk)
	a = m.M
	g = gJ
	goto U
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto K
W:
	gG = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[280])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dl == 0 {
		goto aV
	}
	gI = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, bf, dk)
	a = m.M
	g = gI
	goto U
X:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto Y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bK != 0 {
		goto Z
	}
	fq = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[280])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bO == 0 {
		goto aX
	}
	fs = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, aV, bN)
	a = m.M
	C = fs
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	if C != 0 {
		goto aZ
	}
	ap = l1
	A = 0
	aq = bE
	B = aU
	goto e
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		H = bH
		I = bI
		J = bJ
		goto W
	}
	dI = bH
	dJ = bI
	dK = bJ
	goto Q
aD:
	fe = m.G5
	if l2 == fe {
		goto a0
	}
	bB = 90
	aS = 0
	if l2 == aS {
		K = aS
		L = bB
		goto c
	}
	ff = m.G1
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	m.Env.PyErr_SetString(m, fh, ff+64609)
	a = m.M
	K = aS
	L = bB
	goto c
a0:
	fi = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[282])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bD == 0 {
		goto a1
	}
	fk = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, aT, bC)
	a = m.M
	o = fk
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	aU = 0
	bE = 98
	if o != 0 {
		goto a3
	}
	ap = l1
	A = 0
	aq = bE
	B = aU
	goto e
a1:
	fl = m.Env.PyObject_GetAttr(m, aT, bC)
	a = m.M
	o = fl
	goto a2
a3:
	fm = m.G31
	if o == fm {
		goto aa
	}
	fn = m.G30
	if o == fn {
		goto aa
	}
	fo = m.G5
	if o != fo {
		goto a4
	}
aa:
	fp = m.G31
	bK = base.B2i32(o == fp)
	goto X
a4:
	bF = 0
	bG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bF <= bG {
		bK = bG
		goto X
	}
	i = l1
	j = 0
	k = bF
	l = 98
	goto a
Z:
	f3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[280])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cq == 0 {
		goto a5
	}
	f5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, a1, cp)
	a = m.M
	E = f5
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	if E != 0 {
		goto a7
	}
	ap = l1
	A = 0
	aq = 103
	B = aU
	goto e
aX:
	ft = m.Env.PyObject_GetAttr(m, aV, bN)
	a = m.M
	C = ft
	goto aY
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fu = m.G5
	if C == fu {
		goto ac
	}
	fv = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[280])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if bS == 0 {
		goto a8
	}
	fx = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aW, bR)
	a = m.M
	v = fx
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	aX = 99
	if v != 0 {
		goto ba
	}
	aN = 0
	aO = aX
	goto i
ac:
	fU = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[282])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if cl == 0 {
		goto bb
	}
	fW = m.G31
	fX = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, a0, ck, fW)
	a = m.M
	cm = fX
bc:
	cn = 0
	if cn <= cm {
		goto bd
	}
	i = l1
	j = 0
	k = cn
	l = 100
	goto a
a8:
	fy = m.Env.PyObject_GetAttr(m, aW, bR)
	a = m.M
	v = fy
	goto a9
ba:
	bT = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[283])))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[284])))
	if bU < 1 {
		goto ad
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if fz != 16 {
		goto ad
	}
	bV = m.G1
	bW = bU + -1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[284]))) = bW
	ab = *(*int32)(unsafe.Add(a, uint32(bV+797476+bW<<2)+1464))
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = fb
	*(*int64)(unsafe.Add(a, uint32(ab))) = fb
	fA = m.Env.PyObject_Init(m, ab, ar)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	D = ab
be:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = v
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b1 + 1
bf:
	fC = m.G2
	ac = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[285])))
	fE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[286])))
	fF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[287])))
	fG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[288])))
	fH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[289])))
	r = Fn3207(m, fD, fC+1683, fE, D, fF, fG, fH)
	a = m.M
	if r == 0 {
		ad = D
		goto z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto ae
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		goto af
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+60)))
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(fJ)
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	if fI == aY {
		goto bg
	}
	b6 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[290])))
	fL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fM = m.G25
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fL == fK {
		goto bh
	}
	b7 = 51657
bi:
	m.Env.PyErr_SetString(m, fN, b6+b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aN = aY
	aO = aX
	goto i
bg:
	as = 0
	fO = m.G5
	fP = Fn3052(m, r, fO, b+40, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(r)+60)) = uint8(as)
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if s == as {
		aN = as
		aO = aX
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto ag
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fQ = m.G31
	if s == fQ {
		goto ah
	}
	fR = m.G30
	if s == fR {
		goto ah
	}
	fS = m.G5
	if s != fS {
		goto bj
	}
ah:
	fT = m.G31
	cg = base.B2i32(s == fT)
bk:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	if cg == cj {
		goto Z
	}
	goto ac
z:
	b8 = 99
	b9 = m.G1
	Fn3033(m, b9+28767, b8, b9+1449)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto aj
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	i = l1
	j = aZ
	k = aZ
	l = b8
	goto a
ad:
	fB = *(*int32)(unsafe.Add(a, uint32(ar)+152))
	bX = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ar, 0)
	a = m.M
	if bX != 0 {
		D = bX
		goto be
	}
	bY = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < bZ {
		ad = bY
		goto z
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ + 1
	ad = b0
	goto z
bh:
	b7 = 51685
	goto bi
bj:
	ce = 0
	cf = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ce <= cf {
		cg = cf
		goto bk
	}
	i = l1
	j = 0
	k = ce
	l = 99
	goto a
bb:
	fY = m.G31
	fZ = m.Env.PyObject_SetAttr(m, a0, ck, fY)
	a = m.M
	cm = fZ
	goto bc
bd:
	f0 = m.G31
	co = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < co {
		goto bl
	}
	f1 = m.G31
	*(*int32)(unsafe.Add(a, uint32(f1))) = co + 1
bl:
	f2 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f2
	goto b
a5:
	f6 = m.Env.PyObject_GetAttr(m, a1, cp)
	a = m.M
	E = f6
	goto a6
a7:
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cr {
		goto ak
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	f7 = m.G5
	if E != f7 {
		goto bm
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct
	cu = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[277])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[291])))
	f9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f8, a2, f9)
	a = m.M
	if ae == ct {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		w = ae
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	w = ae
al:
	gd = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[292])))
	ge = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cz == 0 {
		goto bo
	}
	gf = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, w, cy)
	a = m.M
	t = gf
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	a3 = 104
	if t == 0 {
		K = w
		L = a3
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	gh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gi = m.G43
	if gh == gi {
		goto bq
	}
	cG = b + 44
	N = 0
	af = t
	cH = -2147483648
br:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	F = Fn3032(m, af, cG, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if N == cI {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cJ {
		goto A
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cK
	if cK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cO
	if F == cO {
		K = cL
		L = a3
		goto c
	}
	gj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[280])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cQ == 0 {
		goto bs
	}
	gl = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, a4, cP, F)
	a = m.M
	cR = gl
bt:
	cS = 0
	if cR < cS {
		K = cS
		L = a3
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
bm:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cV + 1
bu:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	p = m.Env.PyObject_VectorcallMethod(m, gp, b+40, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	cY = 105
	if p == 0 {
		K = a5
		L = cY
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ + 1
bv:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	a6 = m.Env.PyObject_VectorcallMethod(m, gr, b+40, int32(-2147483647), c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c1 < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
B:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	if a6 == a8 {
		K = a8
		L = cY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	gs = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[280])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if c6 == 0 {
		goto bx
	}
	gu = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, a9, c5)
	a = m.M
	f = gu
by:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	if f != 0 {
		goto bz
	}
	aN = 0
	aO = 106
	goto i
bn:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto bA
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cw, gb)
	a = m.M
	if gc == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cx = Fn3040(m, a2)
	a = m.M
	if cx == 0 {
		goto L
	}
	w = cx
	goto al
bo:
	gg = m.Env.PyObject_GetAttr(m, w, cy)
	a = m.M
	t = gg
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cC {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cC + 1
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cD + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto aq
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	cG = b + 40
	N = at
	af = au
	cH = 1
	goto br
bs:
	gm = m.Env.PyObject_SetAttr(m, a4, cP, F)
	a = m.M
	cR = gm
	goto bt
bw:
	a7 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c3 = a7
bE:
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bD:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2
	goto bE
bx:
	gv = m.Env.PyObject_GetAttr(m, a9, c5)
	a = m.M
	f = gv
	goto by
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gx = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gw != gx {
		goto bF
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c7 <= av {
		goto ar
	}
	if av <= c7>>1 {
		goto ar
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c8 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av + 1
	gy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(gy+av<<2))) = ag
j:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto as
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = gC
bH:
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	if G == 0 {
		goto bI
	}
	gD = m.G5
	if G != gD {
		goto bJ
	}
bI:
	de = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if de != 0 {
		bb = de
		goto bH
	}
	bc = 0
	ax = bc
	ay = bc
	az = bc
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dh = Fn3212(m, l0, gF, b+36)
	a = m.M
	if dh == 1 {
		goto aW
	}
	if dh != 0 {
		dI = ax
		dJ = ay
		dK = az
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	H = ax
	I = ay
	J = az
	goto W
bF:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ba = 0
	aw = m.Env.PyObject_VectorcallMethod(m, gB, b+40, int32(-2147483646), ba)
	a = m.M
	if aw == ba {
		eX = ba
		goto M
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = db
	if db != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto j
ar:
	c9 = 0
	gz = m.Env.PyList_Append(m, f, ag)
	a = m.M
	if c9 <= gz {
		goto j
	}
	eX = c9
	goto M
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = df + 1
bL:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg + 1
bM:
	gE = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	ax = G
	ay = bd
	az = gE
	goto bK
aS:
	bg = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ds = bg
bO:
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr
	goto bO
aT:
	gR = m.G31
	gS = m.Env.PyObject_SetAttr(m, bh, dE, gR)
	a = m.M
	dG = gS
	goto aU
aN:
	gW = m.Env.PyObject_GetAttr(m, bi, dL)
	a = m.M
	u = gW
	goto aO
R:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn3226(m, P, g6, g7, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2999(m, g9)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dU
	ha = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2999(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dU
	hb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2999(m, hb)
	a = m.M
	dV = 112
	goto aQ
aI:
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dX {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dX + 1
bP:
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if U == 0 {
		x = 0
		d = T
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		x = U
		d = T
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dY + 1
	x = U
	d = T
	goto t
aJ:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bQ
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, d1, hf)
	a = m.M
	if hg == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	d2 = Fn3040(m, bm)
	a = m.M
	if d2 == 0 {
		goto O
	}
	y = d2
	goto P
aK:
	hk = m.Env.PyObject_GetAttr(m, y, d3)
	a = m.M
	e = hk
	goto aL
aM:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto au
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	if d == e {
		aE = 1
		goto C
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto D
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hn&64 == 0 {
		goto D
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ho)+84))
	if -1 < d7 {
		goto av
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hp&64 == 0 {
		goto av
	}
	d8 = 1
	if d == e {
		ak = d8
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bn == 0 {
		goto bR
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if 1 <= d9 {
		goto bS
	}
	ed = 0
bT:
	aE = ed
C:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if z == 0 {
		goto ax
	}
	hy = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if hy == x {
		goto ax
	}
	hz = m.Env.PyException_SetTraceback(m, z, x)
	a = m.M
ax:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = z
	if aF == 0 {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	if d == 0 {
		goto F
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ep {
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eq
	if eq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if x == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	if aE == W {
		Z = W
		aa = aC
		goto d
	}
	by = m.G1
	Fn3033(m, by+62259, aC, by+1449)
	a = m.M
	Fn3215(m, h, b+24, b+28, b+32)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[282])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eu == 0 {
		goto bU
	}
	hB = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, bz, et)
	a = m.M
	q = hB
bV:
	ev = 119
	if q == 0 {
		Z = W
		aa = ev
		goto d
	}
	hD = m.G31
	if q == hD {
		goto ay
	}
	hE = m.G30
	if q == hE {
		goto ay
	}
	hF = m.G5
	if q != hF {
		goto bW
	}
ay:
	hG = m.G31
	ey = base.B2i32(q == hG)
bX:
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	if ey != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eB + 1
bY:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	aG = m.Env.PyObject_VectorcallMethod(m, hI, b+40, int32(-2147483647), bA)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		goto aA
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eD
	if eD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	if aG != 0 {
		goto bZ
	}
	Z = bA
	aa = 120
	goto d
D:
	hx = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aE = hx
	goto C
av:
	if d7&67108864 == 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= br {
		goto b0
	}
	bx = 0
aB:
	aE = bx
	goto C
f:
	ed = ak
	goto bT
bR:
	bq = d
b1:
	if bq == 0 {
		goto b2
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if ec != e {
		bq = ec
		goto b1
	}
	ak = d8
	goto f
bS:
	bo = bn + 16
	bp = d9 + -1
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(bo)))
	eb = base.B2i32(ea == e)
	if ea == e {
		ak = eb
		goto f
	}
	if bp != 0 {
		bo = bo + 4
		bp = bp + -1
		goto b3
	}
	ak = eb
	goto f
b2:
	hq = m.G14
	ak = base.B2i32(e == hq)
	goto f
b0:
	bs = e + 16
	ee = br
b4:
	hr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if d == hr {
		goto b5
	}
	ef = ee + -1
	if ef != 0 {
		bs = bs + 4
		ee = ef
		goto b4
	}
	bt = 0
b6:
	V = *(*int32)(unsafe.Add(a, uint32(e+16+bt<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+84))
	if -1 < ht {
		goto g
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hu&64 == 0 {
		goto g
	}
	aD = 1
	if d == V {
		al = aD
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bu == 0 {
		goto b7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if eg < 1 {
		goto g
	}
	bv = bu + 16
	eh = eg
b8:
	hv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if hv == V {
		al = aD
		goto h
	}
	ei = eh + -1
	if ei == 0 {
		goto g
	}
	bv = bv + 4
	eh = ei
	goto b8
b5:
	bx = 1
	goto aB
h:
	bx = al
	goto aB
b9:
	al = 0
	goto h
g:
	ek = bt + 1
	if ek != br {
		bt = ek
		goto b6
	}
	goto b9
b7:
	bw = d
ca:
	if bw == 0 {
		goto cb
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ej != V {
		bw = ej
		goto ca
	}
	al = aD
	goto h
cb:
	hw = m.G14
	if V == hw {
		al = aD
		goto h
	}
	goto g
bU:
	hC = m.Env.PyObject_GetAttr(m, bz, et)
	a = m.M
	q = hC
	goto bV
bW:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ex < ew {
		am = q
		an = ew
		ao = ev
		goto N
	}
	ey = ex
	goto bX
k:
	eG = m.Env.PyThreadState_Get(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aI == 0 {
		goto aC
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if hJ == Y {
		goto aC
	}
	hK = m.Env.PyException_SetTraceback(m, aI, Y)
	a = m.M
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(eG)+88))
	*(*int32)(unsafe.Add(a, uint32(eG)+88)) = aI
	if aJ == 0 {
		goto H
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto H
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	if aH == 0 {
		goto I
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto I
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
I:
	if Y == 0 {
		goto J
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	Z = aK
	aa = 121
	goto d
bZ:
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eE {
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eF
	if eF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto k
}
func Fn5347(m *base.Module, l0 int32) int32 {
	a := m.M
	var ep, c, eq, a5, er, es, et, a6, a7, an, aA, a8, a9, ba, bb, bc int32
	var bd, aB, eu, ev, ew, ex, aC, be, aD, bf, ey, bg, aE, ez, bh, eA int32
	var bi, bj, bk, bl, bm, bn, bo, aF, k, R, bp, bq, aG, eB, eC, K int32
	var ao, C, eD, eE, br, bs, eF, bt, bu, aH, S, eG, eH, aI, ap, aJ int32
	var aK, aq, ar, aL, aM, as, aN, eI, bv, bw, at, eJ, au, bx, by, eK int32
	var bz, bA, aO, av, bB, bC, bD, aP, aQ, bE, bF, bG, bH, bI, aR, aS int32
	var eL, eM, eN, bJ, aw, eO, bK, eP, bL, eQ, bM, T, bN, bO, bP, bQ int32
	var eR, eS, bR, eT, eU, eV, eW, aT, eX, eY, eZ, e0, aU, e1, e2, bS int32
	var e3, e4, e5, bT, e6, bU, bV, e7, e8, e9, fa, L, bW, bX, fb, fc int32
	var fd, bY, bZ, aV, fe, ff, fg, b, fh, fi, b0, b1, b2, fj, fk, b3 int32
	var aW, ax, l, aX, b4, fl, fm, fn, U, fo, fp, fq, fr, n, fs, V int32
	var ft, fu, fv, b5, fw, fx, b6, b7, b8, b9, aY, W, fy, fz, fA, fB int32
	var N, fC, ca, fD, fE, D, cb, cc, fF, fG, fH, cd, fI, fJ, ce, cf int32
	var cg, ch, aZ, X, fK, fL, fM, fN, O, fO, ci, fP, fQ, E, cj, ck int32
	var fR, fS, fT, cl, fU, fV, cm, cn, co, cp, a0, Y, fW, fX, fY, fZ int32
	var P, f0, cq, f1, f2, F, cr, cs, f3, f4, f5, ct, f6, f7, cu, cv int32
	var cw, cx, cy, Z, f8, f9, ga, gb, o, gc, gd, ge, gf, cz, gg, gh int32
	var cA, cB, cC, cD, cE, aa, gi, gj, gk, gl, p, gm, gn, gp, gq, cF int32
	var gr, gs, cG, cH, cI, cJ, cK, ab, gt, gu, gv, gw, q, gx, gy, gz int32
	var gA, cL, gB, gC, cM, cN, cO, cP, cQ, ac, gD, gE, gF, gG, r, gH int32
	var gI, gJ, gK, cR, gL, gM, cS, cT, cU, cV, cW, ad, gN, gO, gP, gQ int32
	var s, gR, gS, gT, gU, cX, gV, gW, cY, cZ, c0, c1, c2, ae, gX, gY int32
	var gZ, g0, t, g1, g2, g3, g4, c3, g5, g6, c4, c5, c6, c7, c8, af int32
	var g7, g8, g9, ha, u, hb, hc, hd, he, c9, hf, hg, da, db, dc, dd int32
	var de, ag, hh, hi, hj, hk, v, hl, hm, hn, ho, df, hp, hq, dg, dh int32
	var di, dj, dk, ah, hr, hs, ht, hu, w, hv, hw, hx, hy, dl, hz, hA int32
	var dm, dn, do, dp, dq, ai, hB, hC, hD, hE, x, hF, hG, hH, hI, dr int32
	var hJ, hK, ds, dt, du, dv, dw, aj, hL, hM, hN, hO, y, hP, hQ, hR int32
	var hS, dx, hT, hU, dy, dz, dA, dB, dC, ak, hV, hW, hX, hY, z, hZ int32
	var h0, h1, h2, dD, h3, h4, dE, dF, dG, dH, dI, al, h5, h6, h7, h8 int32
	var A, h9, ia, ib, ic, dJ, id, ie, dK, dL, dM, dN, dO, am, ig, ih int32
	var ii, ij, B, ik, il, im, in, dP, io, ip, dQ, dR, dS, dT, dU, dV int32
	var iq, ir, G, is, dW, dX, it, iu, iv, dY, dZ, d0, d1, Q, d2, d3 int32
	var iw, ix, iy, d4, d5, j, d6, d7, H, I, J, i, d, e, f, d8 int32
	var d9, ea, eb, ay, ec, ed, ee, iz, iA, iB, a1, a2, ef, eg, eh, ei int32
	var ej, g, h, iC, ek, iD, iE, a3, el, az, iF, em, en, iG, iH, iI int32
	var iJ, iK, iL, eo, a4 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ey, fs, fC, fO, f0, gc, gm, gx, gH, gR, g1, hb, hl, hv, hF, hP
	_, _, _, _ = hZ, h9, ik, is
	ep = m.G0
	c = ep - 256
	m.G0 = c
	eq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[297])))
	if a5 == 0 {
		goto P
	}
	if a5 != l0 {
		goto Q
	}
	a4 = 0
i:
	m.G0 = c + 256
	return a4
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6 + 1
R:
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[297]))) = l0
	an = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[298]))) = an
	aA = 0
	if an != 0 {
		goto S
	}
	g = aA
	h = 1
a:
	iC = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[297])))
	if ek == 0 {
		goto T
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[298])))
	if g^1|base.B2i32(iE == 0) != 0 {
		az = ek
		goto U
	}
	a3 = m.G1
	Fn5357(m, a3+48995, h, a3+1957)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[297])))
	if el == 0 {
		goto e
	}
	az = el
U:
	iF = m.G1
	*(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[297]))) = 0
	em = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < em {
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = en
	if en != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
e:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[297])))
	if iL != 0 {
		goto V
	}
	eo = -1
W:
	a4 = eo
	goto i
Q:
	er = m.G1
	es = m.G6
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetString(m, et, er+97000)
	a = m.M
	a4 = -1
	goto i
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
X:
	a9 = m.G1
	ba = m.Env.PyImport_AddModuleRef(m, a9+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[299]))) = ba
	if ba == 0 {
		g = aA
		h = 1
		goto a
	}
	bb = m.G1
	bc = m.Env.PyImport_AddModuleRef(m, bb+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[300]))) = bc
	if bc == 0 {
		g = aA
		h = 1
		goto a
	}
	bd = 0
	aB = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[297])))
	ev = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[299])))
	ew = m.Env.PyObject_SetAttrString(m, eu, aB+83040, ev)
	a = m.M
	if !(bd <= ew) {
		g = bd
		h = 1
		goto a
	}
	ex = m.G7
	aC = *(*int32)(unsafe.Add(a, uint32(ex)))
	if aC&-65536 == 51314688 {
		goto Y
	}
	be = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aC)>>(uint(be)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD + 49000
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD + 50801
	bf = c + 48
	ey = m.Env.PyOS_snprintf(m, bf, int32(200), aD+74492, c+be)
	a = m.M
	bg = 1
	aE = 0
	ez = m.Env.PyErr_WarnEx(m, aE, bf, bg)
	a = m.M
	if ez < aE {
		g = aE
		h = bg
		goto a
	}
Y:
	bh = 0
	eA = m.G1
	bi = m.Env.PyTuple_New(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[301]))) = bi
	if bi == 0 {
		g = bh
		h = 1
		goto a
	}
	bj = 0
	bk = m.G1
	bl = m.Env.PyBytes_FromStringAndSize(m, bk+98896, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[302]))) = bl
	if bl == 0 {
		g = bj
		h = 1
		goto a
	}
	bm = 0
	bn = m.G1
	bo = m.Env.PyUnicode_FromStringAndSize(m, bn+98896, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[303]))) = bo
	if bo == 0 {
		g = bm
		h = 1
		goto a
	}
	aF = 0
	k = m.Env.PyBytes_FromStringAndSize(m, aF, int32(1736))
	a = m.M
	if k == aF {
		g = aF
		h = 1
		goto a
	}
	R = k + 16
	bp = 0
	bq = bp
	aG = bp
Z:
	eB = m.G1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+389408+aG))))
	K = bq
	ao = eC | 65280
	C = aG + 1
aa:
	if ao&1 == 0 {
		goto ab
	}
	eD = m.G1
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD+389408+C))))
	*(*uint8)(unsafe.Add(a, uint32(R+K))) = uint8(eE)
	br = 1
	aq = K + br
	ar = C + br
ac:
	if 1736 <= uint32(aq) {
		goto ad
	}
	if ao&512 == 0 {
		bq = aq
		aG = ar
		goto Z
	}
	K = aq
	ao = int32(uint32(ao) >> 1)
	C = ar
	goto aa
ad:
	if ar != 1057 {
		goto ae
	}
	aL = 0
	aM = aL
	as = aL
	aN = aL
af:
	eI = m.G1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(eI+388992+as))))
	bw = 0
	at = m.Env.PyUnicode_DecodeUTF8(m, R+aM, bv, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	if at == bw {
		au = at
		goto j
	}
	if uint32(aN) < 14 {
		au = at
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	au = eJ
j:
	if au != 0 {
		goto ag
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	ej = 1
ah:
	g = 0
	h = ej
	goto a
ab:
	bs = C + 2
	eF = m.G1
	bt = eF + 389408 + C
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	aH = bu & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bt+1))))
	if bu <= -1 {
		goto ai
	}
	aI = bs
	ap = S
	aJ = aH
l:
	aK = ap + 3
	if aK == 0 {
		goto aj
	}
	base.MemoryCopy(m, R+K, R+(K-(aJ+ap))+-3, aK)
aj:
	aq = aK + K
	ar = aI
	goto ac
ai:
	if !(base.I32_extend8_s(S) < 0) {
		aI = bs
		ap = S & 31
		aJ = S<<2&384 + aH
		goto l
	}
	eG = m.G1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG+389408+C+2))))
	aI = C + 3
	ap = eH
	aJ = S<<7&16256 + aH
	goto l
m:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = eh
	h = ei
	goto a
ae:
	iz = m.G1
	iA = m.G6
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetString(m, iB, iz+73750)
	a = m.M
	a1 = 1
	a2 = 0
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		g = a2
		h = a1
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		g = a2
		h = a1
		goto a
	}
	eh = a2
	ei = a1
	goto m
ak:
	aO = bz
	av = -60
al:
	bB = m.G1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB+389344+av+60))))
	bD = m.Env.PyBytes_FromStringAndSize(m, R+aO, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB+814900+av+560))) = bD
	if bD != 0 {
		goto am
	}
	aP = 1
	aQ = 0
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		g = aQ
		h = aP
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF == 0 {
		eh = aQ
		ei = aP
		goto m
	}
	g = aQ
	h = aP
	goto a
ag:
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(eK+814900+as+160))) = au
	bz = aM + bv
	bA = aN + 1
	if bA != 85 {
		aM = bz
		as = as + 4
		aN = bA
		goto af
	}
	goto ak
an:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aR = 160
ao:
	aS = 1
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL+814900+aR)))
	eN = m.Env.PyObject_Hash(m, eM)
	a = m.M
	if eN == -1 {
		ej = aS
		goto ah
	}
	bJ = aR + 4
	if bJ != 560 {
		aR = bJ
		goto ao
	}
	aw = 0
	eO = m.G1
	bK = m.Env.PyLong_FromLong(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[304]))) = bK
	if bK == aw {
		g = aw
		h = aS
		goto a
	}
	eP = m.G1
	bL = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[305]))) = bL
	if bL == 0 {
		g = aw
		h = aS
		goto a
	}
	eQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	bM = 1
	T = m.Env.PyTuple_Pack(m, bM, c)
	a = m.M
	if T == 0 {
		goto ap
	}
	bN = m.G1
	bO = Fn5348(m, 0, bN+698880, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[306]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bP {
		bR = bO
		goto aq
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	if bQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[306])))
	bR = eS
aq:
	if bR != 0 {
		goto o
	}
ap:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto o
	}
	g = bM
	h = 1
	goto a
am:
	bG = av + 4
	if bG != 0 {
		aO = aO + bC
		av = bG
		goto al
	}
	goto an
o:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto d
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[307])))
	if eW == 0 {
		goto as
	}
	aT = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[297])))
	eY = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[308])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[309])))
	e0 = m.Env.PyObject_SetAttr(m, eX, eY, eZ)
	a = m.M
	if e0 < 0 {
		goto d
	}
as:
	aU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aU == 0 {
		goto d
	}
	e1 = m.G1
	e2 = m.Env.PyDict_GetItemString(m, aU, e1+49000)
	a = m.M
	if e2 != 0 {
		goto at
	}
	bS = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[297])))
	e4 = m.Env.PyDict_SetItemString(m, aU, bS+49000, e3)
	a = m.M
	if e4 < 0 {
		goto d
	}
at:
	e5 = Fn5349(m)
	a = m.M
	if e5 < 0 {
		goto d
	}
	bT = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	bU = 1
	bV = m.Env.PyTuple_FromArray(m, c+48, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[311]))) = bV
	if bV != 0 {
		goto au
	}
	g = bU
	h = 1
	goto a
d:
	ee = 1
	g = ee
	h = ee
	goto a
au:
	e7 = Fn5350(m)
	a = m.M
	if e7 < 0 {
		goto d
	}
	e8 = Fn5351(m)
	a = m.M
	if e8 < 0 {
		goto d
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[312])))
	L = Fn5352(m, fa)
	a = m.M
	if L == 0 {
		goto d
	}
	bW = 0
	bX = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[298])))
	fc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[312])))
	fd = m.Env.PyDict_SetItem(m, fb, fc, L)
	a = m.M
	if fd < bW {
		d6 = L
		d7 = bW
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	aV = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[313])))
	ff = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[314])))
	fg = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[315])))
	b = Fn5353(m, fe, ff, fg)
	a = m.M
	if b != 0 {
		goto av
	}
	g = 1
	h = 4
	goto a
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d8 {
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d9
	if d9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if e == 0 {
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto g
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ay = 1
	if f == 0 {
		g = ay
		h = d
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		g = ay
		h = d
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		g = ay
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = ay
	h = d
	goto a
f:
	i = H
	d = I
	e = J
	f = 0
	goto b
p:
	H = d6
	I = 1
	J = d7
	goto f
av:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fi = m.G9
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[311])))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[316])))
	if fh != fi {
		goto aw
	}
	fj = m.Env.PyDict_SetItem(m, b, b2, b1)
	a = m.M
	b3 = fj
ax:
	aW = 0
	if aW <= b3 {
		goto ay
	}
	H = b
	I = 13
	J = aW
	goto f
aw:
	fk = m.Env.PyObject_SetItem(m, b, b2, b1)
	a = m.M
	b3 = fk
	goto ax
ay:
	ax = 15
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		H = b
		I = ax
		J = aW
		goto f
	}
	aX = 0
	b4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[317])))
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[318])))
	fn = m.Env.PyDict_SetItem(m, l, fl, fm)
	a = m.M
	if !(aX <= fn) {
		i = b
		d = ax
		e = l
		f = aX
		goto b
	}
	U = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[319])))
	fp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[314])))
	fq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[298])))
	fr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[320])))
	n = Fn5354(m, U+698592, fo, fp, fq, fr)
	a = m.M
	if n == 0 {
		i = b
		d = ax
		e = l
		f = aX
		goto b
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = l
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
	if V == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fu = m.G9
	fv = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[321])))
	if ft != fu {
		goto az
	}
	fw = m.Env.PyDict_SetItem(m, b, b5, n)
	a = m.M
	b6 = fw
aA:
	b7 = 0
	if b7 <= b6 {
		goto aB
	}
	i = b
	d = ax
	e = b7
	f = n
	goto b
az:
	fx = m.Env.PyObject_SetItem(m, b, b5, n)
	a = m.M
	b6 = fx
	goto aA
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aY = 18
	W = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[322])))
	fz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[314])))
	fA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[298])))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[323])))
	N = Fn5354(m, W+698608, fy, fz, fA, fB)
	a = m.M
	if N == 0 {
		j = aY
		goto c
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[324])))
	D = Fn5355(m, fE, c+52, -2147483647)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if D == 0 {
		H = b
		I = aY
		J = ca
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fG = m.G9
	fH = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[325])))
	if fF != fG {
		goto aC
	}
	fI = m.Env.PyDict_SetItem(m, b, cd, D)
	a = m.M
	ce = fI
aD:
	cf = 0
	if ce < cf {
		i = b
		d = aY
		e = cf
		f = D
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	aZ = 22
	X = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[326])))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[314])))
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[298])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[327])))
	O = Fn5354(m, X+698624, fK, fL, fM, fN)
	a = m.M
	if O == 0 {
		j = aZ
		goto c
	}
	fO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = O
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ci
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[324])))
	E = Fn5355(m, fQ, c+52, -2147483647)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if E == 0 {
		H = b
		I = aZ
		J = ci
		goto f
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fS = m.G9
	fT = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[328])))
	if fR != fS {
		goto aE
	}
	fU = m.Env.PyDict_SetItem(m, b, cl, E)
	a = m.M
	cm = fU
aF:
	cn = 0
	if cm < cn {
		i = b
		d = aZ
		e = cn
		f = E
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	a0 = 26
	Y = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[329])))
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[298])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[330])))
	P = Fn5354(m, Y+698640, fW, fX, fY, fZ)
	a = m.M
	if P == 0 {
		j = a0
		goto c
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[324])))
	F = Fn5355(m, f2, c+52, -2147483647)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	if F == 0 {
		H = b
		I = a0
		J = cq
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f4 = m.G9
	f5 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[331])))
	if f3 != f4 {
		goto aG
	}
	f6 = m.Env.PyDict_SetItem(m, b, ct, F)
	a = m.M
	cu = f6
aH:
	cv = 0
	if cu < cv {
		i = b
		d = a0
		e = cv
		f = F
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	cy = 30
	Z = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[332])))
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[314])))
	ga = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	gb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[333])))
	o = Fn5354(m, Z+698656, f8, f9, ga, gb)
	a = m.M
	if o == 0 {
		j = cy
		goto c
	}
	gc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = m.G9
	gf = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[334])))
	if gd != ge {
		goto aI
	}
	gg = m.Env.PyDict_SetItem(m, b, cz, o)
	a = m.M
	cA = gg
aJ:
	cB = 0
	if cA < cB {
		i = b
		d = cy
		e = cB
		f = o
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cE = 53
	aa = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[335])))
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[314])))
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[298])))
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[336])))
	p = Fn5354(m, aa+698672, gi, gj, gk, gl)
	a = m.M
	if p == 0 {
		j = cE
		goto c
	}
	gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = m.G9
	gq = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[337])))
	if gn != gp {
		goto aK
	}
	gr = m.Env.PyDict_SetItem(m, b, cF, p)
	a = m.M
	cG = gr
aL:
	cH = 0
	if cG < cH {
		i = b
		d = cE
		e = cH
		f = p
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	cK = 56
	ab = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[338])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[314])))
	gv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[298])))
	gw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339])))
	q = Fn5354(m, ab+698688, gt, gu, gv, gw)
	a = m.M
	if q == 0 {
		j = cK
		goto c
	}
	gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gz = m.G9
	gA = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[340])))
	if gy != gz {
		goto aM
	}
	gB = m.Env.PyDict_SetItem(m, b, cL, q)
	a = m.M
	cM = gB
aN:
	cN = 0
	if cM < cN {
		i = b
		d = cK
		e = cN
		f = q
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	cQ = 59
	ac = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[341])))
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[314])))
	gF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[298])))
	gG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[342])))
	r = Fn5354(m, ac+698704, gD, gE, gF, gG)
	a = m.M
	if r == 0 {
		j = cQ
		goto c
	}
	gH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gJ = m.G9
	gK = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[343])))
	if gI != gJ {
		goto aO
	}
	gL = m.Env.PyDict_SetItem(m, b, cR, r)
	a = m.M
	cS = gL
aP:
	cT = 0
	if cS < cT {
		i = b
		d = cQ
		e = cT
		f = r
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	cW = 62
	ad = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[344])))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[314])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[345])))
	s = Fn5354(m, ad+698720, gN, gO, gP, gQ)
	a = m.M
	if s == 0 {
		j = cW
		goto c
	}
	gR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gT = m.G9
	gU = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[346])))
	if gS != gT {
		goto aQ
	}
	gV = m.Env.PyDict_SetItem(m, b, cX, s)
	a = m.M
	cY = gV
aR:
	cZ = 0
	if cY < cZ {
		i = b
		d = cW
		e = cZ
		f = s
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	c2 = 65
	ae = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[347])))
	gY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[314])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[298])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[348])))
	t = Fn5354(m, ae+698736, gX, gY, gZ, g0)
	a = m.M
	if t == 0 {
		j = c2
		goto c
	}
	g1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g3 = m.G9
	g4 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[349])))
	if g2 != g3 {
		goto aS
	}
	g5 = m.Env.PyDict_SetItem(m, b, c3, t)
	a = m.M
	c4 = g5
aT:
	c5 = 0
	if c4 < c5 {
		i = b
		d = c2
		e = c5
		f = t
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	c8 = 70
	af = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[350])))
	g8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[314])))
	g9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[298])))
	ha = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[351])))
	u = Fn5354(m, af+698752, g7, g8, g9, ha)
	a = m.M
	if u == 0 {
		j = c8
		goto c
	}
	hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hd = m.G9
	he = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[352])))
	if hc != hd {
		goto aU
	}
	hf = m.Env.PyDict_SetItem(m, b, c9, u)
	a = m.M
	da = hf
aV:
	db = 0
	if da < db {
		i = b
		d = c8
		e = db
		f = u
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	de = 73
	ag = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[353])))
	hi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[314])))
	hj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[298])))
	hk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[354])))
	v = Fn5354(m, ag+698768, hh, hi, hj, hk)
	a = m.M
	if v == 0 {
		j = de
		goto c
	}
	hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hn = m.G9
	ho = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[355])))
	if hm != hn {
		goto aW
	}
	hp = m.Env.PyDict_SetItem(m, b, df, v)
	a = m.M
	dg = hp
aX:
	dh = 0
	if dg < dh {
		i = b
		d = de
		e = dh
		f = v
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto G
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	dk = 76
	ah = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[356])))
	hs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[314])))
	ht = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[298])))
	hu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[357])))
	w = Fn5354(m, ah+698784, hr, hs, ht, hu)
	a = m.M
	if w == 0 {
		j = dk
		goto c
	}
	hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hx = m.G9
	hy = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[358])))
	if hw != hx {
		goto aY
	}
	hz = m.Env.PyDict_SetItem(m, b, dl, w)
	a = m.M
	dm = hz
aZ:
	dn = 0
	if dm < dn {
		i = b
		d = dk
		e = dn
		f = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	dq = 79
	ai = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[359])))
	hC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[314])))
	hD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[298])))
	hE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[360])))
	x = Fn5354(m, ai+698800, hB, hC, hD, hE)
	a = m.M
	if x == 0 {
		j = dq
		goto c
	}
	hF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hH = m.G9
	hI = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[361])))
	if hG != hH {
		goto a0
	}
	hJ = m.Env.PyDict_SetItem(m, b, dr, x)
	a = m.M
	ds = hJ
a1:
	dt = 0
	if ds < dt {
		i = b
		d = dq
		e = dt
		f = x
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	dw = 82
	aj = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[362])))
	hM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[314])))
	hN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[298])))
	hO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[363])))
	y = Fn5354(m, aj+698816, hL, hM, hN, hO)
	a = m.M
	if y == 0 {
		j = dw
		goto c
	}
	hP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hR = m.G9
	hS = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[364])))
	if hQ != hR {
		goto a2
	}
	hT = m.Env.PyDict_SetItem(m, b, dx, y)
	a = m.M
	dy = hT
a3:
	dz = 0
	if dy < dz {
		i = b
		d = dw
		e = dz
		f = y
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto J
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dB
	if dB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	dC = 85
	ak = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[365])))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[314])))
	hX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[298])))
	hY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[366])))
	z = Fn5354(m, ak+698832, hV, hW, hX, hY)
	a = m.M
	if z == 0 {
		j = dC
		goto c
	}
	hZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h1 = m.G9
	h2 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[367])))
	if h0 != h1 {
		goto a4
	}
	h3 = m.Env.PyDict_SetItem(m, b, dD, z)
	a = m.M
	dE = h3
a5:
	dF = 0
	if dE < dF {
		i = b
		d = dC
		e = dF
		f = z
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	dI = 91
	al = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[368])))
	h6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[314])))
	h7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[298])))
	h8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[369])))
	A = Fn5354(m, al+698848, h5, h6, h7, h8)
	a = m.M
	if A == 0 {
		j = dI
		goto c
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ib = m.G9
	ic = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[370])))
	if ia != ib {
		goto a6
	}
	id = m.Env.PyDict_SetItem(m, b, dJ, A)
	a = m.M
	dK = id
a7:
	dL = 0
	if dK < dL {
		i = b
		d = dI
		e = dL
		f = A
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	dO = 94
	am = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[371])))
	ih = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[314])))
	ii = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[298])))
	ij = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[372])))
	B = Fn5354(m, am+698864, ig, ih, ii, ij)
	a = m.M
	if B == 0 {
		j = dO
		goto c
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	im = m.G9
	in = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[373])))
	if il != im {
		goto a8
	}
	io = m.Env.PyDict_SetItem(m, b, dP, B)
	a = m.M
	dQ = io
a9:
	dR = 0
	if dQ < dR {
		i = b
		d = dO
		e = dR
		f = B
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	dU = 4
	dV = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[313])))
	ir = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[301])))
	G = Fn5356(m, iq, ir, b)
	a = m.M
	if G == 0 {
		j = dU
		goto c
	}
	is = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	dW = 0
	dX = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[298])))
	iu = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[313])))
	iv = m.Env.PyDict_SetItem(m, it, iu, G)
	a = m.M
	if iv < dW {
		i = b
		d = dU
		e = dW
		f = G
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d0 {
		goto O
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	if d1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
O:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		goto d
	}
	d2 = 0
	d3 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[298])))
	ix = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[374])))
	iy = m.Env.PyDict_SetItem(m, iw, ix, Q)
	a = m.M
	if iy < d2 {
		d6 = Q
		d7 = d2
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
c:
	H = b
	I = j
	J = 0
	goto f
aC:
	fJ = m.Env.PyObject_SetItem(m, b, cd, D)
	a = m.M
	ce = fJ
	goto aD
aE:
	fV = m.Env.PyObject_SetItem(m, b, cl, E)
	a = m.M
	cm = fV
	goto aF
aG:
	f7 = m.Env.PyObject_SetItem(m, b, ct, F)
	a = m.M
	cu = f7
	goto aH
aI:
	gh = m.Env.PyObject_SetItem(m, b, cz, o)
	a = m.M
	cA = gh
	goto aJ
aK:
	gs = m.Env.PyObject_SetItem(m, b, cF, p)
	a = m.M
	cG = gs
	goto aL
aM:
	gC = m.Env.PyObject_SetItem(m, b, cL, q)
	a = m.M
	cM = gC
	goto aN
aO:
	gM = m.Env.PyObject_SetItem(m, b, cR, r)
	a = m.M
	cS = gM
	goto aP
aQ:
	gW = m.Env.PyObject_SetItem(m, b, cX, s)
	a = m.M
	cY = gW
	goto aR
aS:
	g6 = m.Env.PyObject_SetItem(m, b, c3, t)
	a = m.M
	c4 = g6
	goto aT
aU:
	hg = m.Env.PyObject_SetItem(m, b, c9, u)
	a = m.M
	da = hg
	goto aV
aW:
	hq = m.Env.PyObject_SetItem(m, b, df, v)
	a = m.M
	dg = hq
	goto aX
aY:
	hA = m.Env.PyObject_SetItem(m, b, dl, w)
	a = m.M
	dm = hA
	goto aZ
a0:
	hK = m.Env.PyObject_SetItem(m, b, dr, x)
	a = m.M
	ds = hK
	goto a1
a2:
	hU = m.Env.PyObject_SetItem(m, b, dx, y)
	a = m.M
	dy = hU
	goto a3
a4:
	h4 = m.Env.PyObject_SetItem(m, b, dD, z)
	a = m.M
	dE = h4
	goto a5
a6:
	ie = m.Env.PyObject_SetItem(m, b, dJ, A)
	a = m.M
	dK = ie
	goto a7
a8:
	ip = m.Env.PyObject_SetItem(m, b, dP, B)
	a = m.M
	dQ = ip
	goto a9
T:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG != 0 {
		goto e
	}
	iH = m.G1
	iI = m.G3
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetString(m, iJ, iH+48995)
	a = m.M
	goto e
V:
	eo = 0
	goto W
}
func Fn5893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G35
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G35
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G36
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G36
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G36
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G35
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G41
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98679, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G41
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G41
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G41
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G41
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98679, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G35
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G36
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, fB, b, c, fC, fD, a3, b0, fE, fF, fG, a4, fH, az, b1, a5 int32
	var b2, b3, b4, b5, b6, b7, aA, fI, fJ, fK, aB, b8, a6, b9, fL, a7 int32
	var fM, aa, ca, cb, fN, fO, fP, cc, E, fQ, cd, fR, ce, fS, fT, w int32
	var a8, cf, cg, fU, fV, aC, aD, ch, ci, cj, ck, T, ab, cl, cm, cn int32
	var a9, co, cp, cq, cr, cs, ct, cu, ac, fW, fX, fY, fZ, ba, bb, bc int32
	var bd, be, bf, bg, cv, aE, x, h, y, l, f0, cw, bh, f1, cx, f2 int32
	var f3, t, f4, f5, f6, f7, cy, cz, cA, cB, cC, cD, f8, cE, bi, f9 int32
	var cF, ga, gb, o, gc, gd, cG, ge, cH, gf, gg, gh, gi, g, F, cI int32
	var cJ, cK, gj, gk, cL, cM, aF, cN, gl, cO, aG, cP, cQ, ad, gm, gn int32
	var gp, gq, bj, cR, cS, gr, gs, gt, ae, cT, af, cU, bk, bl, cV, cW int32
	var r, cX, cY, bm, gu, bn, U, ag, cZ, c0, c1, c2, gv, c3, c4, gw int32
	var gx, gy, gz, gA, c5, c6, aH, aI, aJ, c7, c8, aK, c9, da, db, gB int32
	var bo, K, gC, dc, bp, dd, bq, de, gD, i, j, k, aL, gE, gF, br int32
	var df, gG, gH, dg, bs, dh, di, gI, dj, gJ, dk, gK, gL, aM, dl, V int32
	var gM, bt, dm, gN, gO, dn, bu, do, gP, dp, bv, dq, dr, ah, gQ, gR int32
	var gS, gT, ds, dt, u, du, gU, dv, bw, W, bx, gV, dw, dx, gW, gX int32
	var dy, by, dz, bz, dA, ai, dB, dC, dD, aN, dE, aO, dF, dG, gY, dH int32
	var bA, X, bB, gZ, dI, g0, g1, dJ, bC, dK, dL, g2, dM, bD, aj, dN int32
	var dO, dP, dQ, dR, dS, g3, aP, dT, dU, g4, ak, al, p, q, s, am int32
	var g5, g6, g7, g8, dV, dW, dX, an, g9, dY, ha, bE, hb, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, hc, d9, ea, hd, he, hf, ao, ap, z int32
	var A, B, C, Y, hg, hh, hi, hj, hk, eb, L, ec, hl, hm, aQ, aq int32
	var ed, bF, ee, ef, N, hn, ho, hp, hq, hr, hs, Z, ar, eg, aR, eh int32
	var ei, ej, ek, as, el, em, en, eo, bG, ep, ht, eq, bH, er, es, bI int32
	var et, eu, ev, aS, ew, ex, ey, ez, eA, aT, eB, eC, eD, aU, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, bJ, hu, hv, bK, O, hw, eO, bL int32
	var eP, bM, eQ, hx, at, eR, au, hy, eS, bN, hz, eT, hA, hB, bO, hC int32
	var bP, aV, eU, aW, eV, eW, eX, aX, eY, eZ, e0, e1, hD, G, D, hE int32
	var e2, hF, hG, hH, hI, hJ, e3, bQ, e4, bR, bS, e5, e6, bT, e7, hK int32
	var av, e8, hL, bU, e9, bV, fa, hM, hN, hO, hP, fb, bW, hQ, fc, hR int32
	var hS, fd, hT, hU, hV, hW, bX, H, fe, aY, ff, fg, fh, fi, aw, fj int32
	var fk, ax, hX, hY, hZ, h0, fl, fm, P, Q, R, S, fn, bY, fo, h1 int32
	var h2, h3, h4, ay, fp, aZ, h5, d, e, f, a0, fq, fr, I, v, J int32
	var a1, fs, ft, fu, fv, a2, fw, fx, h6, fy, bZ, h7, fz, fA int32
	_, _, _, _ = gq, gt, gy, hO
	n = 0
	fB = m.G0
	b = fB - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fC {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		fz = b
		fA = n
	}
ar:
	m.G0 = fz + 112
	return fA
K:
	h7 = *(*int32)(unsafe.Add(a, uint32(bZ)+108))
	fz = bZ
	fA = h7
	goto ar
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6828(m, l0)
	a = m.M
	bZ = b
	goto K
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a1 == 0 {
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fs {
		goto k
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ft
	if ft != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
k:
	if v == 0 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto l
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		goto m
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
m:
	h6 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if h6 == 0 {
		goto j
	}
	Fn7084(m, 0)
	a = m.M
	fy = m.G1
	Fn6817(m, fy+77963, J, fy+2180)
	a = m.M
	goto j
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		I = d
		v = e
		J = f
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fq {
		I = d
		v = e
		J = f
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fr
	if fr != 0 {
		I = d
		v = e
		J = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	I = d
	v = e
	J = f
	goto c
L:
	d = l1
	e = 0
	f = 767
	goto a
n:
	cv = l2
	aE = bc
	x = bd
	h = be
	y = bf
	l = bg
o:
	switch aE {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	Y = 0
	Fn6772(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	hg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6772(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Fn6772(m, Y)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn6772(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	hi = m.G71
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn7118(m, l1, hj)
	a = m.M
	if hk == Y {
		Z = l1
		ar = x
		goto au
	}
	eb = m.G1
	Fn6817(m, eb+77907, x, eb+2180)
	a = m.M
	Fn7085(m, l1, b+100, b+96, b+104)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ec + 1
av:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	hl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = Fn7182(m, hl, L, hm)
	a = m.M
	if aQ != 0 {
		goto aw
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ed
	Fn6772(m, ed)
	a = m.M
	Fn7122(m, aq, b+80, b+76, b+72)
	a = m.M
	Fn7085(m, aq, b+92, b+88, b+84)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ee = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ee {
		goto M
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ef
	if ef != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
M:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	hn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7097(m, aq, hn, ho, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6845(m, aq, hq, hr, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	Z = aq
	ar = 804
au:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = y
	if aR == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	if h == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	as = 0
	if l == as {
		d = Z
		e = as
		f = ar
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < el {
		d = Z
		e = as
		f = ar
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = em
	if em != 0 {
		d = Z
		e = as
		f = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = Z
	e = as
	f = ar
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	fI = m.G5
	fJ = m.G31
	fK = m.G30
	if aA == fI {
		goto ax
	}
	aB = fJ
ay:
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	b9 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[375])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[376])))
	fM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a7, fM)
	a = m.M
	if aa == a6 {
		goto aA
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		E = aa
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca + 1
	E = aa
N:
	fQ = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[377])))
	fR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if ce == 0 {
		goto aB
	}
	fS = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, E, cd)
	a = m.M
	w = fS
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	a8 = 767
	if w == 0 {
		d = l1
		e = E
		f = a8
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto O
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	fU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fV = m.G43
	if fU == fV {
		goto aD
	}
	T = 0
	ab = w
	cl = b + 68
	cm = -2147483648
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	a9 = Fn6815(m, ab, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	if T == cn {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	if a9 == ct {
		d = l1
		e = cq
		f = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	cu = 0
	ac = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[378])))
	fX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[379])))
	fY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[375])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[380])))
	ba = Fn6814(m, ac+727752, cu, fW, c, fX, fY, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	if ba != 0 {
		goto aF
	}
	I = l1
	v = cu
	J = 768
	goto c
aq:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b5
	b6 = 796
	if l2 == b5 {
		goto aG
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b7 + 1
aH:
	bc = 1
	bd = b6
	be = b3
	bf = b2
	bg = b4
	goto n
ap:
	fD = m.G5
	if l2 == fD {
		goto aI
	}
	a3 = 0
	b0 = 761
	if l2 == a3 {
		d = l1
		e = a3
		f = b0
		goto a
	}
	fE = m.G1
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetString(m, fG, fE+64609)
	a = m.M
	d = l1
	e = a3
	f = b0
	goto a
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(fH) < 2 {
		goto aJ
	}
	az = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b1 {
		aA = az
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b1 + 1
	aA = az
	goto r
aJ:
	a5 = Fn7165(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	if a5 != 0 {
		aA = a5
		goto r
	}
	I = l1
	v = 0
	J = 762
	goto c
aG:
	bc = 2
	bd = b6
	be = b3
	bf = b2
	bg = b4
	goto n
ax:
	aB = fK
	goto ay
aA:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aK
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cb, fO)
	a = m.M
	if fP == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	cc = Fn6820(m, a7)
	a = m.M
	if cc == 0 {
		goto L
	}
	E = cc
	goto N
aB:
	fT = m.Env.PyObject_GetAttr(m, E, cd)
	a = m.M
	w = fT
	goto aC
aD:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ch {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ch + 1
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ci {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ci + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	T = aC
	ab = aD
	cl = b + 64
	cm = 1
	goto aE
aF:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bb
	bc = bb
	bd = a8
	be = n
	bf = n
	bg = n
	goto n
R:
	if fn != 0 {
		goto aN
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fo {
		aZ = bY
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fo + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = h1
t:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	Fn6772(m, h5)
	a = m.M
	goto j
aO:
	cv = g3
	aE = 1
	x = dS
	h = i
	y = j
	l = k
	goto o
d:
	aE = 0
	x = P
	h = Q
	y = R
	l = S
	goto o
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if hu == 0 {
		goto aQ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bK = hv
aR:
	O = *(*int32)(unsafe.Add(a, uint32(bK)))
	if O == 0 {
		goto aS
	}
	hw = m.G5
	if O != hw {
		goto aT
	}
aS:
	eO = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if eO != 0 {
		bK = eO
		goto aR
	}
	bL = 0
	at = bL
	eR = bL
	au = bL
aU:
	hy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[381])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if eT == 0 {
		goto aV
	}
	hA = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, bN, eS)
	a = m.M
	bO = hA
aW:
	if bO != 0 {
		goto aX
	}
	aV = 812
aY:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aW == eU {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
u:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eX
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == eX {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eZ
	if eZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hD = m.G71
	if e1 == e0 {
		H = aV
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(hD)))
	if G == D {
		goto aZ
	}
	hE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(hE)+84))
	if e2&67108864 == 0 {
		goto a0
	}
	hF = Fn7119(m, G, D)
	a = m.M
	bU = hF
S:
	if bU == 0 {
		H = aV
		goto h
	}
aZ:
	e9 = m.G1
	Fn6817(m, e9+77907, aV, e9+2180)
	a = m.M
	Fn7085(m, l1, b+104, b+96, b+100)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bV != 0 {
		goto a1
	}
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fa + 3474
	hM = m.G27
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, fa+11032, b)
	a = m.M
	H = 815
h:
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = eR
	if aY == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		goto w
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	fh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fh {
		goto x
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fi
	if fi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	aw = 0
	if au == aw {
		d = l1
		e = aw
		f = H
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fj {
		d = l1
		e = aw
		f = H
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fk
	if fk != 0 {
		d = l1
		e = aw
		f = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = l1
	e = aw
	f = H
	goto a
T:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	P = eL
	Q = eM
	R = eN
	S = bJ
	goto d
b:
	aE = 2
	x = z
	h = A
	y = B
	l = C
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	z = ao
	A = i
	B = j
	C = k
	goto b
U:
	hd = m.G1
	he = m.G12
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+46857)
	a = m.M
	ao = d9
	ap = ea
	goto e
a2:
	d7 = b + 96
	d8 = 794
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		ao = d8
		ap = d7
		goto e
	}
	d9 = d8
	ea = d7
	goto U
f:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g5 = m.G31
	if am == g5 {
		goto V
	}
	g6 = m.G30
	if am == g6 {
		goto V
	}
	g7 = m.G5
	if am != g7 {
		goto a3
	}
V:
	g8 = m.G31
	dX = base.B2i32(am == g8)
	an = al
a4:
	if dX == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	g9 = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < dY {
		goto a5
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(ha))) = dY + 1
a5:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hb
	dZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
y:
	if p == 0 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d3 {
		goto A
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d4
	if d4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if s == 0 {
		P = an
		Q = p
		R = q
		S = s
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		P = an
		Q = p
		R = q
		S = s
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		P = an
		Q = p
		R = q
		S = s
		goto d
	}
	eL = an
	eM = p
	eN = q
	bJ = s
	goto T
at:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cv
	Fn6772(m, g4)
	a = m.M
	ak = b + 100
	al = x
	p = h
	q = y
	s = l
	goto f
as:
	f0 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[382])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cx == 0 {
		goto a6
	}
	f2 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, bh, cw)
	a = m.M
	t = f2
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto a8
	}
	I = l1
	v = 0
	J = 786
	goto c
a6:
	f3 = m.Env.PyObject_GetAttr(m, bh, cw)
	a = m.M
	t = f3
	goto a7
a8:
	f4 = m.G31
	if t == f4 {
		goto W
	}
	f5 = m.G30
	if t == f5 {
		goto W
	}
	f6 = m.G5
	if t != f6 {
		goto a9
	}
W:
	f7 = m.G31
	cA = base.B2i32(t == f7)
ba:
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	if cA == cD {
		goto aP
	}
	f8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[382])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cF == 0 {
		goto bb
	}
	ga = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, bi, cE)
	a = m.M
	o = ga
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	if o != 0 {
		goto bd
	}
	I = l1
	v = 0
	J = 787
	goto c
bb:
	gb = m.Env.PyObject_GetAttr(m, bi, cE)
	a = m.M
	o = gb
	goto bc
be:
	d = l1
	e = cy
	f = 786
	goto a
a9:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cz < cy {
		goto be
	}
	cA = cz
	goto ba
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gd = m.G20
	if gc != gd {
		goto bf
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cG <= ge>>1 {
		goto bg
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cH
	gf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(gf+cH<<2)))
	g = gg
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	F = 787
	if g != 0 {
		goto bh
	}
	d = l1
	e = 0
	f = F
	goto a
bf:
	gi = Fn7144(m, o)
	a = m.M
	g = gi
	goto Y
bg:
	gh = Fn7143(m, o)
	a = m.M
	g = gh
	goto Y
bh:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto Z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gj = m.G21
	if cK == gj {
		goto bi
	}
	gk = m.G20
	if cK != gk {
		goto bj
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cL != 2 {
		ad = cL
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cN {
		cO = cM
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cN + 1
	gl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cO = gl
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	bk = aF
	bl = aG
ab:
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aH = bk
	aI = bl
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aH
	if aJ == 0 {
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	if aK == c9 {
		goto D
	}
	da = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < da {
		goto D
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = db
	if db != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bo = gB
bm:
	K = *(*int32)(unsafe.Add(a, uint32(bo)))
	if K == 0 {
		goto bn
	}
	gC = m.G5
	if K != gC {
		goto bo
	}
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if dc != 0 {
		bo = dc
		goto bm
	}
	bp = 0
	i = bp
	j = bp
	k = bp
bp:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gE = m.G5
	if aL != gE {
		goto bq
	}
	gF = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[383])))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		dg = br
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[383])))
	dg = gH
br:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gQ = m.G31
	if ah == gQ {
		goto ad
	}
	gR = m.G30
	if ah == gR {
		goto ad
	}
	gS = m.G5
	if ah != gS {
		goto bs
	}
ad:
	gT = m.G31
	dt = base.B2i32(ah == gT)
bt:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	du = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dt == 0 {
		goto bu
	}
	gU = m.G21
	if du != gU {
		goto bv
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dv + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	W = u
bx:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gV)+64))
	if dw == 0 {
		goto by
	}
	dx = 794
	gW = m.G1
	gX = m.Env.Py_EnterRecursiveCall(m, gW+15237)
	a = m.M
	if gX != 0 {
		ao = dx
		ap = b + 96
		goto e
	}
	dy = 0
	by = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, bx, W, dy)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if by == dy {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	ai = dx
	dB = by
bz:
	dC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dC {
		goto ae
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dD
	if dD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dB
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dE
	aO = b + 96
	if aN == dE {
		ak = aO
		al = ai
		p = i
		q = j
		s = k
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		ak = aO
		al = ai
		p = i
		q = j
		s = k
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		ak = aO
		al = ai
		p = i
		q = j
		s = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ak = aO
	al = ai
	p = i
	q = j
	s = k
	goto f
bj:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r != 0 {
		goto bA
	}
	d = l1
	e = 0
	f = F
	goto a
bB:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT + 1
bC:
	af = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		bk = ae
		bl = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cU + 1
	bk = ae
	bl = af
	goto ab
aa:
	if ad < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	gm = m.G1
	gn = m.G25
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+98363, b+16)
	a = m.M
	d = l1
	e = 0
	f = F
	goto a
bi:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cQ == 2 {
		goto bB
	}
	ad = cQ
	goto aa
bD:
	bj = 0
	if ad < bj {
		d = l1
		e = bj
		f = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	cR = m.G1
	if ad != 0 {
		goto bE
	}
	cS = 24710
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR + cS
	gr = m.G25
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, cR+49421, b+32)
	a = m.M
	d = l1
	e = bj
	f = F
	goto a
bE:
	cS = 98896
	goto bF
bA:
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	gu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(gu)+112))
	U = m.T0[bn].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if U == bm {
		cZ = bm
		goto bG
	}
	ag = m.T0[bn].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag != 0 {
		goto bH
	}
	cZ = 1
bG:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	c2 = 0
	gv = Fn7152(m)
	a = m.M
	if gv != 0 {
		d = l1
		e = c2
		f = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cZ
	c3 = m.G1
	if U != 0 {
		goto bI
	}
	c4 = 24710
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3 + c4
	gw = m.G25
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, c3+49421, b+48)
	a = m.M
	d = l1
	e = c2
	f = F
	goto a
bH:
	gz = m.T0[bn].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gA = Fn7151(m, gz)
	a = m.M
	if gA < 0 {
		d = l1
		e = r
		f = F
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		aH = U
		aI = ag
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		aH = U
		aI = ag
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aH = U
	aI = ag
	goto B
bI:
	c4 = 98896
	goto bJ
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dd + 1
bK:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < de {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = de + 1
bL:
	gD = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	i = bq
	j = K
	k = gD
	goto bp
bq:
	gI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[384])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dk == 0 {
		goto bM
	}
	gK = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, aL, dj)
	a = m.M
	aM = gK
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	dl = 792
	if aM == 0 {
		z = dl
		A = i
		B = j
		C = k
		goto b
	}
	V = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	if V == 0 {
		z = dl
		A = i
		B = j
		C = k
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dm {
		dn = bt
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dm + 1
	gN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	dn = gO
bO:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dn
	bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < do {
		dp = bu
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dp = gP
bP:
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = dp
	bv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto E
bM:
	gL = m.Env.PyObject_GetAttr(m, aL, dj)
	a = m.M
	aM = gL
	goto bN
bs:
	ds = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if ds < 0 {
		z = 793
		A = i
		B = j
		C = k
		goto b
	}
	dt = ds
	goto bt
bu:
	gY = m.G21
	if du != gY {
		goto bQ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dH + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	X = u
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gZ)+64))
	if dI == 0 {
		goto bT
	}
	g0 = m.G1
	g1 = m.Env.Py_EnterRecursiveCall(m, g0+15237)
	a = m.M
	if g1 != 0 {
		ao = 796
		ap = b + 100
		goto e
	}
	dJ = 0
	bC = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, bB, X, dJ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bC == dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	aj = bC
bV:
	dN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dN {
		goto ai
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dO
	if dO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dP = Fn7094(m, l0, aj, b+108)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dQ {
		goto aj
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dR
	if dR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if dP == 1 {
		goto bW
	}
	dS = 796
	if dP != 0 {
		z = dS
		A = i
		B = j
		C = k
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aO
bv:
	bw = m.Env.PySequence_Tuple(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	if bw == 0 {
		z = 794
		A = i
		B = j
		C = k
		goto b
	}
	W = bw
	goto bx
by:
	dz = 0
	bz = m.Env.PyObject_Call(m, bx, W, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	dA = 794
	if bz == dz {
		z = dA
		A = i
		B = j
		C = k
		goto b
	}
	ai = dA
	dB = bz
	goto bz
bQ:
	bA = m.Env.PySequence_Tuple(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	if bA == 0 {
		z = 796
		A = i
		B = j
		C = k
		goto b
	}
	X = bA
	goto bS
bT:
	dM = 0
	bD = m.Env.PyObject_Call(m, bB, X, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	if bD == dM {
		z = 796
		A = i
		B = j
		C = k
		goto b
	}
	aj = bD
	goto bV
bU:
	dK = b + 100
	dL = 796
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		d9 = dL
		ea = dK
		goto U
	}
	ao = dL
	ap = dK
	goto e
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bZ = b
	goto K
a3:
	dV = 798
	dW = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if dW < 0 {
		z = dV
		A = p
		B = q
		C = s
		goto b
	}
	dX = dW
	an = dV
	goto a4
aw:
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < en {
		goto ak
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eo
	if eo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	bG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ep {
		eq = bG
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ep + 1
	ht = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eq = ht
bX:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < er {
		goto al
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = es
	if es != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
al:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	et = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < et {
		goto am
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eu
	if eu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
am:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ev
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == ev {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		goto G
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eA
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == eA {
		goto H
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eB {
		goto H
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eC
	if eC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
H:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = y
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eE
	if aU == eE {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if l == 0 {
		P = x
		Q = h
		R = y
		S = l
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eJ {
		P = x
		Q = h
		R = y
		S = l
		goto d
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eK
	if eK != 0 {
		P = x
		Q = h
		R = y
		S = l
		goto d
	}
	eL = x
	eM = h
	eN = y
	bJ = l
	goto T
aQ:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hX = m.G31
	if ax == hX {
		goto ao
	}
	hY = m.G30
	if ax == hY {
		goto ao
	}
	hZ = m.G5
	if ax != hZ {
		goto bY
	}
ao:
	h0 = m.G31
	fn = base.B2i32(ax == h0)
	goto R
aT:
	eP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eP {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eP + 1
bZ:
	bM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eQ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eQ + 1
b0:
	hx = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	at = bM
	eR = O
	au = hx
	goto aU
aV:
	hB = m.Env.PyObject_GetAttr(m, bN, eS)
	a = m.M
	bO = hB
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bO
	hC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = 0
	Fn6850(m, hC, bP, bP, bP)
	a = m.M
	aV = 813
	goto aY
a0:
	hG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < hH {
		goto i
	}
	if -1 < e2 {
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if hI&1073741824 == 0 {
		goto i
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if hJ&64 == 0 {
		goto i
	}
	e3 = 1
	if G == D {
		av = e3
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if bQ == 0 {
		goto b1
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= e4 {
		goto b2
	}
	e8 = 0
b3:
	bU = e8
	goto S
i:
	hL = m.Env.PyErr_GivenExceptionMatches(m, G, D)
	a = m.M
	bU = hL
	goto S
g:
	e8 = av
	goto b3
b1:
	bT = G
b4:
	if bT == 0 {
		goto b5
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if e7 != D {
		bT = e7
		goto b4
	}
	av = e3
	goto g
b2:
	bR = bQ + 16
	bS = e4 + -1
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	e6 = base.B2i32(e5 == D)
	if e5 == D {
		av = e6
		goto g
	}
	if bS != 0 {
		bR = bR + 4
		bS = bS + -1
		goto b6
	}
	av = e6
	goto g
b5:
	hK = m.G14
	av = base.B2i32(D == hK)
	goto g
a1:
	hP = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[381])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(hQ)+76))
	if fc == 0 {
		goto b7
	}
	hR = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, bW, fb, bV)
	a = m.M
	fd = hR
b8:
	if 0 <= fd {
		goto b9
	}
	H = 815
	goto h
b7:
	hS = m.Env.PyObject_SetAttr(m, bW, fb, bV)
	a = m.M
	fd = hS
	goto b8
b9:
	hT = m.Env.PyThreadState_Get(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn6845(m, hT, hU, hV, hW)
	a = m.M
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	H = 816
	goto h
bY:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	if fl <= fm {
		fn = fm
		goto R
	}
	d = l1
	e = fl
	f = 817
	goto a
aN:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h3 = m.G30
	h4 = m.G31
	if h2 != 0 {
		goto ca
	}
	ay = h3
cb:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		aZ = ay
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fp + 1
	aZ = ay
	goto t
ca:
	ay = h4
	goto cb
}
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, fX, c, fY, bL, bM, cB, fZ, f0, Q, a0, f1, f2, f3, a1, cC int32
	var q, f4, cD, f5, cE, f6, a2, f7, f8, f9, cF, cG, ga, s, cH, a3 int32
	var cI, cJ, cK, gb, gc, cL, V, cM, bN, cN, cO, cP, ao, gd, cQ, cR int32
	var ge, d, gf, cS, gg, cT, gh, B, gi, gj, gk, gl, cU, gm, cV, gn int32
	var gp, o, bO, bP, bQ, bR, cW, gq, gr, cX, cY, cZ, c0, c1, a4, ap int32
	var gs, c2, a5, gt, bS, a6, a7, a8, c3, a9, f, aq, ba, w, t, x int32
	var u, p, gu, gv, c4, gw, bT, c5, bU, c6, bV, c7, bW, c8, c9, gx int32
	var gy, gz, da, db, dc, e, ar, dd, de, gA, df, gB, dg, gC, gD, R int32
	var dh, gE, gF, di, dj, dk, gG, dl, gH, dm, gI, gJ, C, dn, gK, gL int32
	var as, gM, gN, gO, gP, at, gQ, gR, do, dp, gS, gT, gU, gV, gW, r int32
	var dq, dr, ds, dt, du, gX, gY, au, dv, dw, dx, dy, i, dz, gZ, g0 int32
	var dA, dB, dC, bb, g1, dD, bX, k, bc, h, g, j, g2, g3, dE, g4 int32
	var bY, dF, bZ, dG, dH, b0, b1, dI, dJ, g5, g6, g7, dK, dL, b, l int32
	var dM, dN, b2, dO, bd, g8, av, g9, ha, b3, hb, hc, hd, he, dP, D int32
	var hf, hg, hh, hi, hj, b4, dQ, dR, dS, hk, hl, aw, hm, hn, b5, ho int32
	var hp, hq, dT, E, hr, hs, ht, hu, hv, b6, dU, dV, hw, ax, dW, dX int32
	var dY, dZ, hx, hy, y, d0, d1, d2, hz, hA, hB, hC, d3, d4, d5, d6 int32
	var d7, d8, hD, hE, z, d9, ea, hF, hG, hH, hI, eb, ec, ed, ee, hJ int32
	var ef, hK, eg, hL, hM, v, eh, ei, ej, hN, hO, n, ek, b7, el, em int32
	var en, eo, ep, hP, hQ, hR, hS, eq, er, hT, hU, es, be, et, hV, eu int32
	var hW, hX, hY, b8, bf, ev, ew, ex, ey, hZ, bg, h0, h1, h2, ez, F int32
	var h3, eA, bh, h4, h5, h6, eB, I, h7, h8, eC, h9, ia, eD, eE, eF int32
	var eG, eH, A, eI, eJ, eK, eL, ib, ic, eM, bi, eN, id, ie, ig, ih int32
	var eO, bj, eP, eQ, eR, eS, ii, ij, eT, bk, eU, ik, eV, il, im, in int32
	var b9, bl, eW, eX, eY, ca, cb, eZ, e0, e1, e2, e3, bm, e4, cc, cd int32
	var ce, cf, e5, e6, ay, e7, cg, ch, ci, cj, bn, io, ck, S, ip, e8 int32
	var cl, e9, cm, fa, iq, W, G, J, ir, fb, is, fc, it, iu, fd, bo int32
	var fe, ff, fg, fh, bp, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var az, aA, aB, aC, aD, aE, aF, aG, fA, fB, cn, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, fC, fD, aQ, aR, aS, aT, aU, aV, aW, aX, co, cp int32
	var cq, ag, ah, ai, aj, ak, al, am, an, fE, fF, bq, br, bs, bt, bu int32
	var T, U, fG, fH, fI, fJ, bv, bw, bx, by, bz, bA, bB, bC, fK, cr int32
	var cs, ct, cu, cv, cw, bD, cx, iv, bE, cy, bF, bG, bH, bI, cz, bJ int32
	var fL, K, H, L, N, O, P, fM, fN, fO, fP, fQ, fR, fS, fT, bK int32
	var fU, fV, fW, aY, aZ int32
	var iw int64
	_, _ = f3, f9
	cA = 0
	fX = m.G0
	c = fX - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cA
	fY = m.G1
	iw = *(*int64)(unsafe.Add(a, uint32(fY)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = iw
	if l3 == cA {
		goto U
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto b
	}
	if bL == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2 + 23875
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2 + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2 + 98896
	f7 = m.G10
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, a2+98279, c+16)
	a = m.M
b:
	fW = m.G1
	Fn7320(m, fW+23867, 112, fW+2004)
	a = m.M
	aY = c
	aZ = 0
f:
	m.G0 = aY + 96
	return aZ
W:
	cH = 124
	a3 = 0
	if s != 0 {
		goto aT
	}
	cI = 0
	bO = cI
	bP = cH
	bQ = cI
X:
	bR = 0
	bv = bO
	bw = bR
	bx = c
	by = bR
	bz = bP
	bA = a3
	bB = bQ
	bC = bR
t:
	fK = m.G1
	Fn7320(m, fK+23867, bz, fK+2004)
	a = m.M
	cs = bv
	ct = bw
	cu = bx
	cv = by
	cw = bA
	bD = bB
	cx = bC
aU:
	if bD != 0 {
		goto aV
	}
	K = cx
	H = cu
	L = cs
	N = cv
	O = cw
	P = ct
g:
	if L == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto v
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fQ {
		goto w
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fR
	if fR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto x
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if bK == 0 {
		aY = H
		aZ = O
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fU {
		aY = H
		aZ = O
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fV
	if fV != 0 {
		aY = H
		aZ = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aY = H
	aZ = O
	goto f
aW:
	ga = m.Env.PyObject_GetAttr(m, q, cD)
	a = m.M
	s = ga
	goto W
aX:
	if Q == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
y:
	f4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[386])))
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cE == 0 {
		goto aW
	}
	f6 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, q, cD)
	a = m.M
	s = f6
	goto W
U:
	if l2 != 1 {
		goto aS
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cC + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a1
	q = a1
	goto y
V:
	fZ = m.G1
	f0 = Fn7360(m, l3, l1+l2<<2, c+72, c+68, l2, bL, fZ+23875)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if f0 < 0 {
		goto aX
	}
	if l2 != 0 {
		q = Q
		goto y
	}
	if Q != 0 {
		q = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0 + 23875
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0 + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a0 + 98896
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, a0+98279, c+48)
	a = m.M
	goto b
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bM
	goto V
Y:
	if 1073741823 < cy {
		K = bE
		H = bF
		L = bG
		N = bH
		O = bI
		P = bJ
		goto g
	}
	fL = cy + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fL
	if fL != 0 {
		K = bE
		H = bF
		L = bG
		N = bH
		O = bI
		P = bJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	K = bE
	H = bF
	L = bG
	N = bH
	O = bI
	P = bJ
	goto g
Z:
	cr = 0
	cs = cr
	ct = cr
	cu = c
	cv = cr
	cw = V
	bD = V
	cx = 0
	goto aU
h:
	if T == 0 {
		goto z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fG {
		goto z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fH
	if fH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if U == 0 {
		goto A
	}
	fI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fI {
		goto A
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fJ
	if fJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	bv = bq
	bw = bu
	bx = c
	by = br
	bz = bs
	bA = a3
	bB = d
	bC = bt
	goto t
i:
	fE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fE {
		bq = ag
		br = ah
		bs = ai
		bt = aj
		bu = ak
		T = am
		U = an
		goto h
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fF
	if fF != 0 {
		bq = ag
		br = ah
		bs = ai
		bt = aj
		bu = ak
		T = am
		U = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bq = ag
	br = ah
	bs = ai
	bt = aj
	bu = ak
	T = am
	U = an
	goto h
B:
	ag = e
	ah = t
	ai = co
	aj = u
	ak = cp
	al = f
	am = cq
	an = 0
	goto i
j:
	if aV == 0 {
		bq = aQ
		br = aR
		bs = aS
		bt = aT
		bu = aU
		T = aW
		U = aX
		goto h
	}
	ag = aQ
	ah = aR
	ai = aS
	aj = aT
	ak = aU
	al = aV
	am = aW
	an = aX
	goto i
C:
	fC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fC {
		aQ = aH
		aR = aI
		aS = aJ
		aT = aK
		aU = aL
		aV = aM
		aW = aO
		aX = aP
		goto j
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD
	if fD != 0 {
		aQ = aH
		aR = aI
		aS = aJ
		aT = aK
		aU = aL
		aV = aM
		aW = aO
		aX = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aH
	aR = aI
	aS = aJ
	aT = aK
	aU = aL
	aV = aM
	aW = aO
	aX = aP
	goto j
k:
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto aa
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	cn = 0
	if aF == cn {
		aQ = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = cn
		aX = aG
		goto j
	}
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = cn
	aP = aG
	goto C
c:
	af = X
	az = Y
	aA = Z
	aB = aa
	aC = ab
	aD = ac
	aE = ad
	aF = ae
	aG = 0
	goto k
ab:
	fz = 0
	aH = e
	aI = fw
	aJ = 141
	aK = fx
	aL = i
	aM = f
	aN = fy
	aO = fz
	aP = fz
	goto C
ac:
	bn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bn)+92))
	ck = io
a0:
	S = *(*int32)(unsafe.Add(a, uint32(ck)))
	if S == 0 {
		goto a1
	}
	ip = m.G5
	if S != ip {
		goto a2
	}
a1:
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if e8 != 0 {
		ck = e8
		goto a0
	}
	cl = 0
	W = cl
	G = cl
	J = cl
a3:
	ir = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[387])))
	is = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(is)+76))
	if fc == 0 {
		goto a4
	}
	it = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, q, fb, d)
	a = m.M
	fd = it
a5:
	if -1 < fd {
		goto a6
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+88))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+88)) = fe
	if bo == fe {
		goto D
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ff {
		goto D
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fg
	if fg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
D:
	fh = *(*int32)(unsafe.Add(a, uint32(bn)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = W
	if bp == 0 {
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fi {
		goto E
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fj
	if fj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	fk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fk {
		goto F
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fl
	if fl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if J == 0 {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fm {
		goto d
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fn
	if fn == 0 {
		goto ad
	}
d:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if fu <= 1073741823 {
		goto a7
	}
	K = cg
	H = c
	L = ch
	N = ci
	O = d
	P = cj
	goto g
a8:
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gq = m.G20
	if cW == gq {
		goto a9
	}
	gr = m.G21
	if cW != gr {
		goto ba
	}
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if cX <= 1073741823 {
		goto bb
	}
	a9 = 0
	f = o
	aq = 0
G:
	ba = 0
	w = ba
	t = ba
	x = a9
	u = ba
	p = ba
l:
	if aq != 0 {
		goto bc
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G20
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto bd
	}
	if c4 <= x {
		goto m
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(gw+x<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if c5 < 1073741824 {
		bV = bT
		c7 = c5
		goto ae
	}
	bW = bT
af:
	e = bW
	ar = x + 1
be:
	if w == 0 {
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	gA = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[386])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dg == 0 {
		goto bf
	}
	gC = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	R = gC
bg:
	if R != 0 {
		goto bh
	}
	co = 136
	cp = p
	cq = 0
	goto B
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ + 1
bi:
	cK = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = s
	cL = 0
	V = m.Env.PyObject_VectorcallMethod(m, gc, c+72, int32(-2147483646), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cM {
		goto I
	}
	bN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		cO = bN
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN
bj:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	ao = 0
	if V == ao {
		bv = ao
		bw = ao
		bx = c
		by = ao
		bz = cH
		bA = a3
		bB = cL
		bC = ao
		goto t
	}
	gd = m.G5
	if V == gd {
		goto bk
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ + 1
	goto Z
bk:
	cR = 0
	ge = m.G5
	d = m.Env.PyList_New(m, cR)
	a = m.M
	if d == 0 {
		bO = cR
		bP = 129
		bQ = ge
		goto X
	}
	gf = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < cS {
		goto ag
	}
	gg = m.G5
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = cT
	if cT != 0 {
		goto ag
	}
	gh = m.G5
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
ag:
	B = 0
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[389])))
	gk = m.Env.PyObject_HasAttrWithError(m, q, gj)
	a = m.M
	switch gk + 1 {
	case 0:
		bv = B
		bw = B
		bx = c
		by = B
		bz = 130
		bA = a3
		bB = d
		bC = B
		goto t
	case 1:
		cg = B
		ch = B
		ci = B
		cj = B
		goto ac
	default:
	}
	gl = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[390])))
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cV == 0 {
		goto bl
	}
	gn = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, q, cU)
	a = m.M
	o = gn
bm:
	if o != 0 {
		goto a8
	}
	bO = B
	bP = 135
	bQ = d
	goto X
bl:
	gp = m.Env.PyObject_GetAttr(m, q, cU)
	a = m.M
	o = gp
	goto bm
ah:
	if 1073741823 < bS {
		a9 = a6
		f = a7
		aq = a8
		goto G
	}
	c3 = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		a9 = a6
		f = a7
		aq = a8
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a9 = a6
	f = a7
	aq = a8
	goto G
ba:
	c0 = 135
	c1 = 0
	a4 = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if a4 != 0 {
		goto bn
	}
	ap = 0
	X = o
	Y = c1
	Z = ap
	aa = c0
	ab = ap
	ac = ap
	ad = ap
	ae = ap
	goto c
bb:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	cZ = 0
	bS = cY
	a6 = cZ
	a7 = o
	a8 = cZ
	goto ah
bn:
	gs = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if c2 == 0 {
		a5 = 0
		X = o
		Y = c1
		Z = a5
		aa = c0
		ab = a5
		ac = a5
		ad = a4
		ae = a5
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = gt
	a6 = -1
	a7 = a4
	a8 = c2
	goto ah
m:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cg = u
	ch = w
	ci = t
	cj = p
	goto ac
bc:
	c8 = m.T0[aq].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if c8 != 0 {
		e = c8
		ar = x
		goto be
	}
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto m
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn7380(m, c9, gy)
	a = m.M
	if gz != 0 {
		goto bo
	}
	da = 0
	ag = w
	ah = t
	ai = 135
	aj = u
	ak = p
	al = f
	am = da
	an = da
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
	bW = bV
	goto af
bd:
	if c4 <= x {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c6 {
		bW = bU
		goto af
	}
	bV = bU
	c7 = c6
	goto ae
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bf:
	gD = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	R = gD
	goto bg
bh:
	dh = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[389])))
	di = m.Env.PySequence_Contains(m, R, gF)
	a = m.M
	if !(dh <= di) {
		X = R
		Y = e
		Z = t
		aa = 136
		ab = u
		ac = p
		ad = f
		ae = dh
		goto c
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto aj
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if di != 1 {
		w = e
		x = ar
		goto l
	}
	gG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[386])))
	gH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dm == 0 {
		goto bp
	}
	gI = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, e, dl)
	a = m.M
	C = gI
bq:
	if C != 0 {
		goto br
	}
	co = 137
	cp = p
	cq = 0
	goto B
bp:
	gJ = m.Env.PyObject_GetAttr(m, e, dl)
	a = m.M
	C = gJ
	goto bq
br:
	dn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gK = m.G9
	gL = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[389])))
	if dn == gK {
		goto bs
	}
	gM = m.G28
	if dn != gM {
		goto bt
	}
bs:
	gN = m.Env.PyDict_GetItemRef(m, C, as, c+88)
	a = m.M
	if gN != 0 {
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+87)))
	if gP&4 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = m.Env.PyTuple_Pack(m, int32(1), c)
	a = m.M
	if at == 0 {
		goto e
	}
	gQ = m.G54
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetObject(m, gR, at)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < do {
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dp
	if dp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	r = gS
ak:
	dq = 0
	if r != 0 {
		goto bv
	}
	af = C
	az = e
	aA = t
	aB = 137
	aC = u
	aD = p
	aE = f
	aF = 0
	aG = dq
	goto k
bt:
	gW = m.Env.PyObject_GetItem(m, C, as)
	a = m.M
	r = gW
	goto ak
e:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	r = gV
	goto ak
bu:
	gT = m.G54
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetObject(m, gU, as)
	a = m.M
	goto e
bv:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if p == 0 {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	gX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+87)))
	if gY&16 != 0 {
		goto bw
	}
	i = r
K:
	dz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gZ = m.G20
	if dz == gZ {
		goto bx
	}
	g0 = m.G21
	if dz != g0 {
		goto by
	}
bx:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		bX = dA
		k = i
		bc = dA
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dB + 1
	dC = 0
	bX = dC
	k = i
	bc = dC
am:
	h = bX
	g = t
	j = u
a:
	if bc != 0 {
		goto bz
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g3 = m.G20
	dE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g2 != g3 {
		goto bA
	}
	if dE <= h {
		goto n
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g4+h<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(bY)))
	if dF < 1073741824 {
		dH = dF
		b0 = bY
		goto an
	}
	b1 = bY
ao:
	b = b1
	l = h + 1
bB:
	if g == 0 {
		goto L
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		bd = b2
		goto bC
	}
	dO = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	bd = dO
bC:
	g8 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[386])))
	g9 = m.G5
	if av != g9 {
		goto bD
	}
	ha = m.G5
	if b != ha {
		goto o
	}
	ay = bd
M:
	if 1073741823 < ay {
		h = l
		g = b
		goto a
	}
	e7 = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e7
	if e7 != 0 {
		h = l
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = l
	g = b
	goto a
bw:
	au = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if au == 0 {
		dv = 0
		ag = e
		ah = t
		ai = 140
		aj = u
		ak = r
		al = f
		am = dv
		an = dv
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = r
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		i = au
		goto K
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		i = au
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = au
	goto K
by:
	bb = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if bb == 0 {
		co = 141
		cp = i
		cq = 0
		goto B
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(g1)+112))
	if dD == 0 {
		fw = t
		fx = u
		fy = bb
		goto ab
	}
	bX = -1
	k = bb
	bc = dD
	goto am
n:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		w = e
		t = g
		x = ar
		u = j
		p = i
		goto l
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		w = e
		t = g
		x = ar
		u = j
		p = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = e
	t = g
	x = ar
	u = j
	p = i
	goto l
bz:
	dI = m.T0[bc].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dI != 0 {
		b = dI
		l = h
		goto bB
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto n
	}
	g5 = m.G22
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = Fn7380(m, dJ, g6)
	a = m.M
	if g7 == 0 {
		fw = g
		fx = j
		fy = k
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
an:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dH + 1
	b1 = b0
	goto ao
bA:
	if dE <= h {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k+16+h<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dG {
		b1 = bZ
		goto ao
	}
	dH = dG
	b0 = bZ
	goto an
ap:
	af = b
	az = e
	aA = b
	aB = e6
	aC = j
	aD = i
	aE = f
	aF = k
	aG = dq
	goto k
aq:
	X = b
	Y = e
	Z = b
	aa = e5
	ab = j
	ac = i
	ad = f
	ae = k
	goto c
ar:
	if dS == 0 {
		goto bF
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = hk
	goto M
o:
	dP = 143
	D = m.Env.PyObject_RichCompare(m, b, av, int32(2))
	a = m.M
	if D == 0 {
		e6 = dP
		goto ap
	}
	hf = m.G31
	if D == hf {
		goto as
	}
	hg = m.G30
	if D == hg {
		goto as
	}
	hh = m.G5
	if D != hh {
		goto bG
	}
as:
	hi = m.G31
	b4 = base.B2i32(D == hi)
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	if b4 < 0 {
		e5 = dP
		goto aq
	}
	dS = b4
	goto ar
bD:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hb = m.G35
	if b3 == hb {
		goto o
	}
	hc = m.G36
	if b3 != hc {
		goto bI
	}
	if b == av {
		ay = bd
		goto M
	}
	goto o
bI:
	hd = m.G17
	if b3 != hd {
		goto o
	}
	if b == av {
		ay = bd
		goto M
	}
	he = m.Env.PyUnicode_Equal(m, b, av)
	a = m.M
	dS = base.B2i32(he != 0)
	goto ar
bG:
	hj = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	b4 = hj
	goto bH
bF:
	hl = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[391])))
	hm = m.G5
	if aw != hm {
		goto bJ
	}
	hn = m.G5
	if b != hn {
		goto p
	}
	ax = 1
q:
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
au:
	if ax != 0 {
		h = l
		g = b
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dY + 1
bK:
	dZ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	y = m.Env.PyObject_VectorcallMethod(m, hy, c+88, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d0 {
		goto av
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	if d1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	d2 = 146
	if y == 0 {
		bm = d2
		goto r
	}
	hz = m.G31
	if y == hz {
		goto aw
	}
	hA = m.G30
	if y == hA {
		goto aw
	}
	hB = m.G5
	if y != hB {
		goto bL
	}
aw:
	hC = m.G31
	d4 = base.B2i32(y == hC)
bM:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto ax
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	if d4 == 0 {
		goto ay
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d7 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d7 + 1
bN:
	d8 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b
	z = m.Env.PyObject_VectorcallMethod(m, hE, c+88, int32(-2147483646), int32(0))
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d9 {
		goto az
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	if ea != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	if z == 0 {
		bm = d2
		goto r
	}
	hF = m.G31
	if z == hF {
		goto aA
	}
	hG = m.G30
	if z == hG {
		goto aA
	}
	hH = m.G5
	if z != hH {
		goto bO
	}
aA:
	hI = m.G31
	ec = base.B2i32(z == hI)
bP:
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	if ec != 0 {
		goto ay
	}
	hJ = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[395])))
	hK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if eg == 0 {
		goto bQ
	}
	hL = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	v = hL
bR:
	eh = 147
	if v == 0 {
		bm = eh
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ei + 1
bS:
	ej = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = v
	n = m.Env.PyObject_VectorcallMethod(m, hO, c+88, int32(-2147483646), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ek {
		goto N
	}
	b7 = ek + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		em = b7
		goto bT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < el {
		goto N
	}
	em = el
bT:
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if n == 0 {
		bm = eh
		goto r
	}
	if j == 0 {
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto O
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ep
	if ep != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	hP = m.G31
	if n == hP {
		goto aC
	}
	hQ = m.G30
	if n == hQ {
		goto aC
	}
	hR = m.G5
	if n != hR {
		goto bU
	}
aC:
	hS = m.G31
	ey = base.B2i32(n == hS)
bV:
	if ey == 0 {
		goto bW
	}
	hZ = m.G1
	bg = m.Env.PyObject_Str(m, n)
	a = m.M
	if bg == 0 {
		goto aD
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[398])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h2 = m.G17
	if h1 == h2 {
		F = bg
		goto bX
	}
	ez = Fn7381(m, bg, h0)
	a = m.M
	if ez == 0 {
		goto aD
	}
	F = ez
bX:
	h3 = m.G1
	eA = 149
	bh = m.Env.PyObject_Str(m, b)
	a = m.M
	if bh == 0 {
		goto aE
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[398])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	h6 = m.G17
	if h5 == h6 {
		I = bh
		goto bY
	}
	eB = Fn7381(m, bh, h4)
	a = m.M
	if eB == 0 {
		goto aE
	}
	I = eB
bY:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	eC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	h9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eE = 25
	eF = 31
	eG = 2
	eH = 7
	A = Fn7382(m, c+72, 3, h9+ia+1, eD<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(eD)>>(uint(eG)%32))&eH|(eC<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(eC)>>(uint(eG)%32))&eH))
	a = m.M
	if A != 0 {
		goto bZ
	}
	af = F
	az = e
	aA = b
	aB = eA
	aC = n
	aD = i
	aE = f
	aF = k
	aG = I
	goto k
b0:
	hw = m.Env.PyUnicode_Equal(m, b, aw)
	a = m.M
	ax = base.B2i32(hw != 0)
	goto q
p:
	dT = 143
	E = m.Env.PyObject_RichCompare(m, b, aw, int32(2))
	a = m.M
	if E == 0 {
		e6 = dT
		goto ap
	}
	hr = m.G31
	if E == hr {
		goto aF
	}
	hs = m.G30
	if E == hs {
		goto aF
	}
	ht = m.G5
	if E != ht {
		goto b1
	}
aF:
	hu = m.G31
	b6 = base.B2i32(E == hu)
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto aG
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	if b6 < 0 {
		e5 = dT
		goto aq
	}
	ax = b6
	goto q
bJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G35
	if b5 == ho {
		goto p
	}
	hp = m.G36
	if b5 != hp {
		goto b3
	}
	if b != aw {
		goto p
	}
	ax = 1
	goto q
b3:
	hq = m.G17
	if b5 != hq {
		goto p
	}
	if b != aw {
		goto b0
	}
	ax = 1
	goto q
b1:
	hv = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	b6 = hv
	goto b2
P:
	aH = e
	aI = b
	aJ = cc
	aK = cd
	aL = i
	aM = f
	aN = k
	aO = ce
	aP = cf
	goto C
r:
	e4 = 0
	cc = bm
	cd = j
	ce = e4
	cf = e4
	goto P
aH:
	X = e3
	Y = e
	Z = b
	aa = 146
	ab = j
	ac = i
	ad = f
	ae = k
	goto c
bL:
	d3 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d3 < 0 {
		e3 = y
		goto aH
	}
	d4 = d3
	goto bM
aI:
	cc = e0
	cd = n
	ce = e1
	cf = e2
	goto P
aD:
	eZ = 0
	e0 = 149
	e1 = eZ
	e2 = eZ
	goto aI
Q:
	e0 = ca
	e1 = cb
	e2 = 0
	goto aI
ay:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hU = m.G20
	if hT != hU {
		goto b4
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if es <= be {
		goto aJ
	}
	if be <= es>>1 {
		goto aJ
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < et {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = et + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be + 1
	hV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hV+be<<2))) = b
	h = l
	g = b
	goto a
bO:
	eb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eb < 0 {
		e3 = z
		goto aH
	}
	ec = eb
	goto bP
bQ:
	hM = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	v = hM
	goto bR
bU:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eq <= er {
		ey = er
		goto bV
	}
	ca = 148
	cb = eq
	goto Q
aK:
	cc = 153
	cd = j
	ce = ex
	cf = 0
	goto P
b4:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	b8 = 0
	bf = m.Env.PyObject_VectorcallMethod(m, hY, c+88, int32(-2147483646), b8)
	a = m.M
	if bf == b8 {
		ex = b8
		goto aK
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ev {
		h = l
		g = b
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew
	if ew != 0 {
		h = l
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	h = l
	g = b
	goto a
aJ:
	eu = 0
	hW = m.Env.PyList_Append(m, d, b)
	a = m.M
	if eu <= hW {
		h = l
		g = b
		goto a
	}
	ex = eu
	goto aK
aE:
	X = F
	Y = e
	Z = b
	aa = eA
	ab = n
	ac = i
	ad = f
	ae = k
	goto c
aL:
	ca = 149
	cb = A
	goto Q
R:
	h = l
	g = b
	j = n
	goto a
bW:
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ij = m.G20
	if ii != ij {
		goto b6
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eT <= bk {
		goto aM
	}
	if bk <= eT>>1 {
		goto aM
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eU + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ik+bk<<2))) = b
	goto R
bZ:
	eI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aO
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ic = m.G20
	if ib != ic {
		goto b8
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM <= bi {
		goto aP
	}
	if bi <= eM>>1 {
		goto aP
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eN + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi + 1
	id = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(id+bi<<2))) = A
s:
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		h = l
		g = b
		j = n
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		h = l
		g = b
		j = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto R
b8:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	eO = 0
	bj = m.Env.PyObject_VectorcallMethod(m, ih, c+88, int32(-2147483646), eO)
	a = m.M
	if bj == eO {
		goto aL
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eP {
		goto s
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eQ
	if eQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto s
aP:
	ie = m.Env.PyList_Append(m, d, A)
	a = m.M
	if 0 <= ie {
		goto s
	}
	goto aL
aQ:
	ca = 151
	cb = eY
	goto Q
b6:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	b9 = 0
	bl = m.Env.PyObject_VectorcallMethod(m, in, c+88, int32(-2147483646), b9)
	a = m.M
	if bl == b9 {
		eY = b9
		goto aQ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eW {
		h = l
		g = b
		j = n
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eX
	if eX != 0 {
		h = l
		g = b
		j = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto R
aM:
	eV = 0
	il = m.Env.PyList_Append(m, d, b)
	a = m.M
	if eV <= il {
		h = l
		g = b
		j = n
		goto a
	}
	eY = eV
	goto aQ
a2:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fa {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fa + 1
cb:
	iq = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	W = S
	G = cm
	J = iq
	goto a3
a4:
	iu = m.Env.PyObject_SetAttr(m, q, fb, d)
	a = m.M
	fd = iu
	goto a5
ad:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a6:
	if G == 0 {
		goto S
	}
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto S
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fp
	if fp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto T
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if J == 0 {
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fs {
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ft
	if ft != 0 {
		goto d
	}
	goto ad
a7:
	fv = fu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	bE = cg
	cy = fv
	bF = c
	bG = ch
	bH = ci
	bI = d
	cz = d
	bJ = cj
	goto Y
aV:
	iv = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = cx
	cy = iv
	bF = cu
	bG = cs
	bH = cv
	bI = cw
	cz = bD
	bJ = ct
	goto Y
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fG, b, fH, bn, bo, b3, bp, fI, fJ, y, aM, fK, fL, fM, aN int32
	var b4, d, b5, b6, fN, bq, fO, ad, b7, aO, fP, fQ, fR, b8, b9, ca int32
	var fS, fT, fU, cb, u, fV, fW, br, bs, cc, cd, ce, cf, cg, ae, Q int32
	var ch, ci, c, cj, ck, cl, cm, fX, fY, fZ, f0, cn, co, cp, cq, aP int32
	var z, cr, f1, bt, f2, af, cs, ct, f3, f4, f5, cu, A, cv, cw, cx int32
	var cy, cz, cA, cB, f6, bu, f7, ag, cC, cD, f8, f9, ga, cE, v, gb int32
	var gc, bv, bw, cF, cG, cH, cI, cJ, ah, R, cK, g, cL, cM, cN, cO int32
	var cP, gd, ge, cQ, cR, aQ, cS, gf, cT, bx, cU, cV, ai, gg, gh, gi int32
	var gj, by, cW, cX, cY, gk, gl, gm, aR, cZ, bz, c0, bA, c1, c2, aj int32
	var ak, c3, c4, o, c5, c6, gn, bB, B, al, c7, gp, gq, c8, c9, da int32
	var db, dc, r, j, dd, de, gr, gs, df, aS, dg, gt, gu, gv, gw, dh int32
	var aT, di, dj, dk, dl, dm, gx, dn, do, gy, gz, gA, dp, bC, bD, bE int32
	var dq, l, n, dr, gB, bF, gC, am, ds, dt, gD, gE, gF, du, w, gG int32
	var gH, bG, bH, dv, dw, dx, dy, dz, an, S, dA, h, dB, dC, dD, dE int32
	var dF, gI, gJ, dG, dH, aU, dI, gK, dJ, bI, dK, dL, ao, gL, gM, gN int32
	var gO, bJ, dM, dN, dO, gP, gQ, gR, aV, dP, bK, dQ, dR, bL, dS, ap int32
	var aq, dT, dU, p, dV, dW, gS, bM, C, ar, dX, gT, gU, dY, dZ, d0 int32
	var d1, d2, e, f, d3, d4, d5, d6, gV, gW, d7, aW, d8, gX, gY, gZ int32
	var g0, d9, aX, ea, eb, g1, g2, g3, g4, ec, ed, bN, D, ee, g5, bO int32
	var g6, as, ef, eg, g7, g8, g9, eh, E, ei, ej, ek, el, em, en, eo int32
	var ha, bP, hb, at, ep, eq, hc, hd, he, er, x, hf, hg, bQ, bR, es int32
	var et, eu, ev, T, au, ew, ex, i, ey, ez, eA, eB, eC, hh, hi, eD int32
	var eE, aY, eF, hj, eG, bS, eH, eI, av, hk, hl, hm, hn, bT, eJ, eK int32
	var eL, ho, hp, hq, aZ, eM, bU, eN, eO, bV, eP, aw, ax, eQ, eR, q int32
	var eS, eT, hr, bW, F, ay, hs, ht, eU, eV, eW, eX, eY, s, k, eZ int32
	var e0, e1, e2, hu, hv, e3, a0, e4, hw, hx, hy, hz, e5, a1, e6, e7 int32
	var e8, e9, fa, hA, fb, fc, hB, hC, hD, bX, bY, t, G, a2, fd, fe int32
	var bZ, ff, fg, fh, hE, fi, fj, hF, hG, hH, b0, b1, fk, fl, fm, a3 int32
	var a4, a5, a6, a7, a8, az, aA, aB, aC, aD, aE, aF, fn, fo, H, I int32
	var J, K, L, N, a9, ba, bb, bc, bd, be, fp, fq, aG, aH, aI, aJ int32
	var aK, U, V, W, X, Y, fr, fs, bf, bg, bh, O, ft, fu, fv, Z int32
	var aa, ab, fw, bi, bj, ac, fx, fy, fz, fA, bk, bl, fB, fC, P, bm int32
	var fD, fE, fF, aL int32
	var hI int64
	_, _, _, _, _, _, _, _, _, _, _ = fM, fR, gj, gm, gA, gO, gR, hn, hq, hD, hH
	b2 = 0
	fG = m.G0
	b = fG - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	fH = m.G1
	hI = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hI
	if l3 == b2 {
		goto I
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto a
	}
	if bn == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO + 52899
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO + 98896
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, aO+98279, b+144)
	a = m.M
a:
	fF = m.G1
	Fn7966(m, fF+52872, 1324, fF+1698)
	a = m.M
	aL = 0
f:
	m.G0 = b + 208
	return aL
g:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bm == 0 {
		aL = P
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fD {
		aL = P
		goto f
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fE
	if fE != 0 {
		aL = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aL = P
	goto f
K:
	fB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fB {
		P = bk
		goto g
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fC
	if fC != 0 {
		P = bk
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	P = bk
	goto g
p:
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if ac == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if bj == 0 {
		P = bi
		goto g
	}
	bk = bi
	bl = bj
	goto K
b:
	fw = m.G1
	Fn7966(m, fw+52872, Z, fw+1698)
	a = m.M
	bi = 0
	bj = aa
	ac = ab
	goto p
h:
	if O == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	fv = m.G1
	Fn7966(m, fv+52872, bh, fv+1698)
	a = m.M
	bi = 0
	bj = bf
	ac = bg
	goto p
i:
	fr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fr {
		bf = V
		bg = W
		bh = X
		O = Y
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fs
	if fs != 0 {
		bf = V
		bg = W
		bh = X
		O = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bf = V
	bg = W
	bh = X
	O = Y
	goto h
j:
	if aG == 0 {
		bf = aH
		bg = aI
		bh = aJ
		O = aK
		goto h
	}
	U = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
	goto i
M:
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fp {
		aG = a9
		aH = ba
		aI = bb
		aJ = bd
		aK = be
		goto j
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fq
	if fq != 0 {
		aG = a9
		aH = ba
		aI = bb
		aJ = bd
		aK = be
		goto j
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aG = a9
	aH = ba
	aI = bb
	aJ = bd
	aK = be
	goto j
c:
	if K == 0 {
		aG = H
		aH = I
		aI = J
		aJ = L
		aK = N
		goto j
	}
	a9 = H
	ba = I
	bb = J
	bc = K
	bd = L
	be = N
	goto M
s:
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fn {
		H = az
		I = aA
		J = aC
		K = aD
		L = aE
		N = aF
		goto c
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fo
	if fo != 0 {
		H = az
		I = aA
		J = aC
		K = aD
		L = aE
		N = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	H = az
	I = aA
	J = aC
	K = aD
	L = aE
	N = aF
	goto c
k:
	az = a3
	aA = a4
	aB = a5
	aC = a6
	aD = a7
	aE = a8
	aF = 0
	goto s
N:
	Z = fk
	aa = fl
	ab = fm
	goto b
d:
	dr = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[401])))
	bF = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[403])))
	gC = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bF, gC)
	a = m.M
	if am == 0 {
		goto aY
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		w = am
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ds + 1
	w = am
O:
	gG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gH = m.G43
	if gG == gH {
		goto aZ
	}
	dz = b + 204
	an = w
	S = 0
	dA = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = S
	h = Fn7958(m, an, dz, dA)
	a = m.M
	if S == 0 {
		goto t
	}
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dB {
		goto t
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dC
	if dC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if h == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gI = m.G21
	if dF == gI {
		goto a1
	}
	gJ = m.G20
	if dF != gJ {
		goto a2
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dG != 2 {
		ao = dG
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dI {
		dJ = dH
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dI + 1
	gK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dJ = gK
a3:
	bI = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dK <= 1073741823 {
		dR = dK
		bL = bI
		dS = aU
		goto R
	}
	ap = bI
	aq = aU
S:
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dT {
		e = ap
		f = aq
		goto l
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	if dU == 0 {
		d0 = h
		d1 = ap
		d2 = aq
		goto T
	}
	e = ap
	f = aq
l:
	if n == 0 {
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto v
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = m.G20
	if gV != gW {
		goto a4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d7 <= aW {
		goto V
	}
	if aW <= d7>>1 {
		goto V
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d8 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW + 1
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gX+aW<<2))) = f
m:
	g1 = m.G31
	if e == g1 {
		goto W
	}
	g2 = m.G30
	if e == g2 {
		goto W
	}
	g3 = m.G5
	if e != g3 {
		goto a6
	}
W:
	g4 = m.G31
	ed = base.B2i32(e == g4)
a7:
	if ed == 0 {
		goto X
	}
	bN = 0
	D = Fn8133(m, e, bN, bN)
	a = m.M
	if D == bN {
		goto Y
	}
	ee = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[401])))
	bO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[404])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if as == 0 {
		goto a8
	}
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		E = as
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ef + 1
	E = as
Z:
	ei = 0
	ej = m.Env.PySequence_Contains(m, E, D)
	a = m.M
	if ei <= ej {
		goto a9
	}
	a3 = D
	a4 = e
	a5 = E
	a6 = f
	a7 = ei
	a8 = 1337
	goto k
aa:
	l = d
	n = 0
	goto d
ab:
	Z = 1332
	aa = d
	ab = dq
	goto b
ac:
	if cq == 0 {
		goto aa
	}
	aP = 0
	z = Fn8133(m, d, aP, aP)
	a = m.M
	if z == aP {
		dq = aP
		goto ab
	}
	cr = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[401])))
	bt = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[404])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bt, f2)
	a = m.M
	if af == 0 {
		goto ba
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		A = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cs + 1
	A = af
ad:
	cv = 0
	cw = m.Env.PySequence_Contains(m, A, z)
	a = m.M
	if cv <= cw {
		goto bb
	}
	a3 = A
	a4 = d
	a5 = z
	a6 = cv
	a7 = 0
	a8 = 1332
	goto k
w:
	cp = m.G1
	Fn7966(m, cp+52872, 1331, cp+1698)
	a = m.M
	bk = 0
	bl = d
	goto K
x:
	fV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fW = m.G43
	if fV == fW {
		goto bc
	}
	cg = b + 204
	ae = u
	Q = 0
	ch = -2147483648
bd:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Q
	c = Fn7958(m, ae, cg, ch)
	a = m.M
	if Q == ci {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if c == 0 {
		goto w
	}
	fX = m.G31
	if d == fX {
		goto af
	}
	fY = m.G30
	if d == fY {
		goto af
	}
	fZ = m.G5
	if d != fZ {
		goto be
	}
af:
	f0 = m.G31
	cq = base.B2i32(d == f0)
	goto ac
bf:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bg
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, ca, fT)
	a = m.M
	if fU == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cb = Fn7969(m, bq)
	a = m.M
	if cb == 0 {
		goto w
	}
	u = cb
	goto x
bh:
	if y == 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
bi:
	b6 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[401])))
	bq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[402])))
	fO = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bq, fO)
	a = m.M
	if ad == 0 {
		goto bf
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b7 {
		u = ad
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b7 + 1
	u = ad
	goto x
I:
	if l2 != 1 {
		goto aX
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b4 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aN
	d = aN
	goto z
J:
	bp = 0
	fI = m.G1
	fJ = Fn8112(m, l3, l1+l2<<2, b+200, bp, b+196, l2, bn, fI+52899, bp)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fJ < bp {
		goto bh
	}
	if l2 != 0 {
		d = y
		goto z
	}
	if y != 0 {
		d = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aM + 52899
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aM + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aM + 98896
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aM+98279, b+176)
	a = m.M
	goto a
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	goto J
bc:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cc {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cc + 1
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cd + 1
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto ag
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	cg = b + 200
	ae = br
	Q = bs
	ch = 1
	goto bd
be:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cn <= co {
		cq = co
		goto ac
	}
	dq = cn
	goto ab
ah:
	bE = 0
	a3 = bE
	a4 = d
	a5 = z
	a6 = bE
	a7 = bE
	a8 = 1332
	goto k
ba:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bn
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, ct, f4)
	a = m.M
	if f5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cu = Fn7969(m, bt)
	a = m.M
	if cu == 0 {
		goto ah
	}
	A = cu
	goto ad
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aj
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	if cw != 1 {
		goto aa
	}
	cB = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[401])))
	bu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[405])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bu, f7)
	a = m.M
	if ag == 0 {
		goto bo
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		v = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC + 1
	v = ag
ak:
	gb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gc = m.G43
	if gb == gc {
		goto bp
	}
	cJ = b + 204
	ah = v
	R = 0
	cK = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = R
	g = Fn7958(m, ah, cJ, cK)
	a = m.M
	if R == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto al
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
al:
	if g == 0 {
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gd = m.G21
	if cP == gd {
		goto br
	}
	ge = m.G20
	if cP != ge {
		goto bs
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cQ != 2 {
		ai = cQ
		goto am
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cS {
		cT = cR
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cS + 1
	gf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cT = gf
bt:
	bx = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if cU <= 1073741823 {
		bA = bx
		c1 = cU
		c2 = aQ
		goto an
	}
	aj = bx
	ak = aQ
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		r = aj
		j = ak
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 == 0 {
		da = g
		db = aj
		dc = ak
		goto ap
	}
	r = aj
	j = ak
n:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto aq
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G20
	if gr != gs {
		goto bu
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df <= aS {
		goto ar
	}
	if aS <= df>>1 {
		goto ar
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dg + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 1
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gt+aS<<2))) = j
	l = r
	n = j
	goto d
B:
	Z = 1333
	aa = d
	ab = 0
	goto b
bo:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bw
	}
	f8 = m.G11
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cD, f9)
	a = m.M
	if ga == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cE = Fn7969(m, bu)
	a = m.M
	if cE == 0 {
		goto B
	}
	v = cE
	goto ak
bp:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cF + 1
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cG + 1
by:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto as
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	cJ = b + 200
	ah = bv
	R = bw
	cK = 2
	goto bq
C:
	U = g
	V = d
	W = bC
	X = bD
	Y = 0
	goto i
at:
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	gx = Fn8220(m)
	a = m.M
	if gx != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dn = m.G1
	if B != 0 {
		goto bA
	}
	do = 24710
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn + do
	gy = m.G25
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dn+49421, b+128)
	a = m.M
bz:
	dp = 0
	H = dp
	I = d
	J = 0
	K = B
	L = 1333
	N = dp
	goto c
ap:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	r = db
	j = dc
	goto n
bC:
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto av
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	gn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(gn)+112))
	B = m.T0[bB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if B != 0 {
		goto bD
	}
	dk = 0
	goto at
aw:
	bC = 0
	bD = 1333
	goto C
bs:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bC
	}
	goto aw
an:
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1 + 1
	aj = bA
	ak = c2
	goto ao
bE:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cZ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cZ + 1
bF:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741824 <= c0 {
		aj = bz
		ak = aR
		goto ao
	}
	bA = bz
	c1 = c0
	c2 = aR
	goto an
am:
	if ai < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	gg = m.G1
	gh = m.G25
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+98363, b+96)
	a = m.M
	goto aw
br:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cV == 2 {
		goto bE
	}
	ai = cV
	goto am
bG:
	by = 0
	cW = 1333
	if ai < by {
		bC = by
		bD = cW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	cX = m.G1
	if ai == 1 {
		goto bH
	}
	cY = 24710
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX + cY
	gk = m.G25
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, cX+49421, b+112)
	a = m.M
	bC = by
	bD = cW
	goto C
bH:
	cY = 98896
	goto bI
bD:
	al = m.T0[bB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if al == 0 {
		dk = 1
		goto at
	}
	c7 = 0
	gp = m.T0[bB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gq = Fn8223(m, gp, 2)
	a = m.M
	if !(c7 <= gq) {
		az = 0
		aA = d
		aB = al
		aC = c7
		aD = B
		aE = 1333
		aF = o
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		r = al
		j = B
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		r = al
		j = B
		goto n
	}
	da = o
	db = al
	dc = B
	goto ap
ax:
	fk = 1334
	fl = r
	fm = j
	goto N
bu:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	dh = 0
	aT = m.Env.PyObject_VectorcallMethod(m, gw, b+200, int32(-2147483646), dh)
	a = m.M
	if aT == dh {
		goto ax
	}
	di = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < di {
		l = r
		n = j
		goto d
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dj
	if dj != 0 {
		l = r
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	l = r
	n = j
	goto d
ar:
	gu = m.Env.PyList_Append(m, c, j)
	a = m.M
	if 0 <= gu {
		l = r
		n = j
		goto d
	}
	goto ax
bA:
	do = 98896
	goto bB
u:
	fk = 1335
	fl = l
	fm = n
	goto N
aY:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bJ
	}
	gD = m.G11
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, dt, gE)
	a = m.M
	if gF == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	du = Fn7969(m, bF)
	a = m.M
	if du == 0 {
		goto u
	}
	w = du
	goto O
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dv {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dv + 1
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dw + 1
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	dz = b + 200
	an = bG
	S = bH
	dA = 2
	goto a0
D:
	U = h
	V = l
	W = n
	X = b0
	Y = b1
	goto i
az:
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	hE = Fn8220(m)
	a = m.M
	if hE != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ff
	fi = m.G1
	if C != 0 {
		goto bN
	}
	fj = 24710
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fi + fj
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, fi+49421, b+80)
	a = m.M
bM:
	H = 0
	I = l
	J = n
	K = C
	L = 1335
	N = 0
	goto c
T:
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	e = d1
	f = d2
	goto l
bP:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	gS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gS)+112))
	C = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if C != 0 {
		goto bQ
	}
	ff = 0
	goto az
aC:
	b0 = 1335
	b1 = 0
	goto D
a2:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p != 0 {
		goto bP
	}
	goto aC
R:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dR + 1
	ap = bL
	aq = dS
	goto S
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dP + 1
bS:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dQ {
		ap = bK
		aq = aV
		goto S
	}
	dR = dQ
	bL = bK
	dS = aV
	goto R
Q:
	if ao < 3 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gL = m.G1
	gM = m.G25
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+98363, b+48)
	a = m.M
	goto aC
a1:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dL == 2 {
		goto bR
	}
	ao = dL
	goto Q
bT:
	bJ = 0
	dM = 1335
	if ao < bJ {
		b0 = dM
		b1 = bJ
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	dN = m.G1
	if ao == 1 {
		goto bU
	}
	dO = 24710
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + dO
	gP = m.G25
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, dN+49421, b+64)
	a = m.M
	b0 = dM
	b1 = bJ
	goto D
bU:
	dO = 98896
	goto bV
bQ:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ar == 0 {
		ff = 1
		goto az
	}
	dX = 0
	gT = m.T0[bM].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gU = Fn8223(m, gT, 2)
	a = m.M
	if !(dX <= gU) {
		az = dX
		aA = l
		aB = ar
		aC = n
		aD = C
		aE = 1335
		aF = p
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dY {
		e = ar
		f = C
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		e = ar
		f = C
		goto l
	}
	d0 = p
	d1 = ar
	d2 = C
	goto T
E:
	Z = bZ
	aa = e
	ab = f
	goto b
aD:
	bZ = 1336
	goto E
a4:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	d9 = 0
	aX = m.Env.PyObject_VectorcallMethod(m, g0, b+200, int32(-2147483646), d9)
	a = m.M
	if aX == d9 {
		goto aD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto m
V:
	gY = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= gY {
		goto m
	}
	goto aD
e:
	a2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a2 != 0 {
		goto bW
	}
	Z = 1340
	aa = t
	ab = G
	goto b
X:
	t = e
	G = f
	goto e
Y:
	bZ = 1337
	goto E
a6:
	ec = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ec < 0 {
		goto Y
	}
	ed = ec
	goto a7
aE:
	U = D
	V = e
	W = f
	X = 1337
	Y = 0
	goto i
a8:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bX
	}
	g7 = m.G11
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, eg, g8)
	a = m.M
	if g9 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	eh = Fn7969(m, bO)
	a = m.M
	if eh == 0 {
		goto aE
	}
	E = eh
	goto Z
a9:
	ek = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	if ej != 1 {
		goto X
	}
	eo = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[401])))
	bP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[405])))
	hb = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, ha, bP, hb)
	a = m.M
	if at == 0 {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		x = at
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ep + 1
	x = at
aH:
	hf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hg = m.G43
	if hf == hg {
		goto bZ
	}
	T = 0
	au = x
	ew = b + 204
	ex = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = T
	i = Fn7958(m, au, ew, ex)
	a = m.M
	if T == 0 {
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ey {
		goto F
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ez
	if ez != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	eA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	if i == 0 {
		goto G
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hh = m.G21
	if eC == hh {
		goto b1
	}
	hi = m.G20
	if eC != hi {
		goto b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eD != 2 {
		av = eD
		goto aJ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eF {
		eG = eE
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF + 1
	hj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eG = hj
b3:
	bS = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if eH <= 1073741823 {
		eO = eH
		bV = bS
		eP = aY
		goto aK
	}
	aw = bS
	ax = aY
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		s = aw
		k = ax
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR == 0 {
		eW = aw
		eX = i
		eY = ax
		goto aM
	}
	s = aw
	k = ax
o:
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eZ {
		goto aN
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aN:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto aO
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e2
	if e2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = m.G20
	if hu != hv {
		goto b4
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e3 <= a0 {
		goto aP
	}
	if a0 <= e3>>1 {
		goto aP
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e4 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0 + 1
	hw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hw+a0<<2))) = k
	t = s
	G = k
	goto e
G:
	bZ = 1338
	goto E
bY:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto b6
	}
	hc = m.G11
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_GivenExceptionMatches(m, eq, hd)
	a = m.M
	if he == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	er = Fn7969(m, bP)
	a = m.M
	if er == 0 {
		goto G
	}
	x = er
	goto aH
bZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < es {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = es + 1
b7:
	et = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < et {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = et + 1
b8:
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto aQ
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	T = bR
	au = bQ
	ew = b + 200
	ex = 2
	goto b0
H:
	a3 = 0
	a4 = e
	a5 = i
	a6 = f
	a7 = bX
	a8 = bY
	goto k
aR:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	hA = Fn8220(m)
	a = m.M
	if hA != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8
	fb = m.G1
	if F != 0 {
		goto ca
	}
	fc = 24710
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb + fc
	hB = m.G25
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, fb+49421, b+32)
	a = m.M
b9:
	H = 0
	I = e
	J = f
	K = F
	L = 1338
	N = 0
	goto c
aM:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	s = eW
	k = eY
	goto o
cc:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		goto aT
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eT
	if eT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	hr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(hr)+112))
	F = m.T0[bW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if F != 0 {
		goto cd
	}
	e8 = 0
	goto aR
aU:
	bX = 0
	bY = 1338
	goto H
b2:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto cc
	}
	goto aU
aK:
	*(*int32)(unsafe.Add(a, uint32(bV))) = eO + 1
	aw = bV
	ax = eP
	goto aL
ce:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eM + 1
cf:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741824 <= eN {
		aw = bU
		ax = aZ
		goto aL
	}
	eO = eN
	bV = bU
	eP = aZ
	goto aK
aJ:
	if av < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hk = m.G1
	hl = m.G25
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+98363, b)
	a = m.M
	goto aU
b1:
	eI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eI == 2 {
		goto ce
	}
	av = eI
	goto aJ
cg:
	bT = 0
	eJ = 1338
	if av < bT {
		bX = bT
		bY = eJ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	eK = m.G1
	if av == 1 {
		goto ch
	}
	eL = 24710
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	ho = m.G25
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, eK+49421, b+16)
	a = m.M
	bX = bT
	bY = eJ
	goto H
ch:
	eL = 98896
	goto ci
cd:
	ay = m.T0[bW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ay == 0 {
		e8 = 1
		goto aR
	}
	hs = m.T0[bW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ht = Fn8223(m, hs, 2)
	a = m.M
	if !(0 <= ht) {
		a9 = ay
		ba = e
		bb = f
		bc = F
		bd = 1338
		be = q
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eU {
		s = ay
		k = F
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eV
	if eV != 0 {
		s = ay
		k = F
		goto o
	}
	eW = ay
	eX = q
	eY = F
	goto aM
aV:
	Z = 1339
	aa = s
	ab = k
	goto b
b4:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	e5 = 0
	a1 = m.Env.PyObject_VectorcallMethod(m, hz, b+200, int32(-2147483646), e5)
	a = m.M
	if a1 == e5 {
		goto aV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		t = s
		G = k
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		t = s
		G = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	t = s
	G = k
	goto e
aP:
	hx = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= hx {
		t = s
		G = k
		goto e
	}
	goto aV
ca:
	fc = 98896
	goto cb
bW:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = c
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fe + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = t
	bi = a2
	bj = t
	ac = G
	goto p
bN:
	fj = 98896
	goto bO
}
func Fn9744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bA, eZ, e0, e1, e2, bB, bC int64
	var e3, b, aV, e4, aW, aX, bD, aY, bE, aZ, bF, a0, bG, e5, e6, bH int32
	var e7, bI, e8, bJ, a1, bK, e9, af, bL, a2, bM, fa, bN, fb, bO, a3 int32
	var fc, ag, fd, fe, ff, ah, bP, bQ, E, ai, bR, bS, aj, bT, bU, bV int32
	var ak, bW, a4, a5, a6, a7, bX, fg, bY, fh, bZ, a8, fi, al, b0, a9 int32
	var fj, b1, fk, b2, y, g, s, f, b3, fl, b4, fm, ba, fn, Q, b5 int32
	var F, fo, b6, b7, b8, fp, fq, fr, am, b9, ca, an, cb, cc, ao, cd int32
	var ce, cf, cg, fs, ft, fu, fv, fw, ch, t, fx, ci, fy, cj, fz, fA int32
	var R, fB, ck, cl, cm, fC, cn, fD, co, fE, d, cp, fF, fG, cq, bb int32
	var cr, cs, ct, fH, fI, fJ, fK, fL, fM, fN, fO, S, cu, z, fP, fQ int32
	var c, bc, cv, cw, cx, bd, fR, fS, e, cy, cz, cA, cB, fT, ap, fU int32
	var fV, fW, cC, fX, cD, cE, fY, fZ, f0, f1, cF, cG, f2, cH, cI, f3 int32
	var cJ, f4, cK, f5, cL, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, be int32
	var gg, cM, gh, cN, cO, cP, gi, cQ, cR, gj, gk, cS, gl, cT, cU, gm int32
	var gn, cV, gp, cW, cX, gq, gr, cY, cZ, gs, c0, gt, c1, gu, c2, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, p, bf, T, gF, bg, bh, aq int32
	var c3, u, c4, c5, gG, A, c6, gH, gI, ar, c7, c8, c9, da, db, dc int32
	var gJ, gK, gL, gM, dd, de, df, dg, bi, gN, gO, w, dh, di, gP, bj int32
	var gQ, dj, gR, gS, gT, gU, B, dk, dl, bk, gV, C, dm, gW, gX, as int32
	var dn, do, dp, dq, dr, ds, dt, bl, gY, D, du, gZ, g0, at, dv, dw int32
	var dx, dy, dz, dA, bm, g1, g2, q, dB, dC, g3, g4, g5, g6, dD, dE int32
	var au, av, bn, dF, dG, dH, dI, dJ, dK, bo, g7, g8, n, dL, dM, dN int32
	var g9, ha, dO, dP, dQ, dR, aw, hb, dS, hc, ax, bp, ay, az, dT, l int32
	var aA, U, o, v, hd, he, dU, hf, bq, dV, br, dW, dX, bs, bt, dY int32
	var dZ, hg, hh, hi, d0, d1, aB, x, d2, d3, d4, hj, bu, hk, V, d5 int32
	var d6, hl, hm, hn, d7, r, d8, ho, hp, G, bv, d9, ea, eb, hq, hr int32
	var hs, ht, hu, hv, hw, hx, ec, ed, hy, H, I, hz, hA, bw, bx, ee int32
	var ef, eg, eh, W, J, ei, ej, aC, ek, el, em, en, eo, ep, eq, er int32
	var X, es, et, eu, K, aD, aE, aF, aG, ev, ew, aH, aI, aJ, aK, aL int32
	var ex, ey, ez, eA, eB, Y, L, Z, aa, ab, ac, eC, eD, aM, aN, aO int32
	var aP, aQ, eE, eF, eG, eH, h, i, j, k, eI, N, ad, O, P, eJ int32
	var eK, eL, eM, eN, eO, aR, eP, eQ, aS, eR, eS, aT, eT, eU, aU, eV int32
	var eW, ae int32
	var hB, hC, hD, eX, by, hE, eY, bz, hF, hG float64
	_, _, _, _, _ = ff, fo, fr, ge, gD
	bA = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bA
	aV = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e4
	eZ = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto r
	}
	if aW == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 62017
	fo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	b6 = F + 5792
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	if l2 < 1 {
		goto aM
	}
	b7 = 4
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	if l2 < 1 {
		goto aO
	}
	b8 = F + 24710
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	fp = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, F+98279, b)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	cf = m.G1
	Fn9635(m, cf+62001, 56, cf+1124)
	a = m.M
	ae = 0
g:
	m.G0 = b + 144
	return ae
v:
	if P == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eJ {
		goto w
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eK
	if eK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eL {
		goto x
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eM
	if eM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		goto y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
y:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto z
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto A
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		ae = N
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		ae = N
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		ae = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ae = N
	goto g
a:
	eI = m.G1
	Fn9635(m, eI+62001, j, eI+1124)
	a = m.M
	N = 0
	ad = h
	O = i
	P = k
	goto v
T:
	eH = 0
	h = eG
	i = eH
	j = 59
	k = eH
	goto a
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		h = aN
		i = aO
		j = aP
		k = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	h = aN
	i = aO
	j = aP
	k = aQ
	goto a
h:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto V
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if Y == 0 {
		h = Z
		i = aa
		j = ab
		k = ac
		goto a
	}
	aM = Y
	aN = Z
	aO = aa
	aP = ab
	aQ = ac
	goto U
W:
	Y = 0
	L = ex
	Z = ey
	aa = eB
	ab = ez
	ac = eA
	goto h
B:
	if aH != 0 {
		ex = aH
		ey = aI
		ez = aJ
		eA = aK
		eB = aL
		goto W
	}
	h = aI
	i = aL
	j = aJ
	k = aK
	goto a
i:
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	aH = aD
	aI = aE
	aJ = aF
	aK = aG
	aL = 0
	goto B
j:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = m.G36
	fG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[410])))
	if cp != fF {
		goto aQ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb&1 == 0 {
		goto aR
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		z = g
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
	z = g
Y:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[411])))
	c = m.Env.PyNumber_Multiply(m, fQ, z)
	a = m.M
	if c != 0 {
		goto aS
	}
	bc = 0
	Y = bc
	L = z
	Z = d
	aa = bc
	ab = 60
	ac = bc
	goto h
C:
	fx = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[412])))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cj == 0 {
		goto aT
	}
	fz = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	R = fz
aU:
	fB = m.G5
	if R != 0 {
		goto aV
	}
	ck = 0
	K = t
	aD = ck
	aE = fB
	aF = 59
	aG = ck
	goto i
aW:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aX
	}
	fs = m.G11
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.G5
	fv = m.Env.PyErr_GivenExceptionMatches(m, cg, ft)
	a = m.M
	if fv == 0 {
		eG = fu
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	fw = m.G5
	ch = Fn9658(m, ba)
	a = m.M
	if ch == 0 {
		eG = fw
		goto T
	}
	t = ch
	goto C
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b3 + 1
aY:
	fl = m.G5
	if y != fl {
		d = y
		goto j
	}
	b4 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[413])))
	ba = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[414])))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fm, ba, fn)
	a = m.M
	if Q == 0 {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		t = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5 + 1
	t = Q
	goto C
N:
	E = 0
	switch l2 + -1 {
	case 0:
		a4 = E
		a5 = E
		a6 = E
		goto Z
	case 1:
		bU = E
		bV = E
		goto aa
	case 2:
		bS = E
		goto ab
	case 3:
		goto aZ
	default:
		goto aJ
	}
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ah == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
O:
	e5 = m.G1
	e6 = Fn9724(m, l3, l1+l2<<2, b+112, b+96, l2, aW, e5+62017)
	a = m.M
	if e6 < 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bH != 0 {
		a1 = bH
		goto a0
	}
	e7 = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < bI {
		goto a1
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = bI + 1
a1:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	a1 = bJ
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bK != 0 {
		a2 = bK
		goto a2
	}
	e9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[415])))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a2 = af
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM != 0 {
		a3 = bM
		goto a4
	}
	fa = m.G30
	bN = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < bN {
		goto a5
	}
	fb = m.G30
	*(*int32)(unsafe.Add(a, uint32(fb))) = bN + 1
a5:
	bO = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	a3 = bO
a4:
	if l2 != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fc != 0 {
		y = a1
		g = a2
		s = a3
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag + 62017
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag + 98896
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, ag+98279, b+64)
	a = m.M
	goto r
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	goto O
Q:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	goto P
R:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	goto Q
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bD + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	goto R
Z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	if a4 != 0 {
		a8 = a4
		goto bb
	}
	fg = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bY {
		goto bc
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY + 1
bc:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	a8 = bZ
bb:
	if a5 != 0 {
		a9 = a5
		goto bd
	}
	fi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[415])))
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	a9 = al
bd:
	if a6 != 0 {
		y = a8
		g = a9
		s = a6
		goto k
	}
	fj = m.G30
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < b1 {
		goto bf
	}
	fk = m.G30
	*(*int32)(unsafe.Add(a, uint32(fk))) = b1 + 1
bf:
	b2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	y = a8
	g = a9
	s = b2
	goto k
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	a4 = ak
	a5 = bU
	a6 = bV
	goto Z
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bT + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	bU = aj
	bV = bS
	goto aa
aZ:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bR {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	bS = ai
	goto ab
aK:
	b6 = F + 6863
	goto aL
aM:
	b7 = 1
	goto aN
aO:
	b8 = F + 98896
	goto aP
aT:
	fA = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	R = fA
	goto aU
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	fC = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < cn {
		d = R
		goto j
	}
	fD = m.G5
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = co
	if co != 0 {
		d = R
		goto j
	}
	fE = m.G5
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	d = R
	goto j
l:
	if S != 0 {
		z = S
		goto Y
	}
	cu = 0
	h = d
	i = cu
	j = 60
	k = cu
	goto a
aQ:
	fM = m.G35
	if cp != fM {
		goto bj
	}
	hB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fN = m.Env.PyFloat_FromDouble(m, base.F64_mul(hB, float64(4)))
	a = m.M
	S = fN
	goto l
aR:
	if bb&-8 != 8 {
		goto bk
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bb&2 != 0 {
		goto bl
	}
	ct = cs
bm:
	fH = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ct)<<2)
	a = m.M
	S = fH
	goto l
bk:
	fI = m.G36
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	fL = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	S = fL
	goto l
bl:
	ct = 0 - cs
	goto bm
bj:
	fO = m.Env.PyNumber_Multiply(m, g, cq)
	a = m.M
	S = fO
	goto l
aS:
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cx + 1
bn:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	e = m.Env.PyObject_VectorcallMethod(m, fS, b+112, int32(-2147483647), bd)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cA = 61
	if e == 0 {
		h = d
		i = bd
		j = cA
		k = c
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = m.G35
	if cB != fT {
		goto bo
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = m.G35
	if ap != fU {
		goto bp
	}
	hC = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fV = m.Env.PyFloat_FromDouble(m, base.F64_add(hC, hD))
	a = m.M
	p = fV
b:
	if p == 0 {
		goto c
	}
	T = p
m:
	gF = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = gF
	aq = T
bq:
	if 1073741823 < bh {
		u = aq
		goto n
	}
	c3 = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		u = aq
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = aq
n:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	c5 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gG
	A = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[418])))
	if A == c4 {
		goto br
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c6 + 1
bs:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[419])))
	ar = m.Env.PyObject_Vectorcall(m, gI, b+112|4, int32(-2147483647), A)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		goto af
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	if ar != 0 {
		goto bt
	}
	h = d
	i = 0
	j = cA
	k = c
	goto a
c:
	aM = e
	aN = d
	aO = 0
	aP = 61
	aQ = c
	goto U
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = bg
	aq = e
	goto bq
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	T = c
	goto m
bo:
	gf = m.G36
	if cB != gf {
		goto bu
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = m.G36
	if be != gg {
		goto bv
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = gh * (1 - cM&3)
	if cN != 0 {
		goto bx
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO <= 1073741823 {
		goto by
	}
	u = e
	goto n
bp:
	fW = m.G36
	if ap != fW {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cC) {
		goto bA
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cD = fX * (1 - cC&3)
	if cD != 0 {
		goto bB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE < 1073741824 {
		bf = cE
		goto D
	}
	T = c
	goto m
bz:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if f0&1 == 0 {
		goto E
	}
	f1 = m.G35
	cF = *(*int32)(unsafe.Add(a, uint32(f1)+48))
	if cF == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == 0 {
		goto E
	}
	f2 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = f2
	goto b
F:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_add(by, hE))
	a = m.M
	p = fZ
	goto b
bB:
	by = base.F64_convert_i32_s(cD)
	goto F
bA:
	eX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		by = eX
		goto F
	}
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		by = float64(-1)
		goto F
	}
	goto c
E:
	cH = *(*int32)(unsafe.Add(a, uint32(ap)+48))
	if cH == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI == 0 {
		goto o
	}
	f3 = m.G41
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if f3 != cJ {
		p = cJ
		goto b
	}
	f4 = m.G41
	cK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cK {
		goto o
	}
	f5 = m.G41
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cL
	if cL != 0 {
		goto o
	}
	f6 = m.G41
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	gc = m.G10
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+98679, b+32)
	a = m.M
	goto c
bu:
	gE = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	p = gE
	goto b
G:
	cY = *(*int32)(unsafe.Add(a, uint32(be)+48))
	if cY == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ == 0 {
		goto p
	}
	gs = m.G41
	c0 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gs != c0 {
		p = c0
		goto b
	}
	gt = m.G41
	c1 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < c1 {
		goto p
	}
	gu = m.G41
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = c2
	if c2 != 0 {
		goto p
	}
	gv = m.G41
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	gw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gx
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	gB = m.G10
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, gA+98679, b+48)
	a = m.M
	goto c
bv:
	gn = m.G35
	if be != gn {
		goto G
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cV) {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cW = gp * (1 - cV&3)
	if cW != 0 {
		goto bD
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX <= 1073741823 {
		goto bE
	}
	u = e
	goto n
ai:
	gl = m.G36
	cT = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	if cT == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 0 {
		goto G
	}
	gm = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	p = gm
	goto b
bw:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gk&1 == 0 {
		goto ai
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS < 1073741824 {
		bf = cS
		goto D
	}
	T = c
	goto m
bx:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cP) {
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cQ = gi * (1 - cP&3)
	if cQ != 0 {
		goto bF
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cR {
		T = c
		goto m
	}
	bf = cR
	goto D
by:
	bg = cO + 1
	goto ah
bF:
	gj = m.Env.PyLong_FromSsize_t(m, cQ+cN)
	a = m.M
	p = gj
	goto b
H:
	hF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(bz, hF))
	a = m.M
	p = gr
	goto b
bD:
	bz = base.F64_convert_i32_s(cW)
	goto H
bC:
	eY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eY, float64(-1)) != 0 {
		bz = eY
		goto H
	}
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto c
	}
	bz = float64(-1)
	goto H
bE:
	bg = cX + 1
	goto ah
aj:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	if dH != 0 {
		goto bG
	}
	X = 0
I:
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		N = es
		ad = d
		O = X
		P = c
		goto v
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	N = eu
	ad = d
	O = X
	P = c
	goto v
al:
	bn = 0
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		h = d
		i = bn
		j = au
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = d
	i = bn
	j = au
	k = c
	goto a
am:
	if df == 0 {
		goto bH
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
bI:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	w = m.Env.PyObject_VectorcallMethod(m, gO, b+112, int32(-2147483647), bi)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		goto an
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if w != 0 {
		goto bJ
	}
	h = d
	i = bi
	j = 63
	k = c
	goto a
br:
	au = 61
	av = u
	goto al
bt:
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	gJ = m.G31
	if s == gJ {
		goto ap
	}
	gK = m.G30
	if s == gK {
		goto ap
	}
	gL = m.G5
	if s != gL {
		goto bK
	}
ap:
	gM = m.G31
	df = base.B2i32(s == gM)
	goto am
bK:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dd <= de {
		df = de
		goto am
	}
	h = d
	i = dd
	j = 62
	k = c
	goto a
d:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
bL:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	q = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483647), bm)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if q != 0 {
		goto bM
	}
	h = d
	i = bm
	j = 66
	k = c
	goto a
ar:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	gY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[422])))
	if D == bl {
		goto bN
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = du + 1
bO:
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[419])))
	at = m.Env.PyObject_Vectorcall(m, g0, b+116, int32(-2147483648), D)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	if at != 0 {
		goto bP
	}
bN:
	h = d
	i = bl
	j = 65
	k = c
	goto a
bJ:
	gP = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[423])))
	gQ = m.G5
	if bj == gQ {
		goto bQ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	gS = m.G17
	if dj == gS {
		goto at
	}
	if gR&268435456 == 0 {
		goto at
	}
bQ:
	gT = m.Env.PyNumber_Remainder(m, bj, w)
	a = m.M
	B = gT
bR:
	if B != 0 {
		goto bS
	}
	au = 63
	av = w
	goto al
at:
	gU = m.Env.PyUnicode_Format(m, bj, w)
	a = m.M
	B = gU
	goto bR
bS:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto au
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	gV = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[422])))
	if C == bk {
		dr = B
		goto bT
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
bU:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[419])))
	as = m.Env.PyObject_Vectorcall(m, gX, b+116, int32(-2147483647), C)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto aw
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	if as != 0 {
		goto bV
	}
	dr = 0
bT:
	aH = dr
	aI = d
	aJ = 63
	aK = c
	aL = bk
	goto B
bV:
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ds {
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dt
	if dt == 0 {
		dz = as
		goto ar
	}
	goto d
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto d
	}
	dz = at
	goto ar
bM:
	g3 = m.G31
	if q == g3 {
		goto ax
	}
	g4 = m.G30
	if q == g4 {
		goto ax
	}
	g5 = m.G5
	if q != g5 {
		goto bW
	}
ax:
	g6 = m.G31
	dH = base.B2i32(q == g6)
	goto aj
bW:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dD <= dE {
		dH = dE
		goto aj
	}
	K = q
	aD = dD
	aE = d
	aF = 66
	aG = c
	goto i
ay:
	ex = l
	ey = d
	ez = 68
	eA = c
	eB = x
	goto W
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bX:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	n = m.Env.PyObject_VectorcallMethod(m, g8, b+112, int32(-2147483647), bo)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if n == 0 {
		h = d
		i = bo
		j = 67
		k = c
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G20
	if dN == g9 {
		goto bY
	}
	ha = m.G21
	if dN != ha {
		goto bZ
	}
bY:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if dO <= 1073741823 {
		goto b0
	}
	l = n
	aA = 0
	U = 0
J:
	o = 0
	v = aA
K:
	if U != 0 {
		goto b1
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = m.G20
	dU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hd != he {
		goto b2
	}
	if dU <= v {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(hf+v<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dV < 1073741824 {
		dX = dV
		bs = bq
		goto aA
	}
	bt = bq
aB:
	aB = v + 1
	x = bt
b3:
	if o == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	d4 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[413])))
	bu = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[425])))
	hk = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bu, hk)
	a = m.M
	if V == 0 {
		goto b4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		r = V
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
	r = V
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ho = m.G36
	hp = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[426])))
	if d8 != ho {
		goto b5
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bv&1 == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d9 {
		I = G
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = d9 + 1
	I = G
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hA = m.G43
	if hz == hA {
		goto b7
	}
	W = r
	J = 0
	ei = -2147483644
	ej = b + 112 | 4
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	aC = Fn9657(m, W, ej, ei)
	a = m.M
	if J == 0 {
		goto M
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto M
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	if aC != 0 {
		goto b9
	}
	aH = l
	aI = d
	aJ = 68
	aK = c
	aL = x
	goto B
aG:
	if 1073741823 < bp {
		l = ax
		aA = ay
		U = az
		goto J
	}
	dT = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		l = ax
		aA = ay
		U = az
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = ax
	aA = ay
	U = az
	goto J
bZ:
	dR = 67
	aw = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aw != 0 {
		goto ca
	}
	K = n
	aD = 0
	aE = d
	aF = dR
	aG = c
	goto i
b0:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	dQ = 0
	ax = n
	bp = dP
	ay = dQ
	az = dQ
	goto aG
ca:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hb)+112))
	if dS == 0 {
		K = n
		aD = aw
		aE = d
		aF = dR
		aG = c
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = aw
	bp = hc
	ay = -1
	az = dS
	goto aG
q:
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		X = o
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d1
	if d1 != 0 {
		X = o
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	X = o
	goto I
b1:
	dY = m.T0[U].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dY != 0 {
		aB = v
		x = dY
		goto b3
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto q
	}
	hg = m.G22
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = Fn9659(m, dZ, hh)
	a = m.M
	if hi != 0 {
		goto cb
	}
	Y = 0
	L = l
	Z = d
	aa = o
	ab = 67
	ac = c
	goto h
aA:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dX + 1
	bt = bs
	goto aB
b2:
	if dU <= v {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+16+v<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dW {
		bt = br
		goto aB
	}
	dX = dW
	bs = br
	goto aA
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b4:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto cc
	}
	hl = m.G11
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, d6, hm)
	a = m.M
	if hn == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d7 = Fn9658(m, bu)
	a = m.M
	if d7 == 0 {
		goto ay
	}
	r = d7
	goto aC
e:
	if H != 0 {
		I = H
		goto aD
	}
	Y = r
	L = l
	Z = d
	aa = x
	ab = 68
	ac = c
	goto h
cd:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ea != 0 {
		goto ce
	}
	ed = ec
cf:
	hy = m.Env.PyLong_FromLong(m, ed+1)
	a = m.M
	H = hy
	goto e
b5:
	hv = m.G35
	if d8 != hv {
		goto cg
	}
	hG = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hw = m.Env.PyFloat_FromDouble(m, base.F64_add(hG, float64(1)))
	a = m.M
	H = hw
	goto e
b6:
	ea = bv & 2
	eb = int32(uint32(bv) >> 3)
	if eb == 1 {
		goto cd
	}
	if eb != 2 {
		goto ch
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	bB = e1<<30 | e2
	if ea != 0 {
		goto ci
	}
	bC = bB
cj:
	hq = m.Env.PyLong_FromLongLong(m, bC+1)
	a = m.M
	H = hq
	goto e
ch:
	hr = m.G36
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+48))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	H = hu
	goto e
ci:
	bC = 0 - bB
	goto cj
cg:
	hx = m.Env.PyNumber_Add(m, g, G)
	a = m.M
	H = hx
	goto e
ce:
	ed = 0 - ec
	goto cf
b7:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ee {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ee + 1
ck:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cl:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto aH
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	W = bw
	J = bx
	ei = 5
	ej = b + 112
	goto b8
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		o = x
		v = aB
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		o = x
		v = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	o = x
	v = aB
	goto K
}
