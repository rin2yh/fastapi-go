//go:build !arm64 && !amd64

package p47

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p46"
	"unsafe"
)

func Fn5054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, fJ, b, bR, bj, bk, bS, bl, bT, bm, bU, fK, fL, bV, fM, bW int32
	var fN, bX, aD, fO, bn, fP, aE, bY, bo, bp, bZ, bq, b0, fQ, b1, fR int32
	var fS, fT, fU, br, ap, fV, b2, b3, fW, fX, fY, aF, fZ, f0, f1, bs int32
	var c, f, b4, b5, b6, b7, f2, bt, f3, aq, b8, f4, aG, b9, ca, f5 int32
	var f6, f7, cb, y, f8, cc, f9, cd, ga, gb, J, aH, ce, cf, cg, ch int32
	var ci, cj, gc, ck, gd, cl, ge, gf, u, cm, gg, cn, co, gh, gi, gj int32
	var gk, K, gl, cp, ar, cq, cr, cs, gm, ct, gn, cu, gp, gq, d, aI int32
	var z, gr, gs, cv, cw, gt, bu, gu, as, cx, cy, gv, gw, gx, cz, A int32
	var gy, cA, gz, cB, gA, gB, v, W, cC, cD, gC, cE, gD, cF, gE, gF int32
	var L, gG, X, cG, cH, gH, cI, gI, cJ, gJ, gK, N, gL, at, cK, cL int32
	var cM, gM, gN, bv, bw, cN, cO, cP, cQ, Y, cR, cS, au, gO, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, gP, c1, gQ, c2, gR, gS, O, c3, c4, gT int32
	var gU, c5, c6, c7, c8, c9, gV, bx, gW, av, da, db, gX, gY, gZ, dc int32
	var B, g0, dd, g1, de, g2, g3, n, by, df, dg, g4, dh, g5, di, g6 int32
	var g7, D, bz, Z, g8, E, dj, dk, dl, dm, g9, dn, ha, do, hb, hc int32
	var F, bA, aa, hd, aw, dp, dq, dr, ds, he, hf, bB, bC, dt, du, dv int32
	var dw, ab, dx, ax, dy, hg, dz, dA, dB, dC, dD, dE, dF, dG, dH, hh int32
	var dI, hi, dJ, hj, hk, x, dK, hl, dL, dM, hm, hn, ho, dN, hp, dO int32
	var aJ, dP, dQ, dR, hq, dS, hr, dT, hs, ht, P, dU, aK, ac, hu, G int32
	var dV, dW, dX, dY, dZ, d0, hv, bD, hw, d1, hx, hy, hz, hA, ad, bE int32
	var d2, d3, d4, hB, hC, ae, d5, d6, bF, d7, d8, bG, d9, hD, bH, hE int32
	var ay, ea, eb, hF, hG, hH, ec, C, hI, ed, hJ, ee, hK, hL, e, H int32
	var ef, eg, eh, ei, ej, hM, ek, hN, el, hO, hP, Q, R, S, em, en int32
	var af, eo, hQ, I, ep, eq, er, es, hR, et, hS, eu, hT, hU, T, U int32
	var ev, ew, ex, ag, hV, az, ey, ez, eA, eB, hW, hX, bI, bJ, eC, eD int32
	var eE, eF, ah, eG, eH, aA, hY, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var hZ, h0, h1, eR, h2, h3, h4, h5, h6, aL, eS, h7, h8, h9, eT, ia int32
	var ib, ic, id, ie, eU, aM, eV, ig, ih, V, ii, ij, ai, ik, aN, aO int32
	var eW, eX, il, aP, eY, aQ, bK, eZ, e0, bL, bM, bN, e1, e2, e3, aB int32
	var e4, aR, aS, bO, e5, aT, aU, e6, aV, aW, aX, aY, e7, aj, ak, al int32
	var am, an, ao, e8, e9, aZ, a0, a1, a2, a3, fa, a4, o, p, q, r int32
	var s, fb, g, t, h, w, i, j, k, a5, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, bP, a6, a7, fp, fq, l, a8, fr, fs int32
	var a9, ft, fu, ba, fv, fw, fx, bb, im, in, io, bc, fy, fz, bd, fA int32
	var fB, be, fC, fD, fE, aC int32
	var ip, iq, bf int64
	var ir, is, it, iu, iv, bg, iw, ix, iy, bh, bQ, fF, fG, fH, fI float64
	_, _, _ = fV, fY, io
	bi = 0
	fJ = m.G0
	b = fJ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bR = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	if l3 == bi {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto l
	}
	if bj == 0 {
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
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 68294
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 24961
	fV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b2 = ap + 7248
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	if l2 < 2 {
		goto aQ
	}
	b3 = 3
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	fW = m.G10
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, ap+94797, b)
	a = m.M
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto m
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fB
	if fB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
n:
	fE = m.G1
	Fn4859(m, fE+68250, 885, fE+1878)
	a = m.M
	aC = 0
f:
	m.G0 = b + 176
	return aC
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb + 68294
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb + 24961
	im = m.G10
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bb+94797, b+64)
	a = m.M
	goto l
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ft {
		goto p
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fu
	if fu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		aC = l
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fv {
		aC = l
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fw
	if fw != 0 {
		aC = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aC = l
	goto f
N:
	fp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fp {
		l = a6
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fq
	if fq != 0 {
		l = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	l = a6
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a5 == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	fo = m.G1
	Fn4859(m, fo+68250, w, fo+1878)
	a = m.M
	bP = 0
	if t == bP {
		l = bP
		goto b
	}
	a6 = bP
	a7 = t
	goto N
a:
	fb = 0
	g = o
	t = p
	h = q
	w = r
	i = fb
	j = s
	k = fb
	goto c
w:
	a4 = 0
	o = a4
	p = a4
	q = a4
	r = 895
	s = a4
	goto a
x:
	f8 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[5])))
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cd == 0 {
		goto aS
	}
	ga = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, y, cc)
	a = m.M
	J = ga
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	if J != 0 {
		goto aU
	}
	aH = 0
	aj = y
	ak = aH
	al = aH
	am = aH
	an = 895
	ao = aH
y:
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e8 {
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e9
	if e9 != 0 {
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
	a3 = ao
z:
	fa = 0
	g = aZ
	t = a0
	h = a1
	w = a2
	i = a3
	j = fa
	k = fa
	goto c
aV:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aW
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, ca, f6)
	a = m.M
	if f7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cb = Fn4855(m, bt)
	a = m.M
	if cb == 0 {
		goto w
	}
	y = cb
	goto x
aX:
	f4 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[2])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b9 {
		l = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b9 + 1
	l = aG
	goto b
O:
	b7 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	bt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bt, f3)
	a = m.M
	if aq == 0 {
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b8 {
		y = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8 + 1
	y = aq
	goto x
g:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f1 = m.G5
	if aF != f1 {
		goto aX
	}
	bs = b + 132
	c = f0
	f = fZ
	b4 = bs
	b5 = bs
	b6 = bs
	goto O
I:
	switch l2 + -2 {
	case 0:
		bo = bi
		goto P
	case 1:
		goto aY
	default:
		goto aN
	}
J:
	fK = m.G1
	fL = Fn4959(m, l3, l1+l2<<2, b+144, b+96, l2, bj, fK+68294)
	a = m.M
	if fL < 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		aD = bV
		goto aZ
	}
	fM = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < bW {
		goto a0
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = bW + 1
a0:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	aD = bX
aZ:
	if 1 < uint32(l2) {
		aF = aD
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fO == 0 {
		fx = l2
		goto M
	}
	bn = l2 + 1
	if bn == 2 {
		aF = aD
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+bn<<2)))
	if fP == 0 {
		fx = bn
		goto M
	}
	aF = aD
	goto g
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	goto J
L:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	goto K
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	goto L
P:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bo != 0 {
		aF = bo
		goto g
	}
	fQ = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < b1 {
		goto a6
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = b1 + 1
a6:
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	br = b + 132
	c = fT
	f = fU
	b4 = br
	b5 = br
	b6 = br
	goto O
aY:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	bo = aE
	goto P
aO:
	b2 = ap + 7675
	goto aP
aQ:
	b3 = 2
	goto aR
aS:
	gb = m.Env.PyObject_GetAttr(m, y, cc)
	a = m.M
	J = gb
	goto aT
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	cg = 0
	ch = m.Env.PyObject_IsInstance(m, f, J)
	a = m.M
	if ch == -1 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if ch == 0 {
		goto a8
	}
	gc = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[6])))
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cl == 0 {
		goto a9
	}
	ge = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, f, ck)
	a = m.M
	u = ge
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	cm = 896
	if u == 0 {
		aR = cg
		aS = cm
		goto h
	}
	gg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[7])))
	if u != cn {
		goto bb
	}
	ar = 1
i:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	if ar == cs {
		goto bc
	}
	gm = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[8])))
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cu == 0 {
		goto bd
	}
	gp = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, f, ct)
	a = m.M
	d = gp
be:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if d != 0 {
		goto bf
	}
	aI = 0
	o = aI
	p = aI
	q = aI
	r = 897
	s = aI
	goto a
j:
	e7 = 0
	g = aV
	t = d
	h = e7
	w = aW
	i = aX
	j = aY
	k = e7
	goto c
k:
	e6 = 0
	aV = e6
	aW = aT
	aX = aU
	aY = e6
	goto j
T:
	aT = 899
	aU = z
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a6 = e5
	a7 = d
	goto N
h:
	bO = 0
	o = bO
	p = aR
	q = bO
	r = aS
	s = bO
	goto a
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e4 != 0 {
		e5 = e4
		goto U
	}
	aR = d
	aS = aB
	goto h
V:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	aB = e2
	goto d
A:
	e1 = 0
	o = bM
	p = d
	q = e1
	r = bN
	s = e1
	goto a
B:
	bL = 0
	o = bL
	p = d
	q = bL
	r = 902
	s = bL
	goto a
W:
	o = eZ
	p = d
	q = n
	r = e0
	s = 0
	goto a
X:
	bK = 0
	o = bK
	p = d
	q = bK
	r = 908
	s = bK
	goto a
C:
	aQ = 0
	o = aQ
	p = aQ
	q = aQ
	r = 913
	s = aQ
	goto a
a8:
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h7 = m.G33
	if eS == h7 {
		goto D
	}
	h8 = m.G33
	h9 = m.Env.PyType_IsSubtype(m, eS, h8)
	a = m.M
	if h9 != 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ia = m.G66
	if eT == ia {
		goto D
	}
	ib = m.G66
	ic = m.Env.PyType_IsSubtype(m, eT, ib)
	a = m.M
	if ic == 0 {
		goto bg
	}
D:
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = m.G33
	if id != ie {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	ai = c
Y:
	ik = m.G5
	aN = m.Env.PyNumber_Power(m, ai, f, ik)
	a = m.M
	if aN != 0 {
		goto bj
	}
	aO = 0
	o = aO
	p = aO
	q = aO
	r = 915
	s = aO
	goto a
a9:
	gf = m.Env.PyObject_GetAttr(m, f, ck)
	a = m.M
	u = gf
	goto ba
bb:
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gh = m.G34
	if co != gh {
		goto bk
	}
	gi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gi&-6 == 8 {
		goto bl
	}
	ar = 0
	goto i
bk:
	gk = m.G33
	if co != gk {
		goto bm
	}
	ir = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ar = base.F64_eq(ir, float64(1))
	goto i
bl:
	gj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ar = base.B2i32(gj == 1)
	goto i
bm:
	K = 0
	gl = m.Env.PyObject_RichCompare(m, u, cn, int32(2))
	a = m.M
	cp = Fn4966(m, gl)
	a = m.M
	if cp < K {
		g = K
		t = K
		h = K
		w = cm
		i = K
		j = K
		k = K
		goto c
	}
	ar = cp
	goto i
bc:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = m.G33
	if eQ != hZ {
		goto bn
	}
	it = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bg = it
Z:
	if base.F64_ne(bg, float64(-1)) != 0 {
		goto bo
	}
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 != 0 {
		goto C
	}
bo:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = m.G33
	if eR != h2 {
		goto bp
	}
	iw = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bh = iw
aa:
	if base.F64_ne(bh, float64(-1)) != 0 {
		goto bq
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 != 0 {
		goto C
	}
bq:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bQ = float64(0)
	fF = base.F64_add(bg, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = fF
	fG = base.F64_add(bh, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = fG
	m.Env.Cpow(m, b+144, b+48, b+32)
	a = m.M
	fH = *(*float64)(unsafe.Add(a, uint32(b)+144))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+152))
	if base.F64_eq(fI, bQ) != 0 {
		goto br
	}
	h5 = m.Env.PyComplex_FromDoubles(m, fH, fI)
	a = m.M
	aL = h5
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	if aL == 0 {
		goto C
	}
	l = aL
	goto b
bd:
	gq = m.Env.PyObject_GetAttr(m, f, ct)
	a = m.M
	d = gq
	goto be
bf:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[9])))
	cv = Fn4965(m, d, gs)
	a = m.M
	if !(z <= cv) {
		aT = 898
		aU = z
		goto k
	}
	if cv == 0 {
		goto bt
	}
	cw = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[3])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	gu = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bu, gu)
	a = m.M
	if as == 0 {
		goto bu
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cx {
		A = as
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cx + 1
	A = as
ab:
	gy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[11])))
	gz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cB == 0 {
		goto bv
	}
	gA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, A, cA)
	a = m.M
	v = gA
bw:
	W = 899
	if v != 0 {
		goto bx
	}
	aV = A
	aW = W
	aX = z
	aY = 0
	goto j
bt:
	gP = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[12])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c2 == 0 {
		goto by
	}
	gR = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	O = gR
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	c3 = 901
	if O == 0 {
		aT = c3
		aU = z
		goto k
	}
	c4 = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[9])))
	c5 = Fn5020(m, O, gU)
	a = m.M
	if c5 < c4 {
		bM = c4
		bN = c3
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	if c5 == c8 {
		goto bA
	}
	c9 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[10])))
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bx, gW)
	a = m.M
	if av == 0 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		B = av
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = da + 1
	B = av
ad:
	g0 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[11])))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if de == 0 {
		goto bC
	}
	g2 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, B, dd)
	a = m.M
	n = g2
bD:
	by = 902
	if n == 0 {
		aT = by
		aU = B
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[13])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto bE
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	D = g6
bF:
	bz = 0
	if D == bz {
		eZ = bz
		e0 = by
		goto W
	}
	Z = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if Z == 0 {
		aZ = bz
		a0 = d
		a1 = n
		a2 = by
		a3 = D
		goto z
	}
	g8 = m.G5
	E = m.Env.PyNumber_Power(m, D, Z, g8)
	a = m.M
	if E != 0 {
		goto bG
	}
	aj = Z
	ak = 0
	al = d
	am = n
	an = 902
	ao = D
	goto y
bu:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bH
	}
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, cy, gw)
	a = m.M
	if gx == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cz = Fn4855(m, bu)
	a = m.M
	if cz == 0 {
		goto T
	}
	A = cz
	goto ab
bv:
	gB = m.Env.PyObject_GetAttr(m, A, cA)
	a = m.M
	v = gB
	goto bw
bx:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	gC = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[12])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if cF == 0 {
		goto bI
	}
	gE = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	L = gE
bJ:
	if L != 0 {
		goto bK
	}
	aV = 0
	aW = W
	aX = z
	aY = v
	goto j
bI:
	gF = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	L = gF
	goto bJ
bK:
	gG = m.G5
	X = m.Env.PyNumber_Power(m, L, d, gG)
	a = m.M
	if X == 0 {
		aV = L
		aW = W
		aX = z
		aY = v
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	gH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[13])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cJ == 0 {
		goto bL
	}
	gJ = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	N = gJ
bM:
	if N != 0 {
		goto bN
	}
	cK = 0
bO:
	g = cK
	t = d
	h = X
	w = 900
	i = z
	j = v
	k = 0
	goto c
bL:
	gK = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	N = gK
	goto bM
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gN = m.G21
	if gM == gN {
		goto bQ
	}
	Y = 0
	cR = -2147483646
	cS = b4
	au = v
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	gO = Fn4845(m, au, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	if Y == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cZ {
		aB = W
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c0
	if c0 != 0 {
		aB = W
		goto d
	}
	e2 = W
	e3 = au
	goto V
bN:
	gL = m.G5
	at = m.Env.PyNumber_Power(m, N, d, gL)
	a = m.M
	if at != 0 {
		goto bP
	}
	cK = N
	goto bO
bQ:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cN + 1
bS:
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cO + 1
bT:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	Y = bw
	cR = 3
	cS = b + 128
	au = bv
	goto bR
by:
	gS = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	O = gS
	goto bz
bA:
	hh = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[12])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dJ == 0 {
		goto bU
	}
	hj = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	x = hj
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	dK = 904
	if x == 0 {
		aR = d
		aS = dK
		goto h
	}
	hl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[9])))
	if x != dL {
		goto bW
	}
	aJ = 1
F:
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if aJ == dR {
		goto bX
	}
	hq = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[13])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dT == 0 {
		goto bY
	}
	hs = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	P = hs
bZ:
	dU = 906
	aK = 0
	if P == aK {
		ef = aK
		eg = dU
		goto am
	}
	ac = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if ac != 0 {
		goto b0
	}
	dV = 0
b1:
	dW = 0
	g = dV
	t = d
	h = aK
	w = dU
	i = dW
	j = dW
	k = P
	goto c
bB:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b2
	}
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, db, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dc = Fn4855(m, bx)
	a = m.M
	if dc == 0 {
		goto B
	}
	B = dc
	goto ad
bC:
	g3 = m.Env.PyObject_GetAttr(m, B, dd)
	a = m.M
	n = g3
	goto bD
bE:
	g7 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	D = g7
	goto bF
bG:
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		goto an
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	g9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[12])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if do == 0 {
		goto b3
	}
	hb = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	F = hb
b4:
	bA = 903
	if F == 0 {
		eZ = E
		e0 = bA
		goto W
	}
	aa = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if aa != 0 {
		goto b5
	}
	aj = F
	ak = E
	al = d
	am = n
	an = bA
	ao = 0
	goto y
b3:
	hc = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	F = hc
	goto b4
b5:
	hd = m.G5
	aw = m.Env.PyNumber_Power(m, F, aa, hd)
	a = m.M
	if aw == 0 {
		aj = F
		ak = E
		al = d
		am = n
		an = bA
		ao = aa
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ap:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	he = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hf = m.G21
	if he == hf {
		goto b6
	}
	ab = 0
	dx = -2147483646
	ax = n
	dy = b5
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	hg = Fn4845(m, ax, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hg
	if ab == 0 {
		goto G
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto G
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dH == 0 {
		goto B
	}
	e5 = dH
	goto U
b6:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dt {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dt + 1
b8:
	du = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < du {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = du + 1
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	ab = bC
	dx = 3
	ax = bB
	dy = b + 128
	goto b7
bU:
	hk = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	x = hk
	goto bV
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hm = m.G34
	if dM == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aJ = hn & 1
		goto F
	}
	ho = m.G33
	if dM == ho {
		is = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aJ = base.F64_eq(is, float64(0))
		goto F
	}
	dN = 0
	hp = m.Env.PyObject_RichCompare(m, x, dL, int32(2))
	a = m.M
	dO = Fn4966(m, hp)
	a = m.M
	if dO < dN {
		bM = dN
		bN = dK
		goto A
	}
	aJ = dO
	goto F
ca:
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto av
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ej
	if ej != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	hM = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[13])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if el == 0 {
		goto cb
	}
	hO = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	Q = hO
cc:
	R = 0
	if Q != 0 {
		goto cd
	}
	o = R
	p = d
	q = 0
	r = H
	s = e
	goto a
am:
	eh = 0
	o = eh
	p = d
	q = ef
	r = eg
	s = eh
	goto a
bX:
	d9 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[3])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[10])))
	hE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bH, hE)
	a = m.M
	if ay == 0 {
		goto ce
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		C = ay
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
	C = ay
aw:
	hI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[11])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if ee == 0 {
		goto cf
	}
	hK = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, C, ed)
	a = m.M
	e = hK
cg:
	H = 908
	if e != 0 {
		goto ca
	}
	ef = C
	eg = H
	goto am
bY:
	ht = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	P = ht
	goto bZ
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto ay
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	hv = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[14])))
	hw = m.G5
	if bD == hw {
		goto ci
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	hy = m.G20
	if d1 == hy {
		goto az
	}
	if hx&268435456 == 0 {
		goto az
	}
ci:
	hz = m.Env.PyNumber_Remainder(m, bD, G)
	a = m.M
	ad = hz
cj:
	bE = 905
	if ad != 0 {
		goto ck
	}
	o = 0
	p = d
	q = aK
	r = bE
	s = G
	goto a
b0:
	hu = m.G5
	G = m.Env.PyNumber_Power(m, P, ac, hu)
	a = m.M
	if G != 0 {
		goto ch
	}
	dV = ac
	goto b1
az:
	hA = m.Env.PyUnicode_Format(m, bD, G)
	a = m.M
	ad = hA
	goto cj
ck:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto aA
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	hB = m.G65
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ae = Fn4845(m, hC, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if ae == 0 {
		bM = d4
		bN = bE
		goto A
	}
	bF = 0
	Fn4891(m, ae, bF, bF)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	o = bF
	p = d
	q = bG
	r = bE
	s = bG
	goto a
ce:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cl
	}
	hF = m.G15
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eb, hG)
	a = m.M
	if hH == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	ec = Fn4855(m, bH)
	a = m.M
	if ec == 0 {
		goto X
	}
	C = ec
	goto aw
cf:
	hL = m.Env.PyObject_GetAttr(m, C, ed)
	a = m.M
	e = hL
	goto cg
cb:
	hP = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	Q = hP
	goto cc
cd:
	S = m.Env.PyNumber_Negative(m, Q)
	a = m.M
	if S == 0 {
		o = R
		p = d
		q = Q
		r = H
		s = e
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	af = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if af == 0 {
		eo = 0
		g = R
		t = d
		h = eo
		w = H
		i = eo
		j = e
		k = S
		goto c
	}
	hQ = m.G5
	I = m.Env.PyNumber_Power(m, S, af, hQ)
	a = m.M
	if I == 0 {
		g = R
		t = d
		h = af
		w = H
		i = 0
		j = e
		k = S
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	er = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	hR = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[12])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if eu == 0 {
		goto cm
	}
	hT = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	T = hT
cn:
	if T != 0 {
		goto co
	}
	ev = 0
cp:
	g = R
	t = d
	h = ev
	w = 909
	i = I
	j = e
	k = 0
	goto c
cm:
	hU = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	T = hU
	goto cn
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aG
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	ag = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if ag != 0 {
		goto cr
	}
	g = R
	t = d
	h = 0
	w = 909
	i = I
	j = e
	k = U
	goto c
co:
	U = m.Env.PyNumber_Negative(m, T)
	a = m.M
	if U != 0 {
		goto cq
	}
	ev = T
	goto cp
cr:
	hV = m.G5
	az = m.Env.PyNumber_Power(m, U, ag, hV)
	a = m.M
	if az == 0 {
		g = R
		t = d
		h = ag
		w = 909
		i = I
		j = e
		k = U
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto aH
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hX = m.G21
	if hW == hX {
		goto cs
	}
	ah = 0
	eG = -2147483646
	eH = b6
	aA = e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	hY = Fn4845(m, aA, eH, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hY
	if ah == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aJ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	eM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	eO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eO {
		aB = H
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eP
	if eP == 0 {
		e2 = H
		e3 = aA
		goto V
	}
	aB = H
	goto d
cs:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eC + 1
cu:
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eD + 1
cv:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto aL
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	ah = bJ
	eG = 3
	eH = b + 128
	aA = bI
	goto ct
bn:
	h0 = m.G34
	if eQ == h0 {
		iu = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		bg = iu
		goto Z
	}
	iv = Fn5055(m, c)
	a = m.M
	bg = iv
	goto Z
bp:
	h3 = m.G34
	if eR == h3 {
		ix = m.Env.PyLong_AsDouble(m, f)
		a = m.M
		bh = ix
		goto aa
	}
	iy = Fn5055(m, f)
	a = m.M
	bh = iy
	goto aa
br:
	h6 = m.Env.PyFloat_FromDouble(m, fH)
	a = m.M
	aL = h6
	goto bs
bg:
	il = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[2])))
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	l = aP
	goto b
bh:
	aM = Fn5045(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	eV = 915
	if aM == 0 {
		aR = cg
		aS = eV
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ih = m.G33
	if ig == ih {
		ai = aM
		goto Y
	}
	V = 0
	ii = Fn5046(m, b+172)
	a = m.M
	if ii < V {
		g = V
		t = V
		h = V
		w = eV
		i = V
		j = V
		k = V
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ai = ij
	goto Y
bj:
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		l = aN
		goto b
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		l = aN
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aN
	goto b
}
func Fn5799(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, dR, d, dS, bb, dT, dU, dV, bc, bd, at, aG, be, bf, bg, bh int32
	var bi, bj, aH, dW, dX, dY, dZ, aI, bk, aJ, bl, d0, bm, aK, d1, bn int32
	var d2, bo, bp, bq, br, bs, bt, bu, aL, g, W, bv, bw, aM, d3, d4 int32
	var H, au, s, d5, d6, bx, by, d7, bz, bA, aN, X, d8, d9, aO, av int32
	var aP, aQ, aw, ax, aR, aS, ay, aT, ea, eb, bB, bC, az, ec, aA, bD int32
	var bE, ed, bF, bG, aU, aB, bH, ee, bI, bJ, aV, aW, bK, bL, bM, bN int32
	var bO, aX, aY, ef, eg, eh, bP, I, ei, bQ, ej, bR, aZ, ek, bS, el int32
	var bT, em, en, bU, Y, bV, bW, bX, bY, eo, ep, a0, eq, er, es, bZ int32
	var b0, b1, et, eu, ev, ew, a1, ex, ey, ez, eA, a2, eB, eC, b2, eD int32
	var eE, eF, eG, eH, eI, eJ, b3, a3, eK, eL, eM, eN, k, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, J, b4, eZ, e0, e1, b5, b6, Z int32
	var e2, e3, e4, e5, t, e6, b7, e7, e8, e9, b8, b9, aa, fa, fb, fc int32
	var fd, u, fe, ca, ff, fg, fh, cb, cc, ab, fi, fj, fk, fl, v, fm int32
	var cd, fn, fo, fp, ce, cf, ac, fq, fr, fs, ft, w, fu, cg, fv, fw int32
	var fx, ch, ci, ad, fy, fz, fA, fB, x, fC, cj, fD, fE, fF, ck, cl int32
	var ae, fG, fH, fI, fJ, y, fK, cm, fL, fM, fN, cn, co, af, fO, fP int32
	var fQ, fR, z, fS, cp, fT, fU, fV, cq, cr, ag, fW, fX, fY, fZ, A int32
	var f0, cs, f1, f2, f3, ct, cu, ah, f4, f5, f6, f7, B, f8, cv, f9 int32
	var ga, gb, cw, cx, ai, gc, gd, ge, gf, C, gg, cy, gh, gi, gj, cz int32
	var cA, aj, gk, gl, gm, gn, D, gp, cB, gq, gr, gs, cC, cD, ak, gt int32
	var gu, gv, gw, E, gx, cE, gy, gz, gA, cF, cG, al, gB, gC, gD, gE int32
	var F, gF, cH, gG, gH, gI, cI, cJ, am, gJ, gK, gL, gM, G, gN, cK int32
	var gO, gP, gQ, cL, cM, l, a4, gR, gS, gT, gU, gV, gW, gX, gY, an int32
	var gZ, g0, g1, g2, o, g3, ao, cN, g4, g5, g6, cO, cP, ap, g7, g8 int32
	var g9, ha, p, hb, hc, a5, cQ, cR, hd, he, hf, cS, cT, aq, hg, hh int32
	var hi, hj, q, hk, hl, a6, cU, cV, hm, hn, ho, cW, cX, K, cY, hp int32
	var hq, L, hr, cZ, c0, hs, ht, hu, hv, hw, hx, aC, c1, c2, c3, hy int32
	var hz, hA, j, hB, hC, N, c4, hD, hE, hF, c5, c6, hG, hH, O, c7 int32
	var hI, hJ, hK, c8, c9, hL, hM, P, da, hN, hO, hP, db, dc, hQ, hR int32
	var Q, dd, hS, hT, hU, de, df, hV, hW, R, dg, hX, hY, hZ, dh, di int32
	var h0, h1, S, h2, h3, dj, dk, dl, h4, h5, dm, T, dn, h6, h7, h8 int32
	var do, dp, U, h9, ia, n, ib, dq, ic, dr, id, ie, V, aD, ds, ar int32
	var dt, du, ig, ih, aE, dv, dw, dx, dy, r, dz, dA, ii, ij, ik, dB int32
	var il, im, in, dC, dD, dE, io, ip, iq, h, i, dF, dG, e, f, dH int32
	var dI, dJ, ir, is, it, a7, a8, dK, dL, b, c, iu, dM, iv, iw, a9 int32
	var dN, aF, ix, dO, dP, iy, iz, iA, iB, iC, iD, dQ, ba int32
	var iE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, e6, fe, fm, fu, fC, fK, fS, f0, f8, gg, gp, gx, gF, gN, g3
	_, _ = hb, hk
	as = 0
	dR = m.G0
	d = dR - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	dS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[15])))
	if bb == as {
		goto S
	}
	if bb == l0 {
		ba = as
		goto i
	}
	dT = m.G1
	dU = m.G6
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.Env.PyErr_SetString(m, dV, dT+91524)
	a = m.M
	ba = -1
i:
	m.G0 = d + 272
	return ba
S:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bc {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc + 1
T:
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[16]))) = at
	aG = 0
	if at != 0 {
		goto U
	}
	b = aG
	c = 1
