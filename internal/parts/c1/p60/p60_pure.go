//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p59"
	"unsafe"
)

func Fn397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		d = e
	}
	return d
}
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
	Fn277(m, gy+23057, o, gy+2009)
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
	m.Env.PyErr_SetString(m, gO, gM+38944)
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
	kA = m.Env.PyErr_Format(m, kz, kx+107322, b)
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
	bL = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[12]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[13]))) = aR
	a7 = 0
	if aR != 0 {
		goto ap
	}
	b = a7
	c = 1
a:
	kJ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[12])))
	if fP == 0 {
		goto aq
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[13])))
	if b^1|base.B2i32(kL == 0) != 0 {
		a6 = fP
		goto ar
	}
	bJ = m.G1
	Fn3230(m, bJ+12071, c, bJ+1058)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[12])))
	if fQ == 0 {
		goto h
	}
	a6 = fQ
ar:
	kM = m.G1
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[12]))) = 0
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[12])))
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
	m.Env.PyErr_SetString(m, fY, fW+100676)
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
	bQ = m.Env.PyImport_AddModuleRef(m, bP+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[14]))) = bQ
	if bQ == 0 {
		b = a7
		c = 1
		goto a
	}
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[15]))) = bS
	if bS == 0 {
		b = a7
		c = 1
		goto a
	}
	bT = 0
	a8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[14])))
	f1 = m.Env.PyObject_SetAttrString(m, fZ, a8+88690, f0)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ba + 12076
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba + 58180
	bV = d + 48
	f3 = m.Env.PyOS_snprintf(m, bV, int32(200), ba+79676, d+bU)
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
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[16]))) = bY
	if bY == 0 {
		b = bX
		c = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+107542, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[17]))) = b1
	if b1 == 0 {
		b = bZ
		c = 1
		goto a
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+107542, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[18]))) = b4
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
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+274400+bd))))
	aa = b6
	aS = f7 | 65280
	S = bd + 1
ax:
	if aS&1 == 0 {
		goto ay
	}
	f8 = m.G1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+274400+S))))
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
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+274016+aW))))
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
	b9 = ga + 274400 + S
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
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb+274400+S+2))))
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
	m.Env.PyErr_SetString(m, kI, kG+78180)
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
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[19]))) = ch
	if ch == 0 {
		goto g
	}
	gi = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, H+2, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[20]))) = ci
	if ci == 0 {
		goto g
	}
	gj = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, H+103, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[21]))) = cj
	if cj == 0 {
		goto g
	}
	gk = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, H+146, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[22]))) = ck
	if ck == 0 {
		goto g
	}
	gl = m.G1
	cl = m.Env.PyBytes_FromStringAndSize(m, H+208, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[23]))) = cl
	if cl == 0 {
		goto g
	}
	gm = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, H+239, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[24]))) = cm
	if cm == 0 {
		goto g
	}
	gn = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, H+253, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[25]))) = cn
	if cn == 0 {
		goto g
	}
	gp = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, H+277, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[26]))) = co
	if co == 0 {
		goto g
	}
	gq = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, H+289, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[27]))) = cp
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr+935668+bl)))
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
	*(*int32)(unsafe.Add(a, uint32(gg+935668+aW+160))) = aY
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
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[28]))) = cu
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
	cx = Fn3215(m, 0, cw+750400, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[29]))) = cx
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[29])))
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
	cD = Fn3215(m, cA, cB+750488, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[30]))) = cD
	if cD == cC {
		goto aO
	}
	cE = m.G1
	cF = 0
	cG = Fn3215(m, cF, cE+750508, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[31]))) = cG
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
	gF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[29])))
	cH = Fn3215(m, gF, bo+751088, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[32]))) = cH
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[33])))
	if gI == 0 {
		goto aR
	}
	bp = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	gK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[34])))
	gL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[35])))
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
	gO = m.Env.PyDict_GetItemString(m, bq, gN+12076)
	a = m.M
	if gO != 0 {
		goto aS
	}
	cI = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[12])))
	gQ = m.Env.PyDict_SetItemString(m, bq, cI+12076, gP)
	a = m.M
	if gQ < 0 {
		goto e
	}
aS:
	w = m.G1
	br = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39]))) = w + 936204
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40]))) = w + 936120
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[41]))) = w + 936092
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gR
	cJ = 1
	cK = m.Env.PyTuple_FromArray(m, d+48, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43]))) = cK
	if cK != 0 {
		goto aT
	}
	b = cJ
	c = 1
	goto a
aN:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[29])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gY
	cM = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[45])))
	T = Fn3222(m, gZ, d+48, cM)
	a = m.M
	if T == 0 {
		b = cM
		c = 1
		goto a
	}
	cN = 1
	g0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[44])))
	ab = Fn3223(m, T, cO)
	a = m.M
	if ab == 0 {
		D = cN
		E = T
		goto f
	}
	cP = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[13])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g4
	cV = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[47])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[46])))
	ac = Fn3223(m, U, cX)
	a = m.M
	if ac == 0 {
		D = cW
		E = U
		goto f
	}
	cY = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[13])))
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
	ha = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	bs = 1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[49])))
	V = Fn3222(m, hb, d+48, bs)
	a = m.M
	if V == 0 {
		b = bs
		c = 3
		goto a
	}
	c4 = 3
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[48])))
	ad = Fn3223(m, V, c5)
	a = m.M
	if ad == 0 {
		D = c4
		E = V
		goto f
	}
	c6 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[13])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[52])))
	F = Fn3222(m, hi, d+48, 2)
	a = m.M
	if F == 0 {
		b = bs
		c = 4
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[51])))
	aZ = 4
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[50])))
	ae = Fn3223(m, F, dd)
	a = m.M
	if ae == 0 {
		D = aZ
		E = F
		goto f
	}
	de = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[13])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[13])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hp
	x = 1
	hq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[54])))
	W = Fn3222(m, hq, d+48, x)
	a = m.M
	if W == 0 {
		b = x
		c = 8
		goto a
	}
	dn = 8
	hr = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[53])))
	ag = Fn3223(m, W, do)
	a = m.M
	if ag == 0 {
		D = dn
		E = W
		goto f
	}
	dp = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[13])))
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
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hx
	kT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = kT
	hy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59])))
	q = Fn3222(m, hy, d+48, 5)
	a = m.M
	if q == 0 {
		b = x
		c = 9
		goto a
	}
	aw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[60])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[58])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[56])))
	G = 9
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[55])))
	ah = Fn3223(m, q, dy)
	a = m.M
	if ah == 0 {
		D = G
		E = q
		goto f
	}
	dz = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[13])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[13])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[13])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[13])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[13])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[48])))
	am = Fn3224(m, hP)
	a = m.M
	if am == 0 {
		b = x
		c = 13
		goto a
	}
	dQ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[61])))
	hR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[16])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[13])))
	hT = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[62])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[48])))
	ao = Fn3224(m, hW)
	a = m.M
	if ao == 0 {
		b = x
		c = 16
		goto a
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[63])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[62])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[13])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[64])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[42])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[65])))
	ia = m.Env.PyDict_SetItem(m, z, h8, h9)
	a = m.M
	if ia < 0 {
		o = bw
		p = z
		goto d
	}
	ed = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[66])))
	ic = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[67])))
	id = m.Env.PyDict_SetItem(m, z, ib, ic)
	a = m.M
	if id < 0 {
		o = bw
		p = z
		goto d
	}
	ax = m.G1
	bx = 0
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[68])))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[69])))
	ih = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	ii = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[70])))
	O = Fn3227(m, ax+750272, bx, ie, bx, ig, ih, ii)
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
	ik = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[13])))
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[68])))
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
	in = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[71])))
	io = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[65])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[66])))
	ir = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[65])))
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
	it = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[72])))
	iu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
	iv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	iw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[73])))
	P = Fn3227(m, az+750288, em, it, em, iu, iv, iw)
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
	iy = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[13])))
	iz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[72])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[74])))
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[75])))
	iD = m.Env.PyDict_SetItem(m, B, iB, iC)
	a = m.M
	if iD < 0 {
		o = bz
		p = B
		goto d
	}
	er = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[66])))
	iF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[76])))
	iG = m.Env.PyDict_SetItem(m, B, iE, iF)
	a = m.M
	if iG < 0 {
		o = bz
		p = B
		goto d
	}
	aB = m.G1
	bA = 0
	iH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[77])))
	iI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[69])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[13])))
	iK = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[78])))
	Q = Fn3227(m, aB+750304, bA, iH, bA, iI, iJ, iK)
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
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[13])))
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[77])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[79])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[55])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[42])))
	iT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[65])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	iW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[55])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[69])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	R = Fn3227(m, aD+750320, eC, iY, eC, iZ, i0, i1)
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
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[13])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[80])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[82])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[79])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[55])))
	ja = m.Env.PyDict_SetItem(m, C, i8, i9)
	a = m.M
	if ja < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	eI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[66])))
	jc = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[67])))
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
	je = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[83])))
	jf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
	jg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13])))
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[84])))
	I = Fn3227(m, aF+750336, bC, je, bC, jf, jg, jh)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[85])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[86])))
	jp = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[87])))
	js = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[57])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[88])))
	jv = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[60])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[66])))
	jy = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[67])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[89])))
	eW = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[69])))
	jC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	jD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[90])))
	J = Fn3227(m, aI+750352, 8, jA, eW, jB, jC, jD)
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
	eX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[91])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[82])))
	jL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[16])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[13])))
	jO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[82])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[92])))
	jR = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[69])))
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
	jS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[79])))
	jT = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[55])))
	jU = m.Env.PyDict_SetItem(m, v, jS, jT)
	a = m.M
	if jU < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	e9 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[42])))
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[65])))
	jX = m.Env.PyDict_SetItem(m, v, jV, jW)
	a = m.M
	if jX < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	fa = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[66])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[67])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[93])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[13])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[94])))
	K = Fn3227(m, aK+750368, bD, j1, bD, j2, j3, j4)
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
	fb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[85])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[86])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[58])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[87])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[57])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[88])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[60])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[66])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[67])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	fo = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[69])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[13])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[96])))
	L = Fn3227(m, aN+750384, 8, kn, fo, ko, kp, kq)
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
	fp = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[91])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[92])))
	ky = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[16])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[13])))
	kB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[92])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[13])))
	kE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[97])))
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
	m.Env.PyErr_SetString(m, kQ, kO+12071)
	a = m.M
	goto h
