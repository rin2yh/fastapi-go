//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p58"
	"unsafe"
)

func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hj, b, cr, hk, aO, cs, bl, ct, bm, cu, hl, hm, bn, cv, bo, cw int32
	var aP, hn, ho, hp, hq, hr, cx, bp, bq, cy, hs, cz, cA, br, ai, aj int32
	var ht, hu, hv, hw, cB, C, p, cC, hx, cD, hy, hz, hA, hB, hC, cE int32
	var cF, hD, cG, hE, bs, ak, hF, bt, I, hG, cH, bu, cI, bv, cJ, hH int32
	var J, K, L, cK, hI, bw, hJ, aq, cL, cM, hK, hL, hM, cN, q, hN int32
	var cO, hO, cP, hP, hQ, n, cQ, cR, cS, cT, cU, cV, hR, hS, hT, hU int32
	var i, cW, cX, cY, hV, cZ, hW, c0, hX, hY, al, hZ, c1, h0, c2, h1 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, h2, h3, h4, dd, de, h5 int32
	var aQ, bx, df, dg, h6, o, f, r, by, bz, bA, bB, dh, h7, di, h8 int32
	var h9, ia, dj, ib, ic, dk, id, dl, dm, dn, do, N, dp, dq, dr, ie int32
	var ig, bC, bD, ds, dt, ih, aR, aS, ar, bE, bF, d, du, dv, bG, bH int32
	var s, t, ii, ij, ik, il, im, bI, dw, in, dx, bJ, dy, io, dz, dA int32
	var ip, bK, iq, bL, dB, ir, bM, is, it, bN, dC, dD, bO, dE, iu, aT int32
	var dF, dG, dH, dI, g, iv, iw, dJ, bP, dK, bQ, dL, dM, dN, dO, ix int32
	var dP, am, dQ, dR, dS, j, dT, dU, iy, iz, dV, iA, bR, iB, as, dW int32
	var dX, iC, iD, iE, dY, bS, O, iF, dZ, iG, d0, iH, iI, D, P, d1 int32
	var d2, bT, iJ, iK, u, iL, iM, iN, iO, iP, bU, d3, d4, d5, iQ, iR int32
	var v, iS, iT, iU, iV, iW, bV, d6, d7, d8, d9, ea, eb, ec, iX, bW int32
	var iY, at, ed, ee, iZ, i0, i1, ef, bX, Q, i2, eg, i3, eh, i4, i5 int32
	var R, ei, ej, bY, i6, i7, w, i8, i9, ja, jb, jc, bZ, ek, el, b0 int32
	var em, en, eo, ep, eq, jd, b1, je, au, er, es, jf, jg, jh, et, x int32
	var ji, jj, aU, b2, eu, ev, ew, ex, ey, ez, an, eA, jk, jl, jm, S int32
	var eB, jn, aV, eC, eD, eE, eF, eG, eH, aW, eI, eJ, eK, eL, jo, b3 int32
	var jp, av, eM, eN, jq, jr, js, eO, y, jt, ju, b4, b5, eP, eQ, eR int32
	var eS, eT, T, eU, ao, jv, jw, aw, eV, jx, eW, eX, b6, eY, eZ, e0 int32
	var e1, aX, e2, e3, e4, e5, e6, e7, e8, e9, fa, c, U, jy, b7, V int32
	var jz, fb, b8, fc, b9, fd, jA, W, e, h, fe, jB, ca, jC, ax, ff int32
	var fg, jD, jE, jF, cb, X, jG, fh, jH, fi, jI, jJ, E, fj, fk, fl int32
	var jK, jL, z, jM, jN, jO, jP, jQ, cc, fm, fn, fo, fp, fq, fr, jR int32
	var cd, jS, ay, fs, ft, jT, jU, jV, fu, ce, fv, fw, jW, cf, jX, az int32
	var fx, fy, jY, jZ, j0, fz, A, j1, j2, aY, cg, fA, fB, fC, fD, fE int32
	var aA, fF, fG, j3, aZ, a0, fH, fI, fJ, fK, fL, fM, F, j4, j5, a1 int32
	var a2, fN, fO, fP, fQ, aB, ap, fR, fS, j6, fT, j7, Y, fU, a3, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, G, f4, f5, f6, f7, f8, f9, ga int32
	var Z, aa, a4, gb, gc, gd, a5, a6, ge, gf, aC, a7, gg, gh, gi, aD int32
	var j8, ab, H, j9, gj, ka, kb, kc, kd, ke, ch, gk, gl, ci, kf, gm int32
	var cj, gn, kg, kh, ck, ki, a8, gp, a9, gq, gr, gs, ba, gt, gu, gv int32
	var gw, gx, gy, bb, gz, gA, gB, gC, gD, gE, gF, gG, gH, B, gI, kj int32
	var k, l, ac, ad, ae, af, ag, gJ, gK, cl, cm, cn, co, cp, cq, gL int32
	var gM, aE, bc, gN, gO, gP, gQ, aF, bd, gR, gS, be, gT, gU, gV, gW int32
	var gX, gY, gZ, aG, aH, ah, aI, aJ, aK, bf, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, bg, ha, hb, bh, hc, hd, aL, bi, kk, kl, km, bj int32
	var he, hf, bk, hg, hh, hi, aM, aN int32
	var kn int64
	_, _, _ = hp, ia, km
	hj = m.G0
	b = hj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cr = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hk
	kn = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kn
	if l3 == 0 {
		goto Y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto i
	}
	if aO == 0 {
		goto Y
	}
	cs = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto Z
	case 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 15855
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 21920
	hn = m.G12
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, aP+104287, b+16)
	a = m.M
j:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk == 0 {
		goto t
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hg {
		goto t
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hh
	if hh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
t:
	hi = m.G1
	Fn1622(m, hi+15836, 397, hi+2331)
	a = m.M
	aM = b
	aN = 0
k:
	m.G0 = aM + 128
	return aN
i:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bj == 0 {
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < he {
		goto j
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hf
	if hf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 15855
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi + 21920
	kk = m.G12
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bi+104287, b+48)
	a = m.M
	goto i
bd:
	aL = ai + 2
	goto e
be:
	aL = ai + 3
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	hx = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cD {
		goto bf
	}
	hy = m.G5
	*(*int32)(unsafe.Add(a, uint32(hy))) = cD + 1
bf:
	hz = m.G9
	if C == hz {
		goto aa
	}
	hA = m.G10
	if C == hA {
		goto aa
	}
	hB = m.G5
	if C != hB {
		goto bg
	}
aa:
	hC = m.G9
	cG = base.B2i32(C == hC)
bh:
	hE = m.G5
	bs = 0
	if cG == bs {
		o = bs
		f = hE
		goto b
	}
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bt = hF
bi:
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	if I == 0 {
		goto bj
	}
	hG = m.G5
	if I != hG {
		goto bk
	}
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if cH != 0 {
		bt = cH
		goto bi
	}
	bu = 0
	J = bu
	K = bu
	L = bu
bl:
	cK = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[2])))
	bw = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[3])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hI, bw, hJ)
	a = m.M
	if aq == 0 {
		goto bm
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cL {
		q = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL + 1
	q = aq
ab:
	hN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[4])))
	hO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if cP == 0 {
		goto bn
	}
	hP = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, q, cO)
	a = m.M
	n = hP
bo:
	if n != 0 {
		goto bp
	}
	da = q
	db = 0
bq:
	Fn1608(m, da)
	a = m.M
	Fn1608(m, db)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dc
	h2 = m.G34
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = Fn1621(m, ak, h3)
	a = m.M
	if h4 != 0 {
		goto br
	}
	dd = dc
	de = 406
bs:
	Fn1624(m, ak, K, J, L)
	a = m.M
	h5 = m.G5
	by = 0
	bz = dd
	bA = h5
	bB = de
ac:
	cl = 0
	cm = by
	cn = bz
	co = bA
	cp = bB
ad:
	cq = 0
	gL = cl
	gM = cq
	aE = cq
	bc = b
	gN = cm
	gO = cn
	gP = co
	gQ = cp
	aF = cq
bt:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+120))
	if bd == 0 {
		goto u
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gR {
		goto u
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gS
	if gS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	be = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	if be == 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gT {
		goto v
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gU
	if gU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
v:
	if aE == 0 {
		goto w
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gV {
		goto w
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gW
	if gW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gX {
		goto x
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gY
	if gY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	gZ = m.G1
	Fn1622(m, gZ+15836, gQ, gZ+2331)
	a = m.M
	aG = gL
	aH = gM
	ah = bc
	aI = gN
	aJ = 0
	aK = gO
	bf = gP
bu:
	g0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g0 {
		goto ae
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g1
	if g1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	if aK == 0 {
		goto y
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < g2 {
		goto y
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = g3
	if g3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	if aI == 0 {
		goto z
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g4 {
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g5
	if g5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		goto A
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	if aH == 0 {
		goto B
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g8 {
		goto B
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g9
	if g9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if bg == 0 {
		goto C
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ha {
		goto C
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hb
	if hb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	if bh == 0 {
		aM = ah
		aN = aJ
		goto k
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		aM = ah
		aN = aJ
		goto k
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		aM = ah
		aN = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aM = ah
	aN = aJ
	goto k
af:
	cx = (2 - l2) & 3
	if cx == 0 {
		br = l2
		goto bv
	}
	bp = l2
	bq = b + 72 + l2<<2
	cy = cx
bw:
	hs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hs == 0 {
		aL = bp
		goto e
	}
	cz = bp + 1
	cA = cy + -1
	if cA != 0 {
		bp = cz
		bq = bq + 4
		cy = cA
		goto bw
	}
	br = cz
bv:
	if uint32(l2+1) < 3 {
		goto l
	}
	ai = br
	aj = b + 72 + br<<2
bx:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ht == 0 {
		aL = ai
		goto e
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if hu != 0 {
		goto by
	}
	aL = ai + 1
	goto e
ba:
	hq = m.G1
	hr = Fn1721(m, l3, cs, b+80, b+72, l2, aO, hq+15855)
	a = m.M
	if hr < 0 {
		goto i
	}
	goto af
Y:
	if l2 != 2 {
		goto bc
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cv {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cv + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cw + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	goto l
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cu + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	hl = m.G1
	hm = Fn1721(m, l3, cs, b+80, b+72, l2, aO, hl+15855)
	a = m.M
	if hm < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto af
bb:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ct {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ct + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto Z
by:
	hv = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if hv == 0 {
		goto bd
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if hw == 0 {
		goto be
	}
	cB = ai + 4
	if cB != 2 {
		ai = cB
		aj = aj + 16
		goto bx
	}
	goto l
bD:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	h7 = m.G5
	if p != h7 {
		goto bE
	}
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = di + 16426
	h8 = m.G4
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, di+104538, b)
	a = m.M
	dq = dh
bF:
	cl = dq
	cm = r
	cn = o
	co = f
	cp = 414
	goto ad
bg:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	hD = m.G5
	if cE <= cF {
		cG = cF
		goto bh
	}
	by = 0
	bz = cE
	bA = hD
	bB = 404
	goto ac
b:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto bD
	}
	by = bs
	bz = o
	bA = f
	bB = 413
	goto ac
bk:
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cI + 1
bG:
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
bH:
	hH = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	K = bv
	L = hH
	goto bl
br:
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = bx
	if aQ == bx {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
D:
	Fn1624(m, ak, K, J, L)
	a = m.M
	h6 = m.G5
	o = bx
	f = h6
	goto b
ag:
	da = 0
	db = c9
	goto bq
ah:
	c9 = 0
	goto ag
bm:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bI
	}
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, cM, hL)
	a = m.M
	if hM == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cN = Fn1634(m, bw)
	a = m.M
	if cN == 0 {
		goto ah
	}
	q = cN
	goto ab
bn:
	hQ = m.Env.PyObject_GetAttr(m, q, cO)
	a = m.M
	n = hQ
	goto bo
bp:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+56))
	if cU == 0 {
		goto aj
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if cV == 0 {
		goto aj
	}
	hR = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, n, C)
	a = m.M
	i = hR
ak:
	if i == 0 {
		c9 = n
		goto ag
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	hV = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[5])))
	hW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if c0 == cY {
		goto bJ
	}
	hX = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, i, cZ)
	a = m.M
	al = hX
bK:
	if al != 0 {
		goto bL
	}
	dd = i
	de = 411
	goto bs
aj:
	if cT == 0 {
		goto bM
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	if hS != 0 {
		hT = Fn1639(m, n, C)
		a = m.M
		i = hT
		goto ak
	}
bM:
	hU = Fn1640(m, n, C)
	a = m.M
	i = hU
	goto ak
bJ:
	hY = m.Env.PyObject_GetAttr(m, i, cZ)
	a = m.M
	al = hY
	goto bK
bL:
	hZ = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < c1 {
		goto am
	}
	h0 = m.G5
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = c2
	if c2 != 0 {
		goto am
	}
	h1 = m.G5
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
am:
	if K == 0 {
		goto E
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto E
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto F
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if L == 0 {
		o = i
		f = al
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		o = i
		f = al
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c8
	if c8 != 0 {
		o = i
		f = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = i
	f = al
	goto b
an:
	bG = b + 80 | 4
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	s = bH
	t = bH
bN:
	if dv == 0 {
		goto bO
	}
	ii = m.Env.PyDict_Size(m, d)
	a = m.M
	if du == ii {
		goto bP
	}
	ij = m.G1
	ik = m.G6
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+39568)
	a = m.M
	aT = -1
G:
	dF = 0
	switch aT + 1 {
	case 0:
		ac = t
		ad = s
		ae = dF
		af = 414
		ag = dF
		goto c
	case 1:
		goto H
	default:
	}
ao:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dS
	j = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == dS {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dT {
		goto J
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dU
	if dU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	iy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+87)))
	if iz&16 != 0 {
		goto bQ
	}
	c = j
f:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(U)+92))
	b7 = jy
bR:
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	if V == 0 {
		goto bS
	}
	jz = m.G5
	if V != jz {
		goto bT
	}
bS:
	fb = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if fb != 0 {
		b7 = fb
		goto bR
	}
	b8 = 0
	W = b8
	e = b8
	h = b8
bU:
	fe = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[2])))
	ca = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	jC = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jB, ca, jC)
	a = m.M
	if ax == 0 {
		goto bV
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ff {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ff + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	X = ax
bX:
	jG = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[6])))
	jH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if fi == 0 {
		goto bY
	}
	jI = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, X, fh)
	a = m.M
	E = jI
bZ:
	fj = 421
	if E != 0 {
		goto b0
	}
	Z = 0
	aa = fj
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto K
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gb {
		goto K
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gc
	if gc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
K:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gd
	if Z == gd {
		aC = aa
		goto m
	}
	a5 = Z
	a6 = aa
b1:
	ge = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ge {
		aC = a6
		goto m
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gf
	if gf != 0 {
		aC = a6
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aC = a6
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto L
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gg {
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gh
	if gh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
L:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gi
	aD = *(*int32)(unsafe.Add(a, uint32(U)+88))
	j8 = m.G13
	if aD == gi {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	H = *(*int32)(unsafe.Add(a, uint32(j8)))
	if ab != H {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = 0
	a9 = aD
b3:
	gq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gq {
		goto M
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gr
	if gr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
M:
	gs = *(*int32)(unsafe.Add(a, uint32(U)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = W
	if ba == 0 {
		goto N
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gt {
		goto N
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gu
	if gu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if h != 0 {
		goto b4
	}
	B = c
d:
	gI = 0
	kj = m.Env.PyDict_SetItem(m, r, am, B)
	a = m.M
	if gI <= kj {
		s = B
		t = am
		goto bN
	}
	ac = am
	ad = B
	ae = gI
	af = 428
	ag = 0
c:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		goto ap
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
	if gK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	gL = ac
	gM = ad
	aE = ae
	bc = b
	gN = r
	gO = o
	gP = f
	gQ = af
	aF = ag
	goto bt
aq:
	d = N
	du = do
	dv = 0
	goto an
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	if ar != 0 {
		d = ar
		du = bE
		dv = bF
		goto an
	}
	cl = 0
	cm = r
	cn = o
	co = f
	cp = 414
	goto ad
o:
	ar = aR
	bE = 0
	bF = aS
	goto P
b5:
	ih = m.Env.PyObject_GetIter(m, p)
	a = m.M
	aR = ih
	aS = 0
	goto o
b6:
	dr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ie = m.G31
	if dr == ie {
		goto aq
	}
	ig = m.G32
	if dr == ig {
		goto aq
	}
	bC = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bD = 0
	ds = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ds {
		aR = bC
		aS = bD
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dt
	if dt != 0 {
		aR = bC
		aS = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aR = bC
	aS = bD
	goto o
bE:
	dj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ib = m.G11
	ic = m.G1
	if dj == ib {
		goto b7
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[7])))
	id = m.G33
	if dj != id {
		goto b8
	}
b7:
	dl = m.Env.PyDict_Size(m, p)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		ar = p
		bE = dl
		bF = 1
		goto P
	}
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dm + dn
	ar = p
	bE = dl
	bF = dn
	goto P
b8:
	if dk == 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	do = 0
	N = m.Env.PyObject_VectorcallMethod(m, dk, b+80, int32(-2147483647), do)
	a = m.M
	if N != 0 {
		goto b6
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = dp
	goto bF
a:
	ac = am
	ad = j
	ae = k
	af = l
	ag = 0
	goto c
p:
	k = 0
	l = P
	goto a
ar:
	k = 0
	l = 417
	goto a
as:
	k = b0
	l = 419
	goto a
q:
	ac = am
	ad = c
	ae = gD
	af = aC
	ag = 0
	goto c
r:
	iv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+87)))
	if iw&4 == 0 {
		goto b9
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dJ != 2 {
		goto ca
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dK + 1
cb:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dL {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dL + 1
cc:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto at
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bP
	goto ao
H:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dI + 1
cd:
	aG = t
	aH = s
	ah = b
	aI = r
	aJ = r
	aK = o
	bf = f
	goto bu
bO:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ip = m.G31
	if dA != ip {
		goto ce
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iq <= bK {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bK + 1
	bL = *(*int32)(unsafe.Add(a, uint32(d+16+bK<<2)))
	dB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if dB < 1073741824 {
		dD = dB
		bO = bL
		goto av
	}
	g = bL
	goto r
bP:
	im = m.Env.PyDict_Next(m, d, b+116, b+80, b+124)
	a = m.M
	if im == 0 {
		aT = 0
		goto G
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dw {
		dx = bI
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dw + 1
	in = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dx = in
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dy {
		dz = bJ
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dy + 1
	io = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dz = io
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dz
	aT = 1
	goto G
ch:
	dE = m.Env.PyIter_Next(m, d)
	a = m.M
	if dE != 0 {
		g = dE
		goto r
	}
	iu = Fn1758(m)
	a = m.M
	aT = iu
	goto G
av:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dD + 1
	g = bO
	goto r
ce:
	ir = m.G32
	if dA != ir {
		goto ch
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	is = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if is <= bM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM + 1
	it = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(it+bM<<2)))
	dC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741824 <= dC {
		g = bN
		goto r
	}
	dD = dC
	bO = bN
	goto av
b9:
	ix = Fn1760(m, g, b+120, b+112)
	a = m.M
	if ix == 0 {
		goto ao
	}
	dP = 0
	ac = t
	ad = s
	ae = dP
	af = 414
	ag = dP
	goto c
ca:
	dO = 0
	if dJ < dO {
		goto ci
	}
	Fn1759(m, g)
	a = m.M
ci:
	ac = t
	ad = s
	ae = dO
	af = 414
	ag = 0
	goto c
bQ:
	dV = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[2])))
	bR = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[3])))
	iB = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bR, iB)
	a = m.M
	if as == 0 {
		goto cj
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dW + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	O = as
cl:
	iF = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[6])))
	iG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if d0 == 0 {
		goto cm
	}
	iH = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, O, dZ)
	a = m.M
	D = iH
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	P = 416
	if D == 0 {
		goto p
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bT
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[8])))
	u = m.Env.PyObject_RichCompare(m, iK, D, int32(4))
	a = m.M
	if u == bT {
		k = bT
		l = P
		goto a
	}
	iL = m.G9
	if u == iL {
		goto ax
	}
	iM = m.G10
	if u == iM {
		goto ax
	}
	iN = m.G5
	if u != iN {
		goto co
	}
ax:
	iO = m.G9
	bU = base.B2i32(u == iO)
cp:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	d5 = 0
	if bU < d5 {
		k = d5
		l = P
		goto a
	}
	if bU != 0 {
		goto cq
	}
	d9 = 0
cr:
	ea = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	if d9 != 0 {
		goto cs
	}
	ec = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[2])))
	bW = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[3])))
	iY = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iX, bW, iY)
	a = m.M
	if at == 0 {
		goto ct
	}
	ed = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ed {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ed + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	Q = at
cv:
	i2 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[6])))
	i3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if eh == 0 {
		goto cw
	}
	i4 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, Q, eg)
	a = m.M
	R = i4
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	if R == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[9])))
	w = m.Env.PyObject_RichCompare(m, R, i7, int32(5))
	a = m.M
	if w == bY {
		k = bY
		l = P
		goto a
	}
	i8 = m.G9
	if w == i8 {
		goto aB
	}
	i9 = m.G10
	if w == i9 {
		goto aB
	}
	ja = m.G5
	if w != ja {
		goto cy
	}
aB:
	jb = m.G9
	bZ = base.B2i32(w == jb)
cz:
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	b0 = 0
	if bZ < b0 {
		k = b0
		l = P
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aD:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eo
	if bZ == eo {
		goto cA
	}
cs:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[2])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[10])))
	je = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jd, b1, je)
	a = m.M
	if au == ep {
		goto cB
	}
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		x = au
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = er + 1
	x = au
aE:
	ji = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jj = m.G21
	if ji == jj {
		goto cC
	}
	ey = 0
	ez = -2147483647
	an = x
	eA = bG
cD:
	jk = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jk
	jl = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	jm = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[11])))
	if S == 0 {
		eI = an
		goto cE
	}
	eB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eB + 1
cF:
	jn = m.Env.PyObject_Vectorcall(m, an, eA, ez, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jn
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto aF
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eF
	if eF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW != 0 {
		goto cG
	}
	eI = 0
cE:
	e5 = eI
	e6 = 417
	e7 = 0
cH:
	ac = am
	ad = j
	ae = e5
	af = e6
	ag = e7
	goto c
cj:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aH
	}
	iC = m.G16
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, dX, iD)
	a = m.M
	if iE != 0 {
		goto cI
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dY
	k = dY
	l = 416
	goto a
aH:
	bS = Fn1634(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	if bS != 0 {
		O = bS
		goto cl
	}
	k = 0
	l = 416
	goto a
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cm:
	iI = m.Env.PyObject_GetAttr(m, O, dZ)
	a = m.M
	D = iI
	goto cn
co:
	iP = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bU = iP
	goto cp
cq:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[12])))
	v = m.Env.PyObject_RichCompare(m, D, iR, int32(5))
	a = m.M
	if v == 0 {
		goto p
	}
	iS = m.G9
	if v == iS {
		goto aI
	}
	iT = m.G10
	if v == iT {
		goto aI
	}
	iU = m.G5
	if v != iU {
		goto cJ
	}
aI:
	iV = m.G9
	bV = base.B2i32(v == iV)
cK:
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	d8 = 0
	if bV < d8 {
		k = d8
		l = P
		goto a
	}
	d9 = bV
	goto cr
cJ:
	iW = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bV = iW
	goto cK
aK:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = fa
	goto f
