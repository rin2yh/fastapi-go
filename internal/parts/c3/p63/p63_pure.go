//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p62"
	"unsafe"
)

func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gv, b, cx, gw, aX, cy, bA, cz, bB, cA, gx, gy, bC, cB, bD, cC int32
	var aY, gz, gA, gB, gC, gD, cD, bE, bF, cE, gE, cF, cG, bG, S, T int32
	var gF, gG, gH, gI, cH, i, c, at, v, gJ, bH, F, gK, cI, bI, cJ int32
	var bJ, cK, gL, aZ, g, h, cL, gM, gN, cM, cN, au, gO, gP, U, V int32
	var cO, cP, bK, bL, cQ, cR, a0, w, G, a1, cS, W, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, a2, c1, c2, c3, c4, c5, c6, c7, c8, c9, bM, av int32
	var gQ, H, x, gR, da, gS, gT, gU, gV, gW, bN, db, dc, bO, gX, dd int32
	var bP, de, gY, gZ, bQ, g0, a3, df, a4, dg, dh, di, a5, dj, dk, dl int32
	var dm, dn, do, dp, dq, g1, bR, g2, aw, dr, ds, a6, dt, du, dv, dw int32
	var ax, a7, dx, dy, dz, g3, g4, g5, dA, bS, I, g6, dB, g7, dC, g8 int32
	var g9, o, bT, bU, dD, dE, ha, hb, dF, bV, ay, hc, hd, X, Y, dG int32
	var dH, bW, bX, dI, dJ, J, y, a8, a9, dK, j, dL, dM, dN, dO, dP int32
	var dQ, t, bY, he, dR, hf, hg, z, hh, hi, dS, hj, dT, hk, hl, p int32
	var hm, dU, dV, hn, ho, Z, aa, dW, dX, bZ, b0, dY, dZ, az, K, ba int32
	var bb, b1, ab, d0, d1, b2, hp, b3, d2, d3, hq, d4, aA, hr, hs, e int32
	var d5, d6, d7, d8, ht, hu, d9, ea, aB, eb, hv, ec, b4, ed, ee, aC int32
	var hw, hx, hy, hz, b5, ef, eg, hA, hB, hC, aD, eh, b6, ei, ej, b7 int32
	var ek, aE, aF, el, k, em, en, b8, hD, b9, ac, aG, eo, ep, eq, ca int32
	var hE, er, es, hF, hG, hH, et, hI, hJ, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, aH, ad, f, cb, hK, hL, cc, eD, hM, hN, bc, hO, eE, hP int32
	var eF, hQ, d, bd, hR, cd, L, hS, eG, ce, eH, cf, eI, hT, ae, af int32
	var ag, eJ, hU, cg, hV, aI, eK, eL, hW, hX, hY, eM, ch, eN, q, eO int32
	var eP, hZ, h0, A, eQ, eR, eS, eT, eU, eV, h1, h2, h3, h4, r, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, h5, h6, e8, be, e9 int32
	var ci, h7, h8, fa, h9, ia, ah, fb, cj, n, fc, fd, fe, ib, ic, ck int32
	var ff, fg, cl, id, aJ, cm, fh, ie, ig, ih, ii, ai, aj, fi, fj, cn int32
	var co, fk, fl, bf, N, bg, aK, fm, cp, fn, fo, fp, fq, cq, fr, fs int32
	var ft, bh, aL, ij, ik, il, im, in, io, cr, bi, ip, B, iq, fu, ir int32
	var fv, is, it, u, fw, fx, iu, iv, cs, ct, fy, fz, fA, fB, ak, fC int32
	var fD, bj, iw, O, fE, ix, fF, fG, fH, fI, aM, fJ, fK, fL, cu, fM int32
	var fN, cv, cw, fO, fP, fQ, fR, fS, fT, fU, C, aN, al, am, an, ao int32
	var ap, aq, ar, bk, bl, aO, D, E, as, bm, P, Q, bn, bo, bp, bq int32
	var R, br, fV, fW, bs, fX, fY, bt, fZ, f0, bu, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, aP, aQ, aR, aS, aT, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, s, l, bv, gl, gm, bw, gn, gp, aU, bx, iy, iz int32
	var iA, by, gq, gr, bz, gs, gt, gu, aV, aW int32
	var iB int64
	_, _, _, _, _ = gB, hz, hC, hH, iA
	gv = m.G0
	b = gv - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cx = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gw
	iB = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iB
	if l3 == 0 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto f
	}
	if aX == 0 {
		goto U
	}
	cy = l1 + l2<<2
	switch l2 {
	case 0:
		goto aH
	case 1:
		goto V
	case 2:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 21592
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aY+102398, b+48)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz == 0 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gs {
		goto m
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gt
	if gt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
m:
	gu = m.G1
	Fn1309(m, gu+51391, 1105, gu+1774)
	a = m.M
	aV = 0
	aW = b
h:
	m.G0 = aW + 144
	return aV
f:
	by = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if by == 0 {
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gq {
		goto g
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gr
	if gr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx + 21592
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, bx+102398, b+80)
	a = m.M
	goto f
aK:
	aU = S + 2
	goto d
aL:
	aU = S + 3
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	at = b + 108
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bH = gJ
aM:
	F = *(*int32)(unsafe.Add(a, uint32(bH)))
	if F == 0 {
		goto aN
	}
	gK = m.G5
	if F != gK {
		goto aO
	}
aN:
	cI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if cI != 0 {
		bH = cI
		goto aM
	}
	bI = 0
	aZ = bI
	g = bI
	h = bI
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
aQ:
	gM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gN = m.G25
	if gM != gN {
		goto aR
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cM + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	au = i
aT:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G28
	if gO != gP {
		a0 = at
		w = 0
		G = c
		a1 = -2147483647
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cO + 1
aU:
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cP + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	bK = 2
	bL = b + 104
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		a0 = bL
		w = U
		G = V
		a1 = bK
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		a0 = bL
		w = U
		G = V
		a1 = bK
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a0 = bL
	w = U
	G = V
	a1 = bK
n:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	cS = 0
	W = Fn1298(m, G, a0, a1, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	if w == cS {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	cV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto X
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	if W != 0 {
		goto aW
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cZ
p:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bM
	av = *(*int32)(unsafe.Add(a, uint32(v)+88))
	gQ = m.G35
	if av == bM {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if H != x {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	a4 = av
aY:
	dg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
q:
	di = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aZ
	if a5 == 0 {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	dq = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[2])))
	bR = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[3])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bR, g2)
	a = m.M
	if aw == dp {
		goto aZ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	I = aw
a1:
	g6 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[4])))
	g7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dC == 0 {
		goto a2
	}
	g8 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, I, dB)
	a = m.M
	o = g8
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	bT = 0
	bU = 1112
	if o == bT {
		D = bT
		E = bU
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	ha = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hb = m.G11
	if ha != hb {
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dF + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	ay = i
a6:
	hc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hd = m.G28
	if hc == hd {
		goto a7
	}
	J = o
	y = 0
	a8 = -2147483647
	a9 = at
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	dK = 0
	j = Fn1298(m, J, a9, a8, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if y == dK {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dN {
		goto Z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO
	if dO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dP {
		goto aa
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	if j == t {
		bm = t
		P = t
		Q = t
		bn = t
		bo = t
		bp = t
		bq = bU
		R = t
		goto w
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	he = m.G5
	if j != he {
		goto a8
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dR
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[5])))
	z = Fn1296(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	hh = m.G5
	if z == dR {
		bk = hh
		bl = bY
		goto x
	}
	hi = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[6])))
	hj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if dT == 0 {
		goto a9
	}
	hk = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, z, dS)
	a = m.M
	p = hk
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	hm = m.G5
	if p == 0 {
		bk = hm
		bl = bY
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dU {
		goto ab
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dV
	if dV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ho = m.G28
	if hn == ho {
		goto bb
	}
	az = 0
	K = p
	ba = -2147483648
	bb = at
y:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	ab = Fn1298(m, K, bb, ba, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	Fn1261(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b1
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto ac
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	hp = m.G5
	if ab == b2 {
		bk = hp
		bl = b2
		goto x
	}
	b3 = 0
	Fn1350(m, ab, b3, b3)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d2 {
		goto ad
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d3
	if d3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hq = m.G5
	bk = hq
	bl = b3
x:
	aO = 0
	bm = bk
	P = aO
	Q = bl
	bn = aO
	bo = aO
	bp = aO
	bq = 1114
	R = aO
w:
	br = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if br == 0 {
		goto z
	}
	fV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fV {
		goto z
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fW
	if fW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bs == 0 {
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fX {
		goto A
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fY
	if fY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
A:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bt == 0 {
		goto B
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fZ {
		goto B
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f0
	if f0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f3 {
		goto D
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f4
	if f4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f5 {
		goto E
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f6
	if f6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if Q == 0 {
		goto F
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto F
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	f9 = m.G1
	Fn1309(m, f9+51391, bq, f9+1774)
	a = m.M
	aP = bm
	aQ = 0
	aR = bn
	aS = bo
	aT = bp
bc:
	if aP == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if aT == 0 {
		goto H
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gc {
		goto H
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gd
	if gd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
H:
	if aR == 0 {
		goto I
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ge {
		goto I
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gf
	if gf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	if aS == 0 {
		s = aQ
		l = b
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gg {
		s = aQ
		l = b
		goto c
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gh
	if gh != 0 {
		s = aQ
		l = b
		goto c
	}
	gi = aQ
	gj = b
	gk = aS
bd:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	s = gi
	l = gj
c:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+120))
	if bv == 0 {
		goto J
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gl {
		goto J
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gm
	if gm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+124))
	if bw == 0 {
		aV = s
		aW = l
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gn {
		aV = s
		aW = l
		goto h
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gp
	if gp != 0 {
		aV = s
		aW = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aV = s
	aW = l
	goto h
ae:
	cD = (2 - l2) & 3
	if cD == 0 {
		bG = l2
		goto be
	}
	bE = l2
	bF = b + 120 + l2<<2
	cE = cD
bf:
	gE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gE == 0 {
		aU = bE
		goto d
	}
	cF = bE + 1
	cG = cE + -1
	if cG != 0 {
		bE = cF
		bF = bF + 4
		cE = cG
		goto bf
	}
	bG = cF
be:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = bG
	T = b + 120 + bG<<2
bg:
	gF = *(*int32)(unsafe.Add(a, uint32(T)))
	if gF == 0 {
		aU = S
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if gG != 0 {
		goto bh
	}
	aU = S + 1
	goto d
aH:
	gC = m.G1
	gD = Fn1520(m, l3, cy, b+104, b+120, l2, aX, gC+51538)
	a = m.M
	if gD < 0 {
		goto f
	}
	goto ae
U:
	if l2 != 2 {
		goto aJ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cB {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cB + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bD
	goto i
V:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cA + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	gx = m.G1
	gy = Fn1520(m, l3, cy, b+104, b+120, l2, aX, gx+51538)
	a = m.M
	if gy < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto ae
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cz {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cz + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	goto V
bh:
	gH = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if gH == 0 {
		goto aK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if gI == 0 {
		goto aL
	}
	cH = S + 4
	if cH != 2 {
		S = cH
		T = T + 16
		goto bg
	}
	goto i
aO:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ + 1
bm:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cK + 1
bn:
	gL = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aZ = F
	g = gL
	h = bJ
	goto aP
bo:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto p
aR:
	cN = m.Env.PyNumber_Long(m, i)
	a = m.M
	if cN == 0 {
		goto bo
	}
	au = cN
	goto aT
aW:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aZ
	if a2 == 0 {
		goto K
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto L
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if g == 0 {
		s = W
		l = b
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		s = W
		l = b
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 == 0 {
		gi = W
		gj = b
		gk = g
		goto bd
	}
	s = W
	l = b
	goto c
a:
	as = 0
	bm = as
	P = as
	Q = D
	bn = as
	bo = as
	bp = as
	bq = E
	R = as
	goto w
aZ:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto af
	}
	g3 = m.G17
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dz, g4)
	a = m.M
	if g5 != 0 {
		goto bp
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	D = dA
	E = 1112
	goto a
j:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aZ
	if a6 == 0 {
		goto M
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
M:
	if h == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	ax = 0
	a7 = 1108
	if g == ax {
		D = ax
		E = a7
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		D = ax
		E = a7
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		D = ax
		E = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = ax
	E = a7
	goto a
aX:
	gR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gR)+84))
	if da&67108864 == 0 {
		goto bq
	}
	gS = Fn1588(m, H, x)
	a = m.M
	bQ = gS
ag:
	if bQ == 0 {
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	a3 = g0
ah:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = df
	if a3 == df {
		goto q
	}
	a4 = a3
	goto aY
bq:
	gT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+84))
	if -1 < gU {
		goto k
	}
	if -1 < da {
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if gV&1073741824 == 0 {
		goto k
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gW&64 == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bN == 0 {
		goto br
	}
	db = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if db < 1 {
		goto j
	}
	dc = db
	bO = bN + 16
bs:
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if gX == x {
		a3 = av
		goto ah
	}
	dd = dc + -1
	if dd == 0 {
		goto j
	}
	dc = dd
	bO = bO + 4
	goto bs
k:
	gZ = m.Env.PyErr_GivenExceptionMatches(m, H, x)
	a = m.M
	bQ = gZ
	goto ag
br:
	bP = H
bt:
	if bP == 0 {
		goto bu
	}
	de = *(*int32)(unsafe.Add(a, uint32(bP)+128))
	if de != x {
		bP = de
		goto bt
	}
	a3 = av
	goto ah
bu:
	gY = m.G20
	bQ = base.B2i32(x == gY)
	goto ag
af:
	bS = Fn1312(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	if bS != 0 {
		I = bS
		goto a1
	}
	D = 0
	E = 1112
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a2:
	g9 = m.Env.PyObject_GetAttr(m, I, dB)
	a = m.M
	o = g9
	goto a3
a4:
	bV = m.Env.PyObject_Str(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	if bV == 0 {
		D = bT
		E = bU
		goto a
	}
	ay = bV
	goto a6
a7:
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dG + 1
bv:
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dH + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	bW = 2
	bX = b + 104
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		J = Y
		y = X
		a8 = bW
		a9 = bX
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		J = Y
		y = X
		a8 = bW
		a9 = bX
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = Y
	y = X
	a8 = bW
	a9 = bX
	goto u
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d4 + 1
bx:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	e = m.Env.PyObject_VectorcallMethod(m, hs, b+104, int32(-2147483647), aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto ai
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7
	if e == d7 {
		C = aA
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ht = m.G29
	if d8 == ht {
		goto by
	}
	hu = m.G12
	if d8 != hu {
		goto bz
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d9 != 2 {
		aC = d9
		goto aj
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eb {
		ec = ea
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb + 1
	hv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ec = hv
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	b4 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ed <= 1073741823 {
		ej = ed
		b7 = b4
		ek = aB
		goto ak
	}
	aE = b4
	aF = aB
al:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if el <= 1073741823 {
		goto bB
	}
	aH = b + 140
	ad = aE
	f = aF
l:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	hK = m.G5
	if ad != hK {
		d = ad
		goto O
	}
	hL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[8])))
	eD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eD {
		bc = cc
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eD + 1
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[8])))
	bc = hN
bC:
	hO = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < eE {
		d = bc
		goto O
	}
	hP = m.G5
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = eF
	if eF != 0 {
		d = bc
		goto O
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	d = bc
O:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	cd = hR
bD:
	L = *(*int32)(unsafe.Add(a, uint32(cd)))
	if L == 0 {
		goto bE
	}
	hS = m.G5
	if L != hS {
		goto bF
	}
bE:
	eG = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eG != 0 {
		cd = eG
		goto bD
	}
	ce = 0
	ae = ce
	af = ce
	ag = ce
bG:
	eJ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[2])))
	cg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[9])))
	hV = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cg, hV)
	a = m.M
	if aI == 0 {
		goto bH
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eK {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eK + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	q = aI
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
bK:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	A = m.Env.PyObject_VectorcallMethod(m, h0, b+104, int32(-2147483647), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto am
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if A != 0 {
		goto bL
	}
	bh = q
P:
	Fn1261(m, bh)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	ij = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn1261(m, ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	ik = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn1261(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	il = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1261(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	im = m.G31
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = Fn1590(m, bd, in)
	a = m.M
	if io != 0 {
		goto bM
	}
	cv = 0
	cw = 1121
an:
	fO = 0
	fP = cv
	fQ = cw
bN:
	fR = fO
	fS = fP
	fT = fQ
	fU = 0
bO:
	Fn1589(m, bd, ag, ae, af)
	a = m.M
	al = fR
	am = fS
	an = d
	ao = aL
	ap = f
	aq = fT
	ar = fU
e:
	bm = j
	P = al
	Q = am
	bn = an
	bo = ao
	bp = ap
	bq = aq
	R = ar
	goto w
a9:
	hl = m.Env.PyObject_GetAttr(m, z, dS)
	a = m.M
	p = hl
	goto ba
bb:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dW + 1
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dX + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	bZ = 1
	b0 = b + 104
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dY {
		az = Z
		K = aa
		ba = bZ
		bb = b0
		goto y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		az = Z
		K = aa
		ba = bZ
		bb = b0
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	az = Z
	K = aa
	ba = bZ
	bb = b0
	goto y
b:
	aN = 0
	al = aN
	am = C
	an = aN
	ao = aN
	ap = aN
	aq = 1116
	ar = aN
	goto e
ao:
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	aH = eA
	ad = eB
	f = eC
	goto l
bB:
	ex = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	ey = b + 140
	if ex != 0 {
		aH = ey
		ad = aE
		f = aF
		goto l
	}
	ez = e
	eA = ey
	eB = aE
	eC = aF
	goto ao
bz:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	if k == 0 {
		C = aA
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto ap
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	hD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(hD)+112))
	ac = m.T0[b9].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	if ac == b8 {
		eo = b8
		goto bR
	}
	aG = m.T0[b9].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	if aG != 0 {
		goto bS
	}
	eo = 1
bR:
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto aq
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	hE = Fn1319(m)
	a = m.M
	if hE != 0 {
		C = ca
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	er = m.G1
	if ac != 0 {
		goto bT
	}
	es = 21592
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = er + es
	hF = m.G35
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, er+44210, b+32)
	a = m.M
	C = ca
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b7))) = ej + 1
	aE = b7
	aF = ek
	goto al
bV:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eh + 1
bW:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= ei {
		aE = b6
		aF = aD
		goto al
	}
	ej = ei
	b7 = b6
	ek = aD
	goto ak
aj:
	if aC < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hw = m.G1
	hx = m.G35
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+102482, b)
	a = m.M
	C = aA
	goto b
by:
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ee == 2 {
		goto bV
	}
	aC = ee
	goto aj
bX:
	b5 = 0
	if aC < b5 {
		C = b5
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	ef = m.G1
	if aC == 1 {
		goto bY
	}
	eg = 21592
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef + eg
	hA = m.G35
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, ef+44210, b+16)
	a = m.M
	C = b5
	goto b
bY:
	eg = 102944
	goto bZ
bS:
	et = 0
	hI = m.T0[b9].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hJ = Fn1582(m, hI)
	a = m.M
	if hJ < et {
		C = et
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if eu <= 1073741823 {
		goto b0
	}
	aH = b + 128
	ad = aG
	f = ac
	goto l
bT:
	es = 102944
	goto bU
b0:
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	ew = b + 128
	if ev == 0 {
		ez = k
		eA = ew
		eB = aG
		eC = ac
		goto ao
	}
	aH = ew
	ad = aG
	f = ac
	goto l
bF:
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eH {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eH + 1
b1:
	cf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eI + 1
b2:
	hT = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	ae = L
	af = hT
	ag = cf
	goto bG
bH:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto ar
	}
	hW = m.G17
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, eL, hX)
	a = m.M
	if hY != 0 {
		goto b3
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eM
	bh = eM
	goto P
ar:
	ch = Fn1312(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	eN = 0
	if ch == eN {
		bh = eN
		goto P
	}
	q = ch
	goto bJ
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bL:
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+52))
	eU = *(*int32)(unsafe.Add(a, uint32(eS)+56))
	if eU == 0 {
		goto as
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if eV == 0 {
		goto as
	}
	h1 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, q, A)
	a = m.M
	r = h1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r != 0 {
		goto b4
	}
	bh = q
	goto P
as:
	if eT == 0 {
		goto b5
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if h2 != 0 {
		h3 = Fn1313(m, q, A)
		a = m.M
		r = h3
		goto at
	}
b5:
	h4 = Fn1314(m, q, A)
	a = m.M
	r = h4
	goto at
b4:
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eW {
		goto au
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eX
	if eX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eY {
		goto av
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eZ
	if eZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e0
	if ag == e0 {
		goto Q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e1 {
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e2
	if e2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	if ae == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	if af == 0 {
		goto S
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto S
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h6 = m.G22
	if h5 != h6 {
		goto b7
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e8 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	ah = f
aw:
	fb = 0
	cj = 1125
	n = Fn1664(m, ah, r)
	a = m.M
	if n != 0 {
		goto b9
	}
	fc = 0
	al = fb
	am = fc
	an = d
	ao = r
	ap = f
	aq = cj
	ar = fc
	goto e
ax:
	ft = 0
	al = ft
	am = fr
	an = d
	ao = r
	ap = f
	aq = fs
	ar = ft
	goto e
b7:
	be = Fn1662(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	e9 = 1125
	if be == 0 {
		ci = 0
		al = ci
		am = ci
		an = d
		ao = r
		ap = f
		aq = e9
		ar = ci
		goto e
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	h8 = m.G22
	if h7 == h8 {
		ah = be
		goto aw
	}
	fa = 0
	h9 = Fn1663(m, b+128)
	a = m.M
	if h9 < fa {
		fr = fa
		fs = e9
		goto ax
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ah = ia
	goto aw
b9:
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ay:
	ib = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ic = m.G25
	if ib != ic {
		goto ca
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		fg = ck
		goto cb
	}
	ff = ck + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	fg = ff
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	aJ = n
	cm = fg
cc:
	if 1073741823 < cm {
		goto az
	}
	fh = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ig = m.G28
	if ie == ig {
		goto cd
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ii = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bf = -2147483647
	N = ih
	bg = at
	aK = ii
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	fm = 0
	cp = Fn1298(m, N, bg, bf, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	Fn1261(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fn {
		goto aA
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fo
	if fo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fp {
		goto aB
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fq
	if fq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	if cp == cq {
		fr = cq
		fs = cj
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aP = j
	aQ = cp
	aR = d
	aS = r
	aT = f
	goto bc
ca:
	cl = m.Env.PyNumber_Long(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cl
	if cl == 0 {
		al = fb
		am = n
		an = d
		ao = r
		ap = f
		aq = cj
		ar = 0
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = cl
	cm = id
	goto cc
cd:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fi {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fi + 1
ce:
	fj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fj {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	cn = 2
	co = b + 104
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		bf = cn
		N = aj
		bg = co
		aK = ai
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fl
	if fl != 0 {
		bf = cn
		N = aj
		bg = co
		aK = ai
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = cn
	N = aj
	bg = co
	aK = ai
	goto T
bM:
	cr = m.G1
	Fn1309(m, cr+51391, 1121, cr+1774)
	a = m.M
	Fn1533(m, bd, b+132, b+136, b+140)
	a = m.M
	bi = 1123
	ip = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
	B = Fn1296(m, ip)
	a = m.M
	if B == 0 {
		cv = 0
		cw = bi
		goto an
	}
	iq = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[11])))
	ir = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if fv == 0 {
		goto cg
	}
	is = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, B, fu)
	a = m.M
	u = is
ch:
	if u != 0 {
		goto ci
	}
	fO = B
	fP = 0
	fQ = bi
	goto bN
cg:
	it = m.Env.PyObject_GetAttr(m, B, fu)
	a = m.M
	u = it
	goto ch
ci:
	fw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	iu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iv = m.G28
	if iu == iv {
		goto cj
	}
	ak = u
	fC = -2147483648
	fD = at
	bj = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	iw = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[12])))
	if O == 0 {
		fK = ak
		fL = bj
		goto cl
	}
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fE + 1
cm:
	ix = m.Env.PyObject_Vectorcall(m, ak, fD, fC, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ix
	Fn1261(m, bj)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto aD
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	fH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fH {
		goto aE
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fI
	if fI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		goto cn
	}
	fJ = 0
	fK = fJ
	fL = fJ
cl:
	fR = 0
	fS = fK
	fT = bi
	fU = fL
	goto bO
cj:
	cs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fy {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fy + 1
co:
	fz = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fz {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fz + 1
cp:
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto aF
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	ak = cs
	fC = 1
	fD = b + 104
	bj = ct
	goto ck
cn:
	cu = 0
	Fn1350(m, aM, cu, cu)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fM {
		goto aG
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fN
	if fN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cv = cu
	cw = bi
	goto an
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, gU, c, c5, bl, c6, bR, c7, bS, c8, bT, c9, bU, gV, gW, bV int32
	var da, bW, db, bX, dc, bm, gX, gY, gZ, bY, g0, g1, dd, de, bZ, b0 int32
	var g2, b1, b2, ao, ap, g3, g4, g5, g6, df, g7, z, g8, b3, b4, g9 int32
	var dg, ha, dh, hb, di, hc, hd, he, dj, hf, hg, dk, hh, dl, dm, dn int32
	var do, ag, dp, dq, hi, dr, hj, hk, b5, b6, ds, dt, hl, bn, bo, aQ int32
	var b7, b8, hm, du, dv, dw, aR, hn, l, d, b, g, h, o, ah, aS int32
	var aT, f, i, j, b9, ho, e, dx, dy, dz, k, dA, dB, dC, hp, ca int32
	var hq, aU, dD, dE, hr, hs, ht, cb, dF, dG, hu, hv, hw, hx, dH, dI int32
	var dJ, dK, dL, hy, hz, dM, s, dN, dO, hA, hB, hC, hD, dP, dQ, dR int32
	var dS, dT, bp, hE, ai, aV, dU, cc, hF, cd, dV, dW, dX, aW, ce, aX int32
	var cf, dY, dZ, hG, hH, bq, d0, d1, d2, d3, aY, hI, aq, d4, p, d5 int32
	var hJ, cg, d6, d7, ch, aZ, ci, ar, cj, D, ck, d8, d9, as, ea, hK int32
	var E, eb, ec, ed, ee, ef, hL, hM, t, eg, eh, cl, hN, hO, hP, hQ int32
	var ei, ej, ek, el, em, en, hR, hS, at, eo, ep, cm, eq, hT, er, es int32
	var cn, et, eu, br, bs, ev, hU, hV, hW, ew, ex, ey, ez, bt, bu, eA int32
	var hX, hY, hZ, eB, eC, eD, eE, eF, co, a0, a1, eG, eH, eI, eJ, h0 int32
	var cp, h1, a2, eK, eL, h2, h3, h4, cq, a3, eM, eN, eO, eP, h5, h6 int32
	var u, eQ, eR, cr, h7, h8, h9, ia, eS, eT, eU, eV, eW, cs, ib, eX int32
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, bv, io, a4, ip, iq int32
	var ct, ir, is, it, iu, eY, A, iv, iw, ix, iy, iz, cu, eZ, e0, e1 int32
	var e2, e3, iA, iB, a5, e4, e5, e6, e7, cv, iC, cw, iD, iE, iF, iG int32
	var au, a6, e8, e9, fa, fb, iH, B, iI, iJ, cx, iK, fc, cy, C, iL int32
	var iM, iN, iO, iP, bw, fd, fe, iQ, a7, cz, ff, cA, fg, fh, fi, fj int32
	var a8, fk, fl, cB, cC, cD, iR, iS, cE, fm, iT, iU, a9, fn, iV, iW int32
	var ba, fo, fp, bx, fq, fr, fs, v, ft, fu, fv, fw, iX, iY, aj, fx int32
	var iZ, i0, av, fy, fz, fA, fB, cF, fC, i1, fD, fE, fF, fG, fH, fI int32
	var fJ, cG, cH, by, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, fK, fL, q int32
	var i2, fM, i3, fN, i4, i5, n, bz, cR, cS, i6, fO, fP, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, bA, ji, cT, bB, fQ, w, fR, jj int32
	var jk, fS, jl, jm, fT, fU, fV, fW, fX, bb, fY, fZ, f0, f1, f2, cU int32
	var jn, jo, aw, f3, f4, bc, f5, f6, f7, f8, f9, ga, F, G, H, I int32
	var bC, bD, bE, gb, x, y, ax, ay, az, aA, aB, gc, J, K, L, N int32
	var O, P, Q, R, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var gd, ge, gf, gg, gh, gi, gj, cV, S, T, U, V, W, X, Y, Z int32
	var cW, bd, ak, aO, al, be, bf, bF, bg, bh, am, an, bG, gk, gl, bH int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, jp, cX, cY, bI, cZ, bJ, c0 int32
	var c1, c2, c3, gw, aa, r, ab, ac, ad, ae, af, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, bK, gH, gI, bL, gJ, gK, bM, gL, gM, bi, bN int32
	var jq, jr, js, bO, gN, gO, bP, gP, gQ, bQ, gR, gS, gT, bj, bk int32
	var jt, ju int64
	var aP float64
	_, _, _, _, _ = gZ, he, hH, hK, js
	c4 = 0
	gU = m.G0
	c = gU - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c4
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	c5 = m.G1
	jt = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ju
	if l3 == c4 {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto i
	}
	if bl == 0 {
		goto V
	}
	c6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm + 17950
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm + 21592
	gX = m.G15
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, bm+102398, c+16)
	a = m.M
j:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bP == 0 {
		goto s
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gP {
		goto s
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gQ
	if gQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bQ == 0 {
		goto t
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gR {
		goto t
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gS
	if gS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
t:
	gT = m.G1
	Fn1902(m, gT+17921, 523, gT+1577)
	a = m.M
	bj = c
	bk = 0
k:
	m.G0 = bj + 128
	return bk
i:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bO == 0 {
		goto j
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gN {
		goto j
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gO
	if gO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(c+64))) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bN + 17950
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bN + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bN + 21592
	jq = m.G15
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, bN+102398, c+48)
	a = m.M
	goto i
a6:
	bi = ap + 2
	goto g
a7:
	bi = ap + 3
	goto g
a8:
	bi = l2 + b0
	goto g
l:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = b3
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 != 0 {
		goto a9
	}
	gf = b3
	gg = 534
ba:
	gh = 0
	gi = gf
	gj = gg
bb:
	cV = 0
	S = gh
	T = c
	U = b4
	V = gi
	W = cV
	X = gj
	Y = cV
	Z = cV
c:
	cW = 0
	bd = S
	ak = T
	aO = U
	al = cW
	be = V
	bf = W
	bF = X
	bg = Y
	bh = Z
	am = cW
	an = cW
u:
	bG = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	if bG == 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gk {
		goto v
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gl
	if gl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
v:
	bH = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	if bH == 0 {
		goto w
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gm {
		goto w
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gn
	if gn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	gp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gp {
		goto x
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gq
	if gq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	if an == 0 {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gr {
		goto y
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gs
	if gs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	if am == 0 {
		goto z
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	gv = m.G1
	Fn1902(m, gv+17921, bF, gv+1577)
	a = m.M
	if aO != 0 {
		goto bc
	}
	aa = bd
	r = ak
	ab = 0
	ac = be
	ad = bf
	ae = bg
	af = bh
m:
	if ac == 0 {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gx {
		goto A
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gy
	if gy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if aa == 0 {
		goto B
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gz {
		goto B
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gA
	if gA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	if ae == 0 {
		goto D
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gD {
		goto D
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gE
	if gE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gF {
		goto E
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gG
	if gG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if bK == 0 {
		goto F
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto F
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gI
	if gI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
F:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if bL == 0 {
		goto G
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gJ {
		goto G
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gK
	if gK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if bM == 0 {
		bj = r
		bk = ab
		goto k
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gL {
		bj = r
		bk = ab
		goto k
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gM
	if gM != 0 {
		bj = r
		bk = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bj = r
	bk = ab
	goto k
Y:
	dd = 3
	de = l2 & dd
	if de == dd {
		b2 = l2
		goto bd
	}
	bZ = c + 72 + l2<<2
	b0 = 0
be:
	g2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if g2 == 0 {
		goto a8
	}
	b1 = b0 + 1
	if de^b1 != 3 {
		bZ = bZ + 4
		b0 = b1
		goto be
	}
	b2 = l2 + b1
bd:
	if uint32(l2) < 3 {
		goto l
	}
	ao = c + 72 + b2<<2
	ap = b2
bf:
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if g3 == 0 {
		bi = ap
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if g4 != 0 {
		goto bg
	}
	bi = ap + 1
	goto g
a3:
	bY = 0
	g0 = m.G1
	g1 = Fn2040(m, l3, c6, c+96, bY, c+72, l2, bl, g0+17950, bY)
	a = m.M
	if g1 < bY {
		goto i
	}
	goto Y
V:
	if l2 != 3 {
		goto a5
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < da {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = da + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < db {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = db + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dc {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dc + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bX
	goto l
W:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bT
	bU = 0
	gV = m.G1
	gW = Fn2040(m, l3, c6, c+96, bU, c+72, l2, bl, gV+17950, bU)
	a = m.M
	if gW < bU {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto Y
X:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c8 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c8 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bS
	goto W
a4:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c7 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bR
	goto X
bg:
	g5 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if g5 == 0 {
		goto a6
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if g6 == 0 {
		goto a7
	}
	df = ap + 4
	if df != 3 {
		ao = ao + 16
		ap = df
		goto bf
	}
	goto l
H:
	if 1073741823 < bI {
		goto Z
	}
	gw = bI + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gw
	if gw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	aa = cX
	r = cZ
	ab = cY
	ac = c0
	ad = c1
	ae = c2
	af = c3
	goto m
a9:
	g9 = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < dg {
		goto bn
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(ha))) = dg + 1
bn:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dh
	hb = m.G5
	if z != hb {
		goto bo
	}
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 16104
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, di+102649, c)
	a = m.M
	dq = dh
bp:
	hi = m.G5
	gh = dq
	gi = hi
	gj = 536
	goto bb
aa:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aR
	hn = m.G5
	l = du
	d = g8
	b = c
	g = b4
	h = hn
	o = aR
	ah = g7
	aS = dv
	aT = dw
	f = aR
	i = aR
	j = aR
ab:
	b9 = 0
	ho = Fn2065(m, l, aS, b+124, b+120, b+116, aT)
	a = m.M
	switch ho + 1 {
	case 0:
		aC = j
		aD = l
		aE = b
		aF = g
		aG = b9
		aH = h
		aI = o
		aJ = 536
		aK = f
		aL = i
		aM = b9
		aN = b9
		goto I
	case 1:
		goto bq
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dz
	k = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if i == dz {
		goto K
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto K
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	dC = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[15])))
	ca = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[16])))
	hq = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, hp, ca, hq)
	a = m.M
	if aU == 0 {
		goto br
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dD + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	a0 = aU
bt:
	a1 = 537
	eG = m.Env.PyObject_IsInstance(m, k, a0)
	a = m.M
	if eG == -1 {
		x = o
		y = a1
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto ac
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI
	if eI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if eG != 0 {
		goto L
	}
	eJ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[15])))
	cp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[17])))
	h1 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, h0, cp, h1)
	a = m.M
	if a2 == 0 {
		goto bu
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eK + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = a2
bw:
	eM = m.Env.PyObject_IsInstance(m, k, a3)
	a = m.M
	if eM == -1 {
		x = o
		y = a1
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eN {
		goto ad
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eO
	if eO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if eM != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eP + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	u = m.Env.PyObject_VectorcallMethod(m, h6, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	if u == cr {
		bD = cr
		bE = a1
		goto n
	}
	h7 = m.G23
	if u == h7 {
		goto af
	}
	h8 = m.G24
	if u == h8 {
		goto af
	}
	h9 = m.G5
	if u != h9 {
		goto by
	}
af:
	ia = m.G23
	eU = base.B2i32(u == ia)
bz:
	eV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eV {
		goto ag
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eW
	if eW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if eU != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = m.G11
	if cs != ib {
		goto bA
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		q = e
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eX + 1
	q = e
ah:
	i2 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[19])))
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if fN == 0 {
		goto bB
	}
	i4 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, k, fM)
	a = m.M
	n = i4
bC:
	bz = 538
	cR = 0
	if n != 0 {
		goto bD
	}
	J = e
	K = l
	L = q
	N = cR
	O = bz
	P = f
	Q = k
	R = 0
d:
	aC = J
	aD = K
	aE = b
	aF = g
	aG = L
	aH = h
	aI = N
	aJ = O
	aK = P
	aL = Q
	aM = R
	aN = 0
I:
	gd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gd {
		bd = aC
		ak = aE
		aO = aF
		al = aG
		be = aH
		bf = aI
		bF = aJ
		bg = aK
		bh = aL
		am = aM
		an = aN
		goto u
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ge
	if ge != 0 {
		bd = aC
		ak = aE
		aO = aF
		al = aG
		be = aH
		bf = aI
		bF = aJ
		bg = aK
		bh = aL
		am = aM
		an = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bd = aC
	ak = aE
	aO = aF
	al = aG
	be = aH
	bf = aI
	bF = aJ
	bg = aK
	bh = aL
	am = aM
	an = aN
	goto u
ai:
	du = ag
	dv = 0
	dw = do
	goto aa
M:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aQ
	hm = m.G5
	if aQ != 0 {
		du = aQ
		dv = b7
		dw = b8
		goto aa
	}
	gf = hm
	gg = 536
	goto ba
o:
	aQ = bn
	b7 = bo
	b8 = 0
	goto M
bE:
	hl = m.Env.PyObject_GetIter(m, z)
	a = m.M
	bn = hl
	bo = 0
	goto o
bF:
	dr = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hj = m.G29
	if dr == hj {
		goto ai
	}
	hk = m.G12
	if dr == hk {
		goto ai
	}
	b5 = m.Env.PyObject_GetIter(m, ag)
	a = m.M
	b6 = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ds {
		bn = b5
		bo = b6
		goto o
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dt
	if dt != 0 {
		bn = b5
		bo = b6
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	bn = b5
	bo = b6
	goto o
bo:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hf = m.G9
	hg = m.G1
	if dj == hf {
		goto bG
	}
	dk = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[20])))
	hh = m.G33
	if dj != hh {
		goto bH
	}
bG:
	dl = m.Env.PyDict_Size(m, z)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		aQ = z
		b7 = dl
		b8 = 1
		goto M
	}
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm + dn
	aQ = z
	b7 = dl
	b8 = dn
	goto M
bH:
	if dk == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = z
	do = 0
	ag = m.Env.PyObject_VectorcallMethod(m, dk, c+96, int32(-2147483647), do)
	a = m.M
	if ag != 0 {
		goto bF
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dp
	dq = dp
	goto bp
f:
	gc = 0
	J = ax
	K = ay
	L = gc
	N = az
	O = aA
	P = f
	Q = aB
	R = gc
	goto d
a:
	ax = e
	ay = l
	az = x
	aA = y
	aB = k
	goto f
n:
	gb = 0
	J = e
	K = l
	L = bD
	N = gb
	O = bE
	P = f
	Q = k
	R = gb
	goto d
b:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = bC
	aC = e
	aD = l
	aE = b
	aF = g
	aG = bC
	aH = h
	aI = bC
	aJ = G
	aK = H
	aL = k
	aM = bC
	aN = I
	goto I
aj:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	F = b + 116
	G = ga
	H = f
	I = 0
	goto b
bI:
	fL = 0
	J = e
	K = l
	L = fK
	N = fL
	O = 548
	P = v
	Q = k
	R = fL
	goto d
bq:
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	hu = m.G23
	if h == hu {
		goto al
	}
	hv = m.G24
	if h == hv {
		goto al
	}
	hw = m.G5
	if h != hw {
		goto bJ
	}
al:
	hx = m.G23
	dJ = base.B2i32(h == hx)
bK:
	if dJ != 0 {
		goto bL
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if dK <= 1073741823 {
		goto bM
	}
	aa = j
	r = b
	ab = g
	ac = h
	ad = 0
	ae = f
	af = i
	goto m
br:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto am
	}
	hr = m.G17
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dE, hs)
	a = m.M
	if ht != 0 {
		goto bN
	}
	F = b + 116
	G = 537
	H = f
	I = 0
	goto b
am:
	cb = Fn1905(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	if cb != 0 {
		a0 = cb
		goto bt
	}
	x = o
	y = 537
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bJ:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bK
	}
	S = j
	T = b
	U = g
	V = h
	W = dH
	X = 550
	Y = f
	Z = i
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	cX = eF
	cY = g
	bI = co
	cZ = b
	bJ = g
	c0 = h
	c1 = 0
	c2 = f
	c3 = i
	goto H
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	dM = 0
	s = m.Env.PyObject_VectorcallMethod(m, hz, b+96, int32(-2147483646), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if s != 0 {
		goto bP
	}
	S = j
	T = b
	U = g
	V = h
	W = dM
	X = 552
	Y = f
	Z = i
	goto c
bM:
	eF = j
	co = dK + 1
	goto an
bP:
	hA = m.G23
	if s == hA {
		goto ap
	}
	hB = m.G24
	if s == hB {
		goto ap
	}
	hC = m.G5
	if s != hC {
		goto bQ
	}
ap:
	hD = m.G23
	dR = base.B2i32(s == hD)
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	if dR == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	hE = m.G51
	ai = Fn1895(m, hE, b+100, -2147483647, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	if ai != 0 {
		goto bT
	}
	S = j
	T = b
	U = g
	V = h
	W = bp
	X = 553
	Y = f
	Z = i
	goto c
bQ:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bR
	}
	ax = j
	ay = s
	az = dP
	aA = 552
	aB = i
	goto f
ar:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto as
	}
	hX = m.G30
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = Fn1927(m, eA, hY)
	a = m.M
	if hZ != 0 {
		goto bU
	}
	S = bt
	T = b
	U = g
	V = h
	W = 0
	X = 553
	Y = f
	Z = i
	goto c
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	hI = m.G51
	aq = Fn1895(m, hI, b+100, -2147483647, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	d4 = 556
	if aq == aY {
		S = j
		T = b
		U = g
		V = h
		W = aY
		X = d4
		Y = f
		Z = i
		goto c
	}
	p = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if p == 0 {
		S = j
		T = b
		U = g
		V = h
		W = aY
		X = d4
		Y = f
		Z = i
		goto c
	}
	d5 = 556
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(hJ)+112))
	if cg != 0 {
		goto bV
	}
	ax = j
	ay = p
	az = 0
	aA = d5
	aB = i
	goto f
bT:
	aV = m.Env.PyObject_GetIter(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	dU = 553
	cc = 0
	if aV == cc {
		ax = j
		ay = ai
		az = cc
		aA = dU
		aB = i
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(hF)+112))
	if cd == 0 {
		ax = j
		ay = ai
		az = cc
		aA = dU
		aB = i
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto at
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	dX = m.T0[cd].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	if dX == 0 {
		bt = j
		bu = aV
		goto ar
	}
	ce = j
	cf = dX
	aW = ce
	aX = cf
bW:
	if aW == 0 {
		goto N
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	hG = m.G50
	hH = m.Env.PyDict_SetDefaultRef(m, g, aX, hG, b+96)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		S = aX
		T = b
		U = g
		V = h
		W = 0
		X = 554
		Y = f
		Z = i
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d0 {
		goto au
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = d1
	if d1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
au:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d3 = m.T0[cd].(func(*base.Module, int32) int32)(m, d2)
	a = m.M
	if d3 != 0 {
		ce = aX
		cf = d3
		aW = ce
		aX = cf
		goto bW
	}
	bt = aX
	bu = d2
	goto ar
bV:
	d6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	if ch != 0 {
		goto bX
	}
	br = j
	bs = 0
bY:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bZ
	}
	hU = m.G30
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = Fn1927(m, ev, hV)
	a = m.M
	if hW == 0 {
		ax = br
		ay = p
		az = bs
		aA = d5
		aB = i
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	ey = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ey {
		aa = br
		r = b
		ab = g
		ac = h
		ad = bs
		ae = f
		af = i
		goto m
	}
	ez = ey + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	cX = br
	cY = g
	bI = ez
	cZ = b
	bJ = g
	c0 = h
	c1 = bs
	c2 = f
	c3 = i
	goto H
bX:
	ci = j
	cj = 0
	ck = ch
	aZ = ci
	ar = cj
	D = ck
b0:
	if aZ == 0 {
		goto O
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	as = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	ea = 0
	if as == ea {
		goto ax
	}
	hK = m.Env.PyDict_SetDefaultRef(m, g, D, as, b+96)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E == 0 {
		goto ax
	}
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eb {
		goto ay
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ec
	if ec != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ay:
	if ar == 0 {
		goto P
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ef + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	t = m.Env.PyObject_VectorcallMethod(m, hM, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	if t == cl {
		eu = cl
		goto aA
	}
	hN = m.G23
	if t == hN {
		goto aB
	}
	hO = m.G24
	if t == hO {
		goto aB
	}
	hP = m.G5
	if t != hP {
		goto b2
	}
aB:
	hQ = m.G23
	ek = base.B2i32(t == hQ)
b3:
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto aC
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ek != 0 {
		goto b4
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < en {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = en + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	at = m.Env.PyObject_VectorcallMethod(m, hS, b+96, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aD
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if at == cm {
		et = cm
		goto aE
	}
	eq = 0
	hT = m.Env.PyDict_SetItem(m, g, D, at)
	a = m.M
	if hT < eq {
		et = eq
		goto aE
	}
	er = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
b4:
	cn = m.T0[cg].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	if cn == 0 {
		br = D
		bs = E
		goto bY
	}
	ci = D
	cj = E
	ck = cn
	aZ = ci
	ar = cj
	D = ck
	goto b0
ax:
	J = D
	K = p
	L = ea
	N = ar
	O = 557
	P = f
	Q = i
	R = 0
	goto d
aA:
	J = D
	K = p
	L = eu
	N = E
	O = 558
	P = f
	Q = i
	R = 0
	goto d
b6:
	J = D
	K = p
	L = et
	N = E
	O = 559
	P = f
	Q = i
	R = 0
	goto d
b2:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if ej < ei {
		eu = ei
		goto aA
	}
	ek = ej
	goto b3
aE:
	goto b6
as:
	eB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eB {
		goto aG
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eC
	if eC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aG:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		aa = bt
		r = b
		ab = g
		ac = h
		ad = eD
		ae = f
		af = i
		goto m
	}
	eF = bt
	co = eE + 1
	goto an
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
L:
	io = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[22])))
	ip = m.G5
	if a4 != ip {
		goto b7
	}
	iq = m.G5
	if e != iq {
		goto p
	}
Q:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e3 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a5 = m.Env.PyObject_VectorcallMethod(m, iB, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto aH
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aH:
	if a5 != 0 {
		goto b9
	}
	x = o
	y = 540
	goto a
bu:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto aI
	}
	h2 = m.G17
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, eL, h3)
	a = m.M
	if h4 != 0 {
		goto ca
	}
	F = b + 116
	G = 537
	H = f
	I = 0
	goto b
aI:
	cq = Fn1905(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	if cq == 0 {
		x = o
		y = a1
		goto a
	}
	a3 = cq
	goto bw
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
by:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eT < eS {
		bD = eS
		bE = a1
		goto n
	}
	eU = eT
	goto bz
bA:
	ic = m.G25
	if cs != ic {
		goto cb
	}
	id = m.G25
	ie = *(*int32)(unsafe.Add(a, uint32(id)+44))
	ig = m.T0[ie].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bv = ig
aJ:
	if bv != 0 {
		q = bv
		goto ah
	}
	x = 0
	y = 538
	goto a
cb:
	ih = m.G22
	if cs == ih {
		ii = m.G22
		ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
		ik = m.T0[ij].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bv = ik
		goto aJ
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[24])))
	in = m.Env.PyObject_Format(m, e, im)
	a = m.M
	bv = in
	goto aJ
aK:
	goto bI
R:
	*(*int32)(unsafe.Add(a, uint32(by)+116)) = 0
	l = cG
	d = cH
	b = by
	g = cI
	h = cJ
	o = cK
	ah = cL
	aS = cM
	aT = cN
	f = cO
	i = cP
	j = cQ
	goto ab
aL:
	cG = l
	cH = d
	by = b
	cI = g
	cJ = fI
	cK = o
	cL = ah
	cM = aS
	cN = aT
	cO = fJ
	cP = k
	cQ = e
	goto R
aM:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	fI = fF
	fJ = fG
	goto aL
cc:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+87)))
	if iC&1 != 0 {
		goto cd
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iE
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	au = Fn1895(m, iG, b+100, -2147483647, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if au != 0 {
		goto ce
	}
	x = cw
	y = 543
	goto a
aN:
	if e2 == 0 {
		goto cc
	}
	goto Q
p:
	eY = 539
	A = m.Env.PyObject_RichCompare(m, e, a4, int32(2))
	a = m.M
	if A == 0 {
		x = o
		y = eY
		goto a
	}
	iv = m.G23
	if A == iv {
		goto aO
	}
	iw = m.G24
	if A == iw {
		goto aO
	}
	ix = m.G5
	if A != ix {
		goto cf
	}
aO:
	iy = m.G23
	cu = base.B2i32(A == iy)
cg:
	eZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	e1 = 0
	if cu < e1 {
		bD = e1
		bE = eY
		goto n
	}
	e2 = cu
	goto aN
b7:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ir = m.G22
	if ct == ir {
		goto p
	}
	is = m.G25
	if ct != is {
		goto ch
	}
	if e == a4 {
		goto Q
	}
	goto p
ch:
	it = m.G11
	if ct != it {
		goto p
	}
	if e == a4 {
		goto Q
	}
	iu = m.Env.PyUnicode_Equal(m, e, a4)
	a = m.M
	e2 = base.B2i32(iu != 0)
	goto aN
cf:
	iz = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	cu = iz
	goto cg
b9:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		fI = a5
		fJ = f
		goto aL
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e7
	if e7 == 0 {
		fF = a5
		fG = f
		fH = h
		goto aM
	}
	cG = l
	cH = d
	by = b
	cI = g
	cJ = a5
	cK = o
	cL = ah
	cM = aS
	cN = aT
	cO = f
	cP = k
	cQ = e
	goto R
cd:
	iH = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[26])))
	iI = m.G5
	if B == iI {
		goto aQ
	}
	if e == B {
		goto e
	}
	iJ = m.G22
	if cv != iJ {
		goto ci
	}
	aP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if 15 < uint32(cx) {
		goto cj
	}
	iK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if base.F64_lt(aP, base.F64_convert_i32_s(iK*(1-cx&3))) != 0 {
		goto h
	}
e:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		v = e
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
	v = e
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if f == 0 {
		goto S
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		goto S
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fv + 1
ck:
	fw = m.Env.PyDict_GetItemWithError(m, g, v)
	a = m.M
	if fw != 0 {
		aj = fw
		goto aS
	}
	iX = m.G5
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		aj = iX
		goto aS
	}
	F = b + 120
	G = 548
	H = v
	I = d
	goto b
ce:
	a6 = 0
	Fn1938(m, au, a6, a6, a6)
	a = m.M
	e8 = b + 116
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(e9 <= 1073741823) {
		F = e8
		G = 543
		H = f
		I = a6
		goto b
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fa
	fb = 543
	if fa != 0 {
		F = e8
		G = fb
		H = f
		I = a6
		goto b
	}
	f9 = au
	ga = fb
	goto aj
aT:
	bD = fr
	bE = 547
	goto n
h:
	fq = Fn2088(m, ah, e)
	a = m.M
	if fq != 0 {
		v = fq
		goto aR
	}
	x = o
	y = 547
	goto a
q:
	if bx == 0 {
		goto e
	}
	goto h
aU:
	bx = int32(uint32(fp) >> 31)
	goto q
T:
	if ba == 0 {
		goto e
	}
	if a7&2 != 0 {
		goto cl
	}
	fo = ba
cm:
	fp = fo
	goto aU
cn:
	iV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = iV - iW
	goto T
r:
	fn = 0
	if a9 < fn {
		fr = fn
		goto aT
	}
	bx = a9
	goto q
aQ:
	iT = m.Env.PyObject_RichCompare(m, e, B, int32(0))
	a = m.M
	iU = Fn2057(m, iT)
	a = m.M
	a9 = iU
	goto r
ci:
	iQ = m.G25
	if cv != iQ {
		goto aQ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if a7 != cz {
		goto co
	}
	a8 = int32(uint32(a7) >> 3)
cp:
	if a8 == 0 {
		goto e
	}
	if a8 == 1 {
		goto cn
	}
	fk = a8 << 2
	fl = 8
	cB = a8
	cC = e + fk + fl
	cD = B + fk + fl
cq:
	iR = *(*int32)(unsafe.Add(a, uint32(cC)))
	iS = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = iR - iS
	if uint32(cB) < 2 {
		ba = cE
		goto T
	}
	fm = -4
	if cE == 0 {
		cB = cB + -1
		cC = cC + fm
		cD = cD + fm
		goto cq
	}
	ba = cE
	goto T
cj:
	if uint64(base.I64_reinterpret_f64(aP)<<1) < 18437736874454810624 {
		goto cr
	}
	if base.F64_lt(aP, float64(0)) == 0 {
		goto e
	}
	goto h
cr:
	fc = cx & 3
	if base.F64_ge(aP, float64(0)) == 0 {
		goto cs
	}
	if 1 < uint32(fc) {
		goto e
	}
	if base.F64_lt(aP, float64(1.073741824e+09)) != 0 {
		goto h
	}
ct:
	cy = 0
	C = m.Env.PyObject_RichCompare(m, e, B, cy)
	a = m.M
	if C == cy {
		fr = cy
		goto aT
	}
	iL = m.G23
	if C == iL {
		goto aV
	}
	iM = m.G24
	if C == iM {
		goto aV
	}
	iN = m.G5
	if C != iN {
		goto cu
	}
aV:
	iO = m.G23
	bw = base.B2i32(C == iO)
cv:
	fd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fd {
		a9 = bw
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fe
	if fe != 0 {
		a9 = bw
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	a9 = bw
	goto r
cs:
	if fc == 0 {
		goto h
	}
	if base.F64_gt(aP, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto ct
cu:
	iP = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bw = iP
	goto cv
co:
	ff = 3
	cA = a7 & ff
	fg = cz & ff
	if !(uint32(cA) <= uint32(fg)) {
		bx = 1
		goto q
	}
	if !(uint32(fg) <= uint32(cA)) {
		bx = 0
		goto q
	}
	fh = 3
	fi = int32(uint32(a7) >> (uint(fh) % 32))
	fj = (fi - int32(uint32(cz)>>(uint(fh)%32))) * (1 - cA)
	if fj != 0 {
		fp = fj
		goto aU
	}
	a8 = fi
	goto cp
cl:
	fo = 0 - ba
	goto cm
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fx {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fx + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	av = m.Env.PyObject_VectorcallMethod(m, i0, b+96, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fy {
		goto aW
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	fA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fA {
		goto aX
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fB
	if fB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cF
	if av == cF {
		fK = cF
		goto aK
	}
	fC = 0
	i1 = m.Env.PyDict_SetItem(m, g, v, av)
	a = m.M
	if i1 < fC {
		fK = fC
		goto aK
	}
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if !(fD <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
		f = v
		i = k
		j = e
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fE
	if fE != 0 {
		cG = l
		cH = d
		by = b
		cI = g
		cJ = h
		cK = o
		cL = ah
		cM = aS
		cN = aT
		cO = v
		cP = k
		cQ = e
		goto R
	}
	fF = h
	fG = v
	fH = av
	goto aM
bB:
	i5 = m.Env.PyObject_GetAttr(m, k, fM)
	a = m.M
	n = i5
	goto bC
bD:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i6 = m.G11
	if cS != i6 {
		goto cx
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if fO <= 1073741823 {
		goto cy
	}
	w = n
U:
	fR = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	fS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	jl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fU = 25
	fV = 31
	fW = 2
	fX = 7
	bb = Fn2044(m, b+96, 4, jl+jm+46, fT<<(uint(fU)%32)>>(uint(fV)%32)+int32(uint32(fT)>>(uint(fW)%32))&fX|(fS<<(uint(fU)%32)>>(uint(fV)%32)+int32(uint32(fS)>>(uint(fW)%32))&fX))
	a = m.M
	if bb != 0 {
		goto cz
	}
	J = e
	K = l
	L = q
	N = cR
	O = bz
	P = f
	Q = k
	R = w
	goto d
aY:
	if 1073741823 < cT {
		w = bB
		goto U
	}
	fQ = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ
	if fQ != 0 {
		w = bB
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = bB
	goto U
cx:
	i7 = m.G25
	if cS != i7 {
		goto cA
	}
	i8 = m.G25
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+44))
	ja = m.T0[i9].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bA = ja
aZ:
	if bA != 0 {
		goto cB
	}
	aC = e
	aD = l
	aE = b
	aF = g
	aG = q
	aH = h
	aI = cR
	aJ = bz
	aK = f
	aL = k
	aM = 0
	aN = n
	goto I
cy:
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	cT = fP
	bB = n
	goto aY
cA:
	jb = m.G22
	if cS == jb {
		jc = m.G22
		jd = *(*int32)(unsafe.Add(a, uint32(jc)+44))
		je = m.T0[jd].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bA = je
		goto aZ
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[24])))
	jh = m.Env.PyObject_Format(m, n, jg)
	a = m.M
	bA = jh
	goto aZ
cB:
	ji = *(*int32)(unsafe.Add(a, uint32(n)))
	cT = ji
	bB = bA
	goto aY
cz:
	fY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fY {
		goto a0
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fZ
	if fZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a0:
	f0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f0 {
		goto a1
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f1
	if f1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	cU = 0
	jn = m.G15
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	aw = Fn1895(m, jo, b+92, -2147483647, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	Fn1872(m, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	f3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f3 {
		goto a2
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	if f4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a2:
	if aw == 0 {
		x = cU
		y = bz
		goto a
	}
	bc = 0
	Fn1938(m, aw, bc, bc, bc)
	a = m.M
	f5 = b + 116
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if !(f6 <= 1073741823) {
		F = f5
		G = 538
		H = f
		I = bc
		goto b
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f7
	f8 = 538
	if f7 != 0 {
		F = f5
		G = f8
		H = f
		I = bc
		goto b
	}
	f9 = aw
	ga = f8
	goto aj
bc:
	jp = *(*int32)(unsafe.Add(a, uint32(aO)))
	cX = bd
	cY = 0
	bI = jp
	cZ = ak
	bJ = aO
	c0 = be
	c1 = bf
	c2 = bg
	c3 = bh
	goto H
}
func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var il, b, dJ, im, cP, cQ, dK, cR, dL, in, io, dM, ip, dN, iq, dO int32
	var cS, ir, b0, is, it, iu, b1, dP, dQ, b2, dR, cT, cU, dS, iv, dT int32
	var iw, dU, d, x, dV, ix, dW, aU, dX, b3, aE, iy, dY, dZ, d0, iz int32
	var iA, iB, b4, d1, d2, d3, iC, iD, d4, iE, cV, d5, iF, iG, b5, d6 int32
	var d7, d8, iH, cW, iI, aV, d9, ea, iJ, iK, iL, eb, E, iM, ec, iN int32
	var ed, iO, iP, C, cX, ee, ef, eg, iQ, iR, b6, iS, iT, iU, iV, iW int32
	var iX, G, H, iY, iZ, cY, cZ, eh, ei, ej, ek, aF, el, em, aW, en int32
	var b7, eo, ep, eq, er, es, et, eu, ev, c0, c1, h, g, L, i0, c2 int32
	var N, i1, ew, c3, ex, c4, ey, i2, O, u, v, i3, ez, i4, eA, i5 int32
	var i6, A, eB, i7, i8, t, eC, c5, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, i9, eM, ja, eN, jb, aX, jc, P, I, jd, eO, je, jf, jg, jh int32
	var ji, c6, eP, eQ, c7, jj, eR, c8, eS, jk, jl, c9, jm, b8, eT, b9 int32
	var eU, eV, eW, eX, ca, eY, eZ, e0, e1, e2, e3, e4, e5, cb, e6, e7 int32
	var e8, e9, fa, da, fb, fc, fd, w, jn, F, jo, fe, jp, ff, jq, jr int32
	var j, aG, fg, fh, fi, js, jt, fj, fk, fl, cc, ju, fm, fn, fo, fp int32
	var fq, fr, fs, cd, db, e, ce, cf, r, s, D, c, l, jv, jw, ft int32
	var jx, dc, fu, dd, fv, de, fw, df, fx, fy, jy, jz, jA, fz, fA, fB int32
	var i, aY, fC, jB, jC, fD, fE, cg, fF, jD, fG, dg, fH, fI, aZ, jE int32
	var jF, jG, jH, dh, fJ, fK, fL, jI, jJ, jK, ch, fM, di, fN, fO, fP int32
	var dj, a0, a1, fQ, fR, y, fS, fT, jL, dk, Q, a2, jM, jN, fU, fV int32
	var fW, fX, fY, n, k, fZ, f0, f1, f2, f3, jO, jP, a3, a4, f4, f5 int32
	var dl, dm, f6, f7, R, ci, J, cj, f8, f, f9, ga, gb, gc, dn, gd int32
	var ge, jQ, jR, jS, jT, gf, gg, gh, jU, gi, jV, gj, jW, jX, S, gk int32
	var aH, gl, gm, o, gn, gp, gq, jY, jZ, j0, j1, gr, gs, gt, T, gu int32
	var gv, j2, do, j3, a5, gw, gx, gy, j4, j5, j6, dp, j7, gz, aI, U int32
	var dq, p, j8, gA, j9, gB, ka, kb, V, a6, ck, aJ, gC, gD, q, gE int32
	var gF, gG, kc, kd, ke, kf, gH, gI, W, gJ, gK, kg, dr, kh, a7, gL int32
	var gM, gN, ki, kj, kk, ds, kl, aK, X, dt, z, K, gO, gP, gQ, gR int32
	var gS, gT, km, gU, kn, gV, ko, kp, Y, gW, du, gX, gY, B, gZ, g0 int32
	var cl, g1, kq, kr, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, Z, aa int32
	var ab, ac, hc, hd, he, hf, hg, hh, hi, hj, ks, hk, hl, kt, ku, kv int32
	var a8, a9, ba, bb, bc, bd, be, bf, hm, aL, ad, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, hn, ho, bg, bh, bi, bj, bk, bl, bm, bn, bo, hp, hq int32
	var ae, af, ag, ah, ai, aj, ak, al, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, hC int32
	var hD, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, hE, hF, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, hT, hU, hV int32
	var hW, hX, dH, bA, bB, bC, bD, bE, bF, cJ, bG, bH, bI, hY, dI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, hZ, h0, cK, ax, cL, ay int32
	var az, cM, aA, aB, aC, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, bU, bV, id, bW, bX, aD, ie, ig, cN, ih, ii, cO, ij, ik, bY int32
	var bZ int32
	var kw int64
	var kx, ky float64
	_, _, _, _, _, _ = iu, iy, iB, jH, jK, kv
	il = m.G0
	b = il - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	dJ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = im
	kw = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kw
	if l3 == 0 {
		goto ad
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cP < 0 {
		goto v
	}
	if cP == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 10505
	iy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	dY = aE + 4913
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	if l2 < 1 {
		goto a5
	}
	dZ = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	if l2 < 1 {
		goto a7
	}
	d0 = aE + 21592
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0
	iz = m.G15
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, aE+102398, b)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b4 == 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d1 {
		goto w
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = d2
	if d2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
w:
	d3 = m.G1
	Fn4131(m, d3+10477, 385, d3+1148)
	a = m.M
	bY = 0
	bZ = b
j:
	m.G0 = bZ + 128
	return bY
ag:
	if bX == 0 {
		goto x
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ie {
		goto x
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ig
	if ig != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
x:
	cN = *(*int32)(unsafe.Add(a, uint32(aD)+120))
	if cN == 0 {
		goto y
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ih {
		goto y
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ii
	if ii != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	cO = *(*int32)(unsafe.Add(a, uint32(aD)+124))
	if cO == 0 {
		bY = bW
		bZ = aD
		goto j
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ij {
		bY = bW
		bZ = aD
		goto j
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ik
	if ik != 0 {
		bY = bW
		bZ = aD
		goto j
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bY = bW
	bZ = aD
	goto j
f:
	id = m.G1
	Fn4131(m, id+10477, bU, id+1148)
	a = m.M
	bW = 0
	bX = bV
	aD = b
	goto ag
k:
	if aB == 0 {
		goto z
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h1 {
		goto z
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h2
	if h2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if ax == 0 {
		goto A
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < h3 {
		goto A
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = h4
	if h4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if ay == 0 {
		goto B
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h5 {
		goto B
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h6
	if h6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if az == 0 {
		goto C
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h7 {
		goto C
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h8
	if h8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if aA == 0 {
		goto D
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h9 {
		goto D
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ia
	if ia != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
D:
	if aC == 0 {
		goto E
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ib {
		goto E
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ic
	if ic != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	bW = cK
	bX = cM
	aD = cL
	goto ag
F:
	hZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hZ {
		cK = bK
		ax = bL
		cL = bM
		ay = bN
		az = bO
		cM = bP
		aA = bQ
		aB = bS
		aC = bT
		goto k
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h0
	if h0 != 0 {
		cK = bK
		ax = bL
		cL = bM
		ay = bN
		az = bO
		cM = bP
		aA = bQ
		aB = bS
		aC = bT
		goto k
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	cK = bK
	ax = bL
	cL = bM
	ay = bN
	az = bO
	cM = bP
	aA = bQ
	aB = bS
	aC = bT
	goto k
l:
	bJ = 0
	bK = g
	bL = bJ
	bM = b
	bN = bJ
	bO = bJ
	bP = h
	bQ = bJ
	bR = g
	bS = e2
	bT = bJ
	goto F
m:
	hY = m.G1
	Fn4131(m, hY+10477, cJ, hY+1148)
	a = m.M
	dI = 0
	if bG == dI {
		cK = dI
		ax = bA
		cL = bB
		ay = bC
		az = bD
		cM = bE
		aA = bF
		aB = bH
		aC = bI
		goto k
	}
	bK = dI
	bL = bA
	bM = bB
	bN = bC
	bO = bD
	bP = bE
	bQ = bF
	bR = bG
	bS = bH
	bT = bI
	goto F
ah:
	dH = 0
	bA = hU
	bB = b
	bC = hV
	bD = dH
	bE = h
	bF = dH
	cJ = hW
	bG = g
	bH = hX
	bI = dH
	goto m
G:
	hT = 0
	hU = hT
	hV = hT
	hW = dF
	hX = dG
	goto ah
H:
	bA = dw
	bB = dx
	bC = dy
	bD = dv
	bE = dz
	bF = dE
	cJ = dA
	bG = dB
	bH = dC
	bI = dD
	goto m
ai:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	dv = hI
	dw = hJ
	dx = hK
	dy = hL
	dz = hM
	dA = hN
	dB = hO
	dC = hP
	dD = hR
	dE = hS
	goto H
n:
	if au == 0 {
		dv = am
		dw = an
		dx = ao
		dy = ap
		dz = aq
		dA = ar
		dB = as
		dC = at
		dD = av
		dE = aw
		goto H
	}
	hG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hG {
		dv = am
		dw = an
		dx = ao
		dy = ap
		dz = aq
		dA = ar
		dB = as
		dC = at
		dD = av
		dE = aw
		goto H
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hH
	if hH != 0 {
		bA = an
		bB = ao
		bC = ap
		bD = am
		bE = aq
		bF = aw
		cJ = ar
		bG = as
		bH = at
		bI = av
		goto m
	}
	hI = am
	hJ = an
	hK = ao
	hL = ap
	hM = aq
	hN = ar
	hO = as
	hP = at
	hQ = au
	hR = av
	hS = aw
	goto ai
aj:
	hE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hE {
		am = cy
		an = cz
		ao = b
		ap = cA
		aq = cB
		ar = cD
		as = cE
		at = cF
		au = cG
		av = cH
		aw = cI
		goto n
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hF
	if hF != 0 {
		am = cy
		an = cz
		ao = b
		ap = cA
		aq = cB
		ar = cD
		as = cE
		at = cF
		au = cG
		av = cH
		aw = cI
		goto n
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	am = cy
	an = cz
	ao = b
	ap = cA
	aq = cB
	ar = cD
	as = cE
	at = cF
	au = cG
	av = cH
	aw = cI
	goto n
o:
	if bt == 0 {
		am = bp
		an = bq
		ao = b
		ap = br
		aq = bs
		ar = bu
		as = bv
		at = bw
		au = bx
		av = by
		aw = bz
		goto n
	}
	cy = bp
	cz = bq
	cA = br
	cB = bs
	cC = bt
	cD = bu
	cE = bv
	cF = bw
	cG = bx
	cH = by
	cI = bz
	goto aj
ak:
	hC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hC {
		bp = cm
		bq = cn
		br = co
		bs = cp
		bt = cr
		bu = cs
		bv = ct
		bw = cu
		bx = cv
		by = cw
		bz = cx
		goto o
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hD
	if hD != 0 {
		bp = cm
		bq = cn
		br = co
		bs = cp
		bt = cr
		bu = cs
		bv = ct
		bw = cu
		bx = cv
		by = cw
		bz = cx
		goto o
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bp = cm
	bq = cn
	br = co
	bs = cp
	bt = cr
	bu = cs
	bv = ct
	bw = cu
	bx = cv
	by = cw
	bz = cx
	goto o
al:
	hB = 0
	cm = hr
	cn = hs
	co = ht
	cp = hu
	cq = hv
	cr = hB
	cs = hw
	ct = hx
	cu = hy
	cv = hB
	cw = hz
	cx = hA
	goto ak
e:
	if ag == 0 {
		bp = ae
		bq = j
		br = af
		bs = h
		bt = ah
		bu = ai
		bv = g
		bw = t
		bx = aj
		by = ak
		bz = al
		goto o
	}
	cm = ae
	cn = j
	co = af
	cp = h
	cq = ag
	cr = ah
	cs = ai
	ct = g
	cu = t
	cv = aj
	cw = ak
	cx = al
	goto ak
I:
	hp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hp {
		ae = bg
		af = bh
		ag = bi
		ah = bj
		ai = bk
		aj = bl
		ak = bm
		al = bn
		goto e
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hq
	if hq != 0 {
		ae = bg
		af = bh
		ag = bi
		ah = bj
		ai = bk
		aj = bl
		ak = bm
		al = bn
		goto e
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ae = bg
	af = bh
	ag = bi
	ah = bj
	ai = bk
	aj = bl
	ak = bm
	al = bn
	goto e
g:
	hn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hn {
		goto am
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ho
	if ho != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	if aT == 0 {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aQ
		ak = aR
		al = aS
		goto e
	}
	bg = aL
	bh = aM
	bi = aN
	bj = aO
	bk = aP
	bl = aQ
	bm = aR
	bn = aS
	bo = aT
	goto I
h:
	hm = 0
	aL = a8
	ad = a9
	aM = ba
	aN = bb
	aO = hm
	aP = bc
	aQ = hm
	aR = bd
	aS = be
	aT = bf
	goto g
J:
	cf = 0
	r = cf
	s = cf
	D = db
	c = cf
	l = cf
p:
	if ce != 0 {
		goto a9
	}
	jv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jw = m.G12
	ft = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jv != jw {
		goto ba
	}
	if ft <= D {
		goto q
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(jx+D<<2)))
	fu = *(*int32)(unsafe.Add(a, uint32(dc)))
	if fu < 1073741824 {
		de = dc
		fw = fu
		goto an
	}
	df = dc
ao:
	i = df
	aY = D + 1
bb:
	fC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jB = m.G29
	if fC == jB {
		goto bc
	}
	jC = m.G12
	if fC != jC {
		goto bd
	}
	fD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fD != 2 {
		aZ = fD
		goto ap
	}
	fE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fF {
		fG = fE
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fF + 1
	jD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fG = jD
be:
	dg = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(dg)))
	if fH <= 1073741823 {
		fO = cg
		fP = fH
		dj = dg
		goto aq
	}
	a0 = cg
	a1 = dg
ar:
	fQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fQ {
		n = a0
		k = a1
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fR
	if fR == 0 {
		fW = i
		fX = a0
		fY = a1
		goto as
	}
	n = a0
	k = a1
r:
	if s == 0 {
		goto K
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fZ {
		goto K
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f0
	if f0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto L
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	f3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f3 + 1
bf:
	jO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jP = m.G28
	if jO == jP {
		goto bg
	}
	R = j
	ci = -2147483647
	J = 0
	cj = b + 108
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	f8 = 0
	f = Fn4124(m, R, cj, ci, f8)
	a = m.M
	if J == f8 {
		goto N
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f9 {
		goto N
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ga
	if ga != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	gb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gb {
		goto at
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gc
	if gc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	dn = 0
	if f != 0 {
		goto bh
	}
	hc = 0
	hd = 404
	he = dn
	hf = c
	hg = l
bi:
	ae = k
	af = n
	ag = e
	ah = hc
	ai = hd
	aj = he
	ak = hf
	al = hg
	goto e
au:
	cd = 0
	hr = cd
	hs = fn
	ht = cd
	hu = fo
	hv = fp
	hw = fq
	hx = fr
	hy = fs
	hz = cd
	hA = cd
	goto al
a:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto bj
	}
	bU = 396
	bV = h
	goto f
O:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	h = c1
	goto a
bk:
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[31])))
	d4 = Fn4235(m, d, iD)
	a = m.M
	if 0 <= d4 {
		goto bl
	}
	bU = 390
	bV = d
	goto f
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dV + 1
bm:
	ix = m.G5
	if d != ix {
		goto bk
	}
	dW = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < aU {
		h = dW
		goto a
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = aU + 1
	if aU == 1073741823 {
		h = dX
		goto a
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aU
	if aU == 0 {
		c0 = b3
		c1 = b3
		goto O
	}
	h = b3
	goto a
ad:
	switch l2 + -1 {
	case 0:
		cT = 0
		goto av
	case 1:
		goto bn
	default:
		goto a2
	}
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b1 == 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dP {
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dQ
	if dQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
ae:
	in = m.G1
	io = Fn4171(m, l3, l1+l2<<2, b+104, b+120, l2, cP, in+10505)
	a = m.M
	if io < 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dM != 0 {
		cS = dM
		goto bo
	}
	ip = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < dN {
		goto bp
	}
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(iq))) = dN + 1
bp:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dO
	cS = dO
bo:
	if l2 != 0 {
		d = cS
		goto s
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ir != 0 {
		d = cS
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0 + 10505
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b0 + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0 + 102944
	is = m.G15
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, b0+102398, b+80)
	a = m.M
	goto v
af:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	dL = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < dL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = dL + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cR
	goto ae
a1:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dK + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	goto af
av:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < dS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = dS + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	if cT != 0 {
		d = cT
		goto s
	}
	iv = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < dT {
		goto bt
	}
	iw = m.G5
	*(*int32)(unsafe.Add(a, uint32(iw))) = dT + 1
bt:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dU
	d = dU
	goto s
bn:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dR + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	cT = b2
	goto av
a3:
	dY = aE + 5666
	goto a4
a5:
	dZ = 1
	goto a6
a7:
	d0 = aE + 102944
	goto a8
bl:
	if d4 == 0 {
		goto bv
	}
	iE = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[31])))
	d5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < d5 {
		b5 = cV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = d5 + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[31])))
	b5 = iG
bw:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d6 {
		h = b5
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d7
	if d7 == 0 {
		c0 = d
		c1 = b5
		goto O
	}
	h = b5
	goto a
bv:
	d8 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[32])))
	cW = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[33])))
	iI = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, iH, cW, iI)
	a = m.M
	if aV == 0 {
		goto bx
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d9 {
		E = aV
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d9 + 1
	E = aV
aw:
	iM = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[34])))
	iN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if ed == 0 {
		goto by
	}
	iO = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, E, ec)
	a = m.M
	C = iO
bz:
	if C != 0 {
		goto bA
	}
	cX = 0
	fn = cX
	fo = d
	fp = E
	fq = 395
	fr = cX
	fs = cX
	goto au
bx:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ax
	}
	iJ = m.G17
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, ea, iK)
	a = m.M
	if iL != 0 {
		goto bB
	}
	bU = 395
	bV = d
	goto f
ax:
	eb = Fn4137(m, cW)
	a = m.M
	if eb != 0 {
		E = eb
		goto aw
	}
	bU = 395
	bV = d
	goto f
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
by:
	iP = m.Env.PyObject_GetAttr(m, E, ec)
	a = m.M
	C = iP
	goto bz
bA:
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G22
	iR = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[35])))
	if eg != iQ {
		goto bC
	}
	iS = m.G5
	if b6 == iS {
		goto bD
	}
	kx = *(*float64)(unsafe.Add(a, uint32(b6)+8))
	ky = *(*float64)(unsafe.Add(a, uint32(d)+8))
	iT = m.Env.PyFloat_FromDouble(m, base.F64_mul(kx, ky))
	a = m.M
	G = iT
P:
	if G != 0 {
		goto bE
	}
	H = 0
	cy = H
	cz = H
	cA = H
	cB = d
	cC = C
	cD = 395
	cE = H
	cF = H
	cG = H
	cH = H
	cI = H
	goto aj
bC:
	iV = m.G25
	if eg != iV {
		goto bF
	}
	iW = Fn4237(m, d, b6)
	a = m.M
	G = iW
	goto P
bD:
	iU = Fn4236(m, d)
	a = m.M
	G = iU
	goto P
bF:
	iX = m.Env.PyNumber_Multiply(m, d, b6)
	a = m.M
	G = iX
	goto P
bE:
	iY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iZ = m.G28
	if iY == iZ {
		goto bG
	}
	aF = 0
	el = b + 108
	em = -2147483647
	aW = C
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	en = 0
	b7 = Fn4124(m, aW, el, em, en)
	a = m.M
	if aF == en {
		goto Q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto Q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	eq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eq {
		goto az
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = er
	if er != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	es = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aA:
	if b7 != 0 {
		goto bI
	}
	bU = 395
	bV = d
	goto f
bG:
	cY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < eh {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = eh + 1
bJ:
	ei = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ei {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ei + 1
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	aF = cZ
	el = b + 104
	em = 2
	aW = cY
	goto bH
bI:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		h = b7
		goto a
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		h = b7
		goto a
	}
	c0 = d
	c1 = b7
	goto O
bj:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+92))
	c2 = i0
bL:
	N = *(*int32)(unsafe.Add(a, uint32(c2)))
	if N == 0 {
		goto bM
	}
	i1 = m.G5
	if N != i1 {
		goto bN
	}
bM:
	ew = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if ew != 0 {
		c2 = ew
		goto bL
	}
	c3 = 0
	O = c3
	u = c3
	v = c3
bO:
	i3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[36])))
	i4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eA == 0 {
		goto bP
	}
	i5 = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, x, ez)
	a = m.M
	A = i5
bQ:
	if A == 0 {
		goto aC
	}
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	t = m.Env.PyObject_VectorcallMethod(m, i8, b+104, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto R
	}
	c5 = eC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		eE = c5
		goto bS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD
bS:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if t == 0 {
		goto aC
	}
	if u == 0 {
		goto S
	}
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if O == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eI {
		goto T
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eJ
	if eJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if v == 0 {
		goto U
	}
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	i9 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[38])))
	ja = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if eN == 0 {
		goto bT
	}
	jb = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, x, eM)
	a = m.M
	F = jb
bU:
	if F != 0 {
		goto bV
	}
	dF = 402
	dG = t
	goto G
bN:
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ex + 1
bW:
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ey {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ey + 1
bX:
	i2 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	u = c4
	v = i2
	goto bO
bP:
	i6 = m.Env.PyObject_GetAttr(m, x, ez)
	a = m.M
	A = i6
	goto bQ
bT:
	jn = m.Env.PyObject_GetAttr(m, x, eM)
	a = m.M
	F = jn
	goto bU
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(L)+88))
	jc = m.G61
	if aX == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	I = *(*int32)(unsafe.Add(a, uint32(jc)))
	if P != I {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = 0
	b9 = aX
bZ:
	eU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eU {
		goto V
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eV
	if eV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
V:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eW + 1
b0:
	eX = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = O
	if ca == 0 {
		goto W
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eY {
		goto W
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = eZ
	if eZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		goto X
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	e2 = 0
	if v == e2 {
		goto l
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e3 {
		goto l
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e4
	if e4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto l
t:
	e5 = *(*int32)(unsafe.Add(a, uint32(L)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = O
	if cb == 0 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
Y:
	if u == 0 {
		goto Z
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto Z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	fa = 398
	da = 0
	if v == da {
		dF = fa
		dG = da
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		dF = fa
		dG = da
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	fd = 398
	w = 0
	if fc == w {
		hI = w
		hJ = w
		hK = b
		hL = w
		hM = h
		hN = fd
		hO = g
		hP = w
		hQ = v
		hR = w
		hS = w
		goto ai
	}
	bA = w
	bB = b
	bC = w
	bD = w
	bE = h
	bF = w
	cJ = fd
	bG = g
	bH = w
	bI = w
	goto m
bY:
	jd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if eO&67108864 == 0 {
		goto b1
	}
	je = Fn4172(m, P, I)
	a = m.M
	c9 = je
aD:
	if c9 == 0 {
		goto t
	}
	jm = *(*int32)(unsafe.Add(a, uint32(L)+88))
	b8 = jm
aE:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = eT
	if b8 == eT {
		goto V
	}
	b9 = b8
	goto bZ
b1:
	jf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+84))
	if -1 < jg {
		goto u
	}
	if -1 < eO {
		goto u
	}
	jh = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if jh&1073741824 == 0 {
		goto u
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if ji&64 == 0 {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if c6 == 0 {
		goto b2
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if eP < 1 {
		goto t
	}
	eQ = eP
	c7 = c6 + 16
b3:
	jj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if jj == I {
		b8 = aX
		goto aE
	}
	eR = eQ + -1
	if eR == 0 {
		goto t
	}
	eQ = eR
	c7 = c7 + 4
	goto b3
u:
	jl = m.Env.PyErr_GivenExceptionMatches(m, P, I)
	a = m.M
	c9 = jl
	goto aD
b2:
	c8 = P
b4:
	if c8 == 0 {
		goto b5
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	if eS != I {
		c8 = eS
		goto b4
	}
	b8 = aX
	goto aE
b5:
	jk = m.G20
	c9 = base.B2i32(I == jk)
	goto aD
bV:
	jo = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[39])))
	jp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if ff == 0 {
		goto b6
	}
	jq = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, F, fe)
	a = m.M
	j = jq
b7:
	if j != 0 {
		goto b8
	}
	aG = 0
	a8 = aG
	a9 = F
	ba = aG
	bb = aG
	bc = 402
	bd = aG
	be = aG
	bf = aG
	goto h
b6:
	jr = m.Env.PyObject_GetAttr(m, F, fe)
	a = m.M
	j = jr
	goto b7
b8:
	fg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fg {
		goto aF
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fh
	if fh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	fi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	js = m.G12
	if fi == js {
		goto b9
	}
	jt = m.G29
	if fi != jt {
		goto ca
	}
b9:
	fj = 0
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		db = fj
		e = t
		ce = fj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fk + 1
	fl = 0
	db = fl
	e = t
	ce = fl
	goto J
ca:
	cc = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if cc == 0 {
		hU = j
		hV = 0
		hW = 403
		hX = t
		goto ah
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ju)+112))
	if fm != 0 {
		db = -1
		e = cc
		ce = fm
		goto J
	}
	fn = j
	fo = h
	fp = cc
	fq = 403
	fr = g
	fs = t
	goto au
aG:
	hi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hi {
		goto aH
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hj
	if hj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	ks = Fn4206(m)
	a = m.M
	if ks != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hh
	hk = m.G1
	if Q != 0 {
		goto cc
	}
	hl = 21592
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hk + hl
	kt = m.G35
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, hk+44210, b+64)
	a = m.M
cb:
	ae = r
	af = s
	ag = e
	ah = Q
	ai = 403
	aj = 0
	ak = c
	al = l
	goto e
b:
	hc = Z
	hd = aa
	he = ab
	hf = ac
	hg = f
	goto bi
aI:
	bg = k
	bh = n
	bi = e
	bj = g7
	bk = g8
	bl = g9
	bm = ha
	bn = f
	bo = hb
	goto I
aa:
	g6 = 0
	aL = k
	ad = p
	aM = n
	aN = e
	aO = g6
	aP = a6
	aQ = ck
	aR = c
	aS = f
	aT = g6
	goto g
ce:
	g5 = 0
	g7 = g5
	g8 = 408
	g9 = g5
	ha = K
	hb = g4
	goto aI
q:
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	fB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fB + 1
cf:
	bK = g
	bL = j
	bM = b
	bN = s
	bO = r
	bP = h
	bQ = l
	bR = g
	bS = t
	bT = c
	goto F
a9:
	fx = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if fx != 0 {
		i = fx
		aY = D
		goto bb
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto q
	}
	jy = m.G30
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = Fn4184(m, fy, jz)
	a = m.M
	if jA != 0 {
		goto cg
	}
	hr = r
	hs = j
	ht = s
	hu = h
	hv = e
	hw = 403
	hx = g
	hy = t
	hz = c
	hA = l
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(de))) = fw + 1
	df = de
	goto ao
ba:
	if ft <= D {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e+16+D<<2)))
	fv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fv {
		df = dd
		goto ao
	}
	de = dd
	fw = fv
	goto an
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
as:
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	n = fX
	k = fY
	goto r
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fS {
		goto aK
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fT
	if fT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	jL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[dk].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if Q != 0 {
		goto ci
	}
	hh = 0
	goto aG
aL:
	a8 = r
	a9 = i
	ba = s
	bb = e
	bc = 403
	bd = c
	be = l
	bf = 0
	goto h
bd:
	y = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if y != 0 {
		goto ch
	}
	goto aL
aq:
	*(*int32)(unsafe.Add(a, uint32(dj))) = fP + 1
	a0 = fO
	a1 = dj
	goto ar
cj:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fM + 1
ck:
	di = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741824 <= fN {
		a0 = ch
		a1 = di
		goto ar
	}
	fO = ch
	fP = fN
	dj = di
	goto aq
ap:
	if aZ < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jE = m.G1
	jF = m.G35
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+102482, b+32)
	a = m.M
	goto aL
bc:
	fI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fI == 2 {
		goto cj
	}
	aZ = fI
	goto ap
cl:
	dh = 0
	fJ = 403
	if aZ < dh {
		a8 = r
		a9 = i
		ba = s
		bb = e
		bc = fJ
		bd = c
		be = l
		bf = dh
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	fK = m.G1
	if aZ == 1 {
		goto cm
	}
	fL = 21592
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fK + fL
	jI = m.G35
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fK+44210, b+48)
	a = m.M
	a8 = r
	a9 = i
	ba = s
	bb = e
	bc = fJ
	bd = c
	be = l
	bf = dh
	goto h
cm:
	fL = 102944
	goto cn
ci:
	a2 = m.T0[dk].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if a2 == 0 {
		hh = 1
		goto aG
	}
	jM = m.T0[dk].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	jN = Fn4208(m, jM, 2)
	a = m.M
	if !(0 <= jN) {
		bg = r
		bh = s
		bi = e
		bj = Q
		bk = 403
		bl = y
		bm = c
		bn = l
		bo = a2
		goto I
	}
	fU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fU {
		n = Q
		k = a2
		goto r
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fV
	if fV != 0 {
		n = Q
		k = a2
		goto r
	}
	fW = y
	fX = Q
	fY = a2
	goto as
bg:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = f4 + 1
co:
	f5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f5 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f5 + 1
cp:
	dl = 2
	dm = b + 104
	f6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f6 {
		R = a3
		ci = dl
		J = a4
		cj = dm
		goto M
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f7
	if f7 != 0 {
		R = a3
		ci = dl
		J = a4
		cj = dm
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	R = a3
	ci = dl
	J = a4
	cj = dm
	goto M
bh:
	if l == 0 {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto ab
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ge
	if ge != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	jQ = m.G23
	if f == jQ {
		goto aM
	}
	jR = m.G24
	if f == jR {
		goto aM
	}
	jS = m.G5
	if f != jS {
		goto cq
	}
aM:
	jT = m.G23
	gh = base.B2i32(f == jT)
cr:
	if gh == 0 {
		r = k
		s = n
		D = aY
		l = f
		goto p
	}
	jU = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[40])))
	jV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if gj == 0 {
		goto cs
	}
	jW = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, x, gi)
	a = m.M
	S = jW
ct:
	gk = 406
	if S != 0 {
		goto cu
	}
	Z = 0
	aa = gk
	ab = dn
	ac = c
	goto b
cq:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if gf <= gg {
		gh = gg
		goto cr
	}
	Z = gf
	aa = 405
	ab = 0
	ac = c
	goto b
cs:
	jX = m.Env.PyObject_GetAttr(m, x, gi)
	a = m.M
	S = jX
	goto ct
cu:
	aH = m.Env.PyNumber_Invert(m, S)
	a = m.M
	if aH == 0 {
		Z = S
		aa = gk
		ab = dn
		ac = c
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gl {
		goto aN
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gm
	if gm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	o = Fn4211(m, k, aH)
	a = m.M
	if o == 0 {
		gn = 0
		g7 = gn
		g8 = 406
		g9 = gn
		ha = c
		hb = aH
		goto aI
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gp {
		goto aO
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gq
	if gq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aO:
	jY = m.G23
	if o == jY {
		goto aP
	}
	jZ = m.G24
	if o == jZ {
		goto aP
	}
	j0 = m.G5
	if o != j0 {
		goto cv
	}
aP:
	j1 = m.G23
	gt = base.B2i32(o == j1)
cw:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if gt == 0 {
		goto cx
	}
	if 1073741823 < T {
		goto aQ
	}
	gu = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gu
	if gu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	gv = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[32])))
	do = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[41])))
	j3 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, j2, do, j3)
	a = m.M
	if a5 == 0 {
		goto cy
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gw {
		p = a5
		goto c
	}
	gx = gw + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gx
	aI = gx
	U = a5
cz:
	if 1073741823 < aI {
		p = U
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
	if aI == 1073741823 {
		p = U
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	if aI != 0 {
		p = U
		goto c
	}
	dq = U
cA:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	p = dq
c:
	j8 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[42])))
	j9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if gB == 0 {
		goto cB
	}
	ka = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, x, gA)
	a = m.M
	V = ka
cC:
	a6 = 407
	ck = 0
	if V == ck {
		goto aa
	}
	aJ = m.Env.PyNumber_Invert(m, V)
	a = m.M
	if aJ != 0 {
		goto cD
	}
	aL = k
	ad = p
	aM = n
	aN = e
	aO = 0
	aP = a6
	aQ = ck
	aR = c
	aS = f
	aT = V
	goto g
cv:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gr <= gs {
		gt = gs
		goto cw
	}
	Z = o
	aa = 406
	ab = gr
	ac = c
	goto b
aR:
	gz = 0
	Z = gz
	aa = 406
	ab = gz
	ac = c
	goto b
cx:
	if 1073741823 < T {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	if T == 1073741823 {
		p = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		p = o
		goto c
	}
	dq = o
	goto cA
cy:
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy == 0 {
		goto cE
	}
	j4 = m.G17
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gy, j5)
	a = m.M
	if j6 == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	dp = Fn4137(m, do)
	a = m.M
	if dp == 0 {
		goto aR
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dp)))
	aI = j7
	U = dp
	goto cz
cB:
	kb = m.Env.PyObject_GetAttr(m, x, gA)
	a = m.M
	V = kb
	goto cC
cD:
	gC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gC {
		goto aS
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gD
	if gD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	q = Fn4211(m, k, aJ)
	a = m.M
	if q == 0 {
		gE = 0
		aL = k
		ad = p
		aM = n
		aN = e
		aO = gE
		aP = a6
		aQ = aJ
		aR = c
		aS = f
		aT = gE
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		goto aT
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gG
	if gG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aT:
	kc = m.G23
	if q == kc {
		goto aU
	}
	kd = m.G24
	if q == kd {
		goto aU
	}
	ke = m.G5
	if q != ke {
		goto cF
	}
aU:
	kf = m.G23
	gI = base.B2i32(q == kf)
cG:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if gI == 0 {
		goto cH
	}
	if 1073741823 < W {
		goto aV
	}
	gJ = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gJ
	if gJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	gK = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[32])))
	dr = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[43])))
	kh = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kg, dr, kh)
	a = m.M
	if a7 == 0 {
		goto cI
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gL {
		z = a7
		goto d
	}
	gM = gL + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gM
	aK = gM
	X = a7
cJ:
	if 1073741823 < aK {
		z = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
	if aK == 1073741823 {
		z = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK
	if aK != 0 {
		z = X
		goto d
	}
	dt = X
cK:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	z = dt
d:
	K = Fn4210(m, p, z)
	a = m.M
	if K != 0 {
		goto cL
	}
	aL = k
	ad = p
	aM = n
	aN = e
	aO = z
	aP = a6
	aQ = ck
	aR = c
	aS = f
	aT = 0
	goto g
cF:
	gH = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gH {
		gI = gH
		goto cG
	}
	a8 = k
	a9 = p
	ba = n
	bb = e
	bc = a6
	bd = c
	be = f
	bf = q
	goto h
cH:
	if 1073741823 < W {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
	if W == 1073741823 {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		z = q
		goto d
	}
	dt = q
	goto cK
cI:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto cM
	}
	ki = m.G17
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, gN, kj)
	a = m.M
	if kk == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	ds = Fn4137(m, dr)
	a = m.M
	if ds == 0 {
		goto aa
	}
	kl = *(*int32)(unsafe.Add(a, uint32(ds)))
	aK = kl
	X = ds
	goto cJ
cL:
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto aW
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gP
	if gP != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aW:
	gQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gQ {
		goto aX
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gR
	if gR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	if c == 0 {
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto ac
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	km = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[44])))
	kn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if gV == 0 {
		goto cN
	}
	ko = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, f, gU)
	a = m.M
	Y = ko
cO:
	if Y != 0 {
		goto cP
	}
	gW = 0
	Z = gW
	aa = 408
	ab = gW
	ac = K
	goto b
cN:
	kp = m.Env.PyObject_GetAttr(m, f, gU)
	a = m.M
	Y = kp
	goto cO
cP:
	du = Fn4211(m, K, Y)
	a = m.M
	if du == 0 {
		g4 = Y
		goto aY
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gX {
		goto aZ
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gY
	if gY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aZ:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B != 0 {
		goto cQ
	}
	Z = du
	aa = 408
	ab = 0
	ac = K
	goto b
aY:
	goto ce
cQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gZ + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g0 <= cl {
		goto a0
	}
	if cl <= g0>>1 {
		goto a0
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g1 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g1 + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cl + 1
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(kq+cl<<2))) = B
cT:
	g2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g2 {
		r = k
		s = n
		D = aY
		c = K
		l = f
		goto p
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g3
	if g3 != 0 {
		r = k
		s = n
		D = aY
		c = K
		l = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	r = k
	s = n
	D = aY
	c = K
	l = f
	goto p
a0:
	kr = m.Env.PyList_Append(m, g, B)
	a = m.M
	if kr == -1 {
		g4 = B
		goto aY
	}
	goto cT
cc:
	hl = 102944
	goto cd
}
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, gJ, b, gK, bE, bF, cW, bG, gL, gM, R, a6, gN, gO, gP, a7 int32
	var cX, t, cY, a8, gQ, bH, S, gR, cZ, bI, a9, gS, gT, gU, c0, c1 int32
	var c2, bJ, c3, gV, ak, B, C, c4, c5, gW, gX, h, c6, c7, bK, c8 int32
	var c9, da, db, dc, dd, ba, i, bL, de, gY, k, gZ, T, g0, q, g1 int32
	var g2, g3, aw, bM, bN, df, dg, bO, bP, dh, bQ, g4, bR, di, g5, dj int32
	var bS, dk, bT, bU, dl, dm, bV, dn, g6, p, bb, g7, g8, do, bW, dp int32
	var bX, g9, dq, ha, hb, U, bY, hc, bc, hd, he, hf, dr, al, ds, dt int32
	var hg, hh, bZ, b0, b1, du, dv, dw, b2, hi, hj, ax, ay, hk, dx, dy int32
	var bd, dz, hl, hm, dA, dB, dC, be, hn, dD, b3, V, bf, u, o, ho int32
	var hp, dE, hq, b4, dF, b5, dG, b6, dH, b7, dI, dJ, dK, hr, hs, ht int32
	var b8, dL, dM, dN, dO, dP, bg, dQ, hu, L, dR, hv, hw, l, dS, dT int32
	var W, az, dU, hx, N, dV, hy, hz, r, dW, dX, aA, hA, bh, dY, hB int32
	var aB, dZ, hC, hD, bi, bj, d0, hE, hF, d1, d2, d3, bk, d4, hG, d5 int32
	var b9, X, bl, v, aC, f, aD, O, aE, D, aF, hH, hI, d6, hJ, ca int32
	var d7, cb, d8, cc, d9, cd, ea, ce, eb, hK, hL, hM, ec, cf, ed, ee int32
	var d, cg, ef, eg, eh, ei, ej, ek, hN, hO, am, ch, el, em, en, hP int32
	var hQ, hR, hS, hT, hU, hV, hW, eo, ep, hX, an, n, eq, er, es, et int32
	var eu, ev, hY, hZ, h0, h1, c, ao, aG, h2, ew, h3, h4, ci, ex, h5 int32
	var cj, ey, ck, E, h6, h7, h8, h9, ia, bm, ez, eA, ib, eB, ic, bn int32
	var cl, eC, eD, eE, eF, eG, aH, eH, eI, cm, cn, co, id, ie, eJ, eK int32
	var ig, cp, eL, ih, cq, eM, cr, F, ii, ij, ik, il, im, bo, eN, eO int32
	var in, io, ip, iq, ir, eP, is, cs, ct, it, iu, iv, eQ, iw, ix, cu int32
	var cv, iy, iz, eR, iA, iB, iC, eS, iD, cw, bp, iE, eT, iF, eU, iG int32
	var iH, iI, iJ, G, iK, iL, iM, iN, iO, bq, eV, eW, cx, cy, P, iP int32
	var iQ, e, eX, eY, iR, eZ, e0, e1, cz, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, H, w, ap, br, fb, fc, fd, cA, aI, fe, iS, iT, ff, fg int32
	var fh, bs, iU, fi, cB, cC, bt, I, Y, aJ, s, iV, iW, fj, iX, cD int32
	var fk, cE, fl, cF, fm, bu, cG, fn, iY, iZ, i0, fo, fp, cH, fq, fr int32
	var i1, i2, cI, fs, ft, cJ, fu, j, fv, fw, fx, fy, fz, i3, i4, x int32
	var fA, fB, aq, i5, i6, i7, i8, fC, fD, fE, fF, fG, cK, i9, fH, aK int32
	var ja, fI, fJ, fK, jb, cL, fL, jc, jd, Q, ar, je, cM, jf, jg, fM int32
	var fN, jh, ji, jj, jk, jl, jm, J, K, cN, fO, fP, bv, bw, Z, aa int32
	var ab, aL, aM, aN, aO, fQ, cO, aP, g, fR, fS, jn, jo, jp, jq, fT int32
	var fU, fV, fW, jr, js, y, fX, fY, cP, jt, ju, jv, jw, fZ, cQ, f0 int32
	var f1, f2, jx, cR, f3, jy, jz, cS, bx, cT, f4, f5, f6, as, at, au int32
	var av, f7, by, f8, f9, ga, gb, aQ, gc, gd, ac, cU, aR, aS, aT, aU int32
	var aV, bz, ad, ae, z, af, ag, ah, A, ai, aj, bA, ge, gf, bB, gg int32
	var gh, bC, gi, gj, gk, gl, gm, gn, gp, aW, aX, aY, aZ, a0, a1, a2 int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bD, gE int32
	var gF, gG, a3 int32
	var jA, jB, jC, gH, gI int64
	var jD, jE, jF, a4, a5 float64
	_, _, _ = gP, gU, jm
	cV = 0
	gJ = m.G0
	b = gJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	gK = m.G1
	jA = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jA
	if l3 == cV {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto e
	}
	if bE == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9 + 7653
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9 + 102944
	gS = m.G15
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a9+102398, b+16)
	a = m.M
e:
	gG = m.G1
	Fn9551(m, gG+7644, 416, gG+1909)
	a = m.M
	a3 = 0
l:
	m.G0 = b + 96
	return a3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c4 + 1
a1:
	c5 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	h = m.Env.PyObject_VectorcallMethod(m, gX, b+72, int32(-2147483646), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	if h == bK {
		goto a2
	}
	if B == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if ak == 0 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	dc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dc {
		goto u
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dd
	if dd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ba = 0
	i = m.Env.PyList_New(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	if i != 0 {
		goto a3
	}
	ac = ba
f:
	cU = 0
	aR = cU
	aS = cU
	aT = ac
	aU = 436
	aV = cU
m:
	bz = 0
	ad = bz
	ae = aR
	z = aS
	af = aT
	ag = bz
	ah = aU
	A = aV
	ai = bz
	aj = bz
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		goto v
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ge {
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gf
	if gf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bB == 0 {
		goto w
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto w
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC == 0 {
		goto x
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gi {
		goto x
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gj
	if gj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gk {
		goto y
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gl
	if gl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto z
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	gp = m.G1
	Fn9551(m, gp+7644, ah, gp+1909)
	a = m.M
	aW = ad
	aX = 0
	aY = ae
	aZ = af
	a0 = ag
	a1 = ai
	a2 = aj
a4:
	if h == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gs {
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gt
	if gt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gu {
		goto C
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gv
	if gv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto D
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a2 == 0 {
		goto E
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gy {
		goto E
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gz
	if gz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gA {
		goto F
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gB
	if gB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aW == 0 {
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gC {
		goto G
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gD
	if gD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bD == 0 {
		a3 = aX
		goto l
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gE {
		a3 = aX
		goto l
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gF
	if gF != 0 {
		a3 = aX
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	a3 = aX
	goto l
a5:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c2 + 1
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c3 + 1
a7:
	gV = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ak = S
	B = bJ
	C = gV
	goto aa
a8:
	if R == 0 {
		goto e
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
H:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	bH = gQ
a9:
	S = *(*int32)(unsafe.Add(a, uint32(bH)))
	if S == 0 {
		goto ba
	}
	gR = m.G5
	if S != gR {
		goto a5
	}
ba:
	cZ = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if cZ != 0 {
		bH = cZ
		goto a9
	}
	bI = 0
	ak = bI
	B = bI
	C = bI
	goto aa
Y:
	if l2 != 1 {
		goto a0
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cX {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cX + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	t = a7
	goto H
Z:
	bG = 0
	gL = m.G1
	gM = Fn9625(m, l3, l1+l2<<2, b+72, bG, b+68, l2, bE, gL+7653, bG)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gM < bG {
		goto a8
	}
	if l2 != 0 {
		t = R
		goto H
	}
	if R != 0 {
		t = R
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 7653
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 102944
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, a6+102398, b+48)
	a = m.M
	goto e
aZ:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	goto Z
I:
	f7 = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	by = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = ak
	if by == 0 {
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto J
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	if B == 0 {
		goto K
	}
	ga = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ga {
		goto K
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gb
	if gb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	aQ = 0
	if C == aQ {
		aR = aQ
		aS = as
		aT = at
		aU = au
		aV = av
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gc {
		aR = aQ
		aS = as
		aT = at
		aU = au
		aV = av
		goto m
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gd
	if gd != 0 {
		aR = aQ
		aS = as
		aT = at
		aU = au
		aV = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aR = aQ
	aS = as
	aT = at
	aU = au
	aV = av
	goto m
ac:
	f6 = 0
	as = f6
	at = f6
	au = bY
	av = U
	goto I
a3:
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hl = m.G12
	if dz == hl {
		goto bd
	}
	hm = m.G29
	if dz != hm {
		goto be
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	dA = 0
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		b3 = dA
		V = h
		bf = dA
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dB + 1
	dC = 0
	b3 = dC
	V = h
	bf = dC
ad:
	u = b3
	o = 0
n:
	if bf != 0 {
		goto bf
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hp = m.G12
	dE = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ho != hp {
		goto bg
	}
	if dE <= u {
		goto ae
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(hq+u<<2)))
	dF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dF < 1073741824 {
		b6 = b4
		dH = dF
		goto af
	}
	b7 = b4
ag:
	aP = u + 1
	g = b7
bh:
	if o == 0 {
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto L
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	jn = m.G23
	if g == jn {
		goto ah
	}
	jo = m.G24
	if g == jo {
		goto ah
	}
	jp = m.G5
	if g != jp {
		goto bi
	}
ah:
	jq = m.G23
	fU = base.B2i32(g == jq)
bj:
	if fU == 0 {
		u = aP
		o = g
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fV + 1
bk:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	y = m.Env.PyObject_VectorcallMethod(m, js, b+72, int32(-2147483647), fW)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		goto ai
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	if fY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	cP = 0
	if y == cP {
		cS = cP
		goto M
	}
	jt = m.G23
	if y == jt {
		goto aj
	}
	ju = m.G24
	if y == ju {
		goto aj
	}
	jv = m.G5
	if y != jv {
		goto bl
	}
aj:
	jw = m.G23
	f0 = base.B2i32(y == jw)
bm:
	f1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	if f0 != 0 {
		u = aP
		o = g
		goto n
	}
	jx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jx <= cR {
		goto bn
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f3 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cR + 1
	jy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(jy+cR<<2))) = g
	u = aP
	o = g
	goto n
a2:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	de = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	if de == bL {
		k = bL
		goto bp
	}
	gY = *(*int32)(unsafe.Add(a, uint32(de)+4))
	k = gY
bp:
	gZ = m.G4
	T = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = m.G15
	if k == T {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(g0)))
	if k == q {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+84))
	if -1 < g2 {
		goto al
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if g3&64 == 0 {
		goto al
	}
	if T == 0 {
		goto bq
	}
	aw = 1
	if k == T {
		p = aw
		goto c
	}
	if k == q {
		p = aw
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bM != 0 {
		goto br
	}
	bN = k
bs:
	if bN == 0 {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if df != T {
		bN = df
		goto bs
	}
	p = aw
c:
	bb = p
N:
	do = bb
bu:
	if do != 0 {
		goto o
	}
	b0 = 0
	b1 = 430
am:
	du = 0
	as = b0
	at = du
	au = b1
	av = du
	goto I
bv:
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		goto an
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dw
	if dw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	ax = Fn9547(m, hj, b+76, -2147483647)
	a = m.M
	if ax == b2 {
		bd = b2
		goto O
	}
	ay = 0
	hk = m.G5
	Fn9582(m, ax, ay, ay, hk)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		bd = ay
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		bd = ay
		goto O
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bd = ay
O:
	as = bd
	at = bZ
	au = 433
	av = 0
	goto I
o:
	bW = m.G1
	Fn9551(m, bW+7644, 430, bW+1909)
	a = m.M
	Fn9654(m, a8, b+92, b+88, b+84)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dq == 0 {
		goto bw
	}
	ha = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, bX, dp)
	a = m.M
	U = ha
bx:
	bY = 432
	if U != 0 {
		goto by
	}
	b0 = 0
	b1 = bY
	goto am
al:
	g7 = m.Env.PyErr_GivenExceptionMatches(m, k, T)
	a = m.M
	if g7 != 0 {
		goto o
	}
	g8 = m.Env.PyErr_GivenExceptionMatches(m, k, q)
	a = m.M
	do = g8
	goto bu
bq:
	dj = 1
	if k == q {
		p = dj
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bS == 0 {
		goto bz
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= dk {
		goto bA
	}
	bb = 0
	goto N
bt:
	g4 = m.G20
	if T == g4 {
		p = aw
		goto c
	}
	bR = k
bB:
	if bR == 0 {
		goto bC
	}
	di = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if di != q {
		bR = di
		goto bB
	}
	p = aw
	goto c
br:
	dg = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if !(1 <= dg) {
		bb = 0
		goto N
	}
	bO = bM + 16
	bP = dg + -1
bD:
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = base.B2i32(dh == T) | base.B2i32(dh == q)
	if bQ != 0 {
		p = bQ
		goto c
	}
	if bP != 0 {
		bO = bO + 4
		bP = bP + -1
		goto bD
	}
	p = bQ
	goto c
bC:
	g5 = m.G20
	bb = base.B2i32(q == g5)
	goto N
bz:
	bV = k
bE:
	if bV == 0 {
		goto bF
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if dn != q {
		bV = dn
		goto bE
	}
	p = dj
	goto c
bA:
	bT = bS + 16
	bU = dk + -1
bG:
	dl = *(*int32)(unsafe.Add(a, uint32(bT)))
	dm = base.B2i32(dl == q)
	if dl == q {
		p = dm
		goto c
	}
	if bU != 0 {
		bT = bT + 4
		bU = bU + -1
		goto bG
	}
	p = dm
	goto c
bF:
	g6 = m.G20
	p = base.B2i32(q == g6)
	goto c
bw:
	hb = m.Env.PyObject_GetAttr(m, bX, dp)
	a = m.M
	U = hb
	goto bx
by:
	hc = m.G1
	bc = m.Env.PyObject_Repr(m, U)
	a = m.M
	if bc == 0 {
		goto ac
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[50])))
	he = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	hf = m.G11
	if he == hf {
		al = bc
		goto bH
	}
	dr = Fn9689(m, bc, hd)
	a = m.M
	if dr == 0 {
		goto ac
	}
	al = dr
bH:
	ds = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ds {
		goto ao
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dt
	if dt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[51])))
	bZ = m.Env.PyUnicode_Concat(m, hh, al)
	a = m.M
	if bZ != 0 {
		goto bv
	}
	b0 = al
	b1 = bY
	goto am
be:
	be = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be == 0 {
		ac = ba
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hn)+112))
	if dD == 0 {
		ac = ba
		goto f
	}
	b3 = -1
	V = be
	bf = dD
	goto ad
ap:
	cT = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f4 {
		ac = cT
		goto f
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f5
	if f5 != 0 {
		ac = cT
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ac = cT
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	bx = g
	goto ap
aq:
	cS = cP
	goto M
ar:
	if cQ != 0 {
		bx = cQ
		goto ap
	}
	ac = 0
	goto f
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
as:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
	if o == dN {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	dQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hu
	L = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L == bg {
		goto bI
	}
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dR + 1
bJ:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[54])))
	l = m.Env.PyObject_Vectorcall(m, hw, b+76, int32(-2147483647), L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l != 0 {
		goto bK
	}
bI:
	W = 0
	ad = W
	ae = W
	z = W
	af = W
	ag = i
	ah = 437
	A = W
	ai = W
	aj = W
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto P
bf:
	dI = m.T0[bf].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if dI != 0 {
		aP = u
		g = dI
		goto bh
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dJ
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == dJ {
		goto P
	}
	hr = m.G30
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = Fn9571(m, dK, hs)
	a = m.M
	if ht != 0 {
		goto bL
	}
	cQ = o
	goto ar
af:
	*(*int32)(unsafe.Add(a, uint32(b6))) = dH + 1
	b7 = b6
	goto ag
bg:
	if dE <= u {
		goto ae
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V+16+u<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dG {
		b7 = b5
		goto ag
	}
	b6 = b5
	dH = dG
	goto af
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
bK:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	dU = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hx
	N = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if N == az {
		goto bM
	}
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dV + 1
bN:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[55])))
	r = m.Env.PyObject_Vectorcall(m, hz, b+76, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if r != 0 {
		goto bO
	}
bM:
	aA = 0
	ad = aA
	ae = aA
	z = aA
	af = az
	ag = i
	ah = 438
	A = aA
	ai = l
	aj = aA
	goto g
bO:
	hA = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[56])))
	dY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dY <= 1073741823 {
		goto bP
	}
	bi = bh
	bj = bh
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hE = m.G12
	if d0 == hE {
		goto bQ
	}
	hF = m.G29
	if d0 != hF {
		goto bR
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		b9 = d1
		X = l
		bl = d1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d2 + 1
	d3 = 0
	b9 = d3
	X = l
	bl = d3
aw:
	aC = 0
	aD = bi
	aE = b9
	aF = bj
	v = aC
	f = aD
	O = aE
	D = aF
ax:
	if bl != 0 {
		goto bS
	}
	hH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hI = m.G12
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if hH != hI {
		goto bT
	}
	if d6 <= O {
		goto ay
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(hJ+O<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if d7 < 1073741824 {
		cc = ca
		d9 = d7
		goto az
	}
	cd = ca
aA:
	d = cd
	cg = O + 1
bU:
	if v == 0 {
		goto R
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eh + 1
bV:
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hN = m.G25
	hO = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[57])))
	if ek != hN {
		goto bW
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ch&1 == 0 {
		goto bX
	}
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		n = am
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = el + 1
	n = am
aC:
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	es = *(*int32)(unsafe.Add(a, uint32(r)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+52))
	eu = *(*int32)(unsafe.Add(a, uint32(es)+56))
	if eu == 0 {
		goto aE
	}
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if ev == 0 {
		goto aE
	}
	hY = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, r, f)
	a = m.M
	c = hY
aF:
	ao = 441
	if c != 0 {
		goto bY
	}
	Z = 0
	aa = n
	ab = ao
h:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	aL = d
	aM = f
	aN = 0
	aO = ab
p:
	fQ = 0
	ad = aL
	ae = aM
	z = fQ
	af = aN
	ag = i
	ah = aO
	A = fQ
	ai = l
	aj = r
	goto g
bP:
	*(*int32)(unsafe.Add(a, uint32(bh))) = dY + 1
	hB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[56])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if !(dZ <= 1073741823) {
		bi = aB
		bj = aB
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ + 1
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[56])))
	bi = hD
	bj = aB
	goto av
aG:
	cO = 0
	ad = cO
	ae = bj
	z = cO
	af = d4
	ag = i
	ah = 440
	A = cO
	ai = l
	aj = r
	goto g
bR:
	bk = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	d4 = 0
	if bk == d4 {
		goto aG
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hG)+112))
	if d5 == 0 {
		goto aG
	}
	b9 = -1
	X = bk
	bl = d5
	goto aw
q:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	fb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	fd = 0
	cA = m.Env.PyList_New(m, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	aI = 444
	if cA == fd {
		aL = H
		aM = w
		aN = br
		aO = aI
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = m.G12
	if fe == iS {
		goto bZ
	}
	iT = m.G29
	if fe != iT {
		goto b0
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	ff = 0
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fg {
		cB = h
		cC = ff
		bt = ff
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fg + 1
	fh = 0
	cB = h
	cC = fh
	bt = fh
aI:
	I = cB
	Y = cC
	aJ = cA
	s = 0
b1:
	if bt != 0 {
		goto b2
	}
	iV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iW = m.G12
	fj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if iV != iW {
		goto b3
	}
	if fj <= Y {
		goto r
	}
	iX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(iX+Y<<2)))
	fk = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fk < 1073741824 {
		cF = cD
		fm = fk
		goto aJ
	}
	bu = cD
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	j = bu
	fv = Y + 1
b4:
	if s == 0 {
		goto S
	}
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fy {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fy + 1
b5:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fz
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	x = m.Env.PyObject_VectorcallMethod(m, i4, b+72, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	aq = 0
	if x == aq {
		J = j
		K = aq
		goto i
	}
	i5 = m.G23
	if x == i5 {
		goto aM
	}
	i6 = m.G24
	if x == i6 {
		goto aM
	}
	i7 = m.G5
	if x != i7 {
		goto b6
	}
aM:
	i8 = m.G23
	fD = base.B2i32(x == i8)
b7:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto aN
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	if fD != 0 {
		goto b8
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fG)+56))
	if cK == 0 {
		goto aO
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if i9 == 0 {
		goto aO
	}
	fH = m.G5
	aK = m.Env.PySlice_New(m, w, fH, fH)
	a = m.M
	if aK == 0 {
		J = j
		K = aq
		goto i
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fI = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aP:
	if fI != 0 {
		Q = fI
		goto T
	}
	J = j
	K = aq
i:
	cN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		bv = cN
		bw = K
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		bv = cN
		bw = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bv = cN
	bw = K
U:
	ad = H
	ae = w
	z = 0
	af = bv
	ag = i
	ah = aI
	A = bw
	ai = l
	aj = r
	goto g
aQ:
	H = e8
	w = fa
	ap = e9
	goto q
aR:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	e8 = e4
	e9 = e5
	fa = e7
	goto aQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < e2 {
		H = d
		w = f
		ap = n
		goto q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = e3
	if e3 != 0 {
		H = d
		w = f
		ap = n
		goto q
	}
	e4 = d
	e5 = n
	e6 = cz
	e7 = f
	goto aR
V:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ed = *(*int32)(unsafe.Add(a, uint32(cf)))
	if ed <= 1073741823 {
		goto ca
	}
	e8 = v
	e9 = f
	fa = D
	goto aQ
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto V
bS:
	ea = m.T0[bl].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if ea != 0 {
		d = ea
		cg = O
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == ce {
		goto V
	}
	hK = m.G30
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = Fn9571(m, eb, hL)
	a = m.M
	if hM != 0 {
		goto cb
	}
	ec = 0
	ad = v
	ae = D
	z = ec
	af = ce
	ag = i
	ah = 440
	A = ec
	ai = l
	aj = r
	goto g
az:
	*(*int32)(unsafe.Add(a, uint32(cc))) = d9 + 1
	cd = cc
	goto aA
bT:
	if d6 <= O {
		goto ay
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X+16+O<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < d8 {
		cd = cb
		goto aA
	}
	cc = cb
	d9 = d8
	goto az
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
ca:
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ee
	if ee != 0 {
		H = v
		w = D
		ap = f
		goto q
	}
	e4 = v
	e5 = f
	e6 = cf
	e7 = D
	goto aR
k:
	if an != 0 {
		n = an
		goto aC
	}
	Z = 0
	aa = f
	ab = 440
	goto h
cc:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if em != 0 {
		goto cd
	}
	ep = eo
ce:
	hX = m.Env.PyLong_FromLong(m, ep+1)
	a = m.M
	an = hX
	goto k
bW:
	hU = m.G22
	if ek != hU {
		goto cf
	}
	jD = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hV = m.Env.PyFloat_FromDouble(m, base.F64_add(jD, float64(1)))
	a = m.M
	an = hV
	goto k
bX:
	em = ch & 2
	en = int32(uint32(ch) >> 3)
	if en == 1 {
		goto cc
	}
	if en != 2 {
		goto cg
	}
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	jC = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	gH = jB<<30 | jC
	if em != 0 {
		goto ch
	}
	gI = gH
ci:
	hP = m.Env.PyLong_FromLongLong(m, gI+1)
	a = m.M
	an = hP
	goto k
cg:
	hQ = m.G25
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+48))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	an = hT
	goto k
ch:
	gI = 0 - gH
	goto ci
cf:
	hW = m.Env.PyNumber_Add(m, f, am)
	a = m.M
	an = hW
	goto k
cd:
	ep = 0 - eo
	goto ce
aE:
	if et == 0 {
		goto cj
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if hZ != 0 {
		h0 = Fn9635(m, r, f)
		a = m.M
		c = h0
		goto aF
	}
cj:
	h1 = Fn9636(m, r, f)
	a = m.M
	c = h1
	goto aF
bY:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = m.G22
	if aG != h2 {
		goto ck
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h3 = m.G22
	if ew != h3 {
		goto cl
	}
	jE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(jE, jF) != 0 {
		goto b
	}
	e = 1
a:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aS
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if e != 0 {
		goto cm
	}
	iR = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[58])))
	if d == eZ {
		aC = d
		aD = n
		aE = cg
		aF = f
		v = aC
		f = aD
		O = aE
		D = aF
		goto ax
	}
	e0 = 0
	e1 = m.Env.PyUnicode_Contains(m, eZ, d)
	a = m.M
	if e1 < e0 {
		Z = e0
		aa = n
		ab = ao
		goto h
	}
	if e1 != 0 {
		aC = d
		aD = n
		aE = cg
		aF = f
		v = aC
		f = aD
		O = aE
		D = aF
		goto ax
	}
cm:
	goto b9
cn:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(iP-iQ != 0)
	goto a
d:
	if P < 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	e = P
	goto a
W:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	P = cy
	goto d
j:
	G = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if G == 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	iK = m.G23
	if G == iK {
		goto aT
	}
	iL = m.G24
	if G == iL {
		goto aT
	}
	iM = m.G5
	if G != iM {
		goto co
	}
aT:
	iN = m.G23
	bq = base.B2i32(G == iN)
cp:
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		P = bq
		goto d
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		P = bq
		goto d
	}
	cx = G
	cy = bq
	goto W
cq:
	iI = m.G10
	if eS != iI {
		goto j
	}
	iJ = Fn9690(m, d, c)
	a = m.M
	e = iJ
	goto a
b:
	e = 0
	goto a
ck:
	ib = m.G25
	if aG != ib {
		goto cr
	}
	if d == c {
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = m.G25
	if eB != ic {
		goto cs
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bn != cl {
		goto ct
	}
	aH = int32(uint32(bn) >> 3)
cu:
	if aH != 0 {
		goto cv
	}
	e = 0
	goto a
cl:
	h4 = m.G25
	if ew != h4 {
		goto j
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ci) {
		goto cw
	}
	ex = 1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(a4, base.F64_convert_i32_s(h5*(ex-ci&3))) != 0 {
		goto b
	}
	e = ex
	goto a
cw:
	cj = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a4)<<1) {
		e = cj
		goto a
	}
	ey = ci & 3
	if base.F64_ge(a4, float64(0)) == 0 {
		goto cx
	}
	ck = 1
	if uint32(ck) < uint32(ey) {
		e = ck
		goto a
	}
	if base.F64_lt(a4, float64(1.073741824e+09)) != 0 {
		e = ck
		goto a
	}
cy:
	E = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if E == 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	h6 = m.G23
	if E == h6 {
		goto aU
	}
	h7 = m.G24
	if E == h7 {
		goto aU
	}
	h8 = m.G5
	if E != h8 {
		goto cz
	}
aU:
	h9 = m.G23
	bm = base.B2i32(E == h9)
cA:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		P = bm
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA == 0 {
		cx = E
		cy = bm
		goto W
	}
	P = bm
	goto d
cx:
	if ey == 0 {
		e = cj
		goto a
	}
	if base.F64_gt(a4, float64(-1.073741824e+09)) != 0 {
		e = cj
		goto a
	}
	goto cy
cz:
	ia = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bm = ia
	goto cA
cr:
	in = m.G11
	if aG != in {
		goto cB
	}
	if d == c {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G11
	if io != ip {
		goto j
	}
	iq = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(iq == 0)
	goto a
cs:
	ig = m.G22
	if eB != ig {
		goto j
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cp) {
		goto cC
	}
	eL = 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(a5, base.F64_convert_i32_s(ih*(eL-cp&3))) != 0 {
		goto b
	}
	e = eL
	goto a
ct:
	eC = 3
	eD = bn & eC
	if eD != cl&eC {
		e = 1
		goto a
	}
	eE = 1
	eF = 3
	eG = int32(uint32(bn) >> (uint(eF) % 32))
	if base.B2i32(eG-int32(uint32(cl)>>(uint(eF)%32)) != 0)&base.B2i32(eD != eE) != 0 {
		e = eE
		goto a
	}
	aH = eG
	goto cu
cv:
	if aH == 1 {
		goto cn
	}
	eH = aH << 2
	eI = 8
	cm = aH
	cn = d + eH + eI
	co = c + eH + eI
cD:
	id = *(*int32)(unsafe.Add(a, uint32(cn)))
	ie = *(*int32)(unsafe.Add(a, uint32(co)))
	eJ = id - ie
	if uint32(cm) < 2 {
		goto cE
	}
	eK = -4
	if eJ == 0 {
		cm = cm + -1
		cn = cn + eK
		co = co + eK
		goto cD
	}
cE:
	e = base.B2i32(eJ != 0)
	goto a
cC:
	cq = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a5)<<1) {
		e = cq
		goto a
	}
	eM = cp & 3
	if base.F64_ge(a5, float64(0)) == 0 {
		goto cF
	}
	cr = 1
	if uint32(cr) < uint32(eM) {
		e = cr
		goto a
	}
	if base.F64_lt(a5, float64(1.073741824e+09)) != 0 {
		e = cr
		goto a
	}
cG:
	F = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if F == 0 {
		Z = c
		aa = n
		ab = ao
		goto h
	}
	ii = m.G23
	if F == ii {
		goto aV
	}
	ij = m.G24
	if F == ij {
		goto aV
	}
	ik = m.G5
	if F != ik {
		goto cH
	}
aV:
	il = m.G23
	bo = base.B2i32(F == il)
cI:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		P = bo
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO == 0 {
		cx = F
		cy = bo
		goto W
	}
	P = bo
	goto d
cF:
	if eM == 0 {
		e = cq
		goto a
	}
	if base.F64_gt(a5, float64(-1.073741824e+09)) != 0 {
		e = cq
		goto a
	}
	goto cG
cH:
	im = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bo = im
	goto cI
cB:
	ir = m.G10
	if aG != ir {
		goto cJ
	}
	if d == c {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = m.G10
	if eP != is {
		goto cK
	}
	cs = 1
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	it = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ct != it {
		e = cs
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if iu != iv {
		e = cs
		goto a
	}
	if ct == 1 {
		goto b
	}
	eQ = 16
	iw = m.Env.Memcmp(m, d+eQ, c+eQ, ct)
	a = m.M
	if iw == 0 {
		goto b
	}
	e = cs
	goto a
cJ:
	iC = m.G26
	if aG != iC {
		goto j
	}
	if d == c {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = m.G26
	if eS != iD {
		goto cq
	}
	cw = 1
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bp != iE {
		e = cw
		goto a
	}
	if bp == 0 {
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if iF != iG {
		e = cw
		goto a
	}
	if bp == 1 {
		goto b
	}
	iH = m.Env.Memcmp(m, eT, eU, bp)
	a = m.M
	if iH != 0 {
		e = cw
		goto a
	}
	goto b
cK:
	ix = m.G26
	if eP != ix {
		goto j
	}
	cu = 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cv != iy {
		e = cu
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if iz != iA {
		e = cu
		goto a
	}
	if cv == 1 {
		goto b
	}
	iB = m.Env.Memcmp(m, d+16, eR, cv)
	a = m.M
	if iB == 0 {
		goto b
	}
	e = cu
	goto a
co:
	iO = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bq = iO
	goto cp
b0:
	bs = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	if bs == 0 {
		aL = H
		aM = w
		aN = br
		aO = aI
		goto p
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(iU)+112))
	if fi == 0 {
		aL = H
		aM = w
		aN = br
		aO = aI
		goto p
	}
	cB = bs
	cC = -1
	bt = fi
	goto aI
cL:
	ji = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ji
	jj = m.G1
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, jj+60018, b)
	a = m.M
	J = j
	K = aq
	goto i
cM:
	fu = 0
	if s != 0 {
		J = s
		K = fu
		goto i
	}
	bv = 0
	bw = fu
	goto U
r:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto aW
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aW:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if s == cH {
		goto X
	}
	fq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fq {
		goto X
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fr
	if fr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[46])))
	cI = m.Env.PyUnicode_Join(m, i2, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	if cI == 0 {
		aL = H
		aM = w
		aN = cH
		aO = aI
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fs {
		goto aX
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ft
	if ft != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	aW = H
	aX = cI
	aY = w
	aZ = cJ
	a0 = i
	a1 = l
	a2 = r
	goto a4
b2:
	cG = m.T0[bt].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	if cG != 0 {
		j = cG
		fv = Y
		goto b4
	}
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto r
	}
	iY = m.G30
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = Fn9571(m, fn, iZ)
	a = m.M
	if i0 == 0 {
		goto cM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
aJ:
	*(*int32)(unsafe.Add(a, uint32(cF))) = fm + 1
	bu = cF
	goto aK
b3:
	if fj <= Y {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(I+Y<<2+16)))
	fl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fl {
		bu = cE
		goto aK
	}
	cF = cE
	fm = fl
	goto aJ
b6:
	fC = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto b7
	}
	J = j
	K = x
	goto i
aO:
	goto cL
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	je = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if je <= cM {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = cM + 1
	jf = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(jf+cM<<2))) = Q
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = jh
	Y = fv
	aJ = ar
	s = j
	goto b1
b8:
	jb = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[52])))
	fL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fL {
		Q = cL
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fL + 1
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[52])))
	Q = jd
	goto T
cN:
	jg = m.Env.PyList_Append(m, ar, Q)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		goto aY
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fN
	if fN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aY:
	if jg != 0 {
		J = j
		K = aq
		goto i
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cQ = g
	goto ar
bi:
	fT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fT < 0 {
		goto cP
	}
	fU = fT
	goto bj
bl:
	fZ = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= fZ {
		f0 = fZ
		goto bm
	}
	cS = y
	goto M
bn:
	jz = m.Env.PyList_Append(m, i, g)
	a = m.M
	if jz == 0 {
		u = aP
		o = g
		goto n
	}
	goto aq
	goto aq
}
func Fn11597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, fU, b, bt, a4, a5, bu, a6, bv, a7, bw, fV, fW, bx, fX, by int32
	var fY, bz, aA, fZ, a8, f0, aB, bA, a9, ba, bB, bb, bC, f1, bD, f2 int32
	var bE, aa, f3, bF, bG, f4, f5, f6, h, f7, f8, f9, c, f, bH, ga int32
	var bI, bJ, bK, gb, bL, gc, bM, gd, ge, k, gf, gg, gh, gi, bN, bO int32
	var bP, bQ, bR, bc, gj, gk, bS, gl, gm, ab, aC, bT, bU, bV, bW, gn int32
	var bX, gp, bY, gq, gr, l, gs, gt, gu, gv, bZ, b0, b1, b2, b3, bd int32
	var gw, gx, b4, gy, gz, ac, aD, b5, b6, be, b7, b8, b9, ca, gA, cb int32
	var gB, gC, cc, cd, ce, cf, cg, gD, ch, gE, gF, ci, aE, cj, gG, bf int32
	var gH, ad, ck, cl, gI, gJ, gK, cm, v, gL, cn, gM, co, gN, gO, cp int32
	var cq, cr, cs, gP, ct, gQ, cu, gR, gS, w, cv, gT, bg, gU, ae, cw int32
	var cx, gV, gW, gX, cy, B, cz, cA, cB, cC, cD, cE, gY, cF, gZ, cG int32
	var g0, g1, x, cH, g2, bh, g3, af, cI, cJ, g4, g5, g6, cK, C, D int32
	var cL, cM, cN, cO, g7, cP, g8, cQ, g9, ha, cR, cS, cT, cU, hb, cV int32
	var hc, cW, hd, he, n, aF, hf, hg, hh, hi, cX, cY, cZ, c0, c1, hj int32
	var c2, hk, c3, hl, hm, y, c4, hn, bi, ho, ag, c5, c6, hp, hq, hr int32
	var c7, E, F, c8, c9, da, db, dc, hs, dd, ht, de, hu, hv, df, dg int32
	var dh, di, hw, dj, hx, dk, hy, hz, o, hA, hB, hC, hD, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, hE, du, hF, hG, dv, hH, dw, dx, dy, hI int32
	var dz, hJ, dA, hK, hL, p, dB, hM, hN, aG, hO, hP, hQ, hR, hS, hT int32
	var t, dC, dD, dE, dF, dG, dH, hU, bj, hV, ah, dI, dJ, hW, hX, hY int32
	var dK, G, u, dL, dM, dN, dO, ai, g, hZ, dP, h0, dQ, h1, h2, q int32
	var dR, h3, h4, h5, h6, dS, dT, dU, dV, dW, h7, h8, h9, ia, dX, dY int32
	var bk, ib, ic, z, id, ie, bl, bm, dZ, d0, d1, d2, bn, aj, d3, d4 int32
	var ig, ih, ak, d5, d6, bo, d7, d8, d9, ii, ea, ij, eb, ik, il, r int32
	var im, in, io, ip, ec, ed, ee, ef, eg, iq, eh, ir, ei, is, it, i int32
	var ej, iu, ek, iv, el, iw, ix, R, iy, iz, aH, em, en, eo, ep, eq int32
	var er, es, et, iA, eu, iB, ev, iC, iD, s, ew, ex, ey, iE, iF, H int32
	var ez, bp, eA, eB, eC, iG, eD, iH, eE, iI, iJ, eF, eG, eH, eI, eJ int32
	var iK, iL, aI, eK, eL, eM, eN, iM, eO, iN, eP, iO, iP, iQ, iR, eQ int32
	var iS, eR, iT, eS, iU, iV, j, eT, eU, iW, iX, al, eV, eW, iY, iZ int32
	var aJ, eX, eY, eZ, e0, e1, e2, e3, e4, i0, e5, i1, e6, i2, i3, i4 int32
	var i5, e7, e8, i6, i7, A, i8, i9, bq, br, e9, fa, fb, fc, fd, am int32
	var fe, bs, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, aK, aL, aM, fu, an, ao, ap, aq, ar, aN, aO, aP, aQ, aR, aS int32
	var fv, fw, I, J, K, L, N, as, at, au, av, aw, fx, fy, S, T int32
	var U, V, W, X, Y, Z, fz, fA, O, P, Q, fB, fC, aT, aU, aV int32
	var d, e, fD, ax, ay, fE, fF, aW, fG, fH, aX, fI, fJ, aY, fK, fL int32
	var fM, aZ, ja, jb, jc, a0, fN, fO, a1, fP, fQ, a2, fR, fS, fT, az int32
	var jd, je int64
	var jf, jg float64
	_, _, _ = f3, f6, jc
	a3 = 0
	fU = m.G0
	b = fU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bt = m.G1
	jd = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = je
	if l3 == a3 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto p
	}
	if a4 == 0 {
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
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 49263
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21592
	f3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aI
	}
	bF = aa + 4913
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto aK
	}
	bG = 3
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aa+102398, b)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a1 == 0 {
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fP {
		goto q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fQ
	if fQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2 == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	fT = m.G1
	Fn11252(m, fT+49247, 1829, fT+2891)
	a = m.M
	az = 0
h:
	m.G0 = b + 96
	return az
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fO
	if fO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 49263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 21592
	ja = m.G15
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, aZ+102398, b+32)
	a = m.M
	goto p
c:
	f7 = m.G5
	f8 = m.G24
	f9 = m.G23
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bH = base.B2i32(h == f9) | (base.B2i32(h == f8) | base.B2i32(h == f7))
	if bH != 1 {
		goto aM
	}
	ga = m.G23
	bK = base.B2i32(h == ga)
aN:
	if bK == 0 {
		goto D
	}
	gb = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[75])))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if bM == 0 {
		goto aO
	}
	gd = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, f, bL)
	a = m.M
	k = gd
aP:
	if k != 0 {
		goto aQ
	}
	d = 0
	e = 1830
a:
	fD = m.G1
	Fn11252(m, fD+49247, e, fD+2891)
	a = m.M
	ax = 0
	ay = d
aR:
	if ay == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fE {
		goto s
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF
	if fF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aX == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aY == 0 {
		az = ax
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fK {
		az = ax
		goto h
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fL
	if fL != 0 {
		az = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	az = ax
	goto h
y:
	switch l2 + -2 {
	case 0:
		a9 = a3
		goto E
	case 1:
		goto aS
	default:
		goto aH
	}
z:
	fV = m.G1
	fW = Fn11405(m, l3, l1+l2<<2, b+80, b+64, l2, a4, fV+49263)
	a = m.M
	if fW < 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx != 0 {
		aA = bx
		goto aT
	}
	fX = m.G24
	by = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < by {
		goto aU
	}
	fY = m.G24
	*(*int32)(unsafe.Add(a, uint32(fY))) = by + 1
aU:
	bz = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	aA = bz
aT:
	if 1 < uint32(l2) {
		h = aA
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fZ == 0 {
		fM = l2
		goto C
	}
	a8 = l2 + 1
	if a8 == 2 {
		h = aA
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b+64+a8<<2)))
	if f0 == 0 {
		fM = a8
		goto C
	}
	h = aA
	goto c
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	goto z
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bv {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bv + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	goto A
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	goto B
E:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bB + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bC + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	if a9 != 0 {
		h = a9
		goto c
	}
	f1 = m.G24
	bD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < bD {
		goto a0
	}
	f2 = m.G24
	*(*int32)(unsafe.Add(a, uint32(f2))) = bD + 1
a0:
	bE = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	h = bE
	goto c
aS:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a9 = aB
	goto E
aI:
	bF = aa + 5666
	goto aJ
aK:
	bG = 2
	goto aL
aM:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aN
	}
	d = bI
	e = 1830
	goto a
i:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aT
	e = aU
	goto a
j:
	if Q == 0 {
		d = O
		e = P
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fB {
		d = O
		e = P
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fC
	if fC != 0 {
		d = O
		e = P
		goto a
	}
	aT = O
	aU = P
	aV = Q
	goto i
k:
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fz {
		O = W
		P = X
		Q = Y
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fA
	if fA != 0 {
		O = W
		P = X
		Q = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	O = W
	P = X
	Q = Y
	goto j
d:
	if V == 0 {
		O = S
		P = T
		Q = U
		goto j
	}
	W = S
	X = T
	Y = U
	Z = V
	goto k
v:
	fx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fx {
		S = as
		T = at
		U = av
		V = aw
		goto d
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fy
	if fy != 0 {
		S = as
		T = at
		U = av
		V = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	S = as
	T = at
	U = av
	V = aw
	goto d
b:
	if K == 0 {
		S = I
		T = J
		U = L
		V = N
		goto d
	}
	as = I
	at = J
	au = K
	av = L
	aw = N
	goto v
F:
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fv {
		I = aO
		J = aP
		K = aQ
		L = aR
		N = aS
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fw
	if fw != 0 {
		I = aO
		J = aP
		K = aQ
		L = aR
		N = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	I = aO
	J = aP
	K = aQ
	L = aR
	N = aS
	goto b
e:
	aN = an
	aO = ao
	aP = ap
	aQ = 0
	aR = aq
	aS = ar
	goto F
l:
	fu = 0
	an = aK
	ao = aL
	ap = aM
	aq = fu
	ar = fu
	goto e
D:
	gn = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[61])))
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if bY == 0 {
		goto a2
	}
	gq = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	l = gq
a3:
	if l != 0 {
		goto a4
	}
	d = 0
	e = 1835
	goto a
aO:
	ge = m.Env.PyObject_GetAttr(m, f, bL)
	a = m.M
	k = ge
	goto aP
aQ:
	gf = m.G23
	if k == gf {
		goto G
	}
	gg = m.G24
	if k == gg {
		goto G
	}
	gh = m.G5
	if k != gh {
		goto a5
	}
G:
	gi = m.G23
	bP = base.B2i32(k == gi)
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if bP != 0 {
		goto D
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gk
	bS = 1831
	gl = m.G35
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	ab = Fn11261(m, gm, b+84, -2147483647)
	a = m.M
	if ab == bc {
		d = bc
		e = bS
		goto a
	}
	aC = 0
	Fn11302(m, ab, aC, aC, aC)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		d = aC
		e = bS
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	bV = 0
	bW = 1831
	if bU != 0 {
		d = bV
		e = bW
		goto a
	}
	aT = bV
	aU = bW
	aV = ab
	goto i
a5:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bN <= bO {
		bP = bO
		goto a6
	}
	aK = k
	aL = bN
	aM = 1830
	goto l
a2:
	gr = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	l = gr
	goto a3
a4:
	gs = m.G23
	if l == gs {
		goto I
	}
	gt = m.G24
	if l == gt {
		goto I
	}
	gu = m.G5
	if l != gu {
		goto a7
	}
I:
	gv = m.G23
	b1 = base.B2i32(l == gv)
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if b1 == 0 {
		goto a9
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx
	b4 = 1836
	gy = m.G35
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	ac = Fn11261(m, gz, b+84, -2147483647)
	a = m.M
	if ac == bd {
		d = bd
		e = b4
		goto a
	}
	aD = 0
	Fn11302(m, ac, aD, aD, aD)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b5 {
		d = aD
		e = b4
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b6
	be = 0
	b7 = 1836
	if b6 == be {
		aT = be
		aU = b7
		aV = ac
		goto i
	}
	d = be
	e = b7
	goto a
a7:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a8
	}
	aK = l
	aL = bZ
	aM = 1835
	goto l
a9:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62])))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[63])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cb == 0 {
		goto ba
	}
	gB = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, b9)
	a = m.M
	cc = gB
bb:
	cd = 0
	if cd <= cc {
		goto bc
	}
	d = cd
	e = 1841
	goto a
ba:
	gC = m.Env.PyObject_SetAttr(m, c, ca, b9)
	a = m.M
	cc = gC
	goto bb
bc:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[62])))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if ch == 0 {
		goto bd
	}
	gE = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, cf)
	a = m.M
	ci = gE
be:
	aE = 0
	if aE <= ci {
		goto bf
	}
	d = aE
	e = 1842
	goto a
bd:
	gF = m.Env.PyObject_SetAttr(m, c, cg, cf)
	a = m.M
	ci = gF
	goto be
bf:
	cj = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[65])))
	bf = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[66])))
	gH = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bf, gH)
	a = m.M
	if ad == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ck {
		v = ad
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck + 1
	v = ad
K:
	gL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[67])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if co == 0 {
		goto bh
	}
	gN = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, c, cn, v)
	a = m.M
	cp = gN
bi:
	cq = 0
	if cq <= cp {
		goto bj
	}
	aK = v
	aL = cq
	aM = 1844
	goto l
bg:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto L
	}
	gI = m.G17
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, cl, gJ)
	a = m.M
	if gK != 0 {
		goto bk
	}
	d = aE
	e = 1844
	goto a
L:
	cm = Fn11271(m, bf)
	a = m.M
	if cm != 0 {
		v = cm
		goto K
	}
	d = aE
	e = 1844
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
bh:
	gO = m.Env.PyObject_SetAttr(m, c, cn, v)
	a = m.M
	cp = gO
	goto bi
bj:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	gP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[68])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if cu == 0 {
		goto bl
	}
	gR = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	w = gR
bm:
	if w != 0 {
		goto bn
	}
	d = 0
	e = 1845
	goto a
bl:
	gS = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	w = gS
	goto bm
bn:
	cv = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[65])))
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[69])))
	gU = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bg, gU)
	a = m.M
	if ae == 0 {
		goto bo
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		B = ae
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw + 1
	B = ae
N:
	cz = 0
	cA = Fn11426(m, w, B)
	a = m.M
	if cz <= cA {
		goto bp
	}
	fp = w
	fq = cz
	fr = 1845
	fs = B
bq:
	ft = 0
	aN = fp
	aO = fq
	aP = fr
	aQ = fs
	aR = ft
	aS = ft
	goto F
O:
	aK = w
	aL = 0
	aM = 1845
	goto l
bo:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto br
	}
	gV = m.G17
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, cx, gW)
	a = m.M
	if gX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cy = Fn11271(m, bg)
	a = m.M
	if cy == 0 {
		goto O
	}
	B = cy
	goto N
bp:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto Q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if cA == 0 {
		goto m
	}
	gY = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[67])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if cG == 0 {
		goto bs
	}
	g0 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	x = g0
bt:
	if x != 0 {
		goto bu
	}
	d = 0
	e = 1847
	goto a
R:
	fo = 0
	as = fo
	at = fl
	au = fm
	av = fo
	aw = fn
	goto v
S:
	fl = 1847
	fm = x
	fn = 0
	goto R
m:
	hb = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[70])))
	hc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cW == 0 {
		goto bv
	}
	hd = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, f, cV)
	a = m.M
	n = hd
bw:
	aF = 0
	if n != 0 {
		goto bx
	}
	d = aF
	e = 1848
	goto a
bs:
	g1 = m.Env.PyObject_GetAttr(m, c, cF)
	a = m.M
	x = g1
	goto bt
bu:
	cH = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[65])))
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[78])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, g2, bh, g3)
	a = m.M
	if af == 0 {
		goto by
	}
	cI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cI {
		C = af
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cI + 1
	C = af
T:
	D = Fn11494(m, x, C, 1)
	a = m.M
	if D != 0 {
		goto bz
	}
	fp = C
	fq = 0
	fr = 1847
	fs = x
	goto bq
by:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bA
	}
	g4 = m.G17
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, cJ, g5)
	a = m.M
	if g6 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cK = Fn11271(m, bh)
	a = m.M
	if cK == 0 {
		goto S
	}
	C = cK
	goto T
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto V
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	g7 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[67])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(g8)+76))
	if cQ == 0 {
		goto bB
	}
	g9 = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, c, cP, D)
	a = m.M
	cR = g9
bC:
	cS = 0
	if cS <= cR {
		goto bD
	}
	W = cS
	X = 1847
	Y = 0
	Z = D
	goto k
bB:
	ha = m.Env.PyObject_SetAttr(m, c, cP, D)
	a = m.M
	cR = ha
	goto bC
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto m
bv:
	he = m.Env.PyObject_GetAttr(m, f, cV)
	a = m.M
	n = he
	goto bw
bx:
	hf = m.G23
	if n == hf {
		goto W
	}
	hg = m.G24
	if n == hg {
		goto W
	}
	hh = m.G5
	if n != hh {
		goto bE
	}
W:
	hi = m.G23
	cZ = base.B2i32(n == hi)
bF:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	if cZ != 0 {
		goto n
	}
	hj = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[67])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if c3 == 0 {
		goto bG
	}
	hl = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	y = hl
bH:
	if y != 0 {
		goto bI
	}
	d = aF
	e = 1849
	goto a
bE:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bF
	}
	S = 0
	T = 1848
	U = cX
	V = n
	goto d
Y:
	fk = 0
	W = fk
	X = fi
	Y = fk
	Z = fj
	goto k
Z:
	fi = 1849
	fj = y
	goto Y
n:
	hw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[71])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dk == 0 {
		goto bJ
	}
	hy = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	o = hy
bK:
	if o != 0 {
		goto bL
	}
	d = aF
	e = 1851
	goto a
bG:
	hm = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	y = hm
	goto bH
bI:
	c4 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[65])))
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[79])))
	ho = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bi, ho)
	a = m.M
	if ag == 0 {
		goto bM
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		E = ag
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5 + 1
	E = ag
aa:
	F = Fn11494(m, y, E, 1)
	a = m.M
	if F != 0 {
		goto bN
	}
	c8 = 0
	an = E
	ao = c8
	ap = 1849
	aq = c8
	ar = y
	goto e
bM:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bO
	}
	hp = m.G17
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, c6, hq)
	a = m.M
	if hr == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c7 = Fn11271(m, bi)
	a = m.M
	if c7 == 0 {
		goto Z
	}
	E = c7
	goto aa
bN:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	hs = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[67])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ht)+76))
	if de == 0 {
		goto bP
	}
	hu = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, c, dd, F)
	a = m.M
	df = hu
bQ:
	dg = 0
	if dg <= df {
		goto bR
	}
	fl = 1849
	fm = F
	fn = dg
	goto R
bP:
	hv = m.Env.PyObject_SetAttr(m, c, dd, F)
	a = m.M
	df = hv
	goto bQ
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto n
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto n
bJ:
	hz = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	o = hz
	goto bK
bL:
	hA = m.G23
	if o == hA {
		goto ad
	}
	hB = m.G24
	if o == hB {
		goto ad
	}
	hC = m.G5
	if o != hC {
		goto bS
	}
ad:
	hD = m.G23
	do = base.B2i32(o == hD)
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto ae
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	if do != 0 {
		goto af
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[80])))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[71])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if du == 0 {
		goto bU
	}
	hF = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, ds)
	a = m.M
	dv = hF
bV:
	if 0 <= dv {
		goto af
	}
	d = 0
	e = 1852
	goto a
bS:
	dl = 0
	dm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dl <= dm {
		do = dm
		goto bT
	}
	dn = 0
	I = dn
	J = 1851
	K = o
	L = dl
	N = dn
	goto b
af:
	if bH == 0 {
		goto bW
	}
	hH = m.G23
	dx = base.B2i32(h == hH)
bX:
	if dx == 0 {
		goto bY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if dy <= 1073741823 {
		goto bZ
	}
	g = h
f:
	hZ = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[75])))
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dQ == 0 {
		goto b0
	}
	h1 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, f, dP)
	a = m.M
	q = h1
b1:
	dR = 1856
	if q == 0 {
		d = g
		e = dR
		goto a
	}
	h3 = m.G23
	if q == h3 {
		goto ag
	}
	h4 = m.G24
	if q == h4 {
		goto ag
	}
	h5 = m.G5
	if q != h5 {
		goto b2
	}
ag:
	h6 = m.G23
	dU = base.B2i32(q == h6)
b3:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	if dU != 0 {
		goto ai
	}
	h7 = m.G23
	if g == h7 {
		goto aj
	}
	h8 = m.G24
	if g == h8 {
		goto aj
	}
	h9 = m.G5
	if g != h9 {
		goto b4
	}
aj:
	ia = m.G23
	dY = base.B2i32(g == ia)
b5:
	if dY == 0 {
		goto ai
	}
	bk = 1857
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[81])))
	z = Fn11250(m, ic)
	a = m.M
	if z == 0 {
		d = g
		e = bk
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ie = m.G28
	if id == ie {
		goto b6
	}
	bn = 0
	aj = z
	d3 = b + 84
	d4 = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ih
	ak = Fn11261(m, aj, d3, d4)
	a = m.M
	Fn11230(m, bn)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d5 {
		goto ak
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d6
	if d6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	if ak == 0 {
		d = g
		e = bk
		goto a
	}
	bo = 0
	Fn11302(m, ak, bo, bo, bo)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		d = g
		e = bk
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	d9 = 1857
	if d8 == 0 {
		aT = g
		aU = d9
		aV = ak
		goto i
	}
	d = g
	e = d9
	goto a
bU:
	hG = m.Env.PyObject_SetAttr(m, c, dt, ds)
	a = m.M
	dv = hG
	goto bV
bW:
	dw = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto bX
	}
	d = 0
	e = 1855
	goto a
al:
	fi = 1855
	fj = t
	goto Y
bY:
	hI = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[72])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dA == 0 {
		goto b8
	}
	hK = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	p = hK
b9:
	if p != 0 {
		goto ca
	}
	d = aF
	e = 1855
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(h))) = dy + 1
	g = h
	goto f
b8:
	hL = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	p = hL
	goto b9
ca:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hM = m.G22
	hN = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[73])))
	if dB != hM {
		goto cb
	}
	hO = m.G5
	if aG == hO {
		goto cc
	}
	jf = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	jg = *(*float64)(unsafe.Add(a, uint32(p)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_mul(jf, jg))
	a = m.M
	t = hP
w:
	dC = 1855
	dD = 0
	if t != 0 {
		goto cd
	}
	dE = 0
	an = p
	ao = dE
	ap = dC
	aq = dD
	ar = dE
	goto e
cb:
	hR = m.G25
	if dB != hR {
		goto ce
	}
	hS = Fn11599(m, p, aG)
	a = m.M
	t = hS
	goto w
cc:
	hQ = Fn11598(m, p)
	a = m.M
	t = hQ
	goto w
ce:
	hT = m.Env.PyNumber_Multiply(m, p, aG)
	a = m.M
	t = hT
	goto w
cd:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dH = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[65])))
	bj = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[74])))
	hV = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bj, hV)
	a = m.M
	if ah == 0 {
		goto cf
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dI {
		G = ah
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI + 1
	G = ah
an:
	u = Fn11496(m, t, G)
	a = m.M
	if u != 0 {
		goto cg
	}
	an = G
	ao = 0
	ap = dC
	aq = dD
	ar = t
	goto e
cf:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ch
	}
	hW = m.G17
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dJ, hX)
	a = m.M
	if hY == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dK = Fn11271(m, bj)
	a = m.M
	if dK == 0 {
		goto al
	}
	G = dK
	goto an
cg:
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dN {
		goto ap
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dO
	if dO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		g = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	if ai == 1073741823 {
		g = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		g = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = u
	goto f
b0:
	h2 = m.Env.PyObject_GetAttr(m, f, dP)
	a = m.M
	q = h2
	goto b1
b2:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dS <= dT {
		dU = dT
		goto b3
	}
	I = g
	J = 1856
	K = q
	L = dS
	N = 0
	goto b
ai:
	ii = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[70])))
	ij = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eb == 0 {
		goto ci
	}
	ik = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, f, ea)
	a = m.M
	r = ik
cj:
	if r != 0 {
		goto ck
	}
	d = g
	e = 1859
	goto a
b4:
	dX = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dX < 0 {
		d = g
		e = dR
		goto a
	}
	dY = dX
	goto b5
b6:
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
cl:
	d0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d0 + 1
cm:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	bn = bm
	aj = bl
	d3 = b + 80
	d4 = 2
	goto b7
ci:
	il = m.Env.PyObject_GetAttr(m, f, ea)
	a = m.M
	r = il
	goto cj
ck:
	im = m.G23
	if r == im {
		goto ar
	}
	in = m.G24
	if r == in {
		goto ar
	}
	io = m.G5
	if r != io {
		goto cn
	}
ar:
	ip = m.G23
	ee = base.B2i32(r == ip)
co:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto as
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	if ee == 0 {
		goto o
	}
	iq = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[83])))
	ir = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if ei == 0 {
		goto cp
	}
	is = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, f, eh)
	a = m.M
	i = is
cq:
	if i != 0 {
		goto cr
	}
	d = g
	e = 1860
	goto a
cn:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ec <= ed {
		ee = ed
		goto co
	}
	I = g
	J = 1859
	K = r
	L = ec
	N = 0
	goto b
o:
	iA = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[83])))
	iB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if ev == 0 {
		goto cs
	}
	iC = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, f, eu)
	a = m.M
	s = iC
ct:
	ew = 1861
	if s == 0 {
		d = g
		e = ew
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ex + 1
cu:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ey
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	H = m.Env.PyObject_VectorcallMethod(m, iF, b+80, int32(-2147483647), ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto x
	}
	bp = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		eB = bp
		goto cv
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto x
	}
	eB = eA
cv:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if H == 0 {
		d = g
		e = ew
		goto a
	}
	iG = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[85])))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if eE == 0 {
		goto cw
	}
	iI = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, H)
	a = m.M
	eF = iI
cx:
	eG = 0
	if eG <= eF {
		goto cy
	}
	as = g
	at = 1861
	au = H
	av = 0
	aw = eG
	goto v
cp:
	it = m.Env.PyObject_GetAttr(m, f, eh)
	a = m.M
	i = it
	goto cq
cr:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ej + 1
cz:
	iu = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[86])))
	iv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if el == 0 {
		goto cA
	}
	iw = m.T0[el].(func(*base.Module, int32, int32) int32)(m, f, ek)
	a = m.M
	R = iw
cB:
	if R != 0 {
		goto cC
	}
	an = i
	ao = g
	ap = 1860
	aq = i
	ar = 0
	goto e
cA:
	ix = m.Env.PyObject_GetAttr(m, f, ek)
	a = m.M
	R = ix
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aH = m.Env.PyObject_VectorcallMethod(m, iz, b+80, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto at
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	eo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eo {
		goto au
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ep
	if ep != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if aH == 0 {
		d = g
		e = 1860
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto o
cs:
	iD = m.Env.PyObject_GetAttr(m, f, eu)
	a = m.M
	s = iD
	goto ct
cw:
	iJ = m.Env.PyObject_SetAttr(m, c, eD, H)
	a = m.M
	eF = iJ
	goto cx
cy:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto aw
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aI = m.Env.PyObject_VectorcallMethod(m, iL, b+80, int32(-2147483646), int32(0))
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if aI == 0 {
		d = g
		e = 1863
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ay:
	iM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[89])))
	iN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iN)+76))
	if eP == 0 {
		goto cE
	}
	iO = m.G23
	iP = m.T0[eP].(func(*base.Module, int32, int32, int32) int32)(m, f, eO, iO)
	a = m.M
	eQ = iP
