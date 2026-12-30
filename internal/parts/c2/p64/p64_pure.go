//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p63"
	"unsafe"
)

func Fn760(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn757(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1142(m *base.Module, l0 int32) int32 {
	a := m.M
	var et, b, eu, bj, ev, ew, ex, bk, bl, aC, aO, bm, bn, bo, bp, bq int32
	var br, aP, ey, ez, eA, eB, aQ, bs, aR, bt, eC, bu, aS, eD, bv, eE int32
	var bw, bx, by, bz, bA, bB, bC, aT, o, ae, bD, bE, aU, eF, eG, O int32
	var aD, F, eH, eI, bF, bG, eJ, bH, bI, aV, af, eK, eL, aW, aE, aX int32
	var aY, aF, aG, aZ, aH, a0, a1, eM, eN, bJ, bK, aI, eO, aJ, bL, bM int32
	var eP, bN, bO, eQ, G, bP, eR, bQ, eS, bR, eT, bS, eU, bT, eV, bU int32
	var eW, bV, bW, bX, a2, eX, eY, eZ, bY, e0, bZ, ag, b0, b1, b2, b3 int32
	var e1, e2, b4, e3, e4, e5, e6, a3, e7, e8, e9, fa, a4, fb, fc, b5 int32
	var fd, fe, u, a5, ff, fg, H, fh, fi, fj, b6, P, b7, b8, fk, fl int32
	var fm, b9, ca, aK, fn, fo, Q, cb, fp, fq, fr, cc, cd, ce, fs, ft int32
	var I, cf, fu, cg, R, fv, fw, fx, ch, ci, cj, ck, cl, fy, fz, J int32
	var cm, fA, cn, S, fB, fC, fD, co, cp, cq, cr, a6, fE, fF, fG, t int32
	var cs, ct, aL, cu, T, fH, fI, fJ, cv, cw, U, fK, fL, fM, cx, cy int32
	var cz, cA, cB, fN, fO, K, cC, fP, cD, V, fQ, fR, fS, cE, cF, cG int32
	var cH, cI, fT, fU, L, cJ, fV, cK, W, fW, fX, fY, cL, cM, cN, cO int32
	var fZ, f0, z, f1, cP, f2, cQ, f3, f4, N, cR, cS, f5, f6, ah, X int32
	var cT, cU, cV, cW, cX, cY, f7, f8, f9, cZ, c0, v, a7, c1, c2, ga int32
	var gb, gc, ai, gd, ge, gf, gg, A, gh, aj, c3, gi, gj, gk, c4, c5 int32
	var c6, gl, gm, ak, Y, c7, c8, c9, gn, gp, gq, da, db, q, a8, dc int32
	var gr, gs, gt, dd, gu, gv, gw, al, gx, gy, gz, gA, B, gB, am, de int32
	var gC, gD, gE, df, dg, p, aM, dh, gF, gG, gH, di, gI, gJ, gK, dj int32
	var gL, gM, gN, an, gO, gP, gQ, gR, w, gS, gT, a9, dk, ao, dl, gU int32
	var gV, gW, dm, dn, j, ap, do, gX, gY, gZ, dp, g0, g1, g2, dq, g3 int32
	var g4, g5, dr, g6, g7, g8, aq, g9, ha, hb, hc, x, hd, he, ba, ds int32
	var ar, dt, hf, hg, hh, du, dv, y, dw, dx, hi, hj, hk, as, hl, hm int32
	var hn, ho, C, hp, at, dy, hq, hr, hs, dz, dA, r, bb, dB, ht, hu int32
	var hv, dC, hw, hx, hy, au, hz, hA, hB, hC, D, hD, av, dD, hE, hF int32
	var hG, dE, dF, s, bc, dG, hH, hI, hJ, dH, hK, hL, hM, aw, hN, hO int32
	var hP, hQ, E, hR, ax, dI, hS, hT, hU, dJ, dK, dL, hV, hW, ay, hX int32
	var hY, Z, dM, dN, dO, hZ, h0, h1, dP, dQ, dR, h2, h3, az, h4, h5 int32
	var aa, dS, dT, dU, h6, h7, h8, dV, dW, dX, h9, ia, aA, ib, ic, ab int32
	var dY, dZ, d0, id, ie, ig, d1, d2, aB, ih, ii, ij, ac, d3, ik, il int32
	var im, d4, d5, ad, d6, in, io, ip, d7, d8, e, f, d9, ea, k, l int32
	var eb, ec, n, g, i, h, ed, ee, ef, eg, eh, bd, be, ei, ej, iq int32
	var ir, is, bf, bg, ek, el, em, en, c, d, it, eo, iu, iv, bh, ep int32
	var aN, iw, eq, er, ix, iy, iz, iA, iB, iC, es, bi int32
	var iD, iE int64
	_, _, _, _, _, _, _, _ = eC, gh, gB, gS, hd, hp, hD, hR
	et = m.G0
	b = et - 256
	m.G0 = b
	eu = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	if bj == 0 {
		goto ae
	}
	if bj != l0 {
		goto af
	}
	bi = 0
q:
	m.G0 = b + 256
	return bi
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bk + 1
ag:
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2]))) = aC
	aO = 0
	if aC != 0 {
		goto ah
	}
	c = aO
	d = 1
a:
	it = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	if eo == 0 {
		goto ai
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[2])))
	if c^1|base.B2i32(iv == 0) != 0 {
		aN = eo
		goto aj
	}
	bh = m.G1
	Fn1153(m, bh+6310, d, bh+3864)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	if ep == 0 {
		goto f
	}
	aN = ep
aj:
	iw = m.G1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1]))) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
f:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	if iC != 0 {
		goto ak
	}
	es = -1
al:
	bi = es
	goto q
af:
	ev = m.G1
	ew = m.G6
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+118494)
	a = m.M
	bi = -1
	goto q
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bm {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bm + 1
am:
	bn = m.G1
	bo = m.Env.PyImport_AddModuleRef(m, bn+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[3]))) = bo
	if bo == 0 {
		c = aO
		d = 1
		goto a
	}
	bp = m.G1
	bq = m.Env.PyImport_AddModuleRef(m, bp+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4]))) = bq
	if bq == 0 {
		c = aO
		d = 1
		goto a
	}
	br = 0
	aP = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	ez = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	eA = m.Env.PyObject_SetAttrString(m, ey, aP+95811, ez)
	a = m.M
	if !(br <= eA) {
		c = br
		d = 1
		goto a
	}
	eB = m.G7
	aQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if aQ&-65536 == 51314688 {
		goto an
	}
	bs = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aQ)>>(uint(bs)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR + 6315
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 54375
	bt = b + 48
	eC = m.Env.PyOS_snprintf(m, bt, int32(200), aR+72655, b+bs)
	a = m.M
	bu = 1
	aS = 0
	eD = m.Env.PyErr_WarnEx(m, aS, bt, bu)
	a = m.M
	if eD < aS {
		c = aS
		d = bu
		goto a
	}
an:
	bv = 0
	eE = m.G1
	bw = m.Env.PyTuple_New(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[5]))) = bw
	if bw == 0 {
		c = bv
		d = 1
		goto a
	}
	bx = 0
	by = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, by+125320, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[6]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyUnicode_FromStringAndSize(m, bB+125320, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7]))) = bC
	if bC == 0 {
		c = bA
		d = 1
		goto a
	}
	aT = 0
	o = m.Env.PyBytes_FromStringAndSize(m, aT, int32(1313))
	a = m.M
	if o == aT {
		c = aT
		d = 1
		goto a
	}
	ae = o + 16
	bD = 0
	bE = bD
	aU = bD
ao:
	eF = m.G1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+180304+aU))))
	O = bE
	aD = eG | 65280
	F = aU + 1
ap:
	if aD&1 == 0 {
		goto aq
	}
	eH = m.G1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+180304+F))))
	*(*uint8)(unsafe.Add(a, uint32(ae+O))) = uint8(eI)
	bF = 1
	aF = O + bF
	aG = F + bF
ar:
	if 1313 <= uint32(aF) {
		goto as
	}
	if aD&512 == 0 {
		bE = aF
		aU = aG
		goto ao
	}
	O = aF
	aD = int32(uint32(aD) >> 1)
	F = aG
	goto ap
as:
	if aG != 992 {
		goto at
	}
	aZ = 0
	aH = aZ
	a0 = aZ
	a1 = aZ
au:
	eM = m.G1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+180000+aH))))
	bJ = eN & 63
	bK = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ae+a0, bJ, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if aI == bK {
		aJ = aI
		goto r
	}
	if uint32(a1) < 8 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aJ = eO
r:
	if aJ != 0 {
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	c = 0
	d = 1
	goto a
aq:
	bG = F + 2
	eJ = m.G1
	bH = eJ + 180304 + F
	bI = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	aV = bI & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	if bI <= -1 {
		goto aw
	}
	aW = bG
	aE = af
	aX = aV
s:
	aY = aE + 3
	if aY == 0 {
		goto ax
	}
	base.MemoryCopy(m, ae+O, ae+(O-(aX+aE))+-3, aY)
ax:
	aF = aY + O
	aG = aW
	goto ar
aw:
	if !(base.I32_extend8_s(af) < 0) {
		aW = bG
		aE = af & 31
		aX = af<<2&384 + aV
		goto s
	}
	eK = m.G1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+180304+F+2))))
	aW = F + 3
	aE = eL
	aX = af<<7&16256 + aV
	goto s
t:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = em
	d = en
	goto a
at:
	iq = m.G1
	ir = m.G6
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	m.Env.PyErr_SetString(m, is, iq+71636)
	a = m.M
	bf = 0
	bg = 1
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		c = bf
		d = bg
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		c = bf
		d = bg
		goto a
	}
	em = bf
	en = bg
	goto t
ay:
	eQ = m.G1
	G = ae + bN
	bP = m.Env.PyBytes_FromStringAndSize(m, G, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[8]))) = bP
	if bP == 0 {
		goto g
	}
	eR = m.G1
	bQ = m.Env.PyBytes_FromStringAndSize(m, G+34, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[9]))) = bQ
	if bQ == 0 {
		goto g
	}
	eS = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, G+75, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[10]))) = bR
	if bR == 0 {
		goto g
	}
	eT = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, G+134, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[11]))) = bS
	if bS == 0 {
		goto g
	}
	eU = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, G+155, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[12]))) = bT
	if bT == 0 {
		goto g
	}
	eV = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, G+172, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[13]))) = bU
	if bU == 0 {
		goto g
	}
	eW = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, G+200, int32(108))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[14]))) = bV
	if bV == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	a2 = 120
az:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX+960404+a2)))
	eZ = m.Env.PyObject_Hash(m, eY)
	a = m.M
	if eZ == -1 {
		goto i
	}
	bY = a2 + 4
	if bY != 452 {
		a2 = bY
		goto az
	}
	e0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	bZ = 1
	ag = m.Env.PyTuple_Pack(m, bZ, b)
	a = m.M
	if ag == 0 {
		goto aA
	}
	b0 = m.G1
	b1 = Fn1143(m, 0, b0+784560, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[15]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		b4 = b1
		goto aB
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3
	if b3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aC:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[15])))
	b4 = e2
aB:
	if b4 != 0 {
		goto aD
	}
aA:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		n = bZ
		goto d
	}
aD:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 != 0 {
		goto h
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[16])))
	if e6 == 0 {
		goto aE
	}
	a3 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	fa = m.Env.PyObject_SetAttr(m, e7, e8, e9)
	a = m.M
	if fa < 0 {
		goto h
	}
aE:
	a4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a4 == 0 {
		goto h
	}
	fb = m.G1
	fc = m.Env.PyDict_GetItemString(m, a4, fb+6315)
	a = m.M
	if fc != 0 {
		goto aF
	}
	b5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	fe = m.Env.PyDict_SetItemString(m, a4, b5+6315, fd)
	a = m.M
	if fe < 0 {
		goto h
	}
aF:
	u = m.G1
	a5 = m.G16
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = u + 960824
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = u + 960780
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = u + 960708
	ff = Fn1144(m)
	a = m.M
	if ff < 0 {
		goto h
	}
	fg = Fn1145(m)
	a = m.M
	if fg < 0 {
		goto h
	}
	H = 1
	fh = Fn1146(m)
	a = m.M
	if 0 <= fh {
		goto aG
	}
	c = H
	d = 1
	goto a
av:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+960404+aH+120))) = aJ
	bN = a0 + bJ
	bO = a1 + 1
	if bO != 76 {
		aH = aH + 4
		a0 = bN
		a1 = bO
		goto au
	}
	goto ay
g:
	bd = 0
	be = 1
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ei {
		c = bd
		d = be
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ej
	if ej == 0 {
		em = bd
		en = be
		goto t
	}
	c = bd
	d = be
	goto a
h:
	eh = 1
	c = eh
	d = eh
	goto a
c:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if h == 0 {
		c = H
		d = g
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		c = H
		d = g
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg != 0 {
		c = H
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = H
	d = g
	goto a
w:
	c = 1
	d = 16
	goto a
d:
	c = 1
	d = n
	goto a
aG:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[25])))
	b6 = 0
	P = Fn1147(m, fj, b6, b6)
	a = m.M
	if P == 0 {
		c = H
		d = 6
		goto a
	}
	b7 = 0
	b8 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2])))
	fl = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[25])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, P)
	a = m.M
	if !(b7 <= fm) {
		g = 6
		i = P
		h = b7
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	aK = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[26])))
	Q = Fn1147(m, fo, aK, aK)
	a = m.M
	if Q == 0 {
		c = H
		d = 7
		goto a
	}
	cb = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[2])))
	fq = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[26])))
	fr = m.Env.PyDict_SetItem(m, fp, fq, Q)
	a = m.M
	if !(0 <= fr) {
		g = 7
		i = Q
		h = aK
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	I = Fn1147(m, ft, b+48, 1)
	a = m.M
	if I == 0 {
		c = 1
		d = 8
		goto a
	}
	cf = 8
	fu = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[27])))
	R = Fn1148(m, I, cg)
	a = m.M
	if R == 0 {
		g = cf
		i = I
		h = aK
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[2])))
	fx = m.Env.PyDict_SetItem(m, fw, cg, R)
	a = m.M
	if !(0 <= fx) {
		g = cf
		i = I
		h = R
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto A
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cl = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30])))
	J = Fn1147(m, fz, b+48, 1)
	a = m.M
	if J == 0 {
		c = 1
		d = 9
		goto a
	}
	cm = 9
	fA = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[29])))
	S = Fn1148(m, J, cn)
	a = m.M
	if S == 0 {
		g = cm
		i = J
		h = 0
		goto c
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[2])))
	fD = m.Env.PyDict_SetItem(m, fC, cn, S)
	a = m.M
	if fD < 0 {
		g = cm
		i = J
		h = S
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	a6 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[33])))
	t = Fn1147(m, fG, b+48, 2)
	a = m.M
	if t == 0 {
		c = 1
		d = 12
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[32])))
	aL = 12
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[31])))
	T = Fn1148(m, t, cu)
	a = m.M
	if T == 0 {
		g = aL
		i = t
		h = 0
		goto c
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[2])))
	fJ = m.Env.PyDict_SetItem(m, fI, cu, T)
	a = m.M
	if fJ < 0 {
		g = aL
		i = t
		h = T
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = Fn1148(m, t, ct)
	a = m.M
	if U == 0 {
		g = aL
		i = t
		h = 0
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[2])))
	fM = m.Env.PyDict_SetItem(m, fL, ct, U)
	a = m.M
	if fM < 0 {
		g = aL
		i = t
		h = U
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cB = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[35])))
	K = Fn1147(m, fO, b+48, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 13
		goto a
	}
	cC = 13
	fP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[34])))
	V = Fn1148(m, K, cD)
	a = m.M
	if V == 0 {
		g = cC
		i = K
		h = 0
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[2])))
	fS = m.Env.PyDict_SetItem(m, fR, cD, V)
	a = m.M
	if fS < 0 {
		g = cC
		i = K
		h = V
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cI = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	L = Fn1147(m, fU, b+48, 1)
	a = m.M
	if L == 0 {
		c = 1
		d = 14
		goto a
	}
	cJ = 14
	fV = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[36])))
	W = Fn1148(m, L, cK)
	a = m.M
	if W == 0 {
		g = cJ
		i = L
		h = 0
		goto c
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[2])))
	fY = m.Env.PyDict_SetItem(m, fX, cK, W)
	a = m.M
	if fY < 0 {
		g = cJ
		i = L
		h = W
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[25])))
	z = Fn1149(m, f0)
	a = m.M
	if z == 0 {
		goto w
	}
	f1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[38])))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cQ == 0 {
		goto aH
	}
	f3 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	N = f3
aI:
	if N != 0 {
		goto aJ
	}
	k = 16
	l = z
e:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		n = k
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = 1
	d = k
	goto a
aH:
	f4 = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	N = f4
	goto aI
aJ:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[17])))
	ah = Fn1149(m, f6)
	a = m.M
	if ah != 0 {
		goto aK
	}
	e = 16
	f = N
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		n = e
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	X = Fn1150(m, N, b+52, -2147483647)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if X == 0 {
		goto w
	}
	cX = 0
	cY = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[2])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	f9 = m.Env.PyDict_SetItem(m, f7, f8, X)
	a = m.M
	if !(cX <= f9) {
		g = 16
		i = X
		h = cX
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		goto N
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = 1
		d = 19
		goto a
	}
	a7 = 0
	c1 = 19
	c2 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	gb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[32])))
	gc = m.Env.PyDict_SetItem(m, v, ga, gb)
	a = m.M
	if gc < a7 {
		g = c1
		i = v
		h = a7
		goto c
	}
	ai = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[43])))
	A = Fn1151(m, ai+784448, gd, ge, gf, gg)
	a = m.M
	if A == 0 {
		g = c1
		i = v
		h = a7
		goto c
	}
	gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	if aj == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	c3 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[2])))
	gj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[41])))
	gk = m.Env.PyDict_SetItem(m, gi, gj, A)
	a = m.M
	if !(0 <= gk) {
		e = 19
		f = A
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto O
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	c6 = 44
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[41])))
	ak = Fn1149(m, gm)
	a = m.M
	if ak == 0 {
		n = c6
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Y = Fn1150(m, ak, b+52, -2147483648)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if Y == 0 {
		n = c6
		goto d
	}
	c9 = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[2])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[44])))
	gq = m.Env.PyDict_SetItem(m, gn, gp, Y)
	a = m.M
	if !(0 <= gq) {
		e = 44
		f = Y
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = 1
		d = 47
		goto a
	}
	a8 = 47
	dc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[45])))
	gs = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[46])))
	gt = m.Env.PyDict_SetItem(m, q, gr, gs)
	a = m.M
	if gt < 0 {
		e = a8
		f = q
		goto b
	}
	dd = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	gv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[46])))
	gw = m.Env.PyDict_SetItem(m, q, gu, gv)
	a = m.M
	if gw < 0 {
		e = a8
		f = q
		goto b
	}
	al = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	gy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[42])))
	gz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	gA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	B = Fn1151(m, al+784464, gx, gy, gz, gA)
	a = m.M
	if B == 0 {
		e = a8
		f = q
		goto b
	}
	gB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	if am == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	de = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	gD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[47])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, B)
	a = m.M
	if !(0 <= gE) {
		k = 47
		l = B
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		c = 1
		d = 59
		goto a
	}
	aM = 59
	dh = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[49])))
	gG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[46])))
	gH = m.Env.PyDict_SetItem(m, p, gF, gG)
	a = m.M
	if gH < 0 {
		k = aM
		l = p
		goto e
	}
	di = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[50])))
	gJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[51])))
	gK = m.Env.PyDict_SetItem(m, p, gI, gJ)
	a = m.M
	if gK < 0 {
		k = aM
		l = p
		goto e
	}
	dj = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[40])))
	gM = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[52])))
	gN = m.Env.PyDict_SetItem(m, p, gL, gM)
	a = m.M
	if gN < 0 {
		k = aM
		l = p
		goto e
	}
	an = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[54])))
	w = Fn1151(m, an+784480, gO, gP, gQ, gR)
	a = m.M
	if w == 0 {
		k = aM
		l = p
		goto e
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	gT = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a9
	dk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	dl = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[2])))
	gV = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[53])))
	gW = m.Env.PyDict_SetItem(m, gU, gV, w)
	a = m.M
	if !(0 <= gW) {
		e = 59
		f = w
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = 1
		d = 74
		goto a
	}
	ap = 74
	do = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[49])))
	gY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[46])))
	gZ = m.Env.PyDict_SetItem(m, j, gX, gY)
	a = m.M
	if gZ < 0 {
		e = ap
		f = j
		goto b
	}
	dp = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[56])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[52])))
	g2 = m.Env.PyDict_SetItem(m, j, g0, g1)
	a = m.M
	if g2 < 0 {
		e = ap
		f = j
		goto b
	}
	dq = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[50])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[51])))
	g5 = m.Env.PyDict_SetItem(m, j, g3, g4)
	a = m.M
	if g5 < 0 {
		e = ap
		f = j
		goto b
	}
	dr = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[40])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[31])))
	g8 = m.Env.PyDict_SetItem(m, j, g6, g7)
	a = m.M
	if g8 < 0 {
		e = ap
		f = j
		goto b
	}
	aq = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	ha = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[42])))
	hb = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	hc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	x = Fn1151(m, aq+784496, g9, ha, hb, hc)
	a = m.M
	if x == 0 {
		e = ap
		f = j
		goto b
	}
	hd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	he = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = ba
	ds = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ds {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ds + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
	if ar == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[2])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[57])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, x)
	a = m.M
	if !(0 <= hh) {
		k = 74
		l = x
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = 1
		d = 95
		goto a
	}
	dw = 95
	dx = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[40])))
	hj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	hk = m.Env.PyDict_SetItem(m, y, hi, hj)
	a = m.M
	if hk < 0 {
		k = dw
		l = y
		goto e
	}
	as = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	hm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[42])))
	hn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	ho = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	C = Fn1151(m, as+784512, hl, hm, hn, ho)
	a = m.M
	if C == 0 {
		k = dw
		l = y
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = y
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
	if at == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	dy = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[59])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, C)
	a = m.M
	if !(0 <= hs) {
		e = 95
		f = C
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto U
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = 1
		d = 106
		goto a
	}
	bb = 106
	dB = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[50])))
	hu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[31])))
	hv = m.Env.PyDict_SetItem(m, r, ht, hu)
	a = m.M
	if hv < 0 {
		e = bb
		f = r
		goto b
	}
	dC = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[40])))
	hx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[61])))
	hy = m.Env.PyDict_SetItem(m, r, hw, hx)
	a = m.M
	if hy < 0 {
		e = bb
		f = r
		goto b
	}
	au = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[62])))
	hA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	hB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	hC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	D = Fn1151(m, au+784528, hz, hA, hB, hC)
	a = m.M
	if D == 0 {
		e = bb
		f = r
		goto b
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = r
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	if av == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	dD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[62])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, D)
	a = m.M
	if !(0 <= hG) {
		k = 106
		l = D
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = 1
		d = 119
		goto a
	}
	bc = 119
	dG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[64])))
	hI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[61])))
	hJ = m.Env.PyDict_SetItem(m, s, hH, hI)
	a = m.M
	if hJ < 0 {
		k = bc
		l = s
		goto e
	}
	dH = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[40])))
	hL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[65])))
	hM = m.Env.PyDict_SetItem(m, s, hK, hL)
	a = m.M
	if hM < 0 {
		k = bc
		l = s
		goto e
	}
	aw = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[42])))
	hP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[67])))
	E = Fn1151(m, aw+784544, hN, hO, hP, hQ)
	a = m.M
	if E == 0 {
		k = bc
		l = s
		goto e
	}
	hR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = s
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	if ax == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dI = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
	hT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[66])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, E)
	a = m.M
	if !(0 <= hU) {
		e = 119
		f = E
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dJ {
		goto W
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dK
	if dK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	dL = 135
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[47])))
	ay = Fn1149(m, hW)
	a = m.M
	if ay == 0 {
		n = dL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	Z = Fn1150(m, ay, b+52, -2147483647)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto X
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
X:
	if Z == 0 {
		n = dL
		goto d
	}
	dO = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[2])))
	h0 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[69])))
	h1 = m.Env.PyDict_SetItem(m, hZ, h0, Z)
	a = m.M
	if !(0 <= h1) {
		e = 135
		f = Z
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	dR = 136
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[47])))
	az = Fn1149(m, h3)
	a = m.M
	if az == 0 {
		n = dR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5
	aa = Fn1150(m, az, b+52, -2147483647)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if aa == 0 {
		n = dR
		goto d
	}
	dU = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[2])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[71])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, aa)
	a = m.M
	if !(0 <= h8) {
		e = 136
		f = aa
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	dX = 137
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[47])))
	aA = Fn1149(m, ia)
	a = m.M
	if aA == 0 {
		n = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	ab = Fn1150(m, aA, b+52, -2147483647)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ab:
	if ab == 0 {
		n = dX
		goto d
	}
	d0 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[2])))
	ie = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[73])))
	ig = m.Env.PyDict_SetItem(m, id, ie, ab)
	a = m.M
	if !(0 <= ig) {
		e = 137
		f = ab
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	aB = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ii
	iD = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iE
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	ac = Fn1152(m, b+48, 7)
	a = m.M
	if ac == 0 {
		c = 1
		d = 139
		goto a
	}
	d3 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2])))
	il = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
	im = m.Env.PyDict_SetItem(m, ik, il, ac)
	a = m.M
	if !(0 <= im) {
		e = 139
		f = ac
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto ad
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		goto h
	}
	d6 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[2])))
	io = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[75])))
	ip = m.Env.PyDict_SetItem(m, in, io, ad)
	a = m.M
	if !(0 <= ip) {
		e = 1
		f = ad
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d7 {
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8
	if d8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
ai:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto f
	}
	iy = m.G1
	iz = m.G3
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+6310)
	a = m.M
	goto f