cL:
	e8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e8 {
		c = aX
		goto f
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e9
	if e9 != 0 {
		c = aX
		goto f
	}
	fa = aX
	goto aK
cA:
	eL = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[2])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[10])))
	jp = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jo, b3, jp)
	a = m.M
	if av == 0 {
		goto cM
	}
	eM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eM {
		y = av
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eM + 1
	y = av
aL:
	jt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ju = m.G21
	if jt == ju {
		goto cN
	}
	eT = -2147483647
	T = 0
	eU = b + 84
	ao = y
cO:
	jv = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	jw = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if aw == 0 {
		e3 = T
		e4 = ao
		goto cP
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eV {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eV + 1
cQ:
	jx = m.Env.PyObject_Vectorcall(m, ao, eU, eT, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jx
	if T == 0 {
		goto R
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto R
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e0 {
		goto aN
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e1
	if e1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aN:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX != 0 {
		goto cL
	}
	e2 = 0
	e3 = e2
	e4 = e2
cP:
	e5 = e3
	e6 = 419
	e7 = e4
	goto cH
ct:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aO
	}
	iZ = m.G16
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, ee, i0)
	a = m.M
	if i1 != 0 {
		goto cR
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ef
	k = ef
	l = P
	goto a
aO:
	bX = Fn1634(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	if bX == 0 {
		goto p
	}
	Q = bX
	goto cv
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cw:
	i5 = m.Env.PyObject_GetAttr(m, Q, eg)
	a = m.M
	R = i5
	goto cx
cy:
	jc = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bZ = jc
	goto cz
cB:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cS
	}
	jf = m.G16
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, es, jg)
	a = m.M
	if jh == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	et = Fn1634(m, b1)
	a = m.M
	if et == 0 {
		goto ar
	}
	x = et
	goto aE
cC:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eu {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu + 1
cT:
	ev = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ev {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ev + 1
cU:
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ew {
		goto aP
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ex
	if ex != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	ey = aU
	ez = 2
	an = b2
	eA = b + 80
	goto cD
cG:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		c = aW
		goto f
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		fa = aW
		goto aK
	}
	c = aW
	goto f
cM:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto cV
	}
	jq = m.G16
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eN, jr)
	a = m.M
	if js == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eO = Fn1634(m, b3)
	a = m.M
	if eO == 0 {
		goto as
	}
	y = eO
	goto aL
cN:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eP {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eP + 1
cW:
	eQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eQ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eQ + 1
cX:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto aQ
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aQ:
	eT = 2
	T = b5
	eU = b + 80
	ao = b4
	goto cO
bT:
	fc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fc {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fc + 1
cY:
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fd {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fd + 1
cZ:
	jA = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	e = b9
	h = jA
	goto bU
aR:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = gH
	goto d
aS:
	Z = ga
	aa = 422
	goto g
h:
	if e == 0 {
		goto S
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f4 {
		goto S
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f5
	if f5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if W == 0 {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f6 {
		goto T
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f7
	if f7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	if h == 0 {
		B = G
		goto d
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f8 {
		B = G
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f9
	if f9 == 0 {
		gH = G
		goto aR
	}
	B = G
	goto d
aT:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = f3
	goto h
aU:
	j4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j5 = m.G21
	if j4 == j5 {
		goto c0
	}
	aB = F
	ap = 0
	fR = -2147483645
	fS = bG
c1:
	j6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	fT = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j7
	Y = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[15])))
	if Y == 0 {
		goto c2
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fU + 1
c3:
	a3 = m.Env.PyObject_Vectorcall(m, aB, fS, fR, Y)
	a = m.M
	if ap == 0 {
		goto U
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fV {
		goto U
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fW
	if fW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fX {
		goto aV
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fY
	if fY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aV:
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fZ {
		goto aW
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f0
	if f0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if a3 != 0 {
		goto c4
	}
c2:
	ga = 0
	goto aS
aX:
	Z = 0
	aa = 424
	goto g
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	aC = 421
	goto m
bV:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto c5
	}
	jD = m.G16
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, fg, jE)
	a = m.M
	if jF == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	cb = Fn1634(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	if cb == 0 {
		goto aY
	}
	X = cb
	goto bX
bY:
	jJ = m.Env.PyObject_GetAttr(m, X, fh)
	a = m.M
	E = jJ
	goto bZ
b0:
	fk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fk {
		goto aZ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fl
	if fl != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[16])))
	z = m.Env.PyObject_RichCompare(m, E, jL, int32(5))
	a = m.M
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
		a5 = E
		a6 = 421
		goto b1
	}
	jM = m.G9
	if z == jM {
		goto a0
	}
	jN = m.G10
	if z == jN {
		goto a0
	}
	jO = m.G5
	if z != jO {
		goto c6
	}
a0:
	jP = m.G9
	cc = base.B2i32(z == jP)
c7:
	fm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fm {
		goto a1
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fn
	if fn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	if cc < 0 {
		Z = E
		aa = fj
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fo {
		goto a2
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fp
	if fp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	if cc == 0 {
		goto c8
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[2])))
	cd = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[17])))
	jS = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cd, jS)
	a = m.M
	if ay == fq {
		goto c9
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fs {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fs + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	F = ay
	goto aU
c6:
	jQ = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cc = jQ
	goto c7
c8:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	fw = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[2])))
	cf = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[17])))
	jX = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jW, cf, jX)
	a = m.M
	if az == fv {
		goto db
	}
	fx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fx {
		A = az
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fx + 1
	A = az
a3:
	j1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j2 = m.G21
	if j1 == j2 {
		goto dc
	}
	fE = 0
	aA = A
	fF = bG
	fG = -2147483645
dd:
	j3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fE
	aZ = Fn1628(m, aA, fF, fG)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == 0 {
		goto V
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fH {
		goto V
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fI
	if fI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fJ {
		goto a4
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fK
	if fK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a4:
	if aZ != 0 {
		goto de
	}
	Z = 0
	aa = 424
	goto g
c9:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto a5
	}
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ft, jU)
	a = m.M
	if jV != 0 {
		goto df
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	ga = fu
	goto aS
a5:
	ce = Fn1634(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ce
	if ce != 0 {
		F = ce
		goto aU
	}
	Z = 0
	aa = 422
	goto g
df:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
db:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto dg
	}
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fy, jZ)
	a = m.M
	if j0 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	fz = Fn1634(m, cf)
	a = m.M
	if fz == 0 {
		goto aX
	}
	A = fz
	goto a3
dc:
	aY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	cg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fA {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fA + 1
dh:
	fB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fB {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fB + 1
di:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fC {
		goto a6
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fD
	if fD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a6:
	fE = aY
	aA = cg
	fF = b + 80
	fG = 4
	goto dd
de:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		G = aZ
		goto h
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		G = aZ
		goto h
	}
	f3 = aZ
	goto aT
c0:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fN + 1
dj:
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		goto a7
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a7:
	aB = a2
	ap = a1
	fR = 4
	fS = b + 80
	goto c1
c4:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		G = a3
		goto h
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f2
	if f2 != 0 {
		G = a3
		goto h
	}
	f3 = a3
	goto aT
dl:
	gG = gx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gG
	if gG != 0 {
		B = c
		goto d
	}
	gH = c
	goto aR
n:
	gy = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = W
	if bb == 0 {
		goto W
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto W
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	if e == 0 {
		goto X
	}
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	gD = 0
	if h == gD {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto q
b2:
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(j9)+84))
	if gj&67108864 == 0 {
		goto dm
	}
	ka = Fn1632(m, ab, H)
	a = m.M
	ck = ka
a8:
	if ck == 0 {
		goto n
	}
	ki = *(*int32)(unsafe.Add(a, uint32(U)+88))
	a8 = ki
a9:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = gp
	if a8 == gp {
		goto M
	}
	a9 = a8
	goto b3
dm:
	kb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if -1 < kc {
		goto s
	}
	if -1 < gj {
		goto s
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if kd&1073741824 == 0 {
		goto s
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if ke&64 == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if ch == 0 {
		goto dn
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if gk < 1 {
		goto n
	}
	gl = gk
	ci = ch + 16
do:
	kf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if kf == H {
		a8 = aD
		goto a9
	}
	gm = gl + -1
	if gm == 0 {
		goto n
	}
	gl = gm
	ci = ci + 4
	goto do
s:
	kh = m.Env.PyErr_GivenExceptionMatches(m, ab, H)
	a = m.M
	ck = kh
	goto a8
dn:
	cj = ab
dp:
	if cj == 0 {
		goto dq
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if gn != H {
		cj = gn
		goto dp
	}
	a8 = aD
	goto a9
dq:
	kg = m.G18
	ck = base.B2i32(H == kg)
	goto a8
b4:
	gx = *(*int32)(unsafe.Add(a, uint32(h)))
	if gx <= 1073741823 {
		goto dl
	}
	B = c
	goto d
}
func Fn3842(m *base.Module, l0 int32) int32 {
	a := m.M
	var f3, k, f4, by, f5, f6, f7, bz, bA, aD, aO, bB, bC, bD, bE, bF int32
	var bG, aP, f8, f9, ga, gb, aQ, bH, aR, bI, gc, bJ, aS, gd, bK, ge int32
	var bL, bM, bN, bO, bP, bQ, bR, aT, q, ac, bS, bT, aU, gf, gg, U int32
	var aE, L, gh, gi, bU, bV, gj, bW, bX, aV, ad, gk, gl, aW, aF, aX int32
	var aY, aG, aH, aZ, a0, aI, a1, gm, gn, bY, bZ, aJ, gp, aK, b0, b1 int32
	var gq, b2, b3, a2, aL, b4, b5, b6, a3, a4, b7, b8, b9, ca, cb, a5 int32
	var cc, gr, gs, gt, cd, r, gu, ce, t, gv, cf, gw, cg, gx, ch, gy int32
	var ci, gz, cj, gA, ck, gB, cl, gC, cm, gD, cn, ae, co, cp, cq, cr int32
	var gE, gF, cs, gG, gH, gI, ct, gJ, af, ag, cu, cv, cw, cx, cy, gK int32
	var cz, gL, gM, gN, gO, a6, gP, gQ, gR, gS, a7, gT, gU, cA, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, a8, g3, g4, g5, cB, V, W, cC, cD, g6 int32
	var g7, g8, cE, cF, aM, g9, ha, X, cG, hb, hc, hd, cH, cI, cJ, he int32
	var hf, N, cK, hg, cL, Y, cM, hh, hi, hj, cN, cO, cP, cQ, cR, hk int32
	var hl, O, cS, hm, cT, Z, cU, hn, ho, hp, cV, cW, cX, cY, ah, hq int32
	var hr, hs, ht, w, hu, hv, a9, cZ, ba, c0, hw, hx, hy, c1, c2, c3 int32
	var hz, hA, b, s, j, c4, c5, hB, hC, hD, c6, c7, hE, hF, hG, c8 int32
	var hH, c9, hI, da, db, hJ, hK, hL, dc, dd, hM, hN, hO, de, df, hP int32
	var hQ, hR, dg, dh, hS, hT, hU, di, dj, hV, hW, hX, dk, dl, hY, hZ int32
	var h0, h1, h2, h3, dm, h4, h5, dn, do, dp, dq, p, i, dr, ds, h6 int32
	var h7, h8, dt, du, h9, ia, ib, dv, dw, ic, id, ie, dx, dy, ig, ih int32
	var ii, dz, dA, ij, ik, il, dB, dC, im, in, io, dD, dE, ip, iq, ir int32
	var dF, dG, is, it, iu, dH, dI, iv, iw, ix, dJ, dK, iy, iz, iA, dL int32
	var dM, iB, iC, iD, dN, dO, iE, iF, iG, dP, iH, iI, iJ, iK, bb, ai int32
	var iL, iM, iN, iO, u, iP, aj, iQ, iR, iS, dQ, iT, iU, dR, dS, dT int32
	var dU, dV, bc, ak, iV, iW, iX, iY, x, iZ, i0, i1, i2, dW, i3, i4 int32
	var dX, dY, dZ, d0, d1, bd, al, i5, i6, i7, i8, y, i9, ja, jb, jc int32
	var d2, jd, je, d3, d4, d5, d6, d7, be, am, jf, jg, jh, ji, z, jj int32
	var jk, jl, jm, d8, jn, jo, d9, ea, eb, ec, ed, bf, an, jp, jq, jr int32
	var js, v, jt, ju, bg, ee, jv, jw, jx, ef, jy, jz, eg, eh, ei, ej int32
	var ek, bh, ao, jA, jB, jC, jD, A, jE, jF, jG, jH, el, jI, jJ, em int32
	var en, eo, ep, eq, bi, ap, jK, jL, jM, jN, B, jO, jP, jQ, jR, er int32
	var jS, jT, es, et, eu, ev, ew, bj, aq, jU, jV, jW, jX, C, jY, jZ int32
	var j0, j1, ex, j2, j3, ey, ez, eA, eB, eC, bk, ar, j4, j5, j6, j7 int32
	var D, j8, j9, ka, kb, eD, kc, kd, eE, eF, eG, eH, eI, bl, as, ke int32
	var kf, kg, kh, E, ki, kj, kk, kl, eJ, km, kn, eK, eL, eM, eN, eO int32
	var bm, at, ko, kp, kq, kr, F, ks, kt, ku, kv, eP, kw, kx, eQ, eR int32
	var eS, eT, eU, bn, au, ky, kz, kA, kB, G, kC, kD, kE, kF, eV, kG int32
	var kH, eW, eX, eY, eZ, e0, bo, av, kI, kJ, kK, kL, H, kM, kN, kO int32
	var kP, e1, kQ, kR, e2, e3, e4, e5, e6, bp, aw, kS, kT, kU, kV, I int32
	var kW, kX, kY, kZ, e7, k0, k1, e8, e9, fa, fb, fc, bq, ax, k2, k3 int32
	var k4, k5, J, k6, k7, k8, k9, fd, la, lb, fe, ff, fg, fh, fi, fj int32
	var lc, ld, P, le, fk, fl, lf, lg, lh, fm, fn, fo, fp, fq, ay, li int32
	var lj, lk, ll, Q, lm, fr, ln, lo, lp, fs, ft, fu, lq, lr, az, aa int32
	var fv, fw, br, fx, ls, lt, lu, fy, fz, lv, lw, K, lx, fA, ly, fB int32
	var lz, lA, R, fC, fD, fE, fF, lB, lC, lD, fG, fH, ab, fI, fJ, lE int32
	var lF, lG, fK, fL, bs, bt, l, n, o, d, c, e, f, fM, fN, aA int32
	var aB, aC, fO, fP, S, T, fQ, fR, fS, lH, lI, lJ, bu, bv, fT, fU int32
	var fV, fW, fX, g, h, lK, fY, lL, lM, bw, fZ, aN, lN, f0, f1, lO int32
	var lP, lQ, lR, lS, lT, f2, bx int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gc, hu, iP, iZ, i9, jj, jt, jE, jO, jY, j8, ki, ks, kC, kM, kW
	_, _, _ = k6, le, lm
	f3 = m.G0
	k = f3 - 256
	m.G0 = k
	f4 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[18])))
	if by == 0 {
		goto Y
	}
	if by != l0 {
		goto Z
	}
	bx = 0
j:
	m.G0 = k + 256
	return bx
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bz {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bz + 1
aa:
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18]))) = l0
	aD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19]))) = aD
	aO = 0
	if aD != 0 {
		goto ab
	}
	g = aO
	h = 1
b:
	lK = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[18])))
	if fY == 0 {
		goto ac
	}
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[19])))
	if g^1|base.B2i32(lM == 0) != 0 {
		aN = fY
		goto ad
	}
	bw = m.G1
	Fn3858(m, bw+69004, h, bw+2595)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[18])))
	if fZ == 0 {
		goto e
	}
	aN = fZ
ad:
	lN = m.G1
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[18]))) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f0 {
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f1
	if f1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
e:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[18])))
	if lT != 0 {
		goto ae
	}
	f2 = -1
af:
	bx = f2
	goto j
Z:
	f5 = m.G1
	f6 = m.G6
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+103956)
	a = m.M
	bx = -1
	goto j
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bB + 1
ag:
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20]))) = bD
	if bD == 0 {
		g = aO
		h = 1
		goto b
	}
	bE = m.G1
	bF = m.Env.PyImport_AddModuleRef(m, bE+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[21]))) = bF
	if bF == 0 {
		g = aO
		h = 1
		goto b
	}
	bG = 0
	aP = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[18])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	ga = m.Env.PyObject_SetAttrString(m, f8, aP+84169, f9)
	a = m.M
	if !(bG <= ga) {
		g = bG
		h = 1
		goto b
	}
	gb = m.G7
	aQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if aQ&-65536 == 51314688 {
		goto ah
	}
	bH = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aQ)>>(uint(bH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aR + 69009
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aR + 46433
	bI = k + 48
	gc = m.Env.PyOS_snprintf(m, bI, int32(200), aR+68343, k+bH)
	a = m.M
	bJ = 1
	aS = 0
	gd = m.Env.PyErr_WarnEx(m, aS, bI, bJ)
	a = m.M
	if gd < aS {
		g = aS
		h = bJ
		goto b
	}
ah:
	bK = 0
	ge = m.G1
	bL = m.Env.PyTuple_New(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[22]))) = bL
	if bL == 0 {
		g = bK
		h = 1
		goto b
	}
	bM = 0
	bN = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, bN+104833, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[23]))) = bO
	if bO == 0 {
		g = bM
		h = 1
		goto b
	}
	bP = 0
	bQ = m.G1
	bR = m.Env.PyUnicode_FromStringAndSize(m, bQ+104833, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24]))) = bR
	if bR == 0 {
		g = bP
		h = 1
		goto b
	}
	aT = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aT, int32(3174))
	a = m.M
	if q == aT {
		g = aT
		h = 1
		goto b
	}
	ac = q + 16
	bS = 0
	bT = bS
	aU = bS
ai:
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+350816+aU))))
	U = bT
	aE = gg | 65280
	L = aU + 1
aj:
	if aE&1 == 0 {
		goto ak
	}
	gh = m.G1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh+350816+L))))
	*(*uint8)(unsafe.Add(a, uint32(ac+U))) = uint8(gi)
	bU = 1
	aG = U + bU
	aH = L + bU
al:
	if 3174 <= uint32(aG) {
		goto am
	}
	if aE&512 == 0 {
		bT = aG
		aU = aH
		goto ai
	}
	U = aG
	aE = int32(uint32(aE) >> 1)
	L = aH
	goto aj
am:
	if aH != 2292 {
		goto an
	}
	aZ = 0
	a0 = aZ
	aI = aZ
	a1 = aZ
ao:
	gm = m.G1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+350048+aI))))
	bY = gn & 63
	bZ = 0
	aJ = m.Env.PyUnicode_DecodeUTF8(m, ac+a0, bY, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aJ
	if aJ == bZ {
		aK = aJ
		goto k
	}
	if uint32(a1) < 38 {
		aK = aJ
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aK = gp
k:
	if aK != 0 {
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	fX = 1
aq:
	g = 0
	h = fX
	goto b
ak:
	bV = L + 2
	gj = m.G1
	bW = gj + 350816 + L
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	aV = bX & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bW+1))))
	if bX <= -1 {
		goto ar
	}
	aW = bV
	aF = ad
	aX = aV
m:
	aY = aF + 3
	if aY == 0 {
		goto as
	}
	base.MemoryCopy(m, ac+U, ac+(U-(aX+aF))+-3, aY)
as:
	aG = aY + U
	aH = aW
	goto al
ar:
	if !(base.I32_extend8_s(ad) < 0) {
		aW = bV
		aF = ad & 31
		aX = ad<<2&384 + aV
		goto m
	}
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+350816+L+2))))
	aW = L + 3
	aF = gl
	aX = ad<<7&16256 + aV
	goto m
n:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = fV
	h = fW
	goto b
an:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+67512)
	a = m.M
	bu = 1
	bv = 0
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		g = bv
		h = bu
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fU
	if fU != 0 {
		g = bv
		h = bu
		goto b
	}
	fV = bv
	fW = bu
	goto n
at:
	a2 = b2
	aL = -76
au:
	b4 = m.G1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+350736+aL+76))))
	b6 = m.Env.PyBytes_FromStringAndSize(m, ac+a2, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4+908964+aL+940))) = b6
	if b6 != 0 {
		goto av
	}
	a3 = 1
	a4 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		g = a4
		h = a3
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 == 0 {
		fV = a4
		fW = a3
		goto n
	}
	g = a4
	h = a3
	goto b
ap:
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq+908964+aI+184))) = aK
	b2 = a0 + bY
	b3 = a1 + 1
	if b3 != 170 {
		a0 = b2
		aI = aI + 4
		a1 = b3
		goto ao
	}
	goto at
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a5 = 184
ax:
	cc = 1
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+908964+a5)))
	gt = m.Env.PyObject_Hash(m, gs)
	a = m.M
	if gt == -1 {
		fX = cc
		goto aq
	}
	cd = a5 + 4
	if cd != 940 {
		a5 = cd
		goto ax
	}
	r = 0
	gu = m.G1
	ce = m.Env.PyLong_FromLong(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[25]))) = ce
	if ce == r {
		g = r
		h = cc
		goto b
	}
	t = 1
	gv = m.G1
	cf = m.Env.PyLong_FromLong(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[26]))) = cf
	if cf == 0 {
		g = r
		h = t
		goto b
	}
	gw = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[27]))) = cg
	if cg == 0 {
		g = r
		h = t
		goto b
	}
	gx = m.G1
	ch = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[28]))) = ch
	if ch == 0 {
		g = r
		h = t
		goto b
	}
	gy = m.G1
	ci = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[29]))) = ci
	if ci == 0 {
		g = r
		h = t
		goto b
	}
	gz = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[30]))) = cj
	if cj == 0 {
		g = r
		h = t
		goto b
	}
	gA = m.G1
	ck = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[31]))) = ck
	if ck == 0 {
		g = r
		h = t
		goto b
	}
	gB = m.G1
	cl = m.Env.PyLong_FromLong(m, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[32]))) = cl
	if cl == 0 {
		g = r
		h = t
		goto b
	}
	gC = m.G1
	cm = m.Env.PyLong_FromLong(m, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[33]))) = cm
	if cm == 0 {
		g = r
		h = t
		goto b
	}
	gD = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = gD
	cn = 1
	ae = m.Env.PyTuple_Pack(m, cn, k)
	a = m.M
	if ae == 0 {
		goto ay
	}
	co = m.G1
	cp = Fn3843(m, 0, co+733552, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[34]))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		cs = cp
		goto az
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[34])))
	cs = gF
az:
	if cs != 0 {
		goto p
	}
ay:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto p
	}
	g = cn
	h = 1
	goto b
av:
	b9 = aL + 4
	if b9 != 0 {
		a2 = a2 + b5
		aL = b9
		goto au
	}
	goto aw
p:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH != 0 {
		goto d
	}
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		goto d
	}
	ct = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ct == 0 {
		goto f
	}
	gJ = m.G1
	af = m.Env.PyUnicode_FromStringAndSize(m, gJ+94257, int32(9))
	a = m.M
	if af == 0 {
		goto f
	}
	ag = m.Env.PyObject_GetItem(m, ct, af)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ag == 0 {
		goto f
	}
	cw = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if cw == -1 {
		goto f
	}
	gK = m.G1
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[35]))) = cw
aB:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[36])))
	if gO == 0 {
		goto aC
	}
	a6 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[18])))
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[37])))
	gR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[38])))
	gS = m.Env.PyObject_SetAttr(m, gP, gQ, gR)
	a = m.M
	if gS < 0 {
		goto d
	}
aC:
	a7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a7 == 0 {
		goto d
	}
	gT = m.G1
	gU = m.Env.PyDict_GetItemString(m, a7, gT+69009)
	a = m.M
	if gU != 0 {
		goto aD
	}
	cA = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[18])))
	gW = m.Env.PyDict_SetItemString(m, a7, cA+69009, gV)
	a = m.M
	if gW < 0 {
		goto d
	}
aD:
	gX = Fn3844(m)
	a = m.M
	if gX < 0 {
		goto d
	}
	gY = Fn3845(m)
	a = m.M
	if gY < 0 {
		goto d
	}
	gZ = Fn3846(m)
	a = m.M
	if gZ < 0 {
		goto d
	}
	g0 = Fn3847(m)
	a = m.M
	if g0 < 0 {
		goto d
	}
	g1 = Fn3848(m)
	a = m.M
	if g1 < 0 {
		goto d
	}
	g2 = Fn3849(m)
	a = m.M
	if g2 < 0 {
		goto d
	}
	a8 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = g5
	cB = 3
	V = 1
	W = Fn3850(m, k+48, cB)
	a = m.M
	if W == 0 {
		g = V
		h = cB
		goto b
	}
	cC = 0
	cD = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[19])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[42])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, W)
	a = m.M
	if cC <= g8 {
		goto aE
	}
	l = 3
	n = W
	o = cC
c:
	d = l
	c = n
	e = o
	f = 0
a:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto s
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	if fN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e == 0 {
		S = d
		T = f
		goto g
	}
	aA = d
	aB = e
	aC = f
t:
	fO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fO {
		S = aA
		T = aC
		goto g
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fP
	if fP != 0 {
		S = aA
		T = aC
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	S = aA
	T = aC
g:
	if T == 0 {
		g = V
		h = S
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		g = V
		h = S
		goto b
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		g = V
		h = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = V
	h = S
	goto b
d:
	fS = 1
	g = fS
	h = fS
	goto b
f:
	cz = 1
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[35]))) = cz
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto aB
	}
	g = cz
	h = 1
	goto b
aE:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	aM = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[43])))
	X = Fn3851(m, ha, aM, aM)
	a = m.M
	if X == 0 {
		g = V
		h = 5
		goto b
	}
	cG = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[19])))
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[43])))
	hd = m.Env.PyDict_SetItem(m, hb, hc, X)
	a = m.M
	if !(0 <= hd) {
		l = 5
		n = X
		o = aM
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	cJ = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[45])))
	N = Fn3851(m, hf, k+48, 1)
	a = m.M
	if N == 0 {
		g = 1
		h = 6
		goto b
	}
	cK = 6
	hg = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[44])))
	Y = Fn3852(m, N, cL)
	a = m.M
	if Y == 0 {
		l = cK
		n = N
		o = aM
		goto c
	}
	cM = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[19])))
	hj = m.Env.PyDict_SetItem(m, hi, cL, Y)
	a = m.M
	if !(cM <= hj) {
		d = cK
		c = N
		e = Y
		f = cM
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	cR = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[47])))
	O = Fn3851(m, hl, k+48, 1)
	a = m.M
	if O == 0 {
		g = 1
		h = 7
		goto b
	}
	cS = 7
	hm = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[46])))
	Z = Fn3852(m, O, cT)
	a = m.M
	if Z == 0 {
		bs = cS
		bt = O
		goto h
	}
	cU = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[19])))
	hp = m.Env.PyDict_SetItem(m, ho, cT, Z)
	a = m.M
	if hp < cU {
		d = cS
		c = O
		e = Z
		f = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	ah = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	hr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	hs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	ht = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	w = Fn3853(m, ah+733280, hq, 0, hr, hs, ht)
	a = m.M
	if w != 0 {
		goto aF
	}
	g = 1
	h = 9
	goto b
h:
	l = bs
	n = bt
	o = 0
	goto c
aF:
	hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	hv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a9
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cZ + 1
aG:
	ba = 0
	c0 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[19])))
	hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[41])))
	hy = m.Env.PyDict_SetItem(m, hw, hx, w)
	a = m.M
	if !(ba <= hy) {
		l = 9
		n = w
		o = ba
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	c3 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[39])))
	hA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48])))
	b = Fn3854(m, hz, hA)
	a = m.M
	if b == 0 {
		g = 1
		h = 38
		goto b
	}
	s = 40
	j = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if j == 0 {
		l = s
		n = b
		o = ba
		goto c
	}
	c4 = 0
	c5 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[51])))
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[43])))
	hD = m.Env.PyDict_SetItem(m, j, hB, hC)
	a = m.M
	if !(c4 <= hD) {
		d = s
		c = b
		e = j
		f = c4
		goto a
	}
	c6 = 0
	c7 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[52])))
	hF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[43])))
	hG = m.Env.PyDict_SetItem(m, j, hE, hF)
	a = m.M
	if !(c6 <= hG) {
		d = s
		c = b
		e = j
		f = c6
		goto a
	}
	c8 = 0
	hH = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[53])))
	hI = m.Env.PyDict_SetItem(m, j, c9, c9)
	a = m.M
	if !(c8 <= hI) {
		d = s
		c = b
		e = j
		f = c8
		goto a
	}
	da = 0
	db = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[54])))
	hK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[43])))
	hL = m.Env.PyDict_SetItem(m, j, hJ, hK)
	a = m.M
	if !(da <= hL) {
		d = s
		c = b
		e = j
		f = da
		goto a
	}
	dc = 0
	dd = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[55])))
	hN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[43])))
	hO = m.Env.PyDict_SetItem(m, j, hM, hN)
	a = m.M
	if !(dc <= hO) {
		d = s
		c = b
		e = j
		f = dc
		goto a
	}
	de = 0
	df = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[56])))
	hQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[57])))
	hR = m.Env.PyDict_SetItem(m, j, hP, hQ)
	a = m.M
	if !(de <= hR) {
		d = s
		c = b
		e = j
		f = de
		goto a
	}
	dg = 0
	dh = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	hT = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[43])))
	hU = m.Env.PyDict_SetItem(m, j, hS, hT)
	a = m.M
	if !(dg <= hU) {
		d = s
		c = b
		e = j
		f = dg
		goto a
	}
	di = 0
	dj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[59])))
	hW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[43])))
	hX = m.Env.PyDict_SetItem(m, j, hV, hW)
	a = m.M
	if !(di <= hX) {
		d = s
		c = b
		e = j
		f = di
		goto a
	}
	dk = 0
	dl = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[60])))
	hZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[43])))
	h0 = m.Env.PyDict_SetItem(m, j, hY, hZ)
	a = m.M
	if !(dk <= h0) {
		d = s
		c = b
		e = j
		f = dk
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h2 = m.G11
	h3 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[61])))
	if h1 != h2 {
		goto aH
	}
	h4 = m.Env.PyDict_SetItem(m, b, dm, j)
	a = m.M
	dn = h4
aI:
	do = 0
	if do <= dn {
		goto aJ
	}
	d = 39
	c = b
	e = j
	f = do
	goto a
aH:
	h5 = m.Env.PyObject_SetItem(m, b, dm, j)
	a = m.M
	dn = h5
	goto aI
aJ:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto B
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = 51
	i = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if i == 0 {
		bs = p
		bt = b
		goto h
	}
	dr = 0
	ds = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[62])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[31])))
	h8 = m.Env.PyDict_SetItem(m, i, h6, h7)
	a = m.M
	if h8 < dr {
		d = p
		c = b
		e = i
		f = dr
		goto a
	}
	dt = 0
	du = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
	ia = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	ib = m.Env.PyDict_SetItem(m, i, h9, ia)
	a = m.M
	if ib < dt {
		d = p
		c = b
		e = i
		f = dt
		goto a
	}
	dv = 0
	dw = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[64])))
	id = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[31])))
	ie = m.Env.PyDict_SetItem(m, i, ic, id)
	a = m.M
	if ie < dv {
		d = p
		c = b
		e = i
		f = dv
		goto a
	}
	dx = 0
	dy = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[65])))
	ih = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[30])))
	ii = m.Env.PyDict_SetItem(m, i, ig, ih)
	a = m.M
	if ii < dx {
		d = p
		c = b
		e = i
		f = dx
		goto a
	}
	dz = 0
	dA = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[66])))
	ik = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[29])))
	il = m.Env.PyDict_SetItem(m, i, ij, ik)
	a = m.M
	if il < dz {
		d = p
		c = b
		e = i
		f = dz
		goto a
	}
	dB = 0
	dC = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[67])))
	in = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[31])))
	io = m.Env.PyDict_SetItem(m, i, im, in)
	a = m.M
	if io < dB {
		d = p
		c = b
		e = i
		f = dB
		goto a
	}
	dD = 0
	dE = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[68])))
	iq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[31])))
	ir = m.Env.PyDict_SetItem(m, i, ip, iq)
	a = m.M
	if ir < dD {
		d = p
		c = b
		e = i
		f = dD
		goto a
	}
	dF = 0
	dG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[69])))
	it = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[31])))
	iu = m.Env.PyDict_SetItem(m, i, is, it)
	a = m.M
	if iu < dF {
		d = p
		c = b
		e = i
		f = dF
		goto a
	}
	dH = 0
	dI = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[70])))
	iw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[32])))
	ix = m.Env.PyDict_SetItem(m, i, iv, iw)
	a = m.M
	if ix < dH {
		d = p
		c = b
		e = i
		f = dH
		goto a
	}
	dJ = 0
	dK = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[71])))
	iz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[33])))
	iA = m.Env.PyDict_SetItem(m, i, iy, iz)
	a = m.M
	if iA < dJ {
		d = p
		c = b
		e = i
		f = dJ
		goto a
	}
	dL = 0
	dM = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[72])))
	iC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[32])))
	iD = m.Env.PyDict_SetItem(m, i, iB, iC)
	a = m.M
	if iD < dL {
		d = p
		c = b
		e = i
		f = dL
		goto a
	}
	dN = 0
	dO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[73])))
	iF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[74])))
	iG = m.Env.PyDict_SetItem(m, i, iE, iF)
	a = m.M
	if iG < dN {
		d = p
		c = b
		e = i
		f = dN
		goto a
	}
	dP = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[75])))
	iJ = m.G5
	iK = m.Env.PyDict_SetItem(m, i, iI, iJ)
	a = m.M
	if iK < dP {
		d = p
		c = b
		e = i
		f = dP
		goto a
	}
	bb = 0
	ai = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[76])))
	iM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[48])))
	iN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	iO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[77])))
	u = Fn3853(m, ai+733296, iL, bb, iM, iN, iO)
	a = m.M
	if u == bb {
		d = p
		c = b
		e = i
		f = bb
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	if aj == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G11
	iS = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[78])))
	if iQ != iR {
		goto aK
	}
	iT = m.Env.PyDict_SetItem(m, b, dQ, u)
	a = m.M
	dR = iT
aL:
	dS = 0
	if dS <= dR {
		goto aM
	}
	d = p
	c = b
	e = dS
	f = u
	goto a
aK:
	iU = m.Env.PyObject_SetItem(m, b, dQ, u)
	a = m.M
	dR = iU
	goto aL
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	dV = 70
	bc = 0
	ak = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	iW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
	iX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	iY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	x = Fn3853(m, ak+733312, iV, bc, iW, iX, iY)
	a = m.M
	if x == bc {
		l = dV
		n = b
		o = bc
		goto c
	}
	iZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i1 = m.G11
	i2 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[40])))
	if i0 != i1 {
		goto aN
	}
	i3 = m.Env.PyDict_SetItem(m, b, dW, x)
	a = m.M
	dX = i3
aO:
	dY = 0
	if dX < dY {
		d = dV
		c = b
		e = dY
		f = x
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	d1 = 73
	bd = 0
	al = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[81])))
	i6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	i7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19])))
	i8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[82])))
	y = Fn3853(m, al+733328, i5, bd, i6, i7, i8)
	a = m.M
	if y == bd {
		l = d1
		n = b
		o = bd
		goto c
	}
	i9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jb = m.G11
	jc = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[83])))
	if ja != jb {
		goto aP
	}
	jd = m.Env.PyDict_SetItem(m, b, d2, y)
	a = m.M
	d3 = jd