cF:
	if 0 <= eQ {
		goto cG
	}
	d = g
	e = 1864
	goto a
cE:
	iQ = m.G23
	iR = m.Env.PyObject_SetAttr(m, f, eO, iQ)
	a = m.M
	eQ = iR
	goto cF
cG:
	iS = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[83])))
	iT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eS == 0 {
		goto cH
	}
	iU = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, f, eR)
	a = m.M
	j = iU
cI:
	if j != 0 {
		goto cJ
	}
	d = g
	e = 1866
	goto a
cH:
	iV = m.Env.PyObject_GetAttr(m, f, eR)
	a = m.M
	j = iV
	goto cI
cJ:
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eT + 1
cK:
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	al = m.Env.PyObject_VectorcallMethod(m, iX, b+80, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto az
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if al == 0 {
		W = g
		X = 1866
		Y = j
		Z = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	aJ = m.Env.PyObject_VectorcallMethod(m, iZ, b+80, int32(-2147483646), int32(0))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		goto aA
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	eZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e1 {
		goto aC
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e2
	if e2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	if aJ == 0 {
		d = g
		e = 1866
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aD:
	i0 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[61])))
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(i1)+76))
	if e6 == 0 {
		goto cM
	}
	i2 = m.G23
	i3 = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, f, e5, i2)
	a = m.M
	e7 = i3
