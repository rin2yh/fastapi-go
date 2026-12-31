//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p59"
	"unsafe"
)

func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cp, gJ, b, c, gK, gL, bl, cq, gM, gN, gO, gP, bm, cr, gQ, gR int32
	var cs, gS, bn, ct, gT, gU, cu, gV, bo, cv, gW, gX, cw, cx, ab, gY int32
	var cy, ac, bp, gZ, g0, cz, g1, g2, bq, g3, g4, cA, g5, cB, g6, g7 int32
	var g8, g9, K, cC, cD, aS, aT, ha, cE, cF, cG, cH, br, hb, aU, bs int32
	var hc, bt, bu, cI, hd, he, cJ, bv, cK, cL, d, L, cM, ad, cN, hf int32
	var hg, hh, cO, hi, hj, cP, hk, hl, bw, aV, cQ, cR, ae, hm, hn, ho int32
	var hp, cS, cT, cU, cV, cW, cX, cY, cZ, C, c0, hq, hr, c1, bx, hs int32
	var c2, c3, ht, hu, hv, hw, hx, hy, hz, hA, by, aW, c4, c5, c6, c7 int32
	var hB, hC, hD, hE, af, aX, c8, c9, da, db, hF, bz, hG, ag, dc, dd int32
	var hH, hI, hJ, de, y, hK, hL, ah, ai, df, dg, bA, bB, dh, di, N int32
	var D, aY, aZ, hM, dj, hN, dk, dl, dm, dn, do, a0, dp, dq, dr, ds int32
	var hO, bC, hP, aj, dt, du, hQ, hR, hS, dv, v, dw, hT, bD, hU, ak int32
	var dx, dy, hV, hW, hX, dz, x, bE, dA, dB, dC, dD, hY, hZ, h0, h1 int32
	var O, dE, dF, h2, h3, al, am, dG, dH, bF, bG, dI, dJ, E, P, a1 int32
	var a2, dK, h4, dL, dM, dN, dO, dP, dQ, dR, dS, bH, dT, dU, dV, h5 int32
	var bI, h6, an, dW, dX, h7, h8, h9, dY, bJ, dZ, d0, ia, ao, bK, ib int32
	var d1, d2, d3, F, d4, ic, id, V, bL, d5, d6, d7, ie, ig, ih, ii int32
	var ij, ik, il, im, d8, d9, in, Q, io, ea, ip, a3, iq, eb, ec, ir int32
	var bM, ed, is, it, ee, bN, ef, eg, R, a4, eh, ei, ej, ek, iu, iv int32
	var iw, ix, G, el, em, en, iy, bO, eo, ep, a5, eq, er, es, et, iz int32
	var bP, iA, ap, eu, ev, iB, iC, iD, ew, S, ex, ey, iE, ez, eA, eB int32
	var w, iF, iG, iH, eC, bQ, eD, eE, eF, iI, iJ, iK, iL, eG, aq, iM int32
	var bR, eH, iN, iO, iP, iQ, iR, ar, as, bS, eI, eJ, eK, iS, bT, iT int32
	var at, eL, eM, iU, iV, iW, eN, bU, e, p, au, iX, eO, iY, iZ, i0 int32
	var i1, a6, eP, i2, av, bV, eQ, bW, eR, eS, eT, eU, aw, eV, bX, bY int32
	var bZ, i3, i4, b0, eW, i5, b1, eX, i6, eY, eZ, z, i7, i8, i9, ja int32
	var jb, a7, e0, e1, jc, jd, je, e2, jf, jg, e3, jh, ji, jj, jk, jl int32
	var e4, jm, jn, jo, jp, A, jq, jr, js, jt, ju, a8, e5, e6, H, e7 int32
	var jv, jw, ax, e8, a9, q, e9, fa, fb, jx, b2, jy, ay, fc, fd, jz int32
	var jA, jB, fe, b3, s, ff, jC, jD, fg, b4, fh, fi, fj, fk, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, az, jM, b5, ba, fl, I, fm, jN, fn, fo int32
	var fp, b6, jO, fq, fr, fs, ft, jP, b7, jQ, aA, fu, fv, jR, jS, jT int32
	var fw, b8, aB, bb, jU, fx, fy, fz, r, bc, jV, jW, W, b9, fA, fB int32
	var fC, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, fD, ca, fE, fF, fG int32
	var j7, j8, j9, ka, kb, kc, kd, ke, X, fH, fI, kf, u, t, kg, kh int32
	var fJ, fK, ki, fL, fM, kj, kk, kl, fN, km, fO, fP, kn, ko, fQ, fR int32
	var kp, fS, kq, fT, kr, fU, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, B, fV, fW, bd, cb, fX, fY, Y, cc, fZ, kD, f0, cd, f1, kE int32
	var f2, ce, f3, kF, f4, cf, f5, kG, f6, be, f7, f8, T, cg, ch, f9 int32
	var ga, U, ci, gb, kH, gc, cj, gd, kI, ge, ck, gf, kJ, gg, cl, gh int32
	var kK, gi, bf, gj, gk, J, cm, gl, gm, gn, gp, aC, aD, j, k, l int32
	var aE, aF, Z, aG, aH, aI, aJ, bg, gq, gr, aK, aL, aM, aN, aO, aP int32
	var aQ, gs, gt, h, n, i, f, o, g, gu, gv, gw, gx, cn, kL, gy int32
	var aR, bh, bi, bj, bk int32
	var kM, kN, gz, gA, kO, kP, gB, gC, kQ, kR, gD, gE, co, kS, kT, gF int64
	var gG int64
	var kU, kV, kW, kX, aa, gH, kY, gI float64
	_ = kA
	cp = 0
	gJ = m.G0
	b = gJ - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gK {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
		bj = b
		bk = cp
	}
v:
	m.G0 = bj + 48
	return bk
n:
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = -1
	Fn294(m, aR)
	a = m.M
	bj = bh
	bk = bi
	goto v
a:
	if g == 0 {
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto w
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gw {
		goto x
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gx
	if gx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cn = 0
	kL = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if kL == cn {
		aR = h
		bh = i
		bi = cn
		goto n
	}
	gy = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, gy+22861, o, gy+2009)
	a = m.M
	aR = h
	bh = i
	bi = cn
	goto n
y:
	gs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gs {
		h = aK
		n = aL
		i = aM
		f = aO
		o = aP
		g = aQ
		goto a
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gt
	if gt != 0 {
		h = aK
		n = aL
		i = aM
		f = aO
		o = aP
		g = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	h = aK
	n = aL
	i = aM
	f = aO
	o = aP
	g = aQ
	goto a
o:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if bg == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	if aG == 0 {
		h = aE
		n = aF
		i = Z
		f = aH
		o = aI
		g = aJ
		goto a
	}
	aK = aE
	aL = aF
	aM = Z
	aN = aG
	aO = aH
	aP = aI
	aQ = aJ
	goto y
b:
	aE = l0
	aF = l1
	Z = b
	aG = 0
	aH = j
	aI = k
	aJ = l
	goto o
h:
	j = aC
	k = aD
	l = 0
	goto b
S:
	j = gn
	k = 974
	l = gp
	goto b
i:
	cM = b + 20
aU:
	ad = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if ad != 0 {
		goto aV
	}
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto T
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn276(m, cN, hg)
	a = m.M
	if hh != 0 {
		goto aW
	}
	j = 0
	k = 950
	l = d
	goto b
aX:
	j = br
	k = 971
	l = cH
	goto b
aT:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bs
	if l2 == bs {
		gn = bs
		gp = aU
		goto S
	}
	hc = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[0])))
	cI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cI {
		cJ = bu
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI + 1
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[0])))
	cJ = he
aY:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cK {
		d = aU
		L = bt
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cL
	if cL != 0 {
		d = aU
		L = bt
		goto i
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	d = aU
	L = bt
	goto i
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = br
	if l2 == br {
		goto aX
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d = cH
	L = hb
	goto i
aR:
	gL = m.G5
	if l2 == gL {
		goto aZ
	}
	bl = 0
	cq = 946
	if l2 == bl {
		aC = bl
		aD = cq
		goto h
	}
	gM = m.G1
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetString(m, gO, gM+38801)
	a = m.M
	j = bl
	k = cq
	l = 0
	goto b
aZ:
	gP = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[0])))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		cs = bm
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	cs = gR
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	gS = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[0])))
	ct = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ct {
		cu = bn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ct + 1
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[0])))
	cu = gU
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cu
	gV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[0])))
	cv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cv {
		cw = bo
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cv + 1
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[0])))
	cw = gX
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cw
	cx = 0
	ab = 950
	gY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = m.Env.PyObject_Size(m, gY)
	a = m.M
	if cy == -1 {
		aC = cx
		aD = ab
		goto h
	}
	ac = m.Env.PyLong_FromSsize_t(m, cy)
	a = m.M
	if ac == 0 {
		aC = cx
		aD = ab
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	bp = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g0
	cz = b + 16 | 4
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	g2 = m.G41
	bq = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g1 != bq {
		goto a3
	}
	cA = 24
a4:
	g5 = m.G41
	cB = *(*int32)(unsafe.Add(a, uint32(g5+cA)))
	if cB == 0 {
		goto U
	}
	g6 = m.G41
	g7 = m.T0[cB].(func(*base.Module, int32, int32, int32, int32) int32)(m, g6, cz, -2147483645, 0)
	a = m.M
	K = g7
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	aS = 0
	if K == aS {
		aC = aS
		aD = ab
		goto h
	}
	aT = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if aT == 0 {
		aC = aS
		aD = ab
		goto h
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	if cE == 0 {
		j = aS
		k = ab
		l = aT
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = aT
	L = cE
	goto i
U:
	g8 = m.G41
	g9 = m.Env.PyObject_VectorcallDict(m, g8, cz, int32(-2147483645), int32(0))
	a = m.M
	K = g9
	goto a5
a3:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+85)))
	if g3&8 == 0 {
		goto U
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	cA = g4
	goto a4
X:
	if cZ == 0 {
		goto a6
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hq = m.G27
	hr = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[3])))
	if c0 != hq {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bx&1 == 0 {
		goto a8
	}
	hs = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = hs
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	if J != 0 {
		goto a9
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 953
	g = d
	goto a
T:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		aR = l0
		bh = b
		bi = cW
		goto n
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	aR = l0
	bh = b
	bi = cY
	goto n
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aV:
	cO = m.G5
	if ad == cO {
		bw = cO
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hj = m.G27
	if hi == hj {
		bw = ad
		goto A
	}
	cP = 0
	hk = Fn439(m, b+44)
	a = m.M
	if cP <= hk {
		goto ba
	}
	j = cP
	k = 950
	l = d
	goto b
A:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw
	if aV == 0 {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = m.G26
	if ae == hm {
		goto Z
	}
	hn = m.G14
	if ae == hn {
		goto Z
	}
	ho = m.G5
	if ae != ho {
		goto bb
	}
Z:
	hp = m.G26
	cZ = base.B2i32(ae == hp)
	goto X
ba:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = hl
	goto A
bb:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if cS <= cT {
		cZ = cT
		goto X
	}
	j = cS
	k = 952
	l = d
	goto b
aa:
	j = 0
	k = 956
	l = d
	goto b
ab:
	j = 0
	k = 957
	l = d
	goto b
ac:
	aE = l0
	aF = l1
	Z = b
	aG = v
	aH = 0
	aI = 957
	aJ = d
	goto o
ad:
	bK = 0
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = m.Env.PySequence_Contains(m, ao, ib)
	a = m.M
	if bK <= d1 {
		goto bc
	}
	j = bK
	k = 958
	l = d
	goto b
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if c2 != 0 {
		goto be
	}
	d0 = dZ
bf:
	ia = m.Env.PyLong_FromLong(m, d0+-1)
	a = m.M
	J = ia
	goto j
a6:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(c4)+56))
	if c6 == 0 {
		goto ae
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if c7 == 0 {
		goto ae
	}
	hB = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, aW, by)
	a = m.M
	af = hB
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if af != 0 {
		goto bg
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 955
	g = d
	goto a
a7:
	hy = m.G25
	if c0 != hy {
		goto bh
	}
	kU = *(*float64)(unsafe.Add(a, uint32(C)+8))
	hz = m.Env.PyFloat_FromDouble(m, base.F64_add(kU, float64(-1)))
	a = m.M
	J = hz
	goto j
a8:
	c2 = bx & 2
	c3 = int32(uint32(bx) >> 3)
	if c3 == 1 {
		goto bd
	}
	if c3 != 2 {
		goto bi
	}
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	gz = kM<<30 | kN
	if c2 != 0 {
		goto bj
	}
	gA = gz
bk:
	ht = m.Env.PyLong_FromLongLong(m, gA+-1)
	a = m.M
	J = ht
	goto j
bi:
	hu = m.G27
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	hx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, C, c1)
	a = m.M
	J = hx
	goto j
bj:
	gA = 0 - gz
	goto bk
bh:
	hA = m.Env.PyNumber_InPlaceSubtract(m, C, c1)
	a = m.M
	J = hA
	goto j
ae:
	if c5 == 0 {
		goto bl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	if hC != 0 {
		hD = Fn430(m, aW, by)
		a = m.M
		af = hD
		goto af
	}
bl:
	hE = Fn431(m, aW, by)
	a = m.M
	af = hE
	goto af
bg:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = af
	if aX == 0 {
		goto C
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[4])))
	bz = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[5])))
	hG = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bz, hG)
	a = m.M
	if ag == da {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dc {
		y = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc + 1
	y = ag
ag:
	hK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hL = m.G32
	if hK == hL {
		goto bn
	}
	N = y
	D = 0
	aY = -2147483647
	aZ = cM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	hM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM
	dj = 0
	hN = Fn261(m, N, aZ, aY, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hN
	if D == dj {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto E
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if do != 0 {
		goto bo
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 956
	g = d
	goto a
bm:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	hH = m.G20
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dd, hI)
	a = m.M
	if hJ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn278(m, bz)
	a = m.M
	if de == 0 {
		goto aa
	}
	y = de
	goto ag
bn:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg + 1
br:
	bA = 2
	bB = b + 16
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		N = ah
		D = ai
		aY = bA
		aZ = bB
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		N = ah
		D = ai
		aY = bA
		aZ = bB
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = ah
	D = ai
	aY = bA
	aZ = bB
	goto D
bo:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = do
	if a0 == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dr
	ds = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[4])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[6])))
	hP = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bC, hP)
	a = m.M
	if aj == dr {
		goto bs
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		v = aj
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
	v = aj
ai:
	dw = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[4])))
	bD = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bD, hU)
	a = m.M
	if ak == 0 {
		goto bt
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		x = ak
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx + 1
	x = ak
aj:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto ak
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto ak
	}
	hY = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, x, bE)
	a = m.M
	O = hY
al:
	if O != 0 {
		goto bu
	}
	aE = l0
	aF = l1
	Z = b
	aG = v
	aH = x
	aI = 957
	aJ = d
	goto o
bs:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bv
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, du, hR)
	a = m.M
	if hS == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dv = Fn278(m, bC)
	a = m.M
	if dv == 0 {
		goto ab
	}
	v = dv
	goto ai
bt:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bw
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dy, hW)
	a = m.M
	if hX == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dz = Fn278(m, bD)
	a = m.M
	if dz == 0 {
		goto ac
	}
	x = dz
	goto aj
ak:
	if dB == 0 {
		goto bx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if hZ != 0 {
		h0 = Fn430(m, x, bE)
		a = m.M
		O = h0
		goto al
	}
bx:
	h1 = Fn431(m, x, bE)
	a = m.M
	O = h1
	goto al
bu:
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h3 = m.G32
	if h2 == h3 {
		goto by
	}
	E = 0
	P = v
	a1 = -2147483647
	a2 = cM
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	dK = 0
	h4 = Fn261(m, P, a2, a1, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	if E == dK {
		goto H
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dS != 0 {
		goto bz
	}
	h = l0
	n = l1
	i = b
	f = dR
	o = 957
	g = d
	goto a
by:
	al = *(*int32)(unsafe.Add(a, uint32(v)+8))
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dG + 1
bA:
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dH + 1
bB:
	bF = 2
	bG = b + 16
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		E = am
		P = al
		a1 = bF
		a2 = bG
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		E = am
		P = al
		a1 = bF
		a2 = bG
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = am
	P = al
	a1 = bF
	a2 = bG
	goto G
bz:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	dV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[4])))
	bI = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[8])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bI, h6)
	a = m.M
	if an == 0 {
		goto bC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dW + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	ao = an
	goto ad
bC:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aq
	}
	h7 = m.G20
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dX, h8)
	a = m.M
	if h9 != 0 {
		goto bE
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dY
	h = l0
	n = l1
	i = b
	f = dY
	o = 958
	g = d
	goto a
aq:
	bJ = Fn278(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	if bJ != 0 {
		ao = bJ
		goto ad
	}
	h = l0
	n = l1
	i = b
	f = dR
	o = 958
	g = d
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
be:
	d0 = 0 - dZ
	goto bf
bc:
	d2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	if d1 != 1 {
		goto bF
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ic = m.G27
	id = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[3])))
	if d4 != ic {
		goto bG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bL&1 == 0 {
		goto bH
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d5 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	R = V
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+52))
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+56))
	if ej == 0 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if ek == 0 {
		goto as
	}
	iu = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, a4, R)
	a = m.M
	G = iu
at:
	if G != 0 {
		goto bK
	}
	j = bK
	k = 959
	l = d
	goto b
au:
	j = 0
	k = 960
	l = d
	goto b
f:
	ft = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[4])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[9])))
	jQ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jP, b7, jQ)
	a = m.M
	if aA == 0 {
		goto bL
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = aA
bN:
	bb = 0
	jU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fx = Fn440(m, jU, aB)
	a = m.M
	if bb <= fx {
		goto bO
	}
	j = bb
	k = 969
	l = d
	goto b
av:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	goto f
bF:
	io = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < ea {
		goto bP
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = ea + 1
bP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iq
	if a3 == 0 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eb {
		goto I
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ec
	if ec != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
I:
	ir = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[0])))
	ed = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ed {
		ee = bM
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ed + 1
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[0])))
	ee = it
bQ:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ef {
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg
	if eg != 0 {
		goto f
	}
	fs = bN
	goto av
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		R = Q
		goto bJ
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 959
	g = d
	goto a
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if d6 != 0 {
		goto bS
	}
	d9 = d8
bT:
	in = m.Env.PyLong_FromLong(m, d9+1)
	a = m.M
	Q = in
	goto k
bG:
	ik = m.G25
	if d4 != ik {
		goto bU
	}
	kV = *(*float64)(unsafe.Add(a, uint32(F)+8))
	il = m.Env.PyFloat_FromDouble(m, base.F64_add(kV, float64(1)))
	a = m.M
	Q = il
	goto k
bH:
	d6 = bL & 2
	d7 = int32(uint32(bL) >> 3)
	if d7 == 1 {
		goto bR
	}
	if d7 != 2 {
		goto bV
	}
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	gB = kO<<30 | kP
	if d6 != 0 {
		goto bW
	}
	gC = gB
bX:
	ie = m.Env.PyLong_FromLongLong(m, gC+1)
	a = m.M
	Q = ie
	goto k
bV:
	ig = m.G27
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+48))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, F, V)
	a = m.M
	Q = ij
	goto k
bW:
	gC = 0 - gB
	goto bX
bU:
	im = m.Env.PyNumber_Add(m, F, V)
	a = m.M
	Q = im
	goto k
bS:
	d9 = 0 - d8
	goto bT
as:
	if ei == 0 {
		goto bY
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if iv != 0 {
		iw = Fn430(m, a4, R)
		a = m.M
		G = iw
		goto at
	}
bY:
	ix = Fn431(m, a4, R)
	a = m.M
	G = ix
	goto at
bK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	en = 0
	iy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = Fn494(m, G, iy, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if bO == 0 {
		aK = l0
		aL = l1
		aM = b
		aN = G
		aO = en
		aP = 959
		aQ = d
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO
	if a5 == 0 {
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eq {
		goto J
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = er
	if er != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
J:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = es
	et = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4])))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[9])))
	iA = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bP, iA)
	a = m.M
	if ap == es {
		goto bZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eu {
		S = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eu + 1
	S = ap
ay:
	ex = 0
	ey = 960
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ez = Fn440(m, iE, S)
	a = m.M
	if ez < ex {
		aE = l0
		aF = l1
		Z = b
		aG = S
		aH = ex
		aI = ey
		aJ = d
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	if ez == 0 {
		goto b0
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iG = m.G27
	iH = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[10])))
	if iF != iG {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bQ&1 == 0 {
		goto b1
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		as = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eD + 1
	as = w
p:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	eI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aA:
	eK = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[4])))
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[11])))
	iT = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bT, iT)
	a = m.M
	if at == 0 {
		goto b2
	}
	eL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eL {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eL + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	e = at
b4:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iX = m.G25
	if au != iX {
		goto b5
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iY = m.G25
	if eO != iY {
		goto b6
	}
	kW = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(kW, kX) == 0 {
		goto l
	}
	q = 1
c:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	if q == 0 {
		goto f
	}
	fb = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[4])))
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[11])))
	jy = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jx, b2, jy)
	a = m.M
	if ay == 0 {
		goto b7
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fc {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fc + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	s = ay
b9:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jC = m.G27
	jD = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	if ff != jC {
		goto ca
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if b4&1 == 0 {
		goto cb
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if fh <= 1073741823 {
		goto cc
	}
	I = s
L:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fm
	jN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fn = Fn472(m, jN, I, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fn
	if fn != 0 {
		goto cd
	}
	aK = l0
	aL = l1
	aM = b
	aN = I
	aO = fm
	aP = 965
	aQ = d
	goto y
bZ:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto ce
	}
	iB = m.G20
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ev, iC)
	a = m.M
	if iD == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ew = Fn278(m, bP)
	a = m.M
	if ew == 0 {
		goto au
	}
	S = ew
	goto ay
q:
	if ar != 0 {
		as = ar
		goto p
	}
	j = 0
	k = ey
	l = d
	goto b
cf:
	iR = m.Env.PyLong_FromLong(m, aq<<8)
	a = m.M
	ar = iR
	goto q
K:
	iQ = m.Env.PyNumber_Lshift(m, w, eC)
	a = m.M
	ar = iQ
	goto q
aC:
	if 72057594037927935 < uint64(co+36028797018963968) {
		goto K
	}
	iP = m.Env.PyLong_FromLongLong(m, co<<8)
	a = m.M
	ar = iP
	goto q
cg:
	if uint32(aq) < 8388608 {
		goto cf
	}
	co = base.I64_extend_i32_u(aq)
	goto aC
b0:
	iM = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[0])))
	eH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eH {
		as = bR
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eH + 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[0])))
	as = iO
	goto p
b1:
	eE = bQ & 2
	eF = int32(uint32(bQ) >> 3)
	if eF == 1 {
		goto ch
	}
	if eF != 2 {
		goto ci
	}
	kQ = int64(*(*uint32)(unsafe.Add(a, uint32(w)+16)))
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(w)+12)))
	gD = kQ<<30 | kR
	if eE != 0 {
		goto cj
	}
	gE = gD
ck:
	co = gE
	goto aC
ch:
	eG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if eE != 0 {
		goto cl
	}
	aq = eG
cm:
	if 0 <= aq {
		goto cg
	}
	goto K
ci:
	iI = m.G27
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+48))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+44))
	iL = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, w, eC)
	a = m.M
	ar = iL
	goto q
cj:
	gE = 0 - gD
	goto ck
cl:
	aq = 0 - eG
	goto cm