aQ:
	d4 = 0
	if d3 < d4 {
		d = d1
		c = b
		e = d4
		f = y
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	d7 = 93
	be = 0
	am = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[84])))
	jg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48])))
	jh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	ji = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85])))
	z = Fn3853(m, am+733344, jf, be, jg, jh, ji)
	a = m.M
	if z == be {
		l = d7
		n = b
		o = be
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G11
	jm = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[86])))
	if jk != jl {
		goto aR
	}
	jn = m.Env.PyDict_SetItem(m, b, d8, z)
	a = m.M
	d9 = jn
aS:
	ea = 0
	if d9 < ea {
		d = d7
		c = b
		e = ea
		f = z
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	ed = 113
	bf = 0
	an = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[87])))
	jq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	jr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	js = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	v = Fn3853(m, an+733360, jp, bf, jq, jr, js)
	a = m.M
	if v == bf {
		l = ed
		n = b
		o = bf
		goto c
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	ju = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bg
	ee = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ee {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ee + 1
aT:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = m.G11
	jx = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[90])))
	if jv != jw {
		goto aU
	}
	jy = m.Env.PyDict_SetItem(m, b, ef, v)
	a = m.M
	eg = jy
aV:
	eh = 0
	if eg < eh {
		d = ed
		c = b
		e = eh
		f = v
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	ek = 128
	bh = 0
	ao = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[91])))
	jB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[48])))
	jC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	jD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
	A = Fn3853(m, ao+733376, jA, bh, jB, jC, jD)
	a = m.M
	if A == bh {
		l = ek
		n = b
		o = bh
		goto c
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jG = m.G11
	jH = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[93])))
	if jF != jG {
		goto aW
	}
	jI = m.Env.PyDict_SetItem(m, b, el, A)
	a = m.M
	em = jI
aX:
	en = 0
	if em < en {
		d = ek
		c = b
		e = en
		f = A
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eq = 131
	bi = 0
	ap = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	jL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[48])))
	jM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19])))
	jN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	B = Fn3853(m, ap+733392, jK, bi, jL, jM, jN)
	a = m.M
	if B == bi {
		l = eq
		n = b
		o = bi
		goto c
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G11
	jR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[96])))
	if jP != jQ {
		goto aY
	}
	jS = m.Env.PyDict_SetItem(m, b, er, B)
	a = m.M
	es = jS
aZ:
	et = 0
	if es < et {
		d = eq
		c = b
		e = et
		f = B
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto I
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ew = 134
	bj = 0
	aq = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[97])))
	jV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
	jW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[19])))
	jX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[98])))
	C = Fn3853(m, aq+733408, jU, bj, jV, jW, jX)
	a = m.M
	if C == bj {
		l = ew
		n = b
		o = bj
		goto c
	}
	jY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j0 = m.G11
	j1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[99])))
	if jZ != j0 {
		goto a0
	}
	j2 = m.Env.PyDict_SetItem(m, b, ex, C)
	a = m.M
	ey = j2
a1:
	ez = 0
	if ey < ez {
		d = ew
		c = b
		e = ez
		f = C
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	eC = 140
	bk = 0
	ar = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[100])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[48])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	D = Fn3853(m, ar+733424, j4, bk, j5, j6, j7)
	a = m.M
	if D == bk {
		l = eC
		n = b
		o = bk
		goto c
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ka = m.G11
	kb = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[102])))
	if j9 != ka {
		goto a2
	}
	kc = m.Env.PyDict_SetItem(m, b, eD, D)
	a = m.M
	eE = kc
a3:
	eF = 0
	if eE < eF {
		d = eC
		c = b
		e = eF
		f = D
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	eI = 146
	bl = 0
	as = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[103])))
	kf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48])))
	kg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[19])))
	kh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[104])))
	E = Fn3853(m, as+733440, ke, bl, kf, kg, kh)
	a = m.M
	if E == bl {
		l = eI
		n = b
		o = bl
		goto c
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = m.G11
	kl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[105])))
	if kj != kk {
		goto a4
	}
	km = m.Env.PyDict_SetItem(m, b, eJ, E)
	a = m.M
	eK = km
a5:
	eL = 0
	if eK < eL {
		d = eI
		c = b
		e = eL
		f = E
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto L
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	eO = 153
	bm = 0
	at = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[106])))
	kp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[48])))
	kq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[19])))
	kr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[107])))
	F = Fn3853(m, at+733456, ko, bm, kp, kq, kr)
	a = m.M
	if F == bm {
		l = eO
		n = b
		o = bm
		goto c
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = m.G11
	kv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[108])))
	if kt != ku {
		goto a6
	}
	kw = m.Env.PyDict_SetItem(m, b, eP, F)
	a = m.M
	eQ = kw
a7:
	eR = 0
	if eQ < eR {
		d = eO
		c = b
		e = eR
		f = F
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto M
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	eU = 156
	bn = 0
	au = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[109])))
	kz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[48])))
	kA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[19])))
	kB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[110])))
	G = Fn3853(m, au+733472, ky, bn, kz, kA, kB)
	a = m.M
	if G == bn {
		l = eU
		n = b
		o = bn
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kE = m.G11
	kF = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[111])))
	if kD != kE {
		goto a8
	}
	kG = m.Env.PyDict_SetItem(m, b, eV, G)
	a = m.M
	eW = kG
a9:
	eX = 0
	if eW < eX {
		d = eU
		c = b
		e = eX
		f = G
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eY {
		goto N
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eZ
	if eZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	e0 = 174
	bo = 0
	av = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[112])))
	kJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
	kK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[19])))
	kL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	H = Fn3853(m, av+733488, kI, bo, kJ, kK, kL)
	a = m.M
	if H == bo {
		l = e0
		n = b
		o = bo
		goto c
	}
	kM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = m.G11
	kP = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[114])))
	if kN != kO {
		goto ba
	}
	kQ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kQ
bb:
	e3 = 0
	if e2 < e3 {
		d = e0
		c = b
		e = e3
		f = H
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto O
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	e6 = 183
	bp = 0
	aw = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[115])))
	kT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	kU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	kV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[116])))
	I = Fn3853(m, aw+733504, kS, bp, kT, kU, kV)
	a = m.M
	if I == bp {
		l = e6
		n = b
		o = bp
		goto c
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kY = m.G11
	kZ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[117])))
	if kX != kY {
		goto bc
	}
	k0 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k0
bd:
	e9 = 0
	if e8 < e9 {
		d = e6
		c = b
		e = e9
		f = I
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	fc = 206
	bq = 0
	ax = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[118])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	k5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[119])))
	J = Fn3853(m, ax+733520, k2, bq, k3, k4, k5)
	a = m.M
	if J == bq {
		l = fc
		n = b
		o = bq
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G11
	k9 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[120])))
	if k7 != k8 {
		goto be
	}
	la = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = la
bf:
	ff = 0
	if fe < ff {
		d = fc
		c = b
		e = ff
		f = J
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fi = 38
	fj = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[39])))
	ld = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[22])))
	P = Fn3855(m, lc, ld, b)
	a = m.M
	if P == 0 {
		bs = fi
		bt = b
		goto h
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fk = 0
	fl = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[19])))
	lg = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[39])))
	lh = m.Env.PyDict_SetItem(m, lf, lg, P)
	a = m.M
	if lh < fk {
		d = fi
		c = b
		e = fk
		f = P
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto R
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	fo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fo {
		goto S
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	if fp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	fq = 0
	ay = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[121])))
	lj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48])))
	lk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[19])))
	ll = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[122])))
	Q = Fn3853(m, ay+733536, li, fq, lj, lk, ll)
	a = m.M
	if Q != 0 {
		goto bg
	}
	g = 1
	h = 220
	goto b
aN:
	i4 = m.Env.PyObject_SetItem(m, b, dW, x)
	a = m.M
	dX = i4
	goto aO
aP:
	je = m.Env.PyObject_SetItem(m, b, d2, y)
	a = m.M
	d3 = je
	goto aQ
aR:
	jo = m.Env.PyObject_SetItem(m, b, d8, z)
	a = m.M
	d9 = jo
	goto aS
aU:
	jz = m.Env.PyObject_SetItem(m, b, ef, v)
	a = m.M
	eg = jz
	goto aV
aW:
	jJ = m.Env.PyObject_SetItem(m, b, el, A)
	a = m.M
	em = jJ
	goto aX
aY:
	jT = m.Env.PyObject_SetItem(m, b, er, B)
	a = m.M
	es = jT
	goto aZ
a0:
	j3 = m.Env.PyObject_SetItem(m, b, ex, C)
	a = m.M
	ey = j3
	goto a1
a2:
	kd = m.Env.PyObject_SetItem(m, b, eD, D)
	a = m.M
	eE = kd
	goto a3
a4:
	kn = m.Env.PyObject_SetItem(m, b, eJ, E)
	a = m.M
	eK = kn
	goto a5
a6:
	kx = m.Env.PyObject_SetItem(m, b, eP, F)
	a = m.M
	eQ = kx
	goto a7
a8:
	kH = m.Env.PyObject_SetItem(m, b, eV, G)
	a = m.M
	eW = kH
	goto a9
ba:
	kR = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = kR
	goto bb
bc:
	k1 = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = k1
	goto bd
be:
	lb = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lb
	goto bf
bg:
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fr = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[19])))
	lo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[121])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, Q)
	a = m.M
	if !(0 <= lp) {
		l = 220
		n = Q
		o = fq
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		goto T
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	fu = 229
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[39])))
	az = Fn3856(m, lr)
	a = m.M
	if az == 0 {
		g = 1
		h = fu
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 0
	aa = Fn3857(m, az, k+52, -2147483648)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	if aa == 0 {
		g = 1
		h = fu
		goto b
	}
	br = 0
	fx = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[19])))
	lt = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[123])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, aa)
	a = m.M
	if !(br <= lu) {
		l = 229
		n = aa
		o = br
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[123])))
	K = Fn3856(m, lw)
	a = m.M
	if K == 0 {
		g = 1
		h = 230
		goto b
	}
	lx = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[40])))
	ly = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fB == 0 {
		goto bh
	}
	lz = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, K, fA)
	a = m.M
	R = lz
bi:
	if R != 0 {
		goto bj
	}
	l = 230
	n = K
	o = br
	goto c
bh:
	lA = m.Env.PyObject_GetAttr(m, K, fA)
	a = m.M
	R = lA
	goto bi
bj:
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	fE = 0
	fF = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[19])))
	lC = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[40])))
	lD = m.Env.PyDict_SetItem(m, lB, lC, R)
	a = m.M
	if !(fE <= lD) {
		aA = 230
		aB = R
		aC = fE
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto d
	}
	fI = 0
	fJ = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[19])))
	lF = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[124])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, ab)
	a = m.M
	if !(fI <= lG) {
		aA = 1
		aB = ab
		aC = fI
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
ac:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO != 0 {
		goto e
	}
	lP = m.G1
	lQ = m.G3
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+69004)
	a = m.M
	goto e
ae:
	f2 = 0
	goto af
}
func Fn4947(m *base.Module, l0 int32) int32 {
	a := m.M
	var gl, g, gm, bJ, gn, gp, gq, bK, bL, a7, bk, bM, bN, bO, bP, bQ int32
	var bR, bl, gr, gs, gt, gu, bm, bS, bn, bT, gv, bU, bo, gw, bV, gx int32
	var bW, bX, bY, bZ, bp, b0, b1, bq, a8, br, bs, b2, gy, b3, b4, a9 int32
	var gz, ba, gA, b5, b6, b7, b8, b9, bb, bt, gB, ca, cb, bu, gC, gD int32
	var gE, cc, gF, cd, aW, ce, cf, cg, ch, gG, gH, ci, gI, gJ, gK, gL int32
	var bv, gM, gN, gO, gP, bw, gQ, gR, cj, gS, gT, ab, bx, gU, gV, gW int32
	var gX, au, n, ck, bc, z, cl, cm, Q, cn, co, gY, ac, gZ, g0, cp int32
	var cq, g1, g2, av, g3, cr, g4, g5, g6, cs, ct, cu, cv, cw, cx, cy int32
	var cz, g7, g8, aI, o, cA, cB, cC, by, A, cD, cE, R, cF, cG, g9 int32
	var ad, ha, hb, cH, cI, cJ, hc, hd, aw, he, cK, hf, hg, hh, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, hi, hj, aJ, j, cT, cU, cV, B, cW, cX int32
	var aX, S, cY, cZ, hk, ae, hl, hm, c0, c1, hn, ho, ax, hp, c2, hq int32
	var hr, hs, c3, c4, c5, c6, c7, c8, c9, da, ht, hu, aK, db, bz, p int32
	var dc, dd, de, C, df, dg, T, bd, dh, di, hv, af, hw, hx, dj, dk int32
	var hy, hz, ay, hA, dl, hB, hC, hD, dm, dn, do, dp, dq, dr, ds, dt int32
	var hE, hF, aL, q, du, dv, dw, be, D, dx, dy, U, dz, dA, hG, ag int32
	var hH, hI, dB, dC, hJ, hK, az, hL, dD, hM, hN, hO, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, hP, hQ, aM, r, dM, dN, dO, bA, E, dP, dQ, V int32
	var dR, dS, hR, ah, hS, hT, dT, dU, dV, hU, hV, aA, hW, dW, hX, hY int32
	var hZ, dX, dY, dZ, d0, d1, d2, d3, d4, h0, h1, aN, k, d5, d6, d7 int32
	var F, d8, d9, aY, W, ea, eb, h2, ai, h3, h4, ec, ed, h5, h6, aB int32
	var h7, ee, h8, h9, ia, ef, eg, eh, ei, ej, ek, el, em, ib, ic, aO int32
	var en, eo, id, ie, ig, ep, eq, er, bB, ih, es, ii, K, et, aZ, ij int32
	var ik, il, im, aq, in, io, ip, iq, eu, ir, is, ev, ew, ex, ey, ez int32
	var it, iu, eA, iv, aC, eB, iw, eC, eD, ix, iy, iz, eE, eF, eG, eH int32
	var iA, iB, aP, eI, bC, s, eJ, eK, eL, G, eM, eN, X, bf, eO, eP int32
	var iC, aj, iD, iE, eQ, eR, iF, iG, aD, iH, eS, iI, iJ, iK, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, iL, iM, aQ, t, e1, e2, e3, bg, H, e4 int32
	var e5, Y, e6, e7, iN, ak, iO, iP, e8, e9, iQ, iR, aE, iS, fa, iT int32
	var iU, iV, fb, fc, fd, fe, ff, fg, fh, fi, iW, iX, aR, u, fj, fk int32
	var fl, bD, I, fm, fn, Z, fo, fp, iY, al, iZ, i0, fq, fr, fs, i1 int32
	var i2, aF, i3, ft, i4, i5, i6, fu, fv, fw, fx, fy, fz, fA, fB, i7 int32
	var i8, aS, l, fC, fD, fE, J, fF, fG, a0, aa, fH, fI, i9, am, ja int32
	var jb, fJ, fK, jc, jd, aG, je, fL, jf, jg, jh, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, a1, ji, jj, jk, jl, aH, jm, fU, fV, jn, jo, jp, fW int32
	var fX, aT, fY, fZ, jq, jr, js, f0, f1, f2, f3, f4, f5, f6, bE, bF int32
	var bh, ar, as, at, bi, bG, L, N, O, P, b, c, d, e, f, f7 int32
	var f8, v, w, x, y, f9, ga, a2, a3, a4, an, ao, ap, gb, gc, a5 int32
	var a6, aU, aV, gd, ge, gf, h, i, jt, gg, ju, jv, bH, gh, bj, jw int32
	var gi, gj, jx, jy, jz, jA, jB, jC, gk, bI int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gv, g3, he, hp, hA, hL, hW, h7, in, iw, iH, iS, i3, je, jm
	gl = m.G0
	g = gl - 256
	m.G0 = g
	gm = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[125])))
	if bJ == 0 {
		goto aV
	}
	if bJ != l0 {
		goto aW
	}
	bI = 0
n:
	m.G0 = g + 256
	return bI
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bK + 1
aX:
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[125]))) = l0
	a7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[126]))) = a7
	bk = 0
	if a7 != 0 {
		goto aY
	}
	h = bk
	i = 1
b:
	jt = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[125])))
	if gg == 0 {
		goto aZ
	}
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[126])))
	if h^1|base.B2i32(jv == 0) != 0 {
		bj = gg
		goto a0
	}
	bH = m.G1
	Fn4957(m, bH+42303, i, bH+2211)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[125])))
	if gh == 0 {
		goto e
	}
	bj = gh
a0:
	jw = m.G1
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[125]))) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gi {
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gj
	if gj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
e:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[125])))
	if jC != 0 {
		goto a1
	}
	gk = -1
a2:
	bI = gk
	goto n
aW:
	gn = m.G1
	gp = m.G6
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetString(m, gq, gn+102121)
	a = m.M
	bI = -1
	goto n
aY:
	bM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bM + 1
a3:
	bN = m.G1
	bO = m.Env.PyImport_AddModuleRef(m, bN+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[127]))) = bO
	if bO == 0 {
		h = bk
		i = 1
		goto b
	}
	bP = m.G1
	bQ = m.Env.PyImport_AddModuleRef(m, bP+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[128]))) = bQ
	if bQ == 0 {
		h = bk
		i = 1
		goto b
	}
	bR = 0
	bl = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[125])))
	gs = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[127])))
	gt = m.Env.PyObject_SetAttrString(m, gr, bl+84169, gs)
	a = m.M
	if !(bR <= gt) {
		h = bR
		i = 1
		goto b
	}
	gu = m.G7
	bm = *(*int32)(unsafe.Add(a, uint32(gu)))
	if bm&-65536 == 51314688 {
		goto a4
	}
	bS = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(bm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(bm)>>(uint(bS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + 42308
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn + 46433
	bT = g + 48
	gv = m.Env.PyOS_snprintf(m, bT, int32(200), bn+68343, g+bS)
	a = m.M
	bU = 1
	bo = 0
	gw = m.Env.PyErr_WarnEx(m, bo, bT, bU)
	a = m.M
	if gw < bo {
		h = bo
		i = bU
		goto b
	}
a4:
	bV = 0
	gx = m.G1
	bW = m.Env.PyTuple_New(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[129]))) = bW
	if bW == 0 {
		h = bV
		i = 1
		goto b
	}
	bX = 0
	bY = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, bY+104833, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[130]))) = bZ
	if bZ == 0 {
		h = bX
		i = 1
		goto b
	}
	bp = 0
	b0 = m.G1
	b1 = m.Env.PyUnicode_FromStringAndSize(m, b0+104833, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[131]))) = b1
	if b1 == bp {
		h = bp
		i = 1
		goto b
	}
	bq = 0
	a8 = bq
	br = bq
	bs = bq
a5:
	b2 = m.G1
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b2+415296+a8))))
	b3 = gy & 31
	b4 = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, b2+415472+br, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = a9
	if a9 == b4 {
		ba = a9
		goto o
	}
	if uint32(bs) < 3 {
		ba = a9
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ba = gz
o:
	if ba != 0 {
		goto a6
	}
	h = 0
	i = 1
	goto b
a7:
	b7 = m.G1
	b8 = b7 + 415472 + b5
	b9 = m.Env.PyBytes_FromStringAndSize(m, b8, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[132]))) = b9
	bb = 0
	bt = 1
	if b9 == bb {
		h = bb
		i = bt
		goto b
	}
	gB = m.G1
	ca = 12
	cb = m.Env.PyBytes_FromStringAndSize(m, b8+ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[133]))) = cb
	if cb == 0 {
		h = bb
		i = bt
		goto b
	}
	bu = 92
a8:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC+919604+bu)))
	gE = m.Env.PyObject_Hash(m, gD)
	a = m.M
	if gE == -1 {
		h = bb
		i = bt
		goto b
	}
	cc = bu + 4
	if cc != 268 {
		bu = cc
		goto a8
	}
	gF = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = gF
	cd = 1
	aW = m.Env.PyTuple_Pack(m, cd, g)
	a = m.M
	if aW == 0 {
		goto a9
	}
	ce = m.G1
	cf = Fn4948(m, 0, ce+748608, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[134]))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cg {
		ci = cf
		goto ba
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ch
	if ch != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bb:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[134])))
	ci = gH
ba:
	if ci != 0 {
		goto p
	}
a9:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto p
	}
	h = 1
	i = cd
	goto b
a6:
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(gA+919604+a8+92))) = ba
	b5 = br + b3
	b6 = bs + 1
	if b6 != 42 {
		a8 = a8 + 4
		br = b5
		bs = b6
		goto a5
	}
	goto a7
p:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ != 0 {
		goto g
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[135])))
	if gL == 0 {
		goto bc
	}
	bv = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[125])))
	gN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[136])))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[137])))
	gP = m.Env.PyObject_SetAttr(m, gM, gN, gO)
	a = m.M
	if gP < 0 {
		goto g
	}
bc:
	bw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bw == 0 {
		goto g
	}
	gQ = m.G1
	gR = m.Env.PyDict_GetItemString(m, bw, gQ+42308)
	a = m.M
	if gR != 0 {
		goto bd
	}
	cj = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[125])))
	gT = m.Env.PyDict_SetItemString(m, bw, cj+42308, gS)
	a = m.M
	if gT < 0 {
		goto g
	}
bd:
	ab = m.G1
	bx = m.G11
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[138]))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139]))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140]))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[141]))) = ab + 919860
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[142]))) = ab + 919844
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[143]))) = ab + 919836
	gU = Fn4949(m)
	a = m.M
	if gU < 0 {
		goto g
	}
	gV = Fn4950(m)
	a = m.M
	if gV < 0 {
		goto g
	}
	gW = m.G55
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gX
	au = 1
	n = m.Env.PyTuple_FromArray(m, g+48, au)
	a = m.M
	if n != 0 {
		goto be
	}
	h = au
	i = 4
	goto b
g:
	gf = 1
	h = gf
	i = gf
	goto b
be:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ck + 1
bf:
	bc = 4
	z = Fn4951(m, n)
	a = m.M
	if z == 0 {
		bi = n
		bG = bc
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	Q = Fn4952(m, z)
	a = m.M
	if Q == 0 {
		ar = n
		as = bc
		at = z
		goto f
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[144])))
	gY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[145])))
	ac = Fn4953(m, Q, z, co, co, gY)
	a = m.M
	if ac == 0 {
		L = n
		N = bc
		O = z
		P = Q
		goto d
	}
	if z == n {
		goto bg
	}
	gZ = m.G1
	g0 = m.Env.PyDict_SetItemString(m, ac, gZ+84701, n)
	a = m.M
	if g0 < 0 {
		b = n
		c = bc
		d = z
		e = Q
		f = ac
		goto a
	}
bg:
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[144])))
	av = Fn4954(m, Q, g2, z, ac)
	a = m.M
	if av != 0 {
		goto bh
	}
	v = 4
	w = z
	x = Q
	y = ac
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f9 {
		a2 = v
		a3 = w
		a4 = y
		goto j
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ga
	if ga != 0 {
		a2 = v
		a3 = w
		a4 = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	a2 = v
	a3 = w
	a4 = y
j:
	if a3 == 0 {
		a5 = a2
		a6 = a4
		goto k
	}
	an = a2
	ao = a3
	ap = a4
h:
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gb {
		a5 = an
		a6 = ap
		goto k
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gc
	if gc != 0 {
		a5 = an
		a6 = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	a5 = an
	a6 = ap
k:
	if a6 == 0 {
		h = au
		i = a5
		goto b
	}
	aU = a5
	aV = a6
l:
	gd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gd {
		h = au
		i = aU
		goto b
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ge
	if ge != 0 {
		h = au
		i = aU
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	h = au
	i = aU
	goto b
a:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if e == 0 {
		a2 = c
		a3 = d
		a4 = f
		goto j
	}
	v = c
	w = d
	x = e
	y = f
	goto c
d:
	b = L
	c = N
	d = O
	e = P
	f = 0
	goto a
i:
	L = bi
	N = bG
	O = 0
	P = bi
	goto d
f:
	L = ar
	N = as
	O = at
	P = 0
	goto d
bh:
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	cr = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[126])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[144])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, av)
	a = m.M
	if !(0 <= g6) {
		b = av
		c = 4
		d = z
		e = Q
		f = ac
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[144])))
	aI = Fn4955(m, g8)
	a = m.M
	if aI == 0 {
		h = au
		i = 8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aI
	o = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if o == 0 {
		an = 8
		ao = aI
		ap = 0
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cC + 1
bi:
	by = 8
	A = Fn4951(m, o)
	a = m.M
	if A == 0 {
		bF = by
		bh = o
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	R = Fn4952(m, A)
	a = m.M
	if R != 0 {
		goto bj
	}
	v = by
	w = 0
	x = o
	y = A
	goto c
m:
	v = bF
	w = bh
	x = bh
	y = 0
	goto c
bj:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[146])))
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[145])))
	ad = Fn4953(m, R, A, cG, cG, g9)
	a = m.M
	if ad == 0 {
		v = by
		w = R
		x = o
		y = A
		goto c
	}
	if A == o {
		goto bk
	}
	ha = m.G1
	hb = m.Env.PyDict_SetItemString(m, ad, ha+84701, o)
	a = m.M
	if !(0 <= hb) {
		b = ad
		c = 8
		d = R
		e = o
		f = A
		goto a
	}
bk:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	cJ = 8
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[146])))
	aw = Fn4954(m, R, hd, A, ad)
	a = m.M
	if aw == 0 {
		b = ad
		c = cJ
		d = R
		e = 0
		f = A
		goto a
	}
	he = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	cK = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[126])))
	hg = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[146])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, aw)
	a = m.M
	if hh < 0 {
		b = ad
		c = cJ
		d = R
		e = aw
		f = A
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[144])))
	aJ = Fn4955(m, hj)
	a = m.M
	if aJ == 0 {
		h = 1
		i = 12
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aJ
	j = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if j == 0 {
		aU = 12
		aV = aJ
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
bl:
	B = Fn4951(m, j)
	a = m.M
	if B == 0 {
		an = 12
		ao = j
		ap = j
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aX = 12
	S = Fn4952(m, B)
	a = m.M
	if S == 0 {
		ar = B
		as = aX
		at = j
		goto f
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[147])))
	hk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[145])))
	ae = Fn4953(m, S, B, cZ, cZ, hk)
	a = m.M
	if ae == 0 {
		b = B
		c = aX
		d = j
		e = 0
		f = S
		goto a
	}
	if B == j {
		goto bm
	}
	hl = m.G1
	hm = m.Env.PyDict_SetItemString(m, ae, hl+84701, j)
	a = m.M
	if hm < 0 {
		b = B
		c = aX
		d = j
		e = ae
		f = S
		goto a
	}
bm:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[147])))
	ax = Fn4954(m, S, ho, B, ae)
	a = m.M
	if ax == 0 {
		b = B
		c = aX
		d = 0
		e = ae
		f = S
		goto a
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	c2 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[126])))
	hr = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[147])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, ax)
	a = m.M
	if hs < 0 {
		b = B
		c = aX
		d = ax
		e = ae
		f = S
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c3 {
		goto H
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c4
	if c4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		goto I
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	c7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[144])))
	aK = Fn4955(m, hu)
	a = m.M
	if aK == 0 {
		h = 1
		i = 16
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aK
	db = 16
	bz = 0
	p = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if p == bz {
		ar = aK
		as = db
		at = bz
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = de + 1
bn:
	C = Fn4951(m, p)
	a = m.M
	if C == 0 {
		f5 = db
		f6 = bz
		bE = p
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto N
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	T = Fn4952(m, C)
	a = m.M
	if T != 0 {
		goto bo
	}
	v = 16
	w = 0
	x = C
	y = p
	goto c
M:
	b = bE
	c = f5
	d = f6
	e = 0
	f = bE
	goto a
bo:
	bd = 16
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[148])))
	hv = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[145])))
	af = Fn4953(m, T, C, di, di, hv)
	a = m.M
	if af == 0 {
		b = T
		c = bd
		d = 0
		e = C
		f = p
		goto a
	}
	if C == p {
		goto bp
	}
	hw = m.G1
	hx = m.Env.PyDict_SetItemString(m, af, hw+84701, p)
	a = m.M
	if hx < 0 {
		b = T
		c = bd
		d = af
		e = C
		f = p
		goto a
	}
bp:
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto O
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[148])))
	ay = Fn4954(m, T, hz, C, af)
	a = m.M
	if ay == 0 {
		L = T
		N = bd
		O = af
		P = C
		goto d
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	dl = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[126])))
	hC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[148])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, ay)
	a = m.M
	if hD < 0 {
		b = T
		c = bd
		d = af
		e = C
		f = ay
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dn
	if dn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dq {
		goto R
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dr
	if dr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ds {
		goto S
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dt
	if dt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[144])))
	aL = Fn4955(m, hF)
	a = m.M
	if aL == 0 {
		h = 1
		i = 20
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aL
	q = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if q != 0 {
		goto bq
	}
	f2 = 20
	f3 = aL
br:
	f4 = 0
	v = f2
	w = f4
	x = f3
	y = f4
	goto c
bq:
	du = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dw + 1
bs:
	be = 20
	D = Fn4951(m, q)
	a = m.M
	if D == 0 {
		bi = q
		bG = be
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dx {
		goto U
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dy
	if dy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	U = Fn4952(m, D)
	a = m.M
	if U == 0 {
		ar = q
		as = be
		at = D
		goto f
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[149])))
	hG = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[145])))
	ag = Fn4953(m, U, D, dA, dA, hG)
	a = m.M
	if ag == 0 {
		L = q
		N = be
		O = D
		P = U
		goto d
	}
	if D == q {
		goto bt
	}
	hH = m.G1
	hI = m.Env.PyDict_SetItemString(m, ag, hH+84701, q)
	a = m.M
	if hI < 0 {
		b = q
		c = be
		d = D
		e = U
		f = ag
		goto a
	}