cN:
	if 0 <= e7 {
		goto cO
	}
	d = g
	e = 1868
	goto a
cM:
	i4 = m.G23
	i5 = m.Env.PyObject_SetAttr(m, f, e5, i4)
	a = m.M
	e7 = i5
	goto cN
cO:
	e8 = 1869
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[92])))
	A = Fn11250(m, i7)
	a = m.M
	if A == 0 {
		d = g
		e = e8
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i9 = m.G28
	if i8 == i9 {
		goto cP
	}
	fd = b + 80 | 4
	am = A
	fe = -2147483645
	bs = 0
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	ff = Fn11261(m, am, fd, fe)
	a = m.M
	Fn11230(m, bs)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	if ff != 0 {
		ax = ff
		ay = g
		goto aR
	}
	d = g
	e = e8
	goto a
cP:
	bq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = e9 + 1
cR:
	fa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fa {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fa + 1
cS:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	fd = b + 80
	am = bq
	fe = 4
	bs = br
	goto cQ
}
func Fn11610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fA, b, bZ, fB, aV, b0, bh, b1, bi, b2, fC, fD, bj, b3, bk, b4 int32
	var aW, fE, fF, fG, fH, fI, b5, bl, bm, b6, fJ, b7, b8, bn, V, W int32
	var fK, fL, fM, fN, b9, fO, ca, n, o, fP, cb, fQ, fR, x, e, cc int32
	var fS, cd, fT, ce, fU, fV, A, cf, cg, ch, ci, cj, ck, cl, ak, fW int32
	var fX, k, cm, fY, cn, fZ, co, f0, f1, u, bo, bp, f2, bq, f3, cp int32
	var f4, f5, f6, f7, B, cq, cr, cs, ct, f8, C, cu, f9, ga, aX, cv int32
	var cw, cx, cy, cz, cA, cB, cC, d, gb, cD, gc, cE, gd, ge, c, aY int32
	var gf, cF, gg, gh, gi, gj, al, br, cG, cH, gk, cI, gl, gm, gn, gp int32
	var gq, cJ, gr, cK, gs, am, cL, gt, cM, gu, cN, gv, gw, gx, an, bs int32
	var cO, cP, gy, cQ, gz, gA, gB, gC, gD, cR, gE, cS, gF, ao, cT, gG int32
	var cU, cV, gH, cW, gI, gJ, gK, ap, bt, cX, cY, gL, cZ, gM, gN, gO int32
	var gP, gQ, c0, gR, c1, gS, aq, c2, gT, c3, gU, gV, gW, c4, c5, c6 int32
	var gX, gY, gZ, ar, c7, c8, bu, g0, g1, c9, g2, g3, as, aZ, da, db int32
	var bv, dc, g4, dd, g5, de, g6, g7, r, g8, g9, ha, hb, df, dg, dh int32
	var di, dj, bw, hc, hd, dk, he, hf, at, a0, dl, dm, bx, dn, do, hg int32
	var by, hh, au, dp, dq, hi, hj, hk, dr, t, hl, ds, hm, dt, hn, ho int32
	var X, hp, hq, bz, bA, du, dv, dw, dx, av, Y, dy, dz, a1, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, hr, dJ, hs, dK, ht, hu, s, hv, hw int32
	var hx, hy, dL, dM, dN, dO, dP, dQ, hz, dR, hA, hB, dS, hC, dT, hD int32
	var hE, D, hF, dU, hG, dV, dW, hH, p, dX, hI, bB, hJ, aw, dY, dZ int32
	var hK, hL, hM, hN, hO, d0, q, hP, d1, d2, hQ, ax, bC, d3, bD, d4 int32
	var d5, d6, d7, ay, d8, bE, bF, bG, hR, hS, bH, d9, hT, hU, hV, hW int32
	var bI, ea, hX, hY, hZ, az, eb, a2, aA, ec, ed, ee, ef, h0, bJ, eg int32
	var h1, h2, a3, h3, eh, h4, ei, h5, ej, h6, ek, h7, h8, v, h9, el int32
	var ia, bK, ib, aB, em, en, ic, id, ie, ig, ih, eo, E, ep, eq, ii int32
	var er, es, et, eu, ij, bL, ev, ik, il, a4, im, ew, in, ex, io, ey int32
	var ip, ez, iq, ir, y, is, it, iu, iv, eA, Z, eB, eC, eD, iw, eE int32
	var eF, eG, eH, ix, iy, bM, eI, iz, iA, a5, iB, eJ, iC, eK, bN, iD int32
	var l, eL, iE, aC, eM, eN, iF, iG, w, iH, eO, iI, iJ, iK, iL, aa int32
	var bO, bP, bQ, bR, eP, eQ, eR, eS, eT, eU, iM, iN, bS, bT, eV, eW int32
	var eX, eY, eZ, bU, e0, aD, aE, e1, e2, e3, e4, e5, bV, e6, e7, e8 int32
	var e9, aF, aG, aH, aI, aJ, aK, aL, fa, fb, bW, bX, bY, fc, fd, fe int32
	var ff, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, fg int32
	var fh, aM, aN, aO, aP, aQ, aR, U, fi, fj, ab, ac, ad, ae, af, ag int32
	var fk, fl, a6, a7, a8, a9, ba, bb, f, g, h, i, j, fm, ah, z int32
	var ai, aj, fn, fo, fp, fq, bc, fr, fs, bd, ft, fu, aS, be, iO, iP int32
	var iQ, bf, fv, fw, bg, fx, fy, fz, aT, aU int32
	var iR int64
	_, _ = fG, iQ
	fA = m.G0
	b = fA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bZ = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	iR = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iR
	if l3 == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto g
	}
	if aV == 0 {
		goto H
	}
	b0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 43944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW + 21592
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aW+102398, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
t:
	fz = m.G1
	Fn11252(m, fz+43928, 1977, fz+2891)
	a = m.M
	aT = b
	aU = 0
