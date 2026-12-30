//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p61"
	"unsafe"
)

func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gE, b, cl, gF, aZ, cm, bB, cn, bC, co, gG, gH, bD, cp, bE, cq int32
	var a0, gI, gJ, gK, gL, gM, cr, bF, bG, cs, gN, ct, cu, bH, ag, ah int32
	var gO, gP, gQ, gR, cv, bI, d, bJ, cw, ai, a1, gS, bK, P, gT, cx int32
	var bL, cy, bM, cz, gU, aj, l, n, bN, cA, cB, cC, gV, bO, gW, au int32
	var cD, cE, gX, gY, gZ, cF, o, g0, g1, a2, bP, cG, cH, cI, cJ, av int32
	var cK, cL, cM, g2, a3, cN, cO, cP, cQ, cR, cS, cT, cU, g3, g4, g5 int32
	var aw, g6, bQ, Q, g7, cV, bR, cW, bS, cX, g8, R, e, g, cY, g9 int32
	var bT, ha, ax, cZ, c0, hb, hc, hd, c1, bU, c2, p, c3, c4, he, hf int32
	var ak, c5, c6, hg, hh, a4, bV, c7, c8, c9, da, db, ay, dc, al, am int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var az, a5, dt, du, j, dv, a6, dw, dx, dy, dz, dA, an, dB, hi, a7 int32
	var S, z, hj, dC, hk, hl, hm, hn, ho, bW, dD, bX, dE, hp, dF, bY int32
	var dG, hq, hr, bZ, a8, hs, b0, ht, aA, dH, dI, hu, hv, hw, dJ, q int32
	var hx, hy, b1, b2, dK, dL, dM, dN, dO, T, dP, ao, hz, U, dQ, aB int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, a9, d2, d3, d4, ba int32
	var d5, d6, d7, bb, d8, d9, ea, bc, eb, ec, ed, ee, ef, eg, eh, ei int32
	var c, ej, ek, el, em, en, eo, ep, hA, b3, hB, aC, eq, er, hC, hD int32
	var hE, es, b4, aD, et, eu, ev, b5, ew, hF, hG, A, ex, hH, ey, hI int32
	var ez, hJ, hK, r, eA, eB, hL, hM, ap, aE, eC, eD, b6, b7, eE, eF int32
	var V, bd, be, bf, eG, hN, hO, eH, eI, eJ, aF, b8, eK, eL, hP, eM int32
	var hQ, eN, hR, hS, W, hT, hU, hV, hW, eO, hX, hY, eP, f, eQ, eR int32
	var hZ, h0, h1, h2, eS, eT, eU, h3, eV, h4, eW, h5, h6, X, eX, eY int32
	var eZ, e0, e1, e2, h7, h8, B, h9, e3, ia, e4, ib, ic, k, aq, e5 int32
	var e6, id, ie, bg, bh, e7, e8, e9, fa, aG, fb, b9, fc, ig, C, fd int32
	var aH, fe, ff, fg, fh, aI, fi, fj, fk, bi, aJ, aK, fl, ca, cb, cc int32
	var fm, bj, bk, fn, s, t, u, fo, bl, fp, fq, fr, fs, ft, fu, fv int32
	var D, v, E, bm, fw, fx, fy, fz, fA, fB, fC, bn, fD, fE, F, bo int32
	var fF, fG, fH, fI, ih, Y, G, ii, fJ, ij, ik, il, im, in, cd, fK int32
	var ce, fL, io, fM, cf, fN, ip, iq, cg, bp, ir, ch, is, aL, fO, fP int32
	var it, iu, iv, fQ, w, iw, fR, ix, fS, iy, iz, x, aM, fT, fU, iA int32
	var iB, aN, aO, fV, fW, ci, cj, fX, fY, H, Z, bq, br, fZ, aP, f0 int32
	var f1, f2, f3, aQ, f4, f5, f6, h, i, f7, bs, f8, f9, ga, gb, gc int32
	var gd, ge, aa, ab, ac, ad, ae, bt, gf, gg, I, J, K, L, N, bu int32
	var gh, gi, gj, gk, ar, as, O, aR, bv, gl, gm, gn, gp, gq, ck, aS int32
	var aT, aU, aV, gr, gs, at, y, af, gt, gu, bw, gv, gw, bx, gx, gy int32
	var aW, by, iC, iD, iE, bz, gz, gA, bA, gB, gC, gD, aX, aY int32
	var iF int64
	_, _ = gK, iE
	gE = m.G0
	b = gE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gF
	iF = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iF
	if l3 == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto h
	}
	if aZ == 0 {
		goto af
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto ag
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 29791
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 21592
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, a0+102398, b)
	a = m.M
i:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bA == 0 {
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	gD = m.G1
	Fn2173(m, gD+29768, 316, gD+1168)
	a = m.M
	aX = b
	aY = 0
j:
	m.G0 = aX + 96
	return aY
h:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == 0 {
		goto i
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gz {
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gA
	if gA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 29791
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21592
	iC = m.G15
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, by+102398, b+32)
	a = m.M
	goto h
aZ:
	aW = ag + 2
	goto e
a0:
	aW = ag + 3
	goto e
k:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cw + 1
a1:
	ai = b + 60
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(a1)+92))
	bK = gS
a2:
	P = *(*int32)(unsafe.Add(a, uint32(bK)))
	if P == 0 {
		goto a3
	}
	gT = m.G5
	if P != gT {
		goto a4
	}
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if cx != 0 {
		bK = cx
		goto a2
	}
	bL = 0
	aj = bL
	l = bL
	n = bL