bt:
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto V
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[149])))
	az = Fn4954(m, U, hK, D, ag)
	a = m.M
	if az == 0 {
		v = 20
		w = D
		x = U
		y = ag
		goto c
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	dD = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[126])))
	hN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[149])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, az)
	a = m.M
	if !(0 <= hO) {
		b = az
		c = 20
		d = D
		e = U
		f = ag
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto W
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto X
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	dI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dI {
		goto Y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dJ
	if dJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Y:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto Z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[144])))
	aM = Fn4955(m, hQ)
	a = m.M
	if aM == 0 {
		h = 1
		i = 24
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aM
	r = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if r == 0 {
		an = 24
		ao = aM
		ap = 0
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		goto aa
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
bu:
	bA = 24
	E = Fn4951(m, r)
	a = m.M
	if E == 0 {
		bF = bA
		bh = r
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	V = Fn4952(m, E)
	a = m.M
	if V == 0 {
		v = bA
		w = 0
		x = r
		y = E
		goto c
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[150])))
	hR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[145])))
	ah = Fn4953(m, V, E, dS, dS, hR)
	a = m.M
	if ah == 0 {
		v = bA
		w = V
		x = r
		y = E
		goto c
	}
	if E == r {
		goto bv
	}
	hS = m.G1
	hT = m.Env.PyDict_SetItemString(m, ah, hS+84701, r)
	a = m.M
	if !(0 <= hT) {
		b = ah
		c = 24
		d = V
		e = r
		f = E
		goto a
	}
bv:
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto ac
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	dV = 24
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[150])))
	aA = Fn4954(m, V, hV, E, ah)
	a = m.M
	if aA == 0 {
		b = ah
		c = dV
		d = V
		e = 0
		f = E
		goto a
	}
	hW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	dW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[126])))
	hY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[150])))
	hZ = m.Env.PyDict_SetItem(m, hX, hY, aA)
	a = m.M
	if hZ < 0 {
		b = ah
		c = dV
		d = V
		e = aA
		f = E
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	d1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d1 {
		goto af
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d2
	if d2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto ag
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[144])))
	aN = Fn4955(m, h1)
	a = m.M
	if aN == 0 {
		h = 1
		i = 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aN
	k = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if k == 0 {
		aU = 28
		aV = aN
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d5 {
		goto ah
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d6
	if d6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d7 + 1
bw:
	F = Fn4951(m, k)
	a = m.M
	if F == 0 {
		an = 28
		ao = k
		ap = k
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	aY = 28
	W = Fn4952(m, F)
	a = m.M
	if W == 0 {
		ar = F
		as = aY
		at = k
		goto f
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[151])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[145])))
	ai = Fn4953(m, W, F, eb, eb, h2)
	a = m.M
	if ai == 0 {
		b = F
		c = aY
		d = k
		e = 0
		f = W
		goto a
	}
	if F == k {
		goto bx
	}
	h3 = m.G1
	h4 = m.Env.PyDict_SetItemString(m, ai, h3+84701, k)
	a = m.M
	if h4 < 0 {
		b = F
		c = aY
		d = k
		e = ai
		f = W
		goto a
	}
bx:
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto aj
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ed
	if ed != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[151])))
	aB = Fn4954(m, W, h6, F, ai)
	a = m.M
	if aB == 0 {
		b = F
		c = aY
		d = 0
		e = ai
		f = W
		goto a
	}
	h7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ee = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[126])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[151])))
	ia = m.Env.PyDict_SetItem(m, h8, h9, aB)
	a = m.M
	if ia < 0 {
		b = F
		c = aY
		d = aB
		e = ai
		f = W
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto ak
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eg
	if eg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ak:
	eh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eh {
		goto al
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei
	if ei != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto am
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[151])))
	aO = Fn4955(m, ic)
	a = m.M
	if aO == 0 {
		h = 1
		i = 32
		goto b
	}
	en = 0
	eo = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[126])))
	ie = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[152])))
	ig = m.Env.PyDict_SetItem(m, id, ie, aO)
	a = m.M
	if !(en <= ig) {
		L = aO
		N = 32
		O = 0
		P = en
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ep {
		goto ao
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eq
	if eq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	er = 0
	bB = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[129])))
	es = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[153])))
	ii = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[145])))
	K = Fn4953(m, er, ih, es, es, ii)
	a = m.M
	if K == 0 {
		h = 1
		i = 35
		goto b
	}
	et = 36
	aZ = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[145])))
	il = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[126])))
	im = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[155])))
	aq = Fn4956(m, aZ+748576, ij, ik, il, im)
	a = m.M
	if aq == 0 {
		L = K
		N = et
		O = 0
		P = er
		goto d
	}
	in = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ip = m.G11
	iq = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[156])))
	if io != ip {
		goto by
	}
	ir = m.Env.PyDict_SetItem(m, K, eu, aq)
	a = m.M
	ev = ir
bz:
	ew = 0
	if ew <= ev {
		goto bA
	}
	b = K
	c = et
	d = 0
	e = ew
	f = aq
	goto a
by:
	is = m.Env.PyObject_SetItem(m, K, eu, aq)
	a = m.M
	ev = is
	goto bz
bA:
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ex {
		goto ap
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ey
	if ey != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ap:
	ez = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[129])))
	iu = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[153])))
	eA = 35
	iv = m.G8
	aC = Fn4954(m, iv, iu, it, K)
	a = m.M
	if aC == 0 {
		eB = 0
		L = K
		N = eA
		O = eB
		P = eB
		goto d
	}
	iw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	eC = 0
	eD = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[126])))
	iy = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[153])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, aC)
	a = m.M
	if !(eC <= iz) {
		b = K
		c = eA
		d = 0
		e = eC
		f = aC
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[153])))
	aP = Fn4955(m, iB)
	a = m.M
	if aP == 0 {
		h = 1
		i = 40
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aP
	eI = 40
	bC = 0
	s = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if s == bC {
		ar = aP
		as = eI
		at = bC
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
as:
	eL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eL {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eL + 1
bB:
	G = Fn4951(m, s)
	a = m.M
	if G == 0 {
		f5 = eI
		f6 = bC
		bE = s
		goto M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eM {
		goto at
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eN
	if eN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	X = Fn4952(m, G)
	a = m.M
	if X == 0 {
		v = 40
		w = 0
		x = G
		y = s
		goto c
	}
	bf = 40
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[157])))
	iC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[145])))
	aj = Fn4953(m, X, G, eP, eP, iC)
	a = m.M
	if aj == 0 {
		b = X
		c = bf
		d = 0
		e = G
		f = s
		goto a
	}
	if G == s {
		goto bC
	}
	iD = m.G1
	iE = m.Env.PyDict_SetItemString(m, aj, iD+84701, s)
	a = m.M
	if iE < 0 {
		b = X
		c = bf
		d = aj
		e = G
		f = s
		goto a
	}
bC:
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eQ {
		goto au
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	if eR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[157])))
	aD = Fn4954(m, X, iG, G, aj)
	a = m.M
	if aD == 0 {
		L = X
		N = bf
		O = aj
		P = G
		goto d
	}
	iH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	eS = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[126])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[157])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, aD)
	a = m.M
	if iK < 0 {
		b = X
		c = bf
		d = aj
		e = G
		f = aD
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	eV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eV {
		goto aw
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eW
	if eW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eX {
		goto ax
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eY
	if eY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto ay
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[153])))
	aQ = Fn4955(m, iM)
	a = m.M
	if aQ == 0 {
		h = 1
		i = 44
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aQ
	t = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if t == 0 {
		f2 = 44
		f3 = aQ
		goto br
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
az:
	e3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e3 + 1
bD:
	bg = 44
	H = Fn4951(m, t)
	a = m.M
	if H == 0 {
		bi = t
		bG = bg
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e4 {
		goto aA
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e5
	if e5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	Y = Fn4952(m, H)
	a = m.M
	if Y == 0 {
		ar = t
		as = bg
		at = H
		goto f
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[158])))
	iN = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[145])))
	ak = Fn4953(m, Y, H, e7, e7, iN)
	a = m.M
	if ak == 0 {
		L = t
		N = bg
		O = H
		P = Y
		goto d
	}
	if H == t {
		goto bE
	}
	iO = m.G1
	iP = m.Env.PyDict_SetItemString(m, ak, iO+84701, t)
	a = m.M
	if iP < 0 {
		b = t
		c = bg
		d = H
		e = Y
		f = ak
		goto a
	}
bE:
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e8 {
		goto aB
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e9
	if e9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[158])))
	aE = Fn4954(m, Y, iR, H, ak)
	a = m.M
	if aE == 0 {
		v = 44
		w = H
		x = Y
		y = ak
		goto c
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	fa = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[126])))
	iU = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[158])))
	iV = m.Env.PyDict_SetItem(m, iT, iU, aE)
	a = m.M
	if !(0 <= iV) {
		b = aE
		c = 44
		d = H
		e = Y
		f = ak
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aC:
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto aD
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fe
	if fe != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	ff = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[153])))
	aR = Fn4955(m, iX)
	a = m.M
	if aR == 0 {
		h = 1
		i = 48
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aR
	u = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if u == 0 {
		an = 48
		ao = aR
		ap = 0
		goto h
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto aG
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aG:
	fl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fl {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fl + 1
bF:
	bD = 48
	I = Fn4951(m, u)
	a = m.M
	if I == 0 {
		bF = bD
		bh = u
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	Z = Fn4952(m, I)
	a = m.M
	if Z == 0 {
		v = bD
		w = 0
		x = u
		y = I
		goto c
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[159])))
	iY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[145])))
	al = Fn4953(m, Z, I, fp, fp, iY)
	a = m.M
	if al == 0 {
		v = bD
		w = Z
		x = u
		y = I
		goto c
	}
	if I == u {
		goto bG
	}
	iZ = m.G1
	i0 = m.Env.PyDict_SetItemString(m, al, iZ+84701, u)
	a = m.M
	if !(0 <= i0) {
		b = al
		c = 48
		d = Z
		e = u
		f = I
		goto a
	}
bG:
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	fs = 48
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[159])))
	aF = Fn4954(m, Z, i2, I, al)
	a = m.M
	if aF == 0 {
		b = al
		c = fs
		d = Z
		e = 0
		f = I
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	ft = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[126])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[159])))
	i6 = m.Env.PyDict_SetItem(m, i4, i5, aF)
	a = m.M
	if i6 < 0 {
		b = al
		c = fs
		d = Z
		e = aF
		f = I
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aK:
	fy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fy {
		goto aL
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fz
	if fz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	fA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fA {
		goto aM
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fB
	if fB != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[153])))
	aS = Fn4955(m, i8)
	a = m.M
	if aS == 0 {
		h = 1
		i = 52
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aS
	l = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if l == 0 {
		aU = 52
		aV = aS
		goto l
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fC {
		goto aN
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fD
	if fD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aN:
	fE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fE + 1
bH:
	J = Fn4951(m, l)
	a = m.M
	if J == 0 {
		an = 52
		ao = l
		ap = l
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto aO
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	if fG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aO:
	a0 = 52
	aa = Fn4952(m, J)
	a = m.M
	if aa == 0 {
		ar = J
		as = a0
		at = l
		goto f
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[160])))
	i9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[145])))
	am = Fn4953(m, aa, J, fI, fI, i9)
	a = m.M
	if am == 0 {
		b = J
		c = a0
		d = l
		e = 0
		f = aa
		goto a
	}
	if J == l {
		goto bI
	}
	ja = m.G1
	jb = m.Env.PyDict_SetItemString(m, am, ja+84701, l)
	a = m.M
	if jb < 0 {
		b = J
		c = a0
		d = l
		e = am
		f = aa
		goto a
	}
bI:
	fJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aP:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[160])))
	aG = Fn4954(m, aa, jd, J, am)
	a = m.M
	if aG == 0 {
		b = J
		c = a0
		d = 0
		e = am
		f = aa
		goto a
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	fL = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[126])))
	jg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[160])))
	jh = m.Env.PyDict_SetItem(m, jf, jg, aG)
	a = m.M
	if jh < 0 {
		b = J
		c = a0
		d = aG
		e = am
		f = aa
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fM {
		goto aQ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fN
	if fN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aQ:
	fO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fO {
		goto aR
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fP
	if fP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	fQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aS:
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	a1 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[161])))
	jj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[145])))
	jk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[126])))
	jl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[162])))
	aH = Fn4956(m, a1+748592, ji, jj, jk, jl)
	a = m.M
	if aH == 0 {
		h = 1
		i = 56
		goto b
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	fU = 0
	fV = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[126])))
	jo = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[161])))
	jp = m.Env.PyDict_SetItem(m, jn, jo, aH)
	a = m.M
	if !(fU <= jp) {
		L = aH
		N = 56
		O = 0
		P = fU
		goto d
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto g
	}
	fY = 0
	fZ = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[126])))
	jr = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[163])))
	js = m.Env.PyDict_SetItem(m, jq, jr, aT)
	a = m.M
	if !(fY <= js) {
		L = aT
		N = 1
		O = 0
		P = fY
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f0 {
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f1
	if f1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto e
aZ:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx != 0 {
		goto e
	}
	jy = m.G1
	jz = m.G3
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	m.Env.PyErr_SetString(m, jA, jy+42303)
	a = m.M
	goto e
a1:
	gk = 0
	goto a2
}
func Fn6116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, hQ, b, c, cA, cB, d, cC, cD, hR, bL, bM, cE, cF, cG, hS int32
	var hT, F, cH, cI, cJ, cK, cL, cM, cN, cO, bc, cP, o, aN, hU, bd int32
	var hV, cQ, cR, be, hW, hX, hY, cS, cT, hZ, h0, cU, h1, h2, bf, cV int32
	var cW, cX, cY, cZ, c0, e, h3, c1, R, h4, h5, h6, c2, c3, c4, c5 int32
	var bg, bN, h7, h8, h9, c6, c7, ia, ib, G, c8, c9, bO, ic, da, id int32
	var db, ie, ig, H, dc, dd, de, ih, bP, ii, aO, df, dg, ij, ik, il int32
	var dh, bQ, di, dj, af, im, in, io, dk, dl, dm, bh, bR, ip, iq, ir int32
	var dn, do, is, it, I, dp, dq, dr, ds, iu, dt, iv, du, iw, ix, s int32
	var dv, dw, dx, dy, iy, bS, iz, aP, dz, dA, iA, iB, iC, dB, z, dC int32
	var dD, iD, iE, dE, aw, dF, dG, bT, iF, iG, bU, bV, dH, dI, dJ, dK int32
	var ag, dL, ax, dM, iH, iI, ah, dN, iJ, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, bW, dX, dY, dZ, aQ, iK, iL, iM, bi, bX, d0, d1, d2, d3 int32
	var aR, d4, d5, d6, bj, bk, d7, d8, bY, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ai, iN, iO, iP, ei, ej, ek, bl, bZ, iQ, iR, iS, el, em int32
	var iT, iU, J, en, eo, ep, iV, eq, iW, er, iX, iY, t, es, et, eu int32
	var A, iZ, ev, b0, b1, i0, i1, ew, i2, i3, i4, i5, ex, bm, ey, ez int32
	var eA, eB, eC, eD, aS, aT, aU, aV, eE, S, i6, i7, bn, b2, eF, eG int32
	var eH, eI, aj, eJ, aW, eK, i8, i9, ak, eL, ay, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, az, ja, jb, jc, aA, aX, eV, eW, b3, b4, eX, eY int32
	var T, al, bo, bp, bq, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, b5, fb, p, jd, fc, je, fd, jf, jg, u, fe, ff, jh, ji, fg int32
	var fh, fi, br, jj, fj, w, b6, fk, fl, fm, x, y, jk, jl, fn, aB int32
	var jm, b7, fo, b8, fp, b9, fq, jn, ca, cb, fr, fs, jo, jp, jq, ft int32
	var fu, fv, fw, fx, fy, fz, jr, fA, js, fB, jt, ju, fC, fD, fE, fF int32
	var q, fG, fH, jv, fI, jw, fJ, jx, jy, r, bs, aY, jz, fK, jA, jB int32
	var jC, fL, jD, jE, fM, jF, fN, fO, fP, fQ, am, cc, fR, jG, jH, cd int32
	var ce, fS, fT, jI, bt, bu, aZ, cf, cg, K, fU, fV, fW, fX, ch, B int32
	var C, jJ, D, fY, fZ, f0, E, f1, f2, jK, jL, f3, ci, f4, f5, jM int32
	var f6, jN, f7, jO, jP, f8, f9, ga, gb, gc, gd, ge, a0, jQ, jR, gf int32
	var cj, a1, jS, gg, gh, gi, gj, bv, bw, gk, gl, an, gm, ck, gn, gp int32
	var gq, gr, bx, by, bz, g, gs, jT, jU, gt, gu, cl, gv, jV, gw, cm int32
	var gx, gy, a2, jW, jX, jY, jZ, cn, gz, gA, j0, j1, j2, co, gB, cp int32
	var gC, gD, gE, v, gF, gG, j3, cq, cr, gH, gI, j4, j5, gJ, gK, gL int32
	var L, gM, gN, gO, N, gP, gQ, j6, j7, gR, gS, bA, j8, j9, gT, cs int32
	var gU, O, ka, ct, kb, kc, gV, gW, gX, gY, gZ, g0, kd, g1, g2, ke int32
	var kf, kg, U, V, a3, a4, a5, a6, g3, g4, a7, ao, a8, g5, g6, g7 int32
	var aC, aD, aE, aF, aG, g8, g9, ha, hb, hc, hd, he, W, X, Y, Z int32
	var hf, hg, hh, ap, aq, ar, as, hi, bB, cu, cv, cw, cx, cy, hj, hk int32
	var hl, cz, bC, bD, bE, bF, bG, hm, hn, aa, ab, ac, ad, ho, hp, f int32
	var h, i, j, k, l, n, bH, hq, hr, hs, at, aH, aI, P, Q, aJ int32
	var aK, bI, ht, hu, hv, hw, hx, hy, hz, aL, a9, ba, bb, aM, hA, hB int32
	var bJ, hC, hD, hE, hF, hG, hH, hI, hJ, hK, bK, kh, ki, kj, hL, hM int32
	var hN, hO, hP, au, av int32
	var kk int64
	_, _, _, _, _, _ = hY, jC, jZ, j2, kg, kj
	ae = 0
	hQ = m.G0
	b = hQ - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == ae {
		au = b
		av = ae
		goto g
	}
	cA = 1
	if cA < l2 {
		goto a5
	}
	cB = cA
a6:
	d = m.Env.PyTuple_FromArray(m, l1+4, cB+-1)
	a = m.M
	if d != 0 {
		goto a7
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		au = b
		av = ae
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD == 0 {
		hI = b
		hJ = ae
		hK = c
		goto O
	}
	au = b
	av = ae
g:
	m.G0 = au + 144
	return av
b:
	hL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hL {
		goto P
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hM
	if hM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hN {
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hO
	if hO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	hP = m.G1
	Fn5898(m, hP+75303, 407, hP+1745)
	a = m.M
	au = b
	av = ae
	goto g
R:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK + 104833
	kh = m.G12
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, bK+104287, b+96)
	a = m.M
	goto b
O:
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	au = hI
	av = hJ
	goto g
a7:
	hR = m.G1
	kk = *(*int64)(unsafe.Add(a, uint32(hR)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kk
	if l3 == 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto b
	}
	if bL == 0 {
		goto S
	}
	if l2 == 0 {
		goto a8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
a8:
	cF = 1
	if l2 < cF {
		goto ba
	}
	cG = cF
bb:
	hS = m.G1
	hT = Fn6017(m, l3, l1+l2<<2, b+120, c, b+116, cG, bL, hS+80351, 1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hT < 0 {
		goto bc
	}
	if 0 < l2 {
		o = F
		goto r
	}
	cH = (1 - l2) & 7
	if cH == 0 {
		cM = l2
		goto bd
	}
	cI = l2
	cJ = cH
be:
	if F == 0 {
		goto R
	}
	cK = cI + 1
	cL = cJ + -1
	if cL != 0 {
		cI = cK
		cJ = cL
		goto be
	}
	cM = cK
bd:
	if uint32(l2+6) < 7 {
		o = F
		goto r
	}
	cN = cM + -1
bf:
	if F == 0 {
		goto R
	}
	cO = cN + 8
	if cO != 0 {
		cN = cO
		goto bf
	}
	o = F
r:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	hU = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[165])))
	if hV == aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	cQ = 412
	if bd != -1 {
		goto bg
	}
	cR = 0
	f = b
	h = c
	i = d
	j = aN
	k = cR
	l = cQ
	n = cR
a:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if bH == 0 {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hq {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hr
	if hr != 0 {
		at = f
		aH = h
		aI = i
		P = j
		Q = k
		aJ = l
		aK = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	at = f
	aH = h
	aI = i
	P = j
	Q = k
	aJ = l
	aK = n
h:
	bI = *(*int32)(unsafe.Add(a, uint32(at)+132))
	if bI == 0 {
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ht {
		goto s
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hu
	if hu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
s:
	if P == 0 {
		goto t
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hv {
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hw
	if hw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if Q == 0 {
		goto u
	}
	hx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hx {
		goto u
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hy
	if hy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	hz = m.G1
	Fn5898(m, hz+75303, aJ, hz+1745)
	a = m.M
	aL = at
	a9 = 0
	ba = aH
	bb = aI
	aM = aK
U:
	if aM == 0 {
		goto v
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hA {
		goto v
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hB
	if hB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)+116))
	if bJ == 0 {
		goto w
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hC {
		goto w
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hD
	if hD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
w:
	hE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hE {
		goto V
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hF
	if hF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
V:
	hG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hG {
		au = aL
		av = a9
		goto g
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hH
	if hH != 0 {
		au = aL
		av = a9
		goto g
	}
	hI = aL
	hJ = a9
	hK = ba
	goto O
a5:
	cB = l2
	goto a6
W:
	at = b
	aH = c
	aI = d
	P = hs
	Q = 0
	aJ = 417
	aK = e
	goto h
x:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h3)+84))
	if c1&268435456 == 0 {
		goto bh
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	if R != 0 {
		goto bi
	}
	h4 = m.G1
	h5 = m.G6
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	m.Env.PyErr_SetString(m, h6, h4+43478)
	a = m.M
	c2 = 0
	at = b
	aH = c
	aI = d
	P = c2
	Q = c2
	aJ = 417
	aK = e
	goto h
X:
	c0 = 0
	f = b
	h = c
	i = d
	j = c0
	k = cY
	l = cZ
	n = c0
	goto a
T:
	if bd == 0 {
		goto bj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cV {
		e = bf
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cV + 1
	e = bf
	goto x
bg:
	if bd < 2 {
		goto T
	}
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[166])))
	cU = 0
	h1 = m.G40
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	Fn5932(m, h2, h0, cU)
	a = m.M
	cY = cU
	cZ = cQ
	goto X
bc:
	if F == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 104833
	hW = m.G12
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, be+104287, b)
	a = m.M
	goto b
S:
	if l2 < 1 {
		goto bk
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	o = bc
	goto r
ba:
	cG = l2
	goto bb
bj:
	cW = 0
	cX = m.Env.PyList_New(m, cW)
	a = m.M
	if cX != 0 {
		e = cX
		goto x
	}
	cY = cW
	cZ = 414
	goto X
i:
	if aa == 0 {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ho {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hp
	if hp != 0 {
		f = b
		h = c
		i = d
		j = ab
		k = ac
		l = ad
		n = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = b
	h = c
	i = d
	j = ab
	k = ac
	l = ad
	n = e
	goto a
Y:
	hm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hm {
		aa = bC
		ab = bE
		ac = bF
		ad = bG
		goto i
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hn
	if hn != 0 {
		aa = bC
		ab = bE
		ac = bF
		ad = bG
		goto i
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aa = bC
	ab = bE
	ac = bF
	ad = bG
	goto i
Z:
	cz = 0
	bC = cz
	bD = hl
	bE = cz
	bF = cz
	bG = 417
	goto Y
aa:
	hj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	if cv == 0 {
		aa = cu
		ab = cw
		ac = cx
		ad = cy
		goto i
	}
	bC = cu
	bD = cv
	bE = cw
	bF = cx
	bG = cy
	goto Y
c:
	hi = 0
	bB = ap
	cu = hi
	cv = hi
	cw = aq
	cx = ar
	cy = as
	goto aa
ac:
	hh = 0
	ap = hf
	aq = hh
	ar = hh
	as = hg
	goto c
d:
	if W == 0 {
		f = b
		h = c
		i = d
		j = X
		k = Y
		l = Z
		n = e
		goto a
	}
	ap = W
	aq = X
	ar = Y
	as = Z
	goto c
ad:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	W = ha
	X = hc
	Y = hd
	Z = he
	goto d
j:
	g8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g8 {
		W = aC
		X = aE
		Y = aF
		Z = aG
		goto d
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g9
	if g9 != 0 {
		W = aC
		X = aE
		Y = aF
		Z = aG
		goto d
	}
	ha = aC
	hb = aD
	hc = aE
	hd = aF
	he = aG
	goto ad
e:
	fb = 0
	p = m.Env.PyList_New(m, fb)
	a = m.M
	if p != 0 {
		goto bm
	}
	f = b
	h = c
	i = d
	j = 0
	k = fb
	l = 422
	n = e
	goto a
y:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto e
ae:
	i6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	i7 = m.G21
	if i6 == i7 {
		goto bn
	}
	aj = 0
	eJ = b + 124
	aW = S
	eK = -2147483647
bo:
	i8 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	i9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[167])))
	if ak == 0 {
		eT = aj
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eL + 1
bq:
	ay = m.Env.PyObject_Vectorcall(m, aW, eJ, eK, ak)
	a = m.M
	if aj == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eO {
		goto af
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eP
	if eP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	if ay != 0 {
		goto br
	}
	eT = eS
bp:
	eU = 0
	aa = eT
	ab = eU
	ac = eU
	ad = 417
	goto i
bh:
	if c1&134217728 == 0 {
		goto bs
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 0 {
		goto bt
	}
	im = m.G1
	in = m.G6
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetString(m, io, im+43478)
	a = m.M
	ef = dj
bu:
	f = b
	h = c
	i = d
	j = 0
	k = ef
	l = 419
	n = e
	goto a
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c3 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c4 = b + 124
	c5 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[168])))
	bN = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[169])))
	if bN != h7 {
		goto bw
	}
	c6 = 24
bx:
	c7 = *(*int32)(unsafe.Add(a, uint32(bg+c6)))
	if c7 == 0 {
		goto ah
	}
	ia = m.T0[c7].(func(*base.Module, int32, int32, int32, int32) int32)(m, bg, c4, -2147483646, 0)
	a = m.M
	G = ia
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	if G == bO {
		hs = bO
		goto W
	}
	ic = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[170])))
	id = *(*int32)(unsafe.Add(a, uint32(G)+4))
	db = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if db == 0 {
		goto bz
	}
	ie = m.T0[db].(func(*base.Module, int32, int32) int32)(m, G, da)
	a = m.M
	H = ie
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = H
	if H == 0 {
		hl = G
		goto Z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	de = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[171])))
	bP = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[172])))
	ii = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bP, ii)
	a = m.M
	if aO == 0 {
		goto bB
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	S = aO
	goto ae
ah:
	ib = m.Env.PyObject_VectorcallDict(m, bg, c4, int32(-2147483646), int32(0))
	a = m.M
	G = ib
	goto by
bw:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+85)))
	if h8&8 == 0 {
		goto ah
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	c6 = h9
	goto bx
bz:
	ig = m.Env.PyObject_GetAttr(m, G, da)
	a = m.M
	H = ig
	goto bA
bB:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ak
	}
	ij = m.G16
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dg, ik)
	a = m.M
	if il != 0 {
		goto bD
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = dh
bE:
	f = b
	h = c
	i = d
	j = 0
	k = di
	l = 417
	n = e
	goto a
ak:
	bQ = Fn5901(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	if bQ != 0 {
		S = bQ
		goto ae
	}
	di = 0
	goto bE
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
al:
	eE = 0
	ap = s
	aq = eE
	ar = eE
	as = 419
	goto c
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ai != 0 {
		goto bF
	}
	iN = m.G1
	iO = m.G6
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.Env.PyErr_SetString(m, iP, iN+43478)
	a = m.M
	f = b
	h = c
	i = d
	j = aN
	k = 0
	l = 421
	n = e
	goto a
bG:
	eg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eg {
		goto e
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eh
	if eh == 0 {
		b5 = bj
		goto y
	}
	goto e
bt:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dk + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dl = b + 124
	dm = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[168])))
	bR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[169])))
	if bR != ip {
		goto bI
	}
	dn = 24
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(bh+dn)))
	if do == 0 {
		goto am
	}
	is = m.T0[do].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, dl, -2147483646, 0)
	a = m.M
	I = is
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	dr = 0
	ds = 419
	if I != 0 {
		goto bL
	}
	f = b
	h = c
	i = d
	j = 0
	k = dr
	l = ds
	n = e
	goto a
am:
	it = m.Env.PyObject_VectorcallDict(m, bh, dl, int32(-2147483646), int32(0))
	a = m.M
	I = it
	goto bK