as:
	fT = 0
	goto at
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
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 78808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 107542
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+106922, b)
	a = m.M
d:
	gW = m.G1
	Fn4497(m, gW+78780, 142, gW+1938)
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
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[101])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[102])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[100])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[103])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[100])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[101])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[102])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[100])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[104])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[99])))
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
	g0 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+78808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 78808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 107542
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+106922, b+32)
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
	Fn4497(m, gN+78780, l, gN+1938)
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
	Fn4497(m, gL+78780, q, gL+1938)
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
	Fn4497(m, cT+78780, 144, cT+1938)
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
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[100])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[101])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[105])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[100])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[104])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[103])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[106])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[101])))
	K = Fn4490(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 154
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[102])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[103])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[101])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[104])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[102])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[104])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[106])))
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
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[101])))
	Q = Fn4490(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 161
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[102])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[103])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[101])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[102])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[104])))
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
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[98])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 78860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 107542
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+106922, b)
	a = m.M
d:
	gW = m.G1
	Fn4497(m, gW+78832, 172, gW+1938)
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
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[100])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[101])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[107])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[100])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[103])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[100])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[101])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[107])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[100])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[104])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[99])))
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
	g0 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+78860)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 78860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 107542
	g1 = m.G16
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+106922, b+32)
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
	Fn4497(m, gN+78832, l, gN+1938)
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
	Fn4497(m, gL+78832, q, gL+1938)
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
	Fn4497(m, cT+78832, 174, cT+1938)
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
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[100])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[101])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[105])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[100])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[104])))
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[103])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[106])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[101])))
	K = Fn4490(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 184
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[107])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[103])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[101])))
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[104])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[107])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[104])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[106])))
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
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[101])))
	Q = Fn4490(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 191
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[107])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[103])))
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[101])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[107])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[104])))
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
	Fn6255(m, hO+51172, t, hO+2714)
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
	ht = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[108])))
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
	Fn6255(m, gG+51132, 287, gG+2714)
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
	gn = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[108])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[109])))
	if fK == 0 {
		goto bk
	}
	fL = m.G1
	fM = fK + -1
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[109]))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(fL+962084+fM<<2)+uint32(_consts[110])))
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
	Fn6255(m, fx+51132, J, fx+2714)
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
	m.Env.PyErr_SetString(m, ja, i8+67634)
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
	m.Env.PyErr_SetString(m, iJ, iH+67634)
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
	ih = m.Env.PyErr_Format(m, ig, dX+67918, b+16)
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
	m.Env.PyErr_SetString(m, hU, hS+39036)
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
		hY = m.Env.PyErr_Format(m, hX, db+67918, b)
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
	dp = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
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
	dv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[112])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[111])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[112])))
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
	jk = m.Env.PyErr_Format(m, jj, jh+59230, b+32)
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[113])))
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
	jL = m.Env.Py_EnterRecursiveCall(m, jK+14230)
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
	m.Env.PyErr_SetString(m, jP, jN+53211)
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
	jX = m.Env.Py_EnterRecursiveCall(m, jW+14230)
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
	m.Env.PyErr_SetString(m, j1, jZ+53211)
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
	kj = m.Env.Py_EnterRecursiveCall(m, ki+14230)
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
	m.Env.PyErr_SetString(m, kn, kl+53211)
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
func Fn8429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, hY, b, c, hZ, h0, b5, dl, h1, h2, h3, dm, h4, b6, h5, aM int32
	var dn, do, h6, h7, h8, dp, b7, b8, b9, ca, dq, dr, ab, h9, ds, ia int32
	var dt, ib, ic, w, du, dv, dw, dx, id, ie, dy, ig, ih, ii, cb, ij int32
	var ik, cc, cd, dz, dA, dB, dC, dD, aN, dE, av, il, im, dF, in, dG int32
	var dH, dI, dJ, bn, ce, dK, dL, io, cf, ac, ip, dM, cg, dN, ch, dO int32
	var iq, x, y, z, dP, bo, dQ, ir, is, it, dR, dS, dT, dU, dV, iu int32
	var dW, q, iv, iw, ix, aO, aP, dX, dY, ci, cj, dZ, d0, Q, ad, bp int32
	var bq, iy, iz, d1, aw, d2, d3, d4, d5, d6, d7, d8, br, d9, ea, iA int32
	var ck, d, e, f, eb, bs, ec, ed, aQ, cl, ax, iB, ee, iC, cm, iD int32
	var ef, iE, iF, ae, eg, iG, iH, iI, eh, ei, ej, iJ, cn, iK, aR, ek int32
	var el, iL, iM, iN, em, co, bt, en, eo, ep, iO, iP, iQ, eq, er, es int32
	var r, s, t, bu, et, eu, ay, ev, iR, bv, af, R, iS, ew, iT, iU int32
	var iV, iW, iX, cp, ex, ey, cq, iY, ez, cr, eA, iZ, i0, cs, eB, az int32
	var eC, eD, i1, eE, eF, bw, eG, eH, eI, i2, ct, i3, aS, eJ, eK, i4 int32
	var i5, i6, eL, ag, i7, cu, bx, eM, eN, aA, by, i8, eO, eP, i9, eQ int32
	var ja, eR, jb, jc, o, aT, bz, cv, jd, eS, eT, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, bA, jp, cw, bB, eU, v, ah, cx, jq, eV int32
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, aU, cy, S, jD int32
	var jE, eW, jF, jG, cz, eX, eY, eZ, e0, bC, e1, e2, e3, e4, aB, e5 int32
	var jH, cA, jI, aV, e6, e7, jJ, jK, jL, e8, g, e9, jM, cB, jN, aW int32
	var fa, fb, jO, jP, jQ, fc, D, jR, fd, jS, fe, jT, jU, E, F, ff int32
	var fg, jV, jW, cC, cD, fh, fi, fj, fk, aC, aX, fl, fm, cE, u, fn int32
	var fo, fp, fq, bD, p, jX, fr, fs, jY, jZ, j0, ft, j1, j2, j3, bE int32
	var j4, j5, j6, j7, j8, j9, fu, cF, ka, fv, fw, fx, kb, cG, fy, kc int32
	var kd, T, fz, ke, kf, kg, fA, fB, kh, ki, cH, cI, fC, fD, fE, fF int32
	var aY, fG, cJ, fH, kj, kk, bF, fI, fJ, fK, fL, fM, fN, fO, fP, cK int32
	var fQ, fR, bG, kl, km, kn, ai, aj, ak, al, am, fS, fT, fU, cL, cM int32
	var cN, cO, cP, aZ, a0, bH, cQ, cR, cS, cT, cU, cV, an, ao, ap, bI int32
	var aq, ar, as, aD, bJ, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, G, cW, ko, f8, f9, cX, ga, a1, gb, cY, gc, a2, a3, gd int32
	var cZ, ge, gf, gg, gh, bK, gi, gj, gk, gl, gm, gn, aE, bL, bM, kp int32
	var kq, bN, gp, gq, gr, gs, gt, gu, bO, U, kr, gv, ks, c0, kt, gw int32
	var ku, kv, aF, kw, kx, bP, c1, gx, gy, gz, gA, gB, a4, aG, gC, gD int32
	var aH, gE, gF, gG, gH, gI, gJ, c2, gK, ky, kz, kA, gL, gM, gN, gO int32
	var kB, c3, kC, a5, gP, gQ, kD, kE, kF, gR, c4, at, gS, kG, c5, kH int32
	var a6, gT, gU, kI, kJ, kK, gV, H, kL, gW, kM, gX, kN, kO, A, V int32
	var gY, gZ, kP, kQ, bQ, c6, g0, g1, g2, g3, aI, a7, g4, g5, c7, B int32
	var g6, g7, g8, g9, a8, C, kR, ha, hb, kS, kT, kU, hc, kV, kW, kX int32
	var kY, kZ, c8, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var aJ, a9, hd, he, c9, da, hf, hg, au, W, bR, bS, ld, le, hh, ba int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, lf, h int32
	var i, j, k, l, n, bT, bU, bV, bW, bX, bY, bZ, db, dc, dd, de int32
	var df, dg, dh, di, hw, hx, hy, aK, bb, bc, bd, be, hz, bf, bg, bh int32
	var hA, b0, hB, hC, hD, hE, hF, hG, bi, bj, dj, I, J, K, L, N int32
	var O, b1, hH, hI, hJ, hK, aL, bk, X, Y, Z, bl, aa, b2, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, b3, hT, hU, lg, hV, bm, b4, dk, lh, hW int32
	var hX int32
	_, _, _, _, _, _, _ = ii, it, iQ, j0, kq, kU, k9
	P = 0
	hY = m.G0
	b = hY - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hZ {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
		hW = b
		hX = P
	}