a:
	iu = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[15])))
	if dM == 0 {
		goto V
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[16])))
	if b^1|base.B2i32(iw == 0) != 0 {
		aF = dM
		goto W
	}
	a9 = m.G1
	Fn5816(m, a9+39560, c, a9+2650)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[15])))
	if dN == 0 {
		goto e
	}
	aF = dN
W:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[15]))) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto e
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP
	if dP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e:
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[15])))
	if iD != 0 {
		goto X
	}
	dQ = -1
Y:
	ba = dQ
	goto i
U:
	be = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < be {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = be + 1
Z:
	bf = m.G1
	bg = m.Env.PyImport_AddModuleRef(m, bf+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[17]))) = bg
	if bg == 0 {
		b = aG
		c = 1
		goto a
	}
	bh = m.G1
	bi = m.Env.PyImport_AddModuleRef(m, bh+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[18]))) = bi
	if bi == 0 {
		b = aG
		c = 1
		goto a
	}
	bj = 0
	aH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[15])))
	dX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	dY = m.Env.PyObject_SetAttrString(m, dW, aH+76223, dX)
	a = m.M
	if !(bj <= dY) {
		b = bj
		c = 1
		goto a
	}
	dZ = m.G7
	aI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if aI&-65536 == 51314688 {
		goto aa
	}
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aI)>>(uint(bk)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + 39565
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ + 49329
	bl = d + 64
	d0 = m.Env.PyOS_snprintf(m, bl, int32(200), aJ+66380, d+bk)
	a = m.M
	bm = 1
	aK = 0
	d1 = m.Env.PyErr_WarnEx(m, aK, bl, bm)
	a = m.M
	if d1 < aK {
		b = aK
		c = bm
		goto a
	}
aa:
	bn = 0
	d2 = m.G1
	bo = m.Env.PyTuple_New(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[19]))) = bo
	if bo == 0 {
		b = bn
		c = 1
		goto a
	}
	bp = 0
	bq = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, bq+95378, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20]))) = br
	if br == 0 {
		b = bp
		c = 1
		goto a
	}
	bs = 0
	bt = m.G1
	bu = m.Env.PyUnicode_FromStringAndSize(m, bt+95378, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21]))) = bu
	if bu == 0 {
		b = bs
		c = 1
		goto a
	}
	aL = 0
	g = m.Env.PyBytes_FromStringAndSize(m, aL, int32(7922))
	a = m.M
	if g == aL {
		b = aL
		c = 1
		goto a
	}
	W = g + 16
	bv = 0
	bw = bv
	aM = bv
ab:
	d3 = m.G1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+284752+aM))))
	H = bw
	au = d4 | 65280
	s = aM + 1
ac:
	if au&1 == 0 {
		goto ad
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+284752+s))))
	*(*uint8)(unsafe.Add(a, uint32(W+H))) = uint8(d6)
	bx = 1
	aw = H + bx
	ax = s + bx
ae:
	if 7922 <= uint32(aw) {
		goto af
	}
	if au&512 == 0 {
		bw = aw
		aM = ax
		goto ab
	}
	H = aw
	au = int32(uint32(au) >> 1)
	s = ax
	goto ac
af:
	if ax != 5347 {
		goto ag
	}
	aR = 0
	aS = aR
	ay = aR
	aT = aR
ah:
	ea = m.G1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea+284224+ay))))
	bB = eb & 8191
	bC = 0
	az = m.Env.PyUnicode_DecodeUTF8(m, W+aS, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = az
	if az == bC {
		aA = az
		goto j
	}
	if uint32(aT) < 9 {
		aA = az
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aA = ec
j:
	if aA != 0 {
		goto ai
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	b = 0
	c = 1
	goto a
ad:
	by = s + 2
	d7 = m.G1
	bz = d7 + 284752 + s
	bA = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	aN = bA & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if bA <= -1 {
		goto aj
	}
	aO = by
	av = X
	aP = aN
l:
	aQ = av + 3
	if aQ == 0 {
		goto ak
	}
	base.MemoryCopy(m, W+H, W+(H-(aP+av))+-3, aQ)
ak:
	aw = aQ + H
	ax = aO
	goto ae
aj:
	if !(base.I32_extend8_s(X) < 0) {
		aO = by
		av = X & 31
		aP = X<<2&384 + aN
		goto l
	}
	d8 = m.G1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+284752+s+2))))
	aO = s + 3
	av = d9
	aP = X<<7&16256 + aN
	goto l
ag:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+64509)
	a = m.M
	a7 = 1
	a8 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		b = a8
		c = a7
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL != 0 {
		b = a8
		c = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = a8
	c = a7
	goto a
al:
	aU = bF
	aB = -68
am:
	bH = m.G1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bH+284672+aB+68))))
	bI = ee & 511
	bJ = m.Env.PyBytes_FromStringAndSize(m, W+aU, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH+861588+aB+704))) = bJ
	if bJ != 0 {
		goto an
	}
	aV = 1
	aW = 0
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		b = aW
		c = aV
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		b = aW
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = aW
	c = aV
	goto a
ai:
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed+861588+ay+200))) = aA
	bF = aS + bB
	bG = aT + 1
	if bG != 109 {
		aS = bF
		ay = ay + 4
		aT = bG
		goto ah
	}
	goto al
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aX = 200
ap:
	aY = 1
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef+861588+aX)))
	eh = m.Env.PyObject_Hash(m, eg)
	a = m.M
	if eh == -1 {
		goto aq
	}
	bP = aX + 4
	if bP != 704 {
		aX = bP
		goto ap
	}
	I = 0
	ei = m.G1
	bQ = m.Env.PyLong_FromLong(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[22]))) = bQ
	if bQ == I {
		b = I
		c = aY
		goto a
	}
	ej = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[23]))) = bR
	if bR == 0 {
		b = I
		c = aY
		goto a
	}
	aZ = 1
	ek = m.G1
	bS = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[24]))) = bS
	if bS == 0 {
		b = I
		c = aZ
		goto a
	}
	el = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[25]))) = bT
	if bT == 0 {
		b = I
		c = aZ
		goto a
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto c
	}
	en = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	bU = 1
	Y = m.Env.PyTuple_Pack(m, bU, d)
	a = m.M
	if Y == 0 {
		goto ar
	}
	bV = m.G1
	bW = Fn5800(m, 0, bV+723408, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[26]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		a0 = bW
		goto as
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
at:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[26])))
	a0 = ep
as:
	if a0 != 0 {
		bZ = a0
		goto n
	}
ar:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto au
	}
	b = bU
	c = 1
	goto a
an:
	bM = aB + 4
	if bM != 0 {
		aU = aU + bI
		aB = bM
		goto am
	}
	goto ao
c:
	dJ = 1
	b = dJ
	c = dJ
	goto a
b:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		b = b3
		c = e
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		b = b3
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = 1
	c = e
	goto a
d:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if dF <= 1073741823 {
		goto av
	}
	b = 1
	c = h
	goto a
aw:
	io = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ip = *(*int32)(unsafe.Add(a, uint32(d)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn5812(m, K, io, ip, iq)
	a = m.M
	b = 1
	c = 597
	goto a
aq:
	b = 0
	c = aY
	goto a
n:
	b0 = m.G1
	b1 = Fn5800(m, bZ, b0+723496, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[27]))) = b1
	if b1 != 0 {
		goto ax
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		goto c
	}
ax:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu != 0 {
		goto c
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[28])))
	if ew == 0 {
		goto ay
	}
	a1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[15])))
	ey = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[29])))
	ez = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	eA = m.Env.PyObject_SetAttr(m, ex, ey, ez)
	a = m.M
	if eA < 0 {
		goto c
	}
ay:
	a2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a2 == 0 {
		goto c
	}
	eB = m.G1
	eC = m.Env.PyDict_GetItemString(m, a2, eB+39565)
	a = m.M
	if eC != 0 {
		goto az
	}
	b2 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[15])))
	eE = m.Env.PyDict_SetItemString(m, a2, b2+39565, eD)
	a = m.M
	if eE < 0 {
		goto c
	}
az:
	eF = Fn5801(m)
	a = m.M
	if eF < 0 {
		goto c
	}
	eG = Fn5802(m)
	a = m.M
	if eG < 0 {
		goto c
	}
	eH = Fn5803(m)
	a = m.M
	if eH < 0 {
		goto c
	}
	eI = Fn5804(m)
	a = m.M
	if eI < 0 {
		goto c
	}
	eJ = Fn5805(m)
	a = m.M
	if eJ < 0 {
		goto c
	}
	b3 = 1
	a3 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16])))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[32])))
	eN = m.Env.PyDict_SetItem(m, eK, eL, eM)
	a = m.M
	if 0 <= eN {
		goto aA
	}
	b = 1
	c = 35
	goto a
au:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[26])))
	bZ = es
	goto n
aA:
	k = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eX
	iE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = iE
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eY
	J = Fn5806(m, d+64, 13)
	a = m.M
	if J == 0 {
		b = 1
		c = 129
		goto a
	}
	b4 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[16])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[45])))
	e1 = m.Env.PyDict_SetItem(m, eZ, e0, J)
	a = m.M
	if !(0 <= e1) {
		e = 129
		f = J
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	Z = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[46])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[47])))
	t = Fn5807(m, Z+723136, e2, e3, e4, e5)
	a = m.M
	if t == 0 {
		b = 1
		c = 133
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b7 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[16])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[33])))
	e9 = m.Env.PyDict_SetItem(m, e7, e8, t)
	a = m.M
	if !(0 <= e9) {
		e = 133
		f = t
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aa = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[48])))
	u = Fn5807(m, aa+723152, fa, fb, fc, fd)
	a = m.M
	if u == 0 {
		b = 1
		c = 138
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ca = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[16])))
	fg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[34])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, u)
	a = m.M
	if !(0 <= fh) {
		e = 138
		f = u
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	ab = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[46])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[16])))
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	v = Fn5807(m, ab+723168, fi, fj, fk, fl)
	a = m.M
	if v == 0 {
		b = 1
		c = 148
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[16])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[36])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, v)
	a = m.M
	if !(0 <= fp) {
		e = 148
		f = v
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ac = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	w = Fn5807(m, ac+723184, fq, fr, fs, ft)
	a = m.M
	if w == 0 {
		b = 1
		c = 164
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[16])))
	fw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[37])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, w)
	a = m.M
	if !(0 <= fx) {
		e = 164
		f = w
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	ad = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[35])))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[16])))
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	x = Fn5807(m, ad+723200, fy, fz, fA, fB)
	a = m.M
	if x == 0 {
		b = 1
		c = 171
		goto a
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[16])))
	fE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[35])))
	fF = m.Env.PyDict_SetItem(m, fD, fE, x)
	a = m.M
	if !(0 <= fF) {
		e = 171
		f = x
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	ae = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[16])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[52])))
	y = Fn5807(m, ae+723216, fG, fH, fI, fJ)
	a = m.M
	if y == 0 {
		b = 1
		c = 182
		goto a
	}
	fK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[16])))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[39])))
	fN = m.Env.PyDict_SetItem(m, fL, fM, y)
	a = m.M
	if !(0 <= fN) {
		e = 182
		f = y
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	af = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[41])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[53])))
	z = Fn5807(m, af+723232, fO, fP, fQ, fR)
	a = m.M
	if z == 0 {
		b = 1
		c = 192
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	fU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[41])))
	fV = m.Env.PyDict_SetItem(m, fT, fU, z)
	a = m.M
	if !(0 <= fV) {
		e = 192
		f = z
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	ag = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[46])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	A = Fn5807(m, ag+723248, fW, fX, fY, fZ)
	a = m.M
	if A == 0 {
		b = 1
		c = 199
		goto a
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	cs = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[16])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[38])))
	f3 = m.Env.PyDict_SetItem(m, f1, f2, A)
	a = m.M
	if !(0 <= f3) {
		e = 199
		f = A
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	ah = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[42])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[46])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[55])))
	B = Fn5807(m, ah+723264, f4, f5, f6, f7)
	a = m.M
	if B == 0 {
		b = 1
		c = 204
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
	ga = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[42])))
	gb = m.Env.PyDict_SetItem(m, f9, ga, B)
	a = m.M
	if !(0 <= gb) {
		e = 204
		f = B
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	ai = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[46])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[56])))
	C = Fn5807(m, ai+723280, gc, gd, ge, gf)
	a = m.M
	if C == 0 {
		b = 1
		c = 211
		goto a
	}
	gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	cy = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[16])))
	gi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[40])))
	gj = m.Env.PyDict_SetItem(m, gh, gi, C)
	a = m.M
	if !(0 <= gj) {
		e = 211
		f = C
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	aj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[57])))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[16])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[58])))
	D = Fn5807(m, aj+723296, gk, gl, gm, gn)
	a = m.M
	if D == 0 {
		b = 1
		c = 221
		goto a
	}
	gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cB = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[16])))
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[57])))
	gs = m.Env.PyDict_SetItem(m, gq, gr, D)
	a = m.M
	if !(0 <= gs) {
		e = 221
		f = D
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	ak = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[59])))
	gu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[46])))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	gw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	E = Fn5807(m, ak+723312, gt, gu, gv, gw)
	a = m.M
	if E == 0 {
		b = 1
		c = 274
		goto a
	}
	gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	cE = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[16])))
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59])))
	gA = m.Env.PyDict_SetItem(m, gy, gz, E)
	a = m.M
	if !(0 <= gA) {
		e = 274
		f = E
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	al = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[61])))
	gC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[46])))
	gD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	gE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[62])))
	F = Fn5807(m, al+723328, gB, gC, gD, gE)
	a = m.M
	if F == 0 {
		b = 1
		c = 294
		goto a
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	cH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[16])))
	gH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[61])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, F)
	a = m.M
	if !(0 <= gI) {
		e = 294
		f = F
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	am = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[46])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16])))
	gM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	G = Fn5807(m, am+723344, gJ, gK, gL, gM)
	a = m.M
	if G == 0 {
		b = 1
		c = 309
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[16])))
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[63])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, G)
	a = m.M
	if !(0 <= gQ) {
		e = 309
		f = G
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 330
		goto a
	}
	a4 = 330
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[65])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, l, gS, gT)
	a = m.M
	if gU < 0 {
		e = a4
		f = l
		goto b
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[66])))
	gX = m.G11
	gY = m.Env.PyDict_SetItem(m, l, gW, gX)
	a = m.M
	if gY < 0 {
		e = a4
		f = l
		goto b
	}
	an = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[44])))
	g0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[46])))
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	g2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[67])))
	o = Fn5807(m, an+723360, gZ, g0, g1, g2)
	a = m.M
	if o == 0 {
		e = a4
		f = l
		goto b
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	if ao == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	cN = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[16])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[44])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, o)
	a = m.M
	if !(0 <= g6) {
		h = 330
		i = o
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	ap = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[46])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[16])))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[69])))
	p = Fn5807(m, ap+723376, g7, g8, g9, ha)
	a = m.M
	if p == 0 {
		b = 1
		c = 477
		goto a
	}
	hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	hc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = a5
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
aB:
	cR = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[16])))
	he = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[68])))
	hf = m.Env.PyDict_SetItem(m, hd, he, p)
	a = m.M
	if !(0 <= hf) {
		h = 477
		i = p
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	aq = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[43])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[46])))
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[16])))
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[71])))
	q = Fn5807(m, aq+723392, hg, hh, hi, hj)
	a = m.M
	if q == 0 {
		b = 1
		c = 537
		goto a
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	hl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = a6
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU + 1
aC:
	cV = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[16])))
	hn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[43])))
	ho = m.Env.PyDict_SetItem(m, hm, hn, q)
	a = m.M
	if !(0 <= ho) {
		h = 537
		i = q
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5808(m, K, d+60, d+56, d+52)
	a = m.M
	cY = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[73])))
	L = Fn5809(m, hq, d+64, 1)
	a = m.M
	if L == 0 {
		goto G
	}
	hr = Fn5810(m, L)
	a = m.M
	if hr < 0 {
		goto G
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Fn5798(m, hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn5798(m, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn5798(m, hu)
	a = m.M
aD:
	j = 1
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[39])))
	N = Fn5813(m, hC)
	a = m.M
	if N != 0 {
		goto aE
	}
	b = j
	c = 602
	goto a
G:
	Fn5798(m, L)
	a = m.M
	hv = m.G3
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = Fn5811(m, K, hw)
	a = m.M
	if hx == 0 {
		goto aw
	}
	aC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = c1
	if aC == c1 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
h:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn5812(m, K, hy, hz, hA)
	a = m.M
	goto aD
aE:
	c4 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[16])))
	hE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[74])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, N)
	a = m.M
	if !(0 <= hF) {
		h = 602
		i = N
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto I
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[41])))
	O = Fn5813(m, hH)
	a = m.M
	if O == 0 {
		b = j
		c = 603
		goto a
	}
	c7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[16])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[75])))
	hK = m.Env.PyDict_SetItem(m, hI, hJ, O)
	a = m.M
	if !(0 <= hK) {
		h = 603
		i = O
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[38])))
	P = Fn5813(m, hM)
	a = m.M
	if P == 0 {
		b = j
		c = 604
		goto a
	}
	da = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[16])))
	hO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[76])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, P)
	a = m.M
	if !(0 <= hP) {
		h = 604
		i = P
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		goto K
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[42])))
	Q = Fn5813(m, hR)
	a = m.M
	if Q == 0 {
		b = j
		c = 605
		goto a
	}
	dd = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[16])))
	hT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[77])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, Q)
	a = m.M
	if !(0 <= hU) {
		h = 605
		i = Q
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[40])))
	R = Fn5813(m, hW)
	a = m.M
	if R == 0 {
		b = j
		c = 606
		goto a
	}
	dg = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[16])))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[78])))
	hZ = m.Env.PyDict_SetItem(m, hX, hY, R)
	a = m.M
	if !(0 <= hZ) {
		h = 606
		i = R
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto M
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = di
	if di != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[29])))
	S = Fn5813(m, h1)
	a = m.M
	if S == 0 {
		b = j
		c = 608
		goto a
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[30])))
	dj = Fn5814(m, S, h3)
	a = m.M
	if !(0 <= dj) {
		h = 608
		i = S
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
N:
	if dj == 0 {
		goto f
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[79])))
	dm = 0
	T = Fn5809(m, h5, dm, dm)
	a = m.M
	if T != 0 {
		goto aF
	}
	b = j
	c = 610
	goto a
aG:
	if 1073741823 < aD {
		b = j
		c = U
		goto a
	}
	dE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		b = j
		c = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = j
	c = U
	goto a
f:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		goto c
	}
	dz = 1
	dA = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[80])))
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[81])))
	ik = m.Env.PyDict_SetItem(m, r, ii, ij)
	a = m.M
	if ik < 0 {
		h = dz
		i = r
		goto d
	}
	dB = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[16])))
	im = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[82])))
	in = m.Env.PyDict_SetItem(m, il, im, r)
	a = m.M
	if in < 0 {
		h = dz
		i = r
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
aF:
	dn = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[16])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[79])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, T)
	a = m.M
	if !(0 <= h8) {
		h = 610
		i = T
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	U = 611
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[79])))
	n = Fn5813(m, ia)
	a = m.M
	if n == 0 {
		b = j
		c = U
		goto a
	}
	ib = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[83])))
	ic = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dr == 0 {
		goto aH
	}
	id = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, n, dq)
	a = m.M
	V = id
aI:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if V == 0 {
		goto aG
	}
	if 1073741823 < aD {
		goto P
	}
	ds = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	if ds != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	ar = Fn5815(m, V, d+68, -2147483648)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	if ar == 0 {
		b = j
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ar
	aE = Fn5815(m, ih, d+68, -2147483647)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto R
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	if aE == 0 {
		b = j
		c = U
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dy
	if dy != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto f
aH:
	ie = m.Env.PyObject_GetAttr(m, n, dq)
	a = m.M
	V = ie
	goto aI
av:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	if dG != 0 {
		b = 1
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = 1
	c = h
	goto a
V:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto e
	}
	iz = m.G1
	iA = m.G3
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetString(m, iB, iz+39560)
	a = m.M
	goto e
X:
	dQ = 0
	goto Y
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fy, b, fz, a9, ba, b1, fA, fB, G, aS, fC, fD, fE, aT, b2 int32
	var n, aU, b3, fF, fG, b4, c, b5, b6, aV, fH, fI, fJ, b7, b8, b9 int32
	var ca, am, k, fK, cb, bb, fL, fM, fN, fO, an, bc, cc, cd, fP, ce int32
	var fQ, fR, fS, fT, fU, cf, fV, cg, fW, ao, ch, fX, ci, ap, cj, ck int32
	var cl, H, fY, cm, cn, co, cp, cq, cr, bd, aW, cs, fZ, f0, f1, f2 int32
	var ct, f3, be, f4, f5, s, cu, cv, f6, f7, cw, aq, cx, bf, cy, cz int32
	var cA, cB, f8, cC, f9, ga, bg, gb, gc, cD, gd, cE, ge, gf, gg, gh int32
	var bh, cF, cG, cH, gi, gj, gk, gl, gm, cI, gn, gp, t, cJ, cK, gq int32
	var gr, cL, q, cM, bi, cN, cO, cP, gs, gt, cQ, cR, cS, gu, bj, aX int32
	var cT, d, cU, gv, bk, gw, ar, cV, cW, gx, gy, gz, cX, I, bl, cY int32
	var cZ, c0, c1, gA, bm, gB, as, c2, c3, gC, gD, gE, c4, u, c5, c6 int32
	var c7, c8, gF, gG, gH, gI, X, c9, da, gJ, gK, Y, gL, at, bn, db int32
	var bo, dc, dd, de, df, au, dg, bp, bq, br, gM, gN, bs, dh, gO, di int32
	var dj, gP, bt, gQ, av, dk, dl, gR, gS, gT, dm, gU, gV, J, bu, dn int32
	var do, dp, dq, gW, bv, gX, aw, dr, ds, gY, gZ, g0, dt, v, du, dv int32
	var dw, dx, g1, g2, g3, g4, Z, dy, dz, aa, bw, aY, dA, bx, g5, by int32
	var ax, dB, ay, dC, dD, g6, K, dE, dF, dG, g7, bz, g8, az, dH, dI int32
	var g9, ha, hb, dJ, L, dK, dL, dM, dN, dO, dP, dQ, dR, hc, bA, hd int32
	var aA, dS, dT, he, hf, hg, dU, l, dV, bB, hh, aZ, aB, dW, aC, dX int32
	var aD, dY, dZ, hi, E, d0, d1, d2, d3, d4, d5, hj, hk, hl, hm, e int32
	var d6, d7, d8, d9, ea, bC, hn, bD, a0, aE, eb, aF, ec, ed, ho, f int32
	var ee, ef, eg, hp, a1, hq, hr, hs, eh, ht, ei, ej, hu, hv, hw, hx int32
	var ek, el, hy, em, en, hz, eo, hA, ep, hB, eq, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, bE, hM, er, hN, es, et, eu, hO, ev, ew, hP int32
	var hQ, ex, hR, ey, ez, hS, hT, eA, hU, eB, eC, eD, hV, hW, eE, eF int32
	var hX, eG, hY, eH, hZ, eI, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var w, a2, ia, ib, ic, eJ, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, B, C, D, a3, a4, bF, eK, F, eL, eM, eN int32
	var aG, eO, a5, eP, it, iu, ab, iv, aH, bG, eQ, bH, eR, eS, eT, eU int32
	var aI, eV, bI, bJ, bK, iw, ix, bL, eW, iy, eX, iz, iA, aJ, eY, a6 int32
	var eZ, iB, iC, ac, iD, aK, bM, e0, bN, e1, e2, e3, e4, aL, e5, bO int32
	var bP, bQ, iE, iF, bR, e6, iG, e7, iH, iI, aM, e8, a7, e9, iJ, bS int32
	var fa, iK, iL, iM, iN, ad, fb, fc, fd, fe, iO, bT, ff, iP, iQ, fg int32
	var iR, fh, ae, aN, aO, aP, fi, fj, N, af, ag, ah, fk, fl, O, P int32
	var Q, R, S, fm, fn, x, y, z, A, g, h, i, j, fo, T, U int32
	var V, W, ai, aj, ak, al, fp, fq, bU, bV, bW, bX, r, p, o, fr int32
	var fs, a8, ft, fu, fv, aQ, aR int32
	var iS int64
	var iT, iU, fw, bY, iV, fx, bZ, iW float64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f3, gm, hK, h8, ii, in, is
	b0 = 0
	fy = m.G0
	b = fy - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	fz = m.G1
	iS = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	if l3 == b0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto f
	}
	if a9 == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 51043
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 95378
	fH = m.G10
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aV+94797, b+112)
	a = m.M
