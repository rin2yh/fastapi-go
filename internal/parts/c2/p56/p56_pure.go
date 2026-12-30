//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p55"
	"unsafe"
)

func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, gS, b, cl, aO, cm, bn, cn, bo, co, bp, cp, gT, gU, bq, cq int32
	var br, cr, bs, cs, aP, gV, gW, gX, gY, gZ, ct, cu, bt, bu, g0, bv int32
	var bw, Y, Z, g1, g2, g3, g4, cv, h, u, e, cw, cx, cy, cz, g5 int32
	var bx, g6, ap, cA, cB, g7, g8, g9, cC, by, E, ha, cD, hb, cE, hc int32
	var hd, l, cF, cG, cH, cI, he, hf, aQ, bz, cJ, cK, cL, cM, aa, aq int32
	var cN, cO, hg, hh, ar, cP, cQ, cR, cS, aR, cT, cU, hi, cV, hj, cW int32
	var hk, hl, F, aS, cX, hm, hn, cY, cZ, c0, c1, ho, c2, hp, c3, hq int32
	var hr, k, hs, ht, hu, hv, c4, c5, c6, c7, c8, as, w, at, c9, da int32
	var db, hw, bA, hx, au, dc, dd, hy, hz, hA, de, bB, G, hB, df, hC int32
	var dg, hD, hE, H, dh, di, bC, dj, dk, dl, dm, dn, do, hF, aT, hG int32
	var n, dp, dq, hH, hI, hJ, dr, v, hK, ds, hL, dt, hM, hN, o, x int32
	var du, dv, bD, p, dw, dx, dy, dz, dA, dB, hO, hP, hQ, hR, g, bE int32
	var bF, bG, dC, dD, dE, dF, dG, hS, hT, dH, dI, bH, dJ, hU, dK, aU int32
	var dL, dM, av, hV, hW, hX, hY, bI, dN, dO, hZ, h0, h1, aV, dP, aw int32
	var dQ, ax, ay, dR, j, dS, dT, bJ, h2, bK, ab, az, dU, dV, dW, aW int32
	var h3, dX, h4, h5, dY, dZ, d0, d1, d2, h6, h7, h8, d3, d4, d5, d6 int32
	var d7, d8, aA, I, J, d9, ea, eb, ec, ed, ee, h9, ia, ib, ef, bL int32
	var K, ic, eg, id, eh, ie, ig, L, ei, ej, ek, bM, el, em, en, eo int32
	var ih, bN, ii, aB, ep, eq, ij, ik, il, er, bO, N, im, es, in, et int32
	var io, ip, q, eu, bP, ev, ew, ex, ey, ez, eA, iq, ir, is, it, O int32
	var eB, eC, eD, eE, eF, eG, eH, aC, aD, bQ, f, i, bR, eI, iu, P int32
	var eJ, iv, iw, aE, eK, eL, eM, eN, ix, eO, iy, eP, iz, iA, Q, bS int32
	var eQ, iB, iC, eR, eS, eT, aF, iD, iE, eU, eV, eW, iF, iG, eX, y int32
	var eY, eZ, aG, iH, bT, R, iI, e0, bU, e1, bV, e2, iJ, bW, ac, ad int32
	var e3, iK, bX, iL, aX, e4, e5, iM, iN, iO, e6, e7, e8, iP, bY, iQ int32
	var aH, e9, fa, iR, iS, iT, fb, bZ, S, iU, fc, iV, fd, iW, iX, T int32
	var b0, fe, ff, fg, fh, fi, fj, fk, iY, iZ, i0, i1, r, b1, fl, fm int32
	var fn, i2, i3, i4, fo, i5, i6, aY, fp, fq, fr, fs, i7, b2, i8, aI int32
	var ft, fu, i9, ja, jb, fv, b3, U, jc, fw, jd, fx, je, jf, s, fy int32
	var fz, fA, fB, fC, fD, fE, jg, jh, ji, jj, z, jk, fF, fG, V, jl int32
	var jm, aZ, b4, fH, fI, fJ, fK, fL, ae, aJ, fM, af, fN, fO, fP, fQ int32
	var fR, fS, fT, b5, fU, a0, fV, fW, fX, fY, fZ, f0, f1, b6, b7, b8 int32
	var a1, jn, jo, jp, jq, jr, b9, a2, a3, js, jt, ju, f2, t, jv, a4 int32
	var jw, jx, jy, f3, A, f4, jz, jA, f5, jB, jC, f6, f7, f8, f9, ga int32
	var aK, gb, gc, gd, ge, gf, jD, jE, aL, gg, gh, a5, ag, gi, gj, ah int32
	var ai, a6, a7, a8, ca, B, C, cb, a9, c, d, gk, cc, cd, ce, cf int32
	var aj, cg, ak, ch, ci, cj, al, ba, gl, gm, gn, gp, bb, gq, gr, bc int32
	var gs, gt, gu, gv, gw, gx, gy, am, an, ao, D, gz, gA, bd, be, bf int32
	var gB, gC, W, X, gD, gE, bg, gF, gG, bh, gH, gI, bi, gJ, gK, aM int32
	var bj, jF, jG, jH, bk, gL, gM, bl, gN, gO, bm, gP, gQ, gR, aN int32
	var jI, jJ int64
	_, _, _, _, _ = gX, hY, h1, h8, jH
	ck = 0
	gS = m.G0
	b = gS - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cl = m.G1
	jI = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jJ
	if l3 == ck {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto f
	}
	if aO == 0 {
		goto K
	}
	cm = l1 + l2<<2
	switch l2 {
	case 0:
		goto a1
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 12033
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 21106
	gV = m.G13
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, aP+104387, b+48)
	a = m.M
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bl == 0 {
		goto m
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gN {
		goto m
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gO
	if gO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	gR = m.G1
	Fn886(m, gR+12015, 1709, gR+2447)
	a = m.M
	aN = 0
h:
	m.G0 = b + 160
	return aN
f:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk == 0 {
		goto g
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gL {
		goto g
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gM
	if gM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj + 12033
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj + 21106
	jF = m.G13
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, bj+104387, b+80)
	a = m.M
	goto f
a4:
	aM = Z + 2
	goto c
a5:
	aM = Z + 3
	goto c
a6:
	aM = l2 + bu
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cx + 1
a7:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cy + 1
a8:
	cz = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bx, g6)
	a = m.M
	if ap == 0 {
		goto a9
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	E = ap
bb:
	ha = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[4])))
	hb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if cE == 0 {
		goto bc
	}
	hc = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, E, cD)
	a = m.M
	l = hc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	cF = 1711
	if l == 0 {
		a9 = cF
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		goto N
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI
	he = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hf = m.G22
	if he == hf {
		goto be
	}
	aa = cI
	aq = l
	cN = b + 128 | 4
	cO = -2147483645
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hh
	ar = Fn895(m, aq, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	if aa == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cR {
		goto O
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cS
	if cS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	if ar == aR {
		c = aR
		d = cF
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cT {
		goto P
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU
	if cU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	hi = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[6])))
	hj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cW == 0 {
		goto bg
	}
	hk = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, u, cV)
	a = m.M
	F = hk
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	aS = 1712
	if F == 0 {
		c = aR
		d = aS
		goto a
	}
	cX = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[7])))
	cY = Fn1003(m, F, hn)
	a = m.M
	if cY < cX {
		c = cX
		d = aS
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	if cY == c1 {
		goto p
	}
	ho = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[8])))
	hp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if c3 == 0 {
		goto bi
	}
	hq = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, u, c2)
	a = m.M
	k = hq
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	if k == 0 {
		a9 = aS
		goto j
	}
	hs = m.G12
	if k == hs {
		goto R
	}
	ht = m.G11
	if k == ht {
		goto R
	}
	hu = m.G5
	if k != hu {
		goto bk
	}
R:
	hv = m.G12
	c6 = base.B2i32(k == hv)
bl:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	if c6 == as {
		goto p
	}
	w = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	at = 1713
	if w == 0 {
		c = as
		d = at
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	da = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = da + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
	db = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[2])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[9])))
	hx = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bA, hx)
	a = m.M
	if au == 0 {
		goto bo
	}
	dc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dc {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dc + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	G = au
bq:
	hB = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[10])))
	hC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dg == 0 {
		goto br
	}
	hD = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, G, df)
	a = m.M
	H = hD
bs:
	if H == 0 {
		c = as
		d = at
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	dj = m.Env.PySequence_Contains(m, H, w)
	a = m.M
	if dj < bC {
		bE = bC
		bF = H
		bG = at
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto V
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	do = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[2])))
	aT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[9])))
	hG = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, hF, aT, hG)
	a = m.M
	if dj != 1 {
		goto bt
	}
	if n == 0 {
		goto bu
	}
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		v = n
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dp + 1
	v = n
X:
	hK = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[10])))
	hL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dt == 0 {
		goto bv
	}
	hM = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, v, ds)
	a = m.M
	o = hM
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	x = 1714
	if o != 0 {
		goto bx
	}
	bE = 0
	bF = v
	bG = x
U:
	cc = bE
	cd = bF
	ce = bG
	cf = 0
