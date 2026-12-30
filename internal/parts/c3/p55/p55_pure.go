//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p54"
	"unsafe"
)

func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 15101
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 20997
	hn = m.G15
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, aP+99579, b+16)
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
	Fn1341(m, hi+15082, 397, hi+2240)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi + 15101
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi + 20997
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, bi+99579, b+48)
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
	Fn1327(m, da)
	a = m.M
	Fn1327(m, db)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dc
	h2 = m.G38
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = Fn1340(m, ak, h3)
	a = m.M
	if h4 != 0 {
		goto br
	}
	dd = dc
	de = 406
bs:
	Fn1343(m, ak, K, J, L)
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
	Fn1341(m, gZ+15082, gQ, gZ+2240)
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
	hr = Fn1439(m, l3, cs, b+80, b+72, l2, aO, hq+15101)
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
	hm = Fn1439(m, l3, cs, b+80, b+72, l2, aO, hl+15101)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = di + 15672
	h8 = m.G4
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, di+99830, b)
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
	Fn1343(m, ak, K, J, L)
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
	hK = m.G18
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, cM, hL)
	a = m.M
	if hM == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cN = Fn1353(m, bw)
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
		hT = Fn1358(m, n, C)
		a = m.M
		i = hT
		goto ak
	}
bM:
	hU = Fn1359(m, n, C)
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
	m.Env.PyErr_SetString(m, il, ij+37622)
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
	j8 = m.G16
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
	ie = m.G32
	if dr == ie {
		goto aq
	}
	ig = m.G31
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
	ip = m.G32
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
	iu = Fn1476(m)
	a = m.M
	aT = iu
	goto G
av:
	*(*int32)(unsafe.Add(a, uint32(bO))) = dD + 1
	g = bO
	goto r
