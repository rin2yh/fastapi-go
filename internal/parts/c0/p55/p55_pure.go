//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p54"
	"unsafe"
)

func Fn364(m *base.Module, l0 int32) int32 {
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
	m.Env.PyErr_SetString(m, cY, cW+123049)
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
	aZ = m.Env.PyImport_AddModuleRef(m, aY+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4]))) = aZ
	if aZ == 0 {
		f = af
		e = 1
		goto a
	}
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+78811)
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
	c1 = m.Env.PyObject_SetAttrString(m, cZ, ag+104650, c0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai + 93171
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 61061
	a4 = b + 32
	c3 = m.Env.PyOS_snprintf(m, a4, int32(200), ai+91543, b)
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
	ba = m.Env.PyBytes_FromStringAndSize(m, a9+123923, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7]))) = ba
	if ba == 0 {
		f = a8
		e = 1
		goto a
	}
	bb = 0
	bc = m.G1
	bd = m.Env.PyUnicode_FromStringAndSize(m, bc+123923, bb)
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
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+131072+al))))
	y = bf
	Q = c7 | 65280
	p = al + 1
T:
	if Q&1 == 0 {
		goto U
	}
	c8 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+131072+p))))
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
	m.Env.PyErr_SetString(m, df, dd+89834)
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
	bi = da + 131072 + p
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
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+131072+p+2))))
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
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+130032+U+-108))))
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
	*(*int32)(unsafe.Add(a, uint32(dj+898292+U))) = br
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk+898292+au)))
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
	av = bw + 899432
	aw = bw + 132960
ac:
	if 119 < uint32(V) {
		goto ad
	}
	dn = m.G1
	do = int32(*(*int8)(unsafe.Add(a, uint32(dn+133072+V))))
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
	dy = m.Env.PyDict_GetItemString(m, ay, dx+93171)
	a = m.M
	if dy != 0 {
		goto ag
	}
	bA = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[0])))
	dA = m.Env.PyDict_SetItemString(m, ay, bA+93171, dz)
	a = m.M
	if dA < 0 {
		goto e
	}
ag:
	dB = Fn365(m)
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
	aI = m.Env.PyCode_NewEmpty(m, cc+2843, cc+93166, e)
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
	m.Env.PyErr_SetString(m, gZ, gX+93166)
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
	cl = m.Env.PyCode_NewEmpty(m, ck+2843, ck+93166, e)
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
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 84486
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 30434
	e5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aI
	}
	bM = G + 6331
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
	e8 = m.Env.PyErr_Format(m, e7, G+123345, b)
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
	Fn388(m, eV+84467, 3621, eV+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 84486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 30434
	gJ = m.G10
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, a1+123345, b+32)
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
	Fn388(m, eA+84467, l, eA+2422)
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
	eY = Fn524(m, l3, l1+l2<<2, b+80, ba, b+64, l2, a6, eX+84486, ba)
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
	bM = G + 7301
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
	bT = Fn410(m, bf)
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
	co = Fn399(m, J, cl, cm)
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
	cg = Fn410(m, bi)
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
	cP = Fn546(m, h, fM, -1)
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
	cK = Fn423(m, fI)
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
	D = Fn382(m, fY)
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
	K = Fn382(m, f6)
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
	L = Fn382(m, ga)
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
	dF = Fn573(m, x, y)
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
	N = Fn382(m, gk)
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
	O = Fn382(m, gp)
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
	P = Fn382(m, gt)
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
	Q = Fn382(m, gx)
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
	R = Fn382(m, gF)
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
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, gc, b, cg, aG, ch, ba, ci, bb, cj, bc, ck, bd, gd, ge, be int32
	var cl, bf, cm, bg, cn, aH, gf, gg, gh, bh, gi, gj, co, cp, bi, bj int32
	var gk, bk, bl, K, L, gl, gm, gn, gp, cq, i, c, cr, cs, bm, ct int32
	var gq, gr, N, bn, cu, cv, cw, gs, gt, gu, gv, gw, gx, gy, gz, cx int32
	var cy, gA, I, x, d, cz, cA, gB, gC, cB, bo, ab, aI, bp, cC, cD int32
	var cE, aJ, gD, gE, cF, gF, bq, br, cG, cH, cI, D, gG, j, O, P int32
	var gH, gI, Q, cJ, cK, cL, cM, k, cN, cO, aK, cP, cQ, gJ, gK, cR int32
	var gL, gM, gN, l, cS, R, bs, cT, y, cU, cV, cW, cX, cY, aL, cZ int32
	var c0, bt, gO, gP, c1, c2, gQ, gR, gS, S, aM, c3, c4, c5, c6, c7 int32
	var c8, gT, bu, gU, ac, c9, da, gV, gW, gX, bv, gY, bw, db, gZ, g0 int32
	var aN, dc, g1, bx, g2, ad, dd, de, g3, g4, g5, df, A, T, dg, g6 int32
	var g7, g8, ae, dh, di, dj, g9, ha, by, bz, dk, dl, dm, dn, af, U int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, aO, ag, dx, dy, dz, dA, bA int32
	var F, bB, V, hb, hc, hd, ah, dB, dC, he, hf, aP, bC, dD, dE, dF int32
	var dG, ai, W, dH, dI, aQ, dJ, dK, dL, dM, dN, dO, dP, bD, dQ, dR int32
	var dS, z, dT, dU, hg, bE, hh, aj, dV, dW, hi, hj, hk, dX, E, hl int32
	var hm, aR, bF, dY, dZ, d0, d1, ak, d2, d3, d4, G, aS, d5, d6, bG int32
	var d7, d8, d9, hn, bH, ho, al, ea, eb, hp, hq, hr, bI, H, hs, ht int32
	var aT, bJ, ec, ed, ee, ef, am, eg, X, eh, an, ei, ej, ek, el, bK int32
	var em, en, hu, bL, hv, ao, eo, ep, hw, hx, hy, eq, B, er, es, ap int32
	var hz, hA, aU, bM, et, eu, ev, ew, aq, ex, ey, ez, bN, aV, eA, eB int32
	var eC, eD, eE, eF, eG, eH, bO, eI, bP, aW, aX, bQ, bR, bS, eJ, hB int32
	var bT, hC, ar, eK, aY, eL, hD, hE, hF, eM, C, bU, eN, as, hG, hH int32
	var bV, bW, eO, eP, eQ, eR, eS, Y, at, eT, hI, hJ, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, bX, bY, bZ, e2, e3, e4, e5, e6, e7, b0, e8, au int32
	var e9, fa, fb, fc, av, fd, fe, ff, J, aZ, fg, fh, fi, fj, b1, b2 int32
	var b3, b4, b5, b6, fk, Z, b7, b8, b9, ca, cb, cc, cd, ce, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, aa, e, f, n, o, g, p, q, h int32
	var r, s, t, u, v, w, a0, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, aw, a1, a2, ax, ay, az, aA, aB, aC, aD, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, a3, fX int32
	var fY, a4, fZ, f0, a5, f1, f2, aE, a6, hK, hL, hM, a7, f3, f4, a8 int32
	var f5, f6, a9, f7, f8, f9, aF int32
	var hN, hO, hP, hQ, ga, gb int64
	var hR float64
	_, _ = gh, hM
	cf = 0
	gc = m.G0
	b = gc - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cg = m.G1
	hN = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == cf {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto e
	}
	if aG == 0 {
		goto J
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 116118
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH + 30434
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aH+123345, b)
	a = m.M
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
k:
	f9 = m.G1
	Fn388(m, f9+116107, 5855, f9+2422)
	a = m.M
	aF = 0
g:
	m.G0 = b + 96
	return aF
e:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 116118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 30434
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, a6+123345, b+32)
	a = m.M
	goto e
aR:
	aE = L + 2
	goto b
aS:
	aE = L + 3
	goto b
aT:
	aE = l2 + bj
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aV:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gq = m.G36
	gr = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[269])))
	if ct != gq {
		goto aW
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bn&1 == 0 {
		goto aX
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		d = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	d = N
M:
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = m.G17
	if gB != gC {
		goto aY
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	ab = c
a0:
	aI = 0
	bp = 5868
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cC == -1 {
		bq = aI
		br = bp
		goto l
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	aJ = m.Env.PyLong_FromSsize_t(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	if aJ == 0 {
		bq = aI
		br = bp
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gE = m.G36
	if gD == gE {
		j = aJ
		goto P
	}
	cF = 0
	gF = Fn707(m, b+92)
	a = m.M
	if cF <= gF {
		goto a1
	}
	cG = cF
	cH = 0
	cI = bp
a2:
	D = 0
	e = D
	f = D
	n = c
	o = d
	g = cG
	p = D
	q = D
	h = cH
	r = cI
	s = D
	t = D
	u = D
	v = D
	w = D
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 == 0 {
		goto m
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fu {
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fv
	if fv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto p
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if h == 0 {
		goto q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	fE = m.G1
	Fn388(m, fE+116107, r, fE+2422)
	a = m.M
	aw = 0
	a1 = n
	a2 = o
	ax = p
	ay = q
	az = s
	aA = t
	aB = u
	aC = v
	aD = w
a3:
	if ax == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	if aD == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
s:
	if aC == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
t:
	if aB == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fN {
		goto v
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fO
	if fO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if aA == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		goto w
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if az == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	fT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	fV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fV {
		goto R
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fW
	if fW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a4 == 0 {
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fZ {
		goto z
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f0
	if f0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		aF = aw
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f1 {
		aF = aw
		goto g
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f2
	if f2 != 0 {
		aF = aw
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aF = aw
	goto g
S:
	co = 3
	cp = l2 & co
	if cp == co {
		bl = l2
		goto a4
	}
	bi = b + 80 + l2<<2
	bj = 0
a5:
	gk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gk == 0 {
		goto aT
	}
	bk = bj + 1
	if cp^bk != 3 {
		bi = bi + 4
		bj = bk
		goto a5
	}
	bl = l2 + bk
a4:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 80 + bl<<2
	L = bl
a6:
	gl = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl == 0 {
		aE = L
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if gm != 0 {
		goto a7
	}
	aE = L + 1
	goto b
aO:
	bh = 0
	gi = m.G1
	gj = Fn524(m, l3, ch, b+64, bh, b+80, l2, aG, gi+116118, bh)
	a = m.M
	if gj < bh {
		goto e
	}
	goto S
J:
	if l2 != 3 {
		goto aQ
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cl + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cm {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cm + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cn + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	goto h
K:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = 0
	gd = m.G1
	ge = Fn524(m, l3, ch, b+64, bd, b+80, l2, aG, gd+116118, bd)
	a = m.M
	if ge < bd {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto S
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cj + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	goto K
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	goto L
a7:
	gn = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if gn == 0 {
		goto aR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if gp == 0 {
		goto aS
	}
	cq = L + 4
	if cq != 3 {
		K = K + 16
		L = cq
		goto a6
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if I != 0 {
		d = I
		goto M
	}
	x = 0
	e = x
	f = x
	n = c
	o = i
	g = x
	p = x
	q = x
	h = x
	r = 5862
	s = x
	t = x
	u = x
	v = x
	w = x
	goto a
be:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cv != 0 {
		goto bf
	}
	cy = cx
bg:
	gA = m.Env.PyLong_FromLong(m, cy+2)
	a = m.M
	I = gA
	goto c
aW:
	gx = m.G35
	if ct != gx {
		goto bh
	}
	hR = *(*float64)(unsafe.Add(a, uint32(i)+8))
	gy = m.Env.PyFloat_FromDouble(m, base.F64_add(hR, float64(2)))
	a = m.M
	I = gy
	goto c
aX:
	cv = bn & 2
	cw = int32(uint32(bn) >> 3)
	if cw == 1 {
		goto be
	}
	if cw != 2 {
		goto bi
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ga = hP<<30 | hQ
	if cv != 0 {
		goto bj
	}
	gb = ga
bk:
	gs = m.Env.PyLong_FromLongLong(m, gb+2)
	a = m.M
	I = gs
	goto c
bi:
	gt = m.G36
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	I = gw
	goto c
bj:
	gb = 0 - ga
	goto bk
bh:
	gz = m.Env.PyNumber_InPlaceAdd(m, i, N)
	a = m.M
	I = gz
	goto c
bf:
	cy = 0 - cx
	goto bg
P:
	O = Fn625(m, bm, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O == 0 {
		goto T
	}
	P = Fn625(m, bm, j)
	a = m.M
	if P == 0 {
		goto T
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[270])))
	Q = Fn589(m, P, gI)
	a = m.M
	if Q != 0 {
		goto bl
	}
	cJ = 0
	fq = cJ
	fr = P
	fs = cJ
	ft = aI
bm:
	aa = 0
	e = fq
	f = fr
	n = c
	o = d
	g = fs
	p = j
	q = aa
	h = ft
	r = 5869
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	goto a
a1:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = gG
	goto P
l:
	cG = 0
	cH = bq
	cI = br
	goto a2
aY:
	bo = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	if bo != 0 {
		ab = bo
		goto a0
	}
	bq = 0
	br = 5868
	goto l
U:
	fq = fn
	fr = 0
	fs = fo
	ft = fp
	goto bm
T:
	fm = 0
	fn = fm
	fo = fm
	fp = aI
	goto U
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cK {
		goto V
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	cM = 0
	k = Fn394(m, O, Q, cM)
	a = m.M
	if k == 0 {
		fn = Q
		fo = 0
		fp = cM
		goto U
	}
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto W
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	cP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[250])))
	cR = Fn402(m, d, gK)
	a = m.M
	if 0 <= cR {
		goto bn
	}
	fk = 5871
bo:
	Z = 0
	b7 = Z
	b8 = Z
	b9 = Z
	ca = Z
	cb = aK
	cc = fk
	cd = Z
	ce = Z
Y:
	fl = 0
	e = b7
	f = b8
	n = c
	o = d
	g = b9
	p = j
	q = ca
	h = cb
	r = cc
	s = cd
	t = ce
	u = fl
	v = fl
	w = k
	goto a
bn:
	if cR == 0 {
		goto bp
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[271])))
	gN = m.G5
	l = m.Env.PyNumber_Power(m, gM, d, gN)
	a = m.M
	if l != 0 {
		goto bq
	}
	fk = 5872
	goto bo
A:
	b6 = 0
	e = b1
	f = b2
	n = c
	o = d
	g = b3
	p = j
	q = b6
	h = b4
	r = b5
	s = b6
	t = b6
	u = y
	v = l
	w = k
	goto a
Z:
	b1 = 0
	b2 = bt
	b3 = fh
	b4 = fi
	b5 = fj
	goto A
i:
	fg = 0
	fh = fg
	fi = fg
	fj = aZ
	goto Z
aa:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	e = J
	f = J
	n = fd
	o = d
	g = J
	p = j
	q = fe
	h = J
	r = ff
	s = J
	t = J
	u = y
	v = l
	w = k
	goto a
ab:
	av = 0
	e = av
	f = av
	n = z
	o = d
	g = fa
	p = j
	q = av
	h = fb
	r = fc
	s = av
	t = av
	u = y
	v = l
	w = k
	goto a
ac:
	e9 = 0
	fa = e9
	fb = e9
	fc = 5879
	goto ab
ad:
	au = 0
	e = au
	f = au
	n = z
	o = d
	g = e8
	p = j
	q = G
	h = au
	r = 5880
	s = au
	t = au
	u = y
	v = l
	w = k
	goto a
ae:
	b0 = 0
	e = b0
	f = b0
	n = z
	o = d
	g = e5
	p = j
	q = G
	h = e6
	r = e7
	s = b0
	t = an
	u = y
	v = l
	w = k
	goto a
af:
	e5 = 0
	e6 = e3
	e7 = e4
	goto ae
ag:
	e3 = 0
	e4 = 5881
	goto af
B:
	e2 = 0
	e = e2
	f = e2
	n = bP
	o = d
	g = bX
	p = j
	q = aW
	h = bY
	r = bZ
	s = aX
	t = bQ
	u = bR
	v = bS
	w = k
	goto a
ah:
	bX = 0
	bY = aK
	bZ = 5887
	goto B
C:
	bU = 0
	eN = 5887
	as = Fn590(m, aX, aW, bU)
	a = m.M
	if as == bU {
		bX = C
		bY = bU
		bZ = eN
		goto B
	}
	hG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hH = m.G43
	if hG == hH {
		goto br
	}
	eS = b + 68
	Y = 0
	at = C
	eT = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hJ
	eU = Fn399(m, at, eS, eT)
	a = m.M
	if Y == 0 {
		goto D
	}
	eV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eV {
		goto D
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eW
	if eW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto ai
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eY
	if eY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ai:
	eZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eZ {
		goto aj
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e0
	if e0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	if eU != 0 {
		aw = eU
		a1 = bP
		a2 = d
		ax = j
		ay = aW
		az = aX
		aA = bQ
		aB = bR
		aC = bS
		aD = k
		goto a3
	}
	e1 = 0
	bX = e1
	bY = e1
	bZ = eN
	goto B
bt:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bu
	}
	hD = m.G11
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, eL, hE)
	a = m.M
	if hF == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	eM = Fn410(m, bT)
	a = m.M
	if eM == 0 {
		goto ah
	}
	C = eM
	goto C
bv:
	aY = 0
	e = aY
	f = aY
	n = z
	o = d
	g = bO
	p = j
	q = bN
	h = aY
	r = 5882
	s = aY
	t = an
	u = y
	v = l
	w = k
	goto a
ak:
	eJ = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[244])))
	bT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[273])))
	hC = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bT, hC)
	a = m.M
	if ar == 0 {
		goto bt
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eK {
		C = ar
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK + 1
	C = ar
	goto C
d:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	dU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[244])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[274])))
	hh = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bE, hh)
	a = m.M
	if aj == dT {
		goto bw
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dV {
		E = aj
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV + 1
	E = aj
al:
	hl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hm = m.G43
	if hl == hm {
		goto bx
	}
	ak = E
	d2 = b + 68
	d3 = 0
	d4 = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	G = Fn399(m, ak, d2, d4)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bG
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto am
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	if G != 0 {
		goto bz
	}
	fa = bG
	fb = 0
	fc = 5879
	goto ab
an:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = dS
	goto d
ao:
	bB = 5877
	V = m.Env.PyNumber_Negative(m, y)
	a = m.M
	if V == 0 {
		aZ = bB
		goto i
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[271])))
	hd = m.G5
	ah = m.Env.PyNumber_Power(m, hc, V, hd)
	a = m.M
	if ah != 0 {
		goto bA
	}
	fh = V
	fi = 0
	fj = bB
	goto Z
bp:
	gY = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[250])))
	db = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < db {
		aN = bw
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = db + 1
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[250])))
	aN = g0
bB:
	dc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[244])))
	bx = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[273])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bx, g2)
	a = m.M
	if ad == 0 {
		goto bC
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		A = ad
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd + 1
	A = ad
ap:
	T = m.Env.PyNumber_Negative(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	dg = 5885
	if T == 0 {
		goto aq
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[271])))
	g8 = m.G5
	ae = m.Env.PyNumber_Power(m, g7, T, g8)
	a = m.M
	if ae == 0 {
		goto aq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto ar
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ha = m.G43
	if g9 == ha {
		goto bD
	}
	af = A
	U = dj
	do = b + 68
	dp = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	dq = Fn399(m, af, do, dp)
	a = m.M
	if U == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto as
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	aO = 0
	if dq != 0 {
		bP = c
		aW = aN
		aX = dq
		bQ = aO
		bR = aO
		bS = aO
		goto ak
	}
	ag = 0
	b7 = ag
	b8 = ag
	b9 = ag
	ca = aN
	cb = ag
	cc = dg
	cd = ag
	ce = aO
	goto Y
bq:
	cS = 0
	R = Fn590(m, bm, d, cS)
	a = m.M
	if R != 0 {
		goto bF
	}
	bs = 0
	cV = bs
	cW = bs
	cX = cS
	cY = bs
bG:
	aL = 0
	e = cV
	f = cW
	n = c
	o = d
	g = cX
	p = j
	q = aL
	h = cY
	r = 5873
	s = aL
	t = aL
	u = aL
	v = l
	w = k
	goto a
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	bt = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[250])))
	c1 = Fn595(m, y, gP)
	a = m.M
	if bt <= c1 {
		goto bI
	}
	aZ = 5874
	goto i
