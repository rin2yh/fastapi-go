//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p64"
	"unsafe"
)

func Fn2412(m *base.Module, l0 int32) int32 {
	a := m.M
	var e7, c, e8, bP, e9, fa, fb, bQ, bR, aS, aT, bS, bT, bU, bV, bW int32
	var bX, bg, fc, fd, fe, ff, bh, bY, bi, bZ, fg, b0, bj, fh, bk, fi int32
	var b1, bl, b2, b3, bm, b4, b5, bn, aU, bo, bp, b6, fj, b7, b8, aV int32
	var fk, aW, fl, b9, f, g, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, bq, gk, gl, gm, gn, V, br, gp, gq, ca, gr, gs, cb, gt int32
	var p, cc, cd, aX, ce, W, cf, gu, gv, gw, cg, ch, X, ci, gx, gy int32
	var gz, cj, ck, cl, cm, cn, gA, gB, L, co, gC, cp, Y, cq, gD, gE int32
	var gF, cr, cs, ct, cu, gG, gH, Z, gI, aa, cv, cw, gJ, ab, cx, cy int32
	var gK, x, cz, cA, gL, gM, y, cB, gN, gO, cC, gP, gQ, gR, N, aY int32
	var aZ, a0, a1, cD, cE, q, cF, cG, cH, cI, a2, gS, gT, O, gU, gV int32
	var gW, ac, ad, cJ, cK, cL, cM, ae, cN, cO, cP, cQ, gX, af, cR, cS int32
	var cT, gY, gZ, g0, cU, cV, g1, g2, ag, cW, g3, g4, g5, cX, cY, g6 int32
	var g7, z, g8, g9, ah, ha, ai, cZ, c0, aj, c1, c2, c3, c4, c5, hb int32
	var ak, c6, c7, bs, c8, hc, hd, he, c9, da, hf, hg, al, hh, am, db int32
	var dc, hi, r, dd, de, aH, a3, hj, hk, an, hl, ao, df, dg, hm, ap int32
	var dh, di, A, dj, dk, dl, dm, hn, ho, aq, hp, ar, dn, do, hq, as int32
	var dp, dq, dr, s, ds, dt, du, dv, aI, a4, hr, hs, at, ht, au, dw int32
	var dx, hu, av, dy, dz, B, dA, dB, dC, dD, hv, hw, aw, hx, ax, dE int32
	var dF, hy, ay, dG, dH, dI, az, dJ, dK, dL, dM, hz, aA, dN, dO, hA int32
	var aB, dP, dQ, hB, aC, dR, dS, hC, aD, dT, dU, dV, dW, hD, hE, hF int32
	var dX, dY, aE, dZ, d0, hG, hH, hI, d1, d2, C, d3, d4, bt, bu, bv int32
	var d5, bw, aJ, aK, d6, d7, a5, a6, t, u, v, d8, i, j, h, k int32
	var l, d9, ea, D, E, F, G, eb, ec, aL, aM, P, ed, ee, H, I int32
	var ef, eg, eh, d, b, hJ, hK, hL, hM, hN, aN, aO, hO, a7, ei, hP int32
	var a8, bx, aP, by, bz, bA, hQ, hR, hS, hT, hU, ej, ek, bB, el, hV int32
	var a9, em, w, bC, Q, en, o, eo, ep, bD, eq, er, es, et, eu, ev int32
	var hW, hX, ew, ex, ey, aF, e, aG, ba, ez, eA, eB, eC, eD, eE, hY int32
	var R, bb, eF, eG, hZ, J, eH, h0, bc, bE, aQ, bF, bG, bH, h1, eI int32
	var eJ, aR, bI, h2, bJ, eK, eL, eM, S, h3, h4, eN, bK, bL, h5, K int32
	var bd, bM, be, eO, eP, bN, T, eQ, eR, eS, eT, eU, h6, h7, eV, h8 int32
	var eW, eX, n, h9, ia, eY, U, ib, eZ, e0, e1, e2, e3, ic, bf, id int32
	var e4, e5, ie, ig, e6, bO int32
	var ih, ii, ij, ik, il, im int64
	_, _, _ = fg, hX, ib
	e7 = m.G0
	c = e7 - 240
	m.G0 = c
	e8 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[0])))
	if bP == 0 {
		goto aD
	}
	if bP != l0 {
		goto aE
	}
	bO = 0
x:
	m.G0 = c + 240
	return bO
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ + 1
aF:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[0]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1]))) = aS
	aT = 0
	if aS == aT {
		C = aT
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bS + 1
aG:
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[2]))) = bU
	if bU == 0 {
		C = aT
		goto e
	}
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[3]))) = bW
	if bW == 0 {
		C = aT
		goto e
	}
	bX = 0
	bg = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0])))
	fd = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2])))
	fe = m.Env.PyObject_SetAttrString(m, fc, bg+93996, fd)
	a = m.M
	if fe < bX {
		C = bX
		goto e
	}
	ff = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(ff)))
	if bh&-65536 == 51314688 {
		goto aH
	}
	bY = 16
	*(*int32)(unsafe.Add(a, uint32(c+bY))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+20))) = int32(uint32(bh)>>(uint(bY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c))) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi + 24533
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi + 53884
	bZ = c + 32
	fg = m.Env.PyOS_snprintf(m, bZ, int32(200), bi+71310, c)
	a = m.M
	b0 = 1
	bj = 0
	fh = m.Env.PyErr_WarnEx(m, bj, bZ, b0)
	a = m.M
	if fh < bj {
		d = bj
		b = b0
		goto a
	}
aH:
	bk = 0
	fi = m.G1
	b1 = m.Env.PyTuple_New(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[4]))) = b1
	if b1 == bk {
		C = bk
		goto e
	}
	bl = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+122704, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[5]))) = b3
	if b3 == bl {
		C = bl
		goto e
	}
	bm = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+122704, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6]))) = b5
	if b5 == bm {
		d = bm
		b = 1
		goto a
	}
	bn = 0
	aU = bn
	bo = bn
	bp = bn
aI:
	b6 = m.G1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b6+217280+aU))))
	b7 = fj & 31
	b8 = 0
	aV = m.Env.PyUnicode_DecodeUTF8(m, b6+217360+bo, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	if aV == b8 {
		aW = aV
		goto y
	}
	if uint32(bp) < 2 {
		aW = aV
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+32)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = fk
y:
	if aW == 0 {
		goto aJ
	}
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(fl+915652+aU+24))) = aW
	b9 = bp + 1
	if b9 != 19 {
		aU = aU + 4
		bo = bo + b7
		bp = b9
		goto aI
	}
	f = 0
	g = 1
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[7])))
	fo = m.Env.PyObject_Hash(m, fn)
	a = m.M
	if fo == -1 {
		d = f
		b = g
		goto a
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[8])))
	fr = m.Env.PyObject_Hash(m, fq)
	a = m.M
	if fr == -1 {
		d = f
		b = g
		goto a
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[9])))
	fu = m.Env.PyObject_Hash(m, ft)
	a = m.M
	if fu == -1 {
		d = f
		b = g
		goto a
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[10])))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		d = f
		b = g
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[11])))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		d = f
		b = g
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[12])))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		d = f
		b = g
		goto a
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[13])))
	fG = m.Env.PyObject_Hash(m, fF)
	a = m.M
	if fG == -1 {
		d = f
		b = g
		goto a
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[14])))
	fJ = m.Env.PyObject_Hash(m, fI)
	a = m.M
	if fJ == -1 {
		d = f
		b = g
		goto a
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[15])))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		d = f
		b = g
		goto a
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[16])))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		d = f
		b = g
		goto a
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[17])))
	fS = m.Env.PyObject_Hash(m, fR)
	a = m.M
	if fS == -1 {
		d = f
		b = g
		goto a
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18])))
	fV = m.Env.PyObject_Hash(m, fU)
	a = m.M
	if fV == -1 {
		d = f
		b = g
		goto a
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[19])))
	fY = m.Env.PyObject_Hash(m, fX)
	a = m.M
	if fY == -1 {
		d = f
		b = g
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[20])))
	f1 = m.Env.PyObject_Hash(m, f0)
	a = m.M
	if f1 == -1 {
		d = f
		b = g
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[21])))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		d = f
		b = g
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[22])))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		d = f
		b = g
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[23])))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		d = f
		b = g
		goto a
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[24])))
	gd = m.Env.PyObject_Hash(m, gc)
	a = m.M
	if gd == -1 {
		d = f
		b = g
		goto a
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[25])))
	gg = m.Env.PyObject_Hash(m, gf)
	a = m.M
	if gg == -1 {
		d = f
		b = g
		goto a
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto k
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[26])))
	if gj == 0 {
		goto aK
	}
	bq = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[0])))
	gl = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[19])))
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	gn = m.Env.PyObject_SetAttr(m, gk, gl, gm)
	a = m.M
	if gn < 0 {
		goto k
	}
aK:
	V = 1
	br = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if br == 0 {
		C = V
		goto e
	}
	gp = m.G1
	gq = m.Env.PyDict_GetItemString(m, br, gp+24533)
	a = m.M
	if gq != 0 {
		goto aL
	}
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[0])))
	gs = m.Env.PyDict_SetItemString(m, br, ca+24533, gr)
	a = m.M
	if gs < 0 {
		goto k
	}
aL:
	cb = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ih
	gt = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[23])))
	p = Fn2413(m, gt, c+32, 2)
	a = m.M
	if p != 0 {
		goto aM
	}
	d = V
	b = 4
a:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[0])))
	if hK == 0 {
		goto aN
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[1])))
	if d^1|base.B2i32(hM == 0) != 0 {
		goto f
	}
	hN = m.G1
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[27])))
	if aO == 0 {
		goto l
	}
	hO = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[28])))
	if a7 < 1 {
		goto z
	}
	ei = a7 + -1
	hP = *(*int32)(unsafe.Add(a, uint32(aO+ei<<3)+4))
	if hP < b {
		goto l
	}
	if a7 == 1 {
		goto z
	}
	a8 = 0
	bx = ei
aO:
	aP = int32(uint32(bx-a8)>>1) + a8
	by = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+4))
	if b < by {
		bz = a8
		bA = aP
		goto aP
	}
	if b <= by {
		bB = aP
		goto aQ
	}
	bz = aP + 1
	bA = bx
aP:
	if bz < bA {
		a8 = bz
		bx = bA
		goto aO
	}
	ej = aP
	ek = by
aR:
	bB = ej + base.B2i32(ek < b)
aQ:
	if a7 <= bB {
		goto l
	}
	el = aO + bB<<3
	hV = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if hV != b {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < em {
		n = a9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = em + 1
	n = a9
c:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[1])))
	eY = 0
	U = m.Env.PyFrame_New(m, aN, n, ia, eY)
	a = m.M
	if U == eY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = b
	ib = m.Env.PyTraceBack_Here(m, U)
	a = m.M
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto A
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e0
	if e0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if U == 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto f
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto f
	}
	e3 = U
aT:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
f:
	ic = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[0])))
	if bf == 0 {
		goto g
	}
	id = m.G1
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[0]))) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
g:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[0])))
	if ig != 0 {
		goto aU
	}
	e6 = -1
aV:
	bO = e6
	goto x
aE:
	e9 = m.G1
	fa = m.G6
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+118454)
	a = m.M
	bO = -1
	goto x
k:
	eh = 1
	d = eh
	b = eh
	goto a
h:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		d = V
		b = H
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		d = V
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = V
	b = H
	goto a
m:
	if P == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if aM == 0 {
		d = V
		b = aL
		goto a
	}
	H = aL
	I = aM
	goto h
i:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		aL = D
		aM = F
		P = G
		goto m
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		aL = D
		aM = F
		P = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aL = D
	aM = F
	P = G
	goto m
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if j == 0 {
		aL = i
		aM = k
		P = l
		goto m
	}
	D = i
	E = j
	F = k
	G = l
	goto i
d:
	d8 = 0
	i = t
	j = d8
	h = u
	k = v
	l = d8
	goto b
n:
	t = a5
	u = a6
	v = 0
	goto d
C:
	t = 10
	u = d7
	v = 0
	goto d
j:
	d6 = 0
	D = aJ
	E = aK
	F = d6
	G = d6
	goto i
q:
	aJ = 10
	aK = bw
	goto j
r:
	d5 = 0
	i = bt
	j = d5
	h = bu
	k = d5
	l = bv
	goto b
D:
	D = 23
	E = d4
	F = A
	G = 0
	goto i
E:
	D = 25
	E = d3
	F = B
	G = 0
	goto i
e:
	d = C
	b = 1
	goto a
aJ:
	C = 0
	goto e
aM:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[14])))
	aX = 4
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[13])))
	W = Fn2414(m, p, ce)
	a = m.M
	if W == 0 {
		a5 = aX
		a6 = p
		goto n
	}
	cf = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	gw = m.Env.PyDict_SetItem(m, gv, ce, W)
	a = m.M
	if gw < cf {
		aY = aX
		aZ = W
		a0 = p
		a1 = cf
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	X = Fn2414(m, p, cd)
	a = m.M
	if X == 0 {
		a5 = aX
		a6 = p
		goto n
	}
	ci = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[1])))
	gz = m.Env.PyDict_SetItem(m, gy, cd, X)
	a = m.M
	if gz < ci {
		aY = aX
		aZ = X
		a0 = p
		a1 = ci
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto H
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cn = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[25])))
	L = Fn2413(m, gB, c+32, 1)
	a = m.M
	if L != 0 {
		goto aW
	}
	d = 1
	b = 5
	goto a
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto I
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	q = Fn2417(m, x, N)
	a = m.M
	if q != 0 {
		goto aY
	}
	D = 10
	E = x
	F = 0
	G = N
	goto i
o:
	i = aY
	j = aZ
	h = a0
	k = a1
	l = 0
	goto b
aW:
	co = 5
	gC = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[15])))
	Y = Fn2414(m, L, cp)
	a = m.M
	if Y == 0 {
		a5 = co
		a6 = L
		goto n
	}
	cq = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[1])))
	gF = m.Env.PyDict_SetItem(m, gE, cp, Y)
	a = m.M
	if gF < cq {
		aY = co
		aZ = Y
		a0 = L
		a1 = cq
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto J
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	gG = m.G42
	gH = m.G26
	Z = m.Env.PyNumber_Or(m, gH, gG)
	a = m.M
	if Z == 0 {
		d = 1
		b = 10
		goto a
	}
	gI = m.G24
	aa = m.Env.PyNumber_Or(m, Z, gI)
	a = m.M
	if aa == 0 {
		d7 = Z
		goto C
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	gJ = m.G25
	ab = m.Env.PyNumber_Or(m, aa, gJ)
	a = m.M
	if ab == 0 {
		bw = aa
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	gK = m.G30
	x = m.Env.PyNumber_Or(m, ab, gK)
	a = m.M
	if x == 0 {
		d7 = ab
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[14])))
	y = Fn2415(m, gM)
	a = m.M
	if y == 0 {
		bw = x
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gN = m.G9
	gO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[9])))
	if cB == gN {
		goto aZ
	}
	gP = m.G33
	if cB != gP {
		goto a0
	}
aZ:
	gQ = Fn2416(m, y, cC)
	a = m.M
	N = gQ
a1:
	if N != 0 {
		goto aX
	}
	aY = 10
	aZ = x
	a0 = y
	a1 = 0
	goto o
a0:
	gR = m.Env.PyObject_GetItem(m, y, cC)
	a = m.M
	N = gR
	goto a1
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto O
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto P
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	a2 = 10
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[13])))
	O = Fn2415(m, gT)
	a = m.M
	if O == 0 {
		a5 = a2
		a6 = q
		goto n
	}
	gU = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gU
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gW
	ac = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ac == 0 {
		bt = a2
		bu = q
		bv = O
		goto r
	}
	ad = Fn2418(m, O, ac)
	a = m.M
	if ad == 0 {
		i = a2
		j = ac
		h = q
		k = 0
		l = O
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto R
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ae = Fn2417(m, q, ad)
	a = m.M
	if ae == 0 {
		t = a2
		u = q
		v = ad
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	gX = m.G5
	af = Fn2417(m, ae, gX)
	a = m.M
	if af == 0 {
		bw = ae
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	cT = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	gZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[9])))
	g0 = m.Env.PyDict_SetItem(m, gY, gZ, af)
	a = m.M
	if !(0 <= g0) {
		H = 10
		I = af
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[9])))
	ag = Fn2415(m, g2)
	a = m.M
	if ag == 0 {
		d = 1
		b = 11
		goto a
	}
	cW = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	g4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[10])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, ag)
	a = m.M
	if !(0 <= g5) {
		H = 11
		I = ag
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[13])))
	z = Fn2415(m, g7)
	a = m.M
	if z == 0 {
		d = 1
		b = 12
		goto a
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[9])))
	ah = Fn2415(m, g9)
	a = m.M
	if ah == 0 {
		H = 12
		I = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	ha = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ha
	ai = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ai == 0 {
		D = 12
		E = ah
		F = z
		G = 0
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	aj = Fn2418(m, z, ai)
	a = m.M
	if aj == 0 {
		c1 = 0
		i = 12
		j = c1
		h = ai
		k = z
		l = c1
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto Y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto Z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5
	if c5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	hb = m.G5
	ak = Fn2417(m, aj, hb)
	a = m.M
	if ak == 0 {
		aJ = 12
		aK = aj
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	bs = 0
	c8 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	hd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[11])))
	he = m.Env.PyDict_SetItem(m, hc, hd, ak)
	a = m.M
	if !(bs <= he) {
		t = 12
		u = ak
		v = bs
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	hf = m.G42
	hg = m.G26
	al = m.Env.PyNumber_Or(m, hg, hf)
	a = m.M
	if al == 0 {
		d = 1
		b = 19
		goto a
	}
	hh = m.G24
	am = m.Env.PyNumber_Or(m, al, hh)
	a = m.M
	if am == 0 {
		t = 20
		u = al
		v = bs
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	hi = m.G25
	r = m.Env.PyNumber_Or(m, am, hi)
	a = m.M
	if r == 0 {
		aJ = 21
		aK = am
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aH = 0
	a3 = 22
	hj = m.G5
	hk = m.G26
	an = m.Env.PyNumber_Or(m, hk, hj)
	a = m.M
	if an == aH {
		bt = a3
		bu = r
		bv = aH
		goto r
	}
	hl = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	ao = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ao == 0 {
		i = a3
		j = an
		h = r
		k = 0
		l = aH
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	hm = m.G29
	ap = Fn2418(m, hm, ao)
	a = m.M
	if ap == 0 {
		i = a3
		j = 0
		h = r
		k = ao
		l = aH
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto af
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	A = Fn2417(m, r, ap)
	a = m.M
	if A == 0 {
		i = a3
		j = ap
		h = r
		k = 0
		l = aH
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	hn = m.G5
	ho = m.G42
	aq = m.Env.PyNumber_Or(m, ho, hn)
	a = m.M
	if aq == 0 {
		H = 23
		I = A
		goto h
	}
	hp = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hp
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	ar = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ar == 0 {
		d4 = aq
		goto D
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	hq = m.G29
	as = Fn2418(m, hq, ar)
	a = m.M
	if as == 0 {
		dp = 0
		i = 23
		j = dp
		h = ar
		k = A
		l = dp
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	s = Fn2417(m, A, as)
	a = m.M
	if s == 0 {
		d4 = as
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	aI = 0
	a4 = 24
	hr = m.G5
	hs = m.G24
	at = m.Env.PyNumber_Or(m, hs, hr)
	a = m.M
	if at == aI {
		bt = a4
		bu = s
		bv = aI
		goto r
	}
	ht = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ht
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	au = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if au == 0 {
		i = a4
		j = at
		h = s
		k = 0
		l = aI
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	hu = m.G29
	av = Fn2418(m, hu, au)
	a = m.M
	if av == 0 {
		i = a4
		j = 0
		h = s
		k = au
		l = aI
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	B = Fn2417(m, s, av)
	a = m.M
	if B == 0 {
		i = a4
		j = av
		h = s
		k = 0
		l = aI
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	hv = m.G5
	hw = m.G25
	aw = m.Env.PyNumber_Or(m, hw, hv)
	a = m.M
	if aw == 0 {
		H = 25
		I = B
		goto h
	}
	hx = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hx
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ax == 0 {
		d3 = aw
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	hy = m.G29
	ay = Fn2418(m, hy, ax)
	a = m.M
	if ay == 0 {
		dG = 0
		i = 25
		j = dG
		h = ax
		k = B
		l = dG
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	az = Fn2417(m, B, ay)
	a = m.M
	if az == 0 {
		d3 = ay
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	dL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	hz = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hz
	aA = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if aA == 0 {
		t = 16
		u = az
		v = 0
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	hA = m.G29
	aB = Fn2418(m, hA, aA)
	a = m.M
	if aB == 0 {
		aJ = 16
		aK = aA
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dP {
		goto av
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ
	if dQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	hB = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	aC = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if aC == 0 {
		t = 15
		u = aB
		v = 0
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		goto aw
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	hC = m.G29
	aD = Fn2418(m, hC, aC)
	a = m.M
	if aD == 0 {
		aJ = 15
		aK = aC
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		goto ax
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	dV = 0
	dW = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	hE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[12])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, aD)
	a = m.M
	if !(dV <= hF) {
		t = 15
		u = aD
		v = dV
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto k
	}
	dZ = 0
	d0 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	hH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[21])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, aE)
	a = m.M
	if !(dZ <= hI) {
		t = 1
		u = aE
		v = dZ
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d1 {
		goto g
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d2
	if d2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
l:
	w = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bC
	if w == bC {
		goto a2
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < en {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = en + 1
a3:
	o = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if o == 0 {
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eo + 1
az:
	ep = m.G1
	bD = m.Env.PyCode_NewEmpty(m, ep+2162, ep+24528, b)
	a = m.M
	if bD != 0 {
		goto a4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aA
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto aB
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = et
	if et != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if o == 0 {
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto f
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev == 0 {
		e3 = o
		goto aT
	}
	goto f
z:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ej = 0
	ek = hU
	goto aR
aN:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		goto g
	}
	hR = m.G1
	hS = m.G3
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+24528)
	a = m.M
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = w
	if ba == 0 {
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ez {
		goto t
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eA
	if eA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	if aG == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto u
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	hY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[27])))
	if R != 0 {
		goto a5
	}
	bb = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if bb == 0 {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(bb))) = e
	eF = m.G1
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[27]))) = bb
	*(*int64)(unsafe.Add(a, uint32(eF)+uint32(_consts[28]))) = 274877906945
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eG + 1
	n = e
	goto c
a2:
	ew = 0
	ex = m.G1
	ey = m.Env.PyCode_NewEmpty(m, ex+2162, ex+24528, b)
	a = m.M
	if ey == ew {
		goto f
	}
	aF = ew
	e = ey
	aG = bC
	goto s
a4:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if hW == o {
		aF = o
		e = bD
		aG = Q
		goto s
	}
	hX = m.Env.PyException_SetTraceback(m, w, o)
	a = m.M
	aF = o
	e = bD
	aG = Q
	goto s
a5:
	hZ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[28])))
	if J < 1 {
		goto aC
	}
	eH = J + -1
	h0 = *(*int32)(unsafe.Add(a, uint32(R+eH<<3)+4))
	if h0 < b {
		S = J
		goto w
	}
	if J == 1 {
		goto aC
	}
	bc = 0
	bE = eH
a6:
	aQ = int32(uint32(bE-bc)>>1) + bc
	bF = *(*int32)(unsafe.Add(a, uint32(R+aQ<<3)+4))
	if b < bF {
		bG = bc
		bH = aQ
		goto a7
	}
	if b <= bF {
		aR = aQ
		goto a8
	}
	bG = aQ + 1
	bH = bE
a7:
	if bG < bH {
		bc = bG
		bE = bH
		goto a6
	}
	eI = aQ
	eJ = bF
a9:
	aR = eI + base.B2i32(eJ < b)
a8:
	if J <= aR {
		S = aR
		goto w
	}
	bI = R + aR<<3
	h2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if h2 != b {
		S = aR
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = e
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eK + 1
ba:
	eL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eL {
		n = e
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eM
	if eM != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	n = e
	goto c
w:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[29])))
	if J != h4 {
		K = J
		bd = R
		goto bb
	}
	eN = J + 64
	bK = m.Env.PyMem_Realloc(m, R, eN<<3)
	a = m.M
	if bK == 0 {
		n = e
		goto c
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[29]))) = eN
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[27]))) = bK
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	K = h5
	bd = bK
bb:
	if K <= S {
		eV = K
		goto bc
	}
	bM = (K - S) & 3
	if bM == 0 {
		bN = K
		goto bd
	}
	be = K<<3 + bd + -8
	eO = bM
be:
	ii = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be+8))) = ii
	eP = eO + -1
	if eP != 0 {
		be = be + -8
		eO = eP
		goto be
	}
	bN = K - bM
bd:
	if 4294967292 < uint32(S-K) {
		goto bf
	}
	T = bN<<3 + bd + -32
	eQ = bN
bg:
	eR = T + 24
	ij = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(T+32))) = ij
	eS = T + 16
	ik = *(*int64)(unsafe.Add(a, uint32(eS)))
	eT = T + 8
	il = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = il
	*(*int64)(unsafe.Add(a, uint32(eR))) = ik
	im = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(eT))) = im
	eU = eQ + -4
	if S < eU {
		T = T + -32
		eQ = eU
		goto bg
	}
bf:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[28])))
	eV = h7