a9:
	m.G0 = hW + 160
	return hX
ac:
	lh = *(*int32)(unsafe.Add(a, uint32(dk)+156))
	hW = dk
	hX = lh
	goto a9
i:
	*(*int32)(unsafe.Add(a, uint32(bm)+56)) = -1
	Fn8175(m, bm)
	a = m.M
	dk = b4
	goto ac
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+148))
	if b2 == 0 {
		goto l
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		goto l
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
l:
	if Y == 0 {
		goto m
	}
	hN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hN {
		goto m
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hO
	if hO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if aa == 0 {
		goto n
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto n
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if Z == 0 {
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hR {
		goto o
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hS
	if hS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+144))
	if b3 == 0 {
		goto p
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hT {
		goto p
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hU
	if hU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
p:
	lg = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	if lg == 0 {
		bm = aL
		b4 = X
		goto i
	}
	hV = m.G1
	Fn8383(m)
	a = m.M
	Fn8164(m, hV+7417, bl, hV+1010)
	a = m.M
	bm = aL
	b4 = X
	goto i
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b1 == 0 {
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hH {
		goto q
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hI
	if hI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
q:
	if J == 0 {
		aL = l0
		bk = I
		X = b
		Y = K
		Z = L
		bl = N
		aa = O
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hJ {
		aL = l0
		bk = I
		X = b
		Y = K
		Z = L
		bl = N
		aa = O
		goto e
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hK
	if hK != 0 {
		aL = l0
		bk = I
		X = b
		Y = K
		Z = L
		bl = N
		aa = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aL = l0
	bk = I
	X = b
	Y = K
	Z = L
	bl = N
	aa = O
	goto e
f:
	dj = 0
	I = l1
	J = dj
	K = dj
	L = bi
	N = bj
	O = dj
	goto c
ad:
	hA = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hz
	if b0 == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	if bf == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	if bg == 0 {
		I = aK
		J = bb
		K = bc
		L = bd
		N = be
		O = bh
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hF {
		I = aK
		J = bb
		K = bc
		L = bd
		N = be
		O = bh
		goto c
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hG
	if hG != 0 {
		I = aK
		J = bb
		K = bc
		L = bd
		N = be
		O = bh
		goto c
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	I = aK
	J = bb
	K = bc
	L = bd
	N = be
	O = bh
	goto c
ae:
	hy = 0
	aK = l1
	bb = hw
	bc = hy
	bd = hx
	be = ax
	hz = d
	bf = e
	bg = f
	bh = hy
	goto ad
t:
	aK = db
	bb = 0
	bc = dc
	bd = dd
	be = de
	hz = df
	bf = dg
	bg = dh
	bh = di
	goto ad
j:
	db = bT
	dc = 0
	dd = bU
	de = bV
	df = bW
	dg = bX
	dh = bY
	di = bZ
	goto t
a:
	bT = h
	bU = i
	bV = j
	bW = k
	bX = l
	bY = n
	bZ = 0
	goto j
af:
	h = l1
	i = 0
	j = ax
	k = d
	l = e
	n = f
	goto a
u:
	h = l1
	i = 0
	j = 320
	k = d
	l = e
	n = f
	goto a
ag:
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < hv {
		bm = l0
		b4 = b
		goto i
	}
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(lf))) = hv + 1
	bm = l0
	b4 = b
	goto i
ah:
	kr = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[114])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ks)+44))
	kt = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gw == 0 {
		goto ba
	}
	ku = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c0, gv)
	a = m.M
	aF = ku
bb:
	if aF == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kx = m.G32
	if kw == kx {
		goto bc
	}
	gB = b + 100
	a4 = U
	aG = 0
	gC = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	gD = 0
	aH = Fn8157(m, a4, gB, gC, gD)
	a = m.M
	if aG == gD {
		goto v
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gE {
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gF
	if gF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	gG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gG {
		goto ai
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gH
	if gH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ai:
	gI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gI {
		goto aj
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gJ
	if gJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	if aH == c2 {
		h = l1
		i = c2
		j = ax
		k = d
		l = e
		n = f
		goto a
	}
	gK = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[115])))
	kA = m.Env.PyDict_SetItem(m, aQ, kz, aH)
	a = m.M
	if kA < gK {
		hw = aH
		hx = gK
		goto ae
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gL {
		goto ak
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gM
	if gM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gN
	gO = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[116])))
	c3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[117])))
	kC = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kB, c3, kC)
	a = m.M
	if a5 == gN {
		goto be
	}
	gP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gP + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	at = a5
bg:
	gS = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[116])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[118])))
	kH = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kG, c5, kH)
	a = m.M
	if a6 == 0 {
		goto bh
	}
	gT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gT {
		H = a6
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gT + 1
	H = a6
al:
	kL = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[119])))
	kM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if gX == 0 {
		goto bi
	}
	kN = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, H, gW)
	a = m.M
	A = kN
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	V = 320
	if A == 0 {
		h = l1
		i = H
		j = V
		k = d
		l = e
		n = f
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto am
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	kP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kQ = m.G32
	if kP == kQ {
		goto bk
	}
	aI = 0
	a7 = A
	g4 = b + 100
	g5 = -2147483648
bl:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	B = Fn8157(m, a7, g4, g5, c7)
	a = m.M
	if aI == c7 {
		goto w
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g6 {
		goto w
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g7
	if g7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	g8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g8 {
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g9
	if g9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
an:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	if B == a8 {
		h = l1
		i = a8
		j = V
		k = d
		l = e
		n = f
		goto a
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		bT = l1
		bU = a8
		bV = V
		bW = d
		bX = e
		bY = f
		bZ = B
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(kR)+16))
	if ha != 0 {
		goto bm
	}
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hb + 53127
	kS = m.G17
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, hb+67918, b+64)
	a = m.M
	db = l1
	dc = C
	dd = a8
	de = V
	df = d
	dg = e
	dh = f
	di = B
	goto t
b:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bu == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iR = m.G20
	bv = 312
	if ev == ay {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	R = *(*int32)(unsafe.Add(a, uint32(iR)))
	if af == R {
		goto y
	}
	iS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(iS)+84))
	if ew&67108864 == 0 {
		goto bn
	}
	iT = Fn8367(m, af, R)
	a = m.M
	cs = iT
ao:
	if cs == 0 {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
y:
	eB = m.G1
	Fn8164(m, eB+7382, 312, eB+1010)
	a = m.M
	Fn8368(m, l1, b+152, b+148, b+144)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eC + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	eD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eD {
		eE = az
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eD + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eE = i1
bp:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(eF)+28))
	*(*int32)(unsafe.Add(a, uint32(eF)+28)) = eE
	if bw == 0 {
		goto z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eG {
		goto z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eH
	if eH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
z:
	eI = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[116])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[120])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i2, ct, i3)
	a = m.M
	if aS == 0 {
		goto bq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		ag = aS
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ + 1
	ag = aS
ap:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = m.Env.PyObject_IsInstance(m, i7, ag)
	a = m.M
	if cu != -1 {
		goto br
	}
	bx = 0
	cQ = bx
	cR = ag
	cS = 315
	cT = bx
	cU = bx
	cV = bx
aq:
	an = 0
	ao = cQ
	ap = cR
	bI = cS
	aq = cT
	ar = cU
	as = cV
A:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	if ap == bJ {
		goto B
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fV {
		goto B
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fW
	if fW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	if as == 0 {
		goto C
	}
	fX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fX {
		goto C
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fY
	if fY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	if ao == 0 {
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fZ {
		goto D
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f0
	if f0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if ar == 0 {
		goto E
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f1 {
		goto E
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f2
	if f2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f3 {
		goto F
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f4
	if f4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if aq == 0 {
		goto G
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f5 {
		goto G
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f6
	if f6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	f7 = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	G = *(*int32)(unsafe.Add(a, uint32(f7)))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(f7))) = cW
	if G == cW {
		goto bs
	}
	ko = m.G5
	if G != ko {
		goto bt
	}
bs:
	if G == 0 {
		goto H
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f8 {
		goto H
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f9
	if f9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	gc = 0
	a2 = gc
	a3 = gc
	gd = cW
bu:
	Fn8368(m, aD, b+128, b+124, b+120)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ar:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gd
	if bK == gg {
		goto I
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gi {
		goto I
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gj
	if gj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if a3 == 0 {
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gk {
		goto J
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gl
	if gl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if a2 == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM == 0 {
		goto as
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	if kp == aE {
		goto as
	}
	kq = m.Env.PyException_SetTraceback(m, bM, aE)
	a = m.M
as:
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = bM
	if bN == 0 {
		goto L
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gp {
		goto L
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gq
	if gq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
L:
	if bL == 0 {
		goto M
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gr {
		goto M
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gs
	if gs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
M:
	if aE == 0 {
		goto N
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gt {
		goto N
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gu
	if gu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	h = aD
	i = bO
	j = bI
	k = r
	l = s
	n = t
	goto a
bv:
	ep = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ep + 8414
	iO = m.G17
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, ep+67918, b+48)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eq
	if q == eq {
		r = x
		s = y
		t = z
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < er {
		r = x
		s = y
		t = z
		goto b
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = es
	if es != 0 {
		r = x
		s = y
		t = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = x
	s = y
	t = z
	goto b
bw:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		goto O
	}
	en = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < en {
		goto O
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eo
	if eo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	r = x
	s = y
	t = z
	goto b
P:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	*(*int32)(unsafe.Add(a, uint32(eb)+44)) = ck
	if bs == 0 {
		goto Q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	cl = 0
	ax = 319
	if aQ == cl {
		h = l1
		i = cl
		j = ax
		k = d
		l = e
		n = f
		goto a
	}
	iB = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[121])))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(iC)+44))
	iD = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ef == 0 {
		goto bx
	}
	iE = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, cm, ee)
	a = m.M
	ae = iE
by:
	if ae == 0 {
		h = l1
		i = cl
		j = ax
		k = d
		l = e
		n = f
		goto a
	}
	eg = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[122])))
	iI = m.Env.PyDict_SetItem(m, aQ, iH, ae)
	a = m.M
	if iI < eg {
		hw = ae
		hx = eg
		goto ae
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	ej = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[116])))
	cn = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[123])))
	iK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cn, iK)
	a = m.M
	if aR == 0 {
		goto bz
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	U = aR
	goto ah
bB:
	dU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dU {
		dW = dP
		q = bo
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dU + 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	dW = dV
	q = iu
bC:
	iv = *(*int32)(unsafe.Add(a, uint32(dW)+40))
	if iv == 0 {
		goto bv
	}
	iw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ix = m.G32
	if iw == ix {
		goto bD
	}
	Q = 0
	ad = q
	bp = -2147483647
	bq = b + 100
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	iy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz
	d1 = 0
	aw = Fn8157(m, ad, bq, bp, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	if Q == d1 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	if aw == 0 {
		goto bw
	}
	d6 = Fn8382(m, l0, aw, b+156)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	if d6 == 1 {
		goto bE
	}
	if d6 == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	r = x
	s = y
	t = z
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	r = dR
	s = dS
	t = dT
	goto b
ax:
	h9 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[124])))
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if dt == 0 {
		goto bG
	}
	ib = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, ab, ds)
	a = m.M
	w = ib
bH:
	du = 310
	if w != 0 {
		goto bI
	}
	bi = 0
	bj = du
	goto f
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq
	if l2 == dq {
		dR = b8
		dS = b9
		dT = ca
		goto aw
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dr {
		ck = l2
		d = b8
		e = b9
		f = ca
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dr + 1
	ck = l2
	d = b8
	e = b9
	f = ca
	goto P
a7:
	h0 = m.G5
	if l2 == h0 {
		goto bJ
	}
	b5 = 0
	dl = 308
	if l2 == b5 {
		bi = b5
		bj = dl
		goto f
	}
	h1 = m.G1
	h2 = m.G16
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.Env.PyErr_SetString(m, h3, h1+68508)
	a = m.M
	bi = b5
	bj = dl
	goto f
bJ:
	dm = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[116])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[125])))
	h5 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, h4, b6, h5)
	a = m.M
	if aM == 0 {
		goto bK
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dn {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dn + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	ab = aM
	goto ax
bK:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto ay
	}
	h6 = m.G20
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, do, h7)
	a = m.M
	if h8 != 0 {
		goto bM
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dp
	bi = dp
	bj = 310
	goto f
ay:
	b7 = Fn8167(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	if b7 != 0 {
		ab = b7
		goto ax
	}
	bi = 0
	bj = 310
	goto f
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bG:
	ic = m.Env.PyObject_GetAttr(m, ab, ds)
	a = m.M
	w = ic
	goto bH
bI:
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dv {
		goto az
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw
	if dw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
az:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	id = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+16))
	if ie == 0 {
		dy = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dy + 53127
		ig = m.G17
		ih = *(*int32)(unsafe.Add(a, uint32(ig)))
		ii = m.Env.PyErr_Format(m, ih, dy+67918, b)
		a = m.M
		cb = 0
		I = l1
		J = cb
		K = w
		L = cb
		N = du
		O = cb
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ik = m.G32
	if ij == ik {
		goto bN
	}
	dD = b + 100
	aN = w
	dE = -2147483647
	av = dx
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	il = *(*int32)(unsafe.Add(a, uint32(c)+8))
	im = *(*int32)(unsafe.Add(a, uint32(il)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = im
	dF = 0
	in = Fn8157(m, aN, dD, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = in
	if av == dF {
		goto T
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
T:
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dI {
		goto aA
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dJ
	if dJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bn != 0 {
		goto bP
	}
	ce = 0
	aL = l0
	bk = l1
	X = b
	Y = ce
	Z = ce
	bl = 310
	aa = ce
	goto e
bN:
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dz {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dz + 1
bQ:
	dA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dA + 1
bR:
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	dD = b + 96
	aN = cc
	dE = 2
	av = cd
	goto bO
bP:
	dK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dK {
		goto aC
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dL
	if dL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cf = io
bS:
	ac = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ac == 0 {
		goto bT
	}
	ip = m.G5
	if ac != ip {
		goto bU
	}
bT:
	dM = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if dM != 0 {
		cf = dM
		goto bS
	}
	cg = 0
	x = cg
	y = cg
	z = cg
bV:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	if bo != 0 {
		goto bB
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ + 7426
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, dQ+67918, b+32)
	a = m.M
	dR = x
	dS = y
	dT = z
	goto aw
bU:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dN + 1
bW:
	ch = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dO {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dO + 1
bX:
	iq = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	x = ac
	y = ch
	z = iq
	goto bV
bD:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX + 1
bY:
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dY + 1
bZ:
	ci = 2
	cj = b + 96
	dZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dZ {
		Q = aP
		ad = aO
		bp = ci
		bq = cj
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d0
	if d0 != 0 {
		Q = aP
		ad = aO
		bp = ci
		bq = cj
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Q = aP
	ad = aO
	bp = ci
	bq = cj
	goto R
bF:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ck = iA
	d = x
	e = y
	f = z
	goto P
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d9 {
		goto U
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ea
	if ea != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dk = b
	goto ac
bx:
	iF = m.Env.PyObject_GetAttr(m, cm, ee)
	a = m.M
	ae = iF
	goto by
bz:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aD
	}
	iL = m.G20
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, el, iM)
	a = m.M
	if iN != 0 {
		goto b0
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	h = l1
	i = em
	j = ax
	k = d
	l = e
	n = f
	goto a
aD:
	co = Fn8167(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = co
	if co != 0 {
		U = co
		goto ah
	}
	goto af
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bn:
	iU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto k
	}
	if -1 < ew {
		goto k
	}
	iW = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if iW&1073741824 == 0 {
		goto k
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if iX&64 == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if cp == 0 {
		goto b1
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if ex < 1 {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
	ey = ex
	cq = cp + 16
b2:
	iY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if iY == R {
		goto y
	}
	ez = ey + -1
	if ez == 0 {
		h = l1
		i = ay
		j = bv
		k = r
		l = s
		n = t
		goto a
	}
	ey = ez
	cq = cq + 4
	goto b2
k:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, af, R)
	a = m.M
	cs = i0
	goto ao
b1:
	cr = af
b3:
	if cr == 0 {
		goto b4
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eA != R {
		cr = eA
		goto b3
	}
	goto y
b4:
	iZ = m.G23
	cs = base.B2i32(R == iZ)
	goto ao
g:
	bH = 0
	cQ = bH
	cR = bH
	cS = aZ
	cT = bH
	cU = a0
	cV = bH
	goto aq
aE:
	aZ = 315
	a0 = 0
	goto g
bq:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b5
	}
	i4 = m.G20
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, eK, i5)
	a = m.M
	if i6 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eL = Fn8167(m, ct)
	a = m.M
	if eL == 0 {
		goto aE
	}
	ag = eL
	goto ap
br:
	eM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cu
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if cu == 0 {
		goto b6
	}
	i8 = m.G33
	if by != i8 {
		goto b7
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eO {
		aB = aA
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eO + 1
	aB = aA
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aB
	e5 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[116])))
	cA = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[117])))
	jI = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cA, jI)
	a = m.M
	if aV == 0 {
		goto b8
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		g = aV
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6 + 1
	g = aV
aG:
	e9 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[116])))
	cB = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[118])))
	jN = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cB, jN)
	a = m.M
	if aW == 0 {
		goto b9
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		D = aW
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
	D = aW
aH:
	jR = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[119])))
	jS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if fe == 0 {
		goto ca
	}
	jT = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, D, fd)
	a = m.M
	E = jT
cb:
	F = 317
	if E == 0 {
		fT = D
		goto aI
	}
	ff = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	jV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jW = m.G32
	if jV == jW {
		goto cc
	}
	aC = 0
	aX = E
	fl = b + 100
	fm = -2147483648
cd:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	u = Fn8157(m, aX, fl, fm, cE)
	a = m.M
	if aC == cE {
		goto V
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fn {
		goto V
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fo
	if fo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	fp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fp {
		goto aK
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq
	if fq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	bD = 0
	if u == bD {
		fT = bD
		goto aI
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto ce
	}
	ai = g
	aj = bD
	ak = F
	al = u
	am = 0
d:
	fS = 0
	an = ai
	ao = aj
	ap = fS
	bI = ak
	aq = al
	ar = am
	as = fS
	goto A
aL:
	aZ = 317
	a0 = 0
	goto g
W:
	cP = 0
	an = cL
	ao = cM
	ap = cP
	bI = cN
	aq = cP
	ar = cO
	as = cP
	goto A
aM:
	fU = 0
	cL = g
	cM = fU
	cN = 317
	cO = fU
	goto W
aI:
	cL = g
	cM = fT
	cN = F
	cO = 0
	goto W
b6:
	i9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[126])))
	ja = *(*int32)(unsafe.Add(a, uint32(by)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if eR == 0 {
		goto cf
	}
	jb = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, by, eQ)
	a = m.M
	o = jb
cg:
	aT = 0
	bz = 316
	if o == aT {
		aZ = bz
		a0 = aT
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jd = m.G33
	if cv != jd {
		goto ch
	}
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if eS <= 1073741823 {
		goto ci
	}
	v = o
X:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jq = m.G33
	if cx != jq {
		goto cj
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eV {
		S = ah
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV + 1
	jr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = jr
Y:
	if aU != 0 {
		S = aU
		goto aN
	}
	cy = 0
	cQ = cy
	cR = cy
	cS = bz
	cT = v
	cU = aT
	cV = cy
	goto aq
b7:
	eP = m.Env.PyObject_Str(m, aA)
	a = m.M
	if eP != 0 {
		aB = eP
		goto h
	}
	aZ = 316
	a0 = 0
	goto g
cf:
	jc = m.Env.PyObject_GetAttr(m, by, eQ)
	a = m.M
	o = jc
	goto cg
aO:
	if 1073741823 < cw {
		v = bB
		goto X
	}
	eU = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eU
	if eU != 0 {
		v = bB
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = bB
	goto X
ch:
	je = m.G27
	if cv != je {
		goto ck
	}
	jf = m.G27
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+44))
	jh = m.T0[jg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bA = jh
aP:
	if bA != 0 {
		goto cl
	}
	cL = o
	cM = 0
	cN = bz
	cO = aT
	goto W
ci:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	cw = eT
	bB = o
	goto aO
ck:
	ji = m.G25
	if cv == ji {
		jj = m.G25
		jk = *(*int32)(unsafe.Add(a, uint32(jj)+44))
		jl = m.T0[jk].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bA = jl
		goto aP
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[127])))
	jo = m.Env.PyObject_Format(m, o, jn)
	a = m.M
	bA = jo
	goto aP
cl:
	jp = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = jp
	bB = bA
	goto aO
aN:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	eW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	jF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cz = 2
	eX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	eY = 25
	eZ = 31
	e0 = 7
	bC = Fn8409(m, b+132, jF+jG+cz, eX<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eX)>>(uint(cz)%32))&e0|(eW<<(uint(eY)%32)>>(uint(eZ)%32)+int32(uint32(eW)>>(uint(cz)%32))&e0))
	a = m.M
	if bC != 0 {
		goto cm
	}
	ai = S
	aj = 0
	ak = bz
	al = v
	am = aT
	goto d
cj:
	js = m.G27
	if cx == js {
		jt = m.G27
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		aU = jv
		goto Y
	}
	jw = m.G25
	if cx == jw {
		jx = m.G25
		jy = *(*int32)(unsafe.Add(a, uint32(jx)+44))
		jz = m.T0[jy].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		aU = jz
		goto Y
	}
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[127])))
	jC = m.Env.PyObject_Format(m, ah, jB)
	a = m.M
	aU = jC
	goto Y
cm:
	e1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e1 {
		goto aQ
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e2
	if e2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e3 {
		aB = bC
		goto h
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e4
	if e4 != 0 {
		aB = bC
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aB = bC
	goto h
b8:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cn
	}
	jJ = m.G20
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, e7, jK)
	a = m.M
	if jL == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	e8 = Fn8167(m, cA)
	a = m.M
	if e8 == 0 {
		goto aL
	}
	g = e8
	goto aG
b9:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto co
	}
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fb, jP)
	a = m.M
	if jQ == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fc = Fn8167(m, cB)
	a = m.M
	if fc == 0 {
		goto aM
	}
	D = fc
	goto aH
ca:
	jU = m.Env.PyObject_GetAttr(m, D, fd)
	a = m.M
	E = jU
	goto cb
cc:
	cC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fh {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fh + 1
cp:
	fi = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fi {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fi + 1
cq:
	fj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fj {
		goto aR
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	aC = cD
	aX = cC
	fl = b + 96
	fm = 1
	goto cd
ce:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(jX)+16))
	if fr == 0 {
		fs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs + 53127
		jY = m.G17
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
		j0 = m.Env.PyErr_Format(m, jZ, fs+67918, b+16)
		a = m.M
		ai = g
		aj = bD
		ak = F
		al = u
		am = p
		goto d
	}
	ft = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[129])))
	j3 = m.Env.PyDict_SetItem(m, p, j2, fr)
	a = m.M
	if j3 < ft {
		ai = g
		aj = ft
		ak = F
		al = u
		am = p
		goto d
	}
	bE = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[130])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j7 = m.Env.PyDict_SetItem(m, p, j5, j6)
	a = m.M
	if j7 < bE {
		ai = g
		aj = bE
		ak = F
		al = u
		am = p
		goto d
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j8 == 0 {
		goto cr
	}
	j9 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[131])))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if fv == 0 {
		goto cs
	}
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, cF, fu)
	a = m.M
	if fw == 0 {
		ai = g
		aj = bE
		ak = F
		al = u
		am = p
		goto d
	}
	T = fw