f:
	fv = m.G1
	Fn6114(m, fv+51038, 91, fv+3938)
	a = m.M
	aQ = 0
	aR = b
n:
	m.G0 = aR + 192
	return aQ
c:
	fr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fr {
		goto O
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fs
	if fs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if a8 == 0 {
		aQ = p
		aR = o
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ft {
		aQ = p
		aR = o
		goto n
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fu
	if fu != 0 {
		aQ = p
		aR = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aQ = p
	aR = o
	goto n
x:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = bV
	p = bW
	o = bX
	goto c
o:
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fp {
		r = aj
		p = ak
		o = al
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq
	if fq != 0 {
		r = aj
		p = ak
		o = al
		goto c
	}
	bU = ai
	bV = aj
	bW = ak
	bX = al
	goto x
g:
	if T == 0 {
		r = U
		p = V
		o = W
		goto c
	}
	ai = T
	aj = U
	ak = V
	al = W
	goto o
a:
	fo = m.G1
	Fn6114(m, fo+51038, j, fo+3938)
	a = m.M
	T = g
	U = h
	V = 0
	W = i
	goto g
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	am = 0
	k = Fn6160(m, c, am, am)
	a = m.M
	if k != 0 {
		goto aW
	}
	g = am
	h = c
	i = b
	j = 93
	goto a
aX:
	if G == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto f
y:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aU + 1
	if aU == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aU + 2
Q:
	b3 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	b4 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fG, b+176, int32(-2147483646), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if c != 0 {
		goto aV
	}
	g = b4
	h = n
	i = b
	j = 92
	goto a
M:
	if l2 != 1 {
		goto aU
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b2 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	n = aT
	goto y
N:
	fA = m.G1
	fB = Fn6154(m, l3, l1+l2<<2, b+176, b+172, l2, a9, fA+51043)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fB < 0 {
		goto aX
	}
	if l2 != 0 {
		n = G
		goto y
	}
	if G != 0 {
		n = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS + 51043
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS + 95378
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aS+94797, b+144)
	a = m.M
	goto f
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	goto N
aW:
	fK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[88])))
	if k == cb {
		goto S
	}
	bb = 0
	fL = m.G5
	if k == fL {
		ap = bb
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fN = m.G20
	if fM != fN {
		goto a0
	}
	fO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fO != 1 {
		ap = bb
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = an & 32
	cc = int32(uint32(an)>>2) & 7
	if cc == 1 {
		goto a1
	}
	if cc != 2 {
		goto a2
	}
	if bc == 0 {
		goto a3
	}
	if an&64 != 0 {
		goto a4
	}
	cd = 28
a5:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(k+cd))))
	ao = fP
q:
	if ao == 35 {
		goto S
	}
	ap = bb
p:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if ap == 0 {
		goto a6
	}
	cl = 0
	H = Fn6160(m, c, 1, cl)
	a = m.M
	if H != 0 {
		goto a7
	}
	g = cl
	h = c
	i = b
	j = 95
	goto a
b:
	g = z
	h = x
	i = y
	j = A
	goto a
U:
	x = c
	y = b
	z = d
	A = 99
	goto b
V:
	x = c
	y = b
	z = d
	A = 100
	goto b
z:
	x = c
	y = b
	z = d
	A = 101
	goto b
W:
	x = c
	y = b
	z = d
	A = 105
	goto b
i:
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		x = O
		y = P
		z = Q
		A = R
		goto b
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		x = O
		y = P
		z = Q
		A = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = O
	y = P
	z = Q
	A = R
	goto b
j:
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fk {
		goto X
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fl
	if fl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if ah == 0 {
		x = c
		y = b
		z = af
		A = ag
		goto b
	}
	O = c
	P = b
	Q = af
	R = ag
	S = ah
	goto i
r:
	fi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	if aN == 0 {
		x = c
		y = b
		z = aO
		A = aP
		goto b
	}
	N = aN
	af = aO
	ag = aP
	ah = 0
	goto j
s:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[89])))
	ad = Fn6112(m, iN)
	a = m.M
	if ad != 0 {
		goto a8
	}
	x = c
	y = b
	z = d
	A = 103
	goto b
k:
	iJ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[90])))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fa <= 1073741823 {
		goto a9
	}
	T = d
	U = c
	V = bS
	W = b
	goto g
Z:
	iB = m.G5
	iC = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[91])))
	if d == iB {
		goto aa
	}
	iD = m.G5
	if ac == iD {
		goto aa
	}
	if d == ac {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if aK != bM {
		goto ba
	}
	aL = int32(uint32(aK) >> 3)
bb:
	if aL == 0 {
		goto s
	}
	if aL == 1 {
		goto bc
	}
	e5 = aL<<2 + 8
	bO = d + e5
	bP = aL
	bQ = ac + e5
bd:
	iE = *(*int32)(unsafe.Add(a, uint32(bO)))
	iF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = iE - iF
	if uint32(bP) < 2 {
		aM = bR
		goto ab
	}
	e6 = -4
	if bR == 0 {
		bO = bO + e6
		bP = bP + -1
		bQ = bQ + e6
		goto bd
	}
	aM = bR
ab:
	if aM == 0 {
		goto s
	}
	if aK&2 != 0 {
		goto be
	}
	e8 = aM
bf:
	a7 = e8
A:
	e9 = base.B2i32(0 < a7)
bg:
	if e9 == 0 {
		goto s
	}
	goto k
t:
	it = m.G5
	iu = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[92])))
	if d == it {
		goto ac
	}
	iv = m.G5
	if ab == iv {
		goto ac
	}
	if d == ab {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aH != bG {
		goto bh
	}
	aI = int32(uint32(aH) >> 3)
bi:
	if aI == 0 {
		goto k
	}
	if aI == 1 {
		goto bj
	}
	eV = aI<<2 + 8
	bI = d + eV
	bJ = aI
	bK = ab + eV
bk:
	iw = *(*int32)(unsafe.Add(a, uint32(bI)))
	ix = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = iw - ix
	if uint32(bJ) < 2 {
		aJ = bL
		goto ad
	}
	eW = -4
	if bL == 0 {
		bI = bI + eW
		bJ = bJ + -1
		bK = bK + eW
		goto bk
	}
	aJ = bL
ad:
	if aJ == 0 {
		goto k
	}
	if aH&2 != 0 {
		goto bl
	}
	eY = aJ
bm:
	a6 = eY
B:
	eZ = base.B2i32(a6 < 1)
bn:
	if eZ != 0 {
		goto k
	}
	goto Z
ae:
	if eP == 0 {
		goto Z
	}
	goto t
u:
	eP = base.B2i32(a5 < 1)
	goto ae
C:
	if aG == 0 {
		goto t
	}
	if at&2 != 0 {
		goto bo
	}
	eO = aG
bp:
	a5 = eO
	goto u
af:
	g = 0
	h = c
	i = b
	j = 109
	goto a
ag:
	eN = 0
	N = K
	af = eN
	ag = 112
	ah = eN
	goto j
ah:
	g = 0
	h = c
	i = b
	j = 113
	goto a
h:
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eL {
		r = c
		p = F
		o = b
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eM
	if eM == 0 {
		bU = f
		bV = c
		bW = F
		bX = b
		goto x
	}
	r = c
	p = F
	o = b
	goto c
ai:
	if 1073741823 < bF {
		F = a4
		goto h
	}
	eK = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		F = a4
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = a4
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	a4 = e
	bF = a3
	goto ai
l:
	N = f
	af = 0
	ag = 113
	ah = e
	goto j
d:
	ae = B
	aN = 0
	aO = C
	aP = D
	goto r
S:
	ap = 1
	goto p
a0:
	ch = 0
	fX = m.Env.PyObject_RichCompare(m, k, cb, int32(2))
	a = m.M
	ci = Fn6161(m, fX)
	a = m.M
	if ch <= ci {
		ap = ci
		goto p
	}
	B = k
	C = ch
	D = 93
	goto d
a2:
	if bc == 0 {
		goto bq
	}
	if an&64 != 0 {
		goto br
	}
	cf = 28
bs:
	cg = k + cf
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(cg)))
	ao = fW
	goto q
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	ao = fU
	goto q
a1:
	if bc == 0 {
		goto bu
	}
	if an&64 != 0 {
		goto bv
	}
	ce = 28
bw:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+ce))))
	ao = fQ
	goto q
a4:
	cd = 20
	goto a5
bu:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	ao = fS
	goto q
bv:
	ce = 20
	goto bw
bq:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cg = fV
	goto bt
br:
	cf = 20
	goto bs
E:
	bu = 0
	dn = m.Env.PySequence_Contains(m, J, c)
	a = m.M
	if bu <= dn {
		goto bx
	}
	B = J
	C = bu
	D = 108
	goto d
by:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = gU - gV
	goto C
bz:
	B = H
	C = cn
	D = 95
	goto d
a6:
	dj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93])))
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[94])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bt, gQ)
	a = m.M
	if av == 0 {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		J = av
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
	J = av
	goto E
a7:
	fY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[95])))
	if H != cm {
		goto bB
	}
	cp = 0
bC:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if cp != 0 {
		goto bD
	}
	if aW == 0 {
		goto bE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cs != 0 {
		goto bF
	}
bE:
	fZ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fZ
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ct = 96
	f3 = m.Env.PyErr_Format(m, f2, f0+58379, b+ct)
	a = m.M
	g = 0
	h = c
	i = b
	j = ct
	goto a
bB:
	cn = 0
	co = m.Env.PyUnicode_Contains(m, cm, H)
	a = m.M
	if co < cn {
		goto bz
	}
	cp = base.B2i32(co != 1)
	goto bC
m:
	cU = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[93])))
	bk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[96])))
	gw = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bk, gw)
	a = m.M
	if ar == 0 {
		goto bG
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cV {
		I = ar
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV + 1
	I = ar
ak:
	bl = 0
	cY = m.Env.PySequence_Contains(m, I, d)
	a = m.M
	if bl <= cY {
		goto bH
	}
	N = I
	af = d
	ag = 99
	ah = bl
	goto j
bD:
	if aW == 0 {
		goto bI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cH != 0 {
		goto bJ
	}
bI:
	gi = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gi
	gj = m.G1
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, gj+58379, b+80)
	a = m.M
	g = 0
	h = c
	i = b
	j = 98
	goto a
bF:
	be = 96
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[97])))
	s = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	if s == 0 {
		g = 0
		h = c
		i = b
		j = be
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cu + 1
bK:
	cv = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = s
	cw = 0
	aq = m.Env.PyObject_VectorcallMethod(m, f7, b+176, int32(-2147483646), cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto F
	}
	bf = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		cz = bf
		goto bL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy
bL:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if aq == 0 {
		g = cw
		h = c
		i = b
		j = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	cB = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f8
	cC = b + 180
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[101])))
	ga = m.G34
	bg = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if f9 != bg {
		goto bM
	}
	cD = 24
bN:
	gd = m.G34
	cE = *(*int32)(unsafe.Add(a, uint32(gd+cD)))
	if cE == 0 {
		goto al
	}
	ge = m.G34
	gf = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, ge, cC, -2147483646, 0)
	a = m.M
	bh = gf
bO:
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto am
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG
	if cG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	if bh != 0 {
		d = bh
		goto m
	}
	g = 0
	h = c
	i = b
	j = be
	goto a
al:
	gg = m.G34
	gh = m.Env.PyObject_VectorcallDict(m, gg, cC, int32(-2147483646), int32(0))
	a = m.M
	bh = gh
	goto bO
bM:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+85)))
	if gb&8 == 0 {
		goto al
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	cD = gc
	goto bN
bJ:
	cI = 98
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[102])))
	t = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	if t == 0 {
		g = 0
		h = c
		i = b
		j = cI
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ + 1
bP:
	cK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	cL = 0
	q = m.Env.PyObject_VectorcallMethod(m, gr, b+176, int32(-2147483646), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto G
	}
	bi = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		cO = bi
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN
bQ:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if q == 0 {
		g = cL
		h = c
		i = b
		j = cI
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = m.G34
	if gs != gt {
		goto bR
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if cQ <= 1073741823 {
		goto bS
	}
	d = q
	goto m
an:
	if 1073741823 < bj {
		d = aX
		goto m
	}
	cT = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		d = aX
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = aX
	goto m
bR:
	cS = m.Env.PyNumber_Long(m, q)
	a = m.M
	if cS != 0 {
		goto bT
	}
	B = q
	C = 0
	D = 98
	goto d
bS:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	bj = cR
	aX = q
	goto an
bT:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = gu
	aX = cS
	goto an
bG:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bU
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cW, gy)
	a = m.M
	if gz == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	cX = Fn6120(m, bk)
	a = m.M
	if cX == 0 {
		goto U
	}
	I = cX
	goto ak
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if cY != 1 {
		goto bV
	}
	c1 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[93])))
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[96])))
	gB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bm, gB)
	a = m.M
	if as == 0 {
		goto bW
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		u = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c2 + 1
	u = as
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+52))
	c7 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	if c7 == 0 {
		goto aq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto aq
	}
	gF = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, u, d)
	a = m.M
	X = gF
ar:
	if X != 0 {
		goto bX
	}
	N = u
	af = d
	ag = 100
	ah = bl
	goto j
bV:
	gJ = m.G5
	gK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[103])))
	if d == gJ {
		goto as
	}
	gL = m.G5
	if Y == gL {
		goto as
	}
	if Y == d {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != bn {
		goto bY
	}
	au = int32(uint32(at) >> 3)
bZ:
	if au == 0 {
		goto t
	}
	if au == 1 {
		goto by
	}
	dg = au<<2 + 8
	bp = Y + dg
	bq = au
	br = d + dg
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	gN = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = gM - gN
	if uint32(bq) < 2 {
		aG = bs
		goto C
	}
	dh = -4
	if bs == 0 {
		bp = bp + dh
		bq = bq + -1
		br = br + dh
		goto b0
	}
	aG = bs
	goto C
bW:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto b1
	}
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c3, gD)
	a = m.M
	if gE == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	c4 = Fn6120(m, bm)
	a = m.M
	if c4 == 0 {
		goto V
	}
	u = c4
	goto ap
aq:
	if c6 == 0 {
		goto b2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if gG != 0 {
		gH = Fn6162(m, u, d)
		a = m.M
		X = gH
		goto ar
	}
b2:
	gI = Fn6163(m, u, d)
	a = m.M
	X = gI
	goto ar
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(c9 <= 1073741823) {
		ai = d
		aj = c
		ak = X
		al = b
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		ai = d
		aj = c
		ak = X
		al = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ai = d
	aj = c
	ak = X
	al = b
	goto o
as:
	gO = m.Env.PyObject_RichCompare(m, Y, d, int32(1))
	a = m.M
	di = Fn6161(m, gO)
	a = m.M
	if 0 <= di {
		eP = di
		goto ae
	}
	goto z
bY:
	db = 3
	bo = at & db
	dc = bn & db
	if !(uint32(bo) <= uint32(dc)) {
		a5 = -1
		goto u
	}
	if !(uint32(dc) <= uint32(bo)) {
		a5 = 1
		goto u
	}
	dd = 3
	de = int32(uint32(at) >> (uint(dd) % 32))
	df = (de - int32(uint32(bn)>>(uint(dd)%32))) * (1 - bo)
	if df != 0 {
		a5 = df
		goto u
	}
	au = de
	goto bZ
bA:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto at
	}
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dl, gS)
	a = m.M
	if gT != 0 {
		goto b3
	}
	g = am
	h = c
	i = b
	j = 108
	goto a
at:
	dm = Fn6120(m, bt)
	a = m.M
	if dm != 0 {
		J = dm
		goto E
	}
	g = am
	h = c
	i = b
	j = 108
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bx:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto au
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if dn != 1 {
		goto b4
	}
	dq = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[93])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[94])))
	gX = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gW, bv, gX)
	a = m.M
	if aw == 0 {
		goto b5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
	v = aw
av:
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(du)+56))
	if dw == 0 {
		goto aw
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto aw
	}
	g1 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	Z = g1
ax:
	if Z != 0 {
		goto b6
	}
	B = v
	C = bu
	D = 109
	goto d
b4:
	aa = 0
	bw = m.Env.PyObject_Size(m, c)
	a = m.M
	if bw != -1 {
		goto b7
	}
	g = aa
	h = c
	i = b
	j = 111
	goto a
b5:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto b8
	}
	gY = m.G15
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, ds, gZ)
	a = m.M
	if g0 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dt = Fn6120(m, bv)
	a = m.M
	if dt == 0 {
		goto af
	}
	v = dt
	goto av
aw:
	if dv == 0 {
		goto b9
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if g2 != 0 {
		g3 = Fn6162(m, v, c)
		a = m.M
		Z = g3
		goto ax
	}
b9:
	g4 = Fn6163(m, v, c)
	a = m.M
	Z = g4
	goto ax
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		r = c
		p = Z
		o = b
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz == 0 {
		bU = v
		bV = c
		bW = Z
		bX = b
		goto x
	}
	r = c
	p = Z
	o = b
	goto c
b7:
	if bw < 3 {
		goto ay
	}
	aY = bw + 1
ca:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if bx == 0 {
		goto az
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if g5 == 0 {
		goto az
	}
	by = 112
	ax = m.Env.PyLong_FromSsize_t(m, aY+-2)
	a = m.M
	if ax == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	dB = m.G5
	ay = m.Env.PySlice_New(m, dB, ax, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto aA
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	K = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dE {
		goto aB
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dF
	if dF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if K == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	dG = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[93])))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[94])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bz, g8)
	a = m.M
	if az == 0 {
		goto cb
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		L = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dH + 1
	L = az
aC:
	dK = 0
	dL = m.Env.PySequence_Contains(m, L, K)
	a = m.M
	if dK <= dL {
		goto cc
	}
	ae = L
	aN = K
	aO = dK
	aP = 112
	goto r
aD:
	io = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = io
	ip = m.G1
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, ip+58379, b+16)
	a = m.M
	B = l
	C = 0
	D = 113
	goto d
az:
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	ik = m.G1
	il = m.G10
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+58379, b)
	a = m.M
	g = aa
	h = c
	i = b
	j = 112
	goto a
aE:
	id = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = m.G1
	ig = m.G10
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+58379, b+32)
	a = m.M
	O = c
	P = b
	Q = 0
	R = 113
	S = e
	goto i
ay:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[104])))
	eJ = m.Env.PyNumber_Add(m, ic, c)
	a = m.M
	if eJ != 0 {
		r = c
		p = eJ
		o = b
		goto c
	}
	g = aa
	h = c
	i = b
	j = 115
	goto a