ce:
	ir = m.G31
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
	ix = Fn1478(m, g, b+120, b+112)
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
	Fn1477(m, g)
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
	jj = m.G23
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
	iC = m.G18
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
	bS = Fn1353(m, bR)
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
	ju = m.G23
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
	iZ = m.G18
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
	bX = Fn1353(m, bW)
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
	jf = m.G18
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, es, jg)
	a = m.M
	if jh == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	et = Fn1353(m, b1)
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
	jq = m.G18
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eN, jr)
	a = m.M
	if js == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eO = Fn1353(m, b3)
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
	j5 = m.G23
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
	jD = m.G18
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, fg, jE)
	a = m.M
	if jF == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	cb = Fn1353(m, ca)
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
	j2 = m.G23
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
	aZ = Fn1347(m, aA, fF, fG)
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
	jT = m.G18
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
	ce = Fn1353(m, cd)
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
	jY = m.G18
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fy, jZ)
	a = m.M
	if j0 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	fz = Fn1353(m, cf)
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
	ka = Fn1351(m, ab, H)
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
	kg = m.G21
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
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return -1
}
func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, iV, b, eg, co, eh, c4, ei, c5, ej, c6, ek, iW, el, iX, c7 int32
	var em, c8, en, c9, eo, cp, iY, iZ, i0, i1, ep, i2, eq, er, da, db int32
	var i3, dc, dd, ar, as, i4, i5, i6, i7, es, i8, et, at, eu, de, i9 int32
	var ev, ja, jb, c, ew, jc, by, jd, ex, je, jf, jg, jh, ji, df, ey int32
	var ez, jj, dg, jk, bz, eA, eB, jl, jm, jn, eC, Y, eD, jo, jp, bA int32
	var bB, eE, eF, dh, di, eG, eH, B, Z, cq, cr, eI, au, eJ, eK, eL int32
	var eM, eN, eO, av, eP, eQ, eR, eS, x, eT, jq, jr, d, eU, js, dj int32
	var jt, bC, eV, eW, ju, jv, jw, eX, u, eY, n, eZ, jx, jy, jz, jA int32
	var dk, jB, jC, jD, jE, aw, e0, e1, jF, jG, dl, dm, e2, e3, e4, e5 int32
	var ax, e6, e7, bD, ay, e8, e9, fa, fb, fc, fd, fe, f, C, ff, fg int32
	var aa, cs, o, l, v, az, fh, jH, jI, bE, bF, fi, fj, dn, do, fk int32
	var fl, D, ab, ct, cu, fm, g, fn, fo, fp, fq, fr, fs, ft, fu, jJ int32
	var dp, jK, bG, fv, fw, jL, jM, jN, fx, p, fy, jO, dq, jP, bH, fz int32
	var fA, jQ, jR, jS, fB, ac, fC, bI, fD, fE, jT, jU, dr, ds, fF, fG int32
	var fH, fI, aA, bJ, fJ, fK, h, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var aB, e, fU, fV, fW, fX, fY, fZ, jV, jW, bK, bL, f0, f1, dt, du int32
	var f2, f3, E, ad, cv, cw, f4, i, f5, f6, f7, f8, f9, ga, gb, q int32
	var gc, jX, jY, jZ, j0, dv, j1, j2, j3, j4, ae, gd, ge, gf, gg, gh int32
	var gi, gj, j5, j6, j7, j8, dw, j9, ka, kb, kc, y, gk, kd, dx, ke int32
	var bM, gl, gm, kf, kg, kh, gn, z, ki, kj, dy, dz, gp, gq, gr, gs int32
	var gt, bN, gu, aC, aD, gv, gw, gx, gy, gz, gA, aE, dA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, kk, kl, k, gK, F, gL, r, gM, km, kn int32
	var ko, kp, dB, kq, kr, ks, kt, af, gN, gO, s, dC, gP, gQ, gR, gS int32
	var gT, ku, kv, bO, bP, gU, gV, dD, dE, gW, gX, G, ag, cx, cy, gY int32
	var j, gZ, g0, g1, g2, kw, bQ, kx, g3, ky, kz, kA, kB, kC, dF, g4 int32
	var kD, kE, H, kF, kG, dG, dH, g5, g6, g7, g8, g9, dI, bR, ha, aF int32
	var hb, hc, hd, ah, he, hf, hg, hh, kH, kI, aG, cz, hi, hj, hk, hl int32
	var hm, kJ, kK, I, kL, kM, dJ, dK, hn, ho, hp, hq, bS, hr, dL, hs int32
	var aH, ht, hu, ai, hv, hw, hx, hy, kN, kO, aI, cA, hz, hA, hB, hC int32
	var hD, hE, J, hF, aJ, aK, hG, hH, dM, dN, dO, dP, cB, cC, dQ, dR int32
	var dS, dT, dU, dV, cD, dW, bT, cE, cF, bU, cG, cH, cI, cJ, cK, cL int32
	var cM, hI, hJ, dX, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, hK, hL int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, A, w, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, hM, hN, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, hO, hP, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, hQ, hR, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, hS, ea, eb, ec, ed, ee, cf int32
	var aj, ak, al, am, an, ao, ap, aq, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var cg, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ii, ij, ik int32
	var il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, X, t, cX, iE, iF, cY, iG, iH, cZ, iI, iJ, ch, c0 int32
	var kP, kQ, kR, c1, iK, iL, c2, iM, iN, c3, iO, iP, iQ, ci, cj int32
	var kS, kT int64
	var kU, kV, kW, iR, ck, kX, iS, cl, kY, iT, cm, kZ, iU, cn, k0, k1 float64
	_, _ = i0, kR
	ef = 0
	iV = m.G0
	b = iV - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	eg = m.G1
	kS = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kT
	if l3 == ef {
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto g
	}
	if co == 0 {
		goto aa
	}
	eh = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cp + 48868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp + 20997
	iY = m.G15
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, cp+99579, b)
	a = m.M
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c2 == 0 {
		goto t
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iM {
		goto t
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = iN
	if iN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c3 == 0 {
		goto u
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iO {
		goto u
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = iP
	if iP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
u:
	iQ = m.G1
	Fn3334(m, iQ+48854, 625, iQ+2103)
	a = m.M
	ci = 0
	cj = b
i:
	m.G0 = cj + 96
	return ci
g:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c1 == 0 {
		goto h
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iK {
		goto h
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iL
	if iL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0 + 48868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c0 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0 + 20997
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, c0+99579, b+32)
	a = m.M
	goto g
bj:
	ch = as + 2
	goto d
bk:
	ch = as + 3
	goto d
bl:
	ch = l2 + db
	goto d
j:
	i8 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[20])))
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	de = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i9 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ev == 0 {
		goto bm
	}
	ja = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, de, et)
	a = m.M
	c = ja
bn:
	if c != 0 {
		goto bo
	}
	ew = m.G1
	Fn3334(m, ew+48854, 641, ew+2103)
	a = m.M
	X = 0
	t = b
k:
	cX = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if cX == 0 {
		goto v
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iE {
		goto v
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iF
	if iF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
v:
	cY = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cY == 0 {
		goto w
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iG {
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iH
	if iH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
w:
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if cZ == 0 {
		ci = X
		cj = t
		goto i
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < iI {
		ci = X
		cj = t
		goto i
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iJ
	if iJ != 0 {
		ci = X
		cj = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	ci = X
	cj = t
	goto i
ad:
	eq = 3
	er = l2 & eq
	if er == eq {
		dd = l2
		goto bp
	}
	da = b + 80 + l2<<2
	db = 0
bq:
	i3 = *(*int32)(unsafe.Add(a, uint32(da)))
	if i3 == 0 {
		goto bl
	}
	dc = db + 1
	if er^dc != 3 {
		da = da + 4
		db = dc
		goto bq
	}
	dd = l2 + dc
bp:
	if uint32(l2) < 3 {
		goto j
	}
	ar = b + 80 + dd<<2
	as = dd
br:
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if i4 == 0 {
		ch = as
		goto d
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if i5 != 0 {
		goto bs
	}
	ch = as + 1
	goto d
bg:
	i1 = m.G1
	ep = 0
	i2 = Fn3419(m, l3, eh, b+64, b+80, l2, co, i1+48868, ep)
	a = m.M
	if i2 < ep {
		goto g
	}
	goto ad
aa:
	if l2 != 3 {
		goto bi
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = em + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	en = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < en {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = en + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c9
	goto j
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ek {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ek + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	iW = m.G1
	el = 0
	iX = Fn3419(m, l3, eh, b+64, b+80, l2, co, iW+48868, el)
	a = m.M
	if iX < el {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ad
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ej {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ej + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	goto ab
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ei {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ei + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	goto ac
bs:
	i6 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if i6 == 0 {
		goto bj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if i7 == 0 {
		goto bk
	}
	es = as + 4
	if es != 3 {
		ar = ar + 16
		as = es
		goto br
	}
	goto j
bm:
	jb = m.Env.PyObject_GetAttr(m, de, et)
	a = m.M
	c = jb
	goto bn
bo:
	jc = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[21])))
	jd = m.G5
	if by == jd {
		goto ae
	}
	ex = *(*int32)(unsafe.Add(a, uint32(at)+4))
	je = m.G34
	if ex != je {
		goto bz
	}
	kU = *(*float64)(unsafe.Add(a, uint32(at)+8))
	kV = *(*float64)(unsafe.Add(a, uint32(by)+8))
	if base.F64_le(kU, kV) != 0 {
		goto x
	}
bA:
	eT = 0
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[22])))
	d = Fn3520(m, jr, at, float64(0.5))
	a = m.M
	if d != 0 {
		goto bB
	}
	ec = 645
	ed = 0
	ee = eT
af:
	cf = 0
	aj = ec
	ak = cf
	al = ed
	am = cf
	an = cf
	ao = cf
	ap = cf
	aq = ee
b:
	hT = 0
	hU = aj
	hV = ak
	hW = al
	hX = am
	hY = an
	hZ = ao
	h0 = ap
	h1 = aq
	h2 = hT
	h3 = hT
bC:
	h4 = m.G1
	Fn3334(m, h4+48854, hU, h4+2103)
	a = m.M
	h5 = c
	h6 = b
	h7 = hV
	h8 = hW
	h9 = hX
	ia = hY
	ib = hZ
	ic = h0
	id = h1
	ie = h2
	ig = h3
bD:
	ih = 0
	cg = h5
	bm = ih
	bn = h6
	bo = h7
	bp = h8
	bq = h9
	br = ia
	bs = ib
	bt = ic
	bu = id
	bv = ie
	bw = ig
	bx = ih
ag:
	ii = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ii {
		goto ah
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij
	if ij != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ah:
	if bp == 0 {
		goto y
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ik {
		goto y
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = il
	if il != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	if bu == 0 {
		goto z
	}
	im = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < im {
		goto z
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = in
	if in != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
z:
	if bt == 0 {
		goto A
	}
	io = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < io {
		goto A
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ip
	if ip != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iq {
		goto B
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ir
	if ir != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	if br == 0 {
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < is {
		goto C
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = it
	if it != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	if bq == 0 {
		goto D
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iu {
		goto D
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iv
	if iv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
D:
	if bo == 0 {
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iw {
		goto E
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ix
	if ix != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
E:
	if bv == 0 {
		goto F
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iy {
		goto F
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iz
	if iz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
F:
	if bw == 0 {
		goto G
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iA {
		goto G
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iB
	if iB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
G:
	if bx == 0 {
		X = bm
		t = bn
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iC {
		X = bm
		t = bn
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iD
	if iD != 0 {
		X = bm
		t = bn
		goto k
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	X = bm
	t = bn
	goto k
H:
	ec = ea
	ed = eb
	ee = 0
	goto af
ai:
	ec = 646
	ed = d
	ee = eT
	goto af
c:
	hS = m.G1
	Fn3334(m, hS+48854, be, hS+2103)
	a = m.M
	h5 = ba
	h6 = bb
	h7 = bc
	h8 = bd
	h9 = bf
	ia = bg
	ib = bh
	ic = bi
	id = bj
	ie = bk
	ig = bl
	goto bD
l:
	hQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hQ {
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		be = a1
		bf = a2
		bg = a3
		bh = a4
		bi = a5
		bj = a6
		bk = a7
		bl = a8
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hR
	if hR != 0 {
		ba = aX
		bb = aY
		bc = aZ
		bd = a0
		be = a1
		bf = a2
		bg = a3
		bh = a4
		bi = a5
		bj = a6
		bk = a7
		bl = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ba = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = a5
	bj = a6
	bk = a7
	bl = a8
	goto c
m:
	if ce == 0 {
		ba = c
		bb = b
		bc = b4
		bd = b5
		be = b6
		bf = b7
		bg = b8
		bh = b9
		bi = ca
		bj = cb
		bk = cc
		bl = cd
		goto c
	}
	aX = c
	aY = b
	aZ = b4
	a0 = b5
	a1 = b6
	a2 = b7
	a3 = b8
	a4 = b9
	a5 = ca
	a6 = cb
	a7 = cc
	a8 = cd
	a9 = ce
	goto l
n:
	hO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hO {
		b4 = aM
		b5 = aN
		b6 = aO
		b7 = aP
		b8 = aQ
		b9 = aR
		ca = aS
		cb = aT
		cc = aU
		cd = aV
		ce = aW
		goto m
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hP
	if hP != 0 {
		b4 = aM
		b5 = aN
		b6 = aO
		b7 = aP
		b8 = aQ
		b9 = aR
		ca = aS
		cb = aT
		cc = aU
		cd = aV
		ce = aW
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	b4 = aM
	b5 = aN
	b6 = aO
	b7 = aP
	b8 = aQ
	b9 = aR
	ca = aS
	cb = aT
	cc = aU
	cd = aV
	ce = aW
	goto m
aj:
	if dY == 0 {
		b4 = dZ
		b5 = d0
		b6 = d1
		b7 = d2
		b8 = d3
		b9 = d4
		ca = d5
		cb = d6
		cc = d7
		cd = d8
		ce = d9
		goto m
	}
	aL = dY
	aM = dZ
	aN = d0
	aO = d1
	aP = d2
	aQ = d3
	aR = d4
	aS = d5
	aT = d6
	aU = d7
	aV = d8
	aW = d9
	goto n
a:
	hM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hM {
		goto ak
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hN
	if hN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	dY = K
	dZ = L
	d0 = P
	d1 = Q
	d2 = R
	d3 = S
	d4 = T
	d5 = U
	d6 = V
	d7 = W
	d8 = N
	d9 = O
	goto aj
o:
	A = 0
	if bV == A {
		dY = bW
		dZ = A
		d0 = bX
		d1 = bY
		d2 = bZ
		d3 = b0
		d4 = b1
		d5 = b2
		d6 = b3
		d7 = A
		d8 = A
		d9 = A
		goto aj
	}
	w = bV
	K = bW
	L = A
	N = A
	O = A
	P = bX
	Q = bY
	R = bZ
	S = b0
	T = b1
	U = b2
	V = b3
	W = A
	goto a
al:
	hK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hK {
		bV = cN
		bW = cO
		bX = cQ
		bY = cR
		bZ = cS
		b0 = cT
		b1 = cU
		b2 = cV
		b3 = cW
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hL
	if hL != 0 {
		bV = cN
		bW = cO
		bX = cQ
		bY = cR
		bZ = cS
		b0 = cT
		b1 = cU
		b2 = cV
		b3 = cW
		goto o
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	bV = cN
	bW = cO
	bX = cQ
	bY = cR
	bZ = cS
	b0 = cT
	b1 = cU
	b2 = cV
	b3 = cW
	goto o
I:
	hI = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hI {
		goto am
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hJ
	if hJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
am:
	dX = 0
	if cF == dX {
		bV = cE
		bW = dX
		bX = cG
		bY = cH
		bZ = cI
		b0 = cJ
		b1 = cK
		b2 = cL
		b3 = cM
		goto o
	}
	cN = cE
	cO = dX
	cP = cF
	cQ = cG
	cR = cH
	cS = cI
	cT = cJ
	cU = cK
	cV = cL
	cW = cM
	goto al
x:
	ez = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[23])))
	dg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[24])))
	jk = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, jj, dg, jk)
	a = m.M
	if bz == 0 {
		goto bE
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eA {
		Y = bz
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eA + 1
	Y = bz
an:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
bF:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jp = m.G23
	if jo == jp {
		goto bG
	}
	B = 0
	Z = c
	cq = b + 68
	cr = -2147483648
J:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	au = Fn3320(m, Z, cq, cr)
	a = m.M
	if B == eI {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	eL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eL {
		goto ao
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eM
	if eM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	if au != 0 {
		goto bH
	}
	eO = 0
bI:
	av = 0
	cE = 0
	cF = eO
	bU = Y
	cG = av
	cH = 643
	cI = av
	cJ = av
	cK = av
	cL = av
	cM = av
	goto I
ap:
	ey = 0
	if ey <= df {
		goto bJ
	}
	ea = 642
	eb = ey
	goto H
ae:
	jh = m.Env.PyObject_RichCompare(m, at, by, int32(1))
	a = m.M
	ji = Fn3425(m, jh)
	a = m.M
	df = ji
	goto ap
bz:
	jf = m.G12
	if ex != jf {
		goto ae
	}
	if at == by {
		goto x
	}
	jg = Fn3491(m, at, by)
	a = m.M
	df = jg
	goto ap
bJ:
	if df == 0 {
		goto bA
	}
	goto x
aq:
	ea = 643
	eb = 0
	goto H
bE:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bK
	}
	jl = m.G18
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, eB, jm)
	a = m.M
	if jn == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	eC = Fn3337(m, dg)
	a = m.M
	if eC == 0 {
		goto aq
	}
	Y = eC
	goto an
bG:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eE {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eE + 1
bL:
	eF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eF + 1
bM:
	dh = 1
	di = b + 64
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		B = bB
		Z = bA
		cq = di
		cr = dh
		goto J
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		B = bB
		Z = bA
		cq = di
		cr = dh
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = bB
	Z = bA
	cq = di
	cr = dh
	goto J
bN:
	eP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eP {
		goto ar
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eQ
	if eQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	eR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	x = 0
	cg = c
	bm = eN
	bn = b
	bo = x
	bp = 0
	bq = x
	br = x
	bs = x
	bt = x
	bu = x
	bv = x
	bw = x
	bx = x
	goto ag
bH:
	eN = Fn3460(m, Y, au, 0)
	a = m.M
	if eN != 0 {
		goto bN
	}
	eO = au
	goto bI
bB:
	eU = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[23])))
	dj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[25])))
	jt = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, js, dj, jt)
	a = m.M
	if bC == 0 {
		goto bO
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eV {
		u = bC
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eV + 1
	u = bC
at:
	eY = 0
	n = Fn3460(m, d, d, eY)
	a = m.M
	if n != 0 {
		goto bP
	}
	dW = 0
au:
	bT = 0
	cE = dW
	cF = eY
	bU = u
	cG = d
	cH = 646
	cI = bT
	cJ = bT
	cK = bT
	cL = bT
	cM = bT
	goto I
bO:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto bQ
	}
	ju = m.G18
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, eW, jv)
	a = m.M
	if jw == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eX = Fn3337(m, dj)
	a = m.M
	if eX == 0 {
		goto ai
	}
	u = eX
	goto at
bP:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jx = m.G34
	jy = m.G1
	if eZ != jx {
		goto bR
	}
	kW = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ck = kW
p:
	jE = m.Env.PyFloat_FromDouble(m, base.F64_add(ck, float64(1)))
	a = m.M
	aw = jE
bS:
	if aw == 0 {
		dW = n
		goto au
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	jF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jG = m.G23
	if jF == jG {
		goto bT
	}
	ax = 0
	e6 = b + 68
	e7 = -2147483647
	bD = u
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = Fn3320(m, bD, e6, e7)
	a = m.M
	if ax == 0 {
		goto L
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e8 {
		goto L
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e9
	if e9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	fc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fc {
		goto ax
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fd
	if fd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ax:
	if ay != 0 {
		goto bV
	}
	ea = 646
	eb = d
	goto H
bR:
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[26])))
	jA = m.G12
	if eZ != jA {
		goto bW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dk&1 != 0 {
		ck = float64(0)
		goto p
	}
	if 15 < uint32(dk) {
		goto bX
	}
	jB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = base.F64_convert_i32_s(jB * (1 - dk&2))
	goto p
bW:
	jD = m.Env.PyNumber_Add(m, jz, n)
	a = m.M
	aw = jD
	goto bS
bX:
	iR = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(iR, float64(-1)) != 0 {
		ck = iR
		goto p
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		ck = float64(-1)
		goto p
	}
	dW = n
	goto au
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < e2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = e2 + 1
bY:
	e3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < e3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = e3 + 1
bZ:
	e4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e4 {
		goto ay
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e5
	if e5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	ax = dm
	e6 = b + 64
	e7 = 2
	bD = dl
	goto bU
bV:
	fe = 0
	f = Fn3431(m, d, ay, fe)
	a = m.M
	if f == 0 {
		C = 0
		aL = ay
		aM = C
		aN = d
		aO = 646
		aP = C
		aQ = C
		aR = C
		aS = C
		aT = C
		aU = C
		aV = C
		aW = fe
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		goto az
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fg
	if fg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	aa = b + 68
	cs = 0
	o = cs
	l = cs
	v = cs
	az = cs
b0:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
b1:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = m.G23
	if jH == jI {
		goto b2
	}
	D = 0
	ab = c
	ct = -2147483648
	cu = aa
M:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	g = Fn3320(m, ab, cu, ct)
	a = m.M
	if D == fm {
		goto N
	}
	fn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fn {
		goto N
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fo
	if fo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aA
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	fr = 0
	if g != 0 {
		goto b3
	}
	aj = 649
	ak = fr
	al = d
	am = l
	an = o
	ao = v
	ap = az
	aq = f
	goto b
aB:
	aj = 650
	ak = fr
	al = d
	am = l
	an = o
	ao = v
	ap = g
	aq = f
	goto b
aC:
	cD = 0
	aL = p
	aM = cD
	aN = d
	aO = 650
	aP = l
	aQ = o
	aR = v
	aS = g
	aT = f
	aU = cD
	aV = cD
	aW = cD
	goto n
O:
	aL = dQ
	aM = dR
	aN = d
	aO = dS
	aP = i
	aQ = e
	aR = h
	aS = g
	aT = f
	aU = dT
	aV = dU
	aW = dV
	goto n
aD:
	cC = 0
	dQ = q
	dR = cC
	dS = 654
	dT = cC
	dU = cC
	dV = cC
	goto O
P:
	cB = 0
	w = dN
	K = cB
	L = dO
	N = cB
	O = cB
	P = d
	Q = dP
	R = i
	S = e
	T = h
	U = g
	V = f
	W = cB
	goto a
aE:
	dM = 0
	ba = c
	bb = b
	bc = dM
	bd = d
	be = hH
	bf = i
	bg = e
	bh = h
	bi = g
	bj = f
	bk = dM
	bl = dM
	goto c
aF:
	hH = 654
	goto aE
aG:
	dN = y
	dO = 0
	dP = 654
	goto P
b4:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[26])))
	k = Fn3520(m, kl, f, float64(1))
	a = m.M
	if k != 0 {
		goto b5
	}
	hH = 657
	goto aE
b2:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fi {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fi + 1
b6:
	fj = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fj {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fj + 1
b7:
	dn = 1
	do = b + 64
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		D = bF
		ab = bE
		ct = dn
		cu = do
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		D = bF
		ab = bE
		ct = dn
		cu = do
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = bF
	ab = bE
	ct = dn
	cu = do
	goto M
b3:
	if az == 0 {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fs {
		goto Q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	fu = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[23])))
	dp = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[27])))
	jK = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, dp, jK)
	a = m.M
	if bG == 0 {
		goto b8
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fv {
		p = bG
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fv + 1
	p = bG
aH:
	fy = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[23])))
	dq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[28])))
	jP = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, jO, dq, jP)
	a = m.M
	if bH == 0 {
		goto b9
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fz {
		ac = bH
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fz + 1
	ac = bH
aI:
	fC = 0
	bI = Fn3460(m, ac, g, fC)
	a = m.M
	if bI != 0 {
		goto ca
	}
	cN = fC
	cO = p
	cP = ac
	cQ = d
	cR = 650
	cS = l
	cT = o
	cU = v
	cV = g
	cW = f
	goto al
b8:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cb
	}
	jL = m.G18
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, fw, jM)
	a = m.M
	if jN == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fx = Fn3337(m, dp)
	a = m.M
	if fx == 0 {
		goto aB
	}
	p = fx
	goto aH
b9:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto cc
	}
	jQ = m.G18
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, fA, jR)
	a = m.M
	if jS == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	fB = Fn3337(m, dq)
	a = m.M
	if fB == 0 {
		goto aC
	}
	ac = fB
	goto aI
ca:
	fD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	jT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jU = m.G23
	if jT == jU {
		goto cd
	}
	aA = 0
	bJ = p
	fJ = -2147483647
	fK = aa
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	h = Fn3320(m, bJ, fK, fJ)
	a = m.M
	if aA == 0 {
		goto R
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fL {
		goto R
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fM
	if fM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aK:
	fP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fP {
		goto aL
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ
	if fQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aL:
	if h != 0 {
		goto cf
	}
	aj = 650
	ak = 0
	al = d
	am = l
	an = o
	ao = v
	ap = g
	aq = f
	goto b
cd:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fF + 1
cg:
	fG = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fG + 1
ch:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fH {
		goto aM
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	if fI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aM:
	aA = ds
	bJ = dr
	fJ = 2
	fK = b + 64
	goto ce
cf:
	if v == 0 {
		goto S
	}
	fR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	fT = 0
	aB = Fn3431(m, f, h, fT)
	a = m.M
	if aB == 0 {
		aj = 652
		ak = fT
		al = d
		am = l
		an = o
		ao = h
		ap = g
		aq = f
		goto b
	}
	e = m.Env.PyNumber_TrueDivide(m, h, aB)
	a = m.M
	if e == 0 {
		fU = 0
		cE = fU
		cF = fU
		bU = aB
		cG = d
		cH = 652
		cI = l
		cJ = o
		cK = h
		cL = g
		cM = f
		goto I
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fV {
		goto aN
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	if fW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	if o == 0 {
		goto T
	}
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto T
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ + 1
ci:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = m.G23
	if jV == jW {
		goto cj
	}
	E = 0
	ad = c
	cv = -2147483648
	cw = aa
U:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	i = Fn3320(m, ad, cw, cv)
	a = m.M
	if E == f4 {
		goto V
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f5 {
		goto V
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f6
	if f6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aO
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aO:
	if i != 0 {
		goto ck
	}
	aj = 653
	ak = 0
	al = d
	am = l
	an = e
	ao = h
	ap = g
	aq = f
	goto b
cj:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = f0 + 1
cl:
	f1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f1 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f1 + 1
cm:
	dt = 1
	du = b + 64
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		E = bL
		ad = bK
		cv = dt
		cw = du
		goto U
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		E = bL
		ad = bK
		cv = dt
		cw = du
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = bL
	ad = bK
	cv = dt
	cw = du
	goto U
ck:
	if l == 0 {
		goto W
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f9 {
		goto W
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ga
	if ga != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	gb = 0
	q = Fn3460(m, e, e, gb)
	a = m.M
	if q == 0 {
		aj = 654
		ak = gb
		al = d
		am = i
		an = e
		ao = h
		ap = g
		aq = f
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jX = m.G34
	jY = m.G1
	if gc != jX {
		goto cn
	}
	kX = *(*float64)(unsafe.Add(a, uint32(q)+8))
	cl = kX
q:
	j4 = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), cl))
	a = m.M
	ae = j4
co:
	if ae == 0 {
		goto aD
	}
	gd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gd {
		goto aP
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ge
	if ge != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	gf = 0
	gg = Fn3474(m, i, ae)
	a = m.M
	if gf <= gg {
		goto cp
	}
	dN = ae
	dO = gf
	dP = 654
	goto P
cn:
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[26])))
	j0 = m.G12
	if gc != j0 {
		goto cq
	}
	dv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dv&1 == 0 {
		goto cr
	}
	cl = float64(0)
	goto q
cs:
	cl = float64(-1)
	goto q
cq:
	j3 = m.Env.PyNumber_Subtract(m, jZ, q)
	a = m.M
	ae = j3
	goto co
cr:
	if !(15 < uint32(dv)) {
		j1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
		cl = base.F64_convert_i32_s(j1 * (1 - dv&2))
		goto q
	}
	iS = m.Env.PyLong_AsDouble(m, q)
	a = m.M
	if base.F64_ne(iS, float64(-1)) != 0 {
		cl = iS
		goto q
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto cs
	}
	goto aD
cp:
	gh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gh {
		goto aQ
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gi
	if gi != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	if gg != 0 {
		goto aR
	}
	gj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G34
	j6 = m.G1
	if gj != j5 {
		goto ct
	}
	kY = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cm = kY
r:
	kc = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), cm))
	a = m.M
	y = kc
cu:
	if y == 0 {
		goto aF
	}
	gk = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[23])))
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[29])))
	ke = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, kd, dx, ke)
	a = m.M
	if bM == 0 {
		goto cv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gl {
		z = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gl + 1
	z = bM
aS:
	ki = *(*int32)(unsafe.Add(a, uint32(z)+4))
	kj = m.G23
	if ki == kj {
		goto cw
	}
	gt = -2147483647
	bN = z
	gu = aa
	aC = 0
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = Fn3320(m, bN, gu, gt)
	a = m.M
	if aC == 0 {
		goto X
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gv {
		goto X
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gw
	if gw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	gx = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gx {
		goto aT
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gy
	if gy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aT:
	gz = 654
	if aD != 0 {
		goto cy
	}
	dN = y
	dO = 0
	dP = gz
	goto P
aR:
	goto b4
ct:
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[26])))
	j8 = m.G12
	if gj != j8 {
		goto cz
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dw&1 == 0 {
		goto cA
	}
	cm = float64(0)
	goto r
cB:
	cm = float64(-1)
	goto r
cz:
	kb = m.Env.PyNumber_Subtract(m, j7, e)
	a = m.M
	y = kb
	goto cu
cA:
	if !(15 < uint32(dw)) {
		j9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		cm = base.F64_convert_i32_s(j9 * (1 - dw&2))
		goto r
	}
	iT = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(iT, float64(-1)) != 0 {
		cm = iT
		goto r
	}
	ka = m.Env.PyErr_Occurred(m)
	a = m.M
	if ka == 0 {
		goto cB
	}
	goto aF
cv:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto cC
	}
	kf = m.G18
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gm, kg)
	a = m.M
	if kh == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	gn = Fn3337(m, dx)
	a = m.M
	if gn == 0 {
		goto aG
	}
	z = gn
	goto aS
cw:
	dy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = gp + 1
cD:
	gq = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gq + 1
cE:
	gr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gr {
		goto aU
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gs
	if gs != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	gt = 2
	bN = dy
	gu = b + 64
	aC = dz
	goto cx
cy:
	gA = 0
	aE = Fn3460(m, y, aD, gA)
	a = m.M
	if aE == 0 {
		dA = 0
		w = y
		K = aD
		L = gA
		N = dA
		O = dA
		P = d
		Q = gz
		R = i
		S = e
		T = h
		U = g
		V = f
		W = dA
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	gD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aW:
	gF = 0
	gG = Fn3510(m, i, aE)
	a = m.M
	if !(gF <= gG) {
		gH = 0
		aX = c
		aY = b
		aZ = gF
		a0 = d
		a1 = 654
		a2 = i
		a3 = e
		a4 = h
		a5 = g
		a6 = f
		a7 = gH
		a8 = gH
		a9 = aE
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gI {
		goto aX
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gJ
	if gJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aX:
	if gG == 0 {
		o = e
		l = i
		v = h
		az = g
		goto b0
	}
	goto aR
b5:
	gK = 0
	F = Fn3431(m, k, h, gK)
	a = m.M
	if F == 0 {
		ba = c
		bb = b
		bc = k
		bd = d
		be = 658
		bf = i
		bg = e
		bh = h
		bi = g
		bj = f
		bk = gK
		bl = 0
		goto c
	}
	gL = 0
	r = Fn3460(m, k, h, gL)
	a = m.M
	if r == 0 {
		aX = c
		aY = b
		aZ = k
		a0 = d
		a1 = 658
		a2 = i
		a3 = e
		a4 = h
		a5 = g
		a6 = f
		a7 = gL
		a8 = 0
		a9 = F
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	km = m.G34
	kn = m.G1
	if gM != km {
		goto cF
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(r)+8))
	cn = kZ
s:
	kt = m.Env.PyFloat_FromDouble(m, base.F64_add(cn, float64(1)))
	a = m.M
	af = kt
cG:
	if af == 0 {
		goto aY
	}
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		goto aZ
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	s = m.Env.PyNumber_TrueDivide(m, F, af)
	a = m.M
	if s != 0 {
		goto cH
	}
	dC = 0
	w = af
	K = dC
	L = k
	N = dC
	O = F
	P = d
	Q = 658
	R = i
	S = e
	T = h
	U = g
	V = f
	W = dC
	goto a
aY:
	hG = 0
	dQ = r
	dR = k
	dS = 658
	dT = hG
	dU = hG
	dV = F
	goto O
cF:
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[26])))
	kp = m.G12
	if gM != kp {
		goto cI
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dB&1 != 0 {
		cn = float64(0)
		goto s
	}
	if 15 < uint32(dB) {
		goto cJ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cn = base.F64_convert_i32_s(kq * (1 - dB&2))
	goto s
cI:
	ks = m.Env.PyNumber_Add(m, ko, r)
	a = m.M
	af = ks
	goto cG
cJ:
	iU = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		cn = iU
		goto s
	}
	kr = m.Env.PyErr_Occurred(m)
	a = m.M
	if kr == 0 {
		cn = float64(-1)
		goto s
	}
	goto aY
cH:
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gP {
		goto a0
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gQ
	if gQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	gR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gR {
		goto a1
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	if gS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a1:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gT + 1
cK:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = m.G23
	if ku == kv {
		goto cL
	}
	G = 0
	ag = c
	cx = -2147483648
	cy = aa
Y:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	j = Fn3320(m, ag, cy, cx)
	a = m.M
	if G == gY {
		goto Z
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gZ {
		goto Z
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g0
	if g0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g1 {
		goto a2
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g2
	if g2 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	if j != 0 {
		goto cM
	}
	aJ = 659
	aK = 0
e:
	hU = aJ
	hV = k
	hW = d
	hX = i
	hY = e
	hZ = h
	h0 = g
	h1 = f
	h2 = s
	h3 = aK
	goto bC
cL:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gU + 1
cN:
	gV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gV {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gV + 1
cO:
	dD = 1
	dE = b + 64
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		G = bP
		ag = bO
		cx = dD
		cy = dE
		goto Y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		G = bP
		ag = bO
		cx = dD
		cy = dE
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = bP
	ag = bO
	cx = dD
	cy = dE
	goto Y
cM:
	kw = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[22])))
	kx = m.G5
	if bQ == kx {
		goto a3
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ky = m.G34
	if g3 != ky {
		goto cP
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	k1 = *(*float64)(unsafe.Add(a, uint32(bQ)+8))
	if base.F64_gt(k0, k1) != 0 {
		goto a4
	}
a5:
	hm = 663
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[30])))
	I = Fn3319(m, kK)
	a = m.M
	if I == 0 {
		aJ = hm
		aK = j
		goto e
	}
	kL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kM = m.G23
	if kL == kM {
		goto cQ
	}
	bS = I
	hr = -2147483647
	dL = 0
	hs = aa
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	aH = Fn3320(m, bS, hs, hr)
	a = m.M
	Fn3307(m, dL)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ht {
		goto a6
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hu
	if hu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a6:
	if aH == 0 {
		aJ = hm
		aK = j
		goto e
	}
	ai = Fn3461(m, eu, aH)
	a = m.M
	if ai != 0 {
		goto cS
	}
	aX = c
	aY = b
	aZ = k
	a0 = d
	a1 = 663
	a2 = i
	a3 = e
	a4 = h
	a5 = g
	a6 = f
	a7 = s
	a8 = j
	a9 = aH
	goto l
f:
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hF {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hF + 1
cT:
	cg = c
	bm = J
	bn = b
	bo = k
	bp = d
	bq = i
	br = e
	bs = h
	bt = g
	bu = f
	bv = s
	bw = j
	bx = J
	goto ag
a7:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	J = hD
	goto f
a4:
	g4 = 661
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[30])))
	H = Fn3319(m, kE)
	a = m.M
	if H == 0 {
		aJ = g4
		aK = j
		goto e
	}
	kF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kG = m.G23
	if kF == kG {
		goto cU
	}
	g9 = -2147483647
	dI = 0
	bR = H
	ha = aa
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dI
	aF = Fn3320(m, bR, ha, g9)
	a = m.M
	Fn3307(m, dI)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hb {
		goto a8
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hc
	if hc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a8:
	if aF == 0 {
		aJ = g4
		aK = j
		goto e
	}
	hd = 0
	ah = Fn3431(m, eu, aF, hd)
	a = m.M
	if ah != 0 {
		goto cW
	}
	dQ = aF
	dR = k
	dS = 661
	dT = s
	dU = j
	dV = hd
	goto O
a9:
	if 0 <= dF {
		goto cX
	}
	aJ = 660
	aK = j
	goto e
a3:
	kB = m.Env.PyObject_RichCompare(m, j, bQ, int32(4))
	a = m.M
	kC = Fn3425(m, kB)
	a = m.M
	dF = kC
	goto a9
cP:
	kz = m.G12
	if g3 != kz {
		goto a3
	}
	if j == bQ {
		goto a5
	}
	kA = Fn3503(m, j, bQ)
	a = m.M
	dF = kA
	goto a9
cX:
	if dF == 0 {
		goto a5
	}
	goto a4
cU:
	dG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < g5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = g5 + 1
cY:
	g6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < g6 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = g6 + 1
cZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g7 {
		goto ba
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g8
	if g8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	g9 = 2
	dI = dH
	bR = dG
	ha = b + 64
	goto cV
cW:
	he = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < he {
		goto bb
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hf
	if hf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	hg = 661
	hh = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[24])))
	aG = Fn3319(m, kI)
	a = m.M
	if aG == 0 {
		w = ah
		K = 0
		L = k
		N = j
		O = hh
		P = d
		Q = hg
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	cz = m.Env.PyNumber_Remainder(m, ah, aG)
	a = m.M
	if cz == 0 {
		w = ah
		K = aG
		L = k
		N = j
		O = hh
		P = d
		Q = hg
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hi {
		goto bc
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hj
	if hj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bc:
	hk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hk {
		J = cz
		goto f
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hl
	if hl == 0 {
		hD = cz
		hE = aG
		goto a7
	}
	J = cz
	goto f
cQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < hn {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = hn + 1
c0:
	ho = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ho {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ho + 1
c1:
	hp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hp {
		goto bd
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hq
	if hq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	bS = dJ
	hr = 2
	dL = dK
	hs = b + 64
	goto cR
cS:
	hv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hv {
		goto be
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hw
	if hw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
be:
	hx = 663
	hy = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[24])))
	aI = Fn3319(m, kO)
	a = m.M
	if aI == 0 {
		w = ai
		K = hy
		L = k
		N = j
		O = 0
		P = d
		Q = hx
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	cA = m.Env.PyNumber_Remainder(m, ai, aI)
	a = m.M
	if cA == 0 {
		w = ai
		K = hy
		L = k
		N = j
		O = aI
		P = d
		Q = hx
		R = i
		S = e
		T = h
		U = g
		V = f
		W = s
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	hB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hB {
		J = cA
		goto f
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hC
	if hC != 0 {
		J = cA
		goto f
	}
	hD = cA
	hE = aI
	goto a7
}
func Fn4615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i6, b, b5, i7, b6, b7, dV, b8, dW, b9, dX, ca, dY, i8, i9, dZ int32
	var ja, bi, d0, ay, jb, cb, jc, cc, jd, bj, d1, cd, ce, d2, cf, d3 int32
	var cg, d4, je, bk, d5, az, jf, d6, d7, jg, jh, ji, l, e, jj, H int32
	var d8, ch, jk, jl, A, d9, ea, eb, jm, jn, ec, d, ed, ee, ef, eg int32
	var eh, ci, ei, ej, jo, cj, jp, aA, ek, el, jq, jr, js, em, D, jt int32
	var en, ju, eo, jv, jw, C, ck, ep, eq, jx, er, jy, es, jz, jA, c int32
	var Y, et, jB, bl, jC, jD, jE, eu, jF, jG, ev, jH, jI, jJ, ew, ex int32
	var jK, ey, ez, jL, eA, jM, eB, jN, eC, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, bm, jY, eD, jZ, eE, eF, eG, eH, j0, eI, eJ, j1, j2 int32
	var eK, j3, eL, eM, j4, j5, eN, j6, j7, eO, eP, j8, eQ, j9, eR, ka int32
	var eS, kb, eT, cl, eU, kc, kd, eV, ke, eW, kf, eX, kg, kh, ki, y int32
	var eY, kj, L, N, I, cm, bn, cn, eZ, J, kk, kl, co, cp, e0, e1 int32
	var e2, e3, Z, e4, e5, aB, aC, e6, e7, e8, e9, fa, fb, km, kn, g int32
	var fc, fd, fe, ff, fg, cq, fh, ko, kp, fi, fj, bo, fk, kq, cr, bp int32
	var fl, kr, cs, bq, fm, ks, fn, ct, fo, fp, aD, kt, ku, kv, kw, cu int32
	var fq, fr, fs, kx, ky, kz, br, ft, bs, fu, bt, fv, cv, fw, fx, fy int32
	var fz, fA, cw, aE, aF, aG, aH, fB, fC, s, fD, fE, kA, kB, aI, aa int32
	var cx, kC, fF, O, kD, ab, kE, aJ, fG, kF, kG, ac, fH, fI, fJ, fK int32
	var fL, fM, fN, n, o, h, p, fO, fP, fQ, kH, kI, fR, fS, fT, bu int32
	var cy, cz, cA, cB, cC, cD, cE, fU, kJ, fV, bv, cF, j, bw, cG, t int32
	var u, v, B, kK, kL, fW, kM, cH, fX, cI, fY, cJ, fZ, cK, f0, f1 int32
	var kN, kO, kP, f2, f3, cL, ad, f4, f5, f6, f7, f8, cM, k, ae, f9 int32
	var kQ, kR, ga, gb, bx, gc, kS, cN, by, gd, kT, ge, cO, gf, gg, aK int32
	var kU, kV, kW, kX, cP, gh, gi, gj, kY, kZ, k0, bz, gk, bA, gl, cQ int32
	var gm, gn, cR, gp, gq, aL, aM, aN, gr, gs, cS, w, gt, gu, k1, k2 int32
	var bB, af, gv, k3, ag, k4, aO, gw, k5, k6, gx, gy, gz, gA, gB, gC int32
	var i, q, r, gD, gE, gF, gG, gH, gI, gJ, k7, cT, k8, aP, gK, gL int32
	var k9, la, lb, gM, E, lc, gN, ld, gO, le, lf, P, ah, gP, gQ, gR int32
	var cU, gS, gT, gU, gV, lg, cV, lh, aQ, gW, gX, li, lj, lk, gY, F int32
	var ll, gZ, lm, g0, ln, lo, Q, g1, g2, g3, g4, g5, g6, g7, aR, ai int32
	var g8, f, g9, R, lp, ha, lq, hb, lr, ls, S, z, hc, hd, he, hf int32
	var lt, lu, lv, hg, hh, lw, hi, hj, lx, ly, lz, hk, lA, hl, hm, lB int32
	var lC, lD, lE, x, hn, ho, hp, hq, hr, hs, cW, lF, cX, ht, aS, lG int32
	var aT, hu, hv, hw, hx, lH, lI, bC, hy, hz, hA, hB, hC, hD, lJ, lK int32
	var lL, lM, lN, cY, hE, bD, bE, bF, bG, bH, hF, cZ, c0, c1, hG, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, hH, hI, lO, lP, lQ int32
	var lR, lS, hJ, hK, hL, hM, hN, bI, bJ, hO, hP, hQ, hR, hS, hT, hU int32
	var bK, bL, bM, bN, hV, hW, lT, lU, lV, lW, lX, K, de, df, aj, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, dg, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, h7, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, a7, h8, h9, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, ia, ib, ic, id, ie, G, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ig, ih, T, U, bO int32
	var bP, V, bQ, bR, W, X, bS, bT, bU, bV, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, is, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, bW, iL, iM, bX, iN, iO, bY int32
	var iP, iQ, bZ, iR, iS, dS, b0, lY, lZ, l4, b1, iT, iU, b2, iV, iW int32
	var b3, iX, iY, b4, iZ, i0, i1, bh int32
	var i2, l5, l6 int64
	var l7, l8, i3, dT, i4, i5, dU, l9 float64
	_, _, _, _, _, _, _, _, _, _, _ = jf, ji, jW, kw, kz, kX, k0, lN, lS, lX, l4
	i6 = m.G0
	b = i6 - 240
	m.G0 = b
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i2
	b5 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i7
	l5 = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l6
	if l3 == 0 {
		goto ag
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 < 0 {
		goto t
	}
	if b6 == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 20231
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 20997
	jf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bn
	}
	d6 = az + 4790
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	if l2 < 3 {
		goto bp
	}
	d7 = 4
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d7
	jg = m.G15
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, az+99579, b)
	a = m.M
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b2 == 0 {
		goto u
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto u
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b3 == 0 {
		goto v
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iX {
		goto v
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iY
	if iY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b4 == 0 {
		goto w
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iZ {
		goto w
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i0
	if i0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
w:
	i1 = m.G1
	Fn4474(m, i1+20224, 579, i1+858)
	a = m.M
	bh = 0
i:
	m.G0 = b + 240
	return bh
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 == 0 {
		goto h
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iT {
		goto h
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iU
	if iU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 3
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0 + 20231
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0 + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0 + 20997
	lY = m.G15
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_Format(m, lZ, b0+99579, b+160)
	a = m.M
	goto t
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+232))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+228))
	H = *(*int32)(unsafe.Add(a, uint32(b)+224))
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d8 + 1
br:
	ch = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[34])))
	A = Fn4469(m, jl, ch, ch)
	a = m.M
	if A != 0 {
		goto bs
	}
	d9 = 0
	ef = 586
	eg = d9
	eh = d9
bt:
	ci = 0
	cy = ci
	cz = ef
	cA = l
	cB = eg
	cC = eh
	cD = ci
	cE = ci
al:
	fU = 0
	dJ = cy
	dK = fU
	dL = fU
	dM = cz
	dN = cA
	dO = cB
	dP = cC
	dQ = cD
	dR = cE
am:
	is = m.G1
	Fn4474(m, is+20224, dM, is+858)
	a = m.M
	a8 = dJ
	a9 = dK
	ba = dL
	bb = ch
	bc = dN
	bd = dO
	be = dP
	bf = dQ
	bg = dR
bu:
	if A == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if be == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	if bf == 0 {
		goto B
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto B
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	if bg == 0 {
		goto C
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iB {
		goto C
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iC
	if iC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	if a8 == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
D:
	if a9 == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	if ba == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	if bc == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bW == 0 {
		goto H
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iL {
		goto H
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iM
	if iM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
H:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bX == 0 {
		goto I
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iN {
		goto I
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iO
	if iO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bY == 0 {
		goto J
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iP {
		goto J
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iQ
	if iQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bZ == 0 {
		bh = bb
		goto i
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iR {
		bh = bb
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iS
	if iS != 0 {
		bh = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bh = bb
	goto i
ag:
	switch l2 + -3 {
	case 0:
		cd = 0
		goto an
	case 1:
		goto bv
	default:
		goto bm
	}
ah:
	i8 = m.G1
	i9 = Fn4553(m, l3, l1+l2<<2, b+192, b+224, l2, b6, i8+20231)
	a = m.M
	if i9 < 0 {
		goto t
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dZ != 0 {
		ay = dZ
		goto bw
	}
	ja = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[35])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bi
	ay = bi
bw:
	if 2 < uint32(l2) {
		l = ay
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b+224+l2<<2)))
	if jb != 0 {
		goto by
	}
	dS = l2
	goto x
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
	goto ah
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	goto ai
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b8
	goto aj
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dV + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	goto ak
by:
	cb = l2 + 1
	if cb == 3 {
		l = ay
		goto c
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b+224+cb<<2)))
	if jc == 0 {
		dS = cb
		goto x
	}
	cc = l2 + 2
	if cc == 3 {
		l = ay
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+224+cc<<2)))
	if jd == 0 {
		dS = cc
		goto x
	}
	l = ay
	goto c
an:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < d2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = d2 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = d4 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cg
	if cd != 0 {
		l = cd
		goto c
	}
	je = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[35])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = d5 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bk
	l = bk
	goto c
bv:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d1 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bj
	cd = bj
	goto an
bn:
	d6 = az + 5543
	goto bo
bp:
	d7 = 3
	goto bq
j:
	if U == 0 {
		goto K
	}
	ii = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ii {
		goto K
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ij
	if ij != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	if X == 0 {
		goto L
	}
	ik = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ik {
		goto L
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = il
	if il != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if V == 0 {
		goto M
	}
	im = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < im {
		goto M
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = in
	if in != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	if W == 0 {
		goto N
	}
	io = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < io {
		goto N
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ip
	if ip != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	if T == 0 {
		goto O
	}
	iq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iq {
		goto O
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ir
	if ir != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	dJ = bS
	dK = bT
	dL = bP
	dM = bR
	dN = bQ
	dO = d
	dP = bV
	dQ = bU
	dR = bO
	goto am
k:
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		T = ak
		U = al
		bO = am
		bP = an
		V = ao
		bQ = ap
		bR = ar
		W = as
		X = at
		bS = au
		bT = av
		bU = aw
		bV = ax
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		T = ak
		U = al
		bO = am
		bP = an
		V = ao
		bQ = ap
		bR = ar
		W = as
		X = at
		bS = au
		bT = av
		bU = aw
		bV = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	T = ak
	U = al
	bO = am
	bP = an
	V = ao
	bQ = ap
	bR = ar
	W = as
	X = at
	bS = au
	bT = av
	bU = aw
	bV = ax
	goto j
ao:
	G = 0
	ak = G
	al = G
	am = G
	an = G
	ao = ic
	ap = l
	aq = H
	ar = id
	as = G
	at = ie
	au = G
	av = G
	aw = G
	ax = G
	goto k
ap:
	ib = 0
	ic = ib
	id = ia
	ie = ib
	goto ao
aq:
	ia = 591
	goto ap
ar:
	if dB == 0 {
		T = dv
		U = dw
		bO = dx
		bP = dy
		V = dz
		bQ = dA
		bR = dC
		W = dD
		X = dE
		bS = dF
		bT = dG
		bU = dH
		bV = dI
		goto j
	}
	ak = dv
	al = dw
	am = dx
	an = dy
	ao = dz
	ap = dA
	aq = dB
	ar = dC
	as = dD
	at = dE
	au = dF
	av = dG
	aw = dH
	ax = dI
	goto k
P:
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto as
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h9
	if h9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
as:
	dv = dh
	dw = di
	dx = dq
	dy = dj
	dz = dk
	dA = dn
	dB = dl
	dC = dm
	dD = dr
	dE = ds
	dF = dt
	dG = du
	dH = dp
	dI = do
	goto ar
e:
	h7 = 0
	dh = aU
	di = aV
	dj = aW
	dk = h7
	dl = aX
	dm = aY
	dn = aZ
	do = a0
	dp = a1
	dq = a2
	dr = a3
	ds = h7
	dt = a4
	du = a5
	a7 = a6
	goto P
at:
	dg = 0
	aU = hX
	aV = hY
	aW = dg
	aX = hZ
	aY = h0
	aZ = h1
	a0 = h2
	a1 = h3
	a2 = h4
	a3 = h5
	a4 = dg
	a5 = dg
	a6 = h6
	goto e
Q:
	aj = 0
	hX = aj
	hY = de
	hZ = aj
	h0 = df
	h1 = l
	h2 = aj
	h3 = aj
	h4 = aj
	h5 = aj
	h6 = g
	goto at
l:
	hV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hV {
		goto au
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hW
	if hW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	lT = Fn4577(m)
	a = m.M
	if lT != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	lU = m.G1
	lV = m.G26
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, lU+42843, b+128)
	a = m.M
bI:
	K = 0
	dv = 0
	dw = aa
	dx = K
	dy = K
	dz = K
	dA = l
	dB = bM
	dC = 590
	dD = bN
	dE = K
	dF = K
	dG = K
	dH = K
	dI = K
	goto ar
R:
	cG = 0
	t = cG
	u = cG
	v = cG
	B = cF
f:
	if bw != 0 {
		goto bJ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kL = m.G31
	fW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kK != kL {
		goto bK
	}
	if fW <= B {
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(kM+B<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fX < 1073741824 {
		cJ = cH
		fZ = fX
		goto av
	}
	cK = cH
aw:
	k = cK
	ae = B + 1
bL:
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kQ = m.G32
	if f9 == kQ {
		goto bM
	}
	kR = m.G31
	if f9 != kR {
		goto bN
	}
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ga != 3 {
		aK = ga
		goto ax
	}
	gb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gc {
		cN = gb
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc + 1
	kS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = kS
bO:
	by = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gd {
		ge = cN
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gd + 1
	kT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ge = kT
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gf <= 1073741823 {
		gn = gf
		cR = cO
		gp = bx
		gq = by
		goto ay
	}
	aL = cO
	aM = bx
	aN = by
az:
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		i = aL
		q = aM
		r = aN
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs == 0 {
		gz = k
		gA = aL
		gB = aM
		gC = aN
		goto aA
	}
	i = aL
	q = aM
	r = aN
n:
	if t == 0 {
		goto S
	}
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gF {
		goto T
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gG
	if gG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if v == 0 {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	gJ = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[36])))
	cT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[37])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cT, k8)
	a = m.M
	if aP == 0 {
		goto bQ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gK {
		E = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK + 1
	E = aP
aB:
	lc = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[38])))
	ld = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gO == 0 {
		goto bR
	}
	le = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, E, gN)
	a = m.M
	P = le
bS:
	ah = 593
	if P != 0 {
		goto bT
	}
	gP = 0
	bD = E
	bE = gP
	bF = gP
	bG = ah
V:
	aU = bD
	aV = bE
	aW = i
	aX = bF
	aY = bG
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = 0
	a4 = q
	a5 = r
	a6 = j
	goto e
bU:
	kJ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kJ)+112))
	if fV != 0 {
		cF = -1
		j = bu
		bw = fV
		goto R
	}
	bv = 0
	hX = bv
	hY = bv
	hZ = bv
	h0 = 592
	h1 = n
	h2 = o
	h3 = h
	h4 = p
	h5 = bv
	h6 = bu
	goto at
bV:
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ei + 1
bW:
	ej = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[36])))
	cj = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[37])))
	jp = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cj, jp)
	a = m.M
	if aA == 0 {
		goto bX
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		D = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ek + 1
	D = aA
aC:
	jt = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[39])))
	ju = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eo == 0 {
		goto bY
	}
	jv = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, D, en)
	a = m.M
	C = jv
bZ:
	ck = 591
	if C != 0 {
		goto b0
	}
	ic = D
	id = ck
	ie = 0
	goto ao
bs:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ea + 1
b1:
	eb = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	ec = 0
	d = m.Env.PyObject_VectorcallMethod(m, jn, b+192, int32(-2147483646), ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	if d != 0 {
		goto bV
	}
	ef = 589
	eg = 0
	eh = ec
	goto bt
bX:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto b2
	}
	jq = m.G18
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, el, jr)
	a = m.M
	if js == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	em = Fn4498(m, cj)
	a = m.M
	if em == 0 {
		goto aq
	}
	D = em
	goto aC
bY:
	jw = m.Env.PyObject_GetAttr(m, D, en)
	a = m.M
	C = jw
	goto bZ
b0:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	jx = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[41])))
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if es == 0 {
		goto b3
	}
	jz = m.T0[es].(func(*base.Module, int32, int32) int32)(m, d, er)
	a = m.M
	c = jz
b4:
	Y = 0
	if c != 0 {
		goto b5
	}
	L = 0
	N = Y
d:
	I = 0
	ak = I
	al = I
	am = I
	an = I
	ao = L
	ap = l
	aq = H
	ar = ck
	as = C
	at = N
	au = I
	av = I
	aw = I
	ax = I
	goto k
b3:
	jA = m.Env.PyObject_GetAttr(m, d, er)
	a = m.M
	c = jA
	goto b4
g:
	kk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kl = m.G23
	if kk == kl {
		goto b6
	}
	Z = 0
	e4 = b + 196
	e5 = -2147483647
	aB = C
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	aC = Fn4480(m, aB, e4, e5)
	a = m.M
	if Z == 0 {
		goto W
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto W
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e7
	if e7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fa {
		goto aG
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fb
	if fb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	if aC == 0 {
		ia = ck
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jj
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = H
	g = m.Env.PyObject_VectorcallMethod(m, kn, b+192, int32(-2147483645), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto aH
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	fg = 0
	if g != 0 {
		goto b8
	}
	cq = 0
	cy = fg
	cz = 590
	cA = l
	cB = d
	cC = cq
	cD = cq
	cE = cq
	goto al
aJ:
	if 1073741823 < cn {
		J = bn
		goto g
	}
	eZ = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		J = bn
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = bn
	goto g
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	bn = c
	cn = cm
	goto aJ
b5:
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jB = m.G34
	if et != jB {
		goto b9
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jC = m.G34
	if bl != jC {
		goto ca
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jD = m.Env.PyFloat_FromDouble(m, base.F64_mul(l7, l8))
	a = m.M
	y = jD
a:
	if y == 0 {
		L = c
		N = Y
		goto d
	}
	eY = y
cb:
	kj = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = eY
	cn = kj
	goto aJ
X:
	l9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ki = m.Env.PyFloat_FromDouble(m, base.F64_mul(dU, l9))
	a = m.M
	y = ki
	goto a
cc:
	kh = m.Env.PyNumber_Multiply(m, e, c)
	a = m.M
	y = kh
	goto a
Y:
	eO = *(*int32)(unsafe.Add(a, uint32(bm)+48))
	if eO == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if eP == 0 {
		goto o
	}
	j8 = m.G35
	eQ = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if j8 != eQ {
		y = eQ
		goto a
	}
	j9 = m.G35
	eR = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < eR {
		goto o
	}
	ka = m.G35
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = eS
	if eS != 0 {
		goto o
	}
	kb = m.G35
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
o:
	eT = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	if eT == 0 {
		goto aL
	}
	cl = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if cl == 0 {
		goto aL
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eU) {
		goto cd
	}
	kc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kd = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, kc*(1-eU&3))
	a = m.M
	y = kd
	goto a
ce:
	j5 = m.G34
	if bm != j5 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eN) {
		goto cf
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dU = base.F64_convert_i32_s(j6 * (1 - eN&3))
	goto X
aM:
	j3 = m.G12
	eL = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	if eL == 0 {
		goto Y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if eM == 0 {
		goto Y
	}
	j4 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	y = j4
	goto a
cg:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j2&1 == 0 {
		goto aM
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if eK <= 1073741823 {
		goto ch
	}
	J = c
	goto g
ci:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eH) {
		goto aM
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = j0 * (1 - eH&3)
	if eI != 0 {
		goto cj
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eJ <= 1073741823 {
		goto ck
	}
	J = c
	goto g
Z:
	eY = e
	goto cb
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = eG + 1
	goto Z
b9:
	jX = m.G12
	if et != jX {
		goto cc
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = m.G12
	if bm != jY {
		goto ce
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto cg
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eE = jZ * (1 - eD&3)
	if eE != 0 {
		goto ci
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= eF {
		goto Z
	}
	eG = eF
	goto aN
ca:
	jE = m.G12
	if bl != jE {
		goto cl
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eu) {
		goto cm
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dT = base.F64_convert_i32_s(jF * (1 - eu&3))
aO:
	i4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(i4, float64(0)) != 0 {
		goto cn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if ev < 1073741824 {
		eG = ev
		goto aN
	}
	goto Z
cl:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if jI&1 == 0 {
		goto aa
	}
	jJ = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(jJ)+48))
	if ew == 0 {
		goto aa
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if ex == 0 {
		goto aa
	}
	jK = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	y = jK
	goto a
cm:
	i3 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(i3, float64(-1)) != 0 {
		dT = i3
		goto aO
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG != 0 {
		L = c
		N = Y
		goto d
	}
	dT = float64(-1)
	goto aO
cn:
	jH = m.Env.PyFloat_FromDouble(m, base.F64_mul(dT, i4))
	a = m.M
	y = jH
	goto a
aa:
	ey = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	if ey == 0 {
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if ez == 0 {
		goto p
	}
	jL = m.G35
	eA = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if jL != eA {
		y = eA
		goto a
	}
	jM = m.G35
	eB = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < eB {
		goto p
	}
	jN = m.G35
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = eC
	if eC != 0 {
		goto p
	}
	jO = m.G35
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 42
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jQ
	jT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 192
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+99970, b+144)
	a = m.M
	L = c
	N = Y
	goto d
cj:
	j1 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eI)*base.I64_extend_i32_s(eE))
	a = m.M
	y = j1
	goto a
ck:
	cm = eJ + 1
	goto aK
ch:
	cm = eK + 1
	goto aK
cf:
	i5 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(i5, float64(-1)) != 0 {
		dU = i5
		goto X
	}
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		dU = float64(-1)
		goto X
	}
	L = c
	N = Y
	goto d
aL:
	eX = 0
	kg = m.G1
	Fn4596(m, e, c, kg+99495, eX)
	a = m.M
	L = c
	N = eX
	goto d
cd:
	eV = m.Env.PyLong_AsSsize_t(m, e)
	a = m.M
	if eV != -1 {
		eW = eV
		goto co
	}
	ke = m.Env.PyErr_Occurred(m)
	a = m.M
	if ke != 0 {
		L = c
		N = Y
		goto d
	}
	eW = -1
co:
	kf = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	y = kf
	goto a
b6:
	co = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e0 + 1
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e1 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e1 + 1
cq:
	e2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e2 {
		goto aP
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e3
	if e3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	Z = cp
	e4 = b + 192
	e5 = 2
	aB = co
	goto b7
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ko = m.G32
	if fh == ko {
		goto cr
	}
	kp = m.G31
	if fh != kp {
		goto cs
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fi != 4 {
		aD = fi
		goto aQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fk {
		cr = fj
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fk + 1
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = kq
ct:
	bp = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		cs = cr
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	kr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cs = kr
cu:
	bq = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fm {
		fn = cs
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fm + 1
	ks = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fn = ks
cv:
	ct = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if fo <= 1073741823 {
		fx = fo
		fy = bq
		fz = bo
		fA = bp
		cw = ct
		goto aR
	}
	aE = bq
	aF = bo
	aG = bp
	aH = ct
aS:
	fB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fB {
		n = aE
		o = aF
		h = aG
		p = aH
		goto q
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fC
	if fC == 0 {
		fJ = aE
		fK = aF
		fL = aG
		fM = aH
		fN = g
		goto aT
	}
	n = aE
	o = aF
	h = aG
	p = aH
q:
	fO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fO {
		goto aU
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fP
	if fP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kH = m.G31
	if fQ == kH {
		goto cw
	}
	kI = m.G32
	if fQ != kI {
		goto cx
	}
cw:
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		cF = fR
		j = h
		bw = fR
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fS + 1
	fT = 0
	cF = fT
	j = h
	bw = fT
	goto R
aT:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	n = fJ
	o = fK
	h = fL
	p = fM
	goto q
cy:
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	aa = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aa != 0 {
		goto cz
	}
	cx = 0
	bK = kA + 20997
	bL = cx
	bM = cx
	bN = cx
	goto l
aW:
	de = 0
	df = 590
	goto Q
cs:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s != 0 {
		goto cy
	}
	goto aW
aR:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fx + 1
	aE = fy
	aF = fz
	aG = fA
	aH = cw
	goto aS
cA:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ft {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ft + 1
cB:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fu + 1
cC:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fv + 1
cD:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741824 <= fw {
		aE = bt
		aF = br
		aG = bs
		aH = cv
		goto aS
	}
	fx = fw
	fy = bt
	fz = br
	fA = bs
	cw = cv
	goto aR
aQ:
	if aD < 5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 4
	kt = m.G1
	ku = m.G26
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, kt+99663, b+96)
	a = m.M
	goto aW
cr:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fp == 4 {
		goto cA
	}
	aD = fp
	goto aQ
cE:
	cu = 0
	fq = 590
	if aD < cu {
		de = cu
		df = fq
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	fr = m.G1
	if aD == 1 {
		goto cF
	}
	fs = 20997
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fr + fs
	kx = m.G26
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fr+42843, b+112)
	a = m.M
	de = cu
	df = fq
	goto Q
cF:
	fs = 100125
	goto cG
cz:
	kC = m.G1
	fF = 0
	O = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if O == 0 {
		bK = kC + 100125
		bL = 1
		bM = 0
		bN = fF
		goto l
	}
	kD = m.G1
	ab = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ab == 0 {
		bK = kD + 20997
		bL = 2
		bM = O
		bN = fF
		goto l
	}
	kE = m.G1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aJ == 0 {
		bK = kE + 20997
		bL = 3
		bM = O
		bN = ab
		goto l
	}
	fG = 0
	kF = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kG = Fn4576(m, kF, 4)
	a = m.M
	if !(fG <= kG) {
		ac = 0
		ak = aJ
		al = aa
		am = ac
		an = ac
		ao = fG
		ap = l
		aq = O
		ar = 590
		as = ab
		at = s
		au = ac
		av = ac
		aw = ac
		ax = ac
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		n = ab
		o = aa
		h = O
		p = aJ
		goto q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		n = ab
		o = aa
		h = O
		p = aJ
		goto q
	}
	fJ = ab
	fK = aa
	fL = O
	fM = aJ
	fN = s
	goto aT
cx:
	bu = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if bu != 0 {
		goto bU
	}
	cy = fg
	cz = 592
	cA = n
	cB = d
	cC = o
	cD = h
	cE = p
	goto al
aX:
	aU = hP
	aV = hQ
	aW = v
	aX = hR
	aY = hS
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = hT
	a4 = t
	a5 = u
	a6 = hU
	goto e
r:
	hO = 0
	hP = k
	hQ = bI
	hR = hO
	hS = bJ
	hT = hO
	hU = j
	goto aX
aY:
	hP = 0
	hQ = hJ
	hR = hK
	hS = hL
	hT = hM
	hU = hN
	goto aX
ab:
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hH {
		goto aZ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hI
	if hI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	lO = Fn4577(m)
	a = m.M
	if lO != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	lP = m.G1
	lQ = m.G26
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+42843, b+80)
	a = m.M
cH:
	hJ = 0
	hK = dd
	hL = cS
	hM = af
	hN = j
	goto aY
ac:
	dh = c2
	di = c3
	dj = c4
	dk = 0
	dl = c5
	dm = c6
	dn = n
	do = o
	dp = h
	dq = p
	dr = c7
	ds = c8
	dt = c9
	du = da
	a7 = j
	goto P
ad:
	hG = 0
	aU = hG
	aV = cZ
	aW = i
	aX = c0
	aY = c1
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = hG
	a4 = q
	a5 = r
	a6 = j
	goto e
s:
	hF = 0
	cZ = hF
	c0 = hF
	c1 = bH
	goto ad
a0:
	bH = 593
	goto s
a1:
	bD = ai
	bE = d
	bF = 0
	bG = aR
	goto V
a2:
	bD = ai
	bE = d
	bF = f
	bG = aR
	goto V
ae:
	hE = 0
	c2 = ai
	c3 = d
	c4 = i
	c5 = hE
	c6 = cY
	c7 = hE
	c8 = x
	c9 = q
	da = r
	goto ac
cI:
	lJ = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lJ
	lK = m.G1
	lL = m.G15
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_Format(m, lM, lK+58385, b+32)
	a = m.M
	cY = 594
	goto ae
a3:
	cM = 0
	hJ = cM
	hK = cM
	hL = f7
	hM = cM
	hN = f8
	goto aY
m:
	f2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f2 {
		goto a4
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f3
	if f3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	cL = m.Env.PySequence_List(m, d)
	a = m.M
	if cL != 0 {
		goto cJ
	}
	dJ = t
	dK = u
	dL = v
	dM = 597
	dN = n
	dO = d
	dP = o
	dQ = h
	dR = p
	goto am
bJ:
	f0 = m.T0[bw].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if f0 != 0 {
		k = f0
		ae = B
		goto bL
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto m
	}
	kN = m.G27
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = Fn4550(m, f1, kO)
	a = m.M
	if kP != 0 {
		goto cK
	}
	f7 = 592
	f8 = j
	goto a3
av:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fZ + 1
	cK = cJ
	goto aw
bK:
	if fW <= B {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j+16+B<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fY {
		cK = cI
		goto aw
	}
	cJ = cI
	fZ = fY
	goto av
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cJ:
	ad = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ad == 0 {
		f7 = 597
		f8 = cL
		goto a3
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f4 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = o
	f5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f5 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = f5 + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = n
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f6 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f6 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = p
	a8 = t
	a9 = u
	ba = v
	bb = ad
	bc = n
	bd = d
	be = o
	bf = h
	bg = p
	goto bu
aA:
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
	i = gA
	q = gB
	r = gC
	goto n
bN:
	cS = 592
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto cO
	}
	bI = 0
	bJ = cS
	goto r
ay:
	*(*int32)(unsafe.Add(a, uint32(cR))) = gn + 1
	aL = cR
	aM = gp
	aN = gq
	goto az
cP:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gk {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gk + 1
cQ:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gl {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gl + 1
cR:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gm {
		aL = cQ
		aM = bz
		aN = bA
		goto az
	}
	gn = gm
	cR = cQ
	gp = bz
	gq = bA
	goto ay
ax:
	if aK < 4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	kU = m.G1
	kV = m.G26
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+99663, b+48)
	a = m.M
	bI = 0
	bJ = 592
	goto r
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg == 3 {
		goto cP
	}
	aK = gg
	goto ax
cS:
	cP = 0
	gh = 592
	if aK < cP {
		bI = cP
		bJ = gh
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	gi = m.G1
	if aK == 1 {
		goto cT
	}
	gj = 20997
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi + gj
	kY = m.G26
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, gi+42843, b+64)
	a = m.M
	bI = cP
	bJ = gh
	goto r
cT:
	gj = 100125
	goto cU
cO:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		goto a5
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	af = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if af == 0 {
		gv = 0
		db = k1 + 20997
		dc = gv
		dd = gv
		goto ab
	}
	k3 = m.G1
	ag = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ag == 0 {
		db = k3 + 100125
		dc = 1
		dd = 0
		goto ab
	}
	k4 = m.G1
	aO = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aO == 0 {
		db = k4 + 20997
		dc = 2
		dd = ag
		goto ab
	}
	gw = 0
	k5 = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	k6 = Fn4576(m, k5, 3)
	a = m.M
	if !(gw <= k6) {
		c2 = gw
		c3 = aO
		c4 = v
		c5 = ag
		c6 = cS
		c7 = af
		c8 = w
		c9 = t
		da = u
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		i = aO
		q = af
		r = ag
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		i = aO
		q = af
		r = ag
		goto n
	}
	gz = w
	gA = aO
	gB = af
	gC = ag
	goto aA
bQ:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto cV
	}
	k9 = m.G18
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gL, la)
	a = m.M
	if lb == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	gM = Fn4498(m, cT)
	a = m.M
	if gM == 0 {
		goto a0
	}
	E = gM
	goto aB
bR:
	lf = m.Env.PyObject_GetAttr(m, E, gN)
	a = m.M
	P = lf
	goto bS
bT:
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	cU = 0
	gS = Fn4616(m, q, P)
	a = m.M
	if gS < cU {
		cZ = P
		c0 = cU
		c1 = ah
		goto ad
	}
	gT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gT {
		goto a7
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gU
	if gU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	if gS == 0 {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	gV = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[36])))
	cV = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[37])))
	lh = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cV, lh)
	a = m.M
	if aQ == 0 {
		goto cW
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gW {
		F = aQ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gW + 1
	F = aQ
a8:
	ll = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[43])))
	lm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if g0 == 0 {
		goto cX
	}
	ln = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, F, gZ)
	a = m.M
	Q = ln
cY:
	if Q == 0 {
		cZ = F
		c0 = cU
		c1 = ah
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	g3 = 0
	g4 = Fn4616(m, r, Q)
	a = m.M
	if g3 <= g4 {
		goto cZ
	}
	bD = Q
	bE = g3
	bF = 0
	bG = ah
	goto V
cW:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto c0
	}
	li = m.G18
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, gX, lj)
	a = m.M
	if lk == 0 {
		bH = ah
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	gY = Fn4498(m, cV)
	a = m.M
	if gY == 0 {
		bH = ah
		goto s
	}
	F = gY
	goto a8
cX:
	lo = m.Env.PyObject_GetAttr(m, F, gZ)
	a = m.M
	Q = lo
	goto cY
cZ:
	g5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	if g4 == 0 {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g7 + 1
c1:
	aR = 595
	ai = 0
	g8 = m.Env.PyObject_Size(m, i)
	a = m.M
	if g8 == -1 {
		goto a1
	}
	f = m.Env.PyLong_FromSsize_t(m, g8)
	a = m.M
	if f == 0 {
		goto a1
	}
	g9 = m.Env.PyObject_Size(m, i)
	a = m.M
	if g9 == -1 {
		goto a2
	}
	R = m.Env.PyLong_FromSsize_t(m, g9)
	a = m.M
	if R == 0 {
		goto a2
	}
	lp = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[41])))
	lq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if hb == 0 {
		goto c2
	}
	lr = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, d, ha)
	a = m.M
	S = lr
c3:
	if S != 0 {
		goto c4
	}
	aU = ai
	aV = d
	aW = i
	aX = f
	aY = aR
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = R
	a4 = q
	a5 = r
	a6 = j
	goto e
c2:
	ls = m.Env.PyObject_GetAttr(m, d, ha)
	a = m.M
	S = ls
	goto c3
c4:
	z = m.Env.PyNumber_Remainder(m, R, S)
	a = m.M
	if z == 0 {
		c2 = ai
		c3 = d
		c4 = i
		c5 = f
		c6 = aR
		c7 = R
		c8 = S
		c9 = q
		da = r
		goto ac
	}
	hc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hc {
		goto bb
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hd
	if hd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bc
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bc:
	lt = m.G5
	if f == lt {
		goto c5
	}
	lu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lv = m.G12
	if lu != lv {
		goto af
	}
	hg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(hg) {
		goto c6
	}
	hh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 15 < uint32(hh) {
		goto bd
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hi = lw * (1 - hh&3)
	if hi != 0 {
		goto c7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hj + 1
	x = f
b:
	if x != 0 {
		goto c8
	}
	hn = 0
	dh = ai
	di = d
	dj = i
	dk = z
	dl = f
	dm = aR
	dn = n
	do = o
	dp = h
	dq = p
	dr = hn
	ds = hn
	dt = q
	du = r
	a7 = j
	goto P
c5:
	lD = m.G5
	lE = m.Env.PyNumber_Subtract(m, lD, z)
	a = m.M
	x = lE
	goto b
af:
	lC = Fn4591(m, f, z)
	a = m.M
	x = lC
	goto b
bd:
	lA = m.G12
	hl = *(*int32)(unsafe.Add(a, uint32(lA)+48))
	if hl == 0 {
		goto af
	}
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	if hm == 0 {
		goto af
	}
	lB = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	x = lB
	goto b
c6:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if lz&1 == 0 {
		goto bd
	}
	hk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hk {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hk + 1
	x = f
	goto b
c7:
	lx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ly = m.Env.PyLong_FromSsize_t(m, lx*(1-hg&3)-hi)
	a = m.M
	x = ly
	goto b
c8:
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		goto be
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
be:
	hq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hq {
		goto bf
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hr
	if hr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bf:
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hs)+56))
	if cW == 0 {
		goto bg
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if lF == 0 {
		goto bg
	}
	cX = 594
	ht = m.G5
	aS = m.Env.PySlice_New(m, ht, x, ht)
	a = m.M
	if aS == 0 {
		cY = cX
		goto ae
	}
	lG = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aT = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, i, aS)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hu {
		goto bh
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hv
	if hv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bh:
	if aT == 0 {
		cY = cX
		goto ae
	}
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hw {
		goto bi
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hx
	if hx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aT
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	bC = m.Env.PyObject_VectorcallMethod(m, lI, b+192, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto bj
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	hA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hA {
		goto bk
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hB
	if hB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bk:
	if bC == 0 {
		bH = cX
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	t = q
	u = r
	v = i
	B = ae
	goto f
bg:
	goto cI
}
func Fn4655(m *base.Module, l0 int32) int32 {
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
	bJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[45]))) = l0
	a7 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[46]))) = a7
	bk = 0
	if a7 != 0 {
		goto aY
	}
	h = bk
	i = 1
b:
	jt = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[45])))
	if gg == 0 {
		goto aZ
	}
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[46])))
	if h^1|base.B2i32(jv == 0) != 0 {
		bj = gg
		goto a0
	}
	bH = m.G1
	Fn4665(m, bH+40140, i, bH+2120)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[45])))
	if gh == 0 {
		goto e
	}
	bj = gh
a0:
	jw = m.G1
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[45]))) = 0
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
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[45])))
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
	m.Env.PyErr_SetString(m, gq, gn+97490)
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
	bO = m.Env.PyImport_AddModuleRef(m, bN+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[47]))) = bO
	if bO == 0 {
		h = bk
		i = 1
		goto b
	}
	bP = m.G1
	bQ = m.Env.PyImport_AddModuleRef(m, bP+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[48]))) = bQ
	if bQ == 0 {
		h = bk
		i = 1
		goto b
	}
	bR = 0
	bl = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
	gs = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[47])))
	gt = m.Env.PyObject_SetAttrString(m, gr, bl+80526, gs)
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
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bn + 40145
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn + 43845
	bT = g + 48
	gv = m.Env.PyOS_snprintf(m, bT, int32(200), bn+65154, g+bS)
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
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[49]))) = bW
	if bW == 0 {
		h = bV
		i = 1
		goto b
	}
	bX = 0
	bY = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, bY+100125, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[50]))) = bZ
	if bZ == 0 {
		h = bX
		i = 1
		goto b
	}
	bp = 0
	b0 = m.G1
	b1 = m.Env.PyUnicode_FromStringAndSize(m, b0+100125, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[51]))) = b1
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
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b2+395824+a8))))
	b3 = gy & 31
	b4 = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, b2+396000+br, b3, b4)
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
	b8 = b7 + 396000 + b5
	b9 = m.Env.PyBytes_FromStringAndSize(m, b8, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[52]))) = b9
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
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[53]))) = cb
	if cb == 0 {
		h = bb
		i = bt
		goto b
	}
	bu = 92