a5:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	if cA&268435456 == 0 {
		goto a6
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	cC = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	bO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[3])))
	gW = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bO, gW)
	a = m.M
	if au == cB {
		goto a7
	}
	cD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cD {
		o = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cD + 1
	o = au
ah:
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g1 = m.G28
	if g0 == g1 {
		goto a8
	}
	av = o
	cK = ai
	cL = 0
	cM = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cL
	g2 = Fn2169(m, av, cK, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cQ {
		goto ai
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cR
	if cR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS == 0 {
		fv = cP
		goto aj
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto ak
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = cS
b:
	if l == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if aj == 0 {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < el {
		goto t
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = em
	if em != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto u
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	ep = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[2])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[3])))
	hB = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hA, b3, hB)
	a = m.M
	if aC == 0 {
		goto ba
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	aD = aC
bc:
	et = m.Env.PyObject_IsInstance(m, c, aD)
	a = m.M
	if et != -1 {
		goto bd
	}
	bj = 0
	bk = 330
v:
	fn = 0
	aa = fn
	ab = c
	ac = fn
	ad = bj
	ae = bk
w:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		I = aa
		J = ab
		K = ac
		L = ad
		N = ae
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gf {
		I = aa
		J = ab
		K = ac
		L = ad
		N = ae
		goto l
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gg
	if gg != 0 {
		I = aa
		J = ab
		K = ac
		L = ad
		N = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	I = aa
	J = ab
	K = ac
	L = ad
	N = ae
l:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bu == 0 {
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gh {
		goto x
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gi
	if gi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	if K == 0 {
		ar = I
		as = J
		O = L
		aR = N
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gj {
		ar = I
		as = J
		O = L
		aR = N
		goto m
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gk
	if gk != 0 {
		ar = I
		as = J
		O = L
		aR = N
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ar = I
	as = J
	O = L
	aR = N
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	gq = m.G1
	Fn2173(m, gq+29768, aR, gq+1168)
	a = m.M
	ck = 0
	if ar == ck {
		at = as
		y = b
		af = ck
		goto A
	}
	aS = ar
	aT = as
	aU = b
	aV = ck
al:
	gr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gr {
		at = aT
		y = aU
		af = aV
		goto A
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gs
	if gs != 0 {
		at = aT
		y = aU
		af = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	at = aT
	y = aU
	af = aV
A:
	gt = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	bw = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if bw == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
B:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if bx == 0 {
		aX = y
		aY = af
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gx {
		aX = y
		aY = af
		goto j
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gy
	if gy != 0 {
		aX = y
		aY = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aX = y
	aY = af
	goto j
an:
	cr = (2 - l2) & 3
	if cr == 0 {
		bH = l2
		goto be
	}
	bF = l2
	bG = b + 72 + l2<<2
	cs = cr
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gN == 0 {
		aW = bF
		goto e
	}
	ct = bF + 1
	cu = cs + -1
	if cu != 0 {
		bF = ct
		bG = bG + 4
		cs = cu
		goto bf
	}
	bH = ct
be:
	if uint32(l2+1) < 3 {
		goto k
	}
	ag = bH
	ah = b + 72 + bH<<2
bg:
	gO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gO == 0 {
		aW = ag
		goto e
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if gP != 0 {
		goto bh
	}
	aW = ag + 1
	goto e
aW:
	gL = m.G1
	gM = Fn2300(m, l3, cm, b+56, b+72, l2, aZ, gL+29791)
	a = m.M
	if gM < 0 {
		goto h
	}
	goto an
af:
	if l2 != 2 {
		goto aY
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cq + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	gG = m.G1
	gH = Fn2300(m, l3, cm, b+56, b+72, l2, aZ, gG+29791)
	a = m.M
	if gH < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto an
aX:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	goto ag
bh:
	gQ = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if gQ == 0 {
		goto aZ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if gR == 0 {
		goto a0
	}
	cv = ag + 4
	if cv != 2 {
		ag = cv
		ah = ah + 16
		goto bg
	}
	goto k
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cy + 1
bm:
	bM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cz {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cz + 1
bn:
	gU = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	aj = P
	l = bM
	n = gU
	goto a5
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bm == 0 {
		goto C
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fw {
		goto C
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fx
	if fx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy
	if D == fy {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fz {
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fA
	if fA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if E == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bn == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
F:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == F {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fF {
		goto G
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fG
	if fG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	ih = m.G35
	if fI == fH {
		h = F
		i = v
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ih)))
	if Y == G {
		goto H
	}
	ii = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ii)+84))
	if fJ&67108864 == 0 {
		goto bo
	}
	ij = Fn2313(m, Y, G)
	a = m.M
	cg = ij
ao:
	if cg == 0 {
		h = F
		i = v
		goto a
	}
H:
	bp = m.G1
	Fn2173(m, bp+29768, v, bp+1168)
	a = m.M
	Fn2310(m, a1, b+84, b+88, b+92)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	ch = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	is = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, ir, ch, is)
	a = m.M
	if aL == 0 {
		goto bp
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fO {
		w = aL
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO + 1
	w = aL
ap:
	iw = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[5])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if fS == 0 {
		goto bq
	}
	iy = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, w, fR)
	a = m.M
	x = iy
br:
	aM = 328
	if x != 0 {
		goto bs
	}
	h = w
	i = aM
a:
	f7 = *(*int32)(unsafe.Add(a, uint32(a1)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = aj
	if bs == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	gc = 0
	if n == gc {
		goto K
	}
	gd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gd {
		goto K
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ge
	if ge != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	aa = 0
	ab = d
	ac = gc
	ad = h
	ae = i
	goto w
aj:
	D = 0
	v = 319
	E = fv
	goto f
aq:
	fv = 0
	goto aj
c:
	fo = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = R
	if bl == 0 {
		goto L
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto L
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto M
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	if fs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		D = s
		v = t
		E = u
		goto f
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ft {
		D = s
		v = t
		E = u
		goto f
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fu
	if fu != 0 {
		D = s
		v = t
		E = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = s
	v = t
	E = u
	goto f
ar:
	s = 0
	t = 326
	u = an
	goto c
a6:
	g3 = m.G26
	if bN == g3 {
		goto N
	}
	if cA&134217728 != 0 {
		goto N
	}
	g4 = m.G26
	g5 = m.Env.PyType_IsSubtype(m, bN, g4)
	a = m.M
	if g5 != 0 {
		goto N
	}
	c = d
	goto b
a7:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bt
	}
	gX = m.G17
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cE, gY)
	a = m.M
	if gZ == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	cF = Fn2176(m, bO)
	a = m.M
	if cF == 0 {
		goto aq
	}
	o = cF
	goto ah
a8:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cG + 1
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cH {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cH + 1
bv:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto as
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	av = bP
	cK = b + 56
	cL = a2
	cM = 2
	goto a9
N:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bQ = g6
bw:
	Q = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if Q == 0 {
		goto bx
	}
	g7 = m.G5
	if Q != g7 {
		goto by
	}
bx:
	cV = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if cV != 0 {
		bQ = cV
		goto bw
	}
	bR = 0
	R = bR
	e = bR
	g = bR
bz:
	cY = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[2])))
	bT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	ha = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bT, ha)
	a = m.M
	if ax == 0 {
		goto bA
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cZ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cZ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	p = ax
bC:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c3 + 1
bD:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, hf, b+56, int32(-2147483647), c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto at
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if ak != 0 {
		goto bE
	}
	j = p
d:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == dv {
		goto O
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dw {
		goto O
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dx
	if dx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	if j == dy {
		goto P
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	hi = m.G35
	a7 = 322
	if dB != 0 {
		goto bF
	}
	s = 0
	t = a7
	u = an
	goto c
by:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + 1
bG:
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cX + 1
bH:
	g8 = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	R = Q
	e = bS
	g = g8
	goto bz
au:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = ei
	goto b
bA:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto av
	}
	hb = m.G17
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, c0, hc)
	a = m.M
	if hd != 0 {
		goto bI
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	j = c1
	goto d
av:
	bU = Fn2176(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	c2 = 0
	if bU == c2 {
		j = c2
		goto d
	}
	p = bU
	goto bC
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bE:
	hg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hh = m.G28
	if hg == hh {
		goto bJ
	}
	db = -2147483647
	ay = p
	dc = ai
	al = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = Fn2169(m, ay, dc, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if al == 0 {
		goto Q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto aw
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg
	if dg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	if am == dj {
		goto bL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	if e == dm {
		goto R
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto R
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if R == 0 {
		goto S
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto S
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	if g == 0 {
		c = am
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		c = am
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds == 0 {
		ei = am
		goto au
	}
	c = am
	goto b
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bM:
	c8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c8 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c8 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto az
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	db = 2
	ay = a4
	dc = b + 56
	al = bV
	goto bK
bL:
	az = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 == az {
		j = az
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dt {
		j = az
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = du
	if du != 0 {
		j = az
		goto d
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	j = az
	goto d
bF:
	S = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	z = *(*int32)(unsafe.Add(a, uint32(hi)))
	if S == z {
		goto T
	}
	hj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if dC&67108864 == 0 {
		goto bO
	}
	hk = Fn2313(m, S, z)
	a = m.M
	bZ = hk
aA:
	if bZ == 0 {
		s = 0
		t = a7
		u = an
		goto c
	}
T:
	a8 = m.G1
	Fn2173(m, a8+29768, 322, a8+1168)
	a = m.M
	Fn2310(m, aw, b+92, b+88, b+84)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[3])))
	ht = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hs, b0, ht)
	a = m.M
	if aA == 0 {
		goto bP
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		q = aA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH + 1
	q = aA
aB:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hy = m.G28
	if hx == hy {
		goto bQ
	}
	dO = -2147483648
	T = 0
	dP = ai
	ao = q
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	hz = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[7])))
	if U != 0 {
		goto bS
	}
	dY = T
	dZ = ao
bT:
	s = dY
	t = 326
	u = dZ
	goto c
bO:
	hl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto n
	}
	if -1 < dC {
		goto n
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if hn&1073741824 == 0 {
		goto n
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if ho&64 == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if bW == 0 {
		goto bU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if 1 <= dD {
		goto bV
	}
	s = 0
	t = a7
	u = an
	goto c
n:
	hr = m.Env.PyErr_GivenExceptionMatches(m, S, z)
	a = m.M
	bZ = hr
	goto aA
bU:
	bY = S
bW:
	if bY == 0 {
		goto bX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bY)+128))
	if dG == z {
		goto T
	}
	bY = dG
	goto bW
bV:
	bX = bW + 16
	dE = dD
bY:
	hp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hp == z {
		goto T
	}
	dF = dE + -1
	if dF != 0 {
		bX = bX + 4
		dE = dF
		goto bY
	}
	s = 0
	t = a7
	u = an
	goto c
bX:
	hq = m.G20
	bZ = base.B2i32(z == hq)
	goto aA
bP:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bZ
	}
	hu = m.G17
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dI, hv)
	a = m.M
	if hw == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dJ = Fn2176(m, b0)
	a = m.M
	if dJ == 0 {
		goto ar
	}
	q = dJ
	goto aB
bQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dK {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dK + 1
b0:
	dL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dL {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dL + 1
b1:
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dM {
		goto aC
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dN
	if dN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	dO = 1
	T = b2
	dP = b + 56
	ao = b1
	goto bR
b2:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto aD
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d1
	if d1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a9 == 0 {
		goto U
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d2 {
		goto U
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d3
	if d3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
U:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba == d4 {
		goto V
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d5 {
		goto V
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = d6
	if d6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
V:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d7
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == d7 {
		goto W
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = R
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eb
	if bc == eb {
		goto X
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
X:
	if e == 0 {
		goto Y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if g == 0 {
		c = aB
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		c = aB
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		c = aB
		goto b
	}
	ei = aB
	goto au
bS:
	dQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dQ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ + 1
b3:
	aB = m.Env.PyObject_Vectorcall(m, ao, dP, dO, U)
	a = m.M
	if T == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dR {
		goto Z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dS
	if dS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto aE
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	dV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dV {
		goto aF
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dW
	if dW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	if aB != 0 {
		goto b2
	}
	dX = 0
	dY = dX
	dZ = dX
	goto bT
aa:
	fm = 0
	I = cb
	J = c
	K = fm
	L = fm
	N = cc
	goto l
ab:
	cb = 0
	cc = ca
	goto aa
ba:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aG
	}
	hC = m.G17
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, er, hD)
	a = m.M
	if hE != 0 {
		goto b4
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	cb = es
	cc = 330
	goto aa
aG:
	b4 = Fn2176(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	if b4 != 0 {
		aD = b4
		goto bc
	}
	ca = 330
	goto ab
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eu {
		goto aH
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ev
	if ev != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if et != 0 {
		goto b5
	}
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ew
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[4])))
	A = Fn2166(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	ex = 331
	if A == ew {
		bj = b5
		bk = ex
		goto v
	}
	hH = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[5])))
	hI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if ez == 0 {
		goto b6
	}
	hJ = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, A, ey)
	a = m.M
	r = hJ
b7:
	if r == 0 {
		bj = b5
		bk = ex
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hM = m.G28
	if hL == hM {
		goto b8
	}
	V = r
	bd = 0
	be = -2147483648
	bf = ai
ac:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	hN = Fn2169(m, V, bf, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2149(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eH {
		goto aJ
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eI
	if eI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	eJ = 331
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		ca = eJ
		goto ab
	}
	b8 = 0
	Fn2210(m, aF, b8, b8)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		goto aK
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eL
	if eL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cb = b8
	cc = eJ
	goto aa
b5:
	hP = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[8])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if eN == 0 {
		goto b9
	}
	hR = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, bI, eM)
	a = m.M
	W = hR
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	if W != 0 {
		goto cb
	}
	ca = 333
	goto ab
b6:
	hK = m.Env.PyObject_GetAttr(m, A, ey)
	a = m.M
	r = hK
	goto b7
b8:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eC + 1
cc:
	eD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eD + 1
cd:
	b6 = 1
	b7 = b + 56
	eE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eE {
		V = aE
		bd = ap
		be = b6
		bf = b7
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eF
	if eF != 0 {
		V = aE
		bd = ap
		be = b6
		bf = b7
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	V = aE
	bd = ap
	be = b6
	bf = b7
	goto ac
b9:
	hS = m.Env.PyObject_GetAttr(m, bI, eM)
	a = m.M
	W = hS
	goto ca
cb:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[9])))
	hV = m.Env.PyObject_GetOptionalAttr(m, W, hU, b+56)
	a = m.M
	if hV != 0 {
		goto ce
	}
	hW = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < eO {
		goto cf
	}
	hX = m.G5
	*(*int32)(unsafe.Add(a, uint32(hX))) = eO + 1
cf:
	hY = m.G5
	f = hY
cg:
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eQ {
		goto aL
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eR
	if eR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hZ = m.G23
	if f == hZ {
		goto aM
	}
	h0 = m.G24
	if f == h0 {
		goto aM
	}
	h1 = m.G5
	if f != h1 {
		goto ch
	}
aM:
	h2 = m.G23
	eU = base.B2i32(f == h2)
ci:
	if eU == 0 {
		goto aN
	}
	h3 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[10])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eW == 0 {
		goto cj
	}
	h5 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, c, eV)
	a = m.M
	X = h5
ck:
	eX = 334
	if X == 0 {
		bi = eX
		goto o
	}
	eY = 0
	eZ = Fn2348(m, X, f)
	a = m.M
	if eZ < eY {
		aa = f
		ab = c
		ac = X
		ad = eY
		ae = eX
		goto w
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aO:
	if eZ == 0 {
		goto aN
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[4])))
	B = Fn2166(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if B != 0 {
		goto cl
	}
	ar = f
	as = c
	O = e2
	aR = 335
	goto m
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eP != 0 {
		f = eP
		goto cg
	}
	bj = 0
	bk = 333
	goto v
aN:
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if fl <= 1073741823 {
		goto cm
	}
	aS = f
	aT = c
	aU = b
	aV = c
	goto al
g:
	aa = f
	ab = c
	ac = 0
	ad = aJ
	ae = aK
	goto w
ch:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if eS <= eT {
		eU = eT
		goto ci
	}
	aJ = eS
	aK = 334
	goto g
cj:
	h6 = m.Env.PyObject_GetAttr(m, c, eV)
	a = m.M
	X = h6
	goto ck
o:
	aJ = 0
	aK = bi
	goto g
cl:
	h9 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[11])))
	ia = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if e4 == 0 {
		goto cn
	}
	ib = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, B, e3)
	a = m.M
	k = ib
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aq = 335
	if k == 0 {
		bi = aq
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e5 {
		goto aP
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e6
	if e6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aP:
	id = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ie = m.G28
	if id == ie {
		goto cp
	}
	aG = k
	fb = -2147483648
	b9 = 0
	fc = ai
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b9
	ig = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	if C == 0 {
		bi = aq
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fd {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fd + 1
cr:
	aH = m.Env.PyObject_Vectorcall(m, aG, fc, fb, C)
	a = m.M
	Fn2149(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto aR
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	if aH == aI {
		bi = aq
		goto o
	}
	fi = 0
	Fn2210(m, aH, fi, fi)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fj {
		aJ = aI
		aK = aq
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fk
	if fk != 0 {
		aJ = aI
		aK = aq
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aJ = aI
	aK = aq
	goto g
cn:
	ic = m.Env.PyObject_GetAttr(m, B, e3)
	a = m.M
	k = ic
	goto co
cp:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e7 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e7 + 1
cs:
	e8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e8 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = e8 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aS:
	aG = bh
	fb = 1
	b9 = bg
	fc = b + 56
	goto cq
cm:
	*(*int32)(unsafe.Add(a, uint32(c))) = fl + 1
	aS = f
	aT = c
	aU = b
	aV = c
	goto al
bo:
	ik = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < il {
		goto p
	}
	if -1 < fJ {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if im&1073741824 == 0 {
		goto p
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if in&64 == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if cd == 0 {
		goto cu
	}
	fK = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if fK < 1 {
		h = F
		i = v
		goto a
	}
	ce = cd + 16
	fL = fK
cv:
	io = *(*int32)(unsafe.Add(a, uint32(ce)))
	if io == G {
		goto H
	}
	fM = fL + -1
	if fM == 0 {
		h = F
		i = v
		goto a
	}
	ce = ce + 4
	fL = fM
	goto cv
p:
	iq = m.Env.PyErr_GivenExceptionMatches(m, Y, G)
	a = m.M
	cg = iq
	goto ao
cu:
	cf = Y
cw:
	if cf == 0 {
		goto cx
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if fN != G {
		cf = fN
		goto cw
	}
	goto H
cx:
	ip = m.G20
	cg = base.B2i32(G == ip)
	goto ao
bp:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto aT
	}
	it = m.G17
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, fP, iu)
	a = m.M
	if iv != 0 {
		goto cy
	}
	h = F
	i = 328
	goto a
aT:
	fQ = Fn2176(m, ch)
	a = m.M
	if fQ != 0 {
		w = fQ
		goto ap
	}
	h = F
	i = 328
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bq:
	iz = m.Env.PyObject_GetAttr(m, w, fR)
	a = m.M
	x = iz
	goto br
bs:
	fT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fT {
		goto aU
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fU
	if fU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aU:
	iA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iB = m.G28
	if iA == iB {
		goto cz
	}
	H = 0
	Z = x
	bq = -2147483648
	br = ai
ad:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aP = Fn2169(m, Z, br, bq)
	a = m.M
	if H == fZ {
		goto ae
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f0 {
		goto ae
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f1
	if f1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aV:
	aQ = 0
	if aP == aQ {
		h = aQ
		i = aM
		goto a
	}
	f4 = 0
	Fn2210(m, aP, f4, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f5 {
		h = aQ
		i = aM
		goto a
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f6
	if f6 != 0 {
		h = aQ
		i = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	h = aQ
	i = aM
	goto a
cz:
	aN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fV {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fV + 1
cA:
	fW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fW {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW + 1
cB:
	ci = 1
	cj = b + 56
	fX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fX {
		H = aO
		Z = aN
		bq = ci
		br = cj
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fY
	if fY != 0 {
		H = aO
		Z = aN
		bq = ci
		br = cj
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	H = aO
	Z = aN
	bq = ci
	br = cj
	goto ad
}
func Fn3679(m *base.Module) int32 {
	a := m.M
	var aQ, b, V, c, L, aR, aS, aT, aU, aV, W, F, aW, aX, aY, aZ int32
	var a0, a1, X, q, a2, a3, a4, a5, a6, a7, a8, a9, ba, Y, N, bb int32
	var bc, bd, be, bf, Z, n, bg, bh, bi, bj, bk, aa, bl, bm, bn, bo int32
	var ab, O, bp, bq, br, bs, bt, ac, G, bu, bv, bw, bx, by, bz, ad int32
	var P, bA, bB, bC, bD, bE, ae, y, bF, bG, bH, bI, bJ, bK, bL, af int32
	var s, bM, bN, bO, bP, bQ, bR, bS, bT, ag, k, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, ah, H, b6, b7, b8, b9, ca, cb, ai int32
	var j, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aj, z int32
	var cp, cq, cr, cs, ct, cu, cv, ak, I, cw, cx, cy, cz, cA, cB, al int32
	var r, cC, cD, cE, cF, cG, cH, cI, cJ, cK, am, e, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var an, i, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, ao, dg, dh int32
	var di, dj, ap, A, dk, dl, dm, dn, do, dp, dq, aq, o, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, ar, p, dB, dC, dD, dE, dF, dG, dH int32
	var dI, as, l, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, at, B int32
	var dU, dV, dW, dX, dY, dZ, d0, au, J, d1, d2, d3, d4, d5, d6, av int32
	var g, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, aw, f, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, ax, t, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, ay, C, eP, eQ, eR, eS, eT, eU, eV, az, u, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, aA, d, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, aB, Q int32
	var fs, ft, fu, fv, fw, aC, v, fx, fy, fz, fA, fB, fC, fD, fE, aD int32
	var K, fF, fG, fH, fI, fJ, fK, aE, D, fL, fM, fN, fO, fP, fQ, fR int32
	var aF, E, fS, fT, fU, fV, fW, fX, fY, aG, h, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, aH, R, gf, gg, gh int32
	var gi, gj, aI, w, gk, gl, gm, gn, gp, gq, gr, aJ, x, gs, gt, gu int32
	var gv, gw, gx, gy, gz, aK, aL, aM, T, aN, U, aO, aP, S int32
	var gA, gB, gC, gD, gE, gF int64
	aQ = m.G0
	b = aQ - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	W = Fn3702(m, b+156, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	X = Fn3702(m, b+152, b+160, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23]))) = X
	if X == 0 {
		goto a
	}
	q = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	Y = Fn3702(m, b+148, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))) = Y
	if Y == 0 {
		goto a
	}
	N = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	be = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	Z = Fn3702(m, b+144, b+160, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	bl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	bn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	ab = Fn3702(m, b+140, b+160, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41]))) = ab
	if ab == 0 {
		goto a
	}
	O = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	bt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	ac = Fn3702(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45]))) = ac
	if ac == 0 {
		goto a
	}
	G = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	ad = Fn3702(m, b+132, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49]))) = ad
	if ad == 0 {
		goto a
	}
	P = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	bD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	ae = Fn3702(m, b+128, b+160, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[53]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	af = Fn3702(m, b+124, b+160, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	ag = Fn3702(m, b+120, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66]))) = ag
	if ag == 0 {
		goto a
	}
	k = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	ah = Fn3702(m, b+116, b+160, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	ai = Fn3702(m, b+112, b+160, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[79]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	aj = Fn3702(m, b+108, b+160, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	ak = Fn3702(m, b+104, b+160, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95]))) = ak
	if ak == 0 {
		goto a
	}
	I = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	al = Fn3702(m, b+100, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[100]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	am = Fn3702(m, b+96, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))) = am
	if am == 0 {
		goto a
	}
	e = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cZ
	gA = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = gA
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	an = Fn3702(m, b+92, b+160, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = an
	if an == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = df
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128])))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	ap = Fn3702(m, b+88, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130]))) = ap
	if ap == 0 {
		goto a
	}
	A = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	aq = Fn3702(m, b+84, b+160, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134]))) = aq
	if aq == 0 {
		goto a
	}
	o = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	dz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	ar = Fn3702(m, b+80, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142]))) = ar
	if ar == 0 {
		goto a
	}
	p = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dE
	gB = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gC
	dF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	dH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	dI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	as = Fn3702(m, b+76, b+160, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = as
	if as == 0 {
		goto a
	}
	l = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	dR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	dS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dT
	at = Fn3702(m, b+72, b+160, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	au = Fn3702(m, b+68, b+160, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160]))) = au
	if au == 0 {
		goto a
	}
	J = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	d5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[163])))
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[164])))
	av = Fn3702(m, b+64, b+160, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[165]))) = av
	if av == 0 {
		goto a
	}
	g = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	aw = Fn3702(m, b+60, b+160, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ev
	gD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = gD
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	ax = Fn3702(m, b+56, b+160, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = ax
	if ax == 0 {
		goto a
	}
	t = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	ay = Fn3702(m, b+52, b+160, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192]))) = ay
	if ay == 0 {
		goto a
	}
	C = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	eU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	eV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	az = Fn3702(m, b+48, b+160, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196]))) = az
	if az == 0 {
		goto a
	}
	u = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	aA = Fn3702(m, b+44, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[200]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
	aB = Fn3702(m, b+40, b+160, fq, fp, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[68])))
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[213])))
	aC = Fn3702(m, b+36, b+160, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[214]))) = aC
	if aC == 0 {
		goto a
	}
	v = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	fD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[217])))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[218])))
	aD = Fn3702(m, b+32, b+160, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[219]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77])))
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	aE = Fn3702(m, b+28, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[222]))) = aE
	if aE == 0 {
		goto a
	}
	D = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	aF = Fn3702(m, b+24, b+160, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227]))) = aF
	if aF == 0 {
		goto a
	}
	E = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	fX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
	fY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[230])))
	aG = Fn3702(m, b+20, b+160, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[231]))) = aG
	if aG == 0 {
		goto a
	}
	h = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ga
	gE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gE
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	aH = Fn3702(m, b+16, b+160, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243]))) = aH
	if aH == 0 {
		goto a
	}
	R = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	gi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	gj = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	aI = Fn3702(m, b+12, b+160, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[248]))) = aI
	if aI == 0 {
		goto a
	}
	w = m.G1
	gF = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	gk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	gq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[253])))
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[254])))
	aJ = Fn3702(m, b+8, b+160, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[255]))) = aJ
	if aJ == 0 {
		goto a
	}
	x = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[259])))
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[260])))
	aK = Fn3702(m, b+4, b+160, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[261]))) = aK
	if aK == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		S = 0
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	T = 0
	if aM == T {
		aP = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aP
	goto b
a:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		S = V
		goto b
	}
	U = -1
	aO = aN + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		S = U
		goto b
	}
	aP = U
	goto c
}
func Fn4565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, gl, b, b7, aI, b8, bl, b9, bm, ca, bn, cb, gm, cc, gn, bo int32
	var cd, bp, ce, bq, cf, aJ, gp, gq, gr, gs, cg, gt, ch, ci, br, bs int32
	var gu, bt, bu, X, Y, gv, gw, gx, gy, cj, gz, g, h, i, ck, aK int32
	var gA, bv, I, gB, cl, bw, cm, bx, cn, gC, Z, k, l, co, cp, gD int32
	var gE, aa, cq, cr, cs, ct, gF, gG, v, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, aL, gH, by, J, gI, cD, bz, cE, bA, cF, gJ, ab, n, o int32
	var cG, cH, gK, bB, gL, ar, cI, cJ, gM, gN, gO, bC, w, gP, cK, gQ int32
	var cL, gR, gS, j, cM, cN, gT, gU, ac, ad, cO, cP, bD, bE, cQ, cR int32
	var x, aM, K, aN, cS, as, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, aO, db, dc, dd, aP, de, df, dg int32
	var aQ, dh, di, dj, aR, dk, dl, dm, dn, gV, aS, L, y, gW, do, gX int32
	var gY, gZ, g0, g1, bF, dp, bG, dq, g2, dr, bH, ds, g3, g4, bI, dt int32
	var c, du, g5, dv, g6, dw, g7, g8, z, dx, g9, dy, ha, dz, hb, hc int32
	var dA, bJ, dB, dC, hd, dD, he, dE, hf, hg, A, dF, hh, dG, hi, dH int32
	var hj, hk, dI, ae, dJ, dK, hl, dL, hm, dM, hn, ho, f, B, dN, hp int32
	var bK, hq, at, dO, dP, hr, hs, ht, dQ, p, hu, dR, hv, dS, hw, hx int32
	var N, dT, dU, dV, dW, dX, dY, bL, hy, hz, C, hA, dZ, hB, d0, hC int32
	var hD, O, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, hE, eb, ec, ed int32
	var hF, bM, hG, au, ee, ef, hH, hI, hJ, eg, q, hK, hL, av, aw, eh int32
	var ei, bN, bO, ej, ek, D, aT, aU, P, el, hM, em, en, eo, ep, eq int32
	var ax, er, aV, es, et, Q, R, d, r, e, ay, S, eu, ev, ew, ex int32
	var aW, ey, ez, eA, s, hN, bP, hO, eB, eC, bQ, eD, az, eE, bR, eF int32
	var bS, af, ag, eG, eH, eI, aX, eJ, eK, eL, eM, eN, eO, ah, aY, aZ int32
	var hP, hQ, a0, eP, eQ, eR, eS, eT, eU, ai, E, eV, a1, eW, eX, eY int32
	var eZ, e0, e1, aj, bT, e2, hR, T, F, hS, e3, hT, hU, hV, hW, hX int32
	var bU, e4, bV, e5, hY, e6, bW, e7, hZ, h0, bX, e8, ak, e9, fa, h1 int32
	var bY, h2, aA, fb, fc, h3, h4, h5, fd, t, h6, h7, aB, aC, fe, ff int32
	var bZ, b0, fg, fh, G, U, a2, a3, fi, h8, fj, fk, fl, fm, aD, b1 int32
	var fn, fo, aE, fp, u, a4, h9, fq, fr, b2, fs, aF, ft, b3, fu, al int32
	var am, b4, fv, fw, fx, a5, fy, fz, fA, fB, fC, fD, an, a6, a7, ia int32
	var ib, a8, fE, fF, fG, fH, fI, fJ, ao, H, fK, a9, fL, fM, fN, fO int32
	var b5, fP, fQ, fR, fS, fT, fU, V, W, ba, fV, fW, bb, fX, fY, bc int32
	var fZ, f0, bd, f1, f2, f3, ap, aq, f4, f5, f6, f7, be, f8, f9, bf int32
	var ga, gb, bg, gc, gd, aG, bh, ic, id, ie, bi, ge, gf, bj, gg, gh int32
	var bk, gi, gj, gk, aH int32
	var ig, ih int64
	_, _, _, _ = gr, hQ, ib, ie
	b6 = 0
	gl = m.G0
	b = gl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b7 = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ih
	if l3 == b6 {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto g
	}
	if aI == 0 {
		goto ak
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 58190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 21592
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, aJ+102398, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bj == 0 {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gg {
		goto o
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gh
	if gh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bk == 0 {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto p
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	gk = m.G1
	Fn4423(m, gk+58183, 98, gk+2220)
	a = m.M
	aH = 0
i:
	m.G0 = b + 144
	return aH
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bi == 0 {
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ge {
		goto h
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gf
	if gf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 58190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 21592
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bh+102398, b+32)
	a = m.M
	goto g
aY:
	aG = Y + 2
	goto e
aZ:
	aG = Y + 3
	goto e
a0:
	aG = l2 + bs
	goto e
j:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ck = b + 84
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bv = gA
a1:
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	if I == 0 {
		goto a2
	}
	gB = m.G5
	if I != gB {
		goto a3
	}
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cl != 0 {
		bv = cl
		goto a1
	}
	bw = 0
	Z = bw
	k = bw
	l = bw
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = co + 1
a5:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aa = m.Env.PyObject_VectorcallMethod(m, gE, b+80, int32(-2147483647), cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto an
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	if aa != 0 {
		goto a6
	}
	aj = 103
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	hR = m.G17
	if e2 == bT {
		H = aj
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(hR)))
	if T == F {
		goto q
	}
	hS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hS)+84))
	if e3&67108864 == 0 {
		goto a8
	}
	hT = Fn4445(m, T, F)
	a = m.M
	bX = hT
ao:
	if bX == 0 {
		H = aj
		goto k
	}
q:
	e8 = m.G1
	Fn4423(m, e8+58183, aj, e8+2220)
	a = m.M
	Fn4424(m, aK, b+140, b+136, b+132)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e9 + 1
a9:
	fa = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[265])))
	bY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[266])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bY, h2)
	a = m.M
	if aA == 0 {
		goto ba
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fb {
		t = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fb + 1
	t = aA
ap:
	h6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h7 = m.G28
	if h6 == h7 {
		goto bb
	}
	G = 0
	U = t
	a2 = -2147483647
	a3 = ck
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	fi = 0
	h8 = Fn4448(m, U, a3, a2, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h8
	if G == fi {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	fl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fl {
		goto aq
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fm
	if fm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aD == 0 {
		goto f
	}
	b1 = 0
	Fn4477(m, aD, b1, b1, b1)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
f:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	u = *(*int32)(unsafe.Add(a, uint32(fp)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(fp))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	if u == a4 {
		goto bc
	}
	h9 = m.G5
	if u != h9 {
		goto bd
	}
bc:
	if u == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	fu = 0
	al = fu
	am = fu
	b4 = a4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	Fn4424(m, aE, b+124, b+120, b+116)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = b4
	if a5 == 0 {
		goto u
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fy {
		goto u
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fz
	if fz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	if am == 0 {
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fA {
		goto v
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fB
	if fB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if al == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto as
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if ia == an {
		goto as
	}
	ib = m.Env.PyException_SetTraceback(m, a7, an)
	a = m.M
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = a7
	if a8 == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a6 == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	if fJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	H = 106
k:
	fK = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = Z
	if a9 == 0 {
		goto A
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto A
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto B
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = 0
	if k == b5 {
		V = b5
		W = H
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fP {
		V = b5
		W = H
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fQ
	fR = 0
	if fQ != 0 {
		V = fR
		W = H
		goto c
	}
	fS = fR
	fT = k
	fU = H
bf:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	V = fS
	W = fU
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == 0 {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto C
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fW
	if fW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bb == 0 {
		goto D
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fX {
		goto D
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fY
	if fY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto E
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fZ {
		goto E
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f0
	if f0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd == 0 {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f1 {
		goto F
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f2
	if f2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
F:
	f3 = m.G1
	Fn4423(m, f3+58183, W, f3+2220)
	a = m.M
	ap = 0
	aq = V
at:
	if aa == 0 {
		goto G
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto G
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	if aq == 0 {
		goto H
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f6 {
		goto H
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7
	if f7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		aH = ap
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gc {
		aH = ap
		goto i
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gd
	if gd != 0 {
		aH = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aH = ap
	goto i
au:
	ch = 3
	ci = l2 & ch
	if ci == ch {
		bu = l2
		goto bg
	}
	br = b + 64 + l2<<2
	bs = 0
bh:
	gu = *(*int32)(unsafe.Add(a, uint32(br)))
	if gu == 0 {
		goto a0
	}
	bt = bs + 1
	if ci^bt != 3 {
		br = br + 4
		bs = bt
		goto bh
	}
	bu = l2 + bt
bg:
	if uint32(l2) < 3 {
		goto j
	}
	X = b + 64 + bu<<2
	Y = bu
bi:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if gv == 0 {
		aG = Y
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if gw != 0 {
		goto bj
	}
	aG = Y + 1
	goto e
aV:
	gs = m.G1
	cg = 0
	gt = Fn4566(m, l3, b8, b+80, b+64, l2, aI, gs+58190, cg)
	a = m.M
	if gt < cg {
		goto g
	}
	goto au
ak:
	if l2 != 3 {
		goto aX
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ce {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ce + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cf {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cf + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	goto j
al:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	gm = m.G1
	cc = 0
	gn = Fn4566(m, l3, b8, b+80, b+64, l2, aI, gm+58190, cc)
	a = m.M
	if gn < cc {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto au
am:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ca {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ca + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	goto al
aW:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b9 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	goto am
bj:
	gx = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if gx == 0 {
		goto aY
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if gy == 0 {
		goto aZ
	}
	cj = Y + 4
	if cj != 3 {
		X = X + 16
		Y = cj
		goto bi
	}
	goto j
a3:
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cm + 1
bq:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cn {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cn + 1
br:
	gC = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	Z = I
	k = gC
	l = bx
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
bs:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	v = m.Env.PyObject_VectorcallMethod(m, gG, b+80, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto av
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	if v == 0 {
		aj = 104
		goto a7
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	if l == cw {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto K
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if Z == 0 {
		goto L
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	by = gH
bt:
	J = *(*int32)(unsafe.Add(a, uint32(by)))
	if J == 0 {
		goto bu
	}
	gI = m.G5
	if J != gI {
		goto bv
	}
bu:
	cD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if cD != 0 {
		by = cD
		goto bt
	}
	bz = 0
	ab = bz
	n = bz
	o = bz
bw:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[265])))
	bB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[267])))
	gL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bB, gL)
	a = m.M
	if ar == cG {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	w = ar
bz:
	gP = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[268])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if cL == 0 {
		goto bA
	}
	gR = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, w, cK)
	a = m.M
	j = gR
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	if j == 0 {
		aO = w
		goto aw
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto ax
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gU = m.G28
	if gT == gU {
		goto bC
	}
	x = 0
	aM = b + 80 | 4
	K = j
	aN = -2147483645
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cS = 0
	as = Fn4448(m, K, aM, aN, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if x == cS {
		goto O
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto O
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto ay
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	if as == cX {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cY {
		goto az
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cZ
	if cZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	if o == c0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if ab == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	if n == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		ap = c7
		aq = v
		goto at
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	ap = c9
	aq = v
	goto at
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cE + 1
bE:
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cF + 1
bF:
	gJ = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ab = J
	n = gJ
	o = bA
	goto bw
d:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == dd {
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < de {
		goto S
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = df
	if df != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aQ == dg {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dj
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR == dj {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	gV = m.G55
	aS = 109
	if dn == dm {
		E = aS
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gV)))
	if L == y {
		goto V
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gW)+84))
	if do&67108864 == 0 {
		goto bG
	}
	gX = Fn4445(m, L, y)
	a = m.M
	bI = gX
aA:
	if bI == 0 {
		E = aS
		goto l
	}
V:
	dt = m.G1
	Fn4423(m, dt+58183, 109, dt+2220)
	a = m.M
	Fn4424(m, aL, b+132, b+128, b+136)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bH:
	g5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[269])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dw == 0 {
		goto bI
	}
	g7 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, h, dv)
	a = m.M
	z = g7
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	dx = 111
	if z == 0 {
		er = dx
		goto aB
	}
	g9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[270])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if dz == 0 {
		goto bK
	}
	hb = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, z)
	a = m.M
	dA = hb
bL:
	bJ = 0
	if dA < bJ {
		Q = bJ
		R = dx
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dB {
		goto aC
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	hd = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[269])))
	he = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dE == 0 {
		goto bM
	}
	hf = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, g, dD)
	a = m.M
	A = hf
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	dF = 112
	if A == 0 {
		Q = bJ
		R = dF
		goto b
	}
	hh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[271])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dH == 0 {
		goto bO
	}
	hj = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, c, dG, A)
	a = m.M
	dI = hj
bP:
	ae = 0
	if ae <= dI {
		goto bQ
	}
	d = 0
	r = dF
	e = ae
a:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	if e == S {
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if d == 0 {
		goto X
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto Y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	s = *(*int32)(unsafe.Add(a, uint32(eA)))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hN
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	if s == bP {
		goto bR
	}
	hO = m.G5
	if s != hO {
		goto bS
	}
bR:
	if s == 0 {
		goto Z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto Z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	eF = 0
	bS = bP
	af = eF
	ag = eF
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	Fn4424(m, ay, b+104, b+108, b+112)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bS
	if aX == 0 {
		goto aa
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto aa
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	if af == 0 {
		goto ab
	}
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto ab
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	if ag == 0 {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ == 0 {
		goto aE
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if hP == ah {
		goto aE
	}
	hQ = m.Env.PyException_SetTraceback(m, aZ, ah)
	a = m.M
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = aZ
	if a0 == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	if aY == 0 {
		goto ae
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eR {
		goto ae
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eS
	if eS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	if ah == 0 {
		goto af
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eT {
		goto af
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eU
	if eU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	E = r
l:
	eV = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ab
	if a1 == 0 {
		goto ag
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto ah
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eZ
	if eZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if n == 0 {
		V = v
		W = E
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		V = v
		W = E
		goto c
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		V = v
		W = E
		goto c
	}
	fS = v
	fT = n
	fU = E
	goto bf
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bU
	}
	gM = m.G17
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cJ, gN)
	a = m.M
	if gO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bC = Fn4447(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if bC == 0 {
		goto d
	}
	w = bC
	goto bz
bA:
	gS = m.Env.PyObject_GetAttr(m, w, cK)
	a = m.M
	j = gS
	goto bB
aw:
	db = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < db {
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dc
	if dc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
bC:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
bV:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	bD = 4
	bE = b + 80
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		x = ac
		aM = bE
		K = ad
		aN = bD
		goto N
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		x = ac
		aM = bE
		K = ad
		aN = bD
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = ac
	aM = bE
	K = ad
	aN = bD
	goto N
bD:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da == 0 {
		goto d
	}
	aO = da
	goto aw
bG:
	gY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto m
	}
	if -1 < do {
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if g0&1073741824 == 0 {
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if g1&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bF == 0 {
		goto bX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if dp < 1 {
		E = aS
		goto l
	}
	bG = bF + 16
	dq = dp
bY:
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if g2 == y {
		goto V
	}
	dr = dq + -1
	if dr == 0 {
		E = aS
		goto l
	}
	bG = bG + 4
	dq = dr
	goto bY
m:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, L, y)
	a = m.M
	bI = g4
	goto aA
bX:
	bH = L
bZ:
	if bH == 0 {
		goto b0
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if ds != y {
		bH = ds
		goto bZ
	}
	goto V
b0:
	g3 = m.G20
	bI = base.B2i32(y == g3)
	goto aA
bI:
	g8 = m.Env.PyObject_GetAttr(m, h, dv)
	a = m.M
	z = g8
	goto bJ
b:
	d = Q
	r = R
	e = 0
	goto a
aF:
	Q = 0
	R = 114
	goto b
b1:
	aV = 0
	Fn4477(m, ax, aV, aV, aV)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Q = aV
	R = eq
	goto b
aB:
	Q = 0
	R = er
	goto b
bK:
	hc = m.Env.PyObject_SetAttr(m, c, dy, z)
	a = m.M
	dA = hc
	goto bL
bM:
	hg = m.Env.PyObject_GetAttr(m, g, dD)
	a = m.M
	A = hg
	goto bN
bO:
	hk = m.Env.PyObject_SetAttr(m, c, dG, A)
	a = m.M
	dI = hk
	goto bP
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto aH
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aH:
	hl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[272])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dM == 0 {
		goto b2
	}
	hn = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	f = hn
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	B = 113
	if f != 0 {
		goto b4
	}
	d = 0
	r = B
	e = ae
	goto a
b2:
	ho = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	f = ho
	goto b3
b4:
	dN = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[265])))
	bK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[272])))
	hq = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bK, hq)
	a = m.M
	if at == 0 {
		goto b5
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		p = at
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
	p = at
aI:
	hu = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[273])))
	hv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dS == 0 {
		goto b6
	}
	hw = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, p, dR)
	a = m.M
	N = hw
b7:
	if N == 0 {
		d = p
		r = B
		e = ae
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto aJ
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	dV = 0
	dW = Fn4567(m, f, N)
	a = m.M
	if dV <= dW {
		goto b8
	}
	d = dV
	r = B
	e = N
	goto a
b5:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aK
	}
	hr = m.G17
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dP, hs)
	a = m.M
	if ht != 0 {
		goto b9
	}
	d = 0
	r = B
	e = ae
	goto a
aK:
	dQ = Fn4447(m, bK)
	a = m.M
	if dQ != 0 {
		p = dQ
		goto aI
	}
	d = 0
	r = B
	e = ae
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b6:
	hx = m.Env.PyObject_GetAttr(m, p, dR)
	a = m.M
	N = hx
	goto b7
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto aL
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if dW != 0 {
		goto ca
	}
	bL = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[272])))
	C = Fn4427(m, hz)
	a = m.M
	if C == bL {
		Q = bL
		R = B
		goto b
	}
	hA = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[274])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if d0 == 0 {
		goto cb
	}
	hC = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, C, dZ)
	a = m.M
	O = hC
cc:
	if O == 0 {
		d = bL
		r = B
		e = C
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto aM
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	d3 = 0
	d4 = Fn4567(m, f, O)
	a = m.M
	if d3 <= d4 {
		goto cd
	}
	d = O
	r = B
	e = d3
	goto a
aN:
	ed = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[265])))
	bM = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[266])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bM, hG)
	a = m.M
	if au == 0 {
		goto ce
	}
	ee = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ee {
		q = au
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ee + 1
	q = au
aO:
	hK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hL = m.G28
	if hK == hL {
		goto cf
	}
	D = 0
	aT = ck
	aU = -2147483647
	P = q
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	el = 0
	hM = Fn4448(m, P, aT, aU, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hM
	if D == el {
		goto aj
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	eq = 114
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto b1
	}
	er = eq
	goto aB
ca:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto aQ
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto aN
cb:
	hD = m.Env.PyObject_GetAttr(m, C, dZ)
	a = m.M
	O = hD
	goto cc
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d5 {
		goto aR
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d6
	if d6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		goto aS
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aS:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	if d4 != 0 {
		goto aN
	}
	ea = 0
	hE = m.G5
	Fn4477(m, c, ea, ea, hE)
	a = m.M
	Q = d9
	R = 116
	goto b
ce:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cg
	}
	hH = m.G17
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, ef, hI)
	a = m.M
	if hJ == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	eg = Fn4447(m, bM)
	a = m.M
	if eg == 0 {
		goto aF
	}
	q = eg
	goto aO
cf:
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eh + 1
ch:
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ei + 1
ci:
	bN = 2
	bO = b + 80
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		D = aw
		aT = bO
		aU = bN
		P = av
		goto ai
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		D = aw
		aT = bO
		aU = bN
		P = av
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	D = aw
	aT = bO
	aU = bN
	P = av
	goto ai
bS:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eD {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eD + 1
cj:
	az = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if az != 0 {
		goto ck
	}
	bR = 0
aT:
	bS = s
	af = bQ
	ag = bR
	goto bT
ck:
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		bR = az
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eE + 1
	bR = az
	goto aT
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+84))
	if -1 < hV {
		goto n
	}
	if -1 < e3 {
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if hW&1073741824 == 0 {
		goto n
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if hX&64 == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bU == 0 {
		goto cl
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if e4 < 1 {
		H = aj
		goto k
	}
	bV = bU + 16
	e5 = e4
cm:
	hY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if hY == F {
		goto q
	}
	e6 = e5 + -1
	if e6 == 0 {
		H = aj
		goto k
	}
	bV = bV + 4
	e5 = e6
	goto cm
n:
	h0 = m.Env.PyErr_GivenExceptionMatches(m, T, F)
	a = m.M
	bX = h0
	goto ao
cl:
	bW = T
cn:
	if bW == 0 {
		goto co
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	if e7 != F {
		bW = e7
		goto cn
	}
	goto q
co:
	hZ = m.G20
	bX = base.B2i32(F == hZ)
	goto ao
ba:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cp
	}
	h3 = m.G17
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, fc, h4)
	a = m.M
	if h5 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	fd = Fn4447(m, bY)
	a = m.M
	if fd == 0 {
		goto f
	}
	t = fd
	goto ap
bb:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fe {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fe + 1
cq:
	ff = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ff + 1
cr:
	bZ = 2
	b0 = b + 80
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		G = aC
		U = aB
		a2 = bZ
		a3 = b0
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fh
	if fh != 0 {
		G = aC
		U = aB
		a2 = bZ
		a3 = b0
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	G = aC
	U = aB
	a2 = bZ
	a3 = b0
	goto r
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fs {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fs + 1
cs:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aF != 0 {
		goto ct
	}
	b3 = 0
aU:
	al = b3
	am = b2
	b4 = u
	goto be
ct:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		b3 = aF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft + 1
	b3 = aF
	goto aU
}
func Fn4695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, gE, b, gF, bs, bt, cv, gG, cw, gH, aw, gI, bu, cx, gJ, bv int32
	var cy, ax, gK, cz, cA, gL, gM, gN, cB, cC, bw, cD, bx, aW, aF, aX int32
	var by, bz, ay, gO, bA, Q, gP, cE, bB, cF, bC, cG, gQ, R, S, T int32
	var cH, gR, bD, gS, aG, cI, cJ, gT, gU, gV, cK, A, gW, cL, gX, cM int32
	var gY, gZ, B, cN, cO, cP, g0, g1, cQ, g2, g3, g4, r, cR, cS, g5 int32
	var g6, cT, cU, cV, g7, bE, aY, cW, U, cX, cY, cZ, c0, c1, c2, c3 int32
	var bF, c4, c5, bG, c6, g8, c7, g9, ha, hb, hc, hd, aZ, c8, c9, da int32
	var he, bH, db, hf, hg, dc, e, az, hh, bI, V, hi, dd, bJ, de, bK int32
	var df, hj, W, X, Y, dg, hk, bL, hl, aH, dh, di, hm, hn, ho, dj int32
	var C, hp, dk, hq, dl, hr, hs, D, dm, dn, do, ht, hu, dp, hv, hw int32
	var hx, s, dq, dr, hy, hz, ds, dt, du, hA, bM, a0, dv, Z, dw, dx int32
	var dy, dz, dA, dB, dC, a1, dD, bN, bO, bP, dE, hB, dF, hC, hD, hE int32
	var hF, hG, a2, dG, dH, dI, hH, bQ, dJ, hI, hJ, dK, d, dL, dM, hK int32
	var hL, dN, dO, hM, hN, dP, aa, hO, bR, ab, hP, dQ, bS, dR, bT, dS int32
	var hQ, ac, p, t, dT, hR, bU, hS, aI, dU, dV, hT, hU, hV, bV, ad int32
	var hW, dW, hX, dX, hY, hZ, q, dY, dZ, d0, d1, h0, bW, h1, aJ, d2 int32
	var d3, h2, h3, h4, d4, E, h5, d5, h6, d6, h7, h8, x, d7, d8, d9 int32
	var bX, h9, ia, aA, ea, bY, eb, ec, ed, ib, ic, aB, aK, ee, ef, bZ int32
	var b0, eg, eh, ae, K, a3, a4, ei, aC, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, b1, aD, ex, ey, ez, eA, eB, a5, eC int32
	var eD, eE, a6, eF, eG, eH, a7, id, af, L, ie, eI, ig, ih, ii, ij int32
	var ik, b2, eJ, eK, b3, il, eL, b4, eM, im, in, b5, io, b6, eN, ip int32
	var ag, N, iq, eO, ir, is, it, iu, iv, b7, eP, eQ, b8, iw, eR, b9 int32
	var eS, ix, iy, ca, iz, iA, iB, a8, iC, cb, iD, aL, eT, eU, iE, iF int32
	var iG, eV, F, iH, eW, iI, eX, iJ, iK, G, eY, eZ, e0, iL, iM, aM int32
	var aN, e1, e2, cc, cd, e3, e4, ah, O, a9, ba, e5, aO, e6, e7, e8 int32
	var e9, bb, fa, fb, fc, bc, fd, fe, ff, bd, fg, fh, fi, be, fj, fk int32
	var fl, fm, fn, fo, fp, fq, f, ce, iN, iO, fr, iP, fs, iQ, ft, iR int32
	var iS, g, cf, iT, iU, iV, iW, fu, fv, fw, ai, fx, bf, y, aP, cg int32
	var aj, fy, fz, ak, ch, iX, iY, fA, iZ, fB, i0, fC, i1, i2, h, ci int32
	var i3, i4, i5, i6, fD, fE, fF, al, fG, fH, z, aQ, cj, am, fI, fJ int32
	var u, v, c, H, fK, fL, i7, ck, i8, aR, fM, fN, i9, ja, jb, fO int32
	var cl, an, jc, fP, jd, fQ, je, jf, w, fR, fS, cm, fT, jg, cn, fU int32
	var jh, co, ji, jj, jk, bg, cp, fV, fW, fX, fY, aS, fZ, f0, f1, f2 int32
	var jl, bh, f3, f4, cq, f5, f6, f7, f8, f9, ga, gb, cr, cs, gc, gd int32
	var ao, ap, ge, bi, gf, gg, gh, gi, aT, gj, gk, j, i, k, l, n int32
	var o, bj, gl, gm, I, aq, ar, J, as, aE, bk, gn, gp, bl, gq, gr int32
	var gs, gt, gu, ct, bm, bn, bo, bp, bq, gv, gw, at, P, au, av, gx int32
	var gy, gz, gA, br, gB, gC, gD, aU, aV int32
	var jm int64
	_ = gN
	cu = 0
	gE = m.G0
	b = gE - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	gF = m.G1
	jm = *(*int64)(unsafe.Add(a, uint32(gF)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jm
	if l3 == cu {
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs <= -1 {
		goto g
	}
	if bs == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 47037
	gK = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gK
	if -1 < l2 {
		goto aW
	}
	cz = ax + 5666
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if -1 < l2 {
		goto aY
	}
	cA = ax + 21592
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, ax+102398, b)
	a = m.M
g:
	gD = m.G1
	Fn4423(m, gD+47030, 1507, gD+2220)
	a = m.M
	aU = b
	aV = 0
i:
	m.G0 = aU + 48
	return aV
ac:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	bz = b + 28
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bA = gO
a0:
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Q == 0 {
		goto a1
	}
	gP = m.G5
	if Q != gP {
		goto a2
	}
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cE != 0 {
		bA = cE
		goto a0
	}
	bB = 0
	R = bB
	S = bB
	T = bB
a3:
	cH = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[265])))
	bD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[276])))
	gS = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bD, gS)
	a = m.M
	if aG == 0 {
		goto a4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		A = aG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI + 1
	A = aG
ad:
	gW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[277])))
	gX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cM == 0 {
		goto a5
	}
	gY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, A, cL)
	a = m.M
	B = gY
a6:
	if B == 0 {
		bF = A
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g0 = m.G9
	g1 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[278])))
	if cP == g0 {
		goto a7
	}
	g2 = m.G33
	if cP != g2 {
		goto a8
	}
a7:
	g3 = Fn4680(m, B, cQ)
	a = m.M
	r = g3
a9:
	if r != 0 {
		goto ba
	}
	c4 = B
	c5 = 0
bb:
	Fn4405(m, c5)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	Fn4405(m, c4)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if c6 == bG {
		c7 = bG
		goto bc
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = g8
bc:
	g9 = m.G35
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.G31
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn4478(m, c7, hc, ha)
	a = m.M
	if hd == 0 {
		goto bd
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = c8
	if aZ == c8 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	he = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[279])))
	db = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < db {
		dc = bH
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = db + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[279])))
	dc = hg
be:
	Fn4425(m, ay, S, R, T)
	a = m.M
	e = dc
j:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bI = hh
bf:
	V = *(*int32)(unsafe.Add(a, uint32(bI)))
	if V == 0 {
		goto bg
	}
	hi = m.G5
	if V != hi {
		goto bh
	}
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if dd != 0 {
		bI = dd
		goto bf
	}
	bJ = 0
	W = bJ
	X = bJ
	Y = bJ
bi:
	dg = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[265])))
	bL = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[276])))
	hl = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bL, hl)
	a = m.M
	if aH == 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		C = aH
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh + 1
	C = aH
af:
	hp = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[277])))
	hq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dl == 0 {
		goto bk
	}
	hr = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, C, dk)
	a = m.M
	D = hr