bF:
	cT = 0
	y = Fn394(m, R, k, cT)
	a = m.M
	if y != 0 {
		goto bH
	}
	cU = 0
	cV = cU
	cW = R
	cX = cT
	cY = cU
	goto bG
bI:
	if c1 == 0 {
		goto bJ
	}
	c2 = 5875
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[271])))
	gS = m.G5
	S = m.Env.PyNumber_Power(m, gR, y, gS)
	a = m.M
	if S == 0 {
		aZ = c2
		goto i
	}
	aM = Fn572(m, c, S, 1)
	a = m.M
	if aM != 0 {
		goto bK
	}
	c3 = 0
	b1 = S
	b2 = bt
	b3 = c3
	b4 = c3
	b5 = c2
	goto A
bJ:
	c8 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[244])))
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[273])))
	gU = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bu, gU)
	a = m.M
	if ac == 0 {
		goto bL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	F = ac
	goto ao
bK:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		z = aM
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 == 0 {
		dS = aM
		goto an
	}
	z = aM
	goto d
bL:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto aw
	}
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, da, gW)
	a = m.M
	if gX != 0 {
		goto bN
	}
	fd = c
	fe = 0
	ff = 5877
	goto aa
aw:
	bv = Fn410(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	if bv != 0 {
		F = bv
		goto ao
	}
	aZ = 5877
	goto i
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ax:
	bA = 0
	b7 = dy
	b8 = bA
	b9 = dz
	ca = aN
	cb = aK
	cc = dA
	cd = bA
	ce = bA
	goto Y
ay:
	dx = 0
	dy = dx
	dz = dx
	dA = 5885
	goto ax
bC:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bO
	}
	g3 = m.G11
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, de, g4)
	a = m.M
	if g5 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	df = Fn410(m, bx)
	a = m.M
	if df == 0 {
		goto ay
	}
	A = df
	goto ap
aq:
	dy = A
	dz = 0
	dA = dg
	goto ax
bD:
	by = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dk + 1
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dl {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dl + 1
bQ:
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto az
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	af = by
	U = bz
	do = b + 64
	dp = 3
	goto bE
bA:
	dB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dB {
		goto aA
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dC
	if dC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	he = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hf = m.G43
	if he == hf {
		goto bR
	}
	ai = F
	W = 0
	dH = b + 68
	dI = -2147483646
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aQ = Fn399(m, ai, dH, dI)
	a = m.M
	if W == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dL {
		goto aB
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dM
	if dM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dN {
		goto aC
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dO
	if dO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dP
	if aQ != 0 {
		goto bT
	}
	bD = 0
	b1 = bD
	b2 = bD
	b3 = dP
	b4 = bD
	b5 = bB
	goto A
bR:
	aP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dD {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dD + 1
bU:
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dE + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto aD
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	ai = aP
	W = bC
	dH = b + 64
	dI = 3
	goto bS
bT:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		z = aQ
		goto d
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		z = aQ
		goto d
	}
	dS = aQ
	goto an
bw:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bW
	}
	hi = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dW, hj)
	a = m.M
	if hk == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dX = Fn410(m, bE)
	a = m.M
	if dX == 0 {
		goto ac
	}
	E = dX
	goto al
bx:
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	bF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dY + 1
bX:
	dZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dZ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dZ + 1
bY:
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d0 {
		goto aE
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d1
	if d1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	ak = bF
	d2 = b + 64
	d3 = aR
	d4 = 3
	goto by
bz:
	d9 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[244])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[275])))
	ho = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bH, ho)
	a = m.M
	if al == 0 {
		goto bZ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ea {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ea + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	H = al
b1:
	hs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ht = m.G43
	if hs == ht {
		goto b2
	}
	am = H
	eg = b + 68
	X = 0
	eh = -2147483647
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = Fn399(m, am, eg, eh)
	a = m.M
	if X == 0 {
		goto H
	}
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ej
	if ej != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	ek = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if an == bK {
		e8 = bK
		goto ad
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = em
	en = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[244])))
	bL = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[273])))
	hv = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bL, hv)
	a = m.M
	if ao == em {
		goto b4
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eo {
		B = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo + 1
	B = ao
aG:
	er = 0
	es = 5881
	ap = Fn572(m, G, l, er)
	a = m.M
	if ap != 0 {
		goto b5
	}
	e5 = er
	e6 = B
	e7 = es
	goto ae
bZ:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aH
	}
	hp = m.G11
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, eb, hq)
	a = m.M
	if hr != 0 {
		goto b6
	}
	fd = z
	fe = G
	ff = 5880
	goto aa
aH:
	bI = Fn410(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	if bI == 0 {
		e8 = bG
		goto ad
	}
	H = bI
	goto b1
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
b2:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ec {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ec + 1
b7:
	ed = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ed {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ed + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	am = aT
	eg = b + 64
	X = bJ
	eh = 2
	goto b3
b4:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b9
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, ep, hx)
	a = m.M
	if hy == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eq = Fn410(m, bL)
	a = m.M
	if eq == 0 {
		goto ag
	}
	B = eq
	goto aG
b5:
	hz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hA = m.G43
	if hz == hA {
		goto ca
	}
	aq = B
	ex = 0
	ey = b + 68
	ez = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	bN = Fn399(m, aq, ey, ez)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV == 0 {
		goto I
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		goto I
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eB
	if eB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aJ:
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aK:
	if bN != 0 {
		goto cc
	}
	e3 = 0
	e4 = es
	goto af
ca:
	aU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = et + 1
cd:
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eu {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eu + 1
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto aL
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	aq = bM
	ex = aU
	ey = b + 64
	ez = 3
	goto cb
cc:
	eG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	bO = 0
	eI = Fn572(m, k, l, bO)
	a = m.M
	if eI == bO {
		goto bv
	}
	bP = z
	aW = bN
	aX = eI
	bQ = an
	bR = y
	bS = l
	goto ak
br:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eO {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eO + 1
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eP {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eP + 1
cg:
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto aN
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	eS = b + 64
	Y = bW
	at = bV
	eT = 3
	goto bs
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj + 42150
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj + 30434
	gD = m.G10
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, bj+123345, b+48)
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
	Fn388(m, gt+42139, 6007, gt+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS + 42150
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS + 30434
	io = m.G10
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, bS+123345, b+80)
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
	k = Fn625(m, c8, W)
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
	Fn388(m, f1+42139, f0, f1+2422)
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
	gH = Fn524(m, l3, cX, b+112, b3, b+128, l2, bi, gG+42150, b3)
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
	gC = Fn524(m, l3, cX, b+112, bZ, b+128, l2, bi, gB+42150, bZ)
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
	Fn388(m, fL+42139, fK, fL+2422)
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
	dx = Fn402(m, g, X)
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
	f = Fn590(m, x, d, dF)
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
	Fn388(m, fI+42139, aN, fI+2422)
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
	dJ = Fn595(m, c, he)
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
	c = Fn590(m, c8, f, dG)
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
	cg = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[275])))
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
	ac = Fn399(m, aw, d1, d2)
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
	bk = Fn572(m, v, Y, dK)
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
	dW = Fn410(m, cg)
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
	ik = Fn553(m)
	a = m.M
	if ik != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fz
	fC = m.G1
	if A != 0 {
		goto bP
	}
	fD = 30434
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC + fD
	il = m.G25
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, fC+59554, b+32)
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
	hy = m.Env.PyErr_Format(m, hx, hv+123429, b)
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
	ej = 30434
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei + ej
	hz = m.G25
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, ei+59554, b+16)
	a = m.M
	cA = eh
	cB = cl
	goto F