bc:
	h8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[28]))) = eV + 1
	eW = bd + S<<3
	*(*int32)(unsafe.Add(a, uint32(eW))) = e
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = b
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eX + 1
	n = e
	goto c
aC:
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eI = 0
	eJ = h1
	goto a9
aU:
	e6 = 0
	goto aV
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fo, b, a2, fp, a3, a4, bE, a5, bF, a6, fq, fr, bG, fs, bH, ft int32
	var bI, ay, bJ, fu, bK, fv, bL, az, fw, a7, fx, a8, bM, a9, bN, fy int32
	var bO, fz, fA, fB, bP, fC, bQ, fD, aA, fE, fF, fG, t, C, bR, c int32
	var bS, bT, fH, ba, fI, V, bU, bV, fJ, fK, fL, bW, w, fM, bX, fN int32
	var bY, fO, fP, x, W, bZ, b0, fQ, fR, bb, bc, b1, b2, b3, b4, X int32
	var I, b5, b6, fS, fT, b7, aB, b8, b9, ca, cb, cc, cd, fU, fV, ce int32
	var fW, cf, fX, fY, y, fZ, cg, f0, bd, f1, Y, ch, ci, f2, f3, f4 int32
	var cj, J, ck, cl, cm, cn, f5, f6, K, co, f7, cp, f8, cq, f9, z int32
	var cr, ga, gb, q, cs, ct, gc, gd, ge, gf, cu, cv, cw, cx, cy, gg int32
	var cz, be, cA, cB, gh, bf, gi, aC, cC, cD, gj, gk, gl, cE, cF, aD int32
	var cG, bg, g, cH, gm, bh, gn, Z, cI, cJ, gp, gq, gr, cK, u, gs int32
	var cL, gt, cM, gu, gv, A, gw, cN, gx, cO, gy, gz, L, cP, cQ, cR int32
	var cS, gA, gB, gC, F, cT, gD, gE, bi, bj, cU, cV, cW, cX, aa, cY int32
	var N, cZ, c0, f, c1, c2, c3, c4, c5, c6, c7, c8, c9, gF, bk, da int32
	var db, dc, dd, gG, gH, gI, gJ, G, bl, gK, gL, d, de, df, dg, dh int32
	var di, dj, gM, gN, dk, dl, e, dm, gO, dn, gP, do, gQ, gR, r, dp int32
	var dq, dr, gS, gT, ds, ab, dt, bm, du, dv, dw, gU, gV, ac, ad, dx int32
	var dy, bn, bo, dz, dA, D, aE, H, aF, dB, v, dC, dD, dE, dF, dG int32
	var dH, gW, gX, gY, gZ, ae, bp, dI, dJ, g0, dK, g1, g2, g3, g4, g5 int32
	var dL, g6, dM, g7, af, g8, dN, g9, dO, ha, hb, O, dP, dQ, dR, aG int32
	var bq, hc, hd, he, dS, dT, hf, hg, ag, dU, dV, dW, dX, h, p, hh int32
	var ah, hi, hj, br, hk, hl, hm, dY, B, hn, ho, hp, hq, hr, bs, dZ int32
	var d0, hs, ai, d1, d2, ht, d3, hu, d4, hv, hw, P, d5, d6, d7, aH int32
	var bt, hx, hy, hz, d8, d9, hA, hB, aj, ea, eb, ec, ed, Q, hC, hD int32
	var ee, ak, bu, ef, eg, eh, ei, ej, ek, hE, hF, aI, el, em, en, eo int32
	var ep, s, hG, eq, hH, er, hI, hJ, R, es, et, eu, aJ, bv, hK, hL int32
	var hM, ev, ew, hN, hO, E, ex, ey, ez, eA, eB, S, al, am, an, ao int32
	var ap, eC, eD, aK, i, j, k, l, n, o, eE, eF, eG, eH, eI, eJ int32
	var bw, aL, bx, by, bz, bA, eK, bB, eL, eM, eN, aq, aM, aN, aO, T int32
	var aP, aQ, aR, aS, eO, eP, ar, eQ, as, at, au, eR, av, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, bC, bD, e2, U, aw, e3, e4, aT, e5 int32
	var e6, aU, e7, e8, aV, e9, fa, aW, fb, fc, fd, aX, hP, hQ, hR, aY int32
	var fe, ff, aZ, fg, fh, a0, fi, fj, a1, fk, fl, fm, ax int32
	var fn, hS, hT int64
	_, _ = fG, hR
	fo = m.G0
	b = fo - 112
	m.G0 = b
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fn
	a2 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fp
	hS = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hT
	if l3 == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto l
	}
	if a3 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 72760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 27185
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aA+122245, b)
	a = m.M
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ == 0 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		goto m
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	if fh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		goto n
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fj
	if fj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 == 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fk {
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl
	if fl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	fm = m.G1
	Fn2709(m, fm+72747, 1042, fm+4148)
	a = m.M
	ax = 0
e:
	m.G0 = b + 112
	return ax
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY == 0 {
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fe {
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ff
	if ff != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 72760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27185
	hP = m.G10
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, aX+122245, b+32)
	a = m.M
	goto l
f:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bS + 1
aL:
	bT = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[33])))
	ba = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[34])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if V == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		w = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bU + 1
	w = V
M:
	fM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[35])))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if bY == 0 {
		goto aN
	}
	fO = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, w, bX)
	a = m.M
	x = fO
aO:
	if x != 0 {
		goto aP
	}
	W = 0
	bw = W
	aL = w
	bx = W
	by = W
	bz = W
	bA = W
	eK = 1046
	bB = t
aQ:
	eL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eL {
		goto N
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	if eM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	eN = m.G1
	Fn2709(m, eN+72747, eK, eN+4148)
	a = m.M
	aq = 0
	if by == aq {
		ar = bw
		eQ = aq
		as = bx
		at = bz
		au = bA
		eR = bB
		av = aq
		goto aR
	}
	aM = bw
	aN = bx
	aO = aq
	T = by
	aP = bz
	aQ = bA
	aR = bB
	aS = aq
p:
	eO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	ar = aM
	eQ = aO
	as = aN
	at = aP
	au = aQ
	eR = aR
	av = aS
aR:
	if au == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eV
	if eV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	if ar == 0 {
		goto s
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eW {
		goto s
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eX
	if eX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	if at == 0 {
		goto t
	}
	eY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eZ
	if eZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto u
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	U = eQ
	aw = eR
P:
	e3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e3 {
		goto Q
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e4
	if e4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e5 {
		goto v
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e6
	if e6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e7 {
		goto w
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e8
	if e8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV == 0 {
		goto x
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e9 {
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fa
	if fa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aW == 0 {
		ax = U
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fb {
		ax = U
		goto e
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fc
	if fc != 0 {
		ax = U
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ax = U
	goto e
I:
	if l2 != 2 {
		goto aK
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bN + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	fy = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bO {
		goto aU
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = bO + 1
aU:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fA
	fB = m.G21
	bP = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < bP {
		goto aV
	}
	fC = m.G21
	*(*int32)(unsafe.Add(a, uint32(fC))) = bP + 1
aV:
	bQ = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	fD = m.G5
	t = fD
	C = bQ
	goto f
J:
	a6 = 0
	fq = m.G1
	fr = Fn2835(m, l3, l1+l2<<2, b+80, a6, b+64, l2, a3, fq+72760, a6)
	a = m.M
	if fr < a6 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bG != 0 {
		ay = bG
		goto aW
	}
	fs = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bH {
		goto aX
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = bH + 1
aX:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	ay = bI
aW:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bJ != 0 {
		az = bJ
		goto aY
	}
	fu = m.G21
	bK = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bK {
		goto aZ
	}
	fv = m.G21
	*(*int32)(unsafe.Add(a, uint32(fv))) = bK + 1
aZ:
	bL = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	az = bL
aY:
	if 1 < uint32(l2) {
		t = ay
		C = az
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fw == 0 {
		fd = l2
		goto L
	}
	a7 = l2 + 1
	if a7 == 2 {
		t = ay
		C = az
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b+64+a7<<2)))
	if fx == 0 {
		fd = a7
		goto L
	}
	t = ay
	C = az
	goto f
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bF + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	goto J
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bE {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bE + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	goto K
y:
	e2 = m.G1
	Fn2709(m, e2+72747, bC, e2+4148)
	a = m.M
	U = 0
	aw = bD
	goto P
z:
	bC = 1046
	bD = t
	goto y
aM:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto a2
	}
	fJ = m.G13
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bV, fK)
	a = m.M
	if fL == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bW = Fn2728(m, ba)
	a = m.M
	if bW == 0 {
		goto z
	}
	w = bW
	goto M
aN:
	fP = m.Env.PyObject_GetAttr(m, w, bX)
	a = m.M
	x = fP
	goto aO
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	fQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fR = m.G27
	if fQ == fR {
		goto a3
	}
	X = x
	I = 0
	b5 = b + 80 | 4
	b6 = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fT
	b7 = 0
	aB = Fn2720(m, X, b5, b6, b7)
	a = m.M
	if I == b7 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	if aB == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	fU = m.G5
	if t != fU {
		z = t
		goto g
	}
	fV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[37])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cf == 0 {
		goto a5
	}
	fX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	y = fX
a6:
	fZ = m.G5
	if y != 0 {
		goto a7
	}
	bC = 1048
	bD = fZ
	goto y
a3:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b1 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b1 + 1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b2 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b2 + 1
a9:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	X = bb
	I = bc
	b5 = b + 80
	b6 = 4
	goto a4
V:
	aM = eF
	aN = eG
	aO = 0
	T = q
	aP = eH
	aQ = eI
	aR = z
	aS = eJ
	goto p
a:
	eE = m.G1
	Fn2709(m, eE+72747, n, eE+4148)
	a = m.M
	eF = i
	eG = j
	eH = k
	eI = l
	eJ = o
	goto V
h:
	cH = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[33])))
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[38])))
	gn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bh, gn)
	a = m.M
	if Z == 0 {
		goto ba
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		u = Z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI + 1
	u = Z
W:
	gs = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[37])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cM == 0 {
		goto bb
	}
	gu = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	A = gu
bc:
	if A != 0 {
		goto bd
	}
	cP = 0
be:
	cQ = 0
	S = u
	al = cP
	am = cQ
	an = cQ
	ao = 0
	ap = 1057
B:
	eC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	if al == 0 {
		goto bf
	}
	bw = an
	aL = al
	bx = am
	by = q
	bz = ao
	bA = g
	eK = ap
	bB = z
	goto aQ
Y:
	*(*int32)(unsafe.Add(a, uint32(bg))) = cG + 1
	g = bg
	goto h
Z:
	aD = 0
	i = aD
	j = aD
	k = aD
	l = aD
	n = 1056
	o = cF
	goto a
aa:
	if cz == 0 {
		goto bg
	}
	be = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cA {
		g = be
		goto h
	}
	cG = cA
	bg = be
	goto Y
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	cy = m.G1
	Fn2709(m, cy+72747, 1048, cy+4148)
	a = m.M
	gg = m.G5
	U = 0
	aw = gg
	goto P
g:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	q = m.Env.PyObject_VectorcallMethod(m, gb, b+80, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if q != 0 {
		goto bi
	}
	bC = 1055
	bD = z
	goto y
a5:
	fY = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	y = fY
	goto a6
a7:
	cg = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
	bd = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[40])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bd, f1)
	a = m.M
	if Y == 0 {
		goto bj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ch {
		J = Y
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ch + 1
	J = Y
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	f5 = m.G21
	f6 = m.G22
	if y == J {
		goto bk
	}
	K = f5
bl:
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = co + 1
bm:
	f7 = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cp {
		z = K
		goto g
	}
	f8 = m.G5
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cq
	if cq != 0 {
		z = K
		goto g
	}
	f9 = m.G5
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	z = K
	goto g
bj:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bn
	}
	f2 = m.G13
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, ci, f3)
	a = m.M
	if f4 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cj = Fn2728(m, bd)
	a = m.M
	if cj == 0 {
		goto ab
	}
	J = cj
	goto ae
bk:
	K = f6
	goto bl
bi:
	gc = m.G22
	if C == gc {
		goto ah
	}
	gd = m.G21
	if C == gd {
		goto ah
	}
	ge = m.G5
	if C != ge {
		goto bo
	}
ah:
	gf = m.G22
	cz = base.B2i32(C == gf)
	goto aa
bo:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cu <= cv {
		cz = cv
		goto aa
	}
	cF = cu
	goto Z
bg:
	cB = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[33])))
	bf = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[41])))
	gi = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bf, gi)
	a = m.M
	if aC == 0 {
		goto bp
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cC < 1073741824 {
		cG = cC
		bg = aC
		goto Y
	}
	g = aC
	goto h
bp:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bq
	}
	gj = m.G13
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cD, gk)
	a = m.M
	if gl == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cE = Fn2728(m, bf)
	a = m.M
	if cE != 0 {
		g = cE
		goto h
	}
br:
	cF = 0
	goto Z
C:
	aK = 0
	i = aK
	j = aK
	k = aK
	l = g
	n = 1057
	o = aK
	goto a
ba:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bs
	}
	gp = m.G13
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cJ, gq)
	a = m.M
	if gr == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cK = Fn2728(m, bh)
	a = m.M
	if cK == 0 {
		goto C
	}
	u = cK
	goto W
bb:
	gv = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	A = gv
	goto bc
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	gA = m.G5
	gB = m.G22
	gC = m.G21
	if t == gA {
		goto bu
	}
	F = gB
bv:
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cT + 1
bw:
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gE = m.G27
	if gD == gE {
		goto bx
	}
	aa = u
	cY = b + 80 | 4
	N = 0
	cZ = -2147483644
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	c0 = 0
	f = Fn2720(m, aa, cY, cZ, c0)
	a = m.M
	if N == c0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	c3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	c5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if f == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 + 1
bz:
	gF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[42])))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+56))
	if dc == 0 {
		goto am
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if dd == 0 {
		goto am
	}
	gG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, q, bk)
	a = m.M
	G = gG
an:
	if G != 0 {
		goto bA
	}
	bl = 0
	S = f
	al = bl
	am = f
	an = bl
	ao = bl
	ap = 1058
	goto B
bd:
	gw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[43])))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cO == 0 {
		goto bB
	}
	gy = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, A, cN)
	a = m.M
	L = gy
bC:
	if L != 0 {
		goto bt
	}
	cP = A
	goto be
bB:
	gz = m.Env.PyObject_GetAttr(m, A, cN)
	a = m.M
	L = gz
	goto bC
bu:
	F = gC
	goto bv
bx:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cU + 1
bD:
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cV {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cV + 1
bE:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	aa = bi
	cY = b + 80
	N = bj
	cZ = 5
	goto by
am:
	if db == 0 {
		goto bF
	}
	gH = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if gH != 0 {
		gI = Fn2848(m, q, bk)
		a = m.M
		G = gI
		goto an
	}
bF:
	gJ = Fn2849(m, q, bk)
	a = m.M
	G = gJ
	goto an
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	d = m.Env.PyObject_VectorcallMethod(m, gL, b+80, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	di = 0
	if d == 0 {
		dj = 0
		i = dj
		j = f
		k = dj
		l = g
		n = 1058
		o = di
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G26
	if gM != gN {
		goto bG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		e = c
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
	e = c
ar:
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bH:
	gO = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[37])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if do == 0 {
		goto bI
	}
	gQ = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	r = gQ
bJ:
	dp = 1060
	if r != 0 {
		goto bK
	}
	S = d
	al = 0
	am = f
	an = d
	ao = e
	ap = dp
	goto B
bG:
	dl = m.Env.PyObject_Str(m, c)
	a = m.M
	if dl != 0 {
		e = dl
		goto ar
	}
	i = d
	j = f
	k = 0
	l = g
	n = 1059
	o = di
	goto a
bI:
	gR = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	r = gR
	goto bJ
bK:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dq + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	dr = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	ds = 0
	ab = m.Env.PyObject_VectorcallMethod(m, gT, b+80, int32(-2147483645), ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto E
	}
	bm = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		dv = bm
		goto bM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto E
	}
	dv = du
bM:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if ab == 0 {
		S = d
		al = ds
		am = f
		an = d
		ao = e
		ap = dp
		goto B
	}
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = m.G27
	if gU == gV {
		goto bN
	}
	D = 0
	aE = b + 84
	H = d
	aF = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	dB = 0
	v = Fn2720(m, H, aE, aF, dB)
	a = m.M
	if D == dB {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto at
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if v != 0 {
		goto bO
	}
	i = d
	j = f
	k = e
	l = g
	n = 1060
	o = 0
	goto a
bN:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dx + 1
bP:
	dy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy + 1
bQ:
	bn = 2
	bo = b + 80
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		D = ad
		aE = bo
		H = ac
		aF = bn
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		D = ad
		aE = bo
		H = ac
		aF = bn
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = ad
	aE = bo
	H = ac
	aF = bn
	goto F
bO:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[47])))
	if e == gX {
		goto au
	}
	gY = m.G5
	if e != gY {
		goto bR
	}
	h = v
b:
	p = Fn2852(m, q, -1, 1)
	a = m.M
	if p != 0 {
		goto bS
	}
	i = d
	j = f
	k = e
	l = g
	n = 1065
	o = h
	goto a
au:
	g8 = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[48])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dO == 0 {
		goto bT
	}
	ha = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	O = ha
bU:
	dP = 1064
	if O != 0 {
		goto bV
	}
	i = d
	j = f
	k = e
	l = g
	n = dP
	o = v
	goto a
bR:
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gZ != 1 {
		h = v
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = ae & 32
	dI = int32(uint32(ae)>>2) & 7
	if dI == 1 {
		goto bW
	}
	if dI != 2 {
		goto bX
	}
	if bp == 0 {
		goto bY
	}
	if ae&64 != 0 {
		goto bZ
	}
	dJ = 28
b0:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(e+dJ))))
	af = g0
i:
	if af == 46 {
		goto au
	}
	h = v
	goto b
bX:
	if bp == 0 {
		goto b1
	}
	if ae&64 != 0 {
		goto b2
	}
	dL = 28
b3:
	dM = e + dL
b4:
	g7 = *(*int32)(unsafe.Add(a, uint32(dM)))
	af = g7
	goto i
bY:
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(g4))))
	af = g5
	goto i
bW:
	if bp == 0 {
		goto b5
	}
	if ae&64 != 0 {
		goto b6
	}
	dK = 28
b7:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+dK))))
	af = g1
	goto i
bZ:
	dJ = 20
	goto b0
b5:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2))))
	af = g3
	goto i
b6:
	dK = 20
	goto b7
b1:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dM = g6
	goto b4
b2:
	dL = 20
	goto b3
bT:
	hb = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	O = hb
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dQ = b + 84
	dR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[49])))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[50])))
	if bq != hc {
		goto b8
	}
	dS = 24
b9:
	dT = *(*int32)(unsafe.Add(a, uint32(aG+dS)))
	if dT == 0 {
		goto av
	}
	hf = m.T0[dT].(func(*base.Module, int32, int32, int32, int32) int32)(m, aG, dQ, -2147483646, 0)
	a = m.M
	ag = hf
ca:
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	if ag != 0 {
		goto cb
	}
	i = d
	j = f
	k = e
	l = g
	n = dP
	o = v
	goto a
av:
	hg = m.Env.PyObject_VectorcallDict(m, aG, dQ, int32(-2147483646), int32(0))
	a = m.M
	ag = hg
	goto ca
b8:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+85)))
	if hd&8 == 0 {
		goto av
	}
	he = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	dS = he
	goto b9
cb:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		h = ag
		goto b
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		h = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = ag
	goto b
bS:
	hh = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[45])))
	hi = m.G5
	if ah != hi {
		goto cc
	}
	hj = m.G5
	if p != hj {
		goto j
	}
	ai = 1
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if ai == 0 {
		goto cd
	}
	ht = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[51])))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if d4 == 0 {
		goto ce
	}
	hv = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, c, d3)
	a = m.M
	P = hv
cf:
	d5 = 1066
	if P == 0 {
		i = d
		j = f
		k = e
		l = g
		n = d5
		o = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d6 = b + 84
	d7 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[49])))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[50])))
	if bt != hx {
		goto cg
	}
	d8 = 24
ch:
	d9 = *(*int32)(unsafe.Add(a, uint32(aH+d8)))
	if d9 == 0 {
		goto ay
	}
	hA = m.T0[d9].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, d6, -2147483646, 0)
	a = m.M
	aj = hA
ci:
	ea = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	if aj == 0 {
		i = d
		j = f
		k = e
		l = g
		n = d5
		o = h
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		s = aj
		goto c
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed == 0 {
		ep = aj
		goto aA
	}
	s = aj
c:
	hG = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[52])))
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if er == 0 {
		goto cj
	}
	hI = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	R = hI
ck:
	es = 1069
	if R != 0 {
		goto cl
	}
	i = d
	j = f
	k = e
	l = g
	n = es
	o = s
	goto a
aA:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = ep
	goto c
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	if ee != 0 {
		goto cn
	}
	s = h
	goto c
H:
	ef = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ef {
		goto aC
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eg
	if eg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aC:
	eh = m.G1
	Fn2709(m, eh+72747, bu, eh+4148)
	a = m.M
	eF = d
	eG = f
	eH = e
	eI = g
	eJ = h
	goto V
co:
	hs = m.Env.PyUnicode_Equal(m, p, ah)
	a = m.M
	ai = base.B2i32(hs != 0)
	goto k
j:
	dY = 1065
	B = m.Env.PyObject_RichCompare(m, p, ah, int32(2))
	a = m.M
	if B == 0 {
		ak = p
		bu = dY
		goto H
	}
	hn = m.G22
	if B == hn {
		goto aD
	}
	ho = m.G21
	if B == ho {
		goto aD
	}
	hp = m.G5
	if B != hp {
		goto cp
	}
aD:
	hq = m.G22
	bs = base.B2i32(B == hq)
cq:
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dZ {
		goto aE
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	if 0 <= bs {
		ai = bs
		goto k
	}
	ak = p
	bu = dY
	goto H
cc:
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hk = m.G25
	if br == hk {
		goto j
	}
	hl = m.G24
	if br != hl {
		goto cr
	}
	if p != ah {
		goto j
	}
	ai = 1
	goto k
cr:
	hm = m.G26
	if br != hm {
		goto j
	}
	if p != ah {
		goto co
	}
	ai = 1
	goto k
cp:
	hr = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bs = hr
	goto cq
cd:
	Q = Fn2852(m, q, -1, 1)
	a = m.M
	if Q != 0 {
		goto cs
	}
	i = d
	j = f
	k = e
	l = g
	n = 1067
	o = h
	goto a
ce:
	hw = m.Env.PyObject_GetAttr(m, c, d3)
	a = m.M
	P = hw
	goto cf
ay:
	hB = m.Env.PyObject_VectorcallDict(m, aH, d6, int32(-2147483646), int32(0))
	a = m.M
	aj = hB
	goto ci
cg:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+85)))
	if hy&8 == 0 {
		goto ay
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	d8 = hz
	goto ch
cs:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[53])))
	ee = Fn2722(m, Q, hD)
	a = m.M
	if 0 <= ee {
		goto cm
	}
	ak = Q
	bu = 1067
	goto H