a8:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC+878532+bu)))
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
	cf = Fn4656(m, 0, ce+719152, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54]))) = cf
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(gA+878532+a8+92))) = ba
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[55])))
	if gL == 0 {
		goto bc
	}
	bv = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[45])))
	gN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[56])))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[57])))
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
	gR = m.Env.PyDict_GetItemString(m, bw, gQ+40145)
	a = m.M
	if gR != 0 {
		goto bd
	}
	cj = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	gT = m.Env.PyDict_SetItemString(m, bw, cj+40145, gS)
	a = m.M
	if gT < 0 {
		goto g
	}
bd:
	ab = m.G1
	bx = m.G11
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[58]))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[59]))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[60]))) = bx
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[61]))) = ab + 878788
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62]))) = ab + 878772
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63]))) = ab + 878764
	gU = Fn4657(m)
	a = m.M
	if gU < 0 {
		goto g
	}
	gV = Fn4658(m)
	a = m.M
	if gV < 0 {
		goto g
	}
	gW = m.G54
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
	z = Fn4659(m, n)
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
	Q = Fn4660(m, z)
	a = m.M
	if Q == 0 {
		ar = n
		as = bc
		at = z
		goto f
	}
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[64])))
	gY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[65])))
	ac = Fn4661(m, Q, z, co, co, gY)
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
	g0 = m.Env.PyDict_SetItemString(m, ac, gZ+80962, n)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[64])))
	av = Fn4662(m, Q, g2, z, ac)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[46])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[64])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[64])))
	aI = Fn4663(m, g8)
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
	A = Fn4659(m, o)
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
	R = Fn4660(m, A)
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[66])))
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[65])))
	ad = Fn4661(m, R, A, cG, cG, g9)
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
	hb = m.Env.PyDict_SetItemString(m, ad, ha+80962, o)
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[66])))
	aw = Fn4662(m, R, hd, A, ad)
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
	hf = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[46])))
	hg = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[66])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[64])))
	aJ = Fn4663(m, hj)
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
	B = Fn4659(m, j)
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
	S = Fn4660(m, B)
	a = m.M
	if S == 0 {
		ar = B
		as = aX
		at = j
		goto f
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[67])))
	hk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[65])))
	ae = Fn4661(m, S, B, cZ, cZ, hk)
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
	hm = m.Env.PyDict_SetItemString(m, ae, hl+80962, j)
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[67])))
	ax = Fn4662(m, S, ho, B, ae)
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
	hq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[46])))
	hr = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[67])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[64])))
	aK = Fn4663(m, hu)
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
	C = Fn4659(m, p)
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
	T = Fn4660(m, C)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[68])))
	hv = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[65])))
	af = Fn4661(m, T, C, di, di, hv)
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
	hx = m.Env.PyDict_SetItemString(m, af, hw+80962, p)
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[68])))
	ay = Fn4662(m, T, hz, C, af)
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
	hB = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[46])))
	hC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[68])))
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
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[64])))
	aL = Fn4663(m, hF)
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
	D = Fn4659(m, q)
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
	U = Fn4660(m, D)
	a = m.M
	if U == 0 {
		ar = q
		as = be
		at = D
		goto f
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[69])))
	hG = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[65])))
	ag = Fn4661(m, U, D, dA, dA, hG)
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
	hI = m.Env.PyDict_SetItemString(m, ag, hH+80962, q)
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[69])))
	az = Fn4662(m, U, hK, D, ag)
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
	hM = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[46])))
	hN = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[69])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[64])))
	aM = Fn4663(m, hQ)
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
	E = Fn4659(m, r)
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
	V = Fn4660(m, E)
	a = m.M
	if V == 0 {
		v = bA
		w = 0
		x = r
		y = E
		goto c
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[70])))
	hR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[65])))
	ah = Fn4661(m, V, E, dS, dS, hR)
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
	hT = m.Env.PyDict_SetItemString(m, ah, hS+80962, r)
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[70])))
	aA = Fn4662(m, V, hV, E, ah)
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
	hX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[46])))
	hY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[70])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[64])))
	aN = Fn4663(m, h1)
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
	F = Fn4659(m, k)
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
	W = Fn4660(m, F)
	a = m.M
	if W == 0 {
		ar = F
		as = aY
		at = k
		goto f
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[71])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[65])))
	ai = Fn4661(m, W, F, eb, eb, h2)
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
	h4 = m.Env.PyDict_SetItemString(m, ai, h3+80962, k)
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[71])))
	aB = Fn4662(m, W, h6, F, ai)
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
	h8 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[46])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[71])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[71])))
	aO = Fn4663(m, ic)
	a = m.M
	if aO == 0 {
		h = 1
		i = 32
		goto b
	}
	en = 0
	eo = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[46])))
	ie = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[72])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[49])))
	es = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[73])))
	ii = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[65])))
	K = Fn4661(m, er, ih, es, es, ii)
	a = m.M
	if K == 0 {
		h = 1
		i = 35
		goto b
	}
	et = 36
	aZ = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[74])))
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	il = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[46])))
	im = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[75])))
	aq = Fn4664(m, aZ+719120, ij, ik, il, im)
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
	eu = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[76])))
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
	it = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[49])))
	iu = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[73])))
	eA = 35
	iv = m.G8
	aC = Fn4662(m, iv, iu, it, K)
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
	ix = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[46])))
	iy = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[73])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[73])))
	aP = Fn4663(m, iB)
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
	G = Fn4659(m, s)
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
	X = Fn4660(m, G)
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[77])))
	iC = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[65])))
	aj = Fn4661(m, X, G, eP, eP, iC)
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
	iE = m.Env.PyDict_SetItemString(m, aj, iD+80962, s)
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[77])))
	aD = Fn4662(m, X, iG, G, aj)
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
	iI = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[46])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[77])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[73])))
	aQ = Fn4663(m, iM)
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
	H = Fn4659(m, t)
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
	Y = Fn4660(m, H)
	a = m.M
	if Y == 0 {
		ar = t
		as = bg
		at = H
		goto f
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[78])))
	iN = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[65])))
	ak = Fn4661(m, Y, H, e7, e7, iN)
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
	iP = m.Env.PyDict_SetItemString(m, ak, iO+80962, t)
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
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[78])))
	aE = Fn4662(m, Y, iR, H, ak)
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
	iT = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[46])))
	iU = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[78])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[73])))
	aR = Fn4663(m, iX)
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
	I = Fn4659(m, u)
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
	Z = Fn4660(m, I)
	a = m.M
	if Z == 0 {
		v = bD
		w = 0
		x = u
		y = I
		goto c
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[79])))
	iY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[65])))
	al = Fn4661(m, Z, I, fp, fp, iY)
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
	i0 = m.Env.PyDict_SetItemString(m, al, iZ+80962, u)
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
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[79])))
	aF = Fn4662(m, Z, i2, I, al)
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
	i4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[46])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[79])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[73])))
	aS = Fn4663(m, i8)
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
	J = Fn4659(m, l)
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
	aa = Fn4660(m, J)
	a = m.M
	if aa == 0 {
		ar = J
		as = a0
		at = l
		goto f
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[80])))
	i9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[65])))
	am = Fn4661(m, aa, J, fI, fI, i9)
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
	jb = m.Env.PyDict_SetItemString(m, am, ja+80962, l)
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[80])))
	aG = Fn4662(m, aa, jd, J, am)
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
	jf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[46])))
	jg = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[80])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[81])))
	jj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[65])))
	jk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[46])))
	jl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[82])))
	aH = Fn4664(m, a1+719136, ji, jj, jk, jl)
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
	jn = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[46])))
	jo = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[81])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[46])))
	jr = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[83])))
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
	m.Env.PyErr_SetString(m, jA, jy+40140)
	a = m.M
	goto e