bl:
	if D != 0 {
		goto bm
	}
	bN = 0
	bO = C
ag:
	Fn4405(m, bN)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	Fn4405(m, bO)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if dE == bP {
		dF = bP
		goto bn
	}
	hB = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = hB
bn:
	hC = m.G35
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.G31
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn4478(m, dF, hF, hD)
	a = m.M
	if hG == 0 {
		goto bo
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(az)+88))
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(az)+88)) = dG
	if a2 == dG {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	hH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[279])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dJ {
		dK = bQ
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dJ + 1
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[279])))
	dK = hJ
bp:
	Fn4425(m, az, X, W, Y)
	a = m.M
	d = dK
k:
	dL = 0
	dM = 1538
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[279])))
	dN = Fn4696(m, e, hL)
	a = m.M
	if dL <= dN {
		goto bq
	}
	j = dL
	i = b
	k = 0
	l = e
	n = d
	o = dM
a:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if bj == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	I = j
	aq = n
	ar = l
	J = i
	as = k
	aE = o
h:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if bk == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if bl == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	gu = m.G1
	Fn4423(m, gu+47030, aE, gu+2220)
	a = m.M
	ct = 0
	if ar == ct {
		at = aq
		P = J
		au = as
		av = ct
		goto x
	}
	bm = aq
	bn = ar
	bo = J
	bp = as
	bq = ct
br:
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gv {
		at = bm
		P = bo
		au = bp
		av = bq
		goto x
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gw
	if gw != 0 {
		at = bm
		P = bo
		au = bp
		av = bq
		goto x
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	at = bm
	P = bo
	au = bp
	av = bq
x:
	if at == 0 {
		goto y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gx {
		goto y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gy
	if gy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	if au == 0 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if br == 0 {
		aU = P
		aV = av
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gB {
		aU = P
		aV = av
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gC
	if gC != 0 {
		aU = P
		aV = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = P
	aV = av
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aX = aF
	goto ac
A:
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
	aF = aW
	goto l
bs:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= cD {
		aF = bw
		goto l
	}
	bx = cD
	aW = bw
	goto A
bt:
	if aw == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
aa:
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto bs
	default:
		goto aV
	}
ab:
	gG = m.G1
	cw = 0
	gH = Fn4566(m, l3, l1+l2<<2, b+24, b+20, l2, bs, gG+47037, cw)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gH < cw {
		goto bt
	}
	if aw != 0 {
		aX = aw
		goto ac
	}
	gI = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[280])))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cx < 1073741824 {
		bx = cx
		aW = bu
		goto A
	}
	aF = bu
	goto l
aU:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	goto ab
bu:
	gJ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[280])))
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cy < 1073741824 {
		bx = cy
		aW = bv
		goto A
	}
	aF = bv
	goto l
aW:
	cz = ax + 4913
	goto aX
aY:
	cA = ax + 102944
	goto aZ
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF + 1
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cG + 1
bx:
	gQ = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	R = Q
	S = bC
	T = gQ
	goto a3
m:
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = ac
	if bi == 0 {
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gf {
		goto B
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gg
	if gg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gh {
		goto C
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gi
	if gi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	aT = 0
	if t == aT {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gj {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gk
	if gk != 0 {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = ao
	i = b
	k = aT
	l = e
	n = d
	o = ap
	goto a
ah:
	ao = 0
	ap = 1544
	goto m
D:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fK
	fL = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[265])))
	ck = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[276])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, i7, ck, i8)
	a = m.M
	if aR == fK {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	an = aR
bA:
	jc = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[281])))
	jd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fQ == 0 {
		goto bB
	}
	je = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, an, fP)
	a = m.M
	w = je
bC:
	if w != 0 {
		goto bD
	}
	gb = 0
bE:
	j = gb
	i = c
	k = H
	l = v
	n = u
	o = 1550
	goto a
c:
	ce = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[279])))
	fr = Fn4696(m, e, iO)
	a = m.M
	if ce <= fr {
		goto bF
	}
	j = ce
	i = b
	k = f
	l = e
	n = d
	o = 1545
	goto a
ai:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = fq
	goto c
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 == 0 {
		goto E
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		goto E
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eD
	if eD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == eE {
		goto F
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto F
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eH
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	id = m.G4
	if a7 == eH {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	L = *(*int32)(unsafe.Add(a, uint32(id)))
	if af == L {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ie)+84))
	if eI&67108864 == 0 {
		goto bG
	}
	ig = Fn4445(m, af, L)
	a = m.M
	b5 = ig
aj:
	if b5 != 0 {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b6 = io
bH:
	if b6 == 0 {
		goto n
	}
	eN = b6
bI:
	ip = m.G35
	ag = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ip)))
	if ag == N {
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iq)+84))
	if eO&67108864 == 0 {
		goto bJ
	}
	ir = Fn4445(m, ag, N)
	a = m.M
	ca = ir
ak:
	if ca != 0 {
		goto b
	}
n:
	iz = m.G55
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = Fn4422(m, aa, iA)
	a = m.M
	if iB != 0 {
		goto b
	}
	ao = 0
	ap = 1540
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
G:
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez
	if aD == ez {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eA {
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eB
	if eB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
an:
	aD = 0
	goto G
bo:
	Fn4425(m, az, X, W, Y)
	a = m.M
	b1 = 0
	j = b1
	i = b
	k = b1
	l = e
	n = b1
	o = 1533
	goto a
ao:
	bN = dD
	bO = 0
	goto ag
ap:
	dD = 0
	goto ao
bd:
	Fn4425(m, ay, S, R, T)
	a = m.M
	a1 = 0
	j = a1
	i = b
	k = a1
	l = a1
	n = a1
	o = 1528
	goto a
q:
	c4 = 0
	c5 = bF
	goto bb
aq:
	bF = 0
	goto q
a4:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bK
	}
	gT = m.G17
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cJ, gU)
	a = m.M
	if gV == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cK = Fn4447(m, bD)
	a = m.M
	if cK == 0 {
		goto aq
	}
	A = cK
	goto ad
a5:
	gZ = m.Env.PyObject_GetAttr(m, A, cL)
	a = m.M
	B = gZ
	goto a6
a8:
	g4 = m.Env.PyObject_GetItem(m, B, cQ)
	a = m.M
	r = g4
	goto a9
ba:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ar
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g6 = m.G25
	if g5 != g6 {
		goto bL
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT <= 1073741823 {
		goto bM
	}
	U = r
H:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	if S == cX {
		goto I
	}
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if R == 0 {
		goto J
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	if T == 0 {
		e = U
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		e = U
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		e = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = U
	goto j
as:
	if 1073741823 < bE {
		U = aY
		goto H
	}
	cW = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		U = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	U = aY
	goto H
bL:
	cV = m.Env.PyNumber_Long(m, r)
	a = m.M
	if cV == 0 {
		bF = r
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = g7
	aY = cV
	goto as
bM:
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	bE = cU
	aY = r
	goto as
bh:
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
bN:
	bK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bO:
	hj = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	X = bK
	Y = hj
	goto bi
bj:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bP
	}
	hm = m.G17
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, di, hn)
	a = m.M
	if ho == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dj = Fn4447(m, bL)
	a = m.M
	if dj == 0 {
		goto ap
	}
	C = dj
	goto af
bk:
	hs = m.Env.PyObject_GetAttr(m, C, dk)
	a = m.M
	D = hs
	goto bl
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto at
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	do = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ht = m.G9
	hu = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[282])))
	if do == ht {
		goto bQ
	}
	hv = m.G33
	if do != hv {
		goto bR
	}
bQ:
	hw = Fn4680(m, D, dp)
	a = m.M
	s = hw
bS:
	if s == 0 {
		dD = D
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hz = m.G25
	if hy != hz {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if ds <= 1073741823 {
		goto bU
	}
	Z = s
K:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dw
	if X == dw {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if W == 0 {
		goto M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if Y == 0 {
		d = Z
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		d = Z
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		d = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = Z
	goto k
bR:
	hx = m.Env.PyObject_GetItem(m, D, dp)
	a = m.M
	s = hx
	goto bS
av:
	if 1073741823 < bM {
		Z = a0
		goto K
	}
	dv = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		Z = a0
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = a0
	goto K
bT:
	du = m.Env.PyNumber_Long(m, s)
	a = m.M
	if du != 0 {
		goto bV
	}
	bN = 0
	bO = s
	goto ag
bU:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	bM = dt
	a0 = s
	goto av
bV:
	hA = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = hA
	a0 = du
	goto av
bq:
	if dN != 0 {
		goto aw
	}
	dO = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[279])))
	dP = Fn4696(m, d, hN)
	a = m.M
	if dO <= dP {
		goto bW
	}
	j = dO
	i = b
	k = 0
	l = e
	n = d
	o = dM
	goto a
aw:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bR = hO
bX:
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ab == 0 {
		goto bY
	}
	hP = m.G5
	if ab != hP {
		goto bZ
	}
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dQ != 0 {
		bR = dQ
		goto bX
	}
	bS = 0
	ac = bS
	p = bS
	t = bS
b0:
	dT = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[265])))
	bU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[276])))
	hS = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bU, hS)
	a = m.M
	if aI == 0 {
		goto b1
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dU {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	ad = aI
b3:
	hW = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[283])))
	hX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dX == 0 {
		goto b4
	}
	hY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ad, dW)
	a = m.M
	q = hY
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto ax
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	d1 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[265])))
	bW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[284])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bW, h1)
	a = m.M
	if aJ == d0 {
		goto b6
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		E = aJ
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2 + 1
	E = aJ
az:
	h5 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[285])))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if d6 == 0 {
		goto b7
	}
	h7 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = h7
b8:
	if x == 0 {
		aD = E
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto aA
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = d9 + 1
b9:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aA = m.Env.PyObject_VectorcallMethod(m, ia, b+24, int32(-2147483647), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto N
	}
	bY = ea + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		ec = bY
		goto ca
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb
ca:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if aA == 0 {
		aD = bX
		goto G
	}
	ib = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ic = m.G28
	if ib == ic {
		goto cb
	}
	ae = q
	K = 0
	a3 = bz
	a4 = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	ei = 0
	aC = Fn4448(m, ae, a3, a4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	if K == ei {
		goto P
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	el = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < el {
		goto aB
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = em
	if em != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < en {
		goto aC
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eo
	if eo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ep
	if aC == ep {
		goto ax
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eq
	if p == eq {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if ac == 0 {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	if t == 0 {
		f = aC
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		f = aC
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew == 0 {
		fq = aC
		goto ai
	}
	f = aC
	goto c
bW:
	if dP != 0 {
		goto aw
	}
	u = d
	v = e
	c = b
	H = 0
	goto D
bZ:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR + 1
cc:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
cd:
	hQ = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	p = bT
	t = hQ
	goto b0
b1:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto aD
	}
	hT = m.G17
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dV, hU)
	a = m.M
	if hV != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto al
aD:
	bV = Fn4447(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	if bV == 0 {
		goto al
	}
	ad = bV
	goto b3
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b4:
	hZ = m.Env.PyObject_GetAttr(m, ad, dW)
	a = m.M
	q = hZ
	goto b5
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
b6:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto cf
	}
	h2 = m.G17
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d3, h3)
	a = m.M
	if h4 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	d4 = Fn4447(m, bW)
	a = m.M
	if d4 == 0 {
		goto an
	}
	E = d4
	goto az
b7:
	h8 = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = h8
	goto b8
cb:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee + 1
cg:
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	bZ = 2
	b0 = b + 24
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eg {
		ae = aB
		K = aK
		a3 = b0
		a4 = bZ
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eh
	if eh != 0 {
		ae = aB
		K = aK
		a3 = b0
		a4 = bZ
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ae = aB
	K = aK
	a3 = b0
	a4 = bZ
	goto O
b:
	a8 = m.G1
	Fn4423(m, a8+47030, 1540, a8+2220)
	a = m.M
	Fn4424(m, aa, b+44, b+36, b+40)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[265])))
	cb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[276])))
	iD = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iC, cb, iD)
	a = m.M
	if aL == 0 {
		goto ci
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		F = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT + 1
	F = aL
aE:
	iH = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[281])))
	iI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eX == 0 {
		goto cj
	}
	iJ = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, F, eW)
	a = m.M
	G = iJ