ak:
	es = 0
	goto al
}
func Fn2703(m *base.Module, l0 int32) int32 {
	a := m.M
	var fA, d, fB, bR, fC, fD, fE, bS, bT, aR, aS, bU, bV, bW, bX, bY int32
	var bZ, be, fF, fG, fH, fI, bf, b0, bg, b1, fJ, b2, bh, fK, bi, fL int32
	var b3, bj, b4, b5, bk, b6, b7, bl, s, aq, b8, b9, bm, fM, fN, Z int32
	var aT, O, fO, fP, ca, cb, fQ, cc, cd, bn, ar, fR, fS, bo, aU, bp int32
	var bq, aV, aW, br, aX, bs, bt, fT, fU, ce, cf, aY, fV, aZ, cg, ch int32
	var fW, ci, cj, fX, aa, ck, fY, cl, cm, fZ, cn, f0, co, f1, cp, f2 int32
	var cq, cr, cs, bu, a0, f3, f4, f5, ct, a1, f6, cu, f7, cv, f8, cw int32
	var f9, ga, cx, as, cy, cz, cA, cB, gb, gc, cC, gd, ge, bv, gf, cD int32
	var gg, gh, gi, bw, gj, gk, gl, gm, bx, gn, gp, cE, gq, gr, gs, gt int32
	var gu, gv, gw, gx, A, gy, gz, gA, cF, ab, cG, cH, gB, gC, gD, cI int32
	var cJ, by, gE, gF, ac, cK, gG, gH, gI, cL, cM, bz, gJ, gK, ad, cN int32
	var gL, gM, gN, cO, cP, bA, gO, gP, ae, cQ, gQ, gR, gS, cR, cS, bB int32
	var gT, gU, af, cT, gV, gW, gX, cU, cV, a2, gY, gZ, ag, cW, g0, g1 int32
	var g2, cX, cY, cZ, g3, g4, P, c0, g5, c1, ah, c2, g6, g7, g8, c3 int32
	var c4, c5, c6, c7, g9, ha, Q, c8, hb, c9, ai, da, hc, hd, he, db int32
	var dc, dd, de, df, hf, D, dg, dh, a3, di, aj, dj, hg, hh, hi, dk int32
	var dl, ak, dm, hj, hk, hl, dn, do, dp, dq, dr, hm, hn, R, ds, ho int32
	var dt, al, du, hp, hq, hr, dv, dw, dx, dy, hs, ht, H, hu, dz, hv int32
	var dA, hw, hx, S, dB, dC, hy, hz, at, dD, am, dE, dF, dG, dH, bC int32
	var dI, hA, hB, hC, dJ, dK, hD, hE, I, hF, dL, hG, dM, hH, hI, T int32
	var dN, dO, bD, hJ, hK, hL, dP, dQ, dR, dS, hM, hN, U, hO, dT, an int32
	var dU, hP, hQ, hR, dV, dW, dX, dY, dZ, B, d0, bE, d1, hS, hT, hU int32
	var d2, d3, hV, hW, hX, d4, au, hY, hZ, h0, h1, J, h2, av, d5, d6 int32
	var h3, h4, h5, d7, d8, C, d9, bF, ea, h6, h7, h8, eb, ec, h9, ia int32
	var ib, bG, aw, ic, id, ie, ig, K, ih, ax, ed, ee, ii, ij, ik, ef int32
	var eg, l, eh, ay, ei, il, im, in, ej, ek, io, ip, iq, el, em, ir int32
	var is, it, en, eo, iu, iv, iw, ep, az, ix, iy, iz, iA, L, iB, aA int32
	var a4, eq, iC, iD, iE, er, es, iF, iG, ao, et, g, eu, ev, ew, e int32
	var ex, ey, ez, h, eA, aB, bH, eB, iH, iI, f, eC, eD, iJ, iK, eE int32
	var eF, bI, u, eG, E, eH, eI, iL, iM, iN, eJ, iO, iP, iQ, aC, iR int32
	var iS, iT, iU, G, iV, iW, aD, V, eK, eL, iX, iY, iZ, eM, i0, i1 int32
	var eN, eO, eP, eQ, i2, i3, N, eR, i4, eS, eT, eU, eV, i5, i6, i7 int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, ap, e4, e5, i8, i9, ja, e6, e7 int32
	var e8, e9, fa, fb, aE, aF, aG, aH, bJ, a5, a6, i, j, k, bK, a7 int32
	var a8, a9, ba, bb, bc, v, t, r, w, x, y, z, fc, fd, fe, ff int32
	var aI, aJ, aK, aL, aM, fg, fh, aN, aO, aP, aQ, n, o, p, q, fi int32
	var fj, W, X, Y, fk, fl, fm, fn, fo, bL, bM, fp, fq, jb, jc, jd int32
	var bN, bO, fr, fs, ft, fu, F, b, c, je, fv, jf, jg, bP, fw, bd int32
	var jh, fx, fy, ji, jj, jk, jl, jm, jn, fz, bQ int32
	var jo int64
	_, _, _, _, _, _, _ = fJ, h2, ih, iB, iV, iW, i4
	fA = m.G0
	d = fA - 256
	m.G0 = d
	fB = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[76])))
	if bR == 0 {
		goto ao
	}
	if bR != l0 {
		goto ap
	}
	bQ = 0
u:
	m.G0 = d + 256
	return bQ
ao:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
aq:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[76]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[77]))) = aR
	aS = 0
	if aR == aS {
		F = aS
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
ar:
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78]))) = bW
	if bW == 0 {
		F = aS
		goto e
	}
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[79]))) = bY
	if bY == 0 {
		F = aS
		goto e
	}
	bZ = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	fH = m.Env.PyObject_SetAttrString(m, fF, be+95811, fG)
	a = m.M
	if fH < bZ {
		F = bZ
		goto e
	}
	fI = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if bf&-65536 == 51314688 {
		goto as
	}
	b0 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bf)>>(uint(b0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bg + 13381
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bg + 54375
	b1 = d + 48
	fJ = m.Env.PyOS_snprintf(m, b1, int32(200), bg+72655, d+b0)
	a = m.M
	b2 = 1
	bh = 0
	fK = m.Env.PyErr_WarnEx(m, bh, b1, b2)
	a = m.M
	if fK < bh {
		b = b2
		c = bh
		goto a
	}
as:
	bi = 0
	fL = m.G1
	b3 = m.Env.PyTuple_New(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[80]))) = b3
	if b3 == bi {
		F = bi
		goto e
	}
	bj = 0
	b4 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, b4+125320, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[81]))) = b5
	if b5 == bj {
		F = bj
		goto e
	}
	bk = 0
	b6 = m.G1
	b7 = m.Env.PyUnicode_FromStringAndSize(m, b6+125320, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82]))) = b7
	if b7 == bk {
		F = bk
		goto e
	}
	bl = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bl, int32(3210))
	a = m.M
	if s == bl {
		b = 1
		c = bl
		goto a
	}
	aq = s + 16
	b8 = 0
	b9 = b8
	bm = b8
at:
	fM = m.G1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM+263984+bm))))
	Z = b9
	aT = fN | 65280
	O = bm + 1
au:
	if aT&1 == 0 {
		goto av
	}
	fO = m.G1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+263984+O))))
	*(*uint8)(unsafe.Add(a, uint32(aq+Z))) = uint8(fP)
	ca = 1
	aV = Z + ca
	aW = O + ca
aw:
	if 3210 <= uint32(aV) {
		goto ax
	}
	if aT&512 == 0 {
		b9 = aV
		bm = aW
		goto at
	}
	Z = aV
	aT = int32(uint32(aT) >> 1)
	O = aW
	goto au
ap:
	fC = m.G1
	fD = m.G6
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+118657)
	a = m.M
	bQ = -1
	goto u
g:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[76])))
	if jn != 0 {
		goto ay
	}
	fz = -1
az:
	bQ = fz
	goto u
a:
	je = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[76])))
	if fv == 0 {
		goto aA
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[77])))
	if c^1|base.B2i32(jg == 0) != 0 {
		bd = fv
		goto aB
	}
	bP = m.G1
	Fn2724(m, bP+13376, b, bP+1481)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[76])))
	if fw == 0 {
		goto g
	}
	bd = fw
aB:
	jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[76]))) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto g
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto g
e:
	b = 1
	c = F
	goto a
ax:
	if aW != 2367 {
		goto aC
	}
	br = 0
	aX = br
	bs = br
	bt = br
aD:
	fT = m.G1
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+263456+aX))))
	ce = fU & 2047
	cf = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, aq+bs, ce, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aY
	if aY == cf {
		aZ = aY
		goto v
	}
	if uint32(bt) < 21 {
		aZ = aY
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = fV
v:
	if aZ != 0 {
		goto aE
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	F = 0
	goto e
av:
	cb = O + 2
	fQ = m.G1
	cc = fQ + 263984 + O
	cd = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	bn = cd & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cc+1))))
	if cd <= -1 {
		goto aF
	}
	bo = cb
	aU = ar
	bp = bn
x:
	bq = aU + 3
	if bq == 0 {
		goto aG
	}
	base.MemoryCopy(m, aq+Z, aq+(Z-(bp+aU))+-3, bq)
aG:
	aV = bq + Z
	aW = bo
	goto aw
aF:
	if !(base.I32_extend8_s(ar) < 0) {
		bo = cb
		aU = ar & 31
		bp = ar<<2&384 + bn
		goto x
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+263984+O+2))))
	bo = O + 3
	aU = fS
	bp = ar<<7&16256 + bn
	goto x
y:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = ft
	c = fu
	goto a
aC:
	jb = m.G1
	jc = m.G6
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+71636)
	a = m.M
	bN = 0
	bO = 1
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		b = bO
		c = bN
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		b = bO
		c = bN
		goto a
	}
	ft = bO
	fu = bN
	goto y
aH:
	fX = m.G1
	aa = aq + ci
	ck = m.Env.PyBytes_FromStringAndSize(m, aa, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[83]))) = ck
	if ck == 0 {
		goto h
	}
	fY = m.G1
	cl = 2
	cm = m.Env.PyBytes_FromStringAndSize(m, aa+cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[84]))) = cm
	if cm == 0 {
		goto h
	}
	fZ = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, aa+4, int32(52))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[85]))) = cn
	if cn == 0 {
		goto h
	}
	f0 = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, aa+56, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[86]))) = co
	if co == 0 {
		goto h
	}
	f1 = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, aa+119, int32(413))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[87]))) = cp
	if cp == 0 {
		goto h
	}
	f2 = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, aa+532, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[88]))) = cq
	if cq == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bu = 152
aI:
	a0 = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+972996+bu)))
	f5 = m.Env.PyObject_Hash(m, f4)
	a = m.M
	if f5 == -1 {
		F = a0
		goto e
	}
	ct = bu + 4
	if ct != 692 {
		bu = ct
		goto aI
	}
	a1 = 1
	f6 = m.G1
	cu = m.Env.PyLong_FromLong(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[89]))) = cu
	if cu == 0 {
		b = a1
		c = a0
		goto a
	}
	f7 = m.G1
	cv = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[90]))) = cv
	if cv == 0 {
		b = a1
		c = a0
		goto a
	}
	f8 = m.G1
	cw = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[91]))) = cw
	if cw == 0 {
		b = a1
		c = a0
		goto a
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto c
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	cx = 1
	as = m.Env.PyTuple_Pack(m, cx, d)
	a = m.M
	if as == 0 {
		goto aJ
	}
	cy = m.G1
	cz = Fn2704(m, 0, cy+807920, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cA {
		cC = cz
		goto aK
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[92])))
	cC = gc
aK:
	if cC != 0 {
		goto A
	}
aJ:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto A
	}
	b = cx
	c = 1
	goto a
aE:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(fW+972996+aX+152))) = aZ
	ci = bs + ce
	cj = bt + 1
	if cj != 129 {
		aX = aX + 4
		bs = ci
		bt = cj
		goto aD
	}
	goto aH
h:
	bL = 0
	bM = 1
	fp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fp {
		b = bM
		c = bL
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fq
	if fq == 0 {
		ft = bM
		fu = bL
		goto y
	}
	b = bM
	c = bL
	goto a
c:
	fo = 1
	b = fo
	c = fo
	goto a
A:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge != 0 {
		goto c
	}
	bv = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[92])))
	cD = Fn2704(m, gf, bv+808008, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[93]))) = cD
	if cD != 0 {
		goto aM
	}
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto c
	}
aM:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[94])))
	if gi == 0 {
		goto aN
	}
	bw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[76])))
	gk = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	gl = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[96])))
	gm = m.Env.PyObject_SetAttr(m, gj, gk, gl)
	a = m.M
	if gm < 0 {
		goto c
	}
aN:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto c
	}
	gn = m.G1
	gp = m.Env.PyDict_GetItemString(m, bx, gn+13381)
	a = m.M
	if gp != 0 {
		goto aO
	}
	cE = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[76])))
	gr = m.Env.PyDict_SetItemString(m, bx, cE+13381, gq)
	a = m.M
	if gr < 0 {
		goto c
	}
aO:
	gs = Fn2705(m)
	a = m.M
	if gs < 0 {
		goto c
	}
	gt = Fn2706(m)
	a = m.M
	if gt < 0 {
		goto c
	}
	gu = Fn2707(m)
	a = m.M
	if gu < 0 {
		goto c
	}
	gv = Fn2708(m)
	a = m.M
	if gv < 0 {
		goto c
	}
	gw = Fn2709(m)
	a = m.M
	if gw < 0 {
		goto c
	}
	gx = Fn2710(m)
	a = m.M
	if gx < 0 {
		goto c
	}
	A = 1
	gy = Fn2711(m)
	a = m.M
	if gy < 0 {
		F = A
		goto e
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[97])))
	cF = 0
	ab = Fn2712(m, gA, cF, cF)
	a = m.M
	if ab == 0 {
		b = 4
		c = A
		goto a
	}
	cG = 0
	cH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[77])))
	gC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[97])))
	gD = m.Env.PyDict_SetItem(m, gB, gC, ab)
	a = m.M
	if cG <= gD {
		goto aP
	}
	i = 4
	j = ab
	k = cG
b:
	bK = 0
	a7 = i
	a8 = j
	a9 = bK
	ba = k
	bb = bK
	bc = bK
l:
	v = a7
	t = a8
	r = 0
	w = a9
	x = ba
	y = bb
	z = bc
f:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if r == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if z == 0 {
		aN = v
		aO = w
		aP = x
		aQ = y
		goto n
	}
	aI = v
	aJ = w
	aK = x
	aL = y
	aM = z
C:
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		aN = aI
		aO = aJ
		aP = aK
		aQ = aL
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		aN = aI
		aO = aJ
		aP = aK
		aQ = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
n:
	if aQ == 0 {
		W = aN
		X = aO
		Y = aP
		goto o
	}
	n = aN
	o = aO
	p = aP
	q = aQ
d:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		W = n
		X = o
		Y = p
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		W = n
		X = o
		Y = p
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	W = n
	X = o
	Y = p
o:
	if X == 0 {
		goto p
	}
	fk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fk {
		goto p
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fl
	if fl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if Y == 0 {
		b = W
		c = A
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fm {
		b = W
		c = A
		goto a
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fn
	if fn != 0 {
		b = W
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = W
	c = A
	goto a
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	by = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[98])))
	ac = Fn2712(m, gF, by, by)
	a = m.M
	if ac == 0 {
		b = 5
		c = A
		goto a
	}
	cK = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[77])))
	gH = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, ac)
	a = m.M
	if !(0 <= gI) {
		i = 5
		j = ac
		k = by
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	bz = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[99])))
	ad = Fn2712(m, gK, bz, bz)
	a = m.M
	if ad == 0 {
		b = 6
		c = A
		goto a
	}
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[77])))
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[99])))
	gN = m.Env.PyDict_SetItem(m, gL, gM, ad)
	a = m.M
	if !(0 <= gN) {
		i = 6
		j = ad
		k = bz
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	bA = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[100])))
	ae = Fn2712(m, gP, bA, bA)
	a = m.M
	if ae == 0 {
		b = 7
		c = A
		goto a
	}
	cQ = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[100])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, ae)
	a = m.M
	if !(0 <= gS) {
		i = 7
		j = ae
		k = bA
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	bB = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[101])))
	af = Fn2712(m, gU, bB, bB)
	a = m.M
	if af == 0 {
		b = 8
		c = A
		goto a
	}
	cT = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[77])))
	gW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[101])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, af)
	a = m.M
	if !(0 <= gX) {
		i = 8
		j = af
		k = bB
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	a2 = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[102])))
	ag = Fn2712(m, gZ, a2, a2)
	a = m.M
	if ag == 0 {
		b = 9
		c = A
		goto a
	}
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[77])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[102])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, ag)
	a = m.M
	if !(0 <= g2) {
		i = 9
		j = ag
		k = a2
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	cZ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[104])))
	P = Fn2712(m, g4, d+48, 1)
	a = m.M
	if P == 0 {
		b = 10
		c = 1
		goto a
	}
	c0 = 10
	g5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[103])))
	ah = Fn2713(m, P, c1)
	a = m.M
	if ah == 0 {
		i = c0
		j = P
		k = a2
		goto b
	}
	c2 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[77])))
	g8 = m.Env.PyDict_SetItem(m, g7, c1, ah)
	a = m.M
	if g8 < c2 {
		aE = c0
		aF = P
		aG = ah
		aH = c2
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	c7 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[106])))
	Q = Fn2712(m, ha, d+48, 1)
	a = m.M
	if Q != 0 {
		goto aQ
	}
	b = 11
	c = 1
	goto a
j:
	i = a5
	j = a6
	k = 0
	goto b
i:
	bJ = 0
	v = aE
	t = aF
	r = aG
	w = bJ
	x = aH
	y = bJ
	z = bJ
	goto f
aQ:
	c8 = 11
	hb = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[105])))
	ai = Fn2713(m, Q, c9)
	a = m.M
	if ai == 0 {
		a5 = c8
		a6 = Q
		goto j
	}
	da = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[77])))
	he = m.Env.PyDict_SetItem(m, hd, c9, ai)
	a = m.M
	if he < da {
		aE = c8
		aF = Q
		aG = ai
		aH = da
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		goto M
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	df = m.G1
	jo = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = jo
	hf = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[98])))
	D = Fn2712(m, hf, d+48, 2)
	a = m.M
	if D == 0 {
		b = 12
		c = 1
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[108])))
	a3 = 12
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[107])))
	aj = Fn2713(m, D, di)
	a = m.M
	if aj == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dj = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[77])))
	hi = m.Env.PyDict_SetItem(m, hh, di, aj)
	a = m.M
	if hi < dj {
		aE = a3
		aF = D
		aG = aj
		aH = dj
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ak = Fn2713(m, D, dh)
	a = m.M
	if ak == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dm = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[77])))
	hl = m.Env.PyDict_SetItem(m, hk, dh, ak)
	a = m.M
	if hl < dm {
		aE = a3
		aF = D
		aG = ak
		aH = dm
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto O
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dp {
		goto P
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	dr = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[110])))
	R = Fn2712(m, hn, d+48, 1)
	a = m.M
	if R == 0 {
		b = 13
		c = 1
		goto a
	}
	ds = 13
	ho = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[109])))
	al = Fn2713(m, R, dt)
	a = m.M
	if al == 0 {
		a5 = ds
		a6 = R
		goto j
	}
	du = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[77])))
	hr = m.Env.PyDict_SetItem(m, hq, dt, al)
	a = m.M
	if hr < du {
		aE = ds
		aF = R
		aG = al
		aH = du
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[100])))
	H = Fn2714(m, ht)
	a = m.M
	if H == 0 {
		goto S
	}
	hu = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[111])))
	hv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dA == 0 {
		goto aR
	}
	hw = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, H, dz)
	a = m.M
	S = hw
aS:
	if S != 0 {
		goto aT
	}
	e6 = 15
	e7 = 0
	e8 = H
aU:
	e9 = 0
	aI = e6
	aJ = e9
	aK = e7
	aL = e9
	aM = e8
	goto C
S:
	b = 15
	c = 1
	goto a
aR:
	hx = m.Env.PyObject_GetAttr(m, H, dz)
	a = m.M
	S = hx
	goto aS
T:
	v = 127
	t = h
	r = f
	w = E
	x = 0
	y = u
	z = e
	goto f
aV:
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[95])))
	at = Fn2714(m, hz)
	a = m.M
	if at == 0 {
		dD = 0
		n = 15
		o = dD
		p = dD
		q = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = at
	am = Fn2715(m, S, d+52, -2147483647)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
V:
	dG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	if am == 0 {
		goto S
	}
	bC = 0
	dI = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[77])))
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[112])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, am)
	a = m.M
	if !(bC <= hC) {
		i = 15
		j = am
		k = bC
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[101])))
	I = Fn2714(m, hE)
	a = m.M
	if I == 0 {
		b = 17
		c = 1
		goto a
	}
	hF = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[113])))
	hG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dM == 0 {
		goto aW
	}
	hH = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, I, dL)
	a = m.M
	T = hH
aX:
	if T != 0 {
		goto aY
	}
	i = 17
	j = I
	k = bC
	goto b
aW:
	hI = m.Env.PyObject_GetAttr(m, I, dL)
	a = m.M
	T = hI
	goto aX
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	bD = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[114])))
	hL = m.Env.PyObject_RichCompare(m, T, hK, int32(5))
	a = m.M
	dP = Fn2716(m, hL)
	a = m.M
	if !(bD <= dP) {
		n = 17
		o = bD
		p = 0
		q = T
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dQ {
		goto Z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dR
	if dR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if dP == 0 {
		goto k
	}
	dS = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[116])))
	U = Fn2712(m, hN, d+48, 1)
	a = m.M
	if U != 0 {
		goto aZ
	}
	b = 18
	c = 1
	goto a
k:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto a0
	}
	b = 21
	c = 1
	goto a