a1:
	gk = 0
	goto a2
}
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6965(m, E)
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
	ld = m.G27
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
	*(*int32)(unsafe.Add(a, uint32(d))) = h6 + 37669
	lt = m.G6
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	aI = m.Env.PyObject_CallFunction(m, lu, h6+20997, d)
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
	Fn6956(m, ic+89794, g, ic+736)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[84])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[85])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[86])))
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
	Fn6975(m, l0+16)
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
	jb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[87])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[88])))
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
	jh = m.G23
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
	aa = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[89])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[90])))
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
	iA = m.G38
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
	aM = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[91])))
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
	ik = m.G15
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	m.Env.PyErr_SetString(m, il, ij+54604)
	a = m.M
	e = l0
	f = l1
	d = b
	g = c3
	goto a
bH:
	im = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[92])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[93])))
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
	du = Fn7054(m, l0, aP, b+76)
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
	iD = m.G38
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.Env.PyErr_SetObject(m, iE, aK)
	a = m.M
	goto m
af:
	if dj == 0 {
		goto u
	}
	iT = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[94])))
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
	iK = m.G34
	if b0 == iK {
		goto w
	}
	iL = m.G12
	if b0 != iL {
		goto bP
	}
	if h == aM {
		goto u
	}
	goto w
bP:
	iM = m.G14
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
	iW = m.G34
	if b2 == iW {
		goto x
	}
	iX = m.G12
	if b2 != iX {
		goto bT
	}
	if h != aN {
		goto x
	}
	aO = 0
	goto y