cd:
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[93])))
	bA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[94])))
	hd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bA, hd)
	a = m.M
	if aA == 0 {
		goto ce
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dS {
		l = aA
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dS + 1
	l = aA
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	if bB == 0 {
		goto aD
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if hh == 0 {
		goto aD
	}
	aZ = 113
	aB = 0
	dW = aY + -2
	aC = m.Env.PyLong_FromSsize_t(m, dW)
	a = m.M
	if aC == aB {
		B = l
		C = aB
		D = aZ
		goto d
	}
	dX = m.G5
	aD = m.Env.PySlice_New(m, dX, aC, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto aG
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	if aD == 0 {
		B = l
		C = aB
		D = aZ
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	E = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto aH
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	if E == 0 {
		B = l
		C = aB
		D = aZ
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	if d4 == 0 {
		goto aI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 == 0 {
		goto aI
	}
	hj = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, l, E)
	a = m.M
	e = hj
aJ:
	if e == 0 {
		ae = l
		aN = E
		aO = aB
		aP = aZ
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto aK
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d7
	if d7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ea)+56))
	if bC == 0 {
		goto aE
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if hn == 0 {
		goto aE
	}
	bD = 113
	a0 = 0
	aE = m.Env.PyLong_FromSsize_t(m, dW)
	a = m.M
	if aE == a0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	eb = m.G5
	aF = m.Env.PySlice_New(m, aE, eb, eb)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	if aF == 0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	f = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto aN
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if f == 0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G33
	if eg != hp {
		goto cf
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hq = m.G33
	if a1 != hq {
		goto cg
	}
	iT = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iU = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(iT, iU))
	a = m.M
	w = hr
e:
	if w == 0 {
		goto l
	}
	a2 = w
H:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = a2
	bF = ia
	goto ai
cb:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto ch
	}
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dI, ha)
	a = m.M
	if hb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dJ = Fn6120(m, bz)
	a = m.M
	if dJ == 0 {
		goto ag
	}
	L = dJ
	goto aC
cc:
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dM {
		goto aO
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dN
	if dN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto aP
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	if dL == 1 {
		goto cd
	}
	dQ = aY + -1
	if dQ < 4 {
		goto ay
	}
	aY = dQ
	goto ca
ce:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ci
	}
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dT, hf)
	a = m.M
	if hg == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	dU = Fn6120(m, bA)
	a = m.M
	if dU == 0 {
		goto ah
	}
	l = dU
	goto aF
aI:
	if d3 == 0 {
		goto cj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if hk != 0 {
		hl = Fn6162(m, l, E)
		a = m.M
		e = hl
		goto aJ
	}
cj:
	hm = Fn6163(m, l, E)
	a = m.M
	e = hm
	goto aJ
cf:
	hL = m.G34
	if eg != hL {
		goto ck
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = m.G34
	if bE != hM {
		goto cl
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(er) {
		goto cm
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	es = hN * (1 - er&3)
	if es != 0 {
		goto cn
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if et < 1073741824 {
		eD = et
		goto aQ
	}
	a2 = f
	goto H
cg:
	hs = m.G34
	if a1 != hs {
		goto co
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eh) {
		goto cp
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ei = ht * (1 - eh&3)
	if ei != 0 {
		goto cq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if ej <= 1073741823 {
		goto cr
	}
	F = e
	goto h
co:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if hw&1 == 0 {
		goto I
	}
	hx = m.G33
	ek = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	if ek == 0 {
		goto I
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el == 0 {
		goto I
	}
	hy = m.T0[el].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	w = hy
	goto e
J:
	iV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(bY, iV))
	a = m.M
	w = hv
	goto e
cq:
	bY = base.F64_convert_i32_s(ei)
	goto J
cp:
	fw = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(fw, float64(-1)) != 0 {
		bY = fw
		goto J
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		bY = float64(-1)
		goto J
	}
	goto l
cr:
	a3 = ej + 1
	goto D
I:
	em = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	if em == 0 {
		goto v
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		goto v
	}
	hz = m.G38
	eo = m.T0[en].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hz != eo {
		w = eo
		goto e
	}
	hA = m.G38
	ep = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ep {
		goto v
	}
	hB = m.G38
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = eq
	if eq != 0 {
		goto v
	}
	hC = m.G38
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 43
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 176
	hI = m.G10
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+95158, b+48)
	a = m.M
	goto l
ck:
	h9 = m.Env.PyNumber_Add(m, e, f)
	a = m.M
	w = h9
	goto e
K:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	if eE == 0 {
		goto w
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 0 {
		goto w
	}
	hX = m.G38
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hX != eG {
		w = eG
		goto e
	}
	hY = m.G38
	eH = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < eH {
		goto w
	}
	hZ = m.G38
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = eI
	if eI != 0 {
		goto w
	}
	h0 = m.G38
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 43
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 176
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+95158, b+64)
	a = m.M
	goto l
L:
	iW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hW = m.Env.PyFloat_FromDouble(m, base.F64_add(bZ, iW))
	a = m.M
	w = hW
	goto e
cs:
	bZ = base.F64_convert_i32_s(eB)
	goto L
ct:
	fx = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fx, float64(-1)) != 0 {
		bZ = fx
		goto L
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV != 0 {
		goto l
	}
	bZ = float64(-1)
	goto L
aQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = eD + 1
	a2 = f
	goto H
cl:
	hT = m.G33
	if bE != hT {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eA) {
		goto ct
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eB = hU * (1 - eA&3)
	if eB != 0 {
		goto cs
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= eC {
		a2 = f
		goto H
	}
	eD = eC
	goto aQ
aR:
	hR = m.G34
	ey = *(*int32)(unsafe.Add(a, uint32(hR)+48))
	if ey == 0 {
		goto K
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ez == 0 {
		goto K
	}
	hS = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	w = hS
	goto e
cm:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hQ&1 == 0 {
		goto aR
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if ex <= 1073741823 {
		goto cu
	}
	F = e
	goto h
cn:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eu) {
		goto aR
	}
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ev = hO * (1 - eu&3)
	if ev != 0 {
		goto cv
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if ew <= 1073741823 {
		goto cw
	}
	F = e
	goto h
cv:
	hP = m.Env.PyLong_FromSsize_t(m, ev+es)
	a = m.M
	w = hP
	goto e
cw:
	a3 = ew + 1
	goto D
cu:
	a3 = ex + 1
	goto D
bo:
	eO = 0 - aG
	goto bp
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aJ = iz - iA
	goto ad
ac:
	iy = m.Env.PyObject_RichCompare(m, d, ab, int32(1))
	a = m.M
	eX = Fn6161(m, iy)
	a = m.M
	if eX < 0 {
		goto z
	}
	eZ = eX
	goto bn
bh:
	eQ = 3
	bH = aH & eQ
	eR = bG & eQ
	if !(uint32(bH) <= uint32(eR)) {
		a6 = -1
		goto B
	}
	if !(uint32(eR) <= uint32(bH)) {
		a6 = 1
		goto B
	}
	eS = 3
	eT = int32(uint32(aH) >> (uint(eS) % 32))
	eU = (eT - int32(uint32(bG)>>(uint(eS)%32))) * (1 - bH)
	if eU != 0 {
		a6 = eU
		goto B
	}
	aI = eT
	goto bi
bl:
	eY = 0 - aJ
	goto bm
bc:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aM = iH - iI
	goto ab
aa:
	iG = m.Env.PyObject_RichCompare(m, d, ac, int32(4))
	a = m.M
	e7 = Fn6161(m, iG)
	a = m.M
	if e7 < 0 {
		goto z
	}
	e9 = e7
	goto bg
ba:
	e0 = 3
	bN = aK & e0
	e1 = bM & e0
	if !(uint32(bN) <= uint32(e1)) {
		a7 = -1
		goto A
	}
	if !(uint32(e1) <= uint32(bN)) {
		a7 = 1
		goto A
	}
	e2 = 3
	e3 = int32(uint32(aK) >> (uint(e2) % 32))
	e4 = (e3 - int32(uint32(bM)>>(uint(e2)%32))) * (1 - bN)
	if e4 != 0 {
		a7 = e4
		goto A
	}
	aL = e3
	goto bb
be:
	e8 = 0 - aM
	goto bf
a9:
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[90])))
	T = d
	U = c
	V = iL
	W = b
	goto g
a8:
	fb = 0
	fc = m.Env.PySequence_Contains(m, ad, d)
	a = m.M
	if !(fb <= fc) {
		ae = ad
		aN = fb
		aO = d
		aP = 103
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if fc != 1 {
		goto cx
	}
	iO = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[105])))
	ff = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ff <= 1073741823 {
		goto cy
	}
	T = d
	U = c
	V = bT
	W = b
	goto g
cx:
	fg = Fn6164(m, d)
	a = m.M
	if fg != -1 {
		goto cz
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto W
	}
cz:
	fh = m.Env.PyUnicode_FromOrdinal(m, fg)
	a = m.M
	if fh == 0 {
		goto W
	}
	T = d
	U = c
	V = fh
	W = b
	goto g
cy:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ff + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[105])))
	T = d
	U = c
	V = iQ
	W = b
	goto g
}
func Fn6527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, fw, b, b2, a5, a6, b3, a7, b4, a8, b5, a9, fx, fy, b6, fz int32
	var b7, fA, b8, ba, b9, fB, ca, fC, cb, bb, fD, ar, fE, fF, fG, as int32
	var cc, cd, at, ce, cf, au, cg, bc, bd, be, ch, fH, ci, fI, cj, bf int32
	var fJ, ck, fK, cl, H, s, n, x, fL, cm, fM, cn, fN, R, fO, co int32
	var cp, cq, fP, fQ, fR, av, cr, cs, aw, ct, cu, cv, fS, t, cw, cx int32
	var cy, fT, fU, cz, cA, bg, cB, cC, cD, fV, X, Y, cE, cF, cG, fW int32
	var cH, fX, cI, fY, fZ, ax, cJ, f0, f1, v, bh, cK, cL, cM, f2, cN int32
	var f3, cO, f4, f5, B, bi, bj, cP, cQ, cR, f6, f7, f8, f9, ga, bk int32
	var gb, gc, gd, cS, cT, cU, bl, ge, gf, Z, ay, cV, cW, cX, cY, bm int32
	var gg, aa, gh, gi, gj, cZ, bn, gk, gl, bo, az, c0, c1, ab, gm, bp int32
	var I, gn, c2, bq, c3, br, c4, gp, J, K, L, aA, gq, bs, gr, gs int32
	var gt, c5, c6, N, c7, c8, c9, da, db, dc, dd, de, df, aB, dg, gu int32
	var gv, gw, bt, bu, gx, bv, dh, gy, gz, gA, gB, S, di, gC, gD, ac int32
	var dj, dk, aC, bw, dl, dm, T, gE, gF, gG, bx, aD, aE, gH, ad, gI int32
	var gJ, gK, gL, gM, o, dn, gN, gO, do, dp, dq, aF, dr, gP, ds, by int32
	var bz, bA, gQ, gR, gS, dt, y, g, c, du, p, O, e, f, dv, dw int32
	var dx, gT, gU, gV, gW, gX, dy, gY, bB, dz, bC, dA, dB, bD, aG, bE int32
	var dC, gZ, g0, g1, dD, dE, dF, dG, g2, dH, g3, dI, g4, g5, u, dJ int32
	var g6, dK, dL, g7, g8, g9, ha, dM, hb, ae, dN, dO, dP, dQ, dR, hc int32
	var hd, dS, af, he, dT, dU, d, dV, dW, dX, hf, hg, hh, hi, dY, dZ int32
	var hj, d0, hk, d1, hl, hm, aH, hn, ho, d2, bF, d3, d4, d5, bG, d6 int32
	var hp, hq, ag, d7, d8, d9, ea, hr, eb, hs, ec, ht, hu, q, hv, ed int32
	var ee, hw, hx, hy, hz, hA, ef, hB, P, ah, eg, eh, ei, bH, bI, bJ int32
	var bK, aI, ej, hC, ek, el, em, en, bL, eo, ai, hD, ep, z, bM, eq int32
	var aJ, U, aK, er, es, hE, aL, et, aM, hF, bN, bO, bP, bQ, eu, hG int32
	var ev, ew, bR, w, hH, A, aN, ex, aO, ey, aP, ez, hI, hJ, hK, hL int32
	var hM, hN, hO, bS, hP, hQ, eA, eB, eC, hR, hS, eD, hT, bT, eE, hU int32
	var hV, aQ, aR, bU, bV, eF, eG, eH, eI, bW, eJ, eK, hW, V, bX, eL int32
	var eM, hX, hY, eN, eO, eP, hZ, eQ, eR, Q, eS, h0, h1, bY, eT, eU int32
	var h2, W, eV, eW, eX, eY, aj, eZ, h3, aS, aT, aU, aV, e0, e1, e2 int32
	var e3, bZ, b0, b1, e4, e5, e6, i, h, j, k, l, aW, e7, e8, C int32
	var D, r, E, F, aX, e9, fa, aY, fb, fc, aZ, fd, fe, a0, ff, fg int32
	var a1, fh, fi, fj, ak, al, am, G, an, fk, fl, fm, fn, fo, fp, a2 int32
	var fq, fr, a3, fs, ft, a4, fu, fv, ao, ap int32
	var h4, h5 int64
	var h6, h7 float64
	_, _, _, _ = fG, fO, fR, ga
	aq = 0
	fw = m.G0
	b = fw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	b2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == aq {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto n
	}
	if a5 == 0 {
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
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7066
	fO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	co = R + 7248
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	if l2 < 1 {
		goto aE
	}
	cp = 3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	if l2 < 1 {
		goto aG
	}
	cq = R + 24961
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, R+94797, b)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	cv = m.G1
	Fn6298(m, cv+7039, 1144, cv+1266)
	a = m.M
	ao = 0
	ap = b
h:
	m.G0 = ap + 144
	return ao
M:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	cw = 1150
	if t != 0 {
		goto aI
	}
	e4 = 0
	e5 = cw
aJ:
	e6 = 0
	i = e4
	h = b
	j = e5
	k = e6
	l = e6
a:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if aW == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	C = k
	D = i
	r = h
	E = j
	F = l
c:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if aX == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
r:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if aY == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if aZ == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if a0 == 0 {
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ff {
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fg
	if fg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if a1 == 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	fj = m.G1
	Fn6298(m, fj+7039, E, fj+1266)
	a = m.M
	ak = C
	al = D
	am = 0
	G = r
	an = F
aK:
	if an == 0 {
		goto w
	}
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto w
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if ak == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	if al == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if a2 == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if a3 == 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if a4 == 0 {
		ao = am
		ap = G
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fu {
		ao = am
		ap = G
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fv
	if fv != 0 {
		ao = am
		ap = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ao = am
	ap = G
	goto h
aL:
	fS = m.Env.PyObject_GetAttr(m, n, cm)
	a = m.M
	t = fS
	goto M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	fL = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[108])))
	fM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cn == x {
		goto aL
	}
	fN = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, n, cm)
	a = m.M
	t = fN
	goto M
I:
	switch l2 + -1 {
	case 0:
		bc = aq
		bd = 0
		goto N
	case 1:
		cf = aq
		goto O
	case 2:
		goto aM
	default:
		goto aB
	}
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto g
J:
	a9 = 0
	fx = m.G1
	fy = Fn6398(m, l3, l1+l2<<2, b+80, a9, b+96, l2, a5, fx+7066, a9)
	a = m.M
	if fy < a9 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b6 != 0 {
		ba = b6
		goto aN
	}
	fz = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b7 {
		goto aO
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b7 + 1
aO:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	ba = b8
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 != 0 {
		bb = b9
		goto aP
	}
	fB = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < ca {
		goto aQ
	}
	fC = m.G11
	*(*int32)(unsafe.Add(a, uint32(fC))) = ca + 1
aQ:
	cb = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	bb = cb
aP:
	if l2 != 0 {
		H = bb
		s = ba
		goto i
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fD != 0 {
		H = bb
		s = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 7066
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 95378
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, ar+94797, b+48)
	a = m.M
	goto n
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	goto J
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	goto K
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	goto L
N:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	if bd != 0 {
		bf = bd
		goto aV
	}
	fH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ci {
		goto aW
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = ci + 1
aW:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	bf = cj
aV:
	if bc != 0 {
		H = bc
		s = bf
		goto i
	}
	fJ = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ck {
		goto aX
	}
	fK = m.G11
	*(*int32)(unsafe.Add(a, uint32(fK))) = ck + 1
aX:
	cl = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	H = cl
	s = bf
	goto i
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	bc = cf
	bd = au
	goto N
aM:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	cf = at
	goto O
aC:
	co = R + 7675
	goto aD
aE:
	cp = 1
	goto aF
aG:
	cq = R + 95378
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cx + 1
a0:
	cy = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cz = m.Env.PyObject_VectorcallMethod(m, fU, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	X = cz
a2:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if X == Y {
		i = Y
		h = b
		j = cw
		k = Y
		l = Y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	fW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[108])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cI == cG {
		goto a3
	}
	fY = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, n, cH)
	a = m.M
	ax = fY
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax != 0 {
		goto a5
	}
	cJ = 0
	bZ = cJ
	b0 = 1151
	b1 = cJ
Q:
	C = bZ
	D = 0
	r = b
	E = b0
	F = b1
	goto c
a1:
	bg = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cC = bg
a7:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	X = fV
	goto a2
a6:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cB {
		goto R
	}
	cC = cB
	goto a7
a3:
	fZ = m.Env.PyObject_GetAttr(m, n, cH)
	a = m.M
	ax = fZ
	goto a4
a5:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[111])))
	v = m.Env.PyBytes_Join(m, f1, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v == 0 {
		e4 = 0
		e5 = 1151
		goto aJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	f2 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[108])))
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cO == cM {
		goto a8
	}
	f4 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, n, cN)
	a = m.M
	B = f4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	bi = 0
	bj = 1152
	if B == bi {
		aD = bi
		aE = bj
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+56))
	if cQ == 0 {
		goto ba
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if cR != 0 {
		goto bb
	}
ba:
	f6 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f6
	f7 = m.G1
	f8 = m.G10
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+41968, b+32)
	a = m.M
	aD = bi
	aE = bj
B:
	i = aD
	h = b
	j = aE
	k = 0
	l = v
	goto a
a8:
	f5 = m.Env.PyObject_GetAttr(m, n, cN)
	a = m.M
	B = f5
	goto a9
C:
	C = e
	D = d
	r = c
	E = 1190
	F = f
	goto c
j:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		e3 = e0
		goto bc
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	e3 = e2
bc:
	ak = aU
	al = aT
	am = e3
	G = aS
	an = aV
	goto aK
d:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gN = m.G30
	if dn == gN {
		goto bd
	}
	gO = m.G31
	if dn != gO {
		goto be
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		by = o
		bz = do
		bA = do
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dp + 1
	dq = 0
	by = o
	bz = dq
	bA = dq
T:
	gQ = m.G5
	gR = m.G11
	gS = m.G12
	dt = base.B2i32(H == gS)
	y = by
	g = n
	c = b
	du = H
	p = 0
	O = bz
	e = o
	f = v
	dv = bA
	dw = dt
	dx = dt | (base.B2i32(H == gR) | base.B2i32(H == gQ))
	gT = b + 94
	gU = b + 95
	gV = b + 84
bf:
	if dv != 0 {
		goto bg
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gX = m.G30
	dy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if gW != gX {
		goto bh
	}
	if dy <= O {
		goto k
	}
	gY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(gY+O<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dz < 1073741824 {
		dB = dz
		bD = bB
		goto U
	}
	aG = bB
V:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aG
	d = aG
	dV = O + 1
bi:
	if p == 0 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto D
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	hf = m.G12
	if d == hf {
		goto W
	}
	hg = m.G11
	if d == hg {
		goto W
	}
	hh = m.G5
	if d != hh {
		goto bj
	}
W:
	hi = m.G12
	dZ = base.B2i32(d == hi)
bk:
	if dZ != 0 {
		goto bl
	}
	hj = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[112])))
	hk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if d1 == 0 {
		goto bm
	}
	hl = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, g, d0)
	a = m.M
	aH = hl
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aH
	if aH != 0 {
		goto bo
	}
	C = e
	D = d
	r = c
	E = 1184
	F = f
	goto c
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn6265(m, gH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	gI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6265(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6265(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	gK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn6265(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn6265(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	gM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn6265(m, gM)
	a = m.M
	Fn6297(m, ab, J, K, L)
	a = m.M
	o = dg
	goto d
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	o = bo
	goto d
bb:
	bk = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[113])))
	gd = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, B, gc, bk)
	a = m.M
	if gd < bk {
		aD = bk
		aE = bj
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cU + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bl = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[114])))
	Z = m.Env.PyObject_VectorcallMethod(m, gf, b+80, int32(-2147483646), bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay == bl {
		goto E
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cV {
		goto E
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cW
	if cW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if Z == 0 {
		bZ = bl
		b0 = 1153
		b1 = v
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	gg = m.G5
	if s == gg {
		aS = b
		aT = bm
		aU = bm
		aV = v
		goto j
	}
	aa = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[115])))
	gj = m.Env.PyObject_HasAttrWithError(m, s, gi)
	a = m.M
	switch gj + 1 {
	case 0:
		i = aa
		h = b
		j = 1158
		k = aa
		l = v
		goto a
	case 1:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bn = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[116])))
	bo = m.Env.PyObject_VectorcallMethod(m, gl, b+80, int32(-2147483646), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az == bn {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bo != 0 {
		goto bq
	}
	bZ = bn
	b0 = 1162
	b1 = v
	goto Q
bs:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bp = gm
bu:
	I = *(*int32)(unsafe.Add(a, uint32(bp)))
	if I == 0 {
		goto bv
	}
	gn = m.G5
	if I != gn {
		goto bw
	}
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if c2 != 0 {
		bp = c2
		goto bu
	}
	bq = 0
	J = bq
	K = bq
	L = bq
bx:
	aA = m.Env.PyMemoryView_FromObject(m, s)
	a = m.M
	if aA != 0 {
		goto by
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn6265(m, gq)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gr = m.G10
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn6296(m, ab, gs)
	a = m.M
	if gt != 0 {
		goto bz
	}
	bx = 1169
Z:
	Fn6297(m, ab, J, K, L)
	a = m.M
	aD = aa
	aE = bx
	goto B
bw:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c3 + 1
bA:
	br = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
bB:
	gp = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = br
	K = I
	L = gp
	goto bx
bz:
	df = m.G1
	Fn6298(m, df+7039, 1169, df+1266)
	a = m.M
	Fn6399(m, ab, b+132, b+140, b+136)
	a = m.M
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6293(m, aB, b+128, b+124, b+120)
	a = m.M
	dg = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if dg != 0 {
		goto bp
	}
	gu = m.G10
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn6296(m, aB, gv)
	a = m.M
	if gw != 0 {
		goto bC
	}
	T = 1172
e:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6297(m, aB, gE, gF, gG)
	a = m.M
	bx = T
	goto Z
by:
	c5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	if N == 0 {
		bx = 1180
		goto Z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = s
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	if J == c8 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if L == 0 {
		o = N
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		o = N
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		o = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = N
	goto d
bC:
	bt = m.G1
	Fn6298(m, bt+7039, 1172, bt+1266)
	a = m.M
	Fn6399(m, aB, b+116, b+112, b+108)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[117])))
	gx = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bu == gx {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	gz = m.G20
	if dh == gz {
		goto ab
	}
	if gy&268435456 == 0 {
		goto ab
	}
bE:
	gA = m.Env.PyNumber_Remainder(m, bu, bv)
	a = m.M
	S = gA
bF:
	if S != 0 {
		goto bG
	}
	T = 1176
	goto e
ab:
	gB = m.Env.PyUnicode_Format(m, bu, bv)
	a = m.M
	S = gB
	goto bF
bG:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ac = Fn6282(m, gD, b+84, -2147483647, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto ac
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aC = 1174
	if ac == 0 {
		T = aC
		goto e
	}
	bw = 0
	Fn6335(m, ac, bw, bw, bw)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		T = aC
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		T = aC
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	T = aC
	goto e
be:
	aF = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	dr = 1182
	if aF == 0 {
		i = aa
		h = b
		j = dr
		k = o
		l = v
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gP)+112))
	if ds == 0 {
		i = aa
		h = b
		j = dr
		k = o
		l = v
		goto a
	}
	by = aF
	bz = -1
	bA = ds
	goto T
k:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ad
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	if dx != 0 {
		dG = dw
		goto ae
	}
	dF = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if 0 <= dF {
		dG = dF
		goto ae
	}
	i = p
	h = c
	j = 1194
	k = e
	l = f
	goto a
bg:
	bE = m.T0[dv].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bE
	if bE != 0 {
		d = bE
		dV = O
		goto bi
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	gZ = m.G25
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = Fn6326(m, dC, g0)
	a = m.M
	if g1 != 0 {
		goto bH
	}
	i = p
	h = c
	j = 1182
	k = e
	l = f
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dB + 1
	aG = bD
	goto V
bh:
	if dy <= O {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+O<<2+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dA {
		aG = bC
		goto V
	}
	dB = dA
	bD = bC
	goto U
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ae:
	if dG == 0 {
		aS = c
		aT = p
		aU = e
		aV = f
		goto j
	}
	g2 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[118])))
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dI == 0 {
		goto bI
	}
	g4 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, g, dH)
	a = m.M
	u = g4
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	dJ = 1194
	if u != 0 {
		goto bK
	}
	i = p
	h = c
	j = dJ
	k = e
	l = f
	goto a
bI:
	g5 = m.Env.PyObject_GetAttr(m, g, dH)
	a = m.M
	u = g5
	goto bJ
bK:
	g6 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[119])))
	if u != dK {
		goto bL
	}
	ae = 1
l:
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dP
	if ae == dP {
		aS = c
		aT = p
		aU = e
		aV = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[114])))
	dS = 0
	af = m.Env.PyObject_VectorcallMethod(m, hd, c+80, int32(-2147483646), dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = af
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn6265(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dS
	if af != 0 {
		goto bN
	}
	C = e
	D = p
	r = c
	E = 1196
	F = f
	goto c
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g7 = m.G34
	if dL != g7 {
		goto bO
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if g8&-6 != 8 {
		ae = 0
		goto l
	}
	hb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = base.B2i32(hb == 11)
	goto l
bO:
	g9 = m.G33
	if dL == g9 {
		h6 = *(*float64)(unsafe.Add(a, uint32(u)+8))
		ae = base.F64_eq(h6, float64(11))
		goto l
	}
	ha = m.Env.PyObject_RichCompare(m, u, dK, int32(2))
	a = m.M
	dM = Fn6417(m, ha)
	a = m.M
	if 0 <= dM {
		ae = dM
		goto l
	}
	i = p
	h = c
	j = dJ
	k = e
	l = f
	goto a
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	aS = c
	aT = p
	aU = e
	aV = f
	goto j
bj:
	dY = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto bk
	}
	i = d
	h = c
	j = 1183
	k = e
	l = f
	goto a
ah:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	y = h3
	p = eZ
	O = dV
	goto bf
f:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	eZ = aj
	goto ah
ai:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	aj = eY
	goto f
bl:
	if dx != 0 {
		ea = dw
		goto aj
	}
	d9 = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if 0 <= d9 {
		ea = d9
		goto aj
	}
	i = d
	h = c
	j = 1188
	k = e
	l = f
	goto a
bm:
	hm = m.Env.PyObject_GetAttr(m, g, d0)
	a = m.M
	aH = hm
	goto bn
bo:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[121])))
	d2 = Fn6427(m, aH, ho)
	a = m.M
	if !(0 <= d2) {
		i = d
		h = c
		j = 1184
		k = e
		l = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto ak
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4
	if d4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ak:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d5
	if d2 == d5 {
		eZ = d
		goto ah
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bG
	d6 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[123])))
	ag = Fn6282(m, hq, gV, -2147483647, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ag
	if ag == 0 {
		C = e
		D = d
		r = c
		E = 1185
		F = f
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d7 {
		aj = d
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d8
	if d8 == 0 {
		eX = ag
		eY = d
		goto ai
	}
	aj = d
	goto f
aj:
	if ea != 0 {
		goto bP
	}
	Q = d
al:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eS + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	bY = m.Env.PyObject_VectorcallMethod(m, h1, c+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bY
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		W = bY
		goto am
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		W = bY
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	W = h2
am:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	if W != 0 {
		goto bR
	}
	i = Q
	h = c
	j = 1192
	k = e
	l = f
	goto a
bP:
	hr = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[118])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if ec == 0 {
		goto bS
	}
	ht = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, g, eb)
	a = m.M
	q = ht
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	if q != 0 {
		goto bU
	}
	C = e
	D = d
	r = c
	E = 1188
	F = f
	goto c
bS:
	hu = m.Env.PyObject_GetAttr(m, g, eb)
	a = m.M
	q = hu
	goto bT
bU:
	hv = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[119])))
	if q != ed {
		goto bV
	}
	P = q
	ah = 0
m:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ei
	if ah == ei {
		goto bW
	}
	Q = d
	goto al
bV:
	ee = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hw = m.G34
	if ee != hw {
		goto bX
	}
	hx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hx&-6 == 8 {
		goto bY
	}
	P = q
	ah = 1
	goto m