aZ:
	hO = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[115])))
	an = Fn2713(m, U, dT)
	a = m.M
	if an == 0 {
		n = 18
		o = bD
		p = 0
		q = U
		goto d
	}
	dU = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[77])))
	hR = m.Env.PyDict_SetItem(m, hQ, dT, an)
	a = m.M
	if !(dU <= hR) {
		dV = 0
		a7 = 18
		a8 = an
		a9 = dV
		ba = dU
		bb = U
		bc = dV
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aa:
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
a0:
	d0 = 0
	bE = 21
	d1 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[117])))
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[118])))
	hU = m.Env.PyDict_SetItem(m, B, hS, hT)
	a = m.M
	if !(d0 <= hU) {
		n = bE
		o = d0
		p = 0
		q = B
		goto d
	}
	d2 = 0
	d3 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[119])))
	hW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[120])))
	hX = m.Env.PyDict_SetItem(m, B, hV, hW)
	a = m.M
	if !(d2 <= hX) {
		n = bE
		o = d2
		p = 0
		q = B
		goto d
	}
	d4 = 0
	au = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	hZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	h0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[77])))
	h1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	J = Fn2717(m, au+807856, d4, hY, hZ, h0, h1)
	a = m.M
	if J == 0 {
		n = bE
		o = d4
		p = 0
		q = B
		goto d
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = B
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	if av == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	d5 = 0
	d6 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[77])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[121])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, J)
	a = m.M
	if !(d5 <= h5) {
		i = 21
		j = J
		k = d5
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d7 {
		goto ab
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		b = 30
		c = 1
		goto a
	}
	d9 = 0
	bF = 30
	ea = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[117])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[118])))
	h8 = m.Env.PyDict_SetItem(m, C, h6, h7)
	a = m.M
	if h8 < d9 {
		i = bF
		j = C
		k = d9
		goto b
	}
	eb = 0
	ec = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[119])))
	ia = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[124])))
	ib = m.Env.PyDict_SetItem(m, C, h9, ia)
	a = m.M
	if ib < eb {
		i = bF
		j = C
		k = eb
		goto b
	}
	bG = 0
	aw = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[125])))
	id = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	ie = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	K = Fn2717(m, aw+807872, bG, ic, id, ie, ig)
	a = m.M
	if K == bG {
		i = bF
		j = C
		k = bG
		goto b
	}
	ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = C
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 1
	if ax == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	ed = 0
	ee = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[77])))
	ij = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[125])))
	ik = m.Env.PyDict_SetItem(m, ii, ij, K)
	a = m.M
	if !(ed <= ik) {
		n = 30
		o = ed
		p = 0
		q = K
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto ac
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 93
		c = 1
		goto a
	}
	eh = 0
	ay = 93
	ei = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[127])))
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[128])))
	in = m.Env.PyDict_SetItem(m, l, il, im)
	a = m.M
	if !(eh <= in) {
		n = ay
		o = eh
		p = 0
		q = l
		goto d
	}
	ej = 0
	ek = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[129])))
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[130])))
	iq = m.Env.PyDict_SetItem(m, l, io, ip)
	a = m.M
	if !(ej <= iq) {
		n = ay
		o = ej
		p = 0
		q = l
		goto d
	}
	el = 0
	em = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[117])))
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[131])))
	it = m.Env.PyDict_SetItem(m, l, ir, is)
	a = m.M
	if !(el <= it) {
		n = ay
		o = el
		p = 0
		q = l
		goto d
	}
	en = 0
	eo = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[119])))
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[132])))
	iw = m.Env.PyDict_SetItem(m, l, iu, iv)
	a = m.M
	if !(en <= iw) {
		n = ay
		o = en
		p = 0
		q = l
		goto d
	}
	ep = 0
	az = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	iy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	iz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77])))
	iA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[134])))
	L = Fn2717(m, az+807888, ep, ix, iy, iz, iA)
	a = m.M
	if L == 0 {
		n = ay
		o = ep
		p = 0
		q = l
		goto d
	}
	iB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = l
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
	if aA == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a4 = 0
	eq = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[77])))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[133])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, L)
	a = m.M
	if !(a4 <= iE) {
		i = 93
		j = L
		k = a4
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[103])))
	ao = Fn2714(m, iG)
	a = m.M
	if ao == 0 {
		b = 103
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	et = 103
	g = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if g == 0 {
		i = et
		j = ao
		k = a4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ew + 1
a1:
	e = Fn2718(m, g)
	a = m.M
	if e == 0 {
		ex = 0
		a7 = et
		a8 = g
		a9 = ex
		ba = a4
		bb = g
		bc = ex
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	h = Fn2719(m, e)
	a = m.M
	if h == 0 {
		eA = 0
		aI = 103
		aJ = eA
		aK = eA
		aL = g
		aM = e
		goto C
	}
	aB = 103
	bH = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[135])))
	iH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[122])))
	iI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[136])))
	f = Fn2720(m, h, e, eB, eB, iH, iI)
	a = m.M
	if f == 0 {
		eC = 0
		a7 = aB
		a8 = h
		a9 = eC
		ba = eC
		bb = g
		bc = e
		goto l
	}
	if e == g {
		goto a2
	}
	eD = 0
	iJ = m.G1
	iK = m.Env.PyDict_SetItemString(m, f, iJ+96764, g)
	a = m.M
	if !(eD <= iK) {
		v = aB
		t = h
		r = f
		w = 0
		x = eD
		y = g
		z = e
		goto f
	}
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	bI = 0
	u = m.Env.PyList_New(m, bI)
	a = m.M
	if u == 0 {
		eG = 0
		v = aB
		t = h
		r = f
		w = eG
		x = bI
		y = eG
		z = e
		goto f
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		v = 127
		t = h
		r = f
		w = 0
		x = bI
		y = u
		z = e
		goto f
	}
	eH = 0
	eI = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[137])))
	iM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[109])))
	iN = m.Env.PyDict_SetItem(m, E, iL, iM)
	a = m.M
	if !(eH <= iN) {
		v = 127
		t = h
		r = f
		w = E
		x = eH
		y = u
		z = e
		goto f
	}
	eJ = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[119])))
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[138])))
	iQ = m.Env.PyDict_SetItem(m, E, iO, iP)
	a = m.M
	if iQ < 0 {
		goto T
	}
	aC = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	iS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[122])))
	iT = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[77])))
	iU = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	G = Fn2717(m, aC+807904, 2, iR, iS, iT, iU)
	a = m.M
	if G == 0 {
		goto T
	}
	iV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iW = m.Env.PyList_Append(m, u, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	V = Fn2721(m, G)
	a = m.M
	if V == 0 {
		v = 127
		t = h
		r = f
		w = 0
		x = G
		y = u
		z = e
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto ah
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iY = m.G16
	iZ = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[141])))
	if iX != iY {
		goto a3
	}
	i0 = m.Env.PyDict_SetItem(m, f, eM, V)
	a = m.M
	eN = i0
a4:
	eO = 0
	if eO <= eN {
		goto a5
	}
	v = 127
	t = h
	r = f
	w = V
	x = eO
	y = u
	z = e
	goto f
a3:
	i1 = m.Env.PyObject_SetItem(m, f, eM, V)
	a = m.M
	eN = i1
	goto a4
a5:
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[135])))
	N = Fn2722(m, h, i3, e, f)
	a = m.M
	if N == 0 {
		eR = 0
		v = aB
		t = h
		r = f
		w = eR
		x = eR
		y = u
		z = e
		goto f
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Fn2723(m, u, N)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eS {
		goto aj
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eT
	if eT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	eU = 0
	eV = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[77])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[135])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, N)
	a = m.M
	if !(eU <= i7) {
		v = aB
		t = h
		r = f
		w = N
		x = eU
		y = 0
		z = e
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eW {
		goto ak
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eX
	if eX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	if eZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto an
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	e4 = 0
	e5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[142])))
	ja = m.Env.PyDict_SetItem(m, i8, i9, ap)
	a = m.M
	if e4 <= ja {
		goto aV
	}
	e6 = 1
	e7 = e4
	e8 = ap
	goto aU
aA:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji != 0 {
		goto g
	}
	jj = m.G1
	jk = m.G3
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	m.Env.PyErr_SetString(m, jl, jj+13376)
	a = m.M
	goto g
ay:
	fz = 0
	goto az
}
func Fn3179(m *base.Module) int32 {
	a := m.M
	var bX, b, aE, c, aj, bY, bZ, b0, b1, b2, aF, p, b3, b4, b5, b6 int32
	var b7, b8, aG, q, b9, aH, ca, cb, cc, cd, aI, ak, ce, cf, cg, ch int32
	var ci, aJ, al, cj, ck, cl, cm, cn, aK, r, co, aL, cp, cq, cr, cs int32
	var aM, s, ct, cu, cv, cw, cx, cy, aN, t, cz, cA, cB, cC, cD, cE int32
	var aO, u, cF, cG, cH, cI, cJ, cK, aP, v, cL, cM, cN, cO, cP, cQ int32
	var aQ, w, cR, cS, cT, cU, cV, cW, aR, x, cX, cY, cZ, c0, c1, c2 int32
	var aS, y, c3, c4, c5, c6, c7, c8, aT, am, c9, da, db, dc, dd, aU int32
	var an, de, df, dg, dh, di, aV, z, dj, dk, dl, dm, dn, do, aW, A int32
	var dp, dq, dr, ds, dt, du, aX, ao, dv, dw, dx, dy, dz, aY, ap, dA int32
	var dB, dC, dD, dE, aZ, aq, dF, dG, dH, dI, dJ, a0, B, dK, dL, dM int32
	var dN, dO, dP, a1, C, dQ, dR, dS, dT, dU, dV, a2, D, dW, dX, dY int32
	var dZ, d0, d1, a3, ar, d2, d3, d4, d5, d6, a4, as, d7, d8, d9, ea int32
	var eb, a5, E, ec, ed, ee, ef, eg, eh, a6, F, ei, ej, ek, el, em int32
	var en, a7, G, eo, ep, eq, er, es, et, a8, H, eu, ev, ew, ex, ey int32
	var ez, a9, at, eA, eB, eC, eD, eE, ba, I, eF, eG, eH, eI, eJ, eK int32
	var bb, au, eL, eM, eN, eO, eP, bc, J, eQ, eR, eS, eT, eU, eV, bd int32
	var K, eW, eX, eY, eZ, e0, e1, be, L, e2, e3, e4, e5, e6, e7, bf int32
	var N, e8, e9, fa, fb, fc, fd, bg, O, fe, ff, fg, fh, fi, fj, bh int32
	var j, fk, fl, fm, fn, fo, fp, fq, bi, P, fr, fs, ft, fu, fv, fw int32
	var bj, f, fx, fy, fz, fA, fB, fC, fD, fE, bk, Q, fF, fG, fH, fI int32
	var fJ, fK, bl, R, fL, fM, fN, fO, fP, fQ, bm, g, fR, fS, fT, fU int32
	var fV, fW, fX, fY, bn, k, fZ, f0, f1, f2, f3, f4, f5, bo, e, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, bp, l, gf, gg, gh, gi, gj, gk int32
	var gl, bq, d, gm, gn, gp, gq, aA, gr, gs, gt, gu, gv, br, S, gw int32
	var gx, gy, gz, gA, gB, bs, av, gC, gD, gE, gF, gG, bt, aw, gH, gI int32
	var gJ, gK, gL, bu, h, gM, gN, gO, aB, gP, gQ, gR, gS, bv, T, gT int32
	var gU, gV, gW, gX, gY, bw, ax, gZ, g0, g1, g2, g3, bx, ay, g4, g5 int32
	var g6, g7, g8, by, i, g9, ha, hb, hc, hd, he, hf, hg, bz, U, hh int32
	var hi, hj, hk, hl, hm, bA, n, hn, ho, bB, hp, hq, hr, hs, bC, V int32
	var ht, hu, hv, hw, hx, hy, bD, W, hz, hA, hB, hC, hD, hE, bE, X int32
	var hF, hG, hH, hI, hJ, hK, bF, o, hL, hM, hN, hO, hP, hQ, hR, bG int32
	var Y, hS, hT, hU, hV, hW, hX, bH, Z, hY, hZ, h0, h1, h2, h3, bI int32
	var aa, h4, h5, h6, h7, h8, h9, bJ, ab, ia, ib, ic, id, ie, ig, bK int32
	var ac, ih, ii, ij, ik, il, im, bL, ad, in, io, ip, iq, ir, is, bM int32
	var ae, it, iu, iv, iw, ix, iy, bN, af, iz, iA, iB, iC, iD, iE, bO int32
	var ag, iF, iG, iH, iI, iJ, iK, bP, ah, iL, iM, iN, iO, iP, iQ, bQ int32
	var ai, iR, iS, iT, iU, iV, iW, bR, bS, bT, aC, bU, aD, bV, bW, az int32
	bX = m.G0
	b = bX - 320
	m.G0 = b
	aE = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aE
		goto b
	}
	aj = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[145])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	aF = Fn3200(m, b+284, b+288, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148]))) = aF
	if aF == 0 {
		goto a
	}
	p = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	aG = Fn3200(m, b+280, b+288, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b9
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aH
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	aI = Fn3200(m, b+276, b+288, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157]))) = aI
	if aI == 0 {
		goto a
	}
	ak = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145])))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[160])))
	aJ = Fn3200(m, b+272, b+288, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[161]))) = aJ
	if aJ == 0 {
		goto a
	}
	al = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	cm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[152])))
	cn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
	aK = Fn3200(m, b+268, b+288, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = co
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aL
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	aM = Fn3200(m, b+264, b+288, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))) = aM
	if aM == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	aN = Fn3200(m, b+260, b+288, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172]))) = aN
	if aN == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	aO = Fn3200(m, b+256, b+288, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178]))) = aO
	if aO == 0 {
		goto a
	}
	u = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	aP = Fn3200(m, b+252, b+288, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182]))) = aP
	if aP == 0 {
		goto a
	}
	v = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	aQ = Fn3200(m, b+248, b+288, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185]))) = aQ
	if aQ == 0 {
		goto a
	}
	w = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	aR = Fn3200(m, b+244, b+288, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	aS = Fn3200(m, b+240, b+288, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191]))) = aS
	if aS == 0 {
		goto a
	}
	y = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	aT = Fn3200(m, b+236, b+288, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194]))) = aT
	if aT == 0 {
		goto a
	}
	am = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = da
	db = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[196])))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[197])))
	aU = Fn3200(m, b+232, b+288, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[198]))) = aU
	if aU == 0 {
		goto a
	}
	an = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
	dh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[200])))
	di = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[201])))
	aV = Fn3200(m, b+228, b+288, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[202]))) = aV
	if aV == 0 {
		goto a
	}
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	aW = Fn3200(m, b+224, b+288, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	aX = Fn3200(m, b+220, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209]))) = aX
	if aX == 0 {
		goto a
	}
	ao = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[145])))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[181])))
	aY = Fn3200(m, b+216, b+288, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[212]))) = aY
	if aY == 0 {
		goto a
	}
	ap = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[145])))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[214])))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[208])))
	aZ = Fn3200(m, b+212, b+288, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[215]))) = aZ
	if aZ == 0 {
		goto a
	}
	aq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[145])))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[217])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[218])))
	a0 = Fn3200(m, b+208, b+288, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[219]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221])))
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	a1 = Fn3200(m, b+204, b+288, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[222]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	dV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	a2 = Fn3200(m, b+200, b+288, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	a3 = Fn3200(m, b+196, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228]))) = a3
	if a3 == 0 {
		goto a
	}
	ar = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[145])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231])))
	a4 = Fn3200(m, b+192, b+288, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[232]))) = a4
	if a4 == 0 {
		goto a
	}
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[234])))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235])))
	a5 = Fn3200(m, b+188, b+288, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[236]))) = a5
	if a5 == 0 {
		goto a
	}
	E = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[238])))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	a6 = Fn3200(m, b+184, b+288, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[239]))) = a6
	if a6 == 0 {
		goto a
	}
	F = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	en = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	a7 = Fn3200(m, b+180, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242]))) = a7
	if a7 == 0 {
		goto a
	}
	G = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	es = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	et = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	a8 = Fn3200(m, b+176, b+288, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[245]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	a9 = Fn3200(m, b+172, b+288, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248]))) = a9
	if a9 == 0 {
		goto a
	}
	at = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	eD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[250])))
	eE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	ba = Fn3200(m, b+168, b+288, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[251]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	bb = Fn3200(m, b+164, b+288, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254]))) = bb
	if bb == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[145])))
	eO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[256])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[235])))
	bc = Fn3200(m, b+160, b+288, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257]))) = bc
	if bc == 0 {
		goto a
	}
	J = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[259])))
	eV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	bd = Fn3200(m, b+156, b+288, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[260]))) = bd
	if bd == 0 {
		goto a
	}
	K = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[181])))
	be = Fn3200(m, b+152, b+288, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263]))) = be
	if be == 0 {
		goto a
	}
	L = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265])))
	e7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[177])))
	bf = Fn3200(m, b+148, b+288, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[266]))) = bf
	if bf == 0 {
		goto a
	}
	N = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	fc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[268])))
	fd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	bg = Fn3200(m, b+144, b+288, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[269]))) = bg
	if bg == 0 {
		goto a
	}
	O = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[145])))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271])))
	fj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	bh = Fn3200(m, b+140, b+288, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[272]))) = bh
	if bh == 0 {
		goto a
	}
	j = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	bi = Fn3200(m, b+136, b+288, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277]))) = bi
	if bi == 0 {
		goto a
	}
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	fv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	fw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	bj = Fn3200(m, b+132, b+288, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[280]))) = bj
	if bj == 0 {
		goto a
	}
	f = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	bk = Fn3200(m, b+128, b+288, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285]))) = bk
	if bk == 0 {
		goto a
	}
	Q = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288])))
	bl = Fn3200(m, b+124, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292])))
	bm = Fn3200(m, b+120, b+288, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293]))) = bm
	if bm == 0 {
		goto a
	}
	g = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	bn = Fn3200(m, b+116, b+288, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298]))) = bn
	if bn == 0 {
		goto a
	}
	k = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	bo = Fn3200(m, b+112, b+288, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	bp = Fn3200(m, b+108, b+288, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = bp
	if bp == 0 {
		goto a
	}
	l = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	bq = Fn3200(m, b+104, b+288, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316]))) = bq
	if bq == 0 {
		goto a
	}
	d = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gq
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aA
	gr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gv
	br = Fn3200(m, b+100, b+288, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325]))) = br
	if br == 0 {
		goto a
	}
	S = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[145])))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[327])))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[328])))
	bs = Fn3200(m, b+96, b+288, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[329]))) = bs
	if bs == 0 {
		goto a
	}
	av = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[145])))
	gF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[331])))
	gG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[332])))
	bt = Fn3200(m, b+92, b+288, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[333]))) = bt
	if bt == 0 {
		goto a
	}
	aw = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[145])))
	gK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[335])))
	gL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[336])))
	bu = Fn3200(m, b+88, b+288, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[337]))) = bu
	if bu == 0 {
		goto a
	}
	h = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gO
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341])))
	bv = Fn3200(m, b+84, b+288, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342]))) = bv
	if bv == 0 {
		goto a
	}
	T = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	gX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[327])))
	gY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[328])))
	bw = Fn3200(m, b+80, b+288, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[344]))) = bw
	if bw == 0 {
		goto a
	}
	ax = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[145])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[331])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[332])))
	bx = Fn3200(m, b+76, b+288, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[346]))) = bx
	if bx == 0 {
		goto a
	}
	ay = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[335])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[336])))
	by = Fn3200(m, b+72, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[348]))) = by
	if by == 0 {
		goto a
	}
	i = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	bz = Fn3200(m, b+68, b+288, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351]))) = bz
	if bz == 0 {
		goto a
	}
	U = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	hl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[327])))
	hm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353])))
	bA = Fn3200(m, b+64, b+288, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[354]))) = bA
	if bA == 0 {
		goto a
	}
	n = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ho
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	hp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	hr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[356])))
	bC = Fn3200(m, b+60, b+288, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[357]))) = bC
	if bC == 0 {
		goto a
	}
	V = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	hx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[335])))
	hy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[360])))
	bD = Fn3200(m, b+56, b+288, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[361]))) = bD
	if bD == 0 {
		goto a
	}
	W = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[363])))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[364])))
	bE = Fn3200(m, b+52, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[365]))) = bE
	if bE == 0 {
		goto a
	}
	X = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[367])))
	hK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[364])))
	bF = Fn3200(m, b+48, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[368]))) = bF
	if bF == 0 {
		goto a
	}
	o = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[371])))
	bG = Fn3200(m, b+44, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	hW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[374])))
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[375])))
	bH = Fn3200(m, b+40, b+288, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[376]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[378])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[375])))
	bI = Fn3200(m, b+36, b+288, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[379]))) = bI
	if bI == 0 {
		goto a
	}
	aa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[381])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[364])))
	bJ = Fn3200(m, b+32, b+288, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[382]))) = bJ
	if bJ == 0 {
		goto a
	}
	ab = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[384])))
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[364])))
	bK = Fn3200(m, b+28, b+288, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[385]))) = bK
	if bK == 0 {
		goto a
	}
	ac = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[387])))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[364])))
	bL = Fn3200(m, b+24, b+288, ik, il, im, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[388]))) = bL
	if bL == 0 {
		goto a
	}
	ad = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	ir = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[390])))
	is = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[364])))
	bM = Fn3200(m, b+20, b+288, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[391]))) = bM
	if bM == 0 {
		goto a
	}
	ae = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[393])))
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[364])))
	bN = Fn3200(m, b+16, b+288, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[394]))) = bN
	if bN == 0 {
		goto a
	}
	af = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	iD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[396])))
	iE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[375])))
	bO = Fn3200(m, b+12, b+288, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[397]))) = bO
	if bO == 0 {
		goto a
	}
	ag = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[399])))
	iK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[364])))
	bP = Fn3200(m, b+8, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[400]))) = bP
	if bP == 0 {
		goto a
	}
	ah = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[145])))
	iP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[402])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[364])))
	bQ = Fn3200(m, b+4, b+288, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[403]))) = bQ
	if bQ == 0 {
		goto a
	}
	ai = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[145])))
	iV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[405])))
	iW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[364])))
	bR = Fn3200(m, b, b+288, iU, iV, iW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[406]))) = bR
	if bR == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		az = 0
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	aC = 0
	if bT == aC {
		bW = aC
		goto c
	}
	az = aC
b:
	m.G0 = b + 320
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bW
	goto b
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		az = aE
		goto b
	}
	aD = -1
	bV = bU + aD
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		az = aD
		goto b
	}
	bW = aD
	goto c
}
func Fn3737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, ha, b, hb, bG, bH, cK, bI, hc, hd, F, a1, he, hf, hg, a2 int32
	var cL, c, cM, p, hh, hi, u, cN, cO, a3, hj, hk, hl, cP, cQ, hm int32
	var hn, ho, hp, cR, cS, cT, cU, cV, cW, hq, cX, hr, cY, hs, ht, q int32
	var hu, hv, hw, hx, cZ, c0, c1, c2, c3, c4, hy, bJ, hz, aw, c5, c6 int32
	var hA, hB, hC, c7, hD, c8, hE, c9, hF, hG, r, hH, hI, hJ, hK, da int32
	var db, dc, dd, de, df, hL, a4, hM, v, dg, dh, hN, hO, hP, di, dj int32
	var dk, hQ, hR, hS, dl, w, hT, dm, hU, dn, hV, hW, x, do, dp, hX int32
	var hY, bK, bL, dq, dr, ds, dt, du, ax, V, dv, bM, dw, dx, dy, dz int32
	var dA, y, hZ, dB, h0, dC, h1, h2, i, dD, dE, dF, h3, dG, h4, dH int32
	var h5, h6, W, a5, h7, h8, dI, dJ, dK, dL, dM, dN, dO, e, h9, dP int32
	var ia, dQ, ib, ic, s, id, ie, ig, ih, dR, dS, dT, dU, dV, dW, ay int32
	var dX, dY, dZ, d0, ii, ij, d1, d2, d3, d4, d5, d6, ik, bN, il, az int32
	var d7, d8, im, in, io, d9, z, ip, ea, iq, eb, ir, is, t, ec, ed int32
	var ee, it, iu, f, ef, bO, eg, eh, ei, ej, iv, iw, ek, el, a6, em int32
	var ix, bP, a7, en, iy, eo, bQ, ep, eq, aA, iz, iA, iB, iC, bR, er int32
	var es, et, iD, iE, iF, a8, eu, a9, ev, bS, ew, ex, bT, ey, ez, aB int32
	var aC, aD, eA, eB, j, eC, eD, iG, iH, ba, X, eE, iI, Y, iJ, aE int32
	var eF, iK, iL, eG, eH, eI, eJ, eK, eL, eM, d, k, l, iM, iN, iO int32
	var iP, eN, eO, eP, eQ, iQ, eR, iR, eS, iS, iT, Z, bU, iU, iV, eT int32
	var eU, eV, eW, eX, bV, eY, iW, eZ, iX, e0, iY, iZ, A, bb, i0, e1 int32
	var i1, e2, i2, i3, aa, e3, e4, e5, i4, i5, n, e6, e7, e8, e9, fa int32
	var i6, fb, i7, fc, i8, i9, ab, ja, jb, bc, fd, fe, ff, fg, fh, fi int32
	var fj, jc, jd, fk, fl, fm, aF, aG, bW, bX, bY, fn, fo, je, jf, jg int32
	var jh, ji, bZ, b0, b1, aH, B, jj, fp, jk, fq, jl, jm, o, b2, b3 int32
	var ac, fr, fs, ft, fu, jn, b4, jo, aI, fv, fw, jp, jq, jr, fx, C int32
	var js, fy, jt, fz, ju, jv, D, fA, fB, fC, jw, jx, b5, b6, fD, fE int32
	var fF, fG, aJ, ad, fH, fI, b7, aK, fJ, fK, fL, fM, jy, jz, ae, fN int32
	var fO, fP, fQ, fR, fS, bd, fT, af, fU, fV, fW, jA, fX, jB, fY, jC int32
	var jD, G, fZ, f0, jE, f1, jF, f2, jG, jH, ag, be, jI, jJ, f3, f4 int32
	var f5, f6, f7, f8, f9, b8, b9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var g, h, gj, bf, ca, gk, gl, gm, gn, gp, gq, gr, cb, cc, ah, gs int32
	var gt, gu, cd, ce, cf, cg, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, aL, H, aM, aN, aO, aP, aQ, aR, aS, gK, gL int32
	var ch, ci, cj, ck, cl, cm, cn, co, aT, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, aU, gM, gN, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, gO, gP, ai, aj, ak, al, am int32
	var an, ao, ap, aq, bq, br, bs, bt, bu, bv, bw, bx, by, gQ, gR, aV int32
	var aW, I, aX, aY, aZ, bz, J, gS, gT, gU, gV, gW, cI, K, L, N int32
	var O, P, Q, gX, gY, ar, as, at, au, av, bA, bB, bC, bD, bE, gZ int32
	var g0, R, S, T, U, g1, g2, g3, g4, g5, g6, E, bF, g7, g8, g9 int32
	var a0 int32
	var jK int64
	_, _, _, _, _ = hg, hl, iC, iF, ji
	cJ = 0
	ha = m.G0
	b = ha - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hb = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(hb)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jK
	if l3 == cJ {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto b
	}
	if bG == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3 + 59514
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3 + 125320
	hj = m.G15
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, a3+124861, b+48)
	a = m.M