i:
	m.G0 = aT + 80
	return aU
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto h
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 43944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 21592
	iO = m.G15
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, be+102398, b+32)
	a = m.M
	goto g
az:
	aS = V + 2
	goto d
aA:
	aS = V + 3
	goto d
j:
	fO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[95])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cb == 0 {
		goto aB
	}
	fQ = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, o, ca)
	a = m.M
	x = fQ
aC:
	e = 0
	if x != 0 {
		goto aD
	}
	cc = 0
	f = cc
	g = b
	h = cc
	i = e
	j = 1979
a:
	fm = m.G1
	Fn11252(m, fm+43928, j, fm+2891)
	a = m.M
	ah = f
	z = g
	ai = h
	aj = i
J:
	if ai == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fp {
		goto v
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fq
	if fq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bc == 0 {
		goto w
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto w
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
w:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if bd == 0 {
		aT = z
		aU = aj
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		aT = z
		aU = aj
		goto i
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fu
	if fu != 0 {
		aT = z
		aU = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aT = z
	aU = aj
	goto i
K:
	b5 = (2 - l2) & 3
	if b5 == 0 {
		bn = l2
		goto aE
	}
	bl = l2
	bm = b + 56 + l2<<2
	b6 = b5
aF:
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fJ == 0 {
		aS = bl
		goto d
	}
	b7 = bl + 1
	b8 = b6 + -1
	if b8 != 0 {
		bl = b7
		bm = bm + 4
		b6 = b8
		goto aF
	}
	bn = b7
aE:
	if uint32(l2+1) < 3 {
		goto j
	}
	V = bn
	W = b + 56 + bn<<2
aG:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if fK == 0 {
		aS = V
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if fL != 0 {
		goto aH
	}
	aS = V + 1
	goto d
aw:
	fH = m.G1
	fI = Fn11405(m, l3, b0, b+64, b+56, l2, aV, fH+43944)
	a = m.M
	if fI < 0 {
		goto g
	}
	goto K
H:
	if l2 != 2 {
		goto ay
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b4 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	goto j
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	fC = m.G1
	fD = Fn11405(m, l3, b0, b+64, b+56, l2, aV, fC+43944)
	a = m.M
	if fD < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto K
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto I
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if fM == 0 {
		goto az
	}
	fN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if fN == 0 {
		goto aA
	}
	b9 = V + 4
	if b9 != 2 {
		V = b9
		W = W + 16
		goto aG
	}
	goto j
aB:
	fR = m.Env.PyObject_GetAttr(m, o, ca)
	a = m.M
	x = fR
	goto aC
aD:
	fS = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[96])))
	fT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if ce == 0 {
		goto aM
	}
	fU = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, n, cd)
	a = m.M
	A = fU
aN:
	cf = 1979
	cg = 0
	if A != 0 {
		goto aO
	}
	bO = 0
	bP = cg
	bQ = x
	bR = cf
L:
	eP = bO
	eQ = 0
	eR = bP
	eS = bQ
	eT = bR
aP:
	eU = 0
	aF = eU
	aG = eP
	aH = eQ
	aI = eR
	aJ = eS
	aK = eT
	aL = eU
M:
	fa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fa {
		F = aF
		G = aG
		H = aH
		I = aI
		J = aK
		K = aL
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fb
	if fb != 0 {
		F = aF
		G = aG
		H = aH
		I = aI
		J = aK
		K = aL
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	F = aF
	G = aG
	H = aH
	I = aI
	J = aK
	K = aL
e:
	if H == 0 {
		aM = F
		aN = G
		aO = b
		aP = I
		aQ = e
		aR = J
		U = K
		goto x
	}
	L = F
	N = G
	O = H
	P = b
	Q = I
	R = e
	S = J
	T = K
k:
	fg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fg {
		aM = L
		aN = N
		aO = P
		aP = Q
		aQ = R
		aR = S
		U = T
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fh
	if fh != 0 {
		aM = L
		aN = N
		aO = P
		aP = Q
		aQ = R
		aR = S
		U = T
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aM = L
	aN = N
	aO = P
	aP = Q
	aQ = R
	aR = S
	U = T
x:
	if U == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if aM == 0 {
		f = aN
		g = aO
		h = aP
		i = aQ
		j = aR
		goto a
	}
	ab = aM
	ac = aN
	ad = aO
	ae = aP
	af = aQ
	ag = aR
z:
	fk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fk {
		f = ac
		g = ad
		h = ae
		i = af
		j = ag
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fl
	if fl != 0 {
		f = ac
		g = ad
		h = ae
		i = af
		j = ag
		goto a
	}
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
A:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	f = a7
	g = a8
	h = a9
	i = ba
	j = bb
	goto a
aM:
	fV = m.Env.PyObject_GetAttr(m, n, cd)
	a = m.M
	A = fV
	goto aN
N:
	ff = 0
	F = ff
	G = ff
	H = fc
	I = d
	J = fd
	K = fe
	goto e
B:
	fc = c
	fd = 1982
	fe = bY
	goto N
C:
	L = 0
	N = bW
	O = bX
	P = b
	Q = d
	R = e
	S = 1990
	T = 0
	goto k
aQ:
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = eN + 1
	ah = aC
	z = b
	ai = d
	aj = e9
	goto J
aR:
	iM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iN = m.G28
	if iM == iN {
		goto aS
	}
	eZ = b + 68
	bU = 0
	e0 = -2147483647
	aD = w
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aE = Fn11261(m, aD, eZ, e0)
	a = m.M
	Fn11230(m, bU)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e1 {
		goto O
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e2
	if e2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e3 {
		goto P
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e4
	if e4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	e5 = 1997
	if aE == 0 {
		f = l
		g = b
		h = d
		i = e
		j = e5
		goto a
	}
	bV = 0
	Fn11302(m, aE, bV, bV, bV)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e6 {
		f = l
		g = b
		h = d
		i = e
		j = e5
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e7
	e8 = 1997
	if e7 == 0 {
		a6 = aE
		a7 = l
		a8 = b
		a9 = d
		ba = e
		bb = e8
		goto A
	}
	f = l
	g = b
	h = d
	i = e
	j = e8
	goto a
aO:
	ch = m.Env.PySequence_Contains(m, A, x)
	a = m.M
	if !(0 <= ch) {
		eP = 0
		eQ = A
		eR = cg
		eS = x
		eT = cf
		goto aP
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if ch != 1 {
		d = 0
		goto l
	}
	ak = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[97])))
	k = Fn11248(m, fX, ak, ak, ak, ak)
	a = m.M
	if k != 0 {
		goto aU
	}
	f = ak
	g = b
	h = 0
	i = e
	j = 1980
	goto a
m:
	g4 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[83])))
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if de == 0 {
		goto aV
	}
	g6 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	r = g6
aW:
	if r != 0 {
		goto aX
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1984
	goto a
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if ar == 0 {
		goto m
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	c9 = 1983
	g2 = m.G35
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	as = Fn11261(m, g3, b+68, -2147483647)
	a = m.M
	if as == bu {
		f = bu
		g = b
		h = d
		i = e
		j = c9
		goto a
	}
	aZ = 0
	Fn11302(m, as, aZ, aZ, aZ)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < da {
		f = aZ
		g = b
		h = d
		i = e
		j = c9
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = db
	bv = 0
	dc = 1983
	if db == bv {
		a6 = as
		a7 = bv
		a8 = b
		a9 = d
		ba = e
		bb = dc
		goto A
	}
	f = bv
	g = b
	h = d
	i = e
	j = dc
	goto a
aY:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[99])))
	gZ = m.G5
	ar = base.B2i32(gY != gZ)
	goto f
aZ:
	c6 = 0
	aF = B
	aG = bp
	aH = c6
	aI = k
	aJ = k
	aK = bo
	aL = c6
	goto M
l:
	gb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[100])))
	gc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cE == 0 {
		goto a0
	}
	gd = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, n, cD)
	a = m.M
	c = gd
a1:
	aY = 0
	if c != 0 {
		goto a2
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1982
	goto a
aU:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cm + 1
a3:
	fY = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[95])))
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if co == 0 {
		goto a4
	}
	f0 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	u = f0
