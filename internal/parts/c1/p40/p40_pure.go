//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p39"
	"unsafe"
)

func Fn593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 65337
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 95378
	g7 = m.G10
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+94797, b)
	a = m.M
d:
	gW = m.G1
	Fn1645(m, gW+65309, 142, gW+2171)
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
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[3])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[4])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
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
	hq = m.G21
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
	av = Fn1643(m, au, cz, cA)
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
	hs = m.G21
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
	t = Fn1643(m, aw, cJ, cK)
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
	ht = m.G12
	if t == ht {
		goto I
	}
	hu = m.G11
	if t == hu {
		goto I
	}
	hv = m.G5
	if t != hv {
		goto bc
	}
I:
	hw = m.G12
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
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[3])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[4])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6])))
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
	hM = m.G21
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
	aA = Fn1643(m, az, de, df)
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
	hO = m.G21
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
	v = Fn1643(m, aB, do, dp)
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
	hP = m.G12
	if v == hP {
		goto R
	}
	hQ = m.G11
	if v == hQ {
		goto R
	}
	hR = m.G5
	if v != hR {
		goto bn
	}
R:
	hS = m.G12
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
	dC = m.G12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < dD {
		b6 = dB
		b7 = dC
		goto T
	}
	dE = m.G12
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
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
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
	g0 = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+65337)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 65337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 95378
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+94797, b+32)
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
	Fn1645(m, gN+65309, l, gN+2171)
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
	Fn1645(m, gL+65309, q, gL+2171)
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
	Fn1645(m, cT+65309, 144, cT+2171)
	a = m.M
	U = 0
	goto i
a4:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bv
	}
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cl, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cm = Fn1648(m, bg)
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
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, ct, hn)
	a = m.M
	if ho == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn1648(m, bh)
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
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[3])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[7])))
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
	hz = m.G15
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
	c1 = Fn1648(m, bn)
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
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, c8, hJ)
	a = m.M
	if hK == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn1648(m, bo)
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
	hV = m.G15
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
	dI = Fn1648(m, bt)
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
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[6])))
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
	h8 = m.G21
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
	aF = Fn1643(m, aE, dV, dW)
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
	ia = m.G21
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
	x = Fn1643(m, aG, d5, d6)
	a = m.M
	Fn1627(m, bz)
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
	ib = m.G12
	if x == ib {
		goto ai
	}
	ic = m.G11
	if x == ic {
		goto ai
	}
	id = m.G5
	if x != id {
		goto bR
	}
ai:
	ie = m.G12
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
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		b6 = eg
		b7 = eh
		goto T
	}
	ej = m.G11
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
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dP, h5)
	a = m.M
	if h6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dQ = Fn1648(m, bu)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[5])))
	J = Fn1638(m, ih)
	a = m.M
	if J == 0 {
		ap = bA
		aq = ek
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ij = m.G21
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
	ac = Fn1643(m, aH, ep, eq)
	a = m.M
	Fn1627(m, bD)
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[8])))
	c = Fn1754(m, ac, il)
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
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = 0
	in = m.G5
	if 1073741823 < ew {
		e = ex
		f = in
		g = ev
		goto a
	}
	ey = m.G11
	*(*int32)(unsafe.Add(a, uint32(ey))) = ew + 1
	io = m.G5
	e = ex
	f = io
	g = ey
	goto a
b4:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[3])))
	K = Fn1638(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 154
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[4])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[5])))
	L = Fn1638(m, iw)
	a = m.M
	if L == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iy = m.G21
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
	aJ = Fn1643(m, aI, eH, eI)
	a = m.M
	Fn1627(m, bG)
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
	iA = m.G21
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
	z = Fn1643(m, aK, eP, eQ)
	a = m.M
	Fn1627(m, bJ)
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
	iB = m.G12
	if z == iB {
		goto aw
	}
	iC = m.G11
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto ch
	}
aw:
	iE = m.G12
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[3])))
	N = Fn1638(m, iG)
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[6])))
	P = Fn1638(m, iW)
	a = m.M
	if P == 0 {
		j = fm
		k = c
		l = fv
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G21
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
	ad = Fn1643(m, aO, fA, fB)
	a = m.M
	Fn1627(m, bS)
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
	fs = m.G12
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		e = fr
		f = c
		g = fs
		goto a
	}
	fu = m.G12
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	e = fr
	f = c
	g = fu
	goto a
cj:
	iH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[4])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[6])))
	O = Fn1638(m, iM)
	a = m.M
	if O == 0 {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iO = m.G21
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
	aM = Fn1643(m, aL, e8, e9)
	a = m.M
	Fn1627(m, bM)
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
	iQ = m.G21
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
	B = Fn1643(m, aN, fg, fh)
	a = m.M
	Fn1627(m, bP)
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
	iR = m.G12
	if B == iR {
		goto aH
	}
	iS = m.G11
	if B == iS {
		goto aH
	}
	iT = m.G5
	if B != iT {
		goto cA
	}
aH:
	iU = m.G12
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[8])))
	d = Fn1754(m, ad, i0)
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
	fG = m.G11
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	i2 = m.G5
	if 1073741823 < fH {
		e = i2
		f = c
		g = fG
		goto a
	}
	fI = m.G11
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	i3 = m.G5
	e = i3
	f = c
	g = fI
	goto a
cE:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	Q = Fn1638(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 161
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[4])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[5])))
	R = Fn1638(m, jb)
	a = m.M
	if R == 0 {
		goto aM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = m.G21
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
	aQ = Fn1643(m, aP, fR, fS)
	a = m.M
	Fn1627(m, bV)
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
	jf = m.G21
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
	h = Fn1643(m, aR, fZ, f0)
	a = m.M
	Fn1627(m, bY)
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[3])))
	S = Fn1638(m, jl)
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
	jg = m.G12
	if h == jg {
		goto aU
	}
	jh = m.G11
	if h == jh {
		goto aU
	}
	ji = m.G5
	if h != ji {
		goto cU
	}
aU:
	jj = m.G12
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
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[4])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[6])))
	T = Fn1638(m, jr)
	a = m.M
	if T == 0 {
		ai = d
		aj = n
		ak = c
		al = gf
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jt = m.G21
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
	aT = Fn1643(m, aS, gk, gl)
	a = m.M
	Fn1627(m, b1)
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
	jv = m.G21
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
	I = Fn1643(m, aU, gt, gu)
	a = m.M
	Fn1627(m, b4)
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
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jw = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 65389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 95378
	g7 = m.G10
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a6+94797, b)
	a = m.M
d:
	gW = m.G1
	Fn1645(m, gW+65361, 172, gW+2171)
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
	hb = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[3])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[9])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[2])))
	bh = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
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
	hq = m.G21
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
	av = Fn1643(m, au, cz, cA)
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
	hs = m.G21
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
	t = Fn1643(m, aw, cJ, cK)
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
	ht = m.G12
	if t == ht {
		goto I
	}
	hu = m.G11
	if t == hu {
		goto I
	}
	hv = m.G5
	if t != hv {
		goto bc
	}
I:
	hw = m.G12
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
	hx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[2])))
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[3])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[9])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2])))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6])))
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
	hM = m.G21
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
	aA = Fn1643(m, az, de, df)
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
	hO = m.G21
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
	v = Fn1643(m, aB, do, dp)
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
	hP = m.G12
	if v == hP {
		goto R
	}
	hQ = m.G11
	if v == hQ {
		goto R
	}
	hR = m.G5
	if v != hR {
		goto bn
	}
R:
	hS = m.G12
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
	dC = m.G12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < dD {
		b6 = dB
		b7 = dC
		goto T
	}
	dE = m.G12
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
	cf = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[1])))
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
	g0 = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, be, gZ+65389)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 65389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 95378
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, a4+94797, b+32)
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
	Fn1645(m, gN+65361, l, gN+2171)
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
	Fn1645(m, gL+65361, q, gL+2171)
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
	Fn1645(m, cT+65361, 174, cT+2171)
	a = m.M
	U = 0
	goto i
a4:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bv
	}
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, cl, he)
	a = m.M
	if hf == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cm = Fn1648(m, bg)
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
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, ct, hn)
	a = m.M
	if ho == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn1648(m, bh)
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
	hT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[3])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[7])))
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
	hz = m.G15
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
	c1 = Fn1648(m, bn)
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
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, c8, hJ)
	a = m.M
	if hK == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	c9 = Fn1648(m, bo)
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
	hV = m.G15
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
	dI = Fn1648(m, bt)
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
	h2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[2])))
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[6])))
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
	h8 = m.G21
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
	aF = Fn1643(m, aE, dV, dW)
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
	ia = m.G21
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
	x = Fn1643(m, aG, d5, d6)
	a = m.M
	Fn1627(m, bz)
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
	ib = m.G12
	if x == ib {
		goto ai
	}
	ic = m.G11
	if x == ic {
		goto ai
	}
	id = m.G5
	if x != id {
		goto bR
	}
ai:
	ie = m.G12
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
	eh = m.G11
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		b6 = eg
		b7 = eh
		goto T
	}
	ej = m.G11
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
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dP, h5)
	a = m.M
	if h6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dQ = Fn1648(m, bu)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[5])))
	J = Fn1638(m, ih)
	a = m.M
	if J == 0 {
		ap = bA
		aq = ek
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ij = m.G21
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
	ac = Fn1643(m, aH, ep, eq)
	a = m.M
	Fn1627(m, bD)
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[8])))
	c = Fn1754(m, ac, il)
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
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = 0
	in = m.G5
	if 1073741823 < ew {
		e = ex
		f = in
		g = ev
		goto a
	}
	ey = m.G11
	*(*int32)(unsafe.Add(a, uint32(ey))) = ew + 1
	io = m.G5
	e = ex
	f = io
	g = ey
	goto a
b4:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[3])))
	K = Fn1638(m, iq)
	a = m.M
	if K == 0 {
		j = 0
		k = c
		l = 184
		goto b
	}
	ir = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[9])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[5])))
	L = Fn1638(m, iw)
	a = m.M
	if L == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iy = m.G21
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
	aJ = Fn1643(m, aI, eH, eI)
	a = m.M
	Fn1627(m, bG)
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
	iA = m.G21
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
	z = Fn1643(m, aK, eP, eQ)
	a = m.M
	Fn1627(m, bJ)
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
	iB = m.G12
	if z == iB {
		goto aw
	}
	iC = m.G11
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto ch
	}
aw:
	iE = m.G12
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[3])))
	N = Fn1638(m, iG)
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[6])))
	P = Fn1638(m, iW)
	a = m.M
	if P == 0 {
		j = fm
		k = c
		l = fv
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G21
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
	ad = Fn1643(m, aO, fA, fB)
	a = m.M
	Fn1627(m, bS)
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
	fs = m.G12
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		e = fr
		f = c
		g = fs
		goto a
	}
	fu = m.G12
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	e = fr
	f = c
	g = fu
	goto a
cj:
	iH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[9])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[6])))
	O = Fn1638(m, iM)
	a = m.M
	if O == 0 {
		goto az
	}
	iN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iO = m.G21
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
	aM = Fn1643(m, aL, e8, e9)
	a = m.M
	Fn1627(m, bM)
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
	iQ = m.G21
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
	B = Fn1643(m, aN, fg, fh)
	a = m.M
	Fn1627(m, bP)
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
	iR = m.G12
	if B == iR {
		goto aH
	}
	iS = m.G11
	if B == iS {
		goto aH
	}
	iT = m.G5
	if B != iT {
		goto cA
	}
aH:
	iU = m.G12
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
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[8])))
	d = Fn1754(m, ad, i0)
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
	fG = m.G11
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	i2 = m.G5
	if 1073741823 < fH {
		e = i2
		f = c
		g = fG
		goto a
	}
	fI = m.G11
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH + 1
	i3 = m.G5
	e = i3
	f = c
	g = fI
	goto a
cE:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	Q = Fn1638(m, i5)
	a = m.M
	if Q == 0 {
		j = d
		k = c
		l = 191
		goto b
	}
	i6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[9])))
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
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[5])))
	R = Fn1638(m, jb)
	a = m.M
	if R == 0 {
		goto aM
	}
	jc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jd = m.G21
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
	aQ = Fn1643(m, aP, fR, fS)
	a = m.M
	Fn1627(m, bV)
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
	jf = m.G21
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
	h = Fn1643(m, aR, fZ, f0)
	a = m.M
	Fn1627(m, bY)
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[3])))
	S = Fn1638(m, jl)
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
	jg = m.G12
	if h == jg {
		goto aU
	}
	jh = m.G11
	if h == jh {
		goto aU
	}
	ji = m.G5
	if h != ji {
		goto cU
	}
aU:
	jj = m.G12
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
	gb = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[9])))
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
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[6])))
	T = Fn1638(m, jr)
	a = m.M
	if T == 0 {
		ai = d
		aj = n
		ak = c
		al = gf
		goto k
	}
	js = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jt = m.G21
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
	aT = Fn1643(m, aS, gk, gl)
	a = m.M
	Fn1627(m, b1)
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
	jv = m.G21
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
	I = Fn1643(m, aU, gt, gu)
	a = m.M
	Fn1627(m, b4)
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
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, he, b, cJ, aN, cK, bz, cL, bA, cM, bB, cN, hf, hg, bC, cO int32
	var bD, cP, bE, cQ, aO, hh, hi, hj, hk, hl, cR, cS, bF, bG, hm, bH int32
	var bI, V, W, hn, ho, hp, hq, cT, J, aP, aQ, bJ, cU, hr, bK, hs int32
	var am, cV, cW, ht, hu, hv, bL, u, hw, hx, hy, hz, cX, cY, cZ, c0 int32
	var c1, c2, hA, bM, hB, an, c3, c4, hC, hD, hE, bN, v, hF, hG, hH int32
	var c5, c6, c7, c8, c9, k, hI, bO, K, hJ, da, bP, db, bQ, dc, hK int32
	var ao, f, g, dd, de, hL, bR, hM, ap, df, dg, hN, hO, hP, dh, w int32
	var hQ, di, hR, dj, hS, hT, s, dk, dl, hU, hV, aR, aS, dm, dn, do int32
	var dp, dq, aq, X, dr, Y, ds, dt, du, dv, dw, aT, dx, dy, dz, dA int32
	var dB, dC, Z, aU, dD, dE, dF, D, dG, aV, dH, dI, dJ, dK, dL, ar int32
	var hW, aW, L, E, hX, dM, hY, hZ, h0, h1, h2, bS, dN, bT, dO, h3 int32
	var dP, bU, dQ, h4, h5, bV, h6, aX, aY, dR, dS, aa, ab, dT, ac, bW int32
	var dU, x, e, ad, aZ, dV, h7, bX, h8, as, dW, dX, h9, ia, ib, dY int32
	var y, ic, dZ, id, d0, ie, ig, h, d1, d2, ih, ii, ij, ik, d3, il int32
	var d4, bY, d5, bZ, b0, d6, d7, b1, d8, im, at, d9, b2, b3, ea, in int32
	var eb, b4, ae, io, ip, iq, a0, b5, ec, b6, ed, ir, ee, b7, ef, is int32
	var eg, au, b8, it, a1, eh, ei, iu, iv, a2, ej, ek, el, em, en, eo int32
	var a3, a4, ep, eq, er, es, a5, et, eu, ev, ew, ex, ey, ez, iw, b9 int32
	var ix, av, eA, eB, iy, iz, iA, eC, ca, z, iB, iC, iD, iE, eD, eE int32
	var eF, eG, eH, eI, iF, iG, t, iH, cb, N, iI, eJ, cc, eK, cd, eL int32
	var iJ, a6, l, n, eM, eN, iK, ce, iL, aw, eO, eP, iM, iN, iO, cf int32
	var O, iP, eQ, iQ, eR, iR, iS, A, eS, eT, eU, iT, iU, af, ax, eV int32
	var eW, cg, ch, eX, eY, P, a7, a8, a9, iV, ba, eZ, e0, e1, e2, ay int32
	var e3, bb, e4, e5, e6, e7, e8, e9, bc, fa, fb, bd, fc, fd, F, ci int32
	var fe, ag, ff, ah, fg, B, c, fh, iW, cj, iX, az, fi, fj, iY, iZ int32
	var i0, ck, Q, i1, fk, i2, fl, i3, i4, j, fm, fn, be, i5, R, i6 int32
	var i7, i8, aA, cl, cm, fo, fp, cn, co, fq, cp, i9, cq, fr, ja, fs int32
	var cr, ft, cs, ct, fu, fv, cu, fw, jb, o, bf, jc, jd, aB, fx, fy int32
	var je, jf, bg, fz, fA, fB, fC, fD, fE, bh, bi, fF, fG, fH, fI, bj int32
	var fJ, fK, fL, fM, fN, fO, fP, jg, cv, jh, aC, fQ, fR, ji, jj, jk int32
	var fS, cw, G, jl, jm, bk, cx, fT, fU, fV, fW, fX, aD, ai, fY, cy int32
	var fZ, f0, f1, f2, f3, f4, aE, aF, f5, bl, f6, f7, f8, f9, cz, ga int32
	var gb, cA, bm, jn, cB, jo, aG, gc, gd, jp, jq, jr, ge, C, js, jt int32
	var cC, cD, gf, gg, gh, gi, gj, aH, aj, gk, aI, gl, gm, gn, gp, cE int32
	var gq, gr, cF, gs, gt, cG, gu, gv, gw, bn, gx, gy, gz, gA, gB, gC int32
	var S, T, gD, bo, gE, gF, gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO int32
	var p, q, r, bp, gP, gQ, gR, ak, al, aJ, U, H, I, bq, gS, gT int32
	var gU, gV, br, gW, gX, gY, gZ, g0, i, d, bs, g1, g2, bt, g3, g4 int32
	var bu, g5, g6, aK, bv, ju, jv, jw, bw, g7, g8, bx, g9, ha, by, hb int32
	var hc, hd, aL, aM int32
	var jx, jy int64
	_, _, _, _ = hj, iv, jf, jw
	cI = 0
	he = m.G0
	b = he - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cJ = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jy
	if l3 == cI {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto o
	}
	if aN == 0 {
		goto ao
	}
	cK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 7668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 24961
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aO+94797, b)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx == 0 {
		goto w
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto w
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto x
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto x
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	hd = m.G1
	Fn5971(m, hd+7646, 240, hd+3376)
	a = m.M
	aL = 0
	aM = b
q:
	m.G0 = aM + 112
	return aL
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bw == 0 {
		goto p
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto p
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 7668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 24961
	ju = m.G10
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, bv+94797, b+32)
	a = m.M
	goto o
bd:
	aK = W + 2
	goto g
be:
	aK = W + 3
	goto g
bf:
	aK = l2 + bG
	goto g
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[12])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[13])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if am == bJ {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	u = am
bi:
	hw = m.G12
	if u == hw {
		goto ar
	}
	hx = m.G11
	if u == hx {
		goto ar
	}
	hy = m.G5
	if u != hy {
		goto bj
	}
ar:
	hz = m.G12
	cZ = base.B2i32(u == hz)
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto as
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cZ == 0 {
		goto h
	}
	c2 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[12])))
	bM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[14])))
	hB = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hA, bM, hB)
	a = m.M
	if an == 0 {
		goto bl
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		v = an
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
	v = an
at:
	hF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF)+87)))
	if hG&16 != 0 {
		goto bm
	}
	hH = m.Env.PyObject_IsInstance(m, J, v)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto au
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if hH != 0 {
		goto av
	}
h:
	ez = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[12])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[15])))
	ix = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iw, b9, ix)
	a = m.M
	if av == 0 {
		goto bn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eA + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	z = av
bp:
	iB = m.G12
	if z == iB {
		goto aw
	}
	iC = m.G11
	if z == iC {
		goto aw
	}
	iD = m.G5
	if z != iD {
		goto bq
	}
aw:
	iE = m.G12
	eF = base.B2i32(z == iE)
br:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eI
	if eF == eI {
		goto d
	}
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+87)))
	if iG&16 == 0 {
		goto d
	}
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iH
bs:
	N = *(*int32)(unsafe.Add(a, uint32(cb)))
	if N == 0 {
		goto bt
	}
	iI = m.G5
	if N != iI {
		goto bu
	}
bt:
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if eJ != 0 {
		cb = eJ
		goto bs
	}
	cc = 0
	a6 = cc
	l = cc
	n = cc
bv:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	eN = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[12])))
	ce = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[15])))
	iL = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iK, ce, iL)
	a = m.M
	if aw == eM {
		goto bw
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eO + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	O = aw
by:
	iP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[16])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if eR == 0 {
		goto bz
	}
	iR = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	A = iR