ck:
	eY = 1544
	if G == 0 {
		ao = F
		ap = eY
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	iL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iM = m.G28
	if iL == iM {
		goto cl
	}
	ah = G
	O = 0
	a9 = -2147483647
	ba = bz
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	e5 = 0
	aO = Fn4448(m, ah, ba, a9, e5)
	a = m.M
	if O == e5 {
		goto T
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	if aO != 0 {
		goto cm
	}
	ao = 0
	ap = eY
	goto m
bG:
	ih = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto o
	}
	if -1 < eI {
		goto o
	}
	ij = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if ij&1073741824 == 0 {
		goto o
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if ik&64 == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if b2 == 0 {
		goto cn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if eJ < 1 {
		eN = a7
		goto bI
	}
	eK = eJ
	b3 = b2 + 16
co:
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if il == L {
		goto b
	}
	eL = eK + -1
	if eL == 0 {
		b6 = a7
		goto bH
	}
	eK = eL
	b3 = b3 + 4
	goto co
o:
	in = m.Env.PyErr_GivenExceptionMatches(m, af, L)
	a = m.M
	b5 = in
	goto aj
cn:
	b4 = af
cp:
	if b4 == 0 {
		goto cq
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	if eM == L {
		goto b
	}
	b4 = eM
	goto cp
cq:
	im = m.G20
	b5 = base.B2i32(L == im)
	goto aj
bJ:
	is = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	it = *(*int32)(unsafe.Add(a, uint32(is)+84))
	if -1 < it {
		goto p
	}
	if -1 < eO {
		goto p
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if iu&1073741824 == 0 {
		goto p
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if iv&64 == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if b7 == 0 {
		goto cr
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if eP < 1 {
		goto n
	}
	eQ = eP
	b8 = b7 + 16
cs:
	iw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if iw == N {
		goto b
	}
	eR = eQ + -1
	if eR == 0 {
		goto n
	}
	eQ = eR
	b8 = b8 + 4
	goto cs
p:
	iy = m.Env.PyErr_GivenExceptionMatches(m, ag, N)
	a = m.M
	ca = iy
	goto ak
cr:
	b9 = ag
ct:
	if b9 == 0 {
		goto cu
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if eS == N {
		goto b
	}
	b9 = eS
	goto ct
cu:
	ix = m.G20
	ca = base.B2i32(N == ix)
	goto ak
ci:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cv
	}
	iE = m.G17
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eU, iF)
	a = m.M
	if iG == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eV = Fn4447(m, cb)
	a = m.M
	if eV == 0 {
		goto ah
	}
	F = eV
	goto aE
cj:
	iK = m.Env.PyObject_GetAttr(m, F, eW)
	a = m.M
	G = iK
	goto ck
cl:
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1 + 1
cw:
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2 + 1
cx:
	cc = 2
	cd = b + 24
	e3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e3 {
		ah = aM
		O = aN
		a9 = cc
		ba = cd
		goto S
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e4
	if e4 != 0 {
		ah = aM
		O = aN
		a9 = cc
		ba = cd
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ah = aM
	O = aN
	a9 = cc
	ba = cd
	goto S
cm:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb == 0 {
		goto U
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fa {
		goto U
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fb
	if fb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fc
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bc == fc {
		goto V
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto V
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ff
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == ff {
		goto W
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto W
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh
	if fh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	fi = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	be = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ac
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fj
	if be == fj {
		goto X
	}
	fk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fk {
		goto X
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fl
	if fl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto Y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if t == 0 {
		f = aO
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fo {
		f = aO
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fp
	if fp != 0 {
		f = aO
		goto c
	}
	fq = aO
	goto ai
bF:
	if fr != 0 {
		goto cy
	}
	ak = e
cz:
	ch = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[279])))
	fA = Fn4696(m, d, iY)
	a = m.M
	if ch <= fA {
		goto cA
	}
	j = ch
	i = b
	k = f
	l = ak
	n = d
	o = 1547
	goto a
cy:
	iP = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[286])))
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ft == 0 {
		goto cB
	}
	iR = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, f, fs)
	a = m.M
	g = iR
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	cf = 1546
	if g == 0 {
		j = ce
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	iT = m.G23
	if g == iT {
		goto aH
	}
	iU = m.G24
	if g == iU {
		goto aH
	}
	iV = m.G5
	if g != iV {
		goto cD
	}
aH:
	iW = m.G23
	fw = base.B2i32(g == iW)
cE:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if fw != 0 {
		goto cF
	}
	if 1073741823 < ai {
		goto aI
	}
	fx = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bf = 0
	y = Fn4626(m, aX, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == bf {
		j = bf
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aj = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ak = aj
	goto cz
cB:
	iS = m.Env.PyObject_GetAttr(m, f, fs)
	a = m.M
	g = iS
	goto cC
cD:
	fu = 0
	fv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fv < fu {
		j = fu
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	fw = fv
	goto cE
aK:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aj = cg
	goto f
cG:
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if aP == 1073741823 {
		aj = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		aj = y
		goto f
	}
	cg = y
	goto aK
cF:
	if !(ai < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
		aj = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if ai == 1073741823 {
		aj = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai == 0 {
		cg = g
		goto aK
	}
	aj = g
	goto f
cA:
	if fA == 0 {
		u = d
		v = ak
		c = b
		H = f
		goto D
	}
	iZ = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[287])))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if fC == 0 {
		goto cH
	}
	i1 = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, f, fB)
	a = m.M
	h = i1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	ci = 1548
	if h != 0 {
		goto cJ
	}
	j = ch
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
cH:
	i2 = m.Env.PyObject_GetAttr(m, f, fB)
	a = m.M
	h = i2
	goto cI
cJ:
	i3 = m.G23
	if h == i3 {
		goto aL
	}
	i4 = m.G24
	if h == i4 {
		goto aL
	}
	i5 = m.G5
	if h != i5 {
		goto cK
	}
aL:
	i6 = m.G23
	fF = base.B2i32(h == i6)
cL:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if fF != 0 {
		goto cM
	}
	if 1073741823 < al {
		goto aM
	}
	fG = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	fH = 0
	z = Fn4626(m, aX, 1, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z != 0 {
		goto cN
	}
	j = fH
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
cK:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fD <= fE {
		fF = fE
		goto cL
	}
	j = fD
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = am
	v = ak
	c = b
	H = f
	goto D
aO:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	am = cj
	goto d
cN:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aQ < 1073741824 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	am = z
	goto d
cM:
	if !(al < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
		am = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if al == 1073741823 {
		am = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al == 0 {
		cj = h
		goto aO
	}
	am = h
	goto d
cO:
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if aQ == 1073741823 {
		am = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		am = z
		goto d
	}
	cj = z
	goto aO
by:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto aP
	}
	i9 = m.G17
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, fN, ja)
	a = m.M
	if jb != 0 {
		goto cP
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fO
	I = fO
	aq = u
	ar = v
	J = c
	as = H
	aE = 1550
	goto h
aP:
	cl = Fn4447(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cl
	if cl != 0 {
		an = cl
		goto bA
	}
	I = 0
	aq = u
	ar = v
	J = c
	as = H
	aE = 1550
	goto h
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bB:
	jf = m.Env.PyObject_GetAttr(m, an, fP)
	a = m.M
	w = jf
	goto bC
cQ:
	cr = 0
	cs = 1550
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		I = cr
		aq = u
		ar = v
		J = c
		as = H
		aE = cs
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		I = cr
		aq = u
		ar = v
		J = c
		as = H
		aE = cs
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = cr
	aq = u
	ar = v
	J = c
	as = H
	aE = cs
	goto h
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	bm = u
	bn = v
	bo = c
	bp = H
	bq = ga
	goto br
bD:
	fR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	cm = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cm
	if cm == 0 {
		goto cQ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		cn = cm
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fT + 1
	jg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = jg
cS:
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = v
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		co = cn
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fU + 1
	jh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = jh
cT:
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = u
	ji = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jj = m.G28
	if ji == jj {
		goto cU
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = w
	fZ = jk
	f0 = bz
	f1 = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fZ
	f2 = 0
	jl = Fn4448(m, aS, f0, f1, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jl
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bh == f2 {
		goto Z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f3 {
		goto Z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4
	if f4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aR:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f8 {
		goto aS
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f9
	if f9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ga != 0 {
		goto cR
	}
	gb = f7
	goto bE
cU:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fV {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fV + 1
cW:
	fW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fW {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fW + 1
cX:
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	aS = cp
	fZ = bg
	f0 = c + 24
	f1 = 2
	goto cV
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, ic, b, d, dj, dk, e, dl, dm, id, cz, cA, dn, do, dp, ie int32
	var ig, G, dq, dr, ds, dt, du, dv, dw, dx, bT, dy, H, ih, cB, ii int32
	var dz, bU, ij, ik, il, dA, dB, im, in, dC, io, ip, bV, dD, dE, dF int32
	var o, iq, dG, ir, cC, is, au, dH, dI, it, iu, iv, dJ, I, iw, ix int32
	var cD, cE, dK, dL, dM, dN, dO, av, af, dP, dQ, B, dR, dS, dT, dU int32
	var dV, dW, cF, iy, iz, J, dX, cG, dY, dZ, d0, d1, iA, cH, iB, aw int32
	var d2, d3, iC, iD, iE, d4, K, iF, iG, cI, cJ, d5, d6, d7, d8, ax int32
	var d9, ea, ag, eb, C, ec, ed, ee, ef, cK, eg, bW, iH, iI, ah, eh int32
	var cL, ei, ej, ek, bX, el, em, en, eo, ep, eq, c, iJ, iK, iL, iM int32
	var er, es, et, cM, eu, N, iN, iO, iP, ev, iQ, cN, iR, ay, ew, ex int32
	var iS, iT, iU, ey, iV, iW, iX, ez, iY, cO, iZ, az, eA, eB, i0, i1 int32
	var i2, eC, eD, i3, cP, i4, aA, eE, eF, i5, i6, i7, eG, L, i8, i9 int32
	var cQ, cR, eH, eI, eJ, eK, ai, aB, eL, eM, ja, jb, eN, bY, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, p, eW, jc, cS, jd, aC, eX, eY, je, jf int32
	var jg, eZ, r, e0, jh, cT, ji, aD, e1, e2, jj, jk, jl, e3, aE, e4 int32
	var jm, cU, jn, aF, e5, e6, jo, jp, jq, e7, bZ, D, cV, e8, e9, fa int32
	var fb, jr, js, jt, ju, P, cW, fc, fd, fe, ff, jv, jw, cX, cY, fg int32
	var fh, fi, fj, aj, fk, fl, aG, fm, s, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, cZ, jx, jy, v, fw, fx, jz, jA, jB, fy, fz, fA, jC, c0 int32
	var b0, fB, c1, b1, b2, t, fC, jD, c2, jE, aH, fD, fE, jF, jG, jH int32
	var fF, w, fG, jI, c3, jJ, aI, fH, fI, jK, jL, jM, fJ, b3, fK, jN int32
	var c4, jO, aJ, fL, fM, jP, jQ, jR, fN, b4, fO, E, fP, fQ, fR, fS int32
	var fT, jS, jT, jU, jV, Q, aK, fU, fV, fW, fX, jW, jX, c5, c6, fY int32
	var fZ, f0, f1, aL, ak, f2, f3, f4, u, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, jY, jZ, x, ge, gf, j0, j1, j2, gg, gh, gi, c8, j3 int32
	var c9, b5, gj, gk, gl, gm, f, q, F, gn, da, z, A, db, gp, gq int32
	var j4, j5, n, gr, gs, j6, j7, gt, gu, b6, gv, j8, gw, dc, gx, gy int32
	var aM, j9, ka, kb, kc, dd, gz, gA, kd, ke, kf, b7, gB, de, gC, df int32
	var gD, gE, aN, aO, gF, gG, y, gH, gI, kg, dg, R, aP, gJ, kh, ki int32
	var gK, gL, gM, gN, gO, S, T, gP, gQ, gR, gS, kj, b8, gT, gU, gV int32
	var gW, gX, gY, kk, gZ, kl, g0, km, kn, g1, g2, g3, g4, g5, ko, g6 int32
	var kp, g7, kq, kr, g8, g9, ha, hb, hc, hd, he, hf, ks, hg, hh, kt int32
	var ku, kv, hi, b9, hj, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, hk int32
	var hl, aQ, aR, aS, U, aT, hm, hn, dh, ho, di, hp, hq, hr, hs, ht int32
	var aU, aV, aW, aX, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, ck int32
	var aY, al, aZ, a0, a1, a2, a3, a4, a5, a6, hF, hG, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, hH, hI, bg, bh, bi, bj, bk, bl, bm, bn, am int32
	var an, ao, ap, aq, ar, as, at, hJ, hK, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, hL, hM, bC, bD, bE, bF, bG, bH, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, hN, hO, V, W, X, Y, Z, aa int32
	var ab, ac, hP, hQ, hR, hS, bI, bJ, bK, bL, bM, bN, bO, bP, g, h int32
	var i, j, k, l, hT, bQ, cu, cv, cw, bR, bS, hU, hV, hW, hX, cx int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, cy, kw, kx, ky, h7, h8, h9 int32
	var ia, ib, ad, ae int32
	var kz int64
	_, _, _, _, _ = il, kc, kf, kv, ky
	O = 0
	ic = m.G0
	b = ic - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == O {
		ad = b
		ae = O
		goto d
	}
	dj = 1
	if dj < l2 {
		goto ba
	}
	dk = dj
bb:
	e = m.Env.PyTuple_FromArray(m, l1+4, dk+-1)
	a = m.M
	if e != 0 {
		goto bc
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		ad = b
		ae = O
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm == 0 {
		h4 = b
		h5 = O
		h6 = d
		goto L
	}
	ad = b
	ae = O
d:
	m.G0 = ad + 128
	return ae
c:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h9 {
		goto N
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ia
	if ia != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	ib = m.G1
	Fn5790(m, ib+73611, 280, ib+1713)
	a = m.M
	ad = b
	ae = O
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cy + 102944
	kw = m.G15
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, cy+102398, b+80)
	a = m.M
	goto c
L:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	ad = h4
	ae = h5
	goto d
bc:
	id = m.G1
	kz = *(*int64)(unsafe.Add(a, uint32(id)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kz
	if l3 == 0 {
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz < 0 {
		goto c
	}
	if cz == 0 {
		goto P
	}
	if l2 == 0 {
		goto bd
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dn + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
bd:
	do = 1
	if l2 < do {
		goto bf
	}
	dp = do
bg:
	ie = m.G1
	ig = Fn5908(m, l3, l1+l2<<2, b+112, d, b+108, dp, cz, ie+78734, 1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ig < 0 {
		goto bh
	}
	if 0 < l2 {
		H = G
		goto p
	}
	dq = (1 - l2) & 7
	if dq == 0 {
		dv = l2
		goto bi
	}
	dr = l2
	ds = dq
bj:
	if G == 0 {
		goto O
	}
	dt = dr + 1
	du = ds + -1
	if du != 0 {
		dr = dt
		ds = du
		goto bj
	}
	dv = dt
bi:
	if uint32(l2+6) < 7 {
		H = G
		goto p
	}
	dw = dv + -1
bk:
	if G == 0 {
		goto O
	}
	dx = dw + 8
	if dx != 0 {
		dw = dx
		goto bk
	}
	H = G
p:
	ih = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[289])))
	if ii == 0 {
		goto Q
	}
	dz = 287
	if cB != -1 {
		goto bl
	}
	bO = dz
	bP = 0
g:
	g = b
	h = bO
	i = d
	j = e
	k = bP
	l = 0
a:
	hT = m.G1
	Fn5790(m, hT+73611, h, hT+1713)
	a = m.M
	bQ = g
	cu = 0
	cv = i
	cw = j
	bR = k
	bS = l
bm:
	if bR == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	if bS == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
r:
	cx = *(*int32)(unsafe.Add(a, uint32(bQ)+108))
	if cx == 0 {
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hY {
		goto s
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hZ
	if hZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
s:
	h0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < h0 {
		goto R
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = h1
	if h1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
R:
	h2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h2 {
		ad = bQ
		ae = cu
		goto d
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = h3
	if h3 != 0 {
		ad = bQ
		ae = cu
		goto d
	}
	h4 = bQ
	h5 = cu
	h6 = cv
	goto L
ba:
	dk = l2
	goto bb
Q:
	if cB == 0 {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dD {
		o = bV
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dD + 1
	o = bV
S:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iq != 0 {
		goto bo
	}
	c = o
t:
	iJ = m.G23
	if c == iJ {
		goto T
	}
	iK = m.G24
	if c == iK {
		goto T
	}
	iL = m.G5
	if c != iL {
		goto bp
	}
T:
	iM = m.G23
	et = base.B2i32(c == iM)
bq:
	if et != 0 {
		goto br
	}
	cM = 0
	eu = m.Env.PyList_New(m, cM)
	a = m.M
	if eu == cM {
		goto bs
	}
	f = eu
	q = c
b:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto bt
	}
	g = b
	h = 305
	i = d
	j = e
	k = q
	l = f
	goto a
bl:
	if cB < 2 {
		goto Q
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[290])))
	dC = 0
	io = m.G44
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	Fn5824(m, ip, in, dC)
	a = m.M
	bO = dz
	bP = dC
	goto g
bh:
	if G == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bU + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU + 102944
	ij = m.G15
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, bU+102398, b)
	a = m.M
	goto c
P:
	if l2 < 1 {
		goto bu
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dy + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	H = bT
	goto p
bf:
	dp = l2
	goto bg
bn:
	dE = 0
	dF = m.Env.PyList_New(m, dE)
	a = m.M
	if dF != 0 {
		o = dF
		goto S
	}
	bO = 289
	bP = dE
	goto g
U:
	g = b
	h = 291
	i = d
	j = e
	k = o
	l = 0
	goto a
e:
	g = bI
	h = bJ
	i = bK
	j = bL
	k = bN
	l = bM
	goto a
h:
	if V == 0 {
		goto u
	}
	hP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hQ
	if hQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if aa == 0 {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hS
	if hS != 0 {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bI = W
	bJ = X
	bK = Y
	bL = Z
	bM = ab
	bN = ac
	goto e
V:
	hN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hN {
		V = cl
		W = cn
		X = co
		Y = cp
		Z = cq
		aa = cr
		ab = cs
		ac = ct
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hO
	if hO != 0 {
		V = cl
		W = cn
		X = co
		Y = cp
		Z = cq
		aa = cr
		ab = cs
		ac = ct
		goto h
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	V = cl
	W = cn
	X = co
	Y = cp
	Z = cq
	aa = cr
	ab = cs
	ac = ct
	goto h
i:
	if bD == 0 {
		V = bC
		W = b
		X = bE
		Y = d
		Z = e
		aa = bF
		ab = bG
		ac = bH
		goto h
	}
	cl = bC
	cm = bD
	cn = b
	co = bE
	cp = d
	cq = e
	cr = bF
	cs = bG
	ct = bH
	goto V
v:
	hL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hL {
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		bH = bA
		goto i
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hM
	if hM != 0 {
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		bH = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = bz
	bH = bA
	goto i
j:
	if bu == 0 {
		bC = bo
		bD = bp
		bE = bq
		bF = br
		bG = bs
		bH = bt
		goto i
	}
	bv = bo
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = bt
	bB = bu
	goto v
k:
	hJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hJ {
		bo = am
		bp = an
		bq = ao
		br = ap
		bs = aq
		bt = ar
		bu = at
		goto j
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hK
	if hK != 0 {
		bo = am
		bp = an
		bq = ao
		br = ap
		bs = aq
		bt = ar
		bu = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bo = am
	bp = an
	bq = ao
	br = ap
	bs = aq
	bt = ar
	bu = at
	goto j
l:
	if bm == 0 {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bn
		goto j
	}
	am = bg
	an = bh
	ao = bi
	ap = bj
	aq = bk
	ar = bl
	as = bm
	at = bn
	goto k
w:
	hH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hH {
		bg = a7
		bh = a8
		bi = a9
		bj = ba
		bk = bb
		bl = bc
		bm = bd
		bn = bf
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hI
	if hI != 0 {
		bg = a7
		bh = a8
		bi = a9
		bj = ba
		bk = bb
		bl = bc
		bm = bd
		bn = bf
		goto l
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = bf
	goto l
m:
	hF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hF {
		goto W
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hG
	if hG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	if a5 == 0 {
		bg = aY
		bh = aZ
		bi = a0
		bj = a1
		bk = a2
		bl = a3
		bm = a4
		bn = a6
		goto l
	}
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto w
X:
	ck = 0
	aY = ck
	al = hz
	aZ = ck
	a0 = hA
	a1 = ck
	a2 = hB
	a3 = hC
	a4 = hD
	a5 = hE
	a6 = ck
	goto m
Y:
	hz = hu
	hA = hv
	hB = hw
	hC = hx
	hD = 0
	hE = hy
	goto X
f:
	hu = aU
	hv = aV
	hw = aW
	hx = aX
	hy = 0
	goto Y
Z:
	aU = J
	aV = 291
	aW = 0
	aX = o
	goto f
bo:
	dG = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[291])))
	cC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[292])))
	is = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cC, is)
	a = m.M
	if au == 0 {
		goto bw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dH {
		I = au
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dH + 1
	I = au
aa:
	iw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ix = m.G28
	if iw == ix {
		goto bx
	}
	dO = b + 116
	av = I
	af = 0
	dP = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	dQ = 0
	B = Fn5785(m, av, dO, dP, dQ)
	a = m.M
	if af == dQ {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto ab
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	dV = 291
	if B != 0 {
		goto bz
	}
	g = b
	h = dV
	i = d
	j = e
	k = o
	l = 0
	goto a
bw:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bA
	}
	it = m.G17
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dI, iu)
	a = m.M
	if iv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dJ = Fn5793(m, cC)
	a = m.M
	if dJ == 0 {
		goto U
	}
	I = dJ
	goto aa
bx:
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dK {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dK + 1
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dL + 1
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ac
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	dO = b + 112
	av = cD
	af = cE
	dP = 2
	goto by
bz:
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
bD:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	J = m.Env.PyObject_VectorcallMethod(m, iz, b+112, int32(-2147483647), cF)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto y
	}
	cG = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		dZ = cG
		goto bE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto y
	}
	dZ = dY
bE:
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if J == 0 {
		bI = b
		bJ = dV
		bK = d
		bL = e
		bM = cF
		bN = o
		goto e
	}
	d1 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[291])))
	cH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[292])))
	iB = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cH, iB)
	a = m.M
	if aw == 0 {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		K = aw
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2 + 1
	K = aw
ad:
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iG = m.G28
	if iF == iG {
		goto bG
	}
	ax = K
	d9 = b + 116
	ea = -2147483647
	ag = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	eb = 0
	C = Fn5785(m, ax, d9, ea, eb)
	a = m.M
	if ag == eb {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ec {
		goto z
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto ae
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	cK = 291
	if C != 0 {
		goto bI
	}
	aU = J
	aV = cK
	aW = 0
	aX = o
	goto f
bF:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bJ
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d3, iD)
	a = m.M
	if iE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	d4 = Fn5793(m, cH)
	a = m.M
	if d4 == 0 {
		goto Z
	}
	K = d4
	goto ad
bG:
	cI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d5 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d5 + 1
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d6 + 1
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	ax = cI
	d9 = b + 112
	ea = 2
	ag = cJ
	goto bH
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eg + 1
bM:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ah = m.Env.PyObject_VectorcallMethod(m, iI, b+112, int32(-2147483647), bW)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto A
	}
	cL = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		ej = cL
		goto bN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei
bN:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if ah == 0 {
		aU = J
		aV = cK
		aW = bW
		aX = o
		goto f
	}
	bX = Fn5975(m, J, ah)
	a = m.M
	if bX == 0 {
		hz = J
		hA = cK
		hB = bW
		hC = o
		hD = ah
		hE = 0
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto ag
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	ep = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ep {
		c = bX
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eq
	if eq != 0 {
		c = bX
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = bX
	goto t
bp:
	er = 0
	es = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if er <= es {
		et = es
		goto bq
	}
	g = b
	h = 293
	i = d
	j = e
	k = c
	l = er
	goto a
ai:
	aU = t
	aV = 296
	aW = 0
	aX = c
	goto f
aj:
	hu = t
	hv = 296
	hw = 0
	hx = c
	hy = w
	goto Y
ak:
	ht = 0
	aY = b3
	al = t
	aZ = ht
	a0 = hp
	a1 = ht
	a2 = hq
	a3 = c
	a4 = hr
	a5 = w
	a6 = hs
	goto m
al:
	di = 0
	hp = 296
	hq = di
	hr = di
	hs = di
	goto ak
br:
	N = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[293])))
	iP = m.Env.PyObject_HasAttrWithError(m, c, iO)
	a = m.M
	switch iP + 1 {
	case 0:
		g = b
		h = 295
		i = d
		j = e
		k = c
		l = N
		goto a
	case 1:
		goto bO
	default:
	}
	ev = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[291])))
	cN = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[294])))
	iR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cN, iR)
	a = m.M
	if ay == 0 {
		goto bP
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		t = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
	t = ay
am:
	fC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[291])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[292])))
	jE = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jD, c2, jE)
	a = m.M
	if aH == 0 {
		goto bQ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fD {
		w = aH
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fD + 1
	w = aH
an:
	fG = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[291])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[295])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jI, c3, jJ)
	a = m.M
	if aI == 0 {
		goto bR
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fH {
		b3 = aI
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH + 1
	b3 = aI
ao:
	fK = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[291])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[296])))
	jO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jN, c4, jO)
	a = m.M
	if aJ == 0 {
		goto bS
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		b4 = aJ
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL + 1
	b4 = aJ
ap:
	fO = 296
	E = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if E != 0 {
		goto bT
	}
	fP = 0
	hp = fO
	hq = fP
	hr = fP
	hs = b4
	goto ak
bs:
	g = b
	h = 294
	i = d
	j = e
	k = c
	l = cM
	goto a
aq:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	f = gl
	q = gm
	goto b
bO:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[297])))
	iX = m.Env.PyObject_HasAttrWithError(m, c, iW)
	a = m.M
	switch iX + 1 {
	case 0:
		g = b
		h = 298
		i = d
		j = e
		k = c
		l = N
		goto a
	case 1:
		goto bU
	default:
	}
	ez = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[291])))
	cO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[294])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cO, iZ)
	a = m.M
	if az == 0 {
		goto bV
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		p = az
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eA + 1
	p = az
ar:
	eW = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[291])))
	cS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[298])))
	jd = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cS, jd)
	a = m.M
	if aC == 0 {
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eX {
		r = aC
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eX + 1
	r = aC
as:
	e0 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[291])))
	cT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[295])))
	ji = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, jh, cT, ji)
	a = m.M
	if aD == 0 {
		goto bX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		aE = aD
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1 + 1
	aE = aD
at:
	e4 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[291])))
	cU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[296])))
	jn = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cU, jn)
	a = m.M
	if aF == 0 {
		goto bY
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e5 {
		bZ = aF
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e5 + 1
	bZ = aF
au:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D != 0 {
		goto bZ
	}
	cV = 0
	a7 = cV
	a8 = cV
	a9 = 299
	ba = aE
	bb = cV
	bc = c
	bd = r
	be = bZ
	bf = p
	goto w
bP:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto av
	}
	iS = m.G17
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, ex, iT)
	a = m.M
	if iU != 0 {
		goto b0
	}
	g = b
	h = 296
	i = d
	j = e
	k = c
	l = N
	goto a
av:
	ey = Fn5793(m, cN)
	a = m.M
	if ey != 0 {
		t = ey
		goto am
	}
	g = b
	h = 296
	i = d
	j = e
	k = c
	l = N
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bU:
	eD = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[291])))
	cP = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[294])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cP, i4)
	a = m.M
	if aA == 0 {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		L = aA
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE + 1
	L = aA
aw:
	i8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i9 = m.G28
	if i8 == i9 {
		goto b2
	}
	ai = 0
	aB = L
	eL = b + 116
	eM = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jb
	eN = 0
	bY = Fn5785(m, aB, eL, eM, eN)
	a = m.M
	if ai == eN {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto ax
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	eS = 0
	if bY != 0 {
		goto b4
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = eS
	goto a
bV:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto ay
	}
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, eB, i1)
	a = m.M
	if i2 != 0 {
		goto b5
	}
	g = b
	h = 299
	i = d
	j = e
	k = c
	l = N
	goto a
ay:
	eC = Fn5793(m, cO)
	a = m.M
	if eC != 0 {
		p = eC
		goto ar
	}
	g = b
	h = 299
	i = d
	j = e
	k = c
	l = N
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto az
	}
	i5 = m.G17
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eF, i6)
	a = m.M
	if i7 != 0 {
		goto b6
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = N
	goto a
az:
	eG = Fn5793(m, cP)
	a = m.M
	if eG != 0 {
		L = eG
		goto aw
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = N
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b2:
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eH {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eH + 1
b7:
	eI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eI + 1
b8:
	eJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	ai = cR
	aB = cQ
	eL = b + 112
	eM = 3
	goto b3
b4:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto aB
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	if eU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	eV = m.Env.PySequence_List(m, bY)
	a = m.M
	if eV != 0 {
		f = eV
		q = bY
		goto b
	}
	g = b
	h = 303
	i = d
	j = e
	k = bY
	l = eS
	goto a
aC:
	b2 = 0
	bv = b2
	bw = b2
	bx = 299
	by = b2
	bz = b2
	bA = c
	bB = p
	goto v
bW:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto b9
	}
	je = m.G17
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eY, jf)
	a = m.M
	if jg == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eZ = Fn5793(m, cS)
	a = m.M
	if eZ == 0 {
		goto aC
	}
	r = eZ
	goto as
aD:
	b1 = 0
	am = b1
	an = b1
	ao = 299
	ap = b1
	aq = b1
	ar = c
	as = r
	at = p
	goto k
bX:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto ca
	}
	jj = m.G17
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, e2, jk)
	a = m.M
	if jl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	e3 = Fn5793(m, cT)
	a = m.M
	if e3 == 0 {
		goto aD
	}
	aE = e3
	goto at
aE:
	c1 = 0
	am = c1
	an = c1
	ao = 299
	ap = aE
	aq = c1
	ar = c
	as = r
	at = p
	goto k
bY:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cb
	}
	jo = m.G17
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, e6, jp)
	a = m.M
	if jq == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e7 = Fn5793(m, cU)
	a = m.M
	if e7 == 0 {
		goto aE
	}
	bZ = e7
	goto au
bZ:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+52))
	fa = *(*int32)(unsafe.Add(a, uint32(e8)+56))
	if fa == 0 {
		goto aF
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fb == 0 {
		goto aF
	}
	jr = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, r, D)
	a = m.M
	P = jr
aG:
	if P != 0 {
		goto cc
	}
	cW = 0
	am = D
	an = cW
	ao = 299
	ap = cW
	aq = cW
	ar = c
	as = r
	at = p
	goto k
aF:
	if e9 == 0 {
		goto cd
	}
	js = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	if js != 0 {
		jt = Fn5798(m, r, D)
		a = m.M
		P = jt
		goto aG
	}
cd:
	ju = Fn5799(m, r, D)
	a = m.M
	P = ju
	goto aG
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto aH
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jw = m.G28
	if jv == jw {
		goto ce
	}
	aj = 0
	fk = b + 116
	fl = -2147483646
	aG = p
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	fm = 0
	s = Fn5785(m, aG, fk, fl, fm)
	a = m.M
	if aj == fm {
		goto C
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fn {
		goto C
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fo
	if fo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	fp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	fr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fr {
		goto aK
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fs
	if fs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	if s != 0 {
		goto cg
	}
	bO = 299
	bP = c
	goto g
ce:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fg + 1
ch:
	fh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fh + 1
ci:
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	aj = cY
	fk = b + 112
	fl = 3
	aG = cX
	goto cf
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fv {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fv + 1
cj:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	v = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483647), cZ)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	if v == 0 {
		g = b
		h = 300
		i = d
		j = e
		k = s
		l = cZ
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jA = m.G12
	if jz != jA {
		goto aO
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, v)
	a = m.M
	if jB == 0 {
		goto aO
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if fy <= 1073741823 {
		goto ck
	}
	f = v
	q = s
	goto b
aP:
	if 1073741823 < c0 {
		f = b0
		q = s
		goto b
	}
	fB = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fB
	if fB != 0 {
		f = b0
		q = s
		goto b
	}
	gk = v
	gl = b0
	gm = s
	goto aq
aO:
	fA = m.Env.PySequence_List(m, v)
	a = m.M
	if fA != 0 {
		goto cl
	}
	aU = v
	aV = 300
	aW = 0
	aX = s
	goto f
ck:
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	c0 = fz
	b0 = v
	goto aP
cl:
	jC = *(*int32)(unsafe.Add(a, uint32(v)))
	c0 = jC
	b0 = fA
	goto aP
bQ:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto cm
	}
	jF = m.G17
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, fE, jG)
	a = m.M
	if jH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fF = Fn5793(m, c2)
	a = m.M
	if fF == 0 {
		goto ai
	}
	w = fF
	goto an
bR:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto cn
	}
	jK = m.G17
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, fI, jL)
	a = m.M
	if jM == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fJ = Fn5793(m, c3)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	b3 = fJ
	goto ao
bS:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto co
	}
	jP = m.G17
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fM, jQ)
	a = m.M
	if jR == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fN = Fn5793(m, c4)
	a = m.M
	if fN == 0 {
		goto al
	}
	b4 = fN
	goto ap
bT:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b3
	fQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+52))
	fS = *(*int32)(unsafe.Add(a, uint32(fQ)+56))
	if fS == 0 {
		goto aQ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if fT == 0 {
		goto aQ
	}
	jS = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, w, E)
	a = m.M
	Q = jS
aR:
	if Q != 0 {
		goto cp
	}
	aK = 0
	aY = aK
	al = t
	aZ = aK
	a0 = fO
	a1 = E
	a2 = aK
	a3 = c
	a4 = aK
	a5 = w
	a6 = aK
	goto m