cn:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ek + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, hF, b+80, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	if aI == 0 {
		i = d
		j = f
		k = e
		l = g
		n = 1068
		o = h
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		s = aI
		goto c
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		s = aI
		goto c
	}
	ep = aI
	goto aA
cj:
	hJ = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	R = hJ
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	et = b + 84
	eu = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[49])))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[50])))
	if bv != hK {
		goto cu
	}
	ev = 24
cv:
	ew = *(*int32)(unsafe.Add(a, uint32(aJ+ev)))
	if ew == 0 {
		goto aG
	}
	hN = m.T0[ew].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, et, -2147483646, 0)
	a = m.M
	E = hN
cw:
	ex = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ex {
		goto aH
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ey
	if ey != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	if E != 0 {
		goto cx
	}
	i = d
	j = f
	k = e
	l = g
	n = es
	o = s
	goto a
aG:
	hO = m.Env.PyObject_VectorcallDict(m, aJ, et, int32(-2147483646), int32(0))
	a = m.M
	E = hO
	goto cw
cu:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+85)))
	if hL&8 == 0 {
		goto aG
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	ev = hM
	goto cv
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto aI
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(eB <= 1073741823) {
		aM = d
		aN = f
		aO = E
		T = q
		aP = e
		aQ = g
		aR = z
		aS = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eB + 1
	aM = d
	aN = f
	aO = E
	T = q
	aP = e
	aQ = g
	aR = z
	aS = E
	goto p
bf:
	i = an
	j = am
	k = ao
	l = g
	n = ap
	o = 0
	goto a
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, fB, b, fC, bc, bd, bU, fD, fE, C, ay, fF, fG, fH, az, bV int32
	var c, d, fI, fJ, fK, aA, fL, fM, fN, bW, bX, bY, fO, fP, i, be int32
	var fQ, bZ, fR, b0, fS, fT, p, bf, bg, fU, b1, fV, b2, fW, fX, D int32
	var b3, b4, fY, aj, b5, fZ, f0, f1, bh, b6, b7, b8, f2, bi, f3, ak int32
	var b9, ca, f4, f5, f6, cb, h, f7, cc, f8, cd, f9, ga, aB, bj, gb int32
	var ce, gc, cf, gd, ge, aC, cg, gf, gg, bk, bl, ch, ci, cj, ck, S int32
	var al, cl, cm, gh, cn, co, bm, cp, cq, bn, cr, cs, ct, cu, E, gi int32
	var cv, gj, cw, gk, gl, cx, aD, cy, cz, gm, cA, gn, cB, gp, gq, j int32
	var cC, gr, cD, gs, cE, gt, gu, u, cF, cG, cH, gv, cI, gw, cJ, gx int32
	var gy, cK, cL, cM, cN, gz, cO, gA, cP, gB, gC, q, cQ, bo, gD, cR int32
	var gE, cS, gF, gG, r, cT, cU, gH, cV, gI, cW, gJ, gK, cX, cY, cZ int32
	var c0, gL, c1, gM, c2, gN, gO, k, c3, gP, c4, gQ, c5, gR, gS, v int32
	var c6, c7, c8, gT, c9, gU, da, gV, gW, db, dc, dd, de, df, bp, F int32
	var gX, dg, gY, dh, gZ, g0, di, dj, dk, dl, dm, bq, G, g1, dn, g2 int32
	var do, g3, g4, dp, dq, dr, ds, g5, dt, g6, du, g7, g8, s, dv, br int32
	var g9, dw, ha, dx, hb, hc, t, dy, dz, hd, dA, he, dB, hf, hg, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, hh, dK, hi, hj, dL, bs, hk, dM, hl int32
	var dN, hm, hn, e, ho, dO, hp, dP, hq, hr, l, dQ, dR, H, hs, w int32
	var n, dS, ht, hu, am, an, dT, dU, bt, bu, dV, dW, aE, I, x, aF int32
	var hv, hw, f, dX, dY, dZ, d0, d1, d2, d3, hx, hy, hz, hA, d4, d5 int32
	var d6, T, hB, hC, hD, hE, d7, hF, hG, U, d8, d9, ea, V, hH, hI int32
	var bv, aG, y, eb, ec, ed, ee, hJ, hK, hL, hM, o, ef, eg, eh, hN int32
	var hO, bw, bx, ei, ej, ek, el, ao, W, em, en, aH, eo, ep, eq, er int32
	var es, by, et, eu, ap, aq, ar, ev, ew, bz, bA, bB, aI, bC, aJ, ex int32
	var bD, ey, X, hP, hQ, as, ez, Y, eA, Z, eB, aa, aK, hR, hS, at int32
	var hT, eC, eD, au, eE, g, eF, hU, eG, hV, eH, hW, hX, bE, aL, eI int32
	var eJ, hY, hZ, h0, h1, h2, h3, ab, h4, aM, aN, h5, h6, h7, bF, eK int32
	var eL, eM, eN, bG, eO, eP, eQ, eR, h8, h9, ia, eS, J, K, L, bH int32
	var aO, aP, bI, bJ, bK, bL, bM, eT, aQ, aR, aS, aT, aU, eU, eV, N int32
	var eW, eX, eY, ib, ic, bN, id, eZ, av, e0, e1, ie, ig, aV, bO, e2 int32
	var e3, e4, e5, e6, bP, aw, e7, ac, e8, e9, fa, fb, fc, fd, aW, fe int32
	var ff, fg, z, A, B, fh, bQ, fi, ad, ae, af, ag, ah, aX, aY, O int32
	var aZ, a0, a1, a2, fj, fk, fl, fm, a3, ai, a4, bR, a5, a6, fn, fo int32
	var fp, fq, fr, bS, a7, a8, a9, ba, fs, ft, P, Q, R, fu, fv, fw int32
	var fx, bb, fy, fz, fA, ax int32
	var ih int64
	_, _ = fH, fN
	bT = 0
	fB = m.G0
	b = fB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	fC = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ih
	if l3 == bT {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto b
	}
	if bc == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 71192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 122704
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aA+122245, b)
	a = m.M
b:
	fA = m.G1
	Fn3370(m, fA+71174, 1320, fA+3301)
	a = m.M
	ax = 0
f:
	m.G0 = b + 128
	return ax
g:
	if R == 0 {
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fu {
		goto j
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fv
	if fv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto k
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		ax = P
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fy {
		ax = P
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fz
	if fz != 0 {
		ax = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ax = P
	goto f
D:
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		P = a8
		Q = a9
		R = ba
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		P = a8
		Q = a9
		R = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	P = a8
	Q = a9
	R = ba
	goto g
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fo
	if fo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	if ai == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	fr = m.G1
	Fn3370(m, fr+71174, bR, fr+3301)
	a = m.M
	bS = 0
	if a3 == bS {
		P = bS
		Q = a4
		R = a5
		goto g
	}
	a7 = a3
	a8 = bS
	a9 = a4
	ba = a5
	goto D
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto o
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fl {
		goto p
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	a3 = aX
	ai = aY
	a4 = aZ
	bR = a0
	a5 = a1
	goto l
c:
	aX = ad
	aY = 0
	O = ae
	aZ = af
	a0 = ag
	a1 = ah
	goto h
q:
	fi = 0
	ad = bg
	ae = i
	af = fi
	ag = bQ
	ah = fi
	goto c
a:
	fh = 0
	ad = z
	ae = fh
	af = fh
	ag = A
	ah = B
	goto c
az:
	aW = 0
	Fn3418(m, ac, aW, aW, aW)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fe {
		goto E
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fg
	z = aW
	A = bN
	B = fg
	goto a
F:
	fd = 0
	z = fd
	A = fc
	B = fd
	goto a
G:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto H
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	eY = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bN = 1328
	id = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	av = Fn3509(m, b+104, 3, id+50, eZ<<25>>31+int32(uint32(eZ)>>2)&7)
	a = m.M
	if av == 0 {
		bQ = bN
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e0 {
		goto I
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e1
	if e1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ig = m.G27
	if ie == ig {
		goto aA
	}
	e6 = b + 64
	bP = 0
	aw = i
	e7 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	ac = Fn3379(m, aw, e6, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	Fn3355(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	if ac != 0 {
		goto az
	}
	fc = bN
	goto F
aC:
	b8 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[58])))
	bi = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[59])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ak == 0 {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b9 {
		h = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b9 + 1
	h = ak
L:
	f7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[60])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cd == 0 {
		goto aE
	}
	f9 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	aB = f9
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB != 0 {
		goto aG
	}
	bj = 0
	a3 = bj
	ai = h
	a4 = bj
	bR = 1330
	a5 = bj
	goto l
aH:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[61])))
	i = Fn3367(m, fP)
	a = m.M
	if i != 0 {
		goto aI
	}
	be = 0
	a3 = bY
	ai = be
	a4 = be
	bR = 1328
	a5 = be
	goto l
aJ:
	if C == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
r:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[60])))
	fK = m.Env.PyObject_HasAttrWithError(m, c, fJ)
	a = m.M
	switch fK + 1 {
	case 0:
		aX = d
		aY = d
		O = d
		aZ = d
		a0 = 1327
		a1 = d
		goto h
	case 1:
		goto aH
	default:
		goto aC
	}
B:
	if l2 != 1 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	c = az
	goto r
C:
	fD = m.G1
	fE = Fn3462(m, l3, l1+l2<<2, b+104, b+56, l2, bc, fD+71192)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fE < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 71192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 122704
	fF = m.G10
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ay+122245, b+32)
	a = m.M
	goto b
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	goto C
aI:
	fQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[62])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b0 == 0 {
		goto aM
	}
	fS = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	p = fS
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	bf = 1329
	bg = 0
	if p == bg {
		bQ = bf
		goto q
	}
	fU = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[63])))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b2 == 0 {
		goto aO
	}
	fW = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, p, b1)
	a = m.M
	D = fW
aP:
	if D == 0 {
		bQ = bf
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	fY = m.G1
	aj = m.Env.PyObject_Str(m, D)
	a = m.M
	if aj != 0 {
		goto aQ
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = b5
aR:
	b7 = 0
	aX = b6
	aY = D
	O = i
	aZ = b7
	a0 = bf
	a1 = b7
	goto h
aM:
	fT = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	p = fT
	goto aN
aO:
	fX = m.Env.PyObject_GetAttr(m, p, b1)
	a = m.M
	D = fX
	goto aP
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[64])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	f1 = m.G26
	if f0 == f1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
		N = aj
		goto G
	}
	bh = Fn3505(m, aj, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	if bh != 0 {
		N = bh
		goto G
	}
	b6 = bg
	goto aR
N:
	z = d
	A = 1330
	B = 0
	goto a
aD:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aS
	}
	f4 = m.G13
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, ca, f5)
	a = m.M
	if f6 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cb = Fn3383(m, bi)
	a = m.M
	if cb == 0 {
		goto N
	}
	h = cb
	goto L
aE:
	ga = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	aB = ga
	goto aF
aG:
	gb = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[65])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cf == 0 {
		goto aT
	}
	gd = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	aC = gd
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	cg = 1330
	if aC != 0 {
		goto aV
	}
	J = 0
	K = h
	L = cg
d:
	bH = 0
	aX = J
	aY = K
	O = bH
	aZ = bH
	a0 = L
	a1 = bH
	goto h
aT:
	ge = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	aC = ge
	goto aU
O:
	eU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eU {
		ad = aQ
		ae = aD
		af = aR
		ag = aT
		ah = aU
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eV
	if eV != 0 {
		ad = aQ
		ae = aD
		af = aR
		ag = aT
		ah = aU
		goto c
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ad = aQ
	ae = aD
	af = aR
	ag = aT
	ah = aU
	goto c
s:
	eT = 0
	aQ = bK
	aR = eT
	aS = bL
	aT = bM
	aU = eT
	goto O
t:
	bK = 0
	bL = bI
	bM = bJ
	goto s
i:
	z = aO
	A = aP
	B = 0
	goto a
aV:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G27
	if gf == gg {
		goto aW
	}
	S = 0
	al = h
	cl = b + 108
	cm = -2147483646
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	gh = Fn3379(m, al, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gh
	if S == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
R:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		fc = cg
		goto F
	}
	gi = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[66])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if cw == 0 {
		goto aY
	}
	gk = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, E)
	a = m.M
	cx = gk
aZ:
	aD = 0
	if aD <= cx {
		goto a0
	}
	bI = E
	bJ = 1330
	goto t
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	S = bl
	al = bk
	cl = b + 104
	cm = 3
	goto aX
aY:
	gl = m.Env.PyObject_SetAttr(m, c, cv, E)
	a = m.M
	cx = gl
	goto aZ
a0:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	gm = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[66])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cB == 0 {
		goto a3
	}
	gp = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	j = gp
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j != 0 {
		goto a5
	}
	cC = 0
	z = cC
	A = 1331
	B = cC
	goto a
a3:
	gq = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	j = gq
	goto a4
a5:
	gr = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[67])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cE == 0 {
		goto a6
	}
	gt = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, j, cD)
	a = m.M
	u = gt
a7:
	if u != 0 {
		goto a8
	}
	bI = j
	bJ = 1331
	goto t
a6:
	gu = m.Env.PyObject_GetAttr(m, j, cD)
	a = m.M
	u = gu
	goto a7
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	gv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[67])))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gw)+76))
	if cJ == cH {
		goto a9
	}
	gx = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, c, cI, u)
	a = m.M
	cK = gx
ba:
	cL = 0
	if cL <= cK {
		goto bb
	}
	J = cL
	K = u
	L = 1331
	goto d
a9:
	gy = m.Env.PyObject_SetAttr(m, c, cI, u)
	a = m.M
	cK = gy
	goto ba
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	gz = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[66])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cP == 0 {
		goto bc
	}
	gB = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	q = gB
bd:
	cQ = 1332
	bo = 0
	if q == bo {
		aO = bo
		aP = cQ
		goto i
	}
	gD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[68])))
	gE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cS == 0 {
		goto be
	}
	gF = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, q, cR)
	a = m.M
	r = gF
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if r == 0 {
		J = bo
		K = q
		L = cQ
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[68])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cW == 0 {
		goto bg
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, c, cV, r)
	a = m.M
	cX = gJ
bh:
	cY = 0
	if cY <= cX {
		goto bi
	}
	bK = cY
	bL = r
	bM = 1332
	goto s
bc:
	gC = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	q = gC
	goto bd
be:
	gG = m.Env.PyObject_GetAttr(m, q, cR)
	a = m.M
	r = gG
	goto bf
bg:
	gK = m.Env.PyObject_SetAttr(m, c, cV, r)
	a = m.M
	cX = gK
	goto bh
bi:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	gL = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[66])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if c2 == 0 {
		goto bj
	}
	gN = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	k = gN
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bl
	}
	c3 = 0
	z = c3
	A = 1333
	B = c3
	goto a
bj:
	gO = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	k = gO
	goto bk
bl:
	gP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[69])))
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c5 == 0 {
		goto bm
	}
	gR = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, k, c4)
	a = m.M
	v = gR
bn:
	if v != 0 {
		goto bo
	}
	bI = k
	bJ = 1333
	goto t
bm:
	gS = m.Env.PyObject_GetAttr(m, k, c4)
	a = m.M
	v = gS
	goto bn
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto Y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	gT = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[69])))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gU)+76))
	if da == c8 {
		goto bp
	}
	gV = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, c9, v)
	a = m.M
	db = gV
bq:
	dc = 0
	if dc <= db {
		goto br
	}
	J = dc
	K = v
	L = 1333
	goto d
bp:
	gW = m.Env.PyObject_SetAttr(m, c, c9, v)
	a = m.M
	db = gW
	goto bq
br:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	df = 1334
	bp = 0
	F = m.Env.PyList_New(m, bp)
	a = m.M
	if F == bp {
		aO = bp
		aP = df
		goto i
	}
	gX = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[70])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gY)+76))
	if dh == 0 {
		goto bs
	}
	gZ = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, F)
	a = m.M
	di = gZ
bt:
	dj = 0
	if di < dj {
		J = dj
		K = F
		L = df
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	dm = 1335
	bq = 0
	G = m.Env.PyList_New(m, bq)
	a = m.M
	if G == bq {
		aO = bq
		aP = dm
		goto i
	}
	g1 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[71])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(g2)+76))
	if do == 0 {
		goto bu
	}
	g3 = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, c, dn, G)
	a = m.M
	dp = g3
bv:
	dq = 0
	if dp < dq {
		J = dq
		K = G
		L = dm
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto ab
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	g5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[71])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if du == 0 {
		goto bw
	}
	g7 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	s = g7
bx:
	dv = 1336
	br = 0
	if s == br {
		aO = br
		aP = dv
		goto i
	}
	g9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[72])))
	ha = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dx == 0 {
		goto by
	}
	hb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, s, dw)
	a = m.M
	t = hb
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		J = br
		K = s
		L = dv
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	hd = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[72])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if dB == 0 {
		goto bA
	}
	hf = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, c, dA, t)
	a = m.M
	dC = hf
bB:
	dD = 0
	if dD <= dC {
		goto bC
	}
	bK = dD
	bL = t
	bM = 1336
	goto s
bs:
	g0 = m.Env.PyObject_SetAttr(m, c, dg, F)
	a = m.M
	di = g0
	goto bt
bu:
	g4 = m.Env.PyObject_SetAttr(m, c, dn, G)
	a = m.M
	dp = g4
	goto bv
bw:
	g8 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	s = g8
	goto bx
by:
	hc = m.Env.PyObject_GetAttr(m, s, dw)
	a = m.M
	t = hc
	goto bz
bA:
	hg = m.Env.PyObject_SetAttr(m, c, dA, t)
	a = m.M
	dC = hg
	goto bB
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dG
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[73])))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[74])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dK == dG {
		goto bD
	}
	hi = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, c, dJ, dI)
	a = m.M
	dL = hi
bE:
	bs = 0
	if bs <= dL {
		goto bF
	}
	eS = 1337
bG:
	z = 0
	A = eS
	B = bs
	goto a
bD:
	hj = m.Env.PyObject_SetAttr(m, c, dJ, dI)
	a = m.M
	dL = hj
	goto bE
bF:
	hk = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[67])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dN == 0 {
		goto bH
	}
	hm = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	e = hm
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		goto bJ
	}
	eS = 1338
	goto bG
bH:
	hn = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	e = hn
	goto bI
bJ:
	ho = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[75])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dP == 0 {
		goto bK
	}
	hq = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	l = hq
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bM
	}
	z = e
	A = 1339
	B = bs
	goto a
bK:
	hr = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	l = hr
	goto bL
bM:
	dQ = b + 108
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3366(m, H, b+100, b+96, b+92)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = dR
	n = hs
v:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dS + 1
bN:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hu = m.G27
	if ht == hu {
		goto bO
	}
	aE = -2147483647
	I = e
	x = 0
	aF = dQ
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hw
	f = Fn3379(m, I, aF, aE)
	a = m.M
	if x == 0 {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto x
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	if f != 0 {
		goto bP
	}
	d1 = 0
	bz = w
	bA = d1
	bB = 1342
	aI = d1
	bC = n
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	aJ = bz
	ex = bA
	bD = bB
	ey = aI
bQ:
	Fn3355(m, ey)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3355(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3355(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Fn3355(m, ex)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	if as != 0 {
		goto bR
	}
	ez = 0
	aa = ez
	aK = ez
y:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[77])))
	at = Fn3367(m, hS)
	a = m.M
	if at != 0 {
		goto bS
	}
	aM = aa
	aN = 1347
ag:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3372(m, H, h5, h6, h7)
	a = m.M
	if aM == 0 {
		goto bT
	}
	aQ = e
	aR = aJ
	aS = aM
	aT = aN
	aU = l
	goto O
ah:
	aJ = f
	ex = 0
	bD = ev
	ey = ew
	goto bQ
bU:
	bz = f
	bA = 0
	bB = ap
	aI = aq
	bC = ar
	goto af
bO:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dT {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dT + 1
bV:
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dU + 1
bW:
	bt = 2
	bu = b + 104
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		aE = bt
		I = am
		x = an
		aF = bu
		goto w
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	if dW != 0 {
		aE = bt
		I = am
		x = an
		aF = bu
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aE = bt
	I = am
	x = an
	aF = bu
	goto w
bP:
	if w == 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	hx = m.G22
	if f == hx {
		goto ai
	}
	hy = m.G21
	if f == hy {
		goto ai
	}
	hz = m.G5
	if f != hz {
		goto bX
	}
ai:
	hA = m.G22
	d6 = base.B2i32(f == hA)
bY:
	if d6 != 0 {
		goto bZ
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	hB = m.G54
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	Fn3418(m, hC, T, T, T)
	a = m.M
	ev = 1344
	ew = T
	goto ah
e:
	goto bU
bX:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bY
	}
	ap = 1343
	aq = d4
	ar = n
	goto e
bZ:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[78])))
	if hE == 0 {
		goto aj
	}
	d7 = 1345
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[79])))
	U = Fn3367(m, hG)
	a = m.M
	if U != 0 {
		goto b0
	}
	ap = d7
	aq = 0
	ar = n
	goto e
aj:
	bv = 1346
	aG = 0
	y = Fn3380(m, f, aG, aG)
	a = m.M
	if y == aG {
		ap = bv
		aq = aG
		ar = n
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ak
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ak
	}
	hJ = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	o = hJ
al:
	if o != 0 {
		goto b1
	}
	ef = 0
	bz = f
	bA = y
	bB = bv
	aI = ef
	bC = ef
	goto af