b2:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto aD
	}
	iU = m.G20
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eM, iV)
	a = m.M
	if iW != 0 {
		goto cn
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eN
	h = l0
	n = l1
	i = b
	f = eN
	o = 964
	g = d
	goto a
aD:
	bU = Fn278(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	if bU != 0 {
		e = bU
		goto b4
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 964
	g = d
	goto a
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
r:
	q = int32(uint32(a9^-1) >> 31)
	goto c
M:
	if ax != 0 {
		goto co
	}
	q = 1
	goto c
l:
	q = 0
	goto c
N:
	j = 0
	k = 964
	l = d
	goto b
cp:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = jv - jw
	goto M
d:
	e7 = 0
	if e7 <= H {
		q = H
		goto c
	}
	j = e7
	k = 964
	l = d
	goto b
g:
	A = m.Env.PyObject_RichCompare(m, p, e, int32(5))
	a = m.M
	if A == 0 {
		goto N
	}
	jq = m.G26
	if A == jq {
		goto aE
	}
	jr = m.G14
	if A == jr {
		goto aE
	}
	js = m.G5
	if A != js {
		goto cq
	}
aE:
	jt = m.G26
	a8 = base.B2i32(A == jt)
cr:
	e5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e5 {
		H = a8
		goto d
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e6
	if e6 != 0 {
		H = a8
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = a8
	goto d
b5:
	i1 = m.G27
	if au != i1 {
		goto cs
	}
	a6 = 1
	if p == e {
		q = a6
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i2 = m.G27
	if eP != i2 {
		goto ct
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if av != bV {
		goto cu
	}
	aw = int32(uint32(av) >> 3)
cv:
	if aw == 0 {
		q = a6
		goto c
	}
	if aw == 1 {
		goto cp
	}
	eV = aw<<2 + 8
	bX = p + eV
	bY = aw
	bZ = e + eV
cw:
	i3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = i3 - i4
	if uint32(bY) < 2 {
		ax = b0
		goto M
	}
	eW = -4
	if b0 == 0 {
		bX = bX + eW
		bY = bY + -1
		bZ = bZ + eW
		goto cw
	}
	ax = b0
	goto M
b6:
	iZ = m.G27
	if eO != iZ {
		goto g
	}
	i0 = Fn517(m, p, e)
	a = m.M
	H = i0
	goto d
cs:
	jc = m.G33
	if au != jc {
		goto cx
	}
	if p != e {
		goto cy
	}
	q = 1
	goto c
ct:
	i5 = m.G25
	if eP != i5 {
		goto g
	}
	aa = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(b1) {
		goto cz
	}
	eX = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if base.F64_le(aa, base.F64_convert_i32_s(i6*(eX-b1&3))) != 0 {
		q = eX
		goto c
	}
	goto l
cu:
	eQ = 3
	bW = av & eQ
	eR = bV & eQ
	if !(uint32(bW) <= uint32(eR)) {
		a9 = -1
		goto r
	}
	if !(uint32(eR) <= uint32(bW)) {
		a9 = 1
		goto r
	}
	eS = 3
	eT = int32(uint32(av) >> (uint(eS) % 32))
	eU = (eT - int32(uint32(bV)>>(uint(eS)%32))) * (1 - bW)
	if eU != 0 {
		a9 = eU
		goto r
	}
	aw = eT
	goto cv
cz:
	if uint64(base.I64_reinterpret_f64(aa)<<1) < 18437736874454810624 {
		goto cA
	}
	if base.F64_le(aa, float64(0)) == 0 {
		goto l
	}
	q = a6
	goto c
cA:
	eY = b1 & 3
	if base.F64_ge(aa, float64(0)) == 0 {
		goto cB
	}
	eZ = 1
	if uint32(eZ) < uint32(eY) {
		goto l
	}
	if base.F64_lt(aa, float64(1.073741824e+09)) != 0 {
		q = eZ
		goto c
	}
cC:
	z = m.Env.PyObject_RichCompare(m, p, e, int32(5))
	a = m.M
	if z == 0 {
		goto N
	}
	i7 = m.G26
	if z == i7 {
		goto aF
	}
	i8 = m.G14
	if z == i8 {
		goto aF
	}
	i9 = m.G5
	if z != i9 {
		goto cD
	}
aF:
	ja = m.G26
	a7 = base.B2i32(z == ja)
cE:
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e0 {
		H = a7
		goto d
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e1
	if e1 != 0 {
		H = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	H = a7
	goto d
cB:
	if eY == 0 {
		q = a6
		goto c
	}
	if base.F64_gt(aa, float64(-1.073741824e+09)) != 0 {
		goto l
	}
	goto cC
cD:
	jb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a7 = jb
	goto cE
cx:
	jg = m.G42
	if au != jg {
		goto cF
	}
	if p != e {
		goto cG
	}
	q = 1
	goto c
cy:
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	je = m.G33
	if jd != je {
		goto g
	}
	e2 = m.Env.PyUnicode_Compare(m, p, e)
	a = m.M
	if e2 != -1 {
		goto cH
	}
	jf = m.Env.PyErr_Occurred(m)
	a = m.M
	if jf != 0 {
		goto N
	}
cH:
	q = int32(uint32(e2^-1) >> 31)
	goto c
cF:
	jl = m.G38
	if au != jl {
		goto g
	}
	if p != e {
		goto cI
	}
	q = 1
	goto c
cG:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jh = m.G42
	if e3 == jh {
		ji = Fn518(m, p, e)
		a = m.M
		q = ji
		goto c
	}
	jj = m.G38
	if e3 != jj {
		goto g
	}
	jk = Fn519(m, p, e)
	a = m.M
	q = jk
	goto c
cI:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jm = m.G38
	if e4 == jm {
		jn = Fn520(m, p, e)
		a = m.M
		q = jn
		goto c
	}
	jo = m.G42
	if e4 != jo {
		goto g
	}
	jp = Fn521(m, p, e)
	a = m.M
	q = jp
	goto c
cq:
	ju = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	a8 = ju
	goto cr
co:
	if av&2 != 0 {
		goto cJ
	}
	e8 = ax
cK:
	a9 = e8
	goto r
cJ:
	e8 = 0 - ax
	goto cK
b7:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto aG
	}
	jz = m.G20
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, fd, jA)
	a = m.M
	if jB != 0 {
		goto cL
	}
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fe
	h = l0
	n = l1
	i = b
	f = fe
	o = 965
	g = d
	goto a
aG:
	b3 = Fn278(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if b3 != 0 {
		s = b3
		goto b9
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 965
	g = d
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	if 1073741823 < b5 {
		I = ba
		goto L
	}
	fl = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fl
	if fl != 0 {
		I = ba
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = ba
	goto L
s:
	if az != 0 {
		goto cM
	}
	j = 0
	k = 965
	l = d
	goto b
ca:
	jJ = m.G25
	if ff != jJ {
		goto cN
	}
	gH = *(*float64)(unsafe.Add(a, uint32(s)+8))
	jK = m.Env.PyFloat_FromDouble(m, base.F64_add(gH, gH))
	a = m.M
	az = jK
	goto s
cb:
	if b4&-8 != 8 {
		goto cO
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b4&2 != 0 {
		goto cP
	}
	fk = fj
cQ:
	jE = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fk)<<1)
	a = m.M
	az = jE
	goto s
cc:
	fi = fh + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	b5 = fi
	ba = s
	goto aH
cO:
	jF = m.G27
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+48))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	jI = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, fg, s)
	a = m.M
	az = jI
	goto s
cP:
	fk = 0 - fj
	goto cQ
cN:
	jL = m.Env.PyNumber_Multiply(m, fg, s)
	a = m.M
	az = jL
	goto s
cM:
	jM = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = jM
	ba = az
	goto aH
cd:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jO
	fq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fq {
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fr
	if fr != 0 {
		goto f
	}
	fs = b6
	goto av
bL:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto aJ
	}
	jR = m.G20
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fv, jS)
	a = m.M
	if jT != 0 {
		goto cR
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fw
	h = l0
	n = l1
	i = b
	f = fw
	o = 969
	g = d
	goto a
aJ:
	b8 = Fn278(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b8
	if b8 != 0 {
		aB = b8
		goto bN
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 969
	g = d
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bO:
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aK:
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fx == 0 {
		goto cS
	}
	jV = m.G27
	jW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[3])))
	if bc != jV {
		goto cT
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b9&1 == 0 {
		goto cU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		cg = W
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fA + 1
	cg = W
aL:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg
	f9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < f9 {
		goto aM
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ga
	if ga != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aM:
	U = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if U != 0 {
		goto cV
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 971
	g = d
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	if T != 0 {
		cg = T
		goto aL
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 970
	g = d
	goto a
aN:
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kg = m.G5
	if t == kg {
		goto cW
	}
	kh = m.G5
	if u == kh {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(fJ) {
		goto cX
	}
	fK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(fK) {
		goto aO
	}
	ki = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fL = ki * (1 - fK&3)
	if fL != 0 {
		goto cY
	}
	fM = *(*int32)(unsafe.Add(a, uint32(t)))
	if fM <= 1073741823 {
		goto cZ
	}
	B = t
e:
	if B != 0 {
		goto c0
	}
	j = bb
	k = 973
	l = d
	goto b
c1:
	fH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if fB != 0 {
		goto c2
	}
	fI = fH
c3:
	kf = m.Env.PyLong_FromLong(m, fI+1)
	a = m.M
	T = kf
	goto m
cS:
	j5 = m.G27
	j6 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	if bc != j5 {
		goto c4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ca&1 == 0 {
		goto c5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fE + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	u = r
	goto aN
cT:
	j2 = m.G25
	if bc != j2 {
		goto c7
	}
	kY = *(*float64)(unsafe.Add(a, uint32(r)+8))
	j3 = m.Env.PyFloat_FromDouble(m, base.F64_add(kY, float64(1)))
	a = m.M
	T = j3
	goto m
cU:
	fB = b9 & 2
	fC = int32(uint32(b9) >> 3)
	if fC == 1 {
		goto c1
	}
	if fC != 2 {
		goto c8
	}
	kS = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	kT = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	gF = kS<<30 | kT
	if fB != 0 {
		goto c9
	}
	gG = gF
da:
	jX = m.Env.PyLong_FromLongLong(m, gG+1)
	a = m.M
	T = jX
	goto m
c8:
	jY = m.G27
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+48))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, r, W)
	a = m.M
	T = j1
	goto m
c9:
	gG = 0 - gF
	goto da
c7:
	j4 = m.Env.PyNumber_InPlaceAdd(m, r, W)
	a = m.M
	T = j4
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	if X != 0 {
		u = X
		goto aN
	}
	h = l0
	n = l1
	i = b
	f = 0
	o = 973
	g = d
	goto a
db:
	kb = m.G27
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	ke = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, r, fD)
	a = m.M
	X = ke
	goto t
c4:
	j8 = m.G25
	if bc != j8 {
		goto dc
	}
	gI = *(*float64)(unsafe.Add(a, uint32(r)+8))
	j9 = m.Env.PyFloat_FromDouble(m, base.F64_add(gI, gI))
	a = m.M
	X = j9
	goto t
c5:
	if ca&-8 != 8 {
		goto db
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ca&2 != 0 {
		goto dd
	}
	fG = fF
de:
	j7 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fG)<<1)
	a = m.M
	X = j7
	goto t
dd:
	fG = 0 - fF
	goto de
dc:
	ka = m.Env.PyNumber_Multiply(m, r, fD)
	a = m.M
	X = ka
	goto t
c2:
	fI = 0 - fH
	goto c3
cW:
	kB = m.G5
	kC = m.Env.PyNumber_Subtract(m, kB, u)
	a = m.M
	B = kC
	goto e
O:
	ko = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ko)+48))
	if fQ == 0 {
		goto u
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR == 0 {
		goto u
	}
	kp = m.G39
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	if kp != fS {
		B = fS
		goto e
	}
	kq = m.G39
	fT = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < fT {
		goto u
	}
	kr = m.G39
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = fU
	if fU != 0 {
		goto u
	}
	ks = m.G39
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 45
	kt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ku
	kx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	ky = m.G16
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_Format(m, kz, kx+107203, b)
	a = m.M
	j = bb
	k = 973
	l = d
	goto b
aO:
	km = m.G27
	fO = *(*int32)(unsafe.Add(a, uint32(km)+48))
	if fO == 0 {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if fP == 0 {
		goto O
	}
	kn = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	B = kn
	goto e
cX:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if kl&1 == 0 {
		goto aO
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)))
	if fN <= 1073741823 {
		goto df
	}
	B = t
	goto e
cY:
	kj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kk = m.Env.PyLong_FromSsize_t(m, kj*(1-fJ&3)-fL)
	a = m.M
	B = kk
	goto e
cZ:
	*(*int32)(unsafe.Add(a, uint32(t))) = fM + 1
	B = t
	goto e
df:
	*(*int32)(unsafe.Add(a, uint32(t))) = fN + 1
	B = t
	goto e
c0:
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb
	if bd == cb {
		goto P
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fX {
		goto P
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fY
	if fY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	Y = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if Y == 0 {
		gn = cb
		gp = d
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fZ {
		f0 = cc
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fZ + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f0 = kD
dg:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = f0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f1 {
		f2 = cd
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = f1 + 1
	kE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	f2 = kE
dh:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = f2
	ce = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f3 {
		f4 = ce
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f3 + 1
	kF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f4 = kF
di:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = f4
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f5 {
		f6 = cf
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f5 + 1
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = kG
dj:
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if be == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bj = b
	bk = Y
	goto v
cV:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gb {
		gc = ci
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gb + 1
	kH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gc = kH
dk:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = gc
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gd {
		ge = cj
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gd + 1
	kI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ge = kI
dl:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = ge
	ck = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gf = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gf {
		gg = ck
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gf + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gg = kJ
dm:
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = gg
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gh {
		gi = cl
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gh + 1
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gi = kK
dn:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bf == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gj {
		goto R
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = b
	bk = U
	goto v
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	gl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gl {
		goto aQ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gm
	if gm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aU
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, gy, gz, gA, gB, b3, b4, gC, gD, b5, b6, gE, gF, b7, b8 int64
	var gG, b, bl, gH, bm, bn, b9, bo, ca, bp, cb, bq, cc, gI, gJ, cd int32
	var gK, ce, gL, cf, au, gM, br, gN, bs, gO, aV, cg, bt, bu, ch, bv int32
	var ci, bw, cj, gP, ck, gQ, cl, av, gR, cm, cn, gS, gT, gU, L, gV int32
	var co, gW, f, c, gX, cp, gY, gZ, x, h, g0, cq, g1, cr, g2, g3 int32
	var N, cs, bx, ct, cu, cv, cw, g4, g5, g6, g7, e, cx, cy, cz, cA int32
	var aw, g8, cB, g9, ha, by, cC, hb, bz, cD, bA, O, hc, hd, he, hf int32
	var hg, aW, cE, cF, hh, cG, hi, aX, bB, cH, cI, cJ, cK, cL, ax, cM int32
	var bC, bD, bE, hj, hk, bF, cN, hl, bG, cO, hm, bH, cP, bI, P, hn int32
	var ho, hp, hq, hr, aY, cQ, cR, hs, ht, hu, hv, hw, cS, hx, cT, bJ int32
	var hy, hz, hA, cU, cV, hB, hC, hD, hE, cW, hF, hG, hH, hI, Q, hJ int32
	var hK, hL, hM, hN, aZ, cX, cY, bK, bL, aa, cZ, hO, hP, bM, g, c0 int32
	var c1, hQ, bN, c2, hR, hS, d, hT, bO, c3, hU, hV, c4, hW, hX, c5 int32
	var hY, c6, hZ, h0, t, c7, h1, h2, al, bP, c8, c9, da, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, db, dc, ib, am, ab, dd, de, ic, df, id, dg int32
	var ie, ig, dh, di, dj, dk, ih, ii, ij, dl, an, ik, dm, il, dn, im int32
	var in, F, io, do, ip, dp, iq, ir, ak, a0, bQ, dq, dr, ds, ao, dt int32
	var du, dv, dw, dx, is, a1, it, a2, iu, iv, y, iw, dy, ix, dz, iy int32
	var iz, R, dA, dB, dC, dD, iA, iB, iC, iD, z, dE, dF, dG, dH, dI int32
	var a3, dJ, iE, iF, iG, iH, A, iI, dK, iJ, dL, iK, iL, S, dM, dN int32
	var dO, dP, dQ, iM, iN, iO, iP, ac, dR, dS, dT, dU, dV, dW, dX, iQ int32
	var dY, iR, dZ, iS, iT, u, d0, iU, iV, ap, bR, d1, d2, d3, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, d4, d5, i4, d6, i5, d7, i6, i7, B, i8 int32
	var d8, i9, d9, ja, jb, T, ea, eb, ec, ed, ee, jc, jd, je, jf, i int32
	var ef, eg, eh, ei, ej, jg, ek, jh, ji, jj, jk, ay, bS, el, em, jl int32
	var en, jm, jn, jo, jp, jq, eo, jr, ep, js, az, eq, jt, er, es, et int32
	var ju, a4, eu, ev, ew, ex, jv, jw, U, ey, ez, eA, a5, eB, jx, jy int32
	var jz, eC, jA, eD, jB, jC, C, jD, eE, jE, eF, jF, jG, V, eG, eH int32
	var eI, eJ, eK, jH, jI, jJ, jK, j, eL, eM, eN, eO, eP, jL, eQ, jM int32
	var jN, jO, jP, aA, bT, eR, eS, jQ, eT, jR, jS, jT, jU, jV, eU, jW int32
	var eV, jX, aB, eW, jY, eX, aC, eY, eZ, jZ, e0, j0, e1, j1, j2, D int32
	var j3, e2, j4, e3, j5, j6, W, e4, e5, e6, e7, e8, j7, j8, j9, ka int32
	var E, e9, fa, fb, fc, fd, a6, fe, kb, kc, ff, fg, fh, fi, fj, fk int32
	var aq, ad, fl, fm, kd, fn, ke, fo, kf, kg, fp, fq, fr, fs, ft, kh int32
	var bU, ki, aD, fu, fv, kj, kk, kl, fw, X, km, fx, kn, fy, ko, kp int32
	var Y, fz, fA, kq, kr, bV, bW, fB, fC, fD, fE, aE, ar, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, ae, ks, fQ, kt, fR, ku, kv, v int32
	var fS, kw, kx, as, bX, fT, fU, fV, ky, kz, kA, kB, kC, kD, kE, kF int32
	var fW, fX, kG, at, af, fY, fZ, kH, f0, kI, f1, kJ, kK, f2, f3, f4 int32
	var f5, f6, bY, bZ, b0, ag, ah, ai, aj, a7, a8, a9, ba, bb, f7, f8 int32
	var aF, aG, aH, aI, p, q, r, s, f9, ga, aJ, aK, aL, aM, aN, G int32
	var H, I, J, K, gb, gc, k, l, n, o, gd, aO, aP, aQ, ge, gf int32
	var w, Z, bc, gg, gh, bd, gi, gj, be, gk, gl, bf, gm, gn, b1, bg int32
	var kL, kM, kN, bh, gp, gq, bi, gr, gs, bj, gt, gu, bk, gv, gw, gx int32
	var aR, aS int32
	var kO, kP, aT, aU, kQ, kR, kS float64
	_, _, _ = gR, gU, kN
	b2 = 0
	gG = m.G0
	b = gG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	bl = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gy = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gz
	if l3 == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto y
	}
	if bm == 0 {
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
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 77135
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 29060
	gR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aZ
	}
	cm = av + 7696
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 3 {
		goto a1
	}
	cn = 4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, av+106803, b)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bi == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj == 0 {
		goto A
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gt {
		goto A
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gu
	if gu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bk == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	gx = m.G1
	Fn1193(m, gx+77104, 426, gx+2429)
	a = m.M
	aR = b
	aS = 0
q:
	m.G0 = aR + 112
	return aS
y:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bh == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto p
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg + 77135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bg + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg + 29060
	kL = m.G16
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, bg+106803, b+32)
	a = m.M
	goto y
h:
	gV = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[15])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cp == 0 {
		goto a3
	}
	gY = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	x = gY
a4:
	h = 0
	if x != 0 {
		goto a5
	}
	k = b
	l = 0
	n = 439
	o = h
b:
	gd = m.G1
	Fn1193(m, gd+77104, n, gd+2429)
	a = m.M
	aO = k
	aP = l
	aQ = o
a6:
	if aP == 0 {
		w = aO
		Z = aQ
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ge {
		w = aO
		Z = aQ
		goto k
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gf
	if gf != 0 {
		w = aO
		Z = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	w = aO
	Z = aQ
k:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if bc == 0 {
		goto D
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gg {
		goto D
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gh
	if gh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if bd == 0 {
		goto E
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gi {
		goto E
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gj
	if gj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if be == 0 {
		goto F
	}
	gk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gk {
		goto F
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gl
	if gl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if bf == 0 {
		aR = w
		aS = Z
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gm {
		aR = w
		aS = Z
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gn
	if gn != 0 {
		aR = w
		aS = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aR = w
	aS = Z
	goto q
N:
	switch l2 + -3 {
	case 0:
		bt = 0
		goto S
	case 1:
		goto a7
	default:
		goto aY
	}
O:
	gI = m.G1
	gJ = Fn1234(m, l3, l1+l2<<2, b+64, b+96, l2, bm, gI+77135)
	a = m.M
	if gJ < 0 {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd != 0 {
		au = cd
		goto a8
	}
	gK = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ce {
		goto a9
	}
	gL = m.G26
	*(*int32)(unsafe.Add(a, uint32(gL))) = ce + 1
a9:
	cf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cf
	au = cf
a8:
	if 2 < uint32(l2) {
		L = au
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gM != 0 {
		goto ba
	}
	b1 = l2
	goto C
P:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto O
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	goto P
R:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ca + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	goto Q
aX:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b9 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b9 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	goto R
ba:
	br = l2 + 1
	if br == 3 {
		L = au
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b+96+br<<2)))
	if gN == 0 {
		b1 = br
		goto C
	}
	bs = l2 + 2
	if bs == 3 {
		L = au
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b+96+bs<<2)))
	if gO == 0 {
		b1 = bs
		goto C
	}
	L = au
	goto h
S:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ch {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ch + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ci {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ci + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cj + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bt != 0 {
		L = bt
		goto h
	}
	gP = m.G26
	ck = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < ck {
		goto bi
	}
	gQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ck + 1
bi:
	cl = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	L = cl
	goto h
a7:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	bt = aV
	goto S
aZ:
	cm = av + 8377
	goto a0
a1:
	cn = 3
	goto a2
a3:
	gZ = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	x = gZ
	goto a4
a5:
	g0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[16])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cr == 0 {
		goto bk
	}
	g2 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	N = g2
bl:
	cs = 439
	bx = 0
	if N == bx {
		bY = x
		bZ = bx
		b0 = cs
		goto G
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+56))
	if cv == 0 {
		goto T
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto T
	}
	g4 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, x, N)
	a = m.M
	e = g4
U:
	if e == 0 {
		ag = x
		ah = N
		ai = bx
		aj = cs
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g8 = m.G25
	if aw != g8 {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g9 = m.G25
	if cB != g9 {
		goto bn
	}
	kO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kP = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_eq(kO, kP) != 0 {
		goto d
	}
	g = 1
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if g == 0 {
		goto bo
	}
	hQ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[17])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		w = b
		Z = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[17])))
	w = b
	Z = hS
	goto k
bk:
	g3 = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	N = g3
	goto bl
f:
	gb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gb {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gc
	if gc != 0 {
		k = H
		l = I
		n = J
		o = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = H
	l = I
	n = J
	o = K
	goto b
r:
	if aJ == 0 {
		k = aK
		l = aL
		n = aM
		o = aN
		goto b
	}
	G = aJ
	H = aK
	I = aL
	J = aM
	K = aN
	goto f
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		aJ = p
		aK = b
		aL = r
		aM = s
		aN = h
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aJ = p
	aK = b
	aL = r
	aM = s
	aN = h
	goto r
s:
	if aG == 0 {
		aJ = aF
		aK = b
		aL = aH
		aM = aI
		aN = h
		goto r
	}
	p = aF
	q = aG
	r = aH
	s = aI
	goto c
Y:
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		aF = a8
		aG = a9
		aH = ba
		aI = bb
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aF = a8
	aG = a9
	aH = ba
	aI = bb
	goto s
e:
	a7 = ag
	a8 = 0
	a9 = ah
	ba = ai
	bb = aj
	goto Y
G:
	ag = bY
	ah = 0
	ai = bZ
	aj = b0
	goto e
T:
	if cu == 0 {
		goto bp
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if g5 != 0 {
		g6 = Fn1275(m, x, N)
		a = m.M
		e = g6
		goto U
	}
bp:
	g7 = Fn1276(m, x, N)
	a = m.M
	e = g7
	goto U
H:
	G = e
	H = b
	I = 0
	J = 439
	K = h
	goto f
I:
	g = base.B2i32(bM != 0)
	goto a
d:
	g = 0
	goto a
bq:
	hO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = hO - hP
	goto I
g:
	cZ = 0
	if cZ <= aa {
		g = aa
		goto a
	}
	G = e
	H = b
	I = cZ
	J = 439
	K = h
	goto f
J:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aa = bL
	goto g
i:
	Q = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if Q == 0 {
		goto H
	}
	hJ = m.G26
	if Q == hJ {
		goto Z
	}
	hK = m.G14
	if Q == hK {
		goto Z
	}
	hL = m.G5
	if Q != hL {
		goto br
	}
Z:
	hM = m.G26
	aZ = base.B2i32(Q == hM)
bs:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		aa = aZ
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		aa = aZ
		goto g
	}
	bK = Q
	bL = aZ
	goto J
bm:
	hh = m.G27
	if aw != hh {
		goto bt
	}
	if e == f {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G27
	if cG != hi {
		goto bu
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX != bB {
		goto bv
	}
	ax = int32(uint32(aX) >> 3)
bw:
	if ax != 0 {
		goto bx
	}
	g = 0
	goto a
bn:
	ha = m.G27
	if cB != ha {
		goto i
	}
	aT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(by) {
		goto by
	}
	cC = 1
	hb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(aT, base.F64_convert_i32_s(hb*(cC-by&3))) != 0 {
		goto d
	}
	g = cC
	goto a
by:
	bz = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aT)<<1) {
		g = bz
		goto a
	}
	cD = by & 3
	if base.F64_ge(aT, float64(0)) == 0 {
		goto bz
	}
	bA = 1
	if uint32(bA) < uint32(cD) {
		g = bA
		goto a
	}
	if base.F64_lt(aT, float64(1.073741824e+09)) != 0 {
		g = bA
		goto a
	}
bA:
	O = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if O == 0 {
		goto H
	}
	hc = m.G26
	if O == hc {
		goto aa
	}
	hd = m.G14
	if O == hd {
		goto aa
	}
	he = m.G5
	if O != he {
		goto bB
	}
aa:
	hf = m.G26
	aW = base.B2i32(O == hf)
bC:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		aa = aW
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF == 0 {
		bK = O
		bL = aW
		goto J
	}
	aa = aW
	goto g
bz:
	if cD == 0 {
		g = bz
		goto a
	}
	if base.F64_gt(aT, float64(-1.073741824e+09)) != 0 {
		g = bz
		goto a
	}
	goto bA
bB:
	hg = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	aW = hg
	goto bC
bt:
	hs = m.G33
	if aw != hs {
		goto bD
	}
	if e == f {
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hu = m.G33
	if ht != hu {
		goto i
	}
	hv = m.Env.PyUnicode_Equal(m, e, f)
	a = m.M
	g = base.B2i32(hv == 0)
	goto a
bu:
	hl = m.G25
	if cG != hl {
		goto i
	}
	aU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bG) {
		goto bE
	}
	cO = 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(aU, base.F64_convert_i32_s(hm*(cO-bG&3))) != 0 {
		goto d
	}
	g = cO
	goto a
bv:
	cH = 3
	cI = aX & cH
	if cI != bB&cH {
		g = 1
		goto a
	}
	cJ = 1
	cK = 3
	cL = int32(uint32(aX) >> (uint(cK) % 32))
	if base.B2i32(cL-int32(uint32(bB)>>(uint(cK)%32)) != 0)&base.B2i32(cI != cJ) != 0 {
		g = cJ
		goto a
	}
	ax = cL
	goto bw
bx:
	if ax == 1 {
		goto bq
	}
	cM = ax<<2 + 8
	bC = ax
	bD = e + cM
	bE = f + cM
bF:
	hj = *(*int32)(unsafe.Add(a, uint32(bD)))
	hk = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = hj - hk
	if uint32(bC) < 2 {
		bM = bF
		goto I
	}
	cN = -4
	if bF == 0 {
		bC = bC + -1
		bD = bD + cN
		bE = bE + cN
		goto bF
	}
	bM = bF
	goto I
bE:
	bH = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aU)<<1) {
		g = bH
		goto a
	}
	cP = bG & 3
	if base.F64_ge(aU, float64(0)) == 0 {
		goto bG
	}
	bI = 1
	if uint32(bI) < uint32(cP) {
		g = bI
		goto a
	}
	if base.F64_lt(aU, float64(1.073741824e+09)) != 0 {
		g = bI
		goto a
	}
bH:
	P = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if P == 0 {
		goto H
	}
	hn = m.G26
	if P == hn {
		goto ab
	}
	ho = m.G14
	if P == ho {
		goto ab
	}
	hp = m.G5
	if P != hp {
		goto bI
	}
ab:
	hq = m.G26
	aY = base.B2i32(P == hq)
bJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		aa = aY
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR == 0 {
		bK = P
		bL = aY
		goto J
	}
	aa = aY
	goto g
bG:
	if cP == 0 {
		g = bH
		goto a
	}
	if base.F64_gt(aU, float64(-1.073741824e+09)) != 0 {
		g = bH
		goto a
	}
	goto bH
bI:
	hr = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	aY = hr
	goto bJ
bD:
	hw = m.G42
	if aw != hw {
		goto bK
	}
	if e == f {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hx = m.G42
	if cS != hx {
		goto bL
	}
	cT = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bJ != hy {
		g = cT
		goto a
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hz != hA {
		g = cT
		goto a
	}
	cU = 1
	if bJ == cU {
		goto d
	}
	cV = 16
	hB = m.Env.Memcmp(m, e+cV, f+cV, bJ)
	a = m.M
	if hB != 0 {
		g = cU
		goto a
	}
	goto d
bK:
	hE = m.G38
	if aw != hE {
		goto i
	}
	if e == f {
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G38
	if cW != hF {
		goto bM
	}
	hG = Fn1298(m, e, f)
	a = m.M
	g = hG
	goto a
bL:
	hC = m.G38
	if cS != hC {
		goto i
	}
	hD = Fn1297(m, e, f)
	a = m.M
	g = hD
	goto a
bM:
	hH = m.G42
	if cW != hH {
		goto i
	}
	hI = Fn1299(m, e, f)
	a = m.M
	g = hI
	goto a
br:
	hN = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	aZ = hN
	goto bs
bo:
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		k = b
		l = 0
		n = 442
		o = h
		goto b
	}
	hT = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[17])))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		c4 = bO
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[17])))
	c4 = hV
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c4
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[16])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bO
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	t = hZ
bP:
	if t != 0 {
		goto bQ
	}
	k = b
	l = d
	n = 444
	o = h
	goto b
bO:
	h0 = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	t = h0
	goto bP
bQ:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G27
	h2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[18])))
	if c7 != h1 {
		goto bR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bP&1 == 0 {
		goto bS
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		ab = al
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c8 + 1
	ab = al
ac:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	ic = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[16])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dg == 0 {
		goto bT
	}
	ie = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, ab)
	a = m.M
	dh = ie
bU:
	di = 0
	if di <= dh {
		goto bV
	}
	p = di
	q = ab
	r = d
	s = 444
	goto c
l:
	if am != 0 {
		ab = am
		goto ac
	}
	G = t
	H = b
	I = d
	J = 444
	K = h
	goto f
bW:
	db = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c9 != 0 {
		goto bX
	}
	dc = db
bY:
	ib = m.Env.PyLong_FromLong(m, dc+1)
	a = m.M
	am = ib
	goto l
bR:
	h8 = m.G25
	if c7 != h8 {
		goto bZ
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(t)+8))
	h9 = m.Env.PyFloat_FromDouble(m, base.F64_add(kQ, float64(1)))
	a = m.M
	am = h9
	goto l
bS:
	c9 = bP & 2
	da = int32(uint32(bP) >> 3)
	if da == 1 {
		goto bW
	}
	if da != 2 {
		goto b0
	}
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	b3 = gA<<30 | gB
	if c9 != 0 {
		goto b1
	}
	b4 = b3
b2:
	h3 = m.Env.PyLong_FromLongLong(m, b4+1)
	a = m.M
	am = h3
	goto l
b0:
	h4 = m.G27
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+48))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	am = h7
	goto l
b1:
	b4 = 0 - b3
	goto b2
bZ:
	ia = m.Env.PyNumber_InPlaceAdd(m, t, al)
	a = m.M
	am = ia
	goto l
bX:
	dc = 0 - db
	goto bY
bT:
	ig = m.Env.PyObject_SetAttr(m, c, df, ab)
	a = m.M
	dh = ig
	goto bU
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	ih = m.G5
	ii = m.G14
	ij = m.G26
	dl = base.B2i32(L == ij)
	an = 0
m:
	ik = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[16])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dn == 0 {
		goto b3
	}
	im = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	F = im
b4:
	if F != 0 {
		goto b5
	}
	k = b
	l = d
	n = 445
	o = h
	goto b
b3:
	in = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	F = in
	goto b4
b5:
	io = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[15])))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dp == 0 {
		goto b6
	}
	iq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	ak = iq
b7:
	a0 = 445
	bQ = 0
	if ak == bQ {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dq = m.Env.PyObject_Size(m, ak)
	a = m.M
	if dq != -1 {
		goto b8
	}
	p = ak
	q = F
	r = d
	s = a0
	goto c
b6:
	ir = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	ak = ir
	goto b7
b8:
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	ao = m.Env.PyLong_FromSsize_t(m, dq)
	a = m.M
	if ao == 0 {
		p = bQ
		q = F
		r = d
		s = a0
		goto c
	}
	dt = Fn1263(m, F, ao)
	a = m.M
	if !(0 <= dt) {
		p = ao
		q = F
		r = d
		s = a0
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto ag
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	if dt == 0 {
		goto t
	}
	is = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[15])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if an == 0 {
		goto b9
	}
	if a2 == 0 {
		goto ca
	}
	iu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	y = iu
cb:
	if y != 0 {
		goto cc
	}
	k = b
	l = d
	n = 447
	o = h
	goto b
ai:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	an = f6
	goto m
j:
	ks = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[16])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fR == 0 {
		goto cd
	}
	ku = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	v = ku
ce:
	if v != 0 {
		goto cf
	}
	k = b
	l = d
	n = 459
	o = h
	goto b
aj:
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
	ae = 0
	goto j
ak:
	fM = 0
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		ae = fM
		goto j
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fO
	if fO != 0 {
		ae = fM
		goto j
	}
	fP = z
	goto aj
t:
	ft = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[19])))
	bU = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[20])))
	ki = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kh, bU, ki)
	a = m.M
	if aD == 0 {
		goto cg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		X = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	X = aD
al:
	km = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[21])))
	kn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fy == 0 {
		goto ch
	}
	ko = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, X, fx)
	a = m.M
	Y = ko
ci:
	if Y != 0 {
		goto cj
	}
	p = 0
	q = X
	r = d
	s = 461
	goto c
b9:
	if a2 == 0 {
		goto ck
	}
	iG = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	A = iG