bT:
	iY = m.G14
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
	jd = m.G18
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
	dK = Fn6998(m, b5)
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[95])))
	z = Fn7046(m, jl)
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
	jm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jm
	d4 = 0
	jn = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[96])))
	aR = m.Env.PyObject_VectorcallMethod(m, jn, b+48, int32(-2147483646), d4)
	a = m.M
	Fn6944(m, bn)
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
	jp = m.G23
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
	at = Fn6982(m, aS, d9, ea)
	a = m.M
	Fn6944(m, cb)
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[97])))
	F = Fn7046(m, js)
	a = m.M
	if F == 0 {
		e = l0
		f = l1
		d = b
		g = cc
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ju = m.G23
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
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	ab = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[100])))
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
	Fn6944(m, bo)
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
	jy = m.G23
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
	aU = Fn6982(m, aT, ez, ey)
	a = m.M
	Fn6944(m, ci)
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
	eC = Fn7054(m, l0, aU, b+76)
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
	jN = m.G31
	if eV == jN {
		goto ce
	}
	jO = m.G32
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
	jS = m.G31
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
	fg = Fn7055(m, jX, jY)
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
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[101])))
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
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[93])))
	fK = 0
	aY = m.Env.PyObject_VectorcallMethod(m, kr, b+48, int32(-2147483644), fK)
	a = m.M
	Fn6944(m, bw)
	a = m.M
	fL = 57
	if aY == fK {
		e = l0
		f = l1
		d = b
		g = fL
		goto a
	}
	fM = Fn7054(m, l0, aY, b+76)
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
	jU = m.G27
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = Fn6989(m, e7, jV)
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
	jZ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jZ
	fj = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[103])))
	t = m.Env.PyObject_VectorcallMethod(m, j0, b+48, int32(-2147483646), fj)
	a = m.M
	Fn6944(m, bv)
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
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[104])))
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
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, j6+58385, b+16)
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
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	u = m.Env.PyObject_VectorcallMethod(m, kd, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn6944(m, aW)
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[106])))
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
	fG = Fn7055(m, av, kl)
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
	Fn6975(m, l0+16)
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
	k6 = m.G23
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
	a1 = Fn6982(m, a0, g7, g6)
	a = m.M
	Fn6944(m, cJ)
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
	hb = Fn7054(m, l0, a1, b+76)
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
	k2 = m.G23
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
	ah = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[107])))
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
	Fn6944(m, bA)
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
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[97])))
	J = Fn7046(m, kW)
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[108])))
	I = Fn7046(m, kC)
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
	kE = m.G23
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
	ac = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[89])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[109])))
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
	Fn6944(m, bx)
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
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[104])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[110])))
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
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[111])))
	gi = m.Env.PyObject_VectorcallMethod(m, kQ, b+48, int32(-2147483647), ae)
	a = m.M
	Fn6944(m, v)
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[112])))
	A = Fn7046(m, kS)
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
	kU = m.G14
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
	kY = m.G23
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
	kZ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k0
	af = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[100])))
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
	Fn6944(m, bz)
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
	Fn6975(m, l0+16)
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
	lj = m.G21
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
	lp = m.G21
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
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hd, b, cu, he, aR, cv, bp, cw, bq, cx, hf, hg, br, cy, bs, cz int32
	var aS, hh, hi, hj, hk, hl, cA, bt, bu, cB, hm, cC, cD, bv, ak, al int32
	var hn, ho, hp, hq, cE, am, L, cF, cG, cH, hr, hs, G, cI, cJ, cK int32
	var ht, hu, hv, hw, cL, cM, cN, cO, cP, cQ, hx, bw, hy, as, cR, cS int32
	var hz, hA, hB, cT, N, hC, cU, hD, cV, hE, hF, t, cW, cX, hG, at int32
	var hH, hI, bx, hJ, hK, hL, hM, cY, O, hN, hO, hP, hQ, hR, by, cZ int32
	var c0, au, av, c1, c2, bz, hS, hT, c3, hU, bA, c4, hV, hW, hX, c5 int32
	var hY, c6, hZ, h0, u, c7, h1, h2, c8, c9, da, aT, h3, db, h4, aU int32
	var bB, aV, aW, dc, c, aX, aw, aY, A, g, v, B, h5, h6, dd, h7 int32
	var bC, de, bD, df, dg, bE, aZ, bF, dh, h8, h9, ia, di, dj, ib, bG int32
	var dk, ic, id, dl, an, h, dm, dn, do, dp, ie, bH, ig, ax, dq, dr int32
	var ih, ii, ij, ds, bI, ac, ik, dt, il, du, im, in, C, dv, H, dw int32
	var dx, dy, io, ip, d, dz, bJ, dA, dB, dC, dD, dE, iq, dF, ir, dG int32
	var is, it, D, dH, iu, iv, iw, ix, dI, dJ, dK, dL, dM, dN, iy, a0 int32
	var iz, I, dO, dP, iA, iB, iC, dQ, bK, dR, dS, dT, iD, iE, iF, dU int32
	var bL, dV, ad, iG, dW, iH, dX, iI, iJ, E, dY, dZ, d0, d1, iK, iL int32
	var ae, d2, bM, d3, d4, d5, d6, d7, d8, d9, iM, bN, iN, ay, ea, eb int32
	var iO, iP, iQ, ec, bO, af, iR, ed, iS, ee, iT, iU, w, ef, bP, bQ int32
	var eg, eh, ei, iV, iW, az, ej, bR, ek, el, em, en, eo, ep, ag, iX int32
	var eq, iY, er, iZ, i0, x, es, et, eu, ev, i1, i2, Z, ew, bS, ex int32
	var ey, ez, eA, eB, eC, eD, eE, i3, bT, i4, aA, eF, eG, i5, i6, i7 int32
	var eH, P, i8, eI, i9, eJ, ja, jb, y, eK, eL, eM, eN, jc, jd, aB int32
	var eO, bU, eP, eQ, eR, eS, eT, eU, eV, eW, bV, bW, e, f, eX, eY int32
	var je, bX, jf, aC, eZ, e0, jg, jh, ji, e1, Q, jj, e2, jk, e3, jl int32
	var jm, q, ao, e4, e5, e6, ah, e7, e8, e9, jn, fa, jo, jp, aa, fb int32
	var fc, fd, fe, ff, fg, aD, jq, jr, fh, bY, ap, js, jt, bZ, ju, jv int32
	var jw, R, jx, jy, jz, jA, jB, b0, fi, fj, fk, jC, aE, b1, fl, fm int32
	var b2, fn, fo, aq, jD, b3, ai, jE, fp, b4, fq, b5, fr, jF, a1, r int32
	var s, fs, ft, jG, b6, jH, aF, fu, fv, jI, jJ, jK, fw, J, jL, fx int32
	var jM, fy, jN, jO, K, a2, fz, jP, jQ, a3, a4, fA, fB, fC, fD, aG int32
	var ar, fE, fF, b7, fG, fH, fI, fJ, fK, ab, fL, fM, fN, fO, fP, a5 int32
	var fQ, fR, fS, fT, fU, fV, fW, a6, fX, fY, fZ, a7, f0, f1, f2, a8 int32
	var f3, f4, b8, f5, jR, i, jS, aj, jT, F, jU, jV, jW, aH, b9, ca int32
	var f6, f7, cb, cc, f8, cd, jX, ce, f9, jY, ga, cf, gb, cg, ch, gc int32
	var gd, ci, ge, jZ, z, a9, j0, j1, gf, gg, cj, gh, gi, ck, gj, gk int32
	var gl, ba, gm, gn, gp, bb, gq, gr, gs, gt, gu, gv, gw, gx, bc, gy int32
	var gz, gA, gB, bd, aI, gC, gD, S, T, cl, cm, gE, be, bf, bg, cn int32
	var gF, gG, co, cp, cq, cr, cs, j, k, l, n, o, p, gH, gI, aJ int32
	var aK, aL, aM, aN, bh, gJ, gK, gL, gM, ct, gN, gO, aO, gP, gQ, bi int32
	var gR, gS, bj, gT, gU, gV, gW, gX, U, V, W, X, gY, gZ, g0, g1 int32
	var g2, g3, Y, bk, g4, g5, bl, g6, g7, aP, bm, j2, j3, j4, bn, g8 int32
	var g9, bo, ha, hb, hc, aQ int32
	var j5 int64
	_, _ = hj, j4
	hd = m.G0
	b = hd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = he
	j5 = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	if l3 == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto i
	}
	if aR == 0 {
		goto ad
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto a5
	case 1:
		goto ae
	case 2:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 43564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 20997
	hh = m.G15
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aS+99579, b)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	hc = m.G1
	Fn8095(m, hc+43530, 160, hc+1770)
	a = m.M
	aQ = 0