b0:
	d8 = m.Env.PyObject_IsInstance(m, f, U)
	a = m.M
	if d8 == -1 {
		ap = d7
		aq = U
		ar = n
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto am
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if d8 != 0 {
		goto aj
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	hH = m.G55
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	Fn3418(m, hI, V, V, V)
	a = m.M
	ev = 1345
	ew = V
	goto ah
ak:
	if ec == 0 {
		goto b2
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if hK != 0 {
		hL = Fn3507(m, l, y)
		a = m.M
		o = hL
		goto al
	}
b2:
	hM = Fn3508(m, l, y)
	a = m.M
	o = hM
	goto al
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	hN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hO = m.G27
	if hN == hO {
		goto b3
	}
	ao = o
	W = 0
	em = -2147483647
	en = dQ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	aH = Fn3379(m, ao, en, em)
	a = m.M
	if W == 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto A
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	eq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eq {
		goto ao
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = er
	if er != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	if aH != 0 {
		goto b5
	}
	es = 0
	ap = bv
	aq = es
	ar = es
	goto e
b3:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ei + 1
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ej {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ej + 1
b7:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto ap
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	ao = bw
	W = bx
	em = 2
	en = b + 104
	goto b4
b5:
	by = 0
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		w = f
		n = by
		goto v
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		w = f
		n = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	w = f
	n = by
	goto v
bR:
	Y = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eA + 1
b8:
	Z = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	if Z == 0 {
		aa = Y
		aK = 0
		goto y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eB {
		aa = Y
		aK = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eB + 1
	aa = Y
	aK = Z
	goto y
bT:
	ad = e
	ae = 0
	af = aJ
	ag = aN
	ah = l
	goto c
b9:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eK {
		goto aq
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eL
	if eL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eM {
		goto ar
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	if eN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eP
	if eP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto at
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3372(m, H, h8, h9, ia)
	a = m.M
	a7 = e
	a8 = bE
	a9 = aJ
	ba = l
	goto D
bS:
	hT = Fn3408(m, aa, at)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	Fn3409(m, H, aa, as, aK)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if hT == au {
		aM = au
		aN = bD
		goto ag
	}
	eE = m.G1
	Fn3370(m, eE+71174, bD, eE+3301)
	a = m.M
	Fn3371(m, H, b+116, b+120, b+124)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eF + 1
ca:
	hU = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[80])))
	hV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if eH == 0 {
		goto cb
	}
	hW = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, g, eG)
	a = m.M
	bE = hW
cc:
	if bE != 0 {
		goto b9
	}
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn3515(m, aL, b+76, b+72, b+68)
	a = m.M
	Fn3371(m, aL, b+88, b+84, b+80)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3372(m, aL, hY, hZ, h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn3409(m, aL, h1, h2, h3)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = h4
	aN = 1348
	goto ag
cb:
	hX = m.Env.PyObject_GetAttr(m, g, eG)
	a = m.M
	bE = hX
	goto cc
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e2 + 1
cd:
	e3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e3 + 1
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aw
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	e6 = b + 60
	bP = aV
	aw = bO
	e7 = 2
	goto aB
}
func Fn6408(m *base.Module, l0 int32) int32 {
	a := m.M
	var eW, d, eX, bm, eY, eZ, e0, bn, bo, az, aM, bp, bq, br, bs, bt int32
	var bu, aN, e1, e2, e3, e4, aO, bv, aP, bw, e5, bx, aQ, e6, by, e7 int32
	var bz, bA, bB, bC, bD, bE, bF, aR, q, af, bG, bH, aS, e8, e9, Q int32
	var aA, G, fa, fb, bI, bJ, fc, bK, bL, aT, ag, fd, fe, aU, aB, aV int32
	var aW, aC, aD, aX, aE, aY, aZ, ff, fg, bM, bN, aF, fh, aG, bO, bP int32
	var fi, bQ, bR, fj, ah, bS, fk, bT, fl, bU, fm, bV, fn, bW, bX, bY int32
	var a0, bZ, fo, fp, fq, b0, b1, fr, b2, fs, ft, b3, ai, b4, b5, b6 int32
	var b7, fu, fv, b8, fw, fx, fy, fz, a1, fA, fB, fC, fD, a2, fE, fF int32
	var b9, fG, fH, y, a3, fI, fJ, fK, aj, fL, fM, aH, R, ca, cb, fN int32
	var fO, fP, cc, cd, ce, fQ, a4, fR, H, cf, fS, cg, S, ch, fT, fU int32
	var fV, ci, cj, ck, cl, a5, fW, fX, a6, fY, v, cm, cn, aI, co, T int32
	var cp, fZ, f0, f1, cq, cr, U, cs, f2, f3, f4, ct, cu, cv, cw, a7 int32
	var f5, f6, a8, f7, w, cx, cy, aJ, cz, V, cA, f8, f9, ga, cB, cC int32
	var W, cD, gb, gc, gd, cE, cF, cG, cH, cI, ge, a9, gf, I, cJ, gg int32
	var cK, X, cL, gh, gi, gj, cM, cN, cO, cP, ba, gk, gl, cQ, gm, J int32
	var cR, gn, cS, Y, cT, gp, gq, gr, cU, cV, cW, cX, bb, gs, gt, cY int32
	var gu, K, cZ, gv, c0, Z, c1, gw, gx, gy, c2, c3, c4, c5, gz, gA int32
	var x, gB, gC, gD, gE, c6, c7, c8, c9, da, bc, gF, gG, gH, L, db int32
	var gI, dc, aa, dd, gJ, gK, gL, de, df, dg, dh, bd, gM, gN, gO, N int32
	var di, gP, dj, ab, dk, gQ, gR, gS, dl, dm, dn, do, dp, gT, gU, s int32
	var dq, ak, gV, gW, gX, gY, A, gZ, g0, g1, g2, dr, g3, g4, ds, dt int32
	var du, dv, dw, dx, g5, g6, O, g7, dy, dz, g8, g9, ha, dA, dB, dC int32
	var dD, dE, hb, hc, al, ac, dF, dG, dH, dI, hd, he, hf, dJ, dK, p int32
	var dL, am, dM, hg, hh, hi, dN, dO, hj, hk, hl, dP, dQ, hm, hn, ho int32
	var be, dR, hp, hq, hr, an, hs, ht, hu, hv, B, hw, ao, dS, hx, hy int32
	var hz, dT, dU, r, aK, dV, hA, hB, hC, dW, hD, hE, hF, dX, hG, hH int32
	var hI, ap, hJ, hK, hL, hM, C, hN, aq, dY, dZ, hO, hP, hQ, d0, d1 int32
	var n, d2, ad, d3, hR, hS, hT, d4, d5, hU, hV, hW, d6, d7, hX, hY int32
	var hZ, d8, d9, h0, h1, h2, bf, ea, h3, h4, h5, ar, h6, h7, h8, h9 int32
	var D, ia, as, eb, ib, ic, id, ec, ed, o, ee, ie, ig, ih, ii, i int32
	var ef, P, eg, ij, ik, il, eh, ei, im, in, io, ej, ek, ip, iq, ir int32
	var el, em, is, it, iu, en, eo, iv, iw, ix, ep, iy, iz, iA, at, iB int32
	var iC, iD, iE, z, iF, eq, er, es, et, eu, ev, ew, ex, iG, iH, iI int32
	var ey, ez, ae, eA, eB, iJ, iK, iL, eC, eD, E, F, j, k, l, f int32
	var e, g, h, eE, eF, au, av, aw, eG, eH, ax, ay, t, u, eI, eJ int32
	var eK, bg, bh, eL, eM, iM, iN, iO, bi, bj, eN, eO, eP, eQ, b, c int32
	var iP, eR, iQ, iR, bk, eS, aL, iS, eT, eU, iT, iU, iV, iW, iX, iY int32
	var eV, bl int32
	_, _, _, _, _, _, _ = e5, gZ, g7, hw, hN, ia, iF
	eW = m.G0
	d = eW - 256
	m.G0 = d
	eX = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[81])))
	if bm == 0 {
		goto ab
	}
	if bm != l0 {
		goto ac
	}
	bl = 0
n:
	m.G0 = d + 256
	return bl
ab:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bn {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + 1
ad:
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[81]))) = l0
	az = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[82]))) = az
	aM = 0
	if az != 0 {
		goto ae
	}
	b = 1
	c = aM
a:
	iP = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[81])))
	if eR == 0 {
		goto af
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[82])))
	if c^1|base.B2i32(iR == 0) != 0 {
		aL = eR
		goto ag
	}
	bk = m.G1
	Fn6420(m, bk+60523, b, bk+3261)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[81])))
	if eS == 0 {
		goto e
	}
	aL = eS
ag:
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[81]))) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eU
	if eU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
e:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[81])))
	if iY != 0 {
		goto ah
	}
	eV = -1
ai:
	bl = eV
	goto n
ac:
	eY = m.G1
	eZ = m.G6
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+121102)
	a = m.M
	bl = -1
	goto n
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + 1
aj:
	bq = m.G1
	br = m.Env.PyImport_AddModuleRef(m, bq+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83]))) = br
	if br == 0 {
		b = 1
		c = aM
		goto a
	}
	bs = m.G1
	bt = m.Env.PyImport_AddModuleRef(m, bs+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[84]))) = bt
	if bt == 0 {
		b = 1
		c = aM
		goto a
	}
	bu = 0
	aN = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[81])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	e3 = m.Env.PyObject_SetAttrString(m, e1, aN+93996, e2)
	a = m.M
	if !(bu <= e3) {
		b = 1
		c = bu
		goto a
	}
	e4 = m.G7
	aO = *(*int32)(unsafe.Add(a, uint32(e4)))
	if aO&-65536 == 51314688 {
		goto ak
	}
	bv = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aO)>>(uint(bv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP + 60528
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP + 53884
	bw = d + 48
	e5 = m.Env.PyOS_snprintf(m, bw, int32(200), aP+71310, d+bv)
	a = m.M
	bx = 1
	aQ = 0
	e6 = m.Env.PyErr_WarnEx(m, aQ, bw, bx)
	a = m.M
	if e6 < aQ {
		b = bx
		c = aQ
		goto a
	}
ak:
	by = 0
	e7 = m.G1
	bz = m.Env.PyTuple_New(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[85]))) = bz
	if bz == 0 {
		b = 1
		c = by
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, bB+122704, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[86]))) = bC
	if bC == 0 {
		b = 1
		c = bA
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, bE+122704, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[87]))) = bF
	if bF == 0 {
		b = 1
		c = bD
		goto a
	}
	aR = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aR, int32(2052))
	a = m.M
	if q == aR {
		b = 1
		c = aR
		goto a
	}
	af = q + 16
	bG = 0
	bH = bG
	aS = bG
al:
	e8 = m.G1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+424064+aS))))
	Q = bH
	aA = e9 | 65280
	G = aS + 1
am:
	if aA&1 == 0 {
		goto an
	}
	fa = m.G1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+424064+G))))
	*(*uint8)(unsafe.Add(a, uint32(af+Q))) = uint8(fb)
	bI = 1
	aC = Q + bI
	aD = G + bI
ao:
	if 2052 <= uint32(aC) {
		goto ap
	}
	if aA&512 == 0 {
		bH = aC
		aS = aD
		goto al
	}
	Q = aC
	aA = int32(uint32(aA) >> 1)
	G = aD
	goto am
ap:
	if aD != 1585 {
		goto aq
	}
	aX = 0
	aE = aX
	aY = aX
	aZ = aX
ar:
	ff = m.G1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+423632+aE))))
	bM = fg & 63
	bN = 0
	aF = m.Env.PyUnicode_DecodeUTF8(m, af+aY, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	if aF == bN {
		aG = aF
		goto o
	}
	if uint32(aZ) < 12 {
		aG = aF
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aG = fh
o:
	if aG != 0 {
		goto as
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	b = 1
	c = 0
	goto a
an:
	bJ = G + 2
	fc = m.G1
	bK = fc + 424064 + G
	bL = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	aT = bL & 255
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bK+1))))
	if bL <= -1 {
		goto at
	}
	aU = bJ
	aB = ag
	aV = aT
q:
	aW = aB + 3
	if aW == 0 {
		goto au
	}
	base.MemoryCopy(m, af+Q, af+(Q-(aV+aB))+-3, aW)
au:
	aC = aW + Q
	aD = aU
	goto ao
at:
	if !(base.I32_extend8_s(ag) < 0) {
		aU = bJ
		aB = ag & 31
		aV = ag<<2&384 + aT
		goto q
	}
	fd = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+424064+G+2))))
	aU = G + 3
	aB = fe
	aV = ag<<7&16256 + aT
	goto q
r:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b = eP
	c = eQ
	goto a
aq:
	iM = m.G1
	iN = m.G6
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	m.Env.PyErr_SetString(m, iO, iM+70322)
	a = m.M
	bi = 1
	bj = 0
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		b = bi
		c = bj
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		b = bi
		c = bj
		goto a
	}
	eP = bi
	eQ = bj
	goto r
av:
	fj = m.G1
	ah = af + bQ
	bS = m.Env.PyBytes_FromStringAndSize(m, ah, int32(469))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[88]))) = bS
	if bS == 0 {
		goto h
	}
	fk = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, ah+469, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[89]))) = bT
	if bT == 0 {
		goto h
	}
	fl = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, ah+572, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[90]))) = bU
	if bU == 0 {
		goto h
	}
	fm = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, ah+579, int32(146))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[91]))) = bV
	if bV == 0 {
		goto h
	}
	fn = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, ah+725, int32(92))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[92]))) = bW
	if bW == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	a0 = 124
aw:
	bZ = 0
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+956612+a0)))
	fq = m.Env.PyObject_Hash(m, fp)
	a = m.M
	if fq == -1 {
		goto ax
	}
	b0 = a0 + 4
	if b0 == 564 {
		goto ay
	}
	a0 = b0
	goto aw
as:
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(fi+956612+aE+124))) = aG
	bQ = aY + bM
	bR = aZ + 1
	if bR != 105 {
		aE = aE + 4
		aY = bQ
		aZ = bR
		goto ar
	}
	goto av
h:
	bg = 1
	bh = 0
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		b = bg
		c = bh
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM == 0 {
		eP = bg
		eQ = bh
		goto r
	}
	b = bg
	c = bh
	goto a
ay:
	b1 = 1
	fr = m.G1
	b2 = m.Env.PyLong_FromLong(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[93]))) = b2
	if b2 == 0 {
		b = b1
		c = bZ
		goto a
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto d
	}
	ft = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	b3 = 1
	ai = m.Env.PyTuple_Pack(m, b3, d)
	a = m.M
	if ai == 0 {
		goto az
	}
	b4 = m.G1
	b5 = Fn6409(m, 0, b4+824032, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[94]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		b8 = b5
		goto aA
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[94])))
	b8 = fv
aA:
	if b8 != 0 {
		goto t
	}
az:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto t
	}
	b = 1
	c = b3
	goto a
ax:
	b = 1
	c = bZ
	goto a
d:
	eK = 1
	b = eK
	c = eK
	goto a
t:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto d
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[95])))
	if fz == 0 {
		goto aC
	}
	a1 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[81])))
	fB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[96])))
	fC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[97])))
	fD = m.Env.PyObject_SetAttr(m, fA, fB, fC)
	a = m.M
	if fD < 0 {
		goto d
	}
aC:
	a2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	fE = m.G1
	fF = m.Env.PyDict_GetItemString(m, a2, fE+60528)
	a = m.M
	if fF != 0 {
		goto aD
	}
	b9 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[81])))
	fH = m.Env.PyDict_SetItemString(m, a2, b9+60528, fG)
	a = m.M
	if fH < 0 {
		goto d
	}
aD:
	y = m.G1
	a3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101]))) = y + 957144
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102]))) = y + 957076
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103]))) = y + 957032
	fI = Fn6410(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn6411(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	fK = Fn6412(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	aj = 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[104])))
	aH = 0
	R = Fn6413(m, fM, aH, aH, aH, aH)
	a = m.M
	if R == 0 {
		b = 3
		c = aj
		goto a
	}
	ca = 0
	cb = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[82])))
	fO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[104])))
	fP = m.Env.PyDict_SetItem(m, fN, fO, R)
	a = m.M
	if ca <= fP {
		goto aE
	}
	j = 3
	k = R
	l = ca
c:
	f = j
	e = k
	g = 0
	h = l
b:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if g == 0 {
		ax = f
		ay = h
		goto j
	}
	au = f
	av = g
	aw = h
v:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		ax = au
		ay = aw
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		ax = au
		ay = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ax = au
	ay = aw
j:
	if ay == 0 {
		b = ax
		c = aj
		goto a
	}
	t = ax
	u = ay
f:
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		b = t
		c = aj
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		b = t
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = t
	c = aj
	goto a
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	ce = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fQ
	a4 = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[106])))
	H = Fn6413(m, fR, d+48, 1, a4, a4)
	a = m.M
	if H == 0 {
		b = 4
		c = 1
		goto a
	}
	cf = 4
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[105])))
	S = Fn6414(m, H, cg)
	a = m.M
	if S == 0 {
		j = cf
		k = H
		l = a4
		goto c
	}
	ch = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[82])))
	fV = m.Env.PyDict_SetItem(m, fU, cg, S)
	a = m.M
	if fV < ch {
		f = cf
		e = H
		g = S
		h = ch
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	a5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fX
	a6 = 0
	fY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[109])))
	v = Fn6413(m, fY, d+48, 2, a6, a6)
	a = m.M
	if v == 0 {
		b = 5
		c = 1
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[108])))
	aI = 5
	co = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[107])))
	T = Fn6414(m, v, co)
	a = m.M
	if T == 0 {
		j = aI
		k = v
		l = a6
		goto c
	}
	cp = 0
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[82])))
	f1 = m.Env.PyDict_SetItem(m, f0, co, T)
	a = m.M
	if f1 < cp {
		f = aI
		e = v
		g = T
		h = cp
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	U = Fn6414(m, v, cn)
	a = m.M
	if U == 0 {
		E = aI
		F = v
		goto g
	}
	cs = 0
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[82])))
	f4 = m.Env.PyDict_SetItem(m, f3, cn, U)
	a = m.M
	if f4 < cs {
		f = aI
		e = v
		g = U
		h = cs
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	a7 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f6
	a8 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[112])))
	w = Fn6413(m, f7, d+48, 2, a8, a8)
	a = m.M
	if w != 0 {
		goto aF
	}
	b = 6
	c = 1
	goto a
g:
	j = E
	k = F
	l = 0
	goto c
aF:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111])))
	aJ = 6
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[110])))
	V = Fn6414(m, w, cz)
	a = m.M
	if V == 0 {
		j = aJ
		k = w
		l = a8
		goto c
	}
	cA = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[82])))
	ga = m.Env.PyDict_SetItem(m, f9, cz, V)
	a = m.M
	if ga < cA {
		f = aJ
		e = w
		g = V
		h = cA
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	W = Fn6414(m, w, cy)
	a = m.M
	if W == 0 {
		E = aJ
		F = w
		goto g
	}
	cD = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[82])))
	gd = m.Env.PyDict_SetItem(m, gc, cy, W)
	a = m.M
	if gd < cD {
		f = aJ
		e = w
		g = W
		h = cD
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cI = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ge
	a9 = 0
	gf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[114])))
	I = Fn6413(m, gf, d+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 8
		c = 1
		goto a
	}
	cJ = 8
	gg = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[113])))
	X = Fn6414(m, I, cK)
	a = m.M
	if X == 0 {
		j = cJ
		k = I
		l = a9
		goto c
	}
	cL = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[82])))
	gj = m.Env.PyDict_SetItem(m, gi, cK, X)
	a = m.M
	if gj < cL {
		f = cJ
		e = I
		g = X
		h = cL
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	ba = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[116])))
	cQ = 1
	gm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[117])))
	J = Fn6413(m, gl, d+48, cQ, gm, cQ)
	a = m.M
	if J == 0 {
		b = 10
		c = 1
		goto a
	}
	cR = 10
	gn = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[115])))
	Y = Fn6414(m, J, cS)
	a = m.M
	if Y == 0 {
		E = cR
		F = J
		goto g
	}
	cT = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[82])))
	gr = m.Env.PyDict_SetItem(m, gq, cS, Y)
	a = m.M
	if gr < cT {
		f = cR
		e = J
		g = Y
		h = cT
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	bb = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[119])))
	cY = 1
	gu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[120])))
	K = Fn6413(m, gt, d+48, cY, gu, cY)
	a = m.M
	if K == 0 {
		b = 11
		c = 1
		goto a
	}
	cZ = 11
	gv = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[118])))
	Z = Fn6414(m, K, c0)
	a = m.M
	if Z == 0 {
		E = cZ
		F = K
		goto g
	}
	c1 = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[82])))
	gy = m.Env.PyDict_SetItem(m, gx, c0, Z)
	a = m.M
	if gy < c1 {
		f = cZ
		e = K
		g = Z
		h = c1
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto J
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto K
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[110])))
	x = Fn6415(m, gA)
	a = m.M
	if x == 0 {
		b = 13
		c = 1
		goto a
	}
	gB = m.G22
	if x == gB {
		goto L
	}
	gC = m.G21
	if x == gC {
		goto L
	}
	gD = m.G5
	if x != gD {
		goto aG
	}
L:
	gE = m.G22
	c8 = base.B2i32(x == gE)
aH:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c9 {
		goto M
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	if da != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if c8 == 0 {
		goto i
	}
	bc = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[122])))
	gH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[123])))
	L = Fn6413(m, gG, d+48, 1, gH, 2)
	a = m.M
	if L != 0 {
		goto aI
	}
	b = 14
	c = 1
	goto a
aG:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto aH
	}
	j = 13
	k = x
	l = c6
	goto c
i:
	dp = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[124])))
	gU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[125])))
	s = Fn6416(m, gT, gU)
	a = m.M
	if s != 0 {
		goto aJ
	}
	b = 19
	c = 1
	goto a
aI:
	db = 14
	gI = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[121])))
	aa = Fn6414(m, L, dc)
	a = m.M
	if aa == 0 {
		E = db
		F = L
		goto g
	}
	dd = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[82])))
	gL = m.Env.PyDict_SetItem(m, gK, dc, aa)
	a = m.M
	if gL < dd {
		f = db
		e = L
		g = aa
		h = dd
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	bd = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[127])))
	gO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[128])))
	N = Fn6413(m, gN, d+48, 1, gO, 2)
	a = m.M
	if N == 0 {
		b = 15
		c = 1
		goto a
	}
	di = 15
	gP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[126])))
	ab = Fn6414(m, N, dj)
	a = m.M
	if ab == 0 {
		E = di
		F = N
		goto g
	}
	dk = 0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[82])))
	gS = m.Env.PyDict_SetItem(m, gR, dj, ab)
	a = m.M
	if gS < dk {
		f = di
		e = N
		g = ab
		h = dk
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		goto P
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	if dm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto i
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
aJ:
	dq = 20
	ak = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[129])))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[125])))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[82])))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[130])))
	A = Fn6417(m, ak+823952, gV, gW, gX, gY)
	a = m.M
	if A == 0 {
		E = dq
		F = s
		goto g
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g1 = m.G9
	g2 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[131])))
	if g0 != g1 {
		goto aK
	}
	g3 = m.Env.PyDict_SetItem(m, s, dr, A)
	a = m.M
	ds = g3
aL:
	dt = 0
	if ds < dt {
		f = dq
		e = s
		g = A
		h = dt
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto Q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	dw = 19
	dx = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[124])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[85])))
	O = Fn6418(m, g5, g6, s)
	a = m.M
	if O == 0 {
		E = dw
		F = s
		goto g
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	dy = 0
	dz = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[82])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[124])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, O)
	a = m.M
	if ha < dy {
		f = dw
		e = s
		g = O
		h = dy
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto S
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dD
	if dD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dE = 24
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[124])))
	al = Fn6415(m, hc)
	a = m.M
	if al != 0 {
		goto aM
	}
	b = dE
	c = 1
	goto a