bI:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+85)))
	if iq&8 == 0 {
		goto am
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	dn = ir
	goto bJ
bL:
	iu = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[170])))
	iv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if du == 0 {
		goto bM
	}
	iw = m.T0[du].(func(*base.Module, int32, int32) int32)(m, I, dt)
	a = m.M
	s = iw
bN:
	if s != 0 {
		goto bO
	}
	f = b
	h = c
	i = d
	j = 0
	k = dr
	l = ds
	n = e
	goto a
bM:
	ix = m.Env.PyObject_GetAttr(m, I, dt)
	a = m.M
	s = ix
	goto bN
bO:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dx
	dy = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[171])))
	bS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[172])))
	iz = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bS, iz)
	a = m.M
	if aP == dx {
		goto bP
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dz {
		z = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dz + 1
	z = aP
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dC + 1
bQ:
	dD = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	dE = 0
	aw = m.Env.PyObject_VectorcallMethod(m, iE, b+120, int32(-2147483646), dE)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	bT = 419
	if aw == 0 {
		ap = s
		aq = z
		ar = dE
		as = bT
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iG = m.G21
	if iF == iG {
		goto bR
	}
	ag = 0
	dL = b + 124
	ax = z
	dM = -2147483647
bS:
	iH = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	iI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[167])))
	if ah == 0 {
		dX = aw
		dY = ag
		dZ = ax
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dN {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dN + 1
bU:
	iJ = m.Env.PyObject_Vectorcall(m, ax, dL, dM, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iJ
	if ag == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dU {
		goto at
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV
	if dV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dW != 0 {
		goto bV
	}
	bW = 0
	dX = bW
	dY = bW
	dZ = bW
bT:
	bB = s
	cu = dX
	cv = dY
	cw = dZ
	cx = 0
	cy = bT
	goto aa
bP:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bW
	}
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dA, iB)
	a = m.M
	if iC == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dB = Fn5901(m, bS)
	a = m.M
	if dB == 0 {
		goto al
	}
	z = dB
	goto ap
bR:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dH + 1
bX:
	dI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dI {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dI + 1
bY:
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto au
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ag = bV
	dL = b + 120
	ax = bU
	dM = 2
	goto bS
bV:
	aQ = m.Env.PyDict_Copy(m, c)
	a = m.M
	if aQ == 0 {
		hf = s
		hg = bT
		goto ac
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iL = m.G21
	if iK == iL {
		goto bZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aR = s
	d4 = iM
	d5 = b + 124
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	bj = m.Env.PyObject_VectorcallDict(m, aR, d5, d6, aQ)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk == 0 {
		goto B
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d7 {
		goto B
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d8
	if d8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	d9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d9 {
		goto av
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ea
	if ea != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	if bj != 0 {
		goto bG
	}
	ef = 0
	goto bu
bZ:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0 + 1
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d1 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d1 + 1
b2:
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto ay
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	aR = bX
	d4 = bi
	d5 = b + 120
	d6 = 2
	goto b0
bF:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ej = b + 124
	ek = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[168])))
	bZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[169])))
	if bZ != iQ {
		goto b4
	}
	el = 24
b5:
	em = *(*int32)(unsafe.Add(a, uint32(bl+el)))
	if em == 0 {
		goto az
	}
	iT = m.T0[em].(func(*base.Module, int32, int32, int32, int32) int32)(m, bl, ej, -2147483646, 0)
	a = m.M
	J = iT
b6:
	en = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	if J != 0 {
		goto b7
	}
	ep = 0
	f = b
	h = c
	i = d
	j = ep
	k = ep
	l = 421
	n = e
	goto a
az:
	iU = m.Env.PyObject_VectorcallDict(m, bl, ej, int32(-2147483646), int32(0))
	a = m.M
	J = iU
	goto b6
b4:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+85)))
	if iR&8 == 0 {
		goto az
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bZ)+28))
	el = iS
	goto b5
b7:
	iV = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[170])))
	iW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if er == 0 {
		goto b8
	}
	iX = m.T0[er].(func(*base.Module, int32, int32) int32)(m, J, eq)
	a = m.M
	t = iX
b9:
	if t != 0 {
		goto ca
	}
	es = 0
	aS = es
	aT = J
	aU = es
	aV = 421
k:
	aC = aS
	aD = aT
	aE = aU
	aF = 0
	aG = aV
	goto j
b8:
	iY = m.Env.PyObject_GetAttr(m, J, eq)
	a = m.M
	t = iY
	goto b9
ca:
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	A = m.Env.PyDict_Copy(m, c)
	a = m.M
	if A == 0 {
		f = b
		h = c
		i = d
		j = t
		k = 0
		l = 421
		n = e
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+64))
	if ev == 0 {
		goto cb
	}
	b0 = 421
	b1 = 0
	i0 = m.G1
	i1 = m.Env.Py_EnterRecursiveCall(m, i0+11065)
	a = m.M
	if i1 != 0 {
		aS = b1
		aT = A
		aU = t
		aV = b0
		goto k
	}
	ew = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, t, d, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ew != 0 {
		bm = ew
		goto aC
	}
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 != 0 {
		aS = b1
		aT = A
		aU = t
		aV = b0
		goto k
	}
	i3 = m.G1
	i4 = m.G19
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+43629)
	a = m.M
	aS = b1
	aT = A
	aU = t
	aV = b0
	goto k
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eC {
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eD
	if eD != 0 {
		goto e
	}
	b5 = bm
	goto y
cb:
	ex = m.Env.PyObject_Call(m, t, d, A)
	a = m.M
	if ex != 0 {
		bm = ex
		goto aC
	}
	aS = 0
	aT = A
	aU = t
	aV = 421
	goto k
bn:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eF {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eF + 1
cc:
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eG + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	aj = b2
	eJ = b + 120
	aW = bn
	eK = 2
	goto bo
br:
	az = m.Env.PyDict_Copy(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	if az == 0 {
		hl = ay
		goto Z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = m.G21
	if ja == jb {
		goto ce
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	T = 0
	al = jc
	bo = b + 124
	bp = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	bq = m.Env.PyObject_VectorcallDict(m, al, bo, bp, az)
	a = m.M
	if T == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	if bq == e8 {
		hs = e5
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e9 {
		goto e
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fa
	if fa != 0 {
		goto e
	}
	b5 = bq
	goto y
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eV {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV + 1
cf:
	eW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eW {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	b3 = 2
	b4 = b + 120
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		T = aX
		al = aA
		bo = b4
		bp = b3
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		T = aX
		al = aA
		bo = b4
		bp = b3
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = aX
	al = aA
	bo = b4
	bp = b3
	goto C
bm:
	jd = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[175])))
	je = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fd == 0 {
		goto ch
	}
	jf = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, o, fc)
	a = m.M
	u = jf
ci:
	fe = 422
	if u == 0 {
		hf = p
		hg = fe
		goto ac
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jh = m.G32
	if ff == jh {
		goto cj
	}
	ji = m.G31
	if ff != ji {
		goto ck
	}
cj:
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fg {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fg + 1
cl:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	w = u
	b6 = fh
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto aJ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fl
	if fl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	fm = 0
	x = fm
	y = fm
cn:
	if b6 != 0 {
		goto co
	}
	jk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jl = m.G32
	fn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jk != jl {
		goto cp
	}
	if fn <= aB {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(jm+aB<<2)))
	fo = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fo < 1073741824 {
		b9 = b7
		fq = fo
		goto aK
	}
	ca = aB
	cb = b7
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca + 1
	g = cb
cq:
	gs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jT = m.G31
	if gs == jT {
		goto cr
	}
	jU = m.G32
	if gs != jU {
		goto cs
	}
	gt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gt != 2 {
		a2 = gt
		goto aM
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gv {
		gw = gu
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gv + 1
	jV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gw = jV
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gx {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gD {
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE == 0 {
		gL = g
		goto aO
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y == 0 {
		goto E
	}
	gM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gM {
		goto E
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gN
	if gN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gO
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == gO {
		goto F
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto F
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gQ
	if gQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j7 = m.G27
	if j6 != j7 {
		goto cv
	}
	gR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gR {
		bA = L
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gR + 1
	bA = L
aP:
	j8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j9 = m.G27
	if j8 != j9 {
		goto cw
	}
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gT + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	gU = N
cy:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	if O == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = gU
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ka <= ct {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ct + 1
	kb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+ct<<2))) = O
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	x = N
	y = L
	goto cn
ch:
	jg = m.Env.PyObject_GetAttr(m, o, fc)
	a = m.M
	u = jg
	goto ci
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = -1
	fi = 0
	br = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if br == 0 {
		aC = p
		aD = u
		aE = 0
		aF = fi
		aG = 422
		goto j
	}
	jj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jj)+112))
	if fj != 0 {
		w = br
		b6 = fj
		goto cm
	}
	aC = p
	aD = u
	aE = br
	aF = fi
	aG = 422
	goto j
n:
	if ao == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	g7 = 422
	if a7 == 0 {
		W = p
		X = w
		Y = a8
		Z = g7
		goto d
	}
	aC = p
	aD = a7
	aE = w
	aF = a8
	aG = g7
	goto j
H:
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g3 {
		a7 = a3
		ao = a4
		a8 = a6
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g4
	if g4 != 0 {
		a7 = a3
		ao = a4
		a8 = a6
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a7 = a3
	ao = a4
	a8 = a6
	goto n
f:
	if y == 0 {
		a7 = U
		ao = x
		a8 = V
		goto n
	}
	a3 = U
	a4 = x
	a5 = y
	a6 = V
	goto H
aR:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto aS
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	kd = Fn6026(m)
	a = m.M
	if kd != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	g1 = m.G1
	if cr != 0 {
		goto cC
	}
	g2 = 21920
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	ke = m.G22
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, g1+45284, b+64)
	a = m.M
cB:
	U = 0
	V = 0
	goto f
cE:
	gX = 0
	a3 = gX
	a4 = N
	a5 = L
	a6 = gX
	goto H
l:
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		goto aT
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fv
	if fv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	if y == 0 {
		goto I
	}
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto I
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if x == 0 {
		goto J
	}
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto J
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	jr = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[175])))
	js = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(js)+76))
	if fB == 0 {
		goto cF
	}
	jt = m.T0[fB].(func(*base.Module, int32, int32, int32) int32)(m, o, fA, p)
	a = m.M
	fC = jt
cG:
	fD = 0
	if fC < fD {
		bx = p
		by = fD
		bz = fe
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fE {
		goto aU
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fF
	if fF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto cH
	}
	fG = 0
	f = b
	h = c
	i = d
	j = fG
	k = fG
	l = 423
	n = e
	goto a
co:
	fr = m.T0[b6].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if fr != 0 {
		g = fr
		goto cq
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto l
	}
	jo = m.G23
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = Fn5933(m, fs, jp)
	a = m.M
	if jq != 0 {
		goto cI
	}
	ft = 0
	U = ft
	V = ft
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(b9))) = fq + 1
	jn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ca = jn
	cb = b9
	goto aL
cp:
	if fn <= aB {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w+16+aB<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fp {
		ca = aB
		cb = b8
		goto aL
	}
	b9 = b8
	fq = fp
	goto aK
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cF:
	ju = m.Env.PyObject_SetAttr(m, o, fA, p)
	a = m.M
	fC = ju
	goto cG
o:
	ap = bx
	aq = 0
	ar = by
	as = bz
	goto c
cH:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fH
	jv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[176])))
	jw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fJ == fH {
		goto cJ
	}
	jx = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, o, fI)
	a = m.M
	r = jx
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	bs = 0
	aY = 423
	if r == bs {
		bx = q
		by = bs
		bz = aY
		goto o
	}
	jz = m.G5
	if r != jz {
		goto cL
	}
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK + 16426
	jA = m.G4
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, fK+104538, b+80)
	a = m.M
	ap = q
	aq = 0
	ar = bs
	as = aY
	goto c
cJ:
	jy = m.Env.PyObject_GetAttr(m, o, fI)
	a = m.M
	r = jy
	goto cK
cL:
	fL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jD = m.G11
	jE = m.G1
	if fL == jD {
		goto cM
	}
	fM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[177])))
	jF = m.G33
	if fL != jF {
		goto cN
	}
cM:
	fN = m.Env.PyDict_Size(m, r)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	if fO <= 1073741823 {
		goto cO
	}
	aZ = r
	cf = 1
	cg = fN
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	if aZ == 0 {
		bx = q
		by = bs
		bz = aY
		goto o
	}
	K = aZ
	fU = cf
	fV = cg
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aW
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aW:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jJ = Fn6056(m, K, fV, b+140, b+136, b+132, fU)
	a = m.M
	switch jJ + 1 {
	case 0:
		goto cQ
	case 1:
		goto cR
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto L
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fY {
		goto L
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fZ
	if fZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f0
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == f0 {
		goto M
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f1 {
		goto M
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f2
	if f2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G27
	if jK != jL {
		goto cS
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f3 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	a0 = D
cU:
	jQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jR = m.G27
	if jQ != jR {
		goto cV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	a1 = E
cX:
	jS = m.Env.PyDict_SetItem(m, q, a0, a1)
	a = m.M
	if jS != 0 {
		goto N
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gg {
		goto aX
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gh
	if gh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gi {
		B = E
		C = D
		goto K
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gj
	if gj != 0 {
		B = E
		C = D
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	B = E
	C = D
	goto K
aY:
	K = am
	fU = fQ
	fV = 0
	goto cP
cN:
	if fM == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	fQ = 0
	am = m.Env.PyObject_VectorcallMethod(m, fM, b+120, int32(-2147483647), fQ)
	a = m.M
	if am != 0 {
		goto cZ
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cc
	ap = q
	aq = cc
	ar = cc
	as = aY
	goto c
cO:
	fP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = fO + fP
	aZ = r
	cf = fP
	cg = fN
	goto aV
p:
	aZ = bt
	cf = 0
	cg = bu
	goto aV
cY:
	jI = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bt = jI
	bu = 0
	goto p
cZ:
	fR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jG = m.G31
	if fR == jG {
		goto aY
	}
	jH = m.G32
	if fR == jH {
		goto aY
	}
	cd = m.Env.PyObject_GetIter(m, am)
	a = m.M
	ce = 0
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fS {
		bt = cd
		bu = ce
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		bt = cd
		bu = ce
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bt = cd
	bu = ce
	goto p
q:
	gm = 423
	ck = 0
	if an == ck {
		W = q
		X = K
		Y = ck
		Z = gm
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gn {
		W = q
		X = K
		Y = ck
		Z = gm
		goto d
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gp
	gq = 423
	gr = 0
	if gp != 0 {
		W = q
		X = K
		Y = gr
		Z = gq
		goto d
	}
	ha = q
	hb = an
	hc = K
	hd = gr
	he = gq
	goto ad
aZ:
	gk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gk {
		an = bv
		goto q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gl
	if gl != 0 {
		an = bv
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	an = bv
	goto q
N:
	bv = E
	bw = D
	goto aZ
cQ:
	if C == 0 {
		an = B
		goto q
	}
	bv = B
	bw = C
	goto aZ
cR:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	Fn5873(m, C)
	a = m.M
	Fn5873(m, B)
	a = m.M
	jM = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[176])))
	jN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(jN)+76))
	if f7 == 0 {
		goto c0
	}
	jO = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, o, f6, q)
	a = m.M
	f8 = jO
c1:
	f9 = 0
	if f8 < f9 {
		bx = q
		by = f9
		bz = aY
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ga {
		goto a1
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gb
	if gb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		aL = b
		a9 = gc
		ba = c
		bb = d
		aM = e
		goto U
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	aL = b
	a9 = ge
	ba = c
	bb = d
	aM = e
	goto U
cS:
	ci = m.Env.PyObject_Str(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if ci != 0 {
		a0 = ci
		goto cU
	}
	goto N
c0:
	jP = m.Env.PyObject_SetAttr(m, o, f6, q)
	a = m.M
	f8 = jP
	goto c1
cV:
	cj = m.Env.PyObject_Str(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	if cj == 0 {
		goto N
	}
	a1 = cj
	goto cX
aO:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	goto m
cs:
	v = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if v != 0 {
		goto c2
	}
	U = g
	V = 0
	goto f
c3:
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	gB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gB {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gB + 1
c4:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	gC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gC + 1
	goto aN
aM:
	if a2 < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jW = m.G1
	jX = m.G22
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_Format(m, jY, jW+104371, b+32)
	a = m.M
	U = g
	V = 0
	goto f
cr:
	gy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gy == 2 {
		goto c3
	}
	a2 = gy
	goto aM
c5:
	cn = 0
	if a2 < cn {
		U = g
		V = cn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	gz = m.G1
	if a2 == 1 {
		goto c6
	}
	gA = 21920
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz + gA
	j0 = m.G22
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_Format(m, j1, gz+45284, b+48)
	a = m.M
	U = g
	V = cn
	goto f
c6:
	gA = 104833
	goto c7
c2:
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gF {
		goto a2
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gG
	if gG != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a2:
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	if cr == 0 {
		gY = 0
		goto aR
	}
	gH = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	if gH == 0 {
		gY = 1
		goto aR
	}
	gI = 0
	j4 = m.T0[cq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	j5 = Fn6023(m, j4, 2)
	a = m.M
	if j5 < gI {
		U = gI
		V = v
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto m
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		goto m
	}
	gL = v
	goto aO
a3:
	goto cE
cv:
	gS = m.Env.PyObject_Str(m, L)
	a = m.M
	if gS == 0 {
		goto a3
	}
	bA = gS
	goto aP
cz:
	kc = m.Env.PyList_Append(m, p, O)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gV {
		goto a4
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gW
	if gW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	if kc != 0 {
		goto a3
	}
	goto cA
aQ:
	a3 = bA
	a4 = N
	a5 = L
	a6 = 0
	goto H
cw:
	cs = m.Env.PyObject_Str(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cs
	if cs == 0 {
		goto aQ
	}
	gU = cs
	goto cy
cC:
	g2 = 104833
	goto cD
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gs, b, S, gt, aE, bd, be, cg, bf, ch, bg, ci, bh, cj, bi, ck int32
	var bj, cl, bk, cm, bl, cn, bm, co, bn, cp, gu, gv, gw, gx, bo, cq int32
	var gy, gz, bp, cr, gA, gB, bq, cs, gC, gD, ct, gE, gF, gG, gH, cu int32
	var gI, gJ, gK, gL, cv, gM, gN, gO, gP, br, cw, cx, gQ, aF, cy, aG int32
	var gR, bs, gS, bt, cz, bu, cA, bv, cB, bw, cC, bx, cD, by, cE, bz int32
	var cF, bA, cG, bB, cH, bC, cI, gT, gU, bD, cJ, gV, gW, bE, cK, gX int32
	var gY, bF, cL, gZ, g0, cM, g1, g2, g3, g4, cN, g5, g6, g7, g8, cO int32
	var g9, ha, hb, hc, bG, cP, cQ, hd, aH, cR, ag, he, cS, cT, hf, hg int32
	var hh, B, T, cU, cV, u, e, bH, cW, c, K, cX, cY, cZ, hi, hj int32
	var c0, c1, hk, bI, hl, ah, c2, c3, hm, hn, ho, c4, ai, c5, c6, I int32
	var hp, c7, hq, c8, c9, hr, bJ, hs, aj, da, db, ht, hu, hv, hw, hx int32
	var dc, C, hy, dd, hz, de, hA, hB, J, aI, df, hC, hD, bK, bL, dg int32
	var dh, di, dj, ak, U, dk, dl, dm, dn, do, dp, dq, hE, hF, dr, hG int32
	var ds, hH, V, dt, hI, hJ, aJ, al, hK, hL, i, du, O, hM, hN, bM int32
	var bN, hO, hP, f, dv, dw, dx, hQ, dy, dz, dA, am, dB, bO, hR, dC int32
	var bP, aK, dD, hS, hT, hU, hV, g, j, hW, hX, hY, dE, hZ, dF, h0 int32
	var bQ, bR, dG, h1, h2, dH, dI, h3, h4, h5, h6, h7, h8, h9, dJ, dK int32
	var ia, ib, W, dL, ic, id, ie, dM, dN, d, bS, dO, ig, ih, ii, dP int32
	var ij, ik, il, im, dQ, dR, dS, in, io, ip, k, bT, iq, ir, X, dT int32
	var is, it, iu, dU, dV, iv, iw, dW, dX, P, dY, ix, iy, iz, dZ, d0 int32
	var iA, aL, iB, aM, iC, iD, iE, iF, iG, iH, iI, iJ, iK, bU, Q, d1 int32
	var d2, d3, iL, iM, iN, aN, d4, d5, d6, aO, d7, bV, iO, iP, iQ, d8 int32
	var d9, iR, iS, iT, y, ea, eb, ec, ed, ee, ef, iU, bW, iV, an, eg int32
	var eh, iW, iX, iY, ei, L, Y, Z, ej, ek, el, em, h, en, eo, ep int32
	var iZ, eq, er, i0, i1, i2, i3, es, et, i4, i5, aa, eu, i6, i7, i8 int32
	var ev, ew, i9, ex, ey, ez, ja, jb, jc, jd, eA, je, eB, jf, jg, eC int32
	var jh, eD, ji, eE, jj, jk, eF, jl, eG, jm, eH, jn, jo, eI, v, eJ int32
	var jp, jq, eK, eL, eM, bX, eN, aP, jr, eO, t, bY, aQ, w, N, js int32
	var jt, eP, ju, bZ, eQ, b0, eR, b1, eS, b2, eT, eU, jv, jw, jx, eV int32
	var eW, eX, eY, jy, eZ, jz, e0, jA, jB, e1, e2, b3, e3, e4, jC, e5 int32
	var jD, e6, jE, jF, e7, jG, e8, jH, e9, jI, jJ, fa, jK, fb, jL, fc int32
	var jM, jN, fd, jO, fe, jP, ff, jQ, jR, fg, jS, fh, jT, fi, jU, jV int32
	var fj, jW, fk, jX, fl, jY, jZ, fm, j0, fn, j1, fo, j2, j3, fp, j4 int32
	var fq, j5, fr, j6, j7, fs, ft, fu, fv, fw, aR, z, b4, fx, fy, fz int32
	var fA, j8, j9, R, fB, fC, ka, b5, kb, kc, fD, fE, ao, ap, b6, fF int32
	var fG, aq, ar, as, fH, fI, x, at, au, av, aw, D, E, A, F, G int32
	var H, fJ, fK, aS, aT, aU, aV, aW, fL, fM, ax, ay, az, aA, aX, aY int32
	var aZ, a0, fN, fO, a1, a2, a3, l, n, o, p, q, r, s, fP, b7 int32
	var a4, a5, a6, a7, fQ, fR, fS, fT, fU, fV, fW, fX, fY, b8, ab, b9 int32
	var ac, ad, ca, cb, aB, ae, af, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, cc, gb, aC, cd, a8, gc, gd, ge, gf, gg, ce, a9, gh int32
	var gi, gj, gk, ba, kd, ke, kf, bb, cf, bc, gl, gm, gn, gp, gq, gr int32
	var aD, kg, kh, ki, kj, kk int64
	_, _, _ = he, hh, kf
	gs = m.G0
	b = gs - 160
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aD
	S = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gt
	kg = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kk
	if l3 == 0 {
		goto F
	}
	aE = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < aE {
		bb = aE
		goto o
	}
	if bd == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	case 8:
		goto O
	case 9:
		goto P
	case 10:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 21920
	he = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aY
	}
	cS = ag + 5130
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 2 {
		goto a0
	}
	cT = 10
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, ag+104287, b)
	a = m.M
	bb = 0
o:
	cf = bb
a2:
	bc = *(*int32)(unsafe.Add(a, uint32(b+112+cf)))
	if bc == 0 {
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto p
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gm
	if gm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	gn = cf + 4
	if gn != 40 {
		cf = gn
		goto a2
	}
	gp = m.G1
	Fn6920(m, gp+79018, 16, gp+1271)
	a = m.M
	gq = b
	gr = 0
a3:
	m.G0 = gq + 160
	return gr
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 21920
	kd = m.G12
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, ba+104287, b+32)
	a = m.M
	bb = aE
	goto o
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cX + 1
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cY + 1
a5:
	cZ = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[184])))
	c0 = m.Env.PySequence_Contains(m, K, hj)
	a = m.M
	if cZ <= c0 {
		goto a6
	}
	cc = 28
R:
	gb = m.G1
	Fn6920(m, gb+79018, cc, gb+1271)
	a = m.M
	aC = e
	cd = b
	a8 = K
	gc = cZ
a7:
	gd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gd {
		goto S
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ge
	if ge != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
S:
	if aC == 0 {
		goto q
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gf {
		goto q
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gg
	if gg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	ce = 0
a8:
	a9 = *(*int32)(unsafe.Add(a, uint32(cd+112+ce)))
	if a9 == 0 {
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gh {
		goto r
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gi
	if gi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	gj = ce + 4
	if gj != 40 {
		ce = gj
		goto a8
	}
	gq = cd
	gr = gc
	goto a3
F:
	switch l2 + -2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto a9
	default:
		goto aX
	}
G:
	gu = m.G1
	gv = Fn7021(m, l3, l1+l2<<2, b+64, b+112, l2, bd, gu+80351)
	a = m.M
	if gv < 0 {
		bb = aE
		goto o
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gw != 0 {
		goto ba
	}
	gx = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[185])))
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
ba:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gy != 0 {
		goto bc
	}
	gz = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[186])))
	cr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cr {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cr + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
bc:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gA != 0 {
		goto be
	}
	gB = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[185])))
	cs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cs {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cs + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
be:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gC != 0 {
		goto bg
	}
	gD = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ct {
		goto bh
	}
	gE = m.G10
	*(*int32)(unsafe.Add(a, uint32(gE))) = ct + 1
bh:
	gF = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gF
bg:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gG != 0 {
		goto bi
	}
	gH = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < cu {
		goto bj
	}
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(gI))) = cu + 1
bj:
	gJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
bi:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gK != 0 {
		goto bk
	}
	gL = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cv {
		goto bl
	}
	gM = m.G10
	*(*int32)(unsafe.Add(a, uint32(gM))) = cv + 1
bl:
	gN = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gN
bk:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if gO != 0 {
		goto bm
	}
	gP = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[185])))
	cw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cw + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cx != 0 {
		aG = cx
		goto bo
	}
	gQ = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[187])))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	aG = aF
bo:
	if 1 < uint32(l2) {
		B = aG
		goto e
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gR == 0 {
		gk = l2
		goto Q
	}
	bs = l2 + 1
	if bs == 2 {
		B = aG
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b+112+bs<<2)))
	if gS == 0 {
		gk = bs
		goto Q
	}
	B = aG
	goto e
H:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto G
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < co {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = co + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	goto H
J:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cn {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cn + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	goto I
K:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	goto J
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cl {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cl + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	goto K
M:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ck {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ck + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	goto L
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cj + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	goto M
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ci {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	goto N
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ch {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ch + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	goto O
aW:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	goto P
T:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cH + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	gT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gT != 0 {
		goto bC
	}
	gU = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[185])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cJ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
bC:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gV != 0 {
		goto bE
	}
	gW = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[186])))
	cK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
bE:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gX != 0 {
		goto bG
	}
	gY = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[185])))
	cL = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cL {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cL + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gZ != 0 {
		goto bI
	}
	g0 = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < cM {
		goto bJ
	}
	g1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(g1))) = cM + 1
bJ:
	g2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g2
bI:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g3 != 0 {
		goto bK
	}
	g4 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cN {
		goto bL
	}
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g5))) = cN + 1
bL:
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g6
bK:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g7 != 0 {
		goto bM
	}
	g8 = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < cO {
		goto bN
	}
	g9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(g9))) = cO + 1
bN:
	ha = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ha
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hb != 0 {
		goto bO
	}
	hc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[185])))
	cP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cP + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
bO:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cQ != 0 {
		B = cQ
		goto e
	}
	hd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[187])))
	cR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cR + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	B = aH
	goto e
U:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cG {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	goto T
V:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cF + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	goto U
W:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cE {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cE + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	goto V
X:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cD {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cD + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	goto W
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cC {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cC + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bw
	goto X
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	goto Y
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cA {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cA + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	goto Z
a9:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cz {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cz + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	goto aa
aY:
	cS = ag + 5883
	goto aZ
a0:
	cT = 2
	goto a1
a6:
	if c0 == 1 {
		goto bZ
	}
	I = K
s:
	hp = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < c7 {
		goto b0
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = c7 + 1
b0:
	c8 = m.G5
	if cV == c8 {
		V = c8
		goto b1
	}
	c9 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[188])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[189])))
	hs = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bJ, hs)
	a = m.M
	if aj == 0 {
		goto b2
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		C = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = da + 1
	C = aj
ab:
	hy = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[190])))
	hz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if de == 0 {
		goto b3
	}
	hA = m.T0[de].(func(*base.Module, int32, int32) int32)(m, C, dd)
	a = m.M
	J = hA
b4:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if J == 0 {
		goto b5
	}
	if 1073741823 < aI {
		goto ac
	}
	df = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	hC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hD = m.G21
	if hC == hD {
		goto b6
	}
	ak = J
	U = 0
	dk = b + 68
	dl = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	dm = Fn6918(m, ak, dk, dl)
	a = m.M
	if U == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto ad
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	hE = m.G5
	if dm == 0 {
		b7 = hE
		goto u
	}
	hF = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < dr {
		goto ae
	}
	hG = m.G5
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = ds
	if ds != 0 {
		goto ae
	}
	hH = m.G5
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ae:
	V = dm