b:
	g9 = m.G1
	Fn3457(m, g9+59501, 1093, g9+4472)
	a = m.M
	a0 = 0
i:
	m.G0 = b + 128
	return a0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF == 0 {
		a0 = E
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g7 {
		a0 = E
		goto i
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g8
	if g8 != 0 {
		a0 = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a0 = E
	goto i
j:
	if U == 0 {
		goto m
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g1 {
		goto m
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g2
	if g2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if R == 0 {
		E = S
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g5 {
		E = S
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g6
	if g6 != 0 {
		E = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = S
	goto c
C:
	gZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gZ {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g0
	if g0 != 0 {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bB
	S = bC
	T = bD
	U = bE
	goto j
d:
	if ar == 0 {
		R = as
		S = at
		T = au
		U = av
		goto j
	}
	bA = ar
	bB = as
	bC = at
	bD = au
	bE = av
	goto C
e:
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gY
	if gY != 0 {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ar = K
	as = L
	at = N
	au = O
	av = P
	goto d
k:
	if I == 0 {
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gS {
		goto o
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT
	if gT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gU {
		goto p
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gV
	if gV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	gW = m.G1
	Fn3457(m, gW+59501, bz, gW+4472)
	a = m.M
	cI = 0
	if aZ == cI {
		ar = aV
		as = aW
		at = cI
		au = aX
		av = aY
		goto d
	}
	K = aV
	L = aW
	N = cI
	O = aX
	P = aY
	Q = aZ
	goto e
D:
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gQ {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gR
	if gR != 0 {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aV = bq
	aW = br
	I = bs
	aX = bu
	aY = bv
	aZ = bw
	bz = bx
	J = by
	goto k
f:
	if al == 0 {
		aV = ai
		aW = aj
		I = ak
		aX = am
		aY = an
		aZ = ao
		bz = ap
		J = aq
		goto k
	}
	bq = ai
	br = aj
	bs = ak
	bt = al
	bu = am
	bv = an
	bw = ao
	bx = ap
	by = aq
	goto D
E:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ai = bg
	aj = bh
	ak = bi
	al = bj
	am = bk
	an = bl
	ao = bm
	ap = bn
	aq = bp
	goto f
F:
	cH = 0
	if cF == cH {
		ai = cy
		aj = cH
		ak = cz
		al = cA
		am = cB
		an = cC
		ao = cD
		ap = cE
		aq = cG
		goto f
	}
	bg = cy
	bh = cH
	bi = cz
	bj = cA
	bk = cB
	bl = cC
	bm = cD
	bn = cE
	bo = cF
	bp = cG
	goto E
q:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		goto G
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
G:
	cy = cp
	cz = cq
	cA = cr
	cB = cs
	cC = ct
	cD = cu
	cE = cv
	cF = cw
	cG = cx
	goto F
H:
	aT = 0
	if co == aT {
		cy = ch
		cz = aT
		cA = aT
		cB = ci
		cC = cj
		cD = ck
		cE = cl
		cF = cm
		cG = cn
		goto F
	}
	cp = ch
	cq = aT
	cr = aT
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = cm
	cx = cn
	aU = co
	goto q
g:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		goto I
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	ch = aL
	ci = aM
	cj = aN
	ck = aO
	cl = aP
	cm = aS
	cn = aR
	co = aQ
	goto H
J:
	gJ = 0
	aL = gC
	H = gD
	aM = gE
	aN = gF
	aO = gG
	aP = gH
	aQ = gI
	aR = gJ
	aS = gJ
	goto g
K:
	gC = gw
	gD = gx
	gE = gy
	gF = gz
	gG = gA
	gH = gB
	gI = 0
	goto J
r:
	gv = 0
	gw = cd
	gx = ce
	gy = gv
	gz = gv
	gA = cf
	gB = cg
	goto K
L:
	cd = 0
	ce = gs
	cf = gt
	cg = gu
	goto r
s:
	ah = 0
	cp = ah
	cq = cb
	cr = o
	cs = ah
	ct = ah
	cu = ah
	cv = cc
	cw = ah
	cx = ah
	aU = o
	goto q
M:
	cb = 0
	cc = 1102
	goto s
N:
	gr = m.G1
	Fn3457(m, gr+59501, gm, gr+4472)
	a = m.M
	K = gk
	L = gl
	N = 0
	O = gn
	P = gp
	Q = gq
	goto e
aW:
	ca = 0
	gk = ca
	gl = b8
	gm = 1103
	gn = ca
	gp = ca
	gq = af
	goto N
a:
	gj = m.G1
	Fn3457(m, gj+59501, h, gj+4472)
	a = m.M
	bf = 0
	ar = g
	as = bf
	at = bf
	au = bf
	av = bf
	goto d
aX:
	hm = m.G18
	if u == hm {
		goto O
	}
	hn = m.G17
	if u == hn {
		goto O
	}
	ho = m.G5
	if u != ho {
		goto aY
	}
O:
	hp = m.G18
	cT = base.B2i32(u == hp)
aZ:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if cT == 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
	E = c
	goto c
a1:
	if F == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
t:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
a2:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	u = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), p)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if u != 0 {
		goto aX
	}
	g = p
	h = 1099
	goto a
A:
	if l2 != 1 {
		goto aV
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	c = a2
	goto t
B:
	bI = 0
	hc = m.G1
	hd = Fn3584(m, l3, l1+l2<<2, b+112, bI, b+108, l2, bG, hc+59514, bI)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hd < bI {
		goto a1
	}
	if l2 != 0 {
		c = F
		goto t
	}
	if F != 0 {
		c = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 59514
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 125320
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, a1+124861, b+80)
	a = m.M
	goto b
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto B
aY:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aZ
	}
	gs = u
	gt = cR
	gu = 1099
	goto L
a0:
	hq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[409])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if cY == 0 {
		goto a5
	}
	hs = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	q = hs
a6:
	if q != 0 {
		goto a7
	}
	g = p
	h = 1101
	goto a
a5:
	ht = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	q = ht
	goto a6
a7:
	hu = m.G18
	if q == hu {
		goto R
	}
	hv = m.G17
	if q == hv {
		goto R
	}
	hw = m.G5
	if q != hw {
		goto a8
	}
R:
	hx = m.G18
	c1 = base.B2i32(q == hx)
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if c1 == 0 {
		goto ba
	}
	c4 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[411])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[412])))
	hz = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bJ, hz)
	a = m.M
	if aw == 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c5 {
		B = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5 + 1
	B = aw
T:
	jj = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[415])))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if fq == 0 {
		goto bc
	}
	jl = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, B, fp)
	a = m.M
	o = jl
bd:
	if o != 0 {
		goto be
	}
	b2 = 1102
	b3 = B
U:
	ac = 0
	ga = ac
	gb = ac
	gc = ac
	gd = ac
	ge = ac
	gf = b2
	gg = b3
	gh = ac
bf:
	gi = 0
	bg = ga
	bh = gb
	bi = gi
	bj = gi
	bk = gc
	bl = gd
	bm = ge
	bn = gf
	bo = gg
	bp = gh
	goto E
a8:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto a9
	}
	gs = q
	gt = cZ
	gu = 1101
	goto L
be:
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ft + 1
bg:
	fu = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[411])))
	b4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[412])))
	jo = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jn, b4, jo)
	a = m.M
	if aI == 0 {
		goto bh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		C = aI
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fv + 1
	C = aI
W:
	js = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[413])))
	jt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fz == 0 {
		goto bi
	}
	ju = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, C, fy)
	a = m.M
	D = ju
bj:
	fA = 1102
	if D == 0 {
		cb = C
		cc = fA
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto X
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	jw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = m.G12
	if jw == jx {
		goto bk
	}
	aJ = D
	ad = 0
	fH = b + 116
	fI = -2147483648
bl:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	aK = Fn3468(m, aJ, fH, fI, b7)
	a = m.M
	if ad == b7 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Y:
	if aK != 0 {
		goto bm
	}
	cb = 0
	cc = fA
	goto s
ba:
	hD = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[410])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if c9 == 0 {
		goto bn
	}
	hF = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	r = hF
bo:
	if r != 0 {
		goto bp
	}
	g = p
	h = 1104
	goto a
bb:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, c6, hB)
	a = m.M
	if hC != 0 {
		goto bq
	}
	g = p
	h = 1102
	goto a
Z:
	c7 = Fn3476(m, bJ)
	a = m.M
	if c7 != 0 {
		B = c7
		goto T
	}
	g = p
	h = 1102
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bn:
	hG = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	r = hG
	goto bo
bp:
	hH = m.G18
	if r == hH {
		goto aa
	}
	hI = m.G17
	if r == hI {
		goto aa
	}
	hJ = m.G5
	if r != hJ {
		goto br
	}
aa:
	hK = m.G18
	dc = base.B2i32(r == hK)
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	df = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[411])))
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[412])))
	hM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, hL, a4, hM)
	a = m.M
	if dc == 0 {
		goto bt
	}
	if v == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		y = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dg + 1
	y = v
ac:
	hZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[415])))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dC == 0 {
		goto bv
	}
	h1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, y, dB)
	a = m.M
	i = h1
bw:
	if i != 0 {
		goto bx
	}
	b2 = 1106
	b3 = y
	goto U
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto ae
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if dX != 0 {
		goto by
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d1 = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), d1)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto af
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if d2 == 0 {
		goto bA
	}
	d5 = 0
	bA = e
	bB = d1
	bC = d2
	bD = d5
	bE = d5
	goto C
ag:
	ay = 0
	ai = dT
	aj = ay
	ak = ay
	al = dU
	am = ay
	an = ay
	ao = dV
	ap = dW
	aq = ay
	goto f
br:
	da = 0
	db = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if da <= db {
		dc = db
		goto bs
	}
	dT = 0
	dU = r
	dV = da
	dW = 1104
	goto ag
ah:
	h9 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[414])))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if dQ == 0 {
		goto bB
	}
	ib = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	s = ib
bC:
	if s != 0 {
		goto bD
	}
	g = e
	h = 1109
	goto a
bt:
	if v == 0 {
		goto bE
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		w = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dj + 1
	w = v
ai:
	hT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[413])))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dn == 0 {
		goto bF
	}
	hV = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, w, dm)
	a = m.M
	x = hV
bG:
	if x != 0 {
		goto bH
	}
	b2 = 1108
	b3 = w
	goto U
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aj
	}
	hN = m.G22
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dh, hO)
	a = m.M
	if hP != 0 {
		goto bI
	}
	g = p
	h = 1106
	goto a
aj:
	di = Fn3476(m, a4)
	a = m.M
	if di != 0 {
		y = di
		goto ac
	}
	g = p
	h = 1106
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bE:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto ak
	}
	hQ = m.G22
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, dk, hR)
	a = m.M
	if hS != 0 {
		goto bJ
	}
	g = p
	h = 1108
	goto a
ak:
	dl = Fn3476(m, a4)
	a = m.M
	if dl != 0 {
		w = dl
		goto ai
	}
	g = p
	h = 1108
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bF:
	hW = m.Env.PyObject_GetAttr(m, w, dm)
	a = m.M
	x = hW
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	hX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hY = m.G12
	if hX == hY {
		goto bK
	}
	du = b + 116
	ax = x
	V = 0
	dv = -2147483648
bL:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	dw = Fn3468(m, ax, du, dv, bM)
	a = m.M
	if V == bM {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	if dw != 0 {
		e = dw
		goto ah
	}
	g = 0
	h = 1108
	goto a
bK:
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dq + 1
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	du = b + 112
	ax = bK
	V = bL
	dv = 1
	goto bL
bv:
	h2 = m.Env.PyObject_GetAttr(m, y, dB)
	a = m.M
	i = h2
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ao
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dF + 1
bO:
	h3 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[410])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if dH == 0 {
		goto bP
	}
	h5 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	W = h5
bQ:
	if W != 0 {
		goto bR
	}
	a5 = 0
	gC = a5
	gD = i
	gE = a5
	gF = a5
	gG = a5
	gH = 1106
	gI = i
	goto J
bP:
	h6 = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	W = h6
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	dI = m.Env.PyObject_VectorcallMethod(m, h8, b+112, int32(-2147483646), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if dI != 0 {
		e = dI
		goto ah
	}
	g = 0
	h = 1106
	goto a
bB:
	ic = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	s = ic
	goto bC
bD:
	id = m.G18
	if s == id {
		goto as
	}
	ie = m.G17
	if s == ie {
		goto as
	}
	ig = m.G5
	if s != ig {
		goto bS
	}
as:
	ih = m.G18
	dX = base.B2i32(s == ih)
	goto ad
bS:
	dR = 0
	dS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dR <= dS {
		dX = dS
		goto ad
	}
	dT = e
	dU = s
	dV = dR
	dW = 1109
	goto ag
w:
	ip = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[415])))
	iq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if eb == 0 {
		goto bT
	}
	ir = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, z, ea)
	a = m.M
	t = ir
bU:
	if t != 0 {
		goto bV
	}
	cd = e
	ce = z
	cf = 0
	cg = 1116
	goto r
bA:
	g = e
	h = 1115
	goto a
by:
	d6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[411])))
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[412])))
	il = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bN, il)
	a = m.M
	if az == 0 {
		goto bW
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		z = az
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	z = az
	goto w
bW:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto at
	}
	im = m.G22
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, d8, in)
	a = m.M
	if io != 0 {
		goto bX
	}
	g = e
	h = 1116
	goto a
at:
	d9 = Fn3476(m, bN)
	a = m.M
	if d9 != 0 {
		z = d9
		goto w
	}
	g = e
	h = 1116
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bT:
	is = m.Env.PyObject_GetAttr(m, z, ea)
	a = m.M
	t = is
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ee + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	f = m.Env.PyObject_VectorcallMethod(m, iu, b+112, int32(-2147483646), int32(0))
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ef {
		goto x
	}
	bO = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		eh = bO
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto x
	}
	eh = eg
bZ:
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if f == 0 {
		g = e
		h = 1116
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iv = m.G13
	if ej == iv {
		goto b0
	}
	iw = m.G14
	if ej != iw {
		goto b1
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ek != 3 {
		aA = ek
		goto av
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < em {
		bP = el
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = em + 1
	ix = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = ix
b2:
	a7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < en {
		eo = bP
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = en + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = iy
b3:
	bQ = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ep <= 1073741823 {
		ex = ep
		bT = bQ
		ey = a7
		ez = a6
		goto aw
	}
	aB = bQ
	aC = a7
	aD = a6
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		d = aB
		k = aC
		l = aD
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB == 0 {
		eJ = f
		eK = aB
		eL = aC
		eM = aD
		goto ay
	}
	d = aB
	k = aC
	l = aD
l:
	iM = m.G18
	if d == iM {
		goto az
	}
	iN = m.G17
	if d == iN {
		goto az
	}
	iO = m.G5
	if d != iO {
		goto b4
	}
az:
	iP = m.G18
	eP = base.B2i32(d == iP)
b5:
	if eP != 0 {
		goto b6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
b7:
	iQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[414])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eS == 0 {
		goto b8
	}
	iS = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, c, eR)
	a = m.M
	Z = iS
b9:
	if Z != 0 {
		goto ca
	}
	bU = 0
	aL = e
	H = c
	aM = d
	aN = k
	aO = l
	aP = 1118
	aQ = bU
	aR = bU
	aS = bU
	goto g
y:
	aH = 0
	bq = e
	br = aH
	bs = b0
	bt = f
	bu = aH
	bv = aH
	bw = aH
	bx = b1
	by = aH
	goto D
z:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aA
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	je = Fn3653(m)
	a = m.M
	if je != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bW
	jf = m.G1
	jg = m.G9
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+53039, b+32)
	a = m.M
cb:
	bZ = 0
	ch = e
	ci = bZ
	cj = bZ
	ck = 0
	cl = 1116
	cm = X
	cn = bZ
	co = bY
	goto H
ay:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	d = eK
	k = eL
	l = eM
	goto l
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto aB
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	X = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		goto cd
	}
	eE = 0
	bW = iG + 27635
	bX = eE
	bY = eE
	goto z
aC:
	b0 = 0
	b1 = 1116
	goto y
b1:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto cc
	}
	goto aC
aw:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ex + 1
	aB = bT
	aC = ey
	aD = ez
	goto ax
ce:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
cf:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ev {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ev + 1
cg:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= ew {
		aB = bS
		aC = a9
		aD = a8
		goto ax
	}
	ex = ew
	bT = bS
	ey = a9
	ez = a8
	goto aw
av:
	if aA < 4 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iz = m.G1
	iA = m.G9
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+124945, b)
	a = m.M
	goto aC
b0:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eq == 3 {
		goto ce
	}
	aA = eq
	goto av
ch:
	bR = 0
	er = 1116
	if aA < bR {
		b0 = bR
		b1 = er
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	es = m.G1
	if aA == 1 {
		goto ci
	}
	et = 27635
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es + et
	iD = m.G9
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, es+53039, b+16)
	a = m.M
	b0 = bR
	b1 = er
	goto y
ci:
	et = 125320
	goto cj
cd:
	iI = m.G1
	Y = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		bW = iI + 125320
		bX = 1
		bY = 0
		goto z
	}
	iJ = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aE == 0 {
		bW = iJ + 27635
		bX = 2
		bY = Y
		goto z
	}
	eF = 0
	iK = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iL = Fn3652(m, iK, 3)
	a = m.M
	if !(eF <= iL) {
		eG = 0
		aL = e
		H = aE
		aM = eG
		aN = eG
		aO = eF
		aP = 1116
		aQ = Y
		aR = j
		aS = X
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		d = aE
		k = Y
		l = X
		goto l
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		d = aE
		k = Y
		l = X
		goto l
	}
	eJ = j
	eK = aE
	eL = Y
	eM = X
	goto ay
h:
	gk = e
	gl = aF
	gm = aG
	gn = d
	gp = k
	gq = l
	goto N
b4:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if eN <= eO {
		eP = eO
		goto b5
	}
	aF = eN
	aG = 1117
	goto h
b6:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
ck:
	iW = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[419])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e0 == 0 {
		goto cl
	}
	iY = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	A = iY
cm:
	if A != 0 {
		goto cn
	}
	bb = 0
	cp = e
	cq = bb
	cr = bb
	cs = d
	ct = k
	cu = l
	cv = 1119
	cw = bb
	cx = bb
	aU = d
	goto q
b8:
	iT = m.Env.PyObject_GetAttr(m, c, eR)
	a = m.M
	Z = iT
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eT = m.Env.PyObject_VectorcallMethod(m, iV, b+112, int32(-2147483644), int32(0))
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eW {
		goto aE
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eX
	if eX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	bV = 0
	if eT != bV {
		K = e
		L = bV
		N = eT
		O = d
		P = k
		Q = l
		goto e
	}
	aF = bV
	aG = 1118
	goto h
cl:
	iZ = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	A = iZ
	goto cm
cn:
	i0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[421])))
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e2 == 0 {
		goto co
	}
	i2 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, A, e1)
	a = m.M
	aa = i2
cp:
	if aa != 0 {
		goto cq
	}
	e3 = 0
	aL = e
	H = A
	aM = d
	aN = k
	aO = l
	aP = 1119
	aQ = d
	aR = e3
	aS = e3
	goto g
co:
	i3 = m.Env.PyObject_GetAttr(m, A, e1)
	a = m.M
	aa = i3
	goto cp
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e4 {
		goto aF
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	n = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	if n == 0 {
		aF = 0
		aG = 1119
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fa + 1
cr:
	i6 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[414])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fc == 0 {
		goto cs
	}
	i8 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	ab = i8
ct:
	if ab != 0 {
		goto cu
	}
	ga = e
	gb = n
	gc = d
	gd = k
	ge = l
	gf = 1120
	gg = n
	gh = 0
	goto bf
cs:
	i9 = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	ab = i9
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	bc = m.Env.PyObject_VectorcallMethod(m, jb, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	if bc == 0 {
		aF = n
		aG = 1120
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, jd, b+112, int32(-2147483644), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if fk != 0 {
		K = e
		L = n
		N = fk
		O = d
		P = k
		Q = l
		goto e
	}
	aF = n
	aG = 1121
	goto h
bc:
	jm = m.Env.PyObject_GetAttr(m, B, fp)
	a = m.M
	o = jm
	goto bd
bh:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cw
	}
	jp = m.G22
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fw, jq)
	a = m.M
	if jr == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fx = Fn3476(m, b4)
	a = m.M
	if fx == 0 {
		goto M
	}
	C = fx
	goto W
bi:
	jv = m.Env.PyObject_GetAttr(m, C, fy)
	a = m.M
	D = jv
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fD + 1
cx:
	fE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fE + 1
cy:
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fF {
		goto aM
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	aJ = b5
	ad = b6
	fH = b + 112
	fI = 1
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ae = m.Env.PyObject_VectorcallMethod(m, jz, b+112, int32(-2147483646), int32(0))
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fN {
		goto aN
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aN:
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto aO
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aP
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	bd = 0
	if ae == 0 {
		g = bd
		h = 1102
		goto a
	}
	fT = 0
	af = Fn3601(m, ae, fT, fT)
	a = m.M
	if af == 0 {
		cd = bd
		ce = ae
		cf = 0
		cg = 1102
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto aQ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
cz:
	jA = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[409])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fY == 0 {
		goto cA
	}
	jC = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	G = jC
cB:
	fZ = 1103
	if G != 0 {
		goto cC
	}
	f0 = 0
	gw = bd
	gx = c
	gy = f0
	gz = f0
	gA = af
	gB = fZ
	goto K
cA:
	jD = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	G = jD
	goto cB
cC:
	jE = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[414])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if f2 == 0 {
		goto cD
	}
	jG = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	ag = jG
cE:
	if ag != 0 {
		goto cF
	}
	be = 0
	aL = bd
	H = c
	aM = be
	aN = be
	aO = af
	aP = fZ
	aQ = be
	aR = be
	aS = G
	goto g
cD:
	jH = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	ag = jH
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f3 = m.Env.PyObject_VectorcallMethod(m, jJ, b+112, int32(-2147483644), int32(0))
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	f6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto aT
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	b8 = 0
	if f3 == b8 {
		goto aW
	}
	b9 = 0
	K = b9
	L = b8
	N = f3
	O = b9
	P = b9
	Q = af
	goto e
}
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, c0, hu, bd, c1, b0, c2, b1, c3, hv, hw, b2, c4, b3, c5 int32
	var be, hx, hy, hz, hA, hB, c6, b4, b5, c7, hC, c8, c9, b6, Z, aa int32
	var hD, hE, hF, hG, da, b7, bf, F, hH, hI, db, hJ, ab, dc, hK, hL int32
	var e, b8, aA, dd, de, d, b9, bg, aB, hM, hN, hO, hP, ca, df, G int32
	var dg, hQ, dh, hR, hS, hT, cb, di, dj, dk, hU, cc, hV, aC, dl, dm int32
	var hW, hX, hY, dn, p, hZ, do, h0, dp, h1, h2, f, bh, dq, dr, ds int32
	var h3, cd, h4, aD, dt, du, h5, h6, h7, dv, q, h8, h9, ce, cf, dw int32
	var dx, dy, dz, aE, dA, ac, dB, ia, ib, H, dC, dD, dE, dF, dG, ic int32
	var cg, id, aF, dH, dI, ie, ig, ih, dJ, r, ii, dK, ij, dL, ik, il int32
	var s, dM, dN, dO, im, in, ch, ci, dP, dQ, dR, dS, ad, aG, dT, dU int32
	var dV, ae, dW, dX, dY, dZ, d0, io, ip, cj, ck, d1, d2, d3, d4, af int32
	var I, d5, d6, d7, iq, J, d8, c, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, bi, ej, ek, el, em, cl, en, ir, cm, is, aH, eo, ep, it int32
	var iu, iv, eq, t, iw, er, ix, es, iy, iz, ag, cn, co, cp, cq, cr int32
	var et, eu, ev, ew, ex, iA, cs, iB, aI, ey, ez, iC, iD, iE, eA, u int32
	var iF, eB, iG, eC, iH, iI, ah, bj, eD, eE, eF, eG, eH, iJ, ct, iK int32
	var aJ, eI, eJ, iL, iM, iN, eK, v, iO, eL, iP, eM, iQ, iR, g, eN int32
	var eO, iS, eP, iT, eQ, iU, iV, K, iW, iX, cu, cv, eR, eS, eT, eU int32
	var eV, L, eW, ai, iY, N, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var cw, e7, e8, e9, fa, fb, iZ, i0, O, fc, i1, i2, aj, fd, fe, ff int32
	var fg, fh, cx, aK, h, fi, fj, i3, i4, i5, i6, w, i7, fk, i8, fl int32
	var i9, ja, i, jb, fm, fn, jc, fo, jd, fp, je, jf, x, jg, jh, ji int32
	var cy, cz, fq, fr, fs, ft, aL, fu, fv, P, jj, Q, fw, fx, fy, fz int32
	var fA, fB, fC, fD, jk, fE, jl, jm, jn, jo, jp, y, jq, fF, jr, fG int32
	var js, jt, j, ju, cA, fH, fI, jv, fJ, jw, fK, jx, jy, R, jz, jA int32
	var jB, cB, cC, fL, fM, fN, fO, fP, fQ, ak, bk, jC, S, fR, fS, fT int32
	var fU, fV, fW, fX, fY, cD, fZ, f0, f1, jD, jE, jF, jG, k, jH, f2 int32
	var bl, jI, jJ, jK, f3, z, f4, jL, jM, jN, f5, aM, f6, f7, jO, jP int32
	var cE, cF, f8, f9, ga, gb, aN, gc, cG, gd, aO, ge, gf, gg, gh, bm int32
	var cH, gi, gj, gk, aP, gl, cI, cJ, cK, gm, bn, bo, bp, bq, br, bs int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var bt, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, gP, cV, cW, cX, gQ, gR, gS, gT, gU, gV int32
	var cY, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, gW, gX, bE, bF, T int32
	var bG, bH, bI, bJ, bK, bL, gY, gZ, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var aQ, al, am, an, ao, ap, aq, ar, as, g0, g1, at, au, av, aw, ax int32
	var ay, az, aR, aS, aT, aU, aV, aW, aX, g2, g3, U, aY, aZ, a0, a1 int32
	var a2, g4, g5, a3, a4, a5, a6, a7, g6, g7, a8, bU, a9, ba, g8, cZ int32
	var g9, ha, l, n, o, hb, A, B, C, D, hc, hd, V, W, X, Y int32
	var he, hf, hg, hh, hi, hj, E, bV, hk, hl, bW, hm, hn, bb, bX, jQ int32
	var jR, jS, bY, ho, hp, bZ, hq, hr, hs, bc int32
	var jT int64
	_, _ = hz, jS
	ht = m.G0
	b = ht - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	c0 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hu
	jT = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jT
	if l3 == 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto d
	}
	if bd == 0 {
		goto E
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aM
	case 1:
		goto F
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 79274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 27635
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, be+124861, b)
	a = m.M
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bZ == 0 {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hq {
		goto k
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hr
	if hr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
k:
	hs = m.G1
	Fn5700(m, hs+79223, 1927, hs+3818)
	a = m.M
	bc = 0
f:
	m.G0 = b + 96
	return bc
d:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bY == 0 {
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ho {
		goto e
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hp
	if hp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX + 79274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX + 27635
	jQ = m.G15
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bX+124861, b+32)
	a = m.M
	goto d
aP:
	bb = Z + 2
	goto b
aQ:
	bb = Z + 3
	goto b
g:
	b7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[427])))
	db = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[428])))
	ab = Fn5679(m, hI, b+80, db, hJ, db)
	a = m.M
	if ab != 0 {
		goto aR
	}
	dc = m.G1
	Fn5700(m, dc+79223, 1928, dc+3818)
	a = m.M
	E = 0
h:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bV == 0 {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hk {
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hl
	if hl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		bc = E
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hm {
		bc = E
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hn
	if hn != 0 {
		bc = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bc = E
	goto f
G:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		b6 = l2
		goto aS
	}
	b4 = l2
	b5 = b + 64 + l2<<2
	c7 = c6
aT:
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if hC == 0 {
		bb = b4
		goto b
	}
	c8 = b4 + 1
	c9 = c7 + -1
	if c9 != 0 {
		b4 = c8
		b5 = b5 + 4
		c7 = c9
		goto aT
	}
	b6 = c8
aS:
	if uint32(l2+1) < 3 {
		goto g
	}
	Z = b6
	aa = b + 64 + b6<<2
aU:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hD == 0 {
		bb = Z
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hE != 0 {
		goto aV
	}
	bb = Z + 1
	goto b
aM:
	hA = m.G1
	hB = Fn5903(m, l3, c1, b+80, b+64, l2, bd, hA+79274)
	a = m.M
	if hB < 0 {
		goto d
	}
	goto G
E:
	if l2 != 2 {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	goto g
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	hv = m.G1
	hw = Fn5903(m, l3, c1, b+80, b+64, l2, bd, hv+79274)
	a = m.M
	if hw < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto G
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	goto F
aV:
	hF = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hF == 0 {
		goto aP
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if hG == 0 {
		goto aQ
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto aU
	}
	goto g
aR:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[426])))
	e = Fn5680(m, ab, hL)
	a = m.M
	if e != 0 {
		goto a0
	}
	b8 = 0
	cn = ab
	co = b8
	cp = 1928
	cq = b8
	cr = b8
H:
	bn = cn
	bo = 0
	bp = co
	bq = cp
	br = cq
	bs = cr
m:
	gn = bn
	gp = bo
	gq = 0
	gr = bp
	gs = bq
	gt = br
	gu = bs
a1:
	gv = gn
	gw = 0
	gx = gp
	gy = gq
	gz = gr
	gA = gs
	gB = gt
	gC = gu
a2:
	gD = 0
	bt = gv
	gE = gw
	gF = gx
	gG = gy
	gH = gD
	gI = gD
	gJ = gz
	gK = gA
	gL = gB
	gM = gC
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gN {
		goto I
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gO
	if gO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	cL = gE
	cM = gF
	cN = gG
	cO = gH
	cP = gI
	cQ = gJ
	cR = gK
	cS = gM
	cT = gL
a4:
	cU = 0
	if cM == cU {
		bE = cU
		bF = cL
		T = cN
		bG = cO
		bH = cP
		bI = cQ
		bJ = cR
		bK = cS
		bL = cT
		goto n
	}
	bu = cU
	bv = cL
	bw = cM
	bx = cN
	by = cO
	bz = cP
	bA = cQ
	bB = cR
	bC = cS
	bD = cT
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bE = bu
	bF = bv
	T = bx
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
n:
	if T == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	bM = bF
	bN = bE
	bO = bG
	bP = bH
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
J:
	if bM == 0 {
		at = bN
		au = bO
		av = bP
		aw = bQ
		ax = bR
		ay = bS
		az = bT
		goto i
	}
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
p:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
i:
	if au == 0 {
		U = at
		aY = av
		aZ = aw
		a0 = ax
		a1 = ay
		a2 = az
		goto q
	}
	aR = at
	aS = au
	aT = av
	aU = aw
	aV = ax
	aW = ay
	aX = az
K:
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	U = aR
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
q:
	if U == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if aY == 0 {
		a8 = aZ
		bU = a0
		a9 = a1
		ba = a2
		goto s
	}
	a3 = aY
	a4 = aZ
	a5 = a0
	a6 = a1
	a7 = a2
L:
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g6 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g7
	if g7 != 0 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a8 = a4
	bU = a5
	a9 = a6
	ba = a7
s:
	g8 = m.G1
	Fn5700(m, g8+79223, bU, g8+3818)
	a = m.M
	cZ = 0
	if e == cZ {
		V = cZ
		W = a8
		X = a9
		Y = ba
		goto t
	}
	A = cZ
	B = a8
	C = a9
	D = ba
c:
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hc {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hd
	if hd != 0 {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = A
	W = B
	X = C
	Y = D
t:
	if Y == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if X == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if W == 0 {
		E = V
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hi {
		E = V
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hj
	if hj != 0 {
		E = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = V
	goto h
a:
	hb = m.G1
	Fn5700(m, hb+79223, l, hb+3818)
	a = m.M
	A = 0
	B = n
	C = o
	D = d
	goto c
M:
	ha = 0
	l = g9
	n = ha
	o = ha
	goto a
N:
	g9 = 1931
	goto M
w:
	aQ = 0
	al = f
	am = aQ
	an = aQ
	ao = aQ
	ap = aQ
	aq = 1932
	ar = aQ
	as = d
	goto p
O:
	cY = 0
	bu = gQ
	bv = gR
	bw = gS
	bx = cY
	by = gT
	bz = gU
	bA = cY
	bB = gV
	bC = cY
	bD = d
	goto a5
x:
	gQ = cV
	gR = f
	gS = H
	gT = 0
	gU = cW
	gV = cX
	goto O
P:
	gP = 0
	cV = gP
	cW = gP
	cX = 1932
	goto x
j:
	l = 1934
	n = 0
	o = c
	goto a
a6:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto R
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	if bf == ag {
		goto S
	}
	ex = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[429])))
	cs = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[430])))
	iB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cs, iB)
	a = m.M
	if aI == 0 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ey {
		u = aI
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey + 1
	u = aI
T:
	iF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[431])))
	iG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eC == 0 {
		goto a8
	}
	iH = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	ah = iH
a9:
	if ah != 0 {
		goto ba
	}
	bj = 0
	al = u
	am = bj
	an = bj
	ao = bj
	ap = bj
	aq = 1934
	ar = c
	as = d
	goto p
a0:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
	if aA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		g9 = 1930
		goto M
	}
	b9 = 1930
	bg = 0
	aB = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[432])))
	hN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[433])))
	hO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[429])))
	hP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[434])))
	ca = Fn5688(m, aB+858344, bg, hM, bg, hN, hO, hP)
	a = m.M
	if ca == 0 {
		df = 0
		cn = d
		co = df
		cp = b9
		cq = bg
		cr = df
		goto H
	}
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		dg = 0
		bn = d
		bo = ca
		bp = dg
		bq = b9
		br = bg
		bs = dg
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ca
	dh = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[435])))
	hT = m.Env.PyDict_SetItem(m, d, hS, G)
	a = m.M
	if !(dh <= hT) {
		cb = 0
		gn = d
		gp = cb
		gq = G
		gr = cb
		gs = b9
		gt = dh
		gu = cb
		goto a1
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dk = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[429])))
	cc = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[436])))
	hV = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cc, hV)
	a = m.M
	if aC == 0 {
		goto bb
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		p = aC
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl + 1
	p = aC
W:
	hZ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[437])))
	h0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dp == 0 {
		goto bc
	}
	h1 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, p, do)
	a = m.M
	f = h1
bd:
	if f != 0 {
		goto be
	}
	bh = 0
	gQ = bh
	gR = bh
	gS = p
	gT = bh
	gU = bh
	gV = 1931
	goto O
bb:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bf
	}
	hW = m.G22
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dm, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dn = Fn5703(m, cc)
	a = m.M
	if dn == 0 {
		goto N
	}
	p = dn
	goto W
bc:
	h2 = m.Env.PyObject_GetAttr(m, p, do)
	a = m.M
	f = h2
	goto bd
be:
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	ds = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[429])))
	cd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[438])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h3, cd, h4)
	a = m.M
	if aD == 0 {
		goto bg
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		q = aD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt + 1
	q = aD
Y:
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h9 = m.G12
	if h8 == h9 {
		goto bh
	}
	aE = q
	dA = b + 84
	ac = 0
	dB = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ib
	H = Fn5687(m, aE, dA, dB)
	a = m.M
	if ac == 0 {
		goto z
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto z
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	if H == 0 {
		goto w
	}
	dG = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[429])))
	cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[436])))
	id = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ic, cg, id)
	a = m.M
	if aF == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		r = aF
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	r = aF
aa:
	ii = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[440])))
	ij = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dL == 0 {
		goto bk
	}
	ik = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, r, dK)
	a = m.M
	s = ik
bl:
	dM = 1932
	if s != 0 {
		goto bm
	}
	cV = r
	cW = 0
	cX = dM
	goto x
bg:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bn
	}
	h5 = m.G22
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, du, h6)
	a = m.M
	if h7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dv = Fn5703(m, cd)
	a = m.M
	if dv == 0 {
		goto w
	}
	q = dv
	goto Y
bh:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dw {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dw + 1
bo:
	dx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dx + 1
bp:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	aE = ce
	dA = b + 80
	ac = cf
	dB = 2
	goto bi
bj:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bq
	}
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dI, ig)
	a = m.M
	if ih == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dJ = Fn5703(m, cg)
	a = m.M
	if dJ == 0 {
		goto P
	}
	r = dJ
	goto aa
bk:
	il = m.Env.PyObject_GetAttr(m, r, dK)
	a = m.M
	s = il
	goto bl
bm:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G12
	if im == in {
		goto br
	}
	ad = 0
	aG = s
	dT = b + 84
	dU = -2147483648
bs:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn5687(m, aG, dT, dU)
	a = m.M
	if ad == dV {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		goto ad
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	if ae != 0 {
		goto bt
	}
	d0 = 0
	cV = d0
	cW = d0
	cX = dM
	goto x
br:
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dQ + 1
bv:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	ad = ci
	aG = ch
	dT = b + 80
	dU = 1
	goto bs
bt:
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G12
	if io == ip {
		goto bw
	}
	af = f
	I = 0
	d5 = -2147483647
	d6 = b + 80 | 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iq
	J = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[442])))
	if J == 0 {
		ej = af
		ek = H
		el = I
		em = ae
		goto by
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
bz:
	c = m.Env.PyObject_Vectorcall(m, af, d6, d5, J)
	a = m.M
	if I == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto af
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto ai
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	if c != 0 {
		goto bA
	}
	bi = 0
	ej = bi
	ek = bi
	el = bi
	em = bi
by:
	cl = 0
	cL = ej
	cM = ek
	cN = el
	cO = em
	cP = cl
	cQ = cl
	cR = 1931
	cS = cl
	cT = d
	goto a4
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d1 + 1
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = d2 + 1
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	af = cj
	I = ck
	d5 = 2
	d6 = b + 80
	goto bx
bA:
	en = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[429])))
	cm = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[443])))
	is = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cm, is)
	a = m.M
	if aH == 0 {
		goto bD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		t = aH
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eo + 1
	t = aH
ak:
	iw = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[431])))
	ix = *(*int32)(unsafe.Add(a, uint32(t)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if es == 0 {
		goto bE
	}
	iy = m.T0[es].(func(*base.Module, int32, int32) int32)(m, t, er)
	a = m.M
	ag = iy
bF:
	if ag != 0 {
		goto a6
	}
	cn = t
	co = 0
	cp = 1934
	cq = d
	cr = c
	goto H
bD:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto bG
	}
	it = m.G22
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, ep, iu)
	a = m.M
	if iv == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	eq = Fn5703(m, cm)
	a = m.M
	if eq == 0 {
		goto j
	}
	t = eq
	goto ak
bE:
	iz = m.Env.PyObject_GetAttr(m, t, er)
	a = m.M
	ag = iz
	goto bF
al:
	l = 1936
	n = 0
	o = c
	goto a
C:
	gm = 0
	aR = gm
	aS = cI
	aT = gm
	aU = cJ
	aV = cK
	aW = c
	aX = d
	goto K
bH:
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fb + 1
bI:
	iZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	i0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[444])))
	if O != 0 {
		goto bJ
	}
	fh = F
bK:
	cx = 0
	at = cx
	au = fh
	av = cx
	aw = cx
	ax = 1940
	ay = c
	az = d
	goto i
S:
	eH = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[429])))
	ct = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[436])))
	iK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, ct, iK)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		v = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI + 1
	v = aJ
am:
	iO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[445])))
	iP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if eM == 0 {
		goto bM
	}
	iQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	g = iQ
bN:
	if g != 0 {
		goto bO
	}
	a3 = v
	a4 = 0
	a5 = 1936
	a6 = c
	a7 = d
	goto L
a7:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bP
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, ez, iD)
	a = m.M
	if iE == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	eA = Fn5703(m, cs)
	a = m.M
	if eA == 0 {
		goto j
	}
	u = eA
	goto T
a8:
	iI = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	ah = iI
	goto a9
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	if bf != ah {
		goto bH
	}
	goto S
bL:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto bQ
	}
	iL = m.G22
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, eJ, iM)
	a = m.M
	if iN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eK = Fn5703(m, ct)
	a = m.M
	if eK == 0 {
		goto al
	}
	v = eK
	goto am
bM:
	iR = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	g = iR
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eN {
		goto ap
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eO
	if eO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	iS = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[446])))
	iT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eQ == 0 {
		goto bR
	}
	iU = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	K = iU
bS:
	if K != 0 {
		goto bT
	}
	cI = g
	cJ = 0
	cK = 1937
	goto C
bR:
	iV = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	K = iV
	goto bS
bT:
	iW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iX = m.G12
	if iW == iX {
		goto bU
	}
	eV = b + 80 | 4
	L = 0
	eW = -2147483647
	ai = g
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	iY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[447])))
	if N == 0 {
		e7 = L
		e8 = ai
		e9 = K
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eX + 1
bX:
	eY = m.Env.PyObject_Vectorcall(m, ai, eV, eW, N)
	a = m.M
	if L == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		goto ar
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e5 {
		goto as
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	if eY != 0 {
		goto bY
	}
	cw = 0
	e7 = cw
	e8 = cw
	e9 = cw
bW:
	fa = 0
	bM = e7
	bN = fa
	bO = e8
	bP = e9
	bQ = fa
	bR = 1936
	bS = c
	bT = d
	goto J
bU:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eR {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eR + 1
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eS {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eS + 1
b0:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	eV = b + 80
	L = cv
	eW = 2
	ai = cu
	goto bV
bY:
	A = eY
	B = 0
	C = c
	D = d
	goto c
b1:
	aK = 0
	h = Fn5898(m, aj, aK, aK)
	a = m.M
	if h != 0 {
		goto b2
	}
	bn = aj
	bo = aK
	bp = 0
	bq = 1943
	br = d
	bs = c
	goto m
bJ:
	fc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fc + 1
b3:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[448])))
	aj = m.Env.PyObject_VectorcallMethod(m, i2, b+80, int32(-2147483646), O)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if aj != 0 {
		goto b1
	}
	fh = 0
	goto bK
b2:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	i3 = m.G27
	if h != i3 {
		goto b4
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[436])))
	i6 = m.G27
	w = Fn5681(m, i5)
	a = m.M
	if w != 0 {
		goto b5
	}
	l = 1945
	n = i6
	o = c
	goto a
ax:
	bn = k
	bo = aK
	bp = h
	bq = f2
	br = d
	bs = c
	goto m
b6:
	gk = 1945
	aP = 0
	gl = m.G27
	if aL == aP {
		aR = aP
		aS = x
		aT = P
		aU = gl
		aV = gk
		aW = c
		aX = d
		goto K
	}
	bt = aL
	gE = aP
	gF = aP
	gG = aP
	gH = x
	gI = P
	gJ = gl
	gK = gk
	gL = d
	gM = c
	goto a3
b4:
	jm = m.G31
	if h != jm {
		goto b7
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[436])))
	jp = m.G31
	y = Fn5681(m, jo)
	a = m.M
	if y != 0 {
		goto b8
	}
	l = 1949
	n = jp
	o = c
	goto a
b5:
	i7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[445])))
	i8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fl == 0 {
		goto b9
	}
	i9 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, w, fk)
	a = m.M
	i = i9
ca:
	jb = m.G27
	if i != 0 {
		goto cb
	}
	cI = w
	cJ = jb
	cK = 1945
	goto C
b9:
	ja = m.Env.PyObject_GetAttr(m, w, fk)
	a = m.M
	i = ja
	goto ca
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	jc = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[449])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fp == 0 {
		goto cc
	}
	je = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, fo)
	a = m.M
	x = je
cd:
	jg = m.G27
	if x != 0 {
		goto ce
	}
	a3 = i
	a4 = jg
	a5 = 1946
	a6 = c
	a7 = d
	goto L
cc:
	jf = m.Env.PyObject_GetAttr(m, e, fo)
	a = m.M
	x = jf
	goto cd
ce:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = m.G12
	if jh == ji {
		goto cf
	}
	aL = 0
	fu = -2147483647
	fv = b + 80 | 4
	P = i
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	jj = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[447])))
	if Q == 0 {
		goto b6
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw + 1
ch:
	fx = m.Env.PyObject_Vectorcall(m, P, fv, fu, Q)
	a = m.M
	Fn5650(m, aL)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto aB
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	jk = m.G27
	if fx != 0 {
		A = fx
		B = jk
		C = c
		D = d
		goto c
	}
	fE = m.G1
	Fn5700(m, fE+79223, 1945, fE+3818)
	a = m.M
	jl = m.G27
	A = 0
	B = jl
	C = c
	D = d
	goto c
cf:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto aC
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	aL = cz
	fu = 2
	fv = b + 80
	P = cy
	goto cg
b7:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[450])))
	k = Fn5681(m, jG)
	a = m.M
	if k != 0 {
		goto ck
	}
	l = 1953
	n = h
	o = c
	goto a
b8:
	jq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[445])))
	jr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fG == 0 {
		goto cl
	}
	js = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, y, fF)
	a = m.M
	j = js
cm:
	ju = m.G31
	if j != 0 {
		goto cn
	}
	cA = 0
	al = y
	am = cA
	an = cA
	ao = cA
	ap = ju
	aq = 1949
	ar = c
	as = d
	goto p
cl:
	jt = m.Env.PyObject_GetAttr(m, y, fF)
	a = m.M
	j = jt
	goto cm
cn:
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	jv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[451])))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fK == 0 {
		goto co
	}
	jx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, e, fJ)
	a = m.M
	R = jx
cp:
	jz = m.G31
	if R != 0 {
		goto cq
	}
	cI = j
	cJ = jz
	cK = 1950
	goto C
co:
	jy = m.Env.PyObject_GetAttr(m, e, fJ)
	a = m.M
	R = jy
	goto cp