aK:
	g4 = m.Env.PyObject_SetItem(m, s, dr, A)
	a = m.M
	ds = g4
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ac = Fn6419(m, al, d+52, -2147483648)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	if ac == 0 {
		b = dE
		c = 1
		goto a
	}
	dH = 0
	dI = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[82])))
	he = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[132])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ac)
	a = m.M
	if !(dH <= hf) {
		j = 24
		k = ac
		l = dH
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 27
		c = 1
		goto a
	}
	dL = 0
	am = 27
	dM = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[133])))
	hh = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[134])))
	hi = m.Env.PyDict_SetItem(m, p, hg, hh)
	a = m.M
	if hi < dL {
		j = am
		k = p
		l = dL
		goto c
	}
	dN = 0
	dO = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[135])))
	hk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[126])))
	hl = m.Env.PyDict_SetItem(m, p, hj, hk)
	a = m.M
	if hl < dN {
		j = am
		k = p
		l = dN
		goto c
	}
	dP = 0
	dQ = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[136])))
	hn = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[137])))
	ho = m.Env.PyDict_SetItem(m, p, hm, hn)
	a = m.M
	if ho < dP {
		j = am
		k = p
		l = dP
		goto c
	}
	be = 0
	dR = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[138])))
	hq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[134])))
	hr = m.Env.PyDict_SetItem(m, p, hp, hq)
	a = m.M
	if !(be <= hr) {
		f = am
		e = p
		g = be
		h = 0
		goto b
	}
	an = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[139])))
	ht = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[125])))
	hu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[82])))
	hv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[140])))
	B = Fn6417(m, an+823968, hs, ht, hu, hv)
	a = m.M
	if B == 0 {
		f = am
		e = p
		g = be
		h = 0
		goto b
	}
	hw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	dS = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[82])))
	hy = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[139])))
	hz = m.Env.PyDict_SetItem(m, hx, hy, B)
	a = m.M
	if !(0 <= hz) {
		t = 27
		u = B
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dT {
		goto V
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dU
	if dU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		b = 50
		c = 1
		goto a
	}
	aK = 50
	dV = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[141])))
	hB = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[107])))
	hC = m.Env.PyDict_SetItem(m, r, hA, hB)
	a = m.M
	if hC < 0 {
		t = aK
		u = r
		goto f
	}
	dW = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[136])))
	hE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[137])))
	hF = m.Env.PyDict_SetItem(m, r, hD, hE)
	a = m.M
	if hF < 0 {
		t = aK
		u = r
		goto f
	}
	dX = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[138])))
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[107])))
	hI = m.Env.PyDict_SetItem(m, r, hG, hH)
	a = m.M
	if hI < 0 {
		t = aK
		u = r
		goto f
	}
	ap = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[142])))
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[125])))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	C = Fn6417(m, ap+823984, hJ, hK, hL, hM)
	a = m.M
	if C == 0 {
		t = aK
		u = r
		goto f
	}
	hN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = r
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	dY = 0
	dZ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[82])))
	hP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[142])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, C)
	a = m.M
	if !(dY <= hQ) {
		j = 50
		k = C
		l = dY
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 87
		c = 1
		goto a
	}
	d2 = 0
	ad = 87
	d3 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[144])))
	hS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[145])))
	hT = m.Env.PyDict_SetItem(m, n, hR, hS)
	a = m.M
	if hT < d2 {
		j = ad
		k = n
		l = d2
		goto c
	}
	d4 = 0
	d5 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[127])))
	hV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[146])))
	hW = m.Env.PyDict_SetItem(m, n, hU, hV)
	a = m.M
	if hW < d4 {
		j = ad
		k = n
		l = d4
		goto c
	}
	d6 = 0
	d7 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[147])))
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[148])))
	hZ = m.Env.PyDict_SetItem(m, n, hX, hY)
	a = m.M
	if hZ < d6 {
		j = ad
		k = n
		l = d6
		goto c
	}
	d8 = 0
	d9 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[136])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[137])))
	h2 = m.Env.PyDict_SetItem(m, n, h0, h1)
	a = m.M
	if h2 < d8 {
		j = ad
		k = n
		l = d8
		goto c
	}
	bf = 0
	ea = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[138])))
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[149])))
	h5 = m.Env.PyDict_SetItem(m, n, h3, h4)
	a = m.M
	if !(bf <= h5) {
		f = ad
		e = n
		g = bf
		h = 0
		goto b
	}
	ar = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[150])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[125])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[151])))
	D = Fn6417(m, ar+824000, h6, h7, h8, h9)
	a = m.M
	if D == 0 {
		f = ad
		e = n
		g = bf
		h = 0
		goto b
	}
	ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = n
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	if as == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	eb = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[82])))
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[150])))
	id = m.Env.PyDict_SetItem(m, ib, ic, D)
	a = m.M
	if !(0 <= id) {
		t = 87
		u = D
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 168
		c = 1
		goto a
	}
	ee = 168
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[152])))
	ih = m.G21
	ii = m.Env.PyDict_SetItem(m, o, ig, ih)
	a = m.M
	if ii < 0 {
		t = ee
		u = o
		goto f
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		t = ee
		u = o
		goto f
	}
	ef = 0
	P = 168
	eg = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[144])))
	ik = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[145])))
	il = m.Env.PyDict_SetItem(m, i, ij, ik)
	a = m.M
	if il < ef {
		f = P
		e = i
		g = ef
		h = o
		goto b
	}
	eh = 0
	ei = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[127])))
	in = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[146])))
	io = m.Env.PyDict_SetItem(m, i, im, in)
	a = m.M
	if io < eh {
		f = P
		e = i
		g = eh
		h = o
		goto b
	}
	ej = 0
	ek = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[136])))
	iq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[137])))
	ir = m.Env.PyDict_SetItem(m, i, ip, iq)
	a = m.M
	if ir < ej {
		f = P
		e = i
		g = ej
		h = o
		goto b
	}
	el = 0
	em = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[147])))
	it = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[148])))
	iu = m.Env.PyDict_SetItem(m, i, is, it)
	a = m.M
	if iu < el {
		f = P
		e = i
		g = el
		h = o
		goto b
	}
	en = 0
	eo = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[152])))
	iw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[137])))
	ix = m.Env.PyDict_SetItem(m, i, iv, iw)
	a = m.M
	if ix < en {
		f = P
		e = i
		g = en
		h = o
		goto b
	}
	ep = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[138])))
	iz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[108])))
	iA = m.Env.PyDict_SetItem(m, i, iy, iz)
	a = m.M
	if iA < 0 {
		j = P
		k = i
		l = o
		goto c
	}
	at = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[153])))
	iC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[125])))
	iD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	iE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[154])))
	z = Fn6417(m, at+824016, iB, iC, iD, iE)
	a = m.M
	if z == 0 {
		j = P
		k = i
		l = o
		goto c
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = o
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = i
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = er + 1
aO:
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto Y
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto Z
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	ew = 0
	ex = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[82])))
	iH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[153])))
	iI = m.Env.PyDict_SetItem(m, iG, iH, z)
	a = m.M
	if !(ew <= iI) {
		au = 168
		av = z
		aw = ew
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	eA = 0
	eB = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[82])))
	iK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[155])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ae)
	a = m.M
	if !(eA <= iL) {
		au = 1
		av = ae
		aw = eA
		goto v
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eC {
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eD
	if eD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
af:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT != 0 {
		goto e
	}
	iU = m.G1
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetString(m, iW, iU+60523)
	a = m.M
	goto e
ah:
	eV = 0
	goto ai
}
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, b, bR, fn, aG, bS, a5, bT, a6, bU, fo, fp, a7, bV, a8, bW int32
	var aH, fq, fr, fs, ft, fu, bX, a9, ba, bY, fv, bZ, b0, bb, K, L int32
	var fw, fx, fy, fz, b1, c, d, aI, bc, bd, b2, b3, fA, be, fB, ac int32
	var b4, b5, fC, fD, fE, b6, n, fF, fG, bf, bg, b7, b8, b9, ca, N int32
	var ad, cb, cc, fH, cd, ce, cf, cg, ch, ae, af, fI, fJ, ci, cj, ck int32
	var cl, cm, cn, ag, co, j, cp, fK, fL, cq, cr, aJ, cs, bh, fM, ct int32
	var O, bi, h, fN, fO, cu, P, fP, bj, cv, bk, cw, bl, cx, fQ, bm int32
	var bn, cy, cz, cA, fR, fS, fT, bo, cB, cC, cD, cE, cF, ah, cG, cH int32
	var cI, fU, fV, H, cJ, cK, fW, bp, fX, fY, cL, cM, bq, cN, fZ, cO int32
	var f0, f1, f2, f3, f4, cP, f5, cQ, cR, cS, cT, I, cU, cV, f6, f7 int32
	var br, bs, cW, cX, f8, aK, aL, ai, bt, bu, k, cY, cZ, c0, i, o int32
	var p, f9, e, c1, c2, c3, q, c4, c5, ga, aj, gb, gc, bv, gd, ge int32
	var gf, gg, c6, c7, c8, r, gh, gi, gj, gk, gl, bw, c9, da, db, dc int32
	var gm, gn, dd, de, gp, bx, gq, ak, df, gr, al, gs, gt, dg, gu, gv int32
	var gw, dh, by, bz, gx, gy, gz, gA, di, s, gB, gC, gD, gE, gF, bA int32
	var dj, dk, dl, dm, dn, do, gG, gH, dp, gI, gJ, gK, f, aM, gL, dq int32
	var gM, gN, gO, dr, gP, gQ, ds, gR, dt, du, dv, J, dw, dx, gS, gT int32
	var bB, bC, dy, dz, gU, aN, aO, am, bD, bE, dA, gV, gW, Q, dB, dC int32
	var dD, dE, gX, dF, dG, R, dH, dI, dJ, dK, S, t, u, gY, an, dL int32
	var dM, ao, dN, dO, dP, dQ, gZ, bF, g0, ap, dR, dS, g1, g2, g3, dT int32
	var v, g4, g5, bG, bH, dU, dV, dW, dX, aq, dY, T, dZ, ar, d0, d1 int32
	var d2, d3, d4, as, g6, g7, d5, U, d6, d7, d8, d9, ea, g8, g9, V int32
	var eb, ec, ed, ha, hb, ee, ef, eg, eh, ei, ej, ek, hc, hd, aP, he int32
	var el, em, bI, bJ, at, au, en, eo, ep, eq, er, es, w, x, y, hf int32
	var hg, aQ, bK, et, eu, ev, ew, av, ex, W, ey, aw, ez, eA, eB, eC int32
	var aR, bL, hh, hi, X, eD, eE, eF, eG, eH, hj, hk, hl, eI, eJ, bM int32
	var aS, aT, eK, Y, Z, aU, bN, bO, eL, eM, aa, ab, eN, eO, eP, eQ int32
	var eR, eS, z, A, B, C, D, E, eT, eU, bP, aV, aW, bQ, ax, ay int32
	var F, G, az, aX, eV, eW, aY, eX, eY, eZ, e0, e1, e2, aZ, e3, e4 int32
	var e5, aA, aB, aC, e6, e7, e8, e9, fa, fb, fc, l, g, a0, fd, fe int32
	var a1, ff, fg, aD, a2, hm, hn, ho, a3, fh, fi, a4, fj, fk, fl, aE int32
	var aF int32
	var hp int64
	_, _, _, _ = fs, f2, gO, ho
	fm = m.G0
	b = fm - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bR = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fn
	hp = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hp
	if l3 == 0 {
		goto S
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
		goto S
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto T
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 78252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 27185
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aH+122245, b+32)
	a = m.M
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a4 == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	fl = m.G1
	Fn8000(m, fl+78209, 200, fl+3548)
	a = m.M
	aE = 0
	aF = b
j:
	m.G0 = aF + 144
	return aE
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a3 == 0 {
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fh {
		goto i
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fi
	if fi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2 + 78252
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2 + 27185
	hm = m.G10
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, a2+122245, b+64)
	a = m.M
	goto h
aR:
	aD = K + 2
	goto g
aS:
	aD = K + 3
	goto g
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+84))
	if bd&268435456 == aI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
aU:
	b3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[158])))
	be = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[159])))
	fB = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fA, be, fB)
	a = m.M
	if ac == 0 {
		goto aV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		n = ac
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4 + 1
	n = ac
U:
	fF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = m.G27
	if fF == fG {
		goto aW
	}
	N = 0
	ad = n
	cb = b + 100
	cc = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	fH = Fn7993(m, ad, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fH
	if N == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	ch = 206
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		bP = ch
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[160])))
	ci = 0
	cj = m.Env.PyObject_VectorcallMethod(m, fJ, b+96, int32(-2147483646), ci)
	a = m.M
	if af == ci {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	if cj != 0 {
		l = cj
		g = b
		goto b
	}
	ax = ag
	ay = ag
	F = ag
	G = ag
	az = ch
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aX == 0 {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eV {
		goto x
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eW
	if eW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aY == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if F == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aZ == 0 {
		goto B
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	e5 = m.G1
	Fn8000(m, e5+78209, az, e5+3548)
	a = m.M
	aA = 0
	aB = ax
	aC = ay
aY:
	if aB == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if aC == 0 {
		l = aA
		g = b
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e8 {
		l = aA
		g = b
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e9
	if e9 != 0 {
		l = aA
		g = b
		goto b
	}
	fa = aA
	fb = b
	fc = aC
aZ:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	l = fa
	g = fb
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if a0 == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if a1 == 0 {
		aE = l
		aF = g
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ff {
		aE = l
		aF = g
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fg
	if fg != 0 {
		aE = l
		aF = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aE = l
	aF = g
	goto j
X:
	bX = (2 - l2) & 3
	if bX == 0 {
		bb = l2
		goto a0
	}
	a9 = l2
	ba = b + 112 + l2<<2
	bY = bX
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fv == 0 {
		aD = a9
		goto g
	}
	bZ = a9 + 1
	b0 = bY + -1
	if b0 != 0 {
		a9 = bZ
		ba = ba + 4
		bY = b0
		goto a1
	}
	bb = bZ
a0:
	if uint32(l2+1) < 3 {
		goto k
	}
	K = bb
	L = b + 112 + bb<<2
a2:
	fw = *(*int32)(unsafe.Add(a, uint32(L)))
	if fw == 0 {
		aD = K
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fx != 0 {
		goto a3
	}
	aD = K + 1
	goto g
aO:
	ft = m.G1
	fu = Fn8137(m, l3, bS, b+96, b+112, l2, aG, ft+78252)
	a = m.M
	if fu < 0 {
		goto h
	}
	goto X
S:
	if l2 != 2 {
		goto aQ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	goto k
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	fo = m.G1
	fp = Fn8137(m, l3, bS, b+96, b+112, l2, aG, fo+78252)
	a = m.M
	if fp < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto X
aP:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	goto T
a3:
	fy = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fy == 0 {
		goto aR
	}
	fz = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fz == 0 {
		goto aS
	}
	b1 = K + 4
	if b1 != 2 {
		K = b1
		L = L + 16
		goto a2
	}
	goto k
m:
	bQ = 0
	ax = aV
	ay = bQ
	F = bQ
	G = bQ
	az = aW
	goto l
v:
	aV = 0
	aW = bP
	goto m
Y:
	bP = 206
	goto v
aT:
	if bd&33554432 == 0 {
		goto a8
	}
	co = 0
	j = m.Env.PyList_New(m, co)
	a = m.M
	if j != 0 {
		goto a9
	}
	aV = co
	aW = 208
	goto m
aV:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ba
	}
	fC = m.G13
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, b5, fD)
	a = m.M
	if fE == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn8003(m, be)
	a = m.M
	if b6 == 0 {
		goto Y
	}
	n = b6
	goto U
aW:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	N = bg
	ad = bf
	cb = b + 96
	cc = 2
	goto aX
c:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		ax = A
		ay = B
		F = C
		G = D
		az = E
		goto l
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		ax = A
		ay = B
		F = C
		G = D
		az = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ax = A
	ay = B
	F = C
	G = D
	az = E
	goto l
aa:
	z = eO
	A = eP
	B = eQ
	C = 0
	D = eR
	E = eS
	goto c
d:
	eN = 0
	eO = j
	eP = aa
	eQ = eN
	eR = eN
	eS = ab
	goto aa
ab:
	bN = 208
	bO = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eL {
		aa = bO
		ab = bN
		goto d
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eM
	if eM != 0 {
		aa = bO
		ab = bN
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aa = bO
	ab = bN
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	aU = ah
	goto ab
a8:
	bq = 0
	if bd&536870912 == bq {
		aS = bq
		aT = bq
		goto n
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	fZ = m.G5
	if d != fZ {
		goto bd
	}
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cO + 19817
	f0 = m.G4
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, cO+122409, b)
	a = m.M
	aV = cN
	aW = 210
	goto m
a9:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = m.G28
	if cp == fK {
		goto be
	}
	fL = m.G29
	if cp != fL {
		goto bf
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
bg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	O = d
	bi = cr
bh:
	h = 0
ad:
	if bi != 0 {
		goto bi
	}
	fN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fO = m.G28
	cu = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fN != fO {
		goto bj
	}
	if cu <= P {
		goto ae
	}
	fP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(fP+P<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cv < 1073741824 {
		bl = bj
		cx = cv
		goto af
	}
	bm = P
	bn = bj
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm + 1
	ah = bn
bk:
	if h == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	H = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if H == 0 {
		goto ac
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fW <= bp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bp + 1
	fX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fX+bp<<2))) = H
	h = ah
	goto ad
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = -1
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	cs = 208
	bh = 0
	if aJ == bh {
		aa = bh
		ab = cs
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+112))
	if ct == 0 {
		aa = bh
		ab = cs
		goto d
	}
	O = aJ
	bi = ct
	goto bh
bn:
	if h != 0 {
		aU = h
		goto ab
	}
	aa = 0
	ab = 208
	goto d
F:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cB {
		goto ai
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ai:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	if h == cD {
		l = j
		g = b
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		l = j
		g = b
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF == 0 {
		fa = j
		fb = b
		fc = h
		goto aZ
	}
	l = j
	g = b
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto F
bi:
	cy = m.T0[bi].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if cy != 0 {
		ah = cy
		goto bk
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == cz {
		goto F
	}
	fR = m.G18
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = Fn8024(m, cA, fS)
	a = m.M
	if fT == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
af:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bm = fQ
	bn = bl
	goto ag
bj:
	if cu <= P {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O+16+P<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cw {
		bm = P
		bn = bk
		goto ag
	}
	bl = bk
	cx = cw
	goto af
bm:
	fY = m.Env.PyList_Append(m, j, H)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cL {
		goto aj
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	if cM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if fY == 0 {
		h = ah
		goto ad
	}
	goto ac
e:
	z = k
	A = e
	B = q
	C = Y
	D = 0
	E = Z
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + 1
bo:
	aA = d
	aB = aS
	aC = aT
	goto aY
bd:
	f3 = m.G9
	f4 = m.G1
	if bc == f3 {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[162])))
	f5 = m.G33
	if bc != f5 {
		goto bq
	}
bp:
	cQ = m.Env.PyDict_Size(m, d)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if cR <= 1073741823 {
		goto br
	}
	ai = d
	bt = cQ
	bu = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	if ai != 0 {
		k = ai
		cY = bt
		cZ = bu
		goto al
	}
	bP = 210
	goto v
al:
	c0 = b + 100
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	o = i
	p = i
bs:
	f9 = Fn8157(m, k, cY, b+132, b+136, b+140, cZ)
	a = m.M
	switch f9 + 1 {
	case 0:
		z = k
		A = o
		B = p
		C = 0
		D = i
		E = 210
		goto c
	case 1:
		goto bt
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c3
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == c3 {
		goto H
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ga = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[163])))
	gb = m.G5
	if aj != gb {
		goto bu
	}
	gc = m.G5
	if e != gc {
		goto o
	}
I:
	gm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+87)))
	if gn&16 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bv:
	de = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[158])))
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[159])))
	gq = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bx, gq)
	a = m.M
	if ak == 0 {
		goto bw
	}
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = df + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	y = ak
by:
	hf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hg = m.G27
	if hf == hg {
		goto bz
	}
	av = y
	ex = -2147483647
	W = 0
	ey = c0
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	aw = Fn7993(m, av, ey, ex)
	a = m.M
	if W == 0 {
		goto J
	}
	ez = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ez {
		goto J
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eA
	if eA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eB {
		goto an
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eC
	if eC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	bL = 212
	if aw == aR {
		Y = aR
		Z = bL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	X = m.Env.PyObject_VectorcallMethod(m, hi, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		goto ap
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eG
	if eG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	if X == 0 {
		Y = aR
		Z = bL
		goto e
	}
	eH = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[163])))
	hl = m.Env.PyObject_SetItem(m, d, hk, X)
	a = m.M
	if hl < eH {
		Y = eH
		Z = bL
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto f
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto f
	}
	bM = X
aq:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	o = e
	p = q
	goto bs
ar:
	k = I
	cY = 0
	cZ = cT
	goto al
bq:
	if cP == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	cT = 0
	I = m.Env.PyObject_VectorcallMethod(m, cP, b+96, int32(-2147483647), cT)
	a = m.M
	if I != 0 {
		goto bC
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	aV = cU
	aW = 210
	goto m
br:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + cS
	ai = d
	bt = cQ
	bu = cS
	goto ak
p:
	ai = aK
	bt = aL
	bu = 0
	goto ak
bB:
	f8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aK = f8
	aL = 0
	goto p
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f6 = m.G29
	if cV == f6 {
		goto ar
	}
	f7 = m.G28
	if cV == f7 {
		goto ar
	}
	br = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bs = 0
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		aK = br
		aL = bs
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		aK = br
		aL = bs
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aK = br
	aL = bs
	goto p
a:
	eO = k
	eP = e
	eQ = q
	eR = w
	eS = x
	goto aa
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	t = S
	u = S
K:
	gY = Fn8157(m, R, dH, b+124, b+128, b+136, dI)
	a = m.M
	switch gY + 1 {
	case 0:
		at = t
		au = u
		en = 216
		eo = S
		goto bD
	case 1:
		goto bE
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u == 0 {
		goto L
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dL {
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dM
	if dM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t == 0 {
		goto M
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto M
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bF:
	dQ = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[158])))
	bF = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[164])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bF, g0)
	a = m.M
	if ap == 0 {
		goto bG
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		v = ap
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR + 1
	v = ap
au:
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g5 = m.G27
	if g4 == g5 {
		goto bH
	}
	aq = v
	dY = -2147483647
	T = 0
	dZ = c0
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	ar = Fn7993(m, aq, dZ, dY)
	a = m.M
	if T == 0 {
		goto N
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto N
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	d4 = 215
	if ar == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[165])))
	d5 = 0
	U = m.Env.PyObject_VectorcallMethod(m, g7, b+96, int32(-2147483646), d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if as == d5 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aw:
	if U == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	V = m.Env.PyObject_VectorcallMethod(m, g9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto ax
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	if V == ed {
		goto O
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hb = m.Env.PyDict_SetItem(m, ha, U, V)
	a = m.M
	if hb == 0 {
		goto bK
	}
	bI = d4
	bJ = V
ay:
	at = ao
	au = an
	en = bI
	eo = bJ
bD:
	if au == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Q:
	if at == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	z = k
	A = e
	B = q
	C = R
	D = eo
	E = en
	goto c
az:
	R = J
	dH = 0
	dI = 0
	goto as
bL:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto aA
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	dD = 219
	if Q == 0 {
		w = i
		x = dD
		goto a
	}
	dE = 0
	gX = m.Env.PyObject_SetItem(m, d, e, Q)
	a = m.M
	if gX < dE {
		Y = dE
		Z = dD
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dF {
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dG
	if dG != 0 {
		goto f
	}
	bM = Q
	goto aq
q:
	dn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dn
	if dn != 0 {
		goto bN
	}
	z = k
	A = e
	B = q
	C = 0
	D = i
	E = 214
	goto c
aB:
	if dm == 0 {
		goto bL
	}
	goto q
r:
	di = 213
	s = m.Env.PyObject_RichCompare(m, e, al, int32(2))
	a = m.M
	if s == 0 {
		w = i
		x = di
		goto a
	}
	gB = m.G22
	if s == gB {
		goto aC
	}
	gC = m.G21
	if s == gC {
		goto aC
	}
	gD = m.G5
	if s != gD {
		goto bO
	}
aC:
	gE = m.G22
	bA = base.B2i32(s == gE)
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto aD
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	dl = 0
	if bA < dl {
		Y = dl
		Z = di
		goto e
	}
	dm = bA
	goto aB
bQ:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gx = m.G25
	if bz == gx {
		goto r
	}
	gy = m.G24
	if bz != gy {
		goto bR
	}
	if e == al {
		goto q
	}
	goto r
bw:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto aE
	}
	gu = m.G13
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dg, gv)
	a = m.M
	if gw != 0 {
		goto bS
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	w = dh
	x = 212
	goto a
am:
	gr = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[166])))
	gs = m.G5
	if al != gs {
		goto bQ
	}
	gt = m.G5
	if e != gt {
		goto r
	}
	goto q
aF:
	if dc == 0 {
		goto am
	}
	goto I
o:
	c8 = 211
	r = m.Env.PyObject_RichCompare(m, e, aj, int32(2))
	a = m.M
	if r == 0 {
		w = i
		x = c8
		goto a
	}
	gh = m.G22
	if r == gh {
		goto aG
	}
	gi = m.G21
	if r == gi {
		goto aG
	}
	gj = m.G5
	if r != gj {
		goto bT
	}
aG:
	gk = m.G22
	bw = base.B2i32(r == gk)
bU:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto aH
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	db = 0
	if bw < db {
		Y = db
		Z = c8
		goto e
	}
	dc = bw
	goto aF
bt:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		aS = o
		aT = p
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		aS = o
		aT = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aS = o
	aT = p
	goto n
bu:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G25
	if bv == gd {
		goto o
	}
	ge = m.G24
	if bv != ge {
		goto bV
	}
	if e == aj {
		goto I
	}
	goto o
bV:
	gf = m.G26
	if bv != gf {
		goto o
	}
	if e == aj {
		goto I
	}
	gg = m.Env.PyUnicode_Equal(m, e, aj)
	a = m.M
	dc = base.B2i32(gg != 0)
	goto aF
bT:
	gl = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = gl
	goto bU
aE:
	by = Fn8003(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	if by != 0 {
		y = by
		goto by
	}
	w = i
	x = 212
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bR:
	gz = m.G26
	if bz != gz {
		goto r
	}
	if e == al {
		goto q
	}
	gA = m.Env.PyUnicode_Equal(m, e, al)
	a = m.M
	dm = base.B2i32(gA != 0)
	goto aB
bO:
	gF = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bA = gF
	goto bP
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G9
	gH = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[166])))
	if do == gG {
		goto bW
	}
	gI = m.G33
	if do != gI {
		goto bX
	}
bW:
	gJ = Fn8158(m, d, dp)
	a = m.M
	f = gJ
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aM = 216
	if f == 0 {
		w = i
		x = aM
		goto a
	}
	gL = m.G5
	if f != gL {
		goto bZ
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq + 19817
	gM = m.G4
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, dq+122409, b+16)
	a = m.M
	w = i
	x = aM
	goto a
bX:
	gK = m.Env.PyObject_GetItem(m, d, dp)
	a = m.M
	f = gK
	goto bY
bZ:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = m.G9
	gQ = m.G1
	if dr == gP {
		goto b0
	}
	ds = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[162])))
	gR = m.G33
	if dr != gR {
		goto b1
	}