bX:
	hz = m.G33
	if ee != hz {
		goto bZ
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	P = q
	ah = base.F64_ne(h7, float64(11))
	goto m
bY:
	hy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	P = q
	ah = base.B2i32(hy != 11)
	goto m
bZ:
	hA = m.Env.PyObject_RichCompare(m, q, ed, int32(2))
	a = m.M
	ef = Fn6417(m, hA)
	a = m.M
	if !(0 <= ef) {
		i = d
		h = c
		j = 1188
		k = e
		l = f
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	P = hB
	ah = base.B2i32(ef == 0)
	goto m
bW:
	bH = 1190
	bI = m.Env.PyObject_Size(m, d)
	a = m.M
	if bI == -1 {
		i = d
		h = c
		j = bH
		k = e
		l = f
		goto a
	}
	bJ = 0
	bK = gT
	aI = bI
	ej = gU
b0:
	hC = m.G1
	ek = base.I32_div_s(aI, int32(16))
	el = aI - ek<<4
	em = el >> 31
	en = int32(*(*int8)(unsafe.Add(a, uint32(hC+357072+(el^em-em))+16)))
	*(*uint8)(unsafe.Add(a, uint32(c+80+bJ+13))) = uint8(en)
	bL = -1
	eo = ej + bL
	ai = bJ + bL
	if 30 < uint32(aI+15) {
		bJ = ai
		bK = bK + bL
		aI = ek
		ej = eo
		goto b0
	}
	if -1 < bI {
		goto b1
	}
	hD = 45
	*(*uint8)(unsafe.Add(a, uint32(c+80+ai+13))) = uint8(hD)
	z = 1 - ai
	bM = -2
b2:
	eq = 0
	if eq < z {
		goto b3
	}
	aJ = eq
b4:
	U = m.Env.PyUnicode_New(m, aJ, int32(127))
	a = m.M
	if U != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	goto C
ao:
	hH = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[124])))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aN != 0 {
		goto b6
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if ex < 1073741824 {
		aP = A
		ez = ex
		goto ap
	}
	aR = A
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aR
	bU = aR
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eF {
		goto as
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eG
	if eG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
as:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eH
	eI = m.Env.PyUnicode_AsASCIIString(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eI
	if eI == eH {
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	V = m.Env.PyNumber_Add(m, hW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = V
	if V != 0 {
		goto b7
	}
	i = d
	h = c
	j = 1190
	k = e
	l = f
	goto a
b8:
	bR = m.Env.PyUnicode_FromOrdinal(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bR
	if bR == 0 {
		goto C
	}
	w = bR
	goto ao
b1:
	ep = -1
	if ai == ep {
		goto b8
	}
	z = 0 - ai
	bM = ep
	goto b2
b5:
	aK = aJ - z
	er = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if er&32 == 0 {
		goto b9
	}
	if er&64 != 0 {
		goto ca
	}
	es = 28
cb:
	aL = U + es
cc:
	if aK < 1 {
		goto au
	}
	if aK == 0 {
		goto au
	}
	base.MemoryFill(m, aL, int32(32), aK)
au:
	if z < 1 {
		goto av
	}
	et = z & 3
	if uint32(z) < 4 {
		bO = 0
		goto cd
	}
	aM = 0
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(eo+bM+aM)))
	*(*int32)(unsafe.Add(a, uint32(aL+aK+aM))) = hF
	bN = aM + 4
	if z&2147483644 != bN {
		aM = bN
		goto ce
	}
	if et == 0 {
		goto av
	}
	bO = bN
cd:
	bP = bK + (bO + bM)
	bQ = aL + (bO + aJ - z)
	eu = et
cf:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(hG)
	ev = 1
	ew = eu + -1
	if ew != 0 {
		bP = bP + ev
		bQ = bQ + ev
		eu = ew
		goto cf
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = U
	w = U
	goto ao
b3:
	aJ = z
	goto b4
b9:
	hE = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aL = hE
	goto cc
ca:
	es = 20
	goto cb
cg:
	if aN <= aO^2147483647 {
		goto ch
	}
	hI = m.G1
	hJ = m.G28
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, hI+13424)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	i = d
	h = c
	j = bH
	k = e
	l = f
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aP
	bU = aP
	goto ar
b6:
	aO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aO != 0 {
		goto cg
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= ey {
		aR = w
		goto aq
	}
	aP = w
	ez = ey
	goto ap
ch:
	if w == A {
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL != 1 {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if hM != -1 {
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hO = m.G20
	if hN != hO {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bS&3 != 0 {
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hQ = m.G20
	if hP != hQ {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eB = 2
	eC = 7
	if uint32(int32(uint32(bS)>>(uint(eB)%32))&eC) < uint32(int32(uint32(eA)>>(uint(eB)%32))&eC) {
		goto b
	}
	if bS&64 == 0 {
		goto ci
	}
	if eA&64 == 0 {
		goto b
	}
ci:
	hR = m.Env.PyUnicode_Resize(m, c+140, aO+aN)
	a = m.M
	if hR != 0 {
		goto aw
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eD = 0
	hT = m.Env.PyUnicode_CopyCharacters(m, hS, aN, A, eD, aO)
	a = m.M
	if hT < eD {
		goto aw
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eE {
		aR = bT
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eE + 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aQ = hU
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aQ
	if aQ == 0 {
		i = d
		h = c
		j = bH
		k = e
		l = f
		goto a
	}
	bU = aQ
	goto ar
b:
	hV = m.Env.PyUnicode_Concat(m, w, A)
	a = m.M
	aQ = hV
	goto cj
b7:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[111])))
	eN = m.Env.PyNumber_Add(m, V, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eN
	if eN == 0 {
		C = e
		D = d
		r = c
		E = 1191
		F = f
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		goto ay
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	Q = hZ
	goto al
bR:
	eV = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(eV <= 1073741823) {
		aj = Q
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eW
	if eW != 0 {
		aj = Q
		goto f
	}
	eX = W
	eY = Q
	goto ai
}
func Fn6539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, ay, fk, az, bQ, a3, bR, a4, bS, a5, bT, a6, bU, a7, bV int32
	var a8, bW, a9, fl, fm, ba, bX, bb, bY, bc, bZ, bd, b0, be, b1, bf int32
	var b2, aA, fn, fo, fp, bg, fq, fr, b3, bh, b4, bi, fs, b5, b6, bj int32
	var N, O, ft, fu, fv, fw, b7, i, r, fx, b8, c, g, b9, ca, cb int32
	var cc, aB, cd, fy, ce, cf, G, fz, fA, cg, ch, ci, cj, H, ck, fB int32
	var ai, fC, fD, fE, fF, fG, s, cl, cm, fH, fI, cn, aj, aC, co, bk int32
	var cp, cq, cr, bl, bm, bn, aD, cs, d, e, bo, fJ, fK, ct, cu, cv int32
	var fL, fM, fN, aE, fO, fP, cw, cx, cy, fQ, fR, fS, fT, cz, fU, cA int32
	var fV, fW, A, ak, fX, fY, aF, bp, cB, cC, cD, cE, al, P, cF, cG int32
	var am, cH, cI, cJ, cK, cL, cM, bq, cN, cO, br, fZ, f0, cP, cQ, f1 int32
	var f2, cR, f3, cS, f4, cT, cU, cV, f5, f6, cW, j, cX, cY, f7, f8 int32
	var cZ, f9, ga, c0, gb, c1, gc, gd, I, c2, ge, gf, c3, gg, gh, c4 int32
	var gi, gj, c5, c6, c7, gk, bs, gl, c8, gm, gn, gp, gq, Q, c9, gr int32
	var gs, aG, gt, gu, an, da, db, gv, gw, dc, dd, gx, de, gy, gz, df int32
	var gA, dg, gB, gC, dh, gD, di, gE, gF, B, ao, bt, gG, gH, gI, dj int32
	var gJ, dk, gK, gL, gM, gN, bu, dl, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var bv, gW, gX, dm, aH, dn, do, dp, gY, gZ, dq, dr, ds, dt, g0, g1 int32
	var du, g2, E, dv, g3, dw, g4, g5, aI, dx, dy, dz, dA, bw, g6, dB int32
	var g7, dC, dD, g8, dE, g9, dF, ha, dG, dH, dI, bx, by, bz, h, f int32
	var dJ, hb, dK, hc, hd, he, dL, hf, hg, dM, hh, dN, dO, dP, dQ, J int32
	var dR, dS, hi, hj, bA, bB, dT, dU, hk, aJ, aK, ap, bC, bD, bE, bF int32
	var dV, R, S, dW, dX, dY, K, dZ, d0, bG, t, u, hl, bH, d1, d2 int32
	var bI, d3, d4, d5, hm, hn, aq, d6, d7, d8, d9, ea, eb, ho, hp, bJ int32
	var hq, hr, C, ec, hs, ht, T, ar, ed, ee, bK, bL, ef, eg, L, aL int32
	var as, aM, hu, hv, eh, ei, ej, ek, bM, el, em, at, en, hw, F, eo int32
	var hx, hy, aN, ep, eq, er, es, et, eu, ev, ew, ex, bN, v, w, x int32
	var y, z, k, l, n, o, p, q, ey, U, V, D, W, X, Y, Z int32
	var aa, ab, aO, ez, eA, aP, eB, eC, eD, eE, eF, ac, ad, ae, af, ag int32
	var au, av, ah, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, aQ, eU, eV, aR, eW, eX, aS, eY, eZ, aT, e0, e1, aU, e2, e3 int32
	var aV, e4, e5, aw, aW, hz, hA, hB, aX, e6, e7, aY, e8, e9, aZ, fa int32
	var fb, a0, fc, fd, a1, fe, ff, a2, fg, fh, fi, ax int32
	var bO, hC, hD, hE, bP int64
	_, _, _, _ = fp, fz, he, hB
	fj = m.G0
	b = fj - 160
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	ay = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	hC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hE
	if l3 == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto M
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 7492
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 24961
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+94797, b+16)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
p:
	fi = m.G1
	Fn6298(m, fi+7465, 1400, fi+1266)
	a = m.M
	ax = 0
i:
	m.G0 = b + 160
	return ax
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX == 0 {
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 6
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 7492
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 24961
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aW+94797, b+48)
	a = m.M
	goto g
aC:
	aw = O + 2
	goto e
aD:
	aw = O + 3
	goto e
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
aF:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[129])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[130])))
	if cd < 1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fy != 28 {
		goto S
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[130]))) = cf
	G = *(*int32)(unsafe.Add(a, uint32(ce+882980+cf<<2)+2852))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(G))) = bP
	fz = m.Env.PyObject_Init(m, G, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
aH:
	fB = m.G2
	ai = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[135])))
	s = Fn6507(m, fC, fB+3400, fD, H, fE, fF, fG)
	a = m.M
	if s == 0 {
		aj = H
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fI = m.G48
	if fH != fI {
		goto aI
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if cn <= 1073741823 {
		goto aJ
	}
	d = s
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if e != 0 {
		goto aK
	}
	dW = d
	dX = 0
	dY = 1403
aL:
	v = 0
	w = dW
	x = dX
	y = dY
	z = i
b:
	k = 0
	l = v
	n = w
	o = x
	p = y
	q = z
a:
	ey = 0
	U = k
	V = l
	D = ey
	W = n
	X = o
	Y = g
	Z = p
	aa = q
	ab = ey
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aO == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	eF = m.G1
	Fn6298(m, eF+7465, Z, eF+1266)
	a = m.M
	ac = U
	ad = V
	ae = 0
	af = W
	ag = X
	au = Y
	av = aa
	ah = ab
U:
	if af == 0 {
		goto v
	}
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eG {
		goto v
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eK {
		goto x
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eL
	if eL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eO {
		goto z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eP
	if eP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto A
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eW {
		goto B
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eX
	if eX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == 0 {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aT == 0 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV == 0 {
		ax = ae
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e4 {
		ax = ae
		goto i
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e5
	if e5 != 0 {
		ax = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ax = ae
	goto i
X:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bj = l2
		goto aM
	}
	bh = b + 112 + l2<<2
	b4 = b3
	bi = l2
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fs == 0 {
		aw = bi
		goto e
	}
	b5 = bi + 1
	b6 = b4 + -1
	if b6 != 0 {
		bh = bh + 4
		b4 = b6
		bi = b5
		goto aN
	}
	bj = b5
aM:
	if uint32(l2+-3) < 3 {
		goto j
	}
	N = b + 112 + bj<<2
	O = bj
aO:
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if ft == 0 {
		aw = O
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if fu != 0 {
		goto aP
	}
	aw = O + 1
	goto e
az:
	bg = 0
	fq = m.G1
	fr = Fn6398(m, l3, bQ, b+80, bg, b+112, l2, az, fq+7492, bg)
	a = m.M
	if fr < bg {
		goto g
	}
	goto X
M:
	if l2 != 6 {
		goto aB
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b2 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = 0
	fl = m.G1
	fm = Fn6398(m, l3, bQ, b+80, a9, b+112, l2, az, fl+7492, a9)
	a = m.M
	if fm < a9 {
		goto g
	}
	if 5 < uint32(l2) {
		goto j
	}
	goto X
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	goto N
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	goto O
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	goto P
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto Q
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	goto R
aP:
	fv = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if fv == 0 {
		goto aC
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if fw == 0 {
		goto aD
	}
	b7 = O + 4
	if b7 != 6 {
		N = N + 16
		O = b7
		goto aO
	}
	goto j
F:
	v = bN
	w = d
	x = e
	y = 1409
	z = i
	goto b
Y:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	t = bG
	u = bG
a2:
	hl = Fn6281(m, K, d0, b+148, b+152, b+156, dZ)
	a = m.M
	switch hl + 1 {
	case 0:
		U = t
		V = h
		D = K
		W = d
		X = e
		Y = g
		Z = 1438
		aa = f
		ab = u
		goto f
	case 1:
		goto a3
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if t == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if u == 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d5 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hn, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto a5
	}
	U = bH
	V = h
	D = K
	W = d
	X = e
	Y = g
	Z = 1439
	aa = f
	ab = bI
	goto f
aa:
	K = J
	dZ = dQ
	d0 = 0
	goto Y
d:
	dW = R
	dX = 0
	dY = S
	goto aL
a6:
	bE = 1402
	bF = 0
	if 1073741823 < bm {
		R = bF
		S = bE
		goto d
	}
	dV = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		R = bF
		S = bE
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	R = bF
	S = bE
	goto d
ab:
	if 1073741823 < bn {
		d = aD
		goto r
	}
	cs = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		d = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aD
	goto r
aI:
	bl = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bl == 0 {
		goto a6
	}
	bn = bm
	aD = bl
	goto ab
aJ:
	cr = cn + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	bn = cr
	aD = s
	goto ab
q:
	aC = 1402
	co = m.G1
	Fn6298(m, co+29114, aC, co+1266)
	a = m.M
	bk = 0
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		R = bk
		S = aC
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		R = bk
		S = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = bk
	S = aC
	goto d
S:
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	cg = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if cg != 0 {
		H = cg
		goto aG
	}
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		aj = ch
		goto q
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	aj = cj
	goto q
aK:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[137])))
	ct = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(bo <= ct) {
		v = bo
		w = d
		x = e
		y = 1404
		z = i
		goto b
	}
	if ct != 1 {
		goto a7
	}
	cu = 0
	cv = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[138])))
	fM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[139])))
	fN = m.Env.PyDict_SetItem(m, e, fL, fM)
	a = m.M
	if !(cu <= fN) {
		v = cu
		w = d
		x = e
		y = 1405
		z = i
		goto b
	}
a7:
	aE = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[140])))
	cw = m.Env.PySequence_Contains(m, d, fP)
	a = m.M
	if !(aE <= cw) {
		v = aE
		w = d
		x = e
		y = 1406
		z = i
		goto b
	}
	if cw != 1 {
		goto a8
	}
	cx = 0
	cy = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[141])))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[139])))
	fS = m.Env.PyDict_SetItem(m, e, fQ, fR)
	a = m.M
	if !(cx <= fS) {
		k = cx
		l = 0
		n = d
		o = e
		p = 1407
		q = i
		goto a
	}
a8:
	fT = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[142])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cA == 0 {
		goto a9
	}
	fV = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	A = fV
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	if A == 0 {
		bN = aE
		goto F
	}
	ak = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ak == 0 {
		bN = aE
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fY = m.G21
	if fX == fY {
		goto bb
	}
	al = A
	P = 0
	cF = b + 84
	cG = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	am = m.Env.PyObject_VectorcallDict(m, al, cF, cG, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	if P == 0 {
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto I
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if am == bq {
		bN = bq
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[143])))
	cP = m.Env.PySequence_Contains(m, d, f0)
	a = m.M
	if br <= cP {
		goto bd
	}
	v = br
	w = d
	x = e
	y = 1418
	z = i
	goto b
a9:
	fW = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	A = fW
	goto ba
bb:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cC + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	al = aF
	P = bp
	cF = b + 80
	cG = 3
	goto bc
bd:
	if cP != 0 {
		goto bg
	}
	cQ = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[144])))
	cR = m.Env.PySequence_Contains(m, d, f2)
	a = m.M
	if cQ <= cR {
		goto bh
	}
	v = cQ
	w = d
	x = e
	y = 1422
	z = i
	goto b
c:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	hb = m.G5
	if r != hb {
		goto bi
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dK + 18391
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dK+95018, b)
	a = m.M
	k = dJ
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	h = bx
	f = bz
	goto c
bg:
	g8 = m.G11
	dE = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dE {
		goto bj
	}
	g9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(g9))) = dE + 1
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ha = m.G11
	if dF <= 1073741823 {
		goto bk
	}
	h = 0
	f = ha
	goto c
bh:
	if cR != 0 {
		h = 0
		f = i
		goto c
	}
	f3 = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cS {
		goto bl
	}
	f4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(f4))) = cS + 1
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cW = 0
	j = m.Env.PyObject_VectorcallMethod(m, f6, b+80, int32(-2147483645), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f7 = m.G11
	if j == 0 {
		k = cW
		l = 0
		n = d
		o = e
		p = 1426
		q = f7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f8 = m.G5
	if j != f8 {
		goto bn
	}
	cZ = m.G5
	f9 = m.G11
	if g == cZ {
		h = cZ
		f = f9
		goto c
	}
	ga = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[112])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c1 == 0 {
		goto bo
	}
	gc = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	I = gc
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	c2 = 1429
	ge = m.G5
	gf = m.G11
	if I == 0 {
		v = ge
		w = d
		x = e
		y = c2
		z = gf
		goto b
	}
	c3 = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[121])))
	c4 = Fn6427(m, I, gh)
	a = m.M
	gi = m.G5
	gj = m.G11
	if c4 < c3 {
		k = c3
		l = gi
		n = d
		o = e
		p = c2
		q = gj
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	if c4 == c7 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gk = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[146])))
	gl = m.G5
	if bs == gl {
		goto bq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	gn = m.G20
	if c8 == gn {
		goto aj
	}
	if gm&268435456 == 0 {
		goto aj
	}
bq:
	gp = m.Env.PyNumber_Remainder(m, bs, g)
	a = m.M
	Q = gp
br:
	c9 = 1430
	gr = m.G5
	gs = m.G11
	if Q == 0 {
		v = gr
		w = d
		x = e
		y = c9
		z = gs
		goto b
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	an = Fn6282(m, gu, b+84, -2147483647, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	gv = m.G5
	gw = m.G11
	if an == 0 {
		k = aG
		l = gv
		n = d
		o = e
		p = c9
		q = gw
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	gx = m.G12
	de = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < de {
		goto bs
	}
	gy = m.G12
	*(*int32)(unsafe.Add(a, uint32(gy))) = de + 1
bs:
	gz = m.G11
	df = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < df {
		goto al
	}
	gA = m.G11
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = dg
	if dg != 0 {
		goto al
	}
	gB = m.G11
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
al:
	gC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[136])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if di == 0 {
		goto bt
	}
	gE = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	B = gE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	ao = 1432
	bt = 0
	gG = m.G5
	gH = m.G12
	if B == bt {
		k = bt
		l = gG
		n = d
		o = e
		p = ao
		q = gH
		goto a
	}
	gI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[147])))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	if dk == 0 {
		goto bv
	}
	gK = m.G1
	gL = m.G5
	gM = m.G12
	gN = m.Env.Py_EnterRecursiveCall(m, gK+12646)
	a = m.M
	if gN != 0 {
		k = bt
		l = gL
		n = d
		o = e
		p = ao
		q = gM
		goto a
	}
	bu = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, B, dj, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		aH = dl
		goto am
	}
	gO = m.G5
	gP = m.G12
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ != 0 {
		k = bu
		l = gO
		n = d
		o = e
		p = ao
		q = gP
		goto a
	}
	gR = m.G1
	gS = m.G14
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+45831)
	a = m.M
	gU = m.G5
	gV = m.G12
	k = bu
	l = gU
	n = d
	o = e
	p = ao
	q = gV
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = m.G20
	if g0 != g1 {
		goto bx
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		E = j
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
	E = j
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	dv = 1434
	g3 = m.G11
	if E == 0 {
		v = j
		w = d
		x = e
		y = dv
		z = g3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	dw = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, g5, b+80, int32(-2147483645), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto ap
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	g6 = m.G11
	if aI == bw {
		k = bw
		l = j
		n = d
		o = e
		p = dv
		q = g6
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	g7 = m.G11
	if 1073741823 < dB {
		h = j
		f = g7
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	dD = m.G11
	if dC == 0 {
		bx = j
		by = aI
		bz = dD
		goto J
	}
	h = j
	f = dD
	goto c
bo:
	gd = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	I = gd
	goto bp
aj:
	gq = m.Env.PyUnicode_Format(m, bs, g)
	a = m.M
	Q = gq
	goto br
bt:
	gF = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	B = gF
	goto bu
am:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	gY = m.G12
	gZ = m.G5
	if 1073741823 < dp {
		h = gZ
		f = gY
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq
	dr = m.G12
	ds = m.G5
	if dq == 0 {
		bx = ds
		by = aH
		bz = dr
		goto J
	}
	h = ds
	f = dr
	goto c
bv:
	bv = 0
	gW = m.G5
	gX = m.G12
	dm = m.Env.PyObject_Call(m, B, dj, bv)
	a = m.M
	if dm == bv {
		k = bv
		l = gW
		n = d
		o = e
		p = ao
		q = gX
		goto a
	}
	aH = dm
	goto am
bx:
	g2 = m.Env.PyObject_Str(m, j)
	a = m.M
	E = g2
	goto an
bk:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	dH = m.G11
	dI = 0
	if dG != 0 {
		h = dI
		f = dH
		goto c
	}
	bx = dI
	by = i
	bz = dH
	goto J
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hf = m.G9
	hg = m.G1
	if dL == hf {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[149])))
	hh = m.G32
	if dL != hh {
		goto bz
	}
by:
	dN = m.Env.PyDict_Size(m, r)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		ap = r
		bC = 1
		bD = dN
		goto ar
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + dP
	ap = r
	bC = dP
	bD = dN
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	if ap != 0 {
		K = ap
		dZ = bC
		d0 = bD
		goto Y
	}
	v = h
	w = d
	x = e
	y = 1438
	z = f
	goto b
bz:
	if dM == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dQ = 0
	J = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483647), dQ)
	a = m.M
	if J != 0 {
		goto bB
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	k = dR
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
k:
	ap = aJ
	bC = 0
	bD = aK
	goto ar
bA:
	hk = m.Env.PyObject_GetIter(m, r)
	a = m.M
	aJ = hk
	aK = 0
	goto k
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hi = m.G31
	if dS == hi {
		goto aa
	}
	hj = m.G30
	if dS == hj {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bB = 0
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dT {
		aJ = bA
		aK = bB
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dU
	if dU != 0 {
		aJ = bA
		aK = bB
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bA
	aK = bB
	goto k
a3:
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&16 == 0 {
		at = g
		goto bC
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bJ
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[150])))
	C = Fn6279(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	ec = 1443
	if C == bJ {
		U = t
		V = h
		D = bJ
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = m.G21
	if hs == ht {
		goto bD
	}
	L = C
	aL = -2147483646
	as = 0
	aM = b + 84
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hv
	eh = 0
	ei = Fn6282(m, L, aM, aL, eh)
	a = m.M
	Fn6265(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bM
	if ei == bM {
		U = t
		V = h
		D = bM
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	at = ei
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F == 0 {
		goto bF
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eo + 1
bG:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[153])))
	aN = m.Env.PyObject_VectorcallMethod(m, hy, b+80, int32(-2147483646), F)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto av
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if aN != 0 {
		goto bH
	}
bF:
	U = t
	V = h
	D = 0
	W = d
	X = e
	Y = at
	Z = 1444
	aa = f
	ab = u
	goto f
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	t = bH
	u = bI
	goto a2
bD:
	T = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed + 1
bI:
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ee + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	bK = 3
	bL = b + 80
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ef {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eg
	if eg != 0 {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	L = T
	aL = bK
	as = ar
	aM = bL
	goto L
bH:
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	ev = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		ac = t
		ad = h
		ae = ev
		af = d
		ag = e
		au = at
		av = f
		ah = u
		goto U
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = ew + 1
	ac = t
	ad = h
	ae = ex
	af = d
	ag = e
	au = at
	av = f
	ah = u
	goto U
}
func Fn9126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, fJ, b, bZ, a2, a3, b0, a4, b1, a5, b2, fK, fL, b3, fM, au int32
	var b4, a6, b5, fN, b6, fO, b7, a7, fP, av, fQ, fR, fS, aw, b8, b9 int32
	var ax, ca, cb, ay, cc, a8, a9, ba, cd, fT, az, ce, bb, fU, cf, fV int32
	var cg, af, d, c, bc, ch, fW, bd, fX, ag, ci, O, fY, cj, ck, cl int32
	var fZ, f0, f1, aA, cm, cn, aB, co, cp, cq, cr, f2, f3, f4, cs, h int32
	var f5, f6, f7, f8, ct, cu, cv, cw, cx, cy, cz, f9, be, ga, ah, cA int32
	var cB, gb, gc, gd, cC, n, ge, gf, aC, bf, cD, cE, cF, cG, cH, ai int32
	var cI, cJ, cK, aD, aE, cL, cM, cN, cO, cP, cQ, cR, cS, gg, bg, gh int32
	var aj, cT, cU, gi, gj, gk, cV, bh, C, gl, cW, gm, cX, gn, gp, i int32
	var cY, cZ, c0, gq, gr, aF, bi, c1, c2, c3, c4, P, c5, ak, c6, c7 int32
	var D, c8, c9, da, db, al, gs, dc, gt, dd, gu, gv, de, df, dg, dh int32
	var di, dj, gw, bj, gx, am, dk, dl, gy, gz, gA, dm, j, gB, dn, gC int32
	var do, gD, gE, k, aG, dp, gF, gG, aH, aI, dq, dr, ds, dt, an, du int32
	var Q, dv, dw, E, dx, dy, dz, dA, dB, gH, dC, gI, dD, gJ, gK, dE int32
	var dF, dG, dH, aJ, bk, dI, bl, o, dJ, gL, dK, gM, dL, gN, gO, dM int32
	var bm, dN, dO, bn, aK, p, bo, bp, gP, dP, gQ, dQ, gR, gS, dR, dS int32
	var dT, dU, dV, dW, gT, bq, gU, ao, dX, dY, gV, gW, gX, dZ, br, bs int32
	var bt, d0, q, r, d1, e, gY, d2, gZ, g0, g1, bu, g2, g3, d3, d4 int32
	var g4, bv, F, bw, g5, d5, d6, d7, g6, g7, bx, by, d8, d9, g8, R int32
	var u, ea, G, eb, ec, ap, ed, s, t, g9, ha, bz, ee, ef, bA, eg int32
	var eh, ei, hb, hc, hd, aq, ej, ek, el, em, he, en, eo, ep, hf, hg int32
	var H, hh, eq, hi, hj, hk, hl, hm, v, er, es, bB, f, g, hn, ho int32
	var hp, bC, et, eu, ev, bD, ew, ex, ey, hq, hr, hs, ar, ez, eA, eB int32
	var eC, eD, eE, bE, ht, hu, eF, bF, eG, hv, eH, eI, eJ, eK, bG, eL int32
	var w, hw, bH, bI, hx, eM, eN, hy, bJ, eO, bK, eP, eQ, hz, bL, bM int32
	var aL, I, eR, eS, eT, eU, eV, hA, hB, aM, eW, eX, eY, eZ, x, hC int32
	var hD, e0, S, hE, bN, e1, bO, e2, bP, e3, hF, bQ, bR, e4, T, e5 int32
	var e6, e7, hG, hH, aN, e8, e9, fa, fb, bS, fc, bT, fd, fe, hI, hJ int32
	var hK, ff, bU, bV, bW, bX, bY, aO, fg, fh, fi, fj, fk, fl, fm, U int32
	var V, W, fn, l, y, z, A, B, fo, fp, J, fq, K, L, N, aP int32
	var aQ, aR, aS, fr, aT, aU, aV, aW, aX, fs, ft, X, Y, Z, aa, aY int32
	var fu, fv, fw, ab, ac, ad, ae, fx, fy, fz, fA, fB, fC, aZ, fD, fE int32
	var a0, fF, fG, a1, fH, fI, as int32
	var hL, hM int64
	_, _, _, _, _ = fS, fY, f1, g1, hk
	at = 0
	fJ = m.G0
	b = fJ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bZ = m.G1
	hL = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hM
	if l3 == at {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto l
	}
	if a2 == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 74495
	fY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	cj = O + 7248
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if l2 < 1 {
		goto aM
	}
	ck = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if l2 < 1 {
		goto aO
	}
	cl = O + 24961
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, O+94797, b)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	cq = m.G1
	Fn9023(m, cq+70630, 75, cq+2340)
	a = m.M
	as = 0
i:
	m.G0 = b + 160
	return as
o:
	if ad == 0 {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto p
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fB {
		goto r
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC
	if fC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aZ == 0 {
		goto s
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fD {
		goto s
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	if fE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fF {
		goto t
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fG
	if fG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 == 0 {
		as = ac
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		as = ac
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fI
	if fI != 0 {
		as = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	as = ac
	goto i
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY == 0 {
		goto u
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fu {
		goto u
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv
	if fv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
u:
	fw = m.G1
	Fn9023(m, fw+70630, aa, fw+2340)
	a = m.M
	ab = X
	ac = 0
	ad = Y
	ae = Z
	goto o
K:
	fs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fs {
		X = aT
		Y = aU
		Z = aV
		aa = aW
		goto e
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft
	if ft != 0 {
		X = aT
		Y = aU
		Z = aV
		aa = aW
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto e
v:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fr == 0 {
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		goto e
	}
	aT = aP
	aU = aQ
	aV = aR
	aW = aS
	aX = fr
	goto K
c:
	aP = 0
	aQ = K
	aR = L
	aS = N
	goto v
d:
	fq = 0
	K = fq
	L = fq
	N = J
	goto c
L:
	J = 76
	goto d
w:
	f5 = m.G12
	if h == f5 {
		goto M
	}
	f6 = m.G11
	if h == f6 {
		goto M
	}
	f7 = m.G5
	if h != f7 {
		goto aQ
	}
M:
	f8 = m.G12
	cv = base.B2i32(h == f8)
aR:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if cv != 0 {
		goto j
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[156])))
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[157])))
	ga = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f9, be, ga)
	a = m.M
	if ah == cy {
		goto aS
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		n = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA + 1
	n = ah
O:
	ge = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gf = m.G21
	if ge == gf {
		goto aT
	}
	cH = b + 116
	ai = n
	cI = 0
	cJ = -2147483648
aU:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	aD = Fn9033(m, ai, cH, cJ)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aE == cK {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto x
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	if aD != 0 {
		goto aV
	}
	K = cN
	L = 0
	N = 77
	goto c
aW:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aX
	}
	f2 = m.G15
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cr, f3)
	a = m.M
	if f4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cs = Fn9040(m, bd)
	a = m.M
	if cs == 0 {
		goto L
	}
	h = cs
	goto w
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	ch = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[156])))
	bd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[158])))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bd, fX)
	a = m.M
	if ag == bc {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		h = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
	h = ag
	goto w
G:
	switch l2 + -1 {
	case 0:
		a8 = at
		a9 = 0
		goto Q
	case 1:
		cb = at
		goto R
	case 2:
		goto aY
	default:
		goto aJ
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto h
H:
	fK = m.G1
	fL = Fn9127(m, l3, l1+l2<<2, b+112, b+96, l2, a2, fK+74495)
	a = m.M
	if fL < 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b3 != 0 {
		a6 = b3
		goto aZ
	}
	fM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[159])))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b4 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	a6 = au
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		a7 = b5
		goto a1
	}
	fN = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < b6 {
		goto a2
	}
	fO = m.G12
	*(*int32)(unsafe.Add(a, uint32(fO))) = b6 + 1
a2:
	b7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	a7 = b7
a1:
	if l2 != 0 {
		af = a7
		d = a6
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fP != 0 {
		af = a7
		d = a6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av + 95378
	fQ = m.G10
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, av+94797, b+64)
	a = m.M
	goto l
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	goto H
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	goto I
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	goto J
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	if a9 != 0 {
		bb = a9
		goto a7
	}
	fT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[159])))
	ce = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ce + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	bb = az