bA:
	if A == 0 {
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	iT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iU = m.G21
	if iT == iU {
		goto bB
	}
	P = A
	a7 = eU
	a8 = -2147483645
	a9 = b + 80 | 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	iV = Fn5976(m, P, a9, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto bC
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a6
	if bb == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if n == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if l == 0 {
		i = ay
		d = b
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		i = ay
		d = b
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		i = ay
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = ay
	d = b
a:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bs == 0 {
		goto C
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto C
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
C:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bt == 0 {
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto D
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bu == 0 {
		aL = i
		aM = d
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		aL = i
		aM = d
		goto q
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		aL = i
		aM = d
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aL = i
	aM = d
	goto q
aA:
	cR = 3
	cS = l2 & cR
	if cS == cR {
		bI = l2
		goto bD
	}
	bF = b + 64 + l2<<2
	bG = 0
bE:
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hm == 0 {
		goto bf
	}
	bH = bG + 1
	if cS^bH != 3 {
		bF = bF + 4
		bG = bH
		goto bE
	}
	bI = l2 + bH
bD:
	if uint32(l2) < 3 {
		goto r
	}
	V = b + 64 + bI<<2
	W = bI
bF:
	hn = *(*int32)(unsafe.Add(a, uint32(V)))
	if hn == 0 {
		aK = W
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ho != 0 {
		goto bG
	}
	aK = W + 1
	goto g
ba:
	hk = m.G1
	hl = Fn6072(m, l3, cK, b+80, b+64, l2, aN, hk+7668)
	a = m.M
	if hl < 0 {
		goto o
	}
	goto aA
ao:
	if l2 != 3 {
		goto bc
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	goto r
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cN {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cN + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	hf = m.G1
	hg = Fn6072(m, l3, cK, b+80, b+64, l2, aN, hf+7668)
	a = m.M
	if hg < 0 {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aA
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cM {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	goto ap
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cL {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cL + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto aq
bG:
	hp = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if hp == 0 {
		goto bd
	}
	hq = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if hq == 0 {
		goto be
	}
	cT = W + 4
	if cT != 3 {
		V = V + 16
		W = cT
		goto bF
	}
	goto r
j:
	bq = *(*int32)(unsafe.Add(a, uint32(U)+104))
	if bq == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if I == 0 {
		goto F
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto F
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	br = *(*int32)(unsafe.Add(a, uint32(U)+100))
	if br == 0 {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	if H == 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gY {
		goto H
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gZ
	if gZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	g0 = m.G1
	Fn5971(m, g0+7646, aJ, g0+3376)
	a = m.M
	i = 0
	d = U
	goto a
e:
	aJ = ak
	U = b
	H = 0
	I = al
	goto j
aB:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	ak = 249
	al = gR
	goto e
aC:
	ak = 249
	al = 0
	goto e
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	bL = Fn5983(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if bL == 0 {
		goto aC
	}
	u = bL
	goto bi
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp == 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gP {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gQ
	if gQ != 0 {
		aJ = p
		U = b
		H = q
		I = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aJ = p
	U = b
	H = q
	I = r
	goto j
bj:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bk
	}
	p = 249
	q = cX
	r = 0
	goto c
aD:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	p = gL
	q = gM
	r = gO
	goto c
s:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = ao
	if bo == 0 {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gE {
		goto I
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gF
	if gF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto J
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gH
	if gH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cH = 0
	if f == cH {
		p = S
		q = cH
		r = T
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		p = S
		q = cH
		r = T
		goto c
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	gK = 0
	if gJ != 0 {
		p = S
		q = gK
		r = T
		goto c
	}
	gL = S
	gM = gK
	gN = f
	gO = T
	goto aD
t:
	bm = m.G1
	Fn5971(m, bm+7646, 251, bm+3376)
	a = m.M
	Fn5972(m, k, b+108, b+100, b+104)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[12])))
	cB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	jo = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cB, jo)
	a = m.M
	if aG == 0 {
		goto bO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gc {
		C = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc + 1
	C = aG
aE:
	js = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jt = m.G21
	if js == jt {
		goto bP
	}
	gj = -2147483645
	aH = C
	aj = 0
	gk = c9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aI = Fn5976(m, aH, gk, gj)
	a = m.M
	if aj == 0 {
		goto K
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto K
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gn {
		goto aF
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp
	if gp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	if aI == 0 {
		goto L
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto aG
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr
	if gr != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aG:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gs = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aH:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gu = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gu {
		goto aI
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gv
	if gv != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aI:
	gw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = ao
	if bn == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if f == 0 {
		i = aI
		d = b
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		i = aI
		d = b
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		i = aI
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = aI
	d = b
	goto a
aJ:
	S = 260
	T = 0
	goto s
bl:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bR
	}
	hC = m.G15
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_GivenExceptionMatches(m, c4, hD)
	a = m.M
	if hE == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bN = Fn5983(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	if bN == 0 {
		goto aC
	}
	v = bN
	goto at
av:
	c9 = b + 80 | 4
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(k)+92))
	bO = hI
bS:
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	if K == 0 {
		goto bT
	}
	hJ = m.G5
	if K != hJ {
		goto bU
	}
bT:
	da = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if da != 0 {
		bO = da
		goto bS
	}
	bP = 0
	ao = bP
	f = bP
	g = bP
bV:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[12])))
	bR = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[13])))
	hM = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bR, hM)
	a = m.M
	if ap == dd {
		goto bW
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		w = ap
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = df + 1
	w = ap
aK:
	hQ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[18])))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dj == 0 {
		goto bX
	}
	hS = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, w, di)
	a = m.M
	s = hS
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s == 0 {
		dF = w
		goto aL
	}
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	hU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hV = m.G21
	if hU == hV {
		goto bZ
	}
	dq = -2147483645
	aq = s
	X = 0
	dr = c9
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = Fn5976(m, aq, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if X == 0 {
		goto O
	}
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto aN
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	if Y == 0 {
		goto b1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ao
	if aT == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	if f == 0 {
		i = Y
		d = b
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		i = Y
		d = b
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC != 0 {
		i = Y
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = Y
	d = b
	goto a
bm:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aO
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto av
bU:
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = db + 1
b2:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dc + 1
b3:
	hK = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	ao = K
	f = hK
	g = bQ
	goto bV
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == dG {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if D == dJ {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+88))
	hW = m.G28
	if ar != 0 {
		goto b4
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	dR = aW
b5:
	dS = 0
	x = dR
	e = dS
	ad = dS
	aZ = 1
T:
	dV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[12])))
	bX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[13])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bX, h8)
	a = m.M
	if as == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		y = as
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dW + 1
	y = as
aP:
	ic = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[19])))
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d0 == 0 {
		goto b7
	}
	ie = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, y, dZ)
	a = m.M
	h = ie
b8:
	if h != 0 {
		goto b9
	}
	S = 260
	T = y
	goto s
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	D = dF
	goto k
aQ:
	dF = 0
	goto aL
bW:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ca
	}
	hN = m.G15
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dg, hO)
	a = m.M
	if hP == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dh = Fn5983(m, bR)
	a = m.M
	if dh == 0 {
		goto aQ
	}
	w = dh
	goto aK
bX:
	hT = m.Env.PyObject_GetAttr(m, w, di)
	a = m.M
	s = hT
	goto bY
bZ:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dn {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dn + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto aR
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aR:
	dq = 4
	aq = aS
	X = aR
	dr = b + 80
	goto b0
b1:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == Z {
		D = Z
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dD {
		D = Z
		goto k
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dE
	if dE != 0 {
		D = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	D = Z
	goto k
aS:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dT + 1
cd:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bW = 0
	if ac != 0 {
		goto ce
	}
	x = 0
	e = ab
	ad = aa
	aZ = bW
	goto T
cf:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	aa = ar
	goto aS
b4:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	E = *(*int32)(unsafe.Add(a, uint32(hW)))
	if L == E {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hX)+84))
	if dM&67108864 == 0 {
		goto cg
	}
	hY = Fn5984(m, L, E)
	a = m.M
	bV = hY
aT:
	if bV != 0 {
		goto t
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	aX = h6
ch:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	if aX != 0 {
		aa = aX
		goto aS
	}
	dR = aY
	goto b5
cg:
	hZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	if -1 < h0 {
		goto u
	}
	if -1 < dM {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if h1&1073741824 == 0 {
		goto u
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if h2&64 == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bS == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dN < 1 {
		goto cf
	}
	bT = bS + 16
	dO = dN
cj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if h3 == E {
		goto t
	}
	dP = dO + -1
	if dP == 0 {
		aX = ar
		goto ch
	}
	bT = bT + 4
	dO = dP
	goto cj
u:
	h5 = m.Env.PyErr_GivenExceptionMatches(m, L, E)
	a = m.M
	bV = h5
	goto aT
ci:
	bU = L
ck:
	if bU == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dQ == E {
		goto t
	}
	bU = dQ
	goto ck
cl:
	h4 = m.G18
	bV = base.B2i32(E == h4)
	goto aT
ce:
	dU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dU {
		x = ac
		e = ab
		ad = aa
		aZ = bW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU + 1
	x = ac
	e = ab
	ad = aa
	aZ = bW
	goto T
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cm
	}
	h9 = m.G15
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dX, ia)
	a = m.M
	if ib == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	dY = Fn5983(m, bX)
	a = m.M
	if dY == 0 {
		goto aJ
	}
	y = dY
	goto aP
b7:
	ig = m.Env.PyObject_GetAttr(m, y, dZ)
	a = m.M
	h = ig
	goto b8
b9:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aU
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aU:
	if e == h {
		a1 = 1
		goto U
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto V
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ij&64 == 0 {
		goto V
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	if -1 < d3 {
		goto aV
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if il&64 == 0 {
		goto aV
	}
	d4 = 1
	if e == h {
		at = d4
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bY == 0 {
		goto cn
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if 1 <= d5 {
		goto co
	}
	d9 = 0
cp:
	a1 = d9
U:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eh {
		goto aW
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ei
	if ei != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	if aZ != 0 {
		goto aX
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if iu == x {
		goto aX
	}
	iv = m.Env.PyException_SetTraceback(m, ad, x)
	a = m.M
aX:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ad
	if a2 == 0 {
		goto W
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ej {
		goto W
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ek
	if ek != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if e == 0 {
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto X
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a1 != 0 {
		goto cq
	}
	S = 251
	T = a3
	goto s
V:
	it = m.Env.PyErr_GivenExceptionMatches(m, e, h)
	a = m.M
	a1 = it
	goto U
aV:
	if d3&67108864 == 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= b2 {
		goto cr
	}
	b8 = 0
aY:
	a1 = b8
	goto U
l:
	d9 = at
	goto cp
cn:
	b1 = e
cs:
	if b1 == 0 {
		goto ct
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	if d8 != h {
		b1 = d8
		goto cs
	}
	at = d4
	goto l
co:
	bZ = bY + 16
	b0 = d5 + -1
cu:
	d6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d7 = base.B2i32(d6 == h)
	if d6 == h {
		at = d7
		goto l
	}
	if b0 != 0 {
		bZ = bZ + 4
		b0 = b0 + -1
		goto cu
	}
	at = d7
	goto l
ct:
	im = m.G18
	at = base.B2i32(h == im)
	goto l
cr:
	b3 = h + 16
	ea = b2
cv:
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if e == in {
		goto cw
	}
	eb = ea + -1
	if eb != 0 {
		b3 = b3 + 4
		ea = eb
		goto cv
	}
	b4 = 0
cx:
	ae = *(*int32)(unsafe.Add(a, uint32(h+16+b4<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+84))
	if -1 < ip {
		goto m
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if iq&64 == 0 {
		goto m
	}
	a0 = 1
	if e == ae {
		au = a0
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if b5 == 0 {
		goto cy
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if ec < 1 {
		goto m
	}
	b6 = b5 + 16
	ed = ec
cz:
	ir = *(*int32)(unsafe.Add(a, uint32(b6)))
	if ir == ae {
		au = a0
		goto n
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	b6 = b6 + 4
	ed = ee
	goto cz
cw:
	b8 = 1
	goto aY
n:
	b8 = au
	goto aY
cA:
	au = 0
	goto n
m:
	eg = b4 + 1
	if eg != b2 {
		b4 = eg
		goto cx
	}
	goto cA
cy:
	b7 = e
cB:
	if b7 == 0 {
		goto cC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b7)+128))
	if ef != ae {
		b7 = ef
		goto cB
	}
	au = a0
	goto n
cC:
	is = m.G18
	if ae == is {
		au = a0
		goto n
	}
	goto m
cq:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = ep
	if a4 == ep {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	es = *(*int32)(unsafe.Add(a, uint32(k)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ao
	if a5 == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if g == 0 {
		goto ab
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if f == 0 {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto h
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bn:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aZ
	}
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eB, iz)
	a = m.M
	if iA != 0 {
		goto cD
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eC
	ak = 263
	al = eC
	goto e
aZ:
	ca = Fn5983(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ca
	if ca != 0 {
		z = ca
		goto bp
	}
	ak = 263
	al = 0
	goto e
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
bq:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if eD <= eE {
		eF = eE
		goto br
	}
	p = 263
	q = eD
	r = 0
	goto c
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a6
	if bl == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ac:
	if n == 0 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cz = 0
	if l == cz {
		p = aE
		q = aF
		r = cz
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ga {
		p = aE
		q = aF
		r = cz
		goto c
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gb
	cA = 0
	if gb == cA {
		gL = aE
		gM = aF
		gN = l
		gO = cA
		goto aD
	}
	p = aE
	q = aF
	r = cA
	goto c
ae:
	aE = 266
	aF = F
	goto a0
d:
	fP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[12])))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[17])))
	jh = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cv, jh)
	a = m.M
	if aC == 0 {
		goto cE
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fQ + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	G = aC
cG:
	jl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jm = m.G21
	if jl == jm {
		goto cH
	}
	fX = b + 80 | 4
	aD = G
	ai = 0
	fY = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cy = Fn5976(m, aD, fX, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	if ai == 0 {
		goto af
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fZ {
		goto af
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f0
	if f0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	f1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f3
	if cy != 0 {
		i = cy
		d = b
		goto a
	}
	f4 = f3
cJ:
	ak = 273
	al = f4
	goto e
bu:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eK + 1
cK:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eL {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eL + 1
cL:
	iJ = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	a6 = N
	l = iJ
	n = cd
	goto bv
f:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	if F != 0 {
		goto cM
	}
	fe = 0
	B = fe
	c = fe
ag:
	fh = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[12])))
	cj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[15])))
	iX = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cj, iX)
	a = m.M
	if az == 0 {
		goto cN
	}
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fi {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fi + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Q = az
cP:
	i1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[20])))
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fl == 0 {
		goto cQ
	}
	i3 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Q, fk)
	a = m.M
	j = i3
cR:
	if j == 0 {
		goto ae
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto a2
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	i5 = m.G28
	if c == j {
		aB = be
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(i5)))
	if c == R {
		aB = be
		goto v
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto a3
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i8&64 == 0 {
		goto a3
	}
	if R == 0 {
		goto cS
	}
	aA = 1
	if c == R {
		o = aA
		goto b
	}
	if c == j {
		o = aA
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cl != 0 {
		goto cT
	}
	cm = c
cU:
	if cm == 0 {
		goto cV
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fo != R {
		cm = fo
		goto cU
	}
	o = aA
b:
	bf = o
ah:
	aB = base.B2i32(bf == 0)
v:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto a4
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if F == 0 {
		goto a5
	}
	je = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if je == B {
		goto a5
	}
	jf = m.Env.PyException_SetTraceback(m, F, B)
	a = m.M
a5:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = F
	if bg == 0 {
		goto ai
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if B == 0 {
		goto ak
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	if aB == bh {
		goto cW
	}
	aE = 265
	aF = bh
	goto a0
bw:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cX
	}
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eP, iN)
	a = m.M
	if iO == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	cf = Fn5983(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if cf == 0 {
		goto f
	}
	O = cf
	goto by
bz:
	iS = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	A = iS
	goto bA
i:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bd == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
bB:
	af = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eV + 1
cY:
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eW + 1
cZ:
	cg = 4
	ch = b + 80
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		P = ax
		a7 = af
		a8 = cg
		a9 = ch
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	P = ax
	a7 = af
	a8 = cg
	a9 = ch
	goto y
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fa {
		goto i
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fb
	if fb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto i
cM:
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ff = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ff {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ff + 1
c0:
	ah = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		B = 0
		c = ag
		goto ag
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fg {
		B = ah
		c = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg + 1
	B = ah
	c = ag
	goto ag
cN:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto a6
	}
	iY = m.G15
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, fj, iZ)
	a = m.M
	if i0 != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ae
a6:
	ck = Fn5983(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		goto ae
	}
	Q = ck
	goto cP
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
cQ:
	i4 = m.Env.PyObject_GetAttr(m, Q, fk)
	a = m.M
	j = i4
	goto cR
a3:
	jc = m.Env.PyErr_GivenExceptionMatches(m, c, R)
	a = m.M
	if jc != 0 {
		aB = be
		goto v
	}
	jd = m.Env.PyErr_GivenExceptionMatches(m, c, j)
	a = m.M
	aB = base.B2i32(jd == 0)
	goto v
cS:
	fs = 1
	if c == j {
		o = fs
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cr == 0 {
		goto c2
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= ft {
		goto c3
	}
	bf = 0
	goto ah
cV:
	i9 = m.G18
	if R == i9 {
		o = aA
		goto b
	}
	cq = c
c4:
	if cq == 0 {
		goto c5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fr != j {
		cq = fr
		goto c4
	}
	o = aA
	goto b
cT:
	fp = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if !(1 <= fp) {
		bf = 0
		goto ah
	}
	cn = cl + 16
	co = fp + -1
c6:
	fq = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = base.B2i32(fq == R) | base.B2i32(fq == j)
	if cp != 0 {
		o = cp
		goto b
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto c6
	}
	o = cp
	goto b
c5:
	ja = m.G18
	bf = base.B2i32(j == ja)
	goto ah
c2:
	cu = c
c7:
	if cu == 0 {
		goto c8
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fw != j {
		cu = fw
		goto c7
	}
	o = fs
	goto b
c3:
	cs = cr + 16
	ct = ft + -1
c9:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)))
	fv = base.B2i32(fu == j)
	if fu == j {
		o = fv
		goto b
	}
	if ct != 0 {
		cs = cs + 4
		ct = ct + -1
		goto c9
	}
	o = fv
	goto b
c8:
	jb = m.G18
	o = base.B2i32(j == jb)
	goto b
cW:
	bi = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = fF
	if bi == fF {
		goto al
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = a6
	if bj == 0 {
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
am:
	if n == 0 {
		goto an
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if l == 0 {
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
cE:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a7
	}
	ji = m.G15
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, fR, jj)
	a = m.M
	if jk != 0 {
		goto da
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	f4 = fS
	goto cJ
a7:
	cw = Fn5983(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	if cw != 0 {
		G = cw
		goto cG
	}
	ak = 273
	al = 0
	goto e
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cH:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fT {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fT + 1
db:
	fU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bk
	fV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fV {
		goto a8
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	fX = b + 80
	aD = bk
	ai = cx
	fY = 4
	goto cI
L:
	S = 259
	T = 0
	goto s
bO:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto dd
	}
	jp = m.G15
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, gd, jq)
	a = m.M
	if jr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	ge = Fn5983(m, cB)
	a = m.M
	if ge == 0 {
		goto L
	}
	C = ge
	goto aE
bP:
	cC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gf {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gf + 1
de:
	gg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gg + 1
df:
	gh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gh {
		goto a9
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gi
	if gi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	gj = 4
	aH = cC
	aj = cD
	gk = b + 80
	goto bQ
}
func Fn6103(m *base.Module, l0 int32) int32 {
	a := m.M
	var e3, i, e4, ak, e5, e6, e7, al, am, H, Q, an, ao, ap, aq, ar int32
	var as, R, e8, e9, fa, fb, S, at, T, au, fc, av, U, fd, aw, fe int32
	var ax, ay, az, aA, V, aB, aC, W, I, X, Y, aD, ff, aE, aF, J int32
	var fg, K, fh, aG, aH, aI, Z, aJ, L, z, fi, aK, fj, aL, aa, fk int32
	var fl, fm, aM, fn, A, N, ab, fo, fp, fq, fr, fs, ac, ft, aN, aO int32
	var fu, fv, aP, B, aQ, aR, aS, aT, fw, fx, aU, fy, fz, fA, fB, ad int32
	var fC, fD, fE, fF, ae, fG, fH, aV, fI, fJ, n, af, fK, fL, fM, C int32
	var fN, fO, aW, t, ag, aX, fP, fQ, fR, aY, aZ, a0, fS, fT, q, a1 int32
	var fU, fV, u, a2, fW, fX, fY, a3, a4, a5, a6, a7, fZ, f0, v, a8 int32
	var a9, f1, f2, f3, ba, bb, D, f4, f5, f6, f7, p, f8, f9, ah, bc int32
	var bd, be, ga, gb, gc, bf, bg, g, bh, h, bi, gd, ge, gf, bj, bk int32
	var gg, gh, gi, bl, bm, gj, gk, gl, bn, bo, gm, gn, gp, bp, bq, gq int32
	var gr, gs, br, bs, gt, gu, gv, bt, bu, gw, gx, gy, bv, bw, gz, gA int32
	var gB, bx, by, gC, gD, gE, bz, bA, gF, gG, gH, bB, bC, gI, gJ, gK int32
	var bD, bE, gL, gM, gN, bF, bG, gO, gP, gQ, bH, bI, gR, gS, gT, bJ int32
	var bK, gU, gV, gW, bL, bM, gX, gY, gZ, bN, bO, g0, g1, g2, bP, bQ int32
	var g3, g4, g5, bR, bS, g6, g7, g8, bT, bU, g9, ha, hb, bV, bW, hc int32
	var hd, he, bX, bY, hf, hg, hh, bZ, b0, hi, hj, hk, b1, b2, hl, hm int32
	var hn, b3, b4, ho, hp, hq, b5, b6, hr, hs, ht, b7, b8, hu, hv, hw int32
	var b9, ca, hx, hy, hz, cb, cc, hA, hB, hC, cd, ce, hD, hE, hF, cf int32
	var cg, hG, hH, hI, ch, ci, hJ, hK, hL, cj, ck, hM, hN, hO, cl, cm int32
	var hP, hQ, hR, cn, co, hS, hT, hU, cp, cq, cr, b, f, hV, hW, hX int32
	var cs, hY, hZ, h0, ct, h1, h2, h3, cu, h4, h5, h6, cv, h7, h8, h9 int32
	var cw, ia, ib, ic, cx, id, ie, ig, cy, ih, ii, ij, cz, ik, il, im int32
	var cA, in, io, ip, cB, iq, ir, is, cC, it, iu, iv, cD, iw, ix, iy int32
	var cE, iz, iA, iB, cF, iC, iD, iE, cG, iF, iG, iH, cH, iI, iJ, iK int32
	var cI, iL, iM, iN, cJ, iO, iP, iQ, cK, iR, iS, iT, cL, iU, iV, iW int32
	var cM, iX, iY, iZ, cN, i0, i1, i2, cO, i3, i4, i5, cP, i6, i7, i8 int32
	var cQ, i9, ja, jb, cR, jc, jd, je, cS, jf, jg, jh, cT, ji, jj, jk int32
	var cU, jl, jm, jn, cV, jo, jp, jq, cW, jr, js, jt, cX, ju, jv, jw int32
	var cY, jx, jy, jz, cZ, jA, jB, jC, c0, jD, jE, jF, c1, jG, jH, jI int32
	var c2, jJ, jK, jL, c3, jM, jN, jO, c4, jP, jQ, jR, c5, jS, jT, jU int32
	var c6, jV, jW, jX, c7, jY, jZ, j0, c8, j1, j2, j3, c9, j4, j5, j6 int32
	var da, j7, j8, j9, db, ka, kb, kc, dc, kd, ke, kf, dd, kg, kh, ki int32
	var de, kj, kk, kl, df, km, kn, ko, dg, kp, kq, kr, dh, ks, kt, ku int32
	var di, kv, kw, kx, dj, ky, kz, kA, dk, kB, kC, kD, dl, kE, kF, kG int32
	var dm, kH, kI, kJ, dn, kK, kL, kM, do, kN, kO, kP, dp, kQ, kR, kS int32
	var dq, kT, kU, kV, dr, kW, kX, kY, ds, kZ, k0, k1, dt, k2, k3, k4 int32
	var du, k5, k6, k7, dv, k8, k9, la, dw, lb, lc, ld, dx, le, lf, lg int32
	var dy, lh, li, lj, dz, lk, ll, lm, dA, ln, lo, lp, dB, lq, lr, ls int32
	var dC, lt, lu, lv, dD, lw, lx, ly, dE, lz, lA, lB, dF, lC, lD, lE int32
	var dG, lF, lG, lH, dH, lI, lJ, lK, dI, lL, lM, lN, dJ, lO, lP, lQ int32
	var dK, lR, lS, lT, dL, lU, lV, lW, dM, lX, lY, lZ, dN, l1, l2, l3 int32
	var dO, l4, l5, l6, dP, l7, l8, l9, dQ, ma, mb, mc, dR, md, me, mf int32
	var dS, mg, mh, mi, dT, mj, mk, ml, dU, mm, mn, mo, dV, mp, mq, mr int32
	var dW, ms, mt, mu, dX, mv, mw, mx, dY, my, mz, mA, dZ, mB, mC, mD int32
	var d0, mE, mF, mG, d1, mH, mI, mJ, d2, mK, mL, mM, d3, mN, mO, mP int32
	var d4, mQ, mR, mS, d5, mT, mU, mV, d6, mW, mX, mY, d7, mZ, m0, m1 int32
	var d8, m2, m3, m4, d9, m5, m6, m7, ea, m8, m9, na, eb, nb, nc, nd int32
	var ec, ne, nf, ng, ed, nh, ni, nj, ee, nk, nl, nm, ef, nn, no, np int32
	var eg, nq, nr, ns, eh, nt, nu, nv, ei, nw, nx, ny, ej, nz, nA, nB int32
	var ek, nC, nD, nE, el, nF, nG, nH, em, nI, nJ, nK, en, nL, nM, nN int32
	var eo, nO, nP, nQ, ep, nR, nS, nT, eq, nU, nV, nW, er, nX, nY, nZ int32
	var es, n0, n1, n2, et, eu, n3, n4, n5, ev, ew, E, n6, n7, n8, n9 int32
	var r, oa, ex, ey, ob, oc, od, ez, eA, F, oe, of, o, og, eB, oh int32
	var eC, oi, oj, w, O, eD, ok, ol, x, eE, eF, eG, eH, om, on, oo int32
	var eI, eJ, G, op, oq, or, os, s, ot, eK, eL, ou, ov, ow, eM, eN int32
	var y, eO, eP, ox, oy, oz, eQ, eR, eS, l, e, c, d, eT, eU, eV int32
	var eW, eX, j, k, oA, eY, oB, oC, ai, eZ, P, oD, e0, e1, oE, oF int32
	var oG, oH, oI, oJ, e2, aj int32
	_, _, _, _ = fc, f8, oa, ot
	e3 = m.G0
	i = e3 - 256
	m.G0 = i
	e4 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[21])))
	if ak == 0 {
		goto x
	}
	if ak != l0 {
		goto y
	}
	aj = 0
f:
	m.G0 = i + 256
	return aj
x:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < al {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + 1
z:
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[22]))) = H
	Q = 0
	if H != 0 {
		goto A
	}
	j = Q
	k = 1
b:
	oA = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[21])))
	if eY == 0 {
		goto B
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[22])))
	if j^1|base.B2i32(oC == 0) != 0 {
		P = eY
		goto C
	}
	ai = m.G1
	Fn6114(m, ai+45633, k, ai+3938)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	if eZ == 0 {
		goto e
	}
	P = eZ
C:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[21]))) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
e:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[21])))
	if oJ != 0 {
		goto D
	}
	e2 = -1
E:
	aj = e2
	goto f
y:
	e5 = m.G1
	e6 = m.G6
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetString(m, e7, e5+92250)
	a = m.M
	aj = -1
	goto f
A:
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
F:
	ao = m.G1
	ap = m.Env.PyImport_AddModuleRef(m, ao+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[23]))) = ap
	if ap == 0 {
		j = Q
		k = 1
		goto b
	}
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[24]))) = ar
	if ar == 0 {
		j = Q
		k = 1
		goto b
	}
	as = 0
	R = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23])))
	fa = m.Env.PyObject_SetAttrString(m, e8, R+76223, e9)
	a = m.M
	if !(as <= fa) {
		j = as
		k = 1
		goto b
	}
	fb = m.G7
	S = *(*int32)(unsafe.Add(a, uint32(fb)))
	if S&-65536 == 51314688 {
		goto G
	}
	at = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(S) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(S)>>(uint(at)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T + 45638
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T + 49329
	au = i + 48
	fc = m.Env.PyOS_snprintf(m, au, int32(200), T+66380, i+at)
	a = m.M
	av = 1
	U = 0
	fd = m.Env.PyErr_WarnEx(m, U, au, av)
	a = m.M
	if fd < U {
		j = U
		k = av
		goto b
	}
G:
	aw = 0
	fe = m.G1
	ax = m.Env.PyTuple_New(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[25]))) = ax
	if ax == 0 {
		j = aw
		k = 1
		goto b
	}
	ay = 0
	az = m.G1
	aA = m.Env.PyBytes_FromStringAndSize(m, az+95378, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26]))) = aA
	if aA == 0 {
		j = ay
		k = 1
		goto b
	}
	V = 0
	aB = m.G1
	aC = m.Env.PyUnicode_FromStringAndSize(m, aB+95378, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[27]))) = aC
	if aC == V {
		j = V
		k = 1
		goto b
	}
	W = 0
	I = W
	X = W
	Y = W
H:
	aD = m.G1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aD+297360+I))))
	aE = ff & 63
	aF = 0
	J = m.Env.PyUnicode_DecodeUTF8(m, aD+297728+X, aE, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = J
	if J == aF {
		K = J
		goto g
	}
	if uint32(Y) < 42 {
		K = J
		goto g
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(i)+48))
	K = fg
g:
	if K == 0 {
		goto h
	}
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh+863412+I+128))) = K
	aG = X + aE
	aH = Y + 1
	if aH != 90 {
		I = I + 4
		X = aG
		Y = aH
		goto H
	}
	aI = m.G1
	Z = aI + 297728 + aG
	aJ = m.Env.PyBytes_FromStringAndSize(m, Z, int32(231))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[28]))) = aJ
	L = 1
	z = 0
	if aJ == z {
		j = z
		k = L
		goto b
	}
	fi = m.G1
	aK = m.Env.PyBytes_FromStringAndSize(m, Z+231, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[29]))) = aK
	if aK == 0 {
		j = z
		k = L
		goto b
	}
	fj = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, Z+263, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[30]))) = aL
	if aL == 0 {
		j = z
		k = L
		goto b
	}
	aa = 128
I:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+863412+aa)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		j = z
		k = L
		goto b
	}
	aM = aa + 4
	if aM != 500 {
		aa = aM
		goto I
	}
	fn = m.G1
	A = 0
	N = -520
	ab = fn + 298580
J:
	if 29 < uint32(A) {
		goto K
	}
	fo = m.G1
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo+298608+A))))
	ac = fp
i:
	ft = m.G1
	aN = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft+863412+N+1020))) = aN
	if aN == 0 {
		goto h
	}
	aO = N + 4
	if aO != 0 {
		A = A + 1
		N = aO
		ab = ab + 2
		goto J
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto d
	}
	fv = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	aP = 1
	B = m.Env.PyTuple_Pack(m, aP, i)
	a = m.M
	if B == 0 {
		goto L
	}
	aQ = m.G1
	aR = Fn6104(m, 0, aQ+727232, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[31]))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		aU = aR
		goto M
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[31])))
	aU = fx
M:
	if aU != 0 {
		goto j
	}
L:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto j
	}
	j = aP
	k = 1
	goto b
h:
	j = 0
	k = 1
	goto b
K:
	if !(61 < uint32(A)) {
		fq = int32(*(*int16)(unsafe.Add(a, uint32(ab))))
		ac = fq
		goto i
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr+298704+N+272)))
	ac = fs
	goto i
d:
	eX = 1
	j = eX
	k = eX
	goto b
j:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		goto d
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[32])))
	if fB == 0 {
		goto O
	}
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	fF = m.Env.PyObject_SetAttr(m, fC, fD, fE)
	a = m.M
	if fF < 0 {
		goto d
	}
O:
	ae = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	fG = m.G1
	fH = m.Env.PyDict_GetItemString(m, ae, fG+45638)
	a = m.M
	if fH != 0 {
		goto P
	}
	aV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	fJ = m.Env.PyDict_SetItemString(m, ae, aV+45638, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
P:
	n = m.G1
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38]))) = n + 863852
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = n + 863816
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40]))) = n + 863808
	fK = Fn6105(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn6106(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn6107(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	C = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[41])))
	aW = 0
	t = Fn6108(m, fO, aW, aW)
	a = m.M
	if t == 0 {
		j = C
		k = 5
		goto b
	}
	ag = 0
	aX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[42])))
	fR = m.Env.PyDict_SetItem(m, fP, fQ, t)
	a = m.M
	if ag <= fR {
		goto Q
	}
	e = t
	c = 5
	d = ag
a:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		j = C
		k = c
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eV {
		j = C
		k = c
		goto b
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eW
	if eW != 0 {
		j = C
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = C
	k = c
	goto b
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a0 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[44])))
	q = Fn6108(m, fT, i+48, 1)
	a = m.M
	if q != 0 {
		goto R
	}
	l = 6
c:
	j = 1
	k = l
	goto b
R:
	a1 = 6
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[43])))
	u = Fn6109(m, q, fV)
	a = m.M
	if u == 0 {
		e = q
		c = a1
		d = ag
		goto a
	}
	a2 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[22])))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
	fY = m.Env.PyDict_SetItem(m, fW, fX, u)
	a = m.M
	if !(0 <= fY) {
		e = q
		c = a1
		d = u
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	a7 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = f0
	v = Fn6110(m, i+48, 2)
	a = m.M
	if v == 0 {
		l = 9
		goto c
	}
	a8 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	f3 = m.Env.PyDict_SetItem(m, f1, f2, v)
	a = m.M
	if !(a8 <= f3) {
		e = v
		c = 9
		d = a8
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	D = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	p = Fn6111(m, D+727184, f4, f5, f6, f7)
	a = m.M
	if p == 0 {
		l = 12
		goto c
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	f9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ah
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
S:
	bd = 0
	be = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[22])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[46])))
	gc = m.Env.PyDict_SetItem(m, ga, gb, p)
	a = m.M
	if !(bd <= gc) {
		e = p
		c = 12
		d = bd
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	g = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if g == 0 {
		l = 31
		goto c
	}
	bh = 0
	h = 31
	bi = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[52])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[53])))
	gf = m.Env.PyDict_SetItem(m, g, gd, ge)
	a = m.M
	if gf < bh {
		e = g
		c = h
		d = bh
		goto a
	}
	bj = 0
	bk = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[54])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	gi = m.Env.PyDict_SetItem(m, g, gg, gh)
	a = m.M
	if gi < bj {
		e = g
		c = h
		d = bj
		goto a
	}
	bl = 0
	bm = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[57])))
	gl = m.Env.PyDict_SetItem(m, g, gj, gk)
	a = m.M
	if gl < bl {
		e = g
		c = h
		d = bl
		goto a
	}
	bn = 0
	bo = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[58])))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[59])))
	gp = m.Env.PyDict_SetItem(m, g, gm, gn)
	a = m.M
	if gp < bn {
		e = g
		c = h
		d = bn
		goto a
	}
	bp = 0
	bq = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[60])))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[61])))
	gs = m.Env.PyDict_SetItem(m, g, gq, gr)
	a = m.M
	if gs < bp {
		e = g
		c = h
		d = bp
		goto a
	}
	br = 0
	bs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[62])))
	gu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[63])))
	gv = m.Env.PyDict_SetItem(m, g, gt, gu)
	a = m.M
	if gv < br {
		e = g
		c = h
		d = br
		goto a
	}
	bt = 0
	bu = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[64])))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65])))
	gy = m.Env.PyDict_SetItem(m, g, gw, gx)
	a = m.M
	if gy < bt {
		e = g
		c = h
		d = bt
		goto a
	}
	bv = 0
	bw = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[66])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[67])))
	gB = m.Env.PyDict_SetItem(m, g, gz, gA)
	a = m.M
	if gB < bv {
		e = g
		c = h
		d = bv
		goto a
	}
	bx = 0
	by = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[68])))
	gD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[69])))
	gE = m.Env.PyDict_SetItem(m, g, gC, gD)
	a = m.M
	if gE < bx {
		e = g
		c = h
		d = bx
		goto a
	}
	bz = 0
	bA = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[70])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[71])))
	gH = m.Env.PyDict_SetItem(m, g, gF, gG)
	a = m.M
	if gH < bz {
		e = g
		c = h
		d = bz
		goto a
	}
	bB = 0
	bC = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[72])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[73])))
	gK = m.Env.PyDict_SetItem(m, g, gI, gJ)
	a = m.M
	if gK < bB {
		e = g
		c = h
		d = bB
		goto a
	}
	bD = 0
	bE = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[74])))
	gM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[75])))
	gN = m.Env.PyDict_SetItem(m, g, gL, gM)
	a = m.M
	if gN < bD {
		e = g
		c = h
		d = bD
		goto a
	}
	bF = 0
	bG = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[76])))
	gP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[77])))
	gQ = m.Env.PyDict_SetItem(m, g, gO, gP)
	a = m.M
	if gQ < bF {
		e = g
		c = h
		d = bF
		goto a
	}
	bH = 0
	bI = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[78])))
	gS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79])))
	gT = m.Env.PyDict_SetItem(m, g, gR, gS)
	a = m.M
	if gT < bH {
		e = g
		c = h
		d = bH
		goto a
	}
	bJ = 0
	bK = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[80])))
	gV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[81])))
	gW = m.Env.PyDict_SetItem(m, g, gU, gV)
	a = m.M
	if gW < bJ {
		e = g
		c = h
		d = bJ
		goto a
	}
	bL = 0
	bM = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[82])))
	gY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[83])))
	gZ = m.Env.PyDict_SetItem(m, g, gX, gY)
	a = m.M
	if gZ < bL {
		e = g
		c = h
		d = bL
		goto a
	}
	bN = 0
	bO = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[84])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[85])))
	g2 = m.Env.PyDict_SetItem(m, g, g0, g1)
	a = m.M
	if g2 < bN {
		e = g
		c = h
		d = bN
		goto a
	}
	bP = 0
	bQ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[86])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[87])))
	g5 = m.Env.PyDict_SetItem(m, g, g3, g4)
	a = m.M
	if g5 < bP {
		e = g
		c = h
		d = bP
		goto a
	}
	bR = 0
	bS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[88])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[89])))
	g8 = m.Env.PyDict_SetItem(m, g, g6, g7)
	a = m.M
	if g8 < bR {
		e = g
		c = h
		d = bR
		goto a
	}
	bT = 0
	bU = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[90])))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[91])))
	hb = m.Env.PyDict_SetItem(m, g, g9, ha)
	a = m.M
	if hb < bT {
		e = g
		c = h
		d = bT
		goto a
	}
	bV = 0
	bW = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[92])))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[93])))
	he = m.Env.PyDict_SetItem(m, g, hc, hd)
	a = m.M
	if he < bV {
		e = g
		c = h
		d = bV
		goto a
	}
	bX = 0
	bY = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[94])))
	hg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[95])))
	hh = m.Env.PyDict_SetItem(m, g, hf, hg)
	a = m.M
	if hh < bX {
		e = g
		c = h
		d = bX
		goto a
	}
	bZ = 0
	b0 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[96])))
	hj = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[97])))
	hk = m.Env.PyDict_SetItem(m, g, hi, hj)
	a = m.M
	if hk < bZ {
		e = g
		c = h
		d = bZ
		goto a
	}
	b1 = 0
	b2 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[98])))
	hm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[99])))
	hn = m.Env.PyDict_SetItem(m, g, hl, hm)
	a = m.M
	if hn < b1 {
		e = g
		c = h
		d = b1
		goto a
	}
	b3 = 0
	b4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[100])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[101])))
	hq = m.Env.PyDict_SetItem(m, g, ho, hp)
	a = m.M
	if hq < b3 {
		e = g
		c = h
		d = b3
		goto a
	}
	b5 = 0
	b6 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[102])))
	hs = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[103])))
	ht = m.Env.PyDict_SetItem(m, g, hr, hs)
	a = m.M
	if ht < b5 {
		e = g
		c = h
		d = b5
		goto a
	}
	b7 = 0
	b8 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[104])))
	hv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[105])))
	hw = m.Env.PyDict_SetItem(m, g, hu, hv)
	a = m.M
	if hw < b7 {
		e = g
		c = h
		d = b7
		goto a
	}
	b9 = 0
	ca = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[107])))
	hz = m.Env.PyDict_SetItem(m, g, hx, hy)
	a = m.M
	if hz < b9 {
		e = g
		c = h
		d = b9
		goto a
	}
	cb = 0
	cc = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[108])))
	hB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[109])))
	hC = m.Env.PyDict_SetItem(m, g, hA, hB)
	a = m.M
	if hC < cb {
		e = g
		c = h
		d = cb
		goto a
	}
	cd = 0
	ce = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[110])))
	hE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	hF = m.Env.PyDict_SetItem(m, g, hD, hE)
	a = m.M
	if hF < cd {
		e = g
		c = h
		d = cd
		goto a
	}
	cf = 0
	cg = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[112])))
	hH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[113])))
	hI = m.Env.PyDict_SetItem(m, g, hG, hH)
	a = m.M
	if hI < cf {
		e = g
		c = h
		d = cf
		goto a
	}
	ch = 0
	ci = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[114])))
	hK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[115])))
	hL = m.Env.PyDict_SetItem(m, g, hJ, hK)
	a = m.M
	if hL < ch {
		e = g
		c = h
		d = ch
		goto a
	}
	cj = 0
	ck = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[116])))
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[117])))
	hO = m.Env.PyDict_SetItem(m, g, hM, hN)
	a = m.M
	if hO < cj {
		e = g
		c = h
		d = cj
		goto a
	}
	cl = 0
	cm = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[118])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[119])))
	hR = m.Env.PyDict_SetItem(m, g, hP, hQ)
	a = m.M
	if hR < cl {
		e = g
		c = h
		d = cl
		goto a
	}
	cn = 0
	co = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[22])))
	hT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[120])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, g)
	a = m.M
	if !(cn <= hU) {
		e = g
		c = 30
		d = cn
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	cr = 0
	b = m.Env.PySet_New(m, cr)
	a = m.M
	if b == 0 {
		l = 69
		goto c
	}
	f = 69
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[121])))
	hX = m.Env.PySet_Add(m, b, hW)
	a = m.M
	if hX < 0 {
		e = b
		c = f
		d = cr
		goto a
	}
	cs = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[122])))
	h0 = m.Env.PySet_Add(m, b, hZ)
	a = m.M
	if h0 < cs {
		e = b
		c = f
		d = cs
		goto a
	}
	ct = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[123])))
	h3 = m.Env.PySet_Add(m, b, h2)
	a = m.M
	if h3 < ct {
		e = b
		c = f
		d = ct
		goto a
	}
	cu = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[124])))
	h6 = m.Env.PySet_Add(m, b, h5)
	a = m.M
	if h6 < cu {
		e = b
		c = f
		d = cu
		goto a
	}
	cv = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[125])))
	h9 = m.Env.PySet_Add(m, b, h8)
	a = m.M
	if h9 < cv {
		e = b
		c = f
		d = cv
		goto a
	}
	cw = 0
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[126])))
	ic = m.Env.PySet_Add(m, b, ib)
	a = m.M
	if ic < cw {
		e = b
		c = f
		d = cw
		goto a
	}
	cx = 0
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[127])))
	ig = m.Env.PySet_Add(m, b, ie)
	a = m.M
	if ig < cx {
		e = b
		c = f
		d = cx
		goto a
	}
	cy = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[128])))
	ij = m.Env.PySet_Add(m, b, ii)
	a = m.M
	if ij < cy {
		e = b
		c = f
		d = cy
		goto a
	}
	cz = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[129])))
	im = m.Env.PySet_Add(m, b, il)
	a = m.M
	if im < cz {
		e = b
		c = f
		d = cz
		goto a
	}
	cA = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[130])))
	ip = m.Env.PySet_Add(m, b, io)
	a = m.M
	if ip < cA {
		e = b
		c = f
		d = cA
		goto a
	}
	cB = 0
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[131])))
	is = m.Env.PySet_Add(m, b, ir)
	a = m.M
	if is < cB {
		e = b
		c = f
		d = cB
		goto a
	}
	cC = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[132])))
	iv = m.Env.PySet_Add(m, b, iu)
	a = m.M
	if iv < cC {
		e = b
		c = f
		d = cC
		goto a
	}
	cD = 0
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[133])))
	iy = m.Env.PySet_Add(m, b, ix)
	a = m.M
	if iy < cD {
		e = b
		c = f
		d = cD
		goto a
	}
	cE = 0
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[134])))
	iB = m.Env.PySet_Add(m, b, iA)
	a = m.M
	if iB < cE {
		e = b
		c = f
		d = cE
		goto a
	}
	cF = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[135])))
	iE = m.Env.PySet_Add(m, b, iD)
	a = m.M
	if iE < cF {
		e = b
		c = f
		d = cF
		goto a
	}
	cG = 0
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[136])))
	iH = m.Env.PySet_Add(m, b, iG)
	a = m.M
	if iH < cG {
		e = b
		c = f
		d = cG
		goto a
	}
	cH = 0
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[137])))
	iK = m.Env.PySet_Add(m, b, iJ)
	a = m.M
	if iK < cH {
		e = b
		c = f
		d = cH
		goto a
	}
	cI = 0
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[138])))
	iN = m.Env.PySet_Add(m, b, iM)
	a = m.M
	if iN < cI {
		e = b
		c = f
		d = cI
		goto a
	}
	cJ = 0
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[139])))
	iQ = m.Env.PySet_Add(m, b, iP)
	a = m.M
	if iQ < cJ {
		e = b
		c = f
		d = cJ
		goto a
	}
	cK = 0
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[140])))
	iT = m.Env.PySet_Add(m, b, iS)
	a = m.M
	if iT < cK {
		e = b
		c = f
		d = cK
		goto a
	}
	cL = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[141])))
	iW = m.Env.PySet_Add(m, b, iV)
	a = m.M
	if iW < cL {
		e = b
		c = f
		d = cL
		goto a
	}
	cM = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[142])))
	iZ = m.Env.PySet_Add(m, b, iY)
	a = m.M
	if iZ < cM {
		e = b
		c = f
		d = cM
		goto a
	}
	cN = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[143])))
	i2 = m.Env.PySet_Add(m, b, i1)
	a = m.M
	if i2 < cN {
		e = b
		c = f
		d = cN
		goto a
	}
	cO = 0
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[144])))
	i5 = m.Env.PySet_Add(m, b, i4)
	a = m.M
	if i5 < cO {
		e = b
		c = f
		d = cO
		goto a
	}
	cP = 0
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[145])))
	i8 = m.Env.PySet_Add(m, b, i7)
	a = m.M
	if i8 < cP {
		e = b
		c = f
		d = cP
		goto a
	}
	cQ = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[146])))
	jb = m.Env.PySet_Add(m, b, ja)
	a = m.M
	if jb < cQ {
		e = b
		c = f
		d = cQ
		goto a
	}
	cR = 0
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[147])))
	je = m.Env.PySet_Add(m, b, jd)
	a = m.M
	if je < cR {
		e = b
		c = f
		d = cR
		goto a
	}
	cS = 0
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[56])))
	jh = m.Env.PySet_Add(m, b, jg)
	a = m.M
	if jh < cS {
		e = b
		c = f
		d = cS
		goto a
	}
	cT = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[58])))
	jk = m.Env.PySet_Add(m, b, jj)
	a = m.M
	if jk < cT {
		e = b
		c = f
		d = cT
		goto a
	}
	cU = 0
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[60])))
	jn = m.Env.PySet_Add(m, b, jm)
	a = m.M
	if jn < cU {
		e = b
		c = f
		d = cU
		goto a
	}
	cV = 0
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[62])))
	jq = m.Env.PySet_Add(m, b, jp)
	a = m.M
	if jq < cV {
		e = b
		c = f
		d = cV
		goto a
	}
	cW = 0
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[64])))
	jt = m.Env.PySet_Add(m, b, js)
	a = m.M
	if jt < cW {
		e = b
		c = f
		d = cW
		goto a
	}
	cX = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[66])))
	jw = m.Env.PySet_Add(m, b, jv)
	a = m.M
	if jw < cX {
		e = b
		c = f
		d = cX
		goto a
	}
	cY = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[68])))
	jz = m.Env.PySet_Add(m, b, jy)
	a = m.M
	if jz < cY {
		e = b
		c = f
		d = cY
		goto a
	}
	cZ = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[70])))
	jC = m.Env.PySet_Add(m, b, jB)
	a = m.M
	if jC < cZ {
		e = b
		c = f
		d = cZ
		goto a
	}
	c0 = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[72])))
	jF = m.Env.PySet_Add(m, b, jE)
	a = m.M
	if jF < c0 {
		e = b
		c = f
		d = c0
		goto a
	}
	c1 = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[74])))
	jI = m.Env.PySet_Add(m, b, jH)
	a = m.M
	if jI < c1 {
		e = b
		c = f
		d = c1
		goto a
	}
	c2 = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[76])))
	jL = m.Env.PySet_Add(m, b, jK)
	a = m.M
	if jL < c2 {
		e = b
		c = f
		d = c2
		goto a
	}
	c3 = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[78])))
	jO = m.Env.PySet_Add(m, b, jN)
	a = m.M
	if jO < c3 {
		e = b
		c = f
		d = c3
		goto a
	}
	c4 = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[80])))
	jR = m.Env.PySet_Add(m, b, jQ)
	a = m.M
	if jR < c4 {
		e = b
		c = f
		d = c4
		goto a
	}
	c5 = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[82])))
	jU = m.Env.PySet_Add(m, b, jT)
	a = m.M
	if jU < c5 {
		e = b
		c = f
		d = c5
		goto a
	}
	c6 = 0
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[84])))
	jX = m.Env.PySet_Add(m, b, jW)
	a = m.M
	if jX < c6 {
		e = b
		c = f
		d = c6
		goto a
	}
	c7 = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[86])))
	j0 = m.Env.PySet_Add(m, b, jZ)
	a = m.M
	if j0 < c7 {
		e = b
		c = f
		d = c7
		goto a
	}
	c8 = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[88])))
	j3 = m.Env.PySet_Add(m, b, j2)
	a = m.M
	if j3 < c8 {
		e = b
		c = f
		d = c8
		goto a
	}
	c9 = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[90])))
	j6 = m.Env.PySet_Add(m, b, j5)
	a = m.M
	if j6 < c9 {
		e = b
		c = f
		d = c9
		goto a
	}
	da = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[92])))
	j9 = m.Env.PySet_Add(m, b, j8)
	a = m.M
	if j9 < da {
		e = b
		c = f
		d = da
		goto a
	}
	db = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[94])))
	kc = m.Env.PySet_Add(m, b, kb)
	a = m.M
	if kc < db {
		e = b
		c = f
		d = db
		goto a
	}
	dc = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[96])))
	kf = m.Env.PySet_Add(m, b, ke)
	a = m.M
	if kf < dc {
		e = b
		c = f
		d = dc
		goto a
	}
	dd = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[98])))
	ki = m.Env.PySet_Add(m, b, kh)
	a = m.M
	if ki < dd {
		e = b
		c = f
		d = dd
		goto a
	}
	de = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[100])))
	kl = m.Env.PySet_Add(m, b, kk)
	a = m.M
	if kl < de {
		e = b
		c = f
		d = de
		goto a
	}
	df = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[102])))
	ko = m.Env.PySet_Add(m, b, kn)
	a = m.M
	if ko < df {
		e = b
		c = f
		d = df
		goto a
	}
	dg = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[104])))
	kr = m.Env.PySet_Add(m, b, kq)
	a = m.M
	if kr < dg {
		e = b
		c = f
		d = dg
		goto a
	}
	dh = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[106])))
	ku = m.Env.PySet_Add(m, b, kt)
	a = m.M
	if ku < dh {
		e = b
		c = f
		d = dh
		goto a
	}
	di = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[108])))
	kx = m.Env.PySet_Add(m, b, kw)
	a = m.M
	if kx < di {
		e = b
		c = f
		d = di
		goto a
	}
	dj = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[110])))
	kA = m.Env.PySet_Add(m, b, kz)
	a = m.M
	if kA < dj {
		e = b
		c = f
		d = dj
		goto a
	}
	dk = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[112])))
	kD = m.Env.PySet_Add(m, b, kC)
	a = m.M
	if kD < dk {
		e = b
		c = f
		d = dk
		goto a
	}
	dl = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[114])))
	kG = m.Env.PySet_Add(m, b, kF)
	a = m.M
	if kG < dl {
		e = b
		c = f
		d = dl
		goto a
	}
	dm = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[116])))
	kJ = m.Env.PySet_Add(m, b, kI)
	a = m.M
	if kJ < dm {
		e = b
		c = f
		d = dm
		goto a
	}
	dn = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[118])))
	kM = m.Env.PySet_Add(m, b, kL)
	a = m.M
	if kM < dn {
		e = b
		c = f
		d = dn
		goto a
	}
	do = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[148])))
	kP = m.Env.PySet_Add(m, b, kO)
	a = m.M
	if kP < do {
		e = b
		c = f
		d = do
		goto a
	}
	dp = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[149])))
	kS = m.Env.PySet_Add(m, b, kR)
	a = m.M
	if kS < dp {
		e = b
		c = f
		d = dp
		goto a
	}
	dq = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[150])))
	kV = m.Env.PySet_Add(m, b, kU)
	a = m.M
	if kV < dq {
		e = b
		c = f
		d = dq
		goto a
	}
	dr = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[151])))
	kY = m.Env.PySet_Add(m, b, kX)
	a = m.M
	if kY < dr {
		e = b
		c = f
		d = dr
		goto a
	}
	ds = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[152])))
	k1 = m.Env.PySet_Add(m, b, k0)
	a = m.M
	if k1 < ds {
		e = b
		c = f
		d = ds
		goto a
	}
	dt = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[153])))
	k4 = m.Env.PySet_Add(m, b, k3)
	a = m.M
	if k4 < dt {
		e = b
		c = f
		d = dt
		goto a
	}
	du = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[154])))
	k7 = m.Env.PySet_Add(m, b, k6)
	a = m.M
	if k7 < du {
		e = b
		c = f
		d = du
		goto a
	}
	dv = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[155])))
	la = m.Env.PySet_Add(m, b, k9)
	a = m.M
	if la < dv {
		e = b
		c = f
		d = dv
		goto a
	}
	dw = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[156])))
	ld = m.Env.PySet_Add(m, b, lc)
	a = m.M
	if ld < dw {
		e = b
		c = f
		d = dw
		goto a
	}
	dx = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[157])))
	lg = m.Env.PySet_Add(m, b, lf)
	a = m.M
	if lg < dx {
		e = b
		c = f
		d = dx
		goto a
	}
	dy = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[158])))
	lj = m.Env.PySet_Add(m, b, li)
	a = m.M
	if lj < dy {
		e = b
		c = f
		d = dy
		goto a
	}
	dz = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[159])))
	lm = m.Env.PySet_Add(m, b, ll)
	a = m.M
	if lm < dz {
		e = b
		c = f
		d = dz
		goto a
	}
	dA = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[160])))
	lp = m.Env.PySet_Add(m, b, lo)
	a = m.M
	if lp < dA {
		e = b
		c = f
		d = dA
		goto a
	}
	dB = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[161])))
	ls = m.Env.PySet_Add(m, b, lr)
	a = m.M
	if ls < dB {
		e = b
		c = f
		d = dB
		goto a
	}
	dC = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[162])))
	lv = m.Env.PySet_Add(m, b, lu)
	a = m.M
	if lv < dC {
		e = b
		c = f
		d = dC
		goto a
	}
	dD = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[163])))
	ly = m.Env.PySet_Add(m, b, lx)
	a = m.M
	if ly < dD {
		e = b
		c = f
		d = dD
		goto a
	}
	dE = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[164])))
	lB = m.Env.PySet_Add(m, b, lA)
	a = m.M
	if lB < dE {
		e = b
		c = f
		d = dE
		goto a
	}
	dF = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[165])))
	lE = m.Env.PySet_Add(m, b, lD)
	a = m.M
	if lE < dF {
		e = b
		c = f
		d = dF
		goto a
	}
	dG = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[166])))
	lH = m.Env.PySet_Add(m, b, lG)
	a = m.M
	if lH < dG {
		e = b
		c = f
		d = dG
		goto a
	}
	dH = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[167])))
	lK = m.Env.PySet_Add(m, b, lJ)
	a = m.M
	if lK < dH {
		e = b
		c = f
		d = dH
		goto a
	}
	dI = 0
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[168])))
	lN = m.Env.PySet_Add(m, b, lM)
	a = m.M
	if lN < dI {
		e = b
		c = f
		d = dI
		goto a
	}
	dJ = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[169])))
	lQ = m.Env.PySet_Add(m, b, lP)
	a = m.M
	if lQ < dJ {
		e = b
		c = f
		d = dJ
		goto a
	}
	dK = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[170])))
	lT = m.Env.PySet_Add(m, b, lS)
	a = m.M
	if lT < dK {
		e = b
		c = f
		d = dK
		goto a
	}
	dL = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[171])))
	lW = m.Env.PySet_Add(m, b, lV)
	a = m.M
	if lW < dL {
		e = b
		c = f
		d = dL
		goto a
	}
	dM = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[172])))
	lZ = m.Env.PySet_Add(m, b, lY)
	a = m.M
	if lZ < dM {
		e = b
		c = f
		d = dM
		goto a
	}
	dN = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[173])))
	l3 = m.Env.PySet_Add(m, b, l2)
	a = m.M
	if l3 < dN {
		e = b
		c = f
		d = dN
		goto a
	}
	dO = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[174])))
	l6 = m.Env.PySet_Add(m, b, l5)
	a = m.M
	if l6 < dO {
		e = b
		c = f
		d = dO
		goto a
	}
	dP = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[175])))
	l9 = m.Env.PySet_Add(m, b, l8)
	a = m.M
	if l9 < dP {
		e = b
		c = f
		d = dP
		goto a
	}
	dQ = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[176])))
	mc = m.Env.PySet_Add(m, b, mb)
	a = m.M
	if mc < dQ {
		e = b
		c = f
		d = dQ
		goto a
	}
	dR = 0
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[177])))
	mf = m.Env.PySet_Add(m, b, me)
	a = m.M
	if mf < dR {
		e = b
		c = f
		d = dR
		goto a
	}
	dS = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[178])))
	mi = m.Env.PySet_Add(m, b, mh)
	a = m.M
	if mi < dS {
		e = b
		c = f
		d = dS
		goto a
	}
	dT = 0
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[179])))
	ml = m.Env.PySet_Add(m, b, mk)
	a = m.M
	if ml < dT {
		e = b
		c = f
		d = dT
		goto a
	}
	dU = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[180])))
	mo = m.Env.PySet_Add(m, b, mn)
	a = m.M
	if mo < dU {
		e = b
		c = f
		d = dU
		goto a
	}
	dV = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[181])))
	mr = m.Env.PySet_Add(m, b, mq)
	a = m.M
	if mr < dV {
		e = b
		c = f
		d = dV
		goto a
	}
	dW = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[182])))
	mu = m.Env.PySet_Add(m, b, mt)
	a = m.M
	if mu < dW {
		e = b
		c = f
		d = dW
		goto a
	}
	dX = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[183])))
	mx = m.Env.PySet_Add(m, b, mw)
	a = m.M
	if mx < dX {
		e = b
		c = f
		d = dX
		goto a
	}
	dY = 0
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[184])))
	mA = m.Env.PySet_Add(m, b, mz)
	a = m.M
	if mA < dY {
		e = b
		c = f
		d = dY
		goto a
	}
	dZ = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[185])))
	mD = m.Env.PySet_Add(m, b, mC)
	a = m.M
	if mD < dZ {
		e = b
		c = f
		d = dZ
		goto a
	}
	d0 = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[186])))
	mG = m.Env.PySet_Add(m, b, mF)
	a = m.M
	if mG < d0 {
		e = b
		c = f
		d = d0
		goto a
	}
	d1 = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[187])))
	mJ = m.Env.PySet_Add(m, b, mI)
	a = m.M
	if mJ < d1 {
		e = b
		c = f
		d = d1
		goto a
	}
	d2 = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[188])))
	mM = m.Env.PySet_Add(m, b, mL)
	a = m.M
	if mM < d2 {
		e = b
		c = f
		d = d2
		goto a
	}
	d3 = 0
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[189])))
	mP = m.Env.PySet_Add(m, b, mO)
	a = m.M
	if mP < d3 {
		e = b
		c = f
		d = d3
		goto a
	}
	d4 = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[190])))
	mS = m.Env.PySet_Add(m, b, mR)
	a = m.M
	if mS < d4 {
		e = b
		c = f
		d = d4
		goto a
	}
	d5 = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[191])))
	mV = m.Env.PySet_Add(m, b, mU)
	a = m.M
	if mV < d5 {
		e = b
		c = f
		d = d5
		goto a
	}
	d6 = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[192])))
	mY = m.Env.PySet_Add(m, b, mX)
	a = m.M
	if mY < d6 {
		e = b
		c = f
		d = d6
		goto a
	}
	d7 = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[193])))
	m1 = m.Env.PySet_Add(m, b, m0)
	a = m.M
	if m1 < d7 {
		e = b
		c = f
		d = d7
		goto a
	}
	d8 = 0
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[194])))
	m4 = m.Env.PySet_Add(m, b, m3)
	a = m.M
	if m4 < d8 {
		e = b
		c = f
		d = d8
		goto a
	}
	d9 = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[195])))
	m7 = m.Env.PySet_Add(m, b, m6)
	a = m.M
	if m7 < d9 {
		e = b
		c = f
		d = d9
		goto a
	}
	ea = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[196])))
	na = m.Env.PySet_Add(m, b, m9)
	a = m.M
	if na < ea {
		e = b
		c = f
		d = ea
		goto a
	}
	eb = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[197])))
	nd = m.Env.PySet_Add(m, b, nc)
	a = m.M
	if nd < eb {
		e = b
		c = f
		d = eb
		goto a
	}
	ec = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[198])))
	ng = m.Env.PySet_Add(m, b, nf)
	a = m.M
	if ng < ec {
		e = b
		c = f
		d = ec
		goto a
	}
	ed = 0
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[199])))
	nj = m.Env.PySet_Add(m, b, ni)
	a = m.M
	if nj < ed {
		e = b
		c = f
		d = ed
		goto a
	}
	ee = 0
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[200])))
	nm = m.Env.PySet_Add(m, b, nl)
	a = m.M
	if nm < ee {
		e = b
		c = f
		d = ee
		goto a
	}
	ef = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[201])))
	np = m.Env.PySet_Add(m, b, no)
	a = m.M
	if np < ef {
		e = b
		c = f
		d = ef
		goto a
	}
	eg = 0
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[202])))
	ns = m.Env.PySet_Add(m, b, nr)
	a = m.M
	if ns < eg {
		e = b
		c = f
		d = eg
		goto a
	}
	eh = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[203])))
	nv = m.Env.PySet_Add(m, b, nu)
	a = m.M
	if nv < eh {
		e = b
		c = f
		d = eh
		goto a
	}
	ei = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[204])))
	ny = m.Env.PySet_Add(m, b, nx)
	a = m.M
	if ny < ei {
		e = b
		c = f
		d = ei
		goto a
	}
	ej = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[205])))
	nB = m.Env.PySet_Add(m, b, nA)
	a = m.M
	if nB < ej {
		e = b
		c = f
		d = ej
		goto a
	}
	ek = 0
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[206])))
	nE = m.Env.PySet_Add(m, b, nD)
	a = m.M
	if nE < ek {
		e = b
		c = f
		d = ek
		goto a
	}
	el = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[207])))
	nH = m.Env.PySet_Add(m, b, nG)
	a = m.M
	if nH < el {
		e = b
		c = f
		d = el
		goto a
	}
	em = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[208])))
	nK = m.Env.PySet_Add(m, b, nJ)
	a = m.M
	if nK < em {
		e = b
		c = f
		d = em
		goto a
	}
	en = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[209])))
	nN = m.Env.PySet_Add(m, b, nM)
	a = m.M
	if nN < en {
		e = b
		c = f
		d = en
		goto a
	}
	eo = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[210])))
	nQ = m.Env.PySet_Add(m, b, nP)
	a = m.M
	if nQ < eo {
		e = b
		c = f
		d = eo
		goto a
	}
	ep = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[211])))
	nT = m.Env.PySet_Add(m, b, nS)
	a = m.M
	if nT < ep {
		e = b
		c = f
		d = ep
		goto a
	}
	eq = 0
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[212])))
	nW = m.Env.PySet_Add(m, b, nV)
	a = m.M
	if nW < eq {
		e = b
		c = f
		d = eq
		goto a
	}
	er = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[213])))
	nZ = m.Env.PySet_Add(m, b, nY)
	a = m.M
	if nZ < er {
		e = b
		c = f
		d = er
		goto a
	}
	es = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[214])))
	n2 = m.Env.PySet_Add(m, b, n1)
	a = m.M
	if n2 < es {
		e = b
		c = f
		d = es
		goto a
	}
	et = 0
	eu = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[22])))
	n4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[215])))
	n5 = m.Env.PyDict_SetItem(m, n3, n4, b)
	a = m.M
	if !(et <= n5) {
		e = b
		c = 67
		d = et
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	E = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[216])))
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	n8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	n9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[217])))
	r = Fn6111(m, E+727200, n6, n7, n8, n9)
	a = m.M
	if r == 0 {
		l = 91
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ex = 0
	ey = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[22])))
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[216])))
	od = m.Env.PyDict_SetItem(m, ob, oc, r)
	a = m.M
	if !(ex <= od) {
		e = r
		c = 91
		d = ex
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	F = 118
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[42])))
	o = Fn6112(m, of)
	a = m.M
	if o == 0 {
		l = F
		goto c
	}
	og = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[218])))
	oh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if eC == 0 {
		goto T
	}
	oi = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, o, eB)
	a = m.M
	w = oi
U:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if w == 0 {
		goto V
	}
	if 1073741823 < O {
		goto t
	}
	eD = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ol
	x = Fn6113(m, w, i+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if x == 0 {
		l = F
		goto c
	}
	eG = 0
	eH = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[22])))
	on = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[220])))
	oo = m.Env.PyDict_SetItem(m, om, on, x)
	a = m.M
	if eG <= oo {
		goto W
	}
	e = x
	c = 118
	d = eG
	goto a
T:
	oj = m.Env.PyObject_GetAttr(m, o, eB)
	a = m.M
	w = oj
	goto U
V:
	if 1073741823 < O {
		l = F
		goto c
	}
	eS = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		l = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = F
	goto c
W:
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	G = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	oq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	s = Fn6111(m, G+727216, op, oq, or, os)
	a = m.M
	if s == 0 {
		l = 122
		goto c
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eK = 0
	eL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[22])))
	ov = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[47])))
	ow = m.Env.PyDict_SetItem(m, ou, ov, s)
	a = m.M
	if !(eK <= ow) {
		e = s
		c = 122
		d = eK
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eM {
		goto w
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eN
	if eN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	eO = 0
	eP = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[22])))
	oy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[222])))
	oz = m.Env.PyDict_SetItem(m, ox, oy, y)
	a = m.M
	if !(eO <= oz) {
		e = y
		c = 1
		d = eO
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
B:
	oE = m.Env.PyErr_Occurred(m)
	a = m.M
	if oE != 0 {
		goto e
	}
	oF = m.G1
	oG = m.G3
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	m.Env.PyErr_SetString(m, oH, oF+45633)
	a = m.M
	goto e
D:
	e2 = 0
	goto E
}
func Fn9176(m *base.Module) int32 {
	a := m.M
	var g, k, n, dI, dJ, dK, o, dL, dM, dN, p, dO, dP, dQ, q, dR int32
	var dS, dT, r, dU, dV, dW, s, dX, dY, dZ, t, u, d0, d1, d2, v int32
	var d3, d4, d5, w, x, h, l, y, d6, d7, d8, z, d9, ea, eb, A int32
	var ec, ed, ee, B, ef, eg, eh, C, ei, ej, ek, D, E, el, em, en int32
	var F, eo, ep, eq, G, H, b, e, I, er, es, et, J, eu, ev, ew int32
	var K, ex, ey, ez, L, eA, eB, eC, N, eD, eE, eF, O, eG, eH, eI int32
	var P, eJ, eK, eL, Q, eM, eN, eO, R, eP, eQ, eR, S, eS, eT, eU int32
	var T, eV, eW, eX, U, eY, eZ, e0, V, e1, e2, e3, W, e4, e5, e6 int32
	var X, e7, e8, e9, Y, fa, fb, fc, Z, fd, fe, ff, aa, fg, fh, fi int32
	var ab, fj, fk, fl, ac, fm, fn, fo, ad, fp, fq, fr, ae, fs, ft, fu int32
	var af, fv, fw, fx, ag, fy, fz, fA, ah, fB, fC, fD, ai, fE, fF, fG int32
	var aj, fH, fI, fJ, ak, fK, fL, fM, al, fN, fO, fP, am, fQ, fR, fS int32
	var an, fT, fU, fV, ao, fW, fX, fY, ap, fZ, f0, f1, aq, f2, f3, f4 int32
	var ar, f5, f6, f7, as, f8, f9, ga, at, gb, gc, gd, au, ge, gf, gg int32
	var av, gh, gi, gj, aw, gk, gl, gm, ax, gn, gp, gq, ay, gr, gs, gt int32
	var az, gu, gv, gw, aA, gx, gy, gz, aB, gA, gB, gC, aC, gD, gE, gF int32
	var aD, gG, gH, gI, aE, gJ, gK, gL, aF, gM, gN, gO, aG, gP, gQ, gR int32
	var aH, gS, gT, gU, aI, gV, gW, gX, aJ, gY, gZ, g0, aK, g1, g2, g3 int32
	var aL, g4, g5, g6, aM, g7, g8, g9, aN, ha, hb, hc, aO, hd, he, hf int32
	var aP, hg, hh, hi, aQ, hj, hk, hl, aR, hm, hn, ho, aS, hp, hq, hr int32
	var aT, hs, ht, hu, aU, hv, hw, hx, aV, hy, hz, hA, aW, hB, hC, hD int32
	var aX, hE, hF, hG, aY, hH, hI, hJ, aZ, hK, hL, hM, a0, hN, hO, hP int32
	var a1, hQ, hR, hS, a2, hT, hU, hV, a3, hW, hX, hY, a4, hZ, h0, h1 int32
	var a5, h2, h3, h4, a6, h5, h6, h7, a7, h8, h9, ia, a8, ib, ic, id int32
	var a9, ie, ig, ih, ba, ii, ij, ik, bb, il, im, in, bc, io, ip, iq int32
	var bd, ir, is, it, be, iu, iv, iw, bf, ix, iy, iz, bg, iA, iB, iC int32
	var bh, iD, iE, iF, bi, iG, iH, iI, bj, iJ, iK, iL, bk, iM, iN, iO int32
	var bl, iP, iQ, iR, bm, iS, iT, iU, bn, iV, iW, iX, bo, iY, iZ, i0 int32
	var bp, i1, i2, i3, bq, i4, i5, i6, br, i7, i8, i9, bs, ja, jb, jc int32
	var bt, jd, je, jf, bu, jg, jh, ji, bv, jj, jk, jl, bw, jm, jn, jo int32
	var bx, jp, jq, jr, by, js, jt, ju, bz, jv, jw, jx, bA, jy, jz, jA int32
	var bB, jB, jC, jD, bC, jE, jF, jG, bD, jH, jI, jJ, bE, jK, jL, jM int32
	var bF, jN, jO, jP, bG, jQ, jR, jS, bH, jT, jU, jV, bI, jW, jX, jY int32
	var bJ, jZ, j0, j1, bK, j2, j3, j4, bL, j5, j6, j7, bM, j8, j9, ka int32
	var bN, kb, kc, kd, bO, ke, kf, kg, bP, kh, ki, kj, bQ, kk, kl, km int32
	var bR, kn, ko, kp, bS, kq, kr, ks, bT, kt, ku, kv, bU, kw, kx, ky int32
	var bV, kz, kA, kB, bW, kC, kD, kE, bX, kF, kG, kH, bY, kI, kJ, kK int32
	var bZ, kL, kM, kN, b0, kO, kP, kQ, b1, kR, kS, kT, b2, kU, kV, kW int32
	var b3, kX, kY, kZ, b4, k0, k1, k2, b5, k3, k4, k5, b6, k6, k7, k8 int32
	var b7, k9, la, lb, b8, lc, ld, le, b9, lf, lg, lh, ca, li, lj, lk int32
	var cb, ll, lm, ln, cc, lo, lp, lq, cd, lr, ls, lt, ce, lu, lv, lw int32
	var cf, lx, ly, lz, cg, lA, lB, lC, ch, lD, lE, lF, ci, lG, lH, lI int32
	var cj, lJ, lK, lL, ck, lM, lN, lO, cl, lP, lQ, lR, cm, lS, lT, lU int32
	var cn, lV, lW, lX, co, lY, lZ, l0, cp, l1, l2, l3, cq, l4, l5, l6 int32
	var cr, l7, l8, l9, cs, ma, mb, mc, ct, md, me, mf, cu, mg, mh, mi int32
	var cv, mj, mk, ml, cw, mm, mn, mo, cx, mp, mq, mr, cy, ms, mt, mu int32
	var cz, mv, mw, mx, cA, my, mz, mA, cB, mB, mC, mD, cC, mE, mF, mG int32
	var cD, mH, mI, mJ, cE, mK, mL, mM, cF, mN, mO, mP, cG, mQ, mR, mS int32
	var cH, mT, mU, mV, cI, mW, mX, mY, cJ, mZ, m0, m1, cK, m2, m3, m4 int32
	var cL, m5, m6, m7, cM, m8, m9, na, cN, nb, nc, nd, cO, ne, nf, ng int32
	var cP, nh, ni, nj, cQ, nk, nl, nm, cR, nn, no, np, cS, nq, nr, ns int32
	var cT, nt, nu, nv, cU, nw, nx, ny, cV, nz, nA, nB, cW, nC, nD, nE int32
	var cX, nF, nG, nH, cY, nI, nJ, nK, cZ, nL, nM, nN, c0, nO, nP, nQ int32
	var c1, nR, nS, nT, c2, nU, nV, nW, c3, nX, nY, nZ, c4, n0, n1, n2 int32
	var c5, n3, n4, n5, c6, n6, n7, n8, c7, n9, oa, ob, c8, oc, od, oe int32
	var c9, of, og, oh, da, oi, oj, ok, db, ol, om, on, dc, oo, op, oq int32
	var dd, or, os, ot, de, ou, ov, ow, df, ox, oy, oz, dg, oA, oB, oC int32
	var dh, oD, oE, oF, di, oG, oH, oI, dj, oJ, oK, oL, dk, dl, oM, oN int32
	var oO, dm, oP, oQ, oR, dn, do, f, i, dp, oS, oT, oU, dq, oV, oW int32
	var oX, dr, oY, oZ, o0, ds, o1, o2, o3, dt, o4, o5, o6, du, o7, o8 int32
	var o9, dv, pa, pb, pc, dw, dx, pd, pe, pf, dy, pg, ph, pi, dz, dA int32
	var dB, dC, dD, c, d, dE, dF, j, dG, dH int32
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto g
	}
	j = 462
b:
	dG = m.G1
	Fn9023(m, dG+21785, j, dG+2340)
	a = m.M
	dH = 0
h:
	return dH
g:
	k = 462
	n = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	dK = m.Env.PyDict_SetItem(m, g, dI, dJ)
	a = m.M
	if dK < 0 {
		c = g
		d = k
		goto a
	}
	o = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	dM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	dN = m.Env.PyDict_SetItem(m, g, dL, dM)
	a = m.M
	if dN < 0 {
		c = g
		d = k
		goto a
	}
	p = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	dQ = m.Env.PyDict_SetItem(m, g, dO, dP)
	a = m.M
	if dQ < 0 {
		c = g
		d = k
		goto a
	}
	q = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	dT = m.Env.PyDict_SetItem(m, g, dR, dS)
	a = m.M
	if dT < 0 {
		c = g
		d = k
		goto a
	}
	r = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[229])))
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[230])))
	dW = m.Env.PyDict_SetItem(m, g, dU, dV)
	a = m.M
	if dW < 0 {
		c = g
		d = k
		goto a
	}
	s = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231])))
	dY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
	dZ = m.Env.PyDict_SetItem(m, g, dX, dY)
	a = m.M
	if dZ < 0 {
		c = g
		d = k
		goto a
	}
	t = 461
	u = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233])))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, g)
	a = m.M
	if d2 < 0 {
		c = g
		d = t
		goto a
	}
	v = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	d5 = m.Env.PyDict_SetItem(m, d3, d4, g)
	a = m.M
	if d5 < 0 {
		c = g
		d = t
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto i
	}
	j = 471
	goto b
a:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = d
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = d
	goto b