bW:
	ej = 123923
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
	hE = Fn556(m, hD)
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
	eC = Fn410(m, cp)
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
	r = Fn399(m, aD, eH, eI)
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
	ct = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[276])))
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
	aI = Fn399(m, aH, e4, e5)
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
	eU = Fn410(m, cs)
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
	eY = Fn410(m, ct)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h7
	aK = Fn399(m, aJ, fg, fh)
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
	l = Fn394(m, i, x, fo)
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
	ag = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[278])))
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
	fD = 123923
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
func Fn1558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g0, b, di, g1, bv, dj, b2, dk, b3, dl, b4, g2, g3, b5, dm, b6 int32
	var dn, bw, g4, g5, g6, b7, g7, g8, do, b8, b9, dp, g9, dq, dr, ca int32
	var av, aw, ha, hb, hc, hd, ds, d, c, dt, he, du, hf, dv, hg, hh int32
	var o, p, hi, aO, hj, hk, cb, hl, hm, hn, dw, J, dx, ho, hp, hq int32
	var hr, hs, cc, dy, dz, dA, ht, aP, dB, dC, cd, hu, hv, hw, hx, e int32
	var ce, f, cf, dD, hy, hz, dE, dF, dG, bx, dH, hA, dI, dJ, hB, hC int32
	var dK, i, dL, dM, dN, hD, hE, dO, dP, by, dQ, hF, dR, cg, dS, dT int32
	var aQ, hG, hH, hI, hJ, ch, dU, dV, dW, hK, hL, hM, bz, dX, ci, dY int32
	var dZ, d0, cj, aR, aS, d1, d2, q, d3, d4, d5, hN, ck, T, aT, d6 int32
	var hO, hP, ax, d7, d8, d9, ea, eb, U, V, ec, cl, ed, P, ee, ef int32
	var eg, hQ, eh, ei, hR, hS, hT, W, j, cm, bA, cn, Q, g, h, l int32
	var hU, hV, ej, hW, co, ek, cp, el, em, cq, cr, en, eo, hX, hY, hZ int32
	var ep, eq, er, h0, cs, h1, aU, es, et, h2, h3, h4, eu, K, h5, ev int32
	var h6, ew, h7, h8, L, ex, ey, ez, h9, ia, ct, cu, eA, eB, eC, eD int32
	var eE, aV, ay, eF, bB, eG, eH, eI, eJ, eK, eL, cv, t, eM, eN, eO int32
	var ib, ic, k, eP, eQ, az, bC, eR, id, ie, eS, eT, bD, eU, ig, eV int32
	var cw, eW, eX, aW, ih, ii, ij, ik, cx, eY, eZ, il, im, in, bE, e0 int32
	var cy, e1, cz, e2, e3, aX, aY, e4, e5, r, e6, e7, e8, io, cA, X int32
	var aZ, e9, ip, iq, fa, fb, fc, fd, fe, N, u, ff, fg, fh, fi, ir int32
	var fj, is, it, bF, fk, fl, fm, fn, fo, bG, fp, iu, iv, fq, fr, fs int32
	var ft, fu, fv, n, v, s, w, x, y, iw, ix, iy, iz, R, iA, fw int32
	var iB, fx, iC, iD, Y, fy, fz, fA, bH, fB, fC, bI, a0, iE, iF, fD int32
	var fE, fF, fG, iG, cB, iH, a1, fH, fI, iI, iJ, iK, fJ, O, iL, fK int32
	var iM, fL, iN, iO, I, cC, cD, fM, fN, fO, cE, iP, iQ, a2, fP, fQ int32
	var cF, iR, iS, cG, cH, fR, fS, fT, fU, fV, aA, a3, fW, a4, fX, fY int32
	var fZ, f0, f1, f2, iT, iU, f3, f4, f5, f6, f7, aB, f8, f9, ga, gb int32
	var gc, iV, gd, ge, iW, iX, iY, gf, gg, gh, a5, a6, a7, a8, cI, gi int32
	var gj, gk, gl, gm, gn, gp, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, gq, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, bJ, c6, c7, c8, c9, da, db, dc int32
	var dd, de, df, gr, gs, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, gt, gu, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, S int32
	var gv, gw, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, gx, gy int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, gz, gA, gB, gC, gD int32
	var dg, dh, bW, z, A, B, C, D, E, F, G, H, gE, au, bl, bm int32
	var bn, bo, bp, bq, br, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, bX, gR, gS, bY, gT, gU, bs, bZ, iZ, i0, i1, b0, gV, gW, b1 int32
	var gX, gY, gZ, bt, bu int32
	var i2 int64
	_, _, _, _, _, _, _, _ = g6, hJ, hM, hT, ik, in, iY, i1
	g0 = m.G0
	b = g0 - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	di = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g1
	i2 = *(*int64)(unsafe.Add(a, uint32(di)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i2
	if l3 == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto h
	}
	if bv == 0 {
		goto L
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto M
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw + 111033
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw + 30434
	g4 = m.G10
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, bw+123345, b+96)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b1 == 0 {
		goto s
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gX {
		goto s
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gY
	if gY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
s:
	gZ = m.G1
	Fn1370(m, gZ+111006, 488, gZ+2819)
	a = m.M
	bt = b
	bu = 0
j:
	m.G0 = bt + 176
	return bu
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b0 == 0 {
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gV {
		goto i
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gW
	if gW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ + 111033
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ + 30434
	iZ = m.G10
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_Format(m, i0, bZ+123345, b+128)
	a = m.M
	goto h
aS:
	bs = av + 2
	goto c
aT:
	bs = av + 3
	goto c
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
aU:
	he = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[281])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dv == 0 {
		goto aV
	}
	hg = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, du)
	a = m.M
	o = hg
aW:
	p = 0
	if o != 0 {
		goto aX
	}
	gD = 491
aY:
	dg = gD
	dh = 0
N:
	bW = 0
	z = b
	A = bW
	B = c
	C = p
	D = dg
	E = bW
	F = dh
	G = bW
	H = bW
a:
	gE = m.G1
	Fn1370(m, gE+111006, D, gE+2819)
	a = m.M
	au = z
	bl = A
	bm = B
	bn = C
	bo = E
	bp = F
	bq = G
	br = H
aZ:
	if bo == 0 {
		goto t
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gF {
		goto t
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gG
	if gG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	if bl == 0 {
		goto u
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gH {
		goto u
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gI
	if gI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
u:
	if br == 0 {
		goto v
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gJ {
		goto v
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gK
	if gK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	if bq == 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gL {
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gM
	if gM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if bp == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
x:
	if bm == 0 {
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		goto y
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gQ
	if gQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(au)+152))
	if bX == 0 {
		goto z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gR {
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gS
	if gS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+156))
	if bY == 0 {
		bt = au
		bu = bn
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gT {
		bt = au
		bu = bn
		goto j
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gU
	if gU != 0 {
		bt = au
		bu = bn
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bt = au
	bu = bn
	goto j
O:
	do = (2 - l2) & 3
	if do == 0 {
		ca = l2
		goto a0
	}
	b8 = l2
	b9 = b + 152 + l2<<2
	dp = do
a1:
	g9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if g9 == 0 {
		bs = b8
		goto c
	}
	dq = b8 + 1
	dr = dp + -1
	if dr != 0 {
		b8 = dq
		b9 = b9 + 4
		dp = dr
		goto a1
	}
	ca = dq
a0:
	if uint32(l2+1) < 3 {
		goto k
	}
	av = ca
	aw = b + 152 + ca<<2
a2:
	ha = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ha == 0 {
		bs = av
		goto c
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if hb != 0 {
		goto a3
	}
	bs = av + 1
	goto c
aP:
	b7 = 0
	g7 = m.G1
	g8 = Fn1495(m, l3, dj, b+160, b7, b+152, l2, bv, g7+111033, b7)
	a = m.M
	if g8 < b7 {
		goto h
	}
	goto O
L:
	if l2 != 2 {
		goto aR
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = dm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
	goto k
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	b4 = 0
	g2 = m.G1
	g3 = Fn1495(m, l3, dj, b+160, b4, b+152, l2, bv, g2+111033, b4)
	a = m.M
	if g3 < b4 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto O
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dk {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dk + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	goto M
a3:
	hc = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if hc == 0 {
		goto aS
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if hd == 0 {
		goto aT
	}
	ds = av + 4
	if ds != 2 {
		av = ds
		aw = aw + 16
		goto a2
	}
	goto k
aV:
	hh = m.Env.PyObject_GetAttr(m, d, du)
	a = m.M
	o = hh
	goto aW
aX:
	hi = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[282])))
	hj = m.G5
	if aO != hj {
		goto a8
	}
	hk = m.G5
	if o != hk {
		goto l
	}
	aP = 1
m:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if aP == 0 {
		goto a9
	}
	cd = 0
	hu = m.G54
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	Fn1403(m, hv, cd, cd)
	a = m.M
	dg = 492
	dh = cd
	goto N
n:
	if at == 0 {
		goto A
	}
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gz {
		goto A
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gA
	if gA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gB {
		z = aj
		A = al
		B = am
		C = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gC
	if gC != 0 {
		z = aj
		A = al
		B = am
		C = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = aj
	A = al
	B = am
	C = an
	D = ao
	E = ap
	F = aq
	G = ar
	H = as
	goto a
Q:
	gx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gx {
		aj = bL
		ak = bM
		al = bN
		am = bO
		an = bP
		ao = bQ
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gy
	if gy != 0 {
		aj = bL
		ak = bM
		al = bN
		am = bO
		an = bP
		ao = bQ
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto n
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aj = bL
	ak = bM
	al = bN
	am = bO
	an = bP
	ao = bQ
	ap = bR
	aq = bS
	ar = bT
	as = bU
	at = bV
	goto n
d:
	if S == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if aC == 0 {
		aj = aD
		ak = aE
		al = aF
		am = aG
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		goto n
	}
	bK = aC
	bL = aD
	bM = aE
	bN = aF
	bO = aG
	bP = aH
	bQ = aI
	bR = aJ
	bS = aK
	bT = aL
	bU = aM
	bV = aN
	goto Q
C:
	gt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gt {
		aC = a9
		aD = b
		aE = bb
		aF = bc
		aG = bd
		aH = p
		aI = be
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		aN = bj
		S = bk
		goto d
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gu
	if gu != 0 {
		aC = a9
		aD = b
		aE = bb
		aF = bc
		aG = bd
		aH = p
		aI = be
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		aN = bj
		S = bk
		goto d
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aC = a9
	aD = b
	aE = bb
	aF = bc
	aG = bd
	aH = p
	aI = be
	aJ = bf
	aK = bg
	aL = bh
	aM = bi
	aN = bj
	S = bk
	goto d
R:
	gr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
S:
	if c5 == 0 {
		aC = c4
		aD = b
		aE = c6
		aF = c7
		aG = c8
		aH = p
		aI = c9
		aJ = da
		aK = db
		aL = dc
		aM = dd
		aN = de
		S = df
		goto d
	}
	a9 = c4
	ba = c5
	bb = c6
	bc = c7
	bd = c8
	be = c9
	bf = da
	bg = db
	bh = dc
	bi = dd
	bj = de
	bk = df
	goto C
D:
	c4 = cS
	c5 = cT
	bJ = cU
	c6 = 0
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	goto R
b:
	gq = 0
	cS = gq
	cT = Z
	cU = aa
	cV = ab
	cW = ac
	cX = ad
	cY = ae
	cZ = af
	c0 = ag
	c1 = ah
	c2 = gq
	c3 = ai
	goto D
E:
	Z = cJ
	aa = cK
	ab = cL
	ac = cM
	ad = cN
	ae = cO
	af = cP
	ag = cQ
	ah = cR
	ai = 0
	goto b
T:
	cJ = 0
	cK = gi
	cL = gj
	cM = c
	cN = gk
	cO = gl
	cP = gm
	cQ = gn
	cR = gp
	goto E
e:
	cI = 0
	gi = a5
	gj = a6
	gk = a7
	gl = a8
	gm = cI
	gn = cI
	gp = cI
	goto T
U:
	a5 = gf
	a6 = 0
	a7 = gg
	a8 = gh
	goto e
ba:
	ht = m.Env.PyUnicode_Equal(m, o, aO)
	a = m.M
	aP = base.B2i32(ht != 0)
	goto m
l:
	dw = 491
	J = m.Env.PyObject_RichCompare(m, o, aO, int32(2))
	a = m.M
	if J != 0 {
		goto bb
	}
	dx = 0
	a5 = o
	a6 = dx
	a7 = dw
	a8 = dx
	goto e
a8:
	cb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hl = m.G35
	if cb == hl {
		goto l
	}
	hm = m.G36
	if cb != hm {
		goto bc
	}
	if o != aO {
		goto l
	}
	aP = 1
	goto m
bc:
	hn = m.G17
	if cb != hn {
		goto l
	}
	if o != aO {
		goto ba
	}
	aP = 1
	goto m
bb:
	ho = m.G31
	if J == ho {
		goto V
	}
	hp = m.G30
	if J == hp {
		goto V
	}
	hq = m.G5
	if J != hq {
		goto bd
	}
V:
	hr = m.G31
	cc = base.B2i32(J == hr)
be:
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	dA = 0
	if dA <= cc {
		aP = cc
		goto m
	}
	gf = o
	gg = dw
	gh = dA
	goto U
bd:
	hs = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cc = hs
	goto be
a9:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+87)))
	if hx&4 == 0 {
		goto bf
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto bg
	}
	gD = 494
	goto aY
X:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto Y
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	iV = Fn1520(m)
	a = m.M
	if iV != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ga
	gd = m.G1
	if X != 0 {
		goto bi
	}
	ge = 30434
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gd + ge
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, gd+59554, b+80)
	a = m.M
bh:
	Z = 0
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = X
	goto b
Z:
	Z = 0
	aa = j
	ab = f
	ac = c
	ad = f9
	ae = e
	af = N
	ag = u
	ah = t
	ai = bC
	goto b
f:
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[283])))
	if ix == 0 {
		goto aa
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[284])))
	R = Fn1357(m, iz)
	a = m.M
	if R != 0 {
		goto bk
	}
	aB = 504
g:
	z = b
	A = v
	B = n
	C = p
	D = aB
	E = s
	F = w
	G = x
	H = y
	goto a
ab:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = fq
	v = fr
	s = fs
	w = ft
	x = fu
	y = fv
	goto f
F:
	cn = 0
	Q = cm
	g = cn
	h = cn
	l = cn
ac:
	if bA != 0 {
		goto bl
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hV = m.G20
	ej = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hU != hV {
		goto bm
	}
	if ej <= Q {
		goto o
	}
	hW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hW+Q<<2)))
	ek = *(*int32)(unsafe.Add(a, uint32(co)))
	if ek < 1073741824 {
		em = ek
		cq = co
		goto ad
	}
	cr = co
ae:
	cv = Q + 1
	t = cr
bn:
	if l == 0 {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eM {
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	if eN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	k = m.Env.PyObject_VectorcallMethod(m, ic, b+160, int32(-2147483646), int32(0))
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto af
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	az = 497
	bC = 0
	if k != 0 {
		goto bp
	}
	Z = 0
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = bC
	goto b
bf:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	dK = 0
	i = m.Env.PyObject_VectorcallMethod(m, hC, b+160, int32(-2147483646), dK)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto ag
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if i != 0 {
		goto br
	}
	dg = 503
	dh = dK
	goto N
bg:
	ce = 0
	f = m.Env.PyList_New(m, ce)
	a = m.M
	if f == 0 {
		cf = 0
		z = b
		A = cf
		B = c
		C = p
		D = 495
		E = e
		F = ce
		G = cf
		H = cf
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G20
	if dD == hy {
		goto bs
	}
	hz = m.G21
	if dD != hz {
		goto bt
	}
bs:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		j = c
		cm = dE
		bA = dE
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	dG = 0
	j = c
	cm = dG
	bA = dG
	goto F
bt:
	bx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bx == 0 {
		dH = 0
		z = b
		A = f
		B = c
		C = p
		D = 496
		E = e
		F = ce
		G = dH
		H = dH
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hA)+112))
	if dI != 0 {
		j = bx
		cm = -1
		bA = dI
		goto F
	}
	a5 = bx
	a6 = f
	a7 = 496
	a8 = e
	goto e
br:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G21
	if dN == hD {
		goto bu
	}
	hE = m.G20
	if dN != hE {
		goto bv
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dO != 2 {
		aQ = dO
		goto ah
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dQ {
		dR = dP
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dQ + 1
	hF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dR = hF
bw:
	cg = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dS <= 1073741823 {
		dZ = dS
		d0 = by
		cj = cg
		goto ai
	}
	aR = by
	aS = cg
aj:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d1 {
		U = aR
		V = aS
		goto p
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d2
	if d2 == 0 {
		d9 = i
		ea = aR
		eb = aS
		goto ak
	}
	U = aR
	V = aS
p:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec <= 1073741823 {
		goto bx
	}
	cl = 0
	n = U
	v = cl
	s = V
	w = 0
	x = cl
	y = cl
	goto f
al:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto am
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	hQ = Fn1520(m)
	a = m.M
	if hQ != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	eh = m.G1
	if T != 0 {
		goto bz
	}
	ei = 30434
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eh + ei
	hR = m.G25
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, eh+59554, b+32)
	a = m.M
by:
	W = 0
	aC = W
	aD = b
	aE = 0
	aF = W
	aG = c
	aH = p
	aI = 503
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	S = T
	goto d
ak:
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	U = ea
	V = eb
	goto p
bB:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto an
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	hN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hN)+112))
	T = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if T != 0 {
		goto bC
	}
	ee = 0
	goto al
ao:
	d3 = 0
	a5 = i
	a6 = d3
	a7 = 503
	a8 = d3
	goto e
bv:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto bB
	}
	goto ao
ai:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dZ + 1
	aR = d0
	aS = cj
	goto aj
bD:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dX {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dX + 1
bE:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741824 <= dY {
		aR = bz
		aS = ci
		goto aj
	}
	dZ = dY
	d0 = bz
	cj = ci
	goto ai
ah:
	if aQ < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hG = m.G1
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+123429, b)
	a = m.M
	goto ao
bu:
	dT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dT == 2 {
		goto bD
	}
	aQ = dT
	goto ah
bF:
	ch = 0
	dU = 503
	if aQ < ch {
		gf = i
		gg = dU
		gh = ch
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	dV = m.G1
	if aQ == 1 {
		goto bG
	}
	dW = 30434
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dV + dW
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dV+59554, b+16)
	a = m.M
	a5 = i
	a6 = 0
	a7 = dU
	a8 = ch
	goto e
bG:
	dW = 123923
	goto bH
bC:
	aT = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aT == 0 {
		ee = 1
		goto al
	}
	d6 = 0
	hO = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	hP = Fn1526(m, hO)
	a = m.M
	if !(d6 <= hP) {
		ax = 0
		a9 = q
		ba = aT
		bb = d6
		bc = ax
		bd = c
		be = 503
		bf = ax
		bg = ax
		bh = ax
		bi = ax
		bj = ax
		bk = T
		goto C
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		U = T
		V = aT
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d8
	if d8 != 0 {
		U = T
		V = aT
		goto p
	}
	d9 = q
	ea = T
	eb = aT
	goto ak
bx:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ed
	P = 0
	if ed != 0 {
		n = U
		v = P
		s = V
		w = P
		x = P
		y = P
		goto f
	}
	fq = U
	fr = P
	fs = V
	ft = P
	fu = P
	fv = P
	goto ab
bz:
	ei = 123923
	goto bA
bI:
	f9 = 500
	goto Z
o:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto ap
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	er = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[286])))
	cs = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[284])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cs, h1)
	a = m.M
	if aU == 0 {
		goto bJ
	}
	es = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < es {
		K = aU
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = es + 1
	K = aU
aq:
	h5 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[287])))
	h6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ew == 0 {
		goto bK
	}
	h7 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, K, ev)
	a = m.M
	L = h7
bL:
	if L != 0 {
		goto bM
	}
	ex = 0
	bK = K
	bL = b
	bM = ex
	bN = f
	bO = c
	bP = p
	bQ = 501
	bR = e
	bS = g
	bT = h
	bU = l
	bV = ex
	goto Q
bl:
	en = m.T0[bA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if en != 0 {
		cv = Q
		t = en
		goto bn
	}
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto o
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn1392(m, eo, hY)
	a = m.M
	if hZ != 0 {
		goto bN
	}
	gi = j
	gj = f
	gk = 496
	gl = e
	gm = g
	gn = h
	gp = l
	goto T
ad:
	*(*int32)(unsafe.Add(a, uint32(cq))) = em + 1
	cr = cq
	goto ae
bm:
	if ej <= Q {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j+16+Q<<2)))
	el = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < el {
		cr = cp
		goto ae
	}
	em = el
	cq = cp
	goto ad
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bJ:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ar
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, et, h3)
	a = m.M
	if h4 != 0 {
		goto bO
	}
	z = b
	A = f
	B = c
	C = p
	D = 501
	E = e
	F = g
	G = h
	H = l
	goto a