b0:
	dt = m.Env.PyDict_Size(m, f)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if du <= 1073741823 {
		goto b2
	}
	am = f
	bD = dt
	bE = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	if am == 0 {
		w = i
		x = aM
		goto a
	}
	R = am
	dH = bD
	dI = bE
	goto as
b1:
	if ds == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	J = m.Env.PyObject_VectorcallMethod(m, ds, b+96, int32(-2147483647), int32(0))
	a = m.M
	if J != 0 {
		goto b4
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	w = dw
	x = aM
	goto a
b2:
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = du + dv
	am = f
	bD = dt
	bE = dv
	goto aI
s:
	am = aN
	bD = 0
	bE = aO
	goto aI
b3:
	gU = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aN = gU
	aO = 0
	goto s
b4:
	dx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gS = m.G29
	if dx == gS {
		goto az
	}
	gT = m.G28
	if dx == gT {
		goto az
	}
	bB = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bC = 0
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		aN = bB
		aO = bC
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dz
	if dz != 0 {
		aN = bB
		aO = bC
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aN = bB
	aO = bC
	goto s
aJ:
	bI = 215
	bJ = S
	goto ay
O:
	bI = d4
	bJ = 0
	goto ay
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	Fn7968(m, u)
	a = m.M
	Fn7968(m, t)
	a = m.M
	ek = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[166])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	he = m.Env.PyObject_SetItem(m, d, hd, aP)
	a = m.M
	if ek <= he {
		goto b5
	}
	z = k
	A = e
	B = q
	C = ek
	D = 0
	E = 214
	goto c
bG:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto b6
	}
	g1 = m.G13
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dS, g2)
	a = m.M
	if g3 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	dT = Fn8003(m, bF)
	a = m.M
	if dT == 0 {
		goto aJ
	}
	v = dT
	goto au
bH:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dU + 1
b7:
	dV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dV + 1
b8:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aL
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	aq = bG
	dY = 2
	T = bH
	dZ = b + 96
	goto bI
bK:
	ee = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ee {
		goto aM
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ef
	if ef != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		t = ao
		u = an
		goto K
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		t = ao
		u = an
		goto K
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = ao
	u = an
	goto K
b5:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		goto f
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em == 0 {
		bM = aP
		goto aq
	}
	goto f
bz:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < et {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = et + 1
b9:
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	av = aQ
	ex = 2
	W = bK
	ey = b + 96
	goto bA
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, b, aT, db, ac, aU, av, aV, aw, aW, dc, dd, ax, aX, ay, aY int32
	var ad, de, df, dg, dh, di, aZ, az, aA, a0, dj, a1, a2, aB, B, C int32
	var dk, dl, dm, dn, a3, f, c, ae, d, af, a4, do, dp, a5, dq, dr int32
	var ds, e, ag, dt, a6, du, dv, dw, a7, dx, dy, a8, dz, a9, ba, bb int32
	var bc, u, bd, be, dA, dB, aC, aD, bf, bg, dC, ah, ai, N, aE, aF int32
	var D, bh, bi, bj, bk, aj, r, s, dD, t, bl, bm, h, bn, bo, bp int32
	var dE, dF, i, bq, br, bs, bt, dG, dH, dI, dJ, bu, bv, bw, bx, by int32
	var bz, dK, dL, v, bA, dM, dN, aG, bB, bC, bD, bE, j, bF, bG, dO int32
	var aH, dP, dQ, bH, bI, bJ, bK, dR, bL, dS, bM, dT, dU, w, bN, dV int32
	var dW, bO, bP, bQ, bR, bS, bT, aI, E, bU, dX, dY, O, bV, bW, bX int32
	var bY, aJ, dZ, d0, F, bZ, b0, b1, b2, d1, aK, b3, b4, b5, d2, d3 int32
	var aL, g, b6, b7, d4, b8, d5, b9, d6, d7, x, ca, d8, d9, y, cb int32
	var cc, cd, ea, ce, eb, ec, cf, z, cg, ch, ci, ed, ee, G, cj, ck int32
	var cl, ef, eg, eh, cm, cn, ak, co, cp, cq, cr, cs, aM, aN, aO, aP int32
	var aQ, aR, ct, al, cu, cv, cw, cx, cy, P, cz, cA, cB, cC, am, aS int32
	var H, I, A, J, K, L, cD, cE, cF, cG, an, cH, cI, cJ, cK, cL int32
	var k, l, n, o, p, q, ao, cM, cN, ap, cO, cP, cQ, cR, Q, R int32
	var S, T, U, cS, V, W, X, Y, Z, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, aq, c1, c2, ar, c3, c4, aa, as, ei, ej, ek, at, c5, c6, au int32
	var c7, c8, c9, ab int32
	var el int64
	_, _, _ = dg, dw, ek
	da = m.G0
	b = da - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aT = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	el = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	if l3 == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto A
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto B
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 76547
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 27185
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, ad+122245, b+16)
	a = m.M
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	c9 = m.G1
	Fn8000(m, c9+76507, 1876, c9+3548)
	a = m.M
	ab = 0
e:
	m.G0 = b + 112
	return ab
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c6
	if c6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 76547
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 27185
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, as+122245, b+48)
	a = m.M
	goto c
ag:
	aa = B + 2
	goto b
ah:
	aa = B + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	d = m.Env.PyList_New(m, ae)
	a = m.M
	if d != 0 {
		goto ai
	}
	af = 0
	Q = af
	R = af
	S = af
	T = af
	U = 1885
g:
	cS = m.G1
	Fn8000(m, cS+76507, U, cS+3548)
	a = m.M
	V = Q
	W = R
	X = S
	Y = T
	Z = ae
aj:
	if W == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		ab = Z
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		ab = Z
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		ab = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ab = Z
	goto e
C:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		aB = l2
		goto ak
	}
	az = l2
	aA = b + 80 + l2<<2
	a0 = aZ
al:
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dj == 0 {
		aa = az
		goto b
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		az = a1
		aA = aA + 4
		a0 = a2
		goto al
	}
	aB = a1
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aB
	C = b + 80 + aB<<2
am:
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if dk == 0 {
		aa = B
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dl != 0 {
		goto an
	}
	aa = B + 1
	goto b
ad:
	dh = m.G1
	di = Fn8137(m, l3, aU, b+88, b+80, l2, ac, dh+76547)
	a = m.M
	if di < 0 {
		goto c
	}
	goto C
A:
	if l2 != 2 {
		goto af
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto f
B:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	dc = m.G1
	dd = Fn8137(m, l3, aU, b+88, b+80, l2, ac, dc+76547)
	a = m.M
	if dd < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	goto B
an:
	dm = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dm == 0 {
		goto ag
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dn == 0 {
		goto ah
	}
	a3 = B + 4
	if a3 != 2 {
		B = a3
		C = C + 16
		goto am
	}
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G9
	dp = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[167])))
	if a4 == do {
		goto as
	}
	dq = m.G33
	if a4 != dq {
		goto at
	}
as:
	dr = Fn8158(m, f, a5)
	a = m.M
	e = dr
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	ag = 0
	if e == ag {
		am = ag
		goto q
	}
	dt = m.G5
	if e != dt {
		goto av
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 19817
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, a6+122409, b)
	a = m.M
	am = ag
q:
	aS = 0
	H = aS
	I = aS
	A = d
	J = aS
	K = am
	L = 1887
h:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if J == 0 {
		goto aw
	}
	cF = H
	cG = I
	an = J
	cH = K
	cI = L
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	k = cF
	l = cG
	n = cH
	o = 0
	p = 0
	q = cI
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if k == 0 {
		Q = l
		R = n
		S = o
		T = p
		U = q
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		Q = l
		R = n
		S = o
		T = p
		U = q
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		Q = l
		R = n
		S = o
		T = p
		U = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = l
	R = n
	S = o
	T = p
	U = q
	goto g
at:
	ds = m.Env.PyObject_GetItem(m, f, a5)
	a = m.M
	e = ds
	goto au
aw:
	cL = 0
	k = H
	l = I
	n = K
	o = cL
	p = cL
	q = L
	goto a
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = m.G9
	dy = m.G1
	if a7 == dx {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[162])))
	dz = m.G33
	if a7 != dz {
		goto az
	}
ay:
	a9 = m.Env.PyDict_Size(m, e)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba <= 1073741823 {
		goto aA
	}
	N = e
	aE = a9
	aF = 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	if N == 0 {
		am = ag
		goto q
	}
	D = N
	bh = aE
	bi = aF
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	r = aj
	s = aj
t:
	dD = Fn8157(m, D, bh, b+108, b+100, b+104, bi)
	a = m.M
	switch dD + 1 {
	case 0:
		aO = r
		aP = s
		aQ = 1887
		goto H
	case 1:
		goto aC
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	i = m.Env.PyObject_VectorcallMethod(m, dF, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = 1888
	if i == bs {
		aN = bt
		goto w
	}
	dG = m.G22
	if i == dG {
		goto J
	}
	dH = m.G21
	if i == dH {
		goto J
	}
	dI = m.G5
	if i != dI {
		goto aE
	}
J:
	dJ = m.G22
	bv = base.B2i32(i == dJ)
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	if bv == by {
		r = t
		s = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aG:
	dK = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dL = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[169])))
	if v == 0 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bA + 1
aH:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[170])))
	aG = m.Env.PyObject_VectorcallMethod(m, dN, b+88, int32(-2147483646), v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if aG == 0 {
		goto x
	}
	j = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if j == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bF + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bG + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dO <= aH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH + 1
	dP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+aH<<2))) = j
	r = t
	s = h
	goto t
N:
	D = u
	bh = 0
	bi = bc
	goto aB
az:
	if a8 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bc = 0
	u = m.Env.PyObject_VectorcallMethod(m, a8, b+88, int32(-2147483647), bc)
	a = m.M
	if u != 0 {
		goto aM
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	am = bd
	goto q
aA:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + bb
	N = e
	aE = a9
	aF = bb
	goto F
i:
	N = ah
	aE = ai
	aF = 0
	goto F
aL:
	dC = m.Env.PyObject_GetIter(m, e)
	a = m.M
	ah = dC
	ai = 0
	goto i
aM:
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dA = m.G29
	if be == dA {
		goto N
	}
	dB = m.G28
	if be == dB {
		goto N
	}
	aC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	aD = 0
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		ah = aC
		ai = aD
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		ah = aC
		ai = aD
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ah = aC
	ai = aD
	goto i
O:
	cA = 0
	if P == cA {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cC
	if cC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	H = cy
	I = 0
	A = d
	J = D
	K = cA
	L = cz
	goto h
P:
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	cy = ct
	P = cv
	cz = cu
	goto O
H:
	aR = 0
	if aP == aR {
		cy = aR
		P = aO
		cz = aQ
		goto O
	}
	ct = aR
	al = aP
	cu = aQ
	cv = aO
	goto P
w:
	aO = t
	aP = h
	aQ = aN
	goto H
x:
	aN = 1886
	goto w
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	Fn7968(m, s)
	a = m.M
	Fn7968(m, r)
	a = m.M
	dR = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[171])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bM == 0 {
		goto aN
	}
	dT = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	w = dT
aO:
	if w != 0 {
		goto aP
	}
	cq = 1890
aQ:
	cr = 0
	cs = cq
aR:
	aM = 0
	k = cr
	l = aM
	n = d
	o = aM
	p = aM
	q = cs
	goto a
aE:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bu < 0 {
		aN = bt
		goto w
	}
	bv = bu
	goto aF
aK:
	dQ = m.Env.PyList_Append(m, d, j)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if dQ == 0 {
		r = t
		s = h
		goto t
	}
	ct = j
	al = h
	cu = 1885
	cv = t
	goto P
aN:
	dU = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	w = dU
	goto aO
aP:
	bN = 0
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[172])))
	bO = Fn8163(m, w, dW)
	a = m.M
	if !(bN <= bO) {
		bP = 0
		H = bP
		I = bN
		A = w
		J = bP
		K = d
		L = 1890
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if bO == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
aT:
	aI = 0
	E = m.Env.PyList_New(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if E == aI {
		cp = aI
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	bU = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	O = m.Env.PyObject_VectorcallMethod(m, dY, b+88, int32(-2147483645), int32(0))
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if O == aJ {
		cp = aJ
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	F = m.Env.PyObject_VectorcallMethod(m, d0, b+88, int32(-2147483646), int32(0))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if F != 0 {
		goto aU
	}
	cq = 1891
	goto aQ
U:
	cF = cp
	cG = 0
	an = c
	cH = d
	cI = 1891
	goto ax
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, d3, b+88, int32(-2147483646), aL)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if g != 0 {
		goto aW
	}
	cr = aL
	cs = 1892
	goto aR
aU:
	d1 = m.Env.PyList_Extend(m, d, F)
	a = m.M
	if d1 == -1 {
		aK = 0
		H = aK
		I = aK
		A = F
		J = aK
		K = d
		L = 1891
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto j
aW:
	d4 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[174])))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b9 == 0 {
		goto aX
	}
	d6 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	x = d6
aY:
	if x != 0 {
		goto aZ
	}
	ca = 0
	k = aL
	l = g
	n = d
	o = ca
	p = ca
	q = 1893
	goto a
aX:
	d7 = m.Env.PyObject_GetAttr(m, f, b8)
	a = m.M
	x = d7
	goto aY
aZ:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[177])))
	y = Fn8036(m, x, d9)
	a = m.M
	if y == 0 {
		cb = 0
		H = cb
		I = g
		A = x
		J = cb
		K = d
		L = 1893
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	ea = m.G5
	if y != ea {
		goto a0
	}
	ak = 0
z:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = co + 1
a1:
	V = g
	W = d
	X = y
	Y = ak
	Z = g
	goto aj
a0:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cf = 0
	z = m.Env.PyObject_VectorcallMethod(m, ec, b+88, int32(-2147483646), cf)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if z == 0 {
		k = cf
		l = g
		n = d
		o = y
		p = 0
		q = 1895
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	G = m.Env.PyObject_VectorcallMethod(m, ee, b+88, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ac
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cl = 1896
	if G == 0 {
		k = 0
		l = g
		n = d
		o = y
		p = z
		q = cl
		goto a
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[180])))
	eh = m.Env.PyObject_SetItem(m, z, eg, G)
	a = m.M
	if eh < 0 {
		k = G
		l = g
		n = d
		o = y
		p = z
		q = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cm {
		ak = z
		goto z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cn
	if cn != 0 {
		ak = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ak = z
	goto z
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gc, b, gd, bx, by, co, ge, gf, X, aZ, gg, gh, gi, a0, cp int32
	var r, bz, cq, gj, gk, ai, bA, a1, gl, gm, gn, cr, cs, ct, gp, gq int32
	var U, V, bB, gr, cu, bC, a2, cv, e, cw, cx, cy, g, cz, cA, h int32
	var cB, gs, cC, gt, gu, gv, cD, gw, gx, cE, gy, cF, cG, cH, cI, Y int32
	var cJ, cK, cL, gz, gA, bD, bE, cM, cN, gB, a3, a4, ap, bF, bG, j int32
	var cO, cP, cQ, aj, s, t, p, l, k, Z, gC, f, cR, cS, cT, n int32
	var cU, cV, cW, gD, bH, gE, aq, cX, cY, gF, gG, gH, cZ, bI, ar, gI int32
	var gJ, c0, gK, c1, bJ, c, c2, c3, c4, c5, c6, gL, gM, gN, gO, c7 int32
	var c8, c9, da, gP, db, gQ, dc, gR, gS, ak, dd, de, gT, gU, al, as int32
	var df, dg, bK, bL, dh, di, aa, a5, a6, a7, gV, a8, dj, dk, dl, dm int32
	var dn, do, am, d, dp, dq, dr, gW, ds, gX, dt, gY, gZ, u, du, dv int32
	var g0, g1, q, dw, bM, dx, dy, dz, g2, g3, g4, dA, dB, dC, g5, bN int32
	var a9, dD, i, dE, dF, dG, g6, g7, ba, dH, bO, dI, o, g8, at, g9 int32
	var ha, bP, hb, hc, hd, dJ, R, he, hf, hg, hh, hi, bQ, dK, dL, dM int32
	var hj, au, dN, dO, av, aw, hk, hl, y, bR, hm, dP, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, ax, dQ, W, hy, hz, v, bS, hA, dR int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, ay, hM, dS, hN, dT int32
	var hO, hP, w, dU, hQ, hR, hS, hT, dV, dW, dX, dY, dZ, hU, bb, hV int32
	var d0, hW, hX, z, d1, d2, bc, d3, hY, hZ, d4, d5, h0, d6, h1, h2 int32
	var az, bd, h3, d7, h4, d8, h5, h6, be, x, d9, bf, ea, h7, h8, eb int32
	var ec, ed, ee, bg, ef, eg, an, ab, bT, h9, eh, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, bh, S, bU, im, in, io, ei, ip, iq, ej int32
	var ek, el, em, en, ao, eo, ep, eq, er, es, ir, is, aA, aB, et, eu int32
	var bV, bW, ev, ew, ac, bi, bj, aC, aD, ex, ey, ez, eA, eB, aE, eC int32
	var eD, ad, bX, it, eE, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var bk, T, bY, iF, iG, iH, eF, iI, iJ, eG, eH, eI, eJ, eK, aF, eL int32
	var eM, eN, eO, iK, iL, iM, bZ, b0, eP, eQ, eR, eS, eT, b1, eU, aG int32
	var aH, eV, eW, eX, eY, aI, eZ, e0, e1, e2, e3, e4, e5, b2, b3, b4 int32
	var A, B, e6, e7, e8, e9, b5, b6, fa, b7, b8, b9, fb, fc, fd, fe int32
	var ff, fg, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, fu, fv, aJ, aK, aL, aM, aN int32
	var aO, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, cm, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, ae, af, ag, ah, bu, fG, fH, bv, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, bw, f9, ga, gb, aY int32
	var iN int64
	_, _, _ = gi, gn, gv
	cn = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	gd = m.G1
	iN = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iN
	if l3 == cn {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto c
	}
	if bx == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1 + 16979
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 122704
	gl = m.G10
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, a1+122245, b+16)
	a = m.M
c:
	gb = m.G1
	Fn9291(m, gb+16950, 209, gb+1402)
	a = m.M
	aY = 0
f:
	m.G0 = b + 112
	return aY
T:
	if aT == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	if aV == 0 {
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	if aU == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if aQ == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	if aP == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aS == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if aW == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bw == 0 {
		aY = aR
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f9 {
		aY = aR
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ga
	if ga != 0 {
		aY = aR
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aY = aR
	goto f
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto x
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	fS = m.G1
	Fn9291(m, fS+16950, bq, fS+1402)
	a = m.M
	aP = bl
	aQ = bm
	aR = 0
	aS = bn
	aT = bo
	aU = bp
	aV = br
	aW = bs
	aX = bt
	goto T
U:
	cm = 0
	bl = fw
	bm = fx
	bn = fy
	bo = fz
	bp = fA
	bq = fB
	br = fC
	bs = fD
	bt = fE
	ae = fF
	af = cm
	ag = cm
	ah = cm
	goto g
e:
	aO = 0
	fw = aO
	fx = aJ
	fy = aO
	fz = aK
	fA = aL
	fB = aM
	fC = aN
	fD = aO
	fE = aO
	fF = aO
	goto U
aO:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[182])))
	U = Fn9283(m, ai, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if U != 0 {
		goto aP
	}
	V = 0
	cb = V
	cc = V
	cd = ai
	ce = V
	cf = ct
	cg = V
	ch = 210
	ci = V
	cj = V
	ck = V
	cl = V
V:
	fh = cb
	fi = cc
	fj = cd
	fk = ce
	fl = cf
	fm = cg
	fn = ch
	fo = ci
	fp = cj
	fq = ck
	fr = cl
	fs = 0
aQ:
	ft = 0
	C = fh
	D = fi
	E = fj
	F = fk
	G = fl
	H = fm
	I = fn
	J = fo
	K = fp
	L = fq
	N = fr
	O = fs
	P = ft
	Q = ft
b:
	fu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fu {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fv
	if fv != 0 {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = C
	bm = D
	bn = F
	bo = G
	bp = H
	bq = I
	br = J
	bs = K
	bt = L
	ae = N
	af = O
	ag = P
	ah = Q
	goto g
aR:
	if X == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto c
z:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	cq = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[183])))
	ai = Fn9282(m, gk, b+80, 1)
	a = m.M
	if ai != 0 {
		goto aO
	}
	bA = 0
	aJ = bA
	aK = bz
	aL = bA
	aM = 210
	aN = bA
	goto e
R:
	if l2 != 1 {
		goto aN
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	r = a0
	goto z
S:
	ge = m.G1
	gf = Fn9411(m, l3, l1+l2<<2, b+80, b+68, l2, bx, ge+16979)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gf < 0 {
		goto aR
	}
	if l2 != 0 {
		r = X
		goto z
	}
	if X != 0 {
		r = X
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 16979
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 122704
	gg = m.G10
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aZ+122245, b+48)
	a = m.M
	goto c
aM:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = co + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	goto S
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gr != 0 {
		bC = bB
		a2 = 0
		goto W
	}
	if bB <= 1073741823 {
		goto aU
	}
	e = U
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aV
	}
	cz = 0
	aJ = cz
	aK = e
	aL = cw
	aM = 212
	aN = cz
	goto e
W:
	if 1073741823 < bC {
		e = a2
		goto A
	}
	cv = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		e = a2
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = a2
	goto A
aU:
	cu = bB + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	bC = cu
	a2 = U
	goto W
aV:
	cA = 0
	h = m.Env.PyList_New(m, cA)
	a = m.M
	if h == 0 {
		aJ = cA
		aK = e
		aL = 0
		aM = 213
		aN = g
		goto e
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gs = m.G5
	if r != gs {
		goto aW
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 19817
	gt = m.G4
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, cC+122409, b)
	a = m.M
	cK = cB
aX:
	aJ = cK
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
Y:
	cQ = b + 76
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	s = aj
	t = aj
	p = aj
	l = aj
	k = aj
h:
	Z = 0
	gC = Fn9443(m, j, cO, b+108, b+104, b+100, cP)
	a = m.M
	switch gC + 1 {
	case 0:
		C = s
		D = t
		E = j
		F = p
		G = e
		H = h
		I = 214
		J = g
		K = l
		L = k
		N = Z
		O = Z
		P = Z
		Q = Z
		goto b
	case 1:
		goto aY
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == cT {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cW = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[184])))
	bH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[185])))
	gE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bH, gE)
	a = m.M
	if aq == 0 {
		goto aZ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = aq
a1:
	gI = m.Env.PyObject_GetOptionalAttr(m, n, ar, b+80)
	a = m.M
	if gI != 0 {
		goto a2
	}
	gJ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < c0 {
		goto a3
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = c0 + 1
a3:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	c = c1
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Z:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	if p == c4 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gL = m.G22
	if c == gL {
		goto aa
	}
	gM = m.G21
	if c == gM {
		goto aa
	}
	gN = m.G5
	if c != gN {
		goto a5
	}
aa:
	gO = m.G22
	c9 = base.B2i32(c == gO)
a6:
	if c9 == 0 {
		s = n
		t = f
		p = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a7:
	gP = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[186])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dc == 0 {
		goto a8
	}
	gR = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	ak = gR
a9:
	dd = 217
	if ak != 0 {
		goto ba
	}
	de = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = dd
	J = g
	K = l
	L = k
	N = Z
	O = de
	P = de
	Q = e
	goto b
ab:
	j = Y
	cO = 0
	cP = cI
	goto Y
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if ap != 0 {
		j = ap
		cO = bF
		cP = bG
		goto Y
	}
	aJ = 0
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
i:
	ap = a3
	bF = a4
	bG = 0
	goto E
bb:
	gB = m.Env.PyObject_GetIter(m, r)
	a = m.M
	a3 = gB
	a4 = 0
	goto i
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gz = m.G29
	if cL == gz {
		goto ab
	}
	gA = m.G28
	if cL == gA {
		goto ab
	}
	bD = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bE = 0
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		a3 = bD
		a4 = bE
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		a3 = bD
		a4 = bE
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	a3 = bD
	a4 = bE
	goto i
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gw = m.G9
	gx = m.G1
	if cD == gw {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[187])))
	gy = m.G33
	if cD != gy {
		goto be
	}