cl:
	if A != 0 {
		goto cm
	}
	k = b
	l = d
	n = 449
	o = h
	goto b
ca:
	iv = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	y = iv
	goto cb
cc:
	iw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[16])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dz == 0 {
		goto cn
	}
	iy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	R = iy
co:
	if R != 0 {
		goto cp
	}
	G = y
	H = b
	I = d
	J = 447
	K = h
	goto f
cn:
	iz = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	R = iz
	goto co
cp:
	dA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto am
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto am
	}
	iA = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, y, R)
	a = m.M
	z = iA
an:
	if z != 0 {
		goto cq
	}
	p = y
	q = R
	r = d
	s = 447
	goto c
am:
	if dB == 0 {
		goto cr
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if iB != 0 {
		iC = Fn1275(m, y, R)
		a = m.M
		z = iC
		goto an
	}
cr:
	iD = Fn1276(m, y, R)
	a = m.M
	z = iD
	goto an
cq:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ap
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI <= a3 {
		goto aq
	}
	if a3 <= dI>>1 {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iE+a3<<2))) = z
	goto ak
aq:
	iF = m.Env.PyList_Append(m, d, z)
	a = m.M
	if iF != -1 {
		goto ak
	}
	ag = z
	ah = 0
	ai = d
	aj = 447
	goto e
ck:
	iH = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	A = iH
	goto cl
cm:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[16])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto ct
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	S = iK
cu:
	dM = 449
	if S == 0 {
		bY = A
		bZ = d
		b0 = dM
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+52))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+56))
	if dP == 0 {
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if dQ == 0 {
		goto ar
	}
	iM = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	ac = iM
as:
	if ac == 0 {
		ag = A
		ah = S
		ai = d
		aj = dM
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	dV = m.Env.PySequence_Contains(m, gW, ac)
	a = m.M
	if 0 <= dV {
		goto cv
	}
	G = ac
	H = b
	I = d
	J = 449
	K = h
	goto f
ct:
	iL = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	S = iL
	goto cu
ar:
	if dO == 0 {
		goto cw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	if iN != 0 {
		iO = Fn1275(m, A, S)
		a = m.M
		ac = iO
		goto as
	}
cw:
	iP = Fn1276(m, A, S)
	a = m.M
	ac = iP
	goto as
cv:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	if dV != 1 {
		goto cx
	}
	iQ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[16])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dZ == 0 {
		goto cy
	}
	iS = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	u = iS
cz:
	if u != 0 {
		goto cA
	}
	k = b
	l = d
	n = 450
	o = h
	goto b
K:
	fl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fl {
		goto aw
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fm
	if fm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	kd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[16])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ke)+76))
	if fo == 0 {
		goto cB
	}
	kf = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, ad)
	a = m.M
	fp = kf
cC:
	fq = 0
	if fq <= fp {
		goto cD
	}
	p = fq
	q = ad
	r = d
	s = 450
	goto c
n:
	if aq != 0 {
		ad = aq
		goto K
	}
	G = u
	H = b
	I = d
	J = 450
	K = h
	goto f
ax:
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		an = 0
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	fk = 0
	if fj != 0 {
		an = fk
		goto m
	}
	f5 = U
	f6 = fk
	goto ai
ay:
	jz = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[15])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if eD == 0 {
		goto cE
	}
	jB = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	C = jB
cF:
	if C != 0 {
		goto cG
	}
	k = b
	l = d
	n = 455
	o = h
	goto b
u:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto az
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if a4 == 0 {
		goto ay
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
cH:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if U != 0 {
		goto cI
	}
	k = b
	l = d
	n = 453
	o = h
	goto b
cJ:
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if d2 != 0 {
		goto cK
	}
	et = es
cL:
	ju = m.Env.PyLong_FromLong(m, et+1)
	a = m.M
	aq = ju
	goto n
cx:
	if dl|(base.B2i32(L == ii)|base.B2i32(L == ih)) != 0 {
		d5 = dl
		goto aB
	}
	d4 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= d4 {
		d5 = d4
		goto aB
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cy:
	iT = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	u = iT
	goto cz
cA:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iU = m.G27
	iV = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[18])))
	if d0 != iU {
		goto cM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bR&1 == 0 {
		goto cN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		ad = ap
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d1 + 1
	ad = ap
	goto K
cM:
	i1 = m.G25
	if d0 != i1 {
		goto cO
	}
	kR = *(*float64)(unsafe.Add(a, uint32(u)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kR, float64(1)))
	a = m.M
	aq = i2
	goto n
cN:
	d2 = bR & 2
	d3 = int32(uint32(bR) >> 3)
	if d3 == 1 {
		goto cJ
	}
	if d3 != 2 {
		goto cP
	}
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	b5 = gC<<30 | gD
	if d2 != 0 {
		goto cQ
	}
	b6 = b5
cR:
	iW = m.Env.PyLong_FromLongLong(m, b6+1)
	a = m.M
	aq = iW
	goto n
cP:
	iX = m.G27
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, u, ap)
	a = m.M
	aq = i0
	goto n
cQ:
	b6 = 0 - b5
	goto cR
cO:
	i3 = m.Env.PyNumber_InPlaceAdd(m, u, ap)
	a = m.M
	aq = i3
	goto n
aB:
	if d5 == 0 {
		goto ay
	}
	i4 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[15])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if d7 == 0 {
		goto cS
	}
	i6 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	B = i6
cT:
	if B != 0 {
		goto cU
	}
	k = b
	l = d
	n = 452
	o = h
	goto b
cS:
	i7 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	B = i7
	goto cT
cU:
	i8 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[16])))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if d9 == 0 {
		goto cV
	}
	ja = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	T = ja
cW:
	ea = 452
	if T != 0 {
		goto cX
	}
	p = 0
	q = B
	r = d
	s = ea
	goto c
cV:
	jb = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	T = jb
	goto cW
cX:
	eb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto aC
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto aC
	}
	jc = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, B, T)
	a = m.M
	i = jc
aD:
	if i == 0 {
		p = T
		q = B
		r = d
		s = ea
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ej = 1
	jg = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[23])))
	if i == ek {
		a4 = ej
		goto u
	}
	jh = m.G5
	if i == jh {
		goto aG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = m.G33
	if ji != jj {
		goto cY
	}
	jk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jk != 1 {
		goto aG
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = ay & 32
	el = int32(uint32(ay)>>2) & 7
	if el == 1 {
		goto cZ
	}
	if el != 2 {
		goto c0
	}
	if bS == 0 {
		goto c1
	}
	if ay&64 != 0 {
		goto c2
	}
	em = 28
c3:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(i+em))))
	az = jl
v:
	if az == 40 {
		a4 = ej
		goto u
	}
aG:
	a4 = 0
	goto u
aC:
	if ec == 0 {
		goto c4
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if jd != 0 {
		je = Fn1275(m, B, T)
		a = m.M
		i = je
		goto aD
	}
c4:
	jf = Fn1276(m, B, T)
	a = m.M
	i = jf
	goto aD
cY:
	eq = 0
	jt = m.Env.PyObject_RichCompare(m, i, ek, int32(2))
	a = m.M
	er = Fn1252(m, jt)
	a = m.M
	if eq <= er {
		a4 = er
		goto u
	}
	ag = i
	ah = eq
	ai = d
	aj = 452
	goto e
c0:
	if bS == 0 {
		goto c5
	}
	if ay&64 != 0 {
		goto c6
	}
	eo = 28
c7:
	ep = i + eo
c8:
	js = *(*int32)(unsafe.Add(a, uint32(ep)))
	az = js
	goto v
c1:
	jp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	az = jq
	goto v
cZ:
	if bS == 0 {
		goto c9
	}
	if ay&64 != 0 {
		goto da
	}
	en = 28
db:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(i+en))))
	az = jm
	goto v
c2:
	em = 20
	goto c3
c9:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+28))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	az = jo
	goto v
da:
	en = 20
	goto db
c5:
	jr = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ep = jr
	goto c8
c6:
	eo = 20
	goto c7
cK:
	et = 0 - es
	goto cL
cI:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eA <= a5 {
		goto aH
	}
	if a5 <= eA>>1 {
		goto aH
	}
	eB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eB {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eB + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	jx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jx+a5<<2))) = U
	goto ax
aH:
	jy = m.Env.PyList_Append(m, d, U)
	a = m.M
	if jy != -1 {
		goto ax
	}
	ag = U
	ah = 0
	ai = d
	aj = 453
	goto e
cE:
	jC = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	C = jC
	goto cF
cG:
	jD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[16])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eF == 0 {
		goto dd
	}
	jF = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	V = jF
de:
	eG = 455
	if V == 0 {
		bY = C
		bZ = d
		b0 = eG
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+52))
	eJ = *(*int32)(unsafe.Add(a, uint32(eH)+56))
	if eJ == 0 {
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto aI
	}
	jH = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, C, V)
	a = m.M
	j = jH
aJ:
	if j != 0 {
		goto df
	}
	a7 = C
	a8 = V
	a9 = 0
	ba = d
	bb = eG
	goto Y
dd:
	jG = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	V = jG
	goto de
aI:
	if eI == 0 {
		goto dg
	}
	jI = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	if jI != 0 {
		jJ = Fn1275(m, C, V)
		a = m.M
		j = jJ
		goto aJ
	}
dg:
	jK = Fn1276(m, C, V)
	a = m.M
	j = jK
	goto aJ
df:
	eL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	eP = 1
	jL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[24])))
	if j == eQ {
		aC = eP
		goto w
	}
	jM = m.G5
	if j != jM {
		goto dh
	}
	aC = 0
w:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aM:
	if aC != 0 {
		ae = 1
		goto j
	}
	jZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[15])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if e1 == 0 {
		goto di
	}
	j1 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	D = j1
dj:
	if D != 0 {
		goto dk
	}
	k = b
	l = d
	n = 458
	o = h
	goto b
dh:
	jN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jO = m.G33
	if jN != jO {
		goto dl
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if jP != 1 {
		goto dm
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bT = aA & 32
	eR = int32(uint32(aA)>>2) & 7
	if eR == 1 {
		goto dn
	}
	if eR != 2 {
		goto do
	}
	if bT == 0 {
		goto dp
	}
	if aA&64 != 0 {
		goto dq
	}
	eS = 28
dr:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(j+eS))))
	aB = jQ
x:
	if aB == 92 {
		aC = eP
		goto w
	}
dm:
	aC = 0
	goto w
dl:
	eW = 0
	jY = m.Env.PyObject_RichCompare(m, j, eQ, int32(2))
	a = m.M
	eX = Fn1252(m, jY)
	a = m.M
	if eX < eW {
		aF = eW
		aG = j
		aH = d
		aI = 455
		goto s
	}
	aC = eX
	goto w
do:
	if bT == 0 {
		goto ds
	}
	if aA&64 != 0 {
		goto dt
	}
	eU = 28
du:
	eV = j + eU
dv:
	jX = *(*int32)(unsafe.Add(a, uint32(eV)))
	aB = jX
	goto x
dp:
	jU = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	aB = jV
	goto x
dn:
	if bT == 0 {
		goto dw
	}
	if aA&64 != 0 {
		goto dx
	}
	eT = 28
dy:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(j+eT))))
	aB = jR
	goto x
dq:
	eS = 20
	goto dr
dw:
	jS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	aB = jT
	goto x
dx:
	eT = 20
	goto dy
ds:
	jW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eV = jW
	goto dv
dt:
	eU = 20
	goto du
di:
	j2 = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	D = j2
	goto dj
dk:
	j3 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[16])))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if e3 == 0 {
		goto dz
	}
	j5 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	W = j5
dA:
	e4 = 458
	if W != 0 {
		goto dB
	}
	p = 0
	q = D
	r = d
	s = e4
	goto c
dz:
	j6 = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	W = j6
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+52))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+56))
	if e7 == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if e8 == 0 {
		goto aN
	}
	j7 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	E = j7
aO:
	if E == 0 {
		p = W
		q = D
		r = d
		s = e4
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aP
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aQ:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fd <= a6 {
		goto aR
	}
	if a6 <= fd>>1 {
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fe + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	kb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+a6<<2))) = E
dD:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		ae = ff
		goto j
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fh
	if fh == 0 {
		fP = E
		goto aj
	}
	ae = ff
	goto j
aN:
	if e6 == 0 {
		goto dE
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	if j8 != 0 {
		j9 = Fn1275(m, D, W)
		a = m.M
		E = j9
		goto aO
	}
dE:
	ka = Fn1276(m, D, W)
	a = m.M
	E = ka
	goto aO
aR:
	kc = m.Env.PyList_Append(m, d, E)
	a = m.M
	if kc != -1 {
		goto dD
	}
	ag = E
	ah = 0
	ai = d
	aj = 458
	goto e
cB:
	kg = m.Env.PyObject_SetAttr(m, c, fn, ad)
	a = m.M
	fp = kg
	goto cC
cD:
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto t
L:
	k = b
	l = d
	n = 461
	o = h
	goto b
cg:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto dF
	}
	kj = m.G20
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, fv, kk)
	a = m.M
	if kl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	fw = Fn1199(m, bU)
	a = m.M
	if fw == 0 {
		goto L
	}
	X = fw
	goto al
ch:
	kp = m.Env.PyObject_GetAttr(m, X, fx)
	a = m.M
	Y = kp
	goto ci
cj:
	fz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	kq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kr = m.G32
	if kq == kr {
		goto dG
	}
	aE = Y
	ar = 0
	fF = -2147483647
	fG = b + 68
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	fH = Fn1200(m, aE, fG, fF)
	a = m.M
	if ar == 0 {
		goto M
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto M
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	if fH == 0 {
		goto L
	}
	aO = b
	aP = d
	aQ = fH
	goto a6
dG:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fB + 1
dI:
	fC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fC {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fC + 1
dJ:
	fD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fD {
		goto aU
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE
	if fE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	aE = bV
	ar = bW
	fF = 2
	fG = b + 64
	goto dH
cd:
	kv = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	v = kv
	goto ce
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kw = m.G27
	kx = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[18])))
	if fS != kw {
		goto dK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bX&1 == 0 {
		goto dL
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fT {
		af = as
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fT + 1
	af = as
aV:
	fY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fY {
		goto aW
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fZ
	if fZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	kH = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[16])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if f1 == 0 {
		goto dM
	}
	kJ = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, c, f0, af)
	a = m.M
	f2 = kJ
dN:
	if 0 <= f2 {
		goto dO
	}
	G = af
	H = b
	I = d
	J = 459
	K = h
	goto f
o:
	if at != 0 {
		af = at
		goto aV
	}
	ag = v
	ah = 0
	ai = d
	aj = 459
	goto e
dP:
	fW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if fU != 0 {
		goto dQ
	}
	fX = fW
dR:
	kG = m.Env.PyLong_FromLong(m, fX+1)
	a = m.M
	at = kG
	goto o
dK:
	kD = m.G25
	if fS != kD {
		goto dS
	}
	kS = *(*float64)(unsafe.Add(a, uint32(v)+8))
	kE = m.Env.PyFloat_FromDouble(m, base.F64_add(kS, float64(1)))
	a = m.M
	at = kE
	goto o
dL:
	fU = bX & 2
	fV = int32(uint32(bX) >> 3)
	if fV == 1 {
		goto dP
	}
	if fV != 2 {
		goto dT
	}
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	b7 = gE<<30 | gF
	if fU != 0 {
		goto dU
	}
	b8 = b7
dV:
	ky = m.Env.PyLong_FromLongLong(m, b8+1)
	a = m.M
	at = ky
	goto o
dT:
	kz = m.G27
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, v, as)
	a = m.M
	at = kC
	goto o
dU:
	b8 = 0 - b7
	goto dV
dS:
	kF = m.Env.PyNumber_InPlaceAdd(m, v, as)
	a = m.M
	at = kF
	goto o
dQ:
	fX = 0 - fW
	goto dR
dM:
	kK = m.Env.PyObject_SetAttr(m, c, f0, af)
	a = m.M
	f2 = kK
	goto dN
dO:
	f3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f3 {
		an = ae
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f4
	if f4 != 0 {
		an = ae
		goto m
	}
	f5 = af
	f6 = ae
	goto ai
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, hW, v, hX, co, cp, dn, cq, hY, hZ, aO, b1, h0, h1, h2, b2 int32
	var do, K, cr, dp, cs, h3, h4, b3, h5, h6, h7, dq, dr, ds, dt, aP int32
	var h8, h9, ct, aK, du, dv, dw, dx, dy, dz, dA, dB, ia, cu, dC, ib int32
	var ic, dD, bo, Y, b, c, y, j, W, X, n, o, dE, dF, id, ie int32
	var a1, dG, dH, dI, dJ, dK, dL, ig, ih, a2, cv, dM, dN, dO, ii, ij int32
	var ik, il, im, in, io, ip, dP, dQ, dR, dS, iq, a3, p, dT, dU, dV int32
	var dW, ir, is, dX, dY, dZ, d0, d1, d2, it, b4, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, f, bp, b5, bq, cw, br, d, bs, b6, bt, w, bu, iu int32
	var ad, iv, eb, iw, cx, ix, ec, au, iy, iz, iA, iB, iC, b7, ed, ee int32
	var iD, bv, cy, ef, cz, eg, eh, ei, ej, bw, ek, el, cA, cB, cC, iE int32
	var iF, cD, em, iG, iH, bx, iI, iJ, by, en, b8, eo, ep, eq, iK, iL int32
	var k, er, es, et, eu, iM, iN, u, ev, ew, a4, ex, iO, b9, iP, iQ int32
	var iR, ey, iS, ez, eA, iT, iU, iV, iW, eB, eC, iX, eD, eE, iY, eF int32
	var iZ, eG, i0, eH, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, cE, jb int32
	var eI, eJ, jc, eK, eL, jd, je, jf, eM, ca, jg, eN, eO, jh, ji, eP int32
	var jj, jk, jl, eQ, eR, jm, eS, jn, eT, jo, eU, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, ae, jz, cb, cF, eV, af, eW, eX, x, eY, eZ int32
	var e0, e1, jA, jB, jC, e2, e3, e4, e5, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, bz, Z, jL, e6, e7, jM, jN, jO, jP, e8, cc, e9, fa, av, jQ int32
	var fb, fc, aQ, aR, fd, fe, ff, jR, jS, a5, cG, fg, fh, fi, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, fj, j1, j2, j3, fk, bA, aw, bB, cH, fl int32
	var cI, fm, fn, fo, fp, bC, fq, fr, cJ, cK, cL, j4, j5, cM, fs, j6 int32
	var j7, j8, j9, ka, cd, ft, fu, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, fv, fw, kb, a6, a7, fx, kc, kd, ce, fy, fz, fA, fB, fC, fD int32
	var fE, fF, cN, cO, cP, cQ, cR, ke, kf, bN, fG, cf, fH, aS, aL, aT int32
	var aU, aV, aW, aX, aY, aZ, fI, fJ, cg, fK, fL, e, g, i, l, s int32
	var t, r, aa, q, fM, fN, kg, kh, h, fO, fP, fQ, fR, ki, fS, fT int32
	var kj, kk, kl, km, kn, fU, cS, fV, cT, ko, fW, kp, bO, kq, bP, fX int32
	var fY, fZ, f0, kr, ks, kt, ku, kv, f1, cU, kw, ch, kx, bQ, ky, ag int32
	var f2, f3, f4, f5, kz, kA, ah, f6, cV, f7, f8, f9, ga, gb, kB, kC int32
	var a8, gc, cW, gd, ge, gf, kD, kE, ab, gg, gh, gi, kF, kG, a9, cX int32
	var gj, gk, gl, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var gm, gn, kU, ba, ax, gp, cY, kV, cZ, kW, bR, kX, ai, gq, gr, gs int32
	var gt, gu, gv, kY, kZ, bb, gw, c0, gx, gy, gz, k0, k1, k2, k3, k4 int32
	var bS, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, z, gK, gL, k5, k6 int32
	var ay, gM, gN, gO, ci, gP, k7, k8, gQ, gR, gS, gT, gU, cj, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, gV, gW, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aM, gX, gY, gZ, g0, L, N, O, P, Q int32
	var R, S, T, U, V, ac, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, g1, g2, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, g3, g4 int32
	var A, B, C, J, D, E, F, G, H, I, g5, dc, dd, g6, g7, g8 int32
	var g9, ha, de, hb, hc, hd, he, k9, hf, hg, df, hh, hi, hj, dg, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, dh, di, dj int32
	var bT, bU, bV, bW, bX, bY, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, ck, cl, cm, hK, hL, a0, aN, cn, hM, hN, bZ, b0 int32
	var la, lb, lc, hO, hP, ld, le, lf, hQ, hR, lg, lh, hS, hT int64
	var li, bn, lj, lk, hU, dk, ll, hV, dl, lm, ln, lo, lp, lq float64
	_, _, _, _, _, _, _ = h2, h7, i9, jx, kv, kT, k4
	dm = 0
	hW = m.G0
	v = hW - 160
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = dm
	hX = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(hX)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(v)+144)) = la
	if l3 == dm {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto g
	}
	if co == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(v+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = b3 + 52074
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = b3 + 3522
	*(*int32)(unsafe.Add(a, uint32(v)+92)) = b3 + 107423
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, b3+106803, v+80)
	a = m.M
g:
	dt = m.G1
	Fn2591(m, dt+52060, 73, dt+2886)
	a = m.M
	bZ = 0
	b0 = v
n:
	m.G0 = b0 + 160
	return bZ