ar:
	eu = Fn1373(m, cs)
	a = m.M
	if eu != 0 {
		K = eu
		goto aq
	}
	z = b
	A = f
	B = c
	C = p
	D = 501
	E = e
	F = g
	G = h
	H = l
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bK:
	h8 = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	L = h8
	goto bL
bM:
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto as
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	h9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ia = m.G43
	if h9 == ia {
		goto bP
	}
	eE = -2147483647
	aV = L
	ay = 0
	eF = b + 164
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	bB = Fn1362(m, aV, eF, eE)
	a = m.M
	if ay == 0 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eG {
		goto H
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
H:
	eI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
at:
	if bB != 0 {
		goto bR
	}
	z = b
	A = f
	B = c
	C = p
	D = 501
	E = e
	F = g
	G = h
	H = l
	goto a
bP:
	ct = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eA + 1
bS:
	eB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eB + 1
bT:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	eE = 2
	aV = ct
	ay = cu
	eF = b + 160
	goto bQ
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		n = bB
		v = f
		s = e
		w = g
		x = h
		y = l
		goto f
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL == 0 {
		fq = bB
		fr = f
		fs = e
		ft = g
		fu = h
		fv = l
		goto ab
	}
	n = bB
	v = f
	s = e
	w = g
	x = h
	y = l
	goto f
bp:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	id = m.G21
	if eR == id {
		goto bU
	}
	ie = m.G20
	if eR != ie {
		goto bV
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eS != 2 {
		aW = eS
		goto av
	}
	eT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eU {
		eV = eT
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eU + 1
	ig = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eV = ig
bW:
	cw = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if eW <= 1073741823 {
		cz = cw
		e2 = bD
		e3 = eW
		goto aw
	}
	aX = cw
	aY = bD
ax:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		N = aX
		u = aY
		goto q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e5
	if e5 == 0 {
		fc = aX
		fd = k
		fe = aY
		goto ay
	}
	N = aX
	u = aY
q:
	if h == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ff {
		goto I
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fg
	if fg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		goto J
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fi
	if fi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	ir = m.G5
	if N == ir {
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fj {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fj + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	bF = m.Env.PyObject_VectorcallMethod(m, it, b+160, int32(-2147483646), int32(0))
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto az
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	if bF != 0 {
		goto bY
	}
	f9 = 499
	goto Z
ay:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	N = fc
	u = fe
	goto q
bZ:
	e7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(io)+112))
	X = m.T0[cA].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if X != 0 {
		goto b0
	}
	ga = 0
	goto X
aB:
	Z = k
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = e6
	goto b
bV:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto bZ
	}
	e6 = bC
	goto aB
aw:
	*(*int32)(unsafe.Add(a, uint32(cz))) = e3 + 1
	aX = cz
	aY = e2
	goto ax
b1:
	bE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < e0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = e0 + 1
b2:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= e1 {
		aX = cy
		aY = bE
		goto ax
	}
	cz = cy
	e2 = bE
	e3 = e1
	goto aw
av:
	if aW < 3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ih = m.G1
	ii = m.G25
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, ih+123429, b+48)
	a = m.M
	Z = k
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = bC
	goto b
bU:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eX == 2 {
		goto b1
	}
	aW = eX
	goto av
b3:
	cx = 0
	if aW < cx {
		e6 = cx
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eY = m.G1
	if aW == 1 {
		goto b4
	}
	eZ = 30434
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY + eZ
	il = m.G25
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eY+59554, b+64)
	a = m.M
	Z = k
	aa = j
	ab = f
	ac = c
	ad = az
	ae = e
	af = g
	ag = h
	ah = t
	ai = cx
	goto b
b4:
	eZ = 123923
	goto b5
b0:
	aZ = m.T0[cA].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aZ == 0 {
		ga = 1
		goto X
	}
	e9 = 0
	ip = m.T0[cA].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	iq = Fn1526(m, ip)
	a = m.M
	if !(e9 <= iq) {
		cS = aZ
		cT = e9
		cU = j
		cV = f
		cW = c
		cX = az
		cY = e
		cZ = g
		c0 = h
		c1 = t
		c2 = r
		c3 = X
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fa {
		N = aZ
		u = X
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fb
	if fb != 0 {
		N = aZ
		u = X
		goto q
	}
	fc = aZ
	fd = r
	fe = X
	goto ay
r:
	fo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fo <= bG {
		goto aC
	}
	if bG <= fo>>1 {
		goto aC
	}
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fp {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fp + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bG + 1
	iu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(iu+bG<<2))) = u
	Q = cv
	g = N
	h = u
	l = t
	goto ac
bY:
	fm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto r
aC:
	iv = m.Env.PyList_Append(m, f, u)
	a = m.M
	if iv != -1 {
		Q = cv
		g = N
		h = u
		l = t
		goto ac
	}
	goto bI
aD:
	cJ = 0
	cK = d
	cL = v
	cM = n
	cN = f8
	cO = s
	cP = w
	cQ = x
	cR = y
	goto E
aE:
	f8 = 505
	goto aD
aa:
	fF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fF + 1
b7:
	fG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[286])))
	cB = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[284])))
	iH = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, iG, cB, iH)
	a = m.M
	if a1 == 0 {
		goto b8
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		O = a1
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fH + 1
	O = a1
aF:
	iL = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[289])))
	iM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if fL == 0 {
		goto b9
	}
	iN = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, O, fK)
	a = m.M
	I = iN
ca:
	cC = 505
	if I != 0 {
		goto cb
	}
	cD = 0
	cS = cD
	cT = cD
	cU = d
	cV = v
	cW = n
	cX = cC
	cY = s
	cZ = w
	c0 = x
	c1 = y
	c2 = O
	c3 = cD
	goto D
bk:
	iA = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[290])))
	iB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if fx == 0 {
		goto cc
	}
	iC = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, R, fw)
	a = m.M
	Y = iC
cd:
	if Y != 0 {
		goto ce
	}
	cJ = 0
	cK = R
	cL = v
	cM = n
	cN = 504
	cO = s
	cP = w
	cQ = x
	cR = y
	goto E
cc:
	iD = m.Env.PyObject_GetAttr(m, R, fw)
	a = m.M
	Y = iD
	goto cd