b1:
	dt = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[184])))
	aJ = m.Env.PySequence_Contains(m, bH, hJ)
	a = m.M
	if dt <= aJ {
		goto b8
	}
	al = 0
	l = e
	n = al
	o = al
	p = al
	q = al
	r = 35
	s = al
a:
	fP = m.G1
	Fn6920(m, fP+79018, r, fP+1271)
	a = m.M
	b8 = l
	ab = n
	b9 = b
	ac = o
	ad = p
	ca = dt
	cb = I
	aB = V
	ae = q
	af = s
af:
	fZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fZ {
		goto ag
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f0
	if f0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ag:
	if ae == 0 {
		goto v
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto v
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if af == 0 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		goto w
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ab == 0 {
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f5 {
		goto x
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f6
	if f6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f9 {
		goto z
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ga
	if ga != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	aC = b8
	cd = b9
	a8 = cb
	gc = ca
	goto a7
bZ:
	c1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[188])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[191])))
	hl = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bI, hl)
	a = m.M
	if ah == 0 {
		goto b9
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c2 {
		ai = ah
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2 + 1
	ai = ah
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		I = ai
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		I = ai
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	I = ai
	goto s
b9:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	hm = m.G16
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, c3, hn)
	a = m.M
	if ho != 0 {
		goto ca
	}
	cc = 29
	goto R
ai:
	c4 = Fn6962(m, bI)
	a = m.M
	if c4 != 0 {
		ai = c4
		goto ah
	}
	cc = 29
	goto R
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aj:
	fY = m.G1
	Fn6920(m, fY+79018, fR, fY+1271)
	a = m.M
	b8 = fQ
	ab = fS
	b9 = b
	ac = fT
	ad = fU
	ca = 0
	cb = I
	aB = fV
	ae = fW
	af = fX
	goto af
h:
	a7 = 0
	fQ = e
	fR = a4
	fS = a7
	fT = a5
	fU = a7
	fV = a6
	fW = a7
	fX = a7
	goto aj
u:
	a4 = 33
	a5 = 0
	a6 = b7
	goto h
ak:
	if dH == 0 {
		goto al
	}
	dI = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[192])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[193])))
	h5 = m.Env.PyDict_SetItem(m, j, h3, h4)
	a = m.M
	if 0 <= h5 {
		goto al
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 43
	s = f
	goto a
b5:
	h0 = m.G5
	bQ = 0
	bR = 33
	if 1073741823 < aI {
		a4 = bR
		a5 = bQ
		a6 = h0
		goto h
	}
	dG = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	h1 = m.G5
	if dG != 0 {
		a4 = bR
		a5 = bQ
		a6 = h1
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h2 = m.G5
	a4 = bR
	a5 = bQ
	a6 = h2
	goto h
b2:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto cb
	}
	ht = m.G16
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.G5
	hw = m.Env.PyErr_GivenExceptionMatches(m, db, hu)
	a = m.M
	if hw == 0 {
		b7 = hv
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	hx = m.G5
	dc = Fn6962(m, bJ)
	a = m.M
	if dc == 0 {
		b7 = hx
		goto u
	}
	C = dc
	goto ab
b3:
	hB = m.Env.PyObject_GetAttr(m, C, dd)
	a = m.M
	J = hB
	goto b4
b6:
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dg + 1
cc:
	dh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dh {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dh + 1
cd:
	di = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	ak = bK
	U = bL
	dk = b + 64
	dl = 2
	goto b7
b8:
	hK = m.G10
	hL = m.G9
	if aJ == 1 {
		goto ce
	}
	i = hK
cf:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = du + 1
cg:
	O = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[184])))
	bM = m.Env.PySequence_Contains(m, e, hN)
	a = m.M
	if O <= bM {
		goto ch
	}
	bN = 0
	l = e
	n = bN
	o = O
	p = bN
	q = i
	r = 36
	s = bN
	goto a
ce:
	i = hL
	goto cf
ch:
	hO = m.G10
	hP = m.G9
	if bM == 1 {
		goto ci
	}
	f = hO
cj:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
ck:
	if aJ == 1 {
		goto cl
	}
	dw = m.G9
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx < 1073741824 {
		am = dw
		dB = dx
		goto an
	}
	hQ = m.G10
	dy = m.G9
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz != 0 {
		g = dy
		j = dz
		goto A
	}
	l = e
	n = dy
	o = O
	p = 0
	q = hQ
	r = 39
	s = f
	goto a
ci:
	f = hP
	goto cj
A:
	hW = m.G5
	hX = m.G10
	hY = m.G9
	dE = base.B2i32(u == hY) | (base.B2i32(u == hX) | base.B2i32(u == hW))
	if dE != 1 {
		goto cm
	}
	hZ = m.G9
	dH = base.B2i32(u == hZ)
	goto ak
ao:
	dD = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[194])))
	hT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[184])))
	hU = m.Env.PyDict_SetItem(m, aK, hS, hT)
	a = m.M
	hV = m.G9
	if 0 <= hU {
		g = bP
		j = aK
		goto A
	}
	l = e
	n = bP
	o = 0
	p = aK
	q = hV
	r = 41
	s = f
	goto a
cn:
	if aJ != 1 {
		g = am
		j = bO
		goto A
	}
	bP = am
	aK = bO
	goto ao
co:
	hR = m.G9
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC != 0 {
		bP = u
		aK = dC
		goto ao
	}
	l = e
	n = u
	o = O
	p = 0
	q = hR
	r = 39
	s = f
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO != 0 {
		goto cn
	}
	l = e
	n = am
	o = O
	p = 0
	q = i
	r = 39
	s = f
	goto a
cl:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto co
	}
	am = u
	dB = dA
	goto an
cm:
	dF = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dF {
		dH = dF
		goto ak
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 42
	s = f
	goto a
al:
	h6 = m.G9
	if T == h6 {
		goto ap
	}
	h7 = m.G10
	if T == h7 {
		goto ap
	}
	h8 = m.G5
	if T != h8 {
		goto cp
	}
ap:
	h9 = m.G9
	dK = base.B2i32(T == h9)
cq:
	if dK == 0 {
		goto i
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[195])))
	W = m.Env.PyUnicode_Join(m, ib, T)
	a = m.M
	if W != 0 {
		goto cr
	}
	l = e
	n = g
	o = O
	p = j
	q = i
	r = 45
	s = f
	goto a
cp:
	dJ = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto cq
	}
	l = e
	n = g
	o = 0
	p = j
	q = i
	r = 44
	s = f
	goto a
j:
	l = a1
	n = g
	o = a3
	p = j
	q = i
	r = a2
	s = f
	goto a
aq:
	fN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fN {
		a1 = aX
		a2 = aZ
		a3 = a0
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO
	if fO != 0 {
		a1 = aX
		a2 = aZ
		a3 = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	a1 = aX
	a2 = aZ
	a3 = a0
	goto j
k:
	if ay == 0 {
		a1 = ax
		a2 = az
		a3 = aA
		goto j
	}
	aX = ax
	aY = ay
	aZ = az
	a0 = aA
	goto aq
ar:
	fL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fL {
		ax = aS
		ay = aT
		az = aV
		aA = aW
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fM
	if fM != 0 {
		ax = aS
		ay = aT
		az = aV
		aA = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ax = aS
	ay = aT
	az = aV
	aA = aW
	goto k
c:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto as
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	if F == 0 {
		ax = D
		ay = E
		az = G
		aA = H
		goto k
	}
	aS = D
	aT = E
	aU = F
	aV = G
	aW = H
	goto ar
f:
	D = e
	E = at
	A = au
	F = 0
	G = av
	H = aw
	goto c
i:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto cs
	}
	l = e
	n = g
	o = O
	p = j
	q = i
	r = 48
	s = f
	goto a
cr:
	dL = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[196])))
	ie = m.Env.PyDict_SetItem(m, j, id, W)
	a = m.M
	if !(dL <= ie) {
		at = 0
		au = W
		av = 45
		aw = dL
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dM {
		goto i
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	if dN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
cs:
	bS = 0
	dO = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[197])))
	ih = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[198])))
	ii = m.Env.PyDict_SetItem(m, d, ig, ih)
	a = m.M
	if !(bS <= ii) {
		dP = 0
		D = e
		E = bS
		A = d
		F = dP
		G = 48
		H = dP
		goto c
	}
	ij = m.G9
	if g == ij {
		goto at
	}
	ik = m.G10
	if g == ik {
		goto at
	}
	il = m.G5
	if g != il {
		goto ct
	}
at:
	im = m.G9
	dR = base.B2i32(g == im)
cu:
	if dR != 0 {
		goto au
	}
	dS = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[194])))
	io = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[184])))
	ip = m.Env.PyDict_SetItem(m, d, in, io)
	a = m.M
	if 0 <= ip {
		goto au
	}
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 51
	s = f
	goto a
ct:
	dQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= dQ {
		dR = dQ
		goto cu
	}
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 50
	s = f
	goto a
au:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = e
		n = g
		o = d
		p = j
		q = i
		r = 54
		s = f
		goto a
	}
	bT = 54
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[195])))
	X = m.Env.PyUnicode_Join(m, ir, I)
	a = m.M
	if X == 0 {
		at = bS
		au = k
		av = bT
		aw = d
		goto f
	}
	dT = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[199])))
	iu = m.Env.PyDict_SetItem(m, k, it, X)
	a = m.M
	if !(dT <= iu) {
		D = e
		E = X
		A = k
		F = dT
		G = bT
		H = d
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dU {
		goto av
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dV
	if dV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	iv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iw = m.G27
	if iv != iw {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		P = B
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
	P = B
aw:
	dY = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[200])))
	iz = m.Env.PyDict_SetItem(m, k, iy, P)
	a = m.M
	if dY <= iz {
		goto cw
	}
	D = e
	E = P
	A = k
	F = dY
	G = bT
	H = d
	goto c
cv:
	dX = m.Env.PyObject_Str(m, B)
	a = m.M
	if dX != 0 {
		P = dX
		goto aw
	}
	at = 0
	au = k
	av = 55
	aw = d
	goto f
cw:
	dZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dZ {
		goto ax
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d0
	if d0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	iA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[201])))
	if aL == 0 {
		goto cx
	}
	iB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[202])))
	switch aM + -128 {
	case 0:
		goto cy
	case 1:
		bU = aM
		goto B
	case 2:
		goto cz
	default:
	}
	if aM != 8 {
		bU = aM
		goto B
	}
	iC = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	y = iC
d:
	ea = 0
	if y != 0 {
		goto cA
	}
	D = e
	E = 0
	A = k
	F = ea
	G = 52
	H = d
	goto c
cy:
	iT = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, d, b+156, 1)
	a = m.M
	y = iT
	goto d
ay:
	at = 0
	au = k
	av = 52
	aw = d
	goto f
C:
	d6 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d7 = b + 68
	bV = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[204])))
	if bV != iO {
		goto cB
	}
	d8 = 24
cC:
	d9 = *(*int32)(unsafe.Add(a, uint32(aO+d8)))
	if d9 == 0 {
		goto az
	}
	iR = m.T0[d9].(func(*base.Module, int32, int32, int32, int32) int32)(m, aO, d7, -2147483646, 0)
	a = m.M
	y = iR
	goto d
B:
	if bU&1 == 0 {
		goto C
	}
	Q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if Q == 0 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[201])))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[202]))))
	if iL&2 == 0 {
		goto cE
	}
	iM = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, 0)
	a = m.M
	aN = iM
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		y = aN
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		y = aN
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = aN
	goto d
cx:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[203])))
	if iF != 0 {
		goto C
	}
	iG = Fn7022(m)
	a = m.M
	if iG < 0 {
		goto ay
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[201])))
	if iI == 0 {
		goto C
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[202])))
	bU = iK
	goto B
cz:
	iD = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b+156, 1, 0)
	a = m.M
	y = iD
	goto d
cE:
	iN = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	aN = iN
	goto cF
az:
	iS = m.Env.PyObject_VectorcallDict(m, aO, d7, int32(-2147483646), int32(0))
	a = m.M
	y = iS
	goto d
cB:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+85)))
	if iP&8 == 0 {
		goto az
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	d8 = iQ
	goto cC
cA:
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eb {
		goto aA
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ec
	if ec != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	ef = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[188])))
	bW = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[205])))
	iV = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bW, iV)
	a = m.M
	if an == 0 {
		goto cG
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		L = an
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eg + 1
	L = an
aC:
	Y = m.Env.PySet_New(m, e)
	a = m.M
	if Y != 0 {
		goto cH
	}
	aX = e
	aY = L
	aZ = 58
	a0 = d
	goto aq
aD:
	l = e
	n = g
	o = d
	p = j
	q = i
	r = 58
	s = f
	goto a
cG:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto cI
	}
	iW = m.G16
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eh, iX)
	a = m.M
	if iY == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	ei = Fn6962(m, bW)
	a = m.M
	if ei == 0 {
		goto aD
	}
	L = ei
	goto aC
cH:
	Z = m.Env.PyNumber_Or(m, L, Y)
	a = m.M
	if Z == 0 {
		D = e
		E = L
		A = Y
		F = ea
		G = 58
		H = d
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto aE
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aE:
	el = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	h = m.Env.PySequence_List(m, Z)
	a = m.M
	if h == 0 {
		aS = e
		aT = 0
		aU = Z
		aV = 58
		aW = d
		goto ar
	}
	en = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < en {
		goto aG
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eo
	if eo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	ep = 0
	iZ = m.Env.PyList_Sort(m, h)
	a = m.M
	if !(ep <= iZ) {
		at = ep
		au = h
		av = 58
		aw = d
		goto f
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eq {
		goto aH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	i0 = m.G9
	if h == i0 {
		goto aI
	}
	i1 = m.G10
	if h == i1 {
		goto aI
	}
	i2 = m.G5
	if h != i2 {
		goto cJ
	}
aI:
	i3 = m.G9
	et = base.B2i32(h == i3)
cK:
	if bM == 1 {
		goto g
	}
	if et == 0 {
		goto g
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[195])))
	aa = m.Env.PyUnicode_Join(m, i5, h)
	a = m.M
	if aa != 0 {
		goto cL
	}
	x = 60
b:
	l = h
	n = g
	o = d
	p = j
	q = i
	r = x
	s = f
	goto a
cJ:
	es = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= es {
		et = es
		goto cK
	}
	x = 59
	goto b
g:
	if dE == 0 {
		goto cM
	}
	i9 = m.G9
	ey = base.B2i32(u == i9)
cN:
	if ey == 0 {
		goto aJ
	}
	ez = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[192])))
	jb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[193])))
	jc = m.Env.PyDict_SetItem(m, d, ja, jb)
	a = m.M
	if 0 <= jc {
		goto aJ
	}
	x = 62
	goto b
cL:
	eu = 0
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[206])))
	i8 = m.Env.PyDict_SetItem(m, d, i7, aa)
	a = m.M
	if !(eu <= i8) {
		D = h
		E = eu
		A = aa
		F = 0
		G = 60
		H = d
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew
	if ew != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
cM:
	ex = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= ex {
		ey = ex
		goto cN
	}
	x = 61
	goto b
aJ:
	jd = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[207])))
	je = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(je)+76))
	if eB == 0 {
		goto cO
	}
	jf = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, cW)
	a = m.M
	eC = jf
cP:
	if 0 <= eC {
		goto cQ
	}
	x = 64
	goto b
cO:
	jg = m.Env.PyObject_SetAttr(m, c, eA, cW)
	a = m.M
	eC = jg
	goto cP
cQ:
	jh = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[208])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ji)+76))
	if eE == 0 {
		goto cR
	}
	jj = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, bH)
	a = m.M
	eF = jj
cS:
	if 0 <= eF {
		goto cT
	}
	x = 65
	goto b
cR:
	jk = m.Env.PyObject_SetAttr(m, c, eD, bH)
	a = m.M
	eF = jk
	goto cS
cT:
	jl = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[209])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jm)+76))
	if eH == 0 {
		goto cU
	}
	jn = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, I)
	a = m.M
	eI = jn
cV:
	if 0 <= eI {
		goto cW
	}
	x = 66
	goto b
cU:
	jo = m.Env.PyObject_SetAttr(m, c, eG, I)
	a = m.M
	eI = jo
	goto cV
cW:
	v = m.Env.PyList_New(m, int32(0))
	a = m.M
	if v == 0 {
		x = 67
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jp = m.G32
	if eJ == jp {
		goto cX
	}
	jq = m.G31
	if eJ != jq {
		goto cY
	}
cX:
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		t = h
		bY = eK
		aQ = eK
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eL + 1
	eM = 0
	t = h
	bY = eM
	aQ = eM
aK:
	w = 0
	N = bY
aL:
	if aQ != 0 {
		goto cZ
	}
	js = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jt = m.G32
	eP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if js != jt {
		goto c0
	}
	if eP <= N {
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(ju+N<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if eQ < 1073741824 {
		b1 = bZ
		eS = eQ
		goto aM
	}
	b2 = bZ
aN:
	z = b2
	b4 = N + 1
c1:
	if w == 0 {
		goto D
	}
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fx {
		goto D
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fy
	if fy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fz + 1
c2:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	R = m.Env.PyObject_VectorcallMethod(m, j9, b+64, int32(-2147483647), fA)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fB {
		goto aO
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fC
	if fC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aO:
	if R != 0 {
		goto c3
	}
	ao = z
	ap = 0
aP:
	b6 = 67
	fF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fF {
		aq = ap
		ar = t
		as = b6
		goto m
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fG
	if fG != 0 {
		aq = ap
		ar = t
		as = b6
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aq = ap
	ar = t
	as = b6
m:
	D = h
	E = aq
	A = v
	F = ar
	G = as
	H = d
	goto c
aQ:
	D = h
	E = fH
	A = v
	F = 0
	G = fI
	H = d
	goto c
cY:
	bX = 0
	eN = 67
	aP = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aP == bX {
		fH = bX
		fI = eN
		goto aQ
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jr)+112))
	if eO == 0 {
		aq = bX
		ar = aP
		as = eN
		goto m
	}
	t = aP
	bY = -1
	aQ = eO
	goto aK
aR:
	ao = z
	ap = R
	goto aP
n:
	fQ = h
	fR = aR
	fS = g
	fT = d
	fU = j
	fV = V
	fW = i
	fX = f
	goto aj
aS:
	b8 = h
	ab = g
	b9 = b
	ac = d
	ad = j
	ca = fw
	cb = I
	aB = V
	ae = i
	af = f
	goto af
c4:
	aq = b3
	ar = t
	as = 67
	goto m
c5:
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	jC = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[211])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jD)+76))
	if e6 == 0 {
		goto c6
	}
	jE = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, c, e5, i)
	a = m.M
	e7 = jE
c7:
	if 0 <= e7 {
		goto c8
	}
	x = 68
	goto b
c9:
	b3 = 0
	if w == b3 {
		goto c4
	}
	ao = w
	ap = b3
	goto aP
l:
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aU
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	if w == 0 {
		goto E
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto E
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	jy = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[212])))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jz)+76))
	if e0 == 0 {
		goto da
	}
	jA = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, v)
	a = m.M
	e1 = jA
db:
	e2 = 0
	if e2 <= e1 {
		goto c5
	}
	fH = e2
	fI = 67
	goto aQ
cZ:
	eT = m.T0[aQ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if eT != 0 {
		z = eT
		b4 = N
		goto c1
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto l
	}
	jv = m.G23
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = Fn6952(m, eU, jw)
	a = m.M
	if jx == 0 {
		goto c9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aM:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eS + 1
	b2 = b1
	goto aN
c0:
	if eP <= N {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t+16+N<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eR {
		b2 = b0
		goto aN
	}
	b1 = b0
	eS = eR
	goto aM
da:
	jB = m.Env.PyObject_SetAttr(m, c, eZ, v)
	a = m.M
	e1 = jB
	goto db
c6:
	jF = m.Env.PyObject_SetAttr(m, c, e5, i)
	a = m.M
	e7 = jF
	goto c7
c8:
	jG = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[213])))
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jH)+76))
	if e9 == 0 {
		goto dc
	}
	jI = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, e8, f)
	a = m.M
	fa = jI
dd:
	if 0 <= fa {
		goto de
	}
	x = 69
	goto b
dc:
	jJ = m.Env.PyObject_SetAttr(m, c, e8, f)
	a = m.M
	fa = jJ
	goto dd
de:
	jK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[214])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fc == 0 {
		goto df
	}
	jM = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, c, fb, u)
	a = m.M
	fd = jM
dg:
	if 0 <= fd {
		goto dh
	}
	x = 70
	goto b
df:
	jN = m.Env.PyObject_SetAttr(m, c, fb, u)
	a = m.M
	fd = jN
	goto dg
dh:
	jO = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[215])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jP)+76))
	if ff == 0 {
		goto di
	}
	jQ = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, g)
	a = m.M
	fg = jQ
dj:
	if 0 <= fg {
		goto dk
	}
	x = 71
	goto b
di:
	jR = m.Env.PyObject_SetAttr(m, c, fe, g)
	a = m.M
	fg = jR
	goto dj
dk:
	jS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[216])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jT)+76))
	if fi == 0 {
		goto dl
	}
	jU = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, fh, V)
	a = m.M
	fj = jU
dm:
	if 0 <= fj {
		goto dn
	}
	aR = 72
	goto n
dl:
	jV = m.Env.PyObject_SetAttr(m, c, fh, V)
	a = m.M
	fj = jV
	goto dm
dn:
	jW = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[217])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jX)+76))
	if fl == 0 {
		goto do
	}
	jY = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, c, fk, cU)
	a = m.M
	fm = jY
dp:
	if 0 <= fm {
		goto dq
	}
	aR = 73
	goto n
do:
	jZ = m.Env.PyObject_SetAttr(m, c, fk, cU)
	a = m.M
	fm = jZ
	goto dp
dq:
	j0 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[218])))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(j1)+76))
	if fo == 0 {
		goto dr
	}
	j2 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, j)
	a = m.M
	fp = j2
ds:
	if 0 <= fp {
		goto dt
	}
	aR = 74
	goto n
dr:
	j3 = m.Env.PyObject_SetAttr(m, c, fn, j)
	a = m.M
	fp = j3
	goto ds
dt:
	j4 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[219])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if fr == 0 {
		goto du
	}
	j6 = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, d)
	a = m.M
	fs = j6
dv:
	if 0 <= fs {
		goto dw
	}
	aR = 75
	goto n
du:
	j7 = m.Env.PyObject_SetAttr(m, c, fq, d)
	a = m.M
	fs = j7
	goto dv
dw:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		fw = ft
		goto aS
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	fw = fv
	goto aS
c3:
	ka = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if !(ka <= b5) {
		*(*int32)(unsafe.Add(a, uint32(v)+8)) = b5 + 1
		kb = *(*int32)(unsafe.Add(a, uint32(v)+12))
		*(*int32)(unsafe.Add(a, uint32(kb+b5<<2))) = R
		w = z
		N = b4
		goto aL
	}
	kc = m.Env.PyList_Append(m, v, R)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	if kc == 0 {
		w = z
		N = b4
		goto aL
	}
	goto aR
	goto aR
}
func Fn7114(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7115(m, b)
	a = m.M
	return c
}
func Fn7783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c2, ig, b, c, ih, ii, c3, ij, ik, il, im, c4, bY, in, c5, io int32
	var ip, p, c6, iq, ir, is, it, c7, c8, c9, da, db, bZ, dc, iu, iv int32
	var aK, iw, ix, iy, iz, aL, iA, iB, dd, de, iC, iD, iE, iF, iG, h int32
	var iH, aM, iI, iJ, b0, iK, iL, iM, iN, df, w, iO, iP, iQ, iR, iS int32
	var b1, dg, dh, di, dj, iT, aN, iU, iV, b2, iW, iX, iY, dk, x, iZ int32
	var i0, i1, i2, i3, b3, dl, dm, dn, i4, aO, do, dp, ar, dq, i5, i6 int32
	var i7, i8, i9, aP, dr, ds, dt, du, dv, dw, b4, dx, dy, dz, dA, ja int32
	var bm, dB, dC, dD, dE, dF, dG, dH, jb, b5, jc, aQ, dI, dJ, jd, je int32
	var jf, dK, y, jg, jh, b6, b7, dL, dM, dN, dO, Z, dP, dQ, as, ji int32
	var jj, aa, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, b8, jk, jl int32
	var z, bn, d2, d3, jm, d4, jn, aR, jo, jp, b9, ca, d5, d6, d7, d8 int32
	var d9, cb, ea, aS, at, eb, ec, ed, ee, jq, cc, jr, js, F, jt, ju int32
	var cd, ce, ef, eg, eh, ei, ej, au, ek, bo, cf, jv, jw, ab, el, G int32
	var em, en, eo, ep, eq, er, es, et, jx, jy, cg, ch, eu, ev, ew, ex int32
	var ci, aT, ey, ez, jz, jA, jB, aU, eA, eB, eC, eD, eE, cj, eF, eG int32
	var eH, eI, jC, jD, eJ, jE, eK, jF, jG, q, eL, eM, eN, jH, jI, eO int32
	var eP, ck, eQ, eR, eS, cl, jJ, eT, cm, jK, eU, jL, jM, j, eV, jN int32
	var jO, eW, eX, eY, eZ, cn, bp, jP, e0, jQ, co, bq, br, bs, e1, aV int32
	var i, bt, cp, H, jR, jS, e2, jT, cq, e3, cr, e4, cs, e5, ct, e6 int32
	var e7, jU, jV, jW, e8, e9, fa, fb, cu, bu, fc, fd, fe, ff, jX, jY int32
	var fg, bv, fh, fi, jZ, fj, j0, t, j1, j2, j3, j4, fk, fl, fm, fn int32
	var fo, aW, fp, fq, fr, fs, ft, j5, j6, j7, j8, j9, ka, kb, aX, cv int32
	var kc, kd, u, fu, fv, fw, ke, kf, kg, kh, fx, fy, fz, fA, fB, fC int32
	var fD, ki, kj, kk, av, fE, fF, kl, fG, fH, fI, km, bw, fJ, kn, ko int32
	var kp, kq, kr, fK, aY, fL, fM, fN, fO, cw, fP, fQ, ks, kt, fR, cx int32
	var ku, fS, kv, kw, r, kx, ky, kz, kA, fT, fU, fV, fW, fX, kB, kC int32
	var I, kD, kE, cy, cz, fY, fZ, f0, f1, bx, aw, f2, f3, kF, kG, ac int32
	var f4, v, f5, f6, f7, f8, f9, ga, gb, gc, kH, by, kI, gd, kJ, ge int32
	var kK, kL, ad, kM, kN, ax, cA, gf, gg, kO, ae, gh, kP, kQ, gi, gj int32
	var gk, gl, gm, gn, gp, gq, kR, kS, A, ay, kT, kU, gr, gs, gt, kV int32
	var kW, J, kX, kY, cB, cC, gu, gv, gw, gx, bz, gy, az, gz, cD, kZ int32
	var k0, af, gA, gB, gC, gD, gE, gF, gG, gH, gI, ag, k1, k2, cE, cF int32
	var gJ, gK, gL, gM, bA, aA, gN, gO, k3, ah, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cG, gX, gY, gZ, g0, aZ, g1, k4, K, k5, k6, cH, cI, g2 int32
	var g3, g4, g5, cJ, g6, a0, g7, k7, k8, k9, a1, g8, g9, ha, hb, hc int32
	var hd, cK, he, hf, hg, hh, hi, la, hj, hk, hl, cL, cM, cN, a2, a3 int32
	var a4, a5, hm, bB, bC, bD, bE, hn, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, cO, ho, hp, aB, aC, aD, aE, aF, aG, a6, a7, a8 int32
	var a9, ba, bb, hq, hr, L, N, O, P, Q, hs, ht, ai, aj, ak, al int32
	var R, S, T, U, V, W, X, hu, hv, bc, bd, be, bf, bg, bh, bR int32
	var bS, bT, bU, bV, bW, hw, hx, am, an, ao, ap, aq, hy, hz, e, f int32
	var d, g, lb, bi, cP, lc, k, ld, l, le, lf, lg, lh, hA, li, hB int32
	var cQ, hC, cR, cS, hD, hE, cT, hF, lj, bj, hG, cU, cV, hH, lk, hI int32
	var cW, aH, ll, lm, ln, bX, cX, hJ, cY, hK, lo, hL, cZ, hM, lp, hN int32
	var bk, c0, lq, c1, lr, n, hO, hP, ls, hQ, o, hR, s, hS, hT, hU int32
	var hV, bl, hW, hX, hY, hZ, B, C, D, h0, h1, h2, h3, h4, h5, h6 int32
	var lt, lu, aI, h7, h8, lv, lw, h9, ia, ib, ic, E, Y, aJ, lx, id int32
	var ie int32
	_ = j9
	c2 = 0
	ig = m.G0
	b = ig - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ih {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	default:
		id = b
		ie = c2
	}
be:
	m.G0 = id + 80
	return ie
g:
	lx = *(*int32)(unsafe.Add(a, uint32(aJ)+76))
	id = aJ
	ie = lx
	goto be
b:
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = -1
	Fn7694(m, E)
	a = m.M
	aJ = Y
	goto g
a:
	lb = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if lb == 0 {
		E = e
		Y = d
		goto b
	}
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	if cP != 0 {
		goto bf
	}
	k = 0