a5:
	bo = 1981
	bp = 0
	if u != 0 {
		goto a6
	}
	bO = bp
	bP = k
	bQ = k
	bR = bo
	goto L
a4:
	f1 = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	u = f1
	goto a5
a6:
	f2 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[101])))
	f3 = m.G5
	if bq == f3 {
		goto a7
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)+84))
	f5 = m.G11
	if cp == f5 {
		goto T
	}
	if f4&268435456 == 0 {
		goto T
	}
a7:
	f6 = m.Env.PyNumber_Remainder(m, bq, u)
	a = m.M
	B = f6
a8:
	if B != 0 {
		goto a9
	}
	cq = 0
	aF = cq
	aG = bp
	aH = cq
	aI = k
	aJ = k
	aK = bo
	aL = u
	goto M
T:
	f7 = m.Env.PyUnicode_Format(m, bq, u)
	a = m.M
	B = f7
	goto a8
a9:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ct = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	C = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[103])))
	if C == 0 {
		goto aZ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cu + 1
ba:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[104])))
	aX = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), C)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	if aX == 0 {
		f = 0
		g = b
		h = k
		i = e
		j = 1981
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		d = k
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cC
	if cC != 0 {
		d = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	d = k
	goto l
a0:
	ge = m.Env.PyObject_GetAttr(m, n, cD)
	a = m.M
	c = ge
	goto a1
a2:
	gf = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[105])))
	if c == cF {
		goto b
	}
	gg = m.G5
	if c == gg {
		goto bb
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = m.G11
	if gh != gi {
		goto bc
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gj != 1 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = al & 32
	cG = int32(uint32(al)>>2) & 7
	if cG == 1 {
		goto bd
	}
	if cG != 2 {
		goto be
	}
	if br == 0 {
		goto bf
	}
	if al&64 != 0 {
		goto bg
	}
	cH = 28
bh:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+cH))))
	am = gk