ce:
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		goto aG
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fz
	if fz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aG:
	fA = m.Env.PyObject_IsInstance(m, n, Y)
	a = m.M
	if fA == -1 {
		bH = 0
		a9 = bH
		ba = Y
		bb = bH
		bc = v
		bd = n
		be = 504
		bf = s
		bg = w
		bh = x
		bi = y
		bj = bH
		bk = bH
		goto C
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fB {
		goto aH
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fC
	if fC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	if fA != 0 {
		goto aa
	}
	bI = 504
	a0 = m.Env.PyObject_Repr(m, n)
	a = m.M
	if a0 == 0 {
		aB = bI
		goto g
	}
	iE = m.G23
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	Fn1403(m, iF, a0, 0)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fD {
		aB = bI
		goto g
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fE
	if fE != 0 {
		aB = bI
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aB = bI
	goto g
b8:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto cf
	}
	iI = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fI, iJ)
	a = m.M
	if iK == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fJ = Fn1373(m, cB)
	a = m.M
	if fJ == 0 {
		goto aE
	}
	O = fJ
	goto aF
b9:
	iO = m.Env.PyObject_GetAttr(m, O, fK)
	a = m.M
	I = iO
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fM {
		goto aI
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fN
	if fN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fO {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fO + 1
cg:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cE
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	a2 = m.Env.PyObject_VectorcallMethod(m, iQ, b+160, int32(-2147483647), cE)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto aJ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ
	if fQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	if a2 == 0 {
		cF = 0
		c4 = cF
		c5 = cE
		bJ = d
		c6 = I
		c7 = v
		c8 = n
		c9 = cC
		da = s
		db = w
		dc = x
		dd = y
		de = cF
		df = cF
		goto R
	}
	iR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iS = m.G43
	if iR == iS {
		goto ch
	}
	fV = b + 164
	aA = 0
	a3 = I
	fW = -2147483646
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aA
	a4 = Fn1362(m, a3, fV, fW)
	a = m.M
	if aA == 0 {
		goto K
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fX {
		goto K
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fY
	if fY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fZ {
		goto aK
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0
	if f0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aK:
	f1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aL:
	if a4 == 0 {
		f8 = cC
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a4
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	f3 = m.Env.PyObject_VectorcallMethod(m, iU, b+160, int32(-2147483645), int32(0))
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aN:
	if f3 == 0 {
		goto cj
	}
	au = b
	bl = v
	bm = n
	bn = f3
	bo = s
	bp = w
	bq = x
	br = y
	goto aZ
ch:
	cG = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fR + 1
ck:
	fS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fS {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fS + 1
cl:
	fT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	fV = b + 160
	aA = cH
	a3 = cG
	fW = 3
	goto ci
cj:
	aB = 505
	goto g
bi:
	ge = 123923
	goto bj
}
func Fn1816(m *base.Module, l0 int32) {
	a := m.M
	var n, aB, e, Q, R, aC, b, aD, c, aE, aF, aG, aH, S, aI, T int32
	var r, U, s, t, V, W, u, X, aJ, i, Y, v, w, Z, aK, aa int32
	var x, f, aL, aM, aN, o, y, ab, z, ac, aO, ad, A, ae, aP, af int32
	var j, B, aQ, C, ag, aR, d, aS, aT, aU, aV, ah, aW, ai, D, aj int32
	var E, F, ak, al, G, am, aX, k, an, H, I, ao, aY, ap, J, g int32
	var aZ, a0, a1, p, K, aq, L, ar, a2, as, N, at, a3, au, l, O int32
	var a4, P, q, a5, a6, av, aw, ax, a7, a8, h, ay, a9, ba, az, aA int32
	n = 0
	aB = m.G0
	e = aB - 16
	m.G0 = e
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if R == n {
		b = n
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b = aC
q:
	aD = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b == c {
		q = n
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < S {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if aI&64 == 0 {
		goto k
	}
	T = 1
	if b == c {
		i = T
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= U {
		goto s
	}
	Y = 0
t:
	C = Y
l:
	if C != 0 {
		q = n
		goto h
	}
	if l0 == 0 {
		goto b
	}
	ag = 1
	aR = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b == d {
		q = ag
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if -1 < aT {
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aU&64 == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < ah {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aW&64 == 0 {
		goto m
	}
	ai = 1
	if b == d {
		k = ai
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if D == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1 <= aj {
		goto v
	}
	an = 0
w:
	P = an
n:
	if P == 0 {
		goto b
	}
	q = ag
h:
	Fn1817(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1608(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn1608(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 50681
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+30434, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn1608(m, ay)
	a = m.M
b:
	m.G0 = e + 16
	return
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	C = aQ
	goto l
k:
	if S&67108864 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= v {
		goto C
	}
	B = 0
o:
	C = B
	goto l
a:
	Y = i
	goto t
r:
	u = b
D:
	if u == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if X != c {
		u = X
		goto D
	}
	i = T
	goto a
s:
	s = r + 16
	t = U + -1
F:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = base.B2i32(V == c)
	if V == c {
		i = W
		goto a
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto F
	}
	i = W
	goto a
E:
	aJ = m.G14
	i = base.B2i32(c == aJ)
	goto a
C:
	w = c + 16
	Z = v
G:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == aK {
		goto H
	}
	aa = Z + -1
	if aa != 0 {
		w = w + 4
		Z = aa
		goto G
	}
	x = 0
I:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto d
	}
	o = 1
	if b == f {
		j = o
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ab < 1 {
		goto d
	}
	z = y + 16
	ac = ab
K:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		j = o
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	z = z + 4
	ac = ad
	goto K
H:
	B = 1
	goto o
e:
	B = j
	goto o
L:
	j = 0
	goto e
d:
	af = x + 1
	if af != v {
		x = af
		goto I
	}
	goto L
J:
	A = b
M:
	if A == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if ae != f {
		A = ae
		goto M
	}
	j = o
	goto e
N:
	aP = m.G14
	if f == aP {
		j = o
		goto e
	}
	goto d
j:
	a4 = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	P = a4
	goto n
m:
	if ah&67108864 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= H {
		goto O
	}
	O = 0
p:
	P = O
	goto n
c:
	an = k
	goto w
u:
	G = b
P:
	if G == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if am != d {
		G = am
		goto P
	}
	k = ai
	goto c
v:
	E = D + 16
	F = aj + -1
R:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = base.B2i32(ak == d)
	if ak == d {
		k = al
		goto c
	}
	if F != 0 {
		E = E + 4
		F = F + -1
		goto R
	}
	k = al
	goto c
Q:
	aX = m.G14
	k = base.B2i32(d == aX)
	goto c
O:
	I = d + 16
	ao = H
S:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if b == aY {
		goto T
	}
	ap = ao + -1
	if ap != 0 {
		I = I + 4
		ao = ap
		goto S
	}
	J = 0
U:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+J<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if a1&64 == 0 {
		goto f
	}
	p = 1
	if b == g {
		l = p
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aq < 1 {
		goto f
	}
	L = K + 16
	ar = aq
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 == g {
		l = p
		goto g
	}
	as = ar + -1
	if as == 0 {
		goto f
	}
	L = L + 4
	ar = as
	goto W
T:
	O = 1
	goto p
g:
	O = l
	goto p
X:
	l = 0
	goto g
f:
	au = J + 1
	if au != H {
		J = au
		goto U
	}
	goto X
V:
	N = b
Y:
	if N == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if at != g {
		N = at
		goto Y
	}
	l = p
	goto g
Z:
	a3 = m.G14
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 50675
	goto y
z:
	ax = 50712
	goto A
B:
	m.Env.PyException_SetCause(m, h, ay)
	a = m.M
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetObject(m, ba, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, eB, b, eC, a2, a3, bM, eD, eE, N, ar, eF, eG, eH, as, bN int32
	var e, at, eI, eJ, au, eK, eL, I, av, eM, eN, eO, bO, bP, eP, eQ int32
	var a4, a5, bQ, bR, bS, bT, a6, Y, bU, bV, eR, bW, bX, O, bY, eS int32
	var eT, eU, eV, bZ, b0, eW, b1, aw, b2, b3, a7, eX, eY, Z, eZ, e0 int32
	var e1, e2, g, aa, e3, e4, e5, e6, h, J, ax, e7, b4, e8, e9, fa int32
	var fb, fc, a8, S, fd, b5, fe, b6, ff, fg, E, fh, fi, fj, fk, fl int32
	var b7, b8, fm, fn, ay, b9, ca, cb, fo, cc, fp, cd, fq, fr, T, fs int32
	var P, ft, ce, fu, cf, fv, fw, fx, cg, a9, U, fy, ch, fz, ci, fA int32
	var fB, F, fC, fD, fE, fF, fG, cj, ck, fH, fI, az, cl, cm, cn, fJ int32
	var fK, co, fL, cp, fM, fN, V, fO, Q, fP, cq, fQ, cr, cs, fR, d int32
	var c, fS, fT, fU, fV, ct, cu, cv, K, cw, fW, fX, fY, fZ, cx, cy int32
	var f0, aA, cz, cA, cB, cC, ba, f1, cD, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, aB, cE, gd, cF, ge, gf, gg, gh, gi, bb, w, gj int32
	var cG, gk, cH, gl, gm, y, gn, gp, gq, gr, gs, cI, cJ, gt, cK, cL int32
	var cM, gu, gv, gw, cN, bc, aC, gx, cO, gy, cP, gz, gA, ab, gB, aD int32
	var gC, cQ, gD, cR, gE, cS, gF, cT, gG, gH, z, gI, gJ, gK, gL, gM int32
	var cU, cV, gN, cW, cX, cY, gO, gP, cZ, gQ, c0, gR, gS, ac, gT, aE int32
	var gU, c1, gV, c2, c3, gW, u, gX, c4, gY, c5, gZ, g0, B, c6, g1 int32
	var g2, g3, bd, c7, c8, c9, da, be, bf, db, bg, dc, dd, de, g4, bh int32
	var df, g5, g6, bi, dg, dh, W, di, dj, aF, f, g7, bj, dk, g8, g9 int32
	var G, ha, hb, dl, hc, dm, hd, he, v, dn, do, dp, bk, hf, dq, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, aG, dr, hr, ds, hs, dt int32
	var ht, hu, x, hv, du, dv, dw, bl, hw, dx, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, aH, hI, dy, A, bm, hJ, dz, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, aI, hV, C, bn, hW, dA, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, ad, h8, aJ, dB, h9, ia, dC, dD int32
	var dE, ib, ic, id, ie, bo, bp, bq, br, dF, dG, dH, dI, dJ, bs, dK int32
	var dL, D, bt, ig, dM, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var aK, bu, is, dN, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, aL int32
	var H, bv, dO, iE, iF, dP, iG, iH, iI, bw, bx, by, bz, dQ, dR, aM int32
	var dS, dT, bA, dU, dV, dW, dX, R, aN, dY, bB, bC, bD, bE, bF, bG int32
	var dZ, d0, d1, d2, d3, d4, d5, bH, iJ, iK, d6, bI, d7, d8, ae, aO int32
	var aP, af, d9, ea, eb, bJ, bK, ec, ed, ee, ef, ag, eg, eh, aQ, aR int32
	var aS, L, i, j, k, q, l, r, n, s, o, p, t, iL, ei, ah int32
	var aT, aU, aV, aW, aX, aY, aZ, X, a0, ej, ek, ai, aj, ak, al, am int32
	var an, ao, ap, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, a1, ez, eA, aq int32
	var iM int64
	_, _ = eH, eO
	bL = 0
	eB = m.G0
	b = eB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	eC = m.G1
	iM = *(*int64)(unsafe.Add(a, uint32(eC)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iM
	if l3 == bL {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto d
	}
	if a2 == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 78135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 123923
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, av+123345, b)
	a = m.M
d:
	eg = m.G1
	Fn9856(m, eg+78116, 57, eg+1961)
	a = m.M
	aq = 0
e:
	m.G0 = b + 96
	return aq
y:
	if ap == 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < el {
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = em
	if em != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
i:
	if ak == 0 {
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < en {
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eo
	if eo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if aj == 0 {
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if ao == 0 {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < er {
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = es
	if es != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	if al == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	if an == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		aq = am
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ez {
		aq = am
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eA
	if eA != 0 {
		aq = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aq = am
	goto e
f:
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto z
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	ai = aT
	aj = aU
	ak = aV
	al = aW
	am = aZ
	an = aX
	ao = aY
	ap = a0
	goto y
a:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9845(m, iL)
	a = m.M
	Fn9845(m, t)
	a = m.M
	Fn9845(m, q)
	a = m.M
	Fn9845(m, s)
	a = m.M
	ei = m.G1
	Fn9856(m, ei+78116, r, ei+1961)
	a = m.M
	ah = 0
	if o == ah {
		ai = ah
		aj = i
		ak = j
		al = k
		am = ah
		an = l
		ao = n
		ap = p
		goto y
	}
	aT = ah
	aU = i
	aV = j
	aW = k
	aX = l
	aY = n
	aZ = ah
	X = o
	a0 = p
	goto f
g:
	L = 0
	i = L
	j = L
	k = L
	q = aQ
	l = L
	r = aR
	n = L
	s = aS
	o = L
	p = L
	t = L
	goto a
A:
	aQ = at
	aR = eh
	aS = 0
	goto g
B:
	Z = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[295])))
	e0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[296])))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[297])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	g = Fn9853(m, Z+823792, eZ, e0, e1, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto az
	}
	eh = 60
	goto A
aA:
	eP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eQ = m.G43
	if eP == eQ {
		goto aB
	}
	a6 = 0
	Y = I
	bU = b + 68
	bV = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	eR = Fn9854(m, Y, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eR
	Fn9845(m, a6)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O != 0 {
		goto aD
	}
	bY = 0
	aQ = bY
	aR = au
	aS = bY
	goto g
aE:
	if N == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
p:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[294])))
	if eJ == at {
		goto B
	}
	au = 58
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[303])))
	I = Fn9855(m, eL)
	a = m.M
	if I != 0 {
		goto aA
	}
	eh = au
	goto A
w:
	if l2 != 1 {
		goto ay
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	e = as
	goto p
x:
	eD = m.G1
	eE = Fn9897(m, l3, l1+l2<<2, b+64, b+60, l2, a2, eD+78135)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eE < 0 {
		goto aE
	}
	if l2 != 0 {
		e = N
		goto p
	}
	if N != 0 {
		e = N
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 78135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 123923
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ar+123345, b+32)
	a = m.M
	goto d
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto x
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bQ + 1
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bR + 1
aI:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto D
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	a6 = a5
	Y = a4
	bU = b + 64
	bV = 2
	goto aC
aD:
	eS = m.G31
	if O == eS {
		goto E
	}
	eT = m.G30
	if O == eT {
		goto E
	}
	eU = m.G5
	if O != eU {
		goto aJ
	}
E:
	eV = m.G31
	b1 = base.B2i32(O != eV)
	aw = O
aK:
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	if b1 == a7 {
		goto B
	}
	eX = m.G23
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	Fn9906(m, eY)
	a = m.M
	aQ = 0
	aR = au
	aS = a7
	goto g
aJ:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if !(bZ <= b0) {
		aQ = 0
		aR = au
		aS = bZ
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b1 = base.B2i32(b0 == 0)
	aw = eW
	goto aK
az:
	aa = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[299])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[296])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[297])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[300])))
	h = Fn9853(m, aa+823808, e3, e4, e5, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		J = 0
		i = J
		j = J
		k = J
		q = at
		l = J
		r = 74
		n = J
		s = J
		o = g
		p = J
		t = J
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	e7 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < b4 {
		goto aL
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = b4 + 1
aL:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[301])))
	fb = m.Env.PyObject_HasAttrWithError(m, e, fa)
	a = m.M
	fc = m.G5
	a8 = 84
	S = 0
	switch fb + 1 {
	case 0:
		i = S
		j = fc
		k = S
		q = S
		l = S
		r = a8
		n = S
		s = ax
		o = g
		p = h
		t = S
		goto a
	case 1:
		goto G
	default:
	}
	fd = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[301])))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if b6 == 0 {
		goto aM
	}
	ff = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, e, b5)
	a = m.M
	E = ff
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	fh = m.G5
	if E == 0 {
		bJ = fh
		bK = a8
		goto q
	}
	fi = m.G31
	if E == fi {
		goto H
	}
	fj = m.G30
	if E == fj {
		goto H
	}
	fk = m.G5
	if E != fk {
		goto aO
	}
H:
	fl = m.G31
	ay = E
	b9 = base.B2i32(E != fl)
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if b9 != 0 {
		goto G
	}
	fo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[301])))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cd == 0 {
		goto aQ
	}
	fq = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, e, cc)
	a = m.M
	T = fq
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	fs = m.G5
	if T != 0 {
		goto aS
	}
	P = 0
	i = P
	j = fs
	k = P
	q = P
	l = P
	r = 85
	n = P
	s = P
	o = g
	p = h
	t = P
	goto a
J:
	ag = 0
	i = ag
	j = ec
	k = ag
	q = ed
	l = ag
	r = ee
	n = ag
	s = ef
	o = g
	p = h
	t = ag
	goto a
q:
	ec = bJ
	ed = 0
	ee = bK
	ef = ax
	goto J
K:
	ec = d9
	ed = ea
	ee = eb
	ef = 0
	goto J
b:
	c = Fn9907(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c != 0 {
		goto aT
	}
	bJ = d
	bK = 89
	goto q
L:
	fR = m.G5
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	d = cs
	goto b
G:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[302])))
	fx = m.Env.PyObject_HasAttrWithError(m, e, fw)
	a = m.M
	cg = m.G5
	a9 = 86
	U = 0
	switch fx + 1 {
	case 0:
		i = U
		j = cg
		k = U
		q = U
		l = U
		r = a9
		n = U
		s = ax
		o = g
		p = h
		t = U
		goto a
	case 1:
		d = cg
		goto b
	default:
	}
	fy = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[302])))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if ci == 0 {
		goto aU
	}
	fA = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	F = fA
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	fC = m.G5
	if F == 0 {
		bJ = fC
		bK = a9
		goto q
	}
	fD = m.G31
	if F == fD {
		goto M
	}
	fE = m.G30
	if F == fE {
		goto M
	}
	fF = m.G5
	if F != fF {
		goto aW
	}
M:
	fG = m.G31
	az = F
	cl = base.B2i32(F != fG)
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto N
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cn
	if cn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fJ = m.G5
	if cl != 0 {
		d = fJ
		goto b
	}
	fK = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[302])))
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cp == 0 {
		goto aY
	}
	fM = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	V = fM
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	fO = m.G5
	if V != 0 {
		goto a0
	}
	Q = 0
	i = Q
	j = fO
	k = Q
	q = Q
	l = Q
	r = 87
	n = Q
	s = Q
	o = g
	p = h
	t = Q
	goto a
aM:
	fg = m.Env.PyObject_GetAttr(m, e, b5)
	a = m.M
	E = fg
	goto aN