bg:
	ld = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(ld)))
	if k == l {
		n = cP
		goto bh
	}
	le = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+84))
	if -1 < lf {
		goto B
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if lg&64 == 0 {
		goto B
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if -1 < hA {
		goto O
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if li&64 == 0 {
		goto O
	}
	hB = 1
	if k == l {
		bj = hB
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cQ == 0 {
		goto bi
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if 1 <= hC {
		goto bj
	}
	hG = 0
bk:
	c1 = hG
P:
	if c1 == 0 {
		goto d
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	n = lr
bh:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = hO
	if n != 0 {
		goto bl
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	ls = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	B = ls
	C = hQ
	D = hO
i:
	if B == 0 {
		goto C
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h0 {
		goto C
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h1
	if h1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	if D == 0 {
		goto D
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h2 {
		goto D
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h3
	if h3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	h6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = h6 + 39615
	lt = m.G6
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	aI = m.Env.PyObject_CallFunction(m, lu, h6+21920, d)
	a = m.M
	if aI != 0 {
		goto bm
	}
	if n == 0 {
		goto d
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h7 {
		goto d
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h8
	if h8 == 0 {
		ib = n
		goto Q
	}
d:
	ic = m.G1
	Fn7685(m, ic+93909, g, ic+800)
	a = m.M
	E = e
	Y = d
	goto b
p:
	if aq == 0 {
		e = am
		f = an
		d = ao
		g = ap
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hy {
		e = am
		f = an
		d = ao
		g = ap
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hz
	if hz != 0 {
		e = am
		f = an
		d = ao
		g = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = am
	f = an
	d = ao
	g = ap
	goto a
R:
	hw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hw {
		am = bR
		an = bS
		ao = bT
		ap = bU
		aq = bV
		goto p
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hx
	if hx != 0 {
		am = bR
		an = bS
		ao = bT
		ap = bU
		aq = bV
		goto p
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	am = bR
	an = bS
	ao = bT
	ap = bU
	aq = bV
	goto p
q:
	if bh == 0 {
		am = bc
		an = bd
		ao = be
		ap = bf
		aq = bg
		goto p
	}
	bR = bc
	bS = bd
	bT = be
	bU = bf
	bV = bg
	bW = bh
	goto R
e:
	hu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hu {
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		bh = W
		goto q
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hv
	if hv != 0 {
		bc = R
		bd = S
		be = T
		bf = U
		bg = V
		bh = W
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	bh = W
	goto q
f:
	if al == 0 {
		bc = l0
		bd = l1
		be = b
		bf = ai
		bg = aj
		bh = ak
		goto q
	}
	R = l0
	S = l1
	T = b
	U = ai
	V = aj
	W = ak
	X = al
	goto e
j:
	if Q == 0 {
		ai = L
		aj = N
		ak = O
		al = P
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hs {
		ai = L
		aj = N
		ak = O
		al = P
		goto f
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ht
	if ht != 0 {
		ai = L
		aj = N
		ak = O
		al = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ai = L
	aj = N
	ak = O
	al = P
	goto f
F:
	hq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hq {
		L = a7
		N = a8
		O = a9
		P = ba
		Q = bb
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hr
	if hr != 0 {
		L = a7
		N = a8
		O = a9
		P = ba
		Q = bb
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	L = a7
	N = a8
	O = a9
	P = ba
	Q = bb
	goto j
k:
	if aB == 0 {
		L = aC
		N = aD
		O = aE
		P = aF
		Q = aG
		goto j
	}
	a6 = aB
	a7 = aC
	a8 = aD
	a9 = aE
	ba = aF
	bb = aG
	goto F
S:
	cO = 0
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		aB = bL
		aC = bN
		aD = bO
		aE = bP
		aF = bQ
		aG = cO
		goto k
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		aB = bL
		aC = bN
		aD = bO
		aE = bP
		aF = bQ
		aG = cO
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	aB = bL
	aC = bN
	aD = bO
	aE = bP
	aF = bQ
	aG = cO
	goto k
G:
	if bG != 0 {
		bL = bF
		bM = bG
		bN = bH
		bO = bI
		bP = bJ
		bQ = bK
		goto S
	}
	aB = bF
	aC = bH
	aD = bI
	aE = bJ
	aF = bK
	aG = 0
	goto k
r:
	hn = 0
	bF = hn
	bG = bB
	bH = bC
	bI = bD
	bJ = bE
	bK = hn
	goto G
l:
	hm = 0
	bL = a2
	bM = a3
	bN = a4
	bO = hm
	bP = hm
	bQ = a5
	goto S
H:
	a2 = cL
	a3 = cM
	a4 = cN
	a5 = 0
	goto l
T:
	hl = 0
	bF = hl
	bG = hj
	bH = 50
	bI = hk
	bJ = hl
	bK = i
	goto G
c:
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < hi {
		E = l0
		Y = b
		goto b
	}
	la = m.G5
	*(*int32)(unsafe.Add(a, uint32(la))) = hi + 1
	E = l0
	Y = b
	goto b
bn:
	jD = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[220])))
	jE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eK == 0 {
		goto bo
	}
	jF = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, at, eJ)
	a = m.M
	q = jF
bp:
	eL = 45
	if q == 0 {
		e = l0
		f = l1
		d = b
		g = eL
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eM + 1
bq:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	eO = m.Env.PyObject_VectorcallMethod(m, jI, b+48, int32(-2147483647), eN)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto I
	}
	ck = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		eR = ck
		goto br
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eQ {
		goto I
	}
	eR = eQ
br:
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eS
	if eS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if eO == 0 {
		e = l0
		f = l1
		d = b
		g = eL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eO
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	jJ = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[222])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jK = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eU == cl {
		goto bs
	}
	jL = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cm, eT)
	a = m.M
	j = jL
bt:
	if j != 0 {
		goto bu
	}
	e = l0
	f = l1
	d = b
	g = 49
	goto a
bv:
	Fn7704(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aJ = b
	goto g
s:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		E = l0
		Y = b
		goto b
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = eI + 1
	E = l0
	Y = b
	goto b
t:
	dH = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[223])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[224])))
	jc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jb, b5, jc)
	a = m.M
	if aQ == 0 {
		goto bw
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dI {
		y = aQ
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dI + 1
	y = aQ
U:
	jg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jh = m.G21
	if jg == jh {
		goto bx
	}
	Z = 0
	dP = b + 52
	dQ = -2147483648
	as = y
by:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	ji = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ji
	jj = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[225])))
	if aa == 0 {
		d0 = Z
		d1 = as
		goto bz
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dR + 1
bA:
	dS = m.Env.PyObject_Vectorcall(m, as, dP, dQ, aa)
	a = m.M
	if Z == 0 {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dT {
		goto J
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dU
	if dU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dV {
		goto V
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dW
	if dW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dX {
		goto W
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dY
	if dY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	if dS != 0 {
		goto bB
	}
	dZ = 0
	d0 = dZ
	d1 = dZ
bz:
	b8 = 0
	aB = d0
	aC = 40
	aD = b8
	aE = b8
	aF = b8
	aG = d1
	goto k
u:
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto t
X:
	dE = 0
	a2 = dE
	a3 = h
	a4 = dD
	a5 = dE
	goto l
bC:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bm == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dB {
		goto K
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dC
	if dC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aJ = b
	goto g
v:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < dA {
		E = l0
		Y = b
		goto b
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = dA + 1
	E = l0
	Y = b
	goto b
Y:
	da = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if c9 != 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dc = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	iu = m.G11
	iv = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[226])))
	if dc == iu {
		goto bD
	}
	iw = m.G33
	if dc != iw {
		goto bE
	}
bD:
	ix = m.Env.PyDict_GetItemRef(m, bZ, aK, b+48)
	a = m.M
	if ix != 0 {
		goto m
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+87)))
	if iz&4 == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if aL == 0 {
		goto m
	}
	iA = m.G34
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetObject(m, iB, aL)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dd {
		goto m
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = de
	if de != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h = iC
ab:
	if h == 0 {
		e = l0
		f = l1
		d = b
		g = c6
		goto a
	}
	iH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[227])))
	iI = m.G5
	if aM != iI {
		goto bG
	}
	iJ = m.G5
	if h != iJ {
		goto w
	}
	goto u
bd:
	if l2 != 0 {
		goto c
	}
	e = l0
	f = l1
	d = b
	g = 66
	goto a
bc:
	if l2 != 0 {
		goto c
	}
	e = l0
	f = l1
	d = b
	g = 57
	goto a
bb:
	if l2 != 0 {
		goto s
	}
	e = l0
	f = l1
	d = b
	g = 43
	goto a
ba:
	if l2 != 0 {
		goto v
	}
	e = l0
	f = l1
	d = b
	g = 37
	goto a
a9:
	ii = m.G5
	if l2 == ii {
		goto bH
	}
	c3 = 32
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = c3
		goto a
	}
	ij = m.G1
	ik = m.G12
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+57674)
	a = m.M
	e = l0
	f = l1
	d = b
	g = c3
	goto a
bH:
	im = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[228])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	in = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if c5 == 0 {
		goto bI
	}
	io = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, bY, c4)
	a = m.M
	p = io
bJ:
	c6 = 33
	if p == 0 {
		e = l0
		f = l1
		d = b
		g = c6
		goto a
	}
	iq = m.G9
	if p == iq {
		goto ac
	}
	ir = m.G10
	if p == ir {
		goto ac
	}
	is = m.G5
	if p != is {
		goto bK
	}
ac:
	it = m.G9
	c9 = base.B2i32(p == it)
	goto Y
bI:
	ip = m.Env.PyObject_GetAttr(m, bY, c4)
	a = m.M
	p = ip
	goto bJ
bK:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c7 <= c8 {
		c9 = c8
		goto Y
	}
	bB = p
	bC = 33
	bD = c7
	bE = 0
	goto r
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq + 1
bL:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i7
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	aP = m.Env.PyObject_VectorcallMethod(m, i9, b+48, int32(-2147483644), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto ad
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	dt = 37
	if aP == 0 {
		e = l0
		f = l1
		d = b
		g = dt
		goto a
	}
	du = Fn7784(m, l0, aP, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ae:
	if du == 1 {
		goto bC
	}
	if du != 0 {
		e = l0
		f = l1
		d = b
		g = dt
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto v
bE:
	iG = m.Env.PyObject_GetItem(m, bZ, aK)
	a = m.M
	h = iG
	goto ab
m:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	h = iF
	goto ab
bF:
	iD = m.G34
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.Env.PyErr_SetObject(m, iE, aK)
	a = m.M
	goto m
af:
	if dj == 0 {
		goto u
	}
	iT = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[230])))
	iU = m.G5
	if aN != iU {
		goto bM
	}
	iV = m.G5
	if h != iV {
		goto x
	}
	aO = 0
y:
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if aO == 0 {
		goto t
	}
	goto aa
w:
	df = 33
	w = m.Env.PyObject_RichCompare(m, h, aM, int32(3))
	a = m.M
	if w == 0 {
		dD = df
		goto X
	}
	iO = m.G9
	if w == iO {
		goto ah
	}
	iP = m.G10
	if w == iP {
		goto ah
	}
	iQ = m.G5
	if w != iQ {
		goto bN
	}
ah:
	iR = m.G9
	b1 = base.B2i32(w == iR)
bO:
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	di = 0
	if b1 < di {
		cL = di
		cM = h
		cN = df
		goto H
	}
	dj = b1
	goto af
bG:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iK = m.G29
	if b0 == iK {
		goto w
	}
	iL = m.G28
	if b0 != iL {
		goto bP
	}
	if h == aM {
		goto u
	}
	goto w
bP:
	iM = m.G27
	if b0 != iM {
		goto w
	}
	if h == aM {
		goto u
	}
	iN = m.Env.PyUnicode_Equal(m, h, aM)
	a = m.M
	dj = base.B2i32(iN == 0)
	goto af
bN:
	iS = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	b1 = iS
	goto bO
bQ:
	i4 = m.Env.PyUnicode_Equal(m, h, aN)
	a = m.M
	aO = base.B2i32(i4 == 0)
	goto y
x:
	dk = 33
	x = m.Env.PyObject_RichCompare(m, h, aN, int32(3))
	a = m.M
	if x == 0 {
		dD = dk
		goto X
	}
	iZ = m.G9
	if x == iZ {
		goto aj
	}
	i0 = m.G10
	if x == i0 {
		goto aj
	}
	i1 = m.G5
	if x != i1 {
		goto bR
	}
aj:
	i2 = m.G9
	b3 = base.B2i32(x == i2)
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	dn = 0
	if b3 < dn {
		cL = dn
		cM = h
		cN = dk
		goto H
	}
	aO = b3
	goto y
bM:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iW = m.G29
	if b2 == iW {
		goto x
	}
	iX = m.G28
	if b2 != iX {
		goto bT
	}
	if h != aN {
		goto x
	}
	aO = 0
	goto y
bT:
	iY = m.G27
	if b2 != iY {
		goto x
	}
	if h != aN {
		goto bQ
	}
	aO = 0
	goto y
bR:
	i3 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	b3 = i3
	goto bS
bw:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto al
	}
	jd = m.G16
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dJ, je)
	a = m.M
	if jf != 0 {
		goto bU
	}
	e = l0
	f = l1
	d = b
	g = 40
	goto a
al:
	dK = Fn7728(m, b5)
	a = m.M
	if dK != 0 {
		y = dK
		goto U
	}
	e = l0
	f = l1
	d = b
	g = 40
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bx:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dL {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dL + 1
bV:
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dM + 1
bW:
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dN {
		goto am
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dO
	if dO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	Z = b7
	dP = b + 48
	dQ = 1
	as = b6
	goto by
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[231])))
	z = Fn7776(m, jl)
	a = m.M
	if z == 0 {
		e = l0
		f = l1
		d = b
		g = 41
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d2 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	d3 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jm
	d4 = 0
	jn = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[232])))
	aR = m.Env.PyObject_VectorcallMethod(m, jn, b+48, int32(-2147483646), d4)
	a = m.M
	Fn7673(m, bn)
	a = m.M
	if aR == 0 {
		R = l0
		S = l1
		T = b
		U = 41
		V = d4
		W = 0
		X = z
		goto e
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jp = m.G21
	if jo == jp {
		goto bY
	}
	d9 = b + 52
	cb = 0
	ea = -2147483647
	aS = z
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	at = Fn7711(m, aS, d9, ea)
	a = m.M
	Fn7673(m, cb)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eb {
		goto an
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ec
	if ec != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
an:
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ao:
	if at != 0 {
		goto b0
	}
	e = l0
	f = l1
	d = b
	g = 41
	goto a
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d5 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d5 + 1
b1:
	d6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d6 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d6 + 1
b2:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	d9 = b + 48
	cb = ca
	ea = 2
	aS = b9
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	jq = m.G5
	if at != jq {
		goto bn
	}
	cc = 43
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[233])))
	F = Fn7776(m, js)
	a = m.M
	if F == 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ju = m.G21
	if jt == ju {
		goto b3
	}
	ej = -2147483647
	au = F
	ek = b + 52
	bo = 0
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	cf = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	ab = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[236])))
	if ab == 0 {
		er = au
		es = bo
		goto b5
	}
	el = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = el + 1
b6:
	G = m.Env.PyObject_Vectorcall(m, au, ek, ej, ab)
	a = m.M
	Fn7673(m, bo)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	eo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eo {
		goto ar
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ep
	if ep != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	if G != 0 {
		goto b7
	}
	eq = 0
	er = eq
	es = eq
b5:
	et = 0
	L = 43
	N = et
	O = er
	P = et
	Q = es
	goto j
b3:
	cd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ef {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ef + 1
b8:
	eg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eg + 1
b9:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	ej = 2
	au = cd
	ek = b + 48
	bo = ce
	goto b4
b7:
	jx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jy = m.G21
	if jx == jy {
		goto ca
	}
	ci = 0
	aT = G
	ey = -2147483645
	ez = b + 48 | 4
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	jz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jB
	aU = Fn7711(m, aT, ez, ey)
	a = m.M
	Fn7673(m, ci)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto at
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
at:
	if aU == 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	eC = Fn7784(m, l0, aU, b+76)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eD {
		goto au
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eE
	if eE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
au:
	if eC == 1 {
		goto bv
	}
	if eC != 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto s
ca:
	cg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eu {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eu + 1
cc:
	ev = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ev {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ev + 1
cd:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto av
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	ci = ch
	aT = cg
	ey = 4
	ez = b + 48
	goto cb
bo:
	jG = m.Env.PyObject_GetAttr(m, at, eJ)
	a = m.M
	q = jG
	goto bp
bs:
	jM = m.Env.PyObject_GetAttr(m, cm, eT)
	a = m.M
	j = jM
	goto bt
bu:
	eV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jN = m.G32
	if eV == jN {
		goto ce
	}
	jO = m.G31
	if eV != jO {
		goto cf
	}
ce:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if eW <= 1073741823 {
		goto cg
	}
	aV = 0
	i = j
	bt = 0
L:
	cp = b + 52
	H = bt
aw:
	if aV != 0 {
		goto ch
	}
	jR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jS = m.G32
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jR != jS {
		goto ci
	}
	if e2 <= H {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jT+H<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if e3 < 1073741824 {
		cs = cq
		e5 = e3
		goto ax
	}
	ct = cq
ay:
	fb = ct
	cu = H + 1
cj:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fb
	if bu == 0 {
		goto M
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fc {
		goto M
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fd
	if fd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	fe = 0
	ff = 50
	jX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fg = Fn7785(m, jX, jY)
	a = m.M
	if fe <= fg {
		goto ck
	}
	R = l0
	S = l1
	T = b
	U = ff
	V = fe
	W = 0
	X = i
	goto e
az:
	if 1073741823 < co {
		aV = bq
		i = br
		bt = bs
		goto L
	}
	e1 = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e1
	if e1 != 0 {
		aV = bq
		i = br
		bt = bs
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aV = bq
	i = br
	bt = bs
	goto L
cf:
	eZ = 49
	cn = 0
	bp = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bp == cn {
		cL = cn
		cM = j
		cN = eZ
		goto H
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jP)+112))
	if e0 == 0 {
		a2 = cn
		a3 = j
		a4 = eZ
		a5 = bp
		goto l
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(j)))
	co = jQ
	bq = e0
	br = bp
	bs = -1
	goto az
cg:
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eX
	eY = 0
	co = eX
	bq = eY
	br = j
	bs = eY
	goto az
aA:
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
	goto c
cl:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ks == 0 {
		goto aB
	}
	kt = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[237])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ku = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if fS == 0 {
		goto cm
	}
	kv = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, cx, fR)
	a = m.M
	r = kv
cn:
	if r != 0 {
		goto co
	}
	e = l0
	f = l1
	d = b
	g = 60
	goto a
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fJ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fJ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	kn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kp
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[229])))
	fK = 0
	aY = m.Env.PyObject_VectorcallMethod(m, kr, b+48, int32(-2147483644), fK)
	a = m.M
	Fn7673(m, bw)
	a = m.M
	fL = 57
	if aY == fK {
		e = l0
		f = l1
		d = b
		g = fL
		goto a
	}
	fM = Fn7784(m, l0, aY, b+76)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fN {
		goto aD
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO
	if fO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aD:
	if fM == 1 {
		goto cq
	}
	if fM != 0 {
		e = l0
		f = l1
		d = b
		g = fL
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fP {
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fQ
	if fQ != 0 {
		goto c
	}
	hg = cw
	goto aA
A:
	km = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if km == 0 {
		goto cl
	}
	goto aC
aE:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto A
z:
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto A
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto A
	}
	goto aE
ch:
	e6 = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if e6 != 0 {
		fb = e6
		cu = H
		goto cj
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto z
	}
	jU = m.G23
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = Fn7718(m, e7, jV)
	a = m.M
	if jW != 0 {
		goto cr
	}
	e8 = 0
	R = l0
	S = l1
	T = b
	U = 49
	V = e8
	W = e8
	X = i
	goto e
ax:
	*(*int32)(unsafe.Add(a, uint32(cs))) = e5 + 1
	ct = cs
	goto ay
ci:
	if e2 <= H {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i+16+H<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < e4 {
		ct = cr
		goto ay
	}
	cs = cr
	e5 = e4
	goto ax
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ck:
	if fg != 0 {
		goto aF
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fh {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fh + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	fi = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jZ
	fj = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[239])))
	t = m.Env.PyObject_VectorcallMethod(m, j0, b+48, int32(-2147483646), fj)
	a = m.M
	Fn7673(m, bv)
	a = m.M
	if t != 0 {
		goto ct
	}
	R = l0
	S = l1
	T = b
	U = ff
	V = fj
	W = 0
	X = i
	goto e
aG:
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[240])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = m.Env.PyNumber_Add(m, kj, kk)
	a = m.M
	if av != 0 {
		goto cu
	}
	fE = 0
	ai = 53
	aj = fE
	ak = fE
	al = i
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto aC
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD == 0 {
		goto aE
	}
	goto A
ct:
	j1 = m.G9
	if t == j1 {
		goto aH
	}
	j2 = m.G10
	if t == j2 {
		goto aH
	}
	j3 = m.G5
	if t != j3 {
		goto cv
	}
aH:
	j4 = m.G9
	fm = base.B2i32(t == j4)
cw:
	fn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	if fm == 0 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp + 1
cx:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+56))
	if fs == 0 {
		goto cy
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	if ft != 0 {
		goto cz
	}
cy:
	j5 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j5
	j6 = m.G1
	j7 = m.G12
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, j6+61493, b+16)
	a = m.M
cA:
	cv = 0
	a6 = aW
	a7 = 50
	a8 = cv
	a9 = cv
	ba = i
	bb = cv
	goto F
cv:
	fk = 0
	fl = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fl < fk {
		hj = t
		hk = fk
		goto T
	}
	fm = fl
	goto cw
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	u = m.Env.PyObject_VectorcallMethod(m, kd, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn7673(m, aW)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aJ:
	if u != 0 {
		goto cC
	}
	fw = 0
	R = l0
	S = l1
	T = b
	U = 50
	V = fw
	W = fw
	X = i
	goto e
cz:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[242])))
	aX = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, fq, kb)
	a = m.M
	if aX != 0 {
		goto cB
	}
	goto cA
cC:
	ke = m.G9
	if u == ke {
		goto aK
	}
	kf = m.G10
	if u == kf {
		goto aK
	}
	kg = m.G5
	if u != kg {
		goto cD
	}
aK:
	kh = m.G9
	fz = base.B2i32(u == kh)
cE:
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	if fz == 0 {
		goto aG
	}
	goto aF
cD:
	fx = 0
	fy = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if fy < fx {
		hj = u
		hk = fx
		goto T
	}
	fz = fy
	goto cE
cu:
	fF = 0
	kl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fG = Fn7785(m, av, kl)
	a = m.M
	if !(fF <= fG) {
		a2 = fF
		a3 = av
		a4 = 53
		a5 = i
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto aM
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	if fG == 0 {
		H = cu
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	H = cu
	goto aw
cq:
	Fn7704(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aJ = b
	goto g
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aZ
	g1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g1 {
		K = aZ
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g1 + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = k4
cF:
	k5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k6 = m.G21
	if k5 == k6 {
		goto cG
	}
	cJ = 0
	g6 = -2147483645
	a0 = K
	g7 = b + 48 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k9
	a1 = Fn7711(m, a0, g7, g6)
	a = m.M
	Fn7673(m, cJ)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g8 {
		goto aO
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g9
	if g9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	ha = 66
	if a1 == 0 {
		e = l0
		f = l1
		d = b
		g = ha
		goto a
	}
	hb = Fn7784(m, l0, a1, b+76)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hc {
		goto aP
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hd
	if hd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aP:
	if hb == 1 {
		goto cI
	}
	if hb != 0 {
		e = l0
		f = l1
		d = b
		g = ha
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	he = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < he {
		goto c
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = hf
	if hf == 0 {
		hg = cK
		goto aA
	}
	goto c
N:
	k1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k2 = m.G21
	if k1 == k2 {
		goto cJ
	}
	bA = 0
	aA = A
	gN = -2147483648
	gO = cp
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	k3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[243])))
	if ah == 0 {
		gX = bA
		gY = aA
		gZ = ag
		goto cL
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gP + 1
cM:
	gQ = m.Env.PyObject_Vectorcall(m, aA, gO, gN, ah)
	a = m.M
	Fn7673(m, bA)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aQ:
	gT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gT {
		goto aR
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gU
	if gU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aR:
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto aS
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aS:
	if gQ != 0 {
		aZ = gQ
		goto aN
	}
	cG = 0
	gX = cG
	gY = cG
	gZ = cG
cL:
	g0 = 0
	bF = gX
	bG = gY
	bH = 63
	bI = g0
	bJ = gZ
	bK = g0
	goto G
aB:
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[233])))
	J = Fn7776(m, kW)
	a = m.M
	if J != 0 {
		goto cN
	}
	e = l0
	f = l1
	d = b
	g = 65
	goto a
cm:
	kw = m.Env.PyObject_GetAttr(m, cx, fR)
	a = m.M
	r = kw
	goto cn
co:
	kx = m.G9
	if r == kx {
		goto aT
	}
	ky = m.G10
	if r == ky {
		goto aT
	}
	kz = m.G5
	if r != kz {
		goto cO
	}
aT:
	kA = m.G9
	fV = base.B2i32(r == kA)
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	if fV == 0 {
		goto aB
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[244])))
	I = Fn7776(m, kC)
	a = m.M
	if I != 0 {
		goto cQ
	}
	e = l0
	f = l1
	d = b
	g = 61
	goto a
cO:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fT <= fU {
		fV = fU
		goto cP
	}
	ai = 60
	aj = 0
	ak = fT
	al = r
	goto f
cQ:
	kD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kE = m.G21
	if kD == kE {
		goto cR
	}
	bx = 0
	aw = I
	f2 = -2147483648
	f3 = cp
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	kF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kF
	kG = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[225])))
	if ac != 0 {
		goto cT
	}
	ga = bx
	gb = aw
cU:
	bB = ga
	bC = 61
	bD = 0
	bE = gb
	goto r
cR:
	cy = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fY + 1
cV:
	fZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fZ {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fZ + 1
cW:
	f0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f0 {
		goto aV
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f1
	if f1 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aV:
	bx = cz
	aw = cy
	f2 = 1
	f3 = b + 48
	goto cS
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gc {
		by = v
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gc + 1
	kH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	by = kH
cY:
	kI = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[245])))
	kJ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if ge == 0 {
		goto cZ
	}
	kK = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, by, gd)
	a = m.M
	ad = kK
c0:
	if ad != 0 {
		goto c1
	}
	bR = l0
	bS = l1
	bT = b
	bU = 62
	bV = 0
	bW = v
	goto R
cT:
	f4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f4 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4 + 1