Y:
	aj = cc
	cg = h
	ak = cd
	ch = e
	ci = 0
	cj = ce
	al = cf
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ba == 0 {
		goto q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gl {
		goto q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gm
	if gm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bb == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bc == 0 {
		goto t
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gs {
		goto t
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gt
	if gt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	if al == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gu {
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gv
	if gv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if aj == 0 {
		goto v
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gw {
		goto v
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gx
	if gx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	gy = m.G1
	Fn886(m, gy+12015, cj, gy+2447)
	a = m.M
	am = 0
	an = cg
	ao = ch
	D = ci
k:
	if D == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if ao == 0 {
		W = am
		X = an
		goto x
	}
	bd = am
	be = an
	bf = ao
by:
	gB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gB {
		W = bd
		X = be
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gC
	if gC != 0 {
		W = bd
		X = be
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	W = bd
	X = be
x:
	if X == 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gD {
		goto y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gE
	if gE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gF {
		goto z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gG
	if gG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gH {
		goto A
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gI
	if gI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bi == 0 {
		aN = W
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gJ {
		aN = W
		goto h
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gK
	if gK != 0 {
		aN = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aN = W
	goto h
aa:
	ct = 3
	cu = l2 & ct
	if cu == ct {
		bw = l2
		goto bz
	}
	bt = b + 104 + l2<<2
	bu = 0
bA:
	g0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if g0 == 0 {
		goto a6
	}
	bv = bu + 1
	if cu^bv != 3 {
		bt = bt + 4
		bu = bv
		goto bA
	}
	bw = l2 + bv
bz:
	if uint32(l2) < 3 {
		goto i
	}
	Y = b + 104 + bw<<2
	Z = bw
bB:
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g1 == 0 {
		aM = Z
		goto c
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if g2 != 0 {
		goto bC
	}
	aM = Z + 1
	goto c
a1:
	gY = m.G1
	gZ = Fn978(m, l3, cm, b+128, b+104, l2, aO, gY+12033)
	a = m.M
	if gZ < 0 {
		goto f
	}
	goto aa
K:
	if l2 != 3 {
		goto a3
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cq + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cr + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cs {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cs + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	goto i
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cp {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cp + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bp
	gT = m.G1
	gU = Fn978(m, l3, cm, b+128, b+104, l2, aO, gT+12033)
	a = m.M
	if gU < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto aa
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < co {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = co + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto L
a2:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cn + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	goto M
bC:
	g3 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if g3 == 0 {
		goto a4
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if g4 == 0 {
		goto a5
	}
	cv = Z + 4
	if cv != 3 {
		Y = Y + 16
		Z = cv
		goto bB
	}
	goto i
a:
	gk = 0
	cc = c
	cd = gk
	ce = d
	cf = gk
	goto Y
a9:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ab
	}
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, cB, g8)
	a = m.M
	if g9 != 0 {
		goto bJ
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cC
	c = cC
	d = 1711
	goto a
ab:
	by = Fn899(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	if by != 0 {
		E = by
		goto bb
	}
	c = 0
	d = 1711
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bc:
	hd = m.Env.PyObject_GetAttr(m, E, cD)
	a = m.M
	l = hd
	goto bd
j:
	c = 0
	d = a9
	goto a
be:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
bK:
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	aa = bz
	aq = aQ
	cN = b + 128
	cO = 4
	goto bf
bg:
	hl = m.Env.PyObject_GetAttr(m, u, cV)
	a = m.M
	F = hl
	goto bh
ad:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	eI = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iu
	P = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[12])))
	if P == bR {
		goto bM
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eJ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ + 1
bN:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[13])))
	aE = m.Env.PyObject_Vectorcall(m, iw, b+132, int32(-2147483647), P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE
	eK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if aE != 0 {
		goto bO
	}
bM:
	B = 0
	C = 1717
b:
	cb = 0
	aj = B
	cg = f
	ak = cb
	ch = i
	ci = cb
	cj = C
	al = cb
	goto Z
p:
	f = h
	i = e
	goto ad
bi:
	hr = m.Env.PyObject_GetAttr(m, u, c2)
	a = m.M
	k = hr
	goto bj
bk:
	c4 = 0
	c5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if c5 < c4 {
		c = c4
		d = aS
		goto a
	}
	c6 = c5
	goto bl
bo:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto af
	}
	hy = m.G17
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, dd, hz)
	a = m.M
	if hA != 0 {
		goto bP
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = de
	c = de
	d = at
	goto a
af:
	bB = Fn899(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB
	if bB == 0 {
		c = as
		d = at
		goto a
	}
	G = bB
	goto bq
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
br:
	hE = m.Env.PyObject_GetAttr(m, G, df)
	a = m.M
	H = hE
	goto bs
ag:
	c = 0
	d = 1714
	goto a
B:
	cc = bQ
	cd = ab
	ce = x
	cf = 0
	goto Y
d:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f = aC
	i = aD
	goto ad
ah:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	aC = eG
	aD = eH
	goto d
bt:
	if n == 0 {
		goto bQ
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ed + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	K = n
bS:
	ic = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[14])))
	id = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if eh == 0 {
		goto bT
	}
	ie = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, K, eg)
	a = m.M
	L = ie
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	ei = 1715
	if L == 0 {
		a9 = ei
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto ai
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	el = m.Env.PySequence_Contains(m, L, e)
	a = m.M
	if el < bM {
		c = bM
		d = ei
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if el != 1 {
		goto p
	}
	eo = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
	bN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[9])))
	ii = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bN, ii)
	a = m.M
	if aB == 0 {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ep + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	N = aB
bX:
	im = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[14])))
	in = *(*int32)(unsafe.Add(a, uint32(N)+4))
	et = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if et == 0 {
		goto bY
	}
	io = m.T0[et].(func(*base.Module, int32, int32) int32)(m, N, es)
	a = m.M
	q = io
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	eu = 1716
	bP = 0
	if q == bP {
		c = bP
		d = eu
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ev {
		goto ak
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ew
	if ew != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	ex = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+52))
	ez = *(*int32)(unsafe.Add(a, uint32(ex)+56))
	if ez == 0 {
		goto al
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if eA == 0 {
		goto al
	}
	iq = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	O = iq
am:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	if O == 0 {
		c = bP
		d = eu
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto an
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	if eD <= 1073741823 {
		goto b0
	}
	aC = h
	aD = O
	goto d
b1:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hS = m.G32
	if dG == hS {
		goto b2
	}
	hT = m.G37
	if dG != hT {
		goto b3
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH != 2 {
		av = dH
		goto aq
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dJ {
		dK = dI
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dJ + 1
	hU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dK = hU
b4:
	aU = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dL + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aU
	ax = aU
	ay = bH
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if dR <= 1073741823 {
		goto b6
	}
	aA = b + 148
	I = ax
	J = ay
l:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eb {
		aC = I
		aD = J
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	if ec == 0 {
		eF = h
		eG = I
		eH = J
		goto ah
	}
	aC = I
	aD = J
	goto d
bu:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto b7
	}
	hH = m.G17
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dq, hI)
	a = m.M
	if hJ == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dr = Fn899(m, aT)
	a = m.M
	if dr == 0 {
		goto ag
	}
	v = dr
	goto X
bv:
	hN = m.Env.PyObject_GetAttr(m, v, ds)
	a = m.M
	o = hN
	goto bw
bx:
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto at
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dv
	if dv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	bD = 0
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == bD {
		c = bD
		d = x
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dw + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = e
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dx + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = h
	dy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+56))
	if dA == 0 {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB == 0 {
		goto au
	}
	hO = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, o, p)
	a = m.M
	g = hO
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if g != 0 {
		goto b1
	}
	bE = bD
	bF = p
	bG = x
	goto U
au:
	if dz == 0 {
		goto ca
	}
	hP = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	if hP != 0 {
		hQ = Fn1023(m, o, p)
		a = m.M
		g = hQ
		goto av
	}
ca:
	hR = Fn1024(m, o, p)
	a = m.M
	g = hR
	goto av
aw:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	aA = d5
	I = d6
	J = d7
	goto l
b6:
	d3 = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	d4 = b + 148
	if d3 != 0 {
		aA = d4
		I = ax
		J = ay
		goto l
	}
	d5 = d4
	d6 = ax
	d7 = ay
	d8 = g
	goto aw
b3:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	if j == 0 {
		a9 = x
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dS {
		goto ax
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	if dT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	h2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(h2)+112))
	ab = m.T0[bK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ab == bJ {
		dU = bJ
		goto cb
	}
	az = m.T0[bK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	if az != 0 {
		goto cc
	}
	dU = 1
cb:
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto ay
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	h3 = Fn1027(m)
	a = m.M
	if h3 == aW {
		goto cd
	}
	bQ = aW
	goto B
ce:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dP + 1
cf:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		ax = aw
		ay = aV
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dQ + 1
	ax = aw
	ay = aV
	goto ar
aq:
	if av < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hV = m.G1
	hW = m.G26
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, hV+104471, b)
	a = m.M
	c = 0
	d = x
	goto a
b2:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dM == 2 {
		goto ce
	}
	av = dM
	goto aq
cg:
	bI = 0
	if av < bI {
		c = bI
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	dN = m.G1
	if av == 1 {
		goto ch
	}
	dO = 21106
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN + dO
	hZ = m.G26
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, dN+41674, b+16)
	a = m.M
	c = bI
	d = x
	goto a
ch:
	dO = 104795
	goto ci
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dU
	d1 = m.G1
	if ab != 0 {
		goto cj
	}
	d2 = 21106
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1 + d2
	h6 = m.G26
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, d1+41674, b+32)
	a = m.M
	bQ = aW
	goto B
cc:
	dX = 0
	h4 = m.T0[bK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	h5 = Fn1032(m, h4, 2)
	a = m.M
	if h5 < dX {
		bQ = dX
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(dY <= 1073741823) {
		aA = b + 152
		I = az
		J = ab
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	d0 = b + 152
	if dZ == 0 {
		d5 = d0
		d6 = az
		d7 = ab
		d8 = j
		goto aw
	}
	aA = d0
	I = az
	J = ab
	goto l
cj:
	d2 = 104795
	goto ck
bQ:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto az
	}
	h9 = m.G17
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ee, ia)
	a = m.M
	if ib != 0 {
		goto cl
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ef
	c = ef
	d = 1715
	goto a
az:
	bL = Fn899(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	if bL != 0 {
		K = bL
		goto bS
	}
	c = 0
	d = 1715
	goto a
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bT:
	ig = m.Env.PyObject_GetAttr(m, K, eg)
	a = m.M
	L = ig
	goto bU
bV:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto aA
	}
	ij = m.G17
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, eq, ik)
	a = m.M
	if il != 0 {
		goto cm
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	c = er
	d = 1716
	goto a
aA:
	bO = Fn899(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bO
	if bO != 0 {
		N = bO
		goto bX
	}
	c = 0
	d = 1716
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bY:
	ip = m.Env.PyObject_GetAttr(m, N, es)
	a = m.M
	q = ip
	goto bZ
al:
	if ey == 0 {
		goto cn
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	if ir != 0 {
		is = Fn1023(m, q, e)
		a = m.M
		O = is
		goto am
	}
cn:
	it = Fn1024(m, q, e)
	a = m.M
	O = it
	goto am
b0:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eE
	if eE != 0 {
		aC = h
		aD = O
		goto d
	}
	eF = e
	eG = h
	eH = O
	goto ah
bO:
	eM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eM {
		goto aB
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eN
	if eN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aB:
	ix = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[6])))
	iy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if eP == 0 {
		goto co
	}
	iz = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, u, eO)
	a = m.M
	Q = iz
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	bS = 1718
	if Q == 0 {
		ca = bS
		goto C
	}
	eQ = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[15])))
	eR = Fn1057(m, Q, iC)
	a = m.M
	if eR < eQ {
		B = eQ
		C = bS
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aC:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	if eR == aF {
		goto aD
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[16])))
	eU = m.Env.PySequence_Contains(m, f, iE)
	a = m.M
	if eU < 0 {
		B = aF
		C = bS
		goto b
	}
	if eU != 1 {
		goto aD
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eV {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eV + 1
cq:
	eW = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	eX = 0
	y = m.Env.PyObject_VectorcallMethod(m, iG, b+128, int32(-2147483646), eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aE:
	if y != 0 {
		goto cr
	}
	B = eX
	C = 1719
	goto b
co:
	iA = m.Env.PyObject_GetAttr(m, u, eO)
	a = m.M
	Q = iA
	goto cp
C:
	B = 0
	C = ca
	goto b
D:
	Fn871(m, b8)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	Fn871(m, b7)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	jo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	jp = m.G4
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = Fn885(m, aG, jq)
	a = m.M
	if jr != 0 {
		goto cs
	}
	ah = 0
	ai = 1721
e:
	a6 = ah
	a7 = ai
	a8 = 0
E:
	Fn888(m, aG, ac, bW, ad)
	a = m.M
	aj = a6
	cg = f
	ak = a1
	ch = i
	ci = y
	cj = a7
	al = a8
	goto Z
F:
	b7 = 0
	b8 = b6
	goto D
G:
	b6 = 0
	goto F
aF:
	fs = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[2])))
	b2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[3])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, i7, b2, i8)
	a = m.M
	if aI == 0 {
		goto ct
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ft {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ft + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	U = aI
cv:
	jc = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[18])))
	jd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fx == 0 {
		goto cw
	}
	je = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, U, fw)
	a = m.M
	s = je
cx:
	if s == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto aG
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aG:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(fB)+56))
	if fD == fA {
		goto aH
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	if fE == 0 {
		goto aH
	}
	jg = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, s, i)
	a = m.M
	z = jg
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	if z != 0 {
		goto cy
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	b7 = s
	b8 = jk
	goto D
aD:
	e8 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[2])))
	bY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[3])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bY, iQ)
	a = m.M
	if aH == 0 {
		goto cz
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	S = aH
cB:
	iU = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[18])))
	iV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if fd == 0 {
		goto cC
	}
	iW = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, S, fc)
	a = m.M
	T = iW
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	b0 = 1726
	if T == 0 {
		B = aF
		C = b0
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fe {
		goto aJ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ff
	if ff != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+52))
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+56))
	if fj == fg {
		goto aK
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	if fk == 0 {
		goto aK
	}
	iY = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, T, i)
	a = m.M
	r = iY
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	if r == 0 {
		ca = b0
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fl {
		goto aM
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fm
	if fm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aM:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fn
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+87)))
	if i3&16 == fn {
		goto aN
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fo == 0 {
		goto aN
	}
	i5 = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	aY = i5
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	if aY == 0 {
		ca = b0
		goto C
	}
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fp {
		goto aO
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fq
	if fq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fr
	bd = aY
	be = f
	bf = i
	goto by
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bT = iH
cF:
	R = *(*int32)(unsafe.Add(a, uint32(bT)))
	if R == 0 {
		goto cG
	}
	iI = m.G5
	if R != iI {
		goto cH
	}
cG:
	e0 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if e0 != 0 {
		bT = e0
		goto cF
	}
	bU = 0
	bW = bU
	ac = bU
	ad = bU
cI:
	e3 = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[2])))
	bX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[19])))
	iL = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bX, iL)
	a = m.M
	if aX == 0 {
		goto cJ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = e4 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	goto aF
cH:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e1 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = e1 + 1
cL:
	bV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < e2 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = e2 + 1
cM:
	iJ = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	bW = R
	ac = bV
	ad = iJ
	goto cI
cJ:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aP
	}
	iM = m.G17
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, e5, iN)
	a = m.M
	if iO != 0 {
		goto cN
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e6
	b6 = e6
	goto F
aP:
	e7 = Fn899(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e7
	if e7 != 0 {
		goto aF
	}
	goto G
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cz:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto aQ
	}
	iR = m.G17
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, fa, iS)
	a = m.M
	if iT != 0 {
		goto cO
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fb
	B = fb
	C = 1726
	goto b
aQ:
	bZ = Fn899(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	if bZ != 0 {
		S = bZ
		goto cB
	}
	B = aF
	C = 1726
	goto b
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cC:
	iX = m.Env.PyObject_GetAttr(m, S, fc)
	a = m.M
	T = iX
	goto cD
aK:
	if fi == 0 {
		goto cP
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	if iZ != 0 {
		i0 = Fn1023(m, T, i)
		a = m.M
		r = i0
		goto aL
	}
cP:
	i1 = Fn1024(m, T, i)
	a = m.M
	r = i1
	goto aL
aN:
	i6 = m.Env.PyObject_GetAttr(m, r, f)
	a = m.M
	aY = i6
	goto cE
ct:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto aR
	}
	i9 = m.G17
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, fu, ja)
	a = m.M
	if jb != 0 {
		goto cQ
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fv
	b6 = fv
	goto F
aR:
	b3 = Fn899(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	if b3 == 0 {
		goto G
	}
	U = b3
	goto cv
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cw:
	jf = m.Env.PyObject_GetAttr(m, U, fw)
	a = m.M
	s = jf
	goto cx
aH:
	if fC == 0 {
		goto cR
	}
	jh = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	if jh != 0 {
		ji = Fn1023(m, s, i)
		a = m.M
		z = ji
		goto aI
	}
cR:
	jj = Fn1024(m, s, i)
	a = m.M
	z = jj
	goto aI
cy:
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		goto aS
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aS:
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jm = m.G22
	if jl == jm {
		goto cS
	}
	fL = -2147483646
	ae = 0
	aJ = V
	fM = b + 132
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	af = Fn895(m, aJ, fM, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if ae == 0 {
		goto H
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fN {
		goto H
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fO
	if fO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	fP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fP {
		goto aT
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fQ
	if fQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aT:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		goto aU
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aU:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b5
	if af == b5 {
		b7 = b5
		b8 = fR
		goto D
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bW
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fV
	if a0 == fV {
		goto I
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fW {
		goto I
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fX
	if fX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	if ac == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	if ad == 0 {
		am = af
		an = f
		ao = i
		D = y
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f0 {
		am = af
		an = f
		ao = i
		D = y
		goto k
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f1
	if f1 != 0 {
		am = af
		an = f
		ao = i
		D = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	am = af
	an = f
	ao = i
	D = y
	goto k
cS:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fH {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fH + 1
cU:
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	fJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fJ {
		goto aV
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fK
	if fK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aV:
	fL = 3
	ae = b4
	aJ = aZ
	fM = b + 128
	goto cT
cs:
	b9 = m.G1
	Fn886(m, b9+12015, 1721, b9+2447)
	a = m.M
	Fn887(m, aG, b+156, b+148, b+152)
	a = m.M
	a2 = 1724
	a3 = m.Env.PyObject_Repr(m, f)
	a = m.M
	if a3 == 0 {
		goto aW
	}
	js = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[20])))
	jt = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ju = m.G25
	if jt == ju {
		t = a3
		goto cW
	}
	f2 = Fn1021(m, a3, js)
	a = m.M
	if f2 == 0 {
		goto aW
	}
	t = f2
cW:
	jv = m.G1
	a4 = m.Env.PyObject_Repr(m, i)
	a = m.M
	if a4 != 0 {
		goto cX
	}
	a6 = 0
	a7 = a2
	a8 = t
	goto E
aW:
	ah = 0
	ai = a2
	goto e
cX:
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[20])))
	jx = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	jy = m.G25
	if jx == jy {
		A = a4
		goto aX
	}
	f3 = Fn1021(m, a4, jw)
	a = m.M
	if f3 != 0 {
		A = f3
		goto aX
	}
	a6 = 0
	a7 = a2
	a8 = t
	goto E
aX:
	f4 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	jB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	f7 = 25
	f8 = 31
	f9 = 2
	ga = 7
	aK = Fn1025(m, b+128, 4, jB+jC+30, f6<<(uint(f7)%32)>>(uint(f8)%32)+int32(uint32(f6)>>(uint(f9)%32))&ga|(f5<<(uint(f7)%32)>>(uint(f8)%32)+int32(uint32(f5)>>(uint(f9)%32))&ga))
	a = m.M
	if aK == 0 {
		a6 = A
		a7 = a2
		a8 = t
		goto E
	}
	gb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aY:
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		goto aZ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	jD = m.G4
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	aL = Fn895(m, jE, b+124, -2147483647)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gg {
		goto a0
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh
	if gh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a0:
	a5 = 1723
	if aL == 0 {
		ah = gf
		ai = a5
		goto e
	}
	ag = 0
	Fn934(m, aL, ag, ag, ag)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gi {
		ah = ag
		ai = a5
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gj
	if gj != 0 {
		ah = ag
		ai = a5
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ah = ag
	ai = a5
	goto e
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g8, b, cO, g9, bN, bO, cP, bP, cQ, ha, hb, cR, hc, cS, hd, cT int32
	var bQ, he, bc, hf, hg, hh, bd, cU, cV, be, cW, bR, bf, cX, hi, cY int32
	var hj, cZ, bS, hk, f, R, bg, c0, hl, bT, hm, aD, c1, ar, hn, c2 int32
	var c3, c4, ho, hp, hq, bh, c5, c6, c7, c8, hr, hs, ht, c9, af, da int32
	var db, dc, dd, g, de, hu, df, hv, hw, hx, dg, hy, hz, dh, hA, di int32
	var dj, dk, dl, ag, dm, dn, hB, hC, bU, bV, do, dp, hD, bi, bj, aE int32
	var bW, bX, dq, hE, bY, hF, aF, dr, ds, hG, hH, hI, dt, ah, du, dv int32
	var dw, hJ, hK, dx, o, dy, hL, hM, dz, dA, dB, bZ, dC, b0, hN, dD int32
	var b1, bk, S, B, T, hO, hP, dE, hQ, b2, dF, b3, dG, dH, b4, b5 int32
	var dI, dJ, hR, hS, hT, dK, dL, dM, dN, dO, dP, b6, U, dQ, dR, dS int32
	var hU, b7, hV, aG, dT, dU, hW, hX, hY, dV, b8, V, hZ, h0, bl, b9 int32
	var dW, dX, dY, dZ, aH, ai, d0, d1, h1, W, d2, aj, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, h2, ca, h3, h4, eb, ec, ed, bm, bn, ee, ef, bo int32
	var eg, eh, aI, aJ, aK, aL, ak, p, ei, ej, ek, as, h5, h6, h7, el int32
	var cb, cc, i, j, k, X, Y, C, h8, c, em, en, eo, d, ep, eq int32
	var h9, aM, ia, ib, cd, ic, id, ie, ig, er, es, et, eu, ev, E, ih int32
	var ii, ij, ik, il, ce, ew, ex, ey, ez, eA, eB, eC, h, eD, eE, eF int32
	var im, eG, in, io, ip, iq, eH, ir, is, eI, it, eJ, eK, eL, al, eM int32
	var eN, iu, iv, cf, cg, eO, eP, iw, bp, bq, ch, ci, aN, eQ, eR, cj int32
	var l, n, aO, ix, e, eS, eT, eU, aP, eV, eW, ck, eX, br, iy, aQ int32
	var iz, iA, cl, iB, iC, iD, iE, eY, eZ, e0, e1, iF, iG, D, e2, e3 int32
	var at, aR, iH, iI, iJ, cm, e4, e5, cn, iK, co, aS, e6, am, iL, cp int32
	var e7, iM, iN, e8, iO, F, iP, iQ, iR, iS, iT, cq, e9, fa, fb, fc int32
	var fd, fe, ff, cr, bs, fg, fh, iU, iV, iW, fi, fj, bt, fk, iX, fl int32
	var G, iY, iZ, i0, i1, i2, cs, fm, fn, fo, fp, i3, i4, aT, i5, i6 int32
	var ct, i7, i8, i9, fq, H, ja, jb, jc, jd, je, cu, fr, fs, ft, jf int32
	var aU, fu, fv, fw, fx, jg, cv, jh, aV, fy, fz, ji, jj, jk, fA, I int32
	var jl, jm, bu, cw, fB, fC, fD, fE, au, fF, fG, fH, jn, an, fI, jo int32
	var bv, fJ, fK, fL, fM, fN, fO, aW, fP, fQ, jp, fR, fS, cx, aX, fT int32
	var fU, fV, jq, jr, js, jt, J, K, L, N, fW, fX, fY, fZ, f0, bw int32
	var bx, cy, f1, by, ju, aY, jv, jw, cz, jx, jy, jz, jA, f2, O, jB int32
	var jC, jD, jE, jF, cA, f3, f4, f5, f6, jG, jH, aZ, jI, jJ, cB, jK int32
	var jL, jM, f7, P, jN, jO, jP, jQ, jR, cC, f8, f9, ga, jS, a0, gb int32
	var gc, gd, a1, ge, jT, jU, jV, jW, gf, gg, gh, gi, gj, jX, cD, jY int32
	var a2, gk, gl, jZ, j0, j1, gm, Q, j2, j3, bz, cE, gn, gp, gq, gr int32
	var av, gs, gt, gu, j4, ao, gv, j5, bA, gw, gx, gy, gz, gA, gB, a3 int32
	var gC, gD, j6, gE, gF, cF, a4, a5, aw, ax, ay, az, aA, q, r, s int32
	var t, u, v, w, x, y, z, gG, gH, cG, cH, cI, cJ, cK, cL, aB int32
	var a6, ap, aq, aC, bB, a7, a8, a9, ba, bC, gI, gJ, bD, gK, gL, bE int32
	var gM, gN, gO, gP, gQ, gR, gS, j7, bF, bG, cM, cN, bH, bI, bJ, bK int32
	var gT, Z, aa, ab, ac, ad, ae, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, A, bL, g4, g5, bM, g6, g7, bb int32
	var j8 int64
	_, _, _, _, _ = hh, hn, hq, hx, ip
	g8 = m.G0
	b = g8 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cO = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g9
	j8 = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j8
	if l3 == 0 {
		goto ab
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bN < 0 {
		goto w
	}
	if bN == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 5437
	hn = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bo
	}
	c2 = ar + 4536
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	if l2 < 1 {
		goto bq
	}
	c3 = 2
br:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	if l2 < 1 {
		goto bs
	}
	c4 = ar + 21106
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4
	ho = m.G13
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, ar+104387, b)
	a = m.M
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bh == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	c7 = m.G1
	Fn1572(m, c7+5406, 92, c7+1155)
	a = m.M
	bb = 0
g:
	m.G0 = b + 128
	return bb
a:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bL == 0 {
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g4 {
		goto y
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g5
	if g5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
y:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bM == 0 {
		bb = A
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g6 {
		bb = A
		goto g
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g7
	if g7 != 0 {
		bb = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bb = A
	goto g
e:
	if Z == 0 {
		goto z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gU {
		goto z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gV
	if gV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gW {
		goto A
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gX
	if gX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if ab == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g0 {
		goto C
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g1
	if g1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ae == 0 {
		A = aa
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g2 {
		A = aa
		goto a
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g3
	if g3 != 0 {
		A = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	A = aa
	goto a
ae:
	if 1073741823 < cM {
		Z = bF
		aa = bG
		ab = bH
		ac = bI
		ad = bJ
		ae = bK
		goto e
	}
	gT = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gT
	if gT != 0 {
		Z = bF
		aa = bG
		ab = bH
		ac = bI
		ad = bJ
		ae = bK
		goto e
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	Z = bF
	aa = bG
	ab = bH
	ac = bI
	ad = bJ
	ae = bK
	goto e
h:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC == 0 {
		goto D
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gI {
		goto D
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gJ
	if gJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
D:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bD == 0 {
		goto E
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gK {
		goto E
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gL
	if gL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == 0 {
		goto F
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gM {
		goto F
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gN
	if gN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
F:
	if aq == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	if ap == 0 {
		goto H
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gQ {
		goto H
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gR
	if gR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	gS = m.G1
	Fn1572(m, gS+5406, bB, gS+1155)
	a = m.M
	if aC != 0 {
		goto bu
	}
	Z = a6
	aa = 0
	ab = a7
	ac = a8
	ad = a9
	ae = ba
	goto e
I:
	aB = 0
	a6 = cJ
	ap = aB
	aq = aB
	aC = cK
	bB = cL
	a7 = aB
	a8 = aB
	a9 = aB
	ba = aB
	goto h
J:
	cJ = 0
	cK = cH
	cL = cI
	goto I
K:
	cH = 0
	cI = cG
	goto J
af:
	cG = 94
	goto K
L:
	da = 0
	db = m.Env.PyObject_IsInstance(m, f, af)
	a = m.M
	if db != -1 {
		goto bv
	}
	aJ = af
	aK = da
	aL = 94
i:
	ak = 0
	q = ak
	r = aJ
	s = ak
	t = ak
	u = aK
	v = aL
	w = ak
	x = ak
	y = ak
	z = ak
b:
	gG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gG {
		a6 = q
		ap = s
		aq = t
		aC = u
		bB = v
		a7 = w
		a8 = x
		a9 = y
		ba = z
		goto h
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gH
	if gH != 0 {
		a6 = q
		ap = s
		aq = t
		aC = u
		bB = v
		a7 = w
		a8 = x
		a9 = y
		ba = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a6 = q
	ap = s
	aq = t
	aC = u
	bB = v
	a7 = w
	a8 = x
	a9 = y
	ba = z
	goto h
bw:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bx
	}
	hr = m.G17
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, c8, hs)
	a = m.M
	if ht == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c9 = Fn1574(m, bT)
	a = m.M
	if c9 == 0 {
		goto af
	}
	af = c9
	goto L
ag:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	c0 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[25])))
	bT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[26])))
	hm = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bT, hm)
	a = m.M
	if aD == bg {
		goto bw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		af = aD
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c1 + 1
	af = aD
	goto L
M:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = hk
	R = bS
	goto ag
ab:
	switch l2 + -1 {
	case 0:
		bR = 0
		goto ah
	case 1:
		goto by
	default:
		goto bn
	}
w:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bd == 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cU {
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cV
	if cV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
ac:
	ha = m.G1
	hb = Fn1613(m, l3, l1+l2<<2, b+96, b+88, l2, bN, ha+5437)
	a = m.M
	if hb < 0 {
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cR != 0 {
		bQ = cR
		goto bz
	}
	hc = m.G12
	cS = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cS {
		goto bA
	}
	hd = m.G12
	*(*int32)(unsafe.Add(a, uint32(hd))) = cS + 1
bA:
	cT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	bQ = cT
bz:
	if l2 != 0 {
		bS = bQ
		goto M
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if he != 0 {
		bS = bQ
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc + 5437
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc + 104795
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, bc+104387, b+64)
	a = m.M
	goto w
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cQ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cQ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	goto ac
bm:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto ad
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cX + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	if bR != 0 {
		f = bf
		R = bR
		goto ag
	}
	hi = m.G12
	cY = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < cY {
		goto bE
	}
	hj = m.G12
	*(*int32)(unsafe.Add(a, uint32(hj))) = cY + 1
bE:
	cZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cZ
	bS = cZ
	goto M
by:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	bR = be
	goto ah
bo:
	c2 = ar + 5039
	goto bp
bq:
	c3 = 1
	goto br
bs:
	c4 = ar + 104795
	goto bt
ai:
	ek = b + 100
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	h5 = m.G5
	h6 = m.G11
	h7 = m.G12
	el = base.B2i32(R == h7)
	cb = as
	cc = as
	i = as
	j = as
	k = as
aj:
	X = cb
	Y = cc
bG:
	C = 0
	h8 = Fn1626(m, p, ei, b+124, b+120, b+116, ej)
	a = m.M
	switch h8 + 1 {
	case 0:
		q = X
		r = p
		s = C
		t = C
		u = g
		v = 96
		w = i
		x = j
		y = Y
		z = k
		goto b
	case 1:
		goto bH
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Y == eo {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	h9 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[27])))
	ia = m.G5
	if aM != ia {
		goto bI
	}
	ib = m.G5
	if c != ib {
		goto j
	}
P:
	if el|(base.B2i32(R == h6)|base.B2i32(R == h5)) != 0 {
		eC = el
		goto ak
	}
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if eA <= eB {
		eC = eB
		goto ak
	}
	a4 = eA
	a5 = 97
k:
	q = c
	r = p
	s = a4
	t = 0
	u = g
	v = a5
	w = i
	x = j
	y = d
	z = k
	goto b
al:
	p = ag
	ei = 0
	ej = dl
	goto ai
am:
	cG = 117
	goto K
bv:
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
an:
	if db == 0 {
		goto bJ
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bK
	}
	cG = 95
	goto K
bJ:
	dq = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[25])))
	bY = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[28])))
	hF = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bY, hF)
	a = m.M
	if aF == 0 {
		goto bL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dr {
		ah = aF
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr + 1
	ah = aF
ao:
	du = m.Env.PyObject_IsInstance(m, f, ah)
	a = m.M
	if du != -1 {
		goto bM
	}
	aJ = ah
	aK = da
	aL = 117
	goto i
bK:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	hu = m.G5
	if f == hu {
		df = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = df + 14935
		hv = m.G4
		hw = *(*int32)(unsafe.Add(a, uint32(hv)))
		hx = m.Env.PyErr_Format(m, hw, df+104551, b+32)
		a = m.M
		cJ = de
		cK = g
		cL = 96
		goto I
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hy = m.G10
	hz = m.G1
	if dg == hy {
		goto bN
	}
	dh = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[29])))
	hA = m.G38
	if dg != hA {
		goto bO
	}
bN:
	di = m.Env.PyDict_Size(m, f)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if dj <= 1073741823 {
		goto bP
	}
	aE = f
	bW = di
	bX = 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if aE != 0 {
		p = aE
		ei = bW
		ej = bX
		goto ai
	}
	cH = g
	cI = 96
	goto J
bO:
	if dh == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	dl = 0
	ag = m.Env.PyObject_VectorcallMethod(m, dh, b+96, int32(-2147483647), dl)
	a = m.M
	if ag != 0 {
		goto bR
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dm
	cJ = dm
	cK = g
	cL = 96
	goto I
bP:
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj + dk
	aE = f
	bW = di
	bX = dk
	goto ap
l:
	aE = bi
	bW = bj
	bX = 0
	goto ap
bQ:
	hD = m.Env.PyObject_GetIter(m, f)
	a = m.M
	bi = hD
	bj = 0
	goto l
bR:
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hB = m.G32
	if dn == hB {
		goto al
	}
	hC = m.G37
	if dn == hC {
		goto al
	}
	bU = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	bV = 0
	do = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < do {
		bi = bU
		bj = bV
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dp
	if dp != 0 {
		bi = bU
		bj = bV
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	bi = bU
	bj = bV
	goto l
bL:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bS
	}
	hG = m.G17
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, ds, hH)
	a = m.M
	if hI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dt = Fn1574(m, bY)
	a = m.M
	if dt == 0 {
		goto am
	}
	ah = dt
	goto ao
bM:
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto aq
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	if du == 0 {
		goto ar
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(hJ)+87)))
	if hK&16 != 0 {
		goto ar
	}
	dx = 0
	o = m.Env.PyList_New(m, dx)
	a = m.M
	if o != 0 {
		goto bT
	}
	cH = dx
	cI = 118
	goto J
as:
	eg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eg {
		goto at
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eh
	if eh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
at:
	aI = 0
	q = aI
	r = o
	s = ee
	t = ef
	u = 0
	v = 118
	w = aI
	x = aI
	y = aI
	z = aI
	goto b
m:
	ee = 0
	ef = bm
	bo = bn
	goto as
ar:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if ed <= 1073741823 {
		goto bU
	}
	A = f
	goto a
bT:
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hL = m.G37
	if dy == hL {
		goto bV
	}
	hM = m.G32
	if dy != hM {
		goto bW
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	dz = 0
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		b1 = dz
		bk = dz
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
	dB = 0
	b1 = dB
	bk = dB
au:
	S = b1
	B = 0
av:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk != 0 {
		goto bX
	}
	hO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hP = m.G37
	dE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if hO != hP {
		goto bY
	}
	if dE <= S {
		goto n
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(hQ+S<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dF < 1073741824 {
		dH = dF
		b4 = b2
		goto aw
	}
	b5 = b2
ax:
	b6 = S + 1
	U = b5
bZ:
	if B == 0 {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	dS = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[25])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[30])))
	hV = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, hU, b7, hV)
	a = m.M
	if aG == 0 {
		goto b0
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dT + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	V = aG
b2:
	hZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h0 = m.G22
	if hZ == h0 {
		goto b3
	}
	aH = V
	ai = 0
	d0 = -2147483647
	d1 = b + 100
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	h1 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == 0 {
		ea = ai
		goto b5
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d2 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d2 + 1
b6:
	aj = m.Env.PyObject_Vectorcall(m, aH, d1, d0, W)
	a = m.M
	if ai == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
R:
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto ay
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto az
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d9
	if aj != 0 {
		goto b7
	}
	ea = d9
b5:
	ee = ea
	ef = 0
	bo = U
	goto as
bW:
	bZ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	dC = 118
	b0 = 0
	if bZ == b0 {
		aJ = o
		aK = b0
		aL = dC
		goto i
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hN)+112))
	if dD == 0 {
		aJ = o
		aK = b0
		aL = dC
		goto i
	}
	b1 = -1
	bk = dD
	goto au
b8:
	dP = 0
	if B == dP {
		goto b9
	}
	bm = 0
	bn = B
	goto m
n:
	dK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	if B == dM {
		A = o
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		A = o
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		A = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	A = o
	goto a
bX:
	dI = m.T0[bk].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if dI != 0 {
		b6 = S
		U = dI
		goto bZ
	}
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto n
	}
	hR = m.G27
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = Fn1625(m, dJ, hS)
	a = m.M
	if hT == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aw:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dH + 1
	b5 = b4
	goto ax
bY:
	if dE <= S {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(T+S<<2+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dG {
		b5 = b3
		goto ax
	}
	dH = dG
	b4 = b3
	goto aw
b9:
	aJ = o
	aK = dP
	aL = 118
	goto i
b0:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto aB
	}
	hW = m.G17
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dU, hX)
	a = m.M
	if hY != 0 {
		goto ca
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV
	bm = dV
	bn = U
	goto m
aB:
	b8 = Fn1574(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	if b8 != 0 {
		V = b8
		goto b2
	}
	bm = 0
	bn = U
	goto m
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
b3:
	bl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dW + 1
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dX {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dX + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		goto aC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	aH = bl
	ai = b9
	d0 = 2
	d1 = b + 96
	goto b4
b7:
	h2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(h2 <= ca) {
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = ca + 1
		h3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
		*(*int32)(unsafe.Add(a, uint32(h3+ca<<2))) = aj
		S = b6
		B = U
		goto av
	}
	h4 = m.Env.PyList_Append(m, o, aj)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eb {
		goto aD
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ec
	if ec != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	if h4 == 0 {
		S = b6
		B = U
		goto av
	}
	bm = aj
	bn = U
	goto m
bU:
	*(*int32)(unsafe.Add(a, uint32(f))) = ed + 1
	A = f
	goto a
d:
	q = c
	r = p
	s = 0
	t = aw
	u = g
	v = ax
	w = ay
	x = az
	y = d
	z = aA
	goto b
cd:
	aw = cF
	ax = 114
	ay = i
	az = j
	aA = k
	goto d
ce:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gi
	gj = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[25])))
	cD = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[30])))
	jY = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cD, jY)
	a = m.M
	if a2 == gi {
		goto cf
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gk {
		Q = a2
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gk + 1
	Q = a2
aE:
	j2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j3 = m.G22
	if j2 == j3 {
		goto cg
	}
	av = Q
	gs = 0
	gt = -2147483647
	gu = ek
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gs
	j4 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[31])))
	if ao != 0 {
		goto ci
	}
	gC = av
cj:
	q = c
	r = p
	s = 0
	t = gC
	u = g
	v = 114
	w = i
	x = j
	y = d
	z = k
	goto b
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		by = cy
		goto ck
	}
	f1 = cy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	by = f1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	ju = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[32])))
	jv = m.G5
	if aY != jv {
		goto cl
	}
	jw = m.G5
	if c != jw {
		goto o
	}
	a1 = by
S:
	if 1073741823 < a1 {
		goto aG
	}
	ge = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
cm:
	jT = m.G12
	if d == jT {
		goto aH
	}
	jU = m.G11
	if d == jU {
		goto aH
	}
	jV = m.G5
	if d != jV {
		goto cn
	}
aH:
	jW = m.G12
	gh = base.B2i32(d == jW)
co:
	if gh == 0 {
		X = c
		Y = d
		goto bG
	}
cp:
	goto ce
aI:
	if ez == 0 {
		goto aF
	}
	goto P
j:
	ev = 97
	E = m.Env.PyObject_RichCompare(m, c, aM, int32(2))
	a = m.M
	if E == 0 {
		aw = C
		ax = ev
		ay = i
		az = j
		aA = k
		goto d
	}
	ih = m.G12
	if E == ih {
		goto aJ
	}
	ii = m.G11
	if E == ii {
		goto aJ
	}
	ij = m.G5
	if E != ij {
		goto cq
	}
aJ:
	ik = m.G12
	ce = base.B2i32(E == ik)
cr:
	ew = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ew {
		goto aK
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ex
	if ex != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aK:
	ey = 0
	if ce < ey {
		a4 = ey
		a5 = ev
		goto k
	}
	ez = ce
	goto aI
bH:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aL
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if et <= 1073741823 {
		goto cs
	}
	Z = X
	aa = g
	ab = i
	ac = j
	ad = Y
	ae = k
	goto e
bI:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = m.G23
	if cd == ic {
		goto j
	}
	id = m.G24
	if cd != id {
		goto ct
	}
	if c == aM {
		goto P
	}
	goto j
ct:
	ie = m.G25
	if cd != ie {
		goto j
	}
	if c == aM {
		goto P
	}
	ig = m.Env.PyUnicode_Equal(m, c, aM)
	a = m.M
	ez = base.B2i32(ig != 0)
	goto aI
cs:
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eu
	bF = X
	bG = g
	cM = eu
	cN = g
	bH = i
	bI = j
	bJ = Y
	bK = k
	goto ae
cq:
	il = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	ce = il
	goto cr
ak:
	if eC == 0 {
		goto aF
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	if h == 0 {
		aw = C
		ax = 98
		ay = i
		az = j
		aA = k
		goto d
	}
	if i == 0 {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eF
	im = m.G5
	if d != im {
		goto cu
	}
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG + 14935
	in = m.G4
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eG+104551, b+48)
	a = m.M
	iq = m.G5
	fW = C
	fX = 100
	fY = j
	fZ = iq
	f0 = k
cv:
	q = c
	r = p
	s = 0
	t = fW
	u = g
	v = fX
	w = h
	x = fY
	y = fZ
	z = f0
	goto b
p:
	q = c
	r = p
	s = bw
	t = 0
	u = g
	v = bx
	w = h
	x = e
	y = d
	z = aP
	goto b
cu:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ir = m.G10
	is = m.G1
	if eH == ir {
		goto cw
	}
	eI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[29])))
	it = m.G38
	if eH != it {
		goto cx
	}
cw:
	eJ = m.Env.PyDict_Size(m, d)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if eK <= 1073741823 {
		goto cy
	}
	ch = eJ
	ci = 1
	aN = d
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	if aN != 0 {
		eQ = ch
		eR = ci
		cj = aN
		goto aN
	}
	J = C
	K = 100
	L = j
	N = k
c:
	fW = J
	fX = K
	fY = L
	fZ = d
	f0 = N
	goto cv
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	l = j
	n = k
	aO = cj
cz:
	ix = Fn1626(m, aO, eQ, b+112, b+120, b+108, eR)
	a = m.M
	switch ix + 1 {
	case 0:
		q = c
		r = p
		s = 0
		t = C
		u = g
		v = 100
		w = h
		x = l
		y = d
		z = n
		goto b
	case 1:
		goto cA
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if l == 0 {
		goto U
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eS {
		goto U
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eT
	if eT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eU
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == eU {
		goto V
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eV {
		goto V
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eW
	if eW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		br = ck
		goto cB
	}
	eX = ck + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	br = eX
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	iy = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[33])))
	iz = m.G5
	if aQ != iz {
		goto cC
	}
	iA = m.G5
	if e != iA {
		goto q
	}
	aX = br
W:
	if 1073741823 < aX {
		goto aO
	}
	fT = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	if fT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
cD:
	fU = 0
	fV = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[34])))
	jr = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[35])))
	js = m.Env.PyObject_SetItem(m, h, jq, jr)
	a = m.M
	if fU <= js {
		goto aP
	}
	bw = fU
	bx = 102
	goto p
aQ:
	eQ = 0
	eR = 0
	cj = al
	goto aN
cx:
	if eI == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	al = m.Env.PyObject_VectorcallMethod(m, eI, b+96, int32(-2147483647), int32(0))
	a = m.M
	if al != 0 {
		goto cF
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	J = eM
	K = 100
	L = j
	N = k
	goto c
cy:
	eL = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK + eL
	ch = eJ
	ci = eL
	aN = d
	goto aM
r:
	ch = 0
	ci = bp
	aN = bq
	goto aM
cE:
	iw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	bp = 0
	bq = iw
	goto r
cF:
	eN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iu = m.G32
	if eN == iu {
		goto aQ
	}
	iv = m.G37
	if eN == iv {
		goto aQ
	}
	cf = m.Env.PyObject_GetIter(m, al)
	a = m.M
	cg = 0
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		bp = cg
		bq = cf
		goto r
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		bp = cg
		bq = cf
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bp = cg
	bq = cf
	goto r
aP:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = e
	n = aP
	aO = jt
	goto cz
X:
	q = c
	r = p
	s = 0
	t = C
	u = g
	v = cx
	w = h
	x = e
	y = d
	z = aP
	goto b
aR:
	if fp == 0 {
		goto cG
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = i3
	goto W
q:
	fl = 101
	G = m.Env.PyObject_RichCompare(m, e, aQ, int32(2))
	a = m.M
	if G == 0 {
		cx = fl
		goto X
	}
	iY = m.G12
	if G == iY {
		goto aS
	}
	iZ = m.G11
	if G == iZ {
		goto aS
	}
	i0 = m.G5
	if G != i0 {
		goto cH
	}
aS:
	i1 = m.G12
	cs = base.B2i32(G == i1)
cI:
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fm {
		goto aT
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fn
	if fn != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	fo = 0
	if cs < fo {
		bw = fo
		bx = fl
		goto p
	}
	fp = cs
	goto aR
cA:
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		goto aU
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eZ
	if eZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e0 + 1
cJ:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	D = m.Env.PyObject_VectorcallMethod(m, iG, b+96, int32(-2147483647), e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e2 {
		goto aV
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	if e3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	aR = 106
	if D == at {
		J = at
		K = aR
		L = l
		N = n
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iI = m.G37
	if iH != iI {
		goto aW
	}
	iJ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, D)
	a = m.M
	if iJ == 0 {
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cm {
		e5 = cm
		goto cK
	}
	e4 = cm + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = e4
	e5 = e4
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	co = e5
	aS = D
cL:
	if 1073741823 < co {
		goto aX
	}
	e6 = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e6
	if e6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	am = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	if am == 0 {
		J = at
		K = aR
		L = l
		N = n
		goto c
	}
	iL = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[34])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e7 {
		e8 = cp
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e7 + 1
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[34])))
	e8 = iN
cM:
	iO = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(iO))) = e8
	F = m.Env.PyObject_RichCompare(m, aS, am, int32(2))
	a = m.M
	if F == 0 {
		J = at
		K = aR
		L = l
		N = n
		goto c
	}
	iP = m.G12
	if F == iP {
		goto aY
	}
	iQ = m.G11
	if F == iQ {
		goto aY
	}
	iR = m.G5
	if F != iR {
		goto cN
	}
aY:
	iS = m.G12
	cq = base.B2i32(F == iS)
cO:
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto aZ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aZ:
	fb = 0
	if cq < fb {
		J = fb
		K = aR
		L = l
		N = n
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto a0
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fe {
		goto a1
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ff
	if ff != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if cq != 0 {
		goto cP
	}
	bt = h
cQ:
	fk = 0
	iX = m.Env.PyDict_SetItem(m, g, c, bt)
	a = m.M
	if fk <= iX {
		cb = c
		cc = d
		i = bt
		j = l
		k = n
		goto aj
	}
	aw = fk
	ax = 109
	ay = bt
	az = l
	aA = n
	goto d
cC:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G23
	if cl == iB {
		goto q
	}
	iC = m.G24
	if cl != iC {
		goto cR
	}
	if e == aQ {
		aX = br
		goto W
	}
	goto q
cR:
	iD = m.G25
	if cl != iD {
		goto q
	}
	if e == aQ {
		aX = br
		goto W
	}
	iE = m.Env.PyUnicode_Equal(m, e, aQ)
	a = m.M
	fp = base.B2i32(iE != 0)
	goto aR
aW:
	cn = m.Env.PySequence_List(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	if cn == 0 {
		J = at
		K = aR
		L = l
		N = n
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(D)))
	co = iK
	aS = cn
	goto cL
cN:
	iT = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	cq = iT
	goto cO
cP:
	cr = 0
	bs = m.Env.PySet_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	fg = 107
	if bs == cr {
		J = cr
		K = fg
		L = l
		N = n
		goto c
	}
	fh = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[35])))
	iW = m.Env.PySet_Add(m, bs, iV)
	a = m.M
	if iW < fh {
		J = fh
		K = fg
		L = l
		N = n
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto a2
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bt = bs
	goto cQ
cH:
	i2 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cs = i2
	goto cI
cG:
	i4 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[37])))
	i5 = m.G5
	if aT != i5 {
		goto cS
	}
	i6 = m.G5
	if e != i6 {
		goto s
	}
	aU = 1
t:
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto a3
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aU != 0 {
		goto cD
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fw
	fx = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[25])))
	cv = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[30])))
	jh = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cv, jh)
	a = m.M
	if aV == fw {
		goto cT
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fy {
		I = aV
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fy + 1
	I = aV
a4:
	jl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jm = m.G22
	if jl == jm {
		goto cU
	}
	au = I
	fF = 0
	fG = ek
	fH = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fF
	jn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[31])))
	if an != 0 {
		goto cW
	}
	fP = au