bd:
	cF = m.Env.PyDict_Size(m, r)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if cG <= 1073741823 {
		goto bf
	}
	ap = r
	bF = cF
	bG = 1
	goto E
be:
	if cE == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	cI = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cE, b+80, int32(-2147483647), cI)
	a = m.M
	if Y != 0 {
		goto bc
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = cJ
	goto aX
bf:
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + cH
	ap = r
	bF = cF
	bG = cH
	goto E
F:
	cb = n
	cc = f
	cd = j
	ce = p
	cf = e
	cg = h
	ch = 215
	ci = g
	cj = l
	ck = k
	cl = ca
	goto V
ac:
	fg = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = fb
	J = g
	K = fc
	L = fd
	N = fe
	O = fg
	P = fg
	Q = ff
	goto b
G:
	fb = b7
	fc = b8
	fd = b9
	fe = 0
	ff = am
	goto ac
H:
	b7 = 218
	b8 = d
	b9 = k
	goto G
I:
	fa = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = b5
	J = g
	K = d
	L = i
	N = fa
	O = fa
	P = b6
	Q = am
	goto b
ad:
	e9 = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e6
	J = g
	K = d
	L = i
	N = e7
	O = e9
	P = e8
	Q = e9
	goto b
a:
	cb = n
	cc = f
	cd = j
	ce = c
	cf = e
	cg = h
	ch = A
	ci = g
	cj = d
	ck = i
	cl = B
	goto V
J:
	fb = b2
	fc = d
	fd = i
	fe = b3
	ff = b4
	goto ac
ae:
	b2 = 221
	b3 = av
	b4 = y
	goto J
af:
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e2
	J = g
	K = d
	L = i
	N = e3
	O = e4
	P = 0
	Q = e5
	goto b
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	it = m.G26
	if bX != it {
		goto bg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		T = d
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eE + 1
	T = d
ah:
	bY = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eH = 25
	eI = 31
	eJ = 2
	eK = 7
	aF = Fn9430(m, b+80, 5, iI+iJ+106, eG<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eG)>>(uint(eJ)%32))&eK|(eF<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eF)>>(uint(eJ)%32))&eK))
	a = m.M
	if aF != 0 {
		goto bh
	}
	e2 = 221
	e3 = av
	e4 = T
	e5 = y
	goto af
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G26
	if bT != h9 {
		goto bi
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		S = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
	S = d
aj:
	bU = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = im
	in = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = in
	io = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	ip = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ek = 25
	el = 31
	em = 2
	en = 7
	ao = Fn9430(m, b+80, 5, ip+iq+66, ej<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ej)>>(uint(em)%32))&en|(ei<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ei)>>(uint(em)%32))&en))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		e2 = W
		e3 = v
		e4 = S
		e5 = am
		goto af
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto al
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	ir = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = m.G27
	if ir == is {
		goto bj
	}
	ac = v
	bi = -2147483647
	bj = cQ
	aC = eq
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	aD = Fn9290(m, ac, bj, bi)
	a = m.M
	Fn9267(m, aC)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
an:
	if aD == 0 {
		A = W
		B = ez
		goto a
	}
	aE = 0
	Fn9326(m, aD, aE, aE)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		A = W
		B = aE
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		A = W
		B = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	A = W
	B = aE
	goto a
d:
	b7 = an
	b8 = d
	b9 = i
	goto G
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	bg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bg != 0 {
		goto bk
	}
	fw = s
	fx = t
	fy = p
	fz = e
	fA = h
	fB = 231
	fC = g
	fD = l
	fE = k
	fF = 0
	goto U
aZ:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ap
	}
	gF = m.G13
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, cY, gG)
	a = m.M
	if gH != 0 {
		goto bl
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	ca = cZ
	goto F
ap:
	bI = Fn9294(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI == 0 {
		ca = Z
		goto F
	}
	ar = bI
	goto a1
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if bJ == 0 {
		ca = Z
		goto F
	}
	c = bJ
	goto a4
a8:
	gS = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	ak = gS
	goto a9
bm:
	fh = n
	fi = f
	fj = j
	fk = c
	fl = e
	fm = h
	fn = 216
	fo = g
	fp = l
	fq = k
	fr = 0
	fs = c7
	goto aQ
a5:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c8 < c7 {
		goto bm
	}
	c9 = c8
	goto a6
ba:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = m.G27
	if gT == gU {
		goto bn
	}
	aa = e
	a5 = 0
	a6 = b + 84
	a7 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	gV = Fn9290(m, aa, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gV
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 == 0 {
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d != 0 {
		goto bo
	}
	b7 = dd
	b8 = l
	b9 = k
	goto G
bn:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bq:
	bK = 2
	bL = b + 80
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = as
	a5 = al
	a6 = bL
	a7 = bK
	goto L
bo:
	if l == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	gW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[192])))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dt == dr {
		goto br
	}
	gY = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	u = gY
bs:
	if u == 0 {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bt:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	q = m.Env.PyObject_VectorcallMethod(m, g1, b+80, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto O
	}
	bM = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		dy = bM
		goto bu
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if q == 0 {
		goto H
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g3 = m.G28
	if g2 != g3 {
		goto as
	}
	g4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if g4 == 0 {
		goto as
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if dA <= 1073741823 {
		goto bv
	}
	i = q
P:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	if k == dE {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g6 == 0 {
		goto bw
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g7)))
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dH {
		o = ba
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dH + 1
	o = ba
at:
	g8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[194])))
	g9 = m.G5
	if at != g9 {
		goto bx
	}
	ha = m.G5
	if o != ha {
		goto j
	}
	au = 1
k:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	if au == 0 {
		goto by
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = 220
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[195])))
	y = Fn9284(m, hl)
	a = m.M
	if y == av {
		A = aw
		B = av
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hm = m.G26
	if bR != hm {
		goto bz
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	ad = f
	goto ag
br:
	gZ = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	u = gZ
	goto bs
av:
	if 1073741823 < bN {
		i = a9
		goto P
	}
	dD = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		i = a9
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = a9
	goto P
as:
	dC = m.Env.PySequence_List(m, q)
	a = m.M
	if dC == 0 {
		goto H
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	bN = g5
	a9 = dC
	goto av
bv:
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	bN = dB
	a9 = q
	goto av
bB:
	hj = m.Env.PyUnicode_Equal(m, o, at)
	a = m.M
	au = base.B2i32(hj != 0)
	goto k
j:
	dJ = 219
	R = m.Env.PyObject_RichCompare(m, o, at, int32(2))
	a = m.M
	if R == 0 {
		b5 = dJ
		b6 = o
		goto I
	}
	he = m.G22
	if R == he {
		goto aw
	}
	hf = m.G21
	if R == hf {
		goto aw
	}
	hg = m.G5
	if R != hg {
		goto bC
	}
aw:
	hh = m.G22
	bQ = base.B2i32(R == hh)
bD:
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	dM = 0
	if dM <= bQ {
		au = bQ
		goto k
	}
	e6 = dJ
	e7 = dM
	e8 = o
	goto ad
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hb = m.G25
	if bP == hb {
		goto j
	}
	hc = m.G24
	if bP != hc {
		goto bE
	}
	if o != at {
		goto j
	}
	au = 1
	goto k
bF:
	A = 219
	B = bO
	goto a
bw:
	bO = 0
	dI = Fn9417(m, i, bO)
	a = m.M
	if dI == bO {
		goto bF
	}
	o = dI
	goto at
bE:
	hd = m.G26
	if bP != hd {
		goto j
	}
	if o != at {
		goto bB
	}
	au = 1
	goto k
bC:
	hi = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	bQ = hi
	goto bD
by:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dQ == 2 {
		goto bG
	}
	if dQ != -1 {
		goto bH
	}
	an = 224
	goto d
bz:
	hn = m.G24
	if bR != hn {
		goto bI
	}
	ho = m.G24
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	hq = m.T0[hp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ax = hq
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	if ax != 0 {
		ad = ax
		goto ag
	}
	goto ae
bI:
	hr = m.G25
	if bR == hr {
		hs = m.G25
		ht = *(*int32)(unsafe.Add(a, uint32(hs)+44))
		hu = m.T0[ht].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ax = hu
		goto ay
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[196])))
	hx = m.Env.PyObject_Format(m, f, hw)
	a = m.M
	ax = hx
	goto ay
bG:
	hM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[197])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dT == 0 {
		goto bJ
	}
	hO = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	w = hO
bK:
	dU = 227
	if w == 0 {
		an = dU
		goto d
	}
	hQ = m.G22
	if w == hQ {
		goto az
	}
	hR = m.G21
	if w == hR {
		goto az
	}
	hS = m.G5
	if w != hS {
		goto bL
	}
az:
	hT = m.G22
	dX = base.B2i32(w == hT)
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto aA
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dZ
	if dZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dX == 0 {
		goto bN
	}
	hV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[186])))
	if bb == 0 {
		goto bO
	}
	hW = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	z = hW
bP:
	d1 = 228
	if z == 0 {
		an = d1
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d2 <= bc {
		goto aB
	}
	if bc <= d2>>1 {
		goto aB
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hY+bc<<2))) = z
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bS:
	s = n
	t = f
	p = c
	l = d
	k = i
	goto h
bH:
	W = 225
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[195])))
	v = Fn9284(m, hz)
	a = m.M
	if v == 0 {
		an = W
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hA = m.G26
	if bS != hA {
		goto bT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dR + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ab = f
	goto ai
bT:
	hB = m.G24
	if bS != hB {
		goto bV
	}
	hC = m.G24
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
	hE = m.T0[hD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ay = hE
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ay != 0 {
		ab = ay
		goto ai
	}
	b2 = W
	b3 = v
	b4 = am
	goto J
bV:
	hF = m.G25
	if bS == hF {
		hG = m.G25
		hH = *(*int32)(unsafe.Add(a, uint32(hG)+44))
		hI = m.T0[hH].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ay = hI
		goto aC
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[196])))
	hL = m.Env.PyObject_Format(m, f, hK)
	a = m.M
	ay = hL
	goto aC
bJ:
	hP = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	w = hP
	goto bK
bL:
	dV = 0
	dW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dW < dV {
		e6 = dU
		e7 = dV
		e8 = w
		goto ad
	}
	dX = dW
	goto bM
bN:
	h0 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[198])))
	if bb == 0 {
		goto bW
	}
	h1 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	az = h1
bX:
	bd = 230
	if az == 0 {
		an = bd
		goto d
	}
	h3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[186])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if d8 == 0 {
		goto bY
	}
	h5 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	be = h5
bZ:
	if be == 0 {
		b5 = bd
		b6 = az
		goto I
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x != 0 {
		goto b0
	}
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = bd
	J = g
	K = d
	L = i
	N = be
	O = 0
	P = az
	Q = am
	goto b
bO:
	hX = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	z = hX
	goto bP
aB:
	hZ = m.Env.PyList_Append(m, g, z)
	a = m.M
	if hZ == -1 {
		b5 = d1
		b6 = z
		goto I
	}
	goto bR
bW:
	h2 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	az = h2
	goto bX
bY:
	h6 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	be = h6
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d9 <= bf {
		goto aD
	}
	if bf <= d9>>1 {
		goto aD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ea + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bf<<2))) = x
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto aE
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto bS
aD:
	h8 = m.Env.PyList_Append(m, h, x)
	a = m.M
	if h8 == -1 {
		an = bd
		goto d
	}
	goto b2
bk:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ef + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = g
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eg + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = h
	aP = s
	aQ = t
	aR = bg
	aS = p
	aT = e
	aU = h
	aV = g
	aW = l
	aX = k
	goto T
bi:
	ia = m.G24
	if bT != ia {
		goto b5
	}
	ib = m.G24
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bh = id
aF:
	if bh == 0 {
		b2 = W
		b3 = v
		b4 = am
		goto J
	}
	S = bh
	goto aj
b5:
	ie = m.G25
	if bT == ie {
		ig = m.G25
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bh = ii
		goto aF
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[196])))
	il = m.Env.PyObject_Format(m, d, ik)
	a = m.M
	bh = il
	goto aF
bj:
	aA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = et + 1
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
b7:
	bV = 2
	bW = b + 72
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = aA
	bi = bV
	bj = bW
	aC = aB
	goto K
bg:
	iu = m.G24
	if bX != iu {
		goto b8
	}
	iv = m.G24
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
	ix = m.T0[iw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bk = ix
aG:
	if bk == 0 {
		goto ae
	}
	T = bk
	goto ah
b8:
	iy = m.G25
	if bX == iy {
		iz = m.G25
		iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
		iB = m.T0[iA].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bk = iB
		goto aG
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[196])))
	iE = m.Env.PyObject_Format(m, d, iD)
	a = m.M
	bk = iE
	goto aG
bh:
	eL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	iK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iL = m.G27
	if iK == iL {
		goto b9
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = -2147483647
	b1 = iM
	eU = cQ
	aG = y
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aH = Fn9290(m, aG, eU, eT)
	a = m.M
	Fn9267(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	aI = 0
	if aH == aI {
		A = aw
		B = aI
		goto a
	}
	eZ = 0
	Fn9326(m, aH, eZ, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e0 {
		A = aw
		B = aI
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e1
	if e1 != 0 {
		A = aw
		B = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	A = aw
	B = aI
	goto a
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eP {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eP + 1
cb:
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eQ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eQ + 1
cc:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	eT = 2
	b1 = b0
	eU = b + 72
	aG = bZ
	goto ca
}
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fC, b, fD, bm, bn, bZ, bo, fE, fF, K, aP, fG, fH, fI, aQ int32
	var b0, d, aR, fJ, bp, fK, fL, fM, b1, fN, aS, fO, fP, fQ, b2, b3 int32
	var fR, k, b4, fS, fT, fU, fV, b5, b6, b7, b8, b9, ca, cb, cc, fW int32
	var fX, fY, fZ, cd, f0, f1, l, ce, bq, f2, f3, cf, cg, al, L, ch int32
	var ci, c, cj, f4, ck, f5, cl, f6, f7, f, aT, aU, f8, cm, f9, ga int32
	var gb, cn, gc, gd, co, ge, gf, cp, cq, br, N, cr, cs, gg, gh, bs int32
	var bt, ct, cu, gi, F, T, cv, gj, cw, gk, cx, gl, gm, g, G, aV int32
	var gn, cy, gp, gq, gr, cz, gs, gt, cA, gu, gv, cB, cC, bu, O, cD int32
	var cE, gw, gx, bv, bw, cF, cG, gy, H, U, B, cH, cI, cJ, aW, q int32
	var r, gz, gA, V, cK, cL, am, cM, cN, bx, cO, gB, by, gC, an, cP int32
	var cQ, gD, gE, gF, bz, cR, cS, I, gG, gH, aX, aY, cT, cU, cV, cW int32
	var ao, cX, W, cY, cZ, s, c0, c1, c2, c3, c4, gI, gJ, gK, gL, c5 int32
	var c6, c7, c8, gM, X, Y, c9, da, ap, db, dc, C, dd, de, df, aZ int32
	var n, o, gN, gO, Z, dg, dh, di, aa, dj, dk, dl, gP, bA, gQ, aq int32
	var dm, dn, gR, gS, gT, bB, ar, a0, do, dp, dq, dr, ds, gU, bC, gV int32
	var as, dt, du, gW, gX, gY, bD, J, gZ, g0, a1, a2, dv, dw, dx, dy int32
	var at, dz, ab, dA, dB, t, dC, dD, dE, dF, dG, g1, g2, g3, g4, dH int32
	var dI, dJ, dK, g5, dL, dM, dN, dO, dP, au, av, g6, g7, D, a3, g8 int32
	var dQ, g9, dR, ha, hb, P, dS, hc, dT, hd, dU, he, hf, Q, hg, hh int32
	var a4, bE, dV, dW, dX, dY, a5, aw, dZ, d0, hi, R, d1, e, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, hj, hk, ed, ee, ax, ef, hl int32
	var bF, a6, eg, hm, eh, bG, ei, ej, ay, hn, ho, hp, hq, bH, ek, el int32
	var em, hr, hs, ht, az, en, a7, eo, bI, ep, bJ, eq, er, es, aA, aB int32
	var aC, et, eu, h, ev, ew, hu, a8, bK, hv, ex, hw, a9, bL, hx, ey int32
	var hy, hz, ez, eA, i, S, ac, eB, hA, hB, hC, hD, eC, eD, eE, bM int32
	var hE, eF, hF, eG, hG, hH, p, eH, hI, hJ, ba, eI, bN, eJ, eK, eL int32
	var eM, eN, hK, ad, eO, hL, eP, hM, hN, eQ, bb, eR, eS, eT, eU, eV int32
	var eW, eX, bc, bd, bO, bP, be, eY, eZ, bf, e0, hO, hP, hQ, hR, hS int32
	var bQ, bR, e1, ae, aD, aE, aF, e2, e3, aG, e4, e5, u, v, w, x int32
	var j, y, z, e6, e7, aH, e8, e9, fa, fb, aI, aJ, aK, aL, fc, bg int32
	var bh, bS, bT, bU, bV, bW, bX, bi, fd, fe, ff, fg, fh, fi, aM, fj int32
	var bj, fk, fl, bk, fm, fn, fo, fp, fq, af, ag, ah, ai, aj, ak, fr int32
	var fs, ft, fu, fv, fw, fx, fy, E, A, bl, fz, fA, fB, aN, aO int32
	var hT int64
	_, _, _, _, _, _, _ = fI, fQ, gb, gr, hq, ht, hS
	bY = 0
	fC = m.G0
	b = fC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	fD = m.G1
	hT = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	if l3 == bY {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto c
	}
	if bm == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 22553
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 122704
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aS+122245, b+80)
	a = m.M
c:
	fB = m.G1
	Fn9830(m, fB+22529, 433, fB+2063)
	a = m.M
	aN = 0
	aO = b
j:
	m.G0 = aO + 192
	return aN
M:
	b4 = 0
	if k != 0 {
		goto aM
	}
	bg = 436
m:
	bh = 0
	bS = bh
	bT = bh
	bU = bh
	bV = b4
	bW = bg
	bX = bh
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bi == 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fd {
		goto n
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fe
	if fe != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	ff = bX
	fg = bS
	fh = bT
	fi = bU
	aM = bV
	fj = bW
aN:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj == 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fk {
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fl
	if fl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fm {
		goto p
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fn
	if fn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	if aM == 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fo {
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fp
	if fp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	fq = m.G1
	Fn9830(m, fq+22529, fj, fq+2063)
	a = m.M
	af = 0
	ag = ff
	ah = fg
	ai = b
	aj = fh
	ak = fi
O:
	if ah == 0 {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fr {
		goto r
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fs
	if fs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ak == 0 {
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto t
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if ag == 0 {
		E = af
		A = ai
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fx {
		E = af
		A = ai
		goto e
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fy
	if fy != 0 {
		E = af
		A = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	E = af
	A = ai
e:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+140))
	if bl == 0 {
		aN = E
		aO = A
		goto j
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fz {
		aN = E
		aO = A
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fA
	if fA != 0 {
		aN = E
		aO = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aN = E
	aO = A
	goto j
P:
	fR = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = fR
	goto M
aO:
	if K == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
u:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	fJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[200])))
	fK = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+87)))
	if fL&16 == aR {
		goto P
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if b1 == 0 {
		goto P
	}
	fN = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = fN
	goto M
K:
	if l2 != 1 {
		goto aL
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	d = aQ
	goto u
L:
	bo = 0
	fE = m.G1
	fF = Fn9948(m, l3, l1+l2<<2, b+144, bo, b+140, l2, bm, fE+22553, bo)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fF < bo {
		goto aO
	}
	if l2 != 0 {
		d = K
		goto u
	}
	if K != 0 {
		d = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 22553
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP + 122704
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+122245, b+112)
	a = m.M
	goto c
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	goto L
aM:
	fS = m.G22
	if k == fS {
		goto Q
	}
	fT = m.G21
	if k == fT {
		goto Q
	}
	fU = m.G5
	if k != fU {
		goto aR
	}
Q:
	fV = m.G22
	b7 = base.B2i32(k == fV)
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if b7 == 0 {
		goto aT
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		E = ca
		A = b
		goto e
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	E = cc
	A = b
	goto e
f:
	fc = 0
	bS = aI
	bT = fc
	bU = fc
	bV = aJ
	bW = aK
	bX = aL
	goto N
S:
	if aH == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	aI = e8
	aJ = b4
	aK = e9
	aL = 0
	goto f
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aH = x
	e8 = y
	e9 = z
	goto S
b:
	x = 0
	j = u
	y = v
	z = w
	goto a
aR:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aS
	}
	u = k
	v = b5
	w = 436
	goto b
aT:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[201])))
	fY = m.Env.PyObject_GetOptionalAttr(m, d, fX, b+144)
	a = m.M
	if fY != 0 {
		goto aU
	}
	fZ = m.G21
	cd = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cd {
		goto aV
	}
	f0 = m.G21
	*(*int32)(unsafe.Add(a, uint32(f0))) = cd + 1
aV:
	f1 = m.G21
	al = 0
	L = f1
k:
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto aW
	}
	if c != 0 {
		goto aX
	}
	bg = 441
	goto m
aU:
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l == 0 {
		bg = 438
		goto m
	}
	ce = m.G22
	bq = base.B2i32(l == ce)
	if l == ce {
		al = bq
		L = l
		goto k
	}
	f2 = m.G21
	if l == f2 {
		al = bq
		L = l
		goto k
	}
	f3 = m.G5
	if l == f3 {
		al = bq
		L = l
		goto k
	}
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cf <= cg {
		al = cg
		L = l
		goto k
	}
	u = l
	v = cf
	w = 438
	goto b
V:
	if aE == 0 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e2 {
		goto w
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e3
	if e3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aG = 0
	if aD == aG {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e4 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e5
	if e5 != 0 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	x = C
	j = c
	y = aG
	z = aF
	goto a
d:
	aD = aa
	aE = Z
	aF = ae
	goto V
W:
	ae = 444
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	goto W
g:
	Fn9801(m, av)
	a = m.M
	Fn9801(m, au)
	a = m.M
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[202])))
	D = Fn9819(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto aY
	}
	a3 = 0
	ff = a3
	fg = c
	fh = a3
	fi = a3
	aM = a3
	fj = 448
	goto aN
Y:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	au = dO
	av = dP
	goto g
Z:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	n = aZ
	o = aZ
x:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = Fn9980(m, C, gN, b+188, b+176, b+180, dd)
	a = m.M
	switch gO + 1 {
	case 0:
		aD = n
		aE = o
		aF = 443
		goto V
	case 1:
		goto aZ
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	dl = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[203])))
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[204])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bA, gQ)
	a = m.M
	if aq == 0 {
		goto a0
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	ar = aq
a2:
	a0 = 444
	do = m.Env.PyObject_IsInstance(m, aa, ar)
	a = m.M
	if do == -1 {
		ae = a0
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if do != 0 {
		n = aa
		o = Z
		goto x
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[203])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[205])))
	gV = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bC, gV)
	a = m.M
	if as == dr {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dt + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	J = as
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = m.G27
	if gZ == g0 {
		goto a6
	}
	at = J
	dz = -2147483646
	ab = 0
	dA = b + 148
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	dB = 0
	t = Fn9827(m, at, dA, dz, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if ab == dB {
		goto A
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto A
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto ac
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	if t == dG {
		ae = a0
		goto d
	}
	g1 = m.G22
	if t == g1 {
		goto ad
	}
	g2 = m.G21
	if t == g2 {
		goto ad
	}
	g3 = m.G5
	if t != g3 {
		goto a8
	}
ad:
	g4 = m.G22
	dI = base.B2i32(t == g4)
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if dI != 0 {
		n = aa
		o = Z
		goto x
	}
	g5 = m.Env.PyDict_SetItem(m, c, Z, aa)
	a = m.M
	if g5 == 0 {
		n = aa
		o = Z
		goto x
	}
	ae = 442
	goto d
af:
	C = N
	dd = 0
	goto Z
aW:
	if c != 0 {
		goto ba
	}
	bg = 447
	goto m
aX:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	f4 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[206])))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cl == cj {
		goto bb
	}
	f6 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	f = f6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	aT = 443
	aU = 0
	if f == aU {
		u = c
		v = aU
		w = aT
		goto b
	}
	f8 = m.G5
	if f != f8 {
		goto bd
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 19817
	f9 = m.G4
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, cm+122409, b+64)
	a = m.M
	u = c
	v = aU
	w = aT
	goto b