c2:
	v = m.Env.PyObject_Vectorcall(m, aw, f3, f2, ac)
	a = m.M
	Fn7673(m, bx)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f5 {
		goto aW
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f6
	if f6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	f7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f7 {
		goto aX
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f8
	if f8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aX:
	if v != 0 {
		goto cX
	}
	f9 = 0
	ga = f9
	gb = f9
	goto cU
cZ:
	kL = m.Env.PyObject_GetAttr(m, by, gd)
	a = m.M
	ad = kL
	goto c0
c1:
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[240])))
	ax = m.Env.PyNumber_Add(m, kN, ad)
	a = m.M
	if ax == 0 {
		cA = 0
		a6 = ad
		a7 = 62
		a8 = cA
		a9 = v
		ba = cA
		bb = cA
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gf {
		goto aY
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gg
	if gg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	kO = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[246])))
	if ae == 0 {
		gp = ax
		gq = v
		goto c3
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gh + 1
c4:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[247])))
	gi = m.Env.PyObject_VectorcallMethod(m, kQ, b+48, int32(-2147483647), ae)
	a = m.M
	Fn7673(m, v)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gj {
		goto aZ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gk
	if gk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aZ:
	gl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gl {
		goto a0
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gm
	if gm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a0:
	if gi != 0 {
		goto c5
	}
	gn = 0
	gp = gn
	gq = gn
c3:
	bB = gp
	bC = 62
	bD = 0
	bE = gq
	goto r
c5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gi
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[248])))
	A = Fn7776(m, kS)
	a = m.M
	if A == 0 {
		e = l0
		f = l1
		d = b
		g = 63
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kT = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kU = m.G27
	if kT != kU {
		goto c6
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gr {
		ag = ay
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gr + 1
	ag = ay
	goto N
c6:
	gs = m.Env.PyObject_Str(m, ay)
	a = m.M
	if gs != 0 {
		ag = gs
		goto N
	}
	gt = 0
	a2 = gt
	a3 = A
	a4 = 63
	a5 = gt
	goto l
cN:
	kX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kY = m.G21
	if kX == kY {
		goto c7
	}
	bz = 0
	gy = -2147483647
	az = J
	gz = cp
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	cD = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k0
	af = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[236])))
	if af == 0 {
		gH = bz
		gI = az
		goto c9
	}
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gA + 1
da:
	gB = m.Env.PyObject_Vectorcall(m, az, gz, gy, af)
	a = m.M
	Fn7673(m, bz)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gC {
		goto a1
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gD
	if gD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a1:
	gE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gE {
		goto a2
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gF
	if gF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a2:
	if gB != 0 {
		aZ = gB
		goto aN
	}
	gG = 0
	gH = gG
	gI = gG
c9:
	bB = gH
	bC = 65
	bD = gI
	bE = 0
	goto r
c7:
	cB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gu {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gu + 1
db:
	gv = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gv {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gv + 1
dc:
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gw {
		goto a3
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gx
	if gx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	bz = cC
	gy = 2
	az = cB
	gz = b + 48
	goto c8
cJ:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gJ + 1
dd:
	gK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gK {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gK + 1
de:
	gL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gL {
		goto a4
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gM
	if gM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a4:
	bA = cF
	aA = cE
	gN = 1
	gO = b + 48
	goto cK
cG:
	cH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g2 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g2 + 1
df:
	g3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < g3 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = g3 + 1
dg:
	g4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g4 {
		goto a5
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g5
	if g5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a5:
	cJ = cI
	g6 = 4
	a0 = cH
	g7 = b + 48
	goto cH
cI:
	Fn7704(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aJ = b
	goto g
bf:
	lc = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	k = lc
	goto bg
B:
	lq = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	c1 = lq
	goto P
O:
	if hA&67108864 == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= cU {
		goto dh
	}
	c0 = 0
a6:
	c1 = c0
	goto P
h:
	hG = bj
	goto bk
bi:
	cT = k
di:
	if cT == 0 {
		goto dj
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if hF != l {
		cT = hF
		goto di
	}
	bj = hB
	goto h
bj:
	cR = cQ + 16
	cS = hC + -1
dk:
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	hE = base.B2i32(hD == l)
	if hD == l {
		bj = hE
		goto h
	}
	if cS != 0 {
		cR = cR + 4
		cS = cS + -1
		goto dk
	}
	bj = hE
	goto h
dj:
	lj = m.G18
	bj = base.B2i32(l == lj)
	goto h
dh:
	cV = l + 16
	hH = cU
dl:
	lk = *(*int32)(unsafe.Add(a, uint32(cV)))
	if k == lk {
		goto dm
	}
	hI = hH + -1
	if hI != 0 {
		cV = cV + 4
		hH = hI
		goto dl
	}
	cW = 0
dn:
	aH = *(*int32)(unsafe.Add(a, uint32(l+16+cW<<2)))
	ll = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+84))
	if -1 < lm {
		goto n
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if ln&64 == 0 {
		goto n
	}
	bX = 1
	if k == aH {
		bk = bX
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cX == 0 {
		goto do
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if hJ < 1 {
		goto n
	}
	cY = cX + 16
	hK = hJ
dp:
	lo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if lo == aH {
		bk = bX
		goto o
	}
	hL = hK + -1
	if hL == 0 {
		goto n
	}
	cY = cY + 4
	hK = hL
	goto dp
dm:
	c0 = 1
	goto a6
o:
	c0 = bk
	goto a6
dq:
	bk = 0
	goto o
n:
	hN = cW + 1
	if hN != cU {
		cW = hN
		goto dn
	}
	goto dq
do:
	cZ = k
dr:
	if cZ == 0 {
		goto ds
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if hM != aH {
		cZ = hM
		goto dr
	}
	bk = bX
	goto o
ds:
	lp = m.G18
	if aH == lp {
		bk = bX
		goto o
	}
	goto n
bl:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hR {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hR + 1
dt:
	s = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	if s == 0 {
		goto a7
	}
	hS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hS + 1
a7:
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hT {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hT + 1
du:
	hU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hU {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hU + 1
dv:
	hV = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = n
	hW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hW {
		goto a8
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hX
	if hX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if s == 0 {
		B = bl
		C = 0
		D = o
		goto i
	}
dw:
	hY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hY {
		B = bl
		C = s
		D = o
		goto i
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hZ
	if hZ != 0 {
		B = bl
		C = s
		D = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = bl
	C = s
	D = o
	goto i
a8:
	if s != 0 {
		goto dw
	}
	B = bl
	C = 0
	D = o
	goto i
Q:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	goto d
bm:
	m.Env.PyException_SetCause(m, aI, n)
	a = m.M
	lv = m.G6
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	m.Env.PyErr_SetObject(m, lw, aI)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h9 {
		goto d
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ia
	if ia != 0 {
		goto d
	}
	ib = aI
	goto Q
}
func Fn8374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, fN, b, ag, a9, ba, bN, bb, bO, bc, bP, bd, bQ, be, bR, bf int32
	var bS, bg, bT, bh, bU, bi, bV, fO, fP, fQ, fR, bj, bW, fS, fT, bX int32
	var fU, fV, fW, fX, bY, fY, fZ, f0, f1, bZ, f2, f3, f4, f5, b0, f6 int32
	var f7, f8, f9, b1, ga, gb, b2, gc, av, b3, aw, gd, bk, ge, bl, b4 int32
	var bm, b5, bn, b6, bo, b7, bp, b8, bq, b9, br, ca, bs, cb, bt, cc int32
	var gf, gg, bu, cd, gh, gi, ce, gj, gk, gl, gm, cf, gn, gp, gq, gr int32
	var cg, gs, gt, gu, gv, ch, gw, gx, gy, gz, ci, gA, gB, cj, gC, ax int32
	var ck, ah, gD, cl, cm, gE, gF, gG, f, ay, q, cn, gH, co, ai, c int32
	var E, cp, gI, cq, gJ, cr, gK, gL, cs, ct, gM, cu, gN, cv, gO, gP int32
	var cw, cx, gQ, cy, gR, cz, gS, gT, cA, az, gU, cB, gV, bv, gW, aj int32
	var cC, cD, gX, gY, gZ, g0, g1, cE, r, g2, g3, g4, g5, cF, g6, cG int32
	var cH, cI, cJ, bw, K, g7, g8, bx, by, cK, cL, cM, cN, cO, L, ak int32
	var cP, N, cQ, cR, cS, cT, cU, cV, g9, ha, bz, g, cW, cX, hb, hc int32
	var hd, he, cY, hf, cZ, F, c0, hg, bA, c1, hh, hi, O, hj, c2, hk int32
	var c3, hl, d, hm, c4, hn, c5, ho, hp, c6, c7, hq, c8, hr, c9, hs int32
	var ht, da, db, dc, hu, hv, bB, aA, dd, de, df, dg, hw, dh, hx, di int32
	var hy, hz, y, hA, dj, hB, dk, hC, hD, i, bC, dl, dm, hE, dn, hF int32
	var do, bD, hG, hH, dp, hI, hJ, hK, hL, dq, aB, dr, ds, dt, du, hM int32
	var dv, hN, dw, hO, hP, P, dx, dy, hQ, dz, dA, hR, bE, hS, al, dB int32
	var dC, hT, hU, hV, dD, s, hW, dE, hX, dF, hY, hZ, Q, dG, h0, h1 int32
	var bF, bG, dH, dI, dJ, dK, dL, R, dM, am, e, dN, dO, dP, dQ, dR int32
	var dS, dT, h2, dU, h3, dV, h4, h5, G, aC, dW, dX, dY, S, h6, dZ int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, aD, ij, d0, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, aE, o, iv, d1, iw, d2, ix int32
	var iy, h, bH, iz, d3, d4, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, aF, iL, bI, d5, d6, A, d7, iM, iN, d8, iO, iP, d9, ea, eb int32
	var ec, ed, aG, ee, ef, eg, eh, t, bJ, iQ, ei, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, aH, z, i2, i3, ej, i4, i5, ek, el, em int32
	var en, eo, aI, ep, eq, er, es, et, eu, u, i6, ev, i7, ew, i8, i9 int32
	var p, ex, ey, ez, ja, jb, aJ, eA, bK, eB, eC, eD, eE, eF, H, I int32
	var jc, eG, jd, eH, je, jf, eI, jg, eJ, jh, ji, aK, eK, eL, eM, eN int32
	var eO, eP, eQ, B, C, D, eR, eS, bL, T, U, J, V, W, eT, eU int32
	var X, Y, Z, aa, ab, eV, eW, an, ao, ap, aq, aL, aM, aN, aO, eX int32
	var eY, eZ, e0, e1, e2, ar, as, at, e3, v, w, x, j, k, l, n int32
	var e4, ac, ad, ae, af, e5, e6, e7, e8, e9, fa, aP, fb, fc, aQ, fd int32
	var fe, aR, ff, fg, aS, fh, fi, aT, fj, fk, aU, fl, fm, aV, fn, fo int32
	var aW, fp, fq, aX, fr, fs, ft, aY, jj, jk, jl, aZ, fu, fv, a0, fw int32
	var fx, a1, fy, fz, a2, fA, fB, a3, fC, fD, a4, fE, fF, a5, fG, fH int32
	var a6, fI, fJ, a7, fK, fL, fM, au int32
	var a8, jm, jn, jo, jp, jq int64
	_, _, _ = gD, gG, jl
	bM = 0
	fN = m.G0
	b = fN - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	ag = m.G1
	jm = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jq
	if l3 == bM {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto n
	}
	if a9 == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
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
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 21920
	gD = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aV
	}
	cl = ah + 5130
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 2 {
		goto aX
	}
	cm = 9
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	gE = m.G12
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, ah+104287, b)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a3 == 0 {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a4 == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a7 == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
v:
	fM = m.G1
	Fn8105(m, fM+78410, 327, fM+1715)
	a = m.M
	au = 0
j:
	m.G0 = b + 160
	return au
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 21920
	jj = m.G12
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, aY+104287, b+32)
	a = m.M
	goto n
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	co = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cp + 1
aZ:
	gI = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[256])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if cr == 0 {
		goto a0
	}
	gK = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, c, cq, ai)
	a = m.M
	cs = gK
a1:
	ct = 0
	if ct <= cs {
		goto a2
	}
	v = 0
	w = E
	x = 338
b:
	j = v
	k = 0
	l = w
	n = x
a:
	e4 = m.G1
	Fn8105(m, e4+78410, n, e4+1715)
	a = m.M
	ac = j
	ad = k
	ae = l
	af = ct
W:
	if ad == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aP == 0 {
		goto z
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fb {
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc
	if fc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto A
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fd {
		goto A
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fe
	if fe != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR == 0 {
		goto B
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ff {
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fg
	if fg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aS == 0 {
		goto C
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fh {
		goto C
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fi
	if fi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU == 0 {
		goto E
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aV == 0 {
		goto F
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fn {
		goto F
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fo
	if fo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fp {
		goto G
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fq
	if fq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 0 {
		au = af
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fr {
		au = af
		goto j
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fs
	if fs != 0 {
		au = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	au = af
	goto j
L:
	switch l2 + -2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ac
	case 6:
		goto ad
	case 7:
		goto a3
	default:
		goto aU
	}
M:
	fO = m.G1
	fP = Fn8316(m, l3, l1+l2<<2, b+64, b+112, l2, a9, fO+80351)
	a = m.M
	if fP < 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fQ != 0 {
		goto a4
	}
	fR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[254])))
	bW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
a4:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if fS != 0 {
		goto a6
	}
	fT = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < bX {
		goto a7
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = bX + 1
a7:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
a6:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if fW != 0 {
		goto a8
	}
	fX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bY {
		goto a9
	}
	fY = m.G5
	*(*int32)(unsafe.Add(a, uint32(fY))) = bY + 1
a9:
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fZ
a8:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f0 != 0 {
		goto ba
	}
	f1 = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < bZ {
		goto bb
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = bZ + 1
bb:
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f3
ba:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f4 != 0 {
		goto bc
	}
	f5 = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < b0 {
		goto bd
	}
	f6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f6))) = b0 + 1
bd:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f7
bc:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if f8 != 0 {
		goto be
	}
	f9 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < b1 {
		goto bf
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = b1 + 1
bf:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gb
be:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		aw = b2
		goto bg
	}
	gc = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[255])))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = av
	aw = av
bg:
	if 1 < uint32(l2) {
		f = aw
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if gd == 0 {
		ft = l2
		goto V
	}
	bk = l2 + 1
	if bk == 2 {
		f = aw
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b+112+bk<<2)))
	if ge == 0 {
		ft = bk
		goto V
	}
	f = aw
	goto d
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bi
	goto M
O:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bU + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	goto N
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bT {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bT + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	goto O
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bS + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	goto P
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bR + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	goto Q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	goto R
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bc
	goto S
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	goto T
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bN {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bN + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	goto U
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cb {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cb + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cc {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	gf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gf != 0 {
		goto bt
	}
	gg = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[254])))
	cd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cd {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cd + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
bt:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gh != 0 {
		goto bv
	}
	gi = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < ce {
		goto bw
	}
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(gj))) = ce + 1
bw:
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gk
bv:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gl != 0 {
		goto bx
	}
	gm = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < cf {
		goto by
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = cf + 1
by:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gp
bx:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gq != 0 {
		goto bz
	}
	gr = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < cg {
		goto bA
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = cg + 1
bA:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gt
bz:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if gu != 0 {
		goto bB
	}
	gv = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ch {
		goto bC
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = ch + 1
bC:
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gx
bB:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gy != 0 {
		goto bD
	}
	gz = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < ci {
		goto bE
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = ci + 1
bE:
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gB
bD:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		f = cj
		goto d
	}
	gC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[255])))
	ck = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ck {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	f = ax
	goto d
Y:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ca {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ca + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	goto X
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	goto Y
aa:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b8 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b8 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	goto Z
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b7 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b7 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	goto aa
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b6 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b6 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	goto ab
ad:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b5 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	goto ac
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b4 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bl
	goto ad
aV:
	cl = ah + 5883
	goto aW
aX:
	cm = 2
	goto aY
a0:
	gL = m.Env.PyObject_SetAttr(m, c, cq, ai)
	a = m.M
	cs = gL
	goto a1
a2:
	gM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[257])))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gN)+76))
	if cv == 0 {
		goto bN
	}
	gO = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, co)
	a = m.M
	cw = gO
bO:
	cx = 0
	if cx <= cw {
		goto bP
	}
	v = cx
	w = E
	x = 339
	goto b
bN:
	gP = m.Env.PyObject_SetAttr(m, c, cu, co)
	a = m.M
	cw = gP
	goto bO
bP:
	gQ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[258])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gR)+76))
	if cz == 0 {
		goto bQ
	}
	gS = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, c, cy, q)
	a = m.M
	cA = gS
bR:
	az = 0
	if az <= cA {
		goto bS
	}
	j = 0
	k = az
	l = E
	n = 340
	goto a
bQ:
	gT = m.Env.PyObject_SetAttr(m, c, cy, q)
	a = m.M
	cA = gT
	goto bR
bS:
	gU = m.G5
	if E != gU {
		d = E
		goto ae
	}
	cB = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[265])))
	bv = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[270])))
	gW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bv, gW)
	a = m.M
	if aj == 0 {
		goto bT
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cC {
		r = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC + 1
	r = aj
af:
	g2 = m.G9
	if q == g2 {
		goto ag
	}
	g3 = m.G10
	if q == g3 {
		goto ag
	}
	g4 = m.G5
	if q != g4 {
		goto bU
	}
ag:
	g5 = m.G9
	cG = base.B2i32(q == g5)
bV:
	if cG == 0 {
		goto bW
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	if cH < 1073741824 {
		cJ = cH
		bw = q
		goto ah
	}
	K = q
ai:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g8 = m.G21
	if g7 == g8 {
		goto bX
	}
	cO = b + 68
	L = 0
	ak = r
	cP = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = Fn8096(m, ak, cO, cP)
	a = m.M
	if L == 0 {
		goto H
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto H
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto aj
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	g9 = m.G5
	if N != 0 {
		goto bZ
	}
	v = 0
	w = g9
	x = 342
	goto b
al:
	j = 0
	k = az
	l = e3
	n = 342
	goto a
e:
	j = 0
	k = ar
	l = as
	n = at
	goto a
am:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	ar = eZ
	as = e0
	at = e1
	goto e
an:
	eX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eX {
		ar = aL
		as = aM
		at = aN
		goto e
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eY
	if eY != 0 {
		ar = aL
		as = aM
		at = aN
		goto e
	}
	eZ = aL
	e0 = aM
	e1 = aN
	e2 = aO
	goto am
k:
	if aq == 0 {
		ar = an
		as = ao
		at = ap
		goto e
	}
	aL = an
	aM = ao
	aN = ap
	aO = aq
	goto an
l:
	eV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eV {
		an = X
		ao = Y
		ap = Z
		aq = aa
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eW
	if eW != 0 {
		an = X
		ao = Y
		ap = Z
		aq = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	an = X
	ao = Y
	ap = Z
	aq = aa
	goto k
f:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eT {
		goto ao
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	if W == 0 {
		an = T
		ao = d
		ap = U
		aq = V
		goto k
	}
	X = T
	Y = d
	Z = U
	aa = V
	ab = W
	goto l
c:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		ar = az
		as = B
		at = C
		goto e
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	bL = 0
	if eS != 0 {
		j = bL
		k = bL
		l = B
		n = C
		goto a
	}
	eZ = bL
	e0 = B
	e1 = C
	e2 = D
	goto am
ae:
	hm = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[259])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hn)+76))
	if c5 == 0 {
		goto b0
	}
	ho = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, c, c4, d)
	a = m.M
	c6 = ho
b1:
	c7 = 0
	if c7 <= c6 {
		goto b2
	}
	v = c7
	w = d
	x = 343
	goto b
bT:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto b3
	}
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.G5
	g0 = m.Env.PyErr_GivenExceptionMatches(m, cD, gY)
	a = m.M
	if g0 == 0 {
		e3 = gZ
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	g1 = m.G5
	cE = Fn8112(m, bv)
	a = m.M
	if cE == 0 {
		e3 = g1
		goto al
	}
	r = cE
	goto af
bU:
	cF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	g6 = m.G5
	if 0 <= cF {
		cG = cF
		goto bV
	}
	B = g6
	C = 342
	D = r
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cJ + 1
	K = bw
	goto ai
bW:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		K = ai
		goto ai
	}
	cJ = cI
	bw = ai
	goto ah
bX:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
b4:
	cL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL + 1
b5:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	cO = b + 64
	L = by
	ak = bx
	cP = 2
	goto bY
bZ:
	ha = m.G5
	bz = 0
	g = Fn8324(m, N, bz, bz)
	a = m.M
	if g == 0 {
		X = 0
		Y = ha
		Z = 342
		aa = bz
		ab = N
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	hb = m.G9
	if g == hb {
		goto ar
	}
	hc = m.G10
	if g == hc {
		goto ar
	}
	hd = m.G5
	if g != hd {
		goto b6
	}
ar:
	he = m.G9
	cZ = base.B2i32(g == he)
b7:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if cZ != 0 {
		goto b8
	}
	if 1073741823 < F {
		goto as
	}
	c0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	hg = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[271])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c1 {
		O = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1 + 1
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[271])))
	O = hi
g:
	hj = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < c2 {
		goto at
	}
	hk = m.G5
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = c3
	if c3 != 0 {
		goto at
	}
	hl = m.G5
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
at:
	d = O
	goto ae
b6:
	cY = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	hf = m.G5
	if 0 <= cY {
		cZ = cY
		goto b7
	}
	B = hf
	C = 342
	D = g
	goto c
b8:
	if 1073741823 < F {
		O = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	if F == 1073741823 {
		O = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		O = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = g
	goto g
b0:
	hp = m.Env.PyObject_SetAttr(m, c, c4, d)
	a = m.M
	c6 = hp
	goto b1
b2:
	hq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[260])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hr)+76))
	if c9 == 0 {
		goto b9
	}
	hs = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, c, c8, cn)
	a = m.M
	da = hs
ca:
	db = 0
	if db <= da {
		goto cb
	}
	v = db
	w = d
	x = 344
	goto b
b9:
	ht = m.Env.PyObject_SetAttr(m, c, c8, cn)
	a = m.M
	da = ht
	goto ca
cb:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gH
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bB = 0
	aA = m.Env.PyObject_VectorcallMethod(m, hv, b+64, int32(-2147483646), bB)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if aA == 0 {
		v = bB
		w = d
		x = 345
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto av
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dg
	if dg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	hw = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[262])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if di == 0 {
		goto cd
	}
	hy = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	y = hy
ce:
	if y != 0 {
		goto cf
	}
	v = bB
	w = d
	x = 346
	goto b
cd:
	hz = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	y = hz
	goto ce
cf:
	hA = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[263])))
	hB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if dk == 0 {
		goto cg
	}
	hC = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, y, dj)
	a = m.M
	i = hC
ch:
	if i != 0 {
		goto ci
	}
	bC = 0
	T = bC
	U = 346
	J = y
	V = bC
	W = bC
	goto f
cg:
	hD = m.Env.PyObject_GetAttr(m, y, dj)
	a = m.M
	i = hD
	goto ch
ci:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	hE = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[264])))
	hF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hF)+64))
	if do == 0 {
		goto cj
	}
	bD = 346
	hG = m.G1
	hH = m.Env.Py_EnterRecursiveCall(m, hG+11065)
	a = m.M
	if hH != 0 {
		B = d
		C = bD
		D = i
		goto c
	}
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, i, dn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		aB = dp
		goto ax
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI != 0 {
		B = d
		C = bD
		D = i
		goto c
	}
	hJ = m.G1
	hK = m.G19
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	m.Env.PyErr_SetString(m, hL, hJ+43629)
	a = m.M
	B = d
	C = bD
	D = i
	goto c
ax:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ay
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	dt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dt {
		goto az
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = du
	if du != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	hM = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[258])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dw == 0 {
		goto ck
	}
	hO = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	P = hO
cl:
	if P != 0 {
		goto cm
	}
	v = 0
	w = d
	x = 347
	goto b
cj:
	dq = m.Env.PyObject_Call(m, i, dn, int32(0))
	a = m.M
	if dq != 0 {
		aB = dq
		goto ax
	}
	B = d
	C = 346
	D = i
	goto c
ck:
	hP = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	P = hP
	goto cl
cm:
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	hQ = m.G5
	if P != hQ {
		goto cn
	}
	dz = 0
	H = dz
	I = dz
I:
	jc = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[272])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jd)+76))
	if eH == 0 {
		goto co
	}
	je = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, ay)
	a = m.M
	eI = je
cp:
	if 0 <= eI {
		goto cq
	}
	j = H
	k = I
	l = d
	n = 354
	goto a
aB:
	v = 0
	w = d
	x = 348
	goto b
cn:
	dA = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[265])))
	bE = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[266])))
	hS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bE, hS)
	a = m.M
	if al == 0 {
		goto cr
	}
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		s = al
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dB + 1
	s = al
aC:
	hW = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[258])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dF == 0 {
		goto cs
	}
	hY = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	Q = hY
ct:
	if Q != 0 {
		goto cu
	}
	dG = 0
	X = dG
	Y = d
	Z = 348
	aa = dG
	ab = s
	goto l
cr:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto cv
	}
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dC, hU)
	a = m.M
	if hV == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	dD = Fn8112(m, bE)
	a = m.M
	if dD == 0 {
		goto aB
	}
	s = dD
	goto aC
cs:
	hZ = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	Q = hZ
	goto ct
cu:
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h1 = m.G21
	if h0 == h1 {
		goto cw
	}
	dL = b + 68
	R = 0
	dM = -2147483647
	am = s
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	e = Fn8096(m, am, dL, dM)
	a = m.M
	if R == 0 {
		goto J
	}
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	dP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dP {
		goto aD
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dQ
	if dQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	dT = 0
	if e != 0 {
		goto cy
	}
	v = dT
	w = d
	x = 348
	goto b
cw:
	bF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dH {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dH + 1
cz:
	dI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dI {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dI + 1
cA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	dL = b + 64
	R = bG
	dM = 2
	am = bF
	goto cx
cy:
	h2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[258])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dV == 0 {
		goto cB
	}
	h4 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	G = h4
cC:
	if G != 0 {
		goto cD
	}
	j = dT
	k = e
	l = d
	n = 349
	goto a
cB:
	h5 = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	G = h5
	goto cC
cD:
	aC = 0
	dW = Fn8375(m, e, G)
	a = m.M
	if !(aC <= dW) {
		T = e
		U = 349
		J = G
		V = aC
		W = 0
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto aG
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dY
	if dY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if dW == 0 {
		goto cE
	}
	h6 = m.G27
	if S != h6 {
		goto cF
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dZ {
		t = f
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 1
	t = f
aH:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G27
	if bJ != iQ {
		goto cG
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		z = e
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 1
	z = e
aI:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ej = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	i4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+16))
	el = 25
	em = 31
	en = 2
	eo = 7
	aI = Fn8373(m, b+64, 3, i4+i5+19, ek<<(uint(el)%32)>>(uint(em)%32)+int32(uint32(ek)>>(uint(en)%32))&eo|(ej<<(uint(el)%32)>>(uint(em)%32)+int32(uint32(ej)>>(uint(en)%32))&eo))
	a = m.M
	if aI != 0 {
		goto cH
	}
	T = e
	U = 350
	J = t
	V = aC
	W = z
	goto f
h:
	i6 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[262])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ew == 0 {
		goto cI
	}
	i8 = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	p = i8
cJ:
	ex = 353
	if p == 0 {
		j = u
		k = e
		l = d
		n = ex
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ey {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ey + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	ez = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	aJ = m.Env.PyObject_VectorcallMethod(m, jb, b+148, int32(-2147483645), int32(0))
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto K
	}
	bK = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		eC = bK
		goto cL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB
cL:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	if eD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if aJ == 0 {
		j = u
		k = e
		l = d
		n = ex
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eE {
		H = u
		I = e
		goto I
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eF
	if eF != 0 {
		H = u
		I = e
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	H = u
	I = e
	goto I
aJ:
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	u = et
	goto h
cE:
	ij = m.G27
	if S != ij {
		goto cM
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		o = f
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d0 + 1
	o = f
aK:
	iv = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[258])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d2 == 0 {
		goto cN
	}
	ix = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, c, d1)
	a = m.M
	h = ix
cO:
	if h != 0 {
		goto cP
	}
	aL = e
	aM = d
	aN = 352
	aO = o
	goto an
cF:
	h7 = m.G28
	if S != h7 {
		goto cQ
	}
	h8 = m.G28
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+44))
	ia = m.T0[h9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aD = ia
aL:
	if aD != 0 {
		t = aD
		goto aH
	}
	j = 0
	k = e
	l = d
	n = 350
	goto a
cQ:
	ib = m.G29
	if S == ib {
		ic = m.G29
		id = *(*int32)(unsafe.Add(a, uint32(ic)+44))
		ie = m.T0[id].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aD = ie
		goto aL
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[267])))
	ii = m.Env.PyObject_Format(m, f, ih)
	a = m.M
	aD = ii
	goto aL
cM:
	ik = m.G28
	if S != ik {
		goto cR
	}
	il = m.G28
	im = *(*int32)(unsafe.Add(a, uint32(il)+44))
	in = m.T0[im].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aE = in
aM:
	if aE != 0 {
		o = aE
		goto aK
	}
	j = 0
	k = e
	l = d
	n = 352
	goto a
cR:
	io = m.G29
	if S == io {
		ip = m.G29
		iq = *(*int32)(unsafe.Add(a, uint32(ip)+44))
		ir = m.T0[iq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aE = ir
		goto aM
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[267])))
	iu = m.Env.PyObject_Format(m, f, it)
	a = m.M
	aE = iu
	goto aM
cN:
	iy = m.Env.PyObject_GetAttr(m, c, d1)
	a = m.M
	h = iy
	goto cO
cP:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iz = m.G27
	if bH != iz {
		goto cS
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d3 {
		A = h
		goto cT
	}
	d4 = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = d4
	bI = d4
	d5 = h
cU:
	if 1073741823 < bI {
		goto aN
	}
	d6 = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	A = d5
cT:
	d7 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	d8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	iO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ea = 25
	eb = 31
	ec = 2
	ed = 7
	aG = Fn8373(m, b+64, 4, iO+iP+13, d9<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d9)>>(uint(ec)%32))&ed|(d8<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d8)>>(uint(ec)%32))&ed))
	a = m.M
	if aG != 0 {
		goto cV
	}
	T = e
	U = 352
	J = A
	V = o
	W = 0
	goto f
cS:
	iA = m.G28
	if bH != iA {
		goto cW
	}
	iB = m.G28
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aF = iD
aO:
	if aF != 0 {
		goto cX
	}
	X = e
	Y = d
	Z = 352
	aa = o
	ab = h
	goto l
cW:
	iE = m.G29
	if bH == iE {
		iF = m.G29
		iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
		iH = m.T0[iG].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aF = iH
		goto aO
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[267])))
	iK = m.Env.PyObject_Format(m, h, iJ)
	a = m.M
	aF = iK
	goto aO
cX:
	iL = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = iL
	d5 = aF
	goto cU
cV:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aP
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		u = aG
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		u = aG
		goto h
	}
	et = aG
	eu = A
	goto aJ
cG:
	iR = m.G28
	if bJ != iR {
		goto cY
	}
	iS = m.G28
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aH = iU
aQ:
	if aH != 0 {
		z = aH
		goto aI
	}
	T = e
	U = 350
	J = t
	V = aC
	W = 0
	goto f
cY:
	iV = m.G29
	if bJ == iV {
		iW = m.G29
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aH = iY
		goto aQ
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[267])))
	i1 = m.Env.PyObject_Format(m, e, i0)
	a = m.M
	aH = i1
	goto aQ
cH:
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		goto aR
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		u = aI
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		u = aI
		goto h
	}
	et = aI
	eu = z
	goto aJ
cI:
	i9 = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	p = i9
	goto cJ
co:
	jf = m.Env.PyObject_SetAttr(m, c, eG, ay)
	a = m.M
	eI = jf
	goto cp
cq:
	jg = m.G5
	if ay == jg {
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eJ {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, ji, b+148, int32(-2147483646), int32(0))
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		goto aS
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if aK != 0 {
		goto c0
	}
	j = H
	k = I
	l = d
	n = 356
	goto a
m:
	eO = m.G5
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < eP {
		ac = H
		ad = I
		ae = d
		af = eO
		goto W
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eP + 1
	ac = H
	ad = I
	ae = d
	af = eQ
	goto W
c0:
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto m
}