aQ:
	if fR == 0 {
		goto cq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	if jT != 0 {
		jU = Fn5798(m, w, E)
		a = m.M
		Q = jU
		goto aR
	}
cq:
	jV = Fn5799(m, w, E)
	a = m.M
	Q = jV
	goto aR
cp:
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto aT
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	jW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jX = m.G28
	if jW == jX {
		goto cr
	}
	aL = t
	ak = 0
	f2 = b + 116
	f3 = -2147483646
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	f4 = 0
	u = Fn5785(m, aL, f2, f3, f4)
	a = m.M
	if ak == f4 {
		goto D
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f5 {
		goto D
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6
	if f6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f9 {
		goto aV
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ga
	if ga != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	if u != 0 {
		goto ct
	}
	bO = 296
	bP = c
	goto g
cr:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fY {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fY + 1
cu:
	fZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fZ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fZ + 1
cv:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto aW
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	aL = c5
	ak = c6
	f2 = b + 112
	f3 = 3
	goto cs
ct:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gd {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gd + 1
cw:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	x = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483647), c7)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	if x == 0 {
		g = b
		h = 297
		i = d
		j = e
		k = u
		l = c7
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j1 = m.G12
	if j0 != j1 {
		goto aZ
	}
	j2 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if j2 == 0 {
		goto aZ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if gg <= 1073741823 {
		goto cx
	}
	f = x
	q = u
	goto b
a0:
	if 1073741823 < c9 {
		f = b5
		q = u
		goto b
	}
	gj = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gj
	if gj != 0 {
		f = b5
		q = u
		goto b
	}
	gk = x
	gl = b5
	gm = u
	goto aq
aZ:
	gi = m.Env.PySequence_List(m, x)
	a = m.M
	if gi != 0 {
		goto cy
	}
	c8 = 0
	cl = c8
	cm = x
	cn = b
	co = 297
	cp = d
	cq = e
	cr = c8
	cs = c8
	ct = u
	goto V
cx:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	c9 = gh
	b5 = x
	goto a0
cy:
	j3 = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = j3
	b5 = gi
	goto a0
bt:
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gn {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gn + 1
cz:
	da = 0
	z = da
	A = da
	db = da
	gp = -1
cA:
	gq = gp + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j4 <= gq {
		goto cB
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j5+db)))
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gr + 1
cC:
	gs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j6 = m.G29
	if gs == j6 {
		goto cD
	}
	j7 = m.G12
	if gs != j7 {
		goto cE
	}
	gt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gt != 2 {
		aM = gt
		goto a1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gv {
		gw = gu
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gv + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gw = j8
cF:
	dc = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if gx <= 1073741823 {
		df = dc
		gD = b6
		gE = gx
		goto a2
	}
	aN = dc
	aO = b6
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gF {
		S = aN
		T = aO
		goto n
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gG
	if gG == 0 {
		gM = aN
		gN = n
		gO = aO
		goto a4
	}
	S = aN
	T = aO
n:
	if A == 0 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gP {
		goto E
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gQ
	if gQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if z == 0 {
		goto F
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto F
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	kj = m.Env.PyDict_SetItem(m, F, T, S)
	a = m.M
	if kj == 0 {
		z = S
		A = T
		db = db + 4
		gp = gq
		goto cA
	}
	b8 = 0
	ce = b8
	cf = b8
	cg = b8
	ch = T
	ci = S
	cj = b8
cG:
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		aQ = ce
		aR = cf
		aS = cg
		U = ci
		aT = cj
		goto G
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hl
	if hl != 0 {
		aQ = ce
		aR = cf
		aS = cg
		U = ci
		aT = cj
		goto G
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aQ = ce
	aR = cf
	aS = cg
	U = ci
	aT = cj
G:
	if U == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	dh = 0
	ho = 305
	if aR == dh {
		a7 = aQ
		a8 = aS
		a9 = ho
		ba = dh
		bb = f
		bc = q
		bd = aT
		be = f
		bf = F
		goto w
	}
	aY = aQ
	al = aR
	aZ = aS
	a0 = ho
	a1 = dh
	a2 = f
	a3 = q
	a4 = aT
	a5 = f
	a6 = F
	goto m
I:
	if A == 0 {
		aQ = ca
		aR = cb
		aS = cc
		U = z
		aT = cd
		goto G
	}
	ce = ca
	cf = cb
	cg = cc
	ch = A
	ci = z
	cj = cd
	goto cG
o:
	hj = 0
	ca = b9
	cb = n
	cc = hj
	cd = hj
	goto I
a5:
	he = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < he {
		goto a6
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hf
	if hf != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	ks = Fn5917(m)
	a = m.M
	if ks != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hd
	hg = m.G1
	if R != 0 {
		goto cI
	}
	hh = 21592
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg + hh
	kt = m.G35
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, hg+44210, b+64)
	a = m.M
cH:
	hi = 0
	ca = 0
	cb = hi
	cc = R
	cd = hi
	goto I
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		goto a7
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gU
	if gU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	if A == 0 {
		goto J
	}
	gV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gV {
		goto J
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gW
	if gW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto K
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	kk = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[300])))
	kl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kl)+76))
	if g0 == 0 {
		goto cK
	}
	km = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, H, gZ, F)
	a = m.M
	g1 = km
cL:
	g2 = 0
	if g2 <= g1 {
		goto cM
	}
	g3 = 0
	bv = g3
	bw = g3
	bx = 305
	by = g2
	bz = f
	bA = q
	bB = F
	goto v
a4:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	S = gM
	T = gO
	goto n
cE:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto cN
	}
	b9 = 0
	goto o
a2:
	*(*int32)(unsafe.Add(a, uint32(df))) = gE + 1
	aN = df
	aO = gD
	goto a3
cO:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gB {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gB + 1
cP:
	de = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gC {
		aN = de
		aO = b7
		goto a3
	}
	df = de
	gD = b7
	gE = gC
	goto a2
a1:
	if aM < 3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	j9 = m.G1
	ka = m.G35
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, j9+102482, b+32)
	a = m.M
	b9 = 0
	goto o
cD:
	gy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gy == 2 {
		goto cO
	}
	aM = gy
	goto a1
cQ:
	dd = 0
	if aM < dd {
		b9 = dd
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	gz = m.G1
	if aM == 1 {
		goto cR
	}
	gA = 21592
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz + gA
	kd = m.G35
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, gz+44210, b+48)
	a = m.M
	b9 = dd
	goto o
cR:
	gA = 102944
	goto cS
cN:
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto a8
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	kg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(kg)+112))
	R = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if R == 0 {
		hd = 0
		goto a5
	}
	aP = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aP == 0 {
		hd = 1
		goto a5
	}
	gJ = 0
	kh = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ki = Fn5914(m, kh, 2)
	a = m.M
	if ki < gJ {
		ca = aP
		cb = gJ
		cc = R
		cd = y
		goto I
	}
	gK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gK {
		S = aP
		T = R
		goto n
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gL
	if gL != 0 {
		S = aP
		T = R
		goto n
	}
	gM = aP
	gN = y
	gO = R
	goto a4
cK:
	kn = m.Env.PyObject_SetAttr(m, H, gZ, F)
	a = m.M
	g1 = kn
	goto cL
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	ko = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[301])))
	kp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(kp)+76))
	if g7 == 0 {
		goto cT
	}
	kq = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, H, g6, f)
	a = m.M
	g8 = kq
cU:
	if 0 <= g8 {
		goto cV
	}
	g = b
	h = 306
	i = d
	j = e
	k = q
	l = f
	goto a
cT:
	kr = m.Env.PyObject_SetAttr(m, H, g6, f)
	a = m.M
	g8 = kr
	goto cU
cV:
	g9 = m.G5
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < ha {
		hc = g9
		goto cW
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = ha + 1
	hc = hb
cW:
	bQ = b
	cu = hc
	cv = d
	cw = e
	bR = q
	bS = f
	goto bm
cI:
	hh = 102944
	goto cJ
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, hU, b, dw, cv, cw, dx, cx, dy, cy, dz, hV, hW, dA, hX, bY int32
	var dB, bZ, hY, cz, hZ, b0, dC, cA, cB, dD, cC, dE, h0, b1, dF, a2 int32
	var h1, dG, dH, h2, h3, h4, a3, dI, b2, au, h5, cD, h6, a4, dJ, dK int32
	var h7, h8, h9, dL, u, ia, dM, ib, dN, ic, id, p, cE, dO, dP, dQ int32
	var ie, ig, P, dR, ih, ii, c, dS, dT, dU, dV, dW, dX, cF, v, ij int32
	var cG, dY, ik, il, Q, im, dZ, in, d0, io, ip, h, iq, d1, d2, ir int32
	var cH, is, a5, d3, d4, it, iu, iv, d5, w, iw, d6, ix, d7, iy, iz int32
	var x, d8, d9, ea, eb, ec, ed, ee, ef, iA, iB, cI, cJ, eg, eh, ei int32
	var ej, av, a6, ek, el, I, em, en, eo, ep, eq, iC, iD, q, er, iE int32
	var iF, es, et, eu, ev, ew, b3, cK, iG, ex, iH, cL, b4, b5, b6, ey int32
	var l, b7, a7, iI, y, z, r, A, iJ, iK, ez, iL, cM, eA, cN, eB int32
	var eC, cO, cP, eD, eE, iM, iN, iO, a8, eF, eG, R, b8, eH, eI, eJ int32
	var eK, iP, iQ, aw, eL, eM, eN, eO, a9, b9, eP, eQ, eR, iR, eS, iS int32
	var iT, eT, f, d, g, eU, iU, cQ, iV, ba, eV, eW, iW, iX, iY, eX int32
	var B, iZ, eY, i0, eZ, i1, i2, J, bb, e0, e1, e2, i3, i4, C, i5 int32
	var i6, i7, i8, i9, cR, e3, e4, e5, e6, e7, ja, ca, jb, e8, jc, jd int32
	var cS, e9, je, fa, jf, jg, D, fb, jh, fc, ji, fd, jj, jk, bc, fe int32
	var ff, i, fg, jl, cT, jm, bd, fh, fi, jn, jo, jp, fj, E, jq, fk int32
	var jr, fl, js, jt, S, fm, fn, be, cU, n, fo, fp, cV, ju, fq, fr int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, cb, jG, cc, cW, fs int32
	var e, ft, jH, cX, jI, bf, fu, fv, jJ, jK, jL, fw, F, jM, fx, jN int32
	var fy, jO, jP, K, fz, fA, jQ, jR, fB, fC, cY, T, fD, o, fE, fF int32
	var fG, fH, cZ, jS, fI, fJ, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, cd, fK, j4, ce, c0, fL, j, fM, fN, fO, bg, cf, cg, j5, j6 int32
	var c1, fP, fQ, fR, fS, fT, fU, c2, j7, k, U, fV, fW, j8, ch, ci int32
	var c3, G, c4, fX, j9, fY, fZ, c5, ka, bh, c6, f0, kb, f1, f2, kc int32
	var f3, cj, ck, c7, f4, kd, f5, f6, ke, f7, kf, kg, kh, f8, f9, ga int32
	var gb, gc, gd, ge, ki, c8, kj, bi, gf, gg, kk, kl, km, gh, H, kn int32
	var gi, ko, gj, kp, kq, s, gk, gl, gm, gn, kr, c9, ks, bj, gp, gq int32
	var kt, ku, kv, gr, L, gs, kw, da, kx, bk, gt, gu, ky, kz, kA, gv int32
	var V, kB, kC, db, dc, gw, gx, gy, gz, W, ax, gA, gB, kD, X, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, ay, az, aA, aB, g0, dd, de, df, dg int32
	var dh, di, dj, g1, bl, bm, bn, bo, bp, bq, br, bs, bt, g2, g3, g4 int32
	var g5, g6, g7, g8, cl, aC, aD, N, aE, aF, aG, aH, aI, aJ, aK, g9 int32
	var ha, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, hb, hc, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, hd, he, bF, bG, bH, cm, bI, bJ, bK, bL, bM, ak, al, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, aW, aX, aY, aZ, a0, a1 int32
	var hr, bN, bO, bP, bQ, bR, bS, bT, bU, bV, hs, ht, am, an, ao, ap int32
	var aq, ar, as, at, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var t, O, cn, hG, hH, co, hI, hJ, cp, hK, hL, hM, cq, kE, kF, kG int32
	var cr, hN, hO, cs, hP, hQ, ct, hR, hS, hT, bW, bX int32
	var kH, kI int64
	_, _, _ = h1, h4, kG
	cu = 0
	hU = m.G0
	b = hU - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dw = m.G1
	kH = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kI
	if l3 == cu {
		goto Q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto o
	}
	if cv == 0 {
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
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 42046
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 21592
	h1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a5
	}
	dG = a2 + 4913
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	if l2 < 2 {
		goto a7
	}
	dH = 3
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	h2 = m.G15
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_Format(m, h3, a2+102398, b)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == 0 {
		goto p
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hP {
		goto p
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hQ
	if hQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
p:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ct == 0 {
		goto q
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hR {
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hS
	if hS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
q:
	hT = m.G1
	Fn6706(m, hT+41996, 224, hT+1201)
	a = m.M
	bW = b
	bX = 0
g:
	m.G0 = bW + 112
	return bX
o:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cr == 0 {
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq + 42046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq + 21592
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, cq+102398, b+32)
	a = m.M
	goto o
d:
	dI = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h5 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[304])))
	cD = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[305])))
	h6 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, h5, cD, h6)
	a = m.M
	if a4 == 0 {
		goto a9
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dJ {
		u = a4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dJ + 1
	u = a4
V:
	ia = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[306])))
	ib = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dN == 0 {
		goto ba
	}
	ic = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, u, dM)
	a = m.M
	p = ic
bb:
	if p != 0 {
		goto bc
	}
	cE = 0
	d8 = u
	d9 = 225
	ea = cE
	eb = cE
	ec = cE
bd:
	ed = 0
	dd = d8
	de = ed
	df = d9
	dg = ea
	dh = eb
	di = ec
	dj = ed
W:
	g1 = 0
	bl = dd
	bm = de
	bn = g1
	bo = df
	bp = dg
	bq = dh
	br = di
	bs = dj
	bt = g1
h:
	g2 = 0
	aL = bl
	aM = bm
	aN = bn
	aO = bo
	aP = bp
	aQ = bq
	aR = br
	aS = bs
	aT = bt
	aU = g2
	aV = g2
r:
	hd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hd {
		bF = aM
		bG = b
		bH = aN
		cm = aO
		bI = aP
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		ak = aU
		al = aV
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = he
	if he != 0 {
		bF = aM
		bG = b
		bH = aN
		cm = aO
		bI = aP
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		ak = aU
		al = aV
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bF = aM
	bG = b
	bH = aN
	cm = aO
	bI = aP
	bJ = aQ
	bK = aR
	bL = aS
	bM = aT
	ak = aU
	al = aV
s:
	if al == 0 {
		goto t
	}
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto t
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ak == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	hj = m.G1
	Fn6706(m, hj+41996, cm, hj+1201)
	a = m.M
	hk = 0
	if bI != 0 {
		bN = bF
		bO = bG
		bP = bH
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = hk
		goto v
	}
	am = bF
	an = bG
	ao = bH
	ap = bJ
	aq = bK
	ar = bL
	as = bM
	at = hk
w:
	if ap == 0 {
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto x
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if aq == 0 {
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		goto y
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if ar == 0 {
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hy {
		goto z
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hz
	if hz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto A
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hB
	if hB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	if as == 0 {
		goto B
	}
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto B
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	if ao == 0 {
		t = an
		O = at
		goto i
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hE {
		t = an
		O = at
		goto i
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hF
	if hF != 0 {
		t = an
		O = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	t = an
	O = at
i:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if cn == 0 {
		goto C
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hG {
		goto C
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hH
	if hH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
C:
	co = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if co == 0 {
		goto D
	}
	hI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hI {
		goto D
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hJ
	if hJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
D:
	cp = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if cp == 0 {
		bW = t
		bX = O
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hK {
		bW = t
		bX = O
		goto g
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hL
	if hL != 0 {
		bW = t
		bX = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bW = t
	bX = O
	goto g
Q:
	switch l2 + -2 {
	case 0:
		cA = cu
		goto X
	case 1:
		goto be
	default:
		goto a4
	}
R:
	hV = m.G1
	hW = Fn6815(m, l3, l1+l2<<2, b+80, b+64, l2, cv, hV+42046)
	a = m.M
	if hW < 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dA != 0 {
		bZ = dA
		goto bf
	}
	hX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[307])))
	dB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dB + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = bY
bf:
	if 1 < uint32(l2) {
		a3 = bZ
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if hY == 0 {
		hM = l2
		goto U
	}
	cz = l2 + 1
	if cz == 2 {
		a3 = bZ
		goto d
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b+64+cz<<2)))
	if hZ == 0 {
		hM = cz
		goto U
	}
	a3 = bZ
	goto d
S:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	goto R
T:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	goto S
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dx + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cw
	goto T
X:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dD + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dE + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	if cA != 0 {
		a3 = cA
		goto d
	}
	h0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[307])))
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	a3 = b1
	goto d
be:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cA = b0
	goto X
a5:
	dG = a2 + 5666
	goto a6
a7:
	dH = 2
	goto a8
v:
	hs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hs {
		am = bN
		an = bO
		ao = bP
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto w
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht
	if ht != 0 {
		am = bN
		an = bO
		ao = bP
		ap = bR
		aq = bS
		ar = bT
		as = bU
		at = bV
		goto w
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	am = bN
	an = bO
	ao = bP
	ap = bR
	aq = bS
	ar = bT
	as = bU
	at = bV
	goto w
a:
	hr = m.G1
	Fn6706(m, hr+41996, aW, hr+1201)
	a = m.M
	bN = aX
	bO = b
	bP = aY
	bQ = c
	bR = aZ
	bS = h
	bT = a0
	bU = a1
	bV = 0
	goto v
Y:
	hq = 0
	aW = hn
	aX = ho
	aY = hq
	aZ = Q
	a0 = hp
	a1 = hq
	goto a
Z:
	hn = hl
	ho = 0
	hp = hm
	goto Y
E:
	hl = 231
	hm = 0
	goto Z
j:
	if bu == 0 {
		bF = bv
		bG = b
		bH = bw
		cm = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		ak = bD
		al = bE
		goto s
	}
	aL = bu
	aM = bv
	aN = bw
	aO = bx
	aP = by
	aQ = bz
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	goto r
e:
	hb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hb {
		bu = Y
		bv = aa
		bw = ab
		bx = ac
		by = ad
		bz = ae
		bA = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		goto j
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hc
	if hc != 0 {
		bu = Y
		bv = aa
		bw = ab
		bx = ac
		by = ad
		bz = ae
		bA = af
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bu = Y
	bv = aa
	bw = ab
	bx = ac
	by = ad
	bz = ae
	bA = af
	bB = ag
	bC = ah
	bD = ai
	bE = aj
	goto j
aa:
	if dl == 0 {
		bu = dk
		bv = dm
		bw = dn
		bx = do
		by = dp
		bz = dq
		bA = dr
		bB = ds
		bC = dt
		bD = du
		bE = dv
		goto j
	}
	Y = dk
	Z = dl
	aa = dm
	ab = dn
	ac = do
	ad = dp
	ae = dq
	af = dr
	ag = ds
	ah = dt
	ai = du
	aj = dv
	goto e
b:
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g9 {
		goto ab
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ha
	if ha != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	dk = aC
	dl = aD
	dm = aF
	dn = aE
	do = aG
	dp = c
	dq = aK
	dr = h
	ds = aH
	dt = aI
	du = aJ
	dv = 0
	goto aa
ac:
	cl = 0
	aC = cl
	aD = g4
	N = g5
	aE = cl
	aF = g6
	aG = g7
	aH = I
	aI = cl
	aJ = cl
	aK = g8
	goto b
ad:
	g3 = 0
	aW = 236
	aX = f
	aY = g3
	aZ = d
	a0 = g
	a1 = g3
	goto a
ae:
	aW = 242
	aX = f
	aY = 0
	aZ = d
	a0 = g
	a1 = i
	goto a
c:
	g0 = 0
	Y = ay
	Z = az
	aa = f
	ab = g0
	ac = aA
	ad = c
	ae = d
	af = h
	ag = g
	ah = i
	ai = g0
	aj = aB
	goto e
af:
	gZ = 0
	ay = gZ
	az = gY
	aA = 242
	aB = gZ
	goto c
ag:
	gX = 0
	aC = gX
	aD = gX
	N = gP
	aE = gQ
	aF = gR
	aG = gS
	aH = gT
	aI = gU
	aJ = gV
	aK = gW
	goto b
ah:
	eU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[304])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[308])))
	iV = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, iU, cQ, iV)
	a = m.M
	if ba == 0 {
		goto bo
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eV {
		B = ba
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV + 1
	B = ba
ai:
	iZ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[309])))
	i0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if eZ == 0 {
		goto bp
	}
	i1 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, B, eY)
	a = m.M
	J = i1
bq:
	if J != 0 {
		goto br
	}
	bb = 0
	Y = bb
	Z = B
	aa = f
	ab = bb
	ac = 236
	ad = c
	ae = d
	af = h
	ag = g
	ah = bb
	ai = bb
	aj = bb
	goto e
aj:
	eT = m.G1
	Fn6706(m, eT+41996, 225, eT+1201)
	a = m.M
	t = b
	O = 0
	goto i
a9:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bs
	}
	h7 = m.G17
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dK, h8)
	a = m.M
	if h9 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dL = Fn6749(m, cD)
	a = m.M
	if dL == 0 {
		goto aj
	}
	u = dL
	goto V
ba:
	id = m.Env.PyObject_GetAttr(m, u, dM)
	a = m.M
	p = id
	goto bb
bt:
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ee {
		goto ak
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ef
	if ef != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	iA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iB = m.G28
	if iA == iB {
		goto bu
	}
	av = 0
	a6 = x
	ek = b + 84
	el = -2147483646
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	I = Fn6733(m, a6, ek, el)
	a = m.M
	if av == 0 {
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	eo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eo {
		goto al
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
al:
	if I == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[310])))
	q = Fn6733(m, iD, b+84, -2147483647)
	a = m.M
	if q != 0 {
		goto bw
	}
	hn = 232
	ho = eq
	hp = I
	goto Y
bc:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ + 1
bx:
	ie = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	ig = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[311])))
	if P == 0 {
		cF = p
		goto by
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dR + 1
bz:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[312])))
	c = m.Env.PyObject_VectorcallMethod(m, ii, b+80, int32(-2147483646), P)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	dU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if c != 0 {
		goto bA
	}
	cF = 0
by:
	v = 0
	dk = v
	dl = cF
	dm = v
	dn = v
	do = 225
	dp = v
	dq = v
	dr = v
	ds = v
	dt = v
	du = v
	dv = cF
	goto aa
bA:
	ij = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[313])))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		Q = cG
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[313])))
	Q = il
bB:
	im = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[314])))
	in = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d0 == 0 {
		goto bC
	}
	io = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, b2, dZ)
	a = m.M
	h = io
bD:
	if h != 0 {
		goto bE
	}
	hl = 229
	hm = 0
	goto Z
bC:
	ip = m.Env.PyObject_GetAttr(m, b2, dZ)
	a = m.M
	h = ip
	goto bD
bE:
	iq = m.G5
	if h == iq {
		d1 = 0
		f = d1
		d = Q
		g = d1
		goto ah
	}
	d2 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[304])))
	cH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[315])))
	is = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cH, is)
	a = m.M
	if a5 == 0 {
		goto bF
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d3 {
		w = a5
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d3 + 1
	w = a5
aq:
	iw = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[316])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if d7 == 0 {
		goto bG
	}
	iy = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	x = iy
bH:
	if x != 0 {
		goto bt
	}
	d8 = w
	d9 = 231
	ea = c
	eb = Q
	ec = h
	goto bd
bF:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bI
	}
	it = m.G17
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, d4, iu)
	a = m.M
	if iv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	d5 = Fn6749(m, cH)
	a = m.M
	if d5 == 0 {
		goto E
	}
	w = d5
	goto aq
bG:
	iz = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	x = iz
	goto bH
bu:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eg + 1
bJ:
	eh = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eh + 1
bK:
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	av = cJ
	a6 = cI
	ek = b + 80
	el = 3
	goto bv
bw:
	er = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iE = m.G12
	if er == iE {
		goto bL
	}
	iF = m.G29
	if er != iF {
		goto bM
	}
bL:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if es <= 1073741823 {
		goto bN
	}
	l = q
	b7 = 0
	a7 = 0
G:
	iI = m.G24
	y = iI
	z = 0
	r = Q
	A = b7
H:
	if a7 != 0 {
		goto bO
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iK = m.G12
	ez = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iJ != iK {
		goto bP
	}
	if ez <= A {
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(iL+A<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(cM)))
	if eA < 1073741824 {
		eC = eA
		cO = cM
		goto as
	}
	cP = cM
at:
	R = cP
	b8 = A + 1
bQ:
	if z == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	eJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eJ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ + 1
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eK {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eK + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	aw = m.Env.PyObject_VectorcallMethod(m, iQ, b+80, int32(-2147483645), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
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
	if aw != 0 {
		goto bT
	}
	a9 = 0
	Y = a9
	Z = l
	aa = R
	ab = a9
	ac = 233
	ad = c
	ae = r
	af = h
	ag = I
	ah = a9
	ai = a9
	aj = a9
	goto e
aw:
	if 1073741823 < cL {
		l = b4
		b7 = b5
		a7 = b6
		goto G
	}
	ey = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	if ey != 0 {
		l = b4
		b7 = b5
		a7 = b6
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = b4
	b7 = b5
	a7 = b6
	goto G
bM:
	ev = 232
	ew = 0
	b3 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b3 != 0 {
		goto bU
	}
	cK = 0
	gP = q
	gQ = cK
	gR = ew
	gS = ev
	gT = I
	gU = cK
	gV = cK
	gW = Q
	goto ag
bN:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	eu = 0
	cL = et
	b4 = q
	b5 = eu
	b6 = eu
	goto aw
bU:
	iG = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	if ex == 0 {
		g4 = b3
		g5 = q
		g6 = ew
		g7 = ev
		g8 = Q
		goto ac
	}
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	cL = iH
	b4 = b3
	b5 = -1
	b6 = ex
	goto aw
k:
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		goto ax
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eG
	if eG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	f = z
	d = r
	g = I
	goto ah
bO:
	eD = m.T0[a7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if eD != 0 {
		R = eD
		b8 = A
		goto bQ
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto k
	}
	iM = m.G30
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = Fn6740(m, eE, iN)
	a = m.M
	if iO != 0 {
		goto bV
	}
	a8 = 0
	Y = a8
	Z = l
	aa = z
	ab = a8
	ac = 232
	ad = c
	ae = r
	af = h
	ag = I
	ah = a8
	ai = a8
	aj = a8
	goto e
as:
	*(*int32)(unsafe.Add(a, uint32(cO))) = eC + 1
	cP = cO
	goto at
bP:
	if ez <= A {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l+16+A<<2)))
	eB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eB {
		cP = cN
		goto at
	}
	eC = eB
	cO = cN
	goto as
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bT:
	b9 = Fn6835(m, r, aw, 1)
	a = m.M
	if b9 == 0 {
		g4 = l
		g5 = aw
		g6 = R
		g7 = 233
		g8 = r
		goto ac
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eP {
		goto ay
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	if eQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	eR = *(*int32)(unsafe.Add(a, uint32(r)))
	iR = m.G23
	if 1073741823 < eR {
		y = iR
		z = R
		r = b9
		A = b8
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eS
	iS = m.G23
	if eS != 0 {
		y = iS
		z = R
		r = b9
		A = b8
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	iT = m.G23
	y = iT
	z = R
	r = b9
	A = b8
	goto H
bo:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto bW
	}
	iW = m.G17
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, eW, iX)
	a = m.M
	if iY == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eX = Fn6749(m, cQ)
	a = m.M
	if eX == 0 {
		goto ad
	}
	B = eX
	goto ai
bp:
	i2 = m.Env.PyObject_GetAttr(m, B, eY)
	a = m.M
	J = i2
	goto bq
br:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto az
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	e2 = 236
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[318])))
	C = m.Env.PyObject_RichCompare(m, J, i4, int32(5))
	a = m.M
	if C == 0 {
		dd = J
		de = f
		df = e2
		dg = c
		dh = d
		di = h
		dj = g
		goto W
	}
	i5 = m.G23
	if C == i5 {
		goto aA
	}
	i6 = m.G24
	if C == i6 {
		goto aA
	}
	i7 = m.G5
	if C != i7 {
		goto bX
	}
aA:
	i8 = m.G23
	cR = base.B2i32(C == i8)
bY:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto aB
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	e5 = 0
	if e5 <= cR {
		goto bZ
	}
	bl = J
	bm = f
	bn = e5
	bo = e2
	bp = c
	bq = d
	br = h
	bs = g
	bt = 0
	goto h
bX:
	i9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cR = i9
	goto bY
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e6 {
		goto aC
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e7
	if e7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if cR == 0 {
		goto b0
	}
	jb = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[319])))
	if ca == 0 {
		goto b1
	}
	jc = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	cS = jc