o:
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+140))
	if cn == 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hM {
		bZ = a0
		b0 = aN
		goto n
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hN
	if hN != 0 {
		bZ = a0
		b0 = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bZ = a0
	b0 = aN
	goto n
aa:
	hK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hK {
		a0 = ck
		aN = cm
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hL
	if hL != 0 {
		a0 = ck
		aN = cm
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	a0 = ck
	aN = cm
	goto o
ab:
	if bY == 0 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hy {
		goto y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hz
	if hz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
y:
	if bT == 0 {
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hA {
		goto z
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hB
	if hB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	if bU == 0 {
		goto A
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hC {
		goto A
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hD
	if hD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
A:
	if bV == 0 {
		goto B
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hE {
		goto B
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hF
	if hF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
B:
	if bX == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
C:
	if bW == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
D:
	if di == 0 {
		a0 = dh
		aN = dj
		goto o
	}
	ck = dh
	cl = di
	cm = dj
	goto aa
ac:
	dh = hp
	di = hr
	dj = hs
	bT = hq
	bU = hu
	bV = hv
	bW = hw
	bX = hx
	bY = ht
	goto ab
ad:
	if 1073741823 < df {
		goto ae
	}
	ho = df + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ae:
	hp = hf
	hq = hg
	hr = hi
	hs = hh
	ht = hj
	hu = hk
	hv = hl
	hw = hm
	hx = hn
	goto ac
af:
	k9 = *(*int32)(unsafe.Add(a, uint32(de)))
	hf = 0
	hg = g7
	df = k9
	hh = g8
	hi = g9
	hj = ha
	dg = de
	hk = hb
	hl = hc
	hm = hd
	hn = he
	goto ad
E:
	g6 = m.G1
	Fn2591(m, g6+52060, dc, g6+2886)
	a = m.M
	g7 = Y
	g8 = b
	g9 = c
	ha = dd
	de = j
	hb = W
	hc = X
	hd = n
	he = o
	goto af
a:
	g5 = m.G1
	Fn2591(m, g5+52060, J, g5+2886)
	a = m.M
	if D == 0 {
		goto a7
	}
	g7 = C
	g8 = A
	g9 = B
	ha = I
	de = D
	hb = E
	hc = F
	hd = G
	he = H
	goto af
p:
	g3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g3 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g4
	if g4 != 0 {
		A = bd
		B = be
		C = bf
		J = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = bl
		I = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	A = bd
	B = be
	C = bf
	J = bg
	D = bh
	E = bi
	F = bj
	G = bk
	H = bl
	I = bm
	goto a
c:
	g1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g1 {
		goto ag
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g2
	if g2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	if aj == 0 {
		A = ak
		B = al
		C = am
		J = an
		D = ao
		E = ap
		F = aq
		G = ar
		H = as
		I = at
		goto a
	}
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	bl = as
	bm = at
	goto p
a8:
	ia = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[26])))
	dC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dC {
		dD = cu
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dC + 1
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[26])))
	dD = ic
a9:
	bo = 0
	Y = bo
	b = v
	c = ct
	y = dD
	j = dy
	W = bo
	X = bo
	n = bo
	o = bo
F:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	dF = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, ie, b+144, int32(-2147483645), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if a1 != 0 {
		goto bb
	}
	dc = 78
	dd = y
	goto E
ai:
	dB = m.G1
	Fn2591(m, dB+52060, dz, dB+2886)
	a = m.M
	ck = 0
	cl = dA
	cm = v
	goto aa
G:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[27])))
	ct = m.Env.PyUnicode_Concat(m, h9, aP)
	a = m.M
	if ct != 0 {
		goto bc
	}
	aK = 0
	ac = aP
	aj = aK
	ak = v
	al = K
	am = aK
	an = 75
	ao = aK
	ap = aK
	aq = aK
	ar = aK
	as = aK
	at = aK
	goto c
bd:
	ds = m.Env.PyObject_Str(m, K)
	a = m.M
	if ds != 0 {
		aP = ds
		goto G
	}
	dz = 75
	dA = K
	goto ai
be:
	if aO == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto g
H:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		cs = cr
		goto bf
	}
	dp = cr + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	cs = dp
bf:
	h3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h4 = m.G33
	if h3 != h4 {
		goto bd
	}
	if 1073741823 < cs {
		aP = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
	aP = K
	goto G
Y:
	if l2 != 1 {
		goto a6
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < do {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = do + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = b2
	K = b2
	goto H
Z:
	cq = 0
	hY = m.G1
	hZ = Fn2694(m, l3, l1+l2<<2, v+144, cq, v+140, l2, co, hY+52074, cq)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(v)+140))
	if hZ < cq {
		goto be
	}
	if l2 != 0 {
		K = aO
		goto H
	}
	if aO != 0 {
		K = aO
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(v)+120)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = b1 + 52074
	*(*int32)(unsafe.Add(a, uint32(v)+116)) = b1 + 3522
	*(*int32)(unsafe.Add(a, uint32(v)+124)) = b1 + 107423
	h0 = m.G16
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, b1+106803, v+112)
	a = m.M
	goto g
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(v)+140)) = cp
	goto Z
bc:
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dy = m.Env.PyList_New(m, int32(0))
	a = m.M
	if dy != 0 {
		goto a8
	}
	dz = 76
	dA = ct
	goto ai
b:
	A = L
	B = N
	C = P
	J = Q
	D = R
	E = S
	F = T
	G = U
	H = O
	I = V
	goto a
h:
	gX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gX {
		goto al
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gY
	if gY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
al:
	if az == 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gZ {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g0
	if g0 != 0 {
		L = aA
		N = aB
		O = aC
		P = aD
		Q = aE
		R = aF
		S = aG
		T = aH
		U = aI
		V = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	L = aA
	N = aB
	O = aC
	P = aD
	Q = aE
	R = aF
	S = aG
	T = aH
	U = aI
	V = aJ
	goto b
bi:
	gV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gV {
		goto am
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gW
	if gW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
am:
	if db == 0 {
		A = c1
		B = c2
		C = c3
		J = c4
		D = c5
		E = c6
		F = c7
		G = c8
		H = c9
		I = da
		goto a
	}
	az = 0
	aA = c1
	aB = c2
	aC = c9
	aD = c3
	aE = c4
	aF = c5
	aG = c6
	aH = c7
	aI = c8
	aJ = da
	aM = db
	goto h
bb:
	dI = Fn2716(m, a1, y)
	a = m.M
	if !(0 <= dI) {
		bc = a1
		bd = b
		be = c
		bf = Y
		bg = 78
		bh = j
		bi = W
		bj = X
		bk = n
		bl = o
		bm = y
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if dI == 0 {
		goto bj
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G27
	ih = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[29])))
	if dL != ig {
		goto bk
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cv&1 == 0 {
		goto bl
	}
	dM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dM {
		p = a2
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dM + 1
	p = a2
ao:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	dW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dX = m.Env.PyObject_VectorcallMethod(m, is, b+144, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if dX != 0 {
		goto bn
	}
	dc = 80
	dd = p
	goto E
j:
	if a3 != 0 {
		p = a3
		goto ao
	}
	dc = 79
	dd = y
	goto E
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dN != 0 {
		goto bp
	}
	dS = dR
bq:
	iq = m.Env.PyLong_FromLong(m, dS+1)
	a = m.M
	a3 = iq
	goto j
bj:
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if dP <= 1073741823 {
		goto br
	}
	hp = j
	hq = Y
	hr = c
	hs = b
	ht = y
	hu = W
	hv = X
	hw = n
	hx = o
	goto ac
bk:
	in = m.G25
	if dL != in {
		goto bs
	}
	li = *(*float64)(unsafe.Add(a, uint32(y)+8))
	io = m.Env.PyFloat_FromDouble(m, base.F64_add(li, float64(1)))
	a = m.M
	a3 = io
	goto j
bl:
	dN = cv & 2
	dO = int32(uint32(cv) >> 3)
	if dO == 1 {
		goto bo
	}
	if dO != 2 {
		goto bt
	}
	lb = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	lc = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hO = lb<<30 | lc
	if dN != 0 {
		goto bu
	}
	hP = hO
bv:
	ii = m.Env.PyLong_FromLongLong(m, hP+1)
	a = m.M
	a3 = ii
	goto j
bt:
	ij = m.G27
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+48))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.T0[il].(func(*base.Module, int32, int32) int32)(m, y, a2)
	a = m.M
	a3 = im
	goto j
bu:
	hP = 0 - hO
	goto bv
bs:
	ip = m.Env.PyNumber_InPlaceAdd(m, y, a2)
	a = m.M
	a3 = ip
	goto j
br:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	hf = j
	hg = Y
	df = dQ
	hh = b
	hi = c
	hj = y
	dg = j
	hk = W
	hl = X
	hm = n
	hn = o
	goto ad
bp:
	dS = 0 - dR
	goto bq
bn:
	if Y == 0 {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
bw:
	it = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[26])))
	d3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d3 + 1
bx:
	if W == 0 {
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d4 {
		goto J
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d5
	if d5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if X == 0 {
		goto ar
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		d8 = X
		goto as
	}
	d9 = 0
	ea = X
by:
	bp = p
	bq = b4
	br = d9
	bs = dX
	bt = ea
	bu = b4
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
at:
	switch cw {
	case 0:
		goto bz
	default:
	}
	iu = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[26])))
	iv = m.G5
	if ad == iv {
		goto au
	}
	if d == ad {
		aQ = ad
		aR = w
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iw = m.G25
	if eb != iw {
		goto bA
	}
	bn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 15 < uint32(cx) {
		goto bB
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if base.F64_gt(bn, base.F64_convert_i32_s(ix*(1-cx&3))) == 0 {
		av = w
		goto d
	}
q:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eq = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	k = m.Env.PyObject_VectorcallMethod(m, iL, b+144, int32(-2147483644), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if k != 0 {
		goto bD
	}
	A = b
	B = c
	C = d
	J = 83
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
as:
	d9 = 1
	ea = d8
	goto by
ar:
	d8 = W
	goto as
ax:
	goto bi
f:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fM + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = q
	fN = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = g
	h = m.Env.PyObject_VectorcallMethod(m, kh, e+144, int32(-2147483644), int32(0))
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		goto ay
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fP
	if fP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if h != 0 {
		goto bF
	}
	A = e
	B = g
	C = i
	J = 89
	D = l
	E = s
	F = t
	G = r
	H = aa
	I = q
	goto a
az:
	if fH != 0 {
		goto bG
	}
	e = aS
	g = aL
	i = aT
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
r:
	fH = int32(uint32(cf) >> 31)
	aS = b
	aL = c
	aT = d
	aU = j
	aV = f
	aW = aR
	aX = n
	aY = o
	aZ = p
	goto az
K:
	if bN != 0 {
		goto bH
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
bI:
	bp = ce
	bq = x
	br = 0
	bs = f
	bt = f
	bu = x
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bJ:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bN = ke - kf
	goto K
L:
	bp = cN
	bq = cO
	br = 1
	bs = cP
	bt = cQ
	bu = cR
	f = bp
	b5 = bq
	cw = br
	d = bs
	b6 = bt
	w = bu
	goto at
bz:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cN = f
	cO = b5
	cP = d
	cQ = b6
	cR = b5
	goto L
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		cN = ce
		cO = x
		cP = f
		cQ = f
		cR = x
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF == 0 {
		goto bI
	}
	cN = ce
	cO = x
	cP = f
	cQ = f
	cR = x
	goto L
bL:
	ac = c
	aj = f
	ak = b
	al = c
	am = d
	an = 86
	ao = j
	ap = f
	aq = x
	ar = n
	as = o
	at = p
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	fx = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, kd, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	fA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if ce != 0 {
		goto bK
	}
	bc = f
	bd = b
	be = c
	bf = d
	bg = 86
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
k:
	if a6 == 0 {
		goto bL
	}
	a7 = a6
	goto M
bM:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fh != 0 {
		goto bN
	}
	fw = fv
bO:
	kb = m.Env.PyLong_FromLong(m, fw+1)
	a = m.M
	a6 = kb
	goto k
s:
	if 0 <= bD {
		fH = bD
		aS = bE
		aL = bF
		aT = bG
		aU = bH
		aV = bI
		aW = bJ
		aX = bK
		aY = bL
		aZ = bM
		goto az
	}
	A = bE
	B = bF
	C = bG
	J = 87
	D = bH
	E = bI
	F = bJ
	G = bK
	H = bL
	I = bM
	goto a
bP:
	j6 = m.G26
	if aw == j6 {
		goto aD
	}
	j7 = m.G14
	if aw == j7 {
		goto aD
	}
	j8 = m.G5
	if aw != j8 {
		goto bQ
	}
aD:
	j9 = m.G26
	cd = base.B2i32(aw == j9)
bR:
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fu
	if fu != 0 {
		bD = cd
		bE = b
		bF = c
		bG = d
		bH = j
		bI = f
		bJ = bA
		bK = n
		bL = o
		bM = p
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bD = cd
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = bA
	bK = n
	bL = o
	bM = p
	goto s
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if bB != cH {
		goto bT
	}
	bC = int32(uint32(bB) >> 3)
bU:
	if bC != 0 {
		goto bV
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
aE:
	aw = m.Env.PyObject_RichCompare(m, d, fk, int32(0))
	a = m.M
	if aw != 0 {
		goto bP
	}
	A = b
	B = c
	C = d
	J = 87
	D = j
	E = f
	F = bA
	G = n
	H = o
	I = p
	goto a
bW:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j1 = m.G25
	if fj != j1 {
		goto bX
	}
	j2 = Fn2719(m, d, aQ)
	a = m.M
	bD = j2
	bE = b
	bF = c
	bG = d
	bH = j
	bI = f
	bJ = aR
	bK = n
	bL = o
	bM = p
	goto s
bY:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fd + 1
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fe + 1
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jR = m.G27
	jS = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[29])))
	if ff != jR {
		goto b1
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cG&1 == 0 {
		goto b2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fg {
		a7 = a5
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg + 1
	a7 = a5
	goto M
b3:
	bc = Z
	bd = b
	be = c
	bf = d
	bg = 84
	bh = j
	bi = f
	bj = x
	bk = n
	bl = o
	bm = p
	goto p
av:
	if d != aQ {
		goto bW
	}
	e = b
	g = c
	i = d
	l = j
	s = f
	t = aR
	r = n
	aa = o
	q = p
	goto f
d:
	jQ = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[26])))
	fc = m.G5
	if fb == fc {
		fk = fc
		bA = av
		goto aE
	}
	aQ = fb
	aR = av
	goto av
aF:
	if eo == 0 {
		av = w
		goto d
	}
	goto q
t:
	eo = base.B2i32(0 < b8)
	goto aF
N:
	if by == 0 {
		av = w
		goto d
	}
	if bv&2 != 0 {
		goto b4
	}
	en = by
b5:
	b8 = en
	goto t
b6:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	by = iI - iJ
	goto N
u:
	if 0 <= bx {
		eo = bx
		goto aF
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
au:
	iG = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	iH = Fn2717(m, iG)
	a = m.M
	bx = iH
	goto u
bA:
	iD = m.G27
	if eb != iD {
		goto au
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if bv != cy {
		goto b7
	}
	bw = int32(uint32(bv) >> 3)
b8:
	if bw == 0 {
		av = w
		goto d
	}
	if bw == 1 {
		goto b6
	}
	ek = bw << 2
	el = 8
	cA = ad + ek + el
	cB = d + ek + el
	cC = bw
b9:
	iE = *(*int32)(unsafe.Add(a, uint32(cB)))
	iF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cD = iE - iF
	if uint32(cC) < 2 {
		by = cD
		goto N
	}
	em = -4
	if cD == 0 {
		cA = cA + em
		cB = cB + em
		cC = cC + -1
		goto b9
	}
	by = cD
	goto N
bB:
	if uint64(base.I64_reinterpret_f64(bn)<<1) < 18437736874454810624 {
		goto ca
	}
	if base.F64_gt(bn, float64(0)) != 0 {
		goto q
	}
	av = w
	goto d
ca:
	ec = cx & 3
	if base.F64_ge(bn, float64(0)) == 0 {
		goto cb
	}
	if 1 < uint32(ec) {
		goto q
	}
	if base.F64_lt(bn, float64(1.073741824e+09)) != 0 {
		av = w
		goto d
	}
cc:
	au = m.Env.PyObject_RichCompare(m, d, ad, int32(4))
	a = m.M
	if au != 0 {
		goto cd
	}
	A = b
	B = c
	C = d
	J = 82
	D = j
	E = f
	F = w
	G = n
	H = o
	I = p
	goto a
cb:
	if ec == 0 {
		av = w
		goto d
	}
	if base.F64_gt(bn, float64(-1.073741824e+09)) != 0 {
		goto q
	}
	goto cc
cd:
	iy = m.G26
	if au == iy {
		goto aG
	}
	iz = m.G14
	if au == iz {
		goto aG
	}
	iA = m.G5
	if au != iA {
		goto ce
	}
aG:
	iB = m.G26
	b7 = base.B2i32(au == iB)
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		bx = b7
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		bx = b7
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bx = b7
	goto u
ce:
	iC = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	b7 = iC
	goto cf
b7:
	ef = 3
	cz = bv & ef
	eg = cy & ef
	if !(uint32(cz) <= uint32(eg)) {
		b8 = -1
		goto t
	}
	if !(uint32(eg) <= uint32(cz)) {
		b8 = 1
		goto t
	}
	eh = 3
	ei = int32(uint32(bv) >> (uint(eh) % 32))
	ej = (ei - int32(uint32(cy)>>(uint(eh)%32))) * (1 - cz)
	if ej != 0 {
		b8 = ej
		goto t
	}
	bw = ei
	goto b8
b4:
	en = 0 - by
	goto b5
bD:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	eu = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	u = m.Env.PyObject_VectorcallMethod(m, iN, b+144, int32(-2147483644), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto aH
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	a4 = 83
	if u == 0 {
		ac = k
		aj = 0
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iO = m.G25
	if ex != iO {
		goto ch
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iP = m.G25
	if b9 != iP {
		goto ci
	}
	lj = *(*float64)(unsafe.Add(a, uint32(k)+8))
	lk = *(*float64)(unsafe.Add(a, uint32(u)+8))
	iQ = m.Env.PyFloat_FromDouble(m, base.F64_sub(lj, lk))
	a = m.M
	ae = iQ
e:
	if ae == 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = ae
	cF = jz
cj:
	if 1073741823 < cF {
		af = cb
		goto l
	}
	eV = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eV
	if eV != 0 {
		af = cb
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	af = cb
l:
	eW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	x = Fn2718(m, w, af, 1)
	a = m.M
	if x != 0 {
		goto ck
	}
	cj = af
	c1 = b
	c2 = c
	c3 = d
	c4 = 83
	c5 = j
	c6 = f
	c7 = w
	c8 = n
	c9 = o
	da = p
	db = 0
	goto ax
cl:
	jy = m.Env.PyNumber_Subtract(m, k, u)
	a = m.M
	ae = jy
	goto e
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if eQ == 0 {
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if eR == 0 {
		goto v
	}
	jm = m.G39
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if jm != eS {
		ae = eS
		goto e
	}
	jn = m.G39
	eT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < eT {
		goto v
	}
	jo = m.G39
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = eU
	if eU != 0 {
		goto v
	}
	jp = m.G39
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	jq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	js = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jr
	ju = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	jv = m.G16
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, ju+107203, b+64)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cm:
	ji = m.G25
	if cE != ji {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eP) {
		goto cn
	}
	jj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dl = base.F64_convert_i32_s(jj * (1 - eP&3))
aJ:
	lm = *(*float64)(unsafe.Add(a, uint32(u)+8))
	jl = m.Env.PyFloat_FromDouble(m, base.F64_sub(dl, lm))
	a = m.M
	ae = jl
	goto e
aK:
	jg = m.G27
	eN = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	if eN == 0 {
		goto O
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if eO == 0 {
		goto O
	}
	jh = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = jh
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	cb = k
	cF = ca
	goto cj
ch:
	ja = m.G27
	if ex != ja {
		goto cl
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jb = m.G27
	if cE != jb {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(eI) {
		goto co
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(eJ) {
		goto aK
	}
	jc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = jc * (1 - eJ&3)
	if eK != 0 {
		goto cp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if eL <= 1073741823 {
		goto cq
	}
	af = k
	goto l
ci:
	iR = m.G27
	if b9 != iR {
		goto cr
	}
	ey = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(ey) {
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ez = iS * (1 - ey&3)
	if ez != 0 {
		goto ct
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA <= 1073741823 {
		goto cu
	}
	af = k
	goto l
cr:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if iV&1 == 0 {
		goto Q
	}
	iW = m.G25
	eB = *(*int32)(unsafe.Add(a, uint32(iW)+48))
	if eB == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto Q
	}
	iX = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	ae = iX
	goto e
R:
	ll = *(*float64)(unsafe.Add(a, uint32(k)+8))
	iU = m.Env.PyFloat_FromDouble(m, base.F64_sub(ll, dk))
	a = m.M
	ae = iU
	goto e
ct:
	dk = base.F64_convert_i32_s(ez)
	goto R
cs:
	hU = m.Env.PyLong_AsDouble(m, u)
	a = m.M
	if base.F64_ne(hU, float64(-1)) != 0 {
		dk = hU
		goto R
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		dk = float64(-1)
		goto R
	}
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
cu:
	ca = eA + 1
	goto P
Q:
	eD = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	if eD == 0 {
		goto w
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto w
	}
	iY = m.G39
	eF = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, k, u)
	a = m.M
	if iY != eF {
		ae = eF
		goto e
	}
	iZ = m.G39
	eG = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eG {
		goto w
	}
	i0 = m.G39
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eH
	if eH != 0 {
		goto w
	}
	i1 = m.G39
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	i2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	i6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, i6+107203, b+48)
	a = m.M
	ac = k
	aj = u
	ak = b
	al = c
	am = d
	an = a4
	ao = j
	ap = f
	aq = w
	ar = n
	as = o
	at = p
	goto c
co:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if jf&1 == 0 {
		goto aK
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)))
	if eM <= 1073741823 {
		goto cv
	}
	af = k
	goto l
cp:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	je = m.Env.PyLong_FromSsize_t(m, jd*(1-eI&3)-eK)
	a = m.M
	ae = je
	goto e
cq:
	ca = eL + 1
	goto P
cv:
	ca = eM + 1
	goto P
cn:
	hV = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(hV, float64(-1)) != 0 {
		dl = hV
		goto aJ
	}
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk != 0 {
		ac = k
		aj = u
		ak = b
		al = c
		am = d
		an = a4
		ao = j
		ap = f
		aq = w
		ar = n
		as = o
		at = p
		goto c
	}
	dl = float64(-1)
	goto aJ
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	e0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e0 {
		goto aM
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e1
	if e1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	jA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jB = m.G27
	jC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[34])))
	if jA != jB {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if e3&1 == 0 {
		goto cx
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		Z = x
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e4 + 1
	Z = x
aN:
	jL = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[26])))
	if Z != e6 {
		goto cy
	}
	cc = 1
S:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e9 {
		goto aO
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fa
	if fa != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aO:
	if cc == 0 {
		goto bY
	}
	av = x
	goto d
cy:
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jM = m.G27
	if e7 != jM {
		goto cz
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cc = jN & 1
	goto S
cA:
	A = b
	B = c
	C = d
	J = 84
	D = j
	E = f
	F = x
	G = n
	H = o
	I = p
	goto a
x:
	if bz == 0 {
		goto cA
	}
	Z = bz
	goto aN
cB:
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jK = m.Env.PyLong_FromLong(m, jJ&1)
	a = m.M
	bz = jK
	goto x
cw:
	jI = m.Env.PyNumber_Remainder(m, x, e2)
	a = m.M
	bz = jI
	goto x
cx:
	e5 = int32(uint32(e3) >> 3)
	if e5 == 1 {
		goto cB
	}
	if e5 == 2 {
		ld = int64(*(*uint32)(unsafe.Add(a, uint32(x)+12)))
		jD = m.Env.PyLong_FromLongLong(m, ld&1)
		a = m.M
		bz = jD
		goto x
	}
	jE = m.G27
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jH = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, x, e2)
	a = m.M
	bz = jH
	goto x
cz:
	jO = m.G25
	if e7 == jO {
		ln = *(*float64)(unsafe.Add(a, uint32(Z)+8))
		cc = base.F64_eq(ln, float64(0))
		goto S
	}
	jP = m.Env.PyObject_RichCompare(m, Z, e6, int32(2))
	a = m.M
	e8 = Fn2717(m, jP)
	a = m.M
	if e8 < 0 {
		goto b3
	}
	cc = e8
	goto S
b1:
	jY = m.G25
	if ff != jY {
		goto cC
	}
	lo = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(lo, float64(1)))
	a = m.M
	a6 = jZ
	goto k
b2:
	fh = cG & 2
	fi = int32(uint32(cG) >> 3)
	if fi == 1 {
		goto bM
	}
	if fi != 2 {
		goto cD
	}
	le = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lf = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hQ = le<<30 | lf
	if fh != 0 {
		goto cE
	}
	hR = hQ
cF:
	jT = m.Env.PyLong_FromLongLong(m, hR+1)
	a = m.M
	a6 = jT
	goto k
cD:
	jU = m.G27
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	a6 = jX
	goto k
cE:
	hR = 0 - hQ
	goto cF
cC:
	j0 = m.Env.PyNumber_Add(m, d, a5)
	a = m.M
	a6 = j0
	goto k
bX:
	j3 = m.G27
	if fj == j3 {
		goto bS
	}
	fk = aQ
	bA = aR
	goto aE
bT:
	fl = 3
	cI = bB & fl
	fm = cH & fl
	if !(uint32(cI) <= uint32(fm)) {
		cf = -1
		goto r
	}
	if !(uint32(fm) <= uint32(cI)) {
		cf = 1
		goto r
	}
	fn = 3
	fo = int32(uint32(bB) >> (uint(fn) % 32))
	fp = (fo - int32(uint32(cH)>>(uint(fn)%32))) * (1 - cI)
	if fp != 0 {
		cf = fp
		goto r
	}
	bC = fo
	goto bU
bV:
	if bC == 1 {
		goto bJ
	}
	fq = bC << 2
	fr = 8
	cJ = aQ + fq + fr
	cK = d + fq + fr
	cL = bC
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(cK)))
	j5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cM = j4 - j5
	if uint32(cL) < 2 {
		bN = cM
		goto K
	}
	fs = -4
	if cM == 0 {
		cJ = cJ + fs
		cK = cK + fs
		cL = cL + -1
		goto cG
	}
	bN = cM
	goto K
bQ:
	ka = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	cd = ka
	goto bR
bN:
	fw = 0 - fv
	goto bO
bH:
	if bB&2 != 0 {
		goto cH
	}
	fG = bN
cI:
	cf = fG
	goto r
cH:
	fG = 0 - bN
	goto cI
bG:
	fI = 88
	fJ = m.Env.PyObject_Size(m, aL)
	a = m.M
	if fJ == -1 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	cg = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if cg == 0 {
		A = aS
		B = aL
		C = aT
		J = fI
		D = aU
		E = aV
		F = aW
		G = aX
		H = aY
		I = aZ
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fK {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL
	if fL != 0 {
		e = aS
		g = aL
		i = cg
		l = aU
		s = aV
		t = aW
		r = aX
		aa = aY
		q = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	e = aS
	g = aL
	i = cg
	l = aU
	s = aV
	t = aW
	r = aX
	aa = aY
	q = aZ
	goto f
bF:
	if aa == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	ki = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[35])))
	if h == fS {
		goto cJ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kj = m.G27
	if fT != kj {
		goto cK
	}
	kk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if kk&-6 != 10 {
		goto aP
	}
	kl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = base.B2i32(kl == 1)
aQ:
	if cS == 0 {
		goto aP
	}
cJ:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+56))
	if cT == 0 {
		goto aR
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if ko == 0 {
		goto aR
	}
	fW = 91
	kp = m.G5
	bO = m.Env.PySlice_New(m, q, i, kp)
	a = m.M
	if bO == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bP = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fX {
		goto aS
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fY
	if fY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aS:
	if bP == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = fW
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	if r == 0 {
		z = bP
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		z = bP
		goto i
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 == 0 {
		gJ = bP
		goto aT
	}
	z = bP
i:
	gK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gK {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gK + 1
cL:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gL
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = z
	ay = m.Env.PyObject_VectorcallMethod(m, k6, e+144, int32(-2147483647), gL)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	if ay != 0 {
		goto cM
	}
	L = e
	N = g
	O = h
	P = i
	Q = 94
	R = l
	S = s
	T = t
	U = z
	V = q
	goto b
aT:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	z = gJ
	goto i
aP:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f1)+56))
	if cU == 0 {
		goto aV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if kw == 0 {
		goto aV
	}
	ch = 93
	kx = m.G5
	bQ = m.Env.PySlice_New(m, q, h, kx)
	a = m.M
	if bQ == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ag = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, g, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f2 {
		goto aW
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f3
	if f3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aW:
	if ag == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4 + 1
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = f5
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ag
	ah = m.Env.PyObject_VectorcallMethod(m, kA, e+144, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f6 {
		goto U
	}
	cV = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cV
	if cV != 0 {
		f8 = cV
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7
cO:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	if ah == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ga {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ga + 1
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gb
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ah
	a8 = m.Env.PyObject_VectorcallMethod(m, kC, e+144, int32(-2147483647), gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto V
	}
	cW = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		ge = cW
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd
cQ:
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gf
	if gf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	if a8 == 0 {
		L = e
		N = g
		O = h
		P = i
		Q = ch
		R = l
		S = s
		T = t
		U = r
		V = q
		goto b
	}
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[32])))
	ab = m.Env.PyNumber_Add(m, a8, kE)
	a = m.M
	if ab != 0 {
		goto cR
	}
	gA = a8
	gB = 93
	gC = 0
cS:
	cj = gA
	c1 = e
	c2 = g
	c3 = i
	c4 = gB
	c5 = l
	c6 = s
	c7 = t
	c8 = r
	c9 = h
	da = q
	db = gC
	goto ax
cK:
	km = m.G25
	if fT == km {
		lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cS = base.F64_eq(lp, float64(-1))
		goto aQ
	}
	kn = m.Env.PyObject_RichCompare(m, h, fS, int32(2))
	a = m.M
	fU = Fn2717(m, kn)
	a = m.M
	if 0 <= fU {
		cS = fU
		goto aQ
	}
	L = e
	N = g
	O = h
	P = i
	Q = 90
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
aR:
	kr = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = kr
	ks = m.G1
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, ks+71830, e)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 91
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cT:
	gD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gD {
		goto aX
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gE
	if gE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	gF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gF {
		goto aY
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gG
	if gG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aY:
	if r == 0 {
		z = bS
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gH {
		z = bS
		goto i
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gI
	if gI != 0 {
		z = bS
		goto i
	}
	gJ = bS
	goto aT
W:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gp)+56))
	if cY == 0 {
		goto aZ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if kV == 0 {
		goto aZ
	}
	cZ = 93
	kW = m.G5
	bR = m.Env.PySlice_New(m, ax, i, kW)
	a = m.M
	if bR == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ai = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, g, bR)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a0:
	if ai == 0 {
		az = ax
		aA = e
		aB = g
		aC = h
		aD = i
		aE = cZ
		aF = l
		aG = s
		aH = t
		aI = r
		aJ = q
		aM = ab
		goto h
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto a1
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gu + 1
cU:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = gv
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ai
	bb = m.Env.PyObject_VectorcallMethod(m, kZ, e+144, int32(-2147483647), gv)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gw {
		goto X
	}
	c0 = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		gy = c0
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gx {
		goto X
	}
	gy = gx
cV:
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	if bb != 0 {
		goto cW
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = cZ
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
m:
	if ba != 0 {
		ax = ba
		goto W
	}
	az = 0
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if gk != 0 {
		goto cY
	}
	gn = gm
cZ:
	kU = m.Env.PyLong_FromLong(m, gn+1)
	a = m.M
	ba = kU
	goto m
aV:
	kP = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = kP
	kQ = m.G1
	kR = m.G16
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+71830, e+16)
	a = m.M
	L = e
	N = g
	O = h
	P = i
	Q = 93
	R = l
	S = s
	T = t
	U = r
	V = q
	goto b
cR:
	gg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a2:
	gi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kF = m.G27
	kG = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[29])))
	if gi != kF {
		goto c0
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cX&1 == 0 {
		goto c1
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gj {
		ax = a9
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gj + 1
	ax = a9
	goto W
c0:
	kM = m.G25
	if gi != kM {
		goto c2
	}
	lq = *(*float64)(unsafe.Add(a, uint32(h)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lq, float64(1)))
	a = m.M
	ba = kN
	goto m
c1:
	gk = cX & 2
	gl = int32(uint32(cX) >> 3)
	if gl == 1 {
		goto cX
	}
	if gl != 2 {
		goto c3
	}
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	lh = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	hS = lg<<30 | lh
	if gk != 0 {
		goto c4
	}
	hT = hS
c5:
	kH = m.Env.PyLong_FromLongLong(m, hT+1)
	a = m.M
	ba = kH
	goto m
c3:
	kI = m.G27
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, h, a9)
	a = m.M
	ba = kL
	goto m
c4:
	hT = 0 - hS
	goto c5
c2:
	kO = m.Env.PyNumber_Add(m, h, a9)
	a = m.M
	ba = kO
	goto m
cY:
	gn = 0 - gm
	goto cZ
cW:
	bS = Fn2718(m, ab, bb, 0)
	a = m.M
	if bS != 0 {
		goto cT
	}
	gA = bb
	gB = 93
	gC = ab
	goto cS
aZ:
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k0
	k1 = m.G1
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+71830, e+32)
	a = m.M
	az = ax
	aA = e
	aB = g
	aC = h
	aD = i
	aE = 93
	aF = l
	aG = s
	aH = t
	aI = r
	aJ = q
	aM = ab
	goto h
cM:
	gO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gO <= ci {
		goto a3
	}
	if ci <= gO>>1 {
		goto a3
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gP + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ci + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(k7+ci<<2))) = ay
c7:
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		goto a4
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gR
	if gR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gS + 1
c8:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		Y = i
		b = e
		c = g
		y = i
		j = l
		W = s
		X = t
		n = z
		o = h
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = i
	b = e
	c = g
	y = i
	j = l
	W = s
	X = t
	n = z
	o = h
	goto F
a3:
	k8 = m.Env.PyList_Append(m, l, ay)
	a = m.M
	if k8 != -1 {
		goto c7
	}
	ac = ay
	aj = 0
	ak = e
	al = g
	am = i
	an = 94
	ao = l
	ap = s
	aq = t
	ar = z
	as = h
	at = q
	goto c
a7:
	dh = 0
	di = B
	dj = A
	bT = C
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	goto ab
}
func Fn3214(m *base.Module, l0 int32) int32 {
	a := m.M
	var fU, d, fV, bL, fW, fX, fY, bM, bN, aR, a7, bO, bP, bQ, bR, bS int32
	var bT, a8, fZ, f0, f1, f2, a9, bU, ba, bV, f3, bW, bb, f4, bX, f5 int32
	var bY, bZ, b0, b1, b2, b3, b4, bc, t, as, b5, b6, bd, f6, f7, aa int32
	var aS, S, f8, f9, b7, b8, ga, b9, ca, be, at, gb, gc, bf, aT, bg int32
	var bh, aU, aV, bi, aW, bj, bk, gd, ge, cb, cc, aX, gf, aY, cd, ce int32
	var gg, cf, cg, gh, H, ch, gi, ci, gj, cj, gk, ck, gl, cl, gm, cm int32
	var gn, cn, gp, co, gq, cp, cq, cr, bl, cs, gr, gs, gt, ct, bm, gu int32
	var cu, gv, gw, cv, au, cw, cx, cy, cz, gx, gy, bn, gz, gA, gB, cA int32
	var cB, cC, cD, cE, cF, cG, gC, gD, gE, bo, gF, cH, gG, gH, gI, bp int32
	var gJ, gK, gL, gM, bq, gN, gO, cI, gP, gQ, w, br, gR, cJ, cK, gS int32
	var gT, gU, gV, gW, gX, cL, gY, cM, gZ, T, cN, g0, cO, ab, cP, g1 int32
	var g2, g3, cQ, cR, cS, cT, cU, g4, cV, g5, U, cW, g6, cX, ac, cY int32
	var g7, g8, g9, cZ, c0, c1, c2, c3, ha, bs, hb, V, c4, hc, c5, ad int32
	var c6, hd, he, hf, c7, c8, c9, da, bt, hg, hh, hi, F, db, dc, aZ int32
	var dd, ae, de, hj, hk, hl, df, dg, af, dh, hm, hn, ho, di, dj, dk int32
	var dl, dm, hp, x, hq, W, dn, hr, do, ag, dp, hs, ht, hu, dq, dr int32
	var ds, dt, av, hv, hw, hx, hy, q, aw, du, dv, dw, dx, G, dy, ah int32
	var dz, hz, hA, hB, dA, dB, ai, dC, hC, hD, hE, dD, dE, aj, dF, hF int32
	var hG, hH, dG, dH, ak, dI, hI, hJ, hK, dJ, dK, al, dL, hL, hM, hN int32
	var dM, dN, dO, dP, hO, hP, am, dQ, hQ, hR, an, dR, dS, bu, dT, hS int32
	var hT, hU, dU, dV, hV, hW, ao, hX, hY, hZ, X, dW, dX, dY, h0, h1 int32
	var ap, aq, dZ, d0, d1, d2, y, d3, d4, h2, h3, d5, d6, d7, h4, bv int32
	var a0, d8, N, d9, h5, h6, h7, ea, eb, z, bw, ec, h8, h9, ia, ed int32
	var ib, ic, id, ax, bx, ie, ig, ih, ii, O, ij, ay, ee, ef, ik, il int32
	var im, eg, eh, A, ei, by, ej, in, io, ip, ek, el, iq, ir, is, az int32
	var em, it, iu, iv, iw, P, ix, aA, en, iy, iz, iA, eo, ep, B, bz int32
	var eq, iB, iC, iD, er, iE, iF, iG, aB, bA, iH, iI, iJ, iK, Q, iL int32
	var aC, es, et, iM, iN, iO, eu, ev, u, ew, a1, ex, iP, iQ, iR, ey int32
	var ez, iS, iT, iU, eA, eB, iV, iW, iX, aD, eC, iY, iZ, i0, i1, R int32
	var i2, aE, eD, i3, i4, i5, eE, eF, eG, i6, i7, j, C, bB, eH, i8 int32
	var i9, ja, eI, jb, jc, jd, aF, bC, je, jf, jg, jh, I, ji, aG, jj int32
	var jk, jl, eJ, jm, jn, eK, eL, eM, eN, r, eO, aH, eP, jo, jp, jq int32
	var eQ, eR, jr, js, jt, eS, eT, ju, jv, jw, eU, eV, jx, jy, jz, aI int32
	var jA, eW, jB, jC, jD, J, jE, aJ, jF, jG, jH, eX, jI, jJ, eY, eZ int32
	var e0, e1, jK, jL, Y, jM, e2, jN, jO, jP, e3, e4, e5, e6, e7, jQ int32
	var jR, e, v, a2, e8, jS, jT, jU, e9, jV, jW, jX, fa, jY, jZ, j0 int32
	var aK, bD, j1, j2, j3, j4, K, j5, aL, j6, j7, j8, fb, j9, ka, fc int32
	var fd, fe, ff, s, fg, aM, fh, kb, kc, kd, fi, fj, ke, kf, kg, fk int32
	var fl, kh, ki, kj, fm, fn, kk, kl, km, aN, kn, fo, ko, kp, kq, L int32
	var kr, aO, ks, kt, ku, fp, kv, kw, fq, fr, fs, ft, kx, ky, Z, kz int32
	var fu, kA, kB, kC, fv, fw, fx, fy, ar, fz, kD, kE, kF, fA, fB, D int32
	var E, a3, a4, a5, k, f, l, n, fC, fD, g, h, i, fE, fF, aP int32
	var aQ, o, p, bE, fG, fH, fI, bF, bG, fJ, fK, kG, kH, kI, bH, bI int32
	var fL, fM, fN, fO, b, c, kJ, fP, kK, kL, bJ, fQ, a6, kM, fR, fS int32
	var kN, kO, kP, kQ, kR, kS, fT, bK int32
	var kT int64
	_, _, _, _, _, _, _, _, _, _, _ = f3, ij, ix, iL, i2, ji, jE, jM, j5, kr, kz
	fU = m.G0
	d = fU - 256
	m.G0 = d
	fV = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[40])))
	if bL == 0 {
		goto am
	}
	if bL != l0 {
		goto an
	}
	bK = 0
t:
	m.G0 = d + 256
	return bK
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM + 1
ao:
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[40]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[41]))) = aR
	a7 = 0
	if aR != 0 {
		goto ap
	}
	b = a7
	c = 1
a:
	kJ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[40])))
	if fP == 0 {
		goto aq
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[41])))
	if b^1|base.B2i32(kL == 0) != 0 {
		a6 = fP
		goto ar
	}
	bJ = m.G1
	Fn3230(m, bJ+11875, c, bJ+1058)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[40])))
	if fQ == 0 {
		goto h
	}
	a6 = fQ