i:
	l = 471
	y = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	d8 = m.Env.PyDict_SetItem(m, h, d6, d7)
	a = m.M
	if d8 < 0 {
		c = h
		d = l
		goto a
	}
	z = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[238])))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[239])))
	eb = m.Env.PyDict_SetItem(m, h, d9, ea)
	a = m.M
	if eb < 0 {
		c = h
		d = l
		goto a
	}
	A = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	ee = m.Env.PyDict_SetItem(m, h, ec, ed)
	a = m.M
	if ee < 0 {
		c = h
		d = l
		goto a
	}
	B = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	eg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	eh = m.Env.PyDict_SetItem(m, h, ef, eg)
	a = m.M
	if eh < 0 {
		c = h
		d = l
		goto a
	}
	C = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244])))
	ej = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[245])))
	ek = m.Env.PyDict_SetItem(m, h, ei, ej)
	a = m.M
	if ek < 0 {
		c = h
		d = l
		goto a
	}
	D = 470
	E = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[233])))
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246])))
	en = m.Env.PyDict_SetItem(m, el, em, h)
	a = m.M
	if en < 0 {
		c = h
		d = D
		goto a
	}
	F = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[233])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[247])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, h)
	a = m.M
	if eq < 0 {
		c = h
		d = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	b = m.Env.X_PyDict_NewPresized(m, int32(213))
	a = m.M
	if b == 0 {
		j = 486
		goto b
	}
	e = 486
	I = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[248])))
	es = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
	et = m.Env.PyDict_SetItem(m, b, er, es)
	a = m.M
	if et < 0 {
		c = b
		d = e
		goto a
	}
	J = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[250])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[249])))
	ew = m.Env.PyDict_SetItem(m, b, eu, ev)
	a = m.M
	if ew < 0 {
		c = b
		d = e
		goto a
	}
	K = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	ey = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	ez = m.Env.PyDict_SetItem(m, b, ex, ey)
	a = m.M
	if ez < 0 {
		c = b
		d = e
		goto a
	}
	L = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[253])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	eC = m.Env.PyDict_SetItem(m, b, eA, eB)
	a = m.M
	if eC < 0 {
		c = b
		d = e
		goto a
	}
	N = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[255])))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256])))
	eF = m.Env.PyDict_SetItem(m, b, eD, eE)
	a = m.M
	if eF < 0 {
		c = b
		d = e
		goto a
	}
	O = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[236])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	eI = m.Env.PyDict_SetItem(m, b, eG, eH)
	a = m.M
	if eI < 0 {
		c = b
		d = e
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[258])))
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[259])))
	eL = m.Env.PyDict_SetItem(m, b, eJ, eK)
	a = m.M
	if eL < 0 {
		c = b
		d = e
		goto a
	}
	Q = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[260])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	eO = m.Env.PyDict_SetItem(m, b, eM, eN)
	a = m.M
	if eO < 0 {
		c = b
		d = e
		goto a
	}
	R = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[262])))
	eQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[263])))
	eR = m.Env.PyDict_SetItem(m, b, eP, eQ)
	a = m.M
	if eR < 0 {
		c = b
		d = e
		goto a
	}
	S = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[264])))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[263])))
	eU = m.Env.PyDict_SetItem(m, b, eS, eT)
	a = m.M
	if eU < 0 {
		c = b
		d = e
		goto a
	}
	T = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[265])))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[263])))
	eX = m.Env.PyDict_SetItem(m, b, eV, eW)
	a = m.M
	if eX < 0 {
		c = b
		d = e
		goto a
	}
	U = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[266])))
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[267])))
	e0 = m.Env.PyDict_SetItem(m, b, eY, eZ)
	a = m.M
	if e0 < 0 {
		c = b
		d = e
		goto a
	}
	V = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[268])))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[269])))
	e3 = m.Env.PyDict_SetItem(m, b, e1, e2)
	a = m.M
	if e3 < 0 {
		c = b
		d = e
		goto a
	}
	W = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[270])))
	e5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[271])))
	e6 = m.Env.PyDict_SetItem(m, b, e4, e5)
	a = m.M
	if e6 < 0 {
		c = b
		d = e
		goto a
	}
	X = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[273])))
	e9 = m.Env.PyDict_SetItem(m, b, e7, e8)
	a = m.M
	if e9 < 0 {
		c = b
		d = e
		goto a
	}
	Y = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[274])))
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[273])))
	fc = m.Env.PyDict_SetItem(m, b, fa, fb)
	a = m.M
	if fc < 0 {
		c = b
		d = e
		goto a
	}
	Z = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	fe = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	ff = m.Env.PyDict_SetItem(m, b, fd, fe)
	a = m.M
	if ff < 0 {
		c = b
		d = e
		goto a
	}
	aa = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[273])))
	fi = m.Env.PyDict_SetItem(m, b, fg, fh)
	a = m.M
	if fi < 0 {
		c = b
		d = e
		goto a
	}
	ab = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[277])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[273])))
	fl = m.Env.PyDict_SetItem(m, b, fj, fk)
	a = m.M
	if fl < 0 {
		c = b
		d = e
		goto a
	}
	ac = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[278])))
	fn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[279])))
	fo = m.Env.PyDict_SetItem(m, b, fm, fn)
	a = m.M
	if fo < 0 {
		c = b
		d = e
		goto a
	}
	ad = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[280])))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[281])))
	fr = m.Env.PyDict_SetItem(m, b, fp, fq)
	a = m.M
	if fr < 0 {
		c = b
		d = e
		goto a
	}
	ae = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[282])))
	ft = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[283])))
	fu = m.Env.PyDict_SetItem(m, b, fs, ft)
	a = m.M
	if fu < 0 {
		c = b
		d = e
		goto a
	}
	af = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[284])))
	fw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[283])))
	fx = m.Env.PyDict_SetItem(m, b, fv, fw)
	a = m.M
	if fx < 0 {
		c = b
		d = e
		goto a
	}
	ag = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[285])))
	fz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[286])))
	fA = m.Env.PyDict_SetItem(m, b, fy, fz)
	a = m.M
	if fA < 0 {
		c = b
		d = e
		goto a
	}
	ah = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[287])))
	fC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[288])))
	fD = m.Env.PyDict_SetItem(m, b, fB, fC)
	a = m.M
	if fD < 0 {
		c = b
		d = e
		goto a
	}
	ai = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[289])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[288])))
	fG = m.Env.PyDict_SetItem(m, b, fE, fF)
	a = m.M
	if fG < 0 {
		c = b
		d = e
		goto a
	}
	aj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[290])))
	fI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[291])))
	fJ = m.Env.PyDict_SetItem(m, b, fH, fI)
	a = m.M
	if fJ < 0 {
		c = b
		d = e
		goto a
	}
	ak = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[292])))
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[293])))
	fM = m.Env.PyDict_SetItem(m, b, fK, fL)
	a = m.M
	if fM < 0 {
		c = b
		d = e
		goto a
	}
	al = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[294])))
	fO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[295])))
	fP = m.Env.PyDict_SetItem(m, b, fN, fO)
	a = m.M
	if fP < 0 {
		c = b
		d = e
		goto a
	}
	am = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[296])))
	fR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[295])))
	fS = m.Env.PyDict_SetItem(m, b, fQ, fR)
	a = m.M
	if fS < 0 {
		c = b
		d = e
		goto a
	}
	an = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[297])))
	fU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[298])))
	fV = m.Env.PyDict_SetItem(m, b, fT, fU)
	a = m.M
	if fV < 0 {
		c = b
		d = e
		goto a
	}
	ao = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[299])))
	fX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[300])))
	fY = m.Env.PyDict_SetItem(m, b, fW, fX)
	a = m.M
	if fY < 0 {
		c = b
		d = e
		goto a
	}
	ap = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[301])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[302])))
	f1 = m.Env.PyDict_SetItem(m, b, fZ, f0)
	a = m.M
	if f1 < 0 {
		c = b
		d = e
		goto a
	}
	aq = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[303])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[302])))
	f4 = m.Env.PyDict_SetItem(m, b, f2, f3)
	a = m.M
	if f4 < 0 {
		c = b
		d = e
		goto a
	}
	ar = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[304])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[305])))
	f7 = m.Env.PyDict_SetItem(m, b, f5, f6)
	a = m.M
	if f7 < 0 {
		c = b
		d = e
		goto a
	}
	as = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[306])))
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[305])))
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < 0 {
		c = b
		d = e
		goto a
	}
	at = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[307])))
	gc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[308])))
	gd = m.Env.PyDict_SetItem(m, b, gb, gc)
	a = m.M
	if gd < 0 {
		c = b
		d = e
		goto a
	}
	au = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	gf = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[310])))
	gg = m.Env.PyDict_SetItem(m, b, ge, gf)
	a = m.M
	if gg < 0 {
		c = b
		d = e
		goto a
	}
	av = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[311])))
	gi = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[310])))
	gj = m.Env.PyDict_SetItem(m, b, gh, gi)
	a = m.M
	if gj < 0 {
		c = b
		d = e
		goto a
	}
	aw = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[312])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[313])))
	gm = m.Env.PyDict_SetItem(m, b, gk, gl)
	a = m.M
	if gm < 0 {
		c = b
		d = e
		goto a
	}
	ax = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[314])))
	gp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[315])))
	gq = m.Env.PyDict_SetItem(m, b, gn, gp)
	a = m.M
	if gq < 0 {
		c = b
		d = e
		goto a
	}
	ay = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[316])))
	gs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[317])))
	gt = m.Env.PyDict_SetItem(m, b, gr, gs)
	a = m.M
	if gt < 0 {
		c = b
		d = e
		goto a
	}
	az = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[318])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[319])))
	gw = m.Env.PyDict_SetItem(m, b, gu, gv)
	a = m.M
	if gw < 0 {
		c = b
		d = e
		goto a
	}
	aA = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[320])))
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[319])))
	gz = m.Env.PyDict_SetItem(m, b, gx, gy)
	a = m.M
	if gz < 0 {
		c = b
		d = e
		goto a
	}
	aB = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[321])))
	gB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[319])))
	gC = m.Env.PyDict_SetItem(m, b, gA, gB)
	a = m.M
	if gC < 0 {
		c = b
		d = e
		goto a
	}
	aC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[322])))
	gE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[319])))
	gF = m.Env.PyDict_SetItem(m, b, gD, gE)
	a = m.M
	if gF < 0 {
		c = b
		d = e
		goto a
	}
	aD = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[323])))
	gH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[319])))
	gI = m.Env.PyDict_SetItem(m, b, gG, gH)
	a = m.M
	if gI < 0 {
		c = b
		d = e
		goto a
	}
	aE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[324])))
	gK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[325])))
	gL = m.Env.PyDict_SetItem(m, b, gJ, gK)
	a = m.M
	if gL < 0 {
		c = b
		d = e
		goto a
	}
	aF = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[326])))
	gN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[327])))
	gO = m.Env.PyDict_SetItem(m, b, gM, gN)
	a = m.M
	if gO < 0 {
		c = b
		d = e
		goto a
	}
	aG = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[328])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[329])))
	gR = m.Env.PyDict_SetItem(m, b, gP, gQ)
	a = m.M
	if gR < 0 {
		c = b
		d = e
		goto a
	}
	aH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[330])))
	gT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[331])))
	gU = m.Env.PyDict_SetItem(m, b, gS, gT)
	a = m.M
	if gU < 0 {
		c = b
		d = e
		goto a
	}
	aI = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[332])))
	gW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[333])))
	gX = m.Env.PyDict_SetItem(m, b, gV, gW)
	a = m.M
	if gX < 0 {
		c = b
		d = e
		goto a
	}
	aJ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[334])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[335])))
	g0 = m.Env.PyDict_SetItem(m, b, gY, gZ)
	a = m.M
	if g0 < 0 {
		c = b
		d = e
		goto a
	}
	aK = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[336])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[337])))
	g3 = m.Env.PyDict_SetItem(m, b, g1, g2)
	a = m.M
	if g3 < 0 {
		c = b
		d = e
		goto a
	}
	aL = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[338])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[339])))
	g6 = m.Env.PyDict_SetItem(m, b, g4, g5)
	a = m.M
	if g6 < 0 {
		c = b
		d = e
		goto a
	}
	aM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[340])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[341])))
	g9 = m.Env.PyDict_SetItem(m, b, g7, g8)
	a = m.M
	if g9 < 0 {
		c = b
		d = e
		goto a
	}
	aN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[342])))
	hb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[341])))
	hc = m.Env.PyDict_SetItem(m, b, ha, hb)
	a = m.M
	if hc < 0 {
		c = b
		d = e
		goto a
	}
	aO = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[343])))
	he = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[344])))
	hf = m.Env.PyDict_SetItem(m, b, hd, he)
	a = m.M
	if hf < 0 {
		c = b
		d = e
		goto a
	}
	aP = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[345])))
	hh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[346])))
	hi = m.Env.PyDict_SetItem(m, b, hg, hh)
	a = m.M
	if hi < 0 {
		c = b
		d = e
		goto a
	}
	aQ = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[347])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[348])))
	hl = m.Env.PyDict_SetItem(m, b, hj, hk)
	a = m.M
	if hl < 0 {
		c = b
		d = e
		goto a
	}
	aR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[349])))
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[350])))
	ho = m.Env.PyDict_SetItem(m, b, hm, hn)
	a = m.M
	if ho < 0 {
		c = b
		d = e
		goto a
	}
	aS = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[351])))
	hq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[352])))
	hr = m.Env.PyDict_SetItem(m, b, hp, hq)
	a = m.M
	if hr < 0 {
		c = b
		d = e
		goto a
	}
	aT = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[353])))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[354])))
	hu = m.Env.PyDict_SetItem(m, b, hs, ht)
	a = m.M
	if hu < 0 {
		c = b
		d = e
		goto a
	}
	aU = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[355])))
	hw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[356])))
	hx = m.Env.PyDict_SetItem(m, b, hv, hw)
	a = m.M
	if hx < 0 {
		c = b
		d = e
		goto a
	}
	aV = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[357])))
	hz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[358])))
	hA = m.Env.PyDict_SetItem(m, b, hy, hz)
	a = m.M
	if hA < 0 {
		c = b
		d = e
		goto a
	}
	aW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[359])))
	hC = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[360])))
	hD = m.Env.PyDict_SetItem(m, b, hB, hC)
	a = m.M
	if hD < 0 {
		c = b
		d = e
		goto a
	}
	aX = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[361])))
	hF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[362])))
	hG = m.Env.PyDict_SetItem(m, b, hE, hF)
	a = m.M
	if hG < 0 {
		c = b
		d = e
		goto a
	}
	aY = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[363])))
	hI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[364])))
	hJ = m.Env.PyDict_SetItem(m, b, hH, hI)
	a = m.M
	if hJ < 0 {
		c = b
		d = e
		goto a
	}
	aZ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[365])))
	hL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[366])))
	hM = m.Env.PyDict_SetItem(m, b, hK, hL)
	a = m.M
	if hM < 0 {
		c = b
		d = e
		goto a
	}
	a0 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[367])))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[368])))
	hP = m.Env.PyDict_SetItem(m, b, hN, hO)
	a = m.M
	if hP < 0 {
		c = b
		d = e
		goto a
	}
	a1 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[369])))
	hR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[368])))
	hS = m.Env.PyDict_SetItem(m, b, hQ, hR)
	a = m.M
	if hS < 0 {
		c = b
		d = e
		goto a
	}
	a2 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[370])))
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[371])))
	hV = m.Env.PyDict_SetItem(m, b, hT, hU)
	a = m.M
	if hV < 0 {
		c = b
		d = e
		goto a
	}
	a3 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[372])))
	hX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[373])))
	hY = m.Env.PyDict_SetItem(m, b, hW, hX)
	a = m.M
	if hY < 0 {
		c = b
		d = e
		goto a
	}
	a4 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[374])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[371])))
	h1 = m.Env.PyDict_SetItem(m, b, hZ, h0)
	a = m.M
	if h1 < 0 {
		c = b
		d = e
		goto a
	}
	a5 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[375])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[376])))
	h4 = m.Env.PyDict_SetItem(m, b, h2, h3)
	a = m.M
	if h4 < 0 {
		c = b
		d = e
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[377])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[378])))
	h7 = m.Env.PyDict_SetItem(m, b, h5, h6)
	a = m.M
	if h7 < 0 {
		c = b
		d = e
		goto a
	}
	a7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[379])))
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[378])))
	ia = m.Env.PyDict_SetItem(m, b, h8, h9)
	a = m.M
	if ia < 0 {
		c = b
		d = e
		goto a
	}
	a8 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[380])))
	ic = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[381])))
	id = m.Env.PyDict_SetItem(m, b, ib, ic)
	a = m.M
	if id < 0 {
		c = b
		d = e
		goto a
	}
	a9 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[382])))
	ig = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[383])))
	ih = m.Env.PyDict_SetItem(m, b, ie, ig)
	a = m.M
	if ih < 0 {
		c = b
		d = e
		goto a
	}
	ba = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[384])))
	ij = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[385])))
	ik = m.Env.PyDict_SetItem(m, b, ii, ij)
	a = m.M
	if ik < 0 {
		c = b
		d = e
		goto a
	}
	bb = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[386])))
	im = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[387])))
	in = m.Env.PyDict_SetItem(m, b, il, im)
	a = m.M
	if in < 0 {
		c = b
		d = e
		goto a
	}
	bc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[388])))
	ip = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[389])))
	iq = m.Env.PyDict_SetItem(m, b, io, ip)
	a = m.M
	if iq < 0 {
		c = b
		d = e
		goto a
	}
	bd = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[390])))
	is = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[391])))
	it = m.Env.PyDict_SetItem(m, b, ir, is)
	a = m.M
	if it < 0 {
		c = b
		d = e
		goto a
	}
	be = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[392])))
	iv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[393])))
	iw = m.Env.PyDict_SetItem(m, b, iu, iv)
	a = m.M
	if iw < 0 {
		c = b
		d = e
		goto a
	}
	bf = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[394])))
	iy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[395])))
	iz = m.Env.PyDict_SetItem(m, b, ix, iy)
	a = m.M
	if iz < 0 {
		c = b
		d = e
		goto a
	}
	bg = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[396])))
	iB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[397])))
	iC = m.Env.PyDict_SetItem(m, b, iA, iB)
	a = m.M
	if iC < 0 {
		c = b
		d = e
		goto a
	}
	bh = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[398])))
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[399])))
	iF = m.Env.PyDict_SetItem(m, b, iD, iE)
	a = m.M
	if iF < 0 {
		c = b
		d = e
		goto a
	}
	bi = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[400])))
	iH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[399])))
	iI = m.Env.PyDict_SetItem(m, b, iG, iH)
	a = m.M
	if iI < 0 {
		c = b
		d = e
		goto a
	}
	bj = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[401])))
	iK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[399])))
	iL = m.Env.PyDict_SetItem(m, b, iJ, iK)
	a = m.M
	if iL < 0 {
		c = b
		d = e
		goto a
	}
	bk = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[402])))
	iN = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[403])))
	iO = m.Env.PyDict_SetItem(m, b, iM, iN)
	a = m.M
	if iO < 0 {
		c = b
		d = e
		goto a
	}
	bl = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[404])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[405])))
	iR = m.Env.PyDict_SetItem(m, b, iP, iQ)
	a = m.M
	if iR < 0 {
		c = b
		d = e
		goto a
	}
	bm = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[406])))
	iT = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[407])))
	iU = m.Env.PyDict_SetItem(m, b, iS, iT)
	a = m.M
	if iU < 0 {
		c = b
		d = e
		goto a
	}
	bn = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[408])))
	iW = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[409])))
	iX = m.Env.PyDict_SetItem(m, b, iV, iW)
	a = m.M
	if iX < 0 {
		c = b
		d = e
		goto a
	}
	bo = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[410])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[411])))
	i0 = m.Env.PyDict_SetItem(m, b, iY, iZ)
	a = m.M
	if i0 < 0 {
		c = b
		d = e
		goto a
	}
	bp = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[412])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[413])))
	i3 = m.Env.PyDict_SetItem(m, b, i1, i2)
	a = m.M
	if i3 < 0 {
		c = b
		d = e
		goto a
	}
	bq = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[414])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[413])))
	i6 = m.Env.PyDict_SetItem(m, b, i4, i5)
	a = m.M
	if i6 < 0 {
		c = b
		d = e
		goto a
	}
	br = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[415])))
	i8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[413])))
	i9 = m.Env.PyDict_SetItem(m, b, i7, i8)
	a = m.M
	if i9 < 0 {
		c = b
		d = e
		goto a
	}
	bs = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[416])))
	jb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[413])))
	jc = m.Env.PyDict_SetItem(m, b, ja, jb)
	a = m.M
	if jc < 0 {
		c = b
		d = e
		goto a
	}
	bt = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[417])))
	je = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[418])))
	jf = m.Env.PyDict_SetItem(m, b, jd, je)
	a = m.M
	if jf < 0 {
		c = b
		d = e
		goto a
	}
	bu = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[419])))
	jh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[418])))
	ji = m.Env.PyDict_SetItem(m, b, jg, jh)
	a = m.M
	if ji < 0 {
		c = b
		d = e
		goto a
	}
	bv = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[420])))
	jk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[421])))
	jl = m.Env.PyDict_SetItem(m, b, jj, jk)
	a = m.M
	if jl < 0 {
		c = b
		d = e
		goto a
	}
	bw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[422])))
	jn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[423])))
	jo = m.Env.PyDict_SetItem(m, b, jm, jn)
	a = m.M
	if jo < 0 {
		c = b
		d = e
		goto a
	}
	bx = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[424])))
	jq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[423])))
	jr = m.Env.PyDict_SetItem(m, b, jp, jq)
	a = m.M
	if jr < 0 {
		c = b
		d = e
		goto a
	}
	by = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[425])))
	jt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[426])))
	ju = m.Env.PyDict_SetItem(m, b, js, jt)
	a = m.M
	if ju < 0 {
		c = b
		d = e
		goto a
	}
	bz = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[427])))
	jw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[426])))
	jx = m.Env.PyDict_SetItem(m, b, jv, jw)
	a = m.M
	if jx < 0 {
		c = b
		d = e
		goto a
	}
	bA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[428])))
	jz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[429])))
	jA = m.Env.PyDict_SetItem(m, b, jy, jz)
	a = m.M
	if jA < 0 {
		c = b
		d = e
		goto a
	}
	bB = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[430])))
	jC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[429])))
	jD = m.Env.PyDict_SetItem(m, b, jB, jC)
	a = m.M
	if jD < 0 {
		c = b
		d = e
		goto a
	}
	bC = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[431])))
	jF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[429])))
	jG = m.Env.PyDict_SetItem(m, b, jE, jF)
	a = m.M
	if jG < 0 {
		c = b
		d = e
		goto a
	}
	bD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[432])))
	jI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[429])))
	jJ = m.Env.PyDict_SetItem(m, b, jH, jI)
	a = m.M
	if jJ < 0 {
		c = b
		d = e
		goto a
	}
	bE = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[433])))
	jL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[434])))
	jM = m.Env.PyDict_SetItem(m, b, jK, jL)
	a = m.M
	if jM < 0 {
		c = b
		d = e
		goto a
	}
	bF = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[435])))
	jO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[434])))
	jP = m.Env.PyDict_SetItem(m, b, jN, jO)
	a = m.M
	if jP < 0 {
		c = b
		d = e
		goto a
	}
	bG = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[436])))
	jR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[437])))
	jS = m.Env.PyDict_SetItem(m, b, jQ, jR)
	a = m.M
	if jS < 0 {
		c = b
		d = e
		goto a
	}
	bH = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[438])))
	jU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[439])))
	jV = m.Env.PyDict_SetItem(m, b, jT, jU)
	a = m.M
	if jV < 0 {
		c = b
		d = e
		goto a
	}
	bI = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[440])))
	jX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[441])))
	jY = m.Env.PyDict_SetItem(m, b, jW, jX)
	a = m.M
	if jY < 0 {
		c = b
		d = e
		goto a
	}
	bJ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[442])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[443])))
	j1 = m.Env.PyDict_SetItem(m, b, jZ, j0)
	a = m.M
	if j1 < 0 {
		c = b
		d = e
		goto a
	}
	bK = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[444])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[443])))
	j4 = m.Env.PyDict_SetItem(m, b, j2, j3)
	a = m.M
	if j4 < 0 {
		c = b
		d = e
		goto a
	}
	bL = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[445])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[446])))
	j7 = m.Env.PyDict_SetItem(m, b, j5, j6)
	a = m.M
	if j7 < 0 {
		c = b
		d = e
		goto a
	}
	bM = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[447])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[448])))
	ka = m.Env.PyDict_SetItem(m, b, j8, j9)
	a = m.M
	if ka < 0 {
		c = b
		d = e
		goto a
	}
	bN = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[449])))
	kc = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[450])))
	kd = m.Env.PyDict_SetItem(m, b, kb, kc)
	a = m.M
	if kd < 0 {
		c = b
		d = e
		goto a
	}
	bO = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[451])))
	kf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[450])))
	kg = m.Env.PyDict_SetItem(m, b, ke, kf)
	a = m.M
	if kg < 0 {
		c = b
		d = e
		goto a
	}
	bP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[452])))
	ki = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[450])))
	kj = m.Env.PyDict_SetItem(m, b, kh, ki)
	a = m.M
	if kj < 0 {
		c = b
		d = e
		goto a
	}
	bQ = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[453])))
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[454])))
	km = m.Env.PyDict_SetItem(m, b, kk, kl)
	a = m.M
	if km < 0 {
		c = b
		d = e
		goto a
	}
	bR = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[455])))
	ko = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[456])))
	kp = m.Env.PyDict_SetItem(m, b, kn, ko)
	a = m.M
	if kp < 0 {
		c = b
		d = e
		goto a
	}
	bS = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[457])))
	kr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[458])))
	ks = m.Env.PyDict_SetItem(m, b, kq, kr)
	a = m.M
	if ks < 0 {
		c = b
		d = e
		goto a
	}
	bT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[459])))
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[460])))
	kv = m.Env.PyDict_SetItem(m, b, kt, ku)
	a = m.M
	if kv < 0 {
		c = b
		d = e
		goto a
	}
	bU = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[461])))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[462])))
	ky = m.Env.PyDict_SetItem(m, b, kw, kx)
	a = m.M
	if ky < 0 {
		c = b
		d = e
		goto a
	}
	bV = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[463])))
	kA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[464])))
	kB = m.Env.PyDict_SetItem(m, b, kz, kA)
	a = m.M
	if kB < 0 {
		c = b
		d = e
		goto a
	}
	bW = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[465])))
	kD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[466])))
	kE = m.Env.PyDict_SetItem(m, b, kC, kD)
	a = m.M
	if kE < 0 {
		c = b
		d = e
		goto a
	}
	bX = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[467])))
	kG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[468])))
	kH = m.Env.PyDict_SetItem(m, b, kF, kG)
	a = m.M
	if kH < 0 {
		c = b
		d = e
		goto a
	}
	bY = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[469])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[470])))
	kK = m.Env.PyDict_SetItem(m, b, kI, kJ)
	a = m.M
	if kK < 0 {
		c = b
		d = e
		goto a
	}
	bZ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[471])))
	kM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[472])))
	kN = m.Env.PyDict_SetItem(m, b, kL, kM)
	a = m.M
	if kN < 0 {
		c = b
		d = e
		goto a
	}
	b0 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[473])))
	kP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[474])))
	kQ = m.Env.PyDict_SetItem(m, b, kO, kP)
	a = m.M
	if kQ < 0 {
		c = b
		d = e
		goto a
	}
	b1 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[475])))
	kS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[476])))
	kT = m.Env.PyDict_SetItem(m, b, kR, kS)
	a = m.M
	if kT < 0 {
		c = b
		d = e
		goto a
	}
	b2 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[477])))
	kV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[478])))
	kW = m.Env.PyDict_SetItem(m, b, kU, kV)
	a = m.M
	if kW < 0 {
		c = b
		d = e
		goto a
	}
	b3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[479])))
	kY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[480])))
	kZ = m.Env.PyDict_SetItem(m, b, kX, kY)
	a = m.M
	if kZ < 0 {
		c = b
		d = e
		goto a
	}
	b4 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[481])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[482])))
	k2 = m.Env.PyDict_SetItem(m, b, k0, k1)
	a = m.M
	if k2 < 0 {
		c = b
		d = e
		goto a
	}
	b5 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[483])))
	k4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[484])))
	k5 = m.Env.PyDict_SetItem(m, b, k3, k4)
	a = m.M
	if k5 < 0 {
		c = b
		d = e
		goto a
	}
	b6 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[485])))
	k7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[486])))
	k8 = m.Env.PyDict_SetItem(m, b, k6, k7)
	a = m.M
	if k8 < 0 {
		c = b
		d = e
		goto a
	}
	b7 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[487])))
	la = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[488])))
	lb = m.Env.PyDict_SetItem(m, b, k9, la)
	a = m.M
	if lb < 0 {
		c = b
		d = e
		goto a
	}
	b8 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[489])))
	ld = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[490])))
	le = m.Env.PyDict_SetItem(m, b, lc, ld)
	a = m.M
	if le < 0 {
		c = b
		d = e
		goto a
	}
	b9 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[491])))
	lg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[492])))
	lh = m.Env.PyDict_SetItem(m, b, lf, lg)
	a = m.M
	if lh < 0 {
		c = b
		d = e
		goto a
	}
	ca = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[493])))
	lj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[492])))
	lk = m.Env.PyDict_SetItem(m, b, li, lj)
	a = m.M
	if lk < 0 {
		c = b
		d = e
		goto a
	}
	cb = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[494])))
	lm = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[492])))
	ln = m.Env.PyDict_SetItem(m, b, ll, lm)
	a = m.M
	if ln < 0 {
		c = b
		d = e
		goto a
	}
	cc = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[495])))
	lp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[496])))
	lq = m.Env.PyDict_SetItem(m, b, lo, lp)
	a = m.M
	if lq < 0 {
		c = b
		d = e
		goto a
	}
	cd = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[497])))
	ls = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[498])))
	lt = m.Env.PyDict_SetItem(m, b, lr, ls)
	a = m.M
	if lt < 0 {
		c = b
		d = e
		goto a
	}
	ce = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[499])))
	lv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[500])))
	lw = m.Env.PyDict_SetItem(m, b, lu, lv)
	a = m.M
	if lw < 0 {
		c = b
		d = e
		goto a
	}
	cf = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[501])))
	ly = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[502])))
	lz = m.Env.PyDict_SetItem(m, b, lx, ly)
	a = m.M
	if lz < 0 {
		c = b
		d = e
		goto a
	}
	cg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[503])))
	lB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[504])))
	lC = m.Env.PyDict_SetItem(m, b, lA, lB)
	a = m.M
	if lC < 0 {
		c = b
		d = e
		goto a
	}
	ch = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[505])))
	lE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[506])))
	lF = m.Env.PyDict_SetItem(m, b, lD, lE)
	a = m.M
	if lF < 0 {
		c = b
		d = e
		goto a
	}
	ci = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[507])))
	lH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[508])))
	lI = m.Env.PyDict_SetItem(m, b, lG, lH)
	a = m.M
	if lI < 0 {
		c = b
		d = e
		goto a
	}
	cj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[509])))
	lK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[510])))
	lL = m.Env.PyDict_SetItem(m, b, lJ, lK)
	a = m.M
	if lL < 0 {
		c = b
		d = e
		goto a
	}
	ck = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[511])))
	lN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[512])))
	lO = m.Env.PyDict_SetItem(m, b, lM, lN)
	a = m.M
	if lO < 0 {
		c = b
		d = e
		goto a
	}
	cl = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[513])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[512])))
	lR = m.Env.PyDict_SetItem(m, b, lP, lQ)
	a = m.M
	if lR < 0 {
		c = b
		d = e
		goto a
	}
	cm = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[514])))
	lT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[515])))
	lU = m.Env.PyDict_SetItem(m, b, lS, lT)
	a = m.M
	if lU < 0 {
		c = b
		d = e
		goto a
	}
	cn = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[516])))
	lW = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[517])))
	lX = m.Env.PyDict_SetItem(m, b, lV, lW)
	a = m.M
	if lX < 0 {
		c = b
		d = e
		goto a
	}
	co = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[518])))
	lZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[519])))
	l0 = m.Env.PyDict_SetItem(m, b, lY, lZ)
	a = m.M
	if l0 < 0 {
		c = b
		d = e
		goto a
	}
	cp = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[520])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[521])))
	l3 = m.Env.PyDict_SetItem(m, b, l1, l2)
	a = m.M
	if l3 < 0 {
		c = b
		d = e
		goto a
	}
	cq = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[522])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[523])))
	l6 = m.Env.PyDict_SetItem(m, b, l4, l5)
	a = m.M
	if l6 < 0 {
		c = b
		d = e
		goto a
	}
	cr = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[524])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[525])))
	l9 = m.Env.PyDict_SetItem(m, b, l7, l8)
	a = m.M
	if l9 < 0 {
		c = b
		d = e
		goto a
	}
	cs = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[526])))
	mb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[527])))
	mc = m.Env.PyDict_SetItem(m, b, ma, mb)
	a = m.M
	if mc < 0 {
		c = b
		d = e
		goto a
	}
	ct = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[528])))
	me = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[529])))
	mf = m.Env.PyDict_SetItem(m, b, md, me)
	a = m.M
	if mf < 0 {
		c = b
		d = e
		goto a
	}
	cu = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[530])))
	mh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[531])))
	mi = m.Env.PyDict_SetItem(m, b, mg, mh)
	a = m.M
	if mi < 0 {
		c = b
		d = e
		goto a
	}
	cv = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[532])))
	mk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[533])))
	ml = m.Env.PyDict_SetItem(m, b, mj, mk)
	a = m.M
	if ml < 0 {
		c = b
		d = e
		goto a
	}
	cw = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[534])))
	mn = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[535])))
	mo = m.Env.PyDict_SetItem(m, b, mm, mn)
	a = m.M
	if mo < 0 {
		c = b
		d = e
		goto a
	}
	cx = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[536])))
	mq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[537])))
	mr = m.Env.PyDict_SetItem(m, b, mp, mq)
	a = m.M
	if mr < 0 {
		c = b
		d = e
		goto a
	}
	cy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[538])))
	mt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[539])))
	mu = m.Env.PyDict_SetItem(m, b, ms, mt)
	a = m.M
	if mu < 0 {
		c = b
		d = e
		goto a
	}
	cz = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[540])))
	mw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[541])))
	mx = m.Env.PyDict_SetItem(m, b, mv, mw)
	a = m.M
	if mx < 0 {
		c = b
		d = e
		goto a
	}
	cA = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[542])))
	mz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[541])))
	mA = m.Env.PyDict_SetItem(m, b, my, mz)
	a = m.M
	if mA < 0 {
		c = b
		d = e
		goto a
	}
	cB = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[543])))
	mC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[541])))
	mD = m.Env.PyDict_SetItem(m, b, mB, mC)
	a = m.M
	if mD < 0 {
		c = b
		d = e
		goto a
	}
	cC = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[544])))
	mF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[541])))
	mG = m.Env.PyDict_SetItem(m, b, mE, mF)
	a = m.M
	if mG < 0 {
		c = b
		d = e
		goto a
	}
	cD = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[545])))
	mI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[546])))
	mJ = m.Env.PyDict_SetItem(m, b, mH, mI)
	a = m.M
	if mJ < 0 {
		c = b
		d = e
		goto a
	}
	cE = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[547])))
	mL = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[548])))
	mM = m.Env.PyDict_SetItem(m, b, mK, mL)
	a = m.M
	if mM < 0 {
		c = b
		d = e
		goto a
	}
	cF = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[549])))
	mO = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[550])))
	mP = m.Env.PyDict_SetItem(m, b, mN, mO)
	a = m.M
	if mP < 0 {
		c = b
		d = e
		goto a
	}
	cG = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[551])))
	mR = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[552])))
	mS = m.Env.PyDict_SetItem(m, b, mQ, mR)
	a = m.M
	if mS < 0 {
		c = b
		d = e
		goto a
	}
	cH = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[553])))
	mU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[554])))
	mV = m.Env.PyDict_SetItem(m, b, mT, mU)
	a = m.M
	if mV < 0 {
		c = b
		d = e
		goto a
	}
	cI = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[555])))
	mX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[556])))
	mY = m.Env.PyDict_SetItem(m, b, mW, mX)
	a = m.M
	if mY < 0 {
		c = b
		d = e
		goto a
	}
	cJ = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[557])))
	m0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[556])))
	m1 = m.Env.PyDict_SetItem(m, b, mZ, m0)
	a = m.M
	if m1 < 0 {
		c = b
		d = e
		goto a
	}
	cK = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[558])))
	m3 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[559])))
	m4 = m.Env.PyDict_SetItem(m, b, m2, m3)
	a = m.M
	if m4 < 0 {
		c = b
		d = e
		goto a
	}
	cL = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[560])))
	m6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[559])))
	m7 = m.Env.PyDict_SetItem(m, b, m5, m6)
	a = m.M
	if m7 < 0 {
		c = b
		d = e
		goto a
	}
	cM = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[561])))
	m9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[562])))
	na = m.Env.PyDict_SetItem(m, b, m8, m9)
	a = m.M
	if na < 0 {
		c = b
		d = e
		goto a
	}
	cN = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[563])))
	nc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[564])))
	nd = m.Env.PyDict_SetItem(m, b, nb, nc)
	a = m.M
	if nd < 0 {
		c = b
		d = e
		goto a
	}
	cO = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[565])))
	nf = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[564])))
	ng = m.Env.PyDict_SetItem(m, b, ne, nf)
	a = m.M
	if ng < 0 {
		c = b
		d = e
		goto a
	}
	cP = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[566])))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[564])))
	nj = m.Env.PyDict_SetItem(m, b, nh, ni)
	a = m.M
	if nj < 0 {
		c = b
		d = e
		goto a
	}
	cQ = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[567])))
	nl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[564])))
	nm = m.Env.PyDict_SetItem(m, b, nk, nl)
	a = m.M
	if nm < 0 {
		c = b
		d = e
		goto a
	}
	cR = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[568])))
	no = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[564])))
	np = m.Env.PyDict_SetItem(m, b, nn, no)
	a = m.M
	if np < 0 {
		c = b
		d = e
		goto a
	}
	cS = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[569])))
	nr = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[564])))
	ns = m.Env.PyDict_SetItem(m, b, nq, nr)
	a = m.M
	if ns < 0 {
		c = b
		d = e
		goto a
	}
	cT = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[570])))
	nu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[564])))
	nv = m.Env.PyDict_SetItem(m, b, nt, nu)
	a = m.M
	if nv < 0 {
		c = b
		d = e
		goto a
	}
	cU = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[571])))
	nx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[572])))
	ny = m.Env.PyDict_SetItem(m, b, nw, nx)
	a = m.M
	if ny < 0 {
		c = b
		d = e
		goto a
	}
	cV = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[573])))
	nA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[574])))
	nB = m.Env.PyDict_SetItem(m, b, nz, nA)
	a = m.M
	if nB < 0 {
		c = b
		d = e
		goto a
	}
	cW = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[575])))
	nD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[576])))
	nE = m.Env.PyDict_SetItem(m, b, nC, nD)
	a = m.M
	if nE < 0 {
		c = b
		d = e
		goto a
	}
	cX = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[577])))
	nG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[578])))
	nH = m.Env.PyDict_SetItem(m, b, nF, nG)
	a = m.M
	if nH < 0 {
		c = b
		d = e
		goto a
	}
	cY = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[579])))
	nJ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[580])))
	nK = m.Env.PyDict_SetItem(m, b, nI, nJ)
	a = m.M
	if nK < 0 {
		c = b
		d = e
		goto a
	}
	cZ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[581])))
	nM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[582])))
	nN = m.Env.PyDict_SetItem(m, b, nL, nM)
	a = m.M
	if nN < 0 {
		c = b
		d = e
		goto a
	}
	c0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[583])))
	nP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[584])))
	nQ = m.Env.PyDict_SetItem(m, b, nO, nP)
	a = m.M
	if nQ < 0 {
		c = b
		d = e
		goto a
	}
	c1 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[585])))
	nS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[584])))
	nT = m.Env.PyDict_SetItem(m, b, nR, nS)
	a = m.M
	if nT < 0 {
		c = b
		d = e
		goto a
	}
	c2 = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[586])))
	nV = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[587])))
	nW = m.Env.PyDict_SetItem(m, b, nU, nV)
	a = m.M
	if nW < 0 {
		c = b
		d = e
		goto a
	}
	c3 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[588])))
	nY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[589])))
	nZ = m.Env.PyDict_SetItem(m, b, nX, nY)
	a = m.M
	if nZ < 0 {
		c = b
		d = e
		goto a
	}
	c4 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[590])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[591])))
	n2 = m.Env.PyDict_SetItem(m, b, n0, n1)
	a = m.M
	if n2 < 0 {
		c = b
		d = e
		goto a
	}
	c5 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[592])))
	n4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[593])))
	n5 = m.Env.PyDict_SetItem(m, b, n3, n4)
	a = m.M
	if n5 < 0 {
		c = b
		d = e
		goto a
	}
	c6 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[594])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[595])))
	n8 = m.Env.PyDict_SetItem(m, b, n6, n7)
	a = m.M
	if n8 < 0 {
		c = b
		d = e
		goto a
	}
	c7 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[596])))
	oa = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[597])))
	ob = m.Env.PyDict_SetItem(m, b, n9, oa)
	a = m.M
	if ob < 0 {
		c = b
		d = e
		goto a
	}
	c8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[598])))
	od = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[597])))
	oe = m.Env.PyDict_SetItem(m, b, oc, od)
	a = m.M
	if oe < 0 {
		c = b
		d = e
		goto a
	}
	c9 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[599])))
	og = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[597])))
	oh = m.Env.PyDict_SetItem(m, b, of, og)
	a = m.M
	if oh < 0 {
		c = b
		d = e
		goto a
	}
	da = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[600])))
	oj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[597])))
	ok = m.Env.PyDict_SetItem(m, b, oi, oj)
	a = m.M
	if ok < 0 {
		c = b
		d = e
		goto a
	}
	db = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[601])))
	om = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[597])))
	on = m.Env.PyDict_SetItem(m, b, ol, om)
	a = m.M
	if on < 0 {
		c = b
		d = e
		goto a
	}
	dc = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[602])))
	op = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[603])))
	oq = m.Env.PyDict_SetItem(m, b, oo, op)
	a = m.M
	if oq < 0 {
		c = b
		d = e
		goto a
	}
	dd = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[604])))
	os = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[605])))
	ot = m.Env.PyDict_SetItem(m, b, or, os)
	a = m.M
	if ot < 0 {
		c = b
		d = e
		goto a
	}
	de = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[606])))
	ov = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[605])))
	ow = m.Env.PyDict_SetItem(m, b, ou, ov)
	a = m.M
	if ow < 0 {
		c = b
		d = e
		goto a
	}
	df = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[607])))
	oy = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[608])))
	oz = m.Env.PyDict_SetItem(m, b, ox, oy)
	a = m.M
	if oz < 0 {
		c = b
		d = e
		goto a
	}
	dg = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[609])))
	oB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[610])))
	oC = m.Env.PyDict_SetItem(m, b, oA, oB)
	a = m.M
	if oC < 0 {
		c = b
		d = e
		goto a
	}
	dh = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[611])))
	oE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[612])))
	oF = m.Env.PyDict_SetItem(m, b, oD, oE)
	a = m.M
	if oF < 0 {
		c = b
		d = e
		goto a
	}
	di = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[613])))
	oH = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[614])))
	oI = m.Env.PyDict_SetItem(m, b, oG, oH)
	a = m.M
	if oI < 0 {
		c = b
		d = e
		goto a
	}
	dj = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[615])))
	oK = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[616])))
	oL = m.Env.PyDict_SetItem(m, b, oJ, oK)
	a = m.M
	if oL < 0 {
		c = b
		d = e
		goto a
	}
	dk = 485
	dl = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[233])))
	oN = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[617])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, b)
	a = m.M
	if oO < 0 {
		c = b
		d = dk
		goto a
	}
	dm = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[233])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[618])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, b)
	a = m.M
	if oR < 0 {
		c = b
		d = dk
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dn {
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = do
	if do != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		j = 706
		goto b
	}
	i = 706
	dp = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[619])))
	oT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[620])))
	oU = m.Env.PyDict_SetItem(m, f, oS, oT)
	a = m.M
	if oU < 0 {
		c = f
		d = i
		goto a
	}
	dq = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[621])))
	oW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[622])))
	oX = m.Env.PyDict_SetItem(m, f, oV, oW)
	a = m.M
	if oX < 0 {
		c = f
		d = i
		goto a
	}
	dr = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[623])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[622])))
	o0 = m.Env.PyDict_SetItem(m, f, oY, oZ)
	a = m.M
	if o0 < 0 {
		c = f
		d = i
		goto a
	}
	ds = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[624])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[625])))
	o3 = m.Env.PyDict_SetItem(m, f, o1, o2)
	a = m.M
	if o3 < 0 {
		c = f
		d = i
		goto a
	}
	dt = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[626])))
	o5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[625])))
	o6 = m.Env.PyDict_SetItem(m, f, o4, o5)
	a = m.M
	if o6 < 0 {
		c = f
		d = i
		goto a
	}
	du = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[627])))
	o8 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[625])))
	o9 = m.Env.PyDict_SetItem(m, f, o7, o8)
	a = m.M
	if o9 < 0 {
		c = f
		d = i
		goto a
	}
	dv = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[628])))
	pb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[629])))
	pc = m.Env.PyDict_SetItem(m, f, pa, pb)
	a = m.M
	if pc < 0 {
		c = f
		d = i
		goto a
	}
	dw = 705
	dx = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[233])))
	pe = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[630])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, f)
	a = m.M
	if pf < 0 {
		c = f
		d = dw
		goto a
	}
	dy = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[233])))
	ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[631])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, f)
	a = m.M
	if pi < 0 {
		c = f
		d = dw
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		dH = dB
		goto h
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	return dD
}
func Fn9470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gV, b, bS, gW, aK, bT, bi, bU, bj, bV, gX, gY, bk, bW, bl, bX int32
	var aL, gZ, g0, g1, g2, g3, bY, bm, bn, bZ, g4, b0, b1, bo, X, Y int32
	var g5, g6, g7, g8, b2, bp, c, b3, b4, g9, ha, at, b5, b6, b7, b8 int32
	var b9, hb, ca, hc, cb, hd, he, B, cc, cd, ce, hf, hg, cf, hh, cg int32
	var hi, hj, n, hk, ch, ci, hl, hm, hn, cj, ho, ck, aM, cl, cm, cn int32
	var hp, co, hq, cp, hr, hs, t, ht, cq, cr, C, hu, cs, ct, hv, hw int32
	var cu, cv, cw, hx, bq, hy, au, cx, cy, hz, hA, hB, cz, br, z, hC int32
	var cA, hD, cB, hE, hF, Z, cC, hG, hH, aN, aO, cD, cE, cF, cG, av int32
	var cH, aa, cI, d, cJ, cK, cL, cM, cN, cO, aw, hI, cP, hJ, cQ, hK int32
	var hL, u, hM, cR, cS, D, hN, cT, cU, hO, hP, cV, e, hQ, cW, cX int32
	var E, cY, cZ, c0, aP, hR, F, c1, hS, aQ, bs, c2, c3, c4, c5, ax int32
	var ab, c6, c7, c8, ay, c9, da, db, dc, dd, de, df, dg, dh, aR, hT int32
	var bt, G, hU, di, bu, dj, bv, dk, hV, aS, v, w, hW, dl, hX, dm int32
	var hY, hZ, o, aT, aU, dn, bw, ac, H, do, dp, dq, dr, ds, h0, dt int32
	var h1, du, h2, h3, dv, dw, dx, dy, bx, h4, dz, h5, h6, h7, dA, h8 int32
	var h9, dB, ia, dC, dD, dE, dF, I, dG, dH, dI, ib, ic, by, bz, dJ int32
	var dK, id, aV, aW, az, bA, bB, ie, ig, bC, bD, dL, dM, aX, aY, ad int32
	var dN, dO, bE, p, q, ih, bF, dP, dQ, bG, dR, dS, dT, ii, ij, aA int32
	var dU, dV, dW, dX, dY, dZ, d0, ik, d1, il, d2, im, d3, d4, J, K int32
	var L, N, d5, d6, in, io, d7, ip, iq, ir, is, O, d8, d9, ea, eb int32
	var ec, ed, k, l, A, aZ, ee, ef, a0, eg, eh, ei, ae, af, ag, ah int32
	var it, ej, iu, iv, iw, ek, ix, iy, iz, iA, r, el, em, en, eo, iB int32
	var iC, iD, iE, iF, bH, ep, eq, iG, bI, er, a1, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, a2, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, P, Q, eR, eS, eT, f, iH, eU, eV, R, eW int32
	var eX, eY, a3, iI, S, eZ, iJ, a4, bJ, e0, e1, e2, e3, aB, ai, e4 int32
	var e5, e6, aC, e7, e8, e9, fa, fb, fc, fd, fe, ff, a5, iK, bK, T int32
	var iL, fg, bL, fh, bM, fi, iM, U, g, h, iN, fj, iO, fk, iP, iQ int32
	var x, fl, fm, V, W, aj, fn, fo, fp, fq, fr, fs, ft, fu, fv, iR int32
	var fw, iS, fx, iT, iU, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, iV int32
	var fI, iW, fJ, iX, iY, iZ, fK, i0, i1, i2, i3, ak, fL, fM, fN, fO int32
	var i4, i5, bN, bO, fP, fQ, a6, fR, fS, fT, al, am, an, ao, i6, fU int32
	var i7, i8, i9, fV, ja, jb, jc, jd, s, fW, fX, fY, fZ, je, jf, jg int32
	var jh, ji, bP, f0, f1, jj, bQ, f2, f3, f4, f5, f6, f7, f8, a7, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, a8, gk, gl, gm, gn, aD int32
	var a9, gp, gq, i, j, gr, aE, aF, aG, aH, ba, gs, gt, bR, gu, gv int32
	var gw, gx, gy, gz, gA, bb, gB, gC, bc, gD, gE, gF, ap, aq, ar, as int32
	var gG, gH, gI, gJ, gK, gL, y, bd, gM, gN, be, gO, gP, aI, bf, jk int32
	var jl, jm, bg, gQ, gR, bh, gS, gT, gU, aJ int32
	var jn int64
	var jo float64
	_, _, _ = g1, h7, jm
	gV = m.G0
	b = gV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bS = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gW
	jn = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jn
	if l3 == 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto i
	}
	if aK == 0 {
		goto ag
	}
	bT = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto ah
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 18228
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 24961
	gZ = m.G10
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, aL+94797, b+16)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh == 0 {
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gS {
		goto q
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT
	if gT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	gU = m.G1
	Fn9351(m, gU+18185, 194, gU+3646)
	a = m.M
	aJ = 0
k:
	m.G0 = b + 112
	return aJ
i:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gQ {
		goto j
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR
	if gR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 18228
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf + 24961
	jk = m.G10
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, bf+94797, b+48)
	a = m.M
	goto i
bc:
	aI = X + 2
	goto e
bd:
	aI = X + 3
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
be:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	at = m.Env.PyObject_VectorcallMethod(m, ha, b+80, int32(-2147483647), b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto ai
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	if at != 0 {
		goto bf
	}
	i = b7
	j = 195
a:
	gr = 0
	aE = i
	aF = gr
	aG = gr
	aH = j
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba == 0 {
		goto r
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gs {
		goto r
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gt
	if gt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	gx = aE
	gy = aF
	gz = aG
	gA = aH
bg:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto s
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto s
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bc == 0 {
		goto t
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto t
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	gF = m.G1
	Fn9351(m, gF+18185, gA, gF+3646)
	a = m.M
	ap = gx
	aq = gy
	ar = 0
	as = gz
aj:
	if aq == 0 {
		goto u
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gG {
		goto u
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gH
	if gH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	gI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gI {
		goto v
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gJ
	if gJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ap == 0 {
		y = ar
		goto f
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gK {
		y = ar
		goto f
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gL
	if gL != 0 {
		y = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	y = ar
f:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto w
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gM {
		goto w
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gN
	if gN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == 0 {
		aJ = y
		goto k
	}
	gO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gO {
		aJ = y
		goto k
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gP
	if gP != 0 {
		aJ = y
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aJ = y
	goto k
ak:
	bY = (2 - l2) & 3
	if bY == 0 {
		bo = l2
		goto bh
	}
	bm = l2
	bn = b + 72 + l2<<2
	bZ = bY
bi:
	g4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if g4 == 0 {
		aI = bm
		goto e
	}
	b0 = bm + 1
	b1 = bZ + -1
	if b1 != 0 {
		bm = b0
		bn = bn + 4
		bZ = b1
		goto bi
	}
	bo = b0
bh:
	if uint32(l2+1) < 3 {
		goto l
	}
	X = bo
	Y = b + 72 + bo<<2
bj:
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g5 == 0 {
		aI = X
		goto e
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if g6 != 0 {
		goto bk
	}
	aI = X + 1
	goto e
a9:
	g2 = m.G1
	g3 = Fn9438(m, l3, bT, b+80, b+72, l2, aK, g2+18228)
	a = m.M
	if g3 < 0 {
		goto i
	}
	goto ak
ag:
	if l2 != 2 {
		goto bb
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bW + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto l
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bV + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	gX = m.G1
	gY = Fn9438(m, l3, bT, b+80, b+72, l2, aK, gX+18228)
	a = m.M
	if gY < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ak
ba:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bU + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	goto ah
bk:
	g7 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if g7 == 0 {
		goto bc
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if g8 == 0 {
		goto bd
	}
	b2 = X + 4
	if b2 != 2 {
		X = b2
		Y = Y + 16
		goto bj
	}
	goto l
al:
	gw = 0
	gx = gw
	gy = gu
	gz = gw
	gA = gv
	goto bg
x:
	gu = 0
	gv = bR
	goto al
bf:
	b8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b8 {
		goto am
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b9
	if b9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	hb = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[635])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cb == 0 {
		goto bp
	}
	hd = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	B = hd
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	cc = 196
	if B == 0 {
		bR = cc
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto an
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hf = m.G5
	if B == hf {
		goto ao
	}
	hg = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[635])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cg == 0 {
		goto br
	}
	hi = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	n = hi
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == 0 {
		bR = cc
		goto x
	}
	hk = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[636])))
	if n != ch {
		goto bt
	}
	aM = 1
y:
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	if aM == cn {
		goto ao
	}
	hp = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[637])))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if cp == 0 {
		goto bu
	}
	hr = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	t = hr
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if t != 0 {
		goto bw
	}
	bR = 197
	goto x
bp:
	he = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	B = he
	goto bq
z:
	i = 0
	j = 197
	goto a
A:
	iH = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[638])))
	R = m.Env.X_PyType_Lookup(m, eU, eV)
	a = m.M
	if R == 0 {
		goto bx
	}
	eW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+136))
	if eX != 0 {
		goto by
	}
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	S = R
	eZ = eW
bA:
	iJ = m.G21
	if eZ == iJ {
		goto bB
	}
	aB = S
	ai = 0
	e4 = b + 84
	e5 = -2147483648
bC:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	aC = Fn9344(m, aB, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	if ai == e6 {
		goto B
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e7 {
		goto B
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e8
	if e8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e9 {
		goto aq
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fa
	if fa != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	if aC == fb {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fe {
		goto as
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ff
	if ff != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bK = iK
bD:
	T = *(*int32)(unsafe.Add(a, uint32(bK)))
	if T == 0 {
		goto bE
	}
	iL = m.G5
	if T != iL {
		goto bF
	}
bE:
	fg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if fg != 0 {
		bK = fg
		goto bD
	}
	bL = 0
	U = bL
	g = bL
	h = bL
bG:
	iN = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[639])))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if fk == 0 {
		goto bH
	}
	iP = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, c, fj)
	a = m.M
	x = iP
bI:
	if x == 0 {
		goto g
	}
	fl = 0
	fm = m.Env.PyObject_Size(m, bp)
	a = m.M
	if fm == -1 {
		aj = fl
		goto at
	}
	V = m.Env.PyLong_FromSsize_t(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if V == 0 {
		aj = fl
		goto at
	}
	W = Fn9471(m, x, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W != 0 {
		goto bJ
	}
	aj = V
at:
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fn {
		goto au
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	if aj == 0 {
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fp {
		goto g
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fq
	if fq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		goto D
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fR {
		goto D
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fS
	if fS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	fT = m.G1
	Fn9351(m, fT+18185, 198, fT+3646)
	a = m.M
	Fn9457(m, a5, b+100, b+104, b+108)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if ao == 0 {
		goto E
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(i6)+64))
	if fU != 0 {
		goto bK
	}
	i7 = m.Env.PyObject_Call(m, f, ao, int32(0))
	a = m.M
	s = i7
av:
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fW {
		goto aw
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	if fX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	fY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fY {
		goto ax
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fZ
	if fZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	if s == 0 {
		goto E
	}
	je = m.G12
	if s == je {
		goto ay
	}
	jf = m.G11
	if s == jf {
		goto ay
	}
	jg = m.G5
	if s != jg {
		goto bL
	}
ay:
	jh = m.G12
	bP = base.B2i32(s == jh)
bM:
	f0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f0 {
		goto az
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f1
	if f1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	if bP < 0 {
		goto E
	}
	if bP != 0 {
		goto bN
	}
	jj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, jj, al, am, an)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
E:
	gj = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = U
	if a8 == 0 {
		goto F
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gk {
		goto F
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gl
	if gl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto G
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	aD = 0
	a9 = 197
	if g == aD {
		i = aD
		j = a9
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		i = aD
		j = a9
		goto a
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		i = aD
		j = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = aD
	j = a9
	goto a
ao:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[640])))
	bq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[641])))
	hy = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bq, hy)
	a = m.M
	if au == cv {
		goto bO
	}
	cx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cx + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	z = au
bQ:
	hC = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[642])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cB == 0 {
		goto bR
	}
	hE = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	Z = hE
bS:
	cC = 200
	if Z != 0 {
		goto bT
	}
	i = 0
	j = cC
	goto a
br:
	hj = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	n = hj
	goto bs
bt:
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hl = m.G34
	if ci == hl {
		hm = *(*int32)(unsafe.Add(a, uint32(n)+8))
		aM = hm & 1
		goto y
	}
	hn = m.G33
	if ci == hn {
		jo = *(*float64)(unsafe.Add(a, uint32(n)+8))
		aM = base.F64_eq(jo, float64(0))
		goto y
	}
	cj = 0
	ho = m.Env.PyObject_RichCompare(m, n, ch, int32(2))
	a = m.M
	ck = Fn9452(m, ho)
	a = m.M
	if cj <= ck {
		aM = ck
		goto y
	}
	i = cj
	j = 196
	goto a
bu:
	hs = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	t = hs
	goto bv
bw:
	ht = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[643])))
	C = m.Env.X_PyType_Lookup(m, cq, cr)
	a = m.M
	if C == 0 {
		goto bU
	}
	hu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(hu)+136))
	if cs != 0 {
		goto bV
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		f = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ct + 1
	f = C
	goto A
bV:
	cu = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, C, t, cq)
	a = m.M
	if cu != 0 {
		f = cu
		goto A
	}
	goto z
bU:
	hv = m.G4
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	m.Env.PyErr_SetObject(m, hw, cr)
	a = m.M
	goto z
bO:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aA
	}
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cy, hA)
	a = m.M
	if hB != 0 {
		goto bW
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	i = cz
	j = 200
	goto a
aA:
	br = Fn9354(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	if br != 0 {
		z = br
		goto bQ
	}
	i = 0
	j = 200
	goto a
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bR:
	hF = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	Z = hF
	goto bS
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hH = m.G21
	if hG == hH {
		goto bX
	}
	av = z
	cH = b + 84
	aa = 0
	cI = -2147483646
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	d = Fn9344(m, av, cH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if aa == 0 {
		goto H
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto H
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto aB
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cN {
		goto aC
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cO
	if cO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	if d == aw {
		aE = aw
		aF = aw
		aG = aw
		aH = cC
		goto m
	}
	hI = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[637])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if cQ == 0 {
		goto bZ
	}
	hK = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	u = hK
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	if u != 0 {
		goto b1
	}
	gu = d
	gv = 201
	goto al
bX:
	aN = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cD {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD + 1
b2:
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cE + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cF {
		goto aD
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cG
	if cG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	av = aO
	cH = b + 80
	aa = aN
	cI = 3
	goto bY
bZ:
	hL = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	u = hL
	goto b0
b1:
	hM = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[643])))
	D = m.Env.X_PyType_Lookup(m, cR, cS)
	a = m.M
	if D == 0 {
		goto b4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hN)+136))
	if cT != 0 {
		goto b5
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		e = D
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cU + 1
	e = D
aE:
	hQ = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[638])))
	E = m.Env.X_PyType_Lookup(m, cW, cX)
	a = m.M
	if E == 0 {
		goto b6
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+136))
	if cZ != 0 {
		goto b7
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = c0 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = E
	c1 = cY
b9:
	hS = m.G21
	if c1 == hS {
		goto ca
	}
	ax = F
	ab = 0
	c6 = b + 84
	c7 = -2147483648
cb:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ay = Fn9344(m, ax, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	if ab == c8 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	db = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < db {
		goto aF
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dc
	if dc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	if ay == dd {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		goto aG
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		goto aH
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	bt = hT
cc:
	G = *(*int32)(unsafe.Add(a, uint32(bt)))
	if G == 0 {
		goto cd
	}
	hU = m.G5
	if G != hU {
		goto ce
	}
cd:
	di = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if di != 0 {
		bt = di
		goto cc
	}
	bu = 0
	aS = bu
	v = bu
	w = bu
cf:
	hW = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[639])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dm == 0 {
		goto cg
	}
	hY = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, c, dl)
	a = m.M
	o = hY
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	if o != 0 {
		goto ci
	}
	ec = 202
cj:
	ed = 0
	k = ed
	l = ed
	A = ec
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ee {
		goto K
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ef
	if ef != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
L:
	ei = m.G1
	Fn9351(m, ei+18185, A, ei+3646)
	a = m.M
	Fn9457(m, aR, b+104, b+108, b+100)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if ah == 0 {
		goto M
	}
	it = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(it)+64))
	if ej != 0 {
		goto ck
	}
	iu = m.Env.PyObject_Call(m, e, ah, int32(0))
	a = m.M
	r = iu
aI:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto aK
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	if r == 0 {
		goto M
	}
	iB = m.G12
	if r == iB {
		goto aL
	}
	iC = m.G11
	if r == iC {
		goto aL
	}
	iD = m.G5
	if r != iD {
		goto cl
	}
aL:
	iE = m.G12
	bH = base.B2i32(r == iE)
cm:
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto aM
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eq
	if eq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	if bH < 0 {
		goto M
	}
	if bH != 0 {
		goto cn
	}
	iG = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9376(m, iG, ae, af, ag)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
M:
	er = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aS
	if a1 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if v == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	if w == 0 {
		goto P
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	aE = k
	aF = d
	aG = l
	aH = 201
	goto m
c:
	eR = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < eS {
		ap = P
		aq = d
		ar = eR
		as = Q
		goto aj
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = eS + 1
	ap = P
	aq = d
	ar = eT
	as = Q
	goto aj
aN:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	P = eO
	Q = eP
	goto c
n:
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		goto aO
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if O != 0 {
		goto co
	}
	aE = p
	aF = d
	aG = q
	aH = 201
	goto m
cp:
	in = m.G1
	io = m.Env.Py_EnterRecursiveCall(m, in+12646)
	a = m.M
	if io != 0 {
		O = d0
		goto n
	}
	d7 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, e, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d7 != 0 {
		O = d7
		goto n
	}
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip != 0 {
		goto cq
	}
	iq = m.G1
	ir = m.G14
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	m.Env.PyErr_SetString(m, is, iq+45831)
	a = m.M
cq:
	O = 0
	goto n
h:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		k = J
		l = K
		A = N
		goto b
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		k = J
		l = K
		A = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	k = J
	l = K
	A = N
	goto b
aP:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	p = bE
	q = bE
cr:
	ih = Fn9450(m, ad, dO, b+96, b+100, b+108, dN)
	a = m.M
	switch ih + 1 {
	case 0:
		goto cs
	case 1:
		goto ct
	default:
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto Q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		goto Q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto R
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto R
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dT + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, ij, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto aQ
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if aA != 0 {
		goto cv
	}
	k = bG
	l = bF
	A = 204
	goto b
aR:
	ad = I
	dN = dF
	dO = 0
	goto aP
o:
	aE = aX
	aF = d
	aG = 0
	aH = aY
	goto m
aS:
	aX = 0
	aY = 201
	goto o
b5:
	cV = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, D, u, cR)
	a = m.M
	if cV != 0 {
		e = cV
		goto aE
	}
	goto aS
b4:
	hO = m.G4
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	m.Env.PyErr_SetObject(m, hP, cS)
	a = m.M
	goto aS
J:
	bC = 0
	bD = 201
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		aX = bC
		aY = bD
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	if dM != 0 {
		aX = bC
		aY = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aX = bC
	aY = bD
	goto o
b6:
	ie = m.G4
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetObject(m, ig, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto J
b7:
	aP = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, E, u, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	if aP == 0 {
		goto J
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	F = aP
	c1 = hR
	goto b9
ca:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c2 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2 + 1
cw:
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c3 + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto aT
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	ax = aQ
	ab = bs
	c6 = b + 80
	c7 = 1
	goto cb
ce:
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dj + 1
cy:
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dk + 1
cz:
	hV = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aS = G
	v = bv
	w = hV
	goto cf
cg:
	hZ = m.Env.PyObject_GetAttr(m, c, dl)
	a = m.M
	o = hZ
	goto ch
ci:
	aT = 202
	aU = 0
	dn = m.Env.PyObject_Size(m, bp)
	a = m.M
	if dn == -1 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	bw = m.Env.PyObject_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bw == -1 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	ac = m.Env.PyLong_FromSsize_t(m, dn-bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if ac == 0 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	H = Fn9471(m, o, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	if H == 0 {
		J = 0
		K = aU
		L = o
		N = aT
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < do {
		goto aU
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dp
	if dp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto aV
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	h0 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[639])))
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h1)+76))
	if du == ds {
		goto cA
	}
	h2 = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, c, dt, H)
	a = m.M
	dv = h2
cB:
	dw = 0
	if dw <= dv {
		goto cC
	}
	k = 0
	l = dw
	A = 202
	goto b
cA:
	h3 = m.Env.PyObject_SetAttr(m, c, dt, H)
	a = m.M
	dv = h3
	goto cB
cC:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto aW
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	h4 = m.G5
	if d != h4 {
		goto cD
	}
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dz + 18391
	h5 = m.G4
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, dz+95018, b)
	a = m.M
	dH = bx
cE:
	k = 0
	l = dH
	A = 203
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	if az != 0 {
		ad = az
		dN = bA
		dO = bB
		goto aP
	}
	ec = 203
	goto cj
p:
	az = aV
	bA = 0
	bB = aW
	goto S
cF:
	id = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aV = id
	aW = 0
	goto p
cG:
	dI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ib = m.G31
	if dI == ib {
		goto aR
	}
	ic = m.G30
	if dI == ic {
		goto aR
	}
	by = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bz = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		aV = by
		aW = bz
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dK
	if dK != 0 {
		aV = by
		aW = bz
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aV = by
	aW = bz
	goto p
cD:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = m.G9
	h9 = m.G1
	if dA == h8 {
		goto cH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[645])))
	ia = m.G32
	if dA != ia {
		goto cI
	}
cH:
	dC = m.Env.PyDict_Size(m, d)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if dD <= 1073741823 {
		goto cJ
	}
	az = d
	bA = 1
	bB = dC
	goto S
cI:
	if dB == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dF = 0
	I = m.Env.PyObject_VectorcallMethod(m, dB, b+80, int32(-2147483647), dF)
	a = m.M
	if I != 0 {
		goto cG
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dG
	dH = dG
	goto cE
cJ:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + dE
	az = d
	bA = dE
	bB = dC
	goto S
cs:
	d3 = 203
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d4 == 0 {
		k = p
		l = q
		A = d3
		goto b
	}
	J = p
	K = q
	L = d4
	N = d3
	goto h
ct:
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto aX
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	Fn9332(m, v)
	a = m.M
	Fn9332(m, aS)
	a = m.M
	Fn9332(m, w)
	a = m.M
	ik = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[646])))
	il = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(il)+64))
	if d2 != 0 {
		goto cp
	}
	im = m.Env.PyObject_Call(m, e, d1, int32(0))
	a = m.M
	O = im
	goto n