a7:
	if a8 != 0 {
		af = a8
		d = bb
		goto k
	}
	fU = m.G12
	cf = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cf {
		goto a9
	}
	fV = m.G12
	*(*int32)(unsafe.Add(a, uint32(fV))) = cf + 1
a9:
	cg = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	af = cg
	d = bb
	goto k
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	a8 = cb
	a9 = ay
	goto Q
aY:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ca {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ca + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	cb = ax
	goto R
aK:
	cj = O + 7675
	goto aL
aM:
	ck = 1
	goto aN
aO:
	cl = O + 95378
	goto aP
S:
	J = 77
	goto d
T:
	J = 79
	goto d
b:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	aP = B
	aQ = y
	aR = z
	aS = A
	goto v
f:
	fn = 0
	l = U
	y = V
	z = fn
	A = W
	B = fn
	goto b
aQ:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ct <= cu {
		cv = cu
		goto aR
	}
	U = h
	V = ct
	W = 76
	goto f
j:
	cS = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[156])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[160])))
	gh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bg, gh)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	C = aj
be:
	gl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[161])))
	gm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cX == 0 {
		goto bf
	}
	gn = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, C, cW)
	a = m.M
	i = gn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	cY = 78
	if i == 0 {
		J = cY
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = m.G21
	if gq == gr {
		goto bh
	}
	P = 0
	c5 = b + 116
	ak = i
	c6 = -2147483648
bi:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	D = Fn9033(m, ak, c5, c6)
	a = m.M
	if P == c7 {
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if D == al {
		aP = al
		aQ = al
		aR = al
		aS = cY
		goto v
	}
	gs = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[162])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if dd == 0 {
		goto bj
	}
	gu = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, D)
	a = m.M
	de = gu
bk:
	df = 0
	if df <= de {
		goto bl
	}
	U = D
	V = df
	W = 78
	goto f
aS:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bm
	}
	gb = m.G15
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, cB, gc)
	a = m.M
	if gd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cC = Fn9040(m, be)
	a = m.M
	if cC == 0 {
		goto S
	}
	n = cC
	goto O
aT:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD + 1
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cE + 1
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cH = b + 112
	ai = bf
	cI = aC
	cJ = 1
	goto aU
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto j
Y:
	gY = m.G5
	if e != gY {
		goto bp
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2 + 18391
	gZ = m.G4
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, d2+95018, b+32)
	a = m.M
	J = 82
	goto d
a:
	d1 = 0
	X = d1
	Y = q
	Z = d1
	aa = r
	goto e
bc:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto Z
	}
	gi = m.G15
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cU, gj)
	a = m.M
	if gk != 0 {
		goto bq
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	q = cV
	r = 78
	goto a
Z:
	bh = Fn9040(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if bh != 0 {
		C = bh
		goto be
	}
	q = 0
	r = 78
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bf:
	gp = m.Env.PyObject_GetAttr(m, C, cW)
	a = m.M
	i = gp
	goto bg
bh:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c1 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c1 + 1
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto aa
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	P = bi
	c5 = b + 112
	ak = aF
	c6 = 1
	goto bi
bj:
	gv = m.Env.PyObject_SetAttr(m, c, dc, D)
	a = m.M
	de = gv
	goto bk
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	dj = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[156])))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[163])))
	gx = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bj, gx)
	a = m.M
	if am == di {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		j = am
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	j = am
ac:
	gB = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[161])))
	gC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if do == 0 {
		goto bu
	}
	gD = m.T0[do].(func(*base.Module, int32, int32) int32)(m, j, dn)
	a = m.M
	k = gD
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto bw
	}
	if 1073741823 < aG {
		goto ad
	}
	dp = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gG = m.G21
	if gF == gG {
		goto bx
	}
	an = k
	du = b + 116
	Q = 0
	dv = -2147483648
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	E = Fn9033(m, an, du, dv)
	a = m.M
	if Q == dw {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dA {
		goto ae
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dB
	if dB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if E != 0 {
		goto bz
	}
	q = dz
	r = 79
	goto a
bt:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bA
	}
	gy = m.G15
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dl, gz)
	a = m.M
	if gA == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dm = Fn9040(m, bj)
	a = m.M
	if dm == 0 {
		goto T
	}
	j = dm
	goto ac
bu:
	gE = m.Env.PyObject_GetAttr(m, j, dn)
	a = m.M
	k = gE
	goto bv
bw:
	bs = 79
	bt = 0
	if 1073741823 < aG {
		q = bt
		r = bs
		goto a
	}
	d0 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d0
	if d0 != 0 {
		q = bt
		r = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = bt
	r = bs
	goto a
bx:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq + 1
bB:
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	an = aI
	du = b + 112
	Q = aH
	dv = 1
	goto by
bz:
	gH = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[164])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if dD == 0 {
		goto bD
	}
	gJ = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, c, dC, E)
	a = m.M
	dE = gJ
bE:
	dF = 0
	if dF <= dE {
		goto bF
	}
	U = E
	V = dF
	W = 79
	goto f
bD:
	gK = m.Env.PyObject_SetAttr(m, c, dC, E)
	a = m.M
	dE = gK
	goto bE
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		J = 80
		goto d
	}
	bk = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	dI = 80
	bl = 0
	if bk == bl {
		U = aJ
		V = bl
		W = dI
		goto f
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	if o == 0 {
		U = aJ
		V = bl
		W = dI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aJ
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dJ
	gL = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[165])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if dL == dJ {
		goto bG
	}
	gN = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, o)
	a = m.M
	dM = gN
bH:
	bm = 0
	if bm <= dM {
		goto bI
	}
	K = bm
	L = 0
	N = 80
	goto c
bG:
	gO = m.Env.PyObject_SetAttr(m, c, dK, o)
	a = m.M
	dM = gO
	goto bH
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	bn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
	if bn == 0 {
		K = bm
		L = 0
		N = 81
		goto c
	}
	aK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	if aK == 0 {
		q = 0
		r = 81
		goto a
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		bo = 0
		aT = bo
		aU = bo
		aV = bo
		aW = 81
		aX = aK
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bn
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	gP = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[166])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gQ)+76))
	if dQ == bp {
		goto bJ
	}
	gR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, p)
	a = m.M
	dR = gR
bK:
	dS = 0
	if dS <= dR {
		goto bL
	}
	U = p
	V = dS
	W = 81
	goto f
bJ:
	gS = m.Env.PyObject_SetAttr(m, c, dP, p)
	a = m.M
	dR = gS
	goto bK
bL:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	dW = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[156])))
	bq = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[167])))
	gU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bq, gU)
	a = m.M
	if ao == dV {
		goto bM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	e = ao
	goto Y
bM:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aj
	}
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dY, gW)
	a = m.M
	if gX != 0 {
		goto bO
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	q = dZ
	r = 82
	goto a
aj:
	br = Fn9040(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	if br != 0 {
		e = br
		goto Y
	}
	q = 0
	r = 82
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = m.G9
	g3 = m.G1
	if bu == g2 {
		goto bP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[168])))
	d4 = m.G32
	g4 = base.B2i32(bu == d4)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g4
	if bu == d4 {
		goto ak
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if d3 == bv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	F = m.Env.PyObject_VectorcallMethod(m, d3, b+112, int32(-2147483647), int32(0))
	a = m.M
	if F != 0 {
		goto bR
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	K = bw
	L = bw
	N = 82
	goto c
al:
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	ed = ea
	s = ap
	t = ap
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ha = Fn9128(m, G, g9, b+148, b+152, b+156, ed)
	a = m.M
	switch ha + 1 {
	case 0:
		l = G
		y = s
		z = t
		A = 82
		B = ap
		goto b
	case 1:
		goto bT
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s == 0 {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if t == 0 {
		goto B
	}
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto B
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bU:
	hb = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hd, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto bV
	}
	l = G
	y = bz
	z = bA
	A = 83
	B = 0
	goto b
ao:
	ea = 0
	G = F
	goto al
g:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	if u != 0 {
		ea = R
		G = u
		goto al
	}
	J = 82
	goto d
bQ:
	g8 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	R = bv
	u = g8
	goto g
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g6 = m.G31
	if d7 == g6 {
		goto ao
	}
	g7 = m.G30
	if d7 == g7 {
		goto ao
	}
	bx = m.Env.PyObject_GetIter(m, F)
	a = m.M
	by = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		R = by
		u = bx
		goto g
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d9
	if d9 != 0 {
		R = by
		u = bx
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	R = by
	u = bx
	goto g
ak:
	g5 = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g5
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		R = 1
		u = e
		goto g
	}
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5 + d6
	R = d6
	u = e
	goto g
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	goto ak
bT:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ep
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[170])))
	H = Fn9027(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if H != 0 {
		goto bW
	}
	X = ep
	Y = s
	Z = t
	aa = 84
	goto e
bV:
	el = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < el {
		goto aq
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = em
	if em != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ed = he
	s = bz
	t = bA
	goto bS
bW:
	hh = m.G5
	if H != hh {
		goto bX
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 18391
	hi = m.G4
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, eq+95018, b+48)
	a = m.M
bY:
	K = s
	L = t
	N = 84
	goto c
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	f = s
	g = t
b0:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hp = Fn9128(m, v, hn, b+144, b+152, b+156, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		l = v
		y = f
		z = g
		A = 84
		B = bB
		goto b
	case 1:
		goto b1
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ev
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == ev {
		goto D
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto D
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
b2:
	hq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, hs, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if ar != 0 {
		goto b3
	}
	l = v
	y = bC
	z = bD
	A = 85
	B = 0
	goto b
bX:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[168])))
	v = Fn9129(m, H, hm, b+148, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if v != 0 {
		goto bZ
	}
	goto bY
b1:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ht = m.G30
	if bE == ht {
		goto b4
	}
	hu = m.G31
	if bE != hu {
		goto b5
	}
b4:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
b6:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	eG = d + 12
	hv = m.G30
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bE == hv {
		goto b7
	}
	eK = 1
	if eH < eK {
		bU = bF
		bV = d
		bW = eI
		bX = eJ
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if eL < 1073741824 {
		bK = bG
		eP = eL
		goto au
	}
	bL = bG
	bM = eK
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	aL = bL
	I = d
	eR = 1
	eS = eG
	eT = 0
	eU = d + 8
b8:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eV + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, hB, b+112, int32(-2147483645), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if aM != 0 {
		goto ca
	}
	fl = aL
cb:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	l = I
	y = f
	z = g
	A = 87
	B = fl
	goto b
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f = bC
	g = bD
	goto b0
ay:
	fg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fg {
		goto az
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
az:
	fi = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < fj {
		ab = bY
		ac = fi
		ad = f
		ae = g
		goto o
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = fj + 1
	ab = bY
	ac = fk
	ad = f
	ae = g
	goto o
E:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = bU
	aO = bV
	goto ay
aA:
	ff = 0
	bU = x
	bV = I
	bW = ff
	bX = ff
	goto E
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fd
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == fd {
		goto aC
	}
	hI = m.G25
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = Fn9061(m, fe, hJ)
	a = m.M
	if hK != 0 {
		goto cc
	}
	l = bS
	y = f
	z = g
	A = 86
	B = bT
	goto b
au:
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eP + eQ
	hz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bL = bK
	bM = hz + eQ
	goto av
b7:
	eN = 1
	if eH < eN {
		bU = bF
		bV = d
		bW = eI
		bX = eJ
		goto E
	}
	hy = *(*int32)(unsafe.Add(a, uint32(eG)))
	bJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	eO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eO {
		bL = bJ
		bM = eN
		goto av
	}
	bK = bJ
	eP = eO
	goto au
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = -1
	w = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if w == 0 {
		K = f
		L = g
		N = 86
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	if bH == 0 {
		l = w
		y = f
		z = g
		A = 86
		B = 0
		goto b
	}
	bI = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eM = m.T0[bH].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if eM == bI {
		bS = w
		fc = hx
		bT = bI
		goto aB
	}
	aL = eM
	I = w
	eR = bI
	eS = w + 12
	eT = bH
	eU = w + 8
	goto b8
ca:
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		goto aD
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	if eZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	x = aL
F:
	if eR == 0 {
		goto cd
	}
	hC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hD = m.G30
	e0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hC != hD {
		goto ce
	}
	if e0 <= S {
		goto aA
	}
	hE = *(*int32)(unsafe.Add(a, uint32(eS)))
	bN = *(*int32)(unsafe.Add(a, uint32(hE+S<<2)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if e1 < 1073741824 {
		bP = bN
		e3 = e1
		goto aE
	}
	bQ = S
	bR = bN
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bQ + 1
	T = bR
cf:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aG
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, hH, b+112, int32(-2147483645), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if aN != 0 {
		goto ch
	}
	fl = T
	goto cb
cd:
	e4 = m.T0[eT].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if e4 != 0 {
		T = e4
		goto cf
	}
	bS = I
	fc = 0
	bT = x
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3 + 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bQ = hF
	bR = bP
	goto aF
ce:
	if e0 <= S {
		goto aA
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I+16+S<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e2 {
		bQ = S
		bR = bO
		goto aF
	}
	bP = bO
	e3 = e2
	goto aE
ch:
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		x = T
		goto F
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fb
	if fb != 0 {
		x = T
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	x = T
	goto F
aC:
	bY = bT
	aO = bS
	goto ay
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
}
func Fn11161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, aj, bR, C, ak, Q, al, R, am, bS, bT, S, an, T, ao int32
	var D, bU, bV, bW, bX, bY, ap, U, V, aq, bZ, ar, as, W, n, o int32
	var b0, b1, b2, b3, at, b4, au, X, f, b5, av, b6, b7, l, aw, ax int32
	var ay, az, aA, b8, Y, b9, t, aB, aC, ca, cb, cc, aD, cd, aE, ce int32
	var aF, cf, cg, e, aG, aH, aI, ch, ci, c, aJ, Z, aK, aL, aM, aN int32
	var cj, ck, aO, E, aP, aQ, aR, aS, aT, aa, cl, cm, d, aU, aV, cn int32
	var co, cp, aW, aX, aY, cq, ab, F, aZ, j, a0, cr, ac, cs, u, a1 int32
	var a2, ct, cu, cv, a3, h, cw, cx, ad, ae, a4, a5, a6, a7, a8, v int32
	var p, a9, ba, bb, bc, bd, be, w, x, bf, g, cy, bg, cz, bh, cA int32
	var cB, i, G, bi, cC, cD, af, ag, bj, bk, bl, bm, q, y, bn, bo int32
	var cE, cF, H, bp, bq, br, bs, bt, bu, bv, bw, bx, I, by, ah, bz int32
	var bA, bB, J, ai, r, z, bC, bD, bE, bF, s, bG, k, K, bH, bI int32
	var L, bJ, bK, A, N, cG, cH, cI, O, bL, bM, P, bN, bO, bP, B int32
	var cJ int64
	_, _ = bW, cI
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	cJ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto p
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto q
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 53012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	bU = m.G10
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, D+94797, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	bP = m.G1
	Fn11033(m, bP+52976, 351, bP+2830)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 53012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24961
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, N+94797, b+32)
	a = m.M
	goto c
P:
	A = n + 2
	goto a
Q:
	A = n + 3
	goto a
f:
	b4 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[174])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if av == 0 {
		goto R
	}
	b6 = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	l = b6
S:
	if l != 0 {
		goto T
	}
	s = 364
b:
	bG = m.G1
	Fn11033(m, bG+52976, s, bG+2830)
	a = m.M
U:
	k = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		B = k
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		B = k
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		B = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = k
	goto e
r:
	ap = (2 - l2) & 3
	if ap == 0 {
		W = l2
		goto V
	}
	U = l2
	V = b + 56 + l2<<2
	aq = ap
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if bZ == 0 {
		A = U
		goto a
	}
	ar = U + 1
	as = aq + -1
	if as != 0 {
		U = ar
		V = V + 4
		aq = as
		goto W
	}
	W = ar
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = W
	o = b + 56 + W<<2
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b0 == 0 {
		A = n
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b1 != 0 {
		goto Y
	}
	A = n + 1
	goto a
M:
	bX = m.G1
	bY = Fn11118(m, l3, ak, b+64, b+56, l2, C, bX+53012)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto f
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	bS = m.G1
	bT = Fn11118(m, l3, ak, b+64, b+56, l2, C, bS+53012)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto q
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if b2 == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if b3 == 0 {
		goto Q
	}
	at = n + 4
	if at != 2 {
		n = at
		o = o + 16
		goto X
	}
	goto f
R:
	b7 = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	l = b7
	goto S
T:
	aw = 0
	ax = m.Env.PySequence_Contains(m, l, X)
	a = m.M
	if aw <= ax {
		goto ad
	}
	I = l
	by = 364
	ah = aw
ae:
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	bB = m.G1
	Fn11033(m, bB+52976, by, bB+2830)
	a = m.M
	J = 0
	if ah == J {
		k = J
		goto g
	}
	ai = J
	r = J
	z = ah
t:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if r == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	k = ai
	goto g
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if ax != 0 {
		goto af
	}
	aA = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[175])))
	Y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[176])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b8, Y, b9)
	a = m.M
	if t == 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aB + 1
	g = t
w:
	cy = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[177])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if bh == 0 {
		goto ah
	}
	cA = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, g, bg)
	a = m.M
	i = cA
ai:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto aj
	}
	if 1073741823 < G {
		goto x
	}
	bi = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G21
	if cC == cD {
		goto ak
	}
	q = 0
	y = i
	bn = b + 68
	bo = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	H = Fn11022(m, y, bn, bo)
	a = m.M
	if q == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if H != 0 {
		goto am
	}
	s = 365
	goto b
af:
	cd = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[174])))
	ce = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aF == 0 {
		goto an
	}
	cf = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	e = cf
ao:
	aG = 367
	if e == 0 {
		s = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
ap:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto m
	}
	Z = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		aL = Z
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK
aq:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		s = aG
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = 0
	E = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if E != 0 {
		goto as
	}
	w = 368
	x = aO
h:
	bf = m.G1
	Fn11033(m, bf+52976, w, bf+2830)
	a = m.M
	ai = 0
	r = x
	z = c
	goto t
ag:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto A
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aC, cb)
	a = m.M
	if cc != 0 {
		goto at
	}
	s = 365
	goto b
A:
	aD = Fn11036(m, Y)
	a = m.M
	if aD != 0 {
		g = aD
		goto w
	}
	s = 365
	goto b
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
an:
	cg = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	e = cg
	goto ao
as:
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483647), aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if d == 0 {
		w = 369
		x = aa
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G30
	if cn != co {
		goto D
	}
	cp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if cp == 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW <= 1073741823 {
		goto av
	}
	j = d
n:
	a0 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[175])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[182])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if u == 0 {
		goto aw
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		h = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a1 + 1
	h = u
E:
	cw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = m.G21
	if cw == cx {
		goto ax
	}
	a8 = b + 68
	v = h
	p = 0
	a9 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ba = Fn11022(m, v, a8, a9)
	a = m.M
	if p == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if ba != 0 {
		ai = ba
		r = j
		z = c
		goto t
	}
	w = 370
	x = j
	goto h
G:
	if 1073741823 < ab {
		j = F
		goto n
	}
	aZ = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		j = F
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = F
	goto n
D:
	aY = m.Env.PySequence_List(m, d)
	a = m.M
	if aY != 0 {
		goto az
	}
	I = d
	by = 369
	ah = c
	goto ae
av:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	ab = aX
	F = d
	goto G
az:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = cq
	F = aY
	goto G
aw:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto H
	}
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv != 0 {
		goto aA
	}
	w = 370
	x = j
	goto h
H:
	a3 = Fn11036(m, ac)
	a = m.M
	if a3 != 0 {
		h = a3
		goto E
	}
	w = 370
	x = j
	goto h
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
ax:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	a8 = b + 64
	v = ad
	p = ae
	a9 = 2
	goto ay
ah:
	cB = m.Env.PyObject_GetAttr(m, g, bg)
	a = m.M
	i = cB
	goto ai
aj:
	if 1073741823 < G {
		goto J
	}
	bw = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bx = m.G1
	Fn11033(m, bx+52976, 365, bx+2830)
	a = m.M
	goto U
ak:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	q = ag
	y = af
	bn = b + 64
	bo = 3
	goto al
am:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		k = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
	k = f
	goto g
}
func Fn11422(m *base.Module, l0 int32) int32 {
	a := m.M
	var fF, b, fG, bV, fH, fI, fJ, bW, bX, aZ, bk, bY, bZ, b0, b1, b2 int32
	var b3, bl, fK, fL, fM, fN, bm, b4, bn, b5, fO, b6, bo, fP, b7, fQ int32
	var b8, b9, ca, cb, cc, cd, ce, bp, s, ar, cf, cg, bq, fR, fS, O int32
	var a0, I, fT, fU, ch, ci, fV, cj, ck, br, as, fW, fX, bs, a1, bt int32
	var bu, a2, a3, bv, a4, bw, bx, fY, fZ, cl, cm, a5, f0, a6, cn, co int32
	var f1, cp, cq, f2, at, cr, f3, cs, f4, ct, f5, cu, f6, cv, cw, cx int32
	var by, f7, f8, f9, cy, ga, cz, au, cA, cB, cC, cD, gb, gc, bz, gd int32
	var ge, gf, cE, cF, cG, cH, cI, cJ, cK, gg, gh, gi, gj, gk, gl, bA int32
	var gm, gn, gp, gq, bB, gr, gs, cL, gt, gu, gv, bC, gw, cM, gx, gy int32
	var gz, gA, f, gB, gC, gD, cN, P, cO, cP, gE, gF, gG, cQ, cR, bD int32
	var gH, gI, Q, cS, gJ, gK, gL, cT, cU, a7, gM, gN, R, cV, gO, gP int32
	var gQ, cW, cX, bE, gR, gS, gT, z, cY, cZ, a8, c0, S, c1, gU, gV int32
	var gW, c2, c3, T, c4, gX, gY, gZ, c5, c6, c7, c8, a9, g0, g1, g2 int32
	var g3, t, bF, c9, da, U, db, V, dc, g4, g5, g6, dd, de, W, df int32
	var g7, g8, g9, dg, dh, X, di, ha, hb, hc, dj, dk, dl, dm, dn, hd int32
	var he, av, hf, hg, Y, do, dp, dq, dr, hh, hi, hj, ds, dt, du, hk int32
	var hl, aw, hm, hn, Z, dv, dw, dx, dy, ho, hp, hq, dz, dA, dB, hr int32
	var hs, ax, ht, hu, aa, dC, dD, dE, dF, hv, hw, hx, dG, dH, dI, hy int32
	var hz, ay, hA, hB, ab, dJ, dK, dL, dM, hC, hD, hE, dN, dO, dP, hF int32
	var hG, az, hH, hI, ac, dQ, dR, bG, dS, hJ, hK, hL, dT, dU, hM, hN int32
	var E, hO, dV, hP, dW, hQ, hR, F, dX, dY, hS, hT, ad, bH, B, bI int32
	var dZ, d0, d1, d2, hU, hV, J, bJ, d3, hW, hX, ae, af, d4, d5, d6 int32
	var d7, d8, i, d9, ea, eb, ec, ed, g, ee, ef, eg, eh, ei, h, ej int32
	var bK, ek, hY, hZ, e, el, h0, h1, em, en, bL, k, eo, ba, C, ep int32
	var eq, h2, h3, h4, bb, aA, h5, h6, h7, h8, D, h9, aB, ia, ib, ic int32
	var er, id, ie, es, et, eu, ev, aC, u, ew, ex, ey, ig, ih, ii, ez int32
	var eA, ij, ik, il, bc, aD, im, in, io, ip, A, iq, ir, aE, is, it int32
	var iu, eB, iv, iw, eC, eD, eE, eF, ix, iy, G, iz, eG, eH, eI, eJ int32
	var iA, iB, iC, eK, eL, eM, eN, eO, eP, eQ, eR, v, eS, bM, eT, iD int32
	var iE, iF, eU, eV, iG, iH, iI, bd, aF, iJ, iK, iL, iM, H, iN, aG int32
	var eW, eX, iO, iP, iQ, eY, eZ, ag, e0, e1, iR, iS, iT, e2, e3, be int32
	var bf, bg, e4, e5, e6, e7, e8, e9, fa, bh, bi, ah, ai, aj, ak, bN int32
	var w, x, y, bO, fb, fc, fd, fe, ff, fg, l, j, n, o, p, q int32
	var r, fh, fi, al, am, an, ao, ap, aq, fj, fk, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, fl, fm, aR, aS, aT, aU, aV, aW, aX, aY, fn int32
	var fo, K, L, N, fp, fq, fr, fs, ft, bP, bQ, fu, fv, iU, iV, iW int32
	var bR, bS, fw, fx, fy, fz, c, d, iX, fA, iY, iZ, bT, fB, bj, i0 int32
	var fC, fD, i1, i2, i3, i4, i5, i6, fE, bU int32
	var i7 int64
	_, _, _, _, _, _ = fO, h9, iq, ir, iz, iN
	fF = m.G0
	b = fF - 256
	m.G0 = b
	fG = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[183])))
	if bV == 0 {
		goto an
	}
	if bV != l0 {
		goto ao
	}
	bU = 0
s:
	m.G0 = b + 256
	return bU
an:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bW + 1
ap:
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[183]))) = l0
	aZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[184]))) = aZ
	bk = 0
	if aZ != 0 {
		goto aq
	}
	c = bk
	d = 1
a:
	iX = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[183])))
	if fA == 0 {
		goto ar
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[184])))
	if c^1|base.B2i32(iZ == 0) != 0 {
		bj = fA
		goto as
	}
	bT = m.G1
	Fn11441(m, bT+32595, d, bT+2497)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[183])))
	if fB == 0 {
		goto e
	}
	bj = fB
as:
	i0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[183]))) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fC {
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fD
	if fD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
e:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[183])))
	if i6 != 0 {
		goto at
	}
	fE = -1
au:
	bU = fE
	goto s
ao:
	fH = m.G1
	fI = m.G6
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+91042)
	a = m.M
	bU = -1
	goto s
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
av:
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[185]))) = b0
	if b0 == 0 {
		c = bk
		d = 1
		goto a
	}
	b1 = m.G1
	b2 = m.Env.PyImport_AddModuleRef(m, b1+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[186]))) = b2
	if b2 == 0 {
		c = bk
		d = 1
		goto a
	}
	b3 = 0
	bl = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[183])))
	fL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[185])))
	fM = m.Env.PyObject_SetAttrString(m, fK, bl+76223, fL)
	a = m.M
	if !(b3 <= fM) {
		c = b3
		d = 1
		goto a
	}
	fN = m.G7
	bm = *(*int32)(unsafe.Add(a, uint32(fN)))
	if bm&-65536 == 51314688 {
		goto aw
	}
	b4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bm)>>(uint(b4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bn + 32600
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn + 49329
	b5 = b + 48
	fO = m.Env.PyOS_snprintf(m, b5, int32(200), bn+66380, b+b4)
	a = m.M
	b6 = 1
	bo = 0
	fP = m.Env.PyErr_WarnEx(m, bo, b5, b6)
	a = m.M
	if fP < bo {
		c = bo
		d = b6
		goto a
	}
aw:
	b7 = 0
	fQ = m.G1
	b8 = m.Env.PyTuple_New(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[187]))) = b8
	if b8 == 0 {
		c = b7
		d = 1
		goto a
	}
	b9 = 0
	ca = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, ca+95378, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[188]))) = cb
	if cb == 0 {
		c = b9
		d = 1
		goto a
	}
	cc = 0
	cd = m.G1
	ce = m.Env.PyUnicode_FromStringAndSize(m, cd+95378, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[189]))) = ce
	if ce == 0 {
		c = cc
		d = 1
		goto a
	}
	bp = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bp, int32(1767))
	a = m.M
	if s == bp {
		c = bp
		d = 1
		goto a
	}
	ar = s + 16
	cf = 0
	cg = cf
	bq = cf
ax:
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+622816+bq))))
	O = cg
	a0 = fS | 65280
	I = bq + 1
ay:
	if a0&1 == 0 {
		goto az
	}
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+622816+I))))
	*(*uint8)(unsafe.Add(a, uint32(ar+O))) = uint8(fU)
	ch = 1
	a2 = O + ch
	a3 = I + ch
aA:
	if 1767 <= uint32(a2) {
		goto aB
	}
	if a0&512 == 0 {
		cg = a2
		bq = a3
		goto ax
	}
	O = a2
	a0 = int32(uint32(a0) >> 1)
	I = a3
	goto ay
aB:
	if a3 != 1238 {
		goto aC
	}
	bv = 0
	a4 = bv
	bw = bv
	bx = bv
aD:
	fY = m.G1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY+622496+a4))))
	cl = fZ & 1023
	cm = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, ar+bw, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	if a5 == cm {
		a6 = a5
		goto t
	}
	if uint32(bx) < 12 {
		a6 = a5
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = f0
t:
	if a6 != 0 {
		goto aE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	c = 0
	d = 1
	goto a
az:
	ci = I + 2
	fV = m.G1
	cj = fV + 622816 + I
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	br = ck & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cj+1))))
	if ck <= -1 {
		goto aF
	}
	bs = ci
	a1 = as
	bt = br
u:
	bu = a1 + 3
	if bu == 0 {
		goto aG
	}
	base.MemoryCopy(m, ar+O, ar+(O-(bt+a1))+-3, bu)
aG:
	a2 = bu + O
	a3 = bs
	goto aA
aF:
	if !(base.I32_extend8_s(as) < 0) {
		bs = ci
		a1 = as & 31
		bt = as<<2&384 + br
		goto u
	}
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+622816+I+2))))
	bs = I + 3
	a1 = fX
	bt = as<<7&16256 + br
	goto u
v:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = fy
	d = fz
	goto a
aC:
	iU = m.G1
	iV = m.G6
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetString(m, iW, iU+64509)
	a = m.M
	bR = 0
	bS = 1
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		c = bR
		d = bS
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		c = bR
		d = bS
		goto a
	}
	fy = bR
	fz = bS
	goto v
aH:
	f2 = m.G1
	at = ar + cp
	cr = m.Env.PyBytes_FromStringAndSize(m, at, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[190]))) = cr
	if cr == 0 {
		goto g
	}
	f3 = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, at+37, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[191]))) = cs
	if cs == 0 {
		goto g
	}
	f4 = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, at+56, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[192]))) = ct
	if ct == 0 {
		goto g
	}
	f5 = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, at+61, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[193]))) = cu
	if cu == 0 {
		goto g
	}
	f6 = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, at+112, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[194]))) = cv
	if cv == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	by = 132
aI:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+933748+by)))
	f9 = m.Env.PyObject_Hash(m, f8)
	a = m.M
	if f9 == -1 {
		goto i
	}
	cy = by + 4
	if cy != 460 {
		by = cy
		goto aI
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	cz = 1
	au = m.Env.PyTuple_Pack(m, cz, b)
	a = m.M
	if au == 0 {
		goto aJ
	}
	cA = m.G1
	cB = Fn11423(m, 0, cA+806224, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[195]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cC {
		bz = cB
		goto aK
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cD
	if cD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[195])))
	bz = gc
aK:
	if bz != 0 {
		cE = bz
		goto x
	}
aJ:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto aM
	}
	c = 1
	d = cz
	goto a
aE:
	f1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f1+933748+a4+132))) = a6
	cp = bw + cl
	cq = bx + 1
	if cq != 77 {
		a4 = a4 + 4
		bw = cp
		bx = cq
		goto aD
	}
	goto aH
g:
	bP = 0
	bQ = 1
	fu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fu {
		c = bP
		d = bQ
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fv
	if fv == 0 {
		fy = bP
		fz = bQ
		goto v
	}
	c = bP
	d = bQ
	goto a
x:
	cF = m.G1
	cG = 0
	cH = Fn11423(m, cE, cF+806312, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[196]))) = cH
	if cH == cG {
		goto aN
	}
	cI = m.G1
	cJ = 0
	cK = Fn11423(m, cJ, cI+806332, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[197]))) = cK
	if cK != 0 {
		goto aO
	}
aN:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto b
	}
aO:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto b
	}
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi != 0 {
		goto b
	}
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj != 0 {
		goto b
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[198])))
	if gl == 0 {
		goto aP
	}
	bA = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[183])))
	gn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[199])))
	gp = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[200])))
	gq = m.Env.PyObject_SetAttr(m, gm, gn, gp)
	a = m.M
	if gq < 0 {
		goto b
	}
aP:
	bB = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bB == 0 {
		goto b
	}
	gr = m.G1
	gs = m.Env.PyDict_GetItemString(m, bB, gr+32600)
	a = m.M
	if gs != 0 {
		goto aQ
	}
	cL = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[183])))
	gu = m.Env.PyDict_SetItemString(m, bB, cL+32600, gt)
	a = m.M
	if gu < 0 {
		goto b
	}
aQ:
	gv = Fn11424(m)
	a = m.M
	if gv < 0 {
		goto b
	}
	bC = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	i7 = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i7
	cM = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[203]))) = cM
	if cM == 0 {
		goto b
	}
	gx = Fn11425(m)
	a = m.M
	if gx < 0 {
		goto b
	}
	gy = Fn11426(m)
	a = m.M
	if gy < 0 {
		goto b
	}
	gz = Fn11427(m)
	a = m.M
	if gz < 0 {
		goto b
	}
	gA = Fn11428(m)
	a = m.M
	if gA < 0 {
		goto b
	}
	f = 1
	gB = Fn11429(m)
	a = m.M
	if 0 <= gB {
		goto aR
	}
	c = f
	d = 1
	goto a
aM:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[195])))
	cE = gf
	goto x
b:
	ft = 1
	c = ft
	d = ft
	goto a
aR:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[204])))
	cN = 0
	P = Fn11430(m, gD, cN, cN)
	a = m.M
	if P == 0 {
		c = f
		d = 4
		goto a
	}
	cO = 0
	cP = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[184])))
	gF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[204])))
	gG = m.Env.PyDict_SetItem(m, gE, gF, P)
	a = m.M
	if cO <= gG {
		goto aS
	}
	w = 4
	x = P
	y = cO
d:
	bO = 0
	fb = w
	fc = x
	fd = bO
	fe = y
	ff = bO
	fg = bO
aT:
	l = fb
	j = fc
	n = 0
	o = fd
	p = fe
	q = ff
	r = fg
c:
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if n == 0 {
		aH = l
		aI = o
		aJ = p
		aK = q
		aL = r
		goto j
	}
	al = l
	am = n
	an = o
	ao = p
	ap = q
	aq = r
k:
	fj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fj {
		aH = al
		aI = an
		aJ = ao
		aK = ap
		aL = aq
		goto j
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fk
	if fk != 0 {
		aH = al
		aI = an
		aJ = ao
		aK = ap
		aL = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aH = al
	aI = an
	aJ = ao
	aK = ap
	aL = aq
j:
	if aK == 0 {
		aR = aH
		aS = aI
		aT = aJ
		aU = aL
		goto l
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
z:
	fl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fl {
		aR = aM
		aS = aN
		aT = aO
		aU = aQ
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fm
	if fm != 0 {
		aR = aM
		aS = aN
		aT = aO
		aU = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aR = aM
	aS = aN
	aT = aO
	aU = aQ
l:
	if aS == 0 {
		K = aR
		L = aT
		N = aU
		goto m
	}
	aV = aR
	aW = aS
	aX = aT
	aY = aU
A:
	fn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fn {
		K = aV
		L = aX
		N = aY
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fo
	if fo != 0 {
		K = aV
		L = aX
		N = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	K = aV
	L = aX
	N = aY
m:
	if N == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if L == 0 {
		c = f
		d = K
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		c = f
		d = K
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		c = f
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = f
	d = K
	goto a
aS:
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	bD = 0
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[205])))
	Q = Fn11430(m, gI, bD, bD)
	a = m.M
	if Q == 0 {
		c = f
		d = 5
		goto a
	}
	cS = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[184])))
	gK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[205])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, Q)
	a = m.M
	if !(0 <= gL) {
		w = 5
		x = Q
		y = bD
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	a7 = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[206])))
	R = Fn11430(m, gN, a7, a7)
	a = m.M
	if R == 0 {
		c = f
		d = 6
		goto a
	}
	cV = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[184])))
	gP = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[206])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, R)
	a = m.M
	if !(0 <= gQ) {
		w = 6
		x = R
		y = a7
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	bE = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[209])))
	z = Fn11430(m, gT, b+48, 2)
	a = m.M
	if z == 0 {
		c = f
		d = 7
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[208])))
	a8 = 7
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[207])))
	S = Fn11431(m, z, c0)
	a = m.M
	if S == 0 {
		w = a8
		x = z
		y = a7
		goto d
	}
	c1 = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[184])))
	gW = m.Env.PyDict_SetItem(m, gV, c0, S)
	a = m.M
	if gW < c1 {
		ah = a8
		ai = z
		aj = S
		ak = c1
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	T = Fn11431(m, z, cZ)
	a = m.M
	if T == 0 {
		bh = a8
		bi = z
		goto h
	}
	c4 = 0
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[184])))
	gZ = m.Env.PyDict_SetItem(m, gY, cZ, T)
	a = m.M
	if gZ < c4 {
		ah = a8
		ai = z
		aj = T
		ak = c4
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c5 {
		goto F
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	if c6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a9 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[213])))
	t = Fn11430(m, g3, b+48, 3)
	a = m.M
	if t != 0 {
		goto aU
	}
	c = f
	d = 8
	goto a
f:
	bN = 0
	l = ah
	j = ai
	n = aj
	o = bN
	p = ak
	q = bN
	r = bN
	goto c
h:
	w = bh
	x = bi
	y = 0
	goto d
aU:
	bF = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[212])))
	da = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[211])))
	U = 8
	db = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[210])))
	V = Fn11431(m, t, db)
	a = m.M
	if V == 0 {
		bh = U
		bi = t
		goto h
	}
	dc = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[184])))
	g6 = m.Env.PyDict_SetItem(m, g5, db, V)
	a = m.M
	if g6 < dc {
		ah = U
		ai = t
		aj = V
		ak = dc
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	W = Fn11431(m, t, da)
	a = m.M
	if W == 0 {
		bh = U
		bi = t
		goto h
	}
	df = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[184])))
	g9 = m.Env.PyDict_SetItem(m, g8, da, W)
	a = m.M
	if g9 < df {
		ah = U
		ai = t
		aj = W
		ak = df
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	X = Fn11431(m, t, c9)
	a = m.M
	if X == 0 {
		bh = U
		bi = t
		goto h
	}
	di = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[184])))
	hc = m.Env.PyDict_SetItem(m, hb, c9, X)
	a = m.M
	if hc < di {
		ah = U
		ai = t
		aj = X
		ak = di
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dn = 10
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[212])))
	av = Fn11432(m, he)
	a = m.M
	if av == 0 {
		c = f
		d = dn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hg
	Y = Fn11433(m, av, b+52, -2147483647)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		goto L
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dp
	if dp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if Y == 0 {
		c = f
		d = dn
		goto a
	}
	dq = 0
	dr = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[184])))
	hi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[214])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, Y)
	a = m.M
	if !(dq <= hj) {
		w = 10
		x = Y
		y = dq
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ds {
		goto M
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	du = 11
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[212])))
	aw = Fn11432(m, hl)
	a = m.M
	if aw == 0 {
		c = f
		d = du
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	Z = Fn11433(m, aw, b+52, -2147483647)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	if Z == 0 {
		c = f
		d = du
		goto a
	}
	dx = 0
	dy = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[184])))
	hp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[215])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, Z)
	a = m.M
	if !(dx <= hq) {
		w = 11
		x = Z
		y = dx
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	dB = 12
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[212])))
	ax = Fn11432(m, hs)
	a = m.M
	if ax == 0 {
		c = f
		d = dB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hu
	aa = Fn11433(m, ax, b+52, -2147483647)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if aa == 0 {
		c = f
		d = dB
		goto a
	}
	dE = 0
	dF = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[184])))
	hw = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[216])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, aa)
	a = m.M
	if !(dE <= hx) {
		w = 12
		x = aa
		y = dE
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	dI = 13
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[212])))
	ay = Fn11432(m, hz)
	a = m.M
	if ay == 0 {
		c = f
		d = dI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	ab = Fn11433(m, ay, b+52, -2147483647)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	if ab == 0 {
		c = f
		d = dI
		goto a
	}
	dL = 0
	dM = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[184])))
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[217])))
	hE = m.Env.PyDict_SetItem(m, hC, hD, ab)
	a = m.M
	if !(dL <= hE) {
		w = 13
		x = ab
		y = dL
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dN {
		goto S
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO
	if dO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	dP = 14
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[211])))
	az = Fn11432(m, hG)
	a = m.M
	if az == 0 {
		c = f
		d = dP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hI
	ac = Fn11433(m, az, b+52, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if ac == 0 {
		c = f
		d = dP
		goto a
	}
	bG = 0
	dS = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[184])))
	hK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[218])))
	hL = m.Env.PyDict_SetItem(m, hJ, hK, ac)
	a = m.M
	if !(bG <= hL) {
		w = 14
		x = ac
		y = bG
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dT {
		goto U
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	if dU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[204])))
	E = Fn11432(m, hN)
	a = m.M
	if E == 0 {
		c = f
		d = 18
		goto a
	}
	hO = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[219])))
	hP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dW == 0 {
		goto aV
	}
	hQ = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, E, dV)
	a = m.M
	F = hQ
aW:
	if F != 0 {
		goto aX
	}
	w = 18
	x = E
	y = bG
	goto d
aV:
	hR = m.Env.PyObject_GetAttr(m, E, dV)
	a = m.M
	F = hR
	goto aW
aX:
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[215])))
	ad = Fn11432(m, hT)
	a = m.M
	if ad == 0 {
		bH = 0
		aM = 18
		aN = bH
		aO = bH
		aP = F
		aQ = bH
		goto z
	}
	B = Fn11434(m, F, ad)
	a = m.M
	if B == 0 {
		bI = 0
		fb = 18
		fc = ad
		fd = bI
		fe = bI
		ff = F
		fg = bI
		goto aT
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto W
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto X
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[210])))
	J = Fn11432(m, hV)
	a = m.M
	if J != 0 {
		goto aY
	}
	be = 19
	bf = B
	bg = 0
o:
	e4 = be
	e5 = bf
	e6 = 0
	e7 = bg
aZ:
	e8 = 0
	al = e4
	am = e5
	an = e6
	ao = e8
	ap = e7
	aq = e8
	goto k
Y:
	l = 17
	j = e
	n = g
	o = h
	p = e9
	q = fa
	r = 0
	goto c
aY:
	bJ = 0
	d3 = 19
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[215])))
	ae = Fn11432(m, hX)
	a = m.M
	if ae == bJ {
		ah = d3
		ai = J
		aj = B
		ak = bJ
		goto f
	}
	af = Fn11434(m, J, ae)
	a = m.M
	if af == 0 {
		d4 = 0
		l = d3
		j = J
		n = B
		o = d4
		p = bJ
		q = ae
		r = d4
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	i = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if i == 0 {
		e4 = 17
		e5 = B
		e6 = af
		e7 = 0
		goto aZ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eb {
		goto ac
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ec
	if ec != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ed + 1
a0:
	g = Fn11435(m, i)
	a = m.M
	if g == 0 {
		ee = 0
		aM = 17
		aN = i
		aO = ee
		aP = i
		aQ = ee
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto ad
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	eh = 17
	ei = 0
	h = Fn11436(m, g)
	a = m.M
	if h == 0 {
		ej = 0
		al = eh
		am = g
		an = ej
		ao = ej
		ap = i
		aq = ei
		goto k
	}
	bK = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[220])))
	hY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[221])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[222])))
	e = Fn11437(m, h, g, ek, ek, hY, hZ)
	a = m.M
	if e == 0 {
		al = eh
		am = g
		an = h
		ao = 0
		ap = i
		aq = ei
		goto k
	}
	if g == i {
		goto a1
	}
	el = 0
	h0 = m.G1
	h1 = m.Env.PyDict_SetItemString(m, e, h0+76538, i)
	a = m.M
	if h1 < el {
		e9 = el
		fa = i
		goto Y
	}
a1:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto ae
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	bL = 0
	k = m.Env.PyList_New(m, bL)
	a = m.M
	if k == 0 {
		eo = 0
		l = 17
		j = e
		n = g
		o = h
		p = bL
		q = eo
		r = eo
		goto c
	}
	ba = 37
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		l = ba
		j = e
		n = g
		o = h
		p = bL
		q = k
		r = 0
		goto c
	}
	ep = 0
	eq = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[223])))
	h3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[215])))
	h4 = m.Env.PyDict_SetItem(m, C, h2, h3)
	a = m.M
	if h4 < ep {
		l = ba
		j = e
		n = g
		o = h
		p = ep
		q = k
		r = C
		goto c
	}
	bb = 0
	aA = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[224])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[221])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[184])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[225])))
	D = Fn11438(m, aA+806176, bb, h5, bb, h6, h7, h8)
	a = m.M
	if D == bb {
		l = ba
		j = e
		n = g
		o = h
		p = bb
		q = k
		r = C
		goto c
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = C
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
	if aB == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = m.G9
	ic = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[226])))
	if ia != ib {
		goto a2
	}
	id = m.Env.PyDict_SetItem(m, e, er, D)
	a = m.M
	es = id
a3:
	et = 0
	if et <= es {
		goto a4
	}
	l = ba
	j = e
	n = g
	o = h
	p = D
	q = k
	r = et
	goto c
a2:
	ie = m.Env.PyObject_SetItem(m, e, er, D)
	a = m.M
	es = ie
	goto a3
a4:
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	aC = 48
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		ew = 0
		l = aC
		j = e
		n = g
		o = h
		p = ew
		q = k
		r = ew
		goto c
	}
	ex = 0
	ey = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[227])))
	ih = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[214])))
	ii = m.Env.PyDict_SetItem(m, u, ig, ih)
	a = m.M
	if ii < ex {
		l = aC
		j = e
		n = g
		o = h
		p = u
		q = k
		r = ex
		goto c
	}
	ez = 0
	eA = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[223])))
	ik = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[214])))
	il = m.Env.PyDict_SetItem(m, u, ij, ik)
	a = m.M
	if il < ez {
		l = aC
		j = e
		n = g
		o = h
		p = u
		q = k
		r = ez
		goto c
	}
	bc = 0
	aD = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[228])))
	in = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[221])))
	io = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[184])))
	ip = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[229])))
	A = Fn11438(m, aD+806192, bc, im, bc, in, io, ip)
	a = m.M
	if A == bc {
		l = aC
		j = e
		n = g
		o = h
		p = u
		q = k
		r = bc
		goto c
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ir = m.Env.PyList_Append(m, k, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	if aE == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	is = *(*int32)(unsafe.Add(a, uint32(e)+4))
	it = m.G9
	iu = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[230])))
	if is != it {
		goto a5
	}
	iv = m.Env.PyDict_SetItem(m, e, eB, A)
	a = m.M
	eC = iv