ar:
	kM = m.G1
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[40]))) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fR {
		goto h
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fS
	if fS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
h:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[40])))
	if kS != 0 {
		goto as
	}
	fT = -1
at:
	bK = fT
	goto t
an:
	fW = m.G1
	fX = m.G6
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.Env.PyErr_SetString(m, fY, fW+100557)
	a = m.M
	bK = -1
	goto t
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + 1
au:
	bP = m.G1
	bQ = m.Env.PyImport_AddModuleRef(m, bP+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[42]))) = bQ
	if bQ == 0 {
		b = a7
		c = 1
		goto a
	}
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[43]))) = bS
	if bS == 0 {
		b = a7
		c = 1
		goto a
	}
	bT = 0
	a8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[40])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[42])))
	f1 = m.Env.PyObject_SetAttrString(m, fZ, a8+88571, f0)
	a = m.M
	if !(bT <= f1) {
		b = bT
		c = 1
		goto a
	}
	f2 = m.G7
	a9 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if a9&-65536 == 51314688 {
		goto av
	}
	bU = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(a9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(a9)>>(uint(bU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ba + 11880
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba + 58132
	bV = d + 48
	f3 = m.Env.PyOS_snprintf(m, bV, int32(200), ba+79590, d+bU)
	a = m.M
	bW = 1
	bb = 0
	f4 = m.Env.PyErr_WarnEx(m, bb, bV, bW)
	a = m.M
	if f4 < bb {
		b = bb
		c = bW
		goto a
	}
av:
	bX = 0
	f5 = m.G1
	bY = m.Env.PyTuple_New(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[44]))) = bY
	if bY == 0 {
		b = bX
		c = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+107423, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45]))) = b1
	if b1 == 0 {
		b = bZ
		c = 1
		goto a
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+107423, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[46]))) = b4
	if b4 == 0 {
		b = b2
		c = 1
		goto a
	}
	bc = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bc, int32(1541))
	a = m.M
	if t == bc {
		b = bc
		c = 1
		goto a
	}
	as = t + 16
	b5 = 0
	b6 = b5
	bd = b5
aw:
	f6 = m.G1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+274272+bd))))
	aa = b6
	aS = f7 | 65280
	S = bd + 1
ax:
	if aS&1 == 0 {
		goto ay
	}
	f8 = m.G1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+274272+S))))
	*(*uint8)(unsafe.Add(a, uint32(as+aa))) = uint8(f9)
	b7 = 1
	aU = aa + b7
	aV = S + b7
az:
	if 1541 <= uint32(aU) {
		goto aA
	}
	if aS&512 == 0 {
		b6 = aU
		bd = aV
		goto aw
	}
	aa = aU
	aS = int32(uint32(aS) >> 1)
	S = aV
	goto ax
aA:
	if aV != 1036 {
		goto aB
	}
	bi = 0
	aW = bi
	bj = bi
	bk = bi
aC:
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+273888+aW))))
	cb = ge & 63
	cc = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, as+bj, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	if aX == cc {
		aY = aX
		goto u
	}
	if uint32(bk) < 11 {
		aY = aX
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aY = gf
u:
	if aY != 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b = 0
	c = 1
	goto a
ay:
	b8 = S + 2
	ga = m.G1
	b9 = ga + 274272 + S
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	be = ca & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	if ca <= -1 {
		goto aE
	}
	bf = b8
	aT = at
	bg = be
w:
	bh = aT + 3
	if bh == 0 {
		goto aF
	}
	base.MemoryCopy(m, as+aa, as+(aa-(bg+aT))+-3, bh)
aF:
	aU = bh + aa
	aV = bf
	goto az
aE:
	if !(base.I32_extend8_s(at) < 0) {
		bf = b8
		aT = at & 31
		bg = at<<2&384 + be
		goto w
	}
	gb = m.G1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb+274272+S+2))))
	bf = S + 3
	aT = gc
	bg = at<<7&16256 + be
	goto w
x:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = fN
	c = fO
	goto a
aB:
	kG = m.G1
	kH = m.G6
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetString(m, kI, kG+78094)
	a = m.M
	bH = 1
	bI = 0
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		b = bI
		c = bH
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		b = bI
		c = bH
		goto a
	}
	fN = bI
	fO = bH
	goto x
aG:
	gh = m.G1
	H = as + cf
	ch = m.Env.PyBytes_FromStringAndSize(m, H, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[47]))) = ch
	if ch == 0 {
		goto g
	}
	gi = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, H+2, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[48]))) = ci
	if ci == 0 {
		goto g
	}
	gj = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, H+103, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[49]))) = cj
	if cj == 0 {
		goto g
	}
	gk = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, H+146, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[50]))) = ck
	if ck == 0 {
		goto g
	}
	gl = m.G1
	cl = m.Env.PyBytes_FromStringAndSize(m, H+208, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51]))) = cl
	if cl == 0 {
		goto g
	}
	gm = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, H+239, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[52]))) = cm
	if cm == 0 {
		goto g
	}
	gn = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, H+253, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[53]))) = cn
	if cn == 0 {
		goto g
	}
	gp = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, H+277, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[54]))) = co
	if co == 0 {
		goto g
	}
	gq = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, H+289, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[55]))) = cp
	if cp == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bl = 160
aH:
	cs = 1
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+935204+bl)))
	gt = m.Env.PyObject_Hash(m, gs)
	a = m.M
	if gt == -1 {
		goto aI
	}
	ct = bl + 4
	if ct == 580 {
		goto aJ
	}
	bl = ct
	goto aH
aD:
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg+935204+aW+160))) = aY
	cf = bj + cb
	cg = bk + 1
	if cg != 96 {
		aW = aW + 4
		bj = cf
		bk = cg
		goto aC
	}
	goto aG
g:
	bF = 1
	bG = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		b = bG
		c = bF
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK == 0 {
		fN = bG
		fO = bF
		goto x
	}
	b = bG
	c = bF
	goto a
aJ:
	bm = 0
	gu = m.G1
	cu = m.Env.PyLong_FromLong(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[56]))) = cu
	if cu == bm {
		b = bm
		c = cs
		goto a
	}
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv != 0 {
		goto e
	}
	gw = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	cv = 1
	au = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if au == 0 {
		goto aK
	}
	cw = m.G1
	cx = Fn3215(m, 0, cw+750240, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		bn = cx
		goto aL
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cz
	if cz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[57])))
	bn = gy
aL:
	if bn != 0 {
		cA = bn
		goto z
	}
aK:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto aN
	}
	b = cv
	c = 1
	goto a
aI:
	b = 0
	c = cs
	goto a
e:
	fI = 1
	b = fI
	c = fI
	goto a
z:
	cB = m.G1
	cC = 0
	cD = Fn3215(m, cA, cB+750328, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[58]))) = cD
	if cD == cC {
		goto aO
	}
	cE = m.G1
	cF = 0
	cG = Fn3215(m, cF, cE+750348, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[59]))) = cG
	if cG != 0 {
		goto aP
	}
aO:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC != 0 {
		goto e
	}
aP:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD != 0 {
		goto e
	}
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto e
	}
	bo = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[57])))
	cH = Fn3215(m, gF, bo+750928, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[60]))) = cH
	if cH != 0 {
		goto aQ
	}
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG != 0 {
		goto e
	}
aQ:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[61])))
	if gI == 0 {
		goto aR
	}
	bp = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[40])))
	gK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[62])))
	gL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[63])))
	gM = m.Env.PyObject_SetAttr(m, gJ, gK, gL)
	a = m.M
	if gM < 0 {
		goto e
	}
aR:
	bq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bq == 0 {
		goto e
	}
	gN = m.G1
	gO = m.Env.PyDict_GetItemString(m, bq, gN+11880)
	a = m.M
	if gO != 0 {
		goto aS
	}
	cI = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[40])))
	gQ = m.Env.PyDict_SetItemString(m, bq, cI+11880, gP)
	a = m.M
	if gQ < 0 {
		goto e
	}
aS:
	w = m.G1
	br = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67]))) = w + 935740
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68]))) = w + 935656
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))) = w + 935628
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gR
	cJ = 1
	cK = m.Env.PyTuple_FromArray(m, d+48, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71]))) = cK
	if cK != 0 {
		goto aT
	}
	b = cJ
	c = 1
	goto a
aN:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[57])))
	cA = gB
	goto z
aT:
	gS = Fn3216(m)
	a = m.M
	if gS < 0 {
		goto e
	}
	gT = Fn3217(m)
	a = m.M
	if gT < 0 {
		goto e
	}
	gU = Fn3218(m)
	a = m.M
	if gU < 0 {
		goto e
	}
	gV = Fn3219(m)
	a = m.M
	if gV < 0 {
		goto e
	}
	gW = Fn3220(m)
	a = m.M
	if gW < 0 {
		goto e
	}
	gX = Fn3221(m)
	a = m.M
	if gX < 0 {
		goto e
	}
	cL = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gY
	cM = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[73])))
	T = Fn3222(m, gZ, d+48, cM)
	a = m.M
	if T == 0 {
		b = cM
		c = 1
		goto a
	}
	cN = 1
	g0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[72])))
	ab = Fn3223(m, T, cO)
	a = m.M
	if ab == 0 {
		D = cN
		E = T
		goto f
	}
	cP = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[41])))
	g3 = m.Env.PyDict_SetItem(m, g2, cO, ab)
	a = m.M
	if g3 < cP {
		k = cN
		f = T
		l = cP
		n = ab
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g4
	cV = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[75])))
	U = Fn3222(m, g5, d+48, cV)
	a = m.M
	if U != 0 {
		goto aU
	}
	b = cV
	c = 2
	goto a
d:
	bE = 1
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fG {
		b = bE
		c = o
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fH
	if fH != 0 {
		b = bE
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = bE
	c = o
	goto a
i:
	if aQ != 0 {
		o = aP
		p = aQ
		goto d
	}
	b = 1
	c = aP
	goto a
c:
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fE {
		aP = g
		aQ = h
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fF
	if fF != 0 {
		aP = g
		aQ = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = g
	aQ = h
	goto i
b:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if n == 0 {
		aP = k
		aQ = l
		goto i
	}
	g = k
	h = l
	i = n
	goto c
j:
	k = a3
	f = a4
	l = a5
	n = 0
	goto b
f:
	a3 = D
	a4 = E
	a5 = 0
	goto j
aU:
	cW = 2
	g6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[74])))
	ac = Fn3223(m, U, cX)
	a = m.M
	if ac == 0 {
		D = cW
		E = U
		goto f
	}
	cY = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[41])))
	g9 = m.Env.PyDict_SetItem(m, g8, cX, ac)
	a = m.M
	if g9 < cY {
		k = cW
		f = U
		l = cY
		n = ac
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	c3 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	bs = 1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[77])))
	V = Fn3222(m, hb, d+48, bs)
	a = m.M
	if V == 0 {
		b = bs
		c = 3
		goto a
	}
	c4 = 3
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[76])))
	ad = Fn3223(m, V, c5)
	a = m.M
	if ad == 0 {
		D = c4
		E = V
		goto f
	}
	c6 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[41])))
	hf = m.Env.PyDict_SetItem(m, he, c5, ad)
	a = m.M
	if hf < c6 {
		k = c4
		f = V
		l = c6
		n = ad
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	bt = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[80])))
	F = Fn3222(m, hi, d+48, 2)
	a = m.M
	if F == 0 {
		b = bs
		c = 4
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[79])))
	aZ = 4
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[78])))
	ae = Fn3223(m, F, dd)
	a = m.M
	if ae == 0 {
		D = aZ
		E = F
		goto f
	}
	de = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[41])))
	hl = m.Env.PyDict_SetItem(m, hk, dd, ae)
	a = m.M
	if hl < de {
		k = aZ
		f = F
		l = de
		n = ae
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	af = Fn3223(m, F, dc)
	a = m.M
	if af == 0 {
		D = aZ
		E = F
		goto f
	}
	dh = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[41])))
	ho = m.Env.PyDict_SetItem(m, hn, dc, af)
	a = m.M
	if ho < dh {
		k = aZ
		f = F
		l = dh
		n = af
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto J
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	dm = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hp
	x = 1
	hq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[82])))
	W = Fn3222(m, hq, d+48, x)
	a = m.M
	if W == 0 {
		b = x
		c = 8
		goto a
	}
	dn = 8
	hr = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[81])))
	ag = Fn3223(m, W, do)
	a = m.M
	if ag == 0 {
		D = dn
		E = W
		goto f
	}
	dp = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[41])))
	hu = m.Env.PyDict_SetItem(m, ht, do, ag)
	a = m.M
	if hu < dp {
		k = dn
		f = W
		l = dp
		n = ag
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	ds = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	av = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hx
	kT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = kT
	hy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[87])))
	q = Fn3222(m, hy, d+48, 5)
	a = m.M
	if q == 0 {
		b = x
		c = 9
		goto a
	}
	aw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[88])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[86])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[85])))
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[84])))
	G = 9
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[83])))
	ah = Fn3223(m, q, dy)
	a = m.M
	if ah == 0 {
		D = G
		E = q
		goto f
	}
	dz = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[41])))
	hB = m.Env.PyDict_SetItem(m, hA, dy, ah)
	a = m.M
	if hB < dz {
		k = G
		f = q
		l = dz
		n = ah
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dA {
		goto M
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB
	if dB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ai = Fn3223(m, q, dx)
	a = m.M
	if ai == 0 {
		D = G
		E = q
		goto f
	}
	dC = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[41])))
	hE = m.Env.PyDict_SetItem(m, hD, dx, ai)
	a = m.M
	if hE < dC {
		k = G
		f = q
		l = dC
		n = ai
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	aj = Fn3223(m, q, dw)
	a = m.M
	if aj == 0 {
		D = G
		E = q
		goto f
	}
	dF = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[41])))
	hH = m.Env.PyDict_SetItem(m, hG, dw, aj)
	a = m.M
	if hH < dF {
		k = G
		f = q
		l = dF
		n = aj
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ak = Fn3223(m, q, dv)
	a = m.M
	if ak == 0 {
		D = G
		E = q
		goto f
	}
	dI = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[41])))
	hK = m.Env.PyDict_SetItem(m, hJ, dv, ak)
	a = m.M
	if hK < dI {
		k = G
		f = q
		l = dI
		n = ak
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	al = Fn3223(m, q, du)
	a = m.M
	if al == 0 {
		D = G
		E = q
		goto f
	}
	dL = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[41])))
	hN = m.Env.PyDict_SetItem(m, hM, du, al)
	a = m.M
	if hN < dL {
		k = G
		f = q
		l = dL
		n = al
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dM {
		goto Q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dN
	if dN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[76])))
	am = Fn3224(m, hP)
	a = m.M
	if am == 0 {
		b = x
		c = 13
		goto a
	}
	dQ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[89])))
	hR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[44])))
	an = Fn3225(m, am, hQ, hR)
	a = m.M
	if an == 0 {
		a3 = 13
		a4 = am
		a5 = 0
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	bu = 0
	dT = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[41])))
	hT = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[90])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, an)
	a = m.M
	if !(bu <= hU) {
		g = 13
		h = bu
		i = an
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[76])))
	ao = Fn3224(m, hW)
	a = m.M
	if ao == 0 {
		b = x
		c = 16
		goto a
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[91])))
	hZ = m.G5
	X = Fn3225(m, ao, hY, hZ)
	a = m.M
	if X == 0 {
		g = 16
		h = bu
		i = ao
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	dY = 16
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[90])))
	ap = Fn3224(m, h1)
	a = m.M
	if ap == 0 {
		k = dY
		f = X
		l = 0
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	aq = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if aq == 0 {
		k = dY
		f = X
		l = 0
		n = ap
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto W
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	y = Fn3226(m, aq)
	a = m.M
	if y == 0 {
		o = 15
		p = aq
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d3 {
		goto X
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d4
	if d4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G13
	if h2 != h3 {
		goto aV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if d5 <= 1073741823 {
		goto aW
	}
	N = y
k:
	d9 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[41])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[92])))
	h7 = m.Env.PyDict_SetItem(m, h5, h6, N)
	a = m.M
	if 0 <= h7 {
		goto aX
	}
	o = 14
	p = N
	goto d
Y:
	if 1073741823 < bv {
		N = a0
		goto k
	}
	d8 = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d8
	if d8 != 0 {
		N = a0
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = a0
	goto k
aV:
	d7 = m.Env.PySequence_Tuple(m, y)
	a = m.M
	if d7 != 0 {
		goto aY
	}
	g = 14
	h = 0
	i = y
	goto c
aW:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	bv = d6
	a0 = y
	goto Y
aY:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = h4
	a0 = d7
	goto Y
aX:
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ea {
		goto Z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eb
	if eb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = x
		c = 21
		goto a
	}
	bw = 21
	ec = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[70])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[93])))
	ia = m.Env.PyDict_SetItem(m, z, h8, h9)
	a = m.M
	if ia < 0 {
		o = bw
		p = z
		goto d
	}
	ed = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[94])))
	ic = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[95])))
	id = m.Env.PyDict_SetItem(m, z, ib, ic)
	a = m.M
	if id < 0 {
		o = bw
		p = z
		goto d
	}
	ax = m.G1
	bx = 0
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[96])))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[97])))
	ih = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
	ii = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[98])))
	O = Fn3227(m, ax+750112, bx, ie, bx, ig, ih, ii)
	a = m.M
	if O == bx {
		o = bw
		p = z
		goto d
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = z
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	ee = 0
	ef = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[41])))
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[96])))
	im = m.Env.PyDict_SetItem(m, ik, il, O)
	a = m.M
	if !(ee <= im) {
		g = 21
		h = ee
		i = O
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		b = x
		c = 32
		goto a
	}
	ei = 0
	by = 32
	ej = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[99])))
	io = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[93])))
	ip = m.Env.PyDict_SetItem(m, A, in, io)
	a = m.M
	if ip < ei {
		g = by
		h = ei
		i = A
		goto c
	}
	ek = 0
	el = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	ir = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[93])))
	is = m.Env.PyDict_SetItem(m, A, iq, ir)
	a = m.M
	if is < ek {
		g = by
		h = ek
		i = A
		goto c
	}
	az = m.G1
	em = 0
	it = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100])))
	iu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[97])))
	iv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[41])))
	iw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	P = Fn3227(m, az+750128, em, it, em, iu, iv, iw)
	a = m.M
	if P == 0 {
		g = by
		h = 0
		i = A
		goto c
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = A
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	en = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[41])))
	iz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[100])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, P)
	a = m.M
	if !(0 <= iA) {
		o = 32
		p = P
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		b = x
		c = 39
		goto a
	}
	bz = 39
	eq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[102])))
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[103])))
	iD = m.Env.PyDict_SetItem(m, B, iB, iC)
	a = m.M
	if iD < 0 {
		o = bz
		p = B
		goto d
	}
	er = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[94])))
	iF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[104])))
	iG = m.Env.PyDict_SetItem(m, B, iE, iF)
	a = m.M
	if iG < 0 {
		o = bz
		p = B
		goto d
	}
	aB = m.G1
	bA = 0
	iH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[105])))
	iI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[97])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[41])))
	iK = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	Q = Fn3227(m, aB+750144, bA, iH, bA, iI, iJ, iK)
	a = m.M
	if Q == bA {
		o = bz
		p = B
		goto d
	}
	iL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = B
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
	if aC == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	es = 0
	et = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[41])))
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[105])))
	iO = m.Env.PyDict_SetItem(m, iM, iN, Q)
	a = m.M
	if !(es <= iO) {
		g = 39
		h = es
		i = Q
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		b = x
		c = 53
		goto a
	}
	ew = 0
	a1 = 53
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[107])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[83])))
	iR = m.Env.PyDict_SetItem(m, u, iP, iQ)
	a = m.M
	if iR < ew {
		g = a1
		h = ew
		i = u
		goto c
	}
	ey = 0
	ez = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[70])))
	iT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[93])))
	iU = m.Env.PyDict_SetItem(m, u, iS, iT)
	a = m.M
	if iU < ey {
		g = a1
		h = ey
		i = u
		goto c
	}
	eA = 0
	eB = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[94])))
	iW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	iX = m.Env.PyDict_SetItem(m, u, iV, iW)
	a = m.M
	if iX < eA {
		g = a1
		h = eA
		i = u
		goto c
	}
	aD = m.G1
	eC = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[97])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[109])))
	R = Fn3227(m, aD+750160, eC, iY, eC, iZ, i0, i1)
	a = m.M
	if R == 0 {
		g = a1
		h = 0
		i = u
		goto c
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	if aE == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	eD = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[41])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[108])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, R)
	a = m.M
	if !(0 <= i5) {
		o = 53
		p = R
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	eG = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[110])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[97])))
	j = Fn3228(m, i6, i7)
	a = m.M
	if j == 0 {
		b = x
		c = 61
		goto a
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		o = 62
		p = j
		goto d
	}
	bB = 62
	eH = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[107])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[83])))
	ja = m.Env.PyDict_SetItem(m, C, i8, i9)
	a = m.M
	if ja < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	eI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[94])))
	jc = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[95])))
	jd = m.Env.PyDict_SetItem(m, C, jb, jc)
	a = m.M
	if jd < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	aF = m.G1
	bC = 0
	je = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[111])))
	jf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[97])))
	jg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	I = Fn3227(m, aF+750176, bC, je, bC, jf, jg, jh)
	a = m.M
	if I == bC {
		g = bB
		h = j
		i = C
		goto c
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = C
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	if aG == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	jj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jk = m.G9
	jl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[113])))
	if jj != jk {
		goto aZ
	}
	jm = m.Env.PyDict_SetItem(m, j, eJ, I)
	a = m.M
	eK = jm
a0:
	eL = 0
	if eL <= eK {
		goto a1
	}
	k = 62
	f = I
	l = j
	n = eL
	goto b
aZ:
	jn = m.Env.PyObject_SetItem(m, j, eJ, I)
	a = m.M
	eK = jn
	goto a0
a1:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto ae
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		o = 65
		p = j
		goto d
	}
	eO = 0
	aH = 65
	eP = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[114])))
	jp = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[86])))
	jq = m.Env.PyDict_SetItem(m, r, jo, jp)
	a = m.M
	if jq < eO {
		k = aH
		f = r
		l = j
		n = eO
		goto b
	}
	eQ = 0
	eR = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[115])))
	js = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[85])))
	jt = m.Env.PyDict_SetItem(m, r, jr, js)
	a = m.M
	if jt < eQ {
		k = aH
		f = r
		l = j
		n = eQ
		goto b
	}
	eS = 0
	eT = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[116])))
	jv = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[88])))
	jw = m.Env.PyDict_SetItem(m, r, ju, jv)
	a = m.M
	if jw < eS {
		k = aH
		f = r
		l = j
		n = eS
		goto b
	}
	eU = 0
	eV = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[94])))
	jy = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[95])))
	jz = m.Env.PyDict_SetItem(m, r, jx, jy)
	a = m.M
	if jz < eU {
		k = aH
		f = r
		l = j
		n = eU
		goto b
	}
	aI = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[117])))
	eW = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[97])))
	jC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[41])))
	jD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[118])))
	J = Fn3227(m, aI+750192, 8, jA, eW, jB, jC, jD)
	a = m.M
	if J == eW {
		a3 = aH
		a4 = r
		a5 = j
		goto j
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	jF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jG = m.G9
	jH = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[119])))
	if jF != jG {
		goto a2
	}
	jI = m.Env.PyDict_SetItem(m, j, eX, J)
	a = m.M
	eY = jI
a3:
	if 0 <= eY {
		goto a4
	}
	g = 65
	h = j
	i = J
	goto c
a2:
	jJ = m.Env.PyObject_SetItem(m, j, eX, J)
	a = m.M
	eY = jJ
	goto a3
a4:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto af
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	e1 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[110])))
	jL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[44])))
	Y = Fn3229(m, jK, jL, j)
	a = m.M
	if Y == 0 {
		o = 61
		p = j
		goto d
	}
	jM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	e2 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[41])))
	jO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[110])))
	jP = m.Env.PyDict_SetItem(m, jN, jO, Y)
	a = m.M
	if !(0 <= jP) {
		g = 61
		h = j
		i = Y
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	e7 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[120])))
	jR = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[97])))
	e = Fn3228(m, jQ, jR)
	a = m.M
	if e == 0 {
		b = x
		c = 74
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		o = 75
		p = e
		goto d
	}
	a2 = 75
	e8 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[107])))
	jT = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[83])))
	jU = m.Env.PyDict_SetItem(m, v, jS, jT)
	a = m.M
	if jU < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	e9 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[70])))
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[93])))
	jX = m.Env.PyDict_SetItem(m, v, jV, jW)
	a = m.M
	if jX < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	fa = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[94])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[95])))
	j0 = m.Env.PyDict_SetItem(m, v, jY, jZ)
	a = m.M
	if j0 < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	aK = m.G1
	bD = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[97])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	K = Fn3227(m, aK+750208, bD, j1, bD, j2, j3, j4)
	a = m.M
	if K == bD {
		g = a2
		h = e
		i = v
		goto c
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = v
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	if aL == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[113])))
	if j6 != j7 {
		goto a5
	}
	j9 = m.Env.PyDict_SetItem(m, e, fb, K)
	a = m.M
	fc = j9
a6:
	fd = 0
	if fd <= fc {
		goto a7
	}
	k = 75
	f = K
	l = e
	n = fd
	goto b
a5:
	ka = m.Env.PyObject_SetItem(m, e, fb, K)
	a = m.M
	fc = ka
	goto a6
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto ai
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		o = 78
		p = e
		goto d
	}
	fg = 0
	aM = 78
	fh = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[114])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[86])))
	kd = m.Env.PyDict_SetItem(m, s, kb, kc)
	a = m.M
	if kd < fg {
		k = aM
		f = s
		l = e
		n = fg
		goto b
	}
	fi = 0
	fj = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[115])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[85])))
	kg = m.Env.PyDict_SetItem(m, s, ke, kf)
	a = m.M
	if kg < fi {
		k = aM
		f = s
		l = e
		n = fi
		goto b
	}
	fk = 0
	fl = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[116])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[88])))
	kj = m.Env.PyDict_SetItem(m, s, kh, ki)
	a = m.M
	if kj < fk {
		k = aM
		f = s
		l = e
		n = fk
		goto b
	}
	fm = 0
	fn = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[94])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[95])))
	km = m.Env.PyDict_SetItem(m, s, kk, kl)
	a = m.M
	if km < fm {
		k = aM
		f = s
		l = e
		n = fm
		goto b
	}
	aN = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	fo = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[97])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[41])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	L = Fn3227(m, aN+750224, 8, kn, fo, ko, kp, kq)
	a = m.M
	if L == fo {
		a3 = aM
		a4 = s
		a5 = e
		goto j
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = s
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = m.G9
	ku = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[119])))
	if ks != kt {
		goto a8
	}
	kv = m.Env.PyDict_SetItem(m, e, fp, L)
	a = m.M
	fq = kv