cq:
	jA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jB = m.G12
	if jA == jB {
		goto cr
	}
	fP = b + 80 | 4
	fQ = -2147483647
	ak = j
	bk = 0
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	jC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[447])))
	if S == 0 {
		fZ = R
		f0 = ak
		f1 = bk
		goto ct
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fR + 1
cu:
	fS = m.Env.PyObject_Vectorcall(m, ak, fP, fQ, S)
	a = m.M
	Fn5650(m, bk)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	if fS != 0 {
		goto cv
	}
	cD = 0
	fZ = cD
	f0 = cD
	f1 = cD
ct:
	jD = m.G31
	bM = fZ
	bN = 0
	bO = f0
	bP = f1
	bQ = jD
	bR = 1949
	bS = c
	bT = d
	goto J
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fL {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fL + 1
cw:
	fM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fM {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fM + 1
cx:
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto aH
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	fP = b + 80
	fQ = 2
	ak = cB
	bk = cC
	goto cs
cv:
	jE = m.G31
	A = fS
	B = jE
	C = c
	D = d
	goto c
ck:
	jH = m.G1
	f2 = 1953
	bl = m.Env.PyObject_Repr(m, bf)
	a = m.M
	if bl == 0 {
		goto ax
	}
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[452])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jK = m.G27
	if jJ == jK {
		z = bl
		goto cy
	}
	f3 = Fn6024(m, bl, jI)
	a = m.M
	if f3 == 0 {
		goto ax
	}
	z = f3
cy:
	f4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aM = Fn5912(m, b+80, 3, jN+45, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if aM == 0 {
		gv = k
		gw = z
		gx = aK
		gy = 0
		gz = h
		gA = f2
		gB = d
		gC = c
		goto a2
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto aI
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	jO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G12
	if jO == jP {
		goto cz
	}
	aN = k
	gc = b + 76
	cG = 0
	gd = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aO = Fn5687(m, aN, gc, gd)
	a = m.M
	Fn5650(m, cG)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aK:
	bm = 1953
	if aO == 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	cH = 0
	Fn5735(m, aO, cH, cH, cH)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gi {
		l = bm
		n = h
		o = c
		goto a
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gj
	if gj != 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	l = bm
	n = h
	o = c
	goto a
cz:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f8 + 1
cB:
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f9 + 1
cC:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	aN = cE
	gc = b + 72
	cG = cF
	gd = 2
	goto cA
}
func Fn7643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, gh, b, ch, bm, bn, ci, bo, cj, bp, ck, gi, gj, cl, gk, cm int32
	var gl, cn, aJ, gm, bq, gn, aK, co, br, bs, cp, bt, cq, gp, cr, gq int32
	var cs, ai, gr, ct, cu, gs, gt, gu, X, aL, q, cv, bu, aj, gv, bv int32
	var Q, gw, cw, bw, cx, bx, cy, gx, by, D, E, cz, cA, gy, bz, gz int32
	var ak, cB, cC, gA, gB, gC, cD, F, gD, gE, aM, bA, cE, cF, cG, cH int32
	var cI, al, cJ, cK, gF, aN, cL, cM, aO, cN, cO, r, cP, gG, gH, cQ int32
	var cR, bB, cS, gI, cT, bC, cU, cV, am, gJ, gK, gL, gM, bD, cW, cX int32
	var cY, gN, gO, gP, aP, cZ, bE, c0, an, c1, u, aQ, c2, c3, bF, gQ int32
	var bG, H, c4, c5, c6, c7, aR, gR, c8, gS, gT, c9, da, db, dc, dd int32
	var gU, gV, gW, de, df, dg, dh, di, o, ao, dj, gX, gY, dk, dl, bH int32
	var dm, gZ, dn, bI, do, dp, ap, g0, g1, g2, g3, bJ, dq, dr, ds, g4 int32
	var g5, g6, bK, dt, bL, du, dv, bM, aq, dw, dx, bN, v, dy, dz, g7 int32
	var bO, bP, ar, dA, g8, g9, dB, dC, dD, dE, c, d, s, dF, ha, hb int32
	var dG, dH, bQ, dI, hc, dJ, aS, dK, dL, as, hd, he, hf, hg, dM, bR int32
	var dN, dO, dP, hh, hi, hj, aT, dQ, at, dR, bS, bT, dS, dT, dU, w int32
	var dV, dW, dX, bU, hk, bV, Y, bW, dY, dZ, d0, hl, d1, d2, hm, hn int32
	var ho, Z, hp, hq, d3, d4, g, e, bX, d5, d6, d7, d8, bY, bZ, hr int32
	var hs, A, R, d9, ht, hu, hv, hw, hx, au, av, ea, eb, b0, b1, ec int32
	var ed, S, aU, aV, aw, hy, hz, aa, ee, ef, eg, eh, ei, aW, ej, ek int32
	var el, hA, B, aX, em, ab, en, eo, ep, eq, b2, b3, hB, er, es, b4 int32
	var aY, et, p, ax, b5, ac, eu, ev, ew, ex, ey, b6, ad, ez, eA, eB int32
	var eC, eD, aZ, hC, hD, G, b7, T, eE, hE, hF, hG, hH, hI, a0, b8 int32
	var eF, eG, eH, eI, b9, ay, eJ, eK, hJ, hK, ae, eL, eM, eN, eO, eP int32
	var eQ, a1, eR, eS, af, eT, eU, a2, eV, eW, eX, eY, eZ, e0, ag, ca int32
	var cb, az, e1, e2, e3, e4, e5, aA, aB, aC, aD, aE, e6, e7, e8, e9 int32
	var fa, hL, fb, fc, hM, hN, hO, a3, a4, fd, x, y, z, a5, h, i int32
	var j, k, l, n, f, a6, fe, ff, fg, a7, fh, fi, fj, fk, fl, a8 int32
	var fm, fn, U, fo, hP, V, I, hQ, fp, hR, hS, hT, hU, hV, cc, fq int32
	var cd, fr, hW, fs, ce, ft, hX, hY, cf, fu, cg, hZ, fv, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, a9, W, aF, ib, ic, aG, fw, fx int32
	var fy, id, ie, aH, fz, fA, ah, fB, fC, t, C, fD, ba, fE, fF, fG int32
	var fH, fI, fJ, bb, fK, fL, bc, fM, fN, bd, fO, fP, fQ, fR, fS, J int32
	var K, L, N, O, P, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, be int32
	var f3, f4, bf, f5, f6, bg, f7, f8, f9, bh, ig, ih, ii, bi, ga, gb int32
	var bj, gc, gd, bk, ge, gf, gg, aI int32
	var ij, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gr, gu, gM, gP, gW, g3, g6, hg, hj, ho, hO, ii
	bl = 0
	gh = m.G0
	b = gh - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	ch = m.G1
	ij = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ik
	if l3 == bl {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto n
	}
	if bm == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 37548
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27635
	gr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aN
	}
	ct = ai + 6745
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aP
	}
	cu = 3
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, ai+124861, b)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bj == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bk == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	gg = m.G1
	Fn7487(m, gg+37517, 401, gg+1676)
	a = m.M
	aI = 0
g:
	m.G0 = b + 256
	return aI
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bi == 0 {
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ga {
		goto f
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gb
	if gb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh + 37548
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh + 27635
	ig = m.G15
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, bh+124861, b+176)
	a = m.M
	goto n
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cv
	bu = b + 212
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bv = gv
aR:
	Q = *(*int32)(unsafe.Add(a, uint32(bv)))
	if Q == 0 {
		goto aS
	}
	gw = m.G5
	if Q != gw {
		goto aT
	}
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cw != 0 {
		bv = cw
		goto aR
	}
	bw = 0
	by = bw
	D = bw
	E = bw
aU:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[457])))
	bz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[458])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bz, gz)
	a = m.M
	if ak == cz {
		goto aV
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		F = ak
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	F = ak
V:
	gD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gE = m.G12
	if gD == gE {
		goto aW
	}
	cI = 0
	al = F
	cJ = bu
	cK = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	gF = Fn7484(m, al, cJ, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gF
	aN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aN == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto q
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto W
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	r = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if r != 0 {
		goto aY
	}
	x = aO
	y = 0
	z = 404
b:
	a5 = 0
	h = x
	i = y
	j = a5
	k = a5
	l = a5
	n = a5
	f = z
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a6 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fg
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a7 == fg {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	if h == fj {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if a8 == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = U
	fo = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	hP = m.G15
	if fo == U {
		t = U
		C = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	I = *(*int32)(unsafe.Add(a, uint32(hP)))
	if V == I {
		goto v
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if fp&67108864 == 0 {
		goto aZ
	}
	hR = Fn7585(m, V, I)
	a = m.M
	cf = hR
X:
	if cf == 0 {
		t = U
		C = f
		goto c
	}
v:
	fu = m.G1
	Fn7487(m, fu+37517, f, fu+1676)
	a = m.M
	Fn7586(m, aj, b+252, b+244, b+248)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hZ = m.G27
	if cg != hZ {
		goto a0
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fv {
		W = q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fv + 1
	W = q
Y:
	aF = 422
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[459])))
	aG = m.Env.PyUnicode_Concat(m, ic, W)
	a = m.M
	if aG != 0 {
		goto a1
	}
	t = W
	C = aF
c:
	fD = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = by
	if ba == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if E == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bb == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bc == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto A
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN
	if fN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bd == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fQ {
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fR
	if fR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	fS = m.G1
	Fn7487(m, fS+37517, C, fS+1676)
	a = m.M
	J = 0
	K = i
	L = j
	N = k
	O = l
	P = n
h:
	if N == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f1 {
		goto H
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f2
	if f2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if be == 0 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bf == 0 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bg == 0 {
		aI = J
		goto g
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f7 {
		aI = J
		goto g
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8
	if f8 != 0 {
		aI = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = J
	goto g
Q:
	switch l2 + -2 {
	case 0:
		br = bl
		goto Z
	case 1:
		goto a2
	default:
		goto aM
	}
R:
	gi = m.G1
	gj = Fn7579(m, l3, l1+l2<<2, b+208, b+232, l2, bm, gi+37548)
	a = m.M
	if gj < 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cl != 0 {
		aJ = cl
		goto a3
	}
	gk = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cm {
		goto a4
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = cm + 1
a4:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	aJ = cn
a3:
	if 1 < uint32(l2) {
		X = aJ
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b+232+l2<<2)))
	if gm == 0 {
		f9 = l2
		goto U
	}
	bq = l2 + 1
	if bq == 2 {
		X = aJ
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b+232+bq<<2)))
	if gn == 0 {
		f9 = bq
		goto U
	}
	X = aJ
	goto d
S:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	goto R
T:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bo
	goto S
aL:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	goto T
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cp + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cq + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bt
	if br != 0 {
		X = br
		goto d
	}
	gp = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < cr {
		goto ba
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = cr + 1
ba:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	X = cs
	goto d
a2:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aK
	br = aK
	goto Z
aN:
	ct = ai + 7219
	goto aO
aP:
	cu = 2
	goto aQ
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx + 1
bc:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cy {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
bd:
	gx = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	by = Q
	D = bx
	E = gx
	goto aU
aa:
	fd = 0
	x = fd
	y = fd
	z = 404
	goto b
aV:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto be
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cC, gB)
	a = m.M
	if gC == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cD = Fn7494(m, bz)
	a = m.M
	if cD == 0 {
		goto aa
	}
	F = cD
	goto V
aW:
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aM
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cE + 1
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cF + 1
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cI = aM
	al = bA
	cJ = b + 208
	cK = 2
	goto aX
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gG = m.G13
	if cP == gG {
		goto bh
	}
	gH = m.G14
	if cP != gH {
		goto bi
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cQ != 2 {
		am = cQ
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		cT = cR
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
	gI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cT = gI
bj:
	bC = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cU + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	an = bB
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c1 <= 1073741823 {
		goto bl
	}
	o = an
	ao = b + 252
i:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gX = m.G13
	if dj == gX {
		goto bm
	}
	gY = m.G14
	if dj != gY {
		goto bn
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dk != 2 {
		ap = dk
		goto ae
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dm {
		dn = dl
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dm + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = gZ
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bI)))
	if do <= 1073741823 {
		dv = do
		bM = bI
		goto af
	}
	aq = bI
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		c = aq
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx == 0 {
		dD = o
		dE = aq
		goto ah
	}
	c = aq
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ha = m.G13
	if dF == ha {
		goto bp
	}
	hb = m.G14
	if dF != hb {
		goto bq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dG != 2 {
		as = dG
		goto ai
	}
	dH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dI {
		dJ = dH
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dI + 1
	hc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dJ = hc
br:
	aS = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dK + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aS
	bS = aS
	bT = bQ
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto ak
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = bS
	e = bT
bt:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
	d5 = 406
	d6 = Fn7613(m, d, aL)
	a = m.M
	if bX <= d6 {
		goto bu
	}
	h = bX
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = d5
	goto a
k:
	x = a3
	y = 0
	z = a4
	goto b
al:
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	o = dg
	ao = di
	goto i
bl:
	de = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	df = b + 252
	if de != 0 {
		o = an
		ao = df
		goto i
	}
	dg = an
	dh = r
	di = df
	goto al
bi:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = u
	aQ = 403
	if u == 0 {
		a3 = aO
		a4 = aQ
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c2 {
		goto am
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	if c3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bF
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	H = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if H == bF {
		c5 = bF
		goto bv
	}
	c4 = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	if c4 != 0 {
		goto bw
	}
	c5 = 1
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto an
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aR
	gR = Fn7596(m)
	a = m.M
	if gR == aR {
		goto bx
	}
	x = H
	y = aR
	z = aQ
	goto b
by:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
bz:
	bE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	c0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c0 {
		an = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
	an = aP
	goto ad
ac:
	if am < 3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	gJ = m.G1
	gK = m.G9
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+124945, b+128)
	a = m.M
	x = aO
	y = 0
	z = 403
	goto b
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cV == 2 {
		goto by
	}
	am = cV
	goto ac
bA:
	bD = 0
	cW = 403
	if am < bD {
		a3 = bD
		a4 = cW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	cX = m.G1
	if am != 0 {
		goto bB
	}
	cY = 27635
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX + cY
	gN = m.G9
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cX+53039, b+144)
	a = m.M
	x = bD
	y = 0
	z = cW
	goto b
bB:
	cY = 125320
	goto bC
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	dc = m.G1
	if H != 0 {
		goto bD
	}
	dd = 27635
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc + dd
	gU = m.G9
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dc+53039, b+160)
	a = m.M
	x = H
	y = aR
	z = aQ
	goto b
bw:
	c8 = 0
	gS = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	gT = Fn7594(m, gS)
	a = m.M
	if gT < c8 {
		x = H
		y = c8
		z = aQ
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(c9 <= 1073741823) {
		o = H
		ao = b + 244
		goto i
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	db = b + 244
	if da == 0 {
		dg = H
		dh = u
		di = db
		goto al
	}
	o = H
	ao = db
	goto i
bD:
	dd = 125320
	goto bE
ao:
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto ap
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	fa = 0
	hL = Fn7596(m)
	a = m.M
	if hL != 0 {
		a3 = fa
		a4 = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e7
	fb = m.G1
	if bP != 0 {
		goto bF
	}
	fc = 27635
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb + fc
	hM = m.G9
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, fb+53039, b+112)
	a = m.M
	x = fa
	y = 0
	z = bN
	goto b
e:
	e6 = 0
	h = aA
	i = aB
	j = e6
	k = aC
	l = e6
	n = aD
	f = aE
	goto a
K:
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	e3 = 0
	if ag == e3 {
		goto L
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	aA = 0
	aB = e3
	aC = ca
	aD = cb
	aE = 403
	goto e
ah:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	c = dE
	goto j
bn:
	bN = 403
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v == 0 {
		a3 = o
		a4 = bN
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bP
	if bP != 0 {
		goto bH
	}
	e7 = 0
	goto ao
af:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dv + 1
	aq = bM
	goto ag
bI:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bK
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dt {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dt + 1
bJ:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	du = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= du {
		aq = bL
		goto ag
	}
	dv = du
	bM = bL
	goto af
ae:
	if ap < 3 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	g0 = m.G1
	g1 = m.G9
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+124945, b+80)
	a = m.M
	x = o
	y = 0
	z = 403
	goto b
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dp == 2 {
		goto bI
	}
	ap = dp
	goto ae
bK:
	bJ = 0
	dq = 403
	if ap < bJ {
		x = o
		y = bJ
		z = dq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	dr = m.G1
	if ap != 0 {
		goto bL
	}
	ds = 27635
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr + ds
	g4 = m.G9
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, dr+53039, b+96)
	a = m.M
	x = o
	y = bJ
	z = dq
	goto b
bL:
	ds = 125320
	goto bM
bH:
	ar = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ar == 0 {
		e7 = 1
		goto ao
	}
	dA = 0
	g8 = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	g9 = Fn7594(m, g8)
	a = m.M
	if !(dA <= g9) {
		ag = v
		ca = dA
		cb = 0
		az = ar
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(dB <= 1073741823) {
		c = ar
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		c = ar
		goto j
	}
	dD = v
	dE = ar
	goto ah
bq:
	dU = 403
	w = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if w != 0 {
		goto bN
	}
	dV = 0
	aA = dV
	aB = dV
	aC = d
	aD = c
	aE = dU
	goto e
bO:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dQ + 1
bP:
	at = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = at
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		bS = at
		bT = aT
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dR + 1
	bS = at
	bT = aT
	goto aj
ai:
	if as < 3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hd = m.G1
	he = m.G9
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+124945, b+32)
	a = m.M
	dM = 0
	aA = dM
	aB = dM
	aC = d
	aD = c
	aE = 403
	goto e
bp:
	dL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dL == 2 {
		goto bO
	}
	as = dL
	goto ai
bQ:
	bR = 0
	dN = 403
	if !(bR <= as) {
		aA = bR
		aB = 0
		aC = d
		aD = c
		aE = dN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dO = m.G1
	if as != 0 {
		goto bR
	}
	dP = 27635
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO + dP
	hh = m.G9
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dO+53039, b+48)
	a = m.M
	aA = bR
	aB = 0
	aC = d
	aD = c
	aE = dN
	goto e
bR:
	dP = 125320
	goto bS
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bU
	hk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	Y = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Y == bU {
		dY = bU
		goto bT
	}
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
	if bW != 0 {
		goto bU
	}
	dY = 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto at
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	hl = Fn7596(m)
	a = m.M
	if hl != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if Y != 0 {
		goto bW
	}
	d2 = 27635
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	hm = m.G9
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, d1+53039, b+64)
	a = m.M
bV:
	Z = 0
	if Y == Z {
		h = Z
		i = Z
		j = Z
		k = d
		l = Z
		n = c
		f = dU
		goto a
	}
	ag = Z
	ca = d
	cb = c
	az = Y
	goto K
bU:
	hp = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hq = Fn7594(m, hp)
	a = m.M
	if hq < 0 {
		ag = w
		ca = d
		cb = c
		az = Y
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto au
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	g = bW
	e = Y
	goto bt
bW:
	d2 = 125320
	goto bX
bu:
	if d6 == 0 {
		goto av
	}
	d7 = 0
	d8 = Fn7613(m, e, aL)
	a = m.M
	if d7 <= d8 {
		goto bY
	}
	h = d7
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = d5
	goto a
av:
	hA = m.G5
	if X != hA {
		goto bZ
	}
	af = 0
aw:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eT + 1
b0:
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = by
	if a2 == 0 {
		goto M
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto M
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW
	if eW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	if D == 0 {
		goto N
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if E == 0 {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	J = q
	K = af
	L = g
	N = d
	O = e
	P = c
	goto h
bY:
	if d8 == 0 {
		goto av
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bY
	bZ = 407
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[460])))
	A = Fn7483(m, hs)
	a = m.M
	if A == 0 {
		h = 0
		i = bY
		j = g
		k = d
		l = e
		n = c
		f = bZ
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = R
	if R == 0 {
		h = A
		i = bY
		j = g
		k = d
		l = e
		n = c
		f = 409
		goto a
	}
	d9 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[461])))
	hv = m.Env.PyDict_SetItem(m, R, hu, aL)
	a = m.M
	if !(d9 <= hv) {
		h = A
		i = d9
		j = g
		k = d
		l = e
		n = c
		f = 409
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hx = m.G12
	if hw == hx {
		goto b1
	}
	S = A
	aU = -2147483646
	aV = bu
	aw = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = R
	aa = Fn7484(m, S, aV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aa
	Fn7470(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ee {
		goto ax
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ef
	if ef != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	if aa != 0 {
		goto b2
	}
	h = eg
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = bZ
	goto a
b1:
	au = *(*int32)(unsafe.Add(a, uint32(A)+8))
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eb + 1
b4:
	b0 = 3
	b1 = b + 208
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		S = au
		aU = b0
		aV = b1
		aw = av
		goto O
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		S = au
		aU = b0
		aV = b1
		aw = av
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	S = au
	aU = b0
	aV = b1
	aw = av
	goto O
b2:
	aW = 0
	Fn7520(m, aa, aW, aW, aW)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	h = aW
	i = el
	j = g
	k = d
	l = e
	n = c
	f = bZ
	goto a
bZ:
	B = Fn7644(m, X, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	aX = 412
	em = 0
	if B == 0 {
		h = em
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	ab = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
	if ab == 0 {
		h = em
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	en = 0
	eo = Fn7636(m, ab, B)
	a = m.M
	if !(en <= eo) {
		h = en
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ep {
		goto aA
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eq
	if eq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	if eo == b2 {
		goto b5
	}
	b3 = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	if b3 != 0 {
		goto b6
	}
	h = b2
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = aX
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	if ax == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b5
	ac = Fn7644(m, c, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ac
	eu = 413
	if ac == b5 {
		h = b5
		i = p
		j = g
		k = d
		l = e
		n = c
		f = eu
		goto a
	}
	ev = 0
	ew = Fn7613(m, ac, p)
	a = m.M
	if ew < ev {
		h = ev
		i = p
		j = g
		k = d
		l = e
		n = c
		f = eu
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b6
	if ew == b6 {
		af = p
		goto aw
	}
	ad = Fn7644(m, g, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ad
	ez = 414
	if ad == 0 {
		h = b6
		i = p
		j = g
		k = d
		l = e
		n = c
		f = ez
		goto a
	}
	eA = 0
	eB = Fn7613(m, ad, p)
	a = m.M
	if eB < eA {
		h = eA
		i = p
		j = g
		k = d
		l = e
		n = c
		f = ez
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	if eB == aZ {
		af = p
		goto aw
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[460])))
	G = Fn7483(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
	b7 = 416
	if G == 0 {
		h = aZ
		i = p
		j = g
		k = d
		l = e
		n = c
		f = b7
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = T
	if T != 0 {
		goto b7
	}
	h = aZ
	i = p
	j = g
	k = d
	l = e
	n = c
	f = 418
	goto a
aD:
	if 1073741823 < b4 {
		p = aY
		goto l
	}
	et = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	if et != 0 {
		p = aY
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = aY
	goto l
b5:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if er <= 1073741823 {
		goto b8
	}
	p = B
	goto l
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = hB
	aY = b3
	goto aD
b8:
	es = er + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	b4 = es
	aY = B
	goto aD
b7:
	eE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[463])))
	hG = m.Env.PyDict_SetItem(m, T, hF, p)
	a = m.M
	if !(eE <= hG) {
		h = eE
		i = p
		j = g
		k = d
		l = e
		n = c
		f = 418
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hI = m.G12
	if hH == hI {
		goto b9
	}
	b9 = 0
	ay = G
	eJ = -2147483646
	eK = bu
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b9
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	ae = Fn7484(m, ay, eK, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ae
	Fn7470(m, b9)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eQ
	if ae == eQ {
		h = eN
		i = p
		j = g
		k = d
		l = e
		n = c
		f = b7
		goto a
	}
	a1 = 0
	Fn7520(m, ae, a1, a1, a1)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	h = a1
	i = p
	j = g
	k = d
	l = e
	n = c
	f = b7
	goto a
b9:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eF + 1
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eH {
		goto aH
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eI
	if eI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	b9 = b8
	ay = a0
	eJ = 3
	eK = b + 208
	goto ca
bF:
	fc = 125320
	goto bG
aZ:
	hS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+84))
	if -1 < hT {
		goto m
	}
	if -1 < fp {
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hU&1073741824 == 0 {
		goto m
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if hV&64 == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cc == 0 {
		goto cd
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if fq < 1 {
		t = U
		C = f
		goto c
	}
	cd = cc + 16
	fr = fq
ce:
	hW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if hW == I {
		goto v
	}
	fs = fr + -1
	if fs == 0 {
		t = U
		C = f
		goto c
	}
	cd = cd + 4
	fr = fs
	goto ce
m:
	hY = m.Env.PyErr_GivenExceptionMatches(m, V, I)
	a = m.M
	cf = hY
	goto X
cd:
	ce = V
cf:
	if ce == 0 {
		goto cg
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if ft != I {
		ce = ft
		goto cf
	}
	goto v
cg:
	hX = m.G24
	cf = base.B2i32(I == hX)
	goto X
a0:
	h0 = m.G26
	if cg != h0 {
		goto ch
	}
	h1 = m.G26
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+44))
	h3 = m.T0[h2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a9 = h3
aI:
	if a9 == 0 {
		t = U
		C = 422
		goto c
	}
	W = a9
	goto Y
ch:
	h4 = m.G10
	if cg == h4 {
		h5 = m.G10
		h6 = *(*int32)(unsafe.Add(a, uint32(h5)+44))
		h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a9 = h7
		goto aI
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[465])))
	ia = m.Env.PyObject_Format(m, q, h9)
	a = m.M
	a9 = ia
	goto aI
a1:
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fw {
		goto aJ
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	if fx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	id = m.G15
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	aH = Fn7484(m, ie, b+212, -2147483647)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fz {
		goto aK
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fA
	if fA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	if aH == 0 {
		t = fy
		C = aF
		goto c
	}
	ah = 0
	Fn7520(m, aH, ah, ah, ah)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fB {
		t = ah
		C = aF
		goto c
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fC
	if fC != 0 {
		t = ah
		C = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	t = ah
	C = aF
	goto c
}
func Fn8475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, gl, b, y, b7, gm, a4, b8, bt, b9, bu, ca, gn, gp, bv, cb int32
	var bw, cc, a5, gq, gr, gs, gt, gu, cd, bx, by, ce, gv, cf, cg, bz int32
	var am, an, gw, gx, gy, gz, ch, aH, bA, ci, l, cj, n, ck, gA, gB int32
	var cl, cm, a6, gC, cn, aI, co, d, bB, a7, a8, bC, bD, f, e, g int32
	var cp, cq, ae, j, gD, gE, cr, gF, bE, cs, bF, ct, cu, bG, bH, cv int32
	var cw, gG, gH, gI, cx, cy, a9, cz, cA, B, gJ, cB, gK, cC, bI, bJ int32
	var gL, gM, cD, gN, gO, gP, gQ, cE, O, cF, cG, gR, cH, gS, cI, gT int32
	var gU, cJ, cK, cL, ao, c, cM, cN, cO, gV, bK, gW, aJ, cP, cQ, gX int32
	var gY, gZ, cR, ag, cS, cT, cU, g0, cV, g1, cW, g2, g3, ah, cX, aK int32
	var g4, cY, cZ, g5, c0, g6, c1, c2, g7, c3, g8, c4, g9, ha, h, hb int32
	var c5, c6, c7, aL, hc, hd, c8, he, hf, hg, ba, hh, hi, hj, aM, hk int32
	var hl, c9, da, hm, hn, i, ho, db, dc, bL, hp, dd, hq, hr, hs, ht int32
	var hu, de, hv, hw, df, bM, hx, dg, hy, ap, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, dh, di, dj, hM, hN, dk, hO, dl, hP int32
	var dm, hQ, dn, hR, bN, hS, aN, do, dp, hT, hU, hV, dq, P, hW, hX int32
	var bO, bP, dr, ds, dt, du, aO, dv, aq, dw, hY, hZ, h0, h1, dx, bb int32
	var dy, dz, dA, dB, dC, dD, h2, h3, h4, h5, h6, dE, h7, bQ, h8, aP int32
	var dF, dG, h9, ia, ib, ic, id, dH, Q, ie, ig, bR, bS, dI, dJ, dK int32
	var dL, aQ, dM, ar, dN, ih, ii, ij, ik, dO, bc, dP, dQ, dR, dS, il int32
	var dT, im, dU, dV, bT, bU, af, dW, in, bV, io, aR, dX, dY, ip, iq int32
	var ir, dZ, R, is, d0, it, d1, iu, iv, S, bW, d2, d3, iw, ix, bX int32
	var bY, d4, d5, d6, d7, aS, as, d8, d9, ea, C, eb, ec, ed, ee, ef int32
	var iy, iz, iA, iB, eg, eh, ei, ej, ek, el, iC, iD, iE, em, bd, en int32
	var iF, iG, eo, z, o, iH, ep, iI, eq, iJ, iK, A, er, iL, iM, iN int32
	var iO, es, et, eu, ev, ew, aT, D, ex, iP, bZ, iQ, aU, ey, ez, iR int32
	var iS, iT, eA, p, eB, iU, iV, eC, eD, eE, be, iW, eF, iX, b0, bf int32
	var bg, bh, eG, bi, k, aV, T, q, iY, iZ, eH, i0, b1, eI, b2, eJ int32
	var eK, b3, b4, eL, eM, i1, i2, i3, eN, eO, eP, eQ, bj, b5, eR, eS int32
	var eT, eU, E, bk, eV, eW, i4, i5, i6, eX, i7, i8, ai, i9, eY, eZ int32
	var aW, aX, e0, e1, ja, e2, jb, e3, jc, jd, aj, e4, bl, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, je, jf, jg, aY, aZ, fd, fe, ff, b6, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, r, s, t, u, v, w, x, U, V, W, X, Y, Z, aa int32
	var ab, F, G, H, ac, I, J, K, L, N, fA, fB, fC, fD, fE, fF int32
	var fG, fH, at, au, av, aw, ax, fI, fJ, fK, bm, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, ay, az, aA, aB, aC, aD, a0, aE, aF, aG, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, ad, ak, al, bn int32
	var f8, f9, bo, ga, gb, gc, gd, a1, bp, jh, ji, jj, bq, ge, gf, br int32
	var gg, gh, gi, gj, gk, a2, a3 int32
	var jk int64
	_, _, _ = gs, hJ, jj
	bs = 0
	gl = m.G0
	b = gl - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == bs {
		a2 = b
		a3 = bs
		goto j
	}
	b7 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	jk = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jk
	if l3 == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto k
	}
	if a4 == 0 {
		goto O
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto P
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 11903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5 + 27635
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a5+124861, b+32)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if br == 0 {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gg {
		goto r
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gh
	if gh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
r:
	gi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= gi {
		goto Q
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gj
	if gj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	gk = m.G1
	Fn8325(m, gk+11877, 651, gk+2515)
	a = m.M
	a2 = b
	a3 = bs
j:
	m.G0 = a2 + 112
	return a3
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp + 11903
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp + 27635
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bp+124861, b+64)
	a = m.M
	goto k
aZ:
	a1 = am + 2
	goto e
a0:
	a1 = am + 3
	goto e
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ci = 0
	l = m.Env.PyList_New(m, ci)
	a = m.M
	if l != 0 {
		goto a1
	}
	cj = m.G1
	Fn8325(m, cj+11877, 679, cj+2515)
	a = m.M
	ad = b
	ak = ci
	al = y
n:
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	if bn == 0 {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f8 {
		goto s
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f9
	if f9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	if bo == 0 {
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ga {
		goto t
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gb
	if gb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= gc {
		a2 = ad
		a3 = ak
		goto j
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gd
	if gd != 0 {
		a2 = ad
		a3 = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	a2 = ad
	a3 = ak
	goto j
R:
	cd = (2 - l2) & 3
	if cd == 0 {
		bz = l2
		goto a2
	}
	bx = l2
	by = b + 88 + l2<<2
	ce = cd
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(by)))
	if gv == 0 {
		a1 = bx
		goto e
	}
	cf = bx + 1
	cg = ce + -1
	if cg != 0 {
		bx = cf
		by = by + 4
		ce = cg
		goto a3
	}
	bz = cf
a2:
	if uint32(l2+1) < 3 {
		goto m
	}
	am = bz
	an = b + 88 + bz<<2
a4:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if gw == 0 {
		a1 = am
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if gx != 0 {
		goto a5
	}
	a1 = am + 1
	goto e
aW:
	gt = m.G1
	gu = Fn8451(m, l3, b8, b+96, y, b+88, l2, a4, gt+11903, 1)
	a = m.M
	if gu < 0 {
		goto k
	}
	goto R
O:
	if l2 != 2 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cb + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	goto m
P:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	gn = m.G1
	gp = Fn8451(m, l3, b8, b+96, y, b+88, l2, a4, gn+11903, 1)
	a = m.M
	if gp < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto R
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	goto P
a5:
	gy = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if gy == 0 {
		goto aZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if gz == 0 {
		goto a0
	}
	ch = am + 4
	if ch != 2 {
		am = ch
		an = an + 16
		goto a4
	}
	goto m
a1:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto ba
	}
	fJ = 680
bb:
	fK = m.G1
	Fn8325(m, fK+11877, fJ, fK+2515)
	a = m.M
	bm = 0
	fL = b
	fM = y
	fN = bm
	fO = bm
	fP = l
	fQ = n
	fR = bm
	fS = bm
bc:
	fT = 0
	ay = fT
	az = fL
	aA = fT
	aB = fM
	aC = fN
	aD = fO
	a0 = fP
	aE = fQ
	aF = fR
	aG = fS
S:
	fU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fU {
		goto T
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if aE == 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto u
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto v
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aD == 0 {
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto w
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f2 {
		goto x
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	if f3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
y:
	if ay == 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f6 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f7
	if f7 != 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ad = az
	ak = aA
	al = aB
	goto n
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gA = m.G14
	if ck == gA {
		goto bd
	}
	gB = m.G13
	if ck != gB {
		goto be
	}
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		cm = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
	cm = 0
bf:
	co = 0
	d = aH
	bB = cm
bg:
	a7 = b + 100
	a8 = 0
	bC = co
	bD = a8
	f = a8
	e = a8
	g = a8
U:
	cp = bC
	cq = bD
bh:
	ae = cp
	j = cq
V:
	if bB != 0 {
		goto bi
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = m.G14
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gD != gE {
		goto bj
	}
	if cr <= ae {
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(gF+ae<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs < 1073741824 {
		cu = cs
		bG = bE
		goto W
	}
	bH = bE
X:
	ao = ae + 1
	c = bH
bk:
	if j == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	cO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[468])))
	bK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[469])))
	gW = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bK, gW)
	a = m.M
	if aJ == 0 {
		goto bl
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		ag = aJ
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cP + 1
	ag = aJ
Y:
	cS = m.Env.PyObject_IsInstance(m, c, ag)
	a = m.M
	if cS != -1 {
		goto bm
	}
	U = ag
	V = 0
	W = d
	X = c
	Y = f
	Z = 683
	aa = g
	ab = e
b:
	F = U
	G = V
	H = 0
	ac = W
	I = X
	J = Y
	K = Z
	L = aa
	N = ab
d:
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	if F == 0 {
		goto A
	}
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fC {
		goto A
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	if fD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		goto B
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	at = I
	au = J
	av = K
	aw = L
	ax = N
f:
	fI = m.G1
	Fn8325(m, fI+11877, av, fI+2515)
	a = m.M
	fL = b
	fM = y
	fN = at
	fO = au
	fP = l
	fQ = n
	fR = aw
	fS = ax
	goto bc
a:
	U = r
	V = 0
	W = s
	X = t
	Y = u
	Z = v
	aa = w
	ab = x
	goto b
be:
	a6 = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if a6 == 0 {
		fJ = 682
		goto bb
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	if cn != 0 {
		co = -1
		d = a6
		bB = cn
		goto bg
	}
	aI = 0
	r = aI
	s = a6
	t = aI
	u = aI
	v = 682
	w = aI
	x = aI
	goto a
aa:
	r = 0
	s = d
	t = c
	u = f
	v = 683
	w = g
	x = e
	goto a
ab:
	fz = 0
	F = fz
	G = fz
	H = aK
	ac = d
	I = c
	J = fv
	K = fw
	L = fx
	N = fy
	goto d
ac:
	fv = ft
	fw = fu
	fx = g
	fy = e
	goto ab
ad:
	U = 0
	V = aL
	W = d
	X = c
	Y = fr
	Z = fs
	aa = h
	ab = e
	goto b
ae:
	U = 0
	V = aL
	W = d
	X = c
	Y = fp
	Z = fq
	aa = h
	ab = i
	goto b
af:
	fp = fn
	fq = fo
	goto ae
ag:
	r = fk
	s = d
	t = c
	u = fl
	v = fm
	w = h
	x = i
	goto a
ah:
	fk = fh
	fl = fi
	fm = fj
	goto ag
ai:
	U = ap
	V = aL
	W = d
	X = c
	Y = fg
	Z = 695
	aa = h
	ab = i
	goto b
aj:
	fp = i
	fq = 702
	goto ae
C:
	fv = o
	fw = b6
	fx = h
	fy = z
	goto ab
ak:
	U = fd
	V = fe
	W = d
	X = c
	Y = o
	Z = ff
	aa = h
	ab = z
	goto b
al:
	F = D
	G = 0
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
g:
	F = D
	G = aY
	H = aZ
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bn:
	r = fc
	s = d
	t = c
	u = o
	v = 736
	w = h
	x = z
	goto a
p:
	iH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[470])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eq == 0 {
		goto bo
	}
	iJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	A = iJ
bp:
	er = 730
	if A == 0 {
		b6 = er
		goto C
	}
	iL = m.G18
	if A == iL {
		goto am
	}
	iM = m.G17
	if A == iM {
		goto am
	}
	iN = m.G5
	if A != iN {
		goto bq
	}
am:
	iO = m.G18
	eu = base.B2i32(A == iO)
br:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	if eu == 0 {
		goto bs
	}
	aT = 731
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		b6 = aT
		goto C
	}
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[468])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[471])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bZ, iQ)
	a = m.M
	if aU == 0 {
		goto bt
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		p = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey + 1
	p = aU
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = m.G14
	if eB == iU {
		goto bu
	}
	iV = m.G13
	if eB != iV {
		goto bv
	}
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if eC <= 1073741823 {
		goto bw
	}
	bi = 0
	k = p
	aV = 0
D:
	T = bi
	q = 0
E:
	if aV != 0 {
		goto bx
	}
	iY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iZ = m.G14
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iY != iZ {
		goto by
	}
	if eH <= T {
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(i0+T<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eI < 1073741824 {
		eK = eI
		b3 = b1
		goto ap
	}
	b4 = b1
aq:
	E = b4
	bk = T + 1
bz:
	if q == 0 {
		goto F
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto F
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+87)))
	if i5&16 == 0 {
		goto ar
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eX == 0 {
		goto ar
	}
	i7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	ai = i7
bA:
	if ai != 0 {
		goto bB
	}
	aW = 0
	aX = E
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		aY = aW
		aZ = k
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		aY = aW
		aZ = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aW
	aZ = k
	goto g
at:
	z = i
	o = i
	goto p
au:
	fn = eo
	fo = 709
	goto af
av:
	r = 0
	s = d
	t = c
	u = f
	v = 737
	w = g
	x = e
	goto a
bC:
	r = ef
	s = d
	t = c
	u = f
	v = 740
	w = g
	x = e
	goto a
o:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto aw
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	a9 = Fn8458(m, n, y)
	a = m.M
	if a9 != 0 {
		goto bD
	}
	at = j
	au = f
	av = 742
	aw = g
	ax = e
	goto f
bi:
	cv = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cv != 0 {
		ao = ae
		c = cv
		goto bk
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto o
	}
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn8348(m, cw, gH)
	a = m.M
	if gI != 0 {
		goto bE
	}
	r = 0
	s = d
	t = j
	u = f
	v = 682
	w = g
	x = e
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
	bH = bG
	goto X
bj:
	if cr <= ae {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+16+ae<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		bH = bF
		goto X
	}
	cu = ct
	bG = bF
	goto W
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cz {
		goto ax
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA
	if cA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ax:
	B = m.Env.PyDict_Copy(m, n)
	a = m.M
	if B == 0 {
		at = j
		au = f
		av = 743
		aw = g
		ax = e
		goto f
	}
	gJ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[472])))
	gK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if cC == 0 {
		goto bF
	}
	bI = 743
	bJ = 0
	gL = m.G1
	gM = m.Env.Py_EnterRecursiveCall(m, gL+12782)
	a = m.M
	if gM != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bA, cB, B)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		O = cD
		goto ay
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	gO = m.G1
	gP = m.G20
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetString(m, gQ, gO+51519)
	a = m.M
	r = bJ
	s = B
	t = j
	u = f
	v = bI
	w = g
	x = e
	goto a
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto az
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	gR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[473])))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cI == 0 {
		goto bG
	}
	gT = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, O, cH, l)
	a = m.M
	cJ = gT
bH:
	if -1 < cJ {
		goto bI
	}
	cK = m.G1
	Fn8325(m, cK+11877, 744, cK+2515)
	a = m.M
	ay = O
	az = b
	aA = 0
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bF:
	cE = m.Env.PyObject_Call(m, bA, cB, B)
	a = m.M
	if cE != 0 {
		O = cE
		goto ay
	}
	r = 0
	s = B
	t = j
	u = f
	v = 743
	w = g
	x = e
	goto a
bG:
	gU = m.Env.PyObject_SetAttr(m, O, cH, l)
	a = m.M
	cJ = gU
	goto bH
bI:
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cL + 1
bJ:
	ay = O
	az = b
	aA = O
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bl:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bK
	}
	gX = m.G22
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cQ, gY)
	a = m.M
	if gZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cR = Fn8328(m, bK)
	a = m.M
	if cR == 0 {
		goto aa
	}
	ag = cR
	goto Y
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto aA
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	if cS == 0 {
		goto bL
	}
	g0 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[473])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cW == 0 {
		goto bM
	}
	g2 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	ah = g2
bN:
	cX = 684
	aK = 0
	if ah == aK {
		ft = f
		fu = cX
		goto ac
	}
	g4 = m.Env.PyList_Extend(m, l, ah)
	a = m.M
	if g4 != -1 {
		goto bO
	}
	F = ah
	G = 0
	H = aK
	ac = d
	I = c
	J = f
	K = cX
	L = g
	N = e
	goto d
bL:
	dW = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[468])))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[474])))
	io = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, in, bV, io)
	a = m.M
	if aR == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dX {
		R = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX + 1
	R = aR
aB:
	is = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[475])))
	it = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if d1 == 0 {
		goto bQ
	}
	iu = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, R, d0)
	a = m.M
	S = iu
bR:
	bW = 737
	if S != 0 {
		goto bS
	}
	U = 0
	V = R
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
bM:
	g3 = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	ah = g3
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cY {
		goto aC
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ
	if cZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	g5 = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < c0 {
		goto bT
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = c0 + 1
bT:
	if f == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	g7 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[476])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c4 == 0 {
		goto bU
	}
	g9 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	h = g9
bV:
	hb = m.G5
	if h != 0 {
		goto bW
	}
	ft = hb
	fu = 687
	goto ac
bU:
	ha = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	h = ha
	goto bV
bW:
	if g == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	c7 = m.G5
	if h == c7 {
		z = e
		o = c7
		goto p
	}
	aL = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[476])))
	c8 = m.Env.PyDict_Contains(m, n, hd)
	a = m.M
	he = m.G5
	if !(aL <= c8) {
		fr = he
		fs = 688
		goto ad
	}
	hf = m.G5
	if c8 != 1 {
		z = e
		o = hf
		goto p
	}
	hg = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[476])))
	hh = m.Env.PyDict_GetItemRef(m, n, ba, b+96)
	a = m.M
	if hh != 0 {
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+87)))
	if hj&4 == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	aM = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if aM == 0 {
		goto h
	}
	hk = m.G36
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetObject(m, hl, aM)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c9 {
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = da
	if da != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ho = m.G5
	if i != 0 {
		goto bY
	}
	fr = ho
	fs = 690
	goto ad
bX:
	hm = m.G36
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetObject(m, hn, ba)
	a = m.M
	goto h
bY:
	if e == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto I
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+87)))
	if hp&32 == 0 {
		goto bZ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+87)))
	if hq&32 == 0 {
		goto b0
	}
	hr = m.G5
	if i != hr {
		goto b1
	}
	hs = m.G1
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+62604)
	a = m.M
	de = m.G5
	U = 0
	V = aL
	W = d
	X = c
	Y = de
	Z = 694
	aa = h
	ab = de
	goto b
c:
	z = i
	o = af
	goto p
J:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	af = bU
	goto c
bZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	h3 = m.G5
	if h2 == 0 {
		af = h3
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+87)))
	h6 = m.G5
	if h5&32 == 0 {
		af = h6
		goto c
	}
	dE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[468])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[477])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bQ, h8)
	a = m.M
	if aP == 0 {
		goto b2
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dF {
		Q = aP
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF + 1
	Q = aP
aD:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ig = m.G12
	if ie == ig {
		goto b3
	}
	aQ = Q
	dM = -2147483646
	ar = 0
	dN = a7
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	ih = m.G61
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ik
	dO = 0
	bc = Fn8310(m, aQ, dN, dM, dO)
	a = m.M
	if ar == dO {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto K
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	il = m.G5
	if bc != 0 {
		goto b5
	}
	fh = 0
	fi = il
	fj = 709
	goto ah
b0:
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+64))
	hN = m.G5
	if hM == 0 {
		af = hN
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
b6:
	hO = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < dl {
		goto aF
	}
	hP = m.G5
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = dm
	if dm != 0 {
		goto aF
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
aF:
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[468])))
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[477])))
	hS = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bN, hS)
	a = m.M
	if aN == 0 {
		goto b7
	}
	do = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < do {
		P = aN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = do + 1
	P = aN
aG:
	hW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hX = m.G12
	if hW == hX {
		goto b8
	}
	aO = P
	dv = -2147483646
	aq = 0
	dw = a7
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	hY = m.G61
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	dx = 0
	bb = Fn8310(m, aO, dw, dv, dx)
	a = m.M
	if aq == dx {
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto aH
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	if bb != 0 {
		goto ca
	}
	fk = 0
	fl = i
	fm = 702
	goto ag
b1:
	hv = m.G16
	if bL != hv {
		goto cb
	}
	hw = m.G5
	df = m.Env.PyDict_Copy(m, i)
	a = m.M
	if df != 0 {
		ap = df
		goto aI
	}
	fn = hw
	fo = 694
	goto af
aI:
	hz = m.Env.PyDict_Update(m, ap, h)
	a = m.M
	if -1 < hz {
		goto cc
	}
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.G5
	hD = m.Env.PyErr_ExceptionMatches(m, hB)
	a = m.M
	if hD == 0 {
		fg = hC
		goto ai
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = m.G1
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+55495, b)
	a = m.M
	hK = m.G5
	fg = hK
	goto ai
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	hx = m.G16
	dg = Fn8310(m, hx, a7, -2147483647, bM)
	a = m.M
	hy = m.G5
	if dg != 0 {
		ap = dg
		goto aI
	}
	fh = bM
	fi = hy
	fj = 693
	goto ah
cc:
	hL = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < dh {
		af = ap
		goto c
	}
	di = m.G5
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj == 0 {
		bT = di
		bU = ap
		goto J
	}
	af = ap
	goto c
b7:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto cd
	}
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	dq = Fn8328(m, bN)
	a = m.M
	if dq == 0 {
		goto aj
	}
	P = dq
	goto aG
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dr + 1
ce:
	ds = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ds + 1
cf:
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto aJ
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	aO = bO
	dv = 3
	aq = bP
	dw = b + 96
	goto b9
ca:
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto at
	}
	bT = bb
	bU = i
	goto J