aO:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	fm = m.G5
	if b8 < b7 {
		d9 = fm
		ea = b7
		eb = a8
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ay = fn
	b9 = base.B2i32(b8 == 0)
	goto aP
aQ:
	fr = m.Env.PyObject_GetAttr(m, e, cc)
	a = m.M
	T = fr
	goto aR
aS:
	ft = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ce {
		d = T
		goto b
	}
	fu = m.G5
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = cf
	if cf == 0 {
		cs = T
		goto L
	}
	d = T
	goto b
aU:
	fB = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	F = fB
	goto aV
aW:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	fH = m.G5
	if ck < cj {
		d9 = fH
		ea = cj
		eb = a9
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = fI
	cl = base.B2i32(ck == 0)
	goto aX
aY:
	fN = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	V = fN
	goto aZ
a0:
	fP = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < cq {
		d = V
		goto b
	}
	fQ = m.G5
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cr
	if cr != 0 {
		d = V
		goto b
	}
	cs = V
	goto L
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fS = m.G31
	if d == fS {
		goto O
	}
	fT = m.G30
	if d == fT {
		goto O
	}
	fU = m.G5
	if d != fU {
		goto a1
	}
O:
	fV = m.G31
	cv = base.B2i32(d == fV)
a2:
	if cv != 0 {
		goto a3
	}
	K = Fn9908(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	cw = 93
	if K != 0 {
		goto a4
	}
	aO = cw
	aP = 0
r:
	af = 0
	i = c
	j = d
	k = af
	q = af
	l = af
	r = aO
	n = af
	s = aP
	o = g
	p = h
	t = af
	goto a
a1:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ct <= cu {
		cv = cu
		goto a2
	}
	aO = 91
	aP = ct
	goto r
P:
	aO = 94
	aP = 0
	goto r
Q:
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[304])))
	d6 = Fn9898(m, b+92, iK)
	a = m.M
	if d6 == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
R:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	aT = ae
	aU = c
	aV = d
	aW = ae
	aX = ae
	aY = ae
	aZ = d6
	X = g
	a0 = h
	goto f
S:
	bH = 0
	aT = bH
	aU = c
	aV = d
	aW = bH
	aX = bH
	aY = cC
	aZ = c
	X = g
	a0 = h
	goto f
a3:
	gd = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cF {
		goto a5
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cF + 1
a5:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[305])))
	gh = m.Env.PyObject_HasAttrWithError(m, e, gg)
	a = m.M
	gi = m.G5
	bb = 99
	w = 0
	switch gh + 1 {
	case 0:
		i = c
		j = d
		k = w
		q = w
		l = w
		r = bb
		n = gi
		s = w
		o = g
		p = h
		t = w
		goto a
	case 1:
		goto a6
	default:
	}
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[305])))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cH == 0 {
		goto a7
	}
	gl = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, e, cG)
	a = m.M
	y = gl
a8:
	gn = m.G5
	if y == 0 {
		bF = bb
		bG = gn
		goto s
	}
	gp = m.G31
	if y == gp {
		goto T
	}
	gq = m.G30
	if y == gq {
		goto T
	}
	gr = m.G5
	if y != gr {
		goto a9
	}
T:
	gs = m.G31
	cK = base.B2i32(y == gs)
ba:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if cK != 0 {
		goto bb
	}
a6:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[306])))
	gw = m.Env.PyObject_HasAttrWithError(m, e, gv)
	a = m.M
	cN = m.G5
	bc = 101
	aC = 0
	switch gw + 1 {
	case 0:
		i = c
		j = d
		k = aC
		q = aC
		l = aC
		r = bc
		n = cN
		s = aC
		o = g
		p = h
		t = w
		goto a
	case 1:
		u = cN
		goto c
	default:
	}
	gE = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[306])))
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cT == 0 {
		goto bc
	}
	gG = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, e, cS)
	a = m.M
	z = gG
bd:
	gI = m.G5
	if z == 0 {
		bF = bc
		bG = gI
		goto s
	}
	gJ = m.G31
	if z == gJ {
		goto V
	}
	gK = m.G30
	if z == gK {
		goto V
	}
	gL = m.G5
	if z != gL {
		goto be
	}
V:
	gM = m.G31
	cW = base.B2i32(z == gM)
bf:
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	gO = m.G5
	if cW == 0 {
		u = gO
		goto c
	}
	gP = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[306])))
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c0 == 0 {
		goto bg
	}
	gR = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, e, cZ)
	a = m.M
	ac = gR
bh:
	gT = m.G5
	if ac != 0 {
		goto bi
	}
	aE = 0
	i = c
	j = d
	k = aE
	q = aE
	l = aE
	r = 102
	n = gT
	s = aE
	o = g
	p = h
	t = w
	goto a
a4:
	fW = m.G31
	if K == fW {
		goto X
	}
	fX = m.G30
	if K == fX {
		goto X
	}
	fY = m.G5
	if K != fY {
		goto bj
	}
X:
	fZ = m.G31
	aA = K
	cz = base.B2i32(K != fZ)
bk:
	cA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cC
	if cz != 0 {
		goto bl
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = m.G17
	if ba != f1 {
		goto bm
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	goto Q
bj:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if cy < cx {
		aO = cw
		aP = cx
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aA = f0
	cz = base.B2i32(cy == 0)
	goto bk
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
	goto S
bm:
	f2 = m.G36
	if ba != f2 {
		goto bo
	}
	f3 = m.G36
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+44))
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aB = f5
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if aB != 0 {
		goto Q
	}
	goto P
bo:
	f6 = m.G35
	if ba == f6 {
		f7 = m.G35
		f8 = *(*int32)(unsafe.Add(a, uint32(f7)+44))
		f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aB = f9
		goto Z
	}
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[307])))
	gc = m.Env.PyObject_Format(m, c, gb)
	a = m.M
	aB = gc
	goto Z
aa:
	d5 = 0
	i = c
	j = d
	k = d5
	q = d0
	l = d5
	r = d1
	n = d2
	s = d3
	o = g
	p = h
	t = d4
	goto a
s:
	dZ = 0
	d0 = dZ
	d1 = bF
	d2 = bG
	d3 = dZ
	d4 = w
	goto aa
t:
	d0 = bB
	d1 = bC
	d2 = bD
	d3 = bE
	d4 = 0
	goto aa
c:
	gX = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[308])))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c5 == 0 {
		goto bp
	}
	gZ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	B = gZ
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	c6 = 106
	if B == 0 {
		bF = c6
		bG = u
		goto s
	}
	g1 = m.G31
	if B == g1 {
		goto ab
	}
	g2 = m.G30
	if B == g2 {
		goto ab
	}
	g3 = m.G5
	if B != g3 {
		goto br
	}
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	c7 = base.B2i32(bd < 1073741824)
	c8 = m.G31
	if B != c8 {
		bg = B
		dc = c7
		dd = bd
		goto ac
	}
	bi = c8
	dg = c7
	dh = bd
bs:
	if dg == 0 {
		aF = bi
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dh + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	di = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < di {
		aF = W
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dj
	if dj != 0 {
		aF = W
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aF = W
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = aF
ad:
	g7 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[309])))
	dk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dk {
		G = bj
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dk + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[309])))
	G = g9
bt:
	ha = m.G5
	if u == ha {
		goto bu
	}
	hb = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[310])))
	hc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dm == 0 {
		goto bv
	}
	hd = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, u, dl)
	a = m.M
	v = hd
bw:
	if v != 0 {
		goto bx
	}
	dn = 0
	i = c
	j = d
	k = f
	q = dn
	l = G
	r = 111
	n = u
	s = dn
	o = g
	p = h
	t = w
	goto a
ae:
	gW = m.G5
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	u = c3
	goto c
bb:
	gx = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[305])))
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cP == 0 {
		goto by
	}
	gz = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, e, cO)
	a = m.M
	ab = gz
bz:
	gB = m.G5
	if ab != 0 {
		goto bA
	}
	aD = 0
	i = c
	j = d
	k = aD
	q = aD
	l = aD
	r = 100
	n = gB
	s = aD
	o = g
	p = h
	t = w
	goto a
a7:
	gm = m.Env.PyObject_GetAttr(m, e, cG)
	a = m.M
	y = gm
	goto a8
a9:
	cI = 0
	cJ = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	gt = m.G5
	if cJ < cI {
		bB = y
		bC = bb
		bD = gt
		bE = cI
		goto t
	}
	cK = cJ
	goto ba
by:
	gA = m.Env.PyObject_GetAttr(m, e, cO)
	a = m.M
	ab = gA
	goto bz
bA:
	gC = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cQ {
		u = ab
		goto c
	}
	gD = m.G5
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = cR
	if cR == 0 {
		c3 = ab
		goto ae
	}
	u = ab
	goto c
bc:
	gH = m.Env.PyObject_GetAttr(m, e, cS)
	a = m.M
	z = gH
	goto bd
be:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	gN = m.G5
	if cV < cU {
		bB = z
		bC = bc
		bD = gN
		bE = cU
		goto t
	}
	cW = cV
	goto bf
bg:
	gS = m.Env.PyObject_GetAttr(m, e, cZ)
	a = m.M
	ac = gS
	goto bh
bi:
	gU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c1 {
		u = ac
		goto c
	}
	gV = m.G5
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = c2
	if c2 != 0 {
		u = ac
		goto c
	}
	c3 = ac
	goto ae
bp:
	g0 = m.Env.PyObject_GetAttr(m, d, c4)
	a = m.M
	B = g0
	goto bq
ac:
	if dc == 0 {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g4 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[311])))
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		f = bh
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[311])))
	f = g6
	goto ad
br:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if !(c9 <= da) {
		bB = 0
		bC = c6
		bD = u
		bE = c9
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	db = base.B2i32(bf < 1073741824)
	if da != 0 {
		bi = be
		dg = db
		dh = bf
		goto bs
	}
	bg = be
	dc = db
	dd = bf
	goto ac
ag:
	i = c
	j = d
	k = f
	q = D
	l = v
	r = 112
	n = u
	s = 0
	o = g
	p = h
	t = w
	goto a
h:
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dY + 1
bB:
	aT = R
	aU = c
	aV = d
	aW = f
	aX = aN
	aY = u
	aZ = R
	X = g
	a0 = h
	goto f
v:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ig = m.G17
	if bt != ig {
		goto bC
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dM + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
bE:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = m.G17
	if bu != is {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dN {
		H = v
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dN + 1
	H = v
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	dO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iF
	dP = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	iG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = 25
	bx = 31
	by = 2
	bz = 7
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aM = Fn9909(m, b+64, 5, iG+iH+iI+13, dP<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(dP)>>(uint(by)%32))&bz|(dQ<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(dQ)>>(uint(by)%32))&bz)|(dR<<(uint(bw)%32)>>(uint(bx)%32)+int32(uint32(dR)>>(uint(by)%32))&bz))
	a = m.M
	if aM != 0 {
		goto bG
	}
	i = c
	j = d
	k = f
	q = D
	l = v
	r = 112
	n = u
	s = 0
	o = g
	p = h
	t = H
	goto a
bu:
	hr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[314])))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dt == 0 {
		goto bH
	}
	ht = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	x = ht
bI:
	hv = m.G5
	if x != 0 {
		goto bJ
	}
	du = 0
	i = c
	j = d
	k = f
	q = du
	l = G
	r = 115
	n = hv
	s = du
	o = g
	p = h
	t = w
	goto a
bv:
	he = m.Env.PyObject_GetAttr(m, u, dl)
	a = m.M
	v = he
	goto bw
bx:
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = m.G17
	if bk != hf {
		goto bK
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		D = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
	D = c
	goto v
bK:
	hg = m.G36
	if bk != hg {
		goto bL
	}
	hh = m.G36
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+44))
	hj = m.T0[hi].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aG = hj
aj:
	if aG != 0 {
		D = aG
		goto v
	}
	dr = 0
	i = c
	j = d
	k = f
	q = dr
	l = v
	r = 112
	n = u
	s = dr
	o = g
	p = h
	t = w
	goto a
bL:
	hk = m.G35
	if bk == hk {
		hl = m.G35
		hm = *(*int32)(unsafe.Add(a, uint32(hl)+44))
		hn = m.T0[hm].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aG = hn
		goto aj
	}
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[307])))
	hq = m.Env.PyObject_Format(m, c, hp)
	a = m.M
	aG = hq
	goto aj
bH:
	hu = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	x = hu
	goto bI
bJ:
	dv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dv {
		goto ak
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dw
	if dw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = m.G17
	if bl != hw {
		goto bM
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		A = c
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
	A = c
al:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hJ = m.G17
	if bm != hJ {
		goto bN
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		C = f
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dz + 1
	C = f
am:
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hW = m.G17
	if bn != hW {
		goto bO
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dA + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	aJ = x
bQ:
	dB = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	dC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(A)+8))
	id = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ie = m.G5
	bo = 25
	bp = 31
	bq = 2
	br = 7
	dF = Fn9909(m, b+64, 5, id+(ic+ib)+19, dD<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(dD)>>(uint(bq)%32))&br|(dC<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(dC)>>(uint(bq)%32))&br)|(dE<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(dE)>>(uint(bq)%32))&br))
	a = m.M
	if dF != 0 {
		goto bR
	}
	i = c
	j = d
	k = f
	q = 0
	l = x
	r = 116
	n = ie
	s = A
	o = g
	p = h
	t = C
	goto a
bM:
	hx = m.G36
	if bl != hx {
		goto bS
	}
	hy = m.G36
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	hA = m.T0[hz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aH = hA
an:
	hI = m.G5
	if aH != 0 {
		A = aH
		goto al
	}
	dy = 0
	i = c
	j = d
	k = f
	q = dy
	l = x
	r = 116
	n = hI
	s = dy
	o = g
	p = h
	t = w
	goto a
bS:
	hB = m.G35
	if bl == hB {
		hC = m.G35
		hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
		hE = m.T0[hD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aH = hE
		goto an
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[307])))
	hH = m.Env.PyObject_Format(m, c, hG)
	a = m.M
	aH = hH
	goto an
bN:
	hK = m.G36
	if bm != hK {
		goto bT
	}
	hL = m.G36
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+44))
	hN = m.T0[hM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aI = hN
ao:
	hV = m.G5
	if aI != 0 {
		C = aI
		goto am
	}
	i = c
	j = d
	k = f
	q = 0
	l = x
	r = 116
	n = hV
	s = A
	o = g
	p = h
	t = w
	goto a
bT:
	hO = m.G35
	if bm == hO {
		hP = m.G35
		hQ = *(*int32)(unsafe.Add(a, uint32(hP)+44))
		hR = m.T0[hQ].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aI = hR
		goto ao
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[307])))
	hU = m.Env.PyObject_Format(m, f, hT)
	a = m.M
	aI = hU
	goto ao
bO:
	hX = m.G36
	if bn != hX {
		goto bU
	}
	hY = m.G36
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+44))
	h0 = m.T0[hZ].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	ad = h0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	h8 = m.G5
	if ad != 0 {
		aJ = ad
		goto bQ
	}
	i = c
	j = d
	k = f
	q = 0
	l = x
	r = 116
	n = h8
	s = A
	o = g
	p = h
	t = C
	goto a