a9:
	if 0 <= fq {
		goto ba
	}
	g = 78
	h = e
	i = L
	goto c
a8:
	kw = m.Env.PyObject_SetItem(m, e, fp, L)
	a = m.M
	fq = kw
	goto a9
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	ft = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[120])))
	ky = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[44])))
	Z = Fn3229(m, kx, ky, e)
	a = m.M
	if Z == 0 {
		o = 74
		p = e
		goto d
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	fu = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[41])))
	kB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[120])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, Z)
	a = m.M
	if !(0 <= kC) {
		g = 74
		h = e
		i = Z
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto ak
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		goto al
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		goto e
	}
	fz = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[41])))
	kE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[125])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, ar)
	a = m.M
	if !(0 <= kF) {
		o = 1
		p = ar
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fA {
		goto h
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fB
	if fB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto h
aq:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN != 0 {
		goto h
	}
	kO = m.G1
	kP = m.G3
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+11875)
	a = m.M
	goto h
as:
	fT = 0
	goto at
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79237)
	a = m.M
	return 0
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, gX, b, gY, be, bf, cd, gZ, g0, V, a4, g1, g2, g3, a5, ce int32
	var ar, g4, cf, g5, cg, g6, a6, g7, g8, g9, ch, ci, ha, r, cj, hb int32
	var bg, hc, as, ck, cl, hd, he, hf, cm, C, hg, cn, hh, co, hi, hj int32
	var s, cp, cq, cr, hk, bh, hl, at, cs, ct, hm, hn, ho, cu, D, hp int32
	var hq, bi, bj, cv, cw, cx, cy, au, X, cz, cA, av, cB, cC, cD, cE int32
	var hr, hs, bk, bl, cF, cG, cH, cI, aw, cJ, Y, cK, t, cL, cM, cN int32
	var cO, cP, cQ, a7, bm, ht, hu, hv, hw, cR, cS, cT, cU, cV, cW, cX int32
	var hx, bn, hy, ax, cY, cZ, hz, hA, hB, c0, c1, E, hC, c2, hD, c3 int32
	var hE, hF, u, c4, c5, c6, hG, bo, hH, ay, c7, c8, hI, hJ, hK, c9 int32
	var F, hL, hM, bp, bq, da, db, dc, dd, Z, az, de, df, aA, dg, dh int32
	var di, dj, hN, hO, br, bs, dk, dl, dm, dn, aa, do, aB, dp, v, dq int32
	var dr, ds, dt, du, dv, a8, hP, hQ, hR, hS, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hT, bt, hU, aC, dG, dH, hV, hW, hX, dI, G, hY int32
	var dJ, hZ, dK, h0, h1, w, dL, dM, dN, h2, bu, h3, aD, dO, dP, h4 int32
	var h5, h6, dQ, H, h7, h8, bv, bw, dR, dS, dT, dU, aE, ab, dV, dW int32
	var aF, dX, dY, dZ, d0, h9, ia, bx, by, d1, d2, d3, d4, aG, d5, bz int32
	var d6, x, d7, d8, d9, ea, bA, ib, ic, id, ie, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, ig, ih, J, ii, ij, bB, bC, el, em, en, eo int32
	var bD, ep, aH, eq, ac, er, es, ik, il, c, et, eu, im, ev, ew, ex int32
	var in, ey, io, ip, iq, K, ir, ez, is, eA, it, iu, y, eB, eC, iv int32
	var iw, L, ix, iy, bE, bF, eD, eE, eF, eG, eH, aI, bG, eI, aJ, eJ int32
	var eK, iz, iA, bH, bI, eL, eM, eN, eO, eP, aK, bJ, eQ, z, eR, eS int32
	var eT, eU, eV, iB, iC, iD, iE, eW, eX, eY, eZ, iF, iG, N, iH, e0 int32
	var iI, e1, iJ, iK, A, e2, e3, iL, iM, O, iN, iO, bK, bL, e4, e5 int32
	var e6, e7, e8, aL, bM, e9, aM, fa, fb, iP, iQ, bN, bO, fc, fd, fe int32
	var ff, fg, aN, bP, fh, B, fi, fj, fk, fl, fm, iR, iS, iT, iU, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, iV, iW, P, iX, iY, bQ, bR, fw int32
	var fx, fy, fz, bS, fA, aO, fB, ad, fC, fD, iZ, i0, d, fE, fF, i1 int32
	var fG, fH, i2, fI, i3, i4, i5, Q, i6, fJ, i7, fK, i8, i9, i, fL int32
	var fM, ja, jb, R, jc, jd, bT, bU, fN, fO, fP, fQ, aP, fR, bV, fS int32
	var aQ, fT, fU, je, jf, bW, bX, fV, fW, fX, fY, aR, fZ, bY, f0, h int32
	var f1, f2, f3, f4, jg, jh, ji, jj, f5, f6, f7, f8, f9, W, ga, jk int32
	var jl, S, jm, gb, jn, gc, jo, jp, n, gd, ge, gf, jq, jr, T, js int32
	var jt, bZ, b0, gg, gh, gi, gj, aS, b1, gk, gl, aT, gm, gn, ju, jv int32
	var b2, b3, gp, gq, gr, gs, b4, gt, gu, aU, I, gv, gw, gx, gy, aV int32
	var b5, b6, b7, gz, ae, af, ag, ah, gA, gB, gC, gD, b8, b9, ca, ai int32
	var aj, ak, al, gE, gF, am, an, ao, gG, gH, cb, gI, aW, aX, aY, a9 int32
	var ba, bb, bc, gJ, gK, aZ, a0, a1, a2, o, p, q, gL, gM, ap, aq int32
	var j, k, l, gN, e, f, g, gO, gP, gQ, gR, gS, gT, U, bd, gU int32
	var gV, gW, a3 int32
	var jw int64
	_, _ = g3, g9
	cc = 0
	gX = m.G0
	b = gX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	gY = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jw
	if l3 == cc {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto d
	}
	if be == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 78722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 107423
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+106803, b)
	a = m.M
d:
	gW = m.G1
	Fn4497(m, gW+78694, 142, gW+1938)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 64
	return a3
A:
	if r == 0 {
		goto a3
	}
	cj = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[129])))
	hc = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bg, hc)
	a = m.M
	if as == 0 {
		goto a4
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		C = as
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
	C = as
B:
	hg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[130])))
	hh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if co == 0 {
		goto a5
	}
	hi = m.T0[co].(func(*base.Module, int32, int32) int32)(m, C, cn)
	a = m.M
	s = hi
a6:
	if s == 0 {
		gI = C
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cr = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[128])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131])))
	hl = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bh, hl)
	a = m.M
	if at == 0 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cs {
		D = at
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cs + 1
	D = at
E:
	hp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hq = m.G32
	if hp == hq {
		goto a8
	}
	au = D
	X = 0
	cz = b + 60
	cA = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	av = Fn4495(m, au, cz, cA)
	a = m.M
	if X == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if av == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hs = m.G32
	if hr == hs {
		goto ba
	}
	aw = s
	cJ = b + 60
	Y = 0
	cK = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn4495(m, aw, cJ, cK)
	a = m.M
	if Y == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	a7 = 0
	bm = 145
	if t == a7 {
		ap = a7
		aq = bm
		goto e
	}
	ht = m.G26
	if t == ht {
		goto I
	}
	hu = m.G14
	if t == hu {
		goto I
	}
	hv = m.G5
	if t != hv {
		goto bc
	}
I:
	hw = m.G26
	cU = base.B2i32(t == hw)
bd:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if cU != 0 {
		goto be
	}
	cX = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[128])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[129])))
	hy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bn, hy)
	a = m.M
	if ax == 0 {
		goto bf
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cY {
		E = ax
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY + 1
	E = ax
K:
	hC = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[130])))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if c3 == 0 {
		goto bg
	}
	hE = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, E, c2)
	a = m.M
	u = hE
bh:
	if u == 0 {
		gI = E
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	c6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[128])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[132])))
	hH = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bo, hH)
	a = m.M
	if ay == 0 {
		goto bi
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		F = ay
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7 + 1
	F = ay
M:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G32
	if hL == hM {
		goto bj
	}
	Z = 0
	az = F
	de = b + 60
	df = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aA = Fn4495(m, az, de, df)
	a = m.M
	if Z == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto p
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aA == 0 {
		goto q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G32
	if hN == hO {
		goto bl
	}
	aa = 0
	do = b + 60
	aB = u
	dp = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	v = Fn4495(m, aB, do, dp)
	a = m.M
	if aa == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
O:
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	a8 = 0
	if v == a8 {
		gM = a8
		goto Q
	}
	hP = m.G26
	if v == hP {
		goto R
	}
	hQ = m.G14
	if v == hQ {
		goto R
	}
	hR = m.G5
	if v != hR {
		goto bn
	}
R:
	hS = m.G26
	dy = base.B2i32(v == hS)
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if dy == 0 {
		goto bp
	}
be:
	dB = 0
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < dD {
		b6 = dB
		b7 = dC
		goto T
	}
	dE = m.G26
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD + 1
	b6 = dB
	b7 = dE
T:
	e = 0
	f = b6
	g = b7
a:
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if f == 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gQ {
		goto s
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gR
	if gR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if e == 0 {
		U = g
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gS {
		U = g
		goto i
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	if gT != 0 {
		U = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = g
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd == 0 {
		a3 = U
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gU {
		a3 = U
		goto h
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	if gV != 0 {
		a3 = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	a3 = U
	goto h
bq:
	ha = m.Env.PyObject_GetAttr(m, ar, cf)
	a = m.M
	r = ha
	goto A
br:
	if V == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	g4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[127])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cg == 0 {
		goto bq
	}
	g6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, ar, cf)
	a = m.M
	r = g6
	goto A
y:
	if l2 != 1 {
		goto a2
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	ar = a5
	goto t
z:
	gZ = m.G1
	g0 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+78722)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g0 < 0 {
		goto br
	}
	if l2 != 0 {
		ar = V
		goto t
	}
	if V != 0 {
		ar = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 78722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 107423
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+106803, b+32)
	a = m.M
	goto d
a1:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	goto z
b:
	gN = m.G1
	Fn4497(m, gN+78694, l, gN+1938)
	a = m.M
	e = j
	f = k
	g = 0
	goto a
e:
	j = ap
	k = 0
	l = aq
	goto b
Q:
	ap = gM
	aq = 145
	goto e
V:
	gM = 0
	goto Q
c:
	gL = m.G1
	Fn4497(m, gL+78694, q, gL+1938)
	a = m.M
	e = o
	f = p
	g = 0
	goto a
f:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aZ
	p = a1
	q = a2
	goto c
W:
	gJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gJ {
		o = a9
		p = bb
		q = bc
		goto c
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gK
	if gK != 0 {
		o = a9
		p = bb
		q = bc
		goto c
	}
	aZ = a9
	a0 = ba
	a1 = bb
	a2 = bc
	goto f
g:
	a9 = 0
	ba = aW
	bb = aX
	bc = aY
	goto W
C:
	aW = gI
	aX = 0
	aY = 145
	goto g
j:
	gG = *(*int32)(unsafe.Add(a, uint32(am)))
	if gG <= 1073741823 {
		goto bu
	}
	o = 0
	p = an
	q = ao
	goto c
n:
	am = s
	an = 0
	ao = 145
	goto j
k:
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		o = ai
		p = ak
		q = al
		goto c
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF == 0 {
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = al
		goto f
	}
	o = ai
	p = ak
	q = al
	goto c
u:
	ai = 0
	aj = b8
	ak = b9
	al = ca
	goto k
X:
	b8 = gC
	b9 = gD
	ca = 145
	goto u
a3:
	cT = m.G1
	Fn4497(m, cT+78694, 144, cT+1938)
	a = m.M
	U = 0
	goto i
a4:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bv
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cl, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cm = Fn4500(m, bg)
	a = m.M
	if cm == 0 {
		goto V
	}
	C = cm
	goto B
a5:
	hj = m.Env.PyObject_GetAttr(m, C, cn)
	a = m.M
	s = hj
	goto a6
a7:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, ct, hn)
	a = m.M
	if ho == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn4500(m, bh)
	a = m.M
	if cu == 0 {
		goto n
	}
	D = cu
	goto E
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cv + 1
bx:
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cw + 1
by:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	au = bi
	X = bj
	cz = b + 56
	cA = 2
	goto a9
ba:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cF + 1
bz:
	cG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cG + 1
bA:
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aw = bk
	cJ = b + 56
	Y = bl
	cK = 2
	goto bb
bc:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cR <= cS {
		cU = cS
		goto bd
	}
	gC = t
	gD = cR
	goto X
l:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		o = ae
		p = ag
		q = ah
		goto c
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB == 0 {
		aZ = ae
		a0 = af
		a1 = ag
		a2 = ah
		goto f
	}
	o = ae
	p = ag
	q = ah
	goto c
q:
	gz = 0
	ae = gz
	af = u
	ag = gz
	ah = 146
	goto l
bp:
	dF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[128])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[129])))
	hU = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bt, hU)
	a = m.M
	if aC == 0 {
		goto bB
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		G = aC
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG + 1
	G = aC
aa:
	hY = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[133])))
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dK == 0 {
		goto bC
	}
	h0 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, G, dJ)
	a = m.M
	w = h0
bD:
	if w != 0 {
		goto bE
	}
	aW = G
	aX = 0
	aY = 149
	goto g
bf:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cZ, hA)
	a = m.M
	if hB == 0 {
		ap = a7
		aq = bm
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = 0
	c1 = Fn4500(m, bn)
	a = m.M
	if c1 == c0 {
		j = a7
		k = c0
		l = bm
		goto b
	}
	E = c1
	goto K
bg:
	hF = m.Env.PyObject_GetAttr(m, E, c2)
	a = m.M
	u = hF
	goto bh
bi:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	hI = m.G20
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, c8, hJ)
	a = m.M
	if hK == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn4500(m, bo)
	a = m.M
	if c9 == 0 {
		goto q
	}
	F = c9
	goto M
bj:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < db {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = db + 1
bI:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	Z = bq
	az = bp
	de = b + 56
	df = 2
	goto bk
bl:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk + 1
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	aa = bs
	do = b + 56
	aB = br
	dp = 2
	goto bm
bn:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dx < dw {
		gC = v
		gD = dw
		goto X
	}
	dy = dx
	goto bo
v:
	ap = b5
	aq = 149
	goto e
bB:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bL
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dH, hW)
	a = m.M
	if hX == 0 {
		b5 = a8
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dI = Fn4500(m, bt)
	a = m.M
	if dI == 0 {
		b5 = a8
		goto v
	}
	G = dI
	goto aa
bC:
	h1 = m.Env.PyObject_GetAttr(m, G, dJ)
	a = m.M
	w = h1
	goto bD
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	dN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[128])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[132])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bu, h3)
	a = m.M
	if aD == 0 {
		goto bM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		H = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO + 1
	H = aD
ae:
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h8 = m.G32
	if h7 == h8 {
		goto bN
	}
	aE = H
	ab = 0
	dV = b + 60
	dW = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	aF = Fn4495(m, aE, dV, dW)
	a = m.M
	if ab == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		goto w
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	if aF == 0 {
		goto x
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ia = m.G32
	if h9 == ia {
		goto bP
	}
	aG = w
	d5 = b + 60
	bz = 0
	d6 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	x = Fn4495(m, aG, d5, d6)
	a = m.M
	Fn4479(m, bz)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		goto ag
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d9 {
		goto ah
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea
	if ea != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bA = 0
	if x == bA {
		b5 = bA
		goto v
	}
	ib = m.G26
	if x == ib {
		goto ai
	}
	ic = m.G14
	if x == ic {
		goto ai
	}
	id = m.G5
	if x != id {
		goto bR
	}
ai:
	ie = m.G26
	ed = base.B2i32(x == ie)
bS:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if ed == 0 {
		goto bT
	}
	eg = 0
	eh = m.G14
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		b6 = eg
		b7 = eh
		goto T
	}
	ej = m.G14
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei + 1
	e = 0
	f = eg
	g = ej
	goto a
x:
	am = w
	an = 0
	ao = 149
	goto j
bM:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bU
	}
	h4 = m.G20
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dP, h5)
	a = m.M
	if h6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dQ = Fn4500(m, bu)
	a = m.M
	if dQ == 0 {
		goto x
	}
	H = dQ
	goto ae
bN:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dR + 1
bV:
	dS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dS + 1
bW:
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	aE = bv
	ab = bw
	dV = b + 56
	dW = 2
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto al
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	aG = bx
	d5 = b + 56
	bz = by
	d6 = 2
	goto bQ
bR:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eb <= ec {
		ed = ec
		goto bS
	}
	b8 = x
	b9 = eb
	ca = 149
	goto u
bT:
	ek = 151
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[131])))
	J = Fn4490(m, ih)
	a = m.M
	if J == 0 {
		ap = bA
		aq = ek
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ij = m.G32
	if ii == ij {
		goto bZ
	}
	bD = 0
	ep = b + 60
	aH = J
	eq = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	ac = Fn4495(m, aH, ep, eq)
	a = m.M
	Fn4479(m, bD)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		goto am
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if ac != 0 {
		goto b1
	}
	ap = 0
	aq = ek
	goto e
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < el {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = el + 1
b2:
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto an
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	bD = bC
	ep = b + 56
	aH = bB
	eq = 2
	goto b0
b1:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[134])))
	c = Fn4607(m, ac, il)
	a = m.M
	if c == 0 {
		b8 = ac
		b9 = 0
		ca = 151
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ao
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	im = m.G5
	if c != im {
		goto b4
	}
	ev = m.G14
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = 0
	in = m.G5
	if 1073741823 < ew {
		e = ex
		f = in
		g = ev
		goto a
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = ew + 1
	io = m.G5
	e = ex
	f = io
	g = ey
	goto a
b4:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[129])))
	K = Fn4490(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 154
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[130])))
	is = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eA == 0 {
		goto b5
	}
	it = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, K, ez)
	a = m.M
	y = it
b6:
	if y != 0 {
		goto b7
	}
	am = K
	an = c
	ao = 154
	goto j
b5:
	iu = m.Env.PyObject_GetAttr(m, K, ez)
	a = m.M
	y = iu
	goto b6
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[131])))
	L = Fn4490(m, iw)
	a = m.M
	if L == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iy = m.G32
	if ix == iy {
		goto b8
	}
	eH = b + 60
	aI = L
	bG = 0
	eI = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	aJ = Fn4495(m, aI, eH, eI)
	a = m.M
	Fn4479(m, bG)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	if aJ == 0 {
		goto aq
	}
	iz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iA = m.G32
	if iz == iA {
		goto ca
	}
	eP = b + 60
	aK = y
	bJ = 0
	eQ = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	z = Fn4495(m, aK, eP, eQ)
	a = m.M
	Fn4479(m, bJ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
at:
	eV = 0
	if z != 0 {
		goto cc
	}
	j = eV
	k = c
	l = 154
	goto b
aq:
	ae = 0
	af = y
	ag = c
	ah = 155
	goto l
b8:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eD + 1
cd:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eE + 1
ce:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	eH = b + 56
	aI = bE
	bG = bF
	eI = 2
	goto b9
ca:
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eL {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eL + 1
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eM + 1
cg:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	eP = b + 56
	aK = bH
	bJ = bI
	eQ = 2
	goto cb
cc:
	iB = m.G26
	if z == iB {
		goto aw
	}
	iC = m.G14
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto ch
	}
aw:
	iE = m.G26
	eX = base.B2i32(z == iE)
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ax
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	if eX != 0 {
		goto ay
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[129])))
	N = Fn4490(m, iG)
	a = m.M
	if N != 0 {
		goto cj
	}
	j = eV
	k = c
	l = 156
	goto b
ch:
	eW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= eW {
		eX = eW
		goto ci
	}
	aW = z
	aX = c
	aY = 154
	goto g
az:
	ai = 0
	aj = A
	ak = c
	al = 156
	goto k
ck:
	fv = 158
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[132])))
	P = Fn4490(m, iW)
	a = m.M
	if P == 0 {
		j = fm
		k = c
		l = fv
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G32
	if iX == iY {
		goto cl
	}
	bS = 0
	fA = b + 60
	aO = P
	fB = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	ad = Fn4495(m, aO, fA, fB)
	a = m.M
	Fn4479(m, bS)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	if ad != 0 {
		goto cn
	}
	j = 0
	k = c
	l = fv
	goto b
ay:
	fr = 0
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		e = fr
		f = c
		g = fs
		goto a
	}
	fu = m.G26
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	e = fr
	f = c
	g = fu
	goto a
cj:
	iH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[130])))
	iI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if e1 == 0 {
		goto co
	}
	iJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, N, e0)
	a = m.M
	A = iJ
cp:
	if A != 0 {
		goto cq
	}
	am = N
	an = c
	ao = 156
	goto j
co:
	iK = m.Env.PyObject_GetAttr(m, N, e0)
	a = m.M
	A = iK
	goto cp
cq:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e2 {
		goto aB
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e3
	if e3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[132])))
	O = Fn4490(m, iM)
	a = m.M
	if O == 0 {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iO = m.G32
	if iN == iO {
		goto cr
	}
	e8 = b + 60
	aL = O
	bM = 0
	e9 = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	aM = Fn4495(m, aL, e8, e9)
	a = m.M
	Fn4479(m, bM)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aC:
	if aM == 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iQ = m.G32
	if iP == iQ {
		goto ct
	}
	fg = b + 60
	aN = A
	bP = 0
	fh = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	B = Fn4495(m, aN, fg, fh)
	a = m.M
	Fn4479(m, bP)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto aD
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fk {
		goto aE
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fl
	if fl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	fm = 0
	if B != 0 {
		goto cv
	}
	j = fm
	k = c
	l = 156
	goto b
cr:
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cw:
	e5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e5 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e5 + 1
cx:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	e8 = b + 56
	aL = bK
	bM = bL
	e9 = 2
	goto cs
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fc + 1
cy:
	fd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fd {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fd + 1
cz:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	fg = b + 56
	aN = bN
	bP = bO
	fh = 2
	goto cu
cv:
	iR = m.G26
	if B == iR {
		goto aH
	}
	iS = m.G14
	if B == iS {
		goto aH
	}
	iT = m.G5
	if B != iT {
		goto cA
	}
aH:
	iU = m.G26
	fo = base.B2i32(B == iU)
cB:
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto aI
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fq
	if fq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	if fo == 0 {
		goto ck
	}
	goto ay
cA:
	fn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto cB
	}
	aW = B
	aX = c
	aY = 156
	goto g
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fw + 1
cC:
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fx {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fx + 1
cD:
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	bS = bR
	fA = b + 56
	aO = bQ
	fB = 2
	goto cm
cn:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[134])))
	d = Fn4607(m, ad, i0)
	a = m.M
	if d == 0 {
		aW = ad
		aX = c
		aY = 158
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	i1 = m.G5
	if d != i1 {
		goto cE
	}
	fG = m.G14
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	i2 = m.G5
	if 1073741823 < fH {
		e = i2
		f = c
		g = fG
		goto a
	}
	fI = m.G14
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	i3 = m.G5
	e = i3
	f = c
	g = fI
	goto a
cE:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[129])))
	Q = Fn4490(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 161
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[130])))
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fK == 0 {
		goto cF
	}
	i8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, Q, fJ)
	a = m.M
	i = i8
cG:
	if i != 0 {
		goto cH
	}
	ae = d
	af = Q
	ag = c
	ah = 161
	goto l
cF:
	i9 = m.Env.PyObject_GetAttr(m, Q, fJ)
	a = m.M
	i = i9
	goto cG
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[131])))
	R = Fn4490(m, jb)
	a = m.M
	if R == 0 {
		goto aM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = m.G32
	if jc == jd {
		goto cI
	}
	aP = R
	fR = b + 60
	bV = 0
	fS = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	aQ = Fn4495(m, aP, fR, fS)
	a = m.M
	Fn4479(m, bV)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if aQ == 0 {
		goto aM
	}
	je = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jf = m.G32
	if je == jf {
		goto cK
	}
	aR = i
	fZ = b + 60
	bY = 0
	f0 = -2147483647
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	h = Fn4495(m, aR, fZ, f0)
	a = m.M
	Fn4479(m, bY)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f3 {
		goto aP
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4
	if f4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aP:
	if h != 0 {
		goto cM
	}
	j = d
	k = c
	l = 161
	goto b
aQ:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if f9 != 0 {
		goto cN
	}
	if 1073741823 < W {
		goto aR
	}
	ga = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[129])))
	S = Fn4490(m, jl)
	a = m.M
	if S != 0 {
		goto cO
	}
	j = d
	k = c
	l = 163
	goto b
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f6 <= 1073741823 {
		goto cP
	}
	o = d
	p = c
	q = 162
	goto c
cI:
	bT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fN {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fN + 1
cQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO + 1
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	aP = bT
	fR = b + 56
	bV = bU
	fS = 2
	goto cJ
cK:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cS:
	fW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fW + 1
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	aR = bW
	fZ = b + 56
	bY = bX
	f0 = 2
	goto cL
cM:
	jg = m.G26
	if h == jg {
		goto aU
	}
	jh = m.G14
	if h == jh {
		goto aU
	}
	ji = m.G5
	if h != ji {
		goto cU
	}
aU:
	jj = m.G26
	f9 = base.B2i32(h == jj)
	goto aQ
cU:
	f5 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= f5 {
		f9 = f5
		goto aQ
	}
	a9 = d
	ba = h
	bb = c
	bc = 161
	goto W
cP:
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	f8 = 162
	if f7 != 0 {
		o = d
		p = c
		q = f8
		goto c
	}
	aZ = d
	a0 = i
	a1 = c
	a2 = f8
	goto f
cO:
	jm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[130])))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if gc == 0 {
		goto cV
	}
	jo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, S, gb)
	a = m.M
	n = jo
cW:
	if n != 0 {
		goto cX
	}
	ae = d
	af = S
	ag = c
	ah = 163
	goto l