Z:
	fz = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[131])))
	kg = m.Env.PyDict_SetItem(m, p, kf, T)
	a = m.M
	if fz <= kg {
		goto ct
	}
	an = g
	ao = fz
	ap = 0
	bI = F
	aq = u
	ar = p
	as = T
	goto A
cr:
	kb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[132])))
	fy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fy {
		T = cG
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fy + 1
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[132])))
	T = kd
	goto Z
cs:
	fx = m.Env.PyObject_GetAttr(m, cF, fu)
	a = m.M
	if fx == 0 {
		ai = g
		aj = bE
		ak = F
		al = u
		am = p
		goto d
	}
	T = fx
	goto Z
ct:
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = m.G32
	if kh == ki {
		goto cu
	}
	aY = g
	fG = b + 96 | 4
	cJ = 0
	fH = -2147483645
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	bF = Fn8157(m, aY, fG, fH, 0)
	a = m.M
	Fn8127(m, cJ)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		goto aT
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	if fJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		goto aU
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fM {
		goto aV
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fN
	if fN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	if bF != 0 {
		goto cw
	}
	aZ = F
	a0 = 0
	goto g
cu:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fC {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fC + 1
cx:
	fD = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fD {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fD + 1
cy:
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fE {
		goto aW
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fF
	if fF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	aY = cH
	fG = b + 96
	cJ = cI
	fH = 4
	goto cv
cw:
	fO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fO {
		goto aX
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fP
	if fP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aY:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	kl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8127(m, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	km = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8127(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	kn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8127(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	Fn8371(m, l1, s, r, t)
	a = m.M
	goto ag
bt:
	cX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ga {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ga + 1
cz:
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if a1 != 0 {
		goto cA
	}
	cY = 0
aZ:
	a2 = cY
	a3 = cX
	gd = G
	goto bu
cA:
	gb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gb {
		cY = a1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gb + 1
	cY = a1
	goto aZ
ba:
	kv = m.Env.PyObject_GetAttr(m, c0, gv)
	a = m.M
	aF = kv
	goto bb
bc:
	bP = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gx {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gx + 1
cB:
	gy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gy {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gy + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	gz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gz {
		goto a0
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gA
	if gA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a0:
	gB = b + 96
	a4 = bP
	aG = c1
	gC = 2
	goto bd
be:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto a1
	}
	kD = m.G20
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_GivenExceptionMatches(m, gQ, kE)
	a = m.M
	if kF != 0 {
		goto cD
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gR
	h = l1
	i = gR
	j = 320
	k = d
	l = e
	n = f
	goto a
a1:
	c4 = Fn8167(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	if c4 == 0 {
		goto u
	}
	at = c4
	goto bg
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
bh:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto cE
	}
	kI = m.G20
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, gU, kJ)
	a = m.M
	if kK == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	gV = Fn8167(m, c5)
	a = m.M
	if gV == 0 {
		goto u
	}
	H = gV
	goto al
bi:
	kO = m.Env.PyObject_GetAttr(m, H, gW)
	a = m.M
	A = kO
	goto bj
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < g0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = g0 + 1
cF:
	g1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g1 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	g2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a2:
	aI = c6
	a7 = bQ
	g4 = b + 96
	g5 = 1
	goto bl
bm:
	hc = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[129])))
	kX = m.Env.PyDict_SetItem(m, C, kW, ha)
	a = m.M
	if kX < hc {
		db = l1
		dc = C
		dd = hc
		de = V
		df = d
		dg = e
		dh = f
		di = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	kY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kZ = m.Env.PyDict_Update(m, C, kY)
	a = m.M
	if -1 < kZ {
		goto cH
	}
	c8 = 0
	k0 = m.G4
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_ExceptionMatches(m, k1)
	a = m.M
	if k2 == c8 {
		bT = l1
		bU = c8
		bV = V
		bW = d
		bX = e
		bY = f
		bZ = B
		goto j
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k5
	k6 = m.G1
	k7 = m.G16
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+59230, b+80)
	a = m.M
	bT = l1
	bU = c8
	bV = V
	bW = d
	bX = e
	bY = f
	bZ = B
	goto j
cH:
	la = *(*int32)(unsafe.Add(a, uint32(at)+4))
	lb = m.G32
	if la == lb {
		goto cI
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	au = lc
	W = 0
	bR = b + 96 | 4
	bS = -2147483645
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = le
	hh = 0
	ba = Fn8157(m, au, bR, bS, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ba
	if W == hh {
		goto ab
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hi {
		goto ab
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hj
	if hj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hk {
		goto a3
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hl
	if hl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a3:
	hm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hm {
		goto a4
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hn
	if hn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hp {
		goto a5
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hq
	if hq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hr
	if ba == hr {
		h = l1
		i = ho
		j = V
		k = d
		l = e
		n = f
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hs {
		goto a6
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ht
	if ht != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	Fn8127(m, e)
	a = m.M
	Fn8127(m, d)
	a = m.M
	Fn8127(m, f)
	a = m.M
	goto ag
cI:
	aJ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hd {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hd + 1
cJ:
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = he + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	c9 = 4
	da = b + 96
	hf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hf {
		au = aJ
		W = a9
		bR = da
		bS = c9
		goto aa
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hg
	if hg != 0 {
		au = aJ
		W = a9
		bR = da
		bS = c9
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	au = aJ
	W = a9
	bR = da
	bS = c9
	goto aa
}
func Fn10034(m *base.Module) int32 {
	a := m.M
	var bU, b, aC, c, al, bV, bW, bX, bY, bZ, aD, w, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aE, am, b8, b9, ca, cb, cc, aF, D, cd, ce, cf int32
	var cg, ch, ci, cj, aG, E, ck, cl, cm, cn, co, cp, cq, aH, k, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, aI, x, cB, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, F, cJ, cK, cL, cM, cN, cO, cP, aK, y, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aL, q, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aM, r, c7, c8, c9, da, db, dc, dd, de, df, aN, f, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aO, G, dv int32
	var dw, dx, dy, dz, dA, dB, aP, W, dC, dD, dE, dF, dG, dH, aQ, an int32
	var dI, dJ, dK, dL, dM, aR, ao, dN, dO, dP, dQ, dR, aS, ap, dS, dT int32
	var dU, dV, dW, aT, aq, dX, dY, dZ, d0, d1, aU, H, d2, d3, d4, d5 int32
	var d6, d7, d8, aV, I, d9, ea, eb, ec, ed, ee, ef, aW, J, eg, eh int32
	var ei, ej, ek, el, em, aX, z, en, eo, ep, eq, er, es, et, eu, aY int32
	var X, ev, ew, ex, ey, ez, eA, aZ, s, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, a0, i, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, a1 int32
	var t, eV, eW, eX, eY, eZ, e0, e1, e2, e3, a2, A, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, a3, K, fc, fd, fe, ff, fg, fh, fi, a4, Y, fj int32
	var fk, fl, fm, fn, fo, a5, L, fp, fq, fr, fs, ft, fu, fv, a6, B int32
	var fw, fx, fy, fz, fA, fB, fC, fD, a7, N, fE, fF, fG, fH, fI, fJ int32
	var fK, a8, ar, fL, fM, fN, fO, fP, a9, C, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, ba, as, fY, fZ, f0, f1, f2, bb, at, f3, f4, f5, f6, f7 int32
	var bc, au, f8, f9, ga, gb, gc, bd, av, gd, ge, gf, gg, gh, be, aw int32
	var gi, gj, gk, gl, gm, bf, Z, gn, gp, gq, gr, gs, gt, bg, ax, gu int32
	var gv, gw, gx, gy, bh, O, gz, gA, gB, gC, gD, gE, gF, bi, j, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, bj, l, gR, gS, gT, gU int32
	var gV, bk, gW, gX, gY, gZ, bl, u, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, bm, aa, g9, ha, hb, hc, hd, he, bn, ab, hf, hg, hh, hi, hj int32
	var hk, bo, g, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, bp, ay, hA, hB, hC, hD, hE, bq, ac, hF, hG, hH, hI, hJ int32
	var hK, br, P, hL, hM, hN, hO, hP, hQ, hR, bs, v, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, bt, ad, h1, h2, h3, h4, h5, h6, bu, n, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, bv, d, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, bw, ae, iy, iz, iA int32
	var iB, iC, iD, bx, Q, iE, iF, iG, iH, iI, iJ, iK, by, R, iL, iM int32
	var iN, iO, iP, iQ, iR, bz, S, iS, iT, iU, iV, iW, iX, iY, bA, o int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, bB, T, i9, ja, jb, jc int32
	var jd, je, jf, bC, p, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bD int32
	var e, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, bE, jB, jC, jD int32
	var jE, bF, af, jF, jG, jH, jI, jJ, jK, bG, h, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, bH, ag, jX, jY, jZ, j0, j1, j2, bI int32
	var ah, j3, j4, j5, j6, j7, j8, bJ, U, j9, ka, kb, kc, kd, ke, kf int32
	var bK, ai, kg, kh, ki, kj, kk, kl, bL, aj, km, kn, ko, kp, kq, kr int32
	var bM, ak, ks, kt, ku, kv, kw, kx, bN, V, ky, kz, kA, kB, kC, kD int32
	var kE, bO, bP, bQ, aA, bR, aB, bS, bT, az int32
	bU = m.G0
	b = bU - 352
	m.G0 = b
	aC = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aC
		goto b
	}
	al = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[136])))
	bY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138])))
	aD = Fn10063(m, b+284, b+288, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[139]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	aE = Fn10063(m, b+280, b+288, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[136])))
	cb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[137])))
	cc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	aF = Fn10063(m, b+276, b+288, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151]))) = aF
	if aF == 0 {
		goto a
	}
	D = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	aG = Fn10063(m, b+272, b+288, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	aH = Fn10063(m, b+268, b+288, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	aI = Fn10063(m, b+264, b+288, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	aJ = Fn10063(m, b+260, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180]))) = aJ
	if aJ == 0 {
		goto a
	}
	F = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[185])))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[186])))
	aK = Fn10063(m, b+256, b+288, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[187]))) = aK
	if aK == 0 {
		goto a
	}
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	aL = Fn10063(m, b+252, b+288, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192]))) = aL
	if aL == 0 {
		goto a
	}
	q = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	aM = Fn10063(m, b+248, b+288, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205])))
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[206])))
	aN = Fn10063(m, b+244, b+288, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207]))) = aN
	if aN == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	aO = Fn10063(m, b+240, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	aP = Fn10063(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136])))
	dG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[224])))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[225])))
	aQ = Fn10063(m, b+232, b+288, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[226]))) = aQ
	if aQ == 0 {
		goto a
	}
	an = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	dL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[228])))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[229])))
	aR = Fn10063(m, b+228, b+288, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[230]))) = aR
	if aR == 0 {
		goto a
	}
	ao = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[136])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[232])))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[233])))
	aS = Fn10063(m, b+224, b+288, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[234]))) = aS
	if aS == 0 {
		goto a
	}
	ap = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	dV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[141])))
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[236])))
	aT = Fn10063(m, b+220, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[237]))) = aT
	if aT == 0 {
		goto a
	}
	aq = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[239])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[240])))
	aU = Fn10063(m, b+216, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[241]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[136])))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[245])))
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	aV = Fn10063(m, b+212, b+288, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	aW = Fn10063(m, b+208, b+288, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[136])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	aX = Fn10063(m, b+204, b+288, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[261])))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[262])))
	aY = Fn10063(m, b+200, b+288, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263]))) = aY
	if aY == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[266])))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[267])))
	aZ = Fn10063(m, b+196, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[268]))) = aZ
	if aZ == 0 {
		goto a
	}
	s = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	a0 = Fn10063(m, b+192, b+288, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274]))) = a0
	if a0 == 0 {
		goto a
	}
	i = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eU
	a1 = Fn10063(m, b+188, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281]))) = a1
	if a1 == 0 {
		goto a
	}
	t = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	a2 = Fn10063(m, b+184, b+288, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287]))) = a2
	if a2 == 0 {
		goto a
	}
	A = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[289])))
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[290])))
	a3 = Fn10063(m, b+180, b+288, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[291]))) = a3
	if a3 == 0 {
		goto a
	}
	K = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[294])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	a4 = Fn10063(m, b+176, b+288, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296]))) = a4
	if a4 == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[136])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[298])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[299])))
	a5 = Fn10063(m, b+172, b+288, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[300]))) = a5
	if a5 == 0 {
		goto a
	}
	L = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[136])))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[304])))
	a6 = Fn10063(m, b+168, b+288, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[305]))) = a6
	if a6 == 0 {
		goto a
	}
	B = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[307])))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[308])))
	a7 = Fn10063(m, b+164, b+288, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[309]))) = a7
	if a7 == 0 {
		goto a
	}
	N = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[311])))
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[312])))
	a8 = Fn10063(m, b+160, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313]))) = a8
	if a8 == 0 {
		goto a
	}
	ar = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[136])))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[315])))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[316])))
	a9 = Fn10063(m, b+156, b+288, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[317]))) = a9
	if a9 == 0 {
		goto a
	}
	C = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[320])))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[321])))
	ba = Fn10063(m, b+152, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322]))) = ba
	if ba == 0 {
		goto a
	}
	as = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[324])))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[325])))
	bb = Fn10063(m, b+148, b+288, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[326]))) = bb
	if bb == 0 {
		goto a
	}
	at = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[136])))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[328])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[329])))
	bc = Fn10063(m, b+144, b+288, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[330]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[332])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[333])))
	bd = Fn10063(m, b+140, b+288, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[334]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[136])))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[336])))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[337])))
	be = Fn10063(m, b+136, b+288, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[338]))) = be
	if be == 0 {
		goto a
	}
	aw = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[136])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[340])))
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[341])))
	bf = Fn10063(m, b+132, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[342]))) = bf
	if bf == 0 {
		goto a
	}
	Z = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[136])))
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[346])))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[347])))
	bg = Fn10063(m, b+128, b+288, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[348]))) = bg
	if bg == 0 {
		goto a
	}
	ax = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[136])))
	gx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[351])))
	gy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[352])))
	bh = Fn10063(m, b+124, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[353]))) = bh
	if bh == 0 {
		goto a
	}
	O = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136])))
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[357])))
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[358])))
	bi = Fn10063(m, b+120, b+288, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[359]))) = bi
	if bi == 0 {
		goto a
	}
	j = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gQ
	bj = Fn10063(m, b+116, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368]))) = bj
	if bj == 0 {
		goto a
	}
	l = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gV
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bk
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[371])))
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[372])))
	bl = Fn10063(m, b+112, b+288, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[373]))) = bl
	if bl == 0 {
		goto a
	}
	u = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[376])))
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[377])))
	bm = Fn10063(m, b+108, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[378]))) = bm
	if bm == 0 {
		goto a
	}
	aa = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[136])))
	hd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[381])))
	he = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[382])))
	bn = Fn10063(m, b+104, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[383]))) = bn
	if bn == 0 {
		goto a
	}
	ab = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[136])))
	hj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[386])))
	hk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[387])))
	bo = Fn10063(m, b+100, b+288, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[388]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[396])))
	hz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[397])))
	bp = Fn10063(m, b+96, b+288, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398]))) = bp
	if bp == 0 {
		goto a
	}
	ay = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[136])))
	hD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[400])))
	hE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[401])))
	bq = Fn10063(m, b+92, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[402]))) = bq
	if bq == 0 {
		goto a
	}
	ac = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[389])))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[405])))
	br = Fn10063(m, b+88, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[406]))) = br
	if br == 0 {
		goto a
	}
	P = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[136])))
	hQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[228])))
	hR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[408])))
	bs = Fn10063(m, b+84, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[409]))) = bs
	if bs == 0 {
		goto a
	}
	v = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	hZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[412])))
	h0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[413])))
	bt = Fn10063(m, b+80, b+288, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[414]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[136])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[416])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[417])))
	bu = Fn10063(m, b+76, b+288, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[418]))) = bu
	if bu == 0 {
		goto a
	}
	n = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	ig = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[425])))
	ih = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[426])))
	bv = Fn10063(m, b+72, b+288, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[436])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[437])))
	bw = Fn10063(m, b+68, b+288, iv, iw, ix, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[438]))) = bw
	if bw == 0 {
		goto a
	}
	ae = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[136])))
	iC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[440])))
	iD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[441])))
	bx = Fn10063(m, b+64, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[442]))) = bx
	if bx == 0 {
		goto a
	}
	Q = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[445])))
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[446])))
	by = Fn10063(m, b+60, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[447]))) = by
	if by == 0 {
		goto a
	}
	R = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[449])))
	iR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[450])))
	bz = Fn10063(m, b+56, b+288, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[451]))) = bz
	if bz == 0 {
		goto a
	}
	S = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	iX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[453])))
	iY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[450])))
	bA = Fn10063(m, b+52, b+288, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[454]))) = bA
	if bA == 0 {
		goto a
	}
	o = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	i7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[458])))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[459])))
	bB = Fn10063(m, b+48, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[460]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[462])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[463])))
	bC = Fn10063(m, b+44, b+288, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[464]))) = bC
	if bC == 0 {
		goto a
	}
	p = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	jo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[430])))
	jp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[466])))
	bD = Fn10063(m, b+40, b+288, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[467]))) = bD
	if bD == 0 {
		goto a
	}
	e = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jA
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bE
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[472])))
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[473])))
	bF = Fn10063(m, b+36, b+288, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[474]))) = bF
	if bF == 0 {
		goto a
	}
	af = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[136])))
	jJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[476])))
	jK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[477])))
	bG = Fn10063(m, b+32, b+288, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[478]))) = bG
	if bG == 0 {
		goto a
	}
	h = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	jU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[479])))
	jW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jW
	bH = Fn10063(m, b+28, b+288, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[481]))) = bH
	if bH == 0 {
		goto a
	}
	ag = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[136])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[389])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[484])))
	bI = Fn10063(m, b+24, b+288, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[485]))) = bI
	if bI == 0 {
		goto a
	}
	ah = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[198])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[487])))
	bJ = Fn10063(m, b+20, b+288, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[488]))) = bJ
	if bJ == 0 {
		goto a
	}
	U = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	ke = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[198])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[492])))
	bK = Fn10063(m, b+16, b+288, kd, ke, kf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[493]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[136])))
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[495])))
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[496])))
	bL = Fn10063(m, b+12, b+288, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[497]))) = bL
	if bL == 0 {
		goto a
	}
	aj = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[136])))
	kq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[198])))
	kr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[499])))
	bM = Fn10063(m, b+8, b+288, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[500]))) = bM
	if bM == 0 {
		goto a
	}
	ak = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[136])))
	kw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[198])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[503])))
	bN = Fn10063(m, b+4, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[504]))) = bN
	if bN == 0 {
		goto a
	}
	V = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	kD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[198])))
	kE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[508])))
	bO = Fn10063(m, b, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[509]))) = bO
	if bO == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		az = 0
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	aA = 0
	if bQ == aA {
		bT = aA
		goto c
	}
	az = aA
b:
	m.G0 = b + 352
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bT
	goto b
a:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		az = aC
		goto b
	}
	aB = -1
	bS = bR + aB
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		az = aB
		goto b
	}
	bT = aB
	goto c
}