cX:
	q = c
	r = p
	s = 0
	t = fP
	u = g
	v = 104
	w = h
	x = e
	y = d
	z = aP
	goto b
cY:
	jf = m.Env.PyUnicode_Equal(m, e, aT)
	a = m.M
	aU = base.B2i32(jf != 0)
	goto t
s:
	fq = 101
	H = m.Env.PyObject_RichCompare(m, e, aT, int32(2))
	a = m.M
	if H == 0 {
		cx = fq
		goto X
	}
	ja = m.G12
	if H == ja {
		goto a5
	}
	jb = m.G11
	if H == jb {
		goto a5
	}
	jc = m.G5
	if H != jc {
		goto cZ
	}
a5:
	jd = m.G12
	cu = base.B2i32(H == jd)
c0:
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fr {
		goto a6
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fs
	if fs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a6:
	ft = 0
	if cu < ft {
		bw = ft
		bx = fq
		goto p
	}
	aU = cu
	goto t
cS:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i7 = m.G23
	if ct == i7 {
		goto s
	}
	i8 = m.G24
	if ct != i8 {
		goto c1
	}
	if e != aT {
		goto s
	}
	aU = 1
	goto t
c1:
	i9 = m.G25
	if ct != i9 {
		goto s
	}
	if e != aT {
		goto cY
	}
	aU = 1
	goto t
cZ:
	je = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	cu = je
	goto c0
a7:
	cx = 104
	goto X
cT:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto c2
	}
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fz, jj)
	a = m.M
	if jk == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fA = Fn1574(m, cv)
	a = m.M
	if fA == 0 {
		goto a7
	}
	I = fA
	goto a4
cU:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	cw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fB + 1
c3:
	fC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fC {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fC + 1
c4:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fD {
		goto a8
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fE
	if fE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a8:
	au = cw
	fF = bu
	fG = b + 96
	fH = 2
	goto cV
c5:
	fQ = 0
	jp = m.Env.PyObject_SetItem(m, h, e, aW)
	a = m.M
	if fQ <= jp {
		goto c6
	}
	bw = fQ
	bx = 104
	goto p
cW:
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fI + 1
c7:
	jo = m.Env.PyObject_Vectorcall(m, au, fG, fH, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jo
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bv == 0 {
		goto Y
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fJ {
		goto Y
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fK
	if fK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fL {
		goto a9
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fM
	if fM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a9:
	fN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fN {
		goto ba
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fO
	if fO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		goto c5
	}
	fP = 0
	goto cX
c6:
	fR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fR {
		goto bb
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fS
	if fS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aP
bc:
	if f6 == 0 {
		goto c8
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = jG
	goto S
o:
	f2 = 111
	O = m.Env.PyObject_RichCompare(m, c, aY, int32(2))
	a = m.M
	if O == 0 {
		aw = C
		ax = f2
		ay = i
		az = j
		aA = k
		goto d
	}
	jB = m.G12
	if O == jB {
		goto bd
	}
	jC = m.G11
	if O == jC {
		goto bd
	}
	jD = m.G5
	if O != jD {
		goto c9
	}
bd:
	jE = m.G12
	cA = base.B2i32(O == jE)
da:
	f3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f3 {
		goto be
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f4
	if f4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
be:
	f5 = 0
	if cA < f5 {
		a4 = f5
		a5 = f2
		goto k
	}
	f6 = cA
	goto bc
cl:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jx = m.G23
	if cz == jx {
		goto o
	}
	jy = m.G24
	if cz != jy {
		goto db
	}
	if c == aY {
		a1 = by
		goto S
	}
	goto o
db:
	jz = m.G25
	if cz != jz {
		goto o
	}
	if c == aY {
		a1 = by
		goto S
	}
	jA = m.Env.PyUnicode_Equal(m, c, aY)
	a = m.M
	f6 = base.B2i32(jA != 0)
	goto bc
c9:
	jF = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cA = jF
	goto da
c8:
	jH = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[38])))
	jI = m.G5
	if aZ != jI {
		goto dc
	}
	jJ = m.G5
	if c != jJ {
		goto u
	}
	a0 = 1
v:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto bf
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bf:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gd
	if a0 == gd {
		goto cp
	}
	goto cm
dd:
	jS = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	a0 = base.B2i32(jS != 0)
	goto v
u:
	f7 = 111
	P = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if P == 0 {
		aw = C
		ax = f7
		ay = i
		az = j
		aA = k
		goto d
	}
	jN = m.G12
	if P == jN {
		goto bg
	}
	jO = m.G11
	if P == jO {
		goto bg
	}
	jP = m.G5
	if P != jP {
		goto de
	}
bg:
	jQ = m.G12
	cC = base.B2i32(P == jQ)
df:
	f8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f8 {
		goto bh
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f9
	if f9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bh:
	ga = 0
	if cC < ga {
		a4 = ga
		a5 = f7
		goto k
	}
	a0 = cC
	goto v
dc:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = m.G23
	if cB == jK {
		goto u
	}
	jL = m.G24
	if cB != jL {
		goto dg
	}
	if c != aZ {
		goto u
	}
	a0 = 1
	goto v
dg:
	jM = m.G25
	if cB != jM {
		goto u
	}
	if c != aZ {
		goto dd
	}
	a0 = 1
	goto v
de:
	jR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	cC = jR
	goto df
cn:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gf <= gg {
		gh = gg
		goto co
	}
	a4 = gf
	a5 = 111
	goto k
Z:
	goto cd
cf:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto dh
	}
	jZ = m.G17
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, gl, j0)
	a = m.M
	if j1 == 0 {
		cF = C
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	gm = Fn1574(m, cD)
	a = m.M
	if gm == 0 {
		cF = C
		goto Z
	}
	Q = gm
	goto aE
cg:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gn {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gn + 1
di:
	gp = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gp {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gp + 1
dj:
	gq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gq {
		goto bi
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gr
	if gr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bi:
	av = cE
	gs = bz
	gt = 2
	gu = b + 96
	goto ch
dk:
	gD = 0
	j6 = m.Env.PyDict_SetItem(m, g, c, a3)
	a = m.M
	if j6 < gD {
		cF = gD
		goto Z
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gE {
		goto bj
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gF
	if gF != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cb = c
	cc = d
	goto aj
ci:
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gv + 1
dl:
	j5 = m.Env.PyObject_Vectorcall(m, av, gu, gt, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j5
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto aa
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gw {
		goto aa
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gx
	if gx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gy {
		goto bk
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gz
	if gz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bk:
	gA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gA {
		goto bl
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gB
	if gB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bl:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a3 != 0 {
		goto dk
	}
	gC = 0
	goto cj
bu:
	j7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	bF = a6
	bG = 0
	cM = j7
	cN = aC
	bH = a7
	bI = a8
	bJ = a9
	bK = ba
	goto ae
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, gY, b, cn, aP, co, bo, cp, bp, cq, bq, cr, gZ, g0, br, cs int32
	var bs, ct, bt, cu, aQ, g1, g2, g3, g4, g5, cv, cw, bu, bv, g6, bw int32
	var bx, O, P, g7, g8, g9, ha, cx, hb, cy, cz, k, c, hc, cA, hd int32
	var he, Q, cB, cC, hf, hg, cD, hh, cE, hi, hj, C, cF, hk, hl, cG int32
	var by, cH, cI, hm, cJ, hn, cK, ho, hp, R, bz, cL, cM, hq, hr, cN int32
	var hs, cO, ht, hu, S, cP, cQ, hv, hw, cR, hx, cS, hy, hz, T, cT int32
	var cU, bA, hA, hB, U, hC, hD, hE, cV, hF, bB, hG, ap, cW, cX, hH int32
	var hI, hJ, hK, hL, cY, D, cZ, hM, c0, c1, c2, hN, hO, l, c3, c4 int32
	var hP, c5, hQ, hR, c6, c7, aR, c8, hS, bC, aS, c9, hT, da, bD, db int32
	var dc, aq, hU, hV, hW, hX, hY, dd, hZ, de, df, h0, h1, h2, h3, aT int32
	var dg, aU, dh, bE, di, dj, bF, dk, dl, ar, as, at, dm, dn, h4, o int32
	var do, dp, h5, dq, h6, aV, E, h7, V, h8, au, h9, ia, ib, dr, ds int32
	var dt, du, dv, dw, t, u, v, ic, dx, id, bG, dy, dz, dA, ie, bH int32
	var dB, dC, dD, ig, dE, ih, dF, ii, bI, dG, ij, av, aw, dH, dI, bJ int32
	var bK, dJ, dK, B, aW, F, aX, p, dL, dM, dN, dO, bL, ik, dP, il int32
	var dQ, im, in, io, dR, bM, ip, dS, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, aY, dT, r, iB, dU, iC, dV, iD, iE, n, iF, bN, iG int32
	var dW, dX, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, aZ, iS, iT int32
	var a0, bO, dY, s, dZ, iU, iV, d0, d1, iW, iX, iY, d2, d3, d4, d5 int32
	var ax, d6, d7, d8, d9, ea, eb, iZ, i0, ay, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, a1, e, f, d, i1, el, i2, em, i3, i4, W, en, eo int32
	var ep, i5, i6, eq, i7, er, i8, i9, G, ja, jb, es, et, eu, ev, ew int32
	var ex, jc, ey, jd, je, ez, jf, eA, jg, eB, jh, ji, q, jj, eC, eD int32
	var jk, jl, jm, jn, eE, jo, az, eF, eG, eH, jp, bP, jq, aA, eI, eJ int32
	var jr, js, jt, eK, w, ju, jv, bQ, bR, eL, eM, eN, eO, eP, aB, X int32
	var eQ, H, eR, eS, eT, eU, jw, eV, jx, eW, jy, jz, eX, eY, eZ, e0 int32
	var jA, bS, jB, aC, e1, e2, jC, jD, jE, e3, x, jF, jG, bT, bU, e4 int32
	var e5, e6, e7, e8, aD, Y, e9, I, fa, fb, fc, fd, jH, fe, jI, ff int32
	var jJ, jK, fg, fh, fi, jL, fj, jM, fk, jN, jO, fl, jP, fm, jQ, fn int32
	var jR, jS, Z, fo, fp, jT, jU, fq, jV, fr, jW, jX, fs, jY, ft, jZ int32
	var fu, j0, j1, aa, fv, fw, j2, fx, j3, bV, j4, aE, fy, fz, j5, j6 int32
	var j7, fA, y, j8, j9, bW, bX, fB, fC, fD, fE, fF, aF, ab, fG, J int32
	var fH, fI, fJ, fK, ka, fL, kb, fM, kc, kd, fN, fO, fP, ke, fQ, kf int32
	var fR, kg, kh, ac, fS, fT, ki, fU, kj, bY, kk, aG, fV, fW, kl, km int32
	var kn, fX, z, ko, kp, bZ, b0, fY, fZ, f0, f1, f2, aH, ad, f3, K int32
	var f4, f5, f6, f7, kq, f8, kr, f9, ks, kt, ga, gb, gc, ae, af, ag int32
	var gd, ge, gf, ah, ai, a2, b1, b2, gg, gh, ku, kv, kw, kx, ky, gi int32
	var aI, gj, aJ, b3, b4, b5, b6, b7, gk, gl, b8, b9, ca, aK, cb, gm int32
	var gn, gp, gq, gr, a3, gs, gt, cc, cd, ce, cf, cg, a4, a5, a6, a7 int32
	var a8, gu, gv, L, A, aj, ak, gw, gx, aL, N, aM, a9, ba, bb, bc int32
	var bd, gy, gz, ch, ci, cj, ck, cl, gA, be, gB, gC, bf, bg, gD, g int32
	var h, i, j, gE, al, am, an, ao, gF, gG, gH, gI, gJ, gK, bh, gL int32
	var gM, bi, gN, gO, bj, gP, gQ, aN, bk, kz, kA, kB, bl, gR, gS, bm int32
	var gT, gU, bn, gV, gW, gX, aO int32
	var kC, kD int64
	var kE float64
	_, _, _, _, _ = g3, hX, h2, ky, kB
	cm = 0
	gY = m.G0
	b = gY - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cn = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kD
	if l3 == cm {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto h
	}
	if aP == 0 {
		goto M
	}
	co = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 36432
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 21106
	g1 = m.G13
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, aQ+104387, b+48)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bm == 0 {
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gT {
		goto p
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gU
	if gU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bn == 0 {
		goto q
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gV {
		goto q
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gW
	if gW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	gX = m.G1
	Fn2171(m, gX+36405, 172, gX+1602)
	a = m.M
	aO = 0
j:
	m.G0 = b + 144
	return aO
h:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bl == 0 {
		goto i
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		goto i
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gS
	if gS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk + 36432
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk + 21106
	kz = m.G13
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, bk+104387, b+80)
	a = m.M
	goto h
aY:
	aN = P + 2
	goto d
aZ:
	aN = P + 3
	goto d
a0:
	aN = l2 + bv
	goto d
k:
	hb = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[41])))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cA == 0 {
		goto a1
	}
	hd = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	Q = hd
a2:
	if Q != 0 {
		goto a3
	}
	gC = 186
a4:
	bf = 0
	bg = gC
r:
	gD = 0
	g = bf
	h = gD
	i = gD
	j = bg
a:
	gE = m.G1
	Fn2171(m, gE+36405, j, gE+1602)
	a = m.M
	al = g
	am = h
	an = i
	ao = 0
P:
	if al == 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gH {
		goto t
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gI
	if gI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gN {
		goto w
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gO
	if gO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj == 0 {
		aO = ao
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gP {
		aO = ao
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gQ
	if gQ != 0 {
		aO = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aO = ao
	goto j
Q:
	cv = 3
	cw = l2 & cv
	if cw == cv {
		bx = l2
		goto a5
	}
	bu = b + 104 + l2<<2
	bv = 0
a6:
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if g6 == 0 {
		goto a0
	}
	bw = bv + 1
	if cw^bw != 3 {
		bu = bu + 4
		bv = bw
		goto a6
	}
	bx = l2 + bw
a5:
	if uint32(l2) < 3 {
		goto k
	}
	O = b + 104 + bx<<2
	P = bx
a7:
	g7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if g7 == 0 {
		aN = P
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if g8 != 0 {
		goto a8
	}
	aN = P + 1
	goto d
aV:
	g4 = m.G1
	g5 = Fn2280(m, l3, co, b+128, b+104, l2, aP, g4+36432)
	a = m.M
	if g5 < 0 {
		goto h
	}
	goto Q
M:
	if l2 != 3 {
		goto aX
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cs + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ct + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	goto k
N:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cr + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	gZ = m.G1
	g0 = Fn2280(m, l3, co, b+128, b+104, l2, aP, gZ+36432)
	a = m.M
	if g0 < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto Q
O:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cq + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto N
aW:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	goto O
a8:
	g9 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if g9 == 0 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if ha == 0 {
		goto aZ
	}
	cx = P + 4
	if cx != 3 {
		O = O + 16
		P = cx
		goto a7
	}
	goto k
a1:
	he = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	Q = he
	goto a2
a3:
	cB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cB {
		goto R
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC
	if cC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	hf = m.G5
	if Q == hf {
		goto e
	}
	hg = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[41])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cE == 0 {
		goto bf
	}
	hi = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	C = hi
bg:
	if C != 0 {
		goto bh
	}
	gC = 187
	goto a4
S:
	g = be
	h = be
	i = be
	j = gB
	goto a
T:
	be = gA
	gB = 194
	goto S
x:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	g = ci
	h = cj
	i = ck
	j = cl
	goto a
U:
	gy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gy {
		g = ba
		h = bb
		i = bc
		j = bd
		goto a
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gz
	if gz != 0 {
		g = ba
		h = bb
		i = bc
		j = bd
		goto a
	}
	ch = a9
	ci = ba
	cj = bb
	ck = bc
	cl = bd
	goto x
f:
	a9 = aL
	ba = N
	bb = N
	bc = N
	bd = aM
	goto U
l:
	if L == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gx
	if gx != 0 {
		g = ak
		h = A
		i = A
		j = aj
		goto a
	}
	ch = L
	ci = ak
	cj = A
	ck = A
	cl = aj
	goto x
W:
	gu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gu {
		L = a4
		A = a6
		aj = a7
		ak = a8
		goto l
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gv
	if gv != 0 {
		L = a4
		A = a6
		aj = a7
		ak = a8
		goto l
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	L = a4
	A = a6
	aj = a7
	ak = a8
	goto l
X:
	if cd == 0 {
		L = cc
		A = ce
		aj = cf
		ak = cg
		goto l
	}
	a4 = cc
	a5 = cd
	a6 = ce
	a7 = cf
	a8 = cg
	goto W
Y:
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gs {
		goto Z
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gt
	if gt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	cc = gm
	cd = gp
	ce = gr
	cf = gq
	cg = gn
	goto X
aa:
	if cb == 0 {
		cc = b8
		cd = b9
		ce = aK
		cf = ca
		cg = aK
		goto X
	}
	gm = b8
	gn = aK
	gp = b9
	gq = ca
	gr = aK
	a3 = cb
	goto Y
y:
	gk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gk {
		goto ab
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gl
	if gl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	b8 = b3
	b9 = b4
	ca = b5
	aK = b6
	cb = b7
	goto aa
z:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto ac
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ku = Fn2294(m)
	a = m.M
	if ku != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	kv = m.G1
	kw = m.G26
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, kv+41674, b+32)
	a = m.M
bi:
	gi = 195
	aI = 0
	gj = m.G5
	if a2 == aI {
		b8 = aI
		b9 = aI
		ca = gi
		aK = gj
		cb = E
		goto aa
	}
	aJ = a2
	b3 = aI
	b4 = aI
	b5 = gi
	b6 = gj
	b7 = E
	goto y
c:
	a9 = ah
	ba = d
	bb = e
	bc = f
	bd = ai
	goto U
A:
	g = d
	h = e
	i = f
	j = 209
	goto a
B:
	g = d
	h = e
	i = f
	j = 210
	goto a
C:
	g = d
	h = e
	i = f
	j = 217
	goto a
D:
	g = d
	h = e
	i = f
	j = 219
	goto a
g:
	gd = m.G5
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	if ge <= 1073741823 {
		goto bj
	}
	al = ag
	am = ae
	an = af
	ao = gd
	goto P
e:
	hB = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < U {
		goto E
	}
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(hC))) = U + 1
	if U == 1073741823 {
		goto E
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = U + 2
	if 1073741821 < U {
		goto E
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = U + 3
E:
	cV = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[42])))
	bB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[43])))
	hG = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bB, hG)
	a = m.M
	if ap == 0 {
		goto bk
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		D = ap
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW + 1
	D = ap
ad:
	cZ = m.Env.PyObject_IsInstance(m, k, D)
	a = m.M
	hM = m.G5
	if cZ != -1 {
		goto bl
	}
	aL = D
	N = hM
	aM = 194
	goto f
bf:
	hj = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	C = hj
	goto bg
bh:
	cF = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[44])))
	cG = Fn2306(m, C, hl)
	a = m.M
	if !(cF <= cG) {
		by = 0
		aJ = C
		b3 = by
		b4 = by
		b5 = 187
		b6 = cF
		b7 = by
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto ae
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if cG != 0 {
		goto e
	}
	hm = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[45])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if cK == 0 {
		goto bm
	}
	ho = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	R = ho
bn:
	bz = 0
	if R != 0 {
		goto bo
	}
	bf = bz
	bg = 188
	goto r
bm:
	hp = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	R = hp
	goto bn
bo:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	hq = m.G5
	if R == hq {
		goto e
	}
	hr = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[46])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cO == 0 {
		goto bp
	}
	ht = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	S = ht
bq:
	if S != 0 {
		goto br
	}
	bf = bz
	bg = 189
	goto r
bp:
	hu = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	S = hu
	goto bq
br:
	cP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cP {
		goto ag
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cQ
	if cQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	hv = m.G5
	if S == hv {
		goto e
	}
	hw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[47])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if cS == 0 {
		goto bs
	}
	hy = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	T = hy
bt:
	if T != 0 {
		goto bu
	}
	bf = bz
	bg = 190
	goto r
bs:
	hz = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	T = hz
	goto bt
bu:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto ah
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	bA = 0
	hA = m.G5
	if T != hA {
		ae = bA
		af = bA
		ag = bA
		goto g
	}
	goto e
bk:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto bv
	}
	hH = m.G17
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.G5
	hK = m.Env.PyErr_GivenExceptionMatches(m, cX, hI)
	a = m.M
	if hK == 0 {
		gA = hJ
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	hL = m.G5
	cY = Fn2174(m, bB)
	a = m.M
	if cY == 0 {
		gA = hL
		goto T
	}
	D = cY
	goto ad
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if cZ == 0 {
		goto bw
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c2 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	l = m.Env.PyObject_VectorcallMethod(m, hO, b+128, int32(-2147483646), int32(0))
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	hP = m.G5
	if l != 0 {
		goto by
	}
	be = hP
	gB = 195
	goto S
b:
	i1 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[41])))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if em == 0 {
		goto bz
	}
	i3 = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	W = i3
bA:
	en = 204
	if W != 0 {
		goto bB
	}
	g = d
	h = e
	i = f
	j = en
	goto a
bw:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(dF)+64))
	bI = m.G5
	if ii == 0 {
		e = bI
		f = bI
		d = bI
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dG + 1
bC:
	ij = m.G22
	if dF == ij {
		goto bD
	}
	B = 0
	aW = b + 132
	F = k
	aX = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	p = Fn2168(m, F, aW, aX)
	a = m.M
	if B == 0 {
		goto G
	}
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto G
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dN {
		goto ak
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dO
	if dO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	bL = m.G5
	if p != 0 {
		goto bE
	}
	g = bL
	h = bL
	i = bL
	j = 197
	goto a
by:
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hQ = m.G32
	if c5 == hQ {
		goto bF
	}
	hR = m.G37
	if c5 != hR {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if c6 != 3 {
		aq = c6
		goto al
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c8 {
		bC = c7
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c8 + 1
	hS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = hS
bH:
	aS = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c9 {
		da = bC
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c9 + 1
	hT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	da = hT
bI:
	bD = *(*int32)(unsafe.Add(a, uint32(da)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bD)))
	if db <= 1073741823 {
		dj = db
		bF = bD
		dk = aS
		dl = aR
		goto am
	}
	ar = bD
	as = aS
	at = aR
an:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		t = ar
		u = as
		v = at
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn == 0 {
		dt = l
		du = ar
		dv = as
		dw = at
		goto ao
	}
	t = ar
	u = as
	v = at
m:
	ic = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < dx {
		e = t
		f = u
		d = v
		goto b
	}
	id = m.G5
	bG = dx + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = bG
	if bG != 0 {
		dA = bG
		goto bJ
	}
	dy = m.G5
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		e = t
		f = u
		d = v
		goto b
	}
	dA = dz
bJ:
	ie = m.G5
	bH = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = bH
	if bH != 0 {
		dD = bH
		goto bK
	}
	dB = m.G5
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		e = t
		f = u
		d = v
		goto b
	}
	dD = dC
bK:
	ig = m.G5
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = dE
	if dE != 0 {
		e = t
		f = u
		d = v
		goto b
	}
	ih = m.G5
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	e = t
	f = u
	d = v
	goto b
ao:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	t = du
	u = dv
	v = dw
	goto m
bG:
	h4 = m.G5
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if o != 0 {
		goto bL
	}
	aL = l
	N = h4
	aM = 195
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(bF))) = dj + 1
	ar = bF
	as = dk
	at = dl
	goto an
bM:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dg {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dg + 1
bN:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dh {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dh + 1
bO:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	di = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741824 <= di {
		ar = bE
		as = aU
		at = aT
		goto an
	}
	dj = di
	bF = bE
	dk = aU
	dl = aT
	goto am
al:
	if aq < 4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	hU = m.G1
	hV = m.G26
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, hU+104471, b)
	a = m.M
	hY = m.G5
	aL = l
	N = hY
	aM = 195
	goto f
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dc == 3 {
		goto bM
	}
	aq = dc
	goto al
bP:
	dd = 195
	hZ = m.G5
	if aq < 0 {
		aL = l
		N = hZ
		aM = dd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	de = m.G1
	if aq == 1 {
		goto bQ
	}
	df = 21106
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = de + df
	h0 = m.G26
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, de+41674, b+16)
	a = m.M
	h3 = m.G5
	aL = l
	N = h3
	aM = dd
	goto f
bQ:
	df = 104795
	goto bR
bL:
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	h5 = m.G1
	dq = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(h6)+112))
	E = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E == 0 {
		a2 = dq
		b1 = h5 + 21106
		b2 = 0
		goto z
	}
	h7 = m.G1
	V = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if V == 0 {
		a2 = dq
		b1 = h7 + 104795
		b2 = 1
		goto z
	}
	h8 = m.G1
	au = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if au == 0 {
		a2 = V
		b1 = h8 + 21106
		b2 = 2
		goto z
	}
	h9 = m.T0[aV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ia = Fn2298(m, h9, 3)
	a = m.M
	ib = m.G5
	if !(0 <= ia) {
		aJ = V
		b3 = o
		b4 = au
		b5 = 195
		b6 = ib
		b7 = E
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		t = au
		u = V
		v = E
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		t = au
		u = V
		v = E
		goto m
	}
	dt = o
	du = au
	dv = V
	dw = E
	goto ao
bD:
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dI + 1
bT:
	bJ = 2
	bK = b + 128
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		B = aw
		aW = bK
		F = av
		aX = bJ
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		B = aw
		aW = bK
		F = av
		aX = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	B = aw
	aW = bK
	F = av
	aX = bJ
	goto F
bE:
	ik = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < dP {
		goto aq
	}
	il = m.G5
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = dQ
	if dQ != 0 {
		goto aq
	}
	im = m.G5
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aq:
	in = *(*int32)(unsafe.Add(a, uint32(p)+4))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in)+87)))
	dR = m.G5
	if io&16 != 0 {
		e = dR
		f = dR
		d = p
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ip = m.G25
	if bM != ip {
		goto bU
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		r = k
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
	r = k
ar:
	iB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[49])))
	iC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dV == 0 {
		goto bV
	}
	iD = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, p, dU)
	a = m.M
	n = iD
bW:
	iF = m.G5
	if n != 0 {
		goto bX
	}
	d6 = 0
	d7 = iF
bY:
	a4 = d6
	a5 = r
	a6 = d7
	a7 = 199
	a8 = p
	goto W
bU:
	iq = m.G24
	if bM != iq {
		goto bZ
	}
	ir = m.G24
	is = *(*int32)(unsafe.Add(a, uint32(ir)+44))
	it = m.T0[is].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aY = it
as:
	dT = m.G5
	if aY != 0 {
		r = aY
		goto ar
	}
	g = p
	h = dT
	i = dT
	j = 199
	goto a
bZ:
	iu = m.G23
	if bM == iu {
		iv = m.G23
		iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
		ix = m.T0[iw].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aY = ix
		goto as
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[50])))
	iA = m.Env.PyObject_Format(m, k, iz)
	a = m.M
	aY = iA
	goto as
bV:
	iE = m.Env.PyObject_GetAttr(m, p, dU)
	a = m.M
	n = iE
	goto bW
b0:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto au
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	iZ = m.G13
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	ay = Fn2168(m, i0, b+124, -2147483647)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	ee = 199
	ef = m.G5
	if ay != 0 {
		goto b1
	}
	g = p
	h = ef
	i = ef
	j = ee
	goto a
bX:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iG = m.G25
	if bN != iG {
		goto b2
	}
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if dW <= 1073741823 {
		goto b3
	}
	s = n
H:
	dZ = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	iY = m.G5
	d2 = 25
	d3 = 31
	d4 = 2
	d5 = 7
	ax = Fn2286(m, b+128, 4, iX+iW+38, d1<<(uint(d2)%32)>>(uint(d3)%32)+int32(uint32(d1)>>(uint(d4)%32))&d5|(d0<<(uint(d2)%32)>>(uint(d3)%32)+int32(uint32(d0)>>(uint(d4)%32))&d5))
	a = m.M
	if ax != 0 {
		goto b0
	}
	d6 = s
	d7 = iY
	goto bY
aw:
	if 1073741823 < bO {
		s = a0
		goto H
	}
	dY = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dY
	if dY != 0 {
		s = a0
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = a0
	goto H
b2:
	iH = m.G24
	if bN != iH {
		goto b4
	}
	iI = m.G24
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+44))
	iK = m.T0[iJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aZ = iK
ax:
	iS = m.G5
	if aZ != 0 {
		goto b5
	}
	gm = 0
	gn = p
	gp = r
	gq = 199
	gr = iS
	a3 = n
	goto Y
b3:
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	a0 = n
	bO = dX
	goto aw
b4:
	iL = m.G23
	if bN == iL {
		iM = m.G23
		iN = *(*int32)(unsafe.Add(a, uint32(iM)+44))
		iO = m.T0[iN].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aZ = iO
		goto ax
	}
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[50])))
	iR = m.Env.PyObject_Format(m, n, iQ)
	a = m.M
	aZ = iR
	goto ax
b5:
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = aZ
	bO = iT
	goto aw
b1:
	eg = 0
	Fn2204(m, ay, eg, eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	ei = m.G5
	if !(eh <= 1073741823) {
		g = p
		h = ei
		i = ei
		j = ee
		goto a
	}
	ej = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	ek = 199
	a1 = m.G5
	if ej == 0 {
		ch = ay
		ci = p
		cj = a1
		ck = a1
		cl = ek
		goto x
	}
	g = p
	h = a1
	i = a1
	j = ek
	goto a
bz:
	i4 = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	W = i4
	goto bA
bB:
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto ay
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	i5 = m.G5
	if W == i5 {
		goto az
	}
	i6 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[41])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if er == 0 {
		goto b6
	}
	i8 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	G = i8
b7:
	if G != 0 {
		goto b8
	}
	g = d
	h = e
	i = f
	j = en
	goto a
aA:
	jf = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[41])))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eB == 0 {
		goto b9
	}
	jh = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, eA)
	a = m.M
	q = jh