bU:
	h1 = m.G35
	if bn == h1 {
		h2 = m.G35
		h3 = *(*int32)(unsafe.Add(a, uint32(h2)+44))
		h4 = m.T0[h3].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		ad = h4
		goto ap
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[307])))
	h7 = m.Env.PyObject_Format(m, x, h6)
	a = m.M
	ad = h7
	goto ap
bR:
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	R = dF
	aN = x
	goto h
bC:
	ih = m.G36
	if bt != ih {
		goto bV
	}
	ii = m.G36
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
	ik = m.T0[ij].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aK = ik
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if aK == 0 {
		goto ag
	}
	goto bE
bV:
	il = m.G35
	if bt == il {
		im = m.G35
		in = *(*int32)(unsafe.Add(a, uint32(im)+44))
		io = m.T0[in].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aK = io
		goto at
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[307])))
	ir = m.Env.PyObject_Format(m, f, iq)
	a = m.M
	aK = ir
	goto at
bF:
	it = m.G36
	if bu != it {
		goto bW
	}
	iu = m.G36
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+44))
	iw = m.T0[iv].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aL = iw
au:
	if aL == 0 {
		goto ag
	}
	H = aL
	goto ah
bW:
	ix = m.G35
	if bu == ix {
		iy = m.G35
		iz = *(*int32)(unsafe.Add(a, uint32(iy)+44))
		iA = m.T0[iz].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		aL = iA
		goto au
	}
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[307])))
	iD = m.Env.PyObject_Format(m, v, iC)
	a = m.M
	aL = iD
	goto au
bG:
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		R = aM
		aN = v
		goto h
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		R = aM
		aN = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	R = aM
	aN = v
	goto h
}
func Fn11025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, b, bj, fG, ay, b6, bk, b7, bl, b8, bm, b9, bn, ca, fH, fI int32
	var bo, cb, bp, cc, bq, cd, br, ce, az, fJ, fK, fL, fM, fN, cf, cg int32
	var bs, ch, bt, fO, ci, cj, bu, P, Q, fP, fQ, fR, fS, ck, cl, v int32
	var l, c, h, aA, bv, fT, fU, g, cm, cn, co, aB, fV, fW, fX, fY int32
	var aC, cp, cq, cr, cs, ct, cu, cv, cw, p, fZ, bw, w, f0, cx, ac int32
	var cy, aD, cz, f1, ad, ae, R, cA, cB, f2, bx, f3, af, cC, cD, f4 int32
	var f5, f6, cE, r, f7, cF, f8, cG, f9, ga, x, cH, cI, cJ, cK, cL int32
	var gb, by, gc, ag, cM, cN, gd, ge, gf, cO, s, gg, cP, gh, cQ, gi int32
	var gj, H, cR, cS, gk, gl, d, cT, cU, cV, cW, cX, cY, ah, gm, cZ int32
	var c0, gn, gp, gq, c1, gr, c2, c3, c4, c5, c6, c7, c8, bz, c9, gs int32
	var gt, gu, ai, da, db, bA, gv, dc, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, aE, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, I int32
	var gH, gI, S, do, dp, bB, gJ, gK, aj, dq, dr, ds, dt, aF, du, dv int32
	var dw, aG, dx, dy, dz, aH, aI, aJ, dA, y, z, A, B, C, dB, aK int32
	var dC, dD, D, q, E, J, F, dE, dF, dG, dH, dI, dJ, dK, dL, ak int32
	var gL, e, gM, K, gN, n, gO, gP, gQ, al, bC, bD, dM, dN, bE, bF int32
	var dO, bG, gR, bH, dP, gS, dQ, bI, dR, bJ, bK, dS, dT, bL, dU, gT int32
	var i, aL, gU, gV, gW, gX, aM, dV, L, dW, dX, dY, gY, f, gZ, N int32
	var g0, o, g1, g2, g3, am, bM, bN, dZ, d0, bO, bP, d1, bQ, g4, bR int32
	var d2, g5, d3, bS, d4, bT, bU, d5, d6, bV, d7, g6, j, aN, g7, g8 int32
	var d8, d9, ea, T, aO, aP, g9, ha, aQ, eb, ec, ed, ee, aR, aS, aT int32
	var aU, ef, eg, hb, hc, hd, eh, k, ei, ej, he, hf, aV, ek, el, em int32
	var en, eo, ep, hg, eq, er, es, hh, et, aW, hi, aX, aY, eu, ev, ew int32
	var ex, ey, ez, aZ, eA, eB, hj, hk, hl, hm, hn, ho, bW, an, ao, ap int32
	var aq, bX, bY, bZ, eC, a0, hp, a1, a2, eD, eE, eF, eG, eH, eI, ar int32
	var O, a3, eJ, eK, eL, a4, eM, eN, eO, a5, eP, eQ, eR, t, b0, hq int32
	var eS, eT, eU, b1, eV, as, eW, b2, eX, U, V, b3, hr, eY, hs, eZ int32
	var e0, e1, a6, e2, e3, e4, e5, e6, e7, W, a7, a8, ht, hu, a9, e8 int32
	var e9, fa, fb, fc, fd, X, hv, at, au, av, fe, Y, hw, ff, hx, fg int32
	var fh, b4, fi, b5, Z, aa, ab, fj, fk, u, G, fl, fm, ba, fn, fo int32
	var bb, fp, fq, bc, fr, fs, bd, ft, fu, aw, be, hy, hz, hA, bf, fv int32
	var fw, bg, fx, fy, bh, fz, fA, bi, fB, fC, fD, ax int32
	var fE, hB, hC int64
	var hD float64
	_, _, _, _ = fL, ha, hu, hA
	fF = m.G0
	b = fF - 160
	m.G0 = b
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fE
	bj = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fG
	hB = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hC
	if l3 == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto j
	}
	if ay == 0 {
		goto ab
	}
	b6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 92935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 30434
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, az+123345, b)
	a = m.M
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto p
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		goto r
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		goto r
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	fD = m.G1
	Fn10781(m, fD+92889, 678, fD+933)
	a = m.M
	ax = 0
l:
	m.G0 = b + 160
	return ax
j:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf == 0 {
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto k
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 92935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 30434
	hy = m.G10
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, be+123345, b+32)
	a = m.M
	goto j
aR:
	aw = Q + 2
	goto c
aS:
	aw = Q + 3
	goto c
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA < 1073741824 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
af:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, fU, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	aB = 679
	if g == co {
		at = bv
		au = c
		av = aB
		goto d
	}
	fV = m.G31
	if g == fV {
		goto ah
	}
	fW = m.G30
	if g == fW {
		goto ah
	}
	fX = m.G5
	if g != fX {
		goto aU
	}
ah:
	fY = m.G31
	cq = base.B2i32(g == fY)
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto ai
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cs
	if cs != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	if cq == ct {
		goto aW
	}
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		u = cu
		G = c
		goto e
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	u = cw
	G = c