n:
	if am != 119 {
		goto D
	}
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
bb:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[106])))
	gW = m.G5
	if gV != gW {
		goto aY
	}
	goto b
D:
	gu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[106])))
	if c == cN {
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G11
	if gv != gw {
		goto bi
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gx != 1 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = an & 32
	cO = int32(uint32(an)>>2) & 7
	if cO == 1 {
		goto bj
	}
	if cO != 2 {
		goto bk
	}
	if bs == 0 {
		goto bl
	}
	if an&64 != 0 {
		goto bm
	}
	cP = 28
bn:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+cP))))
	ao = gy
o:
	if ao != 120 {
		goto E
	}
	goto b
bc:
	cL = 0
	gt = m.Env.PyObject_RichCompare(m, c, cF, int32(3))
	a = m.M
	cM = Fn11425(m, gt)
	a = m.M
	if cM < cL {
		bY = cL
		goto B
	}
	if cM == 0 {
		goto b
	}
	goto D
be:
	if br == 0 {
		goto bo
	}
	if al&64 != 0 {
		goto bp
	}
	cJ = 28
bq:
	cK = c + cJ
br:
	gs = *(*int32)(unsafe.Add(a, uint32(cK)))
	am = gs
	goto n
bf:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	am = gq
	goto n
bd:
	if br == 0 {
		goto bs
	}
	if al&64 != 0 {
		goto bt
	}
	cI = 28
bu:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI))))
	am = gl
	goto n
bg:
	cH = 20
	goto bh
bs:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	am = gn
	goto n
bt:
	cI = 20
	goto bu
bo:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cK = gr
	goto br
bp:
	cJ = 20
	goto bq
E:
	cV = 0
	gH = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[99])))
	if c == cW {
		ar = cV
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = m.G11
	if gI != gJ {
		goto bv
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK != 1 {
		goto bw
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = ap & 32
	cX = int32(uint32(ap)>>2) & 7
	if cX == 1 {
		goto bx
	}
	if cX != 2 {
		goto by
	}
	if bt == 0 {
		goto bz
	}
	if ap&64 != 0 {
		goto bA
	}
	cY = 28
bB:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(c+cY))))
	aq = gL
p:
	if aq == 97 {
		ar = cV
		goto f
	}
bw:
	ar = 1
	goto f
bi:
	cT = 0
	gG = m.Env.PyObject_RichCompare(m, c, cN, int32(3))
	a = m.M
	cU = Fn11425(m, gG)
	a = m.M
	if cU < cT {
		bY = cT
		goto B
	}
	if cU == 0 {
		goto b
	}
	goto E
bk:
	if bs == 0 {
		goto bC
	}
	if an&64 != 0 {
		goto bD
	}
	cR = 28
bE:
	cS = c + cR
bF:
	gF = *(*int32)(unsafe.Add(a, uint32(cS)))
	ao = gF
	goto o
bl:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	ao = gD
	goto o
bj:
	if bs == 0 {
		goto bG
	}
	if an&64 != 0 {
		goto bH
	}
	cQ = 28
bI:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c+cQ))))
	ao = gz
	goto o
bm:
	cP = 20
	goto bn
bG:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	ao = gB
	goto o
bH:
	cQ = 20
	goto bI
bC:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cS = gE
	goto bF
bD:
	cR = 20
	goto bE
bv:
	c2 = 0
	gT = m.Env.PyObject_RichCompare(m, c, cW, int32(3))
	a = m.M
	c3 = Fn11425(m, gT)
	a = m.M
	if c3 < c2 {
		bY = c2
		goto B
	}
	ar = c3
	goto f
by:
	if bt == 0 {
		goto bJ
	}
	if ap&64 != 0 {
		goto bK
	}
	c0 = 28
bL:
	c1 = c + c0
bM:
	gS = *(*int32)(unsafe.Add(a, uint32(c1)))
	aq = gS
	goto p
bz:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	aq = gQ
	goto p
bx:
	if bt == 0 {
		goto bN
	}
	if ap&64 != 0 {
		goto bO
	}
	cZ = 28
bP:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c+cZ))))
	aq = gM
	goto p
bA:
	cY = 20
	goto bB
bN:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	aq = gO
	goto p
bO:
	cZ = 20
	goto bP
bJ:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c1 = gR
	goto bM
bK:
	c0 = 20
	goto bL
aV:
	g7 = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	r = g7
	goto aW
aX:
	g8 = m.G23
	if r == g8 {
		goto Y
	}
	g9 = m.G24
	if r == g9 {
		goto Y
	}
	ha = m.G5
	if r != ha {
		goto bQ
	}
Y:
	hb = m.G23
	dh = base.B2i32(r == hb)
bR:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto Z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if dh != 0 {
		goto bS
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	dk = 1985
	he = m.G35
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	at = Fn11261(m, hf, b+68, -2147483647)
	a = m.M
	if at == bw {
		f = bw
		g = b
		h = d
		i = e
		j = dk
		goto a
	}
	a0 = 0
	Fn11302(m, at, a0, a0, a0)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		f = a0
		g = b
		h = d
		i = e
		j = dk
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	bx = 0
	dn = 1985
	if dm == bx {
		a6 = at
		a7 = bx
		a8 = b
		a9 = d
		ba = e
		bb = dn
		goto A
	}
	f = bx
	g = b
	h = d
	i = e
	j = dn
	goto a
bQ:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if df <= dg {
		dh = dg
		goto bR
	}
	fc = r
	fd = 1984
	fe = df
	goto N
bS:
	do = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[65])))
	by = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[108])))
	hh = *(*int32)(unsafe.Add(a, uint32(by)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hg, by, hh)
	a = m.M
	if au == 0 {
		goto bT
	}
	dp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dp {
		t = au
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dp + 1
	t = au
aa:
	hl = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[68])))
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dt == 0 {
		goto bU
	}
	hn = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, o, ds)
	a = m.M
	X = hn
bV:
	if X != 0 {
		goto bW
	}
	ab = t
	ac = 0
	ad = b
	ae = d
	af = e
	ag = 1987
	goto z
bT:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto ab
	}
	hi = m.G17
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dq, hj)
	a = m.M
	if hk != 0 {
		goto bX
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1987
	goto a
ab:
	dr = Fn11271(m, by)
	a = m.M
	if dr != 0 {
		t = dr
		goto aa
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1987
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bU:
	ho = m.Env.PyObject_GetAttr(m, o, ds)
	a = m.M
	X = ho
	goto bV
bW:
	hp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hq = m.G28
	if hp == hq {
		goto bY
	}
	av = t
	Y = 0
	dy = b + 68
	dz = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	a1 = Fn11261(m, av, dy, dz)
	a = m.M
	if Y == 0 {
		goto F
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dB
	if dB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ac
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	dG = 0
	if a1 != 0 {
		goto b0
	}
	f = dG
	g = b
	h = d
	i = e
	j = 1987
	goto a
bY:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dv {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dv + 1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto ae
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	av = bz
	Y = bA
	dy = b + 64
	dz = 2
	goto bZ
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dH {
		goto af
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	if dI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
af:
	hr = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[75])))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dK == 0 {
		goto b3
	}
	ht = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, n, dJ)
	a = m.M
	s = ht
b4:
	if s != 0 {
		goto b5
	}
	f = dG
	g = b
	h = d
	i = e
	j = 1988
	goto a
b3:
	hu = m.Env.PyObject_GetAttr(m, n, dJ)
	a = m.M
	s = hu
	goto b4
b5:
	hv = m.G23
	if s == hv {
		goto ag
	}
	hw = m.G24
	if s == hw {
		goto ag
	}
	hx = m.G5
	if s != hx {
		goto b6
	}
ag:
	hy = m.G23
	dO = base.B2i32(s == hy)
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if dO != 0 {
		aC = 0
		goto q
	}
	hz = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < dR {
		goto b8
	}
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hA))) = dR + 1
b8:
	hB = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[109])))
	hC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dT == 0 {
		goto b9
	}
	hD = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, n, dS)
	a = m.M
	D = hD
ca:
	hF = m.G5
	if D != 0 {
		goto cb
	}
	f = hF
	g = b
	h = d
	i = e
	j = 1990
	goto a
b6:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dL <= dM {
		dO = dM
		goto b7
	}
	dN = 0
	F = dN
	G = dL
	H = s
	I = d
	J = 1988
	K = dN
	goto e
cc:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[81])))
	w = Fn11250(m, iG)
	a = m.M
	if w != 0 {
		goto cd
	}
	f = l
	g = b
	h = d
	i = e
	j = 1997
	goto a
q:
	eM = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN <= 1073741823 {
		goto aQ
	}
	ah = aC
	z = b
	ai = d
	aj = eM
	goto J
b9:
	hE = m.Env.PyObject_GetAttr(m, n, dS)
	a = m.M
	D = hE
	goto ca
cb:
	dU = m.Env.PyObject_Size(m, D)
	a = m.M
	hG = m.G5
	if dU == -1 {
		bW = hG
		bX = D
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dV {
		goto ai
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dW
	if dW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	hH = m.G5
	p = m.Env.PyLong_FromSsize_t(m, dU)
	a = m.M
	if p == 0 {
		f = hH
		g = b
		h = d
		i = e
		j = 1990
		goto a
	}
	dX = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[65])))
	bB = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[110])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hI, bB, hJ)
	a = m.M
	if aw == 0 {
		goto ce
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dY {
		q = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dY + 1
	q = aw
aj:
	hP = m.G5
	if p == hP {
		goto ak
	}
	d1 = 1
	if p == q {
		aA = d1
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hQ = m.G25
	if d2 != hQ {
		goto cf
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ax != bC {
		goto cg
	}
	ay = int32(uint32(ax) >> 3)
ch:
	if ay == 0 {
		aA = d1
		goto r
	}
	if ay == 1 {
		goto ci
	}
	d8 = ay<<2 + 8
	bE = ay
	bF = q + d8
	bG = p + d8
cj:
	hR = *(*int32)(unsafe.Add(a, uint32(bG)))
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = hR - hS
	if uint32(bE) < 2 {
		az = bH
		goto al
	}
	d9 = -4
	if bH == 0 {
		bE = bE + -1
		bF = bF + d9
		bG = bG + d9
		goto cj
	}
	az = bH
al:
	if az != 0 {
		goto ck
	}
	aA = 1
r:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ee {
		goto an
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ef
	if ef != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if aA == 0 {
		goto cl
	}
	h0 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[111])))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eg {
		a3 = bJ
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eg + 1
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[111])))
	a3 = h2
cm:
	h3 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < eh {
		l = a3
		goto c
	}
	h4 = m.G5
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = ei
	if ei == 0 {
		bN = a3
		goto G
	}
	l = a3
c:
	eL = m.G5
	if l == eL {
		aC = eL
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iE != 0 {
		goto cc
	}
	aC = l
	goto q
ce:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto cn
	}
	hK = m.G17
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.G5
	hN = m.Env.PyErr_GivenExceptionMatches(m, dZ, hL)
	a = m.M
	if hN == 0 {
		bW = hM
		bX = p
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	hO = m.G5
	d0 = Fn11271(m, bB)
	a = m.M
	if d0 == 0 {
		bW = hO
		bX = p
		goto C
	}
	q = d0
	goto aj
s:
	aA = int32(uint32(a2^-1) >> 31)
	goto r
ci:
	hY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = hY - hZ
	goto al
ao:
	ea = 0
	hX = m.G5
	if ea <= bI {
		aA = bI
		goto r
	}
	F = q
	G = hX
	H = p
	I = d
	J = 1990
	K = ea
	goto e
ak:
	hV = m.Env.PyObject_RichCompare(m, p, q, int32(5))
	a = m.M
	hW = Fn11425(m, hV)
	a = m.M
	bI = hW
	goto ao
cf:
	hT = m.G22
	if d2 != hT {
		goto ak
	}
	hU = Fn11428(m, p, q)
	a = m.M
	bI = hU
	goto ao
cg:
	d3 = 3
	bD = ax & d3
	d4 = bC & d3
	if !(uint32(bD) <= uint32(d4)) {
		a2 = -1
		goto s
	}
	if !(uint32(d4) <= uint32(bD)) {
		a2 = 1
		goto s
	}
	d5 = 3
	d6 = int32(uint32(ax) >> (uint(d5) % 32))
	d7 = (d6 - int32(uint32(bC)>>(uint(d5)%32))) * (1 - bD)
	if d7 != 0 {
		a2 = d7
		goto s
	}
	ay = d6
	goto ch
ck:
	if ax&2 != 0 {
		goto co
	}
	eb = az
cp:
	a2 = eb
	goto s
co:
	eb = 0 - az
	goto cp
G:
	iD = m.G5
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	l = bN
	goto c
cl:
	h5 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[72])))
	h6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ek == 0 {
		goto cq
	}
	h7 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, o, ej)
	a = m.M
	v = h7