b2:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cg
	}
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.G5
	ic = m.Env.PyErr_GivenExceptionMatches(m, dG, ia)
	a = m.M
	if ic == 0 {
		eo = ib
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	id = m.G5
	dH = Fn8328(m, bQ)
	a = m.M
	if dH == 0 {
		eo = id
		goto au
	}
	Q = dH
	goto aD
b3:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dI + 1
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
ci:
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto aK
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	aQ = bR
	dM = 3
	ar = bS
	dN = b + 96
	goto b4
b5:
	dT = *(*int32)(unsafe.Add(a, uint32(bc)))
	im = m.G5
	if 1073741823 < dT {
		af = im
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dU
	dV = m.G5
	if dU != 0 {
		af = dV
		goto c
	}
	bT = bc
	bU = dV
	goto J
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dY, iq)
	a = m.M
	if ir == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn8328(m, bV)
	a = m.M
	if dZ == 0 {
		goto av
	}
	R = dZ
	goto aB
bQ:
	iv = m.Env.PyObject_GetAttr(m, R, d0)
	a = m.M
	S = iv
	goto bR
bS:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto aL
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ix = m.G12
	if iw == ix {
		goto ck
	}
	aS = S
	as = 0
	d8 = -2147483647
	d9 = a7
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	ea = 0
	C = Fn8310(m, aS, d9, d8, ea)
	a = m.M
	if as == ea {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eb {
		goto M
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ec
	if ec != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	ef = 0
	if C != 0 {
		goto cm
	}
	r = ef
	s = d
	t = c
	u = f
	v = bW
	w = g
	x = e
	goto a
ck:
	bX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = d4 + 1
cn:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
co:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	aS = bX
	as = bY
	d8 = 2
	d9 = b + 96
	goto cl
cm:
	iy = m.G18
	if C == iy {
		goto aO
	}
	iz = m.G17
	if C == iz {
		goto aO
	}
	iA = m.G5
	if C != iA {
		goto cp
	}
aO:
	iB = m.G18
	ei = base.B2i32(C == iB)
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	if ei == 0 {
		goto cr
	}
	el = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[479])))
	iE = m.Env.PyDict_SetItem(m, n, iD, c)
	a = m.M
	if el <= iE {
		ae = ao
		j = c
		goto V
	}
	r = el
	s = d
	t = c
	u = f
	v = 738
	w = g
	x = e
	goto a
cp:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eg <= eh {
		ei = eh
		goto cq
	}
	U = C
	V = eg
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
cr:
	em = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if em <= bd {
		goto aQ
	}
	if bd <= em>>1 {
		goto aQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bd + 1
	iF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+bd<<2))) = c
	cp = ao
	cq = c
	goto bh
aQ:
	iG = m.Env.PyList_Append(m, l, c)
	a = m.M
	if iG != -1 {
		ae = ao
		j = c
		goto V
	}
	goto bC
bo:
	iK = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	A = iK
	goto bp
bq:
	es = 0
	et = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if et < es {
		fd = A
		fe = es
		ff = er
		goto ak
	}
	eu = et
	goto br
i:
	fb = m.G5
	if o == fb {
		bC = ao
		bD = c
		f = fb
		e = z
		g = h
		goto U
	}
	fc = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[476])))
	jg = m.Env.PyDict_SetItem(m, n, jf, o)
	a = m.M
	if fc <= jg {
		bC = ao
		bD = c
		f = o
		e = z
		g = h
		goto U
	}
	goto bn
aR:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	goto i
bs:
	ja = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[480])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if e3 == 0 {
		goto ct
	}
	jc = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	aj = jc
cu:
	e4 = 733
	if aj == 0 {
		b6 = e4
		goto C
	}
	bl = Fn8458(m, n, aj)
	a = m.M
	if bl != 0 {
		goto cv
	}
	e5 = 0
	F = e5
	G = e5
	H = aj
	ac = d
	I = c
	J = o
	K = e4
	L = h
	N = z
	goto d
bt:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cw
	}
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ez, iS)
	a = m.M
	if iT == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eA = Fn8328(m, bZ)
	a = m.M
	if eA == 0 {
		goto al
	}
	p = eA
	goto ao