e:
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aj
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ba == 0 {
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto s
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fo
	if fo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bb == 0 {
		goto t
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fp {
		goto t
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fq
	if fq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == 0 {
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto u
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bd == 0 {
		ax = u
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		ax = u
		goto l
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fu
	if fu != 0 {
		ax = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ax = u
	goto l
ak:
	cf = 0
	cg = (cf - l2) & 3
	if cg == cf {
		bu = l2
		goto aX
	}
	bs = b + 96 + l2<<2
	ch = cg
	bt = l2
aY:
	fO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fO == 0 {
		aw = bt
		goto c
	}
	ci = bt + 1
	cj = ch + -1
	if cj != 0 {
		bs = bs + 4
		ch = cj
		bt = ci
		goto aY
	}
	bu = ci
aX:
	if uint32(l2+-1) < 3 {
		goto m
	}
	P = b + 96 + bu<<2
	Q = bu
aZ:
	fP = *(*int32)(unsafe.Add(a, uint32(P)))
	if fP == 0 {
		aw = Q
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fQ != 0 {
		goto a0
	}
	aw = Q + 1
	goto c
aO:
	fM = m.G1
	fN = Fn10947(m, l3, b6, b+64, b+96, l2, ay, fM+92935)
	a = m.M
	if fN < 0 {
		goto j
	}
	goto ak
ab:
	if l2 != 4 {
		goto aQ
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cc + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cd + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ce {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ce + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	goto m
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ca {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ca + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	fH = m.G1
	fI = Fn10947(m, l3, b6, b+64, b+96, l2, ay, fH+92935)
	a = m.M
	if fI < 0 {
		goto j
	}
	if 3 < uint32(l2) {
		goto m
	}
	goto ak
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	goto ac
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b8 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	goto ad
aP:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b7 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b7 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	goto ae
a0:
	fR = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fR == 0 {
		goto aR
	}
	fS = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fS == 0 {
		goto aS
	}
	ck = 4
	cl = Q + ck
	if cl != ck {
		P = P + 16
		Q = cl
		goto aZ
	}
	goto m
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	if aA == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 2
	goto af
v:
	if aa == 0 {
		u = Z
		G = ab
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fj {
		u = Z
		G = ab
		goto e
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fk
	if fk != 0 {
		u = Z
		G = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	u = Z
	G = ab
	goto e
f:
	hw = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < ff {
		goto a9
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = ff + 1
a9:
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		goto al
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	if fh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	b4 = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(b4)))
	if fi <= 1073741823 {
		goto ba
	}
	Z = b4
	aa = Y
	ab = b4
	goto v
d:
	fe = m.G1
	Fn10781(m, fe+92889, av, fe+933)
	a = m.M
	Z = 0
	aa = at
	ab = au
	goto v
w:
	eC = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(eC))) = hp
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a0 == 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
x:
	if a2 == 0 {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eF {
		goto y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eG
	if eG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	if a1 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto z
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
z:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 == O {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eJ {
		goto A
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eK
	if eK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eL
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a4 == eL {
		goto B
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eM {
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eN
	if eN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
B:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eO
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a5 == eO {
		goto C
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eP {
		goto C
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eQ
	if eQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eR = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	t = *(*int32)(unsafe.Add(a, uint32(eR)))
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(eR))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	if t == b0 {
		goto bb
	}
	hq = m.G5
	if t != hq {
		goto bc
	}
bb:
	eS = 0
	if t == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	eX = 0
	U = eX
	V = eX
	b3 = eS
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	Fn10782(m, ar, b+140, b+144, b+148)
	a = m.M
	hr = m.G5
	eY = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < eY {
		goto be
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = eY + 1
be:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = b3
	if a6 == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if V == 0 {
		goto F
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	if U == 0 {
		goto G
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a8 == 0 {
		goto an
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if ht == W {
		goto an
	}
	hu = m.Env.PyException_SetTraceback(m, a8, W)
	a = m.M
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = a8
	if a9 == 0 {
		goto H
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e8 {
		goto H
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e9
	if e9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
H:
	if a7 == 0 {
		goto I
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fa {
		goto I
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fb
	if fb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if W == 0 {
		goto J
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fc {
		goto J
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	if fd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	hv = m.G5
	at = bY
	au = hv
	av = bZ
	goto d
g:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dE
	if E == dE {
		goto K
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	if D == dH {
		goto L
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if ak != 0 {
		goto bf
	}
	e = 0
bg:
	gM = m.G80
	K = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = m.G79
	if e == K {
		L = ak
		goto N
	}
	n = *(*int32)(unsafe.Add(a, uint32(gN)))
	if e == n {
		L = ak
		goto N
	}
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	if -1 < gP {
		goto ao
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gQ&64 == 0 {
		goto ao
	}
	if K == 0 {
		goto bh
	}
	al = 1
	if e == K {
		i = al
		goto a
	}
	if e == n {
		i = al
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bC != 0 {
		goto bi
	}
	bD = e
bj:
	if bD == 0 {
		goto bk
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dM != K {
		bD = dM
		goto bj
	}
	i = al
a:
	aL = i
O:
	aM = ak
	dV = aL
bl:
	if dV == 0 {
		goto bm
	}
	L = aM
N:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = dW
	if L == dW {
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		goto n
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	et = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(et)))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(et))) = hi
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aW == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eu {
		goto P
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev
	if ev != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
P:
	if aY == 0 {
		goto Q
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ew {
		goto Q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ex
	if ex != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Q:
	if aX == 0 {
		Y = q
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		Y = q
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez
	if ez != 0 {
		Y = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	Y = q
	goto f
h:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dB
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK == dB {
		D = y
		q = z
		E = A
		J = B
		F = C
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dC {
		D = y
		q = z
		E = A
		J = B
		F = C
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dD
	if dD != 0 {
		D = y
		q = z
		E = A
		J = B
		F = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = y
	q = z
	E = A
	J = B
	F = C
	goto g
o:
	dA = 0
	y = dA
	z = aH
	A = aI
	B = aJ
	C = dA
	goto h
ap:
	aH = 0
	aI = l
	aJ = 683
	goto o
aq:
	dz = 0
	y = dz
	z = dz
	A = l
	B = cH
	C = x
	goto h
R:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[320])))
	S = m.Env.PyUnicode_Concat(m, gI, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == 0 {
		goto bn
	}
	do = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	gJ = m.G67
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	aj = Fn10786(m, gK, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	dq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ds = 686
	if aj != 0 {
		goto bo
	}
	dt = 0
	y = dt
	z = d
	A = dt
	B = ds
	C = bB
	goto h
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	if ae == df {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	if ad == di {
		goto T
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dj {
		goto T
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dk
	if dk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	if R == dl {
		goto U
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto U
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Y = d
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gv = m.G17
	if bA != gv {
		goto br
	}
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dc {
		I = v
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dc + 1
	I = v
	goto R
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bs:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gs
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, gu, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto av
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if ai != 0 {
		goto bp
	}
	bY = d
	bZ = 695
	goto w
V:
	if bz != 0 {
		goto bq
	}
	goto au
bt:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		at = aC
		au = c
		av = aB
		goto d
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		at = aC
		au = c
		av = aB
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	at = aC
	au = c
	av = aB
	goto d
aU:
	aC = 0
	cp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cp < aC {
		goto bt
	}
	cq = cp
	goto aV
aW:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bw = fZ
bu:
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	if w == 0 {
		goto bv
	}
	f0 = m.G5
	if w != f0 {
		goto bw
	}
bv:
	cx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if cx != 0 {
		bw = cx
		goto bu
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = ac
	ae = ac
	R = ac
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cA + 1
by:
	cB = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[322])))
	bx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[323])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bx, f3)
	a = m.M
	if af == 0 {
		goto bz
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		r = af
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cC + 1
	r = af
aw:
	f7 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[324])))
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cG == 0 {
		goto bA
	}
	f9 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, r, cF)
	a = m.M
	x = f9
bB:
	cH = 683
	if x != 0 {
		goto bC
	}
	cI = 0
	y = r
	z = cI
	A = l
	B = cH
	C = cI
	goto h
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cy + 1
bD:
	aD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	cz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cz {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cz + 1
bE:
	f1 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ad = w
	ae = aD
	R = f1
	goto bx
bz:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bF
	}
	f4 = m.G11
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cD, f5)
	a = m.M
	if f6 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cE = Fn10802(m, bx)
	a = m.M
	if cE == 0 {
		goto ap
	}
	r = cE
	goto aw
bA:
	ga = m.Env.PyObject_GetAttr(m, r, cF)
	a = m.M
	x = ga
	goto bB
bC:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		goto ax
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	cL = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[322])))
	by = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[323])))
	gc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gb, by, gc)
	a = m.M
	if ag == 0 {
		goto bG
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cM {
		s = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM + 1
	s = ag
ay:
	gg = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[325])))
	gh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cQ == 0 {
		goto bH
	}
	gi = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, s, cP)
	a = m.M
	H = gi
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H == 0 {
		c3 = s
		c4 = l
		c5 = x
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto aA
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	d = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto aB
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto aC
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cX {
		goto aD
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cY
	if cY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	if d == ah {
		c3 = ah
		c4 = ah
		c5 = ah
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gm = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[327])))
	if d == cZ {
		goto au
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G36
	if c0 != gn {
		goto bJ
	}
	gp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = (gp ^ -1) & 1
	goto V
bG:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bK
	}
	gd = m.G11
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, cN, ge)
	a = m.M
	if gf == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cO = Fn10802(m, by)
	a = m.M
	if cO == 0 {
		goto aq
	}
	s = cO
	goto ay
bH:
	gj = m.Env.PyObject_GetAttr(m, s, cP)
	a = m.M
	H = gj
	goto bI
az:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c6
	D = c3
	q = c6
	E = c4
	J = 683
	F = c5
	goto g
bJ:
	gq = m.G35
	if c0 == gq {
		hD = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bz = base.F64_ne(hD, float64(0))
		goto V
	}
	c1 = 0
	gr = m.Env.PyObject_RichCompare(m, d, cZ, int32(3))
	a = m.M
	c2 = Fn10977(m, gr)
	a = m.M
	if c1 <= c2 {
		bz = c2
		goto V
	}
	aH = d
	aI = c1
	aJ = 684
	goto o
br:
	gw = m.G36
	if bA != gw {
		goto bL
	}
	gx = m.G36
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
	gz = m.T0[gy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aE = gz
aE:
	if aE != 0 {
		I = aE
		goto R
	}
	aH = d
	aI = 0
	aJ = 686
	goto o
bL:
	gA = m.G35
	if bA == gA {
		gB = m.G35
		gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
		gD = m.T0[gC].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		aE = gD
		goto aE
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[328])))
	gG = m.Env.PyObject_Format(m, v, gF)
	a = m.M
	aE = gG
	goto aE
bn:
	dw = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == dw {
		goto W
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dx {
		goto W
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dy
	if dy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
W:
	y = 0
	z = d
	A = dw
	B = 686
	C = I
	goto h
bo:
	aF = 0
	Fn10831(m, aj, aF, aF, aF)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto aF
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aH = d
	aI = aF
	aJ = ds
	goto o
bf:
	gL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e = gL
	goto bg
i:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = bX
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX
	*(*int32)(unsafe.Add(a, uint32(an))) = bX
	bY = q
	bZ = ap
	goto w
bM:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn10976(m, aZ, b+120, b+116, b+112)
	a = m.M
	Fn10782(m, aZ, b+132, b+128, b+124)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto aG
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10783(m, aZ, hj, hk, hl)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10827(m, aZ, hm, hn, ho)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	an = b + 112
	ao = b + 116
	ap = 693
	aq = b + 120
	goto i
bm:
	if aM != 0 {
		goto bN
	}
	f = 0
bO:
	gZ = m.G74
	N = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = m.G75
	if f == N {
		goto X
	}
	o = *(*int32)(unsafe.Add(a, uint32(g0)))
	if f == o {
		goto X
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+84))
	if -1 < g2 {
		goto aH
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g3&64 == 0 {
		goto aH
	}
	if N == 0 {
		goto bP
	}
	am = 1
	if f == N {
		j = am
		goto b
	}
	if f == o {
		j = am
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bM != 0 {
		goto bQ
	}
	bN = f
bR:
	if bN == 0 {
		goto bS
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if dZ != N {
		bN = dZ
		goto bR
	}
	j = am
b:
	aN = j
Y:
	d8 = aN
bT:
	if d8 == 0 {
		goto bU
	}
X:
	d9 = m.G1
	Fn10781(m, d9+92889, J, d9+933)
	a = m.M
	Fn10782(m, p, b+156, b+152, b+136)
	a = m.M
	ea = m.Env.PyThreadState_Get(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto aI
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if g9 == T {
		goto aI
	}
	ha = m.Env.PyException_SetTraceback(m, aP, T)
	a = m.M
aI:
	aQ = *(*int32)(unsafe.Add(a, uint32(ea)+88))
	*(*int32)(unsafe.Add(a, uint32(ea)+88)) = aP
	if aQ == 0 {
		goto Z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto Z
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	if aO == 0 {
		goto aa
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ee
	if ee != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aa:
	aR = 691
	aS = b + 136
	aT = b + 152
	aU = b + 156
	if T == 0 {
		an = aS
		ao = aT
		ap = aR
		aq = aU
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ef {
		an = aS
		ao = aT
		ap = aR
		aq = aU
		goto i
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eg
	if eg != 0 {
		an = aS
		ao = aT
		ap = aR
		aq = aU
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	an = aS
	ao = aT
	ap = aR
	aq = aU
	goto i
ao:
	gU = m.Env.PyErr_GivenExceptionMatches(m, e, K)
	a = m.M
	if gU == 0 {
		goto bV
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)+88))
	L = gV
	goto N
bh:
	dQ = 1
	if e == n {
		i = dQ
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bI == 0 {
		goto bW
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= dR {
		goto bX
	}
	aL = 0
	goto O
bk:
	gR = m.G14
	if K == gR {
		i = al
		goto a
	}
	bH = e
bY:
	if bH == 0 {
		goto bZ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if dP != n {
		bH = dP
		goto bY
	}
	i = al
	goto a
bi:
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if !(1 <= dN) {
		aL = 0
		goto O
	}
	bE = bC + 16
	bF = dN + -1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = base.B2i32(dO == K) | base.B2i32(dO == n)
	if bG != 0 {
		i = bG
		goto a
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto b0
	}
	i = bG
	goto a
bZ:
	gS = m.G14
	aL = base.B2i32(n == gS)
	goto O
bW:
	bL = e
b1:
	if bL == 0 {
		goto b2
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if dU != n {
		bL = dU
		goto b1
	}
	i = dQ
	goto a
bX:
	bJ = bI + 16
	bK = dR + -1
b3:
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dT = base.B2i32(dS == n)
	if dS == n {
		i = dT
		goto a
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto b3
	}
	i = dT
	goto a
b2:
	gT = m.G14
	i = base.B2i32(n == gT)
	goto a
bV:
	gW = m.Env.PyErr_GivenExceptionMatches(m, e, n)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(p)+88))
	aM = gX
	dV = gW
	goto bl
bN:
	gY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f = gY
	goto bO
bU:
	hb = m.G70
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn10780(m, p, hc)
	a = m.M
	if hd == 0 {
		bY = q
		bZ = J
		goto w
	}
	eh = m.G1
	Fn10781(m, eh+92889, J, eh+933)
	a = m.M
	Fn10782(m, p, b+136, b+152, b+156)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ei + 1
b4:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aV = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), int32(0))
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto aJ
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	if el != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if aV == 0 {
		goto bM
	}
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aK
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aK:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10759(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aM:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = es
	hh = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10759(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
	goto n
aH:
	g7 = m.Env.PyErr_GivenExceptionMatches(m, f, N)
	a = m.M
	if g7 != 0 {
		goto X
	}
	g8 = m.Env.PyErr_GivenExceptionMatches(m, f, o)
	a = m.M
	d8 = g8
	goto bT
bP:
	d3 = 1
	if f == o {
		j = d3
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bS == 0 {
		goto b6
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= d4 {
		goto b7
	}
	aN = 0
	goto Y
bS:
	g4 = m.G14
	if N == g4 {
		j = am
		goto b
	}
	bR = f
b8:
	if bR == 0 {
		goto b9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if d2 != o {
		bR = d2
		goto b8
	}
	j = am
	goto b
bQ:
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if !(1 <= d0) {
		aN = 0
		goto Y
	}
	bO = bM + 16
	bP = d0 + -1
ca:
	d1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = base.B2i32(d1 == N) | base.B2i32(d1 == o)
	if bQ != 0 {
		j = bQ
		goto b
	}
	if bP != 0 {
		bO = bO + 4
		bP = bP + -1
		goto ca
	}
	j = bQ
	goto b
b9:
	g5 = m.G14
	aN = base.B2i32(o == g5)
	goto Y
b6:
	bV = f
cb:
	if bV == 0 {
		goto cc
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if d7 != o {
		bV = d7
		goto cb
	}
	j = d3
	goto b
b7:
	bT = bS + 16
	bU = d4 + -1
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	d6 = base.B2i32(d5 == o)
	if d5 == o {
		j = d6
		goto b
	}
	if bU != 0 {
		bT = bT + 4
		bU = bU + -1
		goto cd
	}
	j = d6
	goto b
cc:
	g6 = m.G14
	j = base.B2i32(o == g6)
	goto b
bc:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eV {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eV + 1
ce:
	as = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if as != 0 {
		goto cf
	}
	b2 = 0
aN:
	U = b2
	V = b1
	b3 = t
	goto bd
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		b2 = as
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eW + 1
	b2 = as
	goto aN
ba:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = fi + 1
	Z = b5
	aa = Y
	ab = b5
	goto v
}
func Fn14170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13817(m, l0)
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
	Fn14073(m, 0)
	a = m.M
	fy = m.G1
	Fn13806(m, fy+97798, J, fy+2798)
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
	Fn13761(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	hg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn13761(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Fn13761(m, Y)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn13761(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	hi = m.G70
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn14107(m, l1, hj)
	a = m.M
	if hk == Y {
		Z = l1
		ar = x
		goto au
	}
	eb = m.G1
	Fn13806(m, eb+97551, x, eb+2798)
	a = m.M
	Fn14074(m, l1, b+100, b+96, b+104)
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
	aQ = Fn14171(m, hl, L, hm)
	a = m.M
	if aQ != 0 {
		goto aw
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ed
	Fn13761(m, ed)
	a = m.M
	Fn14111(m, aq, b+80, b+76, b+72)
	a = m.M
	Fn14074(m, aq, b+92, b+88, b+84)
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
	Fn14086(m, aq, hn, ho, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn13834(m, aq, hq, hr, hs)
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
	fL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[330])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[331])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[332])))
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
	a9 = Fn13804(m, ab, cl, cm)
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
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[333])))
	fX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[334])))
	fY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[330])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[335])))
	ba = Fn13803(m, ac+893416, cu, fW, c, fX, fY, fZ)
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
	m.Env.PyErr_SetString(m, fG, fE+78268)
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
	a5 = Fn14154(m, a4)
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
	cc = Fn13809(m, a7)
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
	Fn13761(m, h5)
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
	eS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[336])))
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
	hD = m.G70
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
	hF = Fn14108(m, G, D)
	a = m.M
	bU = hF
S:
	if bU == 0 {
		H = aV
		goto h
	}
aZ:
	e9 = m.G1
	Fn13806(m, e9+97551, aV, e9+2798)
	a = m.M
	Fn14074(m, l1, b+104, b+96, b+100)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bV != 0 {
		goto a1
	}
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fa + 4168
	hM = m.G27
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, fa+11168, b)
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
	m.Env.PyErr_SetString(m, hf, hd+55649)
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
	Fn13761(m, g4)
	a = m.M
	ak = b + 100
	al = x
	p = h
	q = y
	s = l
	goto f
as:
	f0 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[337])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[337])))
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
	gi = Fn14133(m, o)
	a = m.M
	g = gi
	goto Y
bg:
	gh = Fn14132(m, o)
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
	br = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[338])))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		dg = br
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[338])))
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
	gX = m.Env.Py_EnterRecursiveCall(m, gW+19374)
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
	gq = m.Env.PyErr_Format(m, gp, gm+123429, b+16)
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
	cS = 30434
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cR + cS
	gr = m.G25
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, cR+59554, b+32)
	a = m.M
	d = l1
	e = bj
	f = F
	goto a
bE:
	cS = 123923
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
	gv = Fn14141(m)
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
	c4 = 30434
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3 + c4
	gw = m.G25
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, c3+59554, b+48)
	a = m.M
	d = l1
	e = c2
	f = F
	goto a
bH:
	gz = m.T0[bn].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gA = Fn14140(m, gz)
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
	c4 = 123923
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
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[339])))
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
	g1 = m.Env.Py_EnterRecursiveCall(m, g0+19374)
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
	dP = Fn14083(m, l0, aj, b+108)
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
	Fn13839(m, hC, bP, bP, bP)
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
	fb = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[336])))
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
	Fn13834(m, hT, hU, hV, hW)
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
func Fn14382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iw = *(*int64)(unsafe.Add(a, uint32(fY)+uint32(_consts[340])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2 + 28824
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a2 + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a2 + 123923
	f7 = m.G10
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, a2+123345, c+16)
	a = m.M
b:
	fW = m.G1
	Fn14309(m, fW+28816, 112, fW+2550)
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
	Fn14309(m, fK+28816, bz, fK+2550)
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
	cD = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[341])))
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
	f0 = Fn14349(m, l3, l1+l2<<2, c+72, c+68, l2, bL, fZ+28824)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0 + 28824
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0 + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a0 + 123923
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, a0+123345, c+48)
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
	fb = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[342])))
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
	df = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[341])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[343])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[344])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[345])))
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
	gz = Fn14369(m, c9, gy)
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[344])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[341])))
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
	as = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[344])))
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
	av = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[341])))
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
	g7 = Fn14369(m, dJ, g6)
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
	aw = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[346])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[348])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[349])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[350])))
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
	hN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[352])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[353])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h2 = m.G17
	if h1 == h2 {
		F = bg
		goto bX
	}
	ez = Fn14370(m, bg, h0)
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[353])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	h6 = m.G17
	if h5 == h6 {
		I = bh
		goto bY
	}
	eB = Fn14370(m, bh, h4)
	a = m.M
	if eB == 0 {
		goto aE
	}
	I = eB
bY:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[351])))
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
	A = Fn14371(m, c+72, 3, h9+ia+1, eD<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(eD)>>(uint(eG)%32))&eH|(eC<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(eC)>>(uint(eG)%32))&eH))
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
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[354])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[354])))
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
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[354])))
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