cN:
	if 1073741823 < W {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	if W == 1073741823 {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		e = d
		f = c
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	f = c
	g = h
	goto a
cV:
	jp = m.Env.PyObject_GetAttr(m, S, gb)
	a = m.M
	n = jp
	goto cW
cX:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto aV
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	gf = 163
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[132])))
	T = Fn4490(m, jr)
	a = m.M
	if T == 0 {
		ai = d
		aj = n
		ak = c
		al = gf
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jt = m.G32
	if js == jt {
		goto cY
	}
	aS = T
	b1 = 0
	gk = b + 60
	gl = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1
	aT = Fn4495(m, aS, gk, gl)
	a = m.M
	Fn4479(m, b1)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gm {
		goto aW
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gn
	if gn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if aT != 0 {
		goto c0
	}
	ai = d
	aj = n
	ak = c
	al = gf
	goto k
cY:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gg + 1
c1:
	gh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gh + 1
c2:
	gi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gi {
		goto aX
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	aS = bZ
	b1 = b0
	gk = b + 56
	gl = 2
	goto cZ
c0:
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G32
	if ju == jv {
		goto c3
	}
	b4 = 0
	gt = b + 60
	gu = -2147483647
	aU = n
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	I = Fn4495(m, aU, gt, gu)
	a = m.M
	Fn4479(m, b4)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aY:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		goto aZ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	if I != 0 {
		goto c5
	}
	j = d
	k = c
	l = 163
	goto b
c3:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gq + 1
c7:
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto a0
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gs
	if gs != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	b4 = b3
	gt = b + 56
	gu = 2
	aU = b2
	goto c4
c5:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
	if aV == 1073741823 {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		e = d
		f = c
		g = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = d
	f = c
	g = I
	goto a
bu:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gH
	cb = 0
	if gH == cb {
		aZ = cb
		a0 = am
		a1 = an
		a2 = ao
		goto f
	}
	o = cb
	p = an
	q = ao
	goto c
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, gX, b, gY, be, bf, cd, gZ, g0, V, a4, g1, g2, g3, a5, ce int32
	var ar, g4, cf, g5, cg, g6, a6, g7, g8, g9, ch, ci, ha, r, cj, hb int32
	var bg, hc, as, ck, cl, hd, he, hf, cm, C, hg, cn, hh, co, hi, hj int32
	var s, cp, cq, cr, hk, bh, hl, at, cs, ct, hm, hn, ho, cu, D, hp int32
	var hq, bi, bj, cv, cw, cx, cy, au, X, cz, cA, av, cB, cC, cD, cE int32
	var hr, hs, bk, bl, cF, cG, cH, cI, aw, cJ, Y, cK, t, cL, cM, cN int32
	var cO, cP, cQ, a7, bm, ht, hu, hv, hw, cR, cS, cT, cU, cV, cW, cX int32
	var hx, bn, hy, ax, cY, cZ, hz, hA, hB, c0, c1, E, hC, c2, hD, c3 int32
	var hE, hF, u, c4, c5, c6, hG, bo, hH, ay, c7, c8, hI, hJ, hK, c9 int32
	var F, hL, hM, bp, bq, da, db, dc, dd, Z, az, de, df, aA, dg, dh int32
	var di, dj, hN, hO, br, bs, dk, dl, dm, dn, aa, do, aB, dp, v, dq int32
	var dr, ds, dt, du, dv, a8, hP, hQ, hR, hS, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hT, bt, hU, aC, dG, dH, hV, hW, hX, dI, G, hY int32
	var dJ, hZ, dK, h0, h1, w, dL, dM, dN, h2, bu, h3, aD, dO, dP, h4 int32
	var h5, h6, dQ, H, h7, h8, bv, bw, dR, dS, dT, dU, aE, ab, dV, dW int32
	var aF, dX, dY, dZ, d0, h9, ia, bx, by, d1, d2, d3, d4, aG, d5, bz int32
	var d6, x, d7, d8, d9, ea, bA, ib, ic, id, ie, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, ig, ih, J, ii, ij, bB, bC, el, em, en, eo int32
	var bD, ep, aH, eq, ac, er, es, ik, il, c, et, eu, im, ev, ew, ex int32
	var in, ey, io, ip, iq, K, ir, ez, is, eA, it, iu, y, eB, eC, iv int32
	var iw, L, ix, iy, bE, bF, eD, eE, eF, eG, eH, aI, bG, eI, aJ, eJ int32
	var eK, iz, iA, bH, bI, eL, eM, eN, eO, eP, aK, bJ, eQ, z, eR, eS int32
	var eT, eU, eV, iB, iC, iD, iE, eW, eX, eY, eZ, iF, iG, N, iH, e0 int32
	var iI, e1, iJ, iK, A, e2, e3, iL, iM, O, iN, iO, bK, bL, e4, e5 int32
	var e6, e7, e8, aL, bM, e9, aM, fa, fb, iP, iQ, bN, bO, fc, fd, fe int32
	var ff, fg, aN, bP, fh, B, fi, fj, fk, fl, fm, iR, iS, iT, iU, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, iV, iW, P, iX, iY, bQ, bR, fw int32
	var fx, fy, fz, bS, fA, aO, fB, ad, fC, fD, iZ, i0, d, fE, fF, i1 int32
	var fG, fH, i2, fI, i3, i4, i5, Q, i6, fJ, i7, fK, i8, i9, i, fL int32
	var fM, ja, jb, R, jc, jd, bT, bU, fN, fO, fP, fQ, aP, fR, bV, fS int32
	var aQ, fT, fU, je, jf, bW, bX, fV, fW, fX, fY, aR, fZ, bY, f0, h int32
	var f1, f2, f3, f4, jg, jh, ji, jj, f5, f6, f7, f8, f9, W, ga, jk int32
	var jl, S, jm, gb, jn, gc, jo, jp, n, gd, ge, gf, jq, jr, T, js int32
	var jt, bZ, b0, gg, gh, gi, gj, aS, b1, gk, gl, aT, gm, gn, ju, jv int32
	var b2, b3, gp, gq, gr, gs, b4, gt, gu, aU, I, gv, gw, gx, gy, aV int32
	var b5, b6, b7, gz, ae, af, ag, ah, gA, gB, gC, gD, b8, b9, ca, ai int32
	var aj, ak, al, gE, gF, am, an, ao, gG, gH, cb, gI, aW, aX, aY, a9 int32
	var ba, bb, bc, gJ, gK, aZ, a0, a1, a2, o, p, q, gL, gM, ap, aq int32
	var j, k, l, gN, e, f, g, gO, gP, gQ, gR, gS, gT, U, bd, gU int32
	var gV, gW, a3 int32
	var jw int64
	_, _ = g3, g9
	cc = 0
	gX = m.G0
	b = gX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	gY = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jw
	if l3 == cc {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto d
	}
	if be == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 78774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 107423
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+106803, b)
	a = m.M
d:
	gW = m.G1
	Fn4497(m, gW+78746, 172, gW+1938)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 64
	return a3
A:
	if r == 0 {
		goto a3
	}
	cj = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[129])))
	hc = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bg, hc)
	a = m.M
	if as == 0 {
		goto a4
	}
	ck = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ck {
		C = as
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ck + 1
	C = as
B:
	hg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[135])))
	hh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if co == 0 {
		goto a5
	}
	hi = m.T0[co].(func(*base.Module, int32, int32) int32)(m, C, cn)
	a = m.M
	s = hi
a6:
	if s == 0 {
		gI = C
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cr = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[128])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131])))
	hl = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bh, hl)
	a = m.M
	if at == 0 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cs {
		D = at
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cs + 1
	D = at
E:
	hp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hq = m.G32
	if hp == hq {
		goto a8
	}
	au = D
	X = 0
	cz = b + 60
	cA = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	av = Fn4495(m, au, cz, cA)
	a = m.M
	if X == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
F:
	if av == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hs = m.G32
	if hr == hs {
		goto ba
	}
	aw = s
	cJ = b + 60
	Y = 0
	cK = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn4495(m, aw, cJ, cK)
	a = m.M
	if Y == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	a7 = 0
	bm = 175
	if t == a7 {
		ap = a7
		aq = bm
		goto e
	}
	ht = m.G26
	if t == ht {
		goto I
	}
	hu = m.G14
	if t == hu {
		goto I
	}
	hv = m.G5
	if t != hv {
		goto bc
	}
I:
	hw = m.G26
	cU = base.B2i32(t == hw)
bd:
	cV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if cU != 0 {
		goto be
	}
	cX = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[128])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[129])))
	hy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bn, hy)
	a = m.M
	if ax == 0 {
		goto bf
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cY {
		E = ax
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY + 1
	E = ax
K:
	hC = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[135])))
	hD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if c3 == 0 {
		goto bg
	}
	hE = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, E, c2)
	a = m.M
	u = hE
bh:
	if u == 0 {
		gI = E
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	c6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[128])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[132])))
	hH = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bo, hH)
	a = m.M
	if ay == 0 {
		goto bi
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		F = ay
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7 + 1
	F = ay
M:
	hL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hM = m.G32
	if hL == hM {
		goto bj
	}
	Z = 0
	az = F
	de = b + 60
	df = -2147483647
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aA = Fn4495(m, az, de, df)
	a = m.M
	if Z == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dg {
		goto p
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dh
	if dh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	if aA == 0 {
		goto q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G32
	if hN == hO {
		goto bl
	}
	aa = 0
	do = b + 60
	aB = u
	dp = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	v = Fn4495(m, aB, do, dp)
	a = m.M
	if aa == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
O:
	du = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	a8 = 0
	if v == a8 {
		gM = a8
		goto Q
	}
	hP = m.G26
	if v == hP {
		goto R
	}
	hQ = m.G14
	if v == hQ {
		goto R
	}
	hR = m.G5
	if v != hR {
		goto bn
	}
R:
	hS = m.G26
	dy = base.B2i32(v == hS)
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	if dy == 0 {
		goto bp
	}
be:
	dB = 0
	dC = m.G26
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < dD {
		b6 = dB
		b7 = dC
		goto T
	}
	dE = m.G26
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD + 1
	b6 = dB
	b7 = dE
T:
	e = 0
	f = b6
	g = b7
a:
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if f == 0 {
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gQ {
		goto s
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gR
	if gR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if e == 0 {
		U = g
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gS {
		U = g
		goto i
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	if gT != 0 {
		U = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	U = g
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bd == 0 {
		a3 = U
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gU {
		a3 = U
		goto h
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	if gV != 0 {
		a3 = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	a3 = U
	goto h
bq:
	ha = m.Env.PyObject_GetAttr(m, ar, cf)
	a = m.M
	r = ha
	goto A
br:
	if V == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
t:
	g4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[127])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cg == 0 {
		goto bq
	}
	g6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, ar, cf)
	a = m.M
	r = g6
	goto A
y:
	if l2 != 1 {
		goto a2
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ce {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ce + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	ar = a5
	goto t
z:
	gZ = m.G1
	g0 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+78774)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if g0 < 0 {
		goto br
	}
	if l2 != 0 {
		ar = V
		goto t
	}
	if V != 0 {
		ar = V
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 78774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 107423
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+106803, b+32)
	a = m.M
	goto d
a1:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	goto z
b:
	gN = m.G1
	Fn4497(m, gN+78746, l, gN+1938)
	a = m.M
	e = j
	f = k
	g = 0
	goto a
e:
	j = ap
	k = 0
	l = aq
	goto b
Q:
	ap = gM
	aq = 175
	goto e
V:
	gM = 0
	goto Q
c:
	gL = m.G1
	Fn4497(m, gL+78746, q, gL+1938)
	a = m.M
	e = o
	f = p
	g = 0
	goto a
f:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aZ
	p = a1
	q = a2
	goto c
W:
	gJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gJ {
		o = a9
		p = bb
		q = bc
		goto c
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gK
	if gK != 0 {
		o = a9
		p = bb
		q = bc
		goto c
	}
	aZ = a9
	a0 = ba
	a1 = bb
	a2 = bc
	goto f
g:
	a9 = 0
	ba = aW
	bb = aX
	bc = aY
	goto W
C:
	aW = gI
	aX = 0
	aY = 175
	goto g
j:
	gG = *(*int32)(unsafe.Add(a, uint32(am)))
	if gG <= 1073741823 {
		goto bu
	}
	o = 0
	p = an
	q = ao
	goto c
n:
	am = s
	an = 0
	ao = 175
	goto j
k:
	gE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gE {
		o = ai
		p = ak
		q = al
		goto c
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gF
	if gF == 0 {
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = al
		goto f
	}
	o = ai
	p = ak
	q = al
	goto c
u:
	ai = 0
	aj = b8
	ak = b9
	al = ca
	goto k
X:
	b8 = gC
	b9 = gD
	ca = 175
	goto u
a3:
	cT = m.G1
	Fn4497(m, cT+78746, 174, cT+1938)
	a = m.M
	U = 0
	goto i
a4:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bv
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cl, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cm = Fn4500(m, bg)
	a = m.M
	if cm == 0 {
		goto V
	}
	C = cm
	goto B
a5:
	hj = m.Env.PyObject_GetAttr(m, C, cn)
	a = m.M
	s = hj
	goto a6
a7:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, ct, hn)
	a = m.M
	if ho == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn4500(m, bh)
	a = m.M
	if cu == 0 {
		goto n
	}
	D = cu
	goto E
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cv + 1
bx:
	cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cw {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cw + 1
by:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	au = bi
	X = bj
	cz = b + 56
	cA = 2
	goto a9
ba:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cF + 1
bz:
	cG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cG + 1
bA:
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aw = bk
	cJ = b + 56
	Y = bl
	cK = 2
	goto bb
bc:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cR <= cS {
		cU = cS
		goto bd
	}
	gC = t
	gD = cR
	goto X
l:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		o = ae
		p = ag
		q = ah
		goto c
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB == 0 {
		aZ = ae
		a0 = af
		a1 = ag
		a2 = ah
		goto f
	}
	o = ae
	p = ag
	q = ah
	goto c
q:
	gz = 0
	ae = gz
	af = u
	ag = gz
	ah = 176
	goto l
bp:
	dF = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[128])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[129])))
	hU = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bt, hU)
	a = m.M
	if aC == 0 {
		goto bB
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		G = aC
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG + 1
	G = aC
aa:
	hY = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[133])))
	hZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dK == 0 {
		goto bC
	}
	h0 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, G, dJ)
	a = m.M
	w = h0
bD:
	if w != 0 {
		goto bE
	}
	aW = G
	aX = 0
	aY = 179
	goto g
bf:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	hz = m.G20
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cZ, hA)
	a = m.M
	if hB == 0 {
		ap = a7
		aq = bm
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = 0
	c1 = Fn4500(m, bn)
	a = m.M
	if c1 == c0 {
		j = a7
		k = c0
		l = bm
		goto b
	}
	E = c1
	goto K
bg:
	hF = m.Env.PyObject_GetAttr(m, E, c2)
	a = m.M
	u = hF
	goto bh
bi:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bG
	}
	hI = m.G20
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, c8, hJ)
	a = m.M
	if hK == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn4500(m, bo)
	a = m.M
	if c9 == 0 {
		goto q
	}
	F = c9
	goto M
bj:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(F)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < db {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = db + 1
bI:
	dc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	Z = bq
	az = bp
	de = b + 56
	df = 2
	goto bk
bl:
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk + 1
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + 1
bK:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	aa = bs
	do = b + 56
	aB = br
	dp = 2
	goto bm
bn:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dx < dw {
		gC = v
		gD = dw
		goto X
	}
	dy = dx
	goto bo
v:
	ap = b5
	aq = 179
	goto e
bB:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bL
	}
	hV = m.G20
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dH, hW)
	a = m.M
	if hX == 0 {
		b5 = a8
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dI = Fn4500(m, bt)
	a = m.M
	if dI == 0 {
		b5 = a8
		goto v
	}
	G = dI
	goto aa
bC:
	h1 = m.Env.PyObject_GetAttr(m, G, dJ)
	a = m.M
	w = h1
	goto bD
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	dN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[128])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[132])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bu, h3)
	a = m.M
	if aD == 0 {
		goto bM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		H = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO + 1
	H = aD
ae:
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h8 = m.G32
	if h7 == h8 {
		goto bN
	}
	aE = H
	ab = 0
	dV = b + 60
	dW = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	aF = Fn4495(m, aE, dV, dW)
	a = m.M
	if ab == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		goto w
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	if aF == 0 {
		goto x
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ia = m.G32
	if h9 == ia {
		goto bP
	}
	aG = w
	d5 = b + 60
	bz = 0
	d6 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	x = Fn4495(m, aG, d5, d6)
	a = m.M
	Fn4479(m, bz)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d7 {
		goto ag
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d8
	if d8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d9 {
		goto ah
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea
	if ea != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bA = 0
	if x == bA {
		b5 = bA
		goto v
	}
	ib = m.G26
	if x == ib {
		goto ai
	}
	ic = m.G14
	if x == ic {
		goto ai
	}
	id = m.G5
	if x != id {
		goto bR
	}
ai:
	ie = m.G26
	ed = base.B2i32(x == ie)
bS:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if ed == 0 {
		goto bT
	}
	eg = 0
	eh = m.G14
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		b6 = eg
		b7 = eh
		goto T
	}
	ej = m.G14
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei + 1
	e = 0
	f = eg
	g = ej
	goto a
x:
	am = w
	an = 0
	ao = 179
	goto j
bM:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto bU
	}
	h4 = m.G20
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dP, h5)
	a = m.M
	if h6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dQ = Fn4500(m, bu)
	a = m.M
	if dQ == 0 {
		goto x
	}
	H = dQ
	goto ae
bN:
	bv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dR + 1
bV:
	dS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dS + 1
bW:
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	aE = bv
	ab = bw
	dV = b + 56
	dW = 2
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d1 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d1 + 1
bX:
	d2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d2 + 1
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto al
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	aG = bx
	d5 = b + 56
	bz = by
	d6 = 2
	goto bQ
bR:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eb <= ec {
		ed = ec
		goto bS
	}
	b8 = x
	b9 = eb
	ca = 179
	goto u
bT:
	ek = 181
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[131])))
	J = Fn4490(m, ih)
	a = m.M
	if J == 0 {
		ap = bA
		aq = ek
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ij = m.G32
	if ii == ij {
		goto bZ
	}
	bD = 0
	ep = b + 60
	aH = J
	eq = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	ac = Fn4495(m, aH, ep, eq)
	a = m.M
	Fn4479(m, bD)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		goto am
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if ac != 0 {
		goto b1
	}
	ap = 0
	aq = ek
	goto e
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	el = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < el {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = el + 1
b2:
	em = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < em {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = em + 1
b3:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto an
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	bD = bC
	ep = b + 56
	aH = bB
	eq = 2
	goto b0
b1:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[134])))
	c = Fn4607(m, ac, il)
	a = m.M
	if c == 0 {
		b8 = ac
		b9 = 0
		ca = 181
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto ao
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	im = m.G5
	if c != im {
		goto b4
	}
	ev = m.G14
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = 0
	in = m.G5
	if 1073741823 < ew {
		e = ex
		f = in
		g = ev
		goto a
	}
	ey = m.G14
	*(*int32)(unsafe.Add(a, uint32(ey))) = ew + 1
	io = m.G5
	e = ex
	f = io
	g = ey
	goto a
b4:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[129])))
	K = Fn4490(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 184
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[135])))
	is = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if eA == 0 {
		goto b5
	}
	it = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, K, ez)
	a = m.M
	y = it
b6:
	if y != 0 {
		goto b7
	}
	am = K
	an = c
	ao = 184
	goto j
b5:
	iu = m.Env.PyObject_GetAttr(m, K, ez)
	a = m.M
	y = iu
	goto b6
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[131])))
	L = Fn4490(m, iw)
	a = m.M
	if L == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iy = m.G32
	if ix == iy {
		goto b8
	}
	eH = b + 60
	aI = L
	bG = 0
	eI = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	aJ = Fn4495(m, aI, eH, eI)
	a = m.M
	Fn4479(m, bG)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	if aJ == 0 {
		goto aq
	}
	iz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iA = m.G32
	if iz == iA {
		goto ca
	}
	eP = b + 60
	aK = y
	bJ = 0
	eQ = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	z = Fn4495(m, aK, eP, eQ)
	a = m.M
	Fn4479(m, bJ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
at:
	eV = 0
	if z != 0 {
		goto cc
	}
	j = eV
	k = c
	l = 184
	goto b
aq:
	ae = 0
	af = y
	ag = c
	ah = 185
	goto l
b8:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eD + 1
cd:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eE + 1
ce:
	eF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	eH = b + 56
	aI = bE
	bG = bF
	eI = 2
	goto b9
ca:
	bH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eL {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eL + 1
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eM + 1
cg:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	eP = b + 56
	aK = bH
	bJ = bI
	eQ = 2
	goto cb
cc:
	iB = m.G26
	if z == iB {
		goto aw
	}
	iC = m.G14
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto ch
	}
aw:
	iE = m.G26
	eX = base.B2i32(z == iE)
ci:
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eY {
		goto ax
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	if eX != 0 {
		goto ay
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[129])))
	N = Fn4490(m, iG)
	a = m.M
	if N != 0 {
		goto cj
	}
	j = eV
	k = c
	l = 186
	goto b
ch:
	eW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= eW {
		eX = eW
		goto ci
	}
	aW = z
	aX = c
	aY = 184
	goto g
az:
	ai = 0
	aj = A
	ak = c
	al = 186
	goto k
ck:
	fv = 188
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[132])))
	P = Fn4490(m, iW)
	a = m.M
	if P == 0 {
		j = fm
		k = c
		l = fv
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G32
	if iX == iY {
		goto cl
	}
	bS = 0
	fA = b + 60
	aO = P
	fB = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	ad = Fn4495(m, aO, fA, fB)
	a = m.M
	Fn4479(m, bS)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fC {
		goto aA
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fD
	if fD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	if ad != 0 {
		goto cn
	}
	j = 0
	k = c
	l = fv
	goto b
ay:
	fr = 0
	fs = m.G26
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		e = fr
		f = c
		g = fs
		goto a
	}
	fu = m.G26
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	e = fr
	f = c
	g = fu
	goto a
cj:
	iH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[135])))
	iI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if e1 == 0 {
		goto co
	}
	iJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, N, e0)
	a = m.M
	A = iJ
cp:
	if A != 0 {
		goto cq
	}
	am = N
	an = c
	ao = 186
	goto j
co:
	iK = m.Env.PyObject_GetAttr(m, N, e0)
	a = m.M
	A = iK
	goto cp
cq:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e2 {
		goto aB
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e3
	if e3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[132])))
	O = Fn4490(m, iM)
	a = m.M
	if O == 0 {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iO = m.G32
	if iN == iO {
		goto cr
	}
	e8 = b + 60
	aL = O
	bM = 0
	e9 = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	aM = Fn4495(m, aL, e8, e9)
	a = m.M
	Fn4479(m, bM)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aC:
	if aM == 0 {
		goto az
	}
	iP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iQ = m.G32
	if iP == iQ {
		goto ct
	}
	fg = b + 60
	aN = A
	bP = 0
	fh = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	B = Fn4495(m, aN, fg, fh)
	a = m.M
	Fn4479(m, bP)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fi {
		goto aD
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fj
	if fj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fk {
		goto aE
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fl
	if fl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	fm = 0
	if B != 0 {
		goto cv
	}
	j = fm
	k = c
	l = 186
	goto b
cr:
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e4 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = e4 + 1
cw:
	e5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e5 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e5 + 1
cx:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	e8 = b + 56
	aL = bK
	bM = bL
	e9 = 2
	goto cs
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fc + 1
cy:
	fd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fd {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fd + 1
cz:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	fg = b + 56
	aN = bN
	bP = bO
	fh = 2
	goto cu
cv:
	iR = m.G26
	if B == iR {
		goto aH
	}
	iS = m.G14
	if B == iS {
		goto aH
	}
	iT = m.G5
	if B != iT {
		goto cA
	}
aH:
	iU = m.G26
	fo = base.B2i32(B == iU)
cB:
	fp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fp {
		goto aI
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fq
	if fq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	if fo == 0 {
		goto ck
	}
	goto ay
cA:
	fn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto cB
	}
	aW = B
	aX = c
	aY = 186
	goto g
cl:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fw + 1
cC:
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fx {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fx + 1
cD:
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	bS = bR
	fA = b + 56
	aO = bQ
	fB = 2
	goto cm
cn:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[134])))
	d = Fn4607(m, ad, i0)
	a = m.M
	if d == 0 {
		aW = ad
		aX = c
		aY = 188
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fE {
		goto aK
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fF
	if fF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	i1 = m.G5
	if d != i1 {
		goto cE
	}
	fG = m.G14
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	i2 = m.G5
	if 1073741823 < fH {
		e = i2
		f = c
		g = fG
		goto a
	}
	fI = m.G14
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	i3 = m.G5
	e = i3
	f = c
	g = fI
	goto a
cE:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[129])))
	Q = Fn4490(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 191
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[135])))
	i7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fK == 0 {
		goto cF
	}
	i8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, Q, fJ)
	a = m.M
	i = i8
cG:
	if i != 0 {
		goto cH
	}
	ae = d
	af = Q
	ag = c
	ah = 191
	goto l
cF:
	i9 = m.Env.PyObject_GetAttr(m, Q, fJ)
	a = m.M
	i = i9
	goto cG
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[131])))
	R = Fn4490(m, jb)
	a = m.M
	if R == 0 {
		goto aM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = m.G32
	if jc == jd {
		goto cI
	}
	aP = R
	fR = b + 60
	bV = 0
	fS = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	aQ = Fn4495(m, aP, fR, fS)
	a = m.M
	Fn4479(m, bV)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if aQ == 0 {
		goto aM
	}
	je = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jf = m.G32
	if je == jf {
		goto cK
	}
	aR = i
	fZ = b + 60
	bY = 0
	f0 = -2147483647
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	h = Fn4495(m, aR, fZ, f0)
	a = m.M
	Fn4479(m, bY)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aO
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f3 {
		goto aP
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4
	if f4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aP:
	if h != 0 {
		goto cM
	}
	j = d
	k = c
	l = 191
	goto b
aQ:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if f9 != 0 {
		goto cN
	}
	if 1073741823 < W {
		goto aR
	}
	ga = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[129])))
	S = Fn4490(m, jl)
	a = m.M
	if S != 0 {
		goto cO
	}
	j = d
	k = c
	l = 193
	goto b
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f6 <= 1073741823 {
		goto cP
	}
	o = d
	p = c
	q = 192
	goto c
cI:
	bT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fN {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fN + 1
cQ:
	fO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fO + 1
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto aS
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	aP = bT
	fR = b + 56
	bV = bU
	fS = 2
	goto cJ
cK:
	bW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cS:
	fW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fW + 1
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	aR = bW
	fZ = b + 56
	bY = bX
	f0 = 2
	goto cL
cM:
	jg = m.G26
	if h == jg {
		goto aU
	}
	jh = m.G14
	if h == jh {
		goto aU
	}
	ji = m.G5
	if h != ji {
		goto cU
	}
aU:
	jj = m.G26
	f9 = base.B2i32(h == jj)
	goto aQ
cU:
	f5 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= f5 {
		f9 = f5
		goto aQ
	}
	a9 = d
	ba = h
	bb = c
	bc = 191
	goto W
cP:
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	f8 = 192
	if f7 != 0 {
		o = d
		p = c
		q = f8
		goto c
	}
	aZ = d
	a0 = i
	a1 = c
	a2 = f8
	goto f
cO:
	jm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[135])))
	jn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if gc == 0 {
		goto cV
	}
	jo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, S, gb)
	a = m.M
	n = jo
cW:
	if n != 0 {
		goto cX
	}
	ae = d
	af = S
	ag = c
	ah = 193
	goto l