b2:
	if cS != 0 {
		i = cS
		goto l
	}
	e9 = 0
	aW = 237
	aX = f
	aY = e9
	aZ = d
	a0 = g
	a1 = e9
	goto a
l:
	fg = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[304])))
	cT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[320])))
	jm = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cT, jm)
	a = m.M
	if bd == 0 {
		goto b3
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fh {
		E = bd
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh + 1
	E = bd
aD:
	jq = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[321])))
	jr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fl == 0 {
		goto b4
	}
	js = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, E, fk)
	a = m.M
	S = js
b5:
	if S == 0 {
		gY = E
		goto af
	}
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aE
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be
	cU = 242
	n = Fn6733(m, S, b+84, -2147483647)
	a = m.M
	if n == be {
		bl = S
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	fo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fo {
		goto aF
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fp
	if fp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ju = m.G11
	if cV != ju {
		goto b6
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if fq <= 1073741823 {
		goto b7
	}
	e = n
J:
	ft = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[304])))
	cX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[320])))
	jI = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cX, jI)
	a = m.M
	if bf == 0 {
		goto b8
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fu {
		F = bf
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fu + 1
	F = bf
aG:
	jM = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[321])))
	jN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if fy == 0 {
		goto b9
	}
	jO = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, F, fx)
	a = m.M
	K = jO
ca:
	if K != 0 {
		goto cb
	}
	ay = e
	az = F
	aA = 242
	aB = 0
	goto c
b0:
	je = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[322])))
	if ca == 0 {
		goto cc
	}
	jf = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	D = jf
cd:
	if D != 0 {
		goto ce
	}
	fb = 0
	aW = 239
	aX = f
	aY = fb
	aZ = d
	a0 = g
	a1 = fb
	goto a
b1:
	jd = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	cS = jd
	goto b2
cc:
	jg = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	D = jg
	goto cd
ce:
	jh = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[323])))
	ji = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fd == 0 {
		goto cf
	}
	jj = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, D, fc)
	a = m.M
	bc = jj
cg:
	if bc != 0 {
		goto ch
	}
	dd = D
	de = f
	df = 239
	dg = c
	dh = d
	di = h
	dj = g
	goto W
cf:
	jk = m.Env.PyObject_GetAttr(m, D, fc)
	a = m.M
	bc = jk
	goto cg
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		i = bc
		goto l
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		i = bc
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = bc
	goto l
b3:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto ci
	}
	jn = m.G17
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, fi, jo)
	a = m.M
	if jp == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	fj = Fn6749(m, cT)
	a = m.M
	if fj == 0 {
		goto ae
	}
	E = fj
	goto aD
b4:
	jt = m.Env.PyObject_GetAttr(m, E, fk)
	a = m.M
	S = jt
	goto b5
aH:
	if 1073741823 < cW {
		e = cc
		goto J
	}
	fs = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	if fs != 0 {
		e = cc
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = cc
	goto J
b6:
	jv = m.G25
	if cV != jv {
		goto cj
	}
	jw = m.G25
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+44))
	jy = m.T0[jx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cb = jy
aI:
	if cb == 0 {
		gY = n
		goto af
	}
	jG = *(*int32)(unsafe.Add(a, uint32(n)))
	cc = cb
	cW = jG
	goto aH
b7:
	fr = fq + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	cc = n
	cW = fr
	goto aH
cj:
	jz = m.G22
	if cV == jz {
		jA = m.G22
		jB = *(*int32)(unsafe.Add(a, uint32(jA)+44))
		jC = m.T0[jB].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		cb = jC
		goto aI
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[324])))
	jF = m.Env.PyObject_Format(m, n, jE)
	a = m.M
	cb = jF
	goto aI
b8:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto ck
	}
	jJ = m.G17
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, fv, jK)
	a = m.M
	if jL == 0 {
		bl = e
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	fw = Fn6749(m, cX)
	a = m.M
	if fw == 0 {
		bl = e
		bm = f
		bn = be
		bo = cU
		bp = c
		bq = d
		br = h
		bs = g
		bt = i
		goto h
	}
	F = fw
	goto aG
b9:
	jP = m.Env.PyObject_GetAttr(m, F, fx)
	a = m.M
	K = jP
	goto ca
cb:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jR = m.G11
	if jQ != jR {
		goto cl
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		T = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
	T = c
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fD
	o = Fn6733(m, K, b+84, -2147483647)
	a = m.M
	if o != 0 {
		goto cm
	}
	aC = e
	aD = T
	N = K
	aE = fD
	aF = f
	aG = 242
	aH = g
	aI = i
	aJ = 0
	aK = d
	goto b
cl:
	fC = m.Env.PyObject_Str(m, c)
	a = m.M
	if fC != 0 {
		T = fC
		goto aK
	}
	cY = 0
	aC = e
	aD = cY
	N = K
	aE = cY
	aF = f
	aG = 242
	aH = g
	aI = i
	aJ = cY
	aK = d
	goto b
cm:
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	fG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aM:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jS = m.G11
	if cZ != jS {
		goto cn
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if fI <= 1073741823 {
		goto co
	}
	j = o
K:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fO = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[325])))
	cf = 242
	cg = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c1 = 2
	fP = j5 + j6 + c1
	fQ = 25
	fR = 31
	fS = 7
	fT = fN<<(uint(fQ)%32)>>(uint(fR)%32) + int32(uint32(fN)>>(uint(c1)%32))&fS | (fM<<(uint(fQ)%32)>>(uint(fR)%32) + int32(uint32(fM)>>(uint(c1)%32))&fS)
	fU = 4
	if fT < fU {
		goto cp
	}
	c2 = fU
cq:
	j7 = *(*int32)(unsafe.Add(a, uint32(fO+450144+c2<<2)))
	k = m.Env.PyUnicode_New(m, fP, j7)
	a = m.M
	if k == 0 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	U = c2 >> 1
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if fV&32 == 0 {
		goto cr
	}
	if fV&64 != 0 {
		goto cs
	}
	fW = 28
ct:
	ch = k + fW
cu:
	ci = int32(base.Ui32(int32(2147483647)) >> (uint(U) % 32))
	if ci < fP {
		goto m
	}
	c3 = int32(1) << (uint(U) % 32)
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G == 0 {
		goto L
	}
	if ci < G {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c4&32 == 0 {
		goto cv
	}
	if c4&64 != 0 {
		goto cw
	}
	fX = 28
cx:
	fY = e + fX
cy:
	if int32(uint32(c4)>>2)&7 != c3 {
		goto cz
	}
	fZ = G << (uint(U) % 32)
	if fZ == 0 {
		goto L
	}
	base.MemoryCopy(m, ch, fY, fZ)
L:
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh == 0 {
		cj = G
		goto aN
	}
	if ci-bh < G {
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if c6&32 == 0 {
		goto cA
	}
	if c6&64 != 0 {
		goto cB
	}
	f0 = 28
cC:
	f1 = bg + f0
cD:
	if int32(uint32(c6)>>2)&7 == c3 {
		goto cE
	}
	f2 = 0
	kc = m.Env.PyUnicode_CopyCharacters(m, k, G, bg, f2, bh)
	a = m.M
	if f2 <= kc {
		goto M
	}
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f8 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f9
	if f9 != 0 {
		ay = e
		az = j
		aA = cf
		aB = cg
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ay = e
	az = j
	aA = cf
	aB = cg
	goto c
aO:
	if 1073741823 < c0 {
		j = ce
		goto K
	}
	fL = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fL
	if fL != 0 {
		j = ce
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = ce
	goto K
cn:
	jT = m.G25
	if cZ != jT {
		goto cF
	}
	jU = m.G25
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cd = jW
aP:
	if cd != 0 {
		goto cG
	}
	fK = 0
	aL = e
	aM = f
	aN = fK
	aO = 242
	aP = c
	aQ = d
	aR = h
	aS = g
	aT = i
	aU = fK
	aV = o
	goto r
co:
	fJ = fI + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	ce = o
	c0 = fJ
	goto aO
cF:
	jX = m.G22
	if cZ == jX {
		jY = m.G22
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
		j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cd = j0
		goto aP
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[324])))
	j3 = m.Env.PyObject_Format(m, o, j2)
	a = m.M
	cd = j3
	goto aP
cG:
	j4 = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = cd
	c0 = j4
	goto aO
cp:
	c2 = fT
	goto cq
cr:
	j8 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ch = j8
	goto cu
cs:
	fW = 20
	goto ct
n:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aQ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto aR
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	ge = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[304])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[326])))
	kj = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ki, c8, kj)
	a = m.M
	if bi == 0 {
		goto cH
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gf {
		H = bi
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gf + 1
	H = bi
aS:
	kn = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[327])))
	ko = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if gj == 0 {
		goto cI
	}
	kp = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, H, gi)
	a = m.M
	s = kp
cJ:
	if s != 0 {
		goto cK
	}
	gk = 0
	aL = H
	aM = f
	aN = k
	aO = 244
	aP = c
	aQ = d
	aR = h
	aS = g
	aT = i
	aU = gk
	aV = gk
	goto r
m:
	kf = m.G1
	kg = m.G32
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+45944)
	a = m.M
	goto N
cv:
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fY = j9
	goto cy
cw:
	fX = 20
	goto cx
cz:
	c5 = 0
	ka = m.Env.PyUnicode_CopyCharacters(m, k, c5, e, c5, G)
	a = m.M
	if ka < c5 {
		goto N
	}
	goto L
aN:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ck == 0 {
		goto n
	}
	if ci-ck < cj {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c7&32 == 0 {
		goto cL
	}
	if c7&64 != 0 {
		goto cM
	}
	f4 = 28
cN:
	f5 = j + f4
cO:
	if int32(uint32(c7)>>2)&7 == c3 {
		goto cP
	}
	f6 = 0
	ke = m.Env.PyUnicode_CopyCharacters(m, k, cj, j, f6, ck)
	a = m.M
	if ke < f6 {
		goto N
	}
	goto n
cA:
	kb = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	f1 = kb
	goto cD
cB:
	f0 = 20
	goto cC
M:
	cj = bh + G
	goto aN
cE:
	f3 = bh << (uint(U) % 32)
	if f3 == 0 {
		goto M
	}
	base.MemoryCopy(m, int32(int64(ch)+int64(G<<(uint(U)%32))), f1, f3)
	goto M
cL:
	kd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	f5 = kd
	goto cO
cM:
	f4 = 20
	goto cN
cP:
	f7 = ck << (uint(U) % 32)
	if f7 == 0 {
		goto n
	}
	base.MemoryCopy(m, int32(int64(ch)+int64(cj<<(uint(U)%32))), f5, f7)
	goto n
aT:
	gP = s
	gQ = k
	gR = f
	gS = 244
	gT = g
	gU = i
	gV = 0
	gW = d
	goto ag
aU:
	gO = 0
	aC = L
	aD = gO
	N = s
	aE = k
	aF = f
	aG = 244
	aH = g
	aI = i
	aJ = gO
	aK = d
	goto b
O:
	aW = 244
	aX = f
	aY = k
	aZ = d
	a0 = g
	a1 = i
	goto a
cH:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cQ
	}
	kk = m.G17
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, gg, kl)
	a = m.M
	if km == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gh = Fn6749(m, c8)
	a = m.M
	if gh == 0 {
		goto O
	}
	H = gh
	goto aS
cI:
	kq = m.Env.PyObject_GetAttr(m, H, gi)
	a = m.M
	s = kq
	goto cJ
cK:
	gl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gl {
		goto aV
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gm
	if gm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	gn = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[304])))
	c9 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[328])))
	ks = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kr, c9, ks)
	a = m.M
	if bj == 0 {
		goto cR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gp {
		L = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gp + 1
	L = bj
aW:
	gs = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[304])))
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[329])))
	kx = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kw, da, kx)
	a = m.M
	if bk == 0 {
		goto cS
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gt {
		V = bk
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gt + 1
	V = bk
aX:
	kB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kC = m.G28
	if kB == kC {
		goto cT
	}
	W = 0
	ax = s
	gA = -2147483648
	gB = b + 80 | 4
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	kD = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[330])))
	if X == 0 {
		goto cV
	}
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gC {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gC + 1
cW:
	gD = m.Env.PyObject_Vectorcall(m, ax, gB, gA, X)
	a = m.M
	if W == 0 {
		goto P
	}
	gE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gE {
		goto P
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gF
	if gF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	gG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aY:
	gI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	gK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	gM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if gD == 0 {
		goto O
	}
	bN = f
	bO = b
	bP = k
	bQ = c
	bR = d
	bS = h
	bT = g
	bU = i
	bV = gD
	goto v
cR:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cX
	}
	kt = m.G17
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gq, ku)
	a = m.M
	if kv == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	gr = Fn6749(m, c9)
	a = m.M
	if gr == 0 {
		goto aT
	}
	L = gr
	goto aW
cS:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto cY
	}
	ky = m.G17
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, gu, kz)
	a = m.M
	if kA == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	gv = Fn6749(m, da)
	a = m.M
	if gv == 0 {
		goto aU
	}
	V = gv
	goto aX
cT:
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gw {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gw + 1
cZ:
	gx = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gx {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gx + 1
c0:
	gy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gy {
		goto a2
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gz
	if gz != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a2:
	W = dc
	ax = db
	gA = 1
	gB = b + 80
	goto cU
cV:
	aC = L
	aD = W
	N = ax
	aE = k
	aF = f
	aG = 244
	aH = g
	aI = i
	aJ = V
	aK = d
	goto b
}
func Fn7957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hh, b, cY, hi, bQ, bR, cZ, bS, c0, hj, hk, c1, hl, c2, hm, c3 int32
	var bT, hn, bq, ho, hp, hq, br, c4, c5, bs, c6, bU, bV, c7, hr, c8 int32
	var hs, c9, x, n, ar, ht, d, as, hu, da, db, dc, hv, hw, hx, bt int32
	var dd, de, df, bW, bX, aO, dg, dh, di, hy, hz, hA, dj, dk, dl, dm int32
	var bY, R, dn, do, hB, hC, bZ, dp, dq, hD, at, b0, o, aP, dr, N int32
	var O, hE, hF, hG, hH, hI, b1, ds, hJ, dt, b2, du, hK, dv, dw, hL int32
	var b3, hM, b4, dx, hN, b5, hO, hP, b6, dy, dz, b7, dA, hQ, bu, dB int32
	var dC, aQ, s, b8, dD, dE, hR, hS, b9, aR, ca, dF, hT, au, dG, dH int32
	var dI, cb, V, hU, cc, hV, hW, dJ, dK, dL, hX, hY, dM, cd, dN, dO int32
	var dP, hZ, h0, dQ, aS, dR, dS, av, h1, h2, aw, dT, dU, h3, h4, dV int32
	var bv, h5, h6, bw, dW, y, h7, h8, dX, ce, dY, cf, dZ, d0, d1, h9 int32
	var cg, t, d2, d3, d4, r, d5, d6, d7, d8, ia, ib, I, d9, ea, ch int32
	var eb, ec, ic, id, ci, ed, cj, ee, ef, eg, eh, ei, ie, ig, ck, ej int32
	var ek, bx, P, ih, cl, ii, ij, el, em, S, ax, ay, en, eo, aT, ep int32
	var eq, er, es, cm, et, eu, ev, f, g, k, ik, il, im, in, ew, io int32
	var ip, l, cn, ex, ey, iq, ir, is, ez, eA, eB, it, eC, iu, eD, iv int32
	var iw, u, ix, W, iy, co, eE, iz, iA, iB, aU, cp, eF, cq, eG, eH int32
	var eI, eJ, aV, eK, cr, cs, ct, iC, iD, cu, eL, iE, iF, cv, eM, iG int32
	var iH, aW, eN, by, aX, eO, eP, iI, eQ, iJ, eR, iK, iL, h, iM, eS int32
	var eT, iN, iO, iP, iQ, eU, iR, eV, cw, iS, eW, eX, iT, iU, iV, eY int32
	var iW, eZ, iX, aY, e0, e1, e2, e3, z, iY, iZ, e4, e5, e6, e7, i0 int32
	var cx, bz, e8, J, cy, T, e9, i1, cz, fa, i2, i3, fb, i4, fc, fd int32
	var cA, fe, ff, fg, fh, i, j, i5, fi, i6, fj, i7, i8, c, fk, i9 int32
	var ja, jb, fl, fm, fn, fo, fp, jc, jd, fq, K, fr, fs, ft, je, jf int32
	var jg, jh, fu, fv, fw, fx, fy, fz, cB, ji, jj, az, fA, fB, fC, jk int32
	var jl, fD, fE, fF, jm, fG, jn, fH, jo, jp, X, jq, jr, e, fI, fJ int32
	var fK, js, bA, jt, ju, jv, fL, jw, fM, fN, jx, jy, jz, jA, fO, fP int32
	var jB, fQ, fR, jC, fS, jD, fT, jE, fU, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, fV, jR, fW, fX, fY, fZ, jS, f0, f1, jT, jU int32
	var f2, jV, f3, f4, jW, jX, jY, q, jZ, cC, bB, f5, aA, f6, f7, p int32
	var f8, f9, j0, j1, ga, cD, gb, gc, A, gd, j2, cE, ge, j3, j4, gf int32
	var gg, bC, gh, j5, j6, gi, gj, aB, j7, gk, j8, gl, j9, ka, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, cF, cG, cH, cI, cJ, cK int32
	var gz, gA, aZ, a0, a1, a2, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var aC, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, gL, U, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, gM, gN, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, gO, gP, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, gQ, aj, B int32
	var v, C, D, w, L, E, F, G, H, bD, gR, gS, bE, gT, gU, gV int32
	var gW, gX, cW, bF, bG, bH, bI, bJ, bK, bL, bM, bN, gY, gZ, ak, al int32
	var Q, am, an, ao, ap, aq, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, bO, hc, hd, bP, he, hf, bo, bp int32
	var kb int64
	var kc, kd, ke, kf, hg, cX, kg float64
	_, _, _, _ = hq, hu, hx, jN
	hh = m.G0
	b = hh - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cY = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hi
	kb = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kb
	if l3 == 0 {
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto z
	}
	if bQ == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 14731
	hu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aS
	}
	da = as + 4913
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	if l2 < 1 {
		goto aU
	}
	db = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	if l2 < 1 {
		goto aW
	}
	dc = as + 21592
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	hv = m.G15
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, as+102398, b)
	a = m.M
i:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	df = m.G1
	Fn7741(m, df+14702, 58, df+1683)
	a = m.M
	bo = 0
	bp = b
j:
	m.G0 = bp + 112
	return bo