ca:
	if q != 0 {
		goto cb
	}
	g = d
	h = e
	i = f
	j = 208
	goto a
az:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[44])))
	ex = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[41])))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if ey == 0 {
		goto cc
	}
	jd = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, c, ex, ew)
	a = m.M
	ez = jd
cd:
	if 0 <= ez {
		goto aA
	}
	g = d
	h = e
	i = f
	j = 205
	goto a
b6:
	i9 = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	G = i9
	goto b7
b8:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[44])))
	es = Fn2306(m, G, jb)
	a = m.M
	if !(0 <= es) {
		ah = G
		ai = 204
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	if es == 0 {
		goto aA
	}
	goto az
cc:
	je = m.Env.PyObject_SetAttr(m, c, ex, ew)
	a = m.M
	ez = je
	goto cd
b9:
	ji = m.Env.PyObject_GetAttr(m, c, eA)
	a = m.M
	q = ji
	goto ca
cb:
	jj = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[44])))
	if q != eC {
		goto ce
	}
	az = 1
n:
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	if az == 0 {
		goto aD
	}
	eH = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[42])))
	bP = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[53])))
	jq = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jp, bP, jq)
	a = m.M
	if aA == 0 {
		goto cf
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eI {
		w = aA
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eI + 1
	w = aA
aE:
	ju = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jv = m.G22
	if ju == jv {
		goto cg
	}
	eP = b + 132
	aB = w
	X = 0
	eQ = -2147483646
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	H = Fn2168(m, aB, eP, eQ)
	a = m.M
	if X == 0 {
		goto I
	}
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eR {
		goto I
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eS
	if eS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto aF
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	if H == 0 {
		goto A
	}
	jw = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[47])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jx)+76))
	if eW == 0 {
		goto ci
	}
	jy = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, c, eV, H)
	a = m.M
	eX = jy
cj:
	if 0 <= eX {
		goto ck
	}
	ah = H
	ai = 209
	goto c
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jk = m.G24
	if eD != jk {
		goto cl
	}
	jl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if jl&-6 != 8 {
		az = 0
		goto n
	}
	jo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = base.B2i32(jo == 1)
	goto n
cl:
	jm = m.G23
	if eD == jm {
		kE = *(*float64)(unsafe.Add(a, uint32(q)+8))
		az = base.F64_eq(kE, float64(1))
		goto n
	}
	jn = m.Env.PyObject_RichCompare(m, q, eC, int32(2))
	a = m.M
	eE = Fn2307(m, jn)
	a = m.M
	if 0 <= eE {
		az = eE
		goto n
	}
	ah = q
	ai = 208
	goto c
aD:
	jP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[45])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if fn == 0 {
		goto cm
	}
	jR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	Z = jR
cn:
	if Z != 0 {
		goto co
	}
	g = d
	h = e
	i = f
	j = 214
	goto a
cf:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cp
	}
	jr = m.G17
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, eJ, js)
	a = m.M
	if jt == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	eK = Fn2174(m, bP)
	a = m.M
	if eK == 0 {
		goto A
	}
	w = eK
	goto aE
cg:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eL {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eL + 1
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eM {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eM + 1
cr:
	eN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eN {
		goto aG
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eO
	if eO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	eP = b + 128
	aB = bQ
	X = bR
	eQ = 3
	goto ch
ci:
	jz = m.Env.PyObject_SetAttr(m, c, eV, H)
	a = m.M
	eX = jz
	goto cj
ck:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto aH
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	e0 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[42])))
	bS = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[53])))
	jB = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jA, bS, jB)
	a = m.M
	if aC == 0 {
		goto cs
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		x = aC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1 + 1
	x = aC
aI:
	jF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jG = m.G22
	if jF == jG {
		goto ct
	}
	e8 = b + 132
	aD = x
	Y = 0
	e9 = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	I = Fn2168(m, aD, e8, e9)
	a = m.M
	if Y == 0 {
		goto J
	}
	fa = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fa {
		goto J
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fb
	if fb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	fc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if I == 0 {
		goto B
	}
	jH = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[46])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if ff == 0 {
		goto cv
	}
	jJ = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, I)
	a = m.M
	fg = jJ
cw:
	if 0 <= fg {
		goto cx
	}
	ah = I
	ai = 210
	goto c
cs:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cy
	}
	jC = m.G17
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, e2, jD)
	a = m.M
	if jE == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	e3 = Fn2174(m, bS)
	a = m.M
	if e3 == 0 {
		goto B
	}
	x = e3
	goto aI
ct:
	bT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < e4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = e4 + 1
cz:
	e5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < e5 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = e5 + 1
cA:
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	e8 = b + 128
	aD = bT
	Y = bU
	e9 = 3
	goto cu
cv:
	jK = m.Env.PyObject_SetAttr(m, c, fe, I)
	a = m.M
	fg = jK
	goto cw
cx:
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fh {
		goto aL
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fi
	if fi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	jL = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[45])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if fk == 0 {
		goto cB
	}
	jN = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, c, fj, d)
	a = m.M
	fl = jN
cC:
	if 0 <= fl {
		goto aD
	}
	g = d
	h = e
	i = f
	j = 211
	goto a
cB:
	jO = m.Env.PyObject_SetAttr(m, c, fj, d)
	a = m.M
	fl = jO
	goto cC
cm:
	jS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	Z = jS
	goto cn
co:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	jT = m.G5
	if Z != jT {
		goto cD
	}
	jU = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[45])))
	jV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(jV)+76))
	if fr == 0 {
		goto cE
	}
	jW = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, c, fq, d)
	a = m.M
	fs = jW
cF:
	if !(0 <= fs) {
		g = d
		h = e
		i = f
		j = 215
		goto a
	}
cD:
	jY = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[47])))
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fu == 0 {
		goto cG
	}
	j0 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, c, ft)
	a = m.M
	aa = j0
cH:
	if aa != 0 {
		goto cI
	}
	g = d
	h = e
	i = f
	j = 216
	goto a
cE:
	jX = m.Env.PyObject_SetAttr(m, c, fq, d)
	a = m.M
	fs = jX
	goto cF
cG:
	j1 = m.Env.PyObject_GetAttr(m, c, ft)
	a = m.M
	aa = j1
	goto cH
cI:
	fv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	j2 = m.G5
	if aa != j2 {
		goto o
	}
	fx = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[42])))
	bV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[53])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, j3, bV, j4)
	a = m.M
	if aE == 0 {
		goto cJ
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fy {
		y = aE
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fy + 1
	y = aE
aO:
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j9 = m.G22
	if j8 == j9 {
		goto cK
	}
	fF = b + 132
	aF = y
	ab = 0
	fG = -2147483646
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	J = Fn2168(m, aF, fF, fG)
	a = m.M
	if ab == 0 {
		goto K
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fH {
		goto K
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fI
	if fI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	fJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	if J == 0 {
		goto C
	}
	ka = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[47])))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kb)+76))
	if fM == 0 {
		goto cM
	}
	kc = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, c, fL, J)
	a = m.M
	fN = kc
cN:
	if 0 <= fN {
		goto cO
	}
	ah = J
	ai = 217
	goto c
o:
	ke = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[46])))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fR == 0 {
		goto cP
	}
	kg = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	ac = kg
cQ:
	if ac != 0 {
		goto cR
	}
	g = d
	h = e
	i = f
	j = 218
	goto a
cJ:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cS
	}
	j5 = m.G17
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, fz, j6)
	a = m.M
	if j7 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	fA = Fn2174(m, bV)
	a = m.M
	if fA == 0 {
		goto C
	}
	y = fA
	goto aO
cK:
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fB {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fB + 1
cT:
	fC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fC {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fC + 1
cU:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto aQ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aQ:
	fF = b + 128
	aF = bW
	ab = bX
	fG = 3
	goto cL
cM:
	kd = m.Env.PyObject_SetAttr(m, c, fL, J)
	a = m.M
	fN = kd
	goto cN
cO:
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto o
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto o
cP:
	kh = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	ac = kh
	goto cQ
cR:
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	ki = m.G5
	if ac != ki {
		ae = e
		af = f
		ag = d
		goto g
	}
	fU = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[42])))
	bY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[53])))
	kk = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kj, bY, kk)
	a = m.M
	if aG == 0 {
		goto cV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fV {
		z = aG
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fV + 1
	z = aG
aS:
	ko = *(*int32)(unsafe.Add(a, uint32(z)+4))
	kp = m.G22
	if ko == kp {
		goto cW
	}
	f2 = b + 132
	aH = z
	ad = 0
	f3 = -2147483646
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	K = Fn2168(m, aH, f2, f3)
	a = m.M
	if ad == 0 {
		goto L
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto L
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	f6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f6 {
		goto aT
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f7
	if f7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	if K == 0 {
		goto D
	}
	kq = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[46])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kr)+76))
	if f9 == 0 {
		goto cY
	}
	ks = m.T0[f9].(func(*base.Module, int32, int32, int32) int32)(m, c, f8, K)
	a = m.M
	ga = ks
cZ:
	if 0 <= ga {
		goto c0
	}
	ah = K
	ai = 219
	goto c
cV:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto c1
	}
	kl = m.G17
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, fW, km)
	a = m.M
	if kn == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fX = Fn2174(m, bY)
	a = m.M
	if fX == 0 {
		goto D
	}
	z = fX
	goto aS
cW:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fY + 1
c2:
	fZ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fZ + 1
c3:
	f0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f0 {
		goto aU
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	f2 = b + 128
	aH = bZ
	ad = b0
	f3 = 3
	goto cX
cY:
	kt = m.Env.PyObject_SetAttr(m, c, f8, K)
	a = m.M
	ga = kt
	goto cZ
c0:
	gb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gb {
		ae = e
		af = f
		ag = d
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gc
	if gc != 0 {
		ae = e
		af = f
		ag = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ae = e
	af = f
	ag = d
	goto g
bj:
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = ge + 1
	al = ag
	am = ae
	an = af
	ao = gf
	goto P
V:
	g = ak
	h = A
	i = A
	j = aj
	goto a
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ho, b, cH, hp, bo, cI, bT, cJ, bU, cK, hq, hr, bV, cL, bW, cM int32
	var bp, hs, ht, hu, hv, hw, cN, bX, bY, cO, hx, cP, cQ, bZ, ab, ac int32
	var hy, hz, hA, hB, cR, cS, bq, b0, i, cT, hC, cU, cV, ar, hD, b1 int32
	var hE, cW, cX, cY, cZ, c0, d, c1, hF, b2, hG, as, c2, c3, hH, hI int32
	var hJ, c4, B, hK, hL, b3, b4, c5, c6, c7, c8, at, ad, c9, da, db int32
	var dc, dd, de, df, dg, hM, hN, dh, j, di, dj, au, hO, hP, hQ, hR int32
	var dk, dl, hS, hT, hU, hV, dm, dn, do, br, dp, hW, dq, dr, Q, hX int32
	var hY, ds, dt, du, dv, N, dw, dx, hZ, av, h0, h1, h2, h3, h4, w int32
	var dy, dz, h5, h6, dA, aw, bs, dB, dC, dD, dE, dF, b5, h7, b6, bt int32
	var dG, ae, dH, dI, c, h8, h9, ia, ib, dJ, dK, dL, ic, b7, id, ax int32
	var dM, dN, ie, ig, ih, dO, ay, dP, ii, ij, dQ, b8, dR, ik, b9, il int32
	var az, dS, dT, im, in, io, dU, dV, ip, iq, bu, ir, is, aA, ca, dW int32
	var dX, dY, cb, R, dZ, it, iu, C, iv, iw, ix, iy, iz, cc, d0, d1 int32
	var d2, d3, d4, iA, cd, iB, aB, d5, d6, iC, iD, iE, d7, d8, iF, ce int32
	var iG, aC, d9, ea, iH, iI, iJ, eb, D, iK, ec, iL, ed, iM, iN, k int32
	var ee, ef, eg, eh, l, ei, iO, iP, ej, ek, el, em, bv, iQ, en, n int32
	var cf, bw, O, u, iR, iS, eo, iT, cg, ep, ch, eq, er, ci, cj, es int32
	var et, iU, iV, iW, eu, ev, ew, ex, iX, iY, ck, cl, ey, ez, eA, eB int32
	var eC, af, aD, eD, eE, eF, eG, eH, eI, eJ, eK, cm, ag, eL, eM, eN int32
	var iZ, i0, S, eO, eP, i1, cn, i2, i3, eQ, eR, aE, aF, co, eS, eT int32
	var E, i4, eU, i5, eV, i6, i7, y, eW, eX, eY, eZ, aG, i8, i9, cp int32
	var cq, e0, e1, e2, e3, ah, e4, aH, e5, e6, e7, e8, e9, fa, fb, fc int32
	var F, ja, fd, jb, fe, jc, jd, v, ff, fg, fh, fi, cr, aI, je, jf int32
	var cs, fj, fk, fl, fm, T, jg, jh, ji, ct, cu, fn, fo, fp, fq, U int32
	var fr, fs, ai, ft, jj, V, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var cv, fE, fF, fG, W, fH, aJ, aK, fI, fJ, fK, fL, fM, jk, bx, jl int32
	var z, fN, fO, jm, jn, jo, fP, fQ, fR, jp, jq, jr, fS, G, js, fT int32
	var jt, fU, ju, jv, A, fV, fW, fX, fY, aL, jw, jx, cw, cx, fZ, f0 int32
	var f1, f2, aj, f3, aM, f4, f5, f6, f7, f8, f9, ga, gb, H, jy, gc int32
	var jz, gd, jA, jB, o, ge, gf, gg, gh, jC, cy, jD, aN, gi, gj, jE int32
	var jF, jG, gk, I, jH, gl, jI, gm, jJ, jK, J, gn, gp, gq, gr, jL int32
	var jM, cz, cA, gs, gt, gu, gv, gw, ak, aO, gx, gy, cB, gz, gA, gB int32
	var gC, X, jN, jO, jP, cC, cD, gD, gE, gF, gG, gH, Y, gI, al, gJ int32
	var jQ, Z, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, cE, gU, gV, gW int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, gX, gY, a0, a1, a2 int32
	var a3, a4, p, q, r, s, t, cF, gZ, g0, am, an, ao, ap, aq, cG int32
	var by, bz, bA, g1, a5, a6, a7, a8, a9, ba, g2, g3, bb, bc, bd, be int32
	var bf, bB, bC, bD, bE, bF, bG, bH, g4, g5, bg, aa, bh, bi, bj, bk int32
	var g6, g7, bI, bJ, bK, bL, bM, g8, g9, e, f, g, h, ha, K, L int32
	var x, P, hb, hc, hd, he, bN, hf, hg, bO, hh, hi, bl, bP, jR, jS int32
	var jT, bQ, hj, hk, bR, hl, hm, hn, bm, bn int32
	var jU, bS int64
	_, _, _, _ = hu, hD, hX, jT
	ho = m.G0
	b = ho - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cH = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hp
	jU = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jU
	if l3 == 0 {
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto f
	}
	if bo == 0 {
		goto K
	}
	cI = l1 + l2<<2
	switch l2 {
	case 0:
		goto a4
	case 1:
		goto L
	case 2:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp + 68740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp + 21106
	hs = m.G13
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, bp+104387, b)
	a = m.M
g:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR == 0 {
		goto q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hl {
		goto q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hm
	if hm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	hn = m.G1
	Fn2460(m, hn+68689, 1806, hn+2690)
	a = m.M
	bm = 0
	bn = b
h:
	m.G0 = bn + 80
	return bm
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == 0 {
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hj {
		goto g
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hk
	if hk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 68740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 21106
	jR = m.G13
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, bP+104387, b+32)
	a = m.M
	goto f
a7:
	bl = ab + 2
	goto c
a8:
	bl = ab + 3
	goto c
i:
	cS = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[56])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[57])))
	if cT < 1 {
		goto M
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if hC != 12 {
		goto M
	}
	cU = m.G1
	cV = cT + -1
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[57]))) = cV
	ar = *(*int32)(unsafe.Add(a, uint32(cU+805924+cV<<2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	hD = m.Env.PyObject_Init(m, ar, bq)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	d = ar
a9:
	c1 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[59])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[60])))
	hG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hF, b2, hG)
	a = m.M
	if as == 0 {
		goto ba
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		B = as
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c2 + 1
	B = as
N:
	hK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hL = m.G22
	if hK == hL {
		goto bb
	}
	at = B
	ad = 0
	c9 = b + 68
	da = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	db = Fn2447(m, at, c9, da)
	a = m.M
	if ad == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
O:
	if db == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	dh = 0
	j = m.Env.PyObject_VectorcallMethod(m, hN, b+64, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if j != 0 {
		goto be
	}
	e = dh
	f = b
	g = d
	h = 1810
a:
	ha = m.G1
	Fn2460(m, ha+68689, h, ha+2690)
	a = m.M
	K = e
	L = 0
	x = f
	P = g
d:
	if K == 0 {
		goto t
	}
	hb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hb {
		goto t
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hc
	if hc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	hd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hd {
		goto Q
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = he
	if he != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bN == 0 {
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hf {
		goto u
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hg
	if hg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if bO == 0 {
		bm = L
		bn = x
		goto h
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hh {
		bm = L
		bn = x
		goto h
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hi
	if hi != 0 {
		bm = L
		bn = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bm = L
	bn = x
	goto h
R:
	cN = (2 - l2) & 3
	if cN == 0 {
		bZ = l2
		goto bf
	}
	bX = l2
	bY = b + 56 + l2<<2
	cO = cN
bg:
	hx = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hx == 0 {
		bl = bX
		goto c
	}
	cP = bX + 1
	cQ = cO + -1
	if cQ != 0 {
		bX = cP
		bY = bY + 4
		cO = cQ
		goto bg
	}
	bZ = cP
bf:
	if uint32(l2+1) < 3 {
		goto i
	}
	ab = bZ
	ac = b + 56 + bZ<<2
bh:
	hy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hy == 0 {
		bl = ab
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hz != 0 {
		goto bi
	}
	bl = ab + 1
	goto c
a4:
	hv = m.G1
	hw = Fn2662(m, l3, cI, b+64, b+56, l2, bo, hv+68740)
	a = m.M
	if hw < 0 {
		goto f
	}
	goto R
K:
	if l2 != 2 {
		goto a6
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cL {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cL + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	goto i
L:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	hq = m.G1
	hr = Fn2662(m, l3, cI, b+64, b+56, l2, bo, hq+68740)
	a = m.M
	if hr < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto R
a5:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cJ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	goto L
bi:
	hA = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hA == 0 {
		goto a7
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hB == 0 {
		goto a8
	}
	cR = ab + 4
	if cR != 2 {
		ab = cR
		ac = ac + 16
		goto bh
	}
	goto i
M:
	b1 = 0
	hE = *(*int32)(unsafe.Add(a, uint32(bq)+152))
	cW = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, bq, b1)
	a = m.M
	if cW != 0 {
		d = cW
		goto a9
	}
	cX = 1806
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < cZ {
		e = b1
		f = b
		g = cY
		h = cX
		goto a
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ + 1
	e = b1
	f = b
	g = c0
	h = cX
	goto a
s:
	e = 0
	f = b
	g = d
	h = 1809
	goto a
ba:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bn
	}
	hH = m.G17
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, c3, hI)
	a = m.M
	if hJ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c4 = Fn2463(m, b2)
	a = m.M
	if c4 == 0 {
		goto s
	}
	B = c4
	goto N
bb:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c6 + 1
bp:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	at = b3
	ad = b4
	c9 = b + 64
	da = 2
	goto bc
be:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hO = m.G12
	if au == hO {
		goto T
	}
	hP = m.G11
	if au == hP {
		goto T
	}
	hQ = m.G5
	if au != hQ {
		goto bq
	}
T:
	hR = m.G12
	dl = base.B2i32(au == hR)
br:
	if dl != 0 {
		goto bs
	}
	c = j
j:
	h8 = m.G12
	if c == h8 {
		goto U
	}
	h9 = m.G11
	if c == h9 {
		goto U
	}
	ia = m.G5
	if c != ia {
		goto bt
	}
U:
	ib = m.G12
	dK = base.B2i32(c == ib)
bu:
	if dK != 0 {
		goto bv
	}
	dL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[59])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[62])))
	id = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b7, id)
	a = m.M
	if ax == 0 {
		goto bw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		W = ax
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dM + 1
	W = ax
V:
	fH = m.Env.PySequence_Contains(m, W, b0)
	a = m.M
	if 0 <= fH {
		goto bx
	}
	aJ = W
	aK = 1818
W:
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fI {
		e = c
		f = b
		g = d
		h = aK
		goto a
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fJ
	if fJ != 0 {
		e = c
		f = b
		g = d
		h = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	e = c
	f = b
	g = d
	h = aK
	goto a
X:
	e = j
	f = b
	g = d
	h = 1812
	goto a
bq:
	dk = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if dk < 0 {
		goto X
	}
	dl = dk
	goto br
Y:
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g8 {
		e = bI
		f = bJ
		g = bK
		h = bM
		goto a
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9
	if g9 != 0 {
		e = bI
		f = bJ
		g = bK
		h = bM
		goto a
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	e = bI
	f = bJ
	g = bK
	h = bM
	goto a
k:
	if aa == 0 {
		goto v
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g6 {
		goto v
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g7
	if g7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	if bj == 0 {
		e = bg
		f = bh
		g = bi
		h = bk
		goto a
	}
	bI = bg
	bJ = bh
	bK = bi
	bL = bj
	bM = bk
	goto Y
Z:
	g4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g4 {
		bg = bB
		aa = bC
		bh = bD
		bi = bE
		bj = bF
		bk = bH
		goto k
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g5
	if g5 != 0 {
		bg = bB
		aa = bC
		bh = bD
		bi = bE
		bj = bF
		bk = bH
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	bg = bB
	aa = bC
	bh = bD
	bi = bE
	bj = bF
	bk = bH
	goto k
l:
	if be == 0 {
		bg = bb
		aa = bc
		bh = b
		bi = d
		bj = bd
		bk = bf
		goto k
	}
	bB = bb
	bC = bc
	bD = b
	bE = d
	bF = bd
	bG = be
	bH = bf
	goto Z
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g2 {
		bb = a5
		bc = a6
		bd = a7
		be = a8
		bf = a9
		goto l
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = g3
	if g3 != 0 {
		bb = a5
		bc = a6
		bd = a7
		be = a8
		bf = a9
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bb = a5
	bc = a6
	bd = a7
	be = a8
	bf = a9
	goto l
m:
	g1 = 0
	a5 = c
	a6 = g1
	a7 = by
	a8 = g1
	a9 = bz
	ba = bA
	goto w
aa:
	by = 0
	bz = 1819
	bA = o
	goto m
e:
	cG = 0
	if aq == cG {
		bb = am
		bc = cG
		bd = an
		be = ao
		bf = ap
		goto l
	}
	a5 = am
	a6 = cG
	a7 = an
	a8 = ao
	a9 = ap
	ba = aq
	goto w
b:
	cF = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gZ {
		am = q
		an = r
		ao = cF
		ap = s
		aq = t
		goto e
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g0
	if g0 != 0 {
		am = q
		an = r
		ao = cF
		ap = s
		aq = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	am = q
	an = r
	ao = cF
	ap = s
	aq = t
	goto e
n:
	if a0 != 0 {
		p = a0
		q = a1
		r = a2
		s = a3
		t = a4
		goto b
	}
	am = a1
	an = a2
	ao = 0
	ap = a3
	aq = a4
	goto e
x:
	gX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gX {
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aY
		a4 = aZ
		goto n
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gY
	if gY != 0 {
		a0 = aU
		a1 = aV
		a2 = aW
		a3 = aY
		a4 = aZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	a0 = aU
	a1 = aV
	a2 = aW
	a3 = aY
	a4 = aZ
	goto n
bs:
	hS = m.G12
	if j == hS {
		goto ab
	}
	hT = m.G11
	if j == hT {
		goto ab
	}
	hU = m.G5
	if j != hU {
		goto by
	}
ab:
	hV = m.G12
	dn = base.B2i32(j == hV)
bz:
	if dn != 0 {
		goto bA
	}
	c = j
	goto j
by:
	dm = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dm < 0 {
		goto X
	}
	dn = dm
	goto bz
bA:
	do = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[63])))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[64])))
	if dp < 1 {
		goto ac
	}
	hW = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if hW != 32 {
		goto ac
	}
	dq = m.G1
	dr = dp + -1
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[64]))) = dr
	Q = *(*int32)(unsafe.Add(a, uint32(dq+805924+dr<<2)+uint32(_consts[65])))
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = bS
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(Q))) = bS
	hX = m.Env.PyObject_Init(m, Q, br)
	a = m.M
	m.Env.PyObject_GC_Track(m, Q)
	a = m.M
	N = Q
bB:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = d
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dw + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dx + 1
bD:
	hZ = m.G2
	av = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[66])))
	h1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[67])))
	h2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[68])))
	h3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	h4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	w = Fn2805(m, h0, hZ+1237, h1, N, h2, h3, h4)
	a = m.M
	if w == 0 {
		aw = N
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h6 = m.G32
	if h5 != h6 {
		goto bE
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if dA <= 1073741823 {
		goto bF
	}
	ae = w
z:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		c = ae
		goto j
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		c = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ae
	goto j
ae:
	if 1073741823 < b6 {
		ae = bt
		goto z
	}
	dG = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		ae = bt
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ae = bt
	goto z
bE:
	dF = m.Env.PySequence_Tuple(m, w)
	a = m.M
	if dF != 0 {
		goto bG
	}
	b5 = 0
	aU = b5
	aV = j
	aW = b5
	aX = w
	aY = 1813
	aZ = b5
	goto x
bF:
	dE = dA + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dE
	b6 = dE
	bt = w
	goto ae
y:
	bs = 1813
	dB = m.G1
	Fn2460(m, dB+28225, bs, dB+2690)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dC <= 1073741823 {
		goto bH
	}
	e = j
	f = b
	g = d
	h = bs
	goto a
ac:
	hY = *(*int32)(unsafe.Add(a, uint32(br)+152))
	ds = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, br, 0)
	a = m.M
	if ds != 0 {
		N = ds
		goto bB
	}
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		aw = dt
		goto y
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	aw = dv
	goto y
bH:
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		e = j
		f = b
		g = d
		h = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	e = j
	f = b
	g = d
	h = bs
	goto a
bG:
	h7 = *(*int32)(unsafe.Add(a, uint32(w)))
	b6 = h7
	bt = dF
	goto ae
bt:
	dJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto bu
	}
	e = c
	f = b
	g = d
	h = 1817
	goto a
o:
	if aR == 0 {
		a0 = aP
		a1 = c
		a2 = aQ
		a3 = aS
		a4 = aT
		goto n
	}
	aU = aP
	aV = c
	aW = aQ
	aX = aR
	aY = aS
	aZ = aT
	goto x
bx:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto af
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	fM = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[59])))
	bx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[71])))
	jl = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bx, jl)
	a = m.M
	if fH != 1 {
		goto bI
	}
	if z == 0 {
		goto bJ
	}
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		H = z
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fN + 1
	H = z