cN:
	if 1073741823 < W {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	if W == 1073741823 {
		e = d
		f = c
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		e = d
		f = c
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	f = c
	g = h
	goto a
cV:
	jp = m.Env.PyObject_GetAttr(m, S, gb)
	a = m.M
	n = jp
	goto cW
cX:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto aV
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	gf = 193
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[132])))
	T = Fn4490(m, jr)
	a = m.M
	if T == 0 {
		ai = d
		aj = n
		ak = c
		al = gf
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jt = m.G32
	if js == jt {
		goto cY
	}
	aS = T
	b1 = 0
	gk = b + 60
	gl = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b1
	aT = Fn4495(m, aS, gk, gl)
	a = m.M
	Fn4479(m, b1)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gm {
		goto aW
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gn
	if gn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aW:
	if aT != 0 {
		goto c0
	}
	ai = d
	aj = n
	ak = c
	al = gf
	goto k
cY:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gg + 1
c1:
	gh = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gh + 1
c2:
	gi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gi {
		goto aX
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gj
	if gj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	aS = bZ
	b1 = b0
	gk = b + 56
	gl = 2
	goto cZ
c0:
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G32
	if ju == jv {
		goto c3
	}
	b4 = 0
	gt = b + 60
	gu = -2147483647
	aU = n
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	I = Fn4495(m, aU, gt, gu)
	a = m.M
	Fn4479(m, b4)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aY:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		goto aZ
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	if I != 0 {
		goto c5
	}
	j = d
	k = c
	l = 193
	goto b
c3:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gq {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gq + 1
c7:
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto a0
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gs
	if gs != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	b4 = b3
	gt = b + 56
	gu = 2
	aU = b2
	goto c4
c5:
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
	if aV == 1073741823 {
		e = d
		f = c
		g = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV
	if aV != 0 {
		e = d
		f = c
		g = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = d
	f = c
	g = I
	goto a
bu:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gH
	cb = 0
	if gH == cb {
		aZ = cb
		a0 = am
		a1 = an
		a2 = ao
		goto f
	}
	o = cb
	p = an
	q = ao
	goto c
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, hP, b, c, hQ, hR, da, hS, hT, hU, hV, bC, db, hW, hX, hY int32
	var dc, hZ, h0, V, h1, h2, bD, bE, dd, de, df, dg, aZ, bd, dh, di int32
	var h3, dj, B, dk, dl, dm, dn, h4, do, dp, aB, h5, dq, dr, ds, aj int32
	var dt, h6, du, dv, aC, dw, dx, dy, bF, h7, dz, aD, h8, bG, bH, dA int32
	var dB, dC, dD, a0, be, dE, dF, cl, a1, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, h9, bI, dO, dP, cm, cn, dQ, co, bf, H, dR, dS, dT, ia, cp int32
	var aE, ib, dU, cq, dV, cr, dW, ic, K, L, N, id, bJ, dX, ie, ig int32
	var ih, dY, ii, ij, W, ik, il, a2, bg, dZ, d0, cs, ct, d1, d2, bK int32
	var ak, aF, bL, im, d3, aG, d4, d5, d6, d7, d8, in, d9, ea, aH, io int32
	var eb, ec, ed, al, ip, ee, ef, aI, eg, eh, ei, bM, iq, aJ, ej, ir int32
	var bN, cu, ek, el, em, en, bh, a3, eo, ep, cv, a4, eq, er, es, et int32
	var eu, ev, ew, ex, is, it, bO, ey, ez, cw, cx, cy, cz, cA, cB, eA int32
	var am, bi, u, v, w, x, y, eB, eC, iu, cC, aK, iv, eD, cD, eE int32
	var cE, eF, iw, C, D, E, eG, ix, iy, iz, iA, eH, iB, iC, iD, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, iE, eS, bP, cF, eT, iF, cG int32
	var X, bj, I, iG, iH, iI, iJ, iK, iL, iM, eU, eV, eW, eX, iN, eY int32
	var eZ, e0, bk, iO, iP, iQ, iR, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var bl, bm, bn, bo, bp, bq, br, bs, fa, fb, fc, fd, fe, ff, iS, iT int32
	var cH, iU, cI, cJ, fg, cK, cL, cM, cN, cO, fh, cP, cQ, cR, cS, fi int32
	var fj, iV, iW, aL, aM, aN, aO, aP, fk, fl, iX, iY, iZ, i0, fm, i1 int32
	var cT, cU, cV, fn, fo, fp, i2, i3, a5, aQ, fq, fr, i4, i5, bt, cW int32
	var fs, ft, fu, cX, fv, i6, cY, Y, bu, aR, i7, i8, i9, ja, bv, jb int32
	var fw, jc, jd, je, jf, jg, jh, ji, jj, jk, i, j, k, l, n, o int32
	var r, p, J, jl, jm, jn, fx, jo, jp, jq, bw, bx, fy, fz, fA, fB int32
	var fC, fD, fE, jr, fF, fG, fH, bQ, fI, fJ, js, fK, fL, fM, fN, jt int32
	var ju, fO, cZ, fP, fQ, jv, jw, fR, jx, S, an, by, ao, ap, aq, ar int32
	var a6, as, jy, jz, jA, jB, jC, c0, fS, fT, jD, jE, jF, jG, c1, Z int32
	var a7, aa, ab, ac, ad, ae, fU, bR, fV, fW, fX, fY, fZ, f0, bS, f1 int32
	var f2, f3, bT, f4, f5, f6, bU, f7, f8, f9, bV, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, O, P, Q, R, F, jH, gn, jI int32
	var gp, jJ, jK, jL, gq, jM, jN, jO, jP, aS, gr, gs, gt, gu, gv, gw int32
	var jQ, bW, gx, gy, c2, c3, bX, bY, bZ, b0, gz, f, d, g, h, b1 int32
	var gA, gB, b2, gC, gD, b3, gE, gF, gG, jR, jS, jT, a8, jU, gH, jV int32
	var jW, jX, gI, jY, jZ, j0, j1, aT, gJ, gK, gL, gM, gN, gO, gP, j2 int32
	var gQ, j3, gR, j4, j5, T, bz, a9, at, au, j6, j7, j8, j9, ka, c4 int32
	var gS, gT, kb, kc, kd, ke, c5, af, U, ag, ba, ah, ai, gU, b4, gV int32
	var gW, gX, gY, b5, gZ, g0, b6, g1, g2, g3, b7, g4, g5, g6, b8, g7 int32
	var g8, g9, b9, ha, hb, hc, hd, he, hf, hg, av, aw, ax, ay, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, z, az, A, aU, G, kf int32
	var ht, kg, hu, kh, ki, kj, hv, kk, kl, km, kn, aV, hw, hx, hy, hz int32
	var hA, hB, hC, ko, ca, hD, hE, cb, c6, cc, c7, hF, bb, aW, hG, hH int32
	var kp, q, s, e, t, cd, hI, hJ, ce, hK, hL, cf, hM, hN, kq, hO int32
	var bA, cg, aA, kr, ch, aX, aY int32
	var c8, ci, cj, bB, c9, ck int64
	_, _, _ = hY, ih, jk
	bc = 0
	hP = m.G0
	b = hP - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hQ {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 8:
		goto a5
	default:
		aX = b
		aY = bc
	}
g:
	m.G0 = aX + 64
	return aY
af:
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = bv
	m.Env.PyObject_GC_Track(m, ch)
	a = m.M
	aX = b
	aY = ch
	goto g
d:
	kr = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	aX = aA
	aY = kr
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(bA)+56)) = -1
	Fn6268(m, bA)
	a = m.M
	aA = cg
	goto d
a:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if cd == 0 {
		goto q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hI {
		goto q
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hJ
	if hJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if ce == 0 {
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hK {
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hL
	if hL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
r:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if cf == 0 {
		goto s
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hM {
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hN
	if hN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
s:
	kq = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if kq == 0 {
		bA = q
		cg = e
		goto o
	}
	Fn6696(m, 1)
	a = m.M
	hO = m.G1
	Fn6255(m, hO+51280, t, hO+2714)
	a = m.M
	bA = q
	cg = e
	goto o
j:
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW)+60)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < hH {
		bA = bb
		cg = aW
		goto o
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = hH + 1
	bA = bb
	cg = aW
	goto o
ag:
	if 1073741823 < c7 {
		bb = cb
		aW = cc
		goto j
	}
	hF = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hF
	if hF != 0 {
		bb = cb
		aW = cc
		goto j
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bb = cb
	aW = cc
	goto j
e:
	if G == 0 {
		bb = z
		aW = A
		goto j
	}
	kf = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[136])))
	kg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(kg)+64))
	if hu != 0 {
		goto a6
	}
	kh = m.Env.PyObject_Call(m, G, ht, int32(0))
	a = m.M
	aV = kh
ah:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto ai
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	hy = 286
	if aV == 0 {
		q = z
		s = az
		e = A
		t = hy
		goto a
	}
	hz = Fn6701(m, z, aV, A+60)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hA {
		goto aj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hB
	if hB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aj:
	if hz == 1 {
		goto a7
	}
	if hz != 0 {
		q = z
		s = az
		e = A
		t = hy
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)+60))
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = 0
	ko = *(*int32)(unsafe.Add(a, uint32(hC)))
	cb = z
	c6 = hC
	cc = A
	c7 = ko
	goto ag
ak:
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	z = hn
	az = ho
	A = hp
	aU = hq
	G = hr
	goto e
k:
	if ax == 0 {
		goto t
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hh {
		goto t
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hi
	if hi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hj {
		goto u
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hk
	if hk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if ay == 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = aw
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hl {
		z = l0
		az = l1
		A = b
		aU = c
		G = aw
		goto e
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hm
	if hm != 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = aw
		goto e
	}
	hn = l0
	ho = l1
	hp = b
	hq = c
	hr = aw
	hs = ay
	goto ak
a8:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b6 == 0 {
		goto v
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g1 {
		goto v
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g2
	if g2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
v:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b7 == g3 {
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g4 {
		goto w
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g5
	if g5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
w:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b8 == g6 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
x:
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = bz
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ha
	if b9 == ha {
		goto y
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hb {
		goto y
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hc
	if hc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	if at == 0 {
		goto z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hd {
		goto z
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = he
	if he != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if au == 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = a9
		goto e
	}
	hf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hf {
		z = l0
		az = l1
		A = b
		aU = c
		G = a9
		goto e
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hg
	if hg != 0 {
		z = l0
		az = l1
		A = b
		aU = c
		G = a9
		goto e
	}
	hn = l0
	ho = l1
	hp = b
	hq = c
	hr = a9
	hs = au
	goto ak
h:
	gU = *(*int32)(unsafe.Add(a, uint32(U)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = ba
	if b4 == 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gV {
		goto A
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gW
	if gW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
A:
	if ah == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	b5 = 286
	if ai == 0 {
		q = af
		s = U
		e = ag
		t = b5
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gZ {
		q = af
		s = U
		e = ag
		t = b5
		goto a
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g0
	if g0 != 0 {
		q = af
		s = U
		e = ag
		t = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	q = af
	s = U
	e = ag
	t = b5
	goto a
C:
	j6 = m.G26
	if T == j6 {
		goto al
	}
	j7 = m.G14
	if T == j7 {
		goto al
	}
	j8 = m.G5
	if T != j8 {
		goto a9
	}
al:
	j9 = m.G26
	c4 = base.B2i32(T == j9)
ba:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto am
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if c4 < 0 {
		af = l0
		U = l1
		ag = b
		ba = bz
		ah = at
		ai = au
		goto h
	}
	if c4 != 0 {
		goto a8
	}
	kb = m.Env.PyThreadState_Get(m)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6286(m, kb, kc, kd, ke)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	af = l0
	U = l1
	ag = b
	ba = bz
	ah = at
	ai = au
	goto h
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b1 == 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gA {
		goto D
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gB
	if gB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 == 0 {
		goto E
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gC {
		goto E
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gD
	if gD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == 0 {
		goto F
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gE {
		goto F
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gF
	if gF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
F:
	gG = m.G1
	Fn6255(m, gG+51240, 287, gG+2714)
	a = m.M
	Fn6697(m, l1, b+52, b+48, b+56)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jT
	a8 = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if a8 == 0 {
		af = l0
		U = l1
		ag = b
		ba = f
		ah = g
		ai = h
		goto h
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(jU)+64))
	if gH != 0 {
		goto bb
	}
	jV = m.Env.PyObject_Call(m, d, a8, int32(0))
	a = m.M
	aT = jV
an:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		goto ao
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
	if gK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gL {
		goto ap
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gM
	if gM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	if aT == 0 {
		af = l0
		U = l1
		ag = b
		ba = f
		ah = g
		ai = h
		goto h
	}
	gN = Fn6701(m, l0, aT, b+60)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if gN == 1 {
		goto bc
	}
	if gN != 0 {
		af = l0
		U = l1
		ag = b
		ba = f
		ah = g
		ai = h
		goto h
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gQ
	T = j2
	bz = f
	a9 = gQ
	at = g
	au = h
	goto C
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if 1073741823 < c3 {
		av = bX
		aw = bY
		ax = bZ
		ay = b0
		goto k
	}
	gz = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gz
	if gz != 0 {
		av = bX
		aw = bY
		ax = bZ
		ay = b0
		goto k
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	av = bX
	aw = bY
	ax = bZ
	ay = b0
	goto k
f:
	if F == 0 {
		av = O
		aw = P
		ax = Q
		ay = R
		goto k
	}
	jH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[136])))
	jI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(jI)+64))
	if gp != 0 {
		goto bd
	}
	jJ = m.Env.PyObject_Call(m, F, gn, int32(0))
	a = m.M
	aS = jJ
as:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto at
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if aS == 0 {
		f = O
		d = P
		g = Q
		h = R
		goto b
	}
	gt = Fn6701(m, l0, aS, b+60)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gu {
		goto au
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if gv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
au:
	if gt == 1 {
		goto be
	}
	if gt != 0 {
		f = O
		d = P
		g = Q
		h = R
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(gw)))
	c2 = gw
	c3 = jQ
	bX = O
	bY = P
	bZ = Q
	b0 = R
	goto ar
av:
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	O = gh
	P = gi
	Q = gj
	R = gk
	F = gl
	goto f
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto G
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
G:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f3
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == f3 {
		goto H
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f4 {
		goto H
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f5
	if f5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
H:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f6
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bU == f6 {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f7 {
		goto I
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = f8
	if f8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = by
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	if bV == ga {
		goto J
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gb {
		goto J
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gc
	if gc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
J:
	if an == 0 {
		goto K
	}
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto K
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	if as == 0 {
		O = ao
		P = ap
		Q = aq
		R = ar
		F = a6
		goto f
	}
	gf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gf {
		O = ao
		P = ap
		Q = aq
		R = ar
		F = a6
		goto f
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gg
	if gg != 0 {
		O = ao
		P = ap
		Q = aq
		R = ar
		F = a6
		goto f
	}
	gh = ao
	gi = ap
	gj = aq
	gk = ar
	gl = a6
	gm = as
	goto av
i:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = a7
	if bR == 0 {
		goto L
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fV {
		goto L
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fW
	if fW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
L:
	if Z == 0 {
		goto M
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto M
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	if ae == 0 {
		f = aa
		d = ab
		g = ac
		h = ad
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		f = aa
		d = ab
		g = ac
		h = ad
		goto b
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f0
	if f0 != 0 {
		f = aa
		d = ab
		g = ac
		h = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	f = aa
	d = ab
	g = ac
	h = ad
	goto b
N:
	jy = m.G26
	if S == jy {
		goto aw
	}
	jz = m.G14
	if S == jz {
		goto aw
	}
	jA = m.G5
	if S != jA {
		goto bg
	}
aw:
	jB = m.G26
	c0 = base.B2i32(S == jB)
bh:
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	if c0 < 0 {
		Z = an
		a7 = by
		aa = ao
		ab = ap
		ac = aq
		ad = ar
		ae = as
		goto i
	}
	if c0 != 0 {
		goto bf
	}
	jD = m.Env.PyThreadState_Get(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6286(m, jD, jE, jF, jG)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	Z = an
	a7 = by
	aa = ao
	ab = ap
	ac = aq
	ad = ar
	ae = as
	goto i
bi:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jv
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	jw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jw
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fR
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	jx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aA = b
	goto d
bj:
	fG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fG {
		goto ay
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fH
	if fH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bQ == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fI {
		goto O
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fJ
	if fJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	js = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[137])))
	if fK == 0 {
		goto bk
	}
	fL = m.G1
	fM = fK + -1
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[137]))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(fL+961620+fM<<2)+uint32(_consts[138])))
	m.Env.X_Py_NewReference(m, fN)
	a = m.M
	ch = fN
	goto af
c:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6160(m, jl)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6160(m, jm)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6160(m, jn)
	a = m.M
	fx = m.G1
	Fn6255(m, fx+51240, J, fx+2714)
	a = m.M
	Fn6697(m, l1, b+56, b+48, b+52)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jq
	bw = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bw == 0 {
		Z = i
		a7 = j
		aa = k
		ab = l
		ac = n
		ad = o
		ae = p
		goto i
	}
	bx = Fn6295(m, r, bw, 0)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aA:
	if bx == 0 {
		Z = i
		a7 = j
		aa = k
		ab = l
		ac = n
		ad = o
		ae = p
		goto i
	}
	fC = Fn6701(m, l0, bx, b+60)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fD {
		goto aB
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fE
	if fE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aB:
	if fC == 1 {
		goto bi
	}
	if fC != 0 {
		Z = i
		a7 = j
		aa = k
		ab = l
		ac = n
		ad = o
		ae = p
		goto i
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fF
	S = jr
	an = i
	by = j
	ao = k
	ap = l
	aq = n
	ar = o
	a6 = fF
	as = p
	goto N
aC:
	if fu == 0 {
		goto bl
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fv {
		cY = cX
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fv + 1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = i6
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	aR = cY
bn:
	i7 = m.G5
	if aR != i7 {
		goto bo
	}
	i8 = m.G1
	i9 = m.G16
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	m.Env.PyErr_SetString(m, ja, i8+67586)
	a = m.M
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
P:
	cW = 286
	fs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fs {
		q = l0
		s = l1
		e = b
		t = cW
		goto a
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ft
	if ft != 0 {
		q = l0
		s = l1
		e = b
		t = cW
		goto a
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	q = l0
	s = l1
	e = b
	t = cW
	goto a
bp:
	i4 = m.G4
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetObject(m, i5, dp)
	a = m.M
	bt = B
	goto P
l:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto aD
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	if a5 != 0 {
		bt = a5
		goto P
	}
	q = l0
	s = l1
	e = b
	t = 286
	goto a
bq:
	i2 = m.G4
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.Env.PyErr_SetObject(m, i3, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	a5 = B
	aQ = aj
	goto l
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		goto br
	}
	q = l0
	s = l1
	e = b
	t = 286
	goto a
a4:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck
	fm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ck
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i1
	if l2 == 0 {
		af = l0
		U = l1
		ag = b
		ba = cT
		ah = cU
		ai = cV
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fn {
		T = l2
		bz = cT
		a9 = fm
		at = cU
		au = cV
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fn + 1
	T = l2
	bz = cT
	a9 = fm
	at = cU
	au = cV
	goto C
bs:
	iX = m.G4
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.Env.PyErr_SetObject(m, iY, ea)
	a = m.M
	f = K
	d = H
	g = L
	h = N
	goto b
m:
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		f = aL
		d = aM
		g = aN
		h = aO
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		f = aL
		d = aM
		g = aN
		h = aO
		goto b
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = aL
	d = aM
	g = aN
	h = aO
	goto b
bt:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = K
	aM = H
	aN = L
	aO = N
	aP = al
	goto m
a3:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c9
	cP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c9
	cR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c9
	if l2 == 0 {
		f = cS
		d = cQ
		g = cP
		h = cR
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fi < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	av = cS
	aw = cQ
	ax = cP
	ay = cR
	goto k
a2:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	cH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bB
	fg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iU
	cL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cM
	cO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bB
	if l2 == cM {
		Z = cL
		a7 = cN
		aa = cI
		ab = cH
		ac = cJ
		ad = cK
		ae = cO
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fh {
		S = l2
		an = cL
		by = cN
		ao = cI
		ap = cH
		aq = cJ
		ar = cK
		a6 = fg
		as = cO
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fh + 1
	S = l2
	an = cL
	by = cN
	ao = cI
	ap = cH
	aq = cJ
	ar = cK
	a6 = fg
	as = cO
	goto N
aE:
	if bl == 0 {
		goto Q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fa {
		goto Q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fb
	if fb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Q:
	if bm == 0 {
		goto R
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fc {
		goto R
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fd
	if fd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	if bs == 0 {
		O = bn
		P = bo
		Q = bp
		R = bq
		F = br
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fe {
		O = bn
		P = bo
		Q = bp
		R = bq
		F = br
		goto f
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ff
	if ff == 0 {
		gh = bn
		gi = bo
		gj = bp
		gk = bq
		gl = br
		gm = bs
		goto av
	}
	O = bn
	P = bo
	Q = bp
	R = bq
	F = br
	goto f
a1:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cj
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cj
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cj
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cj
	if l2 != 0 {
		bl = e6
		bm = e9
		bn = e5
		bo = e3
		bp = e2
		bq = e4
		br = e7
		bs = e8
		goto aE
	}
	i = e6
	j = e9
	k = e5
	l = e3
	n = e2
	o = e4
	r = e7
	p = e8
	J = 291
	goto c
p:
	if bP == 0 {
		goto bv
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eT {
		cG = cF
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eT + 1
	iF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = iF
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	I = cG
bx:
	iG = m.G5
	if I != iG {
		goto by
	}
	iH = m.G1
	iI = m.G16
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetString(m, iJ, iH+67586)
	a = m.M
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
bz:
	eQ = m.G26
	eR = base.B2i32(am == eQ)
	if am == eQ {
		bP = eR
		goto p
	}
	iE = m.G14
	if am == iE {
		bP = eR
		goto p
	}
	eS = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if 0 <= eS {
		bP = eS
		goto p
	}
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
a0:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ci
	eK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ci
	eM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ci
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ci
	if l2 != 0 {
		bl = eM
		bm = eP
		bn = eL
		bo = eJ
		bp = eI
		bq = eK
		br = eN
		bs = eO
		goto aE
	}
	i = eM
	j = eP
	k = eL
	l = eJ
	n = eI
	o = eK
	r = eN
	p = eO
	J = 289
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cC = iu
bA:
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if aK == 0 {
		goto bB
	}
	iv = m.G5
	if aK != iv {
		goto bC
	}
bB:
	eD = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if eD != 0 {
		cC = eD
		goto bA
	}
	cD = 0
	C = cD
	D = cD
	E = cD
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eG
	ix = m.G5
	if am != ix {
		goto bz
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iz = m.G5
	if iy != iz {
		bP = eG
		goto p
	}
	iA = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < eH {
		goto bE
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = eH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	iC = m.G5
	iD = Fn6724(m, iC)
	a = m.M
	aX = b
	aY = iD
	goto g
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c8
	cy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c8
	cA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if l2 == 0 {
		aL = cy
		aM = cw
		aN = cz
		aO = cB
		aP = cA
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eA {
		am = l2
		bi = cx
		u = cy
		v = cw
		w = cz
		x = cB
		y = cA
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eA + 1
	am = l2
	bi = cx
	u = cy
	v = cw
	w = cz
	x = cB
	y = cA
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dS
	if dS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aG:
	dT = b + 40
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cp = ia
bF:
	aE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aE == 0 {
		goto bG
	}
	ib = m.G5
	if aE != ib {
		goto bH
	}
bG:
	dU = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if dU != 0 {
		cp = dU
		goto bF
	}
	cq = 0
	K = cq
	L = cq
	N = cq
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(id)+8))
	if bJ != 0 {
		goto bJ
	}
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX + 6577
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, dX+67870, b+16)
	a = m.M
	f = K
	d = H
	g = L
	h = N
	goto b
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 == 0 {
		a5 = cn
		aQ = cm
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dQ {
		co = l2
		bf = cn
		H = cm
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dQ + 1
	co = l2
	bf = cn
	H = cm
	goto T
aX:
	hR = m.G5
	if l2 == hR {
		goto bK
	}
	da = 282
	if l2 == 0 {
		q = l0
		s = l1
		e = b
		t = da
		goto a
	}
	hS = m.G1
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+38893)
	a = m.M
	q = l0
	s = l1
	e = b
	t = da
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	if bC == 0 {
		db = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = db + 6291
		hW = m.G17
		hX = *(*int32)(unsafe.Add(a, uint32(hW)))
		hY = m.Env.PyErr_Format(m, hX, db+67870, b)
		a = m.M
		q = l0
		s = l1
		e = b
		t = 286
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dc {
		V = bC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dc + 1
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	V = h0
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	h1 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h2 = m.G32
	if h1 == h2 {
		goto bM
	}
	aZ = 0
	bd = V
	dh = -2147483647
	di = b + 40
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h3
	dj = 0
	B = Fn6235(m, bd, di, dh, dj)
	a = m.M
	if aZ == dj {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dm {
		goto aH
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dn
	if dn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if B != 0 {
		goto bO
	}
	q = l0
	s = l1
	e = b
	t = 286
	goto a
bM:
	bD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dd + 1
bP:
	de = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < de {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = de + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto aI
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	aZ = bD
	bd = bE
	dh = 2
	di = b + 36
	goto bN
bO:
	h4 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[139])))
	aB = m.Env.X_PyType_Lookup(m, do, dp)
	a = m.M
	if aB == 0 {
		goto bp
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(h5)+136))
	if dq != 0 {
		goto bR
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dr {
		aj = aB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dr + 1
	aj = aB
aJ:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dt
	h6 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[140])))
	aC = m.Env.X_PyType_Lookup(m, du, dv)
	a = m.M
	if aC == dt {
		goto bq
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+136))
	if dx != 0 {
		goto bS
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dy + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dz = dw
	aD = aC
bU:
	h8 = m.G32
	if dz == h8 {
		goto bV
	}
	a0 = 0
	be = aD
	dE = b + 40
	dF = -2147483648
bW:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	a1 = Fn6235(m, be, dE, dF, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	if a0 == cl {
		goto V
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dI {
		goto aK
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dJ
	if dJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	if a1 == dK {
		a5 = B
		aQ = aj
		goto l
	}
	dL = Fn6701(m, l0, a1, b+60)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dM {
		goto aL
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dN
	if dN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if dL == 1 {
		goto bX
	}
	if dL != 0 {
		a5 = B
		aQ = aj
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	co = h9
	bf = B
	H = aj
	goto T
bR:
	ds = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, aB, B, do)
	a = m.M
	if ds == 0 {
		bt = B
		goto P
	}
	aj = ds
	goto aJ
bS:
	bF = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, aC, B, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	if bF == 0 {
		a5 = B
		aQ = aj
		goto l
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dz = h7
	aD = bF
	goto bU
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dA {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
bY:
	dB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dB {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dB + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto aM
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	a0 = bG
	be = bH
	dE = b + 36
	dF = 1
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bI == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aA = b
	goto d
bH:
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
b0:
	cr = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dW + 1
b1:
	ic = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	K = aE
	L = cr
	N = ic
	goto bI
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dY {
		W = bJ
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY + 1
	ii = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	W = ij
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	ik = *(*int32)(unsafe.Add(a, uint32(W)+4))
	il = m.G32
	if ik == il {
		goto b3
	}
	bK = -2147483647
	ak = 0
	aF = W
	bL = dT
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	im = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = im
	d3 = 0
	aG = Fn6235(m, aF, bL, bK, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if ak == d3 {
		goto Y
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	if aG == d8 {
		f = K
		d = H
		g = L
		h = N
		goto b
	}
	in = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[139])))
	aH = m.Env.X_PyType_Lookup(m, d9, ea)
	a = m.M
	if aH == 0 {
		goto bs
	}
	io = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(io)+136))
	if eb != 0 {
		goto b4
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ec {
		al = aH
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ec + 1
	al = aH
aO:
	ip = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[140])))
	aI = m.Env.X_PyType_Lookup(m, ee, ef)
	a = m.M
	if aI == 0 {
		goto bt
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+136))
	if eh != 0 {
		goto b5
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ei + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = aI
	ej = eg
b7:
	ir = m.G32
	if ej == ir {
		goto b8
	}
	bh = aJ
	a3 = 0
	eo = dT
	ep = -2147483648
b9:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = Fn6235(m, bh, eo, ep, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if a3 == cv {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < es {
		goto aP
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = et
	if et != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aP:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eu
	if a4 == eu {
		aL = K
		aM = H
		aN = L
		aO = N
		aP = al
		goto m
	}
	ev = Fn6701(m, l0, a4, b+60)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ew {
		goto aQ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ex
	if ex != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if ev == 1 {
		goto ca
	}
	if ev != 0 {
		aL = K
		aM = H
		aN = L
		aO = N
		aP = al
		goto m
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(b)+48))
	am = is
	bi = it
	u = K
	v = H
	w = L
	x = N
	y = al
	goto S
b3:
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dZ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dZ + 1
cb:
	d0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d0 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	cs = 2
	ct = b + 36
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		bK = cs
		ak = bg
		aF = a2
		bL = ct
		goto X
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		bK = cs
		ak = bg
		aF = a2
		bL = ct
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	bK = cs
	ak = bg
	aF = a2
	bL = ct
	goto X
b4:
	ed = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, aH, aG, d9)
	a = m.M
	if ed == 0 {
		f = K
		d = H
		g = L
		h = N
		goto b
	}
	al = ed
	goto aO
b5:
	bM = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, aI, aG, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	if bM == 0 {
		aL = K
		aM = H
		aN = L
		aO = N
		aP = al
		goto m
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aJ = bM
	ej = iq
	goto b7
b8:
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ek {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ek + 1
cd:
	el = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = el + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	em = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < em {
		goto aR
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = en
	if en != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aR:
	bh = bN
	a3 = cu
	eo = b + 36
	ep = 1
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bO == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aA = b
	goto d
bC:
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eE + 1
cf:
	cE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eF + 1
cg:
	iw = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	C = cE
	D = aK
	E = iw
	goto bD
bv:
	X = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	if X == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = 291
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if bj < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	I = X
	goto bx
ch:
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	if bj == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto ab
by:
	iK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iL = m.G9
	if iK != iL {
		goto ci
	}
	iM = *(*int32)(unsafe.Add(a, uint32(I)))
	if iM != 1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iO = m.G26
	if bk == iO {
		goto aS
	}
	iP = m.G14
	if bk == iP {
		goto aS
	}
	iQ = m.G5
	if bk != iQ {
		goto ck
	}
aS:
	iR = m.G26
	fu = base.B2i32(bk == iR)
	goto aC
aT:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto n
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eX
	iN = m.G9
	eY = Fn6235(m, iN, b+40, -2147483647, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	if eY != 0 {
		goto cl
	}
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
cj:
	eU = m.Env.PyDict_Copy(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eU
	if eU == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = 291
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW == 0 {
		goto aT
	}
	goto n
cl:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto n
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto n
	}
	goto aT
ck:
	e1 = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	if 0 <= e1 {
		fu = e1
		goto aC
	}
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = 291
	goto c
bu:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fj
	c2 = l2
	c3 = fj
	bX = cS
	bY = cQ
	bZ = cP
	b0 = cR
	goto ar
br:
	fo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fo {
		bb = l0
		aW = b
		goto j
	}
	fp = fo + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = fp
	cb = l0
	c6 = l2
	cc = b
	c7 = fp
	goto ag
bl:
	Y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	if Y == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = 291
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bu < 1073741824 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aR = Y
	goto bn
cm:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	if bu == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu
	if bu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto ac
bo:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = m.Env.PyDict_Update(m, bv, aR)
	a = m.M
	if -1 < jb {
		goto bj
	}
	fw = 291
	jc = m.G4
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_ExceptionMatches(m, jd)
	a = m.M
	if je == 0 {
		i = C
		j = D
		k = u
		l = v
		n = w
		o = x
		r = y
		p = E
		J = fw
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jg
	jh = m.G1
	ji = m.G16
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, jh+59182, b+32)
	a = m.M
	i = C
	j = D
	k = u
	l = v
	n = w
	o = x
	r = y
	p = E
	J = fw
	goto c
bk:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[141])))
	fO = m.Env.X_PyObject_GC_New(m, ju)
	a = m.M
	if fO != 0 {
		ch = fO
		goto af
	}
	cZ = 0
	fP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fP {
		aX = b
		aY = cZ
		goto g
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fQ
	if fQ != 0 {
		aX = b
		aY = cZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aX = b
	aY = cZ
	goto g
bg:
	jC = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	c0 = jC
	goto bh
bd:
	jK = m.G1
	jL = m.Env.Py_EnterRecursiveCall(m, jK+14034)
	a = m.M
	if jL != 0 {
		goto aU
	}
	gq = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, F, gn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gq != 0 {
		aS = gq
		goto as
	}
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto aU
	}
	jN = m.G1
	jO = m.G24
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	m.Env.PyErr_SetString(m, jP, jN+53319)
	a = m.M
aU:
	aS = 0
	goto as
be:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gx {
		goto ad
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gy
	if gy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	aA = b
	goto d
bb:
	jW = m.G1
	jX = m.Env.Py_EnterRecursiveCall(m, jW+14034)
	a = m.M
	if jX != 0 {
		goto aV
	}
	gI = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gI != 0 {
		aT = gI
		goto an
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY != 0 {
		goto aV
	}
	jZ = m.G1
	j0 = m.G24
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	m.Env.PyErr_SetString(m, j1, jZ+53319)
	a = m.M
aV:
	aT = 0
	goto an
bc:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j3
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gR
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	aA = b
	goto d
a9:
	ka = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	c4 = ka
	goto ba
a6:
	ki = m.G1
	kj = m.Env.Py_EnterRecursiveCall(m, ki+14034)
	a = m.M
	if kj != 0 {
		goto aW
	}
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, G, ht, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hv != 0 {
		aV = hv
		goto ah
	}
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk != 0 {
		goto aW
	}
	kl = m.G1
	km = m.G24
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	m.Env.PyErr_SetString(m, kn, kl+53319)
	a = m.M
aW:
	aV = 0
	goto ah
a7:
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ca == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hD {
		goto ae
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hE
	if hE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = 8
	aA = A
	goto d
}