cv:
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		goto aY
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	p = bG
	q = bF
	goto cr
co:
	ea = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ea {
		P = p
		Q = q
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eb
	if eb != 0 {
		P = p
		Q = q
		goto c
	}
	eO = p
	eP = q
	eQ = O
	goto aN
cn:
	if ae == 0 {
		goto T
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto T
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eA
	if af == eA {
		goto U
	}
	eB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eB {
		goto U
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eC
	if eC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eD
	if ag == eD {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto V
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	eG = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = aS
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	if a2 == eH {
		goto W
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eI {
		goto W
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eJ
	if eJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto X
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if w == 0 {
		P = k
		Q = l
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eM {
		P = k
		Q = l
		goto c
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eN
	if eN != 0 {
		P = k
		Q = l
		goto c
	}
	eO = k
	eP = l
	eQ = w
	goto aN
ck:
	iv = m.G1
	iw = m.Env.Py_EnterRecursiveCall(m, iv+12646)
	a = m.M
	if iw != 0 {
		goto aZ
	}
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, e, ah, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ek != 0 {
		r = ek
		goto aI
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto aZ
	}
	iy = m.G1
	iz = m.G14
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+45831)
	a = m.M
aZ:
	r = 0
	goto aI
cl:
	iF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bH = iF
	goto cm
d:
	gg = m.G5
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		y = gg
		goto f
	}
	gi = m.G5
	*(*int32)(unsafe.Add(a, uint32(gi))) = gh + 1
	y = gi
	goto f
a0:
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	goto d
C:
	bN = 0
	bO = 197
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		i = bN
		j = bO
		goto a
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		i = bN
		j = bO
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = bN
	j = bO
	goto a
bx:
	i4 = m.G4
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetObject(m, i5, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto C
by:
	a3 = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, R, t, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if a3 == 0 {
		goto C
	}
	iI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	S = a3
	eZ = iI
	goto bA
bB:
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
cK:
	e1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e1 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	e2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	aB = a4
	ai = bJ
	e4 = b + 80
	e5 = 1
	goto bC
bF:
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fh + 1
cM:
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fi {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fi + 1
cN:
	iM = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	g = iM
	h = bM
	goto bG
bH:
	iQ = m.Env.PyObject_GetAttr(m, c, fj)
	a = m.M
	x = iQ
	goto bI
bJ:
	fr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fr {
		goto a2
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fs
	if fs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ft {
		goto a3
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fu
	if fu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fv
	iR = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[639])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(iS)+76))
	if fx == fv {
		goto cO
	}
	iT = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, c, fw, W)
	a = m.M
	fy = iT
cP:
	if fy < 0 {
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fz {
		goto a4
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fA
	if fA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fB
	if h == fB {
		goto Y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto Y
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	if U == 0 {
		goto Z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	if g == 0 {
		goto aa
	}
	fG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fG {
		goto aa
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fH
	if fH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	iV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[646])))
	iW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(iW)+64))
	if fJ != 0 {
		goto cQ
	}
	iX = m.Env.PyObject_Call(m, f, fI, int32(0))
	a = m.M
	ak = iX
a5:
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto a6
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	if fM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	if ak == 0 {
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fN {
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fO
	if fO != 0 {
		goto d
	}
	gf = ak
	goto a0
cO:
	iU = m.Env.PyObject_SetAttr(m, c, fw, W)
	a = m.M
	fy = iU
	goto cP
cQ:
	iY = m.G1
	iZ = m.Env.Py_EnterRecursiveCall(m, iY+12646)
	a = m.M
	if iZ != 0 {
		goto a7
	}
	fK = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, f, fI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fK != 0 {
		ak = fK
		goto a5
	}
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 != 0 {
		goto a7
	}
	i1 = m.G1
	i2 = m.G14
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	m.Env.PyErr_SetString(m, i3, i1+45831)
	a = m.M
a7:
	ak = 0
	goto a5
bK:
	i8 = m.G1
	i9 = m.Env.Py_EnterRecursiveCall(m, i8+12646)
	a = m.M
	if i9 != 0 {
		goto a8
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, f, ao, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		s = fV
		goto av
	}
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja != 0 {
		goto a8
	}
	jb = m.G1
	jc = m.G14
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+45831)
	a = m.M
a8:
	s = 0
	goto av
bL:
	ji = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bP = ji
	goto bM
bN:
	if al == 0 {
		goto ab
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f2 {
		goto ab
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	if f3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	if am == 0 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	if an == 0 {
		goto ad
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f6 {
		goto ad
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f7
	if f7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	f8 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = U
	if a7 == 0 {
		goto ae
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f9 {
		goto ae
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ga
	if ga != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ae:
	if h == 0 {
		goto af
	}
	gb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gb {
		goto af
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gc
	if gc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if g == 0 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gd {
		goto d
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ge
	if ge != 0 {
		goto d
	}
	gf = g
	goto a0
}
func Fn9483(m *base.Module, l0 int32) int32 {
	a := m.M
	var fH, e, fI, bX, fJ, fK, fL, bY, bZ, aS, a9, b0, b1, b2, b3, b4 int32
	var b5, ba, fM, fN, fO, fP, bb, b6, bc, b7, fQ, b8, bd, fR, b9, fS int32
	var ca, cb, cc, cd, ce, cf, cg, be, l, ar, ch, ci, bf, fT, fU, V int32
	var aT, P, fV, fW, cj, ck, fX, cl, cm, bg, as, fY, fZ, bh, aU, bi int32
	var bj, aV, aW, bk, bl, aX, bm, f0, f1, cn, co, aY, f2, aZ, cp, cq int32
	var f3, cr, cs, bn, a0, ct, f4, cu, cv, bo, bp, cw, cx, cy, cz, cA int32
	var bq, br, bs, f5, f6, f7, cB, f8, cC, f9, cD, ga, cE, at, cF, cG int32
	var cH, cI, gb, gc, cJ, gd, ge, gf, gg, bt, gh, gi, gj, gk, bu, gl int32
	var gm, cK, gn, gp, gq, gr, gs, gt, cL, gu, W, gv, Q, cM, gw, cN int32
	var X, gx, gy, gz, cO, cP, cQ, cR, cS, gA, gB, R, cT, gC, cU, Y int32
	var gD, gE, gF, cV, cW, cX, cY, bv, gG, gH, gI, z, cZ, c0, a1, c1 int32
	var Z, gJ, gK, gL, c2, c3, aa, gM, gN, gO, c4, c5, c6, c7, c8, gP int32
	var gQ, S, c9, gR, da, ab, gS, gT, gU, db, dc, dd, de, a2, gV, gW int32
	var gX, gY, n, bw, df, dg, ac, dh, ad, gZ, g0, g1, di, dj, ae, g2 int32
	var g3, g4, dk, dl, af, g5, g6, g7, dm, dn, do, dp, dq, g8, g9, T int32
	var dr, ha, ds, ag, hb, hc, hd, dt, du, dv, dw, dx, he, hf, au, hg int32
	var hh, ah, dy, dz, dA, dB, hi, hj, hk, dC, dD, hl, hm, ai, hn, ho int32
	var av, aj, dE, dF, dG, dH, bx, dI, hp, hq, hr, dJ, dK, hs, ht, ak int32
	var hu, hv, U, dL, dM, hw, hx, al, dN, r, dO, dP, dQ, dR, hy, hz int32
	var dS, dT, dU, by, a3, bz, dV, I, dW, dX, hA, hB, hC, dY, dZ, hD int32
	var hE, am, hF, hG, hH, aw, hI, hJ, s, d0, d1, d2, d3, hK, hL, d4 int32
	var d5, d6, hM, bA, a4, d7, J, hN, hO, an, d8, d9, ea, eb, hP, hQ int32
	var hR, ec, ed, t, ee, bB, ef, hS, hT, hU, bC, eg, hV, hW, hX, ax int32
	var hY, hZ, h0, h1, A, h2, h3, bD, eh, ay, ei, h4, h5, h6, ej, ek int32
	var o, a5, el, h7, h8, h9, em, ia, ib, ic, en, id, ie, ig, az, ih int32
	var ii, ij, ik, B, il, im, bE, eo, aA, ep, eq, in, io, ip, er, es int32
	var k, et, aB, eu, iq, ir, is, ev, ew, it, iu, iv, ex, ey, iw, ix int32
	var iy, bF, ez, iz, iA, iB, aC, iC, iD, iE, iF, C, iG, iH, bG, eA int32
	var aD, eB, iI, iJ, iK, eC, eD, p, a6, eE, iL, iM, iN, eF, iO, iP int32
	var iQ, eG, iR, iS, iT, aE, iU, iV, iW, iX, D, iY, iZ, bH, eH, aF int32
	var eI, eJ, i0, i1, i2, eK, eL, u, eM, bI, eN, i3, i4, i5, bJ, eO int32
	var i6, i7, i8, aG, i9, ja, jb, jc, E, jd, je, bK, eP, aH, eQ, jf int32
	var jg, jh, eR, eS, v, bL, eT, ji, jj, jk, eU, jl, jm, jn, aI, jo int32
	var jp, jq, jr, F, js, jt, bM, eV, aJ, eW, eX, ju, jv, jw, eY, eZ int32
	var w, e0, bN, e1, jx, jy, jz, bO, e2, jA, jB, jC, aK, jD, jE, jF int32
	var jG, K, jH, aL, e3, jI, jJ, jK, e4, e5, x, bP, e6, jL, jM, jN int32
	var e7, jO, jP, jQ, aM, jR, jS, jT, jU, L, jV, aN, e8, e9, jW, jX int32
	var jY, fa, fb, y, fc, bQ, fd, jZ, j0, j1, bR, fe, j2, j3, j4, aO int32
	var j5, j6, j7, j8, N, j9, aP, ff, ka, kb, kc, fg, fh, q, a7, fi int32
	var kd, ke, kf, fj, kg, kh, ki, fk, kj, kk, kl, aQ, km, kn, ko, kp int32
	var O, kq, aR, fl, fm, kr, ks, kt, fn, fo, ao, fp, fq, ku, kv, kw int32
	var fr, fs, bS, ft, g, h, fu, fv, G, H, b, c, d, fw, fx, ap int32
	var aq, fy, fz, f, kx, ky, kz, bT, bU, fA, fB, i, j, kA, fC, kB int32
	var kC, bV, fD, a8, kD, fE, fF, kE, kF, kG, kH, kI, kJ, fG, bW int32
	_, _, _, _, _, _, _, _, _, _, _ = fQ, h2, il, iG, iY, jd, js, jH, jV, j9, kq
	fH = m.G0
	e = fH - 256
	m.G0 = e
	fI = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[647])))
	if bX == 0 {
		goto aq
	}
	if bX != l0 {
		goto ar
	}
	bW = 0
u:
	m.G0 = e + 256
	return bW
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY + 1
as:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[647]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[648]))) = aS
	a9 = 0
	if aS != 0 {
		goto at
	}
	i = a9
	j = 1
c:
	kA = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[647])))
	if fC == 0 {
		goto au
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[648])))
	if i^1|base.B2i32(kC == 0) != 0 {
		a8 = fC
		goto av
	}
	bV = m.G1
	Fn9497(m, bV+59781, j, bV+4169)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[647])))
	if fD == 0 {
		goto g
	}
	a8 = fD
av:
	kD = m.G1
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[647]))) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto g
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
g:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[647])))
	if kJ != 0 {
		goto aw
	}
	fG = -1