ag:
	jy = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[72])))
	jz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if gd == 0 {
		goto bK
	}
	jA = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, H, gc)
	a = m.M
	o = jA
bL:
	if o != 0 {
		goto bM
	}
	ge = 0
	p = H
	q = c
	r = ge
	s = 1819
	t = ge
	goto b
bv:
	ay = Fn2657(m, c, -1, 1)
	a = m.M
	if ay != 0 {
		goto bN
	}
	e = c
	f = b
	g = d
	h = 1823
	goto a
bw:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto ah
	}
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dN, ig)
	a = m.M
	if ih != 0 {
		goto bO
	}
	e = c
	f = b
	g = d
	h = 1818
	goto a
ah:
	dO = Fn2463(m, b7)
	a = m.M
	if dO != 0 {
		W = dO
		goto V
	}
	e = c
	f = b
	g = d
	h = 1818
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bN:
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[73])))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ai:
	b8 = m.Env.PyObject_Size(m, c)
	a = m.M
	if ay != ij {
		goto bP
	}
	if b8 == 2 {
		goto bQ
	}
	if b8 != -1 {
		goto bR
	}
	e = c
	f = b
	g = d
	h = 1824
	goto a
A:
	ja = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[72])))
	jb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if fe == 0 {
		goto bS
	}
	jc = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, F, fd)
	a = m.M
	v = jc
bT:
	if v != 0 {
		goto bU
	}
	ff = 0
	p = F
	q = c
	r = ff
	s = 1825
	t = ff
	goto b
bP:
	dY = 1829
	switch b8 + 1 {
	case 0:
		e = c
		f = b
		g = d
		h = dY
		goto a
	default:
	case 2:
		goto bV
	}
bW:
	d8 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[59])))
	ce = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[71])))
	iG = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ce, iG)
	a = m.M
	if aC == 0 {
		goto bX
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		D = aC
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9 + 1
	D = aC
aj:
	iK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[72])))
	iL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if ed == 0 {
		goto bY
	}
	iM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, D, ec)
	a = m.M
	k = iM
bZ:
	if k != 0 {
		goto b0
	}
	ee = 0
	p = D
	q = c
	r = ee
	s = 1834
	t = ee
	goto b
bR:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dV
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iq
	bu = 1828
	ir = m.G26
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	aA = Fn2447(m, is, b+68, -2147483647)
	a = m.M
	if aA == dV {
		e = c
		f = b
		g = d
		h = bu
		goto a
	}
	ca = 0
	Fn2495(m, aA, ca, ca, ca)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		e = c
		f = b
		g = d
		h = bu
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		e = c
		f = b
		g = d
		h = bu
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	e = c
	f = b
	g = d
	h = bu
	goto a
bQ:
	dR = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[59])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[71])))
	il = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, b9, il)
	a = m.M
	if az == 0 {
		goto b1
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		F = az
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dS + 1
	F = az
	goto A
b1:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ak
	}
	im = m.G17
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, dT, in)
	a = m.M
	if io != 0 {
		goto b2
	}
	e = c
	f = b
	g = d
	h = 1825
	goto a
ak:
	dU = Fn2463(m, b9)
	a = m.M
	if dU != 0 {
		F = dU
		goto A
	}
	e = c
	f = b
	g = d
	h = 1825
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
B:
	i4 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[72])))
	i5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if eV == 0 {
		goto b3
	}
	i6 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, E, eU)
	a = m.M
	y = i6
b4:
	if y != 0 {
		goto b5
	}
	eW = 0
	p = E
	q = c
	r = eW
	s = 1832
	t = eW
	goto b
bV:
	cb = 0
	R = Fn2657(m, c, cb, cb)
	a = m.M
	if R == cb {
		e = c
		f = b
		g = d
		h = dY
		goto a
	}
	dZ = 1829
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[75])))
	C = m.Env.PyObject_RichCompare(m, R, iu, int32(2))
	a = m.M
	if C == 0 {
		aJ = R
		aK = dZ
		goto W
	}
	iv = m.G12
	if C == iv {
		goto al
	}
	iw = m.G11
	if C == iw {
		goto al
	}
	ix = m.G5
	if C != ix {
		goto b6
	}
al:
	iy = m.G12
	cc = base.B2i32(C == iy)
b7:
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
am:
	if cc < 0 {
		aJ = R
		aK = dZ
		goto W
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	if cc == 0 {
		goto bW
	}
	d4 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[59])))
	cd = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[71])))
	iB = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cd, iB)
	a = m.M
	if aB == 0 {
		goto b8
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d5 {
		E = aB
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5 + 1
	E = aB
	goto B
b6:
	iz = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cc = iz
	goto b7
b8:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto ao
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d6, iD)
	a = m.M
	if iE != 0 {
		goto b9
	}
	e = c
	f = b
	g = d
	h = 1832
	goto a
ao:
	d7 = Fn2463(m, cd)
	a = m.M
	if d7 != 0 {
		E = d7
		goto B
	}
	e = c
	f = b
	g = d
	h = 1832
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bX:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ap
	}
	iH = m.G17
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, ea, iI)
	a = m.M
	if iJ != 0 {
		goto ca
	}
	e = c
	f = b
	g = d
	h = 1834
	goto a
ap:
	eb = Fn2463(m, ce)
	a = m.M
	if eb != 0 {
		D = eb
		goto aj
	}
	e = c
	f = b
	g = d
	h = 1834
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bY:
	iN = m.Env.PyObject_GetAttr(m, D, ec)
	a = m.M
	k = iN
	goto bZ