cr:
	h9 = m.G5
	if v != 0 {
		goto cs
	}
	f = h9
	g = b
	h = d
	i = e
	j = 1992
	goto a
cq:
	h8 = m.Env.PyObject_GetAttr(m, o, ej)
	a = m.M
	v = h8
	goto cr
cs:
	el = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[65])))
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	ib = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bK, ib)
	a = m.M
	if aB == 0 {
		goto ct
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		E = aB
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = em + 1
	E = aB
ap:
	ep = 0
	eq = Fn11462(m, v, E)
	a = m.M
	ii = m.G5
	if ep <= eq {
		goto cu
	}
	L = v
	N = ii
	O = E
	P = b
	Q = d
	R = e
	S = 1992
	T = ep
	goto k
ct:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto aq
	}
	ic = m.G17
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.G5
	ig = m.Env.PyErr_GivenExceptionMatches(m, en, id)
	a = m.M
	if ig != 0 {
		goto cv
	}
	ab = v
	ac = ie
	ad = b
	ae = d
	af = e
	ag = 1992
	goto z
aq:
	ih = m.G5
	eo = Fn11271(m, bK)
	a = m.M
	if eo != 0 {
		E = eo
		goto ap
	}
	ab = v
	ac = ih
	ad = b
	ae = d
	af = e
	ag = 1992
	goto z
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
cu:
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto as
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if eq == 0 {
		goto cw
	}
	ij = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[112])))
	ev = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ev {
		a4 = bL
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ev + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[112])))
	a4 = il
cx:
	im = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ew {
		l = a4
		goto c
	}
	in = m.G5
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = ex
	if ex == 0 {
		bN = a4
		goto G
	}
	l = a4
	goto c
cw:
	io = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[85])))
	ip = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if ez == 0 {
		goto cy
	}
	iq = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, o, ey)
	a = m.M
	y = iq
cz:
	is = m.G5
	if y != 0 {
		goto cA
	}
	f = is
	g = b
	h = d
	i = e
	j = 1994
	goto a
cy:
	ir = m.Env.PyObject_GetAttr(m, o, ey)
	a = m.M
	y = ir
	goto cz
cA:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[74])))
	iv = m.G5
	eA = 1994
	Z = Fn11250(m, iu)
	a = m.M
	if Z == 0 {
		eB = 0
		L = eB
		N = iv
		O = y
		P = b
		Q = d
		R = e
		S = eA
		T = eB
		goto k
	}
	eC = 0
	eD = Fn11462(m, y, Z)
	a = m.M
	iw = m.G5
	if eD < eC {
		L = Z
		N = iw
		O = y
		P = b
		Q = d
		R = e
		S = eA
		T = eC
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto at
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	ix = m.G5
	if eD == 0 {
		aC = ix
		goto q
	}
	iy = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[113])))
	eI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eI {
		a5 = bM
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eI + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[113])))
	a5 = iA
cB:
	iB = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < eJ {
		l = a5
		goto c
	}
	iC = m.G5
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = eK
	if eK != 0 {
		l = a5
		goto c
	}
	bN = a5
	goto G
cd:
	iH = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[114])))
	iI = m.G5
	if eO != iI {
		goto cC
	}
	iJ = m.G5
	iK = m.Env.PyNumber_Add(m, l, iJ)
	a = m.M
	aa = iK
cD:
	if aa != 0 {
		goto aR
	}
	bO = l
	bP = d
	bQ = w
	bR = 1997
	goto L
cC:
	iL = m.Env.PyUnicode_Concat(m, l, eO)
	a = m.M
	aa = iL
	goto cD
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eV {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eV + 1
cE:
	eW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eW {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eW + 1
cF:
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto av
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	eZ = b + 64
	bU = bT
	e0 = 2
	aD = bS
	goto aT
}
func Fn11615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, fk, b, fl, aU, aV, be, fm, fn, z, an, fo, fp, fq, ao, bf int32
	var c, H, fr, bg, fs, bh, ft, ap, fu, fv, fw, bi, bj, fx, A, bk int32
	var bl, bm, fy, bn, bo, bp, fz, bq, fA, br, fB, fC, h, aq, fD, fE int32
	var fF, fG, ar, bs, bt, bu, bv, aW, fH, fI, fJ, fK, I, bw, as, bx int32
	var by, fL, bz, fM, bA, fN, fO, d, J, fP, bB, fQ, fR, fS, fT, Y int32
	var aX, bC, bD, fU, bE, fV, fW, fX, fY, fZ, bF, f0, bG, f1, Z, f2 int32
	var bH, f3, bI, f4, f5, f6, aa, aY, bJ, bK, f7, bL, f8, f9, ga, gb int32
	var gc, bM, gd, bN, ge, ab, gf, bO, gg, bP, gh, gi, gj, ac, aZ, bQ int32
	var bR, gk, bS, gl, gm, gn, gp, gq, bT, gr, bU, gs, ad, gt, bV, gu int32
	var gv, gw, bW, bX, bY, bZ, gx, gy, gz, ae, b0, b1, b2, gA, b3, gB int32
	var b4, gC, gD, k, gE, gF, gG, gH, b5, b6, b7, b8, b9, gI, ca, gJ int32
	var cb, gK, gL, l, q, gM, cc, cd, B, gN, ce, cf, a0, at, cg, gO int32
	var ch, ci, C, cj, ck, cl, au, gP, D, cm, gQ, av, aw, cn, co, cp int32
	var cq, af, K, cr, cs, ct, ax, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var ay, gR, a1, x, gS, cD, az, cE, a2, cF, gT, ag, j, L, gU, cG int32
	var gV, cH, gW, gX, i, cI, gY, gZ, g0, g1, cJ, cK, cL, cM, cN, g2 int32
	var cO, g3, cP, g4, g5, f, a3, cQ, g6, cR, g7, cS, g8, g9, E, ha int32
	var hb, ah, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, a4, hc, hd int32
	var ai, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, F, he int32
	var dh, hf, di, hg, dj, dk, dl, dm, dn, r, N, aA, do, dp, dq, dr int32
	var ds, s, O, P, Q, R, hh, dt, hi, hj, hk, du, hl, hm, hn, ho int32
	var o, dv, dw, dx, dy, hp, hq, hr, hs, ht, a5, dz, dA, hu, aB, G int32
	var dB, aC, hv, aD, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, aE, hw, dR, aF, dS, dT, dU, dV, dW, dX, hx, hy, dY int32
	var hz, hA, hB, hC, S, dZ, d0, a6, d1, d2, hD, hE, d3, d4, hF, hG int32
	var hH, e, g, T, aG, d5, d6, d7, aH, d8, d9, ea, aI, eb, ec, ed int32
	var t, aJ, hI, ee, ef, a7, eg, aj, eh, a8, ei, u, v, a9, hJ, ej int32
	var hK, ek, hL, hM, U, el, hN, em, hO, en, hP, hQ, hR, hS, eo, ep int32
	var hT, hU, ak, eq, er, es, et, eu, aK, ev, ew, ex, ey, ez, eA, eB int32
	var V, aL, aM, hV, hW, aN, eC, eD, eE, eF, eG, eH, ba, bb, eI, aO int32
	var eJ, eK, eL, eM, eN, eO, aP, eP, eQ, eR, aQ, eS, eT, eU, aR, eV int32
	var eW, hX, eX, hY, eY, hZ, h0, y, eZ, h1, e0, h2, e1, h3, h4, h5 int32
	var h6, e2, e3, h7, h8, al, e4, e5, e6, e7, e8, e9, fa, fb, n, p int32
	var aS, fc, fd, fe, bc, W, X, ff, fg, w, aT, fh, fi, fj, am int32
	var h9 int64
	_, _, _ = fq, fw, hW
	bd = 0
	fk = m.G0
	b = fk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	fl = m.G1
	h9 = *(*int64)(unsafe.Add(a, uint32(fl)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h9
	if l3 == bd {
		goto Z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto d
	}
	if aU == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 102944
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ap+102398, b)
	a = m.M
d:
	fj = m.G1
	Fn11252(m, fj+52891, 2114, fj+2891)
	a = m.M
	am = 0
i:
	m.G0 = b + 96
	return am
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	bk = 0
	if A != 0 {
		goto aQ
	}
	n = bk
	p = 2117
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto o
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto o
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	fe = m.G1
	Fn11252(m, fe+52891, p, fe+2891)
	a = m.M
	bc = 0
	if n == bc {
		w = bc
		goto f
	}
	W = n
	X = bc
p:
	ff = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ff {
		w = X
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fg
	if fg != 0 {
		w = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = X
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT == 0 {
		am = w
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		am = w
		goto i
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		am = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	am = w
	goto i
aR:
	fx = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	A = fx
	goto ab
aS:
	if z == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
q:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	fr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[83])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if bh == H {
		goto aR
	}
	ft = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	A = ft
	goto ab
Z:
	if l2 != 1 {
		goto aP
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	c = ao
	goto q
aa:
	fm = m.G1
	fn = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, aU, fm+53166)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fn < 0 {
		goto aS
	}
	if l2 != 0 {
		c = z
		goto q
	}
	if z != 0 {
		c = z
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 102944
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, an+102398, b+32)
	a = m.M
	goto d
aO:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < be {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = be + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	goto aa
aQ:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto ac
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	fy = m.G5
	if A != fy {
		goto aV
	}
	bn = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
		w = bn
		goto f
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo + 1
	w = bp
	goto f
aV:
	fz = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[61])))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if br == 0 {
		goto aW
	}
	fB = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	h = fB
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aq = 2120
	if h == 0 {
		n = bk
		p = aq
		goto b
	}
	fD = m.G23
	if h == fD {
		goto ad
	}
	fE = m.G24
	if h == fE {
		goto ad
	}
	fF = m.G5
	if h != fF {
		goto aY
	}
ad:
	fG = m.G23
	bt = base.B2i32(h == fG)
aZ:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto ae
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if bt == 0 {
		goto a0
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fI
	fJ = m.G35
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	I = Fn11261(m, fK, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	bw = 2121
	if I == aW {
		n = aW
		p = bw
		goto b
	}
	as = 0
	Fn11302(m, I, as, as, as)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		goto af
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = by
	if by != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	n = as
	p = bw
	goto b
aW:
	fC = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	h = fC
	goto aX
c:
	hX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[83])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if eY == 0 {
		goto a1
	}
	hZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, c, eX)
	a = m.M
	y = hZ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	if y != 0 {
		goto a3
	}
	n = 0
	p = 2132
	goto b
a:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	if e == aG {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aH == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ea
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aI == ea {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eb {
		goto t
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	ed = *(*int32)(unsafe.Add(a, uint32(T)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ed)))
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(ed))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	if t == aJ {
		goto a4
	}
	hI = m.G5
	if t != hI {
		goto a5
	}
a4:
	if t == 0 {
		goto u
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto u
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	ei = 0
	u = ei
	v = ei
	a9 = aJ
a6:
	Fn11253(m, T, b+88, b+72, b+76)
	a = m.M
	hJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[83])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if ek == 0 {
		goto a7
	}
	hL = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, c, ej)
	a = m.M
	U = hL
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	if U != 0 {
		goto a9
	}
	bb = 2132
ag:
	eI = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = a9
	if aO == 0 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
v:
	if v == 0 {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		goto w
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto x
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		goto y
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eP {
		goto y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eQ
	if eQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == eR {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto z
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == eU {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eV {
		goto A
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eW
	if eW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	n = U
	p = bb
	goto b
j:
	gA = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[89])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if b4 == 0 {
		goto ba
	}
	gC = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	k = gC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto bc
	}
	e = 0
	g = J
	goto a
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto ah
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	if ae == b2 {
		goto c
	}
	goto j
bd:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[99])))
	gz = m.G5
	ae = base.B2i32(gy == gz)
	goto g
be:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		n = ar
		p = aq
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		n = ar
		p = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = ar
	p = aq
	goto b
aY:
	ar = 0
	bs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bs < ar {
		goto be
	}
	bt = bs
	goto aZ
a0:
	fL = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[100])))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if bA == 0 {
		goto bf
	}
	fN = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	d = fN
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	J = 2126
	if d != 0 {
		goto bh
	}
	e = 0
	g = J
	goto a
bf:
	fO = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	d = fO
	goto bg
bh:
	fP = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[105])))
	if d == bB {
		goto e
	}
	fQ = m.G5
	if d == fQ {
		goto bi
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = m.G11
	if fR != fS {
		goto bj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fT != 1 {
		goto B
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = Y & 32
	bC = int32(uint32(Y)>>2) & 7
	if bC == 1 {
		goto bk
	}
	if bC != 2 {
		goto bl
	}
	if aX == 0 {
		goto bm
	}
	if Y&64 != 0 {
		goto bn
	}
	bD = 28
bo:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(d+bD))))
	Z = fU
k:
	if Z != 119 {
		goto B
	}
e:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto j
bi:
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[106])))
	gw = m.G5
	if gv != gw {
		goto bd
	}
	goto e
B:
	f3 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[106])))
	if d == bI {
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G11
	if f4 != f5 {
		goto bp
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f6 != 1 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = aa & 32
	bJ = int32(uint32(aa)>>2) & 7
	if bJ == 1 {
		goto bq
	}
	if bJ != 2 {
		goto br
	}
	if aY == 0 {
		goto bs
	}
	if aa&64 != 0 {
		goto bt
	}
	bK = 28
bu:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bK))))
	ab = f7
l:
	if ab != 120 {
		goto C
	}
	goto e
bj:
	f2 = m.Env.PyObject_RichCompare(m, d, bB, int32(2))
	a = m.M
	bH = Fn11425(m, f2)
	a = m.M
	if bH < 0 {
		e = d
		g = J
		goto a
	}
	if bH != 0 {
		goto e
	}
	goto B
bl:
	if aX == 0 {
		goto bv
	}
	if Y&64 != 0 {
		goto bw
	}
	bF = 28
bx:
	bG = d + bF
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	Z = f1
	goto k
bm:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY))))
	Z = fZ
	goto k
bk:
	if aX == 0 {
		goto bz
	}
	if Y&64 != 0 {
		goto bA
	}
	bE = 28
bB:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(d+bE))))
	Z = fV
	goto k
bn:
	bD = 20
	goto bo
bz:
	fW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	Z = fX
	goto k
bA:
	bE = 20
	goto bB
bv:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bG = f0
	goto by
bw:
	bF = 20
	goto bx
C:
	gg = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[99])))
	if d != bP {
		goto bC
	}
	ae = 1
	goto g
bp:
	gf = m.Env.PyObject_RichCompare(m, d, bI, int32(2))
	a = m.M
	bO = Fn11425(m, gf)
	a = m.M
	if bO < 0 {
		e = d
		g = J
		goto a
	}
	if bO != 0 {
		goto e
	}
	goto C
br:
	if aY == 0 {
		goto bD
	}
	if aa&64 != 0 {
		goto bE
	}
	bM = 28
bF:
	bN = d + bM
bG:
	ge = *(*int32)(unsafe.Add(a, uint32(bN)))
	ab = ge
	goto l
bs:
	gb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb))))
	ab = gc
	goto l
bq:
	if aY == 0 {
		goto bH
	}
	if aa&64 != 0 {
		goto bI
	}
	bL = 28
bJ:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bL))))
	ab = f8
	goto l
bt:
	bK = 20
	goto bu
bH:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	ab = ga
	goto l
bI:
	bL = 20
	goto bJ
bD:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bN = gd
	goto bG
bE:
	bM = 20
	goto bF
bC:
	gh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = m.G11
	if gh != gi {
		goto bK
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gj != 1 {
		goto ai
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = ac & 32
	bQ = int32(uint32(ac)>>2) & 7
	if bQ == 1 {
		goto bL
	}
	if bQ != 2 {
		goto bM
	}
	if aZ == 0 {
		goto bN
	}
	if ac&64 != 0 {
		goto bO
	}
	bR = 28
bP:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(d+bR))))
	ad = gk
m:
	if ad != 97 {
		goto ai
	}
	ae = 1
	goto g
bK:
	gt = m.Env.PyObject_RichCompare(m, d, bP, int32(2))
	a = m.M
	bV = Fn11425(m, gt)
	a = m.M
	if 0 <= bV {
		ae = bV
		goto g
	}
	e = d
	g = J
	goto a
ai:
	ae = 0
	goto g
bM:
	if aZ == 0 {
		goto bQ
	}
	if ac&64 != 0 {
		goto bR
	}
	bT = 28
bS:
	bU = d + bT
bT:
	gs = *(*int32)(unsafe.Add(a, uint32(bU)))
	ad = gs
	goto m
bN:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	ad = gq
	goto m
bL:
	if aZ == 0 {
		goto bU
	}
	if ac&64 != 0 {
		goto bV
	}
	bS = 28
bW:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d+bS))))
	ad = gl
	goto m
bO:
	bR = 20
	goto bP
bU:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	ad = gn
	goto m
bV:
	bS = 20
	goto bW
bQ:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bU = gr
	goto bT
bR:
	bT = 20
	goto bS
ba:
	gD = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	k = gD
	goto bb
bc:
	gE = m.G23
	if k == gE {
		goto aj
	}
	gF = m.G24
	if k == gF {
		goto aj
	}
	gG = m.G5
	if k != gG {
		goto bX
	}
aj:
	gH = m.G23
	b6 = base.B2i32(k == gH)
bY:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto ak
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9
	if b6 == b9 {
		goto c
	}
	gI = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[117])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if cb == 0 {
		goto bZ
	}
	gK = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	l = gK
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	q = 2127
	if l != 0 {
		goto b1
	}
	e = 0
	g = q
	goto a
bX:
	b5 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b5 < 0 {
		e = k
		g = J
		goto a
	}
	b6 = b5
	goto bY
bZ:
	gL = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	l = gL
	goto b0