ax:
	bW = fG
	goto u
ar:
	fJ = m.G1
	fK = m.G6
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+93370)
	a = m.M
	bW = -1
	goto u
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b0 + 1
ay:
	b1 = m.G1
	b2 = m.Env.PyImport_AddModuleRef(m, b1+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[649]))) = b2
	if b2 == 0 {
		i = a9
		j = 1
		goto c
	}
	b3 = m.G1
	b4 = m.Env.PyImport_AddModuleRef(m, b3+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[650]))) = b4
	if b4 == 0 {
		i = a9
		j = 1
		goto c
	}
	b5 = 0
	ba = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[647])))
	fN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[649])))
	fO = m.Env.PyObject_SetAttrString(m, fM, ba+76223, fN)
	a = m.M
	if !(b5 <= fO) {
		i = b5
		j = 1
		goto c
	}
	fP = m.G7
	bb = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bb&-65536 == 51314688 {
		goto az
	}
	b6 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bb)>>(uint(b6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bc + 59786
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bc + 49329
	b7 = e + 48
	fQ = m.Env.PyOS_snprintf(m, b7, int32(200), bc+66380, e+b6)
	a = m.M
	b8 = 1
	bd = 0
	fR = m.Env.PyErr_WarnEx(m, bd, b7, b8)
	a = m.M
	if fR < bd {
		i = bd
		j = b8
		goto c
	}
az:
	b9 = 0
	fS = m.G1
	ca = m.Env.PyTuple_New(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[651]))) = ca
	if ca == 0 {
		i = b9
		j = 1
		goto c
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, cc+95378, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[652]))) = cd
	if cd == 0 {
		i = cb
		j = 1
		goto c
	}
	ce = 0
	cf = m.G1
	cg = m.Env.PyUnicode_FromStringAndSize(m, cf+95378, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[653]))) = cg
	if cg == 0 {
		i = ce
		j = 1
		goto c
	}
	be = 0
	l = m.Env.PyBytes_FromStringAndSize(m, be, int32(1179))
	a = m.M
	if l == be {
		i = be
		j = 1
		goto c
	}
	ar = l + 16
	ch = 0
	ci = ch
	bf = ch