k:
	m.G0 = b + 96
	return aQ
i:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bn == 0 {
		goto j
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto j
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 43564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm + 20997
	j2 = m.G15
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, bm+99579, b+32)
	a = m.M
	goto i
a8:
	aP = ak + 2
	goto e
a9:
	aP = ak + 3
	goto e
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
ba:
	cH = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	G = m.Env.PyObject_VectorcallMethod(m, hs, b+72, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	if G != 0 {
		goto bb
	}
	gL = cK
	gM = 162
bc:
	ct = 0
	gN = ct
	gO = ct
	aO = gL
	gP = ct
	gQ = gM
bd:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gR {
		goto v
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gS
	if gS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
v:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto w
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gT {
		goto w
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gU
	if gU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	if aO == 0 {
		goto x
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gV {
		goto x
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW
	if gW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	gX = m.G1
	Fn8095(m, gX+43530, gQ, gX+1770)
	a = m.M
	U = 0
	V = gN
	W = gO
	X = gP
f:
	if V == 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g0 {
		goto z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g1
	if g1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if W == 0 {
		Y = U
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g2 {
		Y = U
		goto g
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g3
	if g3 != 0 {
		Y = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	Y = U
g:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bl == 0 {
		aQ = Y
		goto k
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g6 {
		aQ = Y
		goto k
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g7
	if g7 != 0 {
		aQ = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aQ = Y
	goto k
ag:
	cA = (2 - l2) & 3
	if cA == 0 {
		bv = l2
		goto be
	}
	bt = l2
	bu = b + 64 + l2<<2
	cB = cA
bf:
	hm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hm == 0 {
		aP = bt
		goto e
	}
	cC = bt + 1
	cD = cB + -1
	if cD != 0 {
		bt = cC
		bu = bu + 4
		cB = cD
		goto bf
	}
	bv = cC
be:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = bv
	al = b + 64 + bv<<2
bg:
	hn = *(*int32)(unsafe.Add(a, uint32(al)))
	if hn == 0 {
		aP = ak
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if ho != 0 {
		goto bh
	}
	aP = ak + 1
	goto e
a5:
	hk = m.G1
	hl = Fn8202(m, l3, cv, b+72, b+64, l2, aR, hk+43564)
	a = m.M
	if hl < 0 {
		goto i
	}
	goto ag
ad:
	if l2 != 2 {
		goto a7
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	goto l
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	hf = m.G1
	hg = Fn8202(m, l3, cv, b+72, b+64, l2, aR, hf+43564)
	a = m.M
	if hg < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	goto ae
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if hp == 0 {
		goto a8
	}
	hq = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if hq == 0 {
		goto a9
	}
	cE = ak + 4
	if cE != 2 {
		ak = cE
		al = al + 16
		goto bg
	}
	goto l
bb:
	ht = m.G9
	if G == ht {
		goto ah
	}
	hu = m.G10
	if G == hu {
		goto ah
	}
	hv = m.G5
	if G != hv {
		goto bm
	}
ah:
	hw = m.G9
	cN = base.B2i32(G == hw)
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	if cN != 0 {
		goto aj
	}
	cQ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[117])))
	bw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[118])))
	hy = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bw, hy)
	a = m.M
	if as == 0 {
		goto bo
	}
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		N = as
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cR + 1
	N = as
ak:
	hC = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[119])))
	hD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cV == 0 {
		goto bp
	}
	hE = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, N, cU)
	a = m.M
	t = hE
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto br
	}
	cp = N
	cq = 0
	cr = 162
al:
	cs = 0
	j = cp
	k = cq
	l = cs
	n = cs
	o = cr
	p = cs
a:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gH {
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		goto m
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gI
	if gI != 0 {
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aJ = k
	aK = l
	aL = n
	aM = o
	aN = p
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bh == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	gN = aJ
	gO = aK
	aO = aL
	gP = aN
	gQ = aM
	goto bd
bm:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if cL <= cM {
		cN = cM
		goto bn
	}
	cp = G
	cq = cL
	cr = 162
	goto al
am:
	co = 0
	aJ = gF
	aK = co
	aL = co
	aM = gG
	aN = co
	goto m
C:
	gF = 0
	gG = cn
	goto am
an:
	cn = 162
	goto C
ao:
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[120])))
	hY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bs
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, am, c5)
	a = m.M
	u = hZ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u != 0 {
		goto bu
	}
	gL = 0
	gM = 164
	goto bc
aj:
	hU = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[121])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c4 {
		Y = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c4 + 1
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[121])))
	Y = hW
	goto g
bo:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bv
	}
	hz = m.G18
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cS, hA)
	a = m.M
	if hB == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cT = Fn8098(m, bw)
	a = m.M
	if cT == 0 {
		goto an
	}
	N = cT
	goto ak
bp:
	hF = m.Env.PyObject_GetAttr(m, N, cU)
	a = m.M
	t = hF
	goto bq
br:
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	hG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[122])))
	hH = m.G5
	if at != hH {
		goto bw
	}
	hI = m.G5
	if t != hI {
		goto n
	}
	av = 1
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto aq
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	if av == bz {
		goto ao
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[123])))
	c3 = m.Env.PySequence_Contains(m, L, hT)
	a = m.M
	if 0 <= c3 {
		goto bx
	}
	gF = bz
	gG = 162
	goto am
n:
	cY = 162
	O = m.Env.PyObject_RichCompare(m, t, at, int32(2))
	a = m.M
	if O == 0 {
		cn = cY
		goto C
	}
	hN = m.G9
	if O == hN {
		goto ar
	}
	hO = m.G10
	if O == hO {
		goto ar
	}
	hP = m.G5
	if O != hP {
		goto by
	}
ar:
	hQ = m.G9
	by = base.B2i32(O == hQ)
bz:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto as
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	au = 0
	if by < au {
		aJ = au
		aK = au
		aL = au
		aM = cY
		aN = au
		goto m
	}
	av = by
	goto o
bw:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hJ = m.G34
	if bx == hJ {
		goto n
	}
	hK = m.G12
	if bx != hK {
		goto bA
	}
	if t != at {
		goto n
	}
	av = 1
	goto o
bA:
	hL = m.G14
	if bx != hL {
		goto n
	}
	if t == at {
		av = 1
		goto o
	}
	hM = m.Env.PyUnicode_Equal(m, t, at)
	a = m.M
	av = base.B2i32(hM != 0)
	goto o
by:
	hR = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	by = hR
	goto bz
bx:
	if c3 != 1 {
		goto ao
	}
	goto aj
bs:
	h0 = m.Env.PyObject_GetAttr(m, am, c5)
	a = m.M
	u = h0
	goto bt
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h1 = m.G31
	if c7 == h1 {
		goto bB
	}
	h2 = m.G32
	if c7 != h2 {
		goto bC
	}
bB:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c8 <= 1073741823 {
		goto bD
	}
	c = u
	aX = 0
	aw = 0
D:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	A = aY
	g = aY
	v = aY
	B = aX
h:
	if aw != 0 {
		goto bE
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = m.G31
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h5 != h6 {
		goto bF
	}
	if dd <= B {
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h7+B<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if de < 1073741824 {
		dg = de
		bE = bC
		goto at
	}
	aZ = bC
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	an = B + 1
	h = aZ
bG:
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = do
	dp = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[117])))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[118])))
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ie, bH, ig)
	a = m.M
	if ax == do {
		goto bH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ac = ax
bJ:
	ik = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[124])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	du = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if du == 0 {
		goto bK
	}
	im = m.T0[du].(func(*base.Module, int32, int32) int32)(m, ac, dt)
	a = m.M
	C = im
bL:
	dv = 165
	H = 0
	if C == H {
		bf = H
		bg = dv
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto av
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dx
	if dx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dy + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	d = m.Env.PyObject_VectorcallMethod(m, ip, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if dz < 1073741824 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
F:
	if d == 0 {
		bf = H
		bg = dv
		goto q
	}
	if v == 0 {
		goto G
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto G
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	iq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[126])))
	ir = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dG == 0 {
		goto bO
	}
	is = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, am, dF)
	a = m.M
	D = is
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	dH = 166
	if D == 0 {
		be = dH
		goto r
	}
	iu = m.G9
	if D == iu {
		goto aw
	}
	iv = m.G10
	if D == iv {
		goto aw
	}
	iw = m.G5
	if D != iw {
		goto bQ
	}
aw:
	ix = m.G9
	dJ = base.B2i32(D == ix)
bR:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dM
	dN = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[117])))
	a0 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[118])))
	iz = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, iy, a0, iz)
	a = m.M
	if dJ == dM {
		goto bS
	}
	if I == 0 {
		goto bT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	ag = I
bV:
	iX = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[124])))
	iY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if er == 0 {
		goto bW
	}
	iZ = m.T0[er].(func(*base.Module, int32, int32) int32)(m, ag, eq)
	a = m.M
	x = iZ
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	es = 167
	if x == 0 {
		be = es
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ev {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ev + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	Z = m.Env.PyObject_VectorcallMethod(m, i2, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ew {
		goto H
	}
	bS = ew + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	if bS != 0 {
		ey = bS
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex
bZ:
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	if Z == eA {
		gE = es
		goto az
	}
	if g == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	eE = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[117])))
	bT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[118])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bT, i4)
	a = m.M
	if aA == eD {
		goto b0
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		P = aA
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF + 1
	P = aA
aA:
	i8 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[124])))
	i9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eJ == 0 {
		goto b1
	}
	ja = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, P, eI)
	a = m.M
	y = ja
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	eK = 168
	if y != 0 {
		goto b3
	}
	j = c
	k = h
	l = Z
	n = P
	o = eK
	p = d
	goto a
aB:
	if 1073741823 < bB {
		c = aU
		aX = aV
		aw = aW
		goto D
	}
	dc = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		c = aU
		aX = aV
		aw = aW
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = aU
	aX = aV
	aw = aW
	goto D
bC:
	aT = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aT != 0 {
		goto b4
	}
	cn = 164
	goto C
bD:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	da = 0
	aU = u
	bB = c9
	aV = da
	aW = da
	goto aB
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	db = *(*int32)(unsafe.Add(a, uint32(h3)+112))
	if db == 0 {
		cp = aT
		cq = 0
		cr = 164
		goto al
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = aT
	bB = h4
	aV = -1
	aW = db
	goto aB
q:
	j = c
	k = h
	l = g
	n = bf
	o = bg
	p = v
	goto a
r:
	j = c
	k = h
	l = g
	n = H
	o = be
	p = d
	goto a
az:
	j = c
	k = h
	l = g
	n = 0
	o = gE
	p = d
	goto a
J:
	j = c
	k = h
	l = cm
	n = 0
	o = cl
	p = d
	goto a
aC:
	cl = 168
	cm = Z
	goto J
aD:
	j = c
	k = e
	l = f
	n = H
	o = 172
	p = d
	goto a
c:
	j = c
	k = e
	l = f
	n = S
	o = T
	p = d
	goto a
b5:
	gx = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = a1
	if bc == 0 {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gy {
		goto K
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	if gz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bd = 176
	aI = 0
	if s == aI {
		S = aI
		T = bd
		goto c
	}
	gC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gC {
		S = aI
		T = bd
		goto c
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gD
	if gD != 0 {
		S = aI
		T = bd
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = aI
	T = bd
	goto c
p:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aE
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	ib = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[121])))
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dk {
		dl = bG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[121])))
	dl = id
b6:
	U = dl
	V = A
	W = g
	X = v
	goto f
bE:
	bF = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	if bF != 0 {
		an = B
		h = bF
		goto bG
	}
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto p
	}
	h8 = m.G27
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = Fn8132(m, dh, h9)
	a = m.M
	if ia != 0 {
		goto b7
	}
	j = c
	k = A
	l = g
	n = 0
	o = 164
	p = v
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg + 1
	aZ = bE
	goto au
bF:
	if dd <= B {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+16+B<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < df {
		aZ = bD
		goto au
	}
	dg = df
	bE = bD
	goto at
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bH:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aF
	}
	ih = m.G18
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, dr, ii)
	a = m.M
	if ij != 0 {
		goto b8
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	bf = ds
	bg = 165
	goto q
aF:
	bI = Fn8098(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if bI != 0 {
		ac = bI
		goto bJ
	}
	bf = 0
	bg = 165
	goto q
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bK:
	in = m.Env.PyObject_GetAttr(m, ac, dt)
	a = m.M
	C = in
	goto bL
bN:
	bJ = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dB = bJ
ca:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto F
b9:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA
	goto ca
bO:
	it = m.Env.PyObject_GetAttr(m, am, dF)
	a = m.M
	D = it
	goto bP
bQ:
	dI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dI < 0 {
		gE = dH
		goto az
	}
	dJ = dI
	goto bR
M:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	eY = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[117])))
	bX = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[118])))
	jf = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, je, bX, jf)
	a = m.M
	if aC == eX {
		goto cb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eZ {
		Q = aC
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eZ + 1
	Q = aC
aG:
	jj = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[124])))
	jk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e3 == 0 {
		goto cc
	}
	jl = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, Q, e2)
	a = m.M
	q = jl
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	ao = 172
	if q != 0 {
		goto ce
	}
	j = c
	k = e
	l = f
	n = Q
	o = ao
	p = d
	goto a
N:
	e = bV
	f = bW
	goto M
aH:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bV = eV
	bW = eW
	goto N
bS:
	if I == 0 {
		goto cf
	}
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dS + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ad = I
ch:
	iG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[124])))
	iH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dX == 0 {
		goto ci
	}
	iI = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ad, dW)
	a = m.M
	E = iI
cj:
	dY = 170
	if E == 0 {
		be = dY
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	ae = m.Env.PyObject_VectorcallMethod(m, iL, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d2 < 1073741824 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
O:
	if ae == 0 {
		be = dY
		goto r
	}
	if g == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d8
	d9 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[117])))
	bN = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[118])))
	iN = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iM, bN, iN)
	a = m.M
	if ay == d8 {
		goto cm
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	af = ay
co:
	iR = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[124])))
	iS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if ee == 0 {
		goto cp
	}
	iT = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, af, ed)
	a = m.M
	w = iT
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ef = 171
	if w != 0 {
		goto cr
	}
	bP = H
	bQ = ef
aJ:
	j = c
	k = h
	l = ae
	n = bP
	o = bQ
	p = d
	goto a
bT:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aK
	}
	iA = m.G18
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dP, iB)
	a = m.M
	if iC != 0 {
		goto cs
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
	dR = dQ
ct:
	j = c
	k = h
	l = g
	n = dR
	o = 167
	p = d
	goto a
aK:
	bK = Fn8098(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bK != 0 {
		ag = bK
		goto bV
	}
	dR = H
	goto ct
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cf:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aL
	}
	iD = m.G18
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dT, iE)
	a = m.M
	if iF != 0 {
		goto cu
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	dV = dU
cv:
	j = c
	k = h
	l = g
	n = dV
	o = 170
	p = d
	goto a
aL:
	bL = Fn8098(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	if bL != 0 {
		ad = bL
		goto ch
	}
	dV = H
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
ci:
	iJ = m.Env.PyObject_GetAttr(m, ad, dW)
	a = m.M
	E = iJ
	goto cj
cl:
	bM = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d4 = bM
cx:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto O
cw:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3
	goto cx
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ei {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ei + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	az = m.Env.PyObject_VectorcallMethod(m, iW, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto Q
	}
	bR = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		el = bR
		goto cz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek
cz:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	if az == en {
		cl = ef
		cm = ae
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		bV = az
		bW = ae
		goto N
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		e = az
		f = ae
		goto M
	}
	eV = az
	eW = ae
	goto aH
cm:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aN
	}
	iO = m.G18
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, eb, iP)
	a = m.M
	if iQ != 0 {
		goto cA
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	bP = ec
	bQ = 171
	goto aJ
aN:
	bO = Fn8098(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	if bO != 0 {
		af = bO
		goto co
	}
	bP = H
	bQ = 171
	goto aJ
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cp:
	iU = m.Env.PyObject_GetAttr(m, af, ed)
	a = m.M
	w = iU
	goto cq
bW:
	i0 = m.Env.PyObject_GetAttr(m, ag, eq)
	a = m.M
	x = i0
	goto bX
b0:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto cB
	}
	i5 = m.G18
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eG, i6)
	a = m.M
	if i7 == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	eH = Fn8098(m, bT)
	a = m.M
	if eH == 0 {
		goto aC
	}
	P = eH
	goto aA
b1:
	jb = m.Env.PyObject_GetAttr(m, P, eI)
	a = m.M
	y = jb
	goto b2
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eN + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aB = m.Env.PyObject_VectorcallMethod(m, jd, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if eO < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
R:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eS
	if aB == eS {
		cl = eK
		cm = Z
		goto J
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		bV = aB
		bW = Z
		goto N
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		e = aB
		f = Z
		goto M
	}
	eV = aB
	eW = Z
	goto aH
cD:
	bU = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eQ = bU
cF:
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto R
cE:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP
	goto cF
cb:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cG
	}
	jg = m.G18
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, e0, jh)
	a = m.M
	if ji == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	e1 = Fn8098(m, bX)
	a = m.M
	if e1 == 0 {
		goto aD
	}
	Q = e1
	goto aG
cc:
	jm = m.Env.PyObject_GetAttr(m, Q, e2)
	a = m.M
	q = jm
	goto cd
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e4 {
		goto aP
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e5
	if e5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e6 + 1
cH:
	ah = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ah == 0 {
		S = H
		T = ao
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e7 + 1
cI:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(e8))) = f
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		fa = e8
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e9 + 1
	jn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fa = jn