b0:
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	eh = 0
	l = m.Env.PyList_New(m, eh)
	a = m.M
	if l == 0 {
		by = eh
		bz = 1834
		bA = k
		goto m
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iO = m.G37
	if ei == iO {
		goto cb
	}
	iP = m.G32
	if ei != iP {
		goto cc
	}
cb:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ek {
		n = c
		cf = ej
		bw = ej
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ek + 1
	el = 0
	n = c
	cf = el
	bw = el
ar:
	O = cf
	u = 0
as:
	if bw != 0 {
		goto cd
	}
	iR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iS = m.G37
	eo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iR != iS {
		goto ce
	}
	if eo <= O {
		goto p
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(iT+O<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ep < 1073741824 {
		er = ep
		ci = cg
		goto at
	}
	cj = cg
au:
	cm = O + 1
	ag = cj
cf:
	if u == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	S = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), int32(0))
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eO {
		goto av
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eP
	if eP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if S != 0 {
		goto ch
	}
	aE = 0
	aF = ag
aw:
	co = 1834
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		aP = l
		aQ = n
		aR = aE
		aS = co
		aT = k
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eT
	if eT != 0 {
		aP = l
		aQ = n
		aR = aE
		aS = co
		aT = k
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aP = l
	aQ = n
	aR = aE
	aS = co
	aT = k
	goto o
cc:
	em = 1834
	bv = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bv == 0 {
		p = l
		q = c
		r = 0
		s = em
		t = k
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	en = *(*int32)(unsafe.Add(a, uint32(iQ)+112))
	if en == 0 {
		p = l
		q = c
		r = bv
		s = em
		t = k
		goto b
	}
	n = bv
	cf = -1
	bw = en
	goto ar
ci:
	aE = S
	aF = ag
	goto aw
cj:
	p = l
	q = c
	r = n
	s = 1834
	t = k
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	eE = Fn2447(m, aD, eD, eC)
	a = m.M
	if af == 0 {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eF {
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eG
	if eG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	eJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
az:
	if eE != 0 {
		K = c
		L = eE
		x = b
		P = d
		goto d
	}
	e = c
	f = b
	g = d
	h = 1834
	goto a
ck:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ey {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ey + 1
cl:
	ez = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ez {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ez + 1
cm:
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		goto aA
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	eC = 2
	af = cl
	aD = ck
	eD = b + 64
	goto ax
cn:
	if u == 0 {
		goto cj
	}
	aE = 0
	aF = u
	goto aw
p:
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	if u == 0 {
		goto E
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto E
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G22
	if iX == iY {
		goto ck
	}
	eC = -2147483647
	af = 0
	aD = k
	eD = b + 68
	goto ax
cd:
	es = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if es != 0 {
		cm = O
		ag = es
		goto cf
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto p
	}
	iU = m.G27
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = Fn2484(m, et, iV)
	a = m.M
	if iW == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
at:
	*(*int32)(unsafe.Add(a, uint32(ci))) = er + 1
	cj = ci
	goto au
ce:
	if eo <= O {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n+16+O<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eq {
		cj = ch
		goto au
	}
	er = eq
	ci = ch
	goto at
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if !(i1 <= cn) {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn + 1
		i2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
		*(*int32)(unsafe.Add(a, uint32(i2+cn<<2))) = S
		O = cm
		u = ag
		goto as
	}
	i3 = m.Env.PyList_Append(m, l, S)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto aC
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	if i3 == 0 {
		O = cm
		u = ag
		goto as
	}
	goto ci
b3:
	i7 = m.Env.PyObject_GetAttr(m, E, eU)
	a = m.M
	y = i7
	goto b4
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto aD
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	eZ = 0
	aG = m.Env.PyList_New(m, eZ)
	a = m.M
	if aG == 0 {
		bB = c
		bC = eZ
		bD = b
		bE = d
		bF = 0
		bG = y
		bH = 1832
		goto Z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i9 = m.G22
	if i8 == i9 {
		goto co
	}
	ah = 0
	e4 = b + 68
	aH = y
	e5 = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	e6 = Fn2447(m, aH, e4, e5)
	a = m.M
	if ah == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aE:
	fb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if e6 != 0 {
		K = c
		L = e6
		x = b
		P = d
		goto d
	}
	e = c
	f = b
	g = d
	h = 1832
	goto a
co:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e0 + 1
cq:
	e1 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e1 + 1
cr:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	ah = cq
	e4 = b + 64
	aH = cp
	e5 = 2
	goto cp
bS:
	jd = m.Env.PyObject_GetAttr(m, F, fd)
	a = m.M
	v = jd
	goto bT
bU:
	fg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fg {
		goto aH
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fh
	if fh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	fi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fi {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fi + 1
cs:
	cr = 0
	aI = Fn2657(m, c, cr, cr)
	a = m.M
	if aI == 0 {
		aU = cr
		aV = c
		aW = 0
		aX = i
		aY = 1825
		aZ = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cs = m.Env.PyObject_VectorcallMethod(m, jf, b+64, int32(-2147483646), int32(0))
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fj {
		goto aI
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fk
	if fk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fl {
		goto aJ
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fm
	if fm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aJ:
	if cs == 0 {
		by = 0
		bz = 1825
		bA = v
		goto m
	}
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T == 0 {
		p = cs
		q = c
		r = 0
		s = 1825
		t = v
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(jg))) = cs
	jh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ji = m.G22
	if jh == ji {
		goto ct
	}
	U = 0
	fr = b + 68
	fs = -2147483647
	ai = v
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ft = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jj
	V = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[78])))
	if V == 0 {
		fE = U
		fF = T
		fG = ai
		goto cv
	}
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fu + 1
cw:
	fv = m.Env.PyObject_Vectorcall(m, ai, fr, fs, V)
	a = m.M
	if U == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	fy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fC {
		goto aM
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fD
	if fD != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aM:
	if fv != 0 {
		K = c
		L = fv
		x = b
		P = d
		goto d
	}
	cv = 0
	fE = cv
	fF = cv
	fG = cv
cv:
	am = c
	an = fE
	ao = fF
	ap = 1825
	aq = fG
	goto e
ct:
	ct = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fn + 1
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fo {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fo + 1
cy:
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	U = cu
	fr = b + 64
	fs = 2
	ai = ct
	goto cu
bI:
	if z == 0 {
		goto cz
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fQ {
		G = z
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fQ + 1
	G = z
aO:
	js = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[72])))
	jt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fU == 0 {
		goto cA
	}
	ju = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, G, fT)
	a = m.M
	A = ju
cB:
	if A != 0 {
		goto cC
	}
	fV = 0
	p = G
	q = c
	r = fV
	s = 1822
	t = fV
	goto b
bJ:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto aP
	}
	jm = m.G17
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, fO, jn)
	a = m.M
	if jo != 0 {
		goto cD
	}
	e = c
	f = b
	g = d
	h = 1819
	goto a
aP:
	fP = Fn2463(m, bx)
	a = m.M
	if fP != 0 {
		H = fP
		goto ag
	}
	e = c
	f = b
	g = d
	h = 1819
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cz:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto aQ
	}
	jp = m.G17
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fR, jq)
	a = m.M
	if jr != 0 {
		goto cE
	}
	e = c
	f = b
	g = d
	h = 1822
	goto a
aQ:
	fS = Fn2463(m, bx)
	a = m.M
	if fS != 0 {
		G = fS
		goto aO
	}
	e = c
	f = b
	g = d
	h = 1822
	goto a
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cA:
	jv = m.Env.PyObject_GetAttr(m, G, fT)
	a = m.M
	A = jv
	goto cB
cC:
	fW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	fY = 0
	aL = m.Env.PyList_New(m, fY)
	a = m.M
	if aL == 0 {
		bI = c
		bJ = b
		bK = d
		bL = A
		bM = 1822
		goto Y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jx = m.G22
	if jw == jx {
		goto cF
	}
	aj = fY
	f3 = b + 68
	aM = A
	f4 = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	f5 = Fn2447(m, aM, f3, f4)
	a = m.M
	if aj == 0 {
		goto H
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f6 {
		goto H
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f7
	if f7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto aS
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	ga = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aT:
	if f5 != 0 {
		K = c
		L = f5
		x = b
		P = d
		goto d
	}
	e = c
	f = b
	g = d
	h = 1822
	goto a
cF:
	cw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fZ {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fZ + 1
cH:
	f0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f0 + 1
cI:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto aU
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aU:
	aj = cx
	f3 = b + 64
	aM = cw
	f4 = 2
	goto cG
bK:
	jB = m.Env.PyObject_GetAttr(m, H, gc)
	a = m.M
	o = jB
	goto bL
bM:
	gf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gf {
		goto aV
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gg
	if gg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	gh = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[59])))
	cy = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[71])))
	jD = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cy, jD)
	a = m.M
	if aN == 0 {
		goto cJ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gi {
		I = aN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gi + 1
	I = aN
aW:
	jH = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[79])))
	jI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if gm == 0 {
		goto cK
	}
	jJ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, I, gl)
	a = m.M
	J = jJ
cL:
	gn = 1819
	if J != 0 {
		goto cM
	}
	gp = 0
	a5 = c
	a6 = I
	a7 = gp
	a8 = gp
	a9 = gn
	ba = o
	goto w
cJ:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto cN
	}
	jE = m.G17
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, gj, jF)
	a = m.M
	if jG == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gk = Fn2463(m, cy)
	a = m.M
	if gk == 0 {
		goto aa
	}
	I = gk
	goto aW
cK:
	jK = m.Env.PyObject_GetAttr(m, I, gl)
	a = m.M
	J = jK
	goto cL
cM:
	gq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jM = m.G22
	if jL == jM {
		goto cO
	}
	gw = b + 68
	ak = 0
	aO = J
	gx = -2147483648
cP:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	cB = Fn2447(m, aO, gw, gx)
	a = m.M
	if ak == gy {
		goto I
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gz {
		goto I
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gA
	if gA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gB {
		goto aY
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gC
	if gC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aY:
	if cB != 0 {
		goto cQ
	}
	by = 0
	bz = gn
	bA = o
	goto m
cO:
	cz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = gs + 1
cR:
	gt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gt {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = gt + 1
cS:
	gu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gu {
		goto aZ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gv
	if gv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aZ:
	gw = b + 64
	ak = cA
	aO = cz
	gx = 1
	goto cP
cQ:
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X == 0 {
		p = cB
		q = c
		r = 0
		s = 1819
		t = o
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(jN))) = cB
	jO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jP = m.G22
	if jO == jP {
		goto cT
	}
	gH = b + 68
	Y = 0
	gI = -2147483647
	al = o
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	gJ = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jQ
	Z = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[78])))
	if Z == 0 {
		gU = X
		gV = Y
		gW = al
		goto cV
	}
	gK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gK {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gK + 1
cW:
	gL = m.Env.PyObject_Vectorcall(m, al, gH, gI, Z)
	a = m.M
	if Y == 0 {
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gM {
		goto J
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN
	if gN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto a0
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	gQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a1:
	gS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gS {
		goto a2
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gT
	if gT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	if gL != 0 {
		K = c
		L = gL
		x = b
		P = d
		goto d
	}
	cE = 0
	gU = cE
	gV = cE
	gW = cE
cV:
	aP = 0
	aQ = gU
	aR = gV
	aS = 1819
	aT = gW
	goto o
cT:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gD {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gD + 1
cX:
	gE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gE {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gE + 1
cY:
	gF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gF {
		goto a3
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gG
	if gG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a3:
	gH = b + 64
	Y = cD
	gI = 2
	al = cC
	goto cU
}
func Fn4345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, gZ, b, g0, bR, bS, cV, g1, g2, Q, bi, g3, g4, g5, bj, cW int32
	var q, B, bT, g6, g7, an, bk, g8, g9, ha, cX, cY, cZ, hb, c, aC int32
	var c0, c1, c2, bU, hc, hd, C, c3, c4, he, c5, c6, c7, hf, hg, e int32
	var c8, bV, c9, da, db, hh, bW, aD, hi, dc, hj, aE, dd, hk, hl, hm int32
	var hn, bX, ho, de, df, hp, dg, hq, hr, hs, dh, R, di, bY, ht, hu int32
	var hv, dj, hw, dk, hx, g, bZ, d, hy, hz, hA, hB, hC, hD, dl, dm int32
	var dn, bl, do, aF, bm, hE, hF, hG, hH, dp, ao, dq, hI, ap, dr, ds int32
	var dt, b0, hJ, hK, aq, du, dv, hL, bn, dw, dx, hM, dy, aG, hN, b1 int32
	var S, hO, dz, b2, dA, b3, dB, hP, T, D, E, dC, hQ, hR, ar, as int32
	var dD, dE, b4, b5, dF, dG, J, U, bo, bp, o, dH, dI, dJ, dK, b6 int32
	var hS, dL, dM, dN, dO, dP, dQ, hT, aH, hU, b7, V, hV, dR, b8, bq int32
	var hW, dS, hX, b9, ca, W, K, hY, dT, hZ, h0, h1, h2, h3, cb, h4 int32
	var dU, cc, dV, h5, dW, cd, dX, h6, h7, ce, h8, cf, h9, dY, dZ, ia int32
	var d0, d1, ib, d2, ic, d3, id, ie, X, ig, L, br, d4, ih, f, d5 int32
	var d6, d7, d8, ii, ij, d9, ea, bs, eb, ik, ec, cg, ed, ee, aI, ef int32
	var il, im, in, io, ch, ci, eg, ip, iq, ir, bt, eh, cj, ei, ck, ej int32
	var ek, aJ, aK, el, em, is, p, en, eo, it, cl, Y, aL, iu, iv, iw int32
	var ep, eq, er, es, et, h, i, Z, cm, ix, iy, r, cn, iz, eu, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, bu, ev, co, ew, iL, cp int32
	var at, au, iM, iN, iO, ex, iP, iQ, cq, bv, iR, iS, iT, ey, av, ez int32
	var iU, cr, bw, iV, iW, iX, cs, eA, H, iY, bx, iZ, i0, i1, eB, N int32
	var eC, i2, i3, eD, i4, i5, ct, eE, eF, eG, eH, aM, eI, eJ, eK, eL int32
	var eM, i6, i7, aN, eN, eO, eP, cu, eQ, eR, eS, by, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, i8, i9, e2, aw, ax, bz, ay, e3, e4, ja, jb int32
	var jc, jd, je, jf, az, e5, jg, aO, F, cv, jh, e6, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, bA, I, jt, ju, e7, jv, jw, e8, e9 int32
	var fa, fb, fc, aP, fd, fe, ff, fg, jx, jy, cw, cx, fh, fi, fj, fk int32
	var fl, aQ, cy, fm, fn, fo, fp, fq, fr, fs, ft, fu, bB, bC, bD, jz int32
	var jA, jB, bE, fv, fw, fx, jC, jD, jE, cz, cA, jF, jG, jH, jI, cB int32
	var jJ, cC, fy, fz, cD, fA, fB, cE, fC, fD, fE, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, fF, fG, fH, fI, fJ, cF, fK, fL, fM, jS, fN, jT, cG int32
	var fO, jU, jV, jW, fP, fQ, fR, fS, aa, ab, ac, ad, fT, fU, fV, fW int32
	var fX, bF, bG, bH, bI, bJ, bK, fY, aR, aS, aT, aU, aV, aW, aX, aY int32
	var fZ, bL, f0, f1, f2, f3, aZ, f4, f5, a0, a1, a2, cH, f6, f7, f8 int32
	var f9, ga, gb, cI, gc, gd, ge, gf, ae, a3, gg, jX, aA, cJ, gh, gi int32
	var cK, jY, jZ, aB, gj, gk, j0, bM, gl, gm, j1, a4, a5, a6, O, gn int32
	var gp, gq, gr, gs, af, gt, gu, G, s, t, u, j, v, w, k, l int32
	var x, n, y, z, A, bN, gv, gw, bO, gx, gy, gz, gA, bP, gB, gC int32
	var gD, gE, gF, gG, gH, gI, j2, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, gJ, gK, ag, P, ah, ai, aj int32
	var ak, al, am, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bQ int32
	var gX, gY, bg, bh int32
	var j3 int64
	_, _, _, _, _ = g5, ha, in, ir, jW
	cU = 0
	gZ = m.G0
	b = gZ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	g0 = m.G1
	j3 = *(*int64)(unsafe.Add(a, uint32(g0)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j3
	if l3 == cU {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto c
	}
	if bR == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk + 58394
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk + 104795
	g8 = m.G13
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, bk+104387, b+48)
	a = m.M
c:
	gt = m.G1
	Fn4242(m, gt+58363, 81, gt+919)
	a = m.M
	bg = 0
	bh = b
e:
	m.G0 = bh + 176
	return bg
f:
	if ah == 0 {
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto m
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if aj == 0 {
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gP {
		goto o
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gQ
	if gQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if am == 0 {
		goto p
	}
	gR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gR {
		goto p
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gS
	if gS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	if al == 0 {
		goto q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto q
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto r
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if bQ == 0 {
		bg = ag
		bh = P
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gX {
		bg = ag
		bh = P
		goto e
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gY
	if gY != 0 {
		bg = ag
		bh = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bg = ag
	bh = P
	goto e
s:
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		ag = a8
		P = a9
		ah = ba
		ai = bb
		aj = bc
		ak = bd
		al = be
		am = bf
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gK
	if gK != 0 {
		ag = a8
		P = a9
		ah = ba
		ai = bb
		aj = bc
		ak = bd
		al = be
		am = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ag = a8
	P = a9
	ah = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	goto f
T:
	if cL == 0 {
		ag = cM
		P = cN
		ah = cO
		ai = cP
		aj = cQ
		ak = cR
		al = cS
		am = cT
		goto f
	}
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	bb = cP
	bc = cQ
	bd = cR
	be = cS
	bf = cT
	goto s
a:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bN == 0 {
		goto t
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gv {
		goto t
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gw
	if gw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
t:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bO == 0 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gx {
		goto u
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gy
	if gy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == 0 {
		goto w
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gB {
		goto w
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gC
	if gC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto x
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gE
	if gE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gF {
		goto y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gG
	if gG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gH {
		goto z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gI
	if gI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	j2 = m.G1
	Fn4242(m, j2+58363, v, w)
	a = m.M
	cL = s
	cM = 0
	cN = b
	cO = t
	cP = u
	cQ = x
	cR = y
	cS = z
	cT = A
	goto T
U:
	G = 0
	s = G
	t = G
	u = G
	j = B
	v = 99
	w = gu
	k = G
	l = G
	x = G
	n = G
	y = G
	z = G
	A = G
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	cZ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[81])))
	c = Fn4236(m, an, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c != 0 {
		goto aS
	}
	gu = cZ + 919
	goto U
aT:
	if Q == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
A:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bT = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[82])))
	an = Fn4235(m, g7, b+128, 1)
	a = m.M
	if an != 0 {
		goto aR
	}
	gu = bT + 919
	goto U
R:
	if l2 != 1 {
		goto aQ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	q = bj
	goto A
S:
	g1 = m.G1
	g2 = Fn4333(m, l3, l1+l2<<2, b+128, b+104, l2, bR, g1+58394)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < 0 {
		goto aT
	}
	if l2 != 0 {
		q = Q
		goto A
	}
	if Q != 0 {
		q = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 58394
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 104795
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bi+104387, b+80)
	a = m.M
	goto c
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto S
aS:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	if aC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c2 + 1
aW:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	C = m.Env.PyObject_VectorcallMethod(m, hd, b+128, int32(-2147483647), bU)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	he = m.G1
	if C != 0 {
		goto aX
	}
	c5 = 0
	gn = bU
	gp = 101
	gq = he + 919
	gr = c5
	gs = c5
aY:
	af = 0
	s = c
	t = af
	u = af
	j = gn
	v = gp
	w = gq
	k = gr
	l = gs
	x = af
	n = af
	y = af
	z = af
	A = af
	goto a
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c6 + 1
aZ:
	c7 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	e = m.Env.PyObject_VectorcallMethod(m, hg, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c8 < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
C:
	hh = m.G1
	if e != 0 {
		goto a1
	}
	bW = 0
	gn = bW
	gp = 101
	gq = hh + 919
	gr = bW
	gs = bW
	goto aY
a0:
	bV = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	da = bV
a3:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto C
a2:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9
	goto a3
a1:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	hi = m.G1
	dc = m.Env.PyObject_Size(m, e)
	a = m.M
	if dc != -1 {
		goto a4
	}
	a4 = aD
	a5 = 102
	a6 = hi + 919
g:
	O = 0
	s = c
	t = e
	u = O
	j = a4
	v = a5
	w = a6
	k = O
	l = O
	x = O
	n = O
	y = O
	z = O
	A = O
	goto a
a4:
	if dc < 3 {
		goto a5
	}
	hj = m.G1
	aE = m.Env.PyObject_Repr(m, q)
	a = m.M
	if aE != 0 {
		goto a6
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	hk = m.G1
	de = dd
	df = hk + 919
a7:
	a4 = de
	a5 = 103
	a6 = df
	goto g
X:
	gg = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[86])))
	aA = m.Env.PyUnicode_Concat(m, jX, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	cJ = 103
	if aA != 0 {
		goto a8
	}
	a4 = aD
	a5 = cJ
	a6 = gg + 919
	goto g
a5:
	hp = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < dg {
		goto a9
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = dg + 1
a9:
	hr = m.Env.PyObject_Size(m, e)
	a = m.M
	hs = m.G1
	dh = m.G5
	R = 0
	switch hr + 1 {
	case 0:
		s = c
		t = e
		u = R
		j = aD
		v = 105
		w = hs + 919
		k = R
		l = R
		x = dh
		n = R
		y = R
		z = R
		A = R
		goto a
	default:
		g = dh
	case 3:
		goto ba
	}
bb:
	bZ = 0
	d = Fn4347(m, e, bZ, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	hy = m.G1
	if d != 0 {
		goto bc
	}
	gc = bZ
	gd = 107
	ge = hy + 919
	gf = g
bd:
	ae = 0
	s = c
	t = e
	u = ae
	j = gc
	v = gd
	w = ge
	k = ae
	l = ae
	x = gf
	n = ae
	y = ae
	z = ae
	A = ae
	goto a
a6:
	hl = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[87])))
	hm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hn = m.G25
	if hm == hn {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
		a3 = aE
		goto X
	}
	bX = Fn4346(m, aE, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	ho = m.G1
	if bX != 0 {
		a3 = bX
		goto X
	}
	de = aD
	df = ho + 919
	goto a7
ba:
	di = 0
	bY = Fn4347(m, e, 1, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	ht = m.G1
	hu = m.G5
	if bY == 0 {
		gc = di
		gd = 106
		ge = ht + 919
		gf = hu
		goto bd
	}
	hv = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < dj {
		goto Y
	}
	hw = m.G5
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = dk
	if dk != 0 {
		goto Y
	}
	hx = m.G5
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
Y:
	g = bY
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hz = m.G12
	if d == hz {
		goto Z
	}
	hA = m.G11
	if d == hA {
		goto Z
	}
	hB = m.G5
	if d != hB {
		goto be
	}
Z:
	hC = m.G12
	dn = base.B2i32(d == hC)
bf:
	if dn != 0 {
		goto bg
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	do = m.G1
	aF = 109
	bm = m.Env.PyObject_Repr(m, q)
	a = m.M
	if bm != 0 {
		goto bh
	}
	a0 = bl
	a1 = aF
	a2 = do + 919
h:
	cH = 0
	f6 = a0
	f7 = a1
	f8 = a2
	f9 = cH
	ga = cH
	gb = cH
bi:
	cI = 0
	s = c
	t = e
	u = d
	j = f6
	v = f7
	w = f8
	k = f9
	l = ga
	x = g
	n = gb
	y = cI
	z = cI
	A = cI
	goto a
be:
	hD = m.G1
	dl = 0
	dm = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dl <= dm {
		dn = dm
		goto bf
	}
	a0 = dl
	a1 = 108
	a2 = hD + 919
	goto h
bg:
	if e != 0 {
		goto bj
	}
	dy = 101
bk:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	b1 = hN
bl:
	S = *(*int32)(unsafe.Add(a, uint32(b1)))
	if S == 0 {
		goto bm
	}
	hO = m.G5
	if S != hO {
		goto bn
	}
bm:
	dz = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dz != 0 {
		b1 = dz
		goto bl
	}
	b2 = 0
	T = b2
	D = b2
	E = b2
bo:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bp:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G22
	if hQ == hR {
		goto bq
	}
	J = 0
	U = c
	bo = -2147483647
	bp = b + 132
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	o = Fn4239(m, U, bp, bo)
	a = m.M
	if J == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	hS = m.G1
	if o == b6 {
		goto br
	}
	if D == 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if T == 0 {
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto G
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	hT = m.G5
	if g == hT {
		goto bs
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	b7 = hU
bt:
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	if V == 0 {
		goto bu
	}
	hV = m.G5
	if V != hV {
		goto bv
	}
bu:
	dR = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dR != 0 {
		b7 = dR
		goto bt
	}
	b8 = 0
	cp = b8
	at = b8
	au = b8
bw:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+87)))
	if iN&16 == 0 {
		goto ab
	}
	iO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if ex == 0 {
		goto ab
	}
	iP = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, o, g)
	a = m.M
	cq = iP
bx:
	if cq != 0 {
		goto by
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	iR = m.G4
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = Fn4342(m, aH, iS)
	a = m.M
	if iT != 0 {
		goto bz
	}
	e5 = 126
bA:
	Fn4344(m, aH, au, cp, at)
	a = m.M
	jg = m.G1
	aO = 0
	s = c
	t = e
	u = d
	j = bv
	v = e5
	w = jg + 919
	k = aO
	l = aO
	x = g
	n = aO
	y = aO
	z = aO
	A = o
	goto a
bh:
	hE = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[87])))
	hF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hG = m.G25
	if hF == hG {
		ao = bm
		goto ac
	}
	hH = m.G1
	dp = Fn4346(m, bm, hE)
	a = m.M
	if dp != 0 {
		ao = dp
		goto ac
	}
	a0 = bl
	a1 = aF
	a2 = hH + 919
	goto h
ac:
	dq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[88])))
	ap = m.Env.PyUnicode_Concat(m, hI, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	if ap == 0 {
		dr = 0
		f6 = bl
		f7 = aF
		f8 = dq + 919
		f9 = dr
		ga = dr
		gb = ao
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ad:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	hJ = m.G3
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	aq = Fn4239(m, hK, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hL = m.G1
	if aq == 0 {
		a0 = b0
		a1 = aF
		a2 = hL + 919
		goto h
	}
	bn = 0
	Fn4275(m, aq, bn, bn, bn)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto af
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = m.G1
	a0 = bn
	a1 = aF
	a2 = hM + 919
	goto h
bj:
	dy = 0
	goto bk
bn:
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dA + 1
bB:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dB + 1
bC:
	hP = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	D = b3
	E = hP
	goto bo
bq:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD + 1
bD:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dE + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	b4 = 2
	b5 = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		J = ar
		U = as
		bo = b4
		bp = b5
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		J = ar
		U = as
		bo = b4
		bp = b5
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = ar
	U = as
	bo = b4
	bp = b5
	goto D
ag:
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = T
	if bL == 0 {
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto I
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f1
	if f1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f2 {
		goto J
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f3
	if f3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	aZ = 0
	if E == aZ {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f4 {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f5
	if f5 != 0 {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = c
	t = e
	u = d
	j = aR
	v = aS
	w = aT
	k = aU
	l = aV
	x = g
	n = aW
	y = aX
	z = aY
	A = aZ
	goto a
i:
	fY = 0
	aR = bF
	aS = bG
	aT = bH
	aU = bI
	aV = bJ
	aW = bK
	aX = fY
	aY = fY
	goto ag
ah:
	bF = fT
	bG = fU
	bH = fV
	bI = fW
	bJ = fX
	bK = 0
	goto i
b:
	fT = aa
	fU = ab
	fV = ac
	fW = ad
	fX = 0
	goto ah
ai:
	aa = bq
	ab = 112
	ac = fS
	ad = 0
	goto b
aj:
	fR = 0
	fT = bq
	fU = b9
	fV = ca
	fW = fR
	fX = fR
	goto ah
ak:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	jS = m.G1
	fN = 0
	jT = Fn4350(m)
	a = m.M
	if jT == fN {
		goto bF
	}
	fP = jS + 919
bG:
	fQ = 0
	bF = fN
	bG = L
	bH = fP
	bI = fQ
	bJ = fQ
	bK = Y
	goto i
am:
	cF = 0
	aR = fF
	aS = fG
	aT = fH
	aU = cF
	aV = cF
	aW = cF
	aX = fI
	aY = fJ
	goto ag
bH:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4344(m, Z, jO, jP, jQ)
	a = m.M
	jR = m.G1
	fF = 0
	fG = 119
	fH = jR + 919
	fI = h
	fJ = i
	goto am
bI:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fy {
		goto an
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz
	if fz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fA {
		goto ao
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fB
	if fB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ap:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fE
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4344(m, Z, jK, jL, jM)
	a = m.M
	Fn4344(m, aG, D, T, E)
	a = m.M
	jN = m.G5
	cL = c
	cM = fn
	cN = b
	cO = e
	cP = d
	cQ = jN
	cR = h
	cS = i
	cT = fE
	goto T
K:
	jF = m.Env.PyThreadState_Get(m)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4265(m, jF, jG, jH, jI)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	jJ = m.G1
	fF = cf
	fG = 122
	fH = jJ + 919
	fI = cz
	fJ = cA
	goto am
j:
	Fn4225(m, bB)
	a = m.M
	Fn4225(m, bC)
	a = m.M
	Fn4225(m, bD)
	a = m.M
	jz = m.G3
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = Fn4342(m, Z, jA)
	a = m.M
	if jB == 0 {
		goto bH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = fv
	if bE == fv {
		goto L
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fw {
		goto L
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx
	if fx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
L:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4344(m, Z, jC, jD, jE)
	a = m.M
	cz = h
	cA = i
	goto K
aq:
	bB = ft
	bC = fu
	bD = 0
	goto j
M:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jh = m.G25
	if cv != jh {
		goto bJ
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		I = h
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
	I = h
ar:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	jv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e9 = 25
	fa = 31
	fb = 2
	fc = 7
	aP = Fn4349(m, b+128, 3, jv+jw+1, e8<<(uint(e9)%32)>>(uint(fa)%32)+int32(uint32(e8)>>(uint(fb)%32))&fc|(e7<<(uint(e9)%32)>>(uint(fa)%32)+int32(uint32(e7)>>(uint(fb)%32))&fc))
	a = m.M
	if aP != 0 {
		goto bK
	}
	bB = F
	bC = I
	bD = r
	goto j
d:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	Fn4225(m, aw)
	a = m.M
	Fn4225(m, ax)
	a = m.M
	Fn4343(m, bz, b+124, b+120, b+116)
	a = m.M
	Fn4340(m, bz, b+152, b+156, b+160)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4344(m, bz, ja, jb, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	je = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn4265(m, bz, jd, je, jf)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	e5 = 128
	goto bA
at:
	aw = 0
	ax = H
	goto d
bs:
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	i8 = m.G5
	if 1073741823 < e1 {
		e2 = i8
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e1 + 1
	i9 = m.G5
	e2 = i9
bL:
	a7 = c
	a8 = o
	a9 = b
	ba = e
	bb = d
	bc = e2
	bd = 0
	be = 0
	bf = o
	goto s
bv:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ev + 1
bM:
	co = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ew {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ew + 1
bN:
	iL = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	cp = V
	at = iL
	au = co
	goto bw
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	hW = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	hX = m.G64
	if dS == 0 {
		fS = hW + 919
		goto ai
	}
	if o != 0 {
		goto bO
	}
	b9 = 112
bP:
	if o != 0 {
		goto bQ
	}
	ca = hS + 919
bR:
	W = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	K = *(*int32)(unsafe.Add(a, uint32(hX)))
	if W == K {
		goto N
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hY)+84))
	if dT&67108864 == 0 {
		goto bS
	}
	hZ = Fn4339(m, W, K)
	a = m.M
	ce = hZ
au:
	if ce == 0 {
		goto aj
	}
N:
	h8 = m.G1
	Fn4242(m, h8+58363, b9, ca)
	a = m.M
	Fn4340(m, aG, b+172, b+164, b+168)
	a = m.M
	cf = 0
	h9 = m.G5
	if g != h9 {
		cz = cf
		cA = cf
		goto K
	}
	dY = 0
	dZ = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[89])))
	d0 = m.Env.PySequence_Contains(m, d, ia)
	a = m.M
	if dY <= d0 {
		goto bT
	}
	aa = 0
	ab = 114
	ac = dZ + 919
	ad = dY
	goto b
bO:
	b9 = dy
	goto bP
bQ:
	ca = 0
	goto bR
bS:
	h0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+84))
	if -1 < h1 {
		goto k
	}
	if -1 < dT {
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h2&1073741824 == 0 {
		goto k
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if h3&64 == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if cb == 0 {
		goto bU
	}
	h4 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if 1 <= dU {
		goto bV
	}
	fS = h4 + 919
	goto ai
k:
	h7 = m.Env.PyErr_GivenExceptionMatches(m, W, K)
	a = m.M
	ce = h7
	goto au
bU:
	cd = W
bW:
	if cd == 0 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if dX != K {
		cd = dX
		goto bW
	}
	goto N
bV:
	cc = cb + 16
	dV = dU
bY:
	h5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if h5 == K {
		goto N
	}
	dW = dV + -1
	if dW != 0 {
		cc = cc + 4
		dV = dW
		goto bY
	}
	goto aj
bX:
	h6 = m.G19
	ce = base.B2i32(K == h6)
	goto au
bT:
	d1 = 0
	if d0 != 1 {
		cz = d1
		cA = d1
		goto K
	}
	ib = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[90])))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if d3 == 0 {
		goto bZ
	}
	id = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	X = id
b0:
	ig = m.G1
	L = 116
	br = 0
	if X != 0 {
		goto b1
	}
	aa = 0
	ab = L
	ac = ig + 919
	ad = br
	goto b
bZ:
	ie = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	X = ie
	goto b0
b1:
	d4 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[91])))
	f = Fn4276(m, X, ih)
	a = m.M
	if f == 0 {
		d5 = 0
		bF = d5
		bG = L
		bH = d4 + 919
		bI = br
		bJ = d5
		bK = X
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ii = m.G32
	if d8 == ii {
		goto b2
	}
	ij = m.G37
	if d8 != ij {
		goto b3
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 != 2 {
		aI = d9
		goto aw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eb {
		ec = ea
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb + 1
	ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = ik
b4:
	cg = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ed <= 1073741823 {
		ck = cg
		ej = bs
		ek = ed
		goto ax
	}
	aJ = cg
	aK = bs
ay:
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		h = aJ
		i = aK
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em == 0 {
		er = f
		es = aJ
		et = aK
		goto az
	}
	h = aJ
	i = aK
l:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4341(m, Z, b+160, b+156, b+152)
	a = m.M
	cm = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[92])))
	r = Fn4238(m, iy)
	a = m.M
	if r != 0 {
		goto b5
	}
	ft = 0
	fu = cm
	goto aq
az:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	h = es
	i = et
	goto l
b3:
	is = m.G1
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto b6
	}
	aa = f
	ab = L
	ac = is + 919
	ad = br
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(ck))) = ek + 1
	aJ = ck
	aK = ej
	goto ay
b7:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eh {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eh + 1
b8:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= ei {
		aJ = cj
		aK = bt
		goto ay
	}
	ck = cj
	ej = bt
	ek = ei
	goto ax
aw:
	if aI < 3 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ef = m.G1
	il = m.G26
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ef+104471, b)
	a = m.M
	aa = f
	ab = L
	ac = ef + 919
	ad = br
	goto b
b2:
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ee == 2 {
		goto b7
	}
	aI = ee
	goto aw
b9:
	io = m.G1
	ch = 0
	if !(ch <= aI) {
		aa = f
		ab = L
		ac = io + 919
		ad = ch
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	ci = m.G1
	if aI != 0 {
		goto ca
	}
	eg = 21106
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ci + eg
	ip = m.G26
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, ci+41674, b+16)
	a = m.M
	aa = f
	ab = L
	ac = ci + 919
	ad = ch
	goto b
ca:
	eg = 104795
	goto cb
b6:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(it)+112))
	Y = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if Y == 0 {
		fK = 0
		goto ak
	}
	aL = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aL == 0 {
		fK = 1
		goto ak
	}
	iu = m.G1
	iv = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iw = Fn4348(m, iv)
	a = m.M
	if !(0 <= iw) {
		bF = 0
		bG = L
		bH = iu + 919
		bI = aL
		bJ = p
		bK = Y
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		h = aL
		i = Y
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		h = aL
		i = Y
		goto l
	}
	er = p
	es = aL
	et = Y
	goto az
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iz = m.G25
	if cn != iz {
		goto cc
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		F = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eu + 1
	F = i
	goto M
cc:
	iA = m.G24
	if cn != iA {
		goto cd
	}
	iB = m.G24
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bu = iD
aB:
	if bu != 0 {
		F = bu
		goto M
	}
	bB = 0
	bC = cm
	bD = r
	goto j
cd:
	iE = m.G23
	if cn == iE {
		iF = m.G23
		iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
		iH = m.T0[iG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bu = iH
		goto aB
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[87])))
	iK = m.Env.PyObject_Format(m, i, iJ)
	a = m.M
	bu = iK
	goto aB
ab:
	iQ = m.Env.PyObject_GetAttr(m, o, g)
	a = m.M
	cq = iQ
	goto bx
by:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	by = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cp
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eT
	if by == eT {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
O:
	if au == 0 {
		goto P
	}
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	eY = 0
	if at == eY {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Q:
	a7 = c
	a8 = cq
	a9 = b
	ba = e
	bb = d
	bc = g
	bd = 0
	be = eY
	bf = o
	goto s
bz:
	ey = m.G1
	Fn4242(m, ey+58363, 126, ey+919)
	a = m.M
	Fn4340(m, aH, b+168, b+164, b+172)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ez = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ez {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ez + 1
ce:
	iU = m.G1
	cr = 0
	bw = m.Env.PyObject_Repr(m, g)
	a = m.M
	if bw == cr {
		aw = cr
		ax = cr
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[87])))
	iW = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	iX = m.G25
	if iW == iX {
		H = bw
		goto cf
	}
	cs = 0
	eA = Fn4346(m, bw, iV)
	a = m.M
	if eA == cs {
		aw = cs
		ax = cs
		goto d
	}
	H = eA
cf:
	iY = m.G1
	bx = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bx == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[87])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i1 = m.G25
	if i0 == i1 {
		N = bx
		goto cg
	}
	eB = Fn4346(m, bx, iZ)
	a = m.M
	if eB == 0 {
		goto at
	}
	N = eB
cg:
	eC = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	eD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ct = 25
	eE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eF = 31
	eG = 2
	eH = 7
	aM = Fn4349(m, b+128, 4, i4+i5+ct, eE<<(uint(ct)%32)>>(uint(eF)%32)+int32(uint32(eE)>>(uint(eG)%32))&eH|(eD<<(uint(ct)%32)>>(uint(eF)%32)+int32(uint32(eD)>>(uint(eG)%32))&eH))
	a = m.M
	if aM == 0 {
		aw = N
		ax = H
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	i6 = m.G3
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	aN = Fn4239(m, i7, b+112, -2147483647)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aE:
	eP = 0
	if aN == eP {
		aw = eM
		ax = eP
		goto d
	}
	cu = 0
	Fn4275(m, aN, cu, cu, av)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aF:
	aw = cu
	ax = 0
	goto d
bJ:
	ji = m.G24
	if cv != ji {
		goto ch
	}
	jj = m.G24
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+44))
	jl = m.T0[jk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bA = jl
aG:
	if bA == 0 {
		bB = F
		bC = cm
		bD = r
		goto j
	}
	I = bA
	goto ar
ch:
	jm = m.G23
	if cv == jm {
		jn = m.G23
		jo = *(*int32)(unsafe.Add(a, uint32(jn)+44))
		jp = m.T0[jo].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bA = jp
		goto aG
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[87])))
	js = m.Env.PyObject_Format(m, h, jr)
	a = m.M
	bA = js
	goto aG
bK:
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jy = m.G22
	if jx == jy {
		goto ci
	}
	fl = -2147483647
	aQ = r
	cy = 0
	fm = b + 112
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	fn = Fn4239(m, aQ, fm, fl)
	a = m.M
	Fn4225(m, cy)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fo {
		goto aJ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fp
	if fp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto aK
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	if fn != 0 {
		goto bI
	}
	fs = 0
	ft = fs
	fu = fs
	goto aq
ci:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fh {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fh + 1
ck:
	fi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fi {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fi + 1
cl:
	fj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	fl = 2
	aQ = cw
	cy = cx
	fm = b + 108
	goto cj
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fK
	cG = m.G1
	if Y != 0 {
		goto cm
	}
	fO = 21106
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + fO
	jU = m.G26
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, cG+41674, b+32)
	a = m.M
	fP = cG + 919
	goto bG
cm:
	fO = 104795
	goto cn
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto aM
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aM:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	jY = m.G3
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	aB = Fn4239(m, jZ, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	gj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gj {
		goto aN
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gk
	if gk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j0 = m.G1
	if aB == 0 {
		a4 = cK
		a5 = cJ
		a6 = j0 + 919
		goto g
	}
	bM = 0
	Fn4275(m, aB, bM, bM, bM)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gl {
		goto aO
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gm
	if gm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j1 = m.G1
	a4 = bM
	a5 = cJ
	a6 = j1 + 919
	goto g
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, hY, b, dc, bu, dd, b4, de, b5, df, b6, dg, hZ, h0, b7, dh int32
	var b8, di, b9, dj, bv, h1, h2, h3, h4, h5, dk, dl, ca, cb, h6, cc int32
	var cd, ao, ap, h7, h8, h9, ia, dm, dn, h, do, l, ib, j, dp, ic int32
	var I, ce, id, ie, c, aT, dq, dr, cf, bw, N, ig, cg, O, ih, ds int32
	var ch, dt, ci, du, ii, P, n, k, dv, ij, ik, aU, aV, dw, dx, cj int32
	var ck, dy, dz, J, Q, bx, by, d, dA, dB, dC, dD, dE, dF, il, cl int32
	var im, aW, dG, dH, in, io, ip, dI, r, iq, dJ, ir, dK, is, it, p int32
	var dL, dM, dN, dO, cm, aX, iu, iv, iw, ix, R, dP, iy, iz, dQ, aq int32
	var dR, dS, iA, iB, cn, co, dT, dU, dV, dW, S, dX, ar, dY, iC, T int32
	var dZ, aY, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, iD, iE, aZ int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, as, el, em, en, o, eo int32
	var ep, eq, er, bz, cp, cq, cr, cs, es, et, bA, bB, bC, bD, eu, ev int32
	var U, V, W, ew, ex, K, L, ey, ez, eA, eB, X, a0, Y, iF, eC int32
	var iG, iH, iI, iJ, iK, ct, eD, cu, eE, iL, eF, cv, eG, iM, iN, cw int32
	var iO, bE, eH, bF, eI, eJ, iP, eK, iQ, eL, bG, eM, eN, eO, eP, iR int32
	var eQ, iS, eR, eS, eT, i, eU, iT, eV, iU, eW, iV, iW, at, iX, iY int32
	var f, eX, eY, eZ, e0, e1, e2, e3, iZ, cx, i0, a1, e4, e5, i1, i2 int32
	var i3, e6, q, i4, e7, i5, e8, i6, i7, Z, e9, fa, fb, bH, i8, i9 int32
	var cy, cz, fc, fd, fe, ff, au, fg, fh, aa, cA, ja, jb, ab, fi, g int32
	var fj, fk, fl, fm, fn, fo, fp, fq, cB, fr, fs, ft, fu, jc, jd, je int32
	var jf, fv, fw, fx, fy, jg, cC, jh, a2, fz, fA, ji, jj, jk, jl, e int32
	var fB, jm, cD, jn, a3, fC, fD, jo, jp, jq, fE, s, jr, fF, js, fG int32
	var jt, ju, ac, fH, fI, jv, fJ, jw, fK, jx, jy, av, fL, jz, jA, cE int32
	var cF, fM, fN, fO, fP, aw, fQ, a4, fR, ax, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, jB, cG, jC, a5, f1, f2, jD, jE, jF, f3, t, jG, f4 int32
	var jH, f5, jI, jJ, u, f6, f7, jK, jL, cH, cI, f8, f9, ga, gb, ad int32
	var gc, gd, ay, jM, ae, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, jN, cJ, jO, a6, gr, gs, jP, jQ, jR, gt, v, jS, gu, jT, gv int32
	var jU, jV, af, gw, gx, jW, gy, jX, gz, jY, jZ, az, gA, j0, j1, cK int32
	var cL, gB, gC, gD, gE, aA, gF, a7, gG, aB, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, j2, cM, j3, a8, gQ, gR, j4, j5, j6, gS, w, j7, gT int32
	var j8, gU, j9, ka, x, gV, gW, kb, kc, cN, cO, gX, gY, gZ, g0, aC int32
	var ag, g1, g2, kd, ah, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var cP, cQ, cR, cS, cT, cU, cV, a9, cW, cX, cY, cZ, c0, he, hf, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, hg, hh, ba int32
	var bb, bc, bd, be, bf, hi, ai, aj, ak, al, am, an, hj, hk, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, hl, hm, hn, bW, ho, hp, hq, hr int32
	var c1, hs, ht, bq, c2, c3, c4, c5, c6, c7, c8, y, z, A, B, C int32
	var D, E, F, G, c9, hu, hv, hw, hx, da, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, hy, aM, aN, aO, H, aP, aQ, aR, aS, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, bX, hL, hM, bY, hN, hO, bZ, hP int32
	var hQ, br, b0, ke, kf, kg, b1, hR, hS, b2, hT, hU, b3, hV, hW, hX int32
	var bs, bt int32
	var kh, ki int64
	_, _ = h3, kg
	db = 0
	hY = m.G0
	b = hY - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dc = m.G1
	kh = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	if l3 == db {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu < 0 {
		goto g
	}
	if bu == 0 {
		goto T
	}
	dd = l1 + l2<<2
	switch l2 {
	case 0:
		goto a8
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv + 21106
	h1 = m.G13
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, bv+104387, b)
	a = m.M
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b2 == 0 {
		goto o
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hT {
		goto o
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hU
	if hU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b3 == 0 {
		goto p
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hV {
		goto p
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hW
	if hW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
p:
	hX = m.G1
	Fn5325(m, hX+90311, 208, hX+878)
	a = m.M
	bs = b
	bt = 0
i:
	m.G0 = bs + 96
	return bt
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto h
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hR {
		goto h
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hS
	if hS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0 + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0 + 21106
	ke = m.G13
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, b0+104387, b+32)
	a = m.M
	goto g
bb:
	br = ap + 2
	goto c
bc:
	br = ap + 3
	goto c
bd:
	br = l2 + cb
	goto c
j:
	dn = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	do = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ib
	j = 0
	dp = 214
	ic = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[98])))
	I = Fn5310(m, ic, b+80, 1, j, j)
	a = m.M
	if I != 0 {
		goto be
	}
	ce = 0
	hu = ce
	hv = ce
	hw = ce
	hx = dp
bf:
	da = 0
	aD = da
	aE = hu
	aF = da
	aG = b
	aH = hv
	aI = hw
	aJ = j
	aK = hx
	aL = da
d:
	hy = m.G1
	Fn5325(m, hy+90311, aK, hy+878)
	a = m.M
	aM = aD
	aN = aE
	aO = aF
	H = aG
	aP = aH
	aQ = aI
	aR = aJ
	aS = aL
W:
	if aN == 0 {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hz {
		goto q
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hA
	if hA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	if aQ == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	if aP == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	if aO == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hF {
		goto t
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hG
	if hG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
t:
	if aM == 0 {
		goto u
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hH {
		goto u
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hI
	if hI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if aS == 0 {
		goto v
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hJ {
		goto v
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hK
	if hK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if bX == 0 {
		goto w
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hL {
		goto w
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hM
	if hM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if bY == 0 {
		goto x
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hN {
		goto x
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hO
	if hO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+72))
	if bZ == 0 {
		bs = H
		bt = aR
		goto i
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hP {
		bs = H
		bt = aR
		goto i
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hQ
	if hQ != 0 {
		bs = H
		bt = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bs = H
	bt = aR
	goto i
X:
	dk = 3
	dl = l2 & dk
	if dl == dk {
		cd = l2
		goto bg
	}
	ca = b + 64 + l2<<2
	cb = 0
bh:
	h6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if h6 == 0 {
		goto bd
	}
	cc = cb + 1
	if dl^cc != 3 {
		ca = ca + 4
		cb = cc
		goto bh
	}
	cd = l2 + cc
bg:
	if uint32(l2) < 3 {
		goto j
	}
	ao = b + 64 + cd<<2
	ap = cd
bi:
	h7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if h7 == 0 {
		br = ap
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if h8 != 0 {
		goto bj
	}
	br = ap + 1
	goto c
a8:
	h4 = m.G1
	h5 = Fn5429(m, l3, dd, b+80, b+64, l2, bu, h4+91764)
	a = m.M
	if h5 < 0 {
		goto g
	}
	goto X
T:
	if l2 != 3 {
		goto ba
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dh {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dh + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < di {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = di + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dj {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dj + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	goto j
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dg {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dg + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	hZ = m.G1
	h0 = Fn5429(m, l3, dd, b+80, b+64, l2, bu, hZ+91764)
	a = m.M
	if h0 < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto X
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	df = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = df + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	goto U
a9:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < de {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = de + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	goto V
bj:
	h9 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if h9 == 0 {
		goto bb
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if ia == 0 {
		goto bc
	}
	dm = ap + 4
	if dm != 3 {
		ao = ao + 16
		ap = dm
		goto bi
	}
	goto j
be:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[97])))
	c = Fn5311(m, I, ie)
	a = m.M
	if c == 0 {
		goto bq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
	if aT == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	cf = b + 84
	bw = b + 80 | 4
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(N)+92))
	cg = ig
br:
	O = *(*int32)(unsafe.Add(a, uint32(cg)))
	if O == 0 {
		goto bs
	}
	ih = m.G5
	if O != ih {
		goto bt
	}
bs:
	ds = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ds != 0 {
		cg = ds
		goto br
	}
	ch = 0
	P = ch
	n = ch
	k = ch
bu:
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dv + 1
bv:
	ij = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ik = m.G22
	if ij == ik {
		goto bw
	}
	J = 0
	Q = h
	bx = cf
	by = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	d = Fn5318(m, Q, bx, by)
	a = m.M
	if J == 0 {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto A
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dC {
		goto Z
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dD
	if dD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if d != 0 {
		goto bx
	}
	X = 217
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	if a0 == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if Y != c {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = 0
	bF = a0
bz:
	eI = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eI {
		goto B
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eJ
	if eJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	iP = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < eK {
		goto bA
	}
	iQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iQ))) = eK + 1
bA:
	eL = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = P
	if bG == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eO {
		goto D
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eP
	if eP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	iR = m.G5
	if n == 0 {
		i = iR
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	iS = m.G5
	if 1073741823 < eQ {
		i = iS
		goto b
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	eS = m.G5
	if eR != 0 {
		i = eS
		goto b
	}
	eT = eS
bB:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = eT
b:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eU + 1
bC:
	iT = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[99])))
	iU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if eW == 0 {
		goto bD
	}
	iV = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, l, eV)
	a = m.M
	at = iV
bE:
	if at != 0 {
		goto bF
	}
	e9 = h
	fa = 0
	fb = 231
bG:
	bH = 0
	cV = bH
	a9 = e9
	cW = fa
	cX = fb
	cY = bH
	cZ = bH
	c0 = bH
aa:
	he = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ab:
	bI = cV
	bJ = cW
	bK = 0
	bL = cY
	bM = cX
	bN = cZ
	bO = c0
ac:
	if bO == 0 {
		ba = bI
		bb = bJ
		bc = bK
		bd = bL
		be = bM
		bf = bN
		goto E
	}
	bP = bI
	bQ = bJ
	bR = bK
	bS = bL
	bT = bM
	bU = bN
	bV = bO
bH:
	hg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hg {
		ba = bP
		bb = bQ
		bc = bR
		bd = bS
		be = bT
		bf = bU
		goto E
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hh
	if hh != 0 {
		ba = bP
		bb = bQ
		bc = bR
		bd = bS
		be = bT
		bf = bU
		goto E
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ba = bP
	bb = bQ
	bc = bR
	bd = bS
	be = bT
	bf = bU
E:
	if bd == 0 {
		bg = ba
		bh = bb
		bi = bc
		bj = be
		bk = bf
		goto F
	}
	ai = ba
	aj = bb
	ak = bc
	al = bd
	am = be
	an = bf
l:
	hj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hj {
		bg = ai
		bh = aj
		bi = ak
		bj = am
		bk = an
		goto F
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hk
	if hk != 0 {
		bg = ai
		bh = aj
		bi = ak
		bj = am
		bk = an
		goto F
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bg = ai
	bh = aj
	bi = ak
	bj = am
	bk = an
F:
	if bi == 0 {
		y = bg
		z = bh
		A = b
		B = c
		C = i
		D = d
		E = j
		F = bj
		G = bk
		goto a
	}
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
ad:
	hl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hl {
		y = bl
		z = bm
		A = b
		B = c
		C = i
		D = d
		E = j
		F = bo
		G = bp
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hm
	if hm != 0 {
		y = bl
		z = bm
		A = b
		B = c
		C = i
		D = d
		E = j
		F = bo
		G = bp
		goto a
	}
	c2 = bl
	c3 = bm
	c4 = i
	c5 = bn
	c6 = d
	c7 = bo
	c8 = bp
ae:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	y = c2
	z = c3
	A = b
	B = c
	C = c4
	D = c6
	E = j
	F = c7
	G = c8
a:
	aD = y
	aE = B
	aF = z
	aG = A
	aH = C
	aI = D
	aJ = E
	aK = F
	aL = G
	goto d
G:
	hu = c
	hv = c9
	hw = d
	hx = X
	goto bf
k:
	hn = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = P
	if bW == 0 {
		goto H
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ho {
		goto H
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hp
	if hp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	hq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hq {
		goto I
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hr
	if hr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	c1 = 0
	if n == c1 {
		c9 = c1
		goto G
	}
	hs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hs {
		c9 = c1
		goto G
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ht
	bq = 0
	if ht != 0 {
		c9 = bq
		goto G
	}
	c2 = bq
	c3 = bq
	c4 = bq
	c5 = n
	c6 = d
	c7 = X
	c8 = bq
	goto ae
f:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if K == 0 {
		X = L
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eA {
		X = L
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eB
	if eB != 0 {
		X = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	X = L
	goto e
J:
	K = 0
	L = 222
	goto f
m:
	if U == 0 {
		K = V
		L = W
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ew {
		K = V
		L = W
		goto f
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ex
	if ex != 0 {
		K = V
		L = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = V
	L = W
	goto f
ag:
	eu = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eu {
		U = bA
		V = bB
		W = bC
		goto m
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ev
	if ev != 0 {
		U = bA
		V = bB
		W = bC
		goto m
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	U = bA
	V = bB
	W = bC
	goto m
ah:
	es = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < es {
		goto ai
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = et
	if et != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ai:
	if cs == 0 {
		U = cp
		V = cq
		W = cr
		goto m
	}
	bA = cp
	bB = cq
	bC = cr
	bD = cs
	goto ag
aj:
	bz = eo
	cp = 0
	cq = ep
	cr = eq
	cs = er
	goto ah
bq:
	as = 0
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		aD = as
		aE = as
		aF = as
		aG = b
		aH = as
		aI = as
		aJ = j
		aK = dp
		aL = as
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	en = 214
	o = 0
	if em == o {
		c2 = o
		c3 = o
		c4 = o
		c5 = I
		c6 = o
		c7 = en
		c8 = o
		goto ae
	}
	aD = o
	aE = o
	aF = o
	aG = b
	aH = o
	aI = o
	aJ = j
	aK = en
	aL = o
	goto d
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dt + 1
bI:
	ci = *(*int32)(unsafe.Add(a, uint32(O)+4))
	du = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < du {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = du + 1
bJ:
	ii = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	n = ii
	k = ci
	goto bu
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw + 1
bK:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dx {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx + 1
bL:
	cj = 2
	ck = b + 80
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		J = aV
		Q = aU
		bx = ck
		by = cj
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		J = aV
		Q = aU
		bx = ck
		by = cj
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	J = aV
	Q = aU
	bx = ck
	by = cj
	goto z
bx:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dE + 1
bM:
	dF = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[100])))
	cl = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[101])))
	im = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, il, cl, im)
	a = m.M
	if aW == 0 {
		goto bN
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dG {
		r = aW
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dG + 1
	r = aW
ak:
	iq = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[102])))
	ir = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dK == 0 {
		goto bO
	}
	is = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, r, dJ)
	a = m.M
	p = is
bP:
	dL = 222
	if p != 0 {
		goto bQ
	}
	dM = 0
	eo = r
	ep = dM
	eq = dL
	er = dM
	goto aj
bN:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bR
	}
	in = m.G17
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, dH, io)
	a = m.M
	if ip == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dI = Fn5328(m, cl)
	a = m.M
	if dI == 0 {
		goto J
	}
	r = dI
	goto ak
bO:
	it = m.Env.PyObject_GetAttr(m, r, dJ)
	a = m.M
	p = it
	goto bP
bQ:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cm = 0
	aX = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[103])))
	iv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[104])))
	iw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[100])))
	ix = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[105])))
	R = Fn5315(m, aX+721388, cm, iu, cm, iv, iw, ix)
	a = m.M
	if R == 0 {
		bA = cm
		bB = 0
		bC = 223
		bD = p
		goto ag
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dP + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	dQ = 0
	aq = m.Env.PyObject_VectorcallMethod(m, iz, b+80, int32(-2147483646), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto am
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	if aq == 0 {
		eo = R
		ep = dQ
		eq = 225
		er = p
		goto aj
	}
	iA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iB = m.G22
	if iA == iB {
		goto bT
	}
	S = 0
	dX = bw
	ar = p
	dY = -2147483648
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	iC = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[107])))
	if T == 0 {
		bz = R
		cp = aq
		cq = S
		cr = dL
		cs = ar
		goto ah
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dZ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dZ + 1
bV:
	aY = m.Env.PyObject_Vectorcall(m, ar, dX, dY, T)
	a = m.M
	if S == 0 {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	d6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d6 {
		goto ap
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d7
	if d7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aq:
	if aY == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	ea = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aZ = m.Env.PyObject_VectorcallMethod(m, iE, b+80, int32(-2147483645), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto ar
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	ed = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ed {
		goto as
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ee
	if ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
as:
	if aZ != 0 {
		goto bW
	}
	X = 220
	goto e
bT:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	co = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dT + 1
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto at
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	S = co
	dX = b + 80
	ar = cn
	dY = 1
	goto bU
bW:
	if k == 0 {
		goto L
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto L
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if P == 0 {
		goto M
	}
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eh {
		goto M
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ei
	if ei != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	if n == 0 {
		i = aZ
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ej {
		i = aZ
		goto b
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ek
	if ek != 0 {
		i = aZ
		goto b
	}
	eT = aZ
	goto bB
by:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	if eC&67108864 == 0 {
		goto bZ
	}
	iG = Fn5438(m, Y, c)
	a = m.M
	cw = iG
au:
	if cw == 0 {
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(N)+88))
	bE = iO
av:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = eH
	if bE == eH {
		goto B
	}
	bF = bE
	goto bz
bZ:
	iH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < iI {
		goto n
	}
	if -1 < eC {
		goto n
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if iJ&1073741824 == 0 {
		goto n
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if iK&64 == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if ct == 0 {
		goto b0
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if eD < 1 {
		goto k
	}
	cu = ct + 16
	eE = eD
b1:
	iL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if iL == c {
		bE = a0
		goto av
	}
	eF = eE + -1
	if eF == 0 {
		goto k
	}
	cu = cu + 4
	eE = eF
	goto b1
n:
	iN = m.Env.PyErr_GivenExceptionMatches(m, Y, c)
	a = m.M
	cw = iN
	goto au
b0:
	cv = Y
b2:
	if cv == 0 {
		goto b3
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if eG != c {
		cv = eG
		goto b2
	}
	bE = a0
	goto av
b3:
	iM = m.G19
	cw = base.B2i32(c == iM)
	goto au
bD:
	iW = m.Env.PyObject_GetAttr(m, l, eV)
	a = m.M
	at = iW
	goto bE
aw:
	aD = e1
	aE = c
	aF = f
	aG = b
	aH = i
	aI = d
	aJ = j
	aK = 233
	aL = 0
	goto d
ax:
	y = g
	z = f
	A = b
	B = c
	C = i
	D = d
	E = j
	F = 235
	G = 0
	goto a
ay:
	bl = g
	bm = f
	bn = e
	bo = 235
	bp = 0
	goto ad
az:
	y = g
	z = f
	A = b
	B = c
	C = i
	D = d
	E = j
	F = 236
	G = ax
	goto a
aA:
	y = g
	z = f
	A = b
	B = c
	C = i
	D = d
	E = j
	F = 242
	G = 0
	goto a
aB:
	hi = 0
	ai = g
	aj = f
	ak = hi
	al = e
	am = 242
	an = hi
	goto l
b4:
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i9 = m.G22
	if i8 == i9 {
		goto b5
	}
	au = q
	fg = bw
	fh = -2147483647
	aa = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	cA = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jb
	ab = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[112])))
	if ab == 0 {
		fr = au
		fs = Z
		ft = aa
		goto b7
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fi {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi + 1
b8:
	g = m.Env.PyObject_Vectorcall(m, au, fg, fh, ab)
	a = m.M
	if aa == 0 {
		goto N
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fj {
		goto N
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fk
	if fk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fl {
		goto aC
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fm
	if fm != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fn {
		goto aD
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fo
	if fo != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aD:
	fp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fp {
		goto aE
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fq
	if fq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	if g != 0 {
		goto b9
	}
	cB = 0
	fr = cB
	fs = cB
	ft = cB
b7:
	fu = 0
	cP = fu
	cQ = fr
	cR = fs
	cS = 233
	cT = fu
	cU = ft
ca:
	if cQ == 0 {
		goto cb
	}
	cV = cP
	a9 = cQ
	cW = f
	cX = cS
	cY = cR
	cZ = cT
	c0 = cU
	goto aa
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	f = m.Env.PyObject_VectorcallMethod(m, iY, b+80, int32(-2147483646), int32(0))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	eZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eZ {
		goto aG
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e0
	if e0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	e1 = 0
	if f == 0 {
		e2 = 0
		aD = e1
		aE = c
		aF = e2
		aG = b
		aH = i
		aI = d
		aJ = j
		aK = 231
		aL = e2
		goto d
	}
	e3 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[100])))
	cx = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[113])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cx, i0)
	a = m.M
	if a1 == 0 {
		goto cc
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e4 {
		q = a1
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e4 + 1
	q = a1
aH:
	i4 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[114])))
	i5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if e8 == 0 {
		goto cd
	}
	i6 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l, e7)
	a = m.M
	Z = i6
ce:
	if Z != 0 {
		goto b4
	}
	e9 = q
	fa = f
	fb = 233
	goto bG
cc:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto cf
	}
	i1 = m.G17
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, e5, i2)
	a = m.M
	if i3 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	e6 = Fn5328(m, cx)
	a = m.M
	if e6 == 0 {
		goto aw
	}
	q = e6
	goto aH
cd:
	i7 = m.Env.PyObject_GetAttr(m, l, e7)
	a = m.M
	Z = i7
	goto ce
b5:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fc {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fc + 1
cg:
	fd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fd {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fd + 1
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	au = cy
	fg = b + 80
	fh = 2
	aa = cz
	goto b6
aJ:
	y = g
	z = f
	A = b
	B = c
	C = i
	D = d
	E = j
	F = 243
	G = aB
	goto a
cb:
	bI = cP
	bJ = f
	bK = 0
	bL = cR
	bM = cS
	bN = cT
	bO = cU
	goto ac
ci:
	aM = g
	aN = c
	aO = f
	H = b
	aP = i
	aQ = d
	aR = g4
	aS = aB
	goto W
b9:
	jc = m.G12
	if g == jc {
		goto aK
	}
	jd = m.G11
	if g == jd {
		goto aK
	}
	je = m.G5
	if g != je {
		goto cj
	}
aK:
	jf = m.G12
	fx = base.B2i32(g == jf)
ck:
	fy = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[100])))
	cC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[115])))
	jh = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cC, jh)
	a = m.M
	if a2 == 0 {
		goto cl
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fz {
		e = a2
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fz + 1
	e = a2
O:
	if fx == 0 {
		goto cm
	}
	if e == 0 {
		goto ax
	}
	fB = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[100])))
	cD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[101])))
	jn = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cD, jn)
	a = m.M
	if a3 == 0 {
		goto cn
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fC {
		s = a3
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fC + 1
	s = a3
aL:
	jr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[116])))
	js = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fG == 0 {
		goto co
	}
	jt = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, s, fF)
	a = m.M
	ac = jt
cp:
	if ac != 0 {
		goto cq
	}
	ai = g
	aj = f
	ak = e
	al = s
	am = 235
	an = 0
	goto l
cj:
	fv = 0
	fw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fv <= fw {
		fx = fw
		goto ck
	}
	y = g
	z = f
	A = b
	B = c
	C = i
	D = d
	E = j
	F = 234
	G = fv
	goto a
cl:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto aM
	}
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fA, jj)
	a = m.M
	if jk != 0 {
		goto cr
	}
	e = 0
	goto O
aM:
	jl = Fn5328(m, cC)
	a = m.M
	e = jl
	goto O
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cm:
	if e == 0 {
		goto aA
	}
	gq = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[100])))
	cJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[101])))
	jO = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cJ, jO)
	a = m.M
	if a6 == 0 {
		goto cs
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		v = a6
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gr + 1
	v = a6
aN:
	jS = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[117])))
	jT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if gv == 0 {
		goto ct
	}
	jU = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, v, gu)
	a = m.M
	af = jU
cu:
	if af != 0 {
		goto cv
	}
	ai = g
	aj = f
	ak = v
	al = e
	am = 242
	an = 0
	goto l
cn:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cw
	}
	jo = m.G17
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, fD, jp)
	a = m.M
	if jq == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fE = Fn5328(m, cD)
	a = m.M
	if fE == 0 {
		goto ay
	}
	s = fE
	goto aL
co:
	ju = m.Env.PyObject_GetAttr(m, s, fF)
	a = m.M
	ac = ju
	goto cp
cq:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto aO
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aO:
	jv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[114])))
	jw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fK == 0 {
		goto cx
	}
	jx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, l, fJ)
	a = m.M
	av = jx
cy:
	if av != 0 {
		goto cz
	}
	fL = 0
	bP = g
	bQ = f
	bR = e
	bS = fL
	bT = 235
	bU = fL
	bV = ac
	goto bH
cx:
	jy = m.Env.PyObject_GetAttr(m, l, fJ)
	a = m.M
	av = jy
	goto cy
cz:
	jz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jA = m.G22
	if jz == jA {
		goto cA
	}
	aw = 0
	fQ = cf
	a4 = e
	fR = -2147483646
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = Fn5318(m, a4, fQ, fR)
	a = m.M
	if aw == 0 {
		goto P
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fS {
		goto P
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fT
	if fT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	fU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fU {
		goto aP
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fV
	if fV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	fW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aR:
	if ax == 0 {
		goto ax
	}
	f0 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[100])))
	cG = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[101])))
	jC = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cG, jC)
	a = m.M
	if a5 == 0 {
		goto cC
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f1 {
		t = a5
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f1 + 1
	t = a5
aS:
	jG = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[118])))
	jH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if f5 == 0 {
		goto cD
	}
	jI = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, t, f4)
	a = m.M
	u = jI
cE:
	if u != 0 {
		goto cF
	}
	ai = g
	aj = f
	ak = 0
	al = t
	am = 236
	an = ax
	goto l
cA:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fM {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fM + 1
cG:
	fN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fN {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fN + 1
cH:
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto aT
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	if fP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	aw = cF
	fQ = b + 80
	a4 = cE
	fR = 3
	goto cB
cC:
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto cI
	}
	jD = m.G17
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, f2, jE)
	a = m.M
	if jF == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	f3 = Fn5328(m, cG)
	a = m.M
	if f3 == 0 {
		goto az
	}
	t = f3
	goto aS
cD:
	jJ = m.Env.PyObject_GetAttr(m, t, f4)
	a = m.M
	u = jJ
	goto cE
cF:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f6 {
		goto aU
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f7
	if f7 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	jK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jL = m.G22
	if jK == jL {
		goto cJ
	}
	ad = 0
	gc = -2147483647
	gd = bw
	ay = u
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	jM = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[119])))
	if ae == 0 {
		gn = ad
		gp = ay
		goto cL
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ge {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge + 1
cM:
	gf = m.Env.PyObject_Vectorcall(m, ay, gd, gc, ae)
	a = m.M
	if ad == 0 {
		goto Q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gg {
		goto Q
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gh
	if gh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gi {
		goto aV
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gj
	if gj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	gk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gk {
		goto aW
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	if gf != 0 {
		goto cN
	}
	gm = 0
	gn = gm
	gp = gm
cL:
	bI = g
	bJ = f
	bK = gn
	bL = 0
	bM = 236
	bN = ax
	bO = gp
	goto ac
cJ:
	cH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < f8 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = f8 + 1
cO:
	f9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f9 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f9 + 1
cP:
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		goto aX
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gb
	if gb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aX:
	ad = cI
	gc = 2
	gd = b + 80
	ay = cH
	goto cK
cN:
	aM = g
	aN = c
	aO = f
	H = b
	aP = i
	aQ = d
	aR = gf
	aS = ax
	goto W
cs:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto cQ
	}
	jP = m.G17
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, gs, jQ)
	a = m.M
	if jR == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gt = Fn5328(m, cJ)
	a = m.M
	if gt == 0 {
		goto aB
	}
	v = gt
	goto aN
ct:
	jV = m.Env.PyObject_GetAttr(m, v, gu)
	a = m.M
	af = jV
	goto cu
cv:
	gw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gw {
		goto aY
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gx
	if gx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aY:
	jW = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[114])))
	jX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if gz == 0 {
		goto cR
	}
	jY = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, l, gy)
	a = m.M
	az = jY
cS:
	if az != 0 {
		goto cT
	}
	gA = 0
	cV = g
	a9 = af
	cW = f
	cX = 242
	cY = e
	cZ = gA
	c0 = gA
	goto aa
cR:
	jZ = m.Env.PyObject_GetAttr(m, l, gy)
	a = m.M
	az = jZ
	goto cS
cT:
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j1 = m.G22
	if j0 == j1 {
		goto cU
	}
	aA = 0
	gF = cf
	a7 = e
	gG = -2147483646
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = Fn5318(m, a7, gF, gG)
	a = m.M
	if aA == 0 {
		goto R
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gH {
		goto R
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gI
	if gI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	gJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gJ {
		goto aZ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gK
	if gK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	gL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a1:
	if aB == 0 {
		goto aA
	}
	gP = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[100])))
	cM = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[101])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cM, j3)
	a = m.M
	if a8 == 0 {
		goto cW
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gQ {
		w = a8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gQ + 1
	w = a8
a2:
	j7 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[120])))
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gU == 0 {
		goto cX
	}
	j9 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, w, gT)
	a = m.M
	x = j9
cY:
	if x != 0 {
		goto cZ
	}
	bl = g
	bm = f
	bn = w
	bo = 243
	bp = aB
	goto ad
cU:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gB {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gB + 1
c0:
	gC = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gC {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gC + 1
c1:
	gD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gD {
		goto a3
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gE
	if gE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	aA = cL
	gF = b + 80
	a7 = cK
	gG = 3
	goto cV
cW:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto c2
	}
	j4 = m.G17
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gR, j5)
	a = m.M
	if j6 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	gS = Fn5328(m, cM)
	a = m.M
	if gS == 0 {
		goto aJ
	}
	w = gS
	goto a2
cX:
	ka = m.Env.PyObject_GetAttr(m, w, gT)
	a = m.M
	x = ka
	goto cY
cZ:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto a4
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a4:
	kb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kc = m.G22
	if kb == kc {
		goto c3
	}
	aC = x
	ag = 0
	g1 = -2147483647
	g2 = bw
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	kd = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[119])))
	if ah == 0 {
		hc = aC
		hd = ag
		goto c5
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g3 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3 + 1
c6:
	g4 = m.Env.PyObject_Vectorcall(m, aC, g2, g1, ah)
	a = m.M
	if ag == 0 {
		goto S
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g5 {
		goto S
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g6
	if g6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g7 {
		goto a5
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g8
	if g8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a5:
	g9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a6:
	if g4 != 0 {
		goto ci
	}
	hb = 0
	hc = hb
	hd = hb
c5:
	cP = g
	cQ = hc
	cR = hd
	cS = 243
	cT = aB
	cU = 0
	goto ca
c3:
	cN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gX {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gX + 1
c7:
	gY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gY {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gY + 1
c8:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gZ {
		goto a7
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g0
	if g0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a7:
	aC = cN
	ag = cO
	g1 = 2
	g2 = b + 80
	goto c4
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, s, h, t, e, u, v, U, p, V, i, w, k, W, X int32
	var Y, x, y, Z, aa, ab, z, c, ac, ad, q, r, A, B, C, D int32
	var j, f, E, F, d, G, H, I, J, K, l, n, L, N, O, g int32
	var P, Q, R, S, o int32
	_ = Y
	T = m.G0
	b = T - 32
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto g
	}
	if s == 0 {
		goto f
	}
	Fn6066(m, l3)
	a = m.M
g:
	x = m.G1
	Fn5905(m, x+47734, 1091, x+1278)
	a = m.M
	o = 0
c:
	m.G0 = b + 32
	return o
b:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		o = g
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
	goto c
a:
	O = m.G1
	Fn5905(m, O+47734, 1093, O+1278)
	a = m.M
	g = 0
	goto b
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = m.G22
	if ac == ad {
		goto k
	}
	j = c
	f = 0
	E = b + 28
	F = -2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	d = Fn5898(m, j, E, F)
	a = m.M
	if f == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if d == 0 {
		goto a
	}
	K = 0
	l = Fn6058(m, d, 1, K)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == K {
		goto m
	}
	if 1073741823 < n {
		g = l
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = l
	goto b
n:
	y = m.Env.PyErr_Occurred(m)
	a = m.M
	if y == 0 {
		goto o
	}
	Z = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_GivenExceptionMatches(m, y, aa)
	a = m.M
	if ab == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	z = Fn5908(m, p)
	a = m.M
	if z == 0 {
		goto a
	}
	c = z
	goto d
f:
	if l2 != 2 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
r:
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, U, p, V)
	a = m.M
	if i == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	c = i
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, k+104387, b)
	a = m.M
	goto g
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
s:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	j = q
	f = r
	E = b + 24
	F = 2
	goto l
m:
	if 1073741823 < n {
		goto a
	}
	N = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dg, hT, b, hU, cc, cd, dh, hV, hW, Z, bm, hX, hY, hZ, bn, di int32
	var e, dj, dk, h0, h1, at, bo, h2, h3, h4, dl, dm, dn, h5, h6, aa int32
	var ce, h7, do, bp, cf, dp, c, dq, dr, ds, h8, cg, h9, aC, dt, du int32
	var ia, ib, ic, dv, C, dw, id, ch, ie, aD, dx, dy, ig, ih, ii, dz int32
	var H, ij, ik, dA, dB, dC, dD, dE, il, im, aE, aF, dF, dG, ci, cj int32
	var dH, dI, ab, Q, bq, br, D, dJ, dK, dL, dM, dN, bs, in, dO, io int32
	var dP, ip, iq, w, dQ, ck, ir, is, u, dR, cl, dS, dT, dU, it, iu int32
	var iv, dV, dW, dX, iw, cm, bt, dY, dZ, d0, d1, d2, d3, ix, d4, iy int32
	var d5, iz, iA, bu, bv, iB, iC, aG, aH, d6, d7, cn, co, d8, d9, R int32
	var bw, bx, ac, au, ea, eb, cp, ec, ed, ee, ef, eg, by, eh, E, cq int32
	var ei, iD, ej, iE, ek, iF, iG, av, iH, iI, aI, aJ, el, em, cr, cs int32
	var en, eo, S, ad, bz, bA, iJ, ep, eq, er, es, et, eu, ev, ae, iK int32
	var ew, iL, ex, iM, iN, k, ey, ez, eA, iO, eB, iP, iQ, iR, iS, eC int32
	var iT, iU, eD, iV, eE, eF, eG, eH, af, eI, eJ, iW, iX, ct, cu, eK int32
	var eL, iY, bB, bC, aK, cv, cw, ag, eM, eN, eO, eP, T, I, eQ, iZ int32
	var J, eR, eS, i0, eT, i1, eU, i2, i3, i, aw, i4, eV, i5, eW, i6 int32
	var i7, x, eX, eY, i8, i9, h, eZ, cx, e0, e1, e2, ja, jb, e3, jc int32
	var e4, jd, e5, e6, e7, je, e8, e9, fa, jf, fb, jg, fc, fd, fe, ff int32
	var fg, jh, fh, ji, fi, jj, fj, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, cy, fk, fl, cz, aL, ju, bD, cA, fm, K, fn, fo, fp, fq, fr int32
	var fs, jv, cB, ft, jw, jx, fu, f, d, jy, jz, g, cC, cD, jA, jB int32
	var fv, cE, jC, jD, F, cF, jE, fw, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, bE, cG, bF, jQ, jR, fx, jS, jT, j, L, jU, jV, bG int32
	var cH, fy, fz, fA, fB, cI, fC, aM, fD, v, fE, fF, aN, jW, jX, G int32
	var fG, ax, aO, fH, fI, jY, jZ, cJ, cK, fJ, fK, fL, fM, aP, fN, cL int32
	var fO, ay, fP, fQ, fR, fS, j0, j1, cM, cN, fT, fU, fV, fW, cO, aQ int32
	var fX, fY, cP, fZ, f0, bH, f1, f2, az, j2, j3, cQ, cR, f3, f4, f5 int32
	var f6, f7, cS, aR, f8, f9, ga, gb, bI, j4, j5, N, aS, gc, gd, ge int32
	var gf, j6, j7, cT, cU, gg, gh, gi, gj, gk, gl, aT, cV, aU, gm, gn int32
	var gp, gq, ah, j8, j9, bJ, cW, gr, gs, gt, gu, aV, gv, cX, gw, ka int32
	var gx, gy, gz, gA, gB, bK, aW, bL, bM, O, cY, kb, gC, kc, kd, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, aX, ai, cZ, kn, ko, kp, gD, kq int32
	var kr, gE, gF, gG, gH, gI, aY, gJ, gK, gL, gM, gN, ks, kt, gO, c0 int32
	var c1, gP, gQ, gR, gS, c2, aZ, gT, gU, a0, gV, gW, gX, gY, gZ, g0 int32
	var c3, g1, g2, g3, a1, aj, ak, al, c4, c5, c6, a2, g4, g5, a3, a4 int32
	var a5, g6, g7, c7, g8, g9, ha, hb, hc, hd, he, a6, bN, aA, bO, bP int32
	var bQ, bR, bS, bT, bU, hf, hg, c8, c9, da, db, dc, dd, de, df, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, hh, hi, a7, a8, a9, ba, bb, bc, bd int32
	var b3, b4, b5, b6, b7, b8, b9, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, am, an, ao, ap, aq, ar, as, hu, hv, hw, be, l, n, o int32
	var p, q, r, s, t, hx, y, z, U, P, V, W, X, Y, A, B int32
	var ca, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, bf, aB, bg, bh int32
	var bi, bj, hJ, hK, hL, hM, hN, hO, hP, hQ, cb, hR, hS, bk, bl int32
	var ku int64
	_, _, _, _ = hZ, h4, iR, js
	dg = 0
	hT = m.G0
	b = hT - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	hU = m.G1
	ku = *(*int64)(unsafe.Add(a, uint32(hU)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ku
	if l3 == dg {
		goto O
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto d
	}
	if cc == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo + 31785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo + 104795
	h2 = m.G13
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_Format(m, h3, bo+104387, b+32)
	a = m.M
d:
	hu = m.G1
	Fn6807(m, hu+31756, 242, hu+839)
	a = m.M
	bk = b
	bl = 0
h:
	m.G0 = bk + 128
	return bl
Q:
	if bf == 0 {
		goto o
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hJ {
		goto o
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hK
	if hK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
o:
	if bi == 0 {
		goto p
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hL {
		goto p
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hM
	if hM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
p:
	if bh == 0 {
		goto q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hN {
		goto q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hO
	if hO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	if bj == 0 {
		goto r
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hP {
		goto r
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hQ
	if hQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if cb == 0 {
		bk = aB
		bl = bg
		goto h
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hR {
		bk = aB
		bl = bg
		goto h
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hS
	if hS != 0 {
		bk = aB
		bl = bg
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bk = aB
	bl = bg
	goto h
b:
	ca = *(*int32)(unsafe.Add(a, uint32(P)+120))
	if ca == 0 {
		goto s
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hy {
		goto s
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hz
	if hz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
s:
	if y == 0 {
		goto t
	}
	hA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hA {
		goto t
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hB
	if hB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	hC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hC {
		goto u
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hD
	if hD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto v
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hF
	if hF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	hG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hG {
		goto w
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hH
	if hH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	hI = m.G1
	Fn6807(m, hI+31756, X, hI+839)
	a = m.M
	bf = U
	aB = P
	bg = 0
	bh = V
	bi = W
	bj = Y
	goto Q
a:
	hx = 0
	y = l
	z = n
	U = o
	P = p
	V = q
	W = r
	X = s
	Y = t
	A = hx
	B = hx
	goto b
R:
	be = 0
	l = be
	n = be
	o = hv
	p = b
	q = be
	r = be
	s = hw
	t = be
	goto a
aY:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[124])))
	aa = Fn6799(m, at, h6)
	a = m.M
	if aa != 0 {
		goto aZ
	}
	g8 = at
	g9 = dn
	ha = 252
a0:
	hb = g8
	hc = g9
	hd = 0
	he = ha
a1:
	a6 = 0
	bN = a6
	aA = hb
	bO = hc
	bP = a6
	bQ = hd
	bR = he
	bS = a6
	bT = a6
	bU = a6
x:
	hf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hf {
		goto S
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hg
	if hg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	c8 = bN
	c9 = bO
	da = bS
	db = bP
	dc = bQ
	dd = bR
	de = bT
	df = bU
a2:
	if db == 0 {
		a7 = c8
		a8 = c9
		a9 = da
		ba = dc
		bb = dd
		bc = de
		bd = df
		goto y
	}
	bV = c8
	bW = c9
	bX = da
	bY = db
	bZ = dc
	b0 = dd
	b1 = de
	b2 = df
a3:
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		a7 = bV
		a8 = bW
		a9 = bX
		ba = bZ
		bb = b0
		bc = b1
		bd = b2
		goto y
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hi
	if hi != 0 {
		a7 = bV
		a8 = bW
		a9 = bX
		ba = bZ
		bb = b0
		bc = b1
		bd = b2
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	a7 = bV
	a8 = bW
	a9 = bX
	ba = bZ
	bb = b0
	bc = b1
	bd = b2
y:
	if bc == 0 {
		goto a4
	}
	b3 = a7
	b4 = a8
	b5 = bd
	b6 = ba
	b7 = bb
	b8 = a9
	b9 = bc
a5:
	hj = 0
	hk = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hk {
		l = b3
		n = hj
		o = b4
		p = b
		q = b5
		r = b6
		s = b7
		t = b8
		goto a
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hl
	hm = 0
	if hl != 0 {
		y = b3
		z = hj
		U = b4
		P = b
		V = b5
		W = b6
		X = b7
		Y = b8
		A = hm
		B = hm
		goto b
	}
	hn = b3
	ho = b4
	hp = b5
	hq = b6
	hr = b7
	hs = b8
	ht = b9
a6:
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
	am = hn
	an = ho
	ao = b
	ap = hp
	aq = hq
	ar = hr
	as = hs
e:
	l = am
	n = 0
	o = an
	p = ao
	q = ap
	r = aq
	s = ar
	t = as
	goto a
a7:
	if Z == 0 {
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
z:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dj
	dk = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[125])))
	at = Fn6798(m, h1, b+96, 1)
	a = m.M
	if at != 0 {
		goto aY
	}
	hv = dj
	hw = 252
	goto R
O:
	if l2 != 1 {
		goto aX
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	e = bn
	goto z
P:
	hV = m.G1
	hW = Fn6927(m, l3, l1+l2<<2, b+96, b+84, l2, cc, hV+31785)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if hW < 0 {
		goto a7
	}
	if l2 != 0 {
		e = Z
		goto z
	}
	if Z != 0 {
		e = Z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm + 31785
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm + 104795
	hX = m.G13
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_Format(m, hY, bm+104387, b+64)
	a = m.M
	goto d
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dh {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dh + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	goto P
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if h7 != 0 {
		bp = 0
		cf = ce
		goto T
	}
	if ce <= 1073741823 {
		goto ba
	}
	c = aa
A:
	dq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	ds = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[126])))
	cg = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[127])))
	h9 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, h8, cg, h9)
	a = m.M
	if aC == 0 {
		goto bb
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dt {
		C = aC
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dt + 1
	C = aC
V:
	dw = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[126])))
	ch = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[128])))
	ie = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, id, ch, ie)
	a = m.M
	if aD == 0 {
		goto bc
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dx {
		H = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dx + 1
	H = aD
W:
	ij = m.Env.PyObject_IsInstance(m, e, C)
	a = m.M
	if ij != 0 {
		goto bd
	}
	ik = m.Env.PyObject_IsInstance(m, e, H)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto Y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	if ik != 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
be:
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = m.G22
	if il == im {
		goto bf
	}
	ab = c
	Q = 0
	bq = b + 100
	br = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	D = Fn6806(m, ab, bq, br)
	a = m.M
	if Q == 0 {
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dJ {
		goto C
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dK
	if dK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	dL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dL {
		goto Z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dM
	if dM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	dN = 0
	if D != 0 {
		goto bg
	}
	bs = 0
	l = bs
	n = bs
	o = c
	p = b
	q = dN
	r = bs
	s = 256
	t = bs
	goto a
T:
	if 1073741823 < cf {
		c = bp
		goto A
	}
	dp = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dp
	if dp != 0 {
		c = bp
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = bp
	goto A
ba:
	do = ce + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	bp = aa
	cf = do
	goto T
aa:
	hv = c
	hw = 254
	goto R
bb:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bh
	}
	ia = m.G17
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, du, ib)
	a = m.M
	if ic == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	dv = Fn6810(m, cg)
	a = m.M
	if dv == 0 {
		goto aa
	}
	C = dv
	goto V
ab:
	g8 = C
	g9 = c
	ha = 254
	goto a0
bc:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bi
	}
	ig = m.G17
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, dy, ih)
	a = m.M
	if ii == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	dz = Fn6810(m, ch)
	a = m.M
	if dz == 0 {
		goto ab
	}
	H = dz
	goto W
ac:
	c7 = 0
	l = c7
	n = c7
	o = c
	p = b
	q = g7
	r = D
	s = 257
	t = c7
	goto a
f:
	g6 = 0
	bV = a4
	bW = c
	bX = g6
	bY = E
	bZ = au
	b0 = 263
	b1 = a5
	b2 = g6
	goto a3
ad:
	a4 = 0
	a5 = ev
	goto f
ae:
	if a2 == 0 {
		goto D
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g4 {
		goto D
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g5
	if g5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
D:
	a3 = 0
	if c5 == a3 {
		c8 = c4
		c9 = c
		da = a3
		db = E
		dc = au
		dd = c6
		de = ag
		df = a3
		goto a2
	}
	bN = c4
	aA = c5
	bO = c
	bP = E
	bQ = au
	bR = c6
	bS = a3
	bT = ag
	bU = a3
	goto x
c:
	c4 = aj
	c5 = ak
	c6 = al
	a2 = J
	goto ae
E:
	aj = 0
	ak = T
	al = aw
	goto c
g:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[129])))
	g = Fn6968(m, f, jz)
	a = m.M
	if g != 0 {
		goto bj
	}
	cC = 0
	l = cC
	n = cC
	o = c
	p = b
	q = f
	r = d
	s = 267
	t = cC
	goto a
i:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d3 + 1
bk:
	ix = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[130])))
	iy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if d5 == 0 {
		goto bl
	}
	iz = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, e, d4)
	a = m.M
	bu = iz
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	if bu != 0 {
		goto bn
	}
	bv = 0
	b3 = bv
	b4 = c
	b5 = bv
	b6 = bv
	b7 = 260
	b8 = bv
	b9 = c
	goto a5
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dZ {
		goto af
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d0
	if d0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto i
bf:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dF + 1
bo:
	dG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dG {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG + 1
bp:
	ci = 2
	cj = b + 96
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		ab = aE
		Q = aF
		bq = cj
		br = ci
		goto B
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dI
	if dI != 0 {
		ab = aE
		Q = aF
		bq = cj
		br = ci
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aE
	Q = aF
	bq = cj
	br = ci
	goto B
bg:
	in = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[131])))
	io = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dP == 0 {
		goto bq
	}
	ip = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, D, dO)
	a = m.M
	w = ip
br:
	if w == 0 {
		g7 = dN
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ + 1
bs:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	u = m.Env.PyObject_VectorcallMethod(m, is, b+96, int32(-2147483647), ck)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		goto F
	}
	cl = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		dT = cl
		goto bt
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS
bt:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if u == 0 {
		g7 = ck
		goto ac
	}
	it = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iu = m.G37
	if it != iu {
		goto ag
	}
	iv = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, u)
	a = m.M
	if iv == 0 {
		goto ag
	}
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	if dV <= 1073741823 {
		goto bu
	}
	f = u
	d = D
	goto g
bq:
	iq = m.Env.PyObject_GetAttr(m, D, dO)
	a = m.M
	w = iq
	goto br
ah:
	if 1073741823 < cm {
		f = bt
		d = D
		goto g
	}
	dY = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		f = bt
		d = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = bt
	d = D
	goto g
ag:
	dX = m.Env.PySequence_List(m, u)
	a = m.M
	if dX != 0 {
		goto bv
	}
	hb = u
	hc = c
	hd = D
	he = 257
	goto a1
bu:
	dW = dV + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dW
	cm = dW
	bt = u
	goto ah
bv:
	iw = *(*int32)(unsafe.Add(a, uint32(u)))
	cm = iw
	bt = dX
	goto ah
bl:
	iA = m.Env.PyObject_GetAttr(m, e, d4)
	a = m.M
	bu = iA
	goto bm
bn:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iC = m.G22
	if iB == iC {
		goto bw
	}
	R = 0
	bw = b + 100
	bx = -2147483647
	ac = c
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	au = Fn6806(m, ac, bw, bx)
	a = m.M
	if R == 0 {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ea {
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eb
	if eb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ec = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ec {
		goto ai
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ed
	if ed != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ai:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto aj
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if au != 0 {
		goto bx
	}
	by = 0
	l = by
	n = by
	o = c
	p = b
	q = ee
	r = by
	s = 260
	t = by
	goto a
bw:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6 + 1
by:
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7 + 1
bz:
	cn = 2
	co = b + 96
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		R = aH
		bw = co
		bx = cn
		ac = aG
		goto G
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		R = aH
		bw = co
		bx = cn
		ac = aG
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = aH
	bw = co
	bx = cn
	ac = aG
	goto G
bx:
	eh = 0
	E = m.Env.PyList_New(m, eh)
	a = m.M
	if E == 0 {
		cq = 0
		l = cq
		n = cq
		o = c
		p = b
		q = cq
		r = au
		s = 261
		t = eh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bA:
	iD = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[130])))
	iE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if ek == 0 {
		goto bB
	}
	iF = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, e, ej)
	a = m.M
	av = iF
bC:
	if av != 0 {
		goto bD
	}
	a4 = c
	a5 = 0
	goto f
bB:
	iG = m.Env.PyObject_GetAttr(m, e, ej)
	a = m.M
	av = iG
	goto bC
bD:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = m.G22
	if iH == iI {
		goto bE
	}
	S = 0
	ad = c
	bz = b + 100
	bA = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	iJ = Fn6806(m, ad, bz, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	if S == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	er = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < er {
		goto ak
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = es
	if es != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	et = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < et {
		goto al
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu
	if eu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	ev = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae == ev {
		goto ad
	}
	iK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[131])))
	iL = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if ex == 0 {
		goto bF
	}
	iM = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, ae, ew)
	a = m.M
	k = iM
bG:
	if k == 0 {
		goto ad
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto am
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eA
	iO = m.G5
	if k != iO {
		goto bH
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB + 9250
	iP = m.G4
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, eB+104551, b)
	a = m.M
	iS = m.G5
	a4 = iS
	a5 = eA
	goto f
bE:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < el {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = el + 1
bI:
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = em + 1
bJ:
	cr = 2
	cs = b + 96
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		S = aJ
		ad = aI
		bz = cs
		bA = cr
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	if eo != 0 {
		S = aJ
		ad = aI
		bz = cs
		bA = cr
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aJ
	ad = aI
	bz = cs
	bA = cr
	goto I
bF:
	iN = m.Env.PyObject_GetAttr(m, ae, ew)
	a = m.M
	k = iN
	goto bG
bH:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iT = m.G10
	iU = m.G1
	if eC == iT {
		goto bK
	}
	eD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[132])))
	iV = m.G38
	if eC != iV {
		goto bL
	}
bK:
	eE = m.Env.PyDict_Size(m, k)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(k)))
	if eF <= 1073741823 {
		goto bM
	}
	aK = k
	cv = eE
	cw = 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	if aK != 0 {
		ag = aK
		eM = cv
		eN = cw
		goto ao
	}
	a4 = k
	a5 = 0
	goto f
ao:
	eO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eO {
		goto ap
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eP
	if eP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	I = T
K:
	eQ = 0
	iZ = Fn6959(m, ag, eM, b+124, b+120, eQ, eN)
	a = m.M
	switch iZ + 1 {
	case 0:
		c4 = eQ
		c5 = T
		c6 = 263
		a2 = I
		goto ae
	case 1:
		goto bN
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	i0 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[133])))
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if eU == 0 {
		goto bO
	}
	i2 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, e, eT)
	a = m.M
	i = i2
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	aw = 264
	if i == 0 {
		goto E
	}
	i4 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[134])))
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if eW == 0 {
		goto bQ
	}
	i6 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, e, eV)
	a = m.M
	x = i6