bb:
	f7 = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	f = f7
	goto bc
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gc = m.G9
	gd = m.G1
	if cn == gc {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[207])))
	ge = m.G33
	if cn != ge {
		goto bf
	}
be:
	gf = m.Env.PyDict_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gf
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		F = f
		T = 1
		goto h
	}
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	F = f
	T = cq
h:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	if F == 0 {
		u = c
		v = aU
		w = aT
		goto b
	}
	C = F
	dd = T
	goto Z
bf:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	if co == br {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	N = m.Env.PyObject_VectorcallMethod(m, co, b+144, int32(-2147483647), int32(0))
	a = m.M
	if N != 0 {
		goto bh
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cr
	u = c
	v = cr
	w = aT
	goto b
bg:
	gi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	F = gi
	T = br
	goto h
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gg = m.G29
	if cs == gg {
		goto af
	}
	gh = m.G28
	if cs == gh {
		goto af
	}
	bs = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bt = 0
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		F = bs
		T = bt
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		F = bs
		T = bt
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = bs
	T = bt
	goto h
ba:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cv
	gj = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[206])))
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cx == cv {
		goto bi
	}
	gl = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, d, cw)
	a = m.M
	g = gl
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	G = 447
	aV = 0
	if g == aV {
		u = c
		v = aV
		w = G
		goto b
	}
	gn = m.G5
	if g != gn {
		goto bk
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 19817
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, cy+122409, b)
	a = m.M
	u = c
	v = aV
	w = G
	goto b
bi:
	gm = m.Env.PyObject_GetAttr(m, d, cw)
	a = m.M
	g = gm
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G9
	gt = m.G1
	if cz == gs {
		goto bl
	}
	cA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[207])))
	gu = m.G33
	if cz != gu {
		goto bm
	}
bl:
	gv = m.Env.PyDict_Size(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gv
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		H = g
		U = 1
		goto i
	}
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + cC
	H = g
	U = cC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H == 0 {
		u = c
		v = aV
		w = G
		goto b
	}
	B = H
	cH = U
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	q = aW
	r = aW
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gA = Fn9980(m, B, gz, b+184, b+172, b+180, cH)
	a = m.M
	switch gA + 1 {
	case 0:
		X = q
		Y = r
		goto ai
	case 1:
		goto bo
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if q == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bx
	cO = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[203])))
	by = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[205])))
	gC = *(*int32)(unsafe.Add(a, uint32(by)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gB, by, gC)
	a = m.M
	if an == bx {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	I = an
br:
	gG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = m.G27
	if gG == gH {
		goto bs
	}
	ao = I
	cX = -2147483646
	W = 0
	cY = b + 148
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	cZ = 0
	s = Fn9827(m, ao, cY, cX, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	if W == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	if s == c4 {
		goto l
	}
	gI = m.G22
	if s == gI {
		goto ak
	}
	gJ = m.G21
	if s == gJ {
		goto ak
	}
	gK = m.G5
	if s != gK {
		goto bu
	}
ak:
	gL = m.G22
	c6 = base.B2i32(s == gL)
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if c6 != 0 {
		q = am
		r = V
		goto ah
	}
	gM = m.Env.PyDict_SetItem(m, c, V, am)
	a = m.M
	if gM == 0 {
		q = am
		r = V
		goto ah
	}
	X = am
	Y = V
ai:
	if Y == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	ap = 0
	if X == ap {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = B
	j = c
	y = ap
	z = G
	goto a
am:
	B = O
	cH = 0
	goto bn
bm:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	if cA == bu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cA, b+144, int32(-2147483647), int32(0))
	a = m.M
	if O != 0 {
		goto bx
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	u = c
	v = cD
	w = G
	goto b
bw:
	gy = m.Env.PyObject_GetIter(m, g)
	a = m.M
	H = gy
	U = bu
	goto i
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gw = m.G29
	if cE == gw {
		goto am
	}
	gx = m.G28
	if cE == gx {
		goto am
	}
	bv = m.Env.PyObject_GetIter(m, O)
	a = m.M
	bw = 0
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		H = bv
		U = bw
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		H = bv
		U = bw
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	H = bv
	U = bw
	goto i
l:
	X = am
	Y = V
	goto ai
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		au = q
		av = r
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		au = q
		av = r
		goto g
	}
	dN = B
	dO = q
	dP = r
	goto Y
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto an
	}
	gD = m.G13
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, cQ, gE)
	a = m.M
	if gF != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto l
an:
	bz = Fn9836(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	if bz != 0 {
		I = bz
		goto br
	}
	goto l
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bs:
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cU {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cU + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	ao = aY
	cX = 3
	W = aX
	cY = b + 144
	goto bt
bu:
	c5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c5 < 0 {
		goto l
	}
	c6 = c5
	goto bv
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		au = n
		av = o
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		au = n
		av = o
		goto g
	}
	dN = C
	dO = n
	dP = o
	goto Y
a0:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ap
	}
	gR = m.G13
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dn, gS)
	a = m.M
	if gT != 0 {
		goto bB
	}
	e1 = b + 180
	goto X
ap:
	bB = Fn9836(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	if bB == 0 {
		goto W
	}
	ar = bB
	goto a2
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a3:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	gW = m.G13
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, du, gX)
	a = m.M
	if gY != 0 {
		goto bC
	}
	e1 = b + 172
	goto X
aq:
	bD = Fn9836(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	if bD == 0 {
		ae = a0
		goto d
	}
	J = bD
	goto a5
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dv + 1
bD:
	dw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	at = a2
	dz = 3
	ab = a1
	dA = b + 144
	goto a7
a8:
	dH = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dH < 0 {
		ae = a0
		goto d
	}
	dI = dH
	goto a9
aY:
	g8 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[208])))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dR == 0 {
		goto bF
	}
	ha = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, d, dQ)
	a = m.M
	P = ha
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	dS = 0
	if P == dS {
		goto as
	}
	hc = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[209])))
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dU == 0 {
		goto bH
	}
	he = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	Q = he
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	if Q == 0 {
		goto as
	}
	hg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hh = m.G27
	if hg == hh {
		goto bJ
	}
	a5 = 0
	aw = D
	dZ = b + 144 | 4
	d0 = -2147483646
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	hi = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[210])))
	if R == 0 {
		eb = a5
		goto bL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d1 + 1
bM:
	e = m.Env.PyObject_Vectorcall(m, aw, dZ, d0, R)
	a = m.M
	Fn9801(m, a5)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	if e != 0 {
		goto bN
	}
	eb = ea
bL:
	aH = eb
	e8 = c
	e9 = 448
	goto S
bF:
	hb = m.Env.PyObject_GetAttr(m, d, dQ)
	a = m.M
	P = hb
	goto bG
as:
	aI = c
	aJ = 0
	aK = 448
	aL = dS
	goto f
bH:
	hf = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	Q = hf
	goto bI
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV + 1
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	a5 = bE
	aw = a4
	dZ = b + 144
	d0 = 3
	goto bK
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hj = m.G29
	if ec == hj {
		goto bQ
	}
	hk = m.G28
	if ec != hk {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ed != 3 {
		ay = ed
		goto ay
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		bF = ee
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = hl
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eg {
		eh = bF
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eg + 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eh = hm
bT:
	bG = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ei <= 1073741823 {
		bJ = bG
		eq = ax
		er = a6
		es = ei
		goto az
	}
	aA = bG
	aB = ax
	aC = a6
aA:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = aA
	S = aB
	ac = aC
F:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	hA = m.G22
	if i == hA {
		goto aB
	}
	hB = m.G21
	if i == hB {
		goto aB
	}
	hC = m.G5
	if i != hC {
		goto bU
	}
aB:
	hD = m.G22
	eE = base.B2i32(i == hD)
bV:
	if eE == 0 {
		goto bW
	}
	bM = 0
	Fn9867(m, i, bM, bM)
	a = m.M
	bc = bM
	bd = 450
G:
	bS = c
	bT = S
	bU = ac
	bV = bc
	bW = bd
	bX = i
	goto N
H:
	x = bQ
	j = e
	y = c
	z = bR
	goto a
I:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	e0 = 448
	hO = Fn9981(m)
	a = m.M
	if hO == bf {
		goto bX
	}
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
bY:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	bK = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	hv = m.G1
	if bK != 0 {
		goto bZ
	}
	ex = 0
	bO = hv + 27185
	bP = ex
	be = ex
	goto I
aE:
	bQ = 0
	bR = 448
	goto H
bR:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	if h != 0 {
		goto bY
	}
	goto aE
az:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = es + 1
	aA = bJ
	aB = eq
	aC = er
	goto aA
b0:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = en + 1
b1:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eo {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eo + 1
b2:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741824 <= ep {
		aA = bI
		aB = az
		aC = a7
		goto aA
	}
	bJ = bI
	eq = az
	er = a7
	es = ep
	goto az
ay:
	if ay < 4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	hn = m.G1
	ho = m.G17
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+122329, b+16)
	a = m.M
	goto aE
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ej == 3 {
		goto b0
	}
	ay = ej
	goto ay
b3:
	bH = 0
	ek = 448
	if ay < bH {
		bQ = bH
		bR = ek
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	el = m.G1
	if ay == 1 {
		goto b4
	}
	em = 27185
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	hr = m.G17
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, el+52540, b+32)
	a = m.M
	bQ = bH
	bR = ek
	goto H
b4:
	em = 122704
	goto b5
bZ:
	hw = m.G1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a9 == 0 {
		bO = hw + 122704
		bP = 1
		be = 0
		goto I
	}
	bL = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	hx = m.G1
	if bL == 0 {
		bO = hx + 27185
		bP = 2
		be = a9
		goto I
	}
	ey = 0
	hy = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hz = Fn9984(m, hy, 3)
	a = m.M
	if !(ey <= hz) {
		aI = c
		aJ = a9
		aK = 448
		aL = ey
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto aF
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = bL
	S = bK
	ac = a9
	goto F
bU:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bV
	}
	bc = eC
	bd = 449
	goto G
bW:
	hE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[206])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if eG == 0 {
		goto b6
	}
	hG = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, d, eF)
	a = m.M
	p = hG
b7:
	if p == 0 {
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	ba = m.Env.PyObject_VectorcallMethod(m, hJ, b+144, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if eI < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
J:
	if ba == 0 {
		goto aG
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aH:
	hK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[212])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	hL = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hL
	eP = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	eQ = 0
	bb = m.Env.PyObject_VectorcallMethod(m, hN, b+144, int32(-2147483644), eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto aI
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	if bb != 0 {
		goto cb
	}
	bc = eQ
	bd = 452
	goto G
b6:
	hH = m.Env.PyObject_GetAttr(m, d, eF)
	a = m.M
	p = hH
	goto b7
aG:
	bc = 0
	bd = 451
	goto G
b9:
	bN = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eK = bN
cd:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto J
cc:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto J
	}
	eK = eJ
	goto cd
cb:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		af = eV
		ag = i
		ah = c
		ai = b
		aj = S
		ak = ac
		goto O
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	af = eX
	ag = i
	ah = c
	ai = b
	aj = S
	ak = ac
	goto O
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	hP = m.G1
	hQ = m.G17
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, hP+52540, b+48)
	a = m.M
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
}
func Fn11092(m *base.Module) int32 {
	a := m.M
	var a6, b, ab, d, N, a7, a8, a9, ba, ac, O, bb, bc, bd, be, ad int32
	var P, bf, bg, bh, bi, ae, Q, bj, bk, bl, bm, af, R, bn, bo, bp int32
	var bq, ag, S, br, bs, bt, bu, ah, T, bv, bw, bx, by, ai, E, bz int32
	var bA, bB, bC, bD, aj, U, bE, bF, bG, bH, ak, h, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, al, V, bY, bZ int32
	var b0, b1, am, F, b2, an, b3, b4, b5, ao, c, b6, Y, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ap, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aq, ar, as, cP, cQ, cR int32
	var cS, cT, at, G, cU, cV, cW, cX, cY, au, W, cZ, c0, c1, c2, av int32
	var u, c3, c4, c5, c6, c7, c8, c9, da, db, aw, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ax, x, ds, dt int32
	var ay, du, dv, dw, dx, dy, az, A, dz, dA, dB, dC, dD, dE, dF, aA int32
	var B, dG, dH, dI, dJ, dK, dL, dM, aB, k, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, aC, j, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, aD, H, ed, ee, ef, eg, eh, aE, C, ei int32
	var ej, ek, el, em, en, eo, aF, l, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, aG, p, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aH int32
	var v, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aI, q, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, aJ, n, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, aK, r, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aL int32
	var y, fo, fp, fq, fr, fs, ft, fu, fv, aM, z, fw, fx, fy, fz, fA int32
	var fB, fC, fD, aN, w, fE, fF, fG, fH, fI, fJ, fK, fL, fM, aO, I int32
	var fN, fO, fP, fQ, fR, aP, g, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, aQ, f5, f6, f7, aR, J, f8, f9, ga, gb, gc, aS int32
	var K, gd, ge, gf, gg, gh, aT, o, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, aU, L, gu, gv, gw, gx, gy, aV, D, gz, gA, gB, gC int32
	var gD, gE, aW, s, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, aX, t int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, aY, f, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, aZ, e, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, a0, a1, a2 int32
	var Z, a3, aa, a4, a5, X int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int64
	a6 = m.G0
	b = a6 - 592
	m.G0 = b
	ab = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		X = ab
		goto b
	}
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a7
	hK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hK
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217])))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[218])))
	ac = Fn11122(m, b+344, b+352, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219]))) = ac
	if ac == 0 {
		goto a
	}
	O = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bb
	hL = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hL
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[222])))
	be = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[223])))
	ad = Fn11122(m, b+336, b+352, bc, bd, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[224]))) = ad
	if ad == 0 {
		goto a
	}
	P = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bf
	hM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hM
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[216])))
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[227])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[228])))
	ae = Fn11122(m, b+328, b+352, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[229]))) = ae
	if ae == 0 {
		goto a
	}
	Q = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bj
	hN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hN
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[216])))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[231])))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[232])))
	af = Fn11122(m, b+320, b+352, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[233]))) = af
	if af == 0 {
		goto a
	}
	R = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bn
	hO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hO
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[216])))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[231])))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[236])))
	ag = Fn11122(m, b+312, b+352, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[237]))) = ag
	if ag == 0 {
		goto a
	}
	S = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = br
	hP = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hP
	bs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216])))
	bt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[222])))
	bu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[240])))
	ah = Fn11122(m, b+304, b+352, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[241]))) = ah
	if ah == 0 {
		goto a
	}
	T = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bv
	hQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hQ
	bw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[216])))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[244])))
	by = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[245])))
	ai = Fn11122(m, b+296, b+352, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246]))) = ai
	if ai == 0 {
		goto a
	}
	E = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bA
	hR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hR
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[216])))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[250])))
	aj = Fn11122(m, b+288, b+352, bB, bC, bD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[251]))) = aj
	if aj == 0 {
		goto a
	}
	U = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bE
	hS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hS
	bF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[216])))
	bG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[254])))
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[255])))
	ak = Fn11122(m, b+280, b+352, bF, bG, bH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[256]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bQ
	hT = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = hT
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bU
	hU = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	al = Fn11122(m, b+272, b+352, bV, bW, bX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272]))) = al
	if al == 0 {
		goto a
	}
	V = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bY
	hV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hV
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[216])))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[275])))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[276])))
	am = Fn11122(m, b+264, b+352, bZ, b0, b1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[277]))) = am
	if am == 0 {
		goto a
	}
	F = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b2
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = an
	hW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hW
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[216])))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[281])))
	ao = Fn11122(m, b+256, b+352, b3, b4, b5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[282]))) = ao
	if ao == 0 {
		goto a
	}
	c = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b6
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = Y
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cs
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ap
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = as
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	hX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hX
	at = Fn11122(m, b+248, b+352, cT, cS, cR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cV
	hY = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hY
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[336])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[337])))
	au = Fn11122(m, b+240, b+352, cW, cX, cY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[338]))) = au
	if au == 0 {
		goto a
	}
	W = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cZ
	hZ = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hZ
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[216])))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[231])))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[341])))
	av = Fn11122(m, b+232, b+352, c0, c1, c2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[342]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c8
	h0 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h0
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[350])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[351])))
	aw = Fn11122(m, b+224, b+352, c9, da, db, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[352]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = do
	h1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h1
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[362])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363])))
	ax = Fn11122(m, b+216, b+352, dp, dq, dr, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[364]))) = ax
	if ax == 0 {
		goto a
	}
	x = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dt
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ay
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dv
	h2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h2
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[367])))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[368])))
	az = Fn11122(m, b+208, b+352, dw, dx, dy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[369]))) = az
	if az == 0 {
		goto a
	}
	A = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dC
	h3 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[372])))
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[373])))
	aA = Fn11122(m, b+200, b+352, dD, dE, dF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[374]))) = aA
	if aA == 0 {
		goto a
	}
	B = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dJ
	h4 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216])))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[378])))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[379])))
	aB = Fn11122(m, b+192, b+352, dK, dL, dM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[380]))) = aB
	if aB == 0 {
		goto a
	}
	k = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[382])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[383])))
	h5 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h5
	aC = Fn11122(m, b+184, b+352, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[385]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d9
	h6 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h6
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[390])))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[391])))
	aD = Fn11122(m, b+176, b+352, ea, eb, ec, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[392]))) = aD
	if aD == 0 {
		goto a
	}
	H = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ee
	h7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h7
	ef = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	eg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[394])))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[395])))
	aE = Fn11122(m, b+168, b+352, ef, eg, eh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[396]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = el
	h8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h8
	em = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[216])))
	en = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[398])))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[399])))
	aF = Fn11122(m, b+160, b+352, em, en, eo, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[400]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[406])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[407])))
	h9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h9
	aG = Fn11122(m, b+152, b+352, ex, ey, ez, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[409]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[411])))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[412])))
	ia = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ia
	aH = Fn11122(m, b+144, b+352, eH, eI, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[414]))) = aH
	if aH == 0 {
		goto a
	}
	v = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eP
	ib = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ib
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	eR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[417])))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[418])))
	aI = Fn11122(m, b+136, b+352, eQ, eR, eS, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[419]))) = aI
	if aI == 0 {
		goto a
	}
	q = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[422])))
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[423])))
	ic = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ic
	aJ = Fn11122(m, b+128, b+352, e0, e1, e2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[425]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427])))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[428])))
	id = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	aK = Fn11122(m, b+120, b+352, fb, fc, fd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[430]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	fm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[432])))
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[433])))
	ie = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ie
	aL = Fn11122(m, b+112, b+352, fl, fm, fn, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[435]))) = aL
	if aL == 0 {
		goto a
	}
	y = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fs
	ig = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	ft = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	fu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[440])))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[441])))
	aM = Fn11122(m, b+104, b+352, ft, fu, fv, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[442]))) = aM
	if aM == 0 {
		goto a
	}
	z = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fA
	ih = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ih
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216])))
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[445])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[446])))
	aN = Fn11122(m, b+96, b+352, fB, fC, fD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[447]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fJ
	ii = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	fK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[452])))
	fM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[453])))
	aO = Fn11122(m, b+88, b+352, fK, fL, fM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[454]))) = aO
	if aO == 0 {
		goto a
	}
	I = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fO
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	fP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[216])))
	fQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[456])))
	fR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[457])))
	aP = Fn11122(m, b+80, b+352, fP, fQ, fR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[458]))) = aP
	if aP == 0 {
		goto a
	}
	g = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f1
	ik = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ik
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = f4
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aQ
	il = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = il
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[463])))
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[464])))
	aR = Fn11122(m, b+72, b+352, f5, f6, f7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[465]))) = aR
	if aR == 0 {
		goto a
	}
	J = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = f9
	im = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = im
	ga = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[216])))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[468])))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[469])))
	aS = Fn11122(m, b+64, b+352, ga, gb, gc, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[470]))) = aS
	if aS == 0 {
		goto a
	}
	K = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ge
	in = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = in
	gf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[216])))
	gg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[472])))
	gh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[473])))
	aT = Fn11122(m, b+56, b+352, gf, gg, gh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[474]))) = aT
	if aT == 0 {
		goto a
	}
	o = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	gs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[476])))
	gt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[477])))
	io = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = io
	aU = Fn11122(m, b+48, b+352, gr, gs, gt, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[479]))) = aU
	if aU == 0 {
		goto a
	}
	L = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gv
	ip = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ip
	gw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	gx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[482])))
	gy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[483])))
	aV = Fn11122(m, b+40, b+352, gw, gx, gy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[484]))) = aV
	if aV == 0 {
		goto a
	}
	D = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gB
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iq
	gC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[216])))
	gD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[486])))
	gE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[487])))
	aW = Fn11122(m, b+32, b+352, gC, gD, gE, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[488]))) = aW
	if aW == 0 {
		goto a
	}
	s = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	gN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[496])))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[497])))
	ir = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ir
	aX = Fn11122(m, b+24, b+352, gM, gN, gO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[499]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	gX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[496])))
	gY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[500])))
	is = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = is
	aY = Fn11122(m, b+16, b+352, gW, gX, gY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[502]))) = aY
	if aY == 0 {
		goto a
	}
	f = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[512])))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[496])))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	it = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = it
	aZ = Fn11122(m, b+8, b+352, hl, hk, hj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[514]))) = aZ
	if aZ == 0 {
		goto a
	}
	e = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[523])))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[524])))
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	iu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b))) = iu
	a0 = Fn11122(m, b, b+352, hJ, hI, hH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[526]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		X = 0
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	Z = 0
	if a2 == Z {
		a5 = Z
		goto c
	}
	X = Z
b:
	m.G0 = b + 592
	return X
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = a5
	goto b
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		X = ab
		goto b
	}
	aa = -1
	a4 = a3 + aa
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		X = aa
		goto b
	}
	a5 = aa
	goto c
}