cJ:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, jp, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto aR
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aR:
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aa == aD {
		S = aD
		T = ao
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jr = m.G14
	if jq != jr {
		goto cK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fh + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	ap = e
cM:
	js = m.G5
	if ap != js {
		goto cN
	}
	jt = m.G5
	if aa != jt {
		goto s
	}
	aE = 0
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fl {
		goto aT
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fm
	if fm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fn {
		goto aU
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fo
	if fo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aE != 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	b3 = jD
cO:
	ai = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ai == 0 {
		goto cP
	}
	jE = m.G5
	if ai != jE {
		goto cQ
	}
cP:
	fp = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if fp != 0 {
		b3 = fp
		goto cO
	}
	b4 = 0
	a1 = b4
	r = b4
	s = b4
cR:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fs
	ft = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[117])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[118])))
	jH = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jG, b6, jH)
	a = m.M
	if aF == fs {
		goto cS
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		J = aF
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu + 1
	J = aF
aV:
	jL = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[130])))
	jM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fy == 0 {
		goto cT
	}
	jN = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	K = jN
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto cV
	}
	if 1073741823 < a2 {
		goto aW
	}
	fz = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aW:
	jP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jQ = m.G23
	if jP == jQ {
		goto cW
	}
	aG = K
	ar = 0
	fE = -2147483647
	fF = b + 76
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	b7 = Fn8101(m, aG, fF, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	if ar == 0 {
		goto S
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fG {
		goto S
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH
	if fH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto aX
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ
	if fJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fK
	if b7 == fK {
		goto d
	}
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if ab == 0 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fL + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = f
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aY
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	fP = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = a1
	if a5 == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
T:
	if r == 0 {
		goto U
	}
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if s == 0 {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fU {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	U = ab
	V = e
	W = f
	X = d
	goto f
cK:
	bY = m.Env.PyObject_Str(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	if bY == 0 {
		S = aD
		T = ao
		goto c
	}
	ap = bY
	goto cM
cZ:
	jC = m.Env.PyUnicode_Equal(m, aa, ap)
	a = m.M
	aE = base.B2i32(jC == 0)
	goto t
s:
	R = m.Env.PyObject_RichCompare(m, aa, ap, int32(3))
	a = m.M
	if R == 0 {
		S = aD
		T = ao
		goto c
	}
	jx = m.G9
	if R == jx {
		goto aZ
	}
	jy = m.G10
	if R == jy {
		goto aZ
	}
	jz = m.G5
	if R != jz {
		goto c0
	}
aZ:
	jA = m.G9
	b0 = base.B2i32(R == jA)
c1:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto a0
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	fk = 0
	if fk <= b0 {
		aE = b0
		goto t
	}
	S = fk
	T = ao
	goto c
cN:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ju = m.G34
	if bZ == ju {
		goto s
	}
	jv = m.G12
	if bZ != jv {
		goto c2
	}
	if aa != ap {
		goto s
	}
	aE = 0
	goto t
c2:
	jw = m.G14
	if bZ != jw {
		goto s
	}
	if aa != ap {
		goto cZ
	}
	aE = 0
	goto t
c0:
	jB = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	b0 = jB
	goto c1
cQ:
	fq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fq {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq + 1
c3:
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fr {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fr + 1
c4:
	jF = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	a1 = ai
	r = b5
	s = jF
	goto cR
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto V
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fX {
		goto V
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fY
	if fY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fZ
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 == fZ {
		goto W
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f0 {
		goto W
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f1
	if f1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == f2 {
		goto X
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f3 {
		goto X
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f4
	if f4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if f5 == b8 {
		i = b8
		goto c5
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	i = jR
c5:
	jS = m.G62
	aj = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = m.G67
	if i == aj {
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(jT)))
	if i == F {
		goto Y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+84))
	if -1 < jV {
		goto a1
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jW&64 == 0 {
		goto a1
	}
	if aj == 0 {
		goto c6
	}
	aH = 1
	if i == aj {
		z = aH
		goto b
	}
	if i == F {
		z = aH
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if b9 != 0 {
		goto c7
	}
	ca = i
c8:
	if ca == 0 {
		goto c9
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if f6 != aj {
		ca = f6
		goto c8
	}
	z = aH
b:
	a9 = z
Z:
	gf = a9
da:
	if gf == 0 {
		goto b5
	}
Y:
	gg = m.G1
	Fn8095(m, gg+43530, 176, gg+1770)
	a = m.M
	Fn8222(m, aq, b+84, b+88, b+92)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gh {
		goto a2
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gi
	if gi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gj {
		goto a3
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gk
	if gk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a3:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gl
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba == gl {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = a1
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	if bb == gq {
		goto ab
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gr {
		goto ab
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gs
	if gs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	if r == 0 {
		goto ac
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if s == 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = e
	g = f
	v = d
	B = an
	goto h
cS:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto db
	}
	jI = m.G18
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, fv, jJ)
	a = m.M
	if jK == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	fw = Fn8098(m, b6)
	a = m.M
	if fw == 0 {
		goto d
	}
	J = fw
	goto aV
cT:
	jO = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	K = jO
	goto cU
cV:
	if 1073741823 < a2 {
		goto d
	}
	fW = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fW
	if fW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
cW:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fA {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fA + 1
dc:
	fB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fB + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto a4
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	aG = a4
	ar = a3
	fE = 2
	fF = b + 72
	goto cX
a1:
	j0 = m.Env.PyErr_GivenExceptionMatches(m, i, aj)
	a = m.M
	if j0 != 0 {
		goto Y
	}
	j1 = m.Env.PyErr_GivenExceptionMatches(m, i, F)
	a = m.M
	gf = j1
	goto da
c6:
	ga = 1
	if i == F {
		z = ga
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cf == 0 {
		goto de
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if 1 <= gb {
		goto df
	}
	a9 = 0
	goto Z
c9:
	jX = m.G21
	if aj == jX {
		z = aH
		goto b
	}
	ce = i
dg:
	if ce == 0 {
		goto dh
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if f9 != F {
		ce = f9
		goto dg
	}
	z = aH
	goto b
c7:
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if !(1 <= f7) {
		a9 = 0
		goto Z
	}
	cb = b9 + 16
	cc = f7 + -1
di:
	f8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = base.B2i32(f8 == aj) | base.B2i32(f8 == F)
	if cd != 0 {
		z = cd
		goto b
	}
	if cc != 0 {
		cb = cb + 4
		cc = cc + -1
		goto di
	}
	z = cd
	goto b
dh:
	jY = m.G21
	a9 = base.B2i32(F == jY)
	goto Z
de:
	ci = i
dj:
	if ci == 0 {
		goto dk
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if ge != F {
		ci = ge
		goto dj
	}
	z = ga
	goto b
df:
	cg = cf + 16
	ch = gb + -1
dl:
	gc = *(*int32)(unsafe.Add(a, uint32(cg)))
	gd = base.B2i32(gc == F)
	if gc == F {
		z = gd
		goto b
	}
	if ch != 0 {
		cg = cg + 4
		ch = ch + -1
		goto dl
	}
	z = gd
	goto b
dk:
	jZ = m.G21
	z = base.B2i32(F == jZ)
	goto b
}
func Fn11119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, f3, d, f4, bA, bB, cq, f5, f6, U, a3, f7, f8, f9, a4, cr int32
	var c, ga, cs, gb, ct, gc, a5, gd, ge, gf, cu, cv, gg, y, cw, gh int32
	var cx, gi, cy, gj, gk, D, cz, cA, gl, cB, bC, a6, gm, gn, gp, cC int32
	var r, cD, cE, gq, cF, gr, cG, gs, gt, V, bD, a7, gu, a8, gv, gw int32
	var gx, cH, E, cI, cJ, cK, gy, gz, cL, gA, gB, cM, cN, cO, cP, cQ int32
	var bE, aD, cR, cS, cT, cU, b, gC, gD, cV, gE, cW, gF, gG, F, cX int32
	var gH, bF, gI, aE, cY, cZ, gJ, gK, gL, c0, W, c1, c2, c3, c4, c5 int32
	var c6, c7, gM, bG, gN, aF, c8, c9, gO, gP, gQ, da, z, gR, db, gS int32
	var dc, gT, gU, o, dd, de, gV, df, gW, dg, gX, gY, X, gZ, dh, g0 int32
	var di, g1, g2, ae, a9, g3, g4, bH, bI, dj, dk, dl, dm, aG, dn, af int32
	var do, G, dp, dq, dr, ds, dt, du, dv, dw, g5, bJ, g6, dx, g7, g8 int32
	var g9, ha, s, dy, dz, dA, dB, ba, dC, hb, hc, dD, dE, hd, dF, he int32
	var dG, hf, hg, g, H, dH, hh, hi, hj, dI, bK, dJ, dK, dL, dM, hk int32
	var hl, hm, hn, ho, dN, bL, hp, hq, aH, hr, bM, bb, dO, e, hs, dP int32
	var ht, dQ, hu, hv, i, hw, hx, dR, dS, dT, dU, dV, hy, hz, hA, hB int32
	var bN, bc, hC, bO, bd, dW, f, hD, hE, hF, hG, dX, dY, dZ, hH, bP int32
	var hI, aI, d0, d1, hJ, hK, hL, d2, t, hM, d3, hN, d4, hO, hP, A int32
	var be, d5, hQ, hR, bQ, bR, d6, d7, d8, d9, ea, aJ, ag, eb, I, ec int32
	var ed, ee, ef, hS, bS, hT, eg, hU, hV, hW, hX, u, eh, ei, ej, bf int32
	var ek, hY, hZ, bT, el, em, en, h0, h1, h2, h3, eo, ep, h4, bU, h5 int32
	var eq, h6, h7, h8, h9, v, er, bg, es, ia, ib, et, eu, ev, bV, ic int32
	var id, h, ew, ex, ie, ig, ih, ey, ii, ez, eA, ij, eB, ik, eC, il int32
	var im, p, in, io, ip, iq, eD, eE, eF, eG, eH, ir, eI, is, eJ, it int32
	var iu, B, iv, bW, iw, eK, ix, iy, iz, iA, w, eL, eM, eN, bh, eO int32
	var iB, iC, eP, eQ, iD, eR, eS, iE, eT, iF, eU, iG, iH, q, iI, iJ int32
	var iK, iL, eV, eW, eX, eY, iM, eZ, iN, e0, iO, iP, J, e1, iQ, bX int32
	var iR, aK, e2, e3, iS, iT, iU, e4, Y, e5, e6, e7, e8, e9, fa, iV int32
	var fb, iW, fc, iX, iY, K, iZ, fd, i0, fe, i1, i2, Z, ff, fg, fh int32
	var fi, fj, fk, fl, i3, fm, i4, fn, i5, i6, C, i7, bY, i8, fo, i9 int32
	var ja, jb, jc, x, fp, fq, fr, bi, fs, jd, je, ft, fu, fv, bj, jf int32
	var bk, fw, jg, jh, ji, jj, fx, bl, bm, bn, L, bZ, b0, b1, fy, fz int32
	var fA, fB, fC, b2, bo, fD, fE, fF, j, k, l, n, fG, bp, b3, b4 int32
	var b5, fH, b6, b7, b8, b9, ca, cb, ah, ai, aj, ak, al, am, an, ao int32
	var cc, cd, bq, ce, cf, cg, ch, ci, cj, fI, fJ, ck, cl, cm, aL, ap int32
	var aq, ar, as, at, au, av, aw, fK, fL, aM, aN, aO, aP, aQ, aR, aS int32
	var br, bs, bt, bu, bv, bw, bx, fM, fN, ax, ay, az, aA, aB, aC, N int32
	var O, P, Q, R, S, fO, fP, aT, by, aU, aV, aW, fQ, cn, aX, aY int32
	var aZ, a0, a1, fR, fS, aa, ab, ac, ad, fT, fU, fV, fW, fX, fY, T int32
	var bz, fZ, f0, f1, a2 int32
	var jk, jl, jm, f2, co int64
	_, _ = f9, gf
	cp = 0
	f3 = m.G0
	d = f3 - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cp
	f4 = m.G1
	jk = *(*int64)(unsafe.Add(a, uint32(f4)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = jk
	if l3 == cp {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto c
	}
	if bA == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 84038
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5 + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 100125
	gd = m.G15
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, a5+99579, d)
	a = m.M
c:
	f1 = m.G1
	Fn10885(m, f1+83185, 496, f1+2805)
	a = m.M
	a2 = 0
g:
	m.G0 = d + 96
	return a2
G:
	if y != 0 {
		goto aR
	}
	cw = m.G1
	Fn10885(m, cw+83185, 497, cw+2805)
	a = m.M
	T = 0
h:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bz == 0 {
		a2 = T
		goto g
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fZ {
		a2 = T
		goto g
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f0
	if f0 != 0 {
		a2 = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a2 = T
	goto g
aS:
	gg = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	y = gg
	goto G
aT:
	if U == 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cu {
		goto c
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
p:
	ga = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[132])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if ct == 0 {
		goto aS
	}
	gc = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	y = gc
	goto G
E:
	if l2 != 1 {
		goto aQ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a4
	c = a4
	goto p
F:
	f5 = m.G1
	f6 = Fn11038(m, l3, l1+l2<<2, d+80, d+64, l2, bA, f5+84038)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if f6 < 0 {
		goto aT
	}
	if l2 != 0 {
		c = U
		goto p
	}
	if U != 0 {
		c = U
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a3 + 84038
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a3 + 2893
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a3 + 100125
	f7 = m.G15
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, a3+99579, d+32)
	a = m.M
	goto c
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bB
	goto F
aR:
	gh = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[133])))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cy == 0 {
		goto aW
	}
	gj = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, y, cx)
	a = m.M
	D = gj
aX:
	if D != 0 {
		goto aY
	}
	b3 = y
	b4 = 0
	b5 = 497
H:
	fH = 0
	b6 = b3
	b7 = b4
	b8 = b5
	b9 = fH
	ca = fH
I:
	cb = 0
	ah = cb
	ai = cb
	aj = b6
	ak = b7
	al = b8
	am = b9
	an = ca
	ao = cb
d:
	cc = ah
	cd = ai
	bq = aj
	ce = 0
	cf = ak
	cg = al
	ch = am
	ci = an
	cj = ao
aZ:
	fI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fI {
		goto J
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fJ
	if fJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
J:
	if cd == 0 {
		aM = cc
		aN = ce
		aO = cf
		aP = cg
		aQ = ch
		aR = ci
		aS = cj
		goto q
	}
	ap = cc
	aq = cd
	ar = ce
	as = cf
	at = cg
	au = ch
	av = ci
	aw = cj
r:
	fK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fK {
		aM = ap
		aN = ar
		aO = as
		aP = at
		aQ = au
		aR = av
		aS = aw
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL
	if fL != 0 {
		aM = ap
		aN = ar
		aO = as
		aP = at
		aQ = au
		aR = av
		aS = aw
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aM = ap
	aN = ar
	aO = as
	aP = at
	aQ = au
	aR = av
	aS = aw
q:
	if aN == 0 {
		ax = aM
		ay = aO
		az = aP
		aA = aQ
		aB = aR
		aC = aS
		goto i
	}
	br = aM
	bs = aN
	bt = aO
	bu = aP
	bv = aQ
	bw = aR
	bx = aS
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		ax = br
		ay = bt
		az = bu
		aA = bv
		aB = bw
		aC = bx
		goto i
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		ax = br
		ay = bt
		az = bu
		aA = bv
		aB = bw
		aC = bx
		goto i
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ax = br
	ay = bt
	az = bu
	aA = bv
	aB = bw
	aC = bx
i:
	if ax == 0 {
		aT = ay
		by = az
		aU = aA
		aV = aB
		aW = aC
		goto s
	}
	N = ax
	O = ay
	P = az
	Q = aA
	R = aB
	S = aC
e:
	fO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fO {
		aT = O
		by = P
		aU = Q
		aV = R
		aW = S
		goto s
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fP
	if fP != 0 {
		aT = O
		by = P
		aU = Q
		aV = R
		aW = S
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aT = O
	by = P
	aU = Q
	aV = R
	aW = S
s:
	fQ = m.G1
	Fn10885(m, fQ+83185, by, fQ+2805)
	a = m.M
	cn = 0
	if aT == cn {
		aa = cn
		ab = aU
		ac = aV
		ad = aW
		goto t
	}
	aX = aT
	aY = cn
	aZ = aU
	a0 = aV
	a1 = aW
K:
	fR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fR {
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fS
	if fS != 0 {
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		goto t
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aa = aY
	ab = aZ
	ac = a0
	ad = a1
t:
	if ab == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ac == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	if ad == 0 {
		T = aa
		goto h
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fX {
		T = aa
		goto h
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fY
	if fY != 0 {
		T = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	T = aa
	goto h
aW:
	gk = m.Env.PyObject_GetAttr(m, y, cx)
	a = m.M
	D = gk
	goto aX
w:
	aL = 0
	ap = aL
	aq = ck
	ar = cl
	as = aL
	at = cm
	au = aL
	av = aL
	aw = aL
	goto r
aY:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	gl = m.G1
	cB = 497
	bC = 0
	a6 = m.Env.PyObject_Str(m, D)
	a = m.M
	if a6 == bC {
		ck = D
		cl = bC
		cm = cB
		goto w
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[134])))
	gn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gp = m.G14
	if gn == gp {
		r = a6
		goto a1
	}
	cC = Fn11120(m, a6, gm)
	a = m.M
	if cC == 0 {
		ck = D
		cl = bC
		cm = cB
		goto w
	}
	r = cC
a1:
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto M
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	gq = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[135])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cG == 0 {
		goto a2
	}
	gs = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	V = gs
a3:
	bD = 497
	a7 = 0
	if V == a7 {
		b3 = r
		b4 = a7
		b5 = bD
		goto H
	}
	gu = m.G1
	a8 = m.Env.PyObject_Repr(m, V)
	a = m.M
	if a8 == 0 {
		goto N
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[134])))
	gw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gx = m.G14
	if gw == gx {
		E = a8
		goto a4
	}
	cH = Fn11120(m, a8, gv)
	a = m.M
	if cH == 0 {
		goto N
	}
	E = cH
a4:
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		goto O
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	if cJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	cK = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = gz
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = r
	cL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = E
	gA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cN = 25
	cO = 31
	cP = 2
	cQ = 7
	bE = Fn11121(m, d+80, 4, gA+gB+11, cM<<(uint(cN)%32)>>(uint(cO)%32)+int32(uint32(cM)>>(uint(cP)%32))&cQ|(cL<<(uint(cN)%32)>>(uint(cO)%32)+int32(uint32(cL)>>(uint(cP)%32))&cQ))
	a = m.M
	if bE != 0 {
		goto a5
	}
	aD = 0
	cc = aD
	cd = aD
	bq = r
	ce = E
	cf = a7
	cg = bD
	ch = aD
	ci = aD
	cj = aD
	goto aZ
a2:
	gt = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	V = gt
	goto a3
N:
	bp = 0
	ah = bp
	ai = V
	aj = r
	ak = a7
	al = bD
	am = bp
	an = bp
	ao = bp
	goto d
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		ck = bE
		cl = 0
		cm = 497
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bE
	gD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[138])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cW == 0 {
		goto a6
	}
	gF = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	F = gF
a7:
	if F != 0 {
		goto a8
	}
	fD = 498
	fE = 0
a9:
	fF = 0
	j = fD
	k = fE
	l = fF
	n = fF
a:
	fG = m.G1
	Fn10885(m, fG+83185, j, fG+2805)
	a = m.M
	aX = b
	aY = 0
	aZ = k
	a0 = l
	a1 = n
	goto K
a6:
	gG = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	F = gG
	goto a7
a8:
	cX = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[139])))
	bF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[140])))
	gI = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bF, gI)
	a = m.M
	if aE == 0 {
		goto ba
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cY {
		W = aE
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cY + 1
	W = aE
R:
	c1 = 0
	c2 = Fn11093(m, F, W)
	a = m.M
	if c1 <= c2 {
		goto bb
	}
	fz = c1
	fA = W
	fB = F
	fC = 498
bc:
	b2 = 0
	ap = fz
	aq = fA
	ar = fB
	as = b
	at = fC
	au = b2
	av = b2
	aw = b2
	goto r
S:
	bo = 0
	br = bo
	bs = F
	bt = b
	bu = 498
	bv = bo
	bw = bo
	bx = bo
	goto a0
ba:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bd
	}
	gJ = m.G18
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, cZ, gK)
	a = m.M
	if gL == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	c0 = Fn10904(m, bF)
	a = m.M
	if c0 == 0 {
		goto S
	}
	W = c0
	goto R
bb:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto T
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c5 {
		goto U
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c6
	if c6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if c2 == 0 {
		goto j
	}
	c7 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[139])))
	bG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[141])))
	gN = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bG, gN)
	a = m.M
	if aF == 0 {
		goto be
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c8 {
		z = aF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8 + 1
	z = aF
V:
	gR = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[142])))
	gS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dc == 0 {
		goto bf
	}
	gT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, z, db)
	a = m.M
	o = gT
bg:
	if o != 0 {
		goto bh
	}
	b3 = z
	b4 = b
	b5 = 500
	goto H
x:
	fD = 500
	fE = 0
	goto a9
y:
	fy = 0
	N = bZ
	O = b
	P = b0
	Q = fy
	R = fy
	S = b1
	goto e
j:
	hd = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[143])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dG == 0 {
		goto bi
	}
	hf = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	g = hf
bj:
	H = 0
	if g != 0 {
		goto bk
	}
	dH = 0
	j = 502
	k = dH
	l = dH
	n = H
	goto a
be:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bl
	}
	gO = m.G18
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, c9, gP)
	a = m.M
	if gQ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	da = Fn10904(m, bG)
	a = m.M
	if da == 0 {
		goto x
	}
	z = da
	goto V
bf:
	gU = m.Env.PyObject_GetAttr(m, z, db)
	a = m.M
	o = gU
	goto bg
bh:
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	gV = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[138])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dg == 0 {
		goto bm
	}
	gX = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	X = gX
bn:
	if X != 0 {
		goto bo
	}
	bZ = o
	b0 = 500
	b1 = 0
	goto y
bm:
	gY = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	X = gY
	goto bn
bo:
	gZ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[138])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if di == 0 {
		goto bp
	}
	g1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	ae = g1
bq:
	if ae != 0 {
		goto br
	}
	a9 = 0
	ah = o
	ai = a9
	aj = X
	ak = b
	al = 501
	am = a9
	an = a9
	ao = a9
	goto d
bp:
	g2 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	ae = g2
	goto bq
br:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = m.G23
	if g3 == g4 {
		goto bs
	}
	aG = o
	dn = d + 72
	af = 0
	do = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = af
	G = Fn10894(m, aG, dn, do)
	a = m.M
	if af == 0 {
		goto z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dp {
		goto z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dq
	if dq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	dr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dr {
		goto X
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ds
	if ds != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto Y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Z:
	if G == 0 {
		goto x
	}
	g5 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[144])))
	g6 = m.G5
	if bJ == g6 {
		goto bu
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	g8 = m.G14
	if dx == g8 {
		goto aa
	}
	if g7&268435456 == 0 {
		goto aa
	}
bu:
	g9 = m.Env.PyNumber_Remainder(m, bJ, G)
	a = m.M
	s = g9
bv:
	if s != 0 {
		goto bw
	}
	dy = 0
	fz = dy
	fA = G
	fB = dy
	fC = 499
	goto bc
bs:
	bH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dj {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dj + 1
bx:
	dk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dk {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dk + 1
by:
	dl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dl {
		goto ab
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dm
	if dm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	aG = bH
	dn = d + 68
	af = bI
	do = 3
	goto bt
aa:
	ha = m.Env.PyUnicode_Format(m, bJ, G)
	a = m.M
	s = ha
	goto bv
bw:
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dB <= ba {
		goto ad
	}
	if ba <= dB>>1 {
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dC + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
	hb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hb+ba<<2))) = s
bA:
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto j
ad:
	hc = m.Env.PyList_Append(m, b, s)
	a = m.M
	if hc != -1 {
		goto bA
	}
	bZ = s
	b0 = 499
	b1 = 0
	goto y
bi:
	hg = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	g = hg
	goto bj
bk:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hi = m.G12
	hj = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[145])))
	if hh != hi {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bK&1 == 0 {
		goto bB
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if dJ <= 1073741823 {
		goto bC
	}
	e = g
B:
	hs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[143])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dQ == 0 {
		goto bD
	}
	hu = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	i = hu
bE:
	if i != 0 {
		goto bF
	}
	j = 503
	k = e
	l = 0
	n = H
	goto a
ae:
	if 1073741823 < bM {
		e = bb
		goto B
	}
	dO = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		e = bb
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = bb
	goto B
k:
	if aH != 0 {
		goto bG
	}
	bZ = g
	b0 = 502
	b1 = 0
	goto y
bH:
	hq = m.Env.PyLong_FromLong(m, int32(uint32(bL)>>16))
	a = m.M
	aH = hq
	goto k
A:
	hp = m.Env.PyNumber_Rshift(m, g, dI)
	a = m.M
	aH = hp
	goto k
bB:
	dL = bK & 2
	dM = int32(uint32(bK) >> 3)
	if dM == 1 {
		goto bI
	}
	if dM != 2 {
		goto bJ
	}
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	f2 = jl<<30 | jm
	if dL != 0 {
		goto bK
	}
	co = f2
bL:
	if co < 0 {
		goto A
	}
	hk = m.Env.PyLong_FromLongLong(m, int64(uint64(co)>>16))
	a = m.M
	aH = hk
	goto k
bC:
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	bM = dK
	bb = g
	goto ae
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dL != 0 {
		goto bM
	}
	bL = dN
bN:
	if 0 <= bL {
		goto bH
	}
	goto A
bJ:
	hl = m.G12
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+48))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, g, dI)
	a = m.M
	aH = ho
	goto k
bK:
	co = 0 - f2
	goto bL
bM:
	bL = 0 - dN
	goto bN
bG:
	hr = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = hr
	bb = aH
	goto ae
bD:
	hv = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	i = hv
	goto bE
bF:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hx = m.G12
	if hw != hx {
		goto bO
	}
	dR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dR&1 == 0 {
		goto bP
	}
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if dS <= 1073741823 {
		goto bQ
	}
	f = i
C:
	hD = m.G9
	if e == hD {
		goto af
	}
	hE = m.G10
	if e == hE {
		goto af
	}
	hF = m.G5
	if e != hF {
		goto bR
	}
af:
	hG = m.G9
	dY = base.B2i32(e == hG)
bS:
	if dY == 0 {
		goto l
	}
	dZ = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[139])))
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[146])))
	hI = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bP, hI)
	a = m.M
	if aI == 0 {
		goto bT
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d0 {
		t = aI
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0 + 1
	t = aI
ag:
	hM = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[147])))
	hN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if d4 == 0 {
		goto bU
	}
	hO = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, t, d3)
	a = m.M
	A = hO