aA:
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+530096+bf))))
	V = ci
	aT = fU | 65280
	P = bf + 1
aB:
	if aT&1 == 0 {
		goto aC
	}
	fV = m.G1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV+530096+P))))
	*(*uint8)(unsafe.Add(a, uint32(ar+V))) = uint8(fW)
	cj = 1
	aV = V + cj
	aW = P + cj
aD:
	if 1179 <= uint32(aV) {
		goto aE
	}
	if aT&512 == 0 {
		ci = aV
		bf = aW
		goto aA
	}
	V = aV
	aT = int32(uint32(aT) >> 1)
	P = aW
	goto aB
aE:
	if aW != 936 {
		goto aF
	}
	bk = 0
	bl = bk
	aX = bk
	bm = bk
aG:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+529728+aX))))
	cn = f1 & 63
	co = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bl, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	if aY == co {
		aZ = aY
		goto v
	}
	if uint32(bm) < 12 {
		aZ = aY
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aZ = f2
v:
	if aZ != 0 {
		goto aH
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	i = 0
	j = 1
	goto c
aC:
	ck = P + 2
	fX = m.G1
	cl = fX + 530096 + P
	cm = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	bg = cm & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cl+1))))
	if cm <= -1 {
		goto aI
	}
	bh = ck
	aU = as
	bi = bg
x:
	bj = aU + 3
	if bj == 0 {
		goto aJ
	}
	base.MemoryCopy(m, ar+V, ar+(V-(bi+aU))+-3, bj)
aJ:
	aV = bj + V
	aW = bh
	goto aD
aI:
	if !(base.I32_extend8_s(as) < 0) {
		bh = ck
		aU = as & 31
		bi = as<<2&384 + bg
		goto x
	}
	fY = m.G1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+530096+P+2))))
	bh = P + 3
	aU = fZ
	bi = as<<7&16256 + bg
	goto x
aF:
	kx = m.G1
	ky = m.G6
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+64509)
	a = m.M
	bT = 0
	bU = 1
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		i = bT
		j = bU
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		i = bT
		j = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = bT
	j = bU
	goto c
aK:
	bn = cr
	a0 = -40
aL:
	ct = m.G1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ct+530048+a0+40))))
	cu = f4 & 127
	cv = m.Env.PyBytes_FromStringAndSize(m, ar+bn, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct+918628+a0+492))) = cv
	if cv != 0 {
		goto aM
	}
	bo = 0
	bp = 1
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		i = bo
		j = bp
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		i = bo
		j = bp
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = bo
	j = bp
	goto c
aH:
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f3+918628+aX+140))) = aZ
	cr = bl + cn
	cs = bm + 1
	if cs != 78 {
		bl = cr
		aX = aX + 4
		bm = cs
		goto aG
	}
	goto aK
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bq = 140
aO:
	br = 0
	bs = 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+918628+bq)))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		i = br
		j = bs
		goto c
	}
	cB = bq + 4
	if cB != 492 {
		bq = cB
		goto aO
	}
	f8 = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[654]))) = cC
	if cC == 0 {
		i = br
		j = bs
		goto c
	}
	f9 = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(127))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[655]))) = cD
	if cD == 0 {
		i = br
		j = bs
		goto c
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = ga
	cE = 1
	at = m.Env.PyTuple_Pack(m, cE, e)
	a = m.M
	if at == 0 {
		goto aP
	}
	cF = m.G1
	cG = Fn9484(m, 0, cF+777472, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[656]))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		cJ = cG
		goto aQ
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cI
	if cI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[656])))
	cJ = gc
aQ:
	if cJ != 0 {
		goto aS
	}
aP:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		f = cE
		goto b
	}
aS:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge != 0 {
		goto e
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[657])))
	if gg == 0 {
		goto aT
	}
	bt = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[647])))
	gi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[658])))
	gj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[659])))
	gk = m.Env.PyObject_SetAttr(m, gh, gi, gj)
	a = m.M
	if gk < 0 {
		goto e
	}
aT:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto e
	}
	gl = m.G1
	gm = m.Env.PyDict_GetItemString(m, bu, gl+59786)
	a = m.M
	if gm != 0 {
		goto aU
	}
	cK = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[647])))
	gp = m.Env.PyDict_SetItemString(m, bu, cK+59786, gn)
	a = m.M
	if gp < 0 {
		goto e
	}
aU:
	gq = Fn9485(m)
	a = m.M
	if gq < 0 {
		goto e
	}
	gr = Fn9486(m)
	a = m.M
	if gr < 0 {
		goto e
	}
	gs = Fn9487(m)
	a = m.M
	if gs < 0 {
		goto e
	}
	gt = Fn9488(m)
	a = m.M
	if gt < 0 {
		goto e
	}
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gu
	W = 1
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[661])))
	Q = Fn9489(m, gv, e+48, W)
	a = m.M
	if Q != 0 {
		goto aV
	}
	i = W
	j = 4
	goto c
aM:
	cy = a0 + 4
	if cy != 0 {
		bn = bn + cu
		a0 = cy
		goto aL
	}
	goto aN
b:
	i = 1
	j = f
	goto c
e:
	f = 1
	goto b
aV:
	cM = 4
	gw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[660])))
	X = Fn9490(m, Q, cN)
	a = m.M
	if X == 0 {
		G = Q
		H = cM
		goto f
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[648])))
	gz = m.Env.PyDict_SetItem(m, gy, cN, X)
	a = m.M
	if gz < 0 {
		b = Q
		c = cM
		d = X
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cS = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[663])))
	R = Fn9489(m, gB, e+48, 1)
	a = m.M
	if R != 0 {
		goto aW
	}
	f = 5
	goto b
h:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		i = W
		j = ap
		goto c
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		i = W
		j = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	i = W
	j = ap
	goto c
a:
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if d == 0 {
		i = W
		j = c
		goto c
	}
	ap = c
	aq = d
	goto h
f:
	b = G
	c = H
	d = 0
	goto a
aW:
	cT = 5
	gC = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[662])))
	Y = Fn9490(m, R, cU)
	a = m.M
	if Y == 0 {
		G = R
		H = cT
		goto f
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[648])))
	gF = m.Env.PyDict_SetItem(m, gE, cU, Y)
	a = m.M
	if gF < 0 {
		b = R
		c = cT
		d = Y
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cY
	if cY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	bv = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[666])))
	z = Fn9489(m, gI, e+48, 2)
	a = m.M
	if z == 0 {
		f = 6
		goto b
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[665])))
	a1 = 6
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[664])))
	Z = Fn9490(m, z, c1)
	a = m.M
	if Z == 0 {
		G = z
		H = a1
		goto f
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[648])))
	gL = m.Env.PyDict_SetItem(m, gK, c1, Z)
	a = m.M
	if gL < 0 {
		b = z
		c = a1
		d = Z
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	aa = Fn9490(m, z, c0)
	a = m.M
	if aa == 0 {
		G = z
		H = a1
		goto f
	}
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[648])))
	gO = m.Env.PyDict_SetItem(m, gN, c0, aa)
	a = m.M
	if gO < 0 {
		b = z
		c = a1
		d = aa
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	c8 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[668])))
	S = Fn9489(m, gQ, e+48, 1)
	a = m.M
	if S == 0 {
		f = 7
		goto b
	}
	c9 = 7
	gR = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[667])))
	ab = Fn9490(m, S, da)
	a = m.M
	if ab == 0 {
		G = S
		H = c9
		goto f
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[648])))
	gU = m.Env.PyDict_SetItem(m, gT, da, ab)
	a = m.M
	if gU < 0 {
		b = S
		c = c9
		d = ab
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	a2 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[672])))
	n = Fn9489(m, gY, e+48, 3)
	a = m.M
	if n == 0 {
		f = 9
		goto b
	}
	bw = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[671])))
	dg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[670])))
	ac = 9
	dh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[669])))
	ad = Fn9490(m, n, dh)
	a = m.M
	if ad == 0 {
		G = n
		H = ac
		goto f
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[648])))
	g1 = m.Env.PyDict_SetItem(m, g0, dh, ad)
	a = m.M
	if g1 < 0 {
		b = n
		c = ac
		d = ad
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto J
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ae = Fn9490(m, n, dg)
	a = m.M
	if ae == 0 {
		G = n
		H = ac
		goto f
	}
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[648])))
	g4 = m.Env.PyDict_SetItem(m, g3, dg, ae)
	a = m.M
	if g4 < 0 {
		b = n
		c = ac
		d = ae
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	af = Fn9490(m, n, df)
	a = m.M
	if af == 0 {
		G = n
		H = ac
		goto f
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[648])))
	g7 = m.Env.PyDict_SetItem(m, g6, df, af)
	a = m.M
	if g7 < 0 {
		b = n
		c = ac
		d = af
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dq = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[674])))
	T = Fn9489(m, g9, e+48, 1)
	a = m.M
	if T == 0 {
		f = 10
		goto b
	}
	dr = 10
	ha = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[673])))
	ag = Fn9490(m, T, ds)
	a = m.M
	if ag == 0 {
		G = T
		H = dr
		goto f
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[648])))
	hd = m.Env.PyDict_SetItem(m, hc, ds, ag)
	a = m.M
	if hd < 0 {
		b = T
		c = dr
		d = ag
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	dv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	dx = 12
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[669])))
	au = Fn9491(m, hf)
	a = m.M
	if au == 0 {
		f = dx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hh
	ah = Fn9492(m, au, e+52, -2147483647)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto P
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	if ah == 0 {
		f = dx
		goto b
	}
	dA = 0
	dB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[648])))
	hj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[676])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, ah)
	a = m.M
	if !(dA <= hk) {
		b = ah
		c = 12
		d = dA
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dC {
		goto Q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dD
	if dD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[662])))
	ai = Fn9491(m, hm)
	a = m.M
	if ai == 0 {
		goto R
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[658])))
	av = Fn9491(m, ho)
	a = m.M
	if av != 0 {
		goto aX
	}
	ap = 13
	aq = ai
	goto h
R:
	f = 13
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aj = Fn9492(m, ai, e+52, -2147483647)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto S
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
T:
	if aj == 0 {
		goto R
	}
	bx = 0
	dI = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[648])))
	hq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[677])))
	hr = m.Env.PyDict_SetItem(m, hp, hq, aj)
	a = m.M
	if !(bx <= hr) {
		b = aj
		c = 13
		d = bx
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[665])))
	ak = Fn9491(m, ht)
	a = m.M
	if ak == 0 {
		f = 16
		goto b
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[678])))
	U = m.Env.PyNumber_Add(m, hv, ak)
	a = m.M
	if U == 0 {
		b = ak
		c = 16
		d = bx
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[664])))
	al = Fn9491(m, hx)
	a = m.M
	if al == 0 {
		ap = 16
		aq = U
		goto h
	}
	dN = 16
	r = Fn9493(m, U, al)
	a = m.M
	if r == 0 {
		b = al
		c = dN
		d = U
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto X
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	hy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hz = m.G48
	if hy != hz {
		goto aY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	if dS <= 1073741823 {
		goto aZ
	}
	I = r
i:
	dW = 0
	dX = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[648])))
	hB = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[679])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, I)
	a = m.M
	if hC < dW {
		b = I
		c = dN
		d = dW
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dY {
		goto Y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dZ
	if dZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[680])))
	am = Fn9494(m, hE)
	a = m.M
	if am == 0 {
		goto Z
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[681])))
	hH = m.G62
	aw = Fn9495(m, hH, hG)
	a = m.M
	if aw != 0 {
		goto a0
	}
	ap = 18
	aq = am
	goto h
Z:
	f = 18
	goto b
d:
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fu {
		f = g
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fv
	if fv != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = g
	goto b
a1:
	bS = 16
	if 1073741823 < by {
		f = bS
		goto b
	}
	ft = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ft
	if ft != 0 {
		f = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = bS
	goto b
aa:
	if 1073741823 < bz {
		I = a3
		goto i
	}
	dV = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		I = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = a3
	goto i
aY:
	dU = m.Env.PyFrozenSet_New(m, r)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if dU == 0 {
		goto a1
	}
	a3 = dU
	bz = by
	goto aa
aZ:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	a3 = r
	bz = dT
	goto aa
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = am
	s = Fn9492(m, hJ, e+52, -2147483646)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	if s == 0 {
		goto Z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hL = m.G48
	if hK != hL {
		goto a2
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d4 <= 1073741823 {
		goto a3
	}
	J = s
j:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[683])))
	an = m.Env.PyNumber_Subtract(m, J, hO)
	a = m.M
	if an != 0 {
		goto a4
	}
	g = 18
	h = J
	goto d
ad:
	if 1073741823 < bA {
		J = a4
		goto j
	}
	d7 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		J = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	J = a4
	goto j
a2:
	d6 = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	if d6 != 0 {
		goto a5
	}
	b = s
	c = 18
	d = 0
	goto a
a3:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	bA = d5
	a4 = s
	goto ad
a5:
	hM = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = hM
	a4 = d6
	goto ad
a4:
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	ea = 0
	eb = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[648])))
	hQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[684])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, an)
	a = m.M
	if !(ea <= hR) {
		b = an
		c = 18
		d = ea
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ec {
		goto af
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ed
	if ed != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		f = 21
		goto b
	}
	ee = 0
	bB = 21
	ef = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[685])))
	hT = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[686])))
	hU = m.Env.PyDict_SetItem(m, t, hS, hT)
	a = m.M
	if hU < ee {
		b = t
		c = bB
		d = ee
		goto a
	}
	bC = 0
	eg = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[687])))
	hW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[688])))
	hX = m.Env.PyDict_SetItem(m, t, hV, hW)
	a = m.M
	if hX < bC {
		b = t
		c = bB
		d = bC
		goto a
	}
	ax = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[689])))
	hZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[690])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[648])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[691])))
	A = Fn9496(m, ax+777312, hY, hZ, h0, h1)
	a = m.M
	if A == 0 {
		b = t
		c = bB
		d = bC
		goto a
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	h3 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bD
	eh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eh + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = t
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	if ay == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ei = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[648])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[689])))
	h6 = m.Env.PyDict_SetItem(m, h4, h5, A)
	a = m.M
	if !(0 <= h6) {
		g = 21
		h = A
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		f = 35
		goto b
	}
	a5 = 35
	el = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[693])))
	h8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[694])))
	h9 = m.Env.PyDict_SetItem(m, o, h7, h8)
	a = m.M
	if h9 < 0 {
		g = a5
		h = o
		goto d
	}
	em = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[685])))
	ib = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[686])))
	ic = m.Env.PyDict_SetItem(m, o, ia, ib)
	a = m.M
	if ic < 0 {
		g = a5
		h = o
		goto d
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[687])))
	ie = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[695])))
	ig = m.Env.PyDict_SetItem(m, o, id, ie)
	a = m.M
	if ig < 0 {
		g = a5
		h = o
		goto d
	}
	az = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[696])))
	ii = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[690])))
	ij = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[648])))
	ik = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[697])))
	B = Fn9496(m, az+777328, ih, ii, ij, ik)
	a = m.M
	if B == 0 {
		g = a5
		h = o
		goto d
	}
	il = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	im = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bE
	eo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eo + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = o
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	if aA == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	ep = 0
	eq = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[648])))
	io = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[696])))
	ip = m.Env.PyDict_SetItem(m, in, io, B)
	a = m.M
	if !(ep <= ip) {
		b = B
		c = 35
		d = ep
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		f = 50
		goto b
	}
	et = 0
	aB = 50
	eu = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[693])))
	ir = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[694])))
	is = m.Env.PyDict_SetItem(m, k, iq, ir)
	a = m.M
	if is < et {
		b = k
		c = aB
		d = et
		goto a
	}
	ev = 0
	ew = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[698])))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[699])))
	iv = m.Env.PyDict_SetItem(m, k, it, iu)
	a = m.M
	if iv < ev {
		b = k
		c = aB
		d = ev
		goto a
	}
	ex = 0
	ey = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[685])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[686])))
	iy = m.Env.PyDict_SetItem(m, k, iw, ix)
	a = m.M
	if iy < ex {
		b = k
		c = aB
		d = ex
		goto a
	}
	bF = 0
	ez = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[687])))
	iA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[673])))
	iB = m.Env.PyDict_SetItem(m, k, iz, iA)
	a = m.M
	if iB < bF {
		b = k
		c = aB
		d = bF
		goto a
	}
	aC = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[700])))
	iD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[690])))
	iE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[648])))
	iF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[701])))
	C = Fn9496(m, aC+777344, iC, iD, iE, iF)
	a = m.M
	if C == 0 {
		b = k
		c = aB
		d = bF
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	iH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eA + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	if aD == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	eB = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[648])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[700])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, C)
	a = m.M
	if !(0 <= iK) {
		g = 50
		h = C
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		f = 66
		goto b
	}
	a6 = 66
	eE = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[693])))
	iM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[694])))
	iN = m.Env.PyDict_SetItem(m, p, iL, iM)
	a = m.M
	if iN < 0 {
		g = a6
		h = p
		goto d
	}
	eF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[685])))
	iP = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[686])))
	iQ = m.Env.PyDict_SetItem(m, p, iO, iP)
	a = m.M
	if iQ < 0 {
		g = a6
		h = p
		goto d
	}
	eG = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[687])))
	iS = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[673])))
	iT = m.Env.PyDict_SetItem(m, p, iR, iS)
	a = m.M
	if iT < 0 {
		g = a6
		h = p
		goto d
	}
	aE = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[702])))
	iV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[690])))
	iW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[648])))
	iX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[703])))
	D = Fn9496(m, aE+777360, iU, iV, iW, iX)
	a = m.M
	if D == 0 {
		g = a6
		h = p
		goto d
	}
	iY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	iZ = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bH
	eH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eH + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	if aF == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	eI = 0
	eJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[648])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[702])))
	i2 = m.Env.PyDict_SetItem(m, i0, i1, D)
	a = m.M
	if !(eI <= i2) {
		b = D
		c = 66
		d = eI
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		f = 82
		goto b
	}
	eM = 0
	bI = 82
	eN = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[685])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[686])))
	i5 = m.Env.PyDict_SetItem(m, u, i3, i4)
	a = m.M
	if i5 < eM {
		b = u
		c = bI
		d = eM
		goto a
	}
	bJ = 0
	eO = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[687])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[673])))
	i8 = m.Env.PyDict_SetItem(m, u, i6, i7)
	a = m.M
	if i8 < bJ {
		b = u
		c = bI
		d = bJ
		goto a
	}
	aG = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[704])))
	ja = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[690])))
	jb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[648])))
	jc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[705])))
	E = Fn9496(m, aG+777376, i9, ja, jb, jc)
	a = m.M
	if E == 0 {
		b = u
		c = bI
		d = bJ
		goto a
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	je = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bK
	eP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eP + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	if aH == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	eQ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[648])))
	jg = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[704])))
	jh = m.Env.PyDict_SetItem(m, jf, jg, E)
	a = m.M
	if !(0 <= jh) {
		g = 82
		h = E
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto ak
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = 94
		goto b
	}
	bL = 94
	eT = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[685])))
	jj = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[686])))
	jk = m.Env.PyDict_SetItem(m, v, ji, jj)
	a = m.M
	if jk < 0 {
		g = bL
		h = v
		goto d
	}
	eU = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[687])))
	jm = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[706])))
	jn = m.Env.PyDict_SetItem(m, v, jl, jm)
	a = m.M
	if jn < 0 {
		g = bL
		h = v
		goto d
	}
	aI = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[707])))
	jp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[690])))
	jq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[648])))
	jr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[708])))
	F = Fn9496(m, aI+777392, jo, jp, jq, jr)
	a = m.M
	if F == 0 {
		g = bL
		h = v
		goto d
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jt = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bM
	eV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eV + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = v
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	if aJ == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	eW = 0
	eX = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[648])))
	jv = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[707])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, F)
	a = m.M
	if !(eW <= jw) {
		b = F
		c = 94
		d = eW
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		f = 101
		goto b
	}
	e0 = 0
	bN = 101
	e1 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[693])))
	jy = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[694])))
	jz = m.Env.PyDict_SetItem(m, w, jx, jy)
	a = m.M
	if jz < e0 {
		b = w
		c = bN
		d = e0
		goto a
	}
	bO = 0
	e2 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[687])))
	jB = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[709])))
	jC = m.Env.PyDict_SetItem(m, w, jA, jB)
	a = m.M
	if jC < bO {
		b = w
		c = bN
		d = bO
		goto a
	}
	aK = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[710])))
	jE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[690])))
	jF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[648])))
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[711])))
	K = Fn9496(m, aK+777408, jD, jE, jF, jG)
	a = m.M
	if K == 0 {
		b = w
		c = bN
		d = bO
		goto a
	}
	jH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = w
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	if aL == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	e3 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[648])))
	jJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[710])))
	jK = m.Env.PyDict_SetItem(m, jI, jJ, K)
	a = m.M
	if !(0 <= jK) {
		g = 101
		h = K
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		f = 105
		goto b
	}
	bP = 105
	e6 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[712])))
	jM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[694])))
	jN = m.Env.PyDict_SetItem(m, x, jL, jM)
	a = m.M
	if jN < 0 {
		g = bP
		h = x
		goto d
	}
	e7 = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[687])))
	jP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[709])))
	jQ = m.Env.PyDict_SetItem(m, x, jO, jP)
	a = m.M
	if jQ < 0 {
		g = bP
		h = x
		goto d
	}
	aM = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[713])))
	jS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[690])))
	jT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[648])))
	jU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[714])))
	L = Fn9496(m, aM+777424, jR, jS, jT, jU)
	a = m.M
	if L == 0 {
		g = bP
		h = x
		goto d
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = x
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	e8 = 0
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[648])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[713])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, L)
	a = m.M
	if !(e8 <= jY) {
		b = L
		c = 105
		d = e8
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fa {
		goto an
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fb
	if fb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		f = 110
		goto b
	}
	fc = 0
	bQ = 110
	fd = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[698])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[699])))
	j1 = m.Env.PyDict_SetItem(m, y, jZ, j0)
	a = m.M
	if j1 < fc {
		b = y
		c = bQ
		d = fc
		goto a
	}
	bR = 0
	fe = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[687])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[709])))
	j4 = m.Env.PyDict_SetItem(m, y, j2, j3)
	a = m.M
	if j4 < bR {
		b = y
		c = bQ
		d = bR
		goto a
	}
	aO = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[715])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[690])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[648])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[716])))
	N = Fn9496(m, aO+777440, j5, j6, j7, j8)
	a = m.M
	if N == 0 {
		b = y
		c = bQ
		d = bR
		goto a
	}
	j9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = y
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	ff = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[648])))
	kb = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[715])))
	kc = m.Env.PyDict_SetItem(m, ka, kb, N)
	a = m.M
	if !(0 <= kc) {
		g = 110
		h = N
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto ao
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		f = 116
		goto b
	}
	a7 = 116
	fi = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[717])))
	ke = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[694])))
	kf = m.Env.PyDict_SetItem(m, q, kd, ke)
	a = m.M
	if kf < 0 {
		g = a7
		h = q
		goto d
	}
	fj = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[698])))
	kh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[694])))
	ki = m.Env.PyDict_SetItem(m, q, kg, kh)
	a = m.M
	if ki < 0 {
		g = a7
		h = q
		goto d
	}
	fk = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[687])))
	kk = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[709])))
	kl = m.Env.PyDict_SetItem(m, q, kj, kk)
	a = m.M
	if kl < 0 {
		g = a7
		h = q
		goto d
	}
	aQ = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[718])))
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[690])))
	ko = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[648])))
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[719])))
	O = Fn9496(m, aQ+777456, km, kn, ko, kp)
	a = m.M
	if O == 0 {
		g = a7
		h = q
		goto d
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = q
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	fl = 0
	fm = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[648])))
	ks = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[718])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, O)
	a = m.M
	if !(fl <= kt) {
		b = O
		c = 116
		d = fl
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		goto e
	}
	fp = 0
	fq = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[648])))
	kv = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[720])))
	kw = m.Env.PyDict_SetItem(m, ku, kv, ao)
	a = m.M
	if !(fp <= kw) {
		b = ao
		c = 1
		d = fp
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fr {
		goto g
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fs
	if fs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto g
au:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE != 0 {
		goto g
	}
	kF = m.G1
	kG = m.G3
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	m.Env.PyErr_SetString(m, kH, kF+59781)
	a = m.M
	goto g
aw:
	fG = 0
	goto ax
}