aS:
	if 1073741823 < b0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	eG = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eG
	if eG != 0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bi = bf
	k = bg
	aV = bh
	goto D
bv:
	be = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if be != 0 {
		goto cx
	}
	F = D
	G = p
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bw:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	eE = 0
	b0 = eD
	bf = eE
	bg = p
	bh = eE
	goto aS
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(iW)+112))
	if eF == 0 {
		aY = p
		aZ = be
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(p)))
	b0 = iX
	bf = -1
	bg = be
	bh = eF
	goto aS
cy:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		goto aT
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU == 0 {
		fa = bj
		goto aR
	}
	goto i
cz:
	b5 = 0
	if q == b5 {
		aY = b5
		aZ = k
		goto g
	}
	aW = b5
	aX = q
	goto as
q:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if q == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bj = Fn8458(m, n, D)
	a = m.M
	if bj != 0 {
		goto cy
	}
	fd = D
	fe = 0
	ff = aT
	goto ak
bx:
	eL = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eL != 0 {
		E = eL
		bk = T
		goto bz
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto q
	}
	i1 = m.G25
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = Fn8348(m, eM, i2)
	a = m.M
	if i3 == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(b3))) = eK + 1
	b4 = b3
	goto aq
by:
	if eH <= T {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eJ {
		b4 = b2
		goto aq
	}
	eK = eJ
	b3 = b2
	goto ap
ar:
	i8 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	ai = i8
	goto bA
bB:
	i9 = m.Env.PyDict_SetItem(m, D, E, ai)
	a = m.M
	if i9 != 0 {
		aW = ai
		aX = E
		goto as
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		T = bk
		q = E
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		T = bk
		q = E
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = bk
	q = E
	goto E
ct:
	jd = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	aj = jd
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e8 {
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e9
	if e9 != 0 {
		goto i
	}
	fa = bl
	goto aR
}
func Fn8944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, gc, b, cj, bD, bE, ck, bF, cl, bG, cm, gd, ge, cn, gf, bi int32
	var co, bj, gg, bH, gh, bk, cp, bI, bJ, cq, bK, cr, gi, bl, cs, an int32
	var gj, ct, cu, gk, gl, gm, N, gn, cv, gp, c, gq, cw, gr, gs, cx int32
	var cy, gt, cz, gu, cA, gv, gw, u, gx, gy, gz, gA, cB, cC, ao, cD int32
	var cE, cF, bm, gB, gC, v, gD, cG, bL, gE, cH, gF, gG, j, cI, bM int32
	var O, bN, gH, cJ, cK, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var bn, ap, gT, bO, bo, cL, A, cM, gU, gV, gW, cN, P, aq, cO, cP int32
	var gX, gY, bP, bQ, cQ, cR, cS, cT, cU, cV, bp, Q, cW, gZ, C, cX int32
	var ar, cY, cZ, c0, c1, c2, c3, bR, c4, c5, c6, R, bS, c7, c8, c9 int32
	var g0, g1, e, da, db, dc, g2, g3, bT, f, dd, de, df, g4, bU, g5 int32
	var as, dg, dh, g6, g7, g8, di, w, dj, g9, bV, ha, at, dk, dl, hb int32
	var hc, hd, dm, D, dn, do, he, hf, dp, au, dq, dr, ds, hg, hh, bW int32
	var bX, dt, du, dv, dw, S, dx, dy, av, d, dz, dA, dB, dC, dD, dE int32
	var dF, dG, hi, dH, hj, hk, bq, g, dI, dJ, dK, dL, dM, dN, hl, hm int32
	var hn, ho, n, dO, hp, dP, dQ, hq, hr, hs, dR, ht, dS, hu, aw, dT int32
	var dU, hv, hw, dV, bY, hx, hy, k, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, hz, hA, hB, hC, i, bZ, d5, d6, hD, hE, d7, b0, hF, d8, d9 int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, ea, eb, hO, x, ec, ed, ee, hP int32
	var ef, eg, eh, ei, ej, hQ, b1, hR, ax, ek, el, hS, hT, hU, em, y int32
	var en, hV, b2, hW, ay, eo, ep, hX, hY, hZ, eq, E, er, es, h0, h1 int32
	var et, az, eu, ev, h2, h3, b3, b4, ew, ex, ey, ez, T, eA, eB, aA int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, U, V, h4, eN, h5 int32
	var eO, eP, h, o, eQ, h6, h7, eR, br, eS, eT, h8, eU, eV, eW, b5 int32
	var h9, ia, l, eX, eY, ib, ic, eZ, id, e0, ie, ig, z, ih, ii, ij int32
	var ik, il, e1, e2, im, e3, e4, e5, in, e6, io, e7, ip, iq, F, ir int32
	var e8, is, it, iu, iv, e9, fa, fb, iw, ix, bs, fc, fd, iy, fe, ff int32
	var iz, fg, iA, fh, iB, iC, iD, iE, fi, iF, fj, iG, iH, fk, fl, fm int32
	var fn, fo, fp, W, X, Y, Z, aa, ab, ac, ad, fq, bt, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, b6, b7, b8, fA, p, q, r, s, t, fB int32
	var G, fC, b9, ca, cb, cc, cd, ce, aB, cf, cg, ch, fD, fE, ae, af int32
	var ag, ah, ai, aj, ak, al, am, fF, fG, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, fH, fI, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, fJ, fK, a6, a7, a8, bu, a9 int32
	var ba, fL, ci, bb, bc, bd, be, bf, bg, fM, fN, H, I, J, K, L int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, B, bv, fW, fX, bw, fY, fZ, bx int32
	var f0, f1, f2, by, iI, iJ, iK, bz, f3, f4, bA, f5, f6, bB, f7, f8 int32
	var f9, bh int32
	var iL, iM, iN, iO, ga, gb int64
	var iP, iQ float64
	_, _, _ = gj, gm, iK
	bC = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cj = m.G1
	iL = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iM
	if l3 == bC {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto p
	}
	if bD == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 60137
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27635
	gj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	ct = an + 6745
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aR
	}
	cu = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, an+124861, b)
	a = m.M
f:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
r:
	f9 = m.G1
	Fn8765(m, f9+60097, 403, f9+3787)
	a = m.M
	bh = 0
g:
	m.G0 = b + 112
	return bh
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bz == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 60137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 27635
	iI = m.G15
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, by+124861, b+32)
	a = m.M
	goto p
d:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[484])))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if cw == 0 {
		goto aT
	}
	gr = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, N)
	a = m.M
	cx = gr
aU:
	cy = 0
	if cy <= cx {
		goto aV
	}
	G = 416
b:
	fC = m.G1
	Fn8765(m, fC+60097, G, fC+3787)
	a = m.M
	B = cy
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bv == 0 {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		goto s
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fX
	if fX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bw == 0 {
		goto t
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fY {
		goto t
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fZ
	if fZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bx == 0 {
		bh = B
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f0 {
		bh = B
		goto g
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f1
	if f1 != 0 {
		bh = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	bh = B
	goto g
I:
	switch l2 + -2 {
	case 0:
		bI = bC
		goto N
	case 1:
		goto aW
	default:
		goto aO
	}
J:
	gd = m.G1
	ge = Fn8903(m, l3, l1+l2<<2, b+64, b+88, l2, bD, gd+60137)
	a = m.M
	if ge < 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cn != 0 {
		bj = cn
		goto aX
	}
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[483])))
	co = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < co {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = co + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = bi
aX:
	if 1 < uint32(l2) {
		N = bj
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gg == 0 {
		f2 = l2
		goto M
	}
	bH = l2 + 1
	if bH == 2 {
		N = bj
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+88+bH<<2)))
	if gh == 0 {
		f2 = bH
		goto M
	}
	N = bj
	goto d
K:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	goto J
L:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	goto K
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	goto L
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bI != 0 {
		N = bI
		goto d
	}
	gi = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[483])))
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	N = bl
	goto d
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bI = bk
	goto N
aP:
	ct = an + 7219
	goto aQ
aR:
	cu = 2
	goto aS
aT:
	gs = m.Env.PyObject_SetAttr(m, c, cv, N)
	a = m.M
	cx = gs
	goto aU
i:
	if J == 0 {
		goto u
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto u
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto v
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto w
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		B = H
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		B = H
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		B = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = H
	goto h
x:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	H = bc
	I = bd
	J = be
	K = bf
	L = bg
	goto i
j:
	fL = m.G1
	Fn8765(m, fL+60097, bu, fL+3787)
	a = m.M
	ci = 0
	if a6 == ci {
		H = ci
		I = a7
		J = a8
		K = a9
		L = ba
		goto i
	}
	bb = a6
	bc = ci
	bd = a7
	be = a8
	bf = a9
	bg = ba
	goto x
y:
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = aZ
	a7 = a0
	a8 = a1
	bu = a2
	a9 = a3
	ba = a4
	goto j
k:
	if aY == 0 {
		a6 = aS
		a7 = aT
		a8 = aU
		bu = aV
		a9 = aW
		ba = aX
		goto j
	}
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	goto y
z:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aQ
	aY = aR
	goto k
l:
	if aH == 0 {
		aS = aC
		aT = aD
		aU = aE
		aV = aF
		aW = aG
		aX = aI
		aY = aJ
		goto k
	}
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	goto z
m:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fF {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fG
	if fG != 0 {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = al
	aJ = am
	goto l
O:
	if aB == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if cf == 0 {
		aC = b9
		aD = ca
		aE = cb
		aF = cc
		aG = cd
		aH = ce
		aI = cg
		aJ = ch
		goto l
	}
	ae = b9
	af = ca
	ag = cb
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	goto m
aV:
	gt = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[485])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cA == 0 {
		goto a6
	}
	gv = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	u = gv
a7:
	if u != 0 {
		goto a8
	}
	G = 417
	goto b
a6:
	gw = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	u = gw
	goto a7
a8:
	gx = m.G18
	if u == gx {
		goto P
	}
	gy = m.G17
	if u == gy {
		goto P
	}
	gz = m.G5
	if u != gz {
		goto a9
	}
P:
	gA = m.G18
	cD = base.B2i32(u == gA)
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if cD == 0 {
		goto bb
	}
	bm = 418
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[491])))
	v = Fn8752(m, gC)
	a = m.M
	if v == 0 {
		G = bm
		goto b
	}
	gD = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[492])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cH == 0 {
		goto bc
	}
	gF = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, bL, cG)
	a = m.M
	j = gF
bd:
	cI = 420
	bM = 0
	if j != 0 {
		goto be
	}
	O = 0
	ae = bM
	af = O
	ag = O
	ah = cI
	ai = O
	aj = O
	ak = v
	al = O
	am = O
	goto m
a:
	fB = m.G1
	Fn8765(m, fB+60097, q, fB+3787)
	a = m.M
	bb = p
	bc = 0
	bd = r
	be = f
	bf = s
	bg = t
	goto x
B:
	fA = 0
	p = e
	q = b7
	r = b8
	s = fA
	t = fA
	goto a
R:
	b7 = 427
	b8 = bT
	goto B
S:
	b6 = 0
	aZ = e
	a0 = b6
	a1 = f
	a2 = 427
	a3 = b6
	a4 = b6
	a5 = w
	goto y
C:
	p = k
	q = 434
	r = d
	s = g
	t = 0
	goto a
T:
	aZ = k
	a0 = d
	a1 = f
	a2 = 434
	a3 = g
	a4 = 0
	a5 = y
	goto y
U:
	fy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
V:
	b9 = fq
	ca = fr
	cb = fs
	cc = ft
	cd = fu
	ce = 0
	aB = fw
	cf = 0
	cg = fv
	ch = fx
	goto O
c:
	fq = W
	bt = X
	fr = Y
	fs = Z
	ft = aa
	fu = ab
	fv = ac
	fw = ad
	fx = 0
	goto U
a9:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cB <= cC {
		cD = cC
		goto ba
	}
	ao = 0
	W = cB
	X = u
	Y = ao
	Z = ao
	aa = 417
	ab = ao
	ac = ao
	ad = ao
	goto c
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if e != 0 {
		goto bg
	}
	G = 424
	goto b
bc:
	gG = m.Env.PyObject_GetAttr(m, bL, cG)
	a = m.M
	j = gG
	goto bd
be:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gH = m.G27
	if bN != gH {
		goto bh
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cJ <= 1073741823 {
		goto bi
	}
	A = j
D:
	cM = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	P = Fn8938(m, b+64, 3, gW+141, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	if P != 0 {
		goto bj
	}
	aq = 0
	ae = bM
	af = aq
	ag = aq
	ah = 419
	ai = aq
	aj = aq
	ak = v
	al = aq
	am = A
	goto m
X:
	if 1073741823 < bO {
		A = bo
		goto D
	}
	cL = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		A = bo
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = bo
	goto D
bh:
	gI = m.G26
	if bN != gI {
		goto bk
	}
	gJ = m.G26
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bn = gL
Y:
	if bn != 0 {
		goto bl
	}
	ap = 0
	ae = bM
	af = ap
	ag = ap
	ah = cI
	ai = ap
	aj = j
	ak = v
	al = ap
	am = ap
	goto m
bi:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	bO = cK
	bo = j
	goto X
bk:
	gM = m.G10
	if bN == gM {
		gN = m.G10
		gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
		gP = m.T0[gO].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bn = gP
		goto Y
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[495])))
	gS = m.Env.PyObject_Format(m, j, gR)
	a = m.M
	bn = gS
	goto Y
bl:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = gT
	bo = bn
	goto X
bj:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G12
	if gX == gY {
		goto bm
	}
	cU = b + 104
	cV = -2147483647
	bp = 0
	Q = v
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	cW = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	C = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[497])))
	if C == 0 {
		c4 = P
		c5 = bp
		c6 = Q
		goto bo
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cX + 1
bp:
	ar = m.Env.PyObject_Vectorcall(m, Q, cU, cV, C)
	a = m.M
	Fn8733(m, bp)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if ar != 0 {
		goto bq
	}
	bR = 0
	c4 = bR
	c5 = bR
	c6 = bR
bo:
	R = 0
	b9 = R
	ca = R
	cb = R
	cc = 418
	cd = R
	ce = c4
	aB = c5
	cf = c6
	cg = R
	ch = R
	goto O
bm:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cQ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cQ + 1
br:
	cR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cR + 1
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cU = b + 100
	cV = 2
	bp = bQ
	Q = bP
	goto bn
bq:
	bS = 0
	Fn8800(m, ar, bS, bS, bS)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c7 {
		G = bm
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c8
	if c8 != 0 {
		G = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	G = bm
	goto b
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = 0
	f = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483646), bT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if f == 0 {
		b7 = 425
		b8 = bT
		goto B
	}
	df = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[488])))
	bU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[489])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bU, g5)
	a = m.M
	if as == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		w = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
	w = as
af:
	dj = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[488])))
	bV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[490])))
	ha = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bV, ha)
	a = m.M
	if at == 0 {
		goto bv
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dk {
		D = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dk + 1
	D = at
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dn + 1
bw:
	do = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dp = 0
	au = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if au != 0 {
		goto bx
	}
	ds = 0
	aK = e
	aL = ds
	aM = f
	aN = 427
	aO = ds
	aP = D
	aQ = dp
	aR = w
	goto z
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto by
	}
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dh, g7)
	a = m.M
	if g8 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	di = Fn8768(m, bU)
	a = m.M
	if di == 0 {
		goto R
	}
	w = di
	goto af
bv:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bz
	}
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dl, hc)
	a = m.M
	if hd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dm = Fn8768(m, bV)
	a = m.M
	if dm == 0 {
		goto S
	}
	D = dm
	goto ag
bx:
	hg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hh = m.G12
	if hg == hh {
		goto bA
	}
	S = 0
	dx = b + 68
	dy = -2147483646
	av = w
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	d = Fn8758(m, av, dx, dy)
	a = m.M
	if S == 0 {
		goto E
	}
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto E
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	if d != 0 {
		goto bC
	}
	b7 = 427
	b8 = 0
	goto B
bA:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = du + 1
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	S = bX
	dx = b + 64
	dy = 3
	av = bW
	goto bB
bC:
	hi = m.G5
	if d != hi {
		goto bF
	}
	h = e
	o = 0
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eR = 0
	br = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483646), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto am
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	h8 = m.G5
	if br != 0 {
		goto bH
	}
	p = h
	q = 437
	r = h8
	s = o
	t = eR
	goto a
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), bq)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if g == 0 {
		p = e
		q = 429
		r = d
		s = 0
		t = bq
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+52))
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	if dM == 0 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if dN == 0 {
		goto ao
	}
	hl = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	n = hl
ap:
	dO = 430
	if n == 0 {
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	}
	hp = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[502])))
	if n != dP {
		goto bJ
	}
	aw = 1
n:
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if aw == 0 {
		U = e
		V = d
		goto G
	}
	hv = m.G5
	if g == hv {
		U = e
		V = d
		goto G
	}
	hw = m.Env.PyObject_Size(m, e)
	a = m.M
	switch hw + 1 {
	case 0:
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	default:
		U = e
		V = d
	case 2:
		goto bK
	}
G:
	h4 = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < eN {
		goto bL
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = eN + 1
bL:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		h = U
		o = g
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		h = U
		o = g
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = U
	o = g
	goto F
ao:
	if dL == 0 {
		goto bM
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if hm != 0 {
		hn = Fn8769(m, f, d)
		a = m.M
		n = hn
		goto ap
	}
bM:
	ho = Fn8770(m, f, d)
	a = m.M
	n = ho
	goto ap
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hq = m.G26
	if dQ != hq {
		goto bN
	}
	hr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hr&-6 != 8 {
		aw = 0
		goto n
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = base.B2i32(hu == 1)
	goto n
bN:
	hs = m.G10
	if dQ == hs {
		iP = *(*float64)(unsafe.Add(a, uint32(n)+8))
		aw = base.F64_eq(iP, float64(1))
		goto n
	}
	dR = 0
	ht = m.Env.PyObject_RichCompare(m, n, dP, int32(2))
	a = m.M
	dS = Fn8919(m, ht)
	a = m.M
	if dR <= dS {
		aw = dS
		goto n
	}
	W = e
	X = n
	Y = d
	Z = f
	aa = 430
	ab = g
	ac = dR
	ad = 0
	goto c
bK:
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
bO:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, hy, b+64, int32(-2147483647), bY)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if k == 0 {
		p = e
		q = 432
		r = d
		s = g
		t = bY
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 + 1
bP:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto at
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto at
	}
	hz = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	i = hz
au:
	bZ = 433
	d5 = 0
	if i != 0 {
		goto bQ
	}
	W = k
	X = d
	Y = d
	Z = f
	aa = bZ
	ab = g
	ac = d5
	ad = 0
	goto c
at:
	if d2 == 0 {
		goto bR
	}
	hA = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if hA != 0 {
		hB = Fn8769(m, f, d)
		a = m.M
		i = hB
		goto au
	}
bR:
	hC = Fn8770(m, f, d)
	a = m.M
	i = hC
	goto au
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G26
	hE = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[502])))
	if d6 != hD {
		goto bS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b0&1 == 0 {
		goto bT
	}
	hF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = hF
e:
	if x != 0 {
		goto bU
	}
	fq = k
	bt = d
	fr = d
	fs = f
	ft = bZ
	fu = g
	fv = d5
	fw = 0
	fx = i
	goto U
bV:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d8 != 0 {
		goto bW
	}
	eb = ea
bX:
	hO = m.Env.PyLong_FromLong(m, eb+-1)
	a = m.M
	x = hO
	goto e
bS:
	hL = m.G10
	if d6 != hL {
		goto bY
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	hM = m.Env.PyFloat_FromDouble(m, base.F64_add(iQ, float64(-1)))
	a = m.M
	x = hM
	goto e
bT:
	d8 = b0 & 2
	d9 = int32(uint32(b0) >> 3)
	if d9 == 1 {
		goto bV
	}
	if d9 != 2 {
		goto bZ
	}
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ga = iN<<30 | iO
	if d8 != 0 {
		goto b0
	}
	gb = ga
b1:
	hG = m.Env.PyLong_FromLongLong(m, gb+-1)
	a = m.M
	x = hG
	goto e
bZ:
	hH = m.G26
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hK = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, i, d7)
	a = m.M
	x = hK
	goto e
b0:
	gb = 0 - ga
	goto b1
bY:
	hN = m.Env.PyNumber_InPlaceSubtract(m, i, d7)
	a = m.M
	x = hN
	goto e
bW:
	eb = 0 - ea
	goto bX
bU:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	ee = 0
	hP = m.Env.PyObject_SetItem(m, f, d, x)
	a = m.M
	if !(ee <= hP) {
		W = k
		X = d
		Y = d
		Z = f
		aa = bZ
		ab = g
		ac = ee
		ad = x
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto aw
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto ax
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ej = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[488])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[489])))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, b1, hR)
	a = m.M
	if ax == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		y = ax
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek + 1
	y = ax
ay:
	en = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[488])))
	b2 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[490])))
	hW = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b2, hW)
	a = m.M
	if ay == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eo {
		E = ay
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo + 1
	E = ay
az:
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = er + 1
b4:
	es = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	et = 0
	az = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	if az != 0 {
		goto b5
	}
	aK = k
	aL = d
	aM = f
	aN = 434
	aO = g
	aP = E
	aQ = et
	aR = y
	goto z
b2:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto b6
	}
	hS = m.G22
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, el, hT)
	a = m.M
	if hU == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	em = Fn8768(m, b1)
	a = m.M
	if em == 0 {
		goto C
	}
	y = em
	goto ay
b3:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b7
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ep, hY)
	a = m.M
	if hZ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eq = Fn8768(m, b2)
	a = m.M
	if eq == 0 {
		goto T
	}
	E = eq
	goto az
b5:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G12
	if h2 == h3 {
		goto b8
	}
	T = 0
	eA = -2147483646
	eB = b + 68
	aA = y
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	eC = Fn8758(m, aA, eB, eA)
	a = m.M
	if T == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if eC == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	U = k
	V = eC
	goto G
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ew {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ew + 1
ca:
	ex = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ex {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ex + 1
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	T = b4
	eA = 3
	eB = b + 64
	aA = b3
	goto b9
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cc:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), b5)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ib = m.G5
	if l == 0 {
		p = h
		q = 438
		r = ib
		s = o
		t = b5
		goto a
	}
	ic = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[505])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if e0 == 0 {
		goto cd
	}
	ie = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	z = ie
ce:
	ih = m.G5
	if z != 0 {
		goto cf
	}
	p = h
	q = 440
	r = ih
	s = o
	t = l
	goto a
cd:
	ig = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	z = ig
	goto ce
cf:
	ii = m.G18
	if z == ii {
		goto aI
	}
	ij = m.G17
	if z == ij {
		goto aI
	}
	ik = m.G5
	if z != ik {
		goto cg
	}
aI:
	il = m.G18
	e3 = base.B2i32(z == il)
ch:
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e4 {
		goto aJ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	if e5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	if e3 == 0 {
		goto o
	}
	in = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[505])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if e7 == 0 {
		goto ci
	}
	ip = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	F = ip
cj:
	ir = m.G5
	if F != 0 {
		goto ck
	}
	p = h
	q = 441
	r = ir
	s = o
	t = l
	goto a
cg:
	e1 = 0
	e2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	im = m.G5
	if e1 <= e2 {
		e3 = e2
		goto ch
	}
	W = h
	X = z
	Y = im
	Z = f
	aa = 440
	ab = o
	ac = l
	ad = e1
	goto c
o:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bs = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aK
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	iy = m.G5
	if bs != 0 {
		goto cm
	}
	p = h
	q = 443
	r = iy
	s = o
	t = l
	goto a
ci:
	iq = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	F = iq
	goto cj
ck:
	e8 = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[507])))
	iu = m.Env.PyObject_SetItem(m, h, it, F)
	a = m.M
	iv = m.G5
	if !(e8 <= iu) {
		W = h
		X = F
		Y = iv
		Z = f
		aa = 441
		ab = o
		ac = l
		ad = e8
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto o
cm:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aL
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	iz = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[485])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iA)+76))
	if fh == 0 {
		goto cn
	}
	iB = m.G18
	iC = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, iB)
	a = m.M
	fi = iC
co:
	iF = m.G5
	if 0 <= fi {
		goto cp
	}
	fo = 449
	fp = iF
cq:
	p = bs
	q = fo
	r = fp
	s = o
	t = l
	goto a
cn:
	iD = m.G18
	iE = m.Env.PyObject_SetAttr(m, c, fg, iD)
	a = m.M
	fi = iE
	goto co
cp:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aM
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fn = m.G5
	if fk != 0 {
		bb = bs
		bc = fk
		bd = fn
		be = f
		bf = o
		bg = l
		goto x
	}
	fo = 450
	fp = fn
	goto cq
}