b1:
	gM = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[118])))
	B = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if B == 0 {
		goto b2
	}
	gN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(gN)+136))
	if ce != 0 {
		goto b3
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cf {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cf + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	at = B
b5:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	gO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[119])))
	C = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if C == cg {
		goto b6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if ck != 0 {
		goto b7
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cl + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = C
	cm = cj
b9:
	gQ = m.G28
	if cm == gQ {
		goto ca
	}
	af = D
	K = 0
	cr = b + 60
	cs = -2147483648
cb:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	ax = Fn11261(m, af, cr, cs)
	a = m.M
	if K == ct {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cu {
		goto D
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	if ax == cy {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto an
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a1 = gR
cc:
	x = *(*int32)(unsafe.Add(a, uint32(a1)))
	if x == 0 {
		goto cd
	}
	gS = m.G5
	if x != gS {
		goto ce
	}
cd:
	cD = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cD != 0 {
		a1 = cD
		goto cc
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	ag = az
	j = az
	L = az
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	gU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[70])))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if cH == 0 {
		goto cg
	}
	gW = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	i = gW
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cI = 2128
	if i != 0 {
		goto ci
	}
	r = 0
	N = cI
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto G
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	ds = m.G1
	Fn11252(m, ds+52891, N, ds+2891)
	a = m.M
	Fn11253(m, ay, b+92, b+80, b+84)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Q = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if Q == 0 {
		G = s
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hh)+64))
	if dt != 0 {
		goto cj
	}
	hi = m.Env.PyObject_Call(m, R, Q, int32(0))
	a = m.M
	o = hi
ao:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if o == 0 {
		G = s
		goto H
	}
	hp = m.G23
	if o == hp {
		goto ar
	}
	hq = m.G24
	if o == hq {
		goto ar
	}
	hr = m.G5
	if o != hr {
		goto ck
	}
ar:
	hs = m.G23
	a5 = base.B2i32(o == hs)
cl:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	if a5 < 0 {
		G = s
		goto H
	}
	if a5 != 0 {
		goto cm
	}
	hu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11293(m, hu, s, O, P)
	a = m.M
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	G = aB
H:
	dB = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(dB)))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(dB))) = hv
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		goto I
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if aD == 0 {
		e = G
		g = q
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		e = G
		g = q
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		e = G
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	e = G
	g = q
	goto a
b2:
	hG = m.G4
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetObject(m, hH, cd)
	a = m.M
	e = l
	g = q
	goto a
b3:
	a0 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, B, l, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	if a0 == 0 {
		e = l
		g = q
		goto a
	}
	at = a0
	goto b5
E:
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = hF
	g = q
	goto a
b6:
	hD = m.G4
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetObject(m, hE, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto E
b7:
	au = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, C, l, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	if au == 0 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	D = au
	cm = gP
	goto b9
ca:
	av = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cn {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cn + 1
cn:
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto au
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	af = aw
	K = av
	cr = b + 56
	cs = 1
	goto cb
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cE {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cE + 1
cp:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cF {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cF + 1
cq:
	gT = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ag = x
	j = a2
	L = gT
	goto cf
cg:
	gX = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	i = gX
	goto ch
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if S == a6 {
		e = a6
		g = q
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto c
cr:
	hx = m.G1
	hy = m.Env.Py_EnterRecursiveCall(m, hx+10679)
	a = m.M
	if hy != 0 {
		goto ax
	}
	dY = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, F, dh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dY != 0 {
		S = dY
		goto K
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto ax
	}
	hA = m.G1
	hB = m.G16
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	m.Env.PyErr_SetString(m, hC, hA+42561)
	a = m.M
ax:
	S = 0
	goto K
ci:
	gY = m.G23
	if i == gY {
		goto ay
	}
	gZ = m.G24
	if i == gZ {
		goto ay
	}
	g0 = m.G5
	if i != g0 {
		goto cs
	}
ay:
	g1 = m.G23
	cK = base.B2i32(i == g1)
ct:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto az
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if cK == cN {
		goto n
	}
	g2 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[83])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cP == 0 {
		goto cu
	}
	g4 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	f = g4
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	a3 = 2129
	if f != 0 {
		goto cw
	}
	r = 0
	N = a3
	goto h
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dm {
		goto aA
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	if dn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	r = f
	N = a3
	goto h
cy:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto aB
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dl
	r = dl
	N = cI
	goto h
cs:
	cJ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if cJ < 0 {
		goto cy
	}
	cK = cJ
	goto ct
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
cz:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ai = m.Env.PyObject_VectorcallMethod(m, hd, b+56, int32(-2147483647), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aC
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ai != 0 {
		goto cA
	}
	r = a4
	N = 2130
	goto h
cu:
	g5 = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	f = g5
	goto cv
cw:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ + 1
cB:
	g6 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[86])))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if cS == 0 {
		goto cC
	}
	g8 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	E = g8
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	if E == 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ah = m.Env.PyObject_VectorcallMethod(m, hb, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto aD
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cV {
		goto aE
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cW
	if cW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto aF
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0
	if ah == c0 {
		r = cX
		N = a3
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto n
cC:
	g9 = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	E = g9
	goto cD
cA:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c6 {
		goto aG
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c7
	if c7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aG:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	if j == c8 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if ag == 0 {
		goto M
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dd
	if L == dd {
		goto N
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == dg {
		goto c
	}
	he = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[121])))
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hf)+64))
	if di != 0 {
		goto cr
	}
	hg = m.Env.PyObject_Call(m, F, dh, int32(0))
	a = m.M
	S = hg
	goto K
cm:
	if s == 0 {
		goto O
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto O
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
	if O == dK {
		goto P
	}
	dL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dL {
		goto P
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dM
	if dM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dN
	if P == dN {
		goto Q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dO {
		goto Q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dP
	if dP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	dQ = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dQ)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hw
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dR
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == dR {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dS {
		goto R
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT
	if dT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	if j == 0 {
		goto S
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if aF == 0 {
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX
	if dX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto c
cj:
	hj = m.G1
	hk = m.Env.Py_EnterRecursiveCall(m, hj+10679)
	a = m.M
	if hk != 0 {
		goto aH
	}
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, R, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		o = du
		goto ao
	}
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl != 0 {
		goto aH
	}
	hm = m.G1
	hn = m.G16
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	m.Env.PyErr_SetString(m, ho, hm+42561)
	a = m.M
aH:
	o = 0
	goto ao
ck:
	ht = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	a5 = ht
	goto cl
a5:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eg {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eg + 1
cE:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aj != 0 {
		goto cF
	}
	a8 = 0
aI:
	u = a8
	v = a7
	a9 = t
	goto a6
cF:
	eh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eh {
		a8 = aj
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eh + 1
	a8 = aj
	goto aI
a7:
	hM = m.Env.PyObject_GetAttr(m, c, ej)
	a = m.M
	U = hM
	goto a8
a9:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	hN = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[83])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hO)+76))
	if en == el {
		goto cG
	}
	hP = m.G5
	hQ = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, c, em, hP)
	a = m.M
	eo = hQ
cH:
	if 0 <= eo {
		goto cI
	}
	bb = 2133
	goto ag
cG:
	hR = m.G5
	hS = m.Env.PyObject_SetAttr(m, c, em, hR)
	a = m.M
	eo = hS
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, hU, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto aJ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ak == 0 {
		bb = 2134
		goto ag
	}
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	eu = *(*int32)(unsafe.Add(a, uint32(T)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = a9
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ev
	if aK == ev {
		goto T
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto T
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if v == 0 {
		goto U
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if u == 0 {
		goto V
	}
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eA {
		goto V
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eB
	if eB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM == 0 {
		goto aL
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if hV == V {
		goto aL
	}
	hW = m.Env.PyException_SetTraceback(m, aM, V)
	a = m.M
aL:
	aN = *(*int32)(unsafe.Add(a, uint32(T)+88))
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = aM
	if aN == 0 {
		goto W
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eC {
		goto W
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eD
	if eD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
W:
	if aL == 0 {
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		goto X
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eF
	if eF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	n = U
	p = g
	goto b
a1:
	h0 = m.Env.PyObject_GetAttr(m, c, eX)
	a = m.M
	y = h0
	goto a2
a3:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	h1 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[83])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(h2)+76))
	if e1 == eZ {
		goto cK
	}
	h3 = m.G5
	h4 = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, c, e0, h3)
	a = m.M
	e2 = h4
cL:
	if 0 <= e2 {
		goto cM
	}
	n = y
	p = 2133
	goto b
cK:
	h5 = m.G5
	h6 = m.Env.PyObject_SetAttr(m, c, e0, h5)
	a = m.M
	e2 = h6
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, h8, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if al == 0 {
		e6 = m.G1
		Fn11252(m, e6+52891, 2134, e6+2891)
		a = m.M
		W = y
		X = 0
		goto p
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e7 {
		goto aN
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e8
	if e8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e9 = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < fa {
		W = y
		X = e9
		goto p
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = fa + 1
	W = y
	X = fb
	goto p
}
func Fn12313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hU, b, cV, hV, b1, b2, cW, b3, cX, hW, hX, V, hY, cY, hZ, cZ int32
	var bl, c0, h0, bm, c1, bn, c2, b4, av, c3, h1, c4, h2, c5, b5, h3 int32
	var bo, c6, aw, h4, c7, c8, h5, h6, h7, c9, da, bp, db, dc, dd, ax int32
	var bq, b6, c, de, h8, D, h9, b7, ia, df, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, ay, j, io, b8, br, bs, ip, iq, ir, dg int32
	var o, b9, is, it, dh, iu, iv, di, dj, dk, dl, dm, dn, do, dp, ca int32
	var iw, k, dq, bt, dr, ds, ix, dt, du, dv, W, cb, az, aA, cc, dw int32
	var iy, dx, dy, dz, iz, dA, dB, dC, dD, dE, dF, dG, iA, iB, aB, dH int32
	var dI, dJ, iC, iD, iE, dK, cd, dL, J, dM, ce, dN, dO, dP, aC, dQ int32
	var d, dR, iF, iG, dS, dT, dU, dV, cf, bu, iH, dW, dX, iI, cg, iJ int32
	var aD, dY, dZ, iK, iL, iM, iN, iO, d0, t, iP, d1, iQ, d2, iR, iS int32
	var u, iT, d3, d4, iU, d5, iV, d6, iW, iX, l, iY, d7, d8, iZ, d9 int32
	var i0, ea, i1, ch, i2, i3, eb, ec, ed, ee, ci, ef, i4, i5, i6, i7 int32
	var i8, i9, eg, ja, eh, cj, ei, ej, jb, ek, jc, ck, jd, aE, el, em int32
	var je, jf, jg, jh, ji, en, v, jj, eo, jk, ep, jl, jm, w, eq, cl int32
	var er, es, jn, jo, cm, cn, et, eu, ev, ew, ex, aF, X, ey, jp, jq int32
	var bv, ez, eA, eB, eC, jr, js, eD, jt, eE, ju, Y, eF, jv, co, jw int32
	var aG, eG, eH, jx, jy, jz, jA, jB, eI, x, jC, jD, cp, cq, eJ, eK int32
	var eL, eM, eN, aH, Z, eO, eP, eQ, eR, eS, eT, eU, cr, bw, eV, eW int32
	var eX, eY, eZ, n, cs, bx, e0, K, p, jE, jF, e1, jG, ct, e2, cu int32
	var e3, e4, cv, cw, e5, e6, jH, jI, jJ, e7, e8, e9, fa, fb, fc, fd int32
	var by, fe, jK, ff, fg, aI, jL, jM, fh, fi, fj, fk, fl, L, fm, jN int32
	var aJ, jO, jP, jQ, jR, jS, y, fn, fo, jT, jU, cx, jV, jW, jX, aK int32
	var fp, fq, fr, fs, ft, aL, jY, jZ, fu, r, fv, fw, fx, j0, j1, j2 int32
	var j3, fy, fz, fA, fB, fC, cy, j4, j5, fD, j6, j7, aM, cz, fE, fF int32
	var fG, aN, fH, j8, cA, j9, aO, fI, fJ, ka, kb, kc, fK, z, kd, fL int32
	var ke, fM, kf, kg, A, cB, fN, fO, kh, fP, ki, fQ, kj, kk, aa, fR int32
	var fS, fT, fU, bz, cC, kl, km, kn, fV, fW, ko, kp, ab, fX, fY, fZ int32
	var cD, kq, kr, s, f0, f1, ks, kt, ku, kv, f2, f3, f4, f5, f6, bA int32
	var kw, kx, E, ky, kz, cE, cF, f7, f8, f9, ga, gb, aP, cG, gc, aQ int32
	var gd, ge, gf, kA, kB, aR, gg, gh, cH, gi, gj, gk, aS, gl, gm, gn int32
	var gp, cI, F, G, gq, H, gr, gs, gt, kC, cJ, kD, aT, gu, gv, kE int32
	var kF, kG, gw, B, kH, gx, kI, gy, kJ, kK, C, gz, gA, kL, kM, cK int32
	var cL, gB, gC, gD, gE, ac, aU, gF, gG, N, gH, gI, gJ, gK, gL, kN int32
	var cM, kO, cN, gM, gN, bB, q, aV, aW, kP, kQ, gO, gP, O, gQ, gR int32
	var kR, kS, kT, gS, gT, gU, gV, gW, cO, gX, bC, ad, bD, gY, gZ, g0 int32
	var g1, g2, cP, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, bE int32
	var bF, bG, aX, bH, bI, bJ, bK, hf, hg, bL, bM, bN, bO, bP, bQ, bR int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, ae, af, ag, ah, ai, aj, ak, cQ, cR, cS, cT, cU, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, hz, hA, a6, a7, a8, a9, ba, bb, bc, bS int32
	var bT, bU, bV, bW, bX, bY, hB, hC, al, am, an, ao, ap, aq, P, Q int32
	var R, S, T, U, hD, hE, bd, be, bf, bg, bh, bi, hF, hG, hH, e int32
	var f, g, h, i, hI, ar, as, I, at, au, hJ, hK, hL, hM, hN, hO int32
	var bZ, hP, hQ, b0, hR, hS, bj, bk int32
	var kU, hT int64
	_, _, _, _ = h4, h7, jL, jZ
	hU = m.G0
	b = hU - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	cV = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	kU = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kU
	if l3 == 0 {
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 <= -1 {
		goto c
	}
	if b1 == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 44715
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 21592
	h4 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto a0
	}
	c7 = aw + 4913
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	if l2 < 0 {
		goto a2
	}
	c8 = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	h5 = m.G15
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, aw+102398, b)
	a = m.M
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bp == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	dd = m.G1
	Fn12224(m, dd+44698, 5, dd+2271)
	a = m.M
	bj = 0
	bk = b
h:
	m.G0 = bk + 64
	return bj
o:
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
a4:
	h8 = m.G5
	if c == h8 {
		goto a5
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if h9&24 == 0 {
		goto a6
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ia = m.G11
	if b7 != ia {
		goto a7
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		j = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = df + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = ib
p:
	if ay != 0 {
		j = ay
		goto L
	}
	hF = c
	hG = 13
a8:
	hH = 0
	e = hH
	f = b
	g = hH
	h = hF
	i = hG
a:
	hI = m.G1
	Fn12224(m, hI+44698, i, hI+2271)
	a = m.M
	ar = 0
	as = e
	I = f
	at = g
	au = h
M:
	if au == 0 {
		goto q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hJ {
		goto q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hK
	if hK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	if as == 0 {
		goto r
	}
	hL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hL {
		goto r
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hM
	if hM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	if at == 0 {
		goto s
	}
	hN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hN {
		goto s
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	if hO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if bZ == 0 {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if b0 == 0 {
		bj = ar
		bk = I
		goto h
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hR {
		bj = ar
		bk = I
		goto h
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hS
	if hS != 0 {
		bj = ar
		bk = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bj = ar
	bk = I
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	b6 = ax
	c = bq
	goto o
a9:
	if V == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
I:
	switch l2 {
	case 0:
		goto ba
	case 1:
		b4 = 0
		goto N
	case 2:
		goto bb
	default:
		goto aZ
	}
J:
	hW = m.G1
	hX = Fn12314(m, l3, l1+l2<<2, b+48, b+32, l2, b1, hW+44715)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if hX < 0 {
		goto a9
	}
	if V != 0 {
		bl = V
		goto bc
	}
	hY = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < cY {
		goto bd
	}
	hZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cY + 1
bd:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	bl = cZ
bc:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c0 != 0 {
		b6 = c0
		c = bl
		goto o
	}
	h0 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[125])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c1 {
		ax = bm
		bq = bl
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c1 + 1
	ax = bm
	bq = bl
	goto i
K:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	goto J
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cW + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2
	goto K
O:
	h3 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[125])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c6 {
		ax = bo
		bq = b5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c6 + 1
	ax = bo
	bq = b5
	goto i
ba:
	h1 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < c4 {
		goto bg
	}
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h2))) = c4 + 1
bg:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	b5 = c5
	goto O
N:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c3 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	if b4 != 0 {
		b6 = b4
		c = av
		goto o
	}
	b5 = av
	goto O
bb:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c2 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn
	b4 = bn
	goto N
a0:
	c7 = aw + 5666
	goto a1
a2:
	c8 = 0
	goto a3
d:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	e = be
	f = bf
	g = bg
	h = bh
	i = bi
	goto a
e:
	hD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hD {
		e = Q
		f = R
		g = S
		h = T
		i = U
		goto a
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hE
	if hE != 0 {
		e = Q
		f = R
		g = S
		h = T
		i = U
		goto a
	}
	bd = P
	be = Q
	bf = R
	bg = S
	bh = T
	bi = U
	goto d
f:
	if al == 0 {
		e = am
		f = an
		g = ao
		h = ap
		i = aq
		goto a
	}
	P = al
	Q = am
	R = an
	S = ao
	T = ap
	U = aq
	goto e
P:
	hB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hB {
		al = bS
		am = bT
		an = bU
		ao = bV
		ap = bW
		aq = bX
		goto f
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hC
	if hC != 0 {
		al = bS
		am = bT
		an = bU
		ao = bV
		ap = bW
		aq = bX
		goto f
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	al = bS
	am = bT
	an = bU
	ao = bV
	ap = bW
	aq = bX
	goto f
j:
	if bc == 0 {
		al = a6
		am = a7
		an = a8
		ao = a9
		ap = ba
		aq = bb
		goto f
	}
	bS = a6
	bT = a7
	bU = a8
	bV = a9
	bW = ba
	bX = bb
	bY = bc
	goto P
u:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		a6 = aY
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		goto j
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		a6 = aY
		a7 = a0
		a8 = a1
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a6 = aY
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	goto j
v:
	cU = 0
	aY = cU
	aZ = cQ
	a0 = cR
	a1 = b
	a2 = cU
	a3 = cS
	a4 = cT
	a5 = cU
	goto u
g:
	if af == 0 {
		a6 = ae
		a7 = ag
		a8 = b
		a9 = ah
		ba = ai
		bb = aj
		bc = ak
		goto j
	}
	aY = ae
	aZ = af
	a0 = ag
	a1 = b
	a2 = ah
	a3 = ai
	a4 = aj
	a5 = ak
	goto u
bj:
	ae = bE
	af = bF
	ag = bG
	ah = bH
	ai = bI
	aj = bJ
	ak = 0
	goto g
Q:
	ae = hs
	af = ht
	ag = hv
	ah = hu
	ai = hw
	aj = hx
	ak = hy
	goto g
R:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	hs = hk
	ht = hl
	hu = hm
	hv = hn
	hw = ho
	hx = hp
	hy = hq
	goto Q
S:
	hh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hh <= 1073741823 {
		goto bk
	}
	hs = bL
	ht = bM
	hu = bN
	hv = bO
	hw = bP
	hx = bQ
	hy = 0
	goto Q
w:
	hf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hf {
		goto T
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hg
	if hg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if bK == 0 {
		goto bj
	}
	bL = bE
	bM = bF
	bN = bH
	bO = bG
	bP = bI
	bQ = bJ
	bR = bK
	goto S
U:
	he = 0
	bE = he
	bF = he
	bG = g8
	aX = g9
	bH = ha
	bI = hb
	bJ = hc
	bK = hd
	goto w
V:
	g8 = g3
	g9 = g4
	ha = g5
	hb = g6
	hc = g7
	hd = 0
	goto U
W:
	cP = 0
	bE = g0
	bF = cP
	bG = g1
	aX = d
	bH = cP
	bI = c
	bJ = g2
	bK = cP
	goto w
k:
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto X
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	bE = n
	bF = bC
	bG = 0
	aX = d
	bH = 0
	bI = c
	bJ = 16
	bK = bD
	goto w
x:
	gX = 0
	bC = gX
	ad = cO
	bD = gX
	goto k
Y:
	kP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kQ = m.G29
	if kP != kQ {
		goto bl
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		O = q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gO + 1
	O = q
Z:
	gQ = 0
	gR = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[126])))
	kS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[127])))
	kT = m.Env.PyDict_SetItem(m, kR, kS, O)
	a = m.M
	if gQ <= kT {
		goto bm
	}
	g8 = q
	g9 = O
	ha = aV
	hb = aW
	hc = 32
	hd = gQ
	goto U
y:
	e0 = b + 52
	K = cs
	p = 0
bn:
	if bx != 0 {
		goto bo
	}
	jE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jF = m.G12
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jE != jF {
		goto bp
	}
	if e1 <= K {
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(jG+K<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if e2 < 1073741824 {
		e4 = e2
		cv = ct
		goto aa
	}
	cw = ct
ab:
	gq = K + 1
	H = cw
bq:
	if p == 0 {
		goto z
	}
	gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gr {
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gs
	if gs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	gt = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[126])))
	cJ = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[128])))
	kD = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cJ, kD)
	a = m.M
	if aT == 0 {
		goto br
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gu {
		B = aT
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gu + 1
	B = aT
ac:
	kH = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[129])))
	kI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gy == 0 {
		goto bs
	}
	kJ = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, B, gx)
	a = m.M
	C = kJ
bt:
	if C != 0 {
		goto bu
	}
	bC = B
	ad = H
	bD = 0
	goto k
ad:
	g3 = eW
	g4 = eX
	g5 = 0
	g6 = eY
	g7 = eZ
	goto V
a5:
	dX = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[126])))
	cg = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[128])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iI, cg, iJ)
	a = m.M
	if aD == 0 {
		goto bv
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dY {
		t = aD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY + 1
	t = aD
ae:
	iP = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[130])))
	iQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if d2 == 0 {
		goto bw
	}
	iR = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, t, d1)
	a = m.M
	u = iR
bx:
	iT = m.G5
	if u != 0 {
		goto by
	}
	eb = t
	ec = iT
	ed = 27
bz:
	ee = 0
	P = eb
	Q = ee
	R = b
	S = ee
	T = ec
	U = ed
	goto e
a6:
	dQ = 0
	d = m.Env.PyList_New(m, dQ)
	a = m.M
	if d != 0 {
		goto bA
	}
	e = dQ
	f = b
	g = 0
	h = c
	i = 16
	goto a
L:
	io = m.G1
	b8 = 13
	br = 0
	bs = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bs == br {
		cQ = j
		cR = br
		cS = c
		cT = b8
		goto v
	}
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[131])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ir = m.G11
	if iq == ir {
		o = bs
		goto bB
	}
	dg = Fn12315(m, bs, ip)
	a = m.M
	if dg == 0 {
		cQ = j
		cR = br
		cS = c
		cT = b8
		goto v
	}
	o = dg
bB:
	b9 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	dh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	iu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	di = iu + iv + 39
	dj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dk = 25
	dl = 31
	dm = 2
	dn = 7
	do = dj<<(uint(dk)%32)>>(uint(dl)%32) + int32(uint32(dj)>>(uint(dm)%32))&dn | (dh<<(uint(dk)%32)>>(uint(dl)%32) + int32(uint32(dh)>>(uint(dm)%32))&dn)
	dp = 4
	if do < dp {
		goto bC
	}
	ca = dp
bD:
	iw = *(*int32)(unsafe.Add(a, uint32(b9+671152+ca<<2)))
	k = m.Env.PyUnicode_New(m, di, iw)
	a = m.M
	if k != 0 {
		goto bE
	}
	dq = 0
	aY = dq
	aZ = j
	a0 = br
	a1 = b
	a2 = dq
	a3 = c
	a4 = b8
	a5 = o
	goto u
a7:
	ic = m.G25
	if b7 == ic {
		id = m.G25
		ie = *(*int32)(unsafe.Add(a, uint32(id)+44))
		ig = m.T0[ie].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		ay = ig
		goto p
	}
	ih = m.G22
	if b7 == ih {
		ii = m.G22
		ij = *(*int32)(unsafe.Add(a, uint32(ii)+44))
		ik = m.T0[ij].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		ay = ik
		goto p
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[131])))
	in = m.Env.PyObject_Format(m, D, im)
	a = m.M
	ay = in
	goto p
bE:
	bt = ca >> 1
	dr = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dr&32 == 0 {
		goto bF
	}
	if dr&64 != 0 {
		goto bG
	}
	ds = 28
bH:
	dt = k + ds
bI:
	du = int32(base.Ui32(int32(2147483647)) >> (uint(bt) % 32))
	if du < di {
		goto af
	}
	dv = 0
	W = dv
	cb = dv
bJ:
	az = *(*int32)(unsafe.Add(a, uint32(b+48+cb)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if aA == 0 {
		dA = W
		goto bK
	}
	if du-aA < W {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if cc&32 == 0 {
		goto bL
	}
	if cc&64 != 0 {
		goto bM
	}
	dw = 28
bN:
	dx = az + dw
bO:
	if int32(uint32(cc)>>2)&7 != int32(1)<<(uint(bt)%32) {
		goto bP
	}
	dy = aA << (uint(bt) % 32)
	if dy == 0 {
		goto ag
	}
	base.MemoryCopy(m, int32(int64(dt)+int64(W<<(uint(bt)%32))), dx, dy)
ag:
	dA = aA + W
bK:
	dB = cb + 4
	if dB != 16 {
		W = dA
		cb = dB
		goto bJ
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto ah
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	aB = Fn12232(m, iB, b+44, -2147483647)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	dJ = 11
	if aB != 0 {
		goto bQ
	}
	e = dG
	f = b
	g = 0
	h = c
	i = dJ
	goto a
bC:
	ca = do
	goto bD
bF:
	ix = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dt = ix
	goto bI
bG:
	ds = 20
	goto bH
bQ:
	ce = 0
	Fn12258(m, aB, ce, ce)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dN <= 1073741823 {
		goto bR
	}
	e = ce
	f = b
	g = 0
	h = c
	i = dJ
	goto a
ak:
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if dK <= 1073741823 {
		goto bS
	}
	cd = 0
	ae = cd
	af = j
	ag = cd
	ah = cd
	ai = c
	aj = 13
	ak = o
	goto g
af:
	iC = m.G1
	iD = m.G32
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	m.Env.PyErr_SetString(m, iE, iC+45944)
	a = m.M
	goto ak
bL:
	iy = *(*int32)(unsafe.Add(a, uint32(az)+28))
	dx = iy
	goto bO
bM:
	dw = 20
	goto bN
bP:
	dz = 0
	iz = m.Env.PyUnicode_CopyCharacters(m, k, W, az, dz, aA)
	a = m.M
	if iz < dz {
		goto ak
	}
	goto ag
bS:
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	J = 0
	dM = 13
	if dL == J {
		hk = J
		hl = j
		hm = J
		hn = J
		ho = c
		hp = dM
		hq = o
		hr = k
		goto R
	}
	ae = J
	af = j
	ag = J
	ah = J
	ai = c
	aj = dM
	ak = o
	goto g
bR:
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dO
	dP = 11
	aC = 0
	if dO == aC {
		bd = aB
		be = aC
		bf = b
		bg = aC
		bh = c
		bi = dP
		goto d
	}
	e = aC
	f = b
	g = aC
	h = c
	i = dP
	goto a
bA:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iF = m.G12
	if dR == iF {
		goto bT
	}
	iG = m.G29
	if dR != iG {
		goto bU
	}
bT:
	dS = 0
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		n = c
		cs = dS
		bx = dS
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dT + 1
	dU = 0
	n = c
	cs = dU
	bx = dU
	goto y
bU:
	dV = 16
	cf = 0
	bu = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bu == cf {
		eW = cf
		eX = d
		eY = c
		eZ = dV
		goto ad
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	if dW != 0 {
		n = bu
		cs = -1
		bx = dW
		goto y
	}
	g0 = bu
	g1 = cf
	g2 = dV
	goto W
al:
	hF = eV
	hG = 27
	goto a8
bv:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bV
	}
	iK = m.G17
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.G5
	iN = m.Env.PyErr_GivenExceptionMatches(m, dZ, iL)
	a = m.M
	if iN == 0 {
		eV = iM
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	iO = m.G5
	d0 = Fn12231(m, cg)
	a = m.M
	if d0 == 0 {
		eV = iO
		goto al
	}
	t = d0
	goto ae
bw:
	iS = m.Env.PyObject_GetAttr(m, t, d1)
	a = m.M
	u = iS
	goto bx
am:
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	jb = m.G5
	if cj != jb {
		Y = cj
		goto m
	}
	ek = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[126])))
	ck = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[134])))
	jd = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, jc, ck, jd)
	a = m.M
	if aE == 0 {
		goto bW
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		v = aE
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = el + 1
	v = aE
ao:
	jj = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[135])))
	jk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if ep == 0 {
		goto bX
	}
	jl = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, v, eo)
	a = m.M
	w = jl
bY:
	eq = m.G5
	if w != 0 {
		goto bZ
	}
	cl = 0
	bL = cl
	bM = cl
	bN = eq
	bO = cl
	bP = eq
	bQ = 29
	bR = v
	goto S
b0:
	eg = 0
	ja = m.G5
	eh = m.Env.PyObject_Call(m, l, d9, eg)
	a = m.M
	if eh != 0 {
		cj = eh
		goto am
	}
	P = l
	Q = eg
	R = b
	S = 0
	T = ja
	U = 27
	goto e
b1:
	ci = 0
	ef = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, l, d9, ci)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ef != 0 {
		cj = ef
		goto am
	}
	i4 = m.G5
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto b2
	}
	P = l
	Q = ci
	R = b
	S = 0
	T = i4
	U = ch
	goto e
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto ap
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	iU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[136])))
	iV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if d6 == 0 {
		goto b3
	}
	iW = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, u, d5)
	a = m.M
	l = iW
b4:
	iY = m.G5
	if l != 0 {
		goto b5
	}
	eW = 0
	eX = u
	eY = iY
	eZ = 27
	goto ad
b3:
	iX = m.Env.PyObject_GetAttr(m, u, d5)
	a = m.M
	l = iX
	goto b4
b5:
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	iZ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[137])))
	i0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(i0)+64))
	if ea == 0 {
		goto b0
	}
	i1 = m.G1
	ch = 27
	i2 = m.G5
	i3 = m.Env.Py_EnterRecursiveCall(m, i1+10679)
	a = m.M
	if i3 == 0 {
		goto b1
	}
	eb = l
	ec = i2
	ed = ch
	goto bz
b2:
	i6 = m.G1
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+42561)
	a = m.M
	i9 = m.G5
	P = l
	Q = ci
	R = b
	S = 0
	T = i9
	U = ch
	goto e
A:
	e = 0
	f = b
	g = bw
	h = bw
	i = 29
	goto a
m:
	eF = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[126])))
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[138])))
	jw = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jv, co, jw)
	a = m.M
	if aG == 0 {
		goto b6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		x = aG
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eG + 1
	x = aG
ar:
	jC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jD = m.G28
	if jC == jD {
		goto b7
	}
	eN = b + 52
	aH = x
	Z = 0
	eO = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	eP = Fn12232(m, aH, eN, eO)
	a = m.M
	if Z == 0 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto B
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eS {
		goto as
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eT
	if eT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
as:
	eU = m.G5
	if eP != 0 {
		q = eP
		aV = Y
		aW = eU
		goto Y
	}
	cr = eU
at:
	e = 0
	f = b
	g = Y
	h = cr
	i = 30
	goto a
bW:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto b9
	}
	je = m.G17
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.G5
	jh = m.Env.PyErr_GivenExceptionMatches(m, em, jf)
	a = m.M
	if jh == 0 {
		bw = jg
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	ji = m.G5
	en = Fn12231(m, ck)
	a = m.M
	if en == 0 {
		bw = ji
		goto A
	}
	v = en
	goto ao
bX:
	jm = m.Env.PyObject_GetAttr(m, v, eo)
	a = m.M
	w = jm
	goto bY
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jo = m.G28
	if jn == jo {
		goto ca
	}
	ex = b + 52
	aF = w
	X = 0
	ey = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jq
	bv = Fn12232(m, aF, ex, ey)
	a = m.M
	if X == 0 {
		goto C
	}
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	eB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
av:
	jr = m.G5
	if bv == 0 {
		bw = jr
		goto A
	}
	js = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < eD {
		Y = bv
		goto m
	}
	jt = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = eE
	if eE != 0 {
		Y = bv
		goto m
	}
	ju = m.G5
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
	Y = bv
	goto m
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	et = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < et {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = et + 1
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eu {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eu + 1
cd:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	ex = b + 48
	aF = cm
	X = cn
	ey = 2
	goto cb
b6:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto ce
	}
	jx = m.G17
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.G5
	jA = m.Env.PyErr_GivenExceptionMatches(m, eH, jy)
	a = m.M
	if jA == 0 {
		cr = jz
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	jB = m.G5
	eI = Fn12231(m, co)
	a = m.M
	if eI == 0 {
		cr = jB
		goto at
	}
	x = eI
	goto ar
b7:
	cp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eJ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eJ + 1
cf:
	eK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eK + 1
cg:
	eL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	eN = b + 48
	aH = cp
	Z = cq
	eO = 3
	goto b8
b:
	e = F
	f = b
	g = 0
	h = d
	i = G
	goto a
D:
	F = 0
	G = cI
	goto b
ch:
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto ay
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ay:
	j0 = m.G23
	if r == j0 {
		goto az
	}
	j1 = m.G24
	if r == j1 {
		goto az
	}
	j2 = m.G5
	if r != j2 {
		goto ci
	}
az:
	j3 = m.G23
	fA = base.B2i32(r == j3)
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fB {
		goto aA
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	if fA != 0 {
		goto ck
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	fD = 18
	j6 = m.G15
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	aM = Fn12232(m, j7, b+52, -2147483647)
	a = m.M
	if aM == cy {
		F = cy
		G = fD
		goto b
	}
	cz = 0
	Fn12258(m, aM, cz, cz)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fE {
		F = cz
		G = fD
		goto b
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF
	fG = 18
	aN = 0
	if fF == aN {
		bd = aM
		be = aN
		bf = b
		bg = aN
		bh = d
		bi = fG
		goto d
	}
	e = aN
	f = b
	g = aN
	h = d
	i = fG
	goto a
aB:
	g3 = fv
	g4 = y
	g5 = 0
	g6 = d
	g7 = 17
	goto V
cl:
	jY = m.G5
	jZ = Fn12241(m, y, jY, b+48)
	a = m.M
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fu)
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if r != 0 {
		goto ch
	}
	fv = fu
	goto aB
E:
	fp = 17
	fq = m.G1
	Fn12224(m, fq+25260, fp, fq+2271)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fr {
		cI = fp
		goto D
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fs
	ft = 17
	aL = 0
	if fs == aL {
		bd = aK
		be = aL
		bf = b
		bg = aL
		bh = d
		bi = ft
		goto d
	}
	e = aL
	f = b
	g = aL
	h = d
	i = ft
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fm + 1
cm:
	jN = m.G2
	aJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	jP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[141])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[142])))
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[143])))
	jS = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[144])))
	y = Fn12317(m, jO, jN+6798, jP, L, jQ, jR, jS)
	a = m.M
	if y == 0 {
		aK = L
		goto E
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto aD
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aD:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	jU = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(jU)
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	if jT == cx {
		goto cl
	}
	jV = m.G1
	jW = m.G35
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	m.Env.PyErr_SetString(m, jX, jV+45484)
	a = m.M
	fv = cx
	goto aB
cn:
	fl = 0
	if p == fl {
		goto co
	}
	cO = p
	goto x
l:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto aE
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	if p == 0 {
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	fd = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[145])))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[146])))
	if fe < 1 {
		goto aG
	}
	jK = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if jK != 16 {
		goto aG
	}
	ff = m.G1
	fg = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[146]))) = fg
	aI = *(*int32)(unsafe.Add(a, uint32(ff+970244+fg<<2)+776))
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hT
	*(*int64)(unsafe.Add(a, uint32(aI))) = hT
	jL = m.Env.PyObject_Init(m, aI, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, aI)
	a = m.M
	L = aI
	goto aC
bo:
	e5 = m.T0[bx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if e5 != 0 {
		gq = K
		H = e5
		goto bq
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto l
	}
	jH = m.G30
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = Fn12247(m, e6, jI)
	a = m.M
	if jJ == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(cv))) = e4 + 1
	cw = cv
	goto ab
bp:
	if e1 <= K {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n+16+K<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e3 {
		cw = cu
		goto ab
	}
	e4 = e3
	cv = cu
	goto aa
aG:
	jM = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fh = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fh != 0 {
		L = fh
		goto aC
	}
	fi = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < fj {
		aK = fi
		goto E
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = fj + 1
	aK = fk
	goto E
co:
	g0 = n
	g1 = fl
	g2 = 16
	goto W
aH:
	al = gm
	am = 0
	an = b
	ao = gn
	ap = d
	aq = gp
	goto f
ci:
	fy = 0
	fz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fy <= fz {
		fA = fz
		goto cj
	}
	gm = r
	gn = fy
	gp = 17
	goto aH
ck:
	fH = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[126])))
	cA = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[128])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cA, j9)
	a = m.M
	if aO == 0 {
		goto cp
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fI {
		z = aO
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI + 1
	z = aO
aI:
	kd = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[147])))
	ke = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fM == 0 {
		goto cq
	}
	kf = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, z, fL)
	a = m.M
	A = kf
cr:
	if A != 0 {
		goto cs
	}
	cB = 0
	bS = cB
	bT = cB
	bU = b
	bV = cB
	bW = d
	bX = 23
	bY = z
	goto P
aJ:
	F = 0
	G = 23
	goto b
cp:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto ct
	}
	ka = m.G17
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fJ, kb)
	a = m.M
	if kc == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fK = Fn12231(m, cA)
	a = m.M
	if fK == 0 {
		goto aJ
	}
	z = fK
	goto aI
cq:
	kg = m.Env.PyObject_GetAttr(m, z, fL)
	a = m.M
	A = kg
	goto cr
cs:
	fN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aK:
	kh = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[148])))
	ki = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fQ == 0 {
		goto cu
	}
	kj = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, A, fP)
	a = m.M
	aa = kj
cv:
	if aa != 0 {
		goto cw
	}
	cQ = A
	cR = 0
	cS = d
	cT = 23
	goto v
cu:
	kk = m.Env.PyObject_GetAttr(m, A, fP)
	a = m.M
	aa = kk
	goto cv
cw:
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aL
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fT = b + 52
	fU = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[149])))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[150])))
	if cC != kl {
		goto cx
	}
	fV = 24
cy:
	fW = *(*int32)(unsafe.Add(a, uint32(bz+fV)))
	if fW == 0 {
		goto aM
	}
	ko = m.T0[fW].(func(*base.Module, int32, int32, int32, int32) int32)(m, bz, fT, -2147483646, 0)
	a = m.M
	ab = ko
cz:
	fX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fX {
		goto aN
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fY
	if fY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aN:
	fZ = 23
	if ab == 0 {
		cI = fZ
		goto D
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	s = Fn12232(m, kr, b+52, -2147483647)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	if s == 0 {
		F = cD
		G = fZ
		goto b
	}
	ks = m.G23
	if s == ks {
		goto aP
	}
	kt = m.G24
	if s == kt {
		goto aP
	}
	ku = m.G5
	if s != ku {
		goto cA
	}
aP:
	kv = m.G23
	f4 = base.B2i32(s == kv)
cB:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f5 {
		goto aQ
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f6
	if f6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	if f4 != 0 {
		goto cC
	}
	bA = 24
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[152])))
	E = Fn12217(m, kx)
	a = m.M
	if E == 0 {
		F = cD
		G = bA
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G28
	if ky == kz {
		goto cD
	}
	gb = -2147483647
	aP = E
	cG = 0
	gc = e0
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cG
	aQ = Fn12232(m, aP, gc, gb)
	a = m.M
	Fn12205(m, cG)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gd {
		goto aR
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ge
	if ge != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aR:
	if aQ == 0 {
		cI = bA
		goto D
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	kA = m.G35
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	aR = Fn12232(m, kB, b+52, -2147483647)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto aS
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	if aR == 0 {
		F = gf
		G = bA
		goto b
	}
	cH = 0
	Fn12258(m, aR, cH, cH)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gi {
		F = cH
		G = bA
		goto b
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gj
	gk = 24
	aS = 0
	if gj == aS {
		bd = aR
		be = aS
		bf = b
		bg = aS
		bh = d
		bi = gk
		goto d
	}
	e = aS
	f = b
	g = aS
	h = d
	i = gk
	goto a
aM:
	kp = m.Env.PyObject_VectorcallDict(m, bz, fT, int32(-2147483646), int32(0))
	a = m.M
	ab = kp
	goto cz
cx:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+85)))
	if km&8 == 0 {
		goto aM
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	fV = kn
	goto cy
cA:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if f2 <= f3 {
		f4 = f3
		goto cB
	}
	gm = s
	gn = f2
	gp = 23
	goto aH
cC:
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gl + 1
cF:
	q = d
	aV = 0
	aW = d
	goto Y
cD:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f7 + 1
cG:
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f8 + 1
cH:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f9 {
		goto aT
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ga
	if ga != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	gb = 2
	aP = cE
	cG = cF
	gc = b + 48
	goto cE
br:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto cI
	}
	kE = m.G17
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, gv, kF)
	a = m.M
	if kG == 0 {
		cO = H
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	gw = Fn12231(m, cJ)
	a = m.M
	if gw == 0 {
		cO = H
		goto x
	}
	B = gw
	goto ac
bs:
	kK = m.Env.PyObject_GetAttr(m, B, gx)
	a = m.M
	C = kK
	goto bt
bu:
	gz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gz {
		goto aU
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gA
	if gA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	kL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kM = m.G28
	if kL == kM {
		goto cJ
	}
	ac = 0
	aU = C
	gF = e0
	gG = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	N = Fn12232(m, aU, gF, gG)
	a = m.M
	if ac == 0 {
		goto G
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gH {
		goto G
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gI
	if gI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	gJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gJ {
		goto aV
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gK
	if gK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	gL = 0
	if N != 0 {
		goto cL
	}
	bC = gL
	ad = H
	bD = 0
	goto k
cJ:
	cK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gB {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gB + 1
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gC + 1
cN:
	gD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	ac = cL
	aU = cK
	gF = b + 48
	gG = 2
	goto cK
cL:
	kN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kN <= cM {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM + 1
	kO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kO+cM<<2))) = N
	bB = 0
H:
	if bB == 0 {
		K = gq
		p = H
		goto bn
	}
	bC = gL
	ad = H
	bD = N
	goto k
cO:
	cN = m.Env.PyList_Append(m, d, N)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gM {
		bB = cN
		goto H
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gN
	if gN != 0 {
		bB = cN
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bB = cN
	goto H
bl:
	gP = m.Env.PySequence_Tuple(m, q)
	a = m.M
	if gP != 0 {
		O = gP
		goto Z
	}
	e = q
	f = b
	g = aV
	h = aW
	i = 32
	goto a
bm:
	gS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gS {
		goto aX
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gT
	if gT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if !(gV <= 1073741823) {
		ar = gU
		as = q
		I = b
		at = aV
		au = aW
		goto M
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = gV + 1
	ar = gW
	as = q
	I = b
	at = aV
	au = aW
	goto M
bk:
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hi
	hj = 0
	if hi != 0 {
		ae = bL
		af = bM
		ag = bO
		ah = bN
		ai = bP
		aj = bQ
		ak = hj
		goto g
	}
	hk = bL
	hl = bM
	hm = bN
	hn = bO
	ho = bP
	hp = bQ
	hq = hj
	hr = bR
	goto R
}
func Fn12330(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn12331(m)
	return a
}