bV:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if A == 0 {
		goto bW
	}
	if 1073741823 < be {
		goto ah
	}
	d5 = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	hQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hR = m.G23
	if hQ == hR {
		goto bX
	}
	ea = d + 72
	aJ = A
	ag = 0
	eb = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ag
	I = Fn10894(m, aJ, ea, eb)
	a = m.M
	if ag == 0 {
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ec {
		goto D
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
D:
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ee {
		goto ai
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	if I != 0 {
		goto bZ
	}
	j = 505
	k = e
	l = f
	n = 0
	goto a
aj:
	if 1073741823 < bO {
		f = bd
		goto C
	}
	dW = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dW
	if dW != 0 {
		f = bd
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = bd
	goto C
ak:
	if bN != 0 {
		goto b0
	}
	bc = 0
	ap = bc
	aq = i
	ar = bc
	as = b
	at = 503
	au = e
	av = bc
	aw = bc
	goto r
bO:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[148])))
	hB = m.Env.PyNumber_And(m, i, hA)
	a = m.M
	bN = hB
	goto ak
bP:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dR&2 == 0 {
		dV = dU
		goto b1
	}
	dV = 1073741824 - dU
b1:
	hy = m.Env.PyLong_FromLong(m, dV&65535)
	a = m.M
	bN = hy
	goto ak
bQ:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	bO = dT
	bd = i
	goto aj
b0:
	hC = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = hC
	bd = bN
	goto aj
bR:
	dX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dX {
		dY = dX
		goto bS
	}
	j = 504
	k = e
	l = f
	n = 0
	goto a
l:
	h0 = m.G9
	if f == h0 {
		goto al
	}
	h1 = m.G10
	if f == h1 {
		goto al
	}
	h2 = m.G5
	if f != h2 {
		goto b2
	}
al:
	h3 = m.G9
	ep = base.B2i32(f == h3)
b3:
	if ep == 0 {
		goto m
	}
	h4 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[149])))
	h5 = m.G5
	if bU == h5 {
		goto b4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	h7 = m.G14
	if eq == h7 {
		goto am
	}
	if h6&268435456 == 0 {
		goto am
	}
b4:
	h8 = m.Env.PyNumber_Remainder(m, bU, f)
	a = m.M
	v = h8
b5:
	if v != 0 {
		goto b6
	}
	j = 507
	k = e
	l = f
	n = H
	goto a
bT:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto an
	}
	hJ = m.G18
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, d1, hK)
	a = m.M
	if hL != 0 {
		goto b7
	}
	j = 505
	k = e
	l = f
	n = H
	goto a
an:
	d2 = Fn10904(m, bP)
	a = m.M
	if d2 != 0 {
		t = d2
		goto ag
	}
	j = 505
	k = e
	l = f
	n = H
	goto a
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bU:
	hP = m.Env.PyObject_GetAttr(m, t, d3)
	a = m.M
	A = hP
	goto bV
ao:
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto l
bW:
	bT = 505
	if 1073741823 < be {
		j = bT
		k = e
		l = f
		n = H
		goto a
	}
	el = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		j = bT
		k = e
		l = f
		n = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = bT
	k = e
	l = f
	n = H
	goto a
bX:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = d6 + 1
b8:
	d7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d7 + 1
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	ea = d + 68
	aJ = bQ
	ag = bR
	eb = 2
	goto bY
bZ:
	hS = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[150])))
	hT = m.G5
	if bS == hT {
		goto ca
	}
	eg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	hV = m.G14
	if eg == hV {
		goto aq
	}
	if hU&268435456 == 0 {
		goto aq
	}
ca:
	hW = m.Env.PyNumber_Remainder(m, bS, I)
	a = m.M
	u = hW
cb:
	if u != 0 {
		goto cc
	}
	N = I
	O = b
	P = 505
	Q = e
	R = f
	S = 0
	goto e
aq:
	hX = m.Env.PyUnicode_Format(m, bS, I)
	a = m.M
	u = hX
	goto cb
cc:
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ej <= bf {
		goto as
	}
	if bf <= ej>>1 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf + 1
	hY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(hY+bf<<2))) = u
	goto ao
as:
	hZ = m.Env.PyList_Append(m, b, u)
	a = m.M
	if hZ != -1 {
		goto ao
	}
	b6 = u
	b7 = b
	b8 = 505
	b9 = e
	ca = f
	goto I
b2:
	eo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eo {
		ep = eo
		goto b3
	}
	j = 506
	k = e
	l = f
	n = 0
	goto a
m:
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
ce:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bV
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	h = m.Env.PyObject_VectorcallMethod(m, id, d+68, int32(-2147483647), bV)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto at
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if h != 0 {
		goto cf
	}
	j = 508
	k = e
	l = f
	n = bV
	goto a
am:
	h9 = m.Env.PyUnicode_Format(m, bU, f)
	a = m.M
	v = h9
	goto b5
b6:
	er = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if er <= bg {
		goto au
	}
	if bg <= er>>1 {
		goto au
	}
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < es {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = es + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg + 1
	ia = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ia+bg<<2))) = v
ch:
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto m
au:
	ib = m.Env.PyList_Append(m, b, v)
	a = m.M
	if ib != -1 {
		goto ch
	}
	b6 = v
	b7 = b
	b8 = 507
	b9 = e
	ca = f
	goto I
cf:
	ie = m.G5
	ig = m.G10
	ih = m.G9
	ey = base.B2i32(h == ih) | (base.B2i32(h == ig) | base.B2i32(h == ie))
	if ey != 1 {
		goto ci
	}
	ii = m.G9
	eA = base.B2i32(h == ii)
cj:
	if eA == 0 {
		goto ck
	}
	ij = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[152])))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eC == 0 {
		goto cl
	}
	il = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	p = il
cm:
	if p == 0 {
		goto av
	}
	in = m.G9
	if p == in {
		goto aw
	}
	io = m.G10
	if p == io {
		goto aw
	}
	ip = m.G5
	if p != ip {
		goto cn
	}
aw:
	iq = m.G9
	eF = base.B2i32(p == iq)
co:
	eG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if eF == 0 {
		goto n
	}
ck:
	ir = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[152])))
	is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eJ == 0 {
		goto cp
	}
	it = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, c, eI)
	a = m.M
	B = it
cq:
	if B != 0 {
		goto cr
	}
	L = 510
b:
	j = L
	k = e
	l = f
	n = h
	goto a
av:
	L = 509
	goto b
ci:
	ez = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ez < 0 {
		goto av
	}
	eA = ez
	goto cj
o:
	ah = bl
	ai = 0
	aj = bm
	ak = b
	al = bn
	am = e
	an = f
	ao = h
	goto d
n:
	if ey == 0 {
		goto cs
	}
	iD = m.G9
	eS = base.B2i32(h == iD)
ct:
	if eS == 0 {
		goto cu
	}
	iE = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[153])))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eU == 0 {
		goto cv
	}
	iG = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	q = iG
cw:
	if q == 0 {
		goto ay
	}
	iI = m.G9
	if q == iI {
		goto az
	}
	iJ = m.G10
	if q == iJ {
		goto az
	}
	iK = m.G5
	if q != iK {
		goto cx
	}
az:
	iL = m.G9
	eW = base.B2i32(q == iL)
cy:
	eX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eX {
		goto aA
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eY
	if eY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if eW == 0 {
		goto f
	}
cu:
	iM = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[138])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if e0 == 0 {
		goto cz
	}
	iO = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	J = iO
cA:
	if J != 0 {
		goto cB
	}
	L = 512
	goto b
cl:
	im = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	p = im
	goto cm
cn:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eD <= eE {
		eF = eE
		goto co
	}
	bl = eD
	bm = p
	bn = 509
	goto o
cp:
	iu = m.Env.PyObject_GetAttr(m, c, eI)
	a = m.M
	B = iu
	goto cq
cr:
	iv = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[154])))
	iw = m.G5
	if bW == iw {
		goto cC
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	iy = m.G14
	if eK == iy {
		goto aB
	}
	if ix&268435456 == 0 {
		goto aB
	}
cC:
	iz = m.Env.PyNumber_Remainder(m, bW, B)
	a = m.M
	w = iz
cD:
	if w != 0 {
		goto cE
	}
	bl = 0
	bm = B
	bn = 510
	goto o
aB:
	iA = m.Env.PyUnicode_Format(m, bW, B)
	a = m.M
	w = iA
	goto cD
cE:
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto aC
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eN <= bh {
		goto aD
	}
	if bh <= eN>>1 {
		goto aD
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eO + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh + 1
	iB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(iB+bh<<2))) = w
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eP {
		goto n
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eQ
	if eQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto n
aD:
	iC = m.Env.PyList_Append(m, b, w)
	a = m.M
	if iC != -1 {
		goto cG
	}
	N = w
	O = b
	P = 510
	Q = e
	R = f
	S = h
	goto e
ay:
	L = 511
	goto b
cs:
	eR = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if eR < 0 {
		goto ay
	}
	eS = eR
	goto ct
f:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jf = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[155])))
	if fv <= bj {
		goto aE
	}
	if bj <= fv>>1 {
		goto aE
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj + 1
	jg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jg+bj<<2))) = bk
cI:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[156])))
	fx = m.Env.PyUnicode_Join(m, jj, b)
	a = m.M
	if fx == 0 {
		goto cJ
	}
	aX = b
	aY = fx
	aZ = e
	a0 = f
	a1 = h
	goto K
cv:
	iH = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	q = iH
	goto cw
cx:
	eV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= eV {
		eW = eV
		goto cy
	}
	ax = q
	ay = b
	az = 511
	aA = e
	aB = f
	aC = h
	goto i
cz:
	iP = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	J = iP
	goto cA
cB:
	e1 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[139])))
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[140])))
	iR = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, bX, iR)
	a = m.M
	if aK == 0 {
		goto cK
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e2 {
		Y = aK
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e2 + 1
	Y = aK
aF:
	e5 = 0
	e6 = Fn11093(m, J, Y)
	a = m.M
	if e5 <= e6 {
		goto cL
	}
	ah = J
	ai = e5
	aj = Y
	ak = b
	al = 512
	am = e
	an = f
	ao = h
	goto d
aG:
	N = J
	O = b
	P = 512
	Q = e
	R = f
	S = h
	goto e
cK:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cM
	}
	iS = m.G18
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, e3, iT)
	a = m.M
	if iU == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	e4 = Fn10904(m, bX)
	a = m.M
	if e4 == 0 {
		goto aG
	}
	Y = e4
	goto aF
cL:
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto aH
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aI
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	if e6 != 0 {
		goto aJ
	}
	iV = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[152])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fc == 0 {
		goto cN
	}
	iX = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	K = iX
cO:
	if K != 0 {
		goto cP
	}
	L = 513
	goto b
aJ:
	i3 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[153])))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fn == 0 {
		goto cQ
	}
	i5 = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	C = i5
cR:
	if C != 0 {
		goto cS
	}
	L = 514
	goto b
cN:
	iY = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	K = iY
	goto cO
cP:
	iZ = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[153])))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if fe == 0 {
		goto cT
	}
	i1 = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, c, fd)
	a = m.M
	Z = i1
cU:
	ff = 513
	if Z != 0 {
		goto cV
	}
	bl = 0
	bm = K
	bn = ff
	goto o
cT:
	i2 = m.Env.PyObject_GetAttr(m, c, fd)
	a = m.M
	Z = i2
	goto cU
cV:
	fg = 0
	fh = Fn11093(m, K, Z)
	a = m.M
	if !(fg <= fh) {
		ah = Z
		ai = fg
		aj = K
		ak = b
		al = ff
		am = e
		an = f
		ao = h
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fi {
		goto aK
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fj
	if fj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	fk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	if fh == 0 {
		goto f
	}
	goto aJ
cQ:
	i6 = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	C = i6
	goto cR
cS:
	i7 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[157])))
	i8 = m.G5
	if bY == i8 {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(fo)+84))
	ja = m.G14
	if fo == ja {
		goto aM
	}
	if i9&268435456 == 0 {
		goto aM
	}
cW:
	jb = m.Env.PyNumber_Remainder(m, bY, C)
	a = m.M
	x = jb
cX:
	if x != 0 {
		goto cY
	}
	N = C
	O = b
	P = 514
	Q = e
	R = f
	S = h
	goto e
aM:
	jc = m.Env.PyUnicode_Format(m, bY, C)
	a = m.M
	x = jc
	goto cX
cY:
	fp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fr <= bi {
		goto aO
	}
	if bi <= fr>>1 {
		goto aO
	}
	fs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fs {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fs + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi + 1
	jd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(jd+bi<<2))) = x
c0:
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto f
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
aO:
	je = m.Env.PyList_Append(m, b, x)
	a = m.M
	if je != -1 {
		goto c0
	}
	bl = 0
	bm = x
	bn = 514
	goto o
aE:
	jh = m.Env.PyList_Append(m, b, bk)
	a = m.M
	if jh != -1 {
		goto cI
	}
	L = 515
	goto b
cJ:
	L = 516
	goto b
}