a6:
	eD = 0
	if eD <= eC {
		goto a7
	}
	l = aC
	j = e
	n = g
	o = h
	p = eD
	q = k
	r = A
	goto c
a5:
	iw = m.Env.PyObject_SetItem(m, e, eB, A)
	a = m.M
	eC = iw
	goto a6
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[220])))
	G = Fn11439(m, h, iy, g, e)
	a = m.M
	if G == 0 {
		e9 = 0
		fa = k
		goto Y
	}
	iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	Fn11440(m, k, G)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eG {
		goto ah
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eH
	if eH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	eI = 0
	eJ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[184])))
	iB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[220])))
	iC = m.Env.PyDict_SetItem(m, iA, iB, G)
	a = m.M
	if !(eI <= iC) {
		l = 17
		j = e
		n = g
		o = h
		p = eI
		q = 0
		r = G
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto ai
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto al
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = f
		d = 60
		goto a
	}
	eS = 0
	bM = 60
	eT = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[227])))
	iE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[231])))
	iF = m.Env.PyDict_SetItem(m, v, iD, iE)
	a = m.M
	if iF < eS {
		be = bM
		bf = v
		bg = eS
		goto o
	}
	eU = 0
	eV = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[223])))
	iH = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[232])))
	iI = m.Env.PyDict_SetItem(m, v, iG, iH)
	a = m.M
	if iI < eU {
		be = bM
		bf = v
		bg = eU
		goto o
	}
	bd = 0
	aF = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[233])))
	iK = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[221])))
	iL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[184])))
	iM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[234])))
	H = Fn11438(m, aF+806208, bd, iJ, bd, iK, iL, iM)
	a = m.M
	if H == bd {
		be = bM
		bf = v
		bg = bd
		goto o
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = v
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
	if aG == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	eW = 0
	eX = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[184])))
	iP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[233])))
	iQ = m.Env.PyDict_SetItem(m, iO, iP, H)
	a = m.M
	if !(eW <= iQ) {
		aV = 60
		aW = H
		aX = 0
		aY = eW
		goto A
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto am
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto b
	}
	e0 = 0
	e1 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[184])))
	iS = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[235])))
	iT = m.Env.PyDict_SetItem(m, iR, iS, ag)
	a = m.M
	if !(e0 <= iT) {
		aV = 1
		aW = ag
		aX = 0
		aY = e0
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e2 {
		goto e
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e3
	if e3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
ar:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 != 0 {
		goto e
	}
	i2 = m.G1
	i3 = m.G3
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	m.Env.PyErr_SetString(m, i4, i2+32595)
	a = m.M
	goto e
at:
	fE = 0
	goto au
}
func Fn11725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fZ, b, b5, f0, aK, bk, b6, bl, b7, f1, f2, bm, b8, bn, bo, bp int32
	var bq, b9, br, ca, bs, f3, cb, cc, cd, bt, ce, f4, bu, cf, cg, f5 int32
	var ch, bv, bw, ci, f6, cj, ck, bx, aa, ab, f7, f8, f9, ga, cl, by int32
	var cm, bz, cn, aL, gb, gc, gd, co, d, ge, gf, gg, ac, cp, gh, gi int32
	var c, aM, am, cq, cr, ad, y, gj, bA, F, gk, cs, bB, ct, bC, cu int32
	var gl, bD, ae, af, cv, gm, bE, gn, an, cw, cx, gp, gq, gr, cy, i int32
	var cz, gs, bF, gt, ao, cA, cB, gu, gv, gw, cC, t, gx, cD, gy, cE int32
	var gz, gA, f, cF, cG, bG, gB, cH, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, aN, G, gN, gO, ap, cI, cJ, gP, gQ, bH, bI, cK, cL int32
	var cM, cN, cO, ag, aq, cP, ar, cQ, cR, cS, cT, cU, cV, gR, gS, bJ int32
	var bK, cW, cX, cY, cZ, ah, as, c0, c1, gT, p, c2, c3, c4, c5, c6 int32
	var c7, c8, gU, bL, gV, at, c9, da, gW, gX, gY, db, aO, dc, dd, de int32
	var df, dg, dh, bM, di, j, dj, gZ, bN, g0, au, dk, dl, g1, g2, g3 int32
	var dm, u, dn, bO, g4, do, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, aP, dp, H, hg, hh, I, dq, dr, hi, hj, ai, J, ds, dt, du int32
	var dv, hk, dw, bP, hl, dx, av, K, dy, dz, aw, dA, L, dB, dC, dD int32
	var dE, dF, dG, dH, dI, N, aQ, dJ, dK, dL, q, dM, dN, dO, dP, hm int32
	var hn, z, dQ, bQ, dR, dS, dT, dU, ho, hp, ax, ay, dV, dW, bR, bS int32
	var dX, dY, A, O, aR, aS, dZ, az, d0, d1, d2, d3, hq, hr, bT, bU int32
	var d4, d5, d6, d7, d8, aA, aj, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, bV, bW, el, em, hs, ht, hu, hv, hw, aT, aU, aV, en int32
	var ak, P, Q, R, eo, ep, eq, er, es, et, eu, ev, n, ew, ex, S int32
	var ey, ez, eA, eB, eC, g, r, eD, hx, aB, T, B, hy, eE, hz, hA int32
	var hB, hC, hD, bX, eF, bY, eG, hE, eH, bZ, eI, hF, hG, b0, eJ, h int32
	var eK, eL, hH, eM, k, eN, o, eO, eP, eQ, eR, aC, eS, eT, eU, eV int32
	var v, l, e, eW, eX, eY, hI, b1, hJ, aD, eZ, e0, hK, hL, hM, e1 int32
	var w, hN, e2, hO, e3, hP, hQ, x, e4, e5, e6, hR, hS, b2, b3, e7 int32
	var e8, e9, fa, aE, al, fb, fc, hT, hU, aW, fd, fe, ff, fg, fh, fi int32
	var fj, hV, hW, aX, fk, fl, fm, fn, aY, aF, fo, fp, C, D, fq, fr int32
	var fs, ft, fu, aZ, a0, a1, a2, a3, fv, a4, fw, fx, fy, fz, fA, fB int32
	var a5, a6, a7, a8, a9, ba, fC, fD, U, V, bb, aG, W, fE, fF, fG int32
	var fH, fI, fJ, fK, b4, bc, bd, be, fL, fM, X, Y, Z, fN, fO, E int32
	var s, bf, fP, fQ, bg, fR, fS, aH, bh, hX, hY, hZ, fT, h0, h1, h2 int32
	var bi, fU, fV, bj, fW, fX, fY, aI, aJ int32
	var h3 int64
	_, _, _, _, _ = gd, hw, hW, hZ, h2
	fZ = m.G0
	b = fZ - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	b5 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f0
	h3 = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h3
	if l3 == 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto e
	}
	if aK == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 38819
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 24961
	gb = m.G10
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aL+94797, b+16)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fW {
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fX
	if fX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	fY = m.G1
	Fn11687(m, fY+38789, 17, fY+1715)
	a = m.M
	aI = 0
	aJ = b
i:
	m.G0 = aJ + 128
	return aI
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi == 0 {
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fT + 38819
	h0 = m.G10
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, fT+95334, b+80)
	a = m.M
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh + 38819
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh + 24961
	hX = m.G10
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_Format(m, hY, bh+94797, b+48)
	a = m.M
	goto e
aP:
	aH = aa + 2
	goto f
aQ:
	aH = aa + 3
	goto f
j:
	co = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gf = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[239])))
	ac = Fn11681(m, gg, b+112, 1)
	a = m.M
	if ac != 0 {
		goto aR
	}
	cp = m.G1
	Fn11687(m, cp+38789, 19, cp+1715)
	a = m.M
	E = 0
	s = b
k:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if bf == 0 {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if bg == 0 {
		aI = E
		aJ = s
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fR {
		aI = E
		aJ = s
		goto i
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fS
	if fS != 0 {
		aI = E
		aJ = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = E
	aJ = s
	goto i
aS:
	if cd != -1 {
		goto aO
	}
	goto e
O:
	if l2 != 2 {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cm {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cm + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cn {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cn + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	goto j
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2&4 == 0 {
		goto aV
	}
	bm = l2 << 2
	b8 = l1 + bm
	bn = b + 112 + bm
	bo = 0
aW:
	bp = bo << 2
	bq = *(*int32)(unsafe.Add(a, uint32(l3+16+bp)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if b9 == 0 {
		goto aX
	}
	br = bn + 4
	ca = b9
	bs = b + 96 + bm
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if f3 == bq {
		goto aZ
	}
	cb = 4
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if cc != 0 {
		br = br + cb
		ca = cc
		bs = bs + cb
		goto aY
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cd = Fn11726(m, bq, b+112, bn, b+108)
	a = m.M
	if cd != 1 {
		goto aS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b8+bp)))
	ce = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ce + 1
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+f4<<2))) = bt
a1:
	cg = bo + 1
	if cg != aK {
		bo = cg
		goto aW
	}
a2:
	if 1 < l2 {
		goto j
	}
	ch = (2 - l2) & 3
	if ch == 0 {
		bx = l2
		goto a3
	}
	bv = l2
	bw = b + 96 + l2<<2
	ci = ch
a4:
	f6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if f6 == 0 {
		aH = bv
		goto f
	}
	cj = bv + 1
	ck = ci + -1
	if ck != 0 {
		bv = cj
		bw = bw + 4
		ci = ck
		goto a4
	}
	bx = cj
a3:
	if uint32(l2+1) < 3 {
		goto j
	}
	aa = bx
	ab = b + 96 + bx<<2
a5:
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f7 == 0 {
		aH = aa
		goto f
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if f8 != 0 {
		goto a6
	}
	aH = aa + 1
	goto f
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b7 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b7 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	goto P
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b6 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto Q
aV:
	f5 = Fn11727(m, l3, b+112, b+96, l2, aK)
	a = m.M
	if f5 < 0 {
		goto e
	}
	goto a2
aZ:
	bu = *(*int32)(unsafe.Add(a, uint32(b8+bp)))
	cf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu
	goto a1
a6:
	f9 = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if f9 == 0 {
		goto aP
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if ga == 0 {
		goto aQ
	}
	cl = aa + 4
	if cl != 2 {
		aa = cl
		ab = ab + 16
		goto a5
	}
	goto j
aR:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[238])))
	c = Fn11682(m, ac, gi)
	a = m.M
	if c != 0 {
		goto ba
	}
	aM = 0
	a5 = aM
	a6 = aM
	a7 = ac
	a8 = 19
	a9 = aM
	ba = aM
bb:
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		U = a5
		V = a6
		bb = a8
		aG = a9
		W = ba
		goto q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fD
	if fD != 0 {
		U = a5
		V = a6
		bb = a8
		aG = a9
		W = ba
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	U = a5
	V = a6
	bb = a8
	aG = a9
	W = ba
q:
	if U == 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto r
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if W == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	fK = m.G1
	Fn11687(m, fK+38789, bb, fK+1715)
	a = m.M
	b4 = 0
	if c == b4 {
		X = b4
		Y = b
		Z = aG
		goto u
	}
	bc = b4
	bd = b
	be = aG
bc:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		X = bc
		Y = bd
		Z = be
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		X = bc
		Y = bd
		Z = be
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = bc
	Y = bd
	Z = be
u:
	if Z == 0 {
		E = X
		s = Y
		goto k
	}
	fN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fN {
		E = X
		s = Y
		goto k
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fO
	if fO != 0 {
		E = X
		s = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	E = X
	s = Y
	goto k
ba:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
	if am == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ad = b + 116
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bA = gj
bd:
	F = *(*int32)(unsafe.Add(a, uint32(bA)))
	if F == 0 {
		goto be
	}
	gk = m.G5
	if F != gk {
		goto bf
	}
be:
	cs = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cs != 0 {
		bA = cs
		goto bd
	}
	bB = 0
	bD = bB
	ae = bB
	af = bB
bg:
	cv = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[240])))
	bE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[241])))
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bE, gn)
	a = m.M
	if an == 0 {
		goto bh
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		i = an
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	i = an
S:
	cz = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[240])))
	bF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[242])))
	gt = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bF, gt)
	a = m.M
	if ao == 0 {
		goto bi
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		t = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA + 1
	t = ao
T:
	gx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[243])))
	gy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cE == 0 {
		goto bj
	}
	gz = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, t, cD)
	a = m.M
	f = gz
bk:
	if f == 0 {
		aO = t
		goto U
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gB = m.G20
	if bG != gB {
		goto bl
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		G = d
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cH + 1
	G = d
W:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[244])))
	ap = m.Env.PyUnicode_Concat(m, gO, G)
	a = m.M
	if ap == 0 {
		aO = G
		goto U
	}
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	gP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gQ = m.G21
	if gP == gQ {
		goto bm
	}
	cO = -2147483646
	ag = 0
	aq = f
	cP = ad
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	ar = Fn11685(m, aq, cP, cO)
	a = m.M
	if ag == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto Y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	if ar == 0 {
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G21
	if gR == gS {
		goto bo
	}
	ah = 0
	as = i
	c0 = -2147483646
	c1 = ad
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	gT = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	p = Fn11685(m, as, c1, c0)
	a = m.M
	if ah == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	c6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ab:
	if p == 0 {
		goto y
	}
	c8 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[240])))
	bL = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[241])))
	gV = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bL, gV)
	a = m.M
	if at == 0 {
		goto bq
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		j = at
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c9 + 1
	j = at
ac:
	dj = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[240])))
	bN = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[245])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bN, g0)
	a = m.M
	if au == 0 {
		goto br
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		u = au
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dk + 1
	u = au
ad:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bs:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g4 = m.G20
	if bO != g4 {
		goto bt
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		H = d
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
	H = d
ae:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[246])))
	I = m.Env.PyUnicode_Concat(m, hh, H)
	a = m.M
	if I != 0 {
		goto bu
	}
	ak = c
	P = H
	Q = 34
	R = 0
z:
	eo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eo {
		goto af
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ep
	if ep != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	if P == 0 {
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eq {
		goto A
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = er
	if er != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	if R == 0 {
		n = Q
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < es {
		n = Q
		goto a
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = et
	if et != 0 {
		n = Q
		goto a
	}
	eu = Q
	ev = R
bv:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	n = eu
a:
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		S = n
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		S = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	S = n
l:
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ey {
		g = S
		r = p
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		g = S
		r = p
		goto b
	}
	eA = j
	eB = S
	eC = p
bw:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	g = eB
	r = eC
b:
	eD = *(*int32)(unsafe.Add(a, uint32(y)+88))
	hx = m.G15
	aB = 0
	if eD == aB {
		C = aB
		D = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	B = *(*int32)(unsafe.Add(a, uint32(hx)))
	if T == B {
		goto B
	}
	hy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(hy)+84))
	if eE&67108864 == 0 {
		goto bx
	}
	hz = Fn11730(m, T, B)
	a = m.M
	b0 = hz
ag:
	if b0 == 0 {
		C = aB
		D = g
		goto d
	}
B:
	eJ = m.G1
	Fn11687(m, eJ+38789, g, eJ+1715)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(y)+88))
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = eK
	if h != 0 {
		goto by
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)+92))
	hH = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM
	v = hH
	l = eK
	e = eM
g:
	if v == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	eY = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[240])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[247])))
	hJ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hI, b1, hJ)
	a = m.M
	if aD == 0 {
		goto bz
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		w = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eZ + 1
	w = aD
ah:
	hN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[248])))
	hO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if e3 == 0 {
		goto bA
	}
	hP = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, w, e2)
	a = m.M
	x = hP
bB:
	e4 = 41
	if x == 0 {
		aZ = h
		a0 = w
		a1 = l
		a2 = e4
		a3 = e
		goto ai
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e5 {
		goto aj
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e6
	if e6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	hR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hS = m.G21
	if hR == hS {
		goto bC
	}
	aE = x
	al = 0
	fb = -2147483646
	fc = ad
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hU
	aW = Fn11685(m, aE, fc, fb)
	a = m.M
	if al == 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fd {
		goto D
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fe
	if fe != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if aW == 0 {
		fr = h
		fs = l
		ft = e4
		fu = e
		goto bE
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	fj = m.Env.PyThreadState_Get(m)
	a = m.M
	if h == 0 {
		goto am
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if hV == e {
		goto am
	}
	hW = m.Env.PyException_SetTraceback(m, h, e)
	a = m.M
am:
	aX = *(*int32)(unsafe.Add(a, uint32(fj)+88))
	*(*int32)(unsafe.Add(a, uint32(fj)+88)) = h
	if aX == 0 {
		goto E
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fk {
		goto E
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fl
	if fl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if l == 0 {
		goto F
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fm {
		goto F
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fn
	if fn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	aY = 42
	aF = 0
	if e == aF {
		C = aF
		D = aY
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fo {
		C = aF
		D = aY
		goto d
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fp
	if fp != 0 {
		C = aF
		D = aY
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = aF
	D = aY
d:
	fq = 0
	fr = fq
	fs = C
	ft = D
	fu = fq
bE:
	aZ = fr
	a0 = 0
	a1 = fs
	a2 = ft
	a3 = fu
ai:
	fv = *(*int32)(unsafe.Add(a, uint32(y)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = bD
	if a4 == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if ae == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	if af == 0 {
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto I
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	if a1 == 0 {
		U = aZ
		V = a0
		bb = a2
		aG = r
		W = a3
		goto q
	}
	a5 = aZ
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = r
	ba = a3
	goto bb
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ct + 1
bF:
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cu {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cu + 1
bG:
	gl = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	bD = F
	ae = bC
	af = gl
	goto bg
y:
	g = 24
	r = 0
	goto b
bh:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bH
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cx, gq)
	a = m.M
	if gr == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cy = Fn11688(m, bE)
	a = m.M
	if cy == 0 {
		goto y
	}
	i = cy
	goto S
c:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if dg <= 1073741823 {
		goto bI
	}
	g = 26
	r = 0
	goto b
bi:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bJ
	}
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cB, gv)
	a = m.M
	if gw == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cC = Fn11688(m, bF)
	a = m.M
	if cC == 0 {
		goto c
	}
	t = cC
	goto T
bj:
	gA = m.Env.PyObject_GetAttr(m, t, cD)
	a = m.M
	f = gA
	goto bk
an:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
U:
	dc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	if f == 0 {
		goto c
	}
	goto an
bl:
	gC = m.G34
	if bG != gC {
		goto bK
	}
	gD = m.G34
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+44))
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aN = gF
ap:
	if aN == 0 {
		goto an
	}
	G = aN
	goto W
bK:
	gG = m.G33
	if bG == gG {
		gH = m.G33
		gI = *(*int32)(unsafe.Add(a, uint32(gH)+44))
		gJ = m.T0[gI].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aN = gJ
		goto ap
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[250])))
	gM = m.Env.PyObject_Format(m, d, gL)
	a = m.M
	aN = gM
	goto ap
bm:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cK {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cK + 1
bL:
	cL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cL + 1
bM:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto aq
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cO = 3
	ag = bI
	aq = bH
	cP = b + 112
	goto bn
bo:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cW {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cW + 1
bN:
	cX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto ar
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cZ
	if cZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	ah = bK
	as = bJ
	c0 = 3
	c1 = b + 112
	goto bp
bq:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto as
	}
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, da, gX)
	a = m.M
	if gY != 0 {
		goto bP
	}
	g = 29
	r = p
	goto b
as:
	db = Fn11688(m, bL)
	a = m.M
	if db != 0 {
		j = db
		goto ac
	}
	g = 29
	r = p
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bI:
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	bM = 0
	di = 26
	if dh == bM {
		eA = i
		eB = di
		eC = bM
		goto bw
	}
	g = di
	r = bM
	goto b
br:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto at
	}
	g1 = m.G15
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dl, g2)
	a = m.M
	if g3 != 0 {
		goto bQ
	}
	S = 30
	goto l
at:
	dm = Fn11688(m, bN)
	a = m.M
	if dm != 0 {
		u = dm
		goto ad
	}
	S = 30
	goto l
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bt:
	g5 = m.G34
	if bO != g5 {
		goto bR
	}
	g6 = m.G34
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aP = g8
au:
	if aP != 0 {
		H = aP
		goto ae
	}
	dp = 0
	ak = c
	P = dp
	Q = 34
	R = dp
	goto z
bR:
	g9 = m.G33
	if bO == g9 {
		ha = m.G33
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aP = hc
		goto au
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[250])))
	hf = m.Env.PyObject_Format(m, d, he)
	a = m.M
	aP = hf
	goto au
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = m.G21
	if hi != hj {
		goto bS
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ds {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ds + 1
bT:
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dt {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt + 1
bU:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto aw
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	hk = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[251])))
	if dw == 0 {
		goto bV
	}
	av = ai
	K = dw
	dy = 1
	dz = b + 112
	aw = J
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dA + 1
bX:
	L = m.Env.PyObject_Vectorcall(m, av, dz, dy, K)
	a = m.M
	if aw == 0 {
		goto J
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto J
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto ax
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto ay
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto az
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if L != 0 {
		goto bY
	}
	n = 33
	goto a
aA:
	en = 0
	ak = N
	P = en
	Q = 31
	R = en
	goto z
m:
	ak = aT
	P = aU
	Q = aV
	R = I
	goto z
bZ:
	Fn11729(m, y, ae, bD, af)
	a = m.M
	bc = ea
	bd = b
	be = p
	goto bc
b0:
	hs = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	ht = m.G1
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, ht+32630, b)
	a = m.M
	goto aA
b1:
	aT = c
	aU = 0
	aV = 33
	goto m
bV:
	bV = 33
	bW = 0
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		aT = ai
		aU = bW
		aV = bV
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		aT = ai
		aU = bW
		aV = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aT = ai
	aU = bW
	aV = bV
	goto m
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	hl = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[251])))
	if dx == bP {
		goto b1
	}
	av = c
	K = dx
	dy = -2147483648
	dz = ad
	aw = bP
	goto bW
bY:
	N = m.Env.PyObject_GetIter(m, L)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto b2
	}
	if 1073741823 < aQ {
		goto aB
	}
	dJ = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	dK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+112))
	if dL == 0 {
		goto b0
	}
	q = m.T0[dL].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if q != 0 {
		goto b3
	}
	Fn11728(m)
	a = m.M
	goto aA
b2:
	if aQ <= 1073741823 {
		goto b4
	}
	n = 32
	goto a
b3:
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto aC
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dO + 1
b5:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dP
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	z = m.Env.PyObject_VectorcallMethod(m, hn, b+112, int32(-2147483647), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto K
	}
	bQ = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		dS = bQ
		goto b6
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dR {
		goto K
	}
	dS = dR
b6:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	dU = 38
	if z == 0 {
		n = dU
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hp = m.G21
	if ho == hp {
		goto b7
	}
	A = 0
	O = z
	aR = -2147483648
	aS = ad
L:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	az = Fn11685(m, O, aS, aR)
	a = m.M
	if A == dZ {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d2 {
		goto aD
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d3
	if d3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	if az == 0 {
		n = dU
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hr = m.G21
	if hq == hr {
		goto b8
	}
	d8 = -2147483646
	aA = j
	aj = 0
	d9 = ad
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	ea = Fn11685(m, aA, d9, d8)
	a = m.M
	if aj == 0 {
		goto N
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ec
	if ec != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ed {
		goto aE
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ee
	if ee != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	if ea != 0 {
		goto bZ
	}
	g = 29
	r = p
	goto b
b7:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV + 1
ca:
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW + 1
cb:
	bR = 1
	bS = b + 112
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		A = ay
		O = ax
		aR = bR
		aS = bS
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		A = ay
		O = ax
		aR = bR
		aS = bS
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	A = ay
	O = ax
	aR = bR
	aS = bS
	goto L
b8:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d4 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d4 + 1
cc:
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d5 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d5 + 1
cd:
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d6 {
		goto aH
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d7
	if d7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	d8 = 3
	aA = bT
	aj = bU
	d9 = b + 112
	goto b9
b4:
	ej = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	ek = 32
	if ej == 0 {
		eu = ek
		ev = L
		goto bv
	}
	n = ek
	goto a
aI:
	aZ = h
	a0 = 0
	a1 = l
	a2 = 41
	a3 = e
	goto ai
bx:
	hA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+84))
	if -1 < hB {
		goto n
	}
	if -1 < eE {
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if hC&1073741824 == 0 {
		goto n
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if hD&64 == 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bX == 0 {
		goto ce
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eF < 1 {
		C = aB
		D = g
		goto d
	}
	bY = bX + 16
	eG = eF
cf:
	hE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hE == B {
		goto B
	}
	eH = eG + -1
	if eH == 0 {
		C = aB
		D = g
		goto d
	}
	bY = bY + 4
	eG = eH
	goto cf
n:
	hG = m.Env.PyErr_GivenExceptionMatches(m, T, B)
	a = m.M
	b0 = hG
	goto ag
ce:
	bZ = T
cg:
	if bZ == 0 {
		goto ch
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if eI != B {
		bZ = eI
		goto cg
	}
	goto B
ch:
	hF = m.G18
	b0 = base.B2i32(B == hF)
	goto ag
by:
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eN + 1
ci:
	o = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if o == 0 {
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eO {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eO + 1
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
cj:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ + 1
ck:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = h
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto aK
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	if o == 0 {
		v = aC
		l = k
		e = 0
		goto g
	}
cl:
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eU {
		v = aC
		l = k
		e = o
		goto g
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eV
	if eV != 0 {
		v = aC
		l = k
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = aC
	l = k
	e = o
	goto g
aK:
	if o != 0 {
		goto cl
	}
	v = aC
	l = k
	e = 0
	goto g
bz:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cm
	}
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, e0, hL)
	a = m.M
	if hM == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	e1 = Fn11688(m, b1)
	a = m.M
	if e1 == 0 {
		goto aI
	}
	w = e1
	goto ah
bA:
	hQ = m.Env.PyObject_GetAttr(m, w, e2)
	a = m.M
	x = hQ
	goto bB
bC:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < e7 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = e7 + 1
cn:
	e8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e8 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = e8 + 1
co:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	aE = b2
	al = b3
	fb = 3
	fc = b + 112
	goto bD
}