bR:
	if x == 0 {
		goto E
	}
	eX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eX + 1
bS:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	h = m.Env.PyObject_VectorcallMethod(m, i9, b+96, int32(-2147483647), eY)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		goto M
	}
	cx = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cx
	if cx != 0 {
		e1 = cx
		goto bT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e0 {
		goto M
	}
	e1 = e0
bT:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e2
	if e2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if h == 0 {
		goto E
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jb = m.G24
	if ja != jb {
		goto bU
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jc = m.G24
	if e3 != jc {
		goto N
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(e4) {
		goto bV
	}
	jd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e5 = jd * (1 - e4&3)
	if e5 != 0 {
		goto bW
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		aL = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
	aL = h
j:
	ju = *(*int32)(unsafe.Add(a, uint32(i)))
	bD = aL
	cA = ju
bX:
	if 1073741823 < cA {
		K = bD
		goto k
	}
	fm = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fm
	if fm != 0 {
		K = bD
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	K = bD
k:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fn {
		goto aq
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fo
	if fo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	fp = 0
	fq = m.Env.PySequence_Contains(m, K, J)
	a = m.M
	if fp <= fq {
		goto bY
	}
	aj = fp
	ak = K
	al = aw
	goto c
ar:
	ag = af
	eM = 0
	eN = eH
	goto ao
bL:
	if eD == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	eH = 0
	af = m.Env.PyObject_VectorcallMethod(m, eD, b+96, int32(-2147483647), eH)
	a = m.M
	if af != 0 {
		goto b0
	}
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	a4 = k
	a5 = eI
	goto f
bM:
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF + eG
	aK = k
	cv = eE
	cw = eG
	goto an
l:
	aK = bB
	cv = bC
	cw = 0
	goto an
bZ:
	iY = m.Env.PyObject_GetIter(m, k)
	a = m.M
	bB = iY
	bC = 0
	goto l
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iW = m.G32
	if eJ == iW {
		goto ar
	}
	iX = m.G37
	if eJ == iX {
		goto ar
	}
	ct = m.Env.PyObject_GetIter(m, af)
	a = m.M
	cu = 0
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eK {
		bB = ct
		bC = cu
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eL
	if eL != 0 {
		bB = ct
		bC = cu
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	bB = ct
	bC = cu
	goto l
b1:
	fu = 0
	aj = fu
	ak = fu
	al = 261
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	bD = i
	cA = cz
	goto bX
bN:
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto at
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	Fn6783(m, I)
	a = m.M
	f = E
	d = au
	goto g
bO:
	i3 = m.Env.PyObject_GetAttr(m, e, eT)
	a = m.M
	i = i3
	goto bP
bQ:
	i7 = m.Env.PyObject_GetAttr(m, e, eV)
	a = m.M
	x = i7
	goto bR
au:
	if cy != 0 {
		aL = cy
		goto j
	}
	aj = h
	ak = T
	al = aw
	goto c
bU:
	jt = m.Env.PyNumber_Or(m, i, h)
	a = m.M
	cy = jt
	goto au
N:
	ff = *(*int32)(unsafe.Add(a, uint32(e3)+48))
	if ff == 0 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+60))
	if fg == 0 {
		goto m
	}
	jh = m.G34
	fh = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	if jh != fh {
		cy = fh
		goto au
	}
	ji = m.G34
	fi = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < fi {
		goto m
	}
	jj = m.G34
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = fj
	if fj != 0 {
		goto m
	}
	jk = m.G34
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 124
	jl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jm
	jp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	jq = m.G13
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, jp+104640, b+16)
	a = m.M
	aj = h
	ak = T
	al = aw
	goto c
av:
	jg = m.G24
	fc = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	if fc == 0 {
		goto N
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+60))
	if fd == 0 {
		goto N
	}
	fe = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	if fe != 0 {
		aL = fe
		goto j
	}
	aj = h
	ak = T
	al = aw
	goto c
bV:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if jf&1 == 0 {
		goto av
	}
	fb = *(*int32)(unsafe.Add(a, uint32(i)))
	if fb <= 1073741823 {
		goto b2
	}
	K = i
	goto k
bW:
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(e7) {
		goto av
	}
	je = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e8 = je * (1 - e7&3)
	if e8 != 0 {
		goto b3
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if e9 <= 1073741823 {
		goto b4
	}
	K = i
	goto k
b3:
	fa = m.Env.PyLong_FromSsize_t(m, e8|e5)
	a = m.M
	if fa != 0 {
		aL = fa
		goto j
	}
	aj = h
	ak = T
	al = aw
	goto c
b4:
	cz = e9 + 1
	goto as
b2:
	cz = fb + 1
	goto as
bY:
	fr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fr {
		goto aw
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fs
	if fs != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	if fq != 0 {
		I = J
		goto K
	}
	jv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if jv <= cB {
		goto b5
	}
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ft + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cB + 1
	jw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(jw+cB<<2))) = J
	I = J
	goto K
b5:
	jx = m.Env.PyList_Append(m, E, J)
	a = m.M
	if jx == 0 {
		I = J
		goto K
	}
	goto b1
bj:
	cD = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[135])))
	fv = Fn6965(m, g, jB)
	a = m.M
	if !(cD <= fv) {
		l = cD
		n = 0
		o = c
		p = b
		q = f
		r = d
		s = 268
		t = g
		goto a
	}
	if fv == 0 {
		goto b7
	}
	cE = 269
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[136])))
	F = Fn6800(m, jD)
	a = m.M
	if F == 0 {
		am = cD
		an = c
		ao = b
		ap = f
		aq = d
		ar = cE
		as = g
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jE = m.G25
	if cF != jE {
		goto b8
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		O = e
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fw + 1
	O = e
ax:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kb = m.G25
	if cY != kb {
		goto b9
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gC + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ai = d
cb:
	cZ = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	gD = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	kq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kr = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	gF = 25
	gG = 31
	gH = 2
	gI = 7
	aY = Fn6946(m, b+96, 5, kq+kr+172, gE<<(uint(gF)%32)>>(uint(gG)%32)+int32(uint32(gE)>>(uint(gH)%32))&gI|(gD<<(uint(gF)%32)>>(uint(gG)%32)+int32(uint32(gD)>>(uint(gH)%32))&gI))
	a = m.M
	if aY == 0 {
		goto ay
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gJ {
		goto az
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gK
	if gK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto aA
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gN
	ks = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kt = m.G22
	if ks == kt {
		goto cc
	}
	c2 = gN
	aZ = F
	gT = b + 92
	gU = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	a0 = Fn6806(m, aZ, gT, gU)
	a = m.M
	Fn6783(m, c2)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gV {
		goto aB
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gW
	if gW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gX {
		goto aC
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gY
	if gY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aC:
	if a0 != 0 {
		goto ce
	}
	gZ = cE
cf:
	g0 = 0
	l = g0
	n = g0
	o = c
	p = b
	q = f
	r = d
	s = gZ
	t = g
	goto a
ce:
	c3 = 0
	Fn6842(m, a0, c3, c3)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g1 {
		am = c3
		an = c
		ao = b
		ap = f
		aq = d
		ar = cE
		as = g
		goto e
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g2
	g3 = 269
	a1 = 0
	if g2 != 0 {
		y = a1
		z = a1
		U = c
		P = b
		V = f
		W = d
		X = g3
		Y = g
		A = a1
		B = a1
		goto b
	}
	hn = a1
	ho = c
	hp = f
	hq = d
	hr = g3
	hs = g
	ht = a0
	goto a6
b7:
	bF = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[140])))
	fx = Fn6965(m, g, jR)
	a = m.M
	if bF <= fx {
		goto cg
	}
	l = bF
	n = 0
	o = c
	p = b
	q = f
	r = d
	s = 273
	t = g
	goto a
b8:
	jF = m.G24
	if cF != jF {
		goto ch
	}
	jG = m.G24
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+44))
	jI = m.T0[jH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bE = jI
aD:
	if bE != 0 {
		O = bE
		goto ax
	}
	cG = 0
	bN = cG
	aA = F
	bO = c
	bP = cG
	bQ = d
	bR = 270
	bS = g
	bT = cG
	bU = f
	goto x
ch:
	jJ = m.G23
	if cF == jJ {
		jK = m.G23
		jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
		jM = m.T0[jL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bE = jM
		goto aD
	}
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[141])))
	jP = m.Env.PyObject_Format(m, e, jO)
	a = m.M
	bE = jP
	goto aD
cg:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[142])))
	j = Fn6800(m, jT)
	a = m.M
	if fx == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	L = 275
	if j == 0 {
		am = bF
		an = c
		ao = b
		ap = f
		aq = d
		ar = L
		as = g
		goto e
	}
	jU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jV = m.G22
	if jU == jV {
		goto cj
	}
	cI = 0
	fC = b + 100
	aM = j
	fD = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	v = Fn6806(m, aM, fC, fD)
	a = m.M
	Fn6783(m, cI)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fE {
		goto aE
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF
	if fF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aE:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	if v != 0 {
		goto cl
	}
	gc = 0
	gd = L
	ge = aN
cm:
	gf = 0
	y = gc
	z = gf
	U = c
	P = b
	V = f
	W = d
	X = gd
	Y = g
	A = ge
	B = gf
	goto b
n:
	bM = 0
	if aW == bM {
		y = bK
		z = bM
		U = c
		P = b
		V = f
		W = d
		X = bL
		Y = g
		A = bM
		B = bM
		goto b
	}
	bf = c
	aB = b
	bg = aW
	bh = f
	bi = d
	bj = g
	goto Q
cn:
	j6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j7 = m.G22
	if j6 == j7 {
		goto co
	}
	gk = b + 96 | 4
	gl = -2147483645
	aT = N
	cV = 0
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aU = Fn6806(m, aT, gk, gl)
	a = m.M
	Fn6783(m, cV)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gm {
		goto aF
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gn
	if gn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	gp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gp {
		goto aG
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gq
	if gq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aG:
	if aU == 0 {
		gZ = az
		goto cf
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j9 = m.G22
	if j8 == j9 {
		goto cq
	}
	aV = ah
	gv = b + 100
	cX = 0
	gw = -2147483647
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	ka = Fn6806(m, aV, gv, gw)
	a = m.M
	Fn6783(m, cX)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		goto aH
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aH:
	gz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aI:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gB
	bK = gB
	aW = ka
	bL = az
	goto n
ci:
	az = 278
	if j == 0 {
		am = bF
		an = c
		ao = b
		ap = f
		aq = d
		ar = az
		as = g
		goto e
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j3 = m.G22
	if j2 == j3 {
		goto cs
	}
	f7 = b + 100
	cS = 0
	aR = j
	f8 = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	f9 = Fn6806(m, aR, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	Fn6783(m, cS)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ga {
		goto aJ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gb
	if gb != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aJ:
	bI = 0
	if f9 == bI {
		am = bI
		an = c
		ao = b
		ap = f
		aq = d
		ar = az
		as = g
		goto e
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[143])))
	N = Fn6800(m, j5)
	a = m.M
	if N == 0 {
		am = bI
		an = c
		ao = b
		ap = f
		aq = d
		ar = az
		as = g
		goto e
	}
	aS = m.Env.PySet_New(m, f)
	a = m.M
	if aS != 0 {
		goto cn
	}
	gc = bI
	gd = az
	ge = N
	goto cm
cj:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fy {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fy + 1
cu:
	fz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fz {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fz + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aK
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	cI = cH
	fC = b + 96
	aM = bG
	fD = 2
	goto ck
cl:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[144])))
	G = Fn6800(m, jX)
	a = m.M
	if G == 0 {
		fG = 0
		y = fG
		z = v
		U = c
		P = b
		V = f
		W = d
		X = L
		Y = g
		A = aN
		B = fG
		goto b
	}
	ax = Fn6969(m, f)
	a = m.M
	if ax == 0 {
		y = G
		z = v
		U = c
		P = b
		V = f
		W = d
		X = L
		Y = g
		A = aN
		B = 0
		goto b
	}
	aO = m.Env.PySet_New(m, ax)
	a = m.M
	if aO == 0 {
		y = G
		z = v
		U = c
		P = b
		V = f
		W = d
		X = L
		Y = g
		A = aN
		B = ax
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fH {
		goto aL
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fI
	if fI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	jY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jZ = m.G22
	if jY == jZ {
		goto cw
	}
	aP = G
	fN = b + 96 | 4
	cL = 0
	fO = -2147483645
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	ay = Fn6806(m, aP, fN, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn6783(m, cL)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fP {
		goto aM
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fQ
	if fQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aM:
	fR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fR {
		goto aN
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fS
	if fS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if ay != 0 {
		goto cy
	}
	l = 0
	n = v
	o = c
	p = b
	q = f
	r = d
	s = L
	t = g
	goto a
cw:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fJ + 1
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fK {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fK + 1
cA:
	fL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fL {
		goto aO
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fM
	if fM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	aP = cJ
	fN = b + 96
	cL = cK
	fO = 4
	goto cx
cy:
	j0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j1 = m.G22
	if j0 == j1 {
		goto cB
	}
	cO = 0
	aQ = v
	fX = b + 100
	fY = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	cP = Fn6806(m, aQ, fX, fY)
	a = m.M
	Fn6783(m, cO)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fZ {
		goto aP
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f0
	if f0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aP:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		bK = bH
		aW = cP
		bL = L
		goto n
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		bK = bH
		aW = cP
		bL = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	bK = bH
	aW = cP
	bL = L
	goto n
cB:
	cM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fT + 1
cD:
	fU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fU {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fU + 1
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto aQ
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	cO = cN
	aQ = cM
	fX = b + 96
	fY = 2
	goto cC
cs:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < f3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = f3 + 1
cF:
	f4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < f4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = f4 + 1
cG:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	f7 = b + 96
	cS = cR
	aR = cQ
	f8 = 2
	goto ct
co:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gg + 1
cH:
	gh = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gh {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gh + 1
cI:
	gi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gi {
		goto aS
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	if gj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	gk = b + 96
	gl = 4
	aT = cT
	cV = cU
	goto cp
cq:
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gr + 1
cJ:
	gs = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gs {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gs + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	gt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gt {
		goto aT
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gu
	if gu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	aV = bJ
	gv = b + 96
	cX = cW
	gw = 2
	goto cr
cc:
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gP {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = gP + 1
cL:
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gQ {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gQ + 1
cM:
	gR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gR {
		goto aU
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gS
	if gS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	c2 = c1
	aZ = c0
	gT = b + 88
	gU = 2
	goto cd
ay:
	gO = 0
	bN = O
	aA = F
	bO = c
	bP = gO
	bQ = d
	bR = 270
	bS = g
	bT = gO
	bU = f
	goto x
b9:
	kc = m.G24
	if cY != kc {
		goto cN
	}
	kd = m.G24
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+44))
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aX = kf
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	if aX == 0 {
		goto ay
	}
	ai = aX
	goto cb
cN:
	kg = m.G23
	if cY == kg {
		kh = m.G23
		ki = *(*int32)(unsafe.Add(a, uint32(kh)+44))
		kj = m.T0[ki].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aX = kj
		goto aV
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[141])))
	km = m.Env.PyObject_Format(m, d, kl)
	a = m.M
	aX = km
	goto aV
a4:
	l = a7
	n = 0
	o = a8
	p = b
	q = bd
	r = ba
	s = bb
	t = a9
	goto a
}