k:
	if am == 0 {
		goto B
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g0 {
		goto B
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g1
	if g1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if ak == 0 {
		goto C
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g2 {
		goto C
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g3
	if g3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
C:
	if an == 0 {
		goto D
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g4 {
		goto D
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g5
	if g5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	if ap == 0 {
		goto E
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g6 {
		goto E
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g7
	if g7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if ao == 0 {
		goto F
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto F
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
F:
	if aq == 0 {
		goto G
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto G
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if bO == 0 {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		goto H
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hd
	if hd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
H:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if bP == 0 {
		bo = al
		bp = Q
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < he {
		bo = al
		bp = Q
		goto j
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hf
	if hf != 0 {
		bo = al
		bp = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bo = al
	bp = Q
	goto j
ad:
	gY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gY {
		ak = bF
		al = bG
		Q = bH
		am = bI
		an = bK
		ao = bL
		ap = bM
		aq = bN
		goto k
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gZ
	if gZ != 0 {
		ak = bF
		al = bG
		Q = bH
		am = bI
		an = bK
		ao = bL
		ap = bM
		aq = bN
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	ak = bF
	al = bG
	Q = bH
	am = bI
	an = bK
	ao = bL
	ap = bM
	aq = bN
	goto k
b:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if bD == 0 {
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gR {
		goto I
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS
	if gS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	bE = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if bE == 0 {
		goto J
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gT {
		goto J
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gU
	if gU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
J:
	if w == 0 {
		goto K
	}
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto K
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	gX = m.G1
	Fn7741(m, gX+14702, L, gX+1683)
	a = m.M
	cW = 0
	if D == cW {
		ak = B
		al = cW
		Q = v
		am = C
		an = E
		ao = F
		ap = G
		aq = H
		goto k
	}
	bF = B
	bG = cW
	bH = v
	bI = C
	bJ = D
	bK = E
	bL = F
	bM = G
	bN = H
	goto ad
ae:
	aj = 0
	B = aj
	v = b
	C = aj
	D = aj
	w = ar
	L = gQ
	E = aj
	F = aj
	G = aj
	H = aj
	goto b
d:
	B = be
	v = bg
	C = bh
	D = bf
	w = bi
	L = bj
	E = bk
	F = bl
	G = bm
	H = bn
	goto b
l:
	gO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gO {
		be = aD
		bf = aE
		bg = aF
		bh = aH
		bi = aI
		bj = aJ
		bk = aK
		bl = aL
		bm = aM
		bn = aN
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gP
	if gP != 0 {
		be = aD
		bf = aE
		bg = aF
		bh = aH
		bi = aI
		bj = aJ
		bk = aK
		bl = aL
		bm = aM
		bn = aN
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	be = aD
	bf = aE
	bg = aF
	bh = aH
	bi = aI
	bj = aJ
	bk = aK
	bl = aL
	bm = aM
	bn = aN
	goto d
m:
	if a5 == 0 {
		B = a3
		v = a4
		C = a6
		D = a7
		w = a8
		L = a9
		E = ba
		F = bb
		G = bc
		H = bd
		goto b
	}
	aD = a3
	aE = a7
	aF = a4
	aG = a5
	aH = a6
	aI = a8
	aJ = a9
	aK = ba
	aL = bb
	aM = bc
	aN = bd
	goto l
e:
	gM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gM {
		a3 = Y
		a4 = b
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ad
		a9 = ae
		ba = af
		bb = ag
		bc = ah
		bd = ai
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gN
	if gN != 0 {
		a3 = Y
		a4 = b
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ad
		a9 = ae
		ba = af
		bb = ag
		bc = ah
		bd = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	a3 = Y
	a4 = b
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
	goto m
af:
	U = 0
	Y = U
	Z = d
	aa = U
	ab = U
	ac = gL
	ad = U
	ae = 64
	af = U
	ag = U
	ah = U
	ai = U
	goto e
ag:
	if cM == 0 {
		a3 = cL
		a4 = b
		a5 = cN
		a6 = cO
		a7 = cP
		a8 = cQ
		a9 = cR
		ba = cS
		bb = cT
		bc = cU
		bd = cV
		goto m
	}
	Y = cL
	Z = cM
	aa = cN
	ab = cO
	ac = cP
	ad = cQ
	ae = cR
	af = cS
	ag = cT
	ah = cU
	ai = cV
	goto e
n:
	aC = 0
	cL = aC
	cM = d
	cN = o
	cO = aC
	cP = aC
	cQ = ep
	cR = 64
	cS = aC
	cT = aC
	cU = aC
	cV = eq
	goto ag
ah:
	cL = gB
	cM = gC
	cN = gD
	cO = gE
	cP = d
	cQ = gF
	cR = gG
	cS = gH
	cT = gI
	cU = gJ
	cV = gK
	goto ag
o:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[333])))
	im = m.Env.PyObject_GetOptionalAttr(m, n, il, b+72)
	a = m.M
	if im != 0 {
		goto aY
	}
	in = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < ew {
		goto aZ
	}
	io = m.G5
	*(*int32)(unsafe.Add(a, uint32(io))) = ew + 1
aZ:
	ip = m.G5
	i = 0
	j = ip
c:
	i5 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[334])))
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fj == 0 {
		goto a0
	}
	i7 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, n, fi)
	a = m.M
	c = i7
a1:
	if c != 0 {
		goto a2
	}
	B = f
	v = b
	C = g
	D = d
	w = ar
	L = 78
	E = k
	F = i
	G = j
	H = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(cm))) = et + 1
	f = cm
	g = eu
	k = ev
	goto o
a3:
	if d != 0 {
		goto a4
	}
	gQ = 64
	goto ae
a5:
	bW = m.G23
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		f = bW
		g = bW
		k = 0
		goto o
	}
	aO = m.G23
	dg = bX + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dg
	dh = 0
	if bX != 1073741823 {
		cm = aO
		et = dg
		eu = aO
		ev = dh
		goto ai
	}
	f = aO
	g = aO
	k = dh
	goto o
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	ht = m.G5
	d = m.Env.PyList_New(m, ar)
	a = m.M
	if x != ht {
		goto a3
	}
	if d != 0 {
		goto a5
	}
	gQ = 60
	goto ae
aa:
	switch l2 + -1 {
	case 0:
		bU = 0
		goto aj
	case 1:
		goto a6
	default:
		goto aR
	}
z:
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if br == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto i
ab:
	hj = m.G1
	hk = Fn7951(m, l3, l1+l2<<2, b+72, b+88, l2, bQ, hj+14731)
	a = m.M
	if hk < 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c1 != 0 {
		bT = c1
		goto a7
	}
	hl = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < c2 {
		goto a8
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = c2 + 1
a8:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c3
	bT = c3
a7:
	if l2 != 0 {
		x = bT
		goto p
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hn != 0 {
		x = bT
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 14731
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 102944
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bq+102398, b+48)
	a = m.M
	goto z
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	goto ab
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cZ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	goto ac
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if bU != 0 {
		x = bU
		goto p
	}
	hr = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < c8 {
		goto bc
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = c8 + 1
bc:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	x = c9
	goto p
a6:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c6 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c6 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	bU = bs
	goto aj
aS:
	da = as + 5666
	goto aT
aU:
	db = 1
	goto aV
aW:
	dc = as + 102944
	goto aX
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hy = m.G33
	hz = m.G9
	hA = m.G1
	dj = base.B2i32(di != hz) & base.B2i32(di != hy)
	if dj != 0 {
		goto be
	}
	dk = m.Env.PyDict_Size(m, x)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		o = x
		aP = dk
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dl + 1
	o = x
	aP = dk
q:
	dr = 0
	N = dr
	O = dr
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if dj != 0 {
		goto bf
	}
	hE = m.Env.PyDict_Size(m, o)
	a = m.M
	if aP == hE {
		goto bg
	}
	hF = m.G1
	hG = m.G6
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetString(m, hH, hF+38869)
	a = m.M
	bu = -1
L:
	switch bu + 1 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
al:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d4
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == d4 {
		goto O
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d5 {
		goto O
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d6
	if d6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d7 + 1
bh:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d8
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	I = m.Env.PyObject_VectorcallMethod(m, ib, b+72, int32(-2147483647), d8)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto am
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	ch = 0
	if I == ch {
		S = t
		ax = r
		ay = ch
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eb + 1
bi:
	ec = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ci = m.Env.PyObject_VectorcallMethod(m, id, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if ed < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
P:
	if ci == 0 {
		S = t
		ax = r
		ay = ch
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eh + 1
bk:
	ei = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ck = m.Env.PyObject_VectorcallMethod(m, ig, b+72, int32(-2147483646), int32(0))
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	if ck == bx {
		S = t
		ax = r
		ay = bx
		goto f
	}
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P != 0 {
		goto bl
	}
	S = t
	ax = r
	ay = ck
f:
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < en {
		goto ao
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	if eo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	aT = ax
	ep = ay
bm:
	eq = 0
	if aT == eq {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto n
be:
	dm = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[338])))
	if dm == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	bY = 0
	R = m.Env.PyObject_VectorcallMethod(m, dm, b+72, int32(-2147483647), bY)
	a = m.M
	if R != 0 {
		goto bo
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	gL = dn
	goto af
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	b0 = 0
	if at == b0 {
		gL = b0
		goto af
	}
	o = at
	aP = b0
	goto q
bn:
	hD = m.Env.PyObject_GetIter(m, x)
	a = m.M
	at = hD
	goto s
bo:
	do = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hB = m.G29
	if do == hB {
		o = R
		aP = bY
		goto q
	}
	hC = m.G12
	if do == hC {
		o = R
		aP = bY
		goto q
	}
	bZ = m.Env.PyObject_GetIter(m, R)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		at = bZ
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		at = bZ
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	at = bZ
	goto s
bp:
	S = t
	ax = r
	ay = bx
	goto f
r:
	cg = 0
	if N == cg {
		aT = O
		ep = cg
		goto bm
	}
	S = N
	ax = O
	ay = cg
	goto f
t:
	h7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+87)))
	if h8&4 == 0 {
		goto bq
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dX != 2 {
		goto br
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dY + 1
bs:
	cf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dZ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dZ + 1
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	goto al
M:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	Fn7703(m, N)
	a = m.M
	Fn7703(m, O)
	a = m.M
	aQ = 0
	s = m.Env.PyList_New(m, aQ)
	a = m.M
	if s == aQ {
		dR = aQ
		dS = aQ
		goto ar
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		dE = b8
		goto bu
	}
	dD = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	dE = dD
bu:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= hR {
		goto bv
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dM = 0
	cd = dE
	dN = hS
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dN
	if 1073741823 < cd {
		goto as
	}
	dO = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	Fn7703(m, dM)
	a = m.M
	dP = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[339])))
	dQ = m.Env.PySequence_Contains(m, s, h0)
	a = m.M
	if dP <= dQ {
		goto bx
	}
	aS = 0
	B = aS
	v = b
	C = aS
	D = d
	w = aS
	L = 66
	E = s
	F = aS
	G = aS
	H = dP
	goto b
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hL = m.G29
	if dw != hL {
		goto by
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hM <= b3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(o+16+b3<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dx < 1073741824 {
		dz = dx
		b7 = b4
		goto at
	}
	y = b4
	goto t
bg:
	hI = m.Env.PyDict_Next(m, o, b+104, b+72, b+108)
	a = m.M
	if hI == 0 {
		bu = 0
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ds = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ds {
		dt = b1
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ds + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dt = hJ
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dt
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < du {
		dv = b2
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = du + 1
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dv = hK
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dv
	bu = 1
	goto L
bB:
	dA = m.Env.PyIter_Next(m, o)
	a = m.M
	if dA != 0 {
		y = dA
		goto t
	}
	hQ = Fn7958(m)
	a = m.M
	bu = hQ
	goto L
at:
	*(*int32)(unsafe.Add(a, uint32(b7))) = dz + 1
	y = b7
	goto t
by:
	hN = m.G12
	if dw != hN {
		goto bB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hO <= b5 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5 + 1
	hP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(hP+b5<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= dy {
		y = b6
		goto t
	}
	dz = dy
	b7 = b6
	goto at
bx:
	h1 = m.G23
	h2 = m.G24
	if dQ != 0 {
		goto bC
	}
	aw = h1
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT + 1
bE:
	dU = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[340])))
	dV = m.Env.PySequence_Contains(m, s, h4)
	a = m.M
	if dU <= dV {
		goto bF
	}
	bv = 0
	B = bv
	v = b
	C = aw
	D = d
	w = bv
	L = 67
	E = s
	F = bv
	G = bv
	H = dU
	goto b
ar:
	Fn7703(m, dR)
	a = m.M
	av = 0
	gB = av
	gC = s
	gD = dS
	gE = av
	gF = av
	gG = 65
	gH = av
	gI = av
	gJ = av
	gK = aQ
	goto ah
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	dR = au
	dS = d
	goto ar
bv:
	b9 = 0
	aR = b9
	ca = b9
	dF = b9
bG:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(hT+ca)))
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dG + 1
bH:
	if aR == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Q:
	cb = 0
	V = Fn7959(m, au, cb, cb)
	a = m.M
	if V == cb {
		goto au
	}
	hU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if hU <= cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cc + 1
	hV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(hV+cc<<2))) = V
bJ:
	dL = dF + 1
	hX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dL < hX {
		aR = au
		ca = ca + 4
		dF = dL
		goto bG
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	dM = au
	cd = hY
	dN = 0
	goto bw
bI:
	hW = m.Env.PyList_Append(m, s, V)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dJ {
		goto av
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dK
	if dK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	if hW != 0 {
		goto au
	}
	goto bJ
bC:
	aw = h2
	goto bD
bF:
	h5 = m.G23
	h6 = m.G24
	if dV != 0 {
		goto bK
	}
	bw = h5
bL:
	dW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dW {
		f = bw
		g = aw
		k = s
		goto o
	}
	cm = bw
	et = dW
	eu = aw
	ev = s
	goto ai
bK:
	bw = h6
	goto bL
bq:
	h9 = Fn7961(m, y, b+100, b+96)
	a = m.M
	if h9 == 0 {
		goto al
	}
	goto r
br:
	if dX < 0 {
		goto r
	}
	Fn7960(m, y)
	a = m.M
	goto r
bj:
	cj = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ef = cj
bN:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto P
bM:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee
	goto bN
bl:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(ih <= cl) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl + 1
		ii = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(ii+cl<<2))) = P
		N = t
		O = r
		goto ak
	}
	ij = m.Env.PyList_Append(m, d, P)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aw:
	if ij == 0 {
		N = t
		O = r
		goto ak
	}
	goto bp
g:
	B = f
	v = b
	C = g
	D = d
	w = 0
	L = aZ
	E = k
	F = a0
	G = a1
	H = a2
	goto b
ax:
	gA = 0
	aZ = 73
	a0 = gA
	a1 = l
	a2 = gA
	goto g
R:
	gz = 0
	Y = f
	Z = cH
	aa = gz
	ab = g
	ac = d
	ad = cI
	ae = cJ
	af = k
	ag = cK
	ah = l
	ai = gz
	goto e
S:
	cH = cF
	cI = 0
	cJ = 73
	cK = cG
	goto R
ay:
	aZ = 75
	a0 = 0
	a1 = l
	a2 = e2
	goto g
aY:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		cn = 0
		B = f
		v = b
		C = g
		D = d
		w = ar
		L = 69
		E = k
		F = cn
		G = cn
		H = cn
		goto b
	}
	ex = 0
	ey = m.G5
	if l == ey {
		i = ex
		j = ey
		goto c
	}
	iq = m.G23
	if g == iq {
		goto bO
	}
	ir = m.G24
	if g != ir {
		goto bP
	}
bO:
	is = m.G23
	eB = base.B2i32(g == is)
bQ:
	if eB == 0 {
		i = ex
		j = l
		goto c
	}
	it = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[341])))
	iu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if eD == 0 {
		goto bR
	}
	iv = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, n, eC)
	a = m.M
	u = iv
bS:
	if u == 0 {
		goto ax
	}
	ix = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[342])))
	iy = m.G5
	if W == iy {
		goto az
	}
	co = 0
	if u == W {
		aX = co
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iz = m.G22
	if eE != iz {
		goto bT
	}
	iA = Fn7962(m, u, W)
	a = m.M
	cv = iA
bU:
	eM = 0
	if eM <= cv {
		aX = cv
		goto h
	}
	cF = u
	cG = eM
	goto S
bP:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez <= eA {
		eB = eA
		goto bQ
	}
	aZ = 72
	a0 = 0
	a1 = l
	a2 = ez
	goto g
bR:
	iw = m.Env.PyObject_GetAttr(m, n, eC)
	a = m.M
	u = iw
	goto bS
h:
	eO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eO {
		goto aA
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eP
	if eP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	if aX == 0 {
		goto bV
	}
	i = 0
	j = l
	goto c
u:
	aX = int32(uint32(by) >> 31)
	goto h
T:
	if aW == 0 {
		aX = co
		goto h
	}
	if aU&2 != 0 {
		goto bW
	}
	eN = aW
bX:
	by = eN
	goto u
bY:
	iG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aW = iG - iH
	goto T
az:
	iE = m.Env.PyObject_RichCompare(m, u, W, int32(0))
	a = m.M
	iF = Fn7963(m, iE)
	a = m.M
	cv = iF
	goto bU
bT:
	iB = m.G25
	if eE != iB {
		goto az
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aU != cp {
		goto bZ
	}
	aV = int32(uint32(aU) >> 3)
b0:
	if aV == 0 {
		aX = co
		goto h
	}
	if aV == 1 {
		goto bY
	}
	eK = aV<<2 + 8
	cr = aV
	cs = u + eK
	ct = W + eK
b1:
	iC = *(*int32)(unsafe.Add(a, uint32(cs)))
	iD = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = iC - iD
	if uint32(cr) < 2 {
		aW = cu
		goto T
	}
	eL = -4
	if cu == 0 {
		cr = cr + -1
		cs = cs + eL
		ct = ct + eL
		goto b1
	}
	aW = cu
	goto T
bZ:
	eF = 3
	cq = aU & eF
	eG = cp & eF
	if !(uint32(cq) <= uint32(eG)) {
		by = -1
		goto u
	}
	if !(uint32(eG) <= uint32(cq)) {
		by = 1
		goto u
	}
	eH = 3
	eI = int32(uint32(aU) >> (uint(eH) % 32))
	eJ = (eI - int32(uint32(cp)>>(uint(eH)%32))) * (1 - cq)
	if eJ != 0 {
		by = eJ
		goto u
	}
	aV = eI
	goto b0
bW:
	eN = 0 - aW
	goto bX
bV:
	iI = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[341])))
	iJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eR == 0 {
		goto b2
	}
	iK = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, n, eQ)
	a = m.M
	h = iK
b3:
	if h == 0 {
		goto ax
	}
	iM = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[343])))
	if h == eS {
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iN = m.G25
	if eT != iN {
		goto b4
	}
	iO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iO&-6 != 8 {
		goto b5
	}
	iP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = base.B2i32(iP == 204)
aC:
	if cw != 0 {
		goto aB
	}
b5:
	iS = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[344])))
	if h != eW {
		goto b6
	}
	aY = 1
v:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto aD
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	if aY == 0 {
		goto b7
	}
	i = 0
	j = l
	goto c
b2:
	iL = m.Env.PyObject_GetAttr(m, n, eQ)
	a = m.M
	h = iL
	goto b3
aE:
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	i = fh
	j = l
	goto c
aB:
	cA = 0
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		i = cA
		j = l
		goto c
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		i = cA
		j = l
		goto c
	}
	fg = h
	fh = cA
	goto aE
b4:
	iQ = m.G22
	if eT == iQ {
		kc = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cw = base.F64_eq(kc, float64(204))
		goto aC
	}
	eU = 0
	iR = m.Env.PyObject_RichCompare(m, h, eS, int32(2))
	a = m.M
	eV = Fn7963(m, iR)
	a = m.M
	if eV < eU {
		cF = h
		cG = eU
		goto S
	}
	cw = eV
	goto aC
b6:
	eX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iT = m.G25
	if eX != iT {
		goto b8
	}
	iU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iU&-6 != 8 {
		aY = 0
		goto v
	}
	iX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = base.B2i32(iX == 304)
	goto v
b8:
	iV = m.G22
	if eX == iV {
		kd = *(*float64)(unsafe.Add(a, uint32(h)+8))
		aY = base.F64_eq(kd, float64(304))
		goto v
	}
	eY = 0
	iW = m.Env.PyObject_RichCompare(m, h, eW, int32(2))
	a = m.M
	eZ = Fn7963(m, iW)
	a = m.M
	if eZ < eY {
		cF = h
		cG = eY
		goto S
	}
	aY = eZ
	goto v
b7:
	e2 = 0
	e3 = m.Env.PyObject_Size(m, l)
	a = m.M
	if e3 == -1 {
		goto ay
	}
	z = m.Env.PyLong_FromSsize_t(m, e3)
	a = m.M
	if z == 0 {
		goto ay
	}
	iY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iZ = m.G11
	if iY != iZ {
		goto b9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if e4 <= 1073741823 {
		goto ca
	}
	J = z
U:
	cy = m.Env.PyUnicode_AsLatin1String(m, J)
	a = m.M
	if cy != 0 {
		goto cb
	}
	aZ = 76
	a0 = J
	a1 = l
	a2 = e2
	goto g
aF:
	if 1073741823 < cx {
		J = bz
		goto U
	}
	e8 = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		J = bz
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	J = bz
	goto U
b9:
	e6 = m.Env.PyObject_Str(m, z)
	a = m.M
	if e6 != 0 {
		goto cc
	}
	e7 = 0
	cH = z
	cI = e7
	cJ = 75
	cK = e7
	goto R
ca:
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	cx = e5
	bz = z
	goto aF
cc:
	i0 = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = i0
	bz = e6
	goto aF
cb:
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T == 0 {
		e9 = 0
		aD = f
		aE = d
		aF = b
		aG = cy
		aH = g
		aI = e9
		aJ = 76
		aK = k
		aL = J
		aM = l
		aN = e9
		goto l
	}
	i1 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[339])))
	fa = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fa {
		fb = cz
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fa + 1
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[339])))
	fb = i3
cd:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = cy
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = fb
	i4 = Fn7964(m, d, T)
	a = m.M
	if i4 == -1 {
		cH = T
		cI = 0
		cJ = 76
		cK = J
		goto R
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		i = J
		j = l
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fd
	if fd == 0 {
		fg = T
		fh = J
		goto aE
	}
	i = J
	j = l
	goto c
a0:
	i8 = m.Env.PyObject_GetAttr(m, n, fi)
	a = m.M
	c = i8
	goto a1
a2:
	fk = m.G5
	if c == fk {
		aB = fk
		goto w
	}
	i9 = m.G23
	if f == i9 {
		goto ce
	}
	ja = m.G24
	if f != ja {
		goto cf
	}
ce:
	jb = m.G23
	fn = base.B2i32(f == jb)
cg:
	if fn != 0 {
		goto ch
	}
	aB = c
w:
	j7 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[345])))
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if gl == 0 {
		goto ci
	}
	j9 = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, n, gk, d)
	a = m.M
	gm = j9
cj:
	gn = 0
	if gn <= gm {
		goto ck
	}
	gt = gn
	gu = 84
	gv = aB
cl:
	B = f
	v = b
	C = g
	D = d
	w = gt
	L = gu
	E = k
	F = i
	G = j
	H = gv
	goto b
aG:
	Y = f
	Z = gw
	aa = 0
	ab = g
	ac = d
	ad = gx
	ae = gy
	af = k
	ag = i
	ah = j
	ai = c
	goto e
V:
	aD = f
	aE = d
	aF = b
	aG = e
	aH = g
	aI = 0
	aJ = 81
	aK = k
	aL = i
	aM = j
	aN = c
	goto l
cf:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fl <= fm {
		fn = fm
		goto cg
	}
	B = f
	v = b
	C = g
	D = d
	w = fl
	L = 79
	E = k
	F = i
	G = j
	H = c
	goto b
ch:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fo + 1
cm:
	fp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	fq = 0
	K = m.Env.PyObject_VectorcallMethod(m, jd, b+72, int32(-2147483646), fq)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ft = 80
	if K == 0 {
		be = f
		bf = d
		bg = b
		bh = g
		bi = fq
		bj = ft
		bk = k
		bl = i
		bm = j
		bn = c
		goto d
	}
	je = m.G23
	if K == je {
		goto aI
	}
	jf = m.G24
	if K == jf {
		goto aI
	}
	jg = m.G5
	if K != jg {
		goto cn
	}
aI:
	jh = m.G23
	fw = base.B2i32(K == jh)
co:
	fx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fx {
		goto aJ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fy
	if fy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	if fw != 0 {
		goto cp
	}
	p = c
x:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f8 + 1
cq:
	f9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	ga = 0
	cD = m.Env.PyObject_VectorcallMethod(m, j1, b+72, int32(-2147483646), ga)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto aK
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	if cD != 0 {
		goto cr
	}
	gt = ga
	gu = 82
	gv = p
	goto cl
cn:
	fu = 0
	fv = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fu <= fv {
		fw = fv
		goto co
	}
	gB = f
	gC = K
	gD = fu
	gE = g
	gF = 0
	gG = 80
	gH = k
	gI = i
	gJ = j
	gK = c
	goto ah
cp:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
cs:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	az = m.Env.PyObject_VectorcallMethod(m, jj, b+72, int32(-2147483647), cB)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if az == 0 {
		be = f
		bf = d
		bg = b
		bh = g
		bi = cB
		bj = ft
		bk = k
		bl = i
		bm = j
		bn = c
		goto d
	}
	fC = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[348])))
	fD = m.Env.PySequence_Contains(m, az, jl)
	a = m.M
	if !(fC <= fD) {
		gw = az
		gx = fC
		gy = 80
		goto aG
	}
	fE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fE {
		goto aM
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fF
	if fF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aM:
	if fD != 0 {
		p = c
		goto x
	}
	jm = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[349])))
	jn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if fH == 0 {
		goto ct
	}
	jo = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, n, fG)
	a = m.M
	X = jo
cu:
	if X != 0 {
		goto cv
	}
	aZ = 81
	a0 = i
	a1 = j
	a2 = c
	goto g
ct:
	jp = m.Env.PyObject_GetAttr(m, n, fG)
	a = m.M
	X = jp
	goto cu
cv:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[350])))
	e = m.Env.PyNumber_Add(m, jr, X)
	a = m.M
	if e == 0 {
		gw = X
		gx = 0
		gy = 81
		goto aG
	}
	fI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = m.G22
	if fK != js {
		goto cw
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jt = m.G22
	if bA != jt {
		goto cx
	}
	ke = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kf = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ju = m.Env.PyFloat_FromDouble(m, base.F64_add(ke, kf))
	a = m.M
	q = ju
a:
	if q == 0 {
		goto V
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = jZ
	bB = q
cy:
	if 1073741823 < cC {
		aA = bB
		goto W
	}
	f5 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f5
	if f5 != 0 {
		aA = bB
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aA = bB
W:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		p = aA
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		p = aA
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = aA
	goto x
cw:
	jO = m.G25
	if fK != jO {
		goto cz
	}
	jP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jQ = m.G25
	if jP != jQ {
		goto X
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fV) {
		goto cA
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fW = jR * (1 - fV&3)
	if fW != 0 {
		goto cB
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	if fX <= 1073741823 {
		goto cC
	}
	aA = e
	goto W
cx:
	jv = m.G25
	if bA != jv {
		goto cD
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(fL) {
		goto cE
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fM = jw * (1 - fL&3)
	if fM != 0 {
		goto cF
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		q = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
	q = c
	goto a
cD:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if jz&1 == 0 {
		goto Y
	}
	jA = m.G22
	fO = *(*int32)(unsafe.Add(a, uint32(jA)+48))
	if fO == 0 {
		goto Y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if fP == 0 {
		goto Y
	}
	jB = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = jB
	goto a
Z:
	kg = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jy = m.Env.PyFloat_FromDouble(m, base.F64_add(cX, kg))
	a = m.M
	q = jy
	goto a
cF:
	cX = base.F64_convert_i32_s(fM)
	goto Z
cE:
	hg = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(hg, float64(-1)) != 0 {
		cX = hg
		goto Z
	}
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		cX = float64(-1)
		goto Z
	}
	goto V
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if fQ == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if fR == 0 {
		goto y
	}
	jC = m.G42
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if jC != fS {
		q = fS
		goto a
	}
	jD = m.G42
	fT = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < fT {
		goto y
	}
	jE = m.G42
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = fU
	if fU != 0 {
		goto y
	}
	jF = m.G42
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 15659
	jG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jH
	jK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 72
	jL = m.G15
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, jK+102789, b+32)
	a = m.M
	goto V
cz:
	jY = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	q = jY
	goto a
X:
	jX = Fn7965(m, c, e, 1)
	a = m.M
	q = jX
	goto a
aO:
	jV = m.G25
	f3 = *(*int32)(unsafe.Add(a, uint32(jV)+48))
	if f3 == 0 {
		goto X
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if f4 == 0 {
		goto X
	}
	jW = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = jW
	goto a
cA:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if jU&1 == 0 {
		goto aO
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		q = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f2 + 1
	q = c
	goto a
cB:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(fZ) {
		goto aO
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f0 = jS * (1 - fZ&3)
	if f0 != 0 {
		goto cG
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		q = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
	q = c
	goto a
cC:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fY
	cC = fY
	bB = e
	goto cy
cG:
	jT = m.Env.PyLong_FromSsize_t(m, f0+fW)
	a = m.M
	q = jT
	goto a
cr:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		gd = 0
		Y = f
		Z = cD
		aa = gd
		ab = g
		ac = d
		ad = gd
		ae = 82
		af = k
		ag = i
		ah = j
		ai = p
		goto e
	}
	j2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[340])))
	ge = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ge {
		gf = cE
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ge + 1
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[340])))
	gf = j4
cH:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gg <= bC {
		goto aP
	}
	if bC <= gg>>1 {
		goto aP
	}
	gh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gh {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gh + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(j5+bC<<2))) = A
cJ:
	gi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gi {
		aB = p
		goto w
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gj
	if gj != 0 {
		aB = p
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aB = p
	goto w
aP:
	j6 = m.Env.PyList_Append(m, d, A)
	a = m.M
	if j6 != -1 {
		goto cJ
	}
	aD = f
	aE = d
	aF = b
	aG = A
	aH = g
	aI = 0
	aJ = 82
	aK = k
	aL = i
	aM = j
	aN = p
	goto l
ci:
	ka = m.Env.PyObject_SetAttr(m, n, gk, d)
	a = m.M
	gm = ka
	goto cj
ck:
	gp = m.G5
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		gs = gp
		goto cK
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = gq + 1
	gs = gr
cK:
	bF = f
	bG = gs
	bH = b
	bI = g
	bJ = d
	bK = k
	bL = i
	bM = j
	bN = aB
	goto ad
}
func Fn11422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, gO, b, gP, bA, bB, cg, gQ, gR, V, a8, gS, gT, gU, a9, ch int32
	var l, bC, G, gV, bD, W, gW, ci, bE, ba, gX, gY, gZ, cj, ck, cl int32
	var bF, cm, g0, H, n, f, cn, g1, bG, g2, aw, co, cp, g3, g4, g5 int32
	var cq, w, g6, g7, bH, bI, cr, cs, ct, cu, cv, ax, ai, cw, c, cx int32
	var cy, cz, cA, g8, g9, ha, hb, cB, cC, cD, cE, hc, bJ, hd, ay, cF int32
	var cG, he, hf, hg, cH, x, cI, cJ, cK, cL, hh, hi, hj, hk, r, cM int32
	var cN, hl, cO, cP, hm, hn, ho, cQ, hp, cR, bb, cS, cT, cU, hq, bK int32
	var hr, az, cV, cW, hs, ht, hu, cX, y, cY, cZ, c0, c1, hv, hw, hx int32
	var hy, s, c2, c3, hz, c4, c5, hA, hB, hC, c6, hD, c7, bc, c8, c9 int32
	var da, hE, bL, hF, aA, db, dc, hG, hH, hI, dd, z, de, df, dg, dh int32
	var hJ, hK, hL, hM, t, di, dj, hN, dk, dl, hO, hP, hQ, dm, hR, dn int32
	var bd, do, dp, be, hS, dq, dr, hT, bM, hU, aB, ds, dt, hV, hW, hX int32
	var du, A, dv, dw, dx, dy, hY, hZ, h0, h1, u, dz, dA, dB, dC, h2 int32
	var bN, h3, aC, dD, dE, h4, h5, h6, dF, B, dG, dH, dI, dJ, h7, h8 int32
	var h9, ia, I, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, ib, bO int32
	var ic, aD, dV, dW, id, ie, ig, dX, C, ih, ii, bP, bQ, dY, dZ, d0 int32
	var d1, aE, aj, d2, d3, aF, d4, d5, d6, d7, d8, bR, ij, ik, aG, d9 int32
	var ea, il, im, bf, eb, ec, ed, ee, ef, eg, eh, ei, in, bS, io, aH int32
	var ej, ek, ip, iq, ir, el, D, em, en, eo, ep, is, it, iu, iv, e int32
	var bg, bh, eq, er, es, iw, bT, ix, aI, et, eu, iy, iz, iA, ev, d int32
	var aJ, iB, ew, iC, iD, iE, iF, ex, ey, iG, aK, bU, ez, bV, eA, eB int32
	var eC, eD, aL, eE, bW, bX, bY, iH, iI, bZ, eF, iJ, iK, iL, iM, iN int32
	var eG, iO, iP, eH, iQ, iR, iS, iT, iU, eI, iV, iW, iX, iY, E, iZ int32
	var i0, i1, i2, i3, bi, eJ, eK, ak, eL, i4, i5, aM, eM, bj, q, eN int32
	var eO, eP, eQ, eR, eS, i6, b0, i7, aN, eT, eU, i8, i9, ja, eV, al int32
	var jb, jc, o, eW, eX, eY, eZ, b1, e0, e1, X, jd, je, am, e2, e3 int32
	var e4, e5, e6, e7, jf, jg, J, jh, e8, ji, e9, jj, jk, v, fa, fb int32
	var jl, jm, aO, fc, jn, jo, b2, b3, fd, fe, ff, fg, b4, aP, fh, fi int32
	var F, fj, fk, fl, fm, jp, jq, an, Y, fn, fo, fp, fq, jr, js, ao int32
	var fr, fs, ft, fu, fv, jt, fw, bk, aQ, bl, bm, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, b5, b6, fG, fH, fI, fJ, fK, ju, bn, bo, fL, bp int32
	var fM, fN, fO, fP, jv, fQ, jw, fR, jx, jy, b7, b8, b9, fS, fT, ap int32
	var aq, ar, as, fU, aR, at, aS, aT, aU, aV, fV, fW, Z, aa, ab, ac int32
	var ad, fX, fY, aW, aX, aY, aZ, K, L, N, O, fZ, f0, f1, f2, au int32
	var av, f3, f4, f5, f6, f7, f8, ca, h, i, j, k, g, p, a0, jz int32
	var ae, P, jA, f9, jB, jC, jD, jE, jF, cb, ga, cc, gb, jG, gc, cd int32
	var gd, jH, jI, ce, jJ, bq, ge, br, gf, gg, gh, bs, gi, gj, gk, gl int32
	var gm, gn, gp, bt, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var Q, R, S, T, gC, gD, gE, a1, a2, a3, a4, a5, bu, bv, bw, bx int32
	var by, gF, gG, af, U, ag, ah, gH, gI, gJ, gK, bz, gL, gM, gN, a6 int32
	var a7 int32
	var jK int64
	var jL, jM, jN, jO, jP float64
	_, _ = gU, gZ
	cf = 0
	gO = m.G0
	b = gO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	gP = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jK
	if l3 == cf {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto c
	}
	if bA == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 58290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + 102944
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ba+102398, b)
	a = m.M
c:
	gN = m.G1
	Fn11252(m, gN+58282, 235, gN+2891)
	a = m.M
	a6 = 0
	a7 = b
k:
	m.G0 = a7 + 80
	return a6
T:
	cn = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[352])))
	bG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[353])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bG, g2)
	a = m.M
	if aw == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		w = aw
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
	w = aw
U:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g7 = m.G28
	if g6 == g7 {
		goto bk
	}
	cv = -2147483647
	ax = w
	ai = 0
	cw = bC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c = Fn11261(m, ax, cw, cv)
	a = m.M
	if ai == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	if c == 0 {
		goto r
	}
	g8 = m.G23
	if c == g8 {
		goto W
	}
	g9 = m.G24
	if c == g9 {
		goto W
	}
	ha = m.G5
	if c != ha {
		goto bm
	}
W:
	hb = m.G23
	cD = base.B2i32(c == hb)
bn:
	if cD == 0 {
		goto s
	}
	cE = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[352])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[354])))
	hd = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bJ, hd)
	a = m.M
	if ay == 0 {
		goto bo
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cF {
		x = ay
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cF + 1
	x = ay
X:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	if cK == 0 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto Y
	}
	hh = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	r = hh
Z:
	if r == 0 {
		fS = x
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	hl = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[355])))
	if r != cO {
		goto bp
	}
	bb = 1
t:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto ac
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if bb == 0 {
		goto u
	}
	cU = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[352])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[356])))
	hr = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bK, hr)
	a = m.M
	if az == 0 {
		goto bq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		y = az
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cV + 1
	y = az
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	if c0 == 0 {
		goto ae
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto ae
	}
	hv = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	s = hv
af:
	if s != 0 {
		goto br
	}
	b8 = y
	b9 = 0
ag:
	K = b8
	L = b9
	N = 0
	O = 239
h:
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fZ {
		h = c
		i = b
		j = L
		k = N
		g = f
		p = O
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f0
	if f0 != 0 {
		h = c
		i = b
		j = L
		k = N
		g = f
		p = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = c
	i = b
	j = L
	k = N
	g = f
	p = O
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	jz = m.G55
	if a0 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jz)))
	if ae != P {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = 0
	br = a0
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		goto v
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	gh = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = H
	if bs == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gi {
		goto w
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gj
	if gj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	gk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gk {
		goto x
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gl
	if gl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if g == 0 {
		Q = h
		R = i
		S = j
		T = k
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		Q = h
		R = i
		S = j
		T = k
		goto d
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn == 0 {
		gx = h
		gy = i
		gz = j
		gA = k
		gB = g
		goto ah
	}
	Q = h
	R = i
	S = j
	T = k
d:
	gC = m.G24
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < gD {
		a1 = Q
		a2 = gC
		a3 = R
		a4 = S
		a5 = T
		goto y
	}
	gE = m.G24
	*(*int32)(unsafe.Add(a, uint32(gE))) = gD + 1
	a1 = Q
	a2 = gE
	a3 = R
	a4 = S
	a5 = T
y:
	if a1 == 0 {
		af = a2
		U = a3
		ag = a4
		ah = a5
		goto z
	}
	bu = a1
	bv = a2
	bw = a3
	bx = a4
	by = a5
bu:
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		af = bv
		U = bw
		ag = bx
		ah = by
		goto z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		af = bv
		U = bw
		ag = bx
		ah = by
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	af = bv
	U = bw
	ag = bx
	ah = by
z:
	if ah == 0 {
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gH {
		goto A
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gI
	if gI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if bz == 0 {
		a6 = af
		a7 = U
		goto k
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gL {
		a6 = af
		a7 = U
		goto k
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gM
	if gM != 0 {
		a6 = af
		a7 = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a6 = af
	a7 = U
	goto k
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cl + 1
bw:
	bF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cm + 1
bx:
	g0 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	H = W
	n = bF
	f = g0
	goto T
by:
	if V == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
C:
	bC = b + 68
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bD = gV
bz:
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if W == 0 {
		goto bA
	}
	gW = m.G5
	if W != gW {
		goto bv
	}
bA:
	ci = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if ci != 0 {
		bD = ci
		goto bz
	}
	bE = 0
	H = bE
	n = bE
	f = bE
	goto T
R:
	if l2 != 1 {
		goto bi
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ch + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	l = a9
	goto C
S:
	gQ = m.G1
	gR = Fn11405(m, l3, l1+l2<<2, b+64, b+60, l2, bA, gQ+58290)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gR < 0 {
		goto by
	}
	if l2 != 0 {
		l = V
		goto C
	}
	if V != 0 {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 58290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 102944
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a8+102398, b+32)
	a = m.M
	goto c
bh:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cg + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	goto S
ah:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	Q = gx
	R = gy
	S = gz
	T = gA
	goto d
r:
	ca = 0
	h = ca
	i = b
	j = ca
	k = ca
	g = f
	p = 237
	goto a
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bD
	}
	g3 = m.G17
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, cp, g4)
	a = m.M
	if g5 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cq = Fn11271(m, bG)
	a = m.M
	if cq == 0 {
		goto r
	}
	w = cq
	goto U
bk:
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cr + 1
bE:
	cs = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cs {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cs + 1
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cv = 2
	ax = bH
	ai = bI
	cw = b + 64
	goto bl
bm:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cB <= cC {
		cD = cC
		goto bn
	}
	h = c
	i = b
	j = cB
	k = 0
	g = f
	p = 238
	goto a
D:
	if n == 0 {
		goto E
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f3 {
		goto E
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f4
	if f4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		goto F
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if f == 0 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	gx = c
	gy = b
	gz = au
	gA = av
	gB = f
	goto ah
s:
	f2 = 0
	au = f2
	av = f2
	goto D
e:
	f1 = 0
	h = c
	i = b
	j = f1
	k = f1
	g = f
	p = 239
	goto a
bo:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bG
	}
	he = m.G17
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cG, hf)
	a = m.M
	if hg == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cH = Fn11271(m, bJ)
	a = m.M
	if cH == 0 {
		goto e
	}
	x = cH
	goto X
Y:
	if cJ == 0 {
		goto bH
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if hi != 0 {
		hj = Fn11423(m, c, x)
		a = m.M
		r = hj
		goto Z
	}
bH:
	hk = Fn11424(m, c, x)
	a = m.M
	r = hk
	goto Z
m:
	if aW == 0 {
		h = c
		i = b
		j = aX
		k = aY
		g = f
		p = aZ
		goto a
	}
	K = aW
	L = aX
	N = aY
	O = aZ
	goto h
i:
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		aW = Z
		aX = aa
		aY = ab
		aZ = ad
		goto m
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		aW = Z
		aX = aa
		aY = ab
		aZ = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aW = Z
	aX = aa
	aY = ab
	aZ = ad
	goto m
n:
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aj
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	if aU == 0 {
		aW = aR
		aX = aS
		aY = aT
		aZ = aV
		goto m
	}
	Z = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	goto i
f:
	fU = 0
	aR = ap
	at = aq
	aS = fU
	aT = fU
	aU = ar
	aV = as
	goto n
aa:
	fT = 0
	ap = fT
	aq = fS
	ar = fT
	as = 239
	goto f
bp:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hm = m.G25
	if cP == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(r)+8))
		bb = hn & 1
		goto t
	}
	ho = m.G22
	if cP == ho {
		jL = *(*float64)(unsafe.Add(a, uint32(r)+8))
		bb = base.F64_eq(jL, float64(0))
		goto t
	}
	cQ = 0
	hp = m.Env.PyObject_RichCompare(m, r, cO, int32(2))
	a = m.M
	cR = Fn11425(m, hp)
	a = m.M
	if cR < cQ {
		b8 = r
		b9 = cQ
		goto ag
	}
	bb = cR
	goto t
G:
	fL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = H
	if bp == 0 {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fO {
		goto I
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	if fP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	jv = m.G23
	if f != 0 {
		goto bI
	}
	bu = c
	bv = jv
	bw = b
	bx = bo
	by = bn
	goto bu
ak:
	ju = m.G23
	*(*int32)(unsafe.Add(a, uint32(ju))) = fI + 1
	bn = fK
	bo = fJ
	goto G
u:
	dr = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[352])))
	bM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[357])))
	hU = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bM, hU)
	a = m.M
	if aB == 0 {
		goto bJ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		A = aB
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ds + 1
	A = aB
al:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto am
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto am
	}
	hY = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	u = hY
an:
	if u != 0 {
		goto bK
	}
	dz = 0
	K = A
	L = dz
	N = dz
	O = 241
	goto h
bq:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bL
	}
	hs = m.G17
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cW, ht)
	a = m.M
	if hu == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cX = Fn11271(m, bK)
	a = m.M
	if cX == 0 {
		goto e
	}
	y = cX
	goto ad
ae:
	if cZ == 0 {
		goto bM
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if hw != 0 {
		hx = Fn11423(m, c, y)
		a = m.M
		s = hx
		goto af
	}
bM:
	hy = Fn11424(m, c, y)
	a = m.M
	s = hy
	goto af
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto ao
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	hz = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[355])))
	if s != c4 {
		goto bN
	}
	bc = 1
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto ap
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	if bc == 0 {
		goto u
	}
	da = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[352])))
	bL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[358])))
	hF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bL, hF)
	a = m.M
	if aA == 0 {
		goto bO
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		z = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = db + 1
	z = aA
aq:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if dg == 0 {
		goto ar
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if dh == 0 {
		goto ar
	}
	hJ = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	t = hJ
as:
	if t == 0 {
		fS = z
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	hN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[355])))
	if t != dk {
		goto bP
	}
	bd = 1
K:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto au
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if bd == 0 {
		goto u
	}
	be = 0
	hS = m.G23
	dq = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741824 <= dq {
		bn = be
		bo = be
		goto G
	}
	fI = dq
	fJ = be
	fK = be
	goto ak
bN:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hA = m.G25
	if c5 == hA {
		hB = *(*int32)(unsafe.Add(a, uint32(s)+8))
		bc = hB & 1
		goto J
	}
	hC = m.G22
	if c5 == hC {
		jM = *(*float64)(unsafe.Add(a, uint32(s)+8))
		bc = base.F64_eq(jM, float64(0))
		goto J
	}
	c6 = 0
	hD = m.Env.PyObject_RichCompare(m, s, c4, int32(2))
	a = m.M
	c7 = Fn11425(m, hD)
	a = m.M
	if c6 <= c7 {
		bc = c7
		goto J
	}
	ap = c6
	aq = s
	ar = 0
	as = 239
	goto f
bO:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bQ
	}
	hG = m.G17
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dc, hH)
	a = m.M
	if hI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dd = Fn11271(m, bL)
	a = m.M
	if dd == 0 {
		goto e
	}
	z = dd
	goto aq
ar:
	if df == 0 {
		goto bR
	}
	hK = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if hK != 0 {
		hL = Fn11423(m, c, z)
		a = m.M
		t = hL
		goto as
	}
bR:
	hM = Fn11424(m, c, z)
	a = m.M
	t = hM
	goto as
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hO = m.G25
	if dl == hO {
		hP = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bd = hP & 1
		goto K
	}
	hQ = m.G22
	if dl == hQ {
		jN = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bd = base.F64_eq(jN, float64(0))
		goto K
	}
	dm = 0
	hR = m.Env.PyObject_RichCompare(m, t, dk, int32(2))
	a = m.M
	dn = Fn11425(m, hR)
	a = m.M
	if dn < dm {
		b8 = t
		b9 = dm
		goto ag
	}
	bd = dn
	goto K
av:
	fH = 0
	h = c
	i = b
	j = fH
	k = fH
	g = f
	p = 241
	goto a
bJ:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bS
	}
	hV = m.G17
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dt, hW)
	a = m.M
	if hX == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	du = Fn11271(m, bM)
	a = m.M
	if du == 0 {
		goto av
	}
	A = du
	goto al
am:
	if dw == 0 {
		goto bT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if hZ != 0 {
		h0 = Fn11423(m, c, A)
		a = m.M
		u = h0
		goto an
	}
bT:
	h1 = Fn11424(m, c, A)
	a = m.M
	u = h1
	goto an
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto aw
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dC = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[352])))
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[359])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bN, h3)
	a = m.M
	if aC == 0 {
		goto bU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		B = aC
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD + 1
	B = aC
ax:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ay
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ay
	}
	h7 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	I = h7
az:
	dK = 241
	if I != 0 {
		goto bV
	}
	ap = B
	aq = u
	ar = 0
	as = dK
	goto f
aA:
	fG = 0
	ap = fG
	aq = u
	ar = fG
	as = 241
	goto f
bU:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bW
	}
	h4 = m.G17
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dE, h5)
	a = m.M
	if h6 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dF = Fn11271(m, bN)
	a = m.M
	if dF == 0 {
		goto aA
	}
	B = dF
	goto ax
ay:
	if dH == 0 {
		goto bX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h8 != 0 {
		h9 = Fn11423(m, c, B)
		a = m.M
		I = h9
		goto az
	}
bX:
	ia = Fn11424(m, c, B)
	a = m.M
	I = ia
	goto az
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto aB
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	dN = 0
	dO = Fn11426(m, u, I)
	a = m.M
	if dO < dN {
		ap = dN
		aq = u
		ar = I
		as = dK
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto aC
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto aD
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if dO == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dT + 1
bY:
	dU = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[352])))
	bO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[360])))
	ic = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bO, ic)
	a = m.M
	if aD == 0 {
		goto bZ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		C = aD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV + 1
	C = aD
aE:
	ih = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ii = m.G28
	if ih == ii {
		goto b0
	}
	aE = C
	aj = 0
	d2 = -2147483647
	d3 = bC
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aF = Fn11261(m, aE, d3, d2)
	a = m.M
	if aj == 0 {
		goto L
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	d8 = 243
	bR = 0
	if aF == bR {
		b5 = bR
		b6 = d8
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = Fn11261(m, ik, b+68, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aG:
	if aG == 0 {
		b5 = bR
		b6 = d8
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bf = m.Env.PyObject_VectorcallMethod(m, im, b+64, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aH
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto aI
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ee
	if ee != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	ef = 0
	if bf != 0 {
		goto b2
	}
	h = c
	i = b
	j = ef
	k = 0
	g = f
	p = 243
	goto a
M:
	ap = b5
	aq = l
	ar = 0
	as = b6
	goto f
aJ:
	b5 = 0
	b6 = 243
	goto M
bZ:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto b3
	}
	id = m.G17
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dW, ie)
	a = m.M
	if ig == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	dX = Fn11271(m, bO)
	a = m.M
	if dX == 0 {
		goto aJ
	}
	C = dX
	goto aE
b0:
	bP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dY + 1
b4:
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dZ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dZ + 1
b5:
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto aK
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	aE = bP
	aj = bQ
	d2 = 2
	d3 = b + 64
	goto b1
b2:
	eg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eg {
		goto aL
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eh
	if eh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aL:
	ei = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[352])))
	bS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[356])))
	io = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, in, bS, io)
	a = m.M
	if aH == 0 {
		goto b6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ej {
		D = aH
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ej + 1
	D = aH
aM:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+52))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+56))
	if eo == 0 {
		goto aN
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if ep == 0 {
		goto aN
	}
	is = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = is
aO:
	bg = 244
	bh = 0
	if e == bh {
		fC = bh
		fD = D
		fE = bg
		goto aP
	}
	eq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eq {
		goto aQ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = er
	if er != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	es = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[352])))
	bT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[363])))
	ix = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iw, bT, ix)
	a = m.M
	if aI == 0 {
		goto b7
	}
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		d = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = et + 1
	d = aI
aR:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G22
	if aJ != iB {
		goto b8
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iC = m.G22
	if ew != iC {
		goto b9
	}
	jO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(jO, jP) == 0 {
		goto ca
	}
	q = 1
b:
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eN {
		goto aS
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eO
	if eO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aS:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto aT
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	if q == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eR + 1
cb:
	eS = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[352])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[363])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, i6, b0, i7)
	a = m.M
	if aN == 0 {
		goto cc
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		al = aN
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eT + 1
	al = aN
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	o = m.Env.PyObject_VectorcallMethod(m, jc, b+64, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto aV
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto aW
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	b1 = 0
	if o != 0 {
		goto cd
	}
	h = c
	i = b
	j = b1
	k = 0
	g = f
	p = 245
	goto a
aX:
	h = c
	i = b
	j = ef
	k = 0
	g = f
	p = 244
	goto a
b6:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto ce
	}
	ip = m.G17
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, ek, iq)
	a = m.M
	if ir == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	el = Fn11271(m, bS)
	a = m.M
	if el == 0 {
		goto aX
	}
	D = el
	goto aM
aN:
	if en == 0 {
		goto cf
	}
	it = *(*int32)(unsafe.Add(a, uint32(en)+12))
	if it != 0 {
		iu = Fn11423(m, c, D)
		a = m.M
		e = iu
		goto aO
	}
cf:
	iv = Fn11424(m, c, D)
	a = m.M
	e = iv
	goto aO
aP:
	fF = 0
	Z = fF
	aa = fF
	ab = fC
	ac = fD
	ad = fE
	goto i
aY:
	fB = 0
	K = e
	L = fB
	N = fB
	O = 244
	goto h
b7:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu == 0 {
		goto cg
	}
	iy = m.G17
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eu, iz)
	a = m.M
	if iA == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ev = Fn11271(m, bT)
	a = m.M
	if ev == 0 {
		goto aY
	}
	d = ev
	goto aR
o:
	q = int32(uint32(bj^-1) >> 31)
	goto b
N:
	if aM != 0 {
		goto ch
	}
	q = 1
	goto b
ca:
	q = 0
	goto b
ci:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = i4 - i5
	goto N
aZ:
	q = int32(uint32(eG^-1) >> 31)
	goto b
j:
	eL = 0
	if eL <= ak {
		q = ak
		goto b
	}
	Z = e
	aa = 0
	ab = eL
	ac = d
	ad = bg
	goto i
g:
	E = m.Env.PyObject_RichCompare(m, e, d, int32(5))
	a = m.M
	if E != 0 {
		goto cj
	}
	Z = e
	aa = 0
	ab = bh
	ac = d
	ad = bg
	goto i
b8:
	iF = m.G25
	if aJ != iF {
		goto ck
	}
	ex = 1
	if e == d {
		q = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = m.G25
	if ey != iG {
		goto cl
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != bU {
		goto cm
	}
	aL = int32(uint32(aK) >> 3)
cn:
	if aL == 0 {
		q = ex
		goto b
	}
	if aL == 1 {
		goto ci
	}
	eE = aL<<2 + 8
	bW = e + eE
	bX = aL
	bY = d + eE
co:
	iH = *(*int32)(unsafe.Add(a, uint32(bW)))
	iI = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = iH - iI
	if uint32(bX) < 2 {
		aM = bZ
		goto N
	}
	eF = -4
	if bZ == 0 {
		bW = bW + eF
		bX = bX + -1
		bY = bY + eF
		goto co
	}
	aM = bZ
	goto N
b9:
	iD = m.G25
	if ew != iD {
		goto g
	}
	iE = Fn11427(m, e, d)
	a = m.M
	ak = iE
	goto j
ck:
	iL = m.G11
	if aJ != iL {
		goto cp
	}
	if e != d {
		goto cq
	}
	q = 1
	goto b
cl:
	iJ = m.G22
	if ey != iJ {
		goto g
	}
	iK = Fn11428(m, e, d)
	a = m.M
	ak = iK
	goto j
cm:
	ez = 3
	bV = aK & ez
	eA = bU & ez
	if !(uint32(bV) <= uint32(eA)) {
		bj = -1
		goto o
	}
	if !(uint32(eA) <= uint32(bV)) {
		bj = 1
		goto o
	}
	eB = 3
	eC = int32(uint32(aK) >> (uint(eB) % 32))
	eD = (eC - int32(uint32(bU)>>(uint(eB)%32))) * (1 - bV)
	if eD != 0 {
		bj = eD
		goto o
	}
	aL = eC
	goto cn
cp:
	iP = m.G10
	if aJ != iP {
		goto cr
	}
	if e != d {
		goto cs
	}
	q = 1
	goto b
cq:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iN = m.G11
	if iM != iN {
		goto g
	}
	eG = m.Env.PyUnicode_Compare(m, e, d)
	a = m.M
	if eG != -1 {
		goto aZ
	}
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto aZ
	}
	Z = e
	aa = 0
	ab = bh
	ac = d
	ad = bg
	goto i
cr:
	iU = m.G26
	if aJ != iU {
		goto g
	}
	if e != d {
		goto ct
	}
	q = 1
	goto b
cs:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G10
	if eH == iQ {
		iR = Fn11429(m, e, d)
		a = m.M
		q = iR
		goto b
	}
	iS = m.G26
	if eH != iS {
		goto g
	}
	iT = Fn11430(m, e, d)
	a = m.M
	q = iT
	goto b
ct:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iV = m.G26
	if eI == iV {
		iW = Fn11431(m, e, d)
		a = m.M
		q = iW
		goto b
	}
	iX = m.G10
	if eI != iX {
		goto g
	}
	iY = Fn11432(m, e, d)
	a = m.M
	q = iY
	goto b
cj:
	iZ = m.G23
	if E == iZ {
		goto a0
	}
	i0 = m.G24
	if E == i0 {
		goto a0
	}
	i1 = m.G5
	if E != i1 {
		goto cu
	}
a0:
	i2 = m.G23
	bi = base.B2i32(E == i2)
cv:
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		ak = bi
		goto j
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		ak = bi
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ak = bi
	goto j
cu:
	i3 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bi = i3
	goto cv
ch:
	if aK&2 != 0 {
		goto cw
	}
	eM = aM
cx:
	bj = eM
	goto o
cw:
	eM = 0 - aM
	goto cx
a1:
	fA = 0
	K = l
	L = fA
	N = fA
	O = 245
	goto h
cc:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cy
	}
	i8 = m.G17
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, eU, i9)
	a = m.M
	if ja == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eV = Fn11271(m, b0)
	a = m.M
	if eV == 0 {
		goto a1
	}
	al = eV
	goto aU
cd:
	e0 = 246
	e1 = m.Env.PyObject_Size(m, o)
	a = m.M
	if e1 == -1 {
		h = c
		i = b
		j = b1
		k = o
		g = f
		p = e0
		goto a
	}
	X = m.Env.PyLong_FromSsize_t(m, e1)
	a = m.M
	if X == 0 {
		h = c
		i = b
		j = b1
		k = o
		g = f
		p = e0
		goto a
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[363])))
	am = Fn11250(m, je)
	a = m.M
	if am == 0 {
		fC = o
		fD = X
		fE = 246
		goto aP
	}
	e2 = 0
	e3 = Fn11433(m, X, am)
	a = m.M
	if !(e2 <= e3) {
		aR = e2
		at = am
		aS = 0
		aT = o
		aU = X
		aV = 246
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		goto a2
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e5
	if e5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e6 {
		goto a3
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e7
	if e7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	if e3 == 0 {
		au = 0
		av = o
		goto D
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[365])))
	J = Fn11250(m, jg)
	a = m.M
	if J == 0 {
		goto a4
	}
	jh = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[366])))
	ji = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e9 == 0 {
		goto cz
	}
	jj = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, J, e8)
	a = m.M
	v = jj
cA:
	if v != 0 {
		goto cB
	}
	K = J
	L = 0
	N = o
	O = 247
	goto h
a4:
	h = c
	i = b
	j = 0
	k = o
	g = f
	p = 247
	goto a
cz:
	jk = m.Env.PyObject_GetAttr(m, J, e8)
	a = m.M
	v = jk
	goto cA
cB:
	fa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fa {
		goto a5
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[367])))
	aO = Fn11250(m, jm)
	a = m.M
	if aO != 0 {
		goto cC
	}
	fc = 0
	bk = fc
	aQ = v
	bl = fc
	bm = 247
a6:
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	if bk == 0 {
		h = c
		i = b
		j = bl
		k = o
		g = f
		p = bm
		goto a
	}
	fz = 0
	aR = fz
	at = bk
	aS = bl
	aT = o
	aU = fz
	aV = bm
	goto n
cC:
	jn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jo = m.G28
	if jn == jo {
		goto cD
	}
	b4 = 0
	aP = v
	fh = -2147483646
	fi = bC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	F = Fn11261(m, aP, fi, fh)
	a = m.M
	Fn11230(m, b4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fj {
		goto a8
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fk
	if fk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a8:
	fl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fl {
		goto a9
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fm
	if fm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a9:
	if F == 0 {
		goto a4
	}
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[368])))
	an = Fn11250(m, jq)
	a = m.M
	if an != 0 {
		goto cF
	}
	h = c
	i = b
	j = F
	k = o
	g = f
	p = 248
	goto a
cD:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fd {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fd + 1
cG:
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fe + 1
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		goto ba
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ba:
	b4 = b3
	aP = b2
	fh = 3
	fi = b + 64
	goto cE
cF:
	Y = Fn11434(m, F, an)
	a = m.M
	if Y == 0 {
		fn = 0
		aR = fn
		at = an
		aS = F
		aT = o
		aU = fn
		aV = 248
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fo {
		goto bb
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fp
	if fp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	fq = 248
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[369])))
	ao = Fn11250(m, js)
	a = m.M
	if ao == 0 {
		bk = 0
		aQ = Y
		bl = F
		bm = fq
		goto a6
	}
	fr = Fn11426(m, Y, ao)
	a = m.M
	if fr < 0 {
		bk = ao
		aQ = Y
		bl = F
		bm = fq
		goto a6
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto bc
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bc:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fu {
		goto bd
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv
	if fv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bd:
	if fr == 0 {
		au = F
		av = o
		goto D
	}
	jt = m.G23
	fw = *(*int32)(unsafe.Add(a, uint32(jt)))
	if fw < 1073741824 {
		fI = fw
		fJ = F
		fK = o
		goto ak
	}
	bn = o
	bo = F
	goto G
bI:
	fQ = *(*int32)(unsafe.Add(a, uint32(f)))
	jw = m.G23
	if 1073741823 < fQ {
		b7 = jw
		goto be
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fR
	jx = m.G23
	if fR != 0 {
		b7 = jx
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	jy = m.G23
	b7 = jy
be:
	a1 = c
	a2 = b7
	a3 = b
	a4 = bo
	a5 = bn
	goto y
l:
	gp = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = H
	if bt == 0 {
		goto O
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gq {
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gr
	if gr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto P
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto Q
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	gw = m.G1
	Fn11252(m, gw+58282, p, gw+2891)
	a = m.M
	a1 = h
	a2 = 0
	a3 = i
	a4 = j
	a5 = k
	goto y
bs:
	jA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+84))
	if f9&67108864 == 0 {
		goto cI
	}
	jB = Fn11272(m, ae, P)
	a = m.M
	ce = jB
bf:
	if ce == 0 {
		goto l
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bq = jJ
bg:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = ge
	if bq == ge {
		goto v
	}
	br = bq
	goto bt
cI:
	jC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+84))
	if -1 < jD {
		goto p
	}
	if -1 < f9 {
		goto p
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if jE&1073741824 == 0 {
		goto p
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jF&64 == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if cb == 0 {
		goto cJ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if ga < 1 {
		goto l
	}
	cc = cb + 16
	gb = ga
cK:
	jG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if jG == P {
		bq = a0
		goto bg
	}
	gc = gb + -1
	if gc == 0 {
		goto l
	}
	cc = cc + 4
	gb = gc
	goto cK
p:
	jI = m.Env.PyErr_GivenExceptionMatches(m, ae, P)
	a = m.M
	ce = jI
	goto bf
cJ:
	cd = ae
cL:
	if cd == 0 {
		goto cM
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if gd != P {
		cd = gd
		goto cL
	}
	bq = a0
	goto bg
cM:
	jH = m.G20
	ce = base.B2i32(P == jH)
	goto bf
}
