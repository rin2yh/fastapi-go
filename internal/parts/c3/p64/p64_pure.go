//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p63"
	"unsafe"
)

func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 21920
	gz = m.G12
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aY+104287, b+48)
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
	Fn1222(m, gu+52835, 1105, gu+1806)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx + 21920
	iy = m.G12
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, bx+104287, b+80)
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
	gN = m.G28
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
	gP = m.G21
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
	W = Fn1211(m, G, a0, a1, cS)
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
	gQ = m.G22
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
	hb = m.G27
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
	hd = m.G21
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
	j = Fn1211(m, J, a9, a8, dK)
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
	z = Fn1209(m, hg)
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
	ho = m.G21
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
	ab = Fn1211(m, K, bb, ba, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	Fn1174(m, az)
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
	Fn1263(m, ab, b3, b3)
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
	Fn1222(m, f9+52835, bq, f9+1806)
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
	gD = Fn1434(m, l3, cy, b+104, b+120, l2, aX, gC+52982)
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
	gy = Fn1434(m, l3, cy, b+104, b+120, l2, aX, gx+52982)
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
	g3 = m.G16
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
	gS = Fn1502(m, H, x)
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
	gY = m.G18
	bQ = base.B2i32(x == gY)
	goto ag
af:
	bS = Fn1225(m, bR)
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
	ht = m.G31
	if d8 == ht {
		goto by
	}
	hu = m.G32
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
	Fn1174(m, bh)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	ij = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn1174(m, ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	ik = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn1174(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	il = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1174(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	im = m.G34
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = Fn1504(m, bd, in)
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
	Fn1503(m, bd, ag, ae, af)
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
	hE = Fn1232(m)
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
	es = 21920
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = er + es
	hF = m.G22
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, er+45284, b+32)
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
	hx = m.G22
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+104371, b)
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
	eg = 21920
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef + eg
	hA = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, ef+45284, b+16)
	a = m.M
	C = b5
	goto b
bY:
	eg = 104833
	goto bZ
bS:
	et = 0
	hI = m.T0[b9].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hJ = Fn1496(m, hI)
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
	es = 104833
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
	hW = m.G16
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
	ch = Fn1225(m, cg)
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
		h3 = Fn1226(m, q, A)
		a = m.M
		r = h3
		goto at
	}
b5:
	h4 = Fn1227(m, q, A)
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
	h6 = m.G29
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
	n = Fn1578(m, ah, r)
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
	be = Fn1576(m, f)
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
	h8 = m.G29
	if h7 == h8 {
		ah = be
		goto aw
	}
	fa = 0
	h9 = Fn1577(m, b+128)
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
	ic = m.G28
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
	ig = m.G21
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
	cp = Fn1211(m, N, bg, bf, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	Fn1174(m, aK)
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
	Fn1222(m, cr+52835, 1121, cr+1806)
	a = m.M
	Fn1447(m, bd, b+132, b+136, b+140)
	a = m.M
	bi = 1123
	ip = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[5])))
	B = Fn1209(m, ip)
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
	iv = m.G21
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
	Fn1174(m, bj)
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
	Fn1263(m, aM, cu, cu)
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
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, g3, d, g4, bG, bH, cq, g5, g6, S, bb, g7, g8, g9, bc, cr int32
	var E, cs, e, ct, bd, ha, hb, hc, cu, cv, hd, be, cw, he, ay, cx int32
	var hf, hg, bf, bg, cy, hh, hi, cz, cA, cB, bh, hj, cC, cD, B, bi int32
	var bI, bJ, b, f, k, g, l, h, q, T, p, i, y, j, F, x int32
	var hk, hl, cE, hm, bK, cF, bL, cG, bM, cH, bN, cI, cJ, hn, ho, hp int32
	var cK, cL, cM, cN, cO, bO, hq, bP, cP, cQ, az, hr, H, cR, cS, cT int32
	var bj, cU, hs, ht, U, hu, hv, hw, hx, hy, cV, cW, cX, r, cY, aA int32
	var bQ, cZ, c0, hz, aB, V, bR, C, I, aC, J, K, c1, hA, n, c2 int32
	var c3, c4, c5, c6, hB, hC, s, c7, c8, bk, an, c9, hD, hE, da, db int32
	var bl, dc, hF, bS, bm, dd, hG, de, bT, df, dg, aD, hH, hI, hJ, hK int32
	var bU, dh, di, hL, hM, hN, bn, dj, bo, dk, bV, dl, dm, dn, do, bW int32
	var aE, aF, aG, dp, dq, D, bp, dr, ds, hO, hP, bq, ao, dt, hQ, ap int32
	var hR, aH, du, hS, hT, dv, dw, dx, dy, dz, dA, v, t, u, dB, dC int32
	var dD, dE, dF, dG, hU, hV, hW, hX, dH, dI, dJ, dK, dL, hY, hZ, G int32
	var dM, dN, bX, dO, dP, h0, h1, aq, dQ, bY, dR, dS, dT, h2, h3, ar int32
	var dU, dV, dW, dX, h4, h5, as, dY, dZ, d0, d1, br, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, z, ea, eb, ec, ed, h6, h7, L, ee, ef, eg, eh int32
	var bs, ei, h8, h9, ej, ek, el, ia, ib, bZ, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, b0, b1, b2, eC, eD, ic int32
	var id, ie, ig, ih, eE, b3, b4, b5, b6, b7, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var b8, b9, aI, c, A, eR, eS, eT, eU, eV, eW, ii, ij, at, ca, eX int32
	var eY, eZ, ik, il, im, in, io, ip, iq, ir, e0, e1, is, au, av, w int32
	var e2, e3, e4, cb, e5, it, e6, iu, iv, iw, ix, aJ, cc, e7, e8, iy int32
	var e9, iz, iA, iB, iC, iD, fa, iE, fb, iF, aK, fc, iG, fd, iH, fe int32
	var iI, iJ, iK, iL, aL, cd, ff, fg, iM, fh, iN, iO, iP, iQ, iR, fi int32
	var iS, fj, iT, aM, fk, iU, fl, iV, iW, iX, iY, fm, iZ, i0, i1, fn int32
	var i2, aN, ce, fo, fp, i3, fq, i4, i5, i6, i7, i8, fr, i9, fs, ja int32
	var aO, ft, fu, jb, fv, cf, fw, cg, jc, ch, aP, jd, aQ, je, N, fx int32
	var fy, fz, bD, fA, jf, jg, jh, ji, jj, jk, jl, Q, fB, fC, fD, jm int32
	var jn, aw, ci, fE, fF, fG, jo, jp, jq, jr, js, jt, ju, jv, fH, fI int32
	var jw, ax, W, X, aR, fJ, fK, fL, fM, fN, fO, fP, fQ, bE, aS, cj int32
	var fR, fS, fT, ck, cl, cm, cn, co, fU, o, Y, Z, O, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, fV, fW, aT, fX, fY, aU int32
	var fZ, f0, f1, f2, f3, aV, aW, f4, f5, f6, aX, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, P, R, bF, gW, gX, gY, a9, ba int32
	var jx, jy, jz, gZ, g0, jA, jB, g1, g2 int64
	var jC, jD float64
	_, _, _, _, _, _, _ = g9, hc, hy, hK, hN, ih, jk
	cp = 0
	g3 = m.G0
	d = g3 - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cp
	g4 = m.G1
	jx = *(*int64)(unsafe.Add(a, uint32(g4)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = jx
	if l3 == cp {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto d
	}
	if bG == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(d+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bd + 42051
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bd + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bd + 104833
	ha = m.G12
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bd+104287, d+80)
	a = m.M
d:
	gY = m.G1
	Fn3081(m, gY+42024, 199, gY+843)
	a = m.M
	a9 = d
	ba = 0
i:
	m.G0 = a9 + 144
	return ba
e:
	bF = *(*int32)(unsafe.Add(a, uint32(P)+132))
	if bF == 0 {
		a9 = P
		ba = R
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gW {
		a9 = P
		ba = R
		goto i
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gX
	if gX != 0 {
		a9 = P
		ba = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a9 = P
	ba = R
	goto i
aP:
	hd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[14])))
	cw = *(*int32)(unsafe.Add(a, uint32(be)))
	if cw <= 1073741823 {
		goto aQ
	}
	bf = be
	bg = be
U:
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hh = m.G32
	if cy == hh {
		goto aR
	}
	hi = m.G31
	if cy != hi {
		goto aS
	}
aR:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		B = E
		bi = cz
		bI = cz
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cA + 1
	cB = 0
	B = E
	bi = cB
	bI = cB
V:
	bJ = 0
	f = bf
	g = bJ
	h = bJ
	T = bg
	i = bI
	j = 1
	x = bJ
	b = f
	k = g
	l = h
	q = T
	p = i
	y = j
	F = x
a:
	if bi != 0 {
		goto aT
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hl = m.G32
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if hk != hl {
		goto aU
	}
	if cE <= p {
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(hm+p<<2)))
	cF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if cF < 1073741824 {
		bM = bK
		cH = cF
		goto W
	}
	bN = bK
X:
	c = bN
	A = p + 1
aV:
	if k == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eT + 1
aW:
	if l == 0 {
		goto t
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eV
	if eV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ii = m.G28
	ij = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[15])))
	if eW != ii {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ca&1 == 0 {
		goto aY
	}
	eX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eX {
		w = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eX + 1
	w = at
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	e4 = 1
	if y&e4 == 0 {
		f = w
		g = c
		h = b
		i = A
		j = e4
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	if F == 0 {
		goto u
	}
	cb = 1
	e5 = 0
	it = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[16])))
	if c == e6 {
		f = w
		g = c
		h = b
		i = A
		j = e5
		x = cb
		b = f
		k = g
		l = h
		p = i
		y = j
		F = x
		goto a
	}
	iu = m.G5
	if c == iu {
		goto aZ
	}
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iw = m.G27
	if iv != iw {
		goto a0
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ix != 1 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = aJ & 32
	e7 = int32(uint32(aJ)>>2) & 7
	if e7 == 1 {
		goto a1
	}
	if e7 != 2 {
		goto a2
	}
	if cc == 0 {
		goto a3
	}
	if aJ&64 != 0 {
		goto a4
	}
	e8 = 28
a5:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(c+e8))))
	aK = iy
k:
	if aK == 92 {
		f = w
		g = c
		h = b
		i = A
		j = e5
		x = cb
		b = f
		k = g
		l = h
		p = i
		y = j
		F = x
		goto a
	}
u:
	iH = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[17])))
	if c == fe {
		goto l
	}
	iI = m.G5
	if c == iI {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iK = m.G27
	if iJ != iK {
		goto a6
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iL != 1 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = aL & 32
	ff = int32(uint32(aL)>>2) & 7
	if ff == 1 {
		goto a7
	}
	if ff != 2 {
		goto a8
	}
	if cd == 0 {
		goto a9
	}
	if aL&64 != 0 {
		goto ba
	}
	fg = 28
bb:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(c+fg))))
	aM = iM
n:
	if aM == 34 {
		goto l
	}
m:
	iY = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[18])))
	if c == fm {
		cf = 1
		goto aa
	}
	iZ = m.G5
	if c == iZ {
		f = w
		g = c
		h = b
		i = A
		j = 1
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G27
	if i0 != i1 {
		goto bc
	}
	fn = 1
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i2 != fn {
		f = w
		g = c
		h = b
		i = A
		j = fn
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = aN & 32
	fo = int32(uint32(aN)>>2) & 7
	if fo == 1 {
		goto bd
	}
	if fo != 2 {
		goto be
	}
	if ce == 0 {
		goto bf
	}
	if aN&64 != 0 {
		goto bg
	}
	fp = 28
bh:
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+fp))))
	aO = i3
o:
	ft = 1
	if aO != 59 {
		f = w
		g = c
		h = b
		i = A
		j = ft
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	cf = ft
aa:
	if F != 0 {
		f = w
		g = c
		h = b
		i = A
		j = 1
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	if cf == 0 {
		f = w
		g = c
		h = b
		i = A
		j = 1
		b = f
		k = g
		l = h
		p = i
		y = j
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fw)+56))
	if cg == 0 {
		goto ab
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if jc == 0 {
		goto ab
	}
	ch = 212
	aP = 0
	jd = m.G5
	aQ = m.Env.PySlice_New(m, q, b, jd)
	a = m.M
	if aQ == aP {
		W = aP
		X = ch
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	N = m.T0[je].(func(*base.Module, int32, int32) int32)(m, E, aQ)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		goto ac
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fy
	if fy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ac:
	if N == 0 {
		W = aP
		X = ch
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fz <= bD {
		goto ad
	}
	if bD <= fz>>1 {
		goto ad
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fA + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD + 1
	jf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jf+bD<<2))) = N
bj:
	fB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fB {
		goto ae
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fC
	if fC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jm = m.G28
	jn = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[15])))
	if fD != jm {
		goto bk
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ci&1 == 0 {
		goto bl
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fE {
		aS = aw
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fE + 1
	aS = aw
af:
	cj = 0
	fR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fR {
		f = w
		g = c
		h = b
		T = aS
		i = A
		j = 1
		x = cj
		b = f
		k = g
		l = h
		q = T
		p = i
		y = j
		F = x
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fS
	if fS != 0 {
		f = w
		g = c
		h = b
		T = aS
		i = A
		j = 1
		x = cj
		b = f
		k = g
		l = h
		q = T
		p = i
		y = j
		F = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = w
	g = c
	h = b
	T = aS
	i = A
	j = 1
	x = cj
	b = f
	k = g
	l = h
	q = T
	p = i
	y = j
	F = x
	goto a
bm:
	if S == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
v:
	cs = 0
	e = m.Env.PyList_New(m, cs)
	a = m.M
	if e != 0 {
		goto aP
	}
	ct = m.G1
	Fn3081(m, ct+42024, 201, ct+843)
	a = m.M
	P = d
	R = cs
	goto e
S:
	if l2 != 1 {
		goto aO
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cr + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bc
	E = bc
	goto v
T:
	g5 = m.G1
	g6 = Fn3189(m, l3, l1+l2<<2, d+136, d+132, l2, bG, g5+42051)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if g6 < 0 {
		goto bm
	}
	if l2 != 0 {
		E = S
		goto v
	}
	if S != 0 {
		E = S
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bb + 42051
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = bb + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bb + 104833
	g7 = m.G12
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, bb+104287, d+112)
	a = m.M
	goto d
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cq {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cq + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = bH
	goto T
aQ:
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
	he = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[14])))
	cx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if !(cx <= 1073741823) {
		bf = ay
		bg = ay
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cx + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[14])))
	bf = hg
	bg = ay
	goto U
ag:
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto ah
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if a6 == 0 {
		goto w
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gE {
		goto w
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gF
	if gF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gG {
		goto x
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gH
	if gH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	if a1 == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
y:
	if aY == 0 {
		goto z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gK {
		goto z
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gL
	if gL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
z:
	if a5 == 0 {
		goto A
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gM {
		goto A
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gN
	if gN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	if a7 == 0 {
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto B
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	if a4 == 0 {
		goto C
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gQ {
		goto C
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gR
	if gR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
C:
	if a8 == 0 {
		goto D
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		goto D
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gT
	if gT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
D:
	if aZ == 0 {
		P = a0
		R = a3
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gU {
		P = a0
		R = a3
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gV
	if gV != 0 {
		P = a0
		R = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	P = a0
	R = a3
	goto e
ai:
	aY = gt
	aZ = gu
	a0 = d
	a1 = gv
	a2 = gw
	a3 = 0
	a4 = gx
	a5 = gy
	a6 = gz
	a7 = gA
	a8 = gB
	goto ag
aj:
	gs = m.G1
	Fn3081(m, gs+42024, gr, gs+843)
	a = m.M
	gt = gh
	gu = gi
	gv = gj
	gw = gk
	gx = gl
	gy = gm
	gz = gn
	gA = gp
	gB = gq
	goto ai
ak:
	if aT == 0 {
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f7 {
		goto E
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = f8
	if f8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	if aX == 0 {
		goto F
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f9 {
		goto F
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ga
	if ga != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
F:
	if aV == 0 {
		goto G
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gb {
		goto G
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc
	if gc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	if aW == 0 {
		goto H
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gd {
		goto H
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge
	if ge != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	if aU == 0 {
		goto I
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto I
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	gh = f0
	gi = fY
	gj = fX
	gk = fZ
	gl = f6
	gm = f4
	gn = f1
	gp = f5
	gq = f2
	gr = f3
	goto aj
c:
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto al
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	aT = Y
	fX = Z
	fY = al
	aU = am
	fZ = aa
	f0 = ac
	f1 = ag
	f2 = ah
	f3 = ak
	aV = ad
	aW = aj
	f4 = af
	f5 = ae
	f6 = ab
	aX = ai
	goto ak
am:
	fU = 204
	o = 0
	if cm == o {
		aT = ck
		fX = cl
		fY = o
		aU = o
		fZ = cn
		f0 = o
		f1 = co
		f2 = o
		f3 = fU
		aV = o
		aW = o
		f4 = o
		f5 = o
		f6 = o
		aX = o
		goto ak
	}
	Y = ck
	Z = cl
	O = cm
	aa = cn
	ab = o
	ac = o
	ad = o
	ae = o
	af = o
	ag = co
	ah = o
	ai = o
	aj = o
	ak = fU
	al = o
	am = o
	goto c
aS:
	bh = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if bh != 0 {
		goto bp
	}
	cD = 0
bq:
	ck = cD
	cl = 0
	cm = bf
	cn = 0
	co = bg
	goto am
bp:
	hj = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hj)+112))
	if cC != 0 {
		B = bh
		bi = cC
		bI = -1
		goto V
	}
	cD = bh
	goto bq
j:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		goto ao
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	if cN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	cO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(cO)+56))
	if bO == 0 {
		goto ap
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if hq == 0 {
		goto ap
	}
	bP = 0
	cP = 214
	cQ = m.G5
	az = m.Env.PySlice_New(m, q, cQ, cQ)
	a = m.M
	if az == bP {
		b8 = bP
		b9 = cP
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	H = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, E, az)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	if H == 0 {
		b8 = bP
		b9 = cP
		goto J
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cT <= bj {
		goto ar
	}
	if bj <= cT>>1 {
		goto ar
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cU + 1
br:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj + 1
	hs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(hs+bj<<2))) = H
bs:
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto as
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	cX = 0
	r = m.Env.PyList_New(m, cX)
	a = m.M
	if r != 0 {
		goto bt
	}
	cY = m.G1
	Fn3081(m, cY+42024, 216, cY+843)
	a = m.M
	aA = 0
	gt = cX
	gu = aA
	gv = k
	gw = l
	gx = aA
	gy = aA
	gz = q
	gA = aA
	gB = aA
	goto ai
aT:
	cI = m.T0[bi].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cI != 0 {
		c = cI
		A = p
		goto aV
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto j
	}
	hn = m.G23
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = Fn3107(m, cJ, ho)
	a = m.M
	if hp != 0 {
		goto bu
	}
	ck = B
	cl = k
	cm = b
	cn = l
	co = q
	goto am
W:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cH + 1
	bN = bM
	goto X
aU:
	if cE <= p {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B+16+p<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cG {
		bN = bL
		goto X
	}
	bM = bL
	cH = cG
	goto W
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
J:
	aI = 0
	gh = aI
	gi = b8
	gj = k
	gk = l
	gl = aI
	gm = aI
	gn = q
	gp = aI
	gq = aI
	gr = b9
	goto aj
at:
	eQ = 0
	Y = eF
	Z = k
	O = eG
	aa = l
	ab = eH
	ac = eI
	ad = eQ
	ae = eJ
	af = eK
	ag = q
	ah = eL
	ai = eQ
	aj = eM
	ak = eN
	al = eO
	am = eP
	goto c
p:
	eF = bt
	eG = bu
	eH = bv
	eI = bw
	eJ = bx
	eK = by
	eL = bz
	eM = 0
	eN = bA
	eO = bB
	eP = bC
	goto at
K:
	bt = 0
	bu = e
	bv = b3
	bw = r
	bx = b4
	by = n
	bz = b5
	bA = b6
	bB = b7
	bC = an
	goto p
L:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	ic = Fn3204(m)
	a = m.M
	if ic != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b2
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = b0
	id = m.G1
	ie = m.G22
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, id+45284, d+64)
	a = m.M
bv:
	eE = 0
	Y = 0
	Z = k
	O = e
	aa = l
	ab = I
	ac = r
	ad = b1
	ae = J
	af = n
	ag = q
	ah = K
	ai = ao
	aj = eE
	ak = bk
	al = C
	am = eE
	goto c
av:
	b3 = v
	b4 = t
	b5 = u
	b6 = bX
	b7 = C
	goto K
aw:
	bt = et
	bu = eu
	bv = ev
	bw = ew
	bx = ex
	by = ey
	bz = ez
	bA = eA
	bB = eB
	bC = 0
	goto p
ap:
	hu = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hu
	hv = m.G1
	hw = m.G12
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, hv+61493, d+16)
	a = m.M
	b8 = 0
	b9 = 214
	goto J
ar:
	ht = m.Env.PyList_Append(m, e, H)
	a = m.M
	if ht != -1 {
		goto bs
	}
	U = 0
	et = U
	eu = H
	ev = U
	ew = U
	ex = U
	ey = U
	ez = U
	eA = 214
	eB = U
	goto aw
bt:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		c0 = bQ
		goto bw
	}
	cZ = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	c0 = cZ
bw:
	hz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= hz {
		goto bx
	}
	aB = 0
	bZ = c0
	em = aB
	en = aB
	eo = aB
	ep = aB
	eq = aB
by:
	if 1073741823 < bZ {
		goto ax
	}
	er = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = er
	if er != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = es + 1
bz:
	aY = r
	aZ = em
	a0 = d
	a1 = k
	a2 = l
	a3 = r
	a4 = en
	a5 = eo
	a6 = q
	a7 = ep
	a8 = eq
	goto ag
bx:
	V = 0
	bR = V
	C = V
	I = V
	aC = V
	J = V
	K = V
	c1 = V
bA:
	hA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(hA+bR)))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c2 + 1
bB:
	if aC == 0 {
		goto M
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c5 + 1
bC:
	c6 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = n
	s = m.Env.PyObject_VectorcallMethod(m, hC, d+136, int32(-2147483646), int32(0))
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto ay
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	bk = 218
	an = 0
	if s != 0 {
		goto bD
	}
	b3 = I
	b4 = J
	b5 = K
	b6 = bk
	b7 = C
	goto K
bE:
	ib = *(*int32)(unsafe.Add(a, uint32(e)))
	bZ = ib
	em = z
	en = v
	eo = n
	ep = t
	eq = u
	goto by
bD:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hD = m.G31
	if c9 == hD {
		goto bF
	}
	hE = m.G32
	if c9 != hE {
		goto bG
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if da != 3 {
		aD = da
		goto az
	}
	db = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dc {
		bS = db
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dc + 1
	hF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = hF
bH:
	bm = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		de = bS
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
	hG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = hG
bI:
	bT = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(bT)))
	if df <= 1073741823 {
		dm = df
		dn = bm
		do = bl
		bW = bT
		goto aA
	}
	aE = bm
	aF = bl
	aG = bT
aB:
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		v = aE
		t = aF
		u = aG
		goto q
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq == 0 {
		dx = s
		dy = aE
		dz = aF
		dA = aG
		goto aC
	}
	v = aE
	t = aF
	u = aG
q:
	if J == 0 {
		goto N
	}
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if I == 0 {
		goto O
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto O
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if K == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	hU = m.G9
	if v == hU {
		goto aD
	}
	hV = m.G10
	if v == hV {
		goto aD
	}
	hW = m.G5
	if v != hW {
		goto bJ
	}
aD:
	hX = m.G9
	dJ = base.B2i32(v == hX)
bK:
	if dJ == 0 {
		goto bL
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dK + 1
bM:
	dL = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = t
	G = m.Env.PyObject_VectorcallMethod(m, hZ, d+136, int32(-2147483646), int32(0))
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto aE
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	bX = 219
	if G == 0 {
		goto av
	}
	dO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dO + 1
bN:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = dP
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = G
	aq = m.Env.PyObject_VectorcallMethod(m, h1, d+136, int32(-2147483647), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto Q
	}
	bY = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bY
	if bY != 0 {
		dS = bY
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR
bO:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if aq == 0 {
		goto av
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[19])))
	ar = m.Env.PyNumber_Add(m, aq, h3)
	a = m.M
	if ar != 0 {
		goto bP
	}
	eF = 0
	eG = e
	eH = v
	eI = r
	eJ = t
	eK = n
	eL = u
	eM = aq
	eN = bX
	eO = C
	eP = an
	goto at
aC:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	v = dy
	t = dz
	u = dA
	goto q
bQ:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(hP)+112))
	ao = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ao != 0 {
		goto bR
	}
	dt = 0
	b0 = hO + 21920
	b1 = dt
	b2 = dt
	goto L
r:
	bt = s
	bu = e
	bv = I
	bw = r
	bx = J
	by = n
	bz = K
	bA = bk
	bB = C
	bC = bp
	goto p
bG:
	D = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if D != 0 {
		goto bQ
	}
	bp = an
	goto r
aA:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dm + 1
	aE = dn
	aF = do
	aG = bW
	goto aB
bS:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dj + 1
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dk + 1
bU:
	bV = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dl {
		aE = bo
		aF = bn
		aG = bV
		goto aB
	}
	dm = dl
	dn = bo
	do = bn
	bW = bV
	goto aA
az:
	if aD < 4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	hH = m.G1
	hI = m.G22
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+104371, d+32)
	a = m.M
	bp = an
	goto r
bF:
	dg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dg == 3 {
		goto bS
	}
	aD = dg
	goto az
bV:
	bU = 0
	if aD < bU {
		bp = bU
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aD
	dh = m.G1
	if aD == 1 {
		goto bW
	}
	di = 21920
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dh + di
	hL = m.G22
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, dh+45284, d+48)
	a = m.M
	bp = bU
	goto r
bW:
	di = 104833
	goto bX
bR:
	hQ = m.G1
	ap = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ap == 0 {
		b0 = hQ + 104833
		b1 = 0
		b2 = 1
		goto L
	}
	hR = m.G1
	aH = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aH == 0 {
		b0 = hR + 21920
		b1 = ap
		b2 = 2
		goto L
	}
	du = 0
	hS = m.T0[bq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	hT = Fn3202(m, hS, 3)
	a = m.M
	if !(du <= hT) {
		Y = du
		Z = k
		O = e
		aa = l
		ab = I
		ac = r
		ad = ap
		ae = J
		af = n
		ag = q
		ah = K
		ai = ao
		aj = aH
		ak = bk
		al = C
		am = D
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		v = ap
		t = ao
		u = aH
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		v = ap
		t = ao
		u = aH
		goto q
	}
	dx = D
	dy = ap
	dz = ao
	dA = aH
	goto aC
bJ:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bK
	}
	et = dH
	eu = e
	ev = v
	ew = r
	ex = t
	ey = n
	ez = u
	eA = 219
	eB = C
	goto aw
f:
	if C == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ec + 1
bY:
	ed = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = z
	L = m.Env.PyObject_VectorcallMethod(m, h7, d+136, int32(-2147483646), int32(0))
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	eg = 220
	if L != 0 {
		goto bZ
	}
	b3 = v
	b4 = t
	b5 = u
	b6 = eg
	b7 = z
	goto K
bL:
	d9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d9 {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d9 + 1
	z = n
	goto f
bP:
	dU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dU {
		goto aH
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dV
	if dV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dW + 1
b0:
	dX = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = u
	as = m.Env.PyObject_VectorcallMethod(m, h5, d+136, int32(-2147483646), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto aI
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	if as != 0 {
		goto b1
	}
	d0 = 0
	d2 = d0
	d3 = d0
	d4 = an
b2:
	Y = d2
	Z = k
	O = e
	aa = l
	ab = v
	ac = r
	ad = 0
	ae = t
	af = n
	ag = q
	ah = u
	ai = ar
	aj = d3
	ak = bX
	al = C
	am = d4
	goto c
b3:
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d5 {
		goto aJ
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d6
	if d6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d7 {
		z = br
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d8
	if d8 != 0 {
		z = br
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	z = br
	goto f
b1:
	d1 = 0
	br = Fn3203(m, ar, as, d1)
	a = m.M
	if br != 0 {
		goto b3
	}
	d2 = d1
	d3 = as
	d4 = 0
	goto b2
bZ:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eh <= bs {
		goto aK
	}
	if bs <= eh>>1 {
		goto aK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ei + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bs + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(h8+bs<<2))) = L
b5:
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto aL
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	el = c1 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if el < ia {
		bR = bR + 4
		C = z
		I = v
		aC = n
		J = t
		K = u
		c1 = el
		goto bA
	}
	goto bE
aK:
	h9 = m.Env.PyList_Append(m, r, L)
	a = m.M
	if h9 != -1 {
		goto b5
	}
	bt = L
	bu = e
	bv = v
	bw = r
	bx = t
	by = n
	bz = u
	bA = eg
	bB = z
	bC = an
	goto p
l:
	fT = 1
	f = w
	g = c
	h = b
	i = A
	j = fT
	x = F ^ fT
	b = f
	k = g
	l = h
	p = i
	y = j
	F = x
	goto a
aM:
	bE = 0
	Y = B
	Z = c
	O = fJ
	aa = b
	ab = fK
	ac = fL
	ad = bE
	ae = fM
	af = fN
	ag = q
	ah = fO
	ai = bE
	aj = bE
	ak = fP
	al = fQ
	am = bE
	goto c
g:
	if au != 0 {
		w = au
		goto Y
	}
	av = 0
	fJ = b
	fK = av
	fL = av
	fM = av
	fN = av
	fO = av
	fP = 204
	fQ = av
	goto aM
b6:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eY != 0 {
		goto b7
	}
	e1 = e0
b8:
	is = m.Env.PyLong_FromLong(m, e1+1)
	a = m.M
	au = is
	goto g
aX:
	ip = m.G29
	if eW != ip {
		goto b9
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	iq = m.Env.PyFloat_FromDouble(m, base.F64_add(jC, float64(1)))
	a = m.M
	au = iq
	goto g
aY:
	eY = ca & 2
	eZ = int32(uint32(ca) >> 3)
	if eZ == 1 {
		goto b6
	}
	if eZ != 2 {
		goto ca
	}
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	jz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	gZ = jy<<30 | jz
	if eY != 0 {
		goto cb
	}
	g0 = gZ
cc:
	ik = m.Env.PyLong_FromLongLong(m, g0+1)
	a = m.M
	au = ik
	goto g
ca:
	il = m.G28
	im = *(*int32)(unsafe.Add(a, uint32(il)+48))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.T0[in].(func(*base.Module, int32, int32) int32)(m, b, at)
	a = m.M
	au = io
	goto g
cb:
	g0 = 0 - gZ
	goto cc
b9:
	ir = m.Env.PyNumber_Add(m, b, at)
	a = m.M
	au = ir
	goto g
b7:
	e1 = 0 - e0
	goto b8
b:
	aR = 0
	fJ = w
	fK = aR
	fL = W
	fM = aR
	fN = aR
	fO = aR
	fP = X
	fQ = aR
	goto aM
aZ:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[17])))
	iX = m.G5
	if iW == iX {
		goto l
	}
	goto m
a0:
	fc = 0
	iG = m.Env.PyObject_RichCompare(m, c, e6, int32(2))
	a = m.M
	fd = Fn3205(m, iG)
	a = m.M
	if fc <= fd {
		goto cd
	}
	W = fc
	X = 207
	goto b
a2:
	if cc == 0 {
		goto ce
	}
	if aJ&64 != 0 {
		goto cf
	}
	fa = 28
cg:
	fb = c + fa
ch:
	iF = *(*int32)(unsafe.Add(a, uint32(fb)))
	aK = iF
	goto k
a3:
	iC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(iC))))
	aK = iD
	goto k
a1:
	if cc == 0 {
		goto ci
	}
	if aJ&64 != 0 {
		goto cj
	}
	e9 = 28
ck:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c+e9))))
	aK = iz
	goto k
a4:
	e8 = 20
	goto a5
ci:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA))))
	aK = iB
	goto k
cj:
	e9 = 20
	goto ck
ce:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = iE
	goto ch
cf:
	fa = 20
	goto cg
cd:
	if fd != 0 {
		f = w
		g = c
		h = b
		i = A
		j = 0
		x = cb
		b = f
		k = g
		l = h
		p = i
		y = j
		F = x
		goto a
	}
	goto u
a6:
	fk = 0
	iU = m.Env.PyObject_RichCompare(m, c, fe, int32(2))
	a = m.M
	fl = Fn3205(m, iU)
	a = m.M
	if fk <= fl {
		goto cl
	}
	W = fk
	X = 209
	goto b
a8:
	if cd == 0 {
		goto cm
	}
	if aL&64 != 0 {
		goto cn
	}
	fi = 28
co:
	fj = c + fi
cp:
	iT = *(*int32)(unsafe.Add(a, uint32(fj)))
	aM = iT
	goto n
a9:
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	aM = iR
	goto n
a7:
	if cd == 0 {
		goto cq
	}
	if aL&64 != 0 {
		goto cr
	}
	fh = 28
cs:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c+fh))))
	aM = iN
	goto n
ba:
	fg = 20
	goto bb
cq:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	aM = iP
	goto n
cr:
	fh = 20
	goto cs
cm:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fj = iS
	goto cp
cn:
	fi = 20
	goto co
cl:
	if fl == 0 {
		goto m
	}
	goto l
bc:
	fu = 0
	jb = m.Env.PyObject_RichCompare(m, c, fm, int32(2))
	a = m.M
	fv = Fn3205(m, jb)
	a = m.M
	if fu <= fv {
		cf = fv
		goto aa
	}
	W = fu
	X = 211
	goto b
be:
	if ce == 0 {
		goto ct
	}
	if aN&64 != 0 {
		goto cu
	}
	fr = 28
cv:
	fs = c + fr
cw:
	ja = *(*int32)(unsafe.Add(a, uint32(fs)))
	aO = ja
	goto o
bf:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	aO = i8
	goto o
bd:
	if ce == 0 {
		goto cx
	}
	if aN&64 != 0 {
		goto cy
	}
	fq = 28
cz:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+fq))))
	aO = i4
	goto o
bg:
	fp = 20
	goto bh
cx:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	aO = i6
	goto o
cy:
	fq = 20
	goto cz
ct:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fs = i9
	goto cw
cu:
	fr = 20
	goto cv
ad:
	jl = m.Env.PyList_Append(m, e, N)
	a = m.M
	if jl != -1 {
		goto bj
	}
	Q = 0
	Y = B
	Z = c
	O = w
	aa = b
	ab = Q
	ac = aP
	ad = Q
	ae = Q
	af = Q
	ag = q
	ah = Q
	ai = N
	aj = Q
	ak = ch
	al = Q
	am = Q
	goto c
ab:
	jg = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = jg
	jh = m.G1
	ji = m.G12
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, jh+61493, d)
	a = m.M
	W = 0
	X = 212
	goto b
h:
	if ax != 0 {
		aS = ax
		goto af
	}
	W = aP
	X = 213
	goto b
cA:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fF != 0 {
		goto cB
	}
	fI = fH
cC:
	jw = m.Env.PyLong_FromLong(m, fI+1)
	a = m.M
	ax = jw
	goto h
bk:
	jt = m.G29
	if fD != jt {
		goto cD
	}
	jD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ju = m.Env.PyFloat_FromDouble(m, base.F64_add(jD, float64(1)))
	a = m.M
	ax = ju
	goto h
bl:
	fF = ci & 2
	fG = int32(uint32(ci) >> 3)
	if fG == 1 {
		goto cA
	}
	if fG != 2 {
		goto cE
	}
	jA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	g1 = jA<<30 | jB
	if fF != 0 {
		goto cF
	}
	g2 = g1
cG:
	jo = m.Env.PyLong_FromLongLong(m, g2+1)
	a = m.M
	ax = jo
	goto h
cE:
	jp = m.G28
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+48))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	ax = js
	goto h
cF:
	g2 = 0 - g1
	goto cG
cD:
	jv = m.Env.PyNumber_Add(m, b, aw)
	a = m.M
	ax = jv
	goto h
cB:
	fI = 0 - fH
	goto cC
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, fU, fV, fW, fX, b7, b8, fY, fZ, b9, ca int64
	var f0, b, bk, f1, cb, bl, bm, cc, bn, cd, bo, ce, bp, cf, f2, cg int32
	var f3, ch, f4, ci, f5, cj, aN, ck, aO, cl, aP, f6, bq, f7, br, aQ int32
	var cm, cn, aR, co, bs, bt, bu, cp, bv, cq, f8, cr, f9, cs, bw, aS int32
	var ct, af, ga, cu, cv, gb, gc, gd, o, l, cw, p, n, ge, bx, gf int32
	var ag, cx, cy, gg, gh, gi, cz, D, gj, gk, by, bz, cA, cB, cC, cD int32
	var cE, U, ah, cF, E, cG, cH, cI, cJ, gl, gm, cK, gn, bA, gp, ai int32
	var cL, cM, cN, gq, gr, gs, bB, gt, bC, aj, cO, bD, gu, gv, cP, gw int32
	var gx, ak, N, cQ, cR, cS, J, gy, bE, gz, al, cT, cU, gA, gB, gC int32
	var cV, F, gD, gE, bF, bG, cW, cX, cY, cZ, V, am, c0, c1, e, c2 int32
	var c3, c4, c5, c6, d, c7, c8, c9, da, gF, bH, gG, an, db, dc, gH int32
	var gI, gJ, dd, G, gK, gL, bI, bJ, de, df, dg, dh, ao, di, W, dj int32
	var c, dk, dl, dm, dn, gM, do, dp, gN, gO, gP, gQ, dq, gR, dr, ds int32
	var bK, bL, gS, gT, dt, du, gU, gV, dv, X, dw, dx, dy, aT, dz, bM int32
	var dA, dB, bN, gW, dC, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var aU, dD, g8, g9, dE, dF, q, dG, ha, hb, dH, bO, hc, dI, dJ, hd int32
	var he, hf, hg, hh, hi, hj, hk, dK, hl, hm, dL, dM, r, dN, hn, ho int32
	var Y, bP, dO, dP, dQ, hp, hq, hr, hs, ht, hu, hv, hw, bQ, hx, hy int32
	var dR, hz, hA, ap, aV, dS, dT, dU, bR, dV, dW, hB, dX, dY, hC, Z int32
	var O, dZ, d0, aW, d1, d2, s, d3, d4, aX, aY, aZ, d5, d6, d7, d8 int32
	var d9, k, hD, hE, ea, bS, hF, eb, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, a0, ec, hR, hS, aa, ed, ee, P, ef, eg, eh, a1, a2 int32
	var ei, ej, bT, ek, el, y, bU, hT, em, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, a3, en, z, bV, h5, eo, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, a4, H, bW, ep, ii, ij, eq, a5, ik, il, im int32
	var er, bX, bY, bZ, es, aq, et, eu, ev, ew, ex, ey, in, io, ar, ez int32
	var eA, eB, b0, eC, eD, eE, as, at, au, eF, eG, A, b1, ip, eH, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, a6, eI, I, b2, iB, iC int32
	var iD, eJ, iE, iF, eK, eL, eM, eN, eO, av, eP, eQ, eR, eS, eT, iG int32
	var iH, aw, eU, eV, eW, a7, eX, eY, eZ, e0, ax, ay, az, aA, ab, e1 int32
	var e2, aB, aC, aD, aE, e3, e4, Q, R, S, e5, e6, a8, a9, ba, B int32
	var C, e7, e8, e9, fa, iI, iJ, fb, fc, iK, iL, b3, fd, fe, ff, b4 int32
	var b5, iM, iN, fg, iO, iP, aF, T, fh, fi, fj, K, aG, aH, aI, aJ int32
	var aK, aL, fk, fl, ac, ad, ae, fm, f, g, h, i, j, fn, fo, fp int32
	var fq, fr, t, u, v, w, x, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, L, bb, fC, fD, bc, fE, fF, bd, fG, fH, be, fI, fJ, fK, bf int32
	var iQ, iR, iS, bg, fL, fM, bh, fN, fO, bi, fP, fQ, bj, fR, fS, fT int32
	var aM int32
	var iT, iU, iV float64
	_, _, _ = ga, gd, iS
	b6 = 0
	f0 = m.G0
	b = f0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	bk = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f1
	fU = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fV
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto J
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto p
	}
	if bl == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 61898
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21920
	ga = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aL
	}
	cu = af + 5130
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	if l2 < 2 {
		goto aN
	}
	cv = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cv
	gb = m.G12
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, af+104287, b)
	a = m.M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fN {
		goto q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fO
	if fO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fP {
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fQ
	if fQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bj == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
s:
	fT = m.G1
	Fn3622(m, fT+61884, 294, fT+2194)
	a = m.M
	aM = 0
k:
	m.G0 = b + 128
	return aM
p:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bg == 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto j
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bf + 61898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf + 21920
	iQ = m.G12
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, bf+104287, b+32)
	a = m.M
	goto p
e:
	cw = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ge = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[29])))
	bx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	gf = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bx, gf)
	a = m.M
	if ag == 0 {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		D = ag
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx + 1
	D = ag
P:
	gj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gk = m.G21
	if gj == gk {
		goto aQ
	}
	cE = b + 100
	U = 0
	ah = D
	cF = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	E = Fn3608(m, ah, cE, cF)
	a = m.M
	if U == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	cI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	if E == 0 {
		goto u
	}
	gl = m.G5
	gm = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[29])))
	if l != gl {
		goto aS
	}
	gn = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[31])))
	gp = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, cK, bA, gp)
	a = m.M
	if ai == 0 {
		goto aT
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cL < 1073741824 {
		goto aU
	}
	if o != ai {
		goto v
	}
R:
	fa = 0
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[32])))
	fb = Fn3755(m, E, iJ)
	a = m.M
	if fa <= fb {
		goto aV
	}
	ac = 310
	ad = fa
	ae = 0
f:
	fm = 0
	f = ac
	g = fm
	h = ad
	i = fm
	j = ae
a:
	fn = m.G1
	Fn3622(m, fn+61884, f, fn+2194)
	a = m.M
	fo = g
	fp = h
	fq = i
	fr = j
aW:
	t = 0
	u = fo
	v = fp
	w = fq
	x = fr
c:
	fs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fs {
		goto S
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ft
	if ft != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if v == 0 {
		goto w
	}
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto w
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if x == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fw {
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fx
	if fx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if w == 0 {
		L = t
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fA {
		L = t
		goto l
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fB
	if fB != 0 {
		L = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	L = t
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb == 0 {
		goto z
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fC {
		goto z
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fD
	if fD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bc == 0 {
		goto A
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto A
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fF
	if fF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fG {
		goto B
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fH
	if fH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if be == 0 {
		aM = L
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fI {
		aM = L
		goto k
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fJ
	if fJ != 0 {
		aM = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aM = L
	goto k
J:
	br = 0
	switch l2 + -2 {
	case 0:
		bs = br
		bt = br
		goto T
	case 1:
		cn = br
		goto U
	case 2:
		goto aX
	default:
		goto aK
	}
K:
	f2 = m.G1
	cg = 0
	f3 = Fn3708(m, l3, l1+l2<<2, b+96, b+64, l2, bl, f2+61898, cg)
	a = m.M
	if f3 < cg {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ch != 0 {
		aN = ch
		goto aY
	}
	f4 = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ci {
		goto aZ
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = ci + 1
aZ:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cj
	aN = cj
aY:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ck != 0 {
		aP = ck
		goto a0
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cl {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cl + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = aO
a0:
	if 1 < uint32(l2) {
		o = aP
		l = aN
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if f6 == 0 {
		fK = l2
		goto O
	}
	bq = l2 + 1
	if bq == 2 {
		o = aP
		l = aN
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+64+bq<<2)))
	if f7 == 0 {
		fK = bq
		goto O
	}
	o = aP
	l = aN
	goto e
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	goto K
M:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	goto L
N:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	goto M
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cc + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto N
T:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cp {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cp + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cq + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	if bt != 0 {
		bw = bt
		goto a8
	}
	f8 = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < cr {
		goto a9
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = cr + 1
a9:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	bw = cs
a8:
	if bs != 0 {
		o = bs
		l = bw
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ct {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ct + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	o = aS
	l = bw
	goto e
U:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bs = cn
	bt = aR
	goto T
aX:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cm {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cm + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	cn = aQ
	goto U
aL:
	cu = af + 5883
	goto aM
aN:
	cv = 2
	goto aO
V:
	ac = fk
	ad = fl
	ae = 0
	goto f
g:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	f = aG
	g = aH
	h = aJ
	i = aK
	j = aL
	goto a
W:
	e9 = 0
	ac = 308
	ad = e9
	ae = e9
	goto f
X:
	e8 = 0
	ac = 315
	ad = e8
	ae = e8
	goto f
Y:
	f = 317
	g = c6
	h = e
	i = 0
	j = d
	goto a
b:
	e7 = m.G1
	Fn3622(m, e7+61884, C, e7+2194)
	a = m.M
	fo = c
	fp = e
	fq = B
	fr = d
	goto aW
m:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	B = a9
	C = ba
	goto b
n:
	if Q == 0 {
		B = R
		C = S
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		B = R
		C = S
		goto b
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		B = R
		C = S
		goto b
	}
	a8 = Q
	a9 = R
	ba = S
	goto m
C:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e3 {
		Q = aB
		R = aC
		S = aE
		goto n
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e4
	if e4 != 0 {
		Q = aB
		R = aC
		S = aE
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Q = aB
	R = aC
	S = aE
	goto n
o:
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	if az == 0 {
		Q = ax
		R = ay
		S = aA
		goto n
	}
	aB = ax
	aC = ay
	aD = az
	aE = aA
	goto C
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ip = m.G27
	if b1 != ip {
		goto bd
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eH {
		I = l
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eH + 1
	I = l
aa:
	b2 = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	iE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eL = 25
	eM = 31
	eN = 2
	eO = 7
	av = Fn3732(m, b+96, 5, iE+iF+28, eK<<(uint(eL)%32)>>(uint(eM)%32)+int32(uint32(eK)>>(uint(eN)%32))&eO|(eJ<<(uint(eL)%32)>>(uint(eM)%32)+int32(uint32(eJ)>>(uint(eN)%32))&eO))
	a = m.M
	if av != 0 {
		goto be
	}
	aB = I
	aC = 0
	aD = A
	aE = 322
	goto C
ab:
	dD = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[32])))
	dE = Fn3755(m, c, g9)
	a = m.M
	if dD <= dE {
		goto bf
	}
	f = 325
	g = c
	h = e
	i = dD
	j = d
	goto a
ac:
	bL = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[32])))
	dt = Fn3755(m, d, gT)
	a = m.M
	if bL <= dt {
		goto bg
	}
	f = 320
	g = c
	h = e
	i = bL
	j = d
	goto a
E:
	if bK == 0 {
		goto ab
	}
	goto ac
u:
	ds = m.G1
	Fn3622(m, ds+61884, 304, ds+2194)
	a = m.M
	L = 0
	goto l
aP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bh
	}
	gg = m.G16
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cy, gh)
	a = m.M
	if gi == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cz = Fn3625(m, bx)
	a = m.M
	if cz == 0 {
		goto u
	}
	D = cz
	goto P
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cA + 1
bi:
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bj:
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	cE = b + 96
	U = bz
	ah = by
	cF = 2
	goto aR
aS:
	gy = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[30])))
	gz = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, cK, bE, gz)
	a = m.M
	if al == 0 {
		goto bk
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		F = al
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cT + 1
	F = al
ae:
	gD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gE = m.G21
	if gD == gE {
		goto bl
	}
	V = 0
	am = F
	c0 = b + 100
	c1 = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	e = Fn3608(m, am, c0, c1)
	a = m.M
	if V == 0 {
		goto F
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto af
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	c6 = 0
	if e != 0 {
		goto bn
	}
	c7 = 315
	c8 = 0
bo:
	c9 = 0
	f = c7
	g = c6
	h = c8
	i = c9
	j = c9
	goto a
v:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gv
	cP = 309
	gw = m.G12
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	ak = Fn3608(m, gx, b+100, -2147483647)
	a = m.M
	if ak == bD {
		fk = cP
		fl = bD
		goto V
	}
	N = 0
	Fn3655(m, ak, N, N, N)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		f = cP
		g = N
		h = N
		i = N
		j = N
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	cS = 309
	J = 0
	if cR != 0 {
		f = cS
		g = J
		h = J
		i = J
		j = J
		goto a
	}
	aG = cS
	aH = J
	aI = ak
	aJ = J
	aK = J
	aL = J
	goto g
ag:
	if 1073741823 < bC {
		goto ah
	}
	cO = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	if o == aj {
		goto R
	}
	goto v
aT:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bp
	}
	gq = m.G16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, cN, gr)
	a = m.M
	if gs == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	bB = Fn3625(m, bA)
	a = m.M
	if bB == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = gt
	aj = bB
	goto ag
aU:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	bC = cM
	aj = ai
	goto ag
ah:
	if o == aj {
		goto R
	}
	goto v
bk:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bq
	}
	gA = m.G16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cU, gB)
	a = m.M
	if gC == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cV = Fn3625(m, bE)
	a = m.M
	if cV == 0 {
		goto X
	}
	F = cV
	goto ae
bl:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cW + 1
br:
	cX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cX + 1
bs:
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	V = bG
	am = bF
	c0 = b + 96
	c1 = 2
	goto bm
bt:
	da = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[29])))
	bH = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[30])))
	gG = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bH, gG)
	a = m.M
	if an == 0 {
		goto bu
	}
	db = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < db {
		G = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = db + 1
	G = an
aj:
	gK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gL = m.G21
	if gK == gL {
		goto bv
	}
	ao = G
	di = b + 100
	W = 0
	dj = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	c = Fn3608(m, ao, di, dj)
	a = m.M
	if W == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		goto G
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dl
	if dl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto ak
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ak:
	if c != 0 {
		goto bx
	}
	ac = 317
	ad = e
	ae = d
	goto f
bn:
	d = Fn3750(m, e, E)
	a = m.M
	if d != 0 {
		goto bt
	}
	c7 = 316
	c8 = e
	goto bo
bu:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto by
	}
	gH = m.G16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dc, gI)
	a = m.M
	if gJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dd = Fn3625(m, bH)
	a = m.M
	if dd == 0 {
		goto Y
	}
	G = dd
	goto aj
bv:
	bI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < de {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = de + 1
bz:
	df = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < df {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = df + 1
bA:
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	ao = bI
	di = b + 96
	W = bJ
	dj = 2
	goto bw
bx:
	gM = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[37])))
	if c == do {
		goto ac
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G28
	if dp != gN {
		goto bB
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gO&-6 != 8 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = base.B2i32(gP == 1)
	goto E
bB:
	gQ = m.G29
	if dp == gQ {
		iT = *(*float64)(unsafe.Add(a, uint32(c)+8))
		bK = base.F64_eq(iT, float64(1))
		goto E
	}
	dq = 0
	gR = m.Env.PyObject_RichCompare(m, c, do, int32(2))
	a = m.M
	dr = Fn3714(m, gR)
	a = m.M
	if dq <= dr {
		bK = dr
		goto E
	}
	f = 319
	g = c
	h = e
	i = dq
	j = d
	goto a
bg:
	if dt == 0 {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = du + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	dv = 0
	X = m.Env.PyObject_VectorcallMethod(m, gV, b+96, int32(-2147483646), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	if X != 0 {
		goto bE
	}
	f = 321
	g = c
	h = e
	i = dv
	j = d
	goto a
bC:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gW = m.G27
	if bN != gW {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dC {
		A = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dC + 1
	A = p
	goto D
bE:
	dy = 0
	aT = Fn3720(m, E, X, dy)
	a = m.M
	if aT == 0 {
		dz = 0
		ax = dy
		ay = dz
		az = dz
		aA = 321
		ab = X
		goto o
	}
	bM = 0
	dA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dA {
		t = aT
		u = c
		v = e
		w = bM
		x = d
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dB
	if dB != 0 {
		t = aT
		u = c
		v = e
		w = bM
		x = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	t = aT
	u = c
	v = e
	w = bM
	x = d
	goto c
bF:
	gX = m.G28
	if bN != gX {
		goto bG
	}
	gY = m.G28
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
	g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aU = g0
an:
	if aU != 0 {
		A = aU
		goto D
	}
	f = 322
	g = c
	h = e
	i = bL
	j = d
	goto a
bG:
	g1 = m.G29
	if bN == g1 {
		g2 = m.G29
		g3 = *(*int32)(unsafe.Add(a, uint32(g2)+44))
		g4 = m.T0[g3].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aU = g4
		goto an
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[39])))
	g7 = m.Env.PyObject_Format(m, p, g6)
	a = m.M
	aU = g7
	goto an
bf:
	if dE == 0 {
		goto bH
	}
	dF = 0
	q = Fn3720(m, d, c, dF)
	a = m.M
	if q != 0 {
		goto bI
	}
	f = 326
	g = c
	h = e
	i = dF
	j = d
	goto a
H:
	eF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eF {
		B = at
		C = au
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eG
	if eG == 0 {
		a8 = as
		a9 = at
		ba = au
		goto m
	}
	B = at
	C = au
	goto b
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hT = m.G27
	if bU != hT {
		goto bJ
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		z = l
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = em + 1
	z = l
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h5 = m.G27
	if bV != h5 {
		goto bK
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		H = o
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eo + 1
	H = o
aq:
	bW = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	eq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	a5 = 7
	ik = *(*int32)(unsafe.Add(a, uint32(y)+8))
	il = *(*int32)(unsafe.Add(a, uint32(z)+8))
	im = *(*int32)(unsafe.Add(a, uint32(H)+8))
	er = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bX = 25
	bY = 31
	bZ = 2
	es = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aq = Fn3732(m, b+96, a5, ik+il+im+30, er<<(uint(bX)%32)>>(uint(bY)%32)+int32(uint32(er)>>(uint(bZ)%32))&a5|(eq<<(uint(bX)%32)>>(uint(bY)%32)+int32(uint32(eq)>>(uint(bZ)%32))&a5)|(es<<(uint(bX)%32)>>(uint(bY)%32)+int32(uint32(es)>>(uint(bZ)%32))&a5))
	a = m.M
	if aq != 0 {
		goto bL
	}
	ax = z
	ay = k
	az = H
	aA = 332
	ab = y
	goto o
bM:
	if a2 <= 1073741823 {
		goto bN
	}
	B = k
	C = 333
	goto b
bO:
	ej = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej
	bT = 0
	if ej == bT {
		a8 = aY
		a9 = bT
		ba = aZ
		goto m
	}
	B = bT
	C = aZ
	goto b
h:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[32])))
	ea = Fn3757(m, k, hE)
	a = m.M
	if 0 <= ea {
		goto bP
	}
	f = 331
	g = c
	h = e
	i = k
	j = d
	goto a
ar:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	k = d9
	goto h
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		k = aX
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		k = aX
		goto h
	}
	d8 = s
	d9 = aX
	goto ar
as:
	d5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if d5 <= 1073741823 {
		goto bO
	}
	B = 0
	C = aZ
	goto b
d:
	if s != 0 {
		goto bR
	}
	as = q
	at = 0
	au = 326
	goto H
I:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto at
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	aW = m.Env.PyNumber_FloorDivide(m, O, c)
	a = m.M
	if aW != 0 {
		goto bS
	}
	aY = O
	aZ = 328
	goto as
i:
	if Z != 0 {
		O = Z
		goto I
	}
	as = r
	at = 0
	au = 328
	goto H
bT:
	dX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if dP != 0 {
		goto bU
	}
	dY = dX
bV:
	hC = m.Env.PyLong_FromLong(m, dY+1)
	a = m.M
	Z = hC
	goto i
bW:
	dV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dI != 0 {
		goto bX
	}
	dW = dV
bY:
	hB = m.Env.PyLong_FromLong(m, dW+-1)
	a = m.M
	s = hB
	goto d
bH:
	dK = 0
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[32])))
	dL = Fn3756(m, c, hm)
	a = m.M
	if dK <= dL {
		goto bZ
	}
	f = 327
	g = c
	h = e
	i = dK
	j = d
	goto a
bI:
	dG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ha = m.G28
	hb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[37])))
	if dG != ha {
		goto b0
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bO&1 == 0 {
		goto b1
	}
	hc = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = hc
	goto d
b0:
	hi = m.G29
	if dG != hi {
		goto b2
	}
	iU = *(*float64)(unsafe.Add(a, uint32(q)+8))
	hj = m.Env.PyFloat_FromDouble(m, base.F64_add(iU, float64(-1)))
	a = m.M
	s = hj
	goto d
b1:
	dI = bO & 2
	dJ = int32(uint32(bO) >> 3)
	if dJ == 1 {
		goto bW
	}
	if dJ != 2 {
		goto b3
	}
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	b7 = fW<<30 | fX
	if dI != 0 {
		goto b4
	}
	b8 = b7
b5:
	hd = m.Env.PyLong_FromLongLong(m, b8+-1)
	a = m.M
	s = hd
	goto d
b3:
	he = m.G28
	hf = *(*int32)(unsafe.Add(a, uint32(he)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	hh = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, q, dH)
	a = m.M
	s = hh
	goto d
b4:
	b8 = 0 - b7
	goto b5
b2:
	hk = m.Env.PyNumber_Subtract(m, q, dH)
	a = m.M
	s = hk
	goto d
bZ:
	if dL == 0 {
		goto b6
	}
	dM = 0
	r = Fn3720(m, d, c, dM)
	a = m.M
	if r != 0 {
		goto b7
	}
	f = 328
	g = c
	h = e
	i = dM
	j = d
	goto a
b6:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hy
	dR = 330
	hz = m.G22
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	ap = Fn3608(m, hA, b+100, -2147483647)
	a = m.M
	if ap == bQ {
		f = dR
		g = c
		h = e
		i = bQ
		j = d
		goto a
	}
	aV = 0
	Fn3655(m, ap, aV, aV, aV)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dS {
		f = dR
		g = c
		h = e
		i = aV
		j = d
		goto a
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dT
	dU = 330
	bR = 0
	if dT == bR {
		aG = dU
		aH = c
		aI = ap
		aJ = e
		aK = bR
		aL = d
		goto g
	}
	f = dU
	g = c
	h = e
	i = bR
	j = d
	goto a
b7:
	dN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hn = m.G28
	ho = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[37])))
	if dN != hn {
		goto b8
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bP&1 == 0 {
		goto b9
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dO {
		O = Y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dO + 1
	O = Y
	goto I
b8:
	hu = m.G29
	if dN != hu {
		goto ca
	}
	iV = *(*float64)(unsafe.Add(a, uint32(r)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(iV, float64(1)))
	a = m.M
	Z = hv
	goto i
b9:
	dP = bP & 2
	dQ = int32(uint32(bP) >> 3)
	if dQ == 1 {
		goto bT
	}
	if dQ != 2 {
		goto cb
	}
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	fZ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	b9 = fY<<30 | fZ
	if dP != 0 {
		goto cc
	}
	ca = b9
cd:
	hp = m.Env.PyLong_FromLongLong(m, ca+1)
	a = m.M
	Z = hp
	goto i
cb:
	hq = m.G28
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+48))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, r, Y)
	a = m.M
	Z = ht
	goto i
cc:
	ca = 0 - b9
	goto cd
ca:
	hw = m.Env.PyNumber_Add(m, r, Y)
	a = m.M
	Z = hw
	goto i
bX:
	dW = 0 - dV
	goto bY
bU:
	dY = 0 - dX
	goto bV
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		k = aW
		goto h
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 == 0 {
		d8 = O
		d9 = aW
		goto ar
	}
	k = aW
	goto h
bR:
	d3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d3 {
		goto au
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d4
	if d4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	aX = m.Env.PyNumber_FloorDivide(m, s, c)
	a = m.M
	if aX != 0 {
		goto bQ
	}
	aY = s
	aZ = 326
	goto as
bP:
	if ea == 0 {
		goto ce
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hF = m.G27
	if bS != hF {
		goto cf
	}
	eb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eb {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eb + 1
cg:
	y = p
	goto ao
ce:
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ec {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ec + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	aa = m.Env.PyObject_VectorcallMethod(m, hS, b+96, int32(-2147483646), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto av
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	if aa != 0 {
		goto ci
	}
	f = 333
	g = c
	h = e
	i = k
	j = d
	goto a
cf:
	hG = m.G28
	if bS != hG {
		goto cj
	}
	hH = m.G28
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+44))
	hJ = m.T0[hI].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a0 = hJ
aw:
	if a0 != 0 {
		y = a0
		goto ao
	}
	f = 332
	g = c
	h = e
	i = k
	j = d
	goto a
cj:
	hK = m.G29
	if bS == hK {
		hL = m.G29
		hM = *(*int32)(unsafe.Add(a, uint32(hL)+44))
		hN = m.T0[hM].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		a0 = hN
		goto aw
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[39])))
	hQ = m.Env.PyObject_Format(m, p, hP)
	a = m.M
	a0 = hQ
	goto aw
ci:
	P = Fn3749(m, c, aa, 0)
	a = m.M
	if P == 0 {
		as = aa
		at = k
		au = 333
		goto H
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		goto ax
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ax:
	eh = 0
	a1 = Fn3720(m, E, P, eh)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a1 == eh {
		goto bM
	}
	if 1073741823 < a2 {
		t = a1
		u = c
		v = e
		w = k
		x = d
		goto c
	}
	ei = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ei
	if ei != 0 {
		t = a1
		u = c
		v = e
		w = k
		x = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	t = a1
	u = c
	v = e
	w = k
	x = d
	goto c
bN:
	ek = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ek
	el = 333
	if ek != 0 {
		B = k
		C = el
		goto b
	}
	a8 = P
	a9 = k
	ba = el
	goto m
bJ:
	hU = m.G28
	if bU != hU {
		goto ck
	}
	hV = m.G28
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+44))
	hX = m.T0[hW].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a3 = hX
ay:
	if a3 != 0 {
		z = a3
		goto ap
	}
	en = 0
	ax = en
	ay = k
	az = en
	aA = 332
	ab = y
	goto o
ck:
	hY = m.G29
	if bU == hY {
		hZ = m.G29
		h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
		h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		a3 = h1
		goto ay
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[39])))
	h4 = m.Env.PyObject_Format(m, l, h3)
	a = m.M
	a3 = h4
	goto ay
bK:
	h6 = m.G28
	if bV != h6 {
		goto cl
	}
	h7 = m.G28
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
	h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a4 = h9
az:
	if a4 != 0 {
		H = a4
		goto aq
	}
	ax = z
	ay = k
	az = 0
	aA = 332
	ab = y
	goto o
cl:
	ia = m.G29
	if bV == ia {
		ib = m.G29
		ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
		id = m.T0[ic].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a4 = id
		goto az
	}
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[39])))
	ih = m.Env.PyObject_Format(m, o, ig)
	a = m.M
	a4 = ih
	goto az
bL:
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto aC
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	in = m.G22
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ar = Fn3608(m, io, b+92, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	eB = 332
	if ar == 0 {
		f = eB
		g = c
		h = e
		i = k
		j = d
		goto a
	}
	b0 = 0
	Fn3655(m, ar, b0, b0, b0)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		f = eB
		g = c
		h = e
		i = k
		j = d
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD
	eE = 332
	if eD != 0 {
		f = eE
		g = c
		h = e
		i = k
		j = d
		goto a
	}
	aG = eE
	aH = c
	aI = ar
	aJ = e
	aK = k
	aL = d
	goto g
bd:
	iq = m.G28
	if b1 != iq {
		goto cm
	}
	ir = m.G28
	is = *(*int32)(unsafe.Add(a, uint32(ir)+44))
	it = m.T0[is].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	a6 = it
aE:
	if a6 != 0 {
		I = a6
		goto aa
	}
	eI = 0
	aB = eI
	aC = eI
	aD = A
	aE = 322
	goto C
cm:
	iu = m.G29
	if b1 == iu {
		iv = m.G29
		iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
		ix = m.T0[iw].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		a6 = ix
		goto aE
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[39])))
	iA = m.Env.PyObject_Format(m, l, iz)
	a = m.M
	a6 = iA
	goto aE
be:
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	eR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	iG = m.G22
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	aw = Fn3608(m, iH, b+92, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	eW = 322
	if aw == 0 {
		f = eW
		g = c
		h = e
		i = eT
		j = d
		goto a
	}
	a7 = 0
	Fn3655(m, aw, a7, a7, a7)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		f = eW
		g = c
		h = e
		i = a7
		j = d
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	eZ = 322
	e0 = 0
	if eY != 0 {
		f = eZ
		g = c
		h = e
		i = e0
		j = d
		goto a
	}
	aG = eZ
	aH = c
	aI = aw
	aJ = e
	aK = e0
	aL = d
	goto g
aV:
	if fb == 0 {
		goto cn
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fc {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fc + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	b3 = 0
	fd = m.Env.PyObject_VectorcallMethod(m, iL, b+96, int32(-2147483646), b3)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	if fd == 0 {
		goto cp
	}
	b4 = 0
	t = fd
	u = b4
	v = b3
	w = b4
	x = b4
	goto c
cn:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iN
	fg = 312
	iO = m.G22
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	aF = Fn3608(m, iP, b+100, -2147483647)
	a = m.M
	if aF == b5 {
		fk = fg
		fl = b5
		goto V
	}
	T = 0
	Fn3655(m, aF, T, T, T)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fh {
		f = fg
		g = T
		h = T
		i = T
		j = T
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fi
	fj = 312
	K = 0
	if fi != 0 {
		f = fj
		g = K
		h = K
		i = K
		j = K
		goto a
	}
	aG = fj
	aH = K
	aI = aF
	aJ = K
	aK = K
	aL = K
	goto g
cp:
	ac = 311
	ad = b3
	ae = 0
	goto f
}
func Fn4156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	im = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = im
	kw = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 10891
	iy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	dY = aE + 5130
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
	d0 = aE + 21920
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0
	iz = m.G12
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, aE+104287, b)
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
	Fn4053(m, d3+10863, 385, d3+1180)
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
	Fn4053(m, id+10863, bU, id+1180)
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
	Fn4053(m, hY+10863, cJ, hY+1180)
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
	jw = m.G32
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
	jB = m.G31
	if fC == jB {
		goto bc
	}
	jC = m.G32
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
	jP = m.G21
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
	f = Fn4046(m, R, cj, ci, f8)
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[44])))
	d4 = Fn4157(m, d, iD)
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
	io = Fn4093(m, l3, l1+l2<<2, b+104, b+120, l2, cP, in+10891)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0 + 10891
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b0 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0 + 104833
	is = m.G12
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, b0+104287, b+80)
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
	dY = aE + 5883
	goto a4
a5:
	dZ = 1
	goto a6
a7:
	d0 = aE + 104833
	goto a8
bl:
	if d4 == 0 {
		goto bv
	}
	iE = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[44])))
	d5 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < d5 {
		b5 = cV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = d5 + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[44])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[45])))
	cW = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[46])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[47])))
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
	iJ = m.G16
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
	eb = Fn4059(m, cW)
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
	iQ = m.G29
	iR = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[48])))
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
	iV = m.G28
	if eg != iV {
		goto bF
	}
	iW = Fn4159(m, d, b6)
	a = m.M
	G = iW
	goto P
bD:
	iU = Fn4158(m, d)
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
	iZ = m.G21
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
	b7 = Fn4046(m, aW, el, em, en)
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
	ez = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[49])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[50])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[51])))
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
	je = Fn4094(m, P, I)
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
	jk = m.G18
	c9 = base.B2i32(I == jk)
	goto aD
bV:
	jo = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[52])))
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
	js = m.G32
	if fi == js {
		goto b9
	}
	jt = m.G31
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
	ks = Fn4128(m)
	a = m.M
	if ks != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hh
	hk = m.G1
	if Q != 0 {
		goto cc
	}
	hl = 21920
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hk + hl
	kt = m.G22
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, hk+45284, b+64)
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
	jy = m.G23
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = Fn4106(m, fy, jz)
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
	jF = m.G22
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+104371, b+32)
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
	fL = 21920
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fK + fL
	jI = m.G22
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fK+45284, b+48)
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
	fL = 104833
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
	jN = Fn4130(m, jM, 2)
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
	jQ = m.G9
	if f == jQ {
		goto aM
	}
	jR = m.G10
	if f == jR {
		goto aM
	}
	jS = m.G5
	if f != jS {
		goto cq
	}
aM:
	jT = m.G9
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
	gi = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[53])))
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
	o = Fn4133(m, k, aH)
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
	jY = m.G9
	if o == jY {
		goto aP
	}
	jZ = m.G10
	if o == jZ {
		goto aP
	}
	j0 = m.G5
	if o != j0 {
		goto cv
	}
aP:
	j1 = m.G9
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
	j2 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[45])))
	do = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[54])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[55])))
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
	j4 = m.G16
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gy, j5)
	a = m.M
	if j6 == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	dp = Fn4059(m, do)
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
	q = Fn4133(m, k, aJ)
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
	kc = m.G9
	if q == kc {
		goto aU
	}
	kd = m.G10
	if q == kd {
		goto aU
	}
	ke = m.G5
	if q != ke {
		goto cF
	}
aU:
	kf = m.G9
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
	kg = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[45])))
	dr = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[56])))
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
	K = Fn4132(m, p, z)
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
	ki = m.G16
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, gN, kj)
	a = m.M
	if kk == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	ds = Fn4059(m, dr)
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
	gU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[57])))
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
	du = Fn4133(m, K, Y)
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
	hl = 104833
	goto cd
}
func Fn6415(m *base.Module, l0 int32) int32 {
	a := m.M
	var fo, b, fp, bO, fq, fr, fs, bP, bQ, bd, bm, bR, bS, bT, bU, bV int32
	var bW, bn, ft, fu, fv, fw, bo, bX, bp, bY, fx, bZ, bq, fy, b0, fz int32
	var b1, b2, b3, b4, br, b5, b6, bs, be, bt, bu, b7, fA, b8, b9, bf int32
	var fB, bg, fC, ca, cb, cc, bh, cd, aJ, ae, fD, ce, fE, cf, fF, cg int32
	var bv, fG, fH, fI, ch, fJ, fK, ci, aK, cj, ck, cl, cm, fL, fM, cn int32
	var fN, fO, fP, fQ, bw, fR, fS, fT, fU, bx, fV, fW, co, fX, fY, J int32
	var by, fZ, f0, bz, f1, G, f2, B, bA, cp, cq, af, cr, ag, cs, f3 int32
	var f4, f5, ct, cu, ah, cv, f6, f7, f8, cw, cx, ai, cy, f9, ga, gb int32
	var cz, cA, cB, cC, bB, gc, gd, C, bC, cD, cE, aj, cF, ak, cG, ge int32
	var gf, gg, cH, cI, al, cJ, gh, gi, gj, cK, cL, am, cM, gk, gl, gm int32
	var cN, cO, cP, cQ, cR, gn, gp, aL, gq, gr, an, cS, cT, cU, cV, gs int32
	var gt, gu, cW, cX, gv, gw, ao, cY, cZ, gx, gy, gz, c0, c1, gA, gB int32
	var H, aM, ap, K, gC, gD, Z, c2, gE, gF, aq, c3, ar, c4, c5, c6 int32
	var c7, as, c8, c9, da, db, at, dc, dd, de, df, dg, dh, gG, gH, gI int32
	var di, dj, gJ, gK, I, gL, gM, au, S, dk, dl, bi, bD, gN, gO, av int32
	var gP, aw, dm, dn, ax, do, dp, dq, dr, ay, ds, dt, du, dv, bj, dw int32
	var gQ, gR, gS, dx, dy, gT, gU, D, bE, gV, gW, T, gX, gY, aa, gZ int32
	var g0, az, U, dz, dA, dB, dC, dD, dE, g1, g2, aA, dF, g3, aB, dG int32
	var dH, dI, aC, dJ, dK, dL, dM, aD, bF, dN, dO, dP, dQ, dR, g4, g5 int32
	var g6, dS, dT, g7, g8, ab, g9, ha, aE, aF, dU, dV, dW, dX, o, dY int32
	var dZ, d0, d1, bk, l, bG, d2, d3, bH, p, d4, d5, hb, n, d6, hc int32
	var hd, d7, d8, u, d9, aN, ea, he, hf, hg, eb, ec, hh, hi, hj, ed int32
	var ee, hk, hl, hm, ef, hn, ho, hp, aO, hq, hr, hs, ht, L, hu, aP int32
	var hv, hw, hx, eg, hy, hz, eh, ei, ej, ek, hA, hB, ac, hC, el, hD int32
	var hE, hF, em, en, eo, ep, eq, er, es, et, bI, hG, eu, hH, c, v int32
	var ev, aQ, ew, hI, hJ, hK, ex, ey, hL, hM, hN, ez, eA, hO, hP, hQ int32
	var bJ, eB, hR, hS, hT, aR, hU, hV, hW, hX, N, hY, aS, hZ, h0, h1 int32
	var eC, h2, h3, eD, eE, eF, eG, O, bK, eH, eI, h4, h5, h6, aT, h7 int32
	var h8, h9, ia, P, ib, aU, ic, id, ie, eJ, ig, ih, eK, eL, eM, eN int32
	var Q, bL, eO, eP, ii, ij, ik, aV, il, im, in, io, R, ip, aW, iq int32
	var ir, is, eQ, it, iu, eR, eS, eT, eU, eV, iv, iw, ix, ad, iy, eW int32
	var eX, iz, iA, iB, eY, eZ, e0, e1, aG, e2, iC, iD, iE, e3, e4, V int32
	var W, X, Y, e5, aH, aI, e6, aX, aY, aZ, a0, e7, g, h, f, i int32
	var j, k, e8, e9, w, x, y, z, A, fa, fb, a1, a2, a3, a4, q int32
	var r, s, t, fc, fd, a5, a6, a7, a8, a9, ba, fe, ff, bb, bc, E int32
	var F, fg, fh, fi, d, e, iF, fj, iG, iH, bM, fk, bl, iI, fl, fm int32
	var iJ, iK, iL, iM, iN, iO, fn, bN int32
	var iP, iQ int64
	_, _, _, _, _, _, _ = fx, hu, hC, hY, ib, ip, iy
	fo = m.G0
	b = fo - 256
	m.G0 = b
	fp = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[58])))
	if bO == 0 {
		goto at
	}
	if bO != l0 {
		goto au
	}
	bN = 0
s:
	m.G0 = b + 256
	return bN
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bP {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP + 1
av:
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58]))) = l0
	bd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[59]))) = bd
	bm = 0
	if bd != 0 {
		goto aw
	}
	d = bm
	e = 1
a:
	iF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[58])))
	if fj == 0 {
		goto ax
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[59])))
	if d^1|base.B2i32(iH == 0) != 0 {
		bl = fj
		goto ay
	}
	bM = m.G1
	Fn6430(m, bM+56053, e, bM+2892)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[58])))
	if fk == 0 {
		goto f
	}
	bl = fk
ay:
	iI = m.G1
	*(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[58]))) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fl {
		goto f
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fm
	if fm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
f:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[58])))
	if iO != 0 {
		goto az
	}
	fn = -1
aA:
	bN = fn
	goto s
au:
	fq = m.G1
	fr = m.G6
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetString(m, fs, fq+103475)
	a = m.M
	bN = -1
	goto s
aw:
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aB:
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60]))) = bT
	if bT == 0 {
		d = bm
		e = 1
		goto a
	}
	bU = m.G1
	bV = m.Env.PyImport_AddModuleRef(m, bU+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[61]))) = bV
	if bV == 0 {
		d = bm
		e = 1
		goto a
	}
	bW = 0
	bn = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	fu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[60])))
	fv = m.Env.PyObject_SetAttrString(m, ft, bn+84169, fu)
	a = m.M
	if !(bW <= fv) {
		d = bW
		e = 1
		goto a
	}
	fw = m.G7
	bo = *(*int32)(unsafe.Add(a, uint32(fw)))
	if bo&-65536 == 51314688 {
		goto aC
	}
	bX = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bo) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bo)>>(uint(bX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp + 56058
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 46433
	bY = b + 48
	fx = m.Env.PyOS_snprintf(m, bY, int32(200), bp+68343, b+bX)
	a = m.M
	bZ = 1
	bq = 0
	fy = m.Env.PyErr_WarnEx(m, bq, bY, bZ)
	a = m.M
	if fy < bq {
		d = bq
		e = bZ
		goto a
	}
aC:
	b0 = 0
	fz = m.G1
	b1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[62]))) = b1
	if b1 == 0 {
		d = b0
		e = 1
		goto a
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, b3+104833, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[63]))) = b4
	if b4 == 0 {
		d = b2
		e = 1
		goto a
	}
	br = 0
	b5 = m.G1
	b6 = m.Env.PyUnicode_FromStringAndSize(m, b5+104833, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[64]))) = b6
	if b6 == br {
		d = br
		e = 1
		goto a
	}
	bs = 0
	be = bs
	bt = bs
	bu = bs
aD:
	b7 = m.G1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b7+442400+be))))
	b8 = fA & 63
	b9 = 0
	bf = m.Env.PyUnicode_DecodeUTF8(m, b7+442704+bt, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	if bf == b9 {
		bg = bf
		goto t
	}
	if uint32(bu) < 13 {
		bg = bf
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = fB
t:
	if bg != 0 {
		goto aE
	}
	d = 0
	e = 1
	goto a
aF:
	cc = m.G1
	bh = cc + 442704 + ca
	cd = m.Env.PyBytes_FromStringAndSize(m, bh, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[65]))) = cd
	aJ = 1
	ae = 0
	if cd == ae {
		d = ae
		e = aJ
		goto a
	}
	fD = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, bh+29, int32(110))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[66]))) = ce
	if ce == 0 {
		d = ae
		e = aJ
		goto a
	}
	fE = m.G1
	cf = m.Env.PyBytes_FromStringAndSize(m, bh+139, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[67]))) = cf
	if cf == 0 {
		d = ae
		e = aJ
		goto a
	}
	fF = m.G1
	cg = m.Env.PyBytes_FromStringAndSize(m, bh+147, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[68]))) = cg
	if cg == 0 {
		d = ae
		e = aJ
		goto a
	}
	bv = 100
aG:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG+930596+bv)))
	fI = m.Env.PyObject_Hash(m, fH)
	a = m.M
	if fI == -1 {
		d = ae
		e = aJ
		goto a
	}
	ch = bv + 4
	if ch != 412 {
		bv = ch
		goto aG
	}
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ != 0 {
		goto g
	}
	fK = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	ci = 1
	aK = m.Env.PyTuple_Pack(m, ci, b)
	a = m.M
	if aK == 0 {
		goto aH
	}
	cj = m.G1
	ck = Fn6416(m, 0, cj+771424, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[69]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cl {
		cn = ck
		goto aI
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cm
	if cm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aJ:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[69])))
	cn = fM
aI:
	if cn != 0 {
		goto u
	}
aH:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto u
	}
	d = ci
	e = 1
	goto a
aE:
	fC = m.G1
	*(*int32)(unsafe.Add(a, uint32(fC+930596+be+100))) = bg
	ca = bt + b8
	cb = bu + 1
	if cb != 74 {
		be = be + 4
		bt = ca
		bu = cb
		goto aD
	}
	goto aF
g:
	fi = 1
	d = fi
	e = fi
	goto a
u:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO != 0 {
		goto g
	}
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[70])))
	if fQ == 0 {
		goto aK
	}
	bw = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[58])))
	fS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	fT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
	fU = m.Env.PyObject_SetAttr(m, fR, fS, fT)
	a = m.M
	if fU < 0 {
		goto g
	}
aK:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	fV = m.G1
	fW = m.Env.PyDict_GetItemString(m, bx, fV+56058)
	a = m.M
	if fW != 0 {
		goto aL
	}
	co = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
	fY = m.Env.PyDict_SetItemString(m, bx, co+56058, fX)
	a = m.M
	if fY < 0 {
		goto g
	}
aL:
	J = m.G1
	by = m.G11
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73]))) = by
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))) = by
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[75]))) = by
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76]))) = J + 930988
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77]))) = J + 930956
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78]))) = J + 930936
	fZ = Fn6417(m)
	a = m.M
	if fZ < 0 {
		goto g
	}
	f0 = Fn6418(m)
	a = m.M
	if f0 < 0 {
		goto g
	}
	bz = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	iP = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iP
	G = 1
	f2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[81])))
	B = Fn6419(m, f2, b+48)
	a = m.M
	if B == 0 {
		d = G
		e = 3
		goto a
	}
	bA = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[82])))
	cq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[80])))
	af = 3
	cr = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	ag = Fn6420(m, B, cr)
	a = m.M
	if ag == 0 {
		aH = af
		aI = B
		goto i
	}
	cs = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[59])))
	f5 = m.Env.PyDict_SetItem(m, f4, cr, ag)
	a = m.M
	if f5 < cs {
		V = ag
		W = af
		X = B
		Y = cs
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ah = Fn6420(m, B, cq)
	a = m.M
	if ah == 0 {
		aH = af
		aI = B
		goto i
	}
	cv = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[59])))
	f8 = m.Env.PyDict_SetItem(m, f7, cq, ah)
	a = m.M
	if f8 < cv {
		V = ah
		W = af
		X = B
		Y = cv
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	ai = Fn6420(m, B, cp)
	a = m.M
	if ai == 0 {
		aH = af
		aI = B
		goto i
	}
	cy = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[59])))
	gb = m.Env.PyDict_SetItem(m, ga, cp, ai)
	a = m.M
	if gb < cy {
		V = ai
		W = af
		X = B
		Y = cy
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bB = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gc
	iQ = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iQ
	gd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[85])))
	C = Fn6419(m, gd, b+48)
	a = m.M
	if C != 0 {
		goto aM
	}
	d = G
	e = 4
	goto a
e:
	fg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fg {
		d = G
		e = E
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fh
	if fh != 0 {
		d = G
		e = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = G
	e = E
	goto a
k:
	if bc == 0 {
		d = G
		e = bb
		goto a
	}
	E = bb
	F = bc
	goto e
n:
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		bb = a8
		bc = a9
		goto k
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		bb = a8
		bc = a9
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bb = a8
	bc = a9
	goto k
l:
	if a7 == 0 {
		bb = a5
		bc = a6
		goto k
	}
	a8 = a5
	a9 = a6
	ba = a7
	goto n
c:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		a5 = q
		a6 = r
		a7 = s
		goto l
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	if fd != 0 {
		a5 = q
		a6 = r
		a7 = s
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	a5 = q
	a6 = r
	a7 = s
	goto l
m:
	if a4 == 0 {
		a5 = a1
		a6 = a2
		a7 = a3
		goto l
	}
	q = a1
	r = a2
	s = a3
	t = a4
	goto c
d:
	fa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fa {
		a1 = x
		a2 = y
		a3 = z
		a4 = A
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fb
	if fb != 0 {
		a1 = x
		a2 = y
		a3 = z
		a4 = A
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	goto m
b:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		a1 = h
		a2 = i
		a3 = j
		a4 = k
		goto m
	}
	w = g
	x = h
	y = i
	z = j
	A = k
	goto d
j:
	e7 = 0
	g = e7
	h = aX
	f = aY
	i = aZ
	j = a0
	k = e7
	goto b
i:
	e6 = 0
	aX = aH
	aY = aI
	aZ = e6
	a0 = e6
	goto j
h:
	e5 = 0
	g = V
	h = W
	f = X
	i = Y
	j = e5
	k = e5
	goto b
aM:
	bC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[86])))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	aj = 4
	cF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[83])))
	ak = Fn6420(m, C, cF)
	a = m.M
	if ak == 0 {
		aH = aj
		aI = C
		goto i
	}
	cG = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[59])))
	gg = m.Env.PyDict_SetItem(m, gf, cF, ak)
	a = m.M
	if gg < cG {
		V = ak
		W = aj
		X = C
		Y = cG
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto A
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = Fn6420(m, C, cE)
	a = m.M
	if al == 0 {
		aH = aj
		aI = C
		goto i
	}
	cJ = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[59])))
	gj = m.Env.PyDict_SetItem(m, gi, cE, al)
	a = m.M
	if gj < cJ {
		V = al
		W = aj
		X = C
		Y = cJ
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	am = Fn6420(m, C, cD)
	a = m.M
	if am == 0 {
		aH = aj
		aI = C
		goto i
	}
	cM = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[59])))
	gm = m.Env.PyDict_SetItem(m, gl, cD, am)
	a = m.M
	if gm < cM {
		V = am
		W = aj
		X = C
		Y = cM
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cR = 6
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[84])))
	aL = Fn6421(m, gp)
	a = m.M
	if aL == 0 {
		d = G
		e = cR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	an = Fn6422(m, aL, b+52, -2147483647)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
E:
	if an == 0 {
		d = G
		e = cR
		goto a
	}
	cU = 0
	cV = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[59])))
	gt = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[87])))
	gu = m.Env.PyDict_SetItem(m, gs, gt, an)
	a = m.M
	if !(cU <= gu) {
		aX = 6
		aY = an
		aZ = cU
		a0 = 0
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[83])))
	ao = Fn6421(m, gw)
	a = m.M
	if ao == 0 {
		d = G
		e = 9
		goto a
	}
	cY = 0
	cZ = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[59])))
	gy = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[88])))
	gz = m.Env.PyDict_SetItem(m, gx, gy, ao)
	a = m.M
	if !(cY <= gz) {
		aX = 9
		aY = ao
		aZ = cY
		a0 = 0
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c0 {
		goto G
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c1
	if c1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[80])))
	H = Fn6421(m, gB)
	a = m.M
	if H == 0 {
		d = G
		e = 10
		goto a
	}
	aM = 0
	ap = 10
	K = m.Env.PyList_New(m, aM)
	a = m.M
	if K == 0 {
		V = aM
		W = ap
		X = H
		Y = 0
		goto h
	}
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[79])))
	Z = Fn6421(m, gD)
	a = m.M
	if Z == 0 {
		c2 = 0
		g = aM
		h = ap
		f = H
		i = c2
		j = c2
		k = K
		goto b
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[83])))
	aq = Fn6421(m, gF)
	a = m.M
	if aq == 0 {
		c3 = 0
		g = Z
		h = ap
		f = H
		i = c3
		j = c3
		k = K
		goto b
	}
	ar = Fn6423(m, Z, aq)
	a = m.M
	if ar == 0 {
		g = Z
		h = ap
		f = H
		i = 0
		j = aq
		k = K
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto H
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	as = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if as == 0 {
		g = aM
		h = ap
		f = H
		i = ar
		j = 0
		k = K
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	at = Fn6423(m, H, as)
	a = m.M
	if at == 0 {
		dc = 0
		g = aM
		h = ap
		f = H
		i = dc
		j = as
		k = dc
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto L
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	dh = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[59])))
	gH = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[89])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, at)
	a = m.M
	if !(0 <= gI) {
		E = 10
		F = at
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[80])))
	I = Fn6421(m, gK)
	a = m.M
	if I == 0 {
		d = G
		e = 11
		goto a
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[83])))
	au = Fn6421(m, gM)
	a = m.M
	if au == 0 {
		E = 11
		F = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	S = Fn6424(m, b+48, 1)
	a = m.M
	if S == 0 {
		a8 = 11
		a9 = I
		ba = au
		goto n
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		goto O
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dl
	if dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	bi = 0
	bD = 11
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[79])))
	av = Fn6421(m, gO)
	a = m.M
	if av == bi {
		V = bi
		W = bD
		X = S
		Y = I
		goto h
	}
	gP = m.G5
	aw = Fn6423(m, av, gP)
	a = m.M
	if aw == 0 {
		g = bi
		h = bD
		f = S
		i = I
		j = av
		k = 0
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dn
	if dn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	ax = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if ax == 0 {
		g = bi
		h = bD
		f = S
		i = I
		j = 0
		k = aw
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dq {
		goto R
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr
	if dr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	ay = Fn6423(m, I, ax)
	a = m.M
	if ay == 0 {
		a8 = 11
		a9 = I
		ba = ax
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ds {
		goto S
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dt
	if dt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	bj = 0
	dw = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[59])))
	gR = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[90])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, ay)
	a = m.M
	if !(bj <= gS) {
		q = 11
		r = bj
		s = 0
		t = ay
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dx {
		goto U
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dy
	if dy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[80])))
	D = Fn6421(m, gU)
	a = m.M
	if D == 0 {
		d = 1
		e = 14
		goto a
	}
	bE = 14
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[88])))
	T = Fn6421(m, gW)
	a = m.M
	if T == 0 {
		q = bE
		r = bj
		s = 0
		t = D
		goto c
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[89])))
	aa = Fn6421(m, gY)
	a = m.M
	if aa == 0 {
		q = bE
		r = bj
		s = T
		t = D
		goto c
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[90])))
	az = Fn6421(m, g0)
	a = m.M
	if az == 0 {
		q = bE
		r = aa
		s = T
		t = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = Fn6424(m, b+48, 3)
	a = m.M
	if U == 0 {
		g = 0
		h = 14
		f = az
		i = aa
		j = T
		k = D
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dz {
		goto V
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	if dA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	dB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dB {
		goto W
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dC
	if dC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	dD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dD {
		goto X
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dE
	if dE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
X:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[79])))
	aA = Fn6421(m, g2)
	a = m.M
	if aA == 0 {
		dF = 0
		w = U
		x = 14
		y = dF
		z = dF
		A = D
		goto d
	}
	g3 = m.G5
	aB = Fn6423(m, aA, g3)
	a = m.M
	if aB == 0 {
		dG = 0
		g = U
		h = 14
		f = aA
		i = dG
		j = dG
		k = D
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto Y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dI
	if dI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	aC = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aC == 0 {
		w = U
		x = 14
		y = aB
		z = 0
		A = D
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto Z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto aa
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aa:
	aD = Fn6423(m, D, aC)
	a = m.M
	if aD == 0 {
		bF = 0
		g = bF
		h = 14
		f = aC
		i = bF
		j = bF
		k = D
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dN {
		goto ab
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dO
	if dO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	dP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dP {
		goto ac
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dQ
	if dQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ac:
	dR = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[59])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[91])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, aD)
	a = m.M
	if !(0 <= g6) {
		E = 14
		F = aD
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dS {
		goto ad
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dT
	if dT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ad:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[86])))
	ab = Fn6421(m, g8)
	a = m.M
	if ab == 0 {
		d = 1
		e = 17
		goto a
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[87])))
	aE = Fn6421(m, ha)
	a = m.M
	if aE == 0 {
		E = 17
		F = ab
		goto e
	}
	aF = Fn6423(m, ab, aE)
	a = m.M
	if aF == 0 {
		aX = 17
		aY = aE
		aZ = ab
		a0 = 0
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	dW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dW {
		goto af
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX
	if dX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	o = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if o == 0 {
		dY = 0
		q = 17
		r = dY
		s = dY
		t = aF
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dZ {
		goto ag
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d0
	if d0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d1 + 1
aN:
	bk = 17
	l = Fn6425(m, o)
	a = m.M
	if l == 0 {
		bG = 0
		g = bG
		h = bk
		f = o
		i = bG
		j = bG
		k = o
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	bH = 0
	p = Fn6426(m, l)
	a = m.M
	if p == bH {
		aX = bk
		aY = o
		aZ = l
		a0 = bH
		goto j
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[92])))
	hb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[93])))
	n = Fn6427(m, p, l, d5, d5, hb)
	a = m.M
	if n == 0 {
		g = 0
		h = bk
		f = o
		i = l
		j = bH
		k = p
		goto b
	}
	if l == o {
		goto aO
	}
	d6 = 0
	hc = m.G1
	hd = m.Env.PyDict_SetItemString(m, n, hc+84701, o)
	a = m.M
	if hd < d6 {
		g = n
		h = bk
		f = o
		i = l
		j = d6
		k = p
		goto b
	}
aO:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto ai
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		w = n
		x = 18
		y = l
		z = 0
		A = p
		goto d
	}
	d9 = 0
	aN = 18
	ea = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[94])))
	hf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[91])))
	hg = m.Env.PyDict_SetItem(m, u, he, hf)
	a = m.M
	if hg < d9 {
		g = n
		h = aN
		f = u
		i = l
		j = d9
		k = p
		goto b
	}
	eb = 0
	ec = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[95])))
	hi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[96])))
	hj = m.Env.PyDict_SetItem(m, u, hh, hi)
	a = m.M
	if hj < eb {
		g = n
		h = aN
		f = u
		i = l
		j = eb
		k = p
		goto b
	}
	ed = 0
	ee = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[97])))
	hl = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[98])))
	hm = m.Env.PyDict_SetItem(m, u, hk, hl)
	a = m.M
	if hm < ed {
		g = n
		h = aN
		f = u
		i = l
		j = ed
		k = p
		goto b
	}
	ef = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[99])))
	ho = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[91])))
	hp = m.Env.PyDict_SetItem(m, u, hn, ho)
	a = m.M
	if !(0 <= hp) {
		g = n
		h = aN
		f = u
		i = l
		j = 0
		k = p
		goto b
	}
	aO = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[100])))
	hr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	hs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[59])))
	ht = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[101])))
	L = Fn6428(m, aO+771360, hq, hr, hs, ht)
	a = m.M
	if L == 0 {
		g = n
		h = aN
		f = u
		i = l
		j = 0
		k = p
		goto b
	}
	hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = u
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
	if aP == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	hv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G11
	hx = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[102])))
	if hv != hw {
		goto aP
	}
	hy = m.Env.PyDict_SetItem(m, n, eg, L)
	a = m.M
	eh = hy
aQ:
	if 0 <= eh {
		goto aR
	}
	w = n
	x = 18
	y = l
	z = L
	A = p
	goto d
aP:
	hz = m.Env.PyObject_SetItem(m, n, eg, L)
	a = m.M
	eh = hz
	goto aQ
aR:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aj
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	ek = 17
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[92])))
	ac = Fn6429(m, p, hB, l, n)
	a = m.M
	if ac == 0 {
		w = n
		x = ek
		y = l
		z = 0
		A = p
		goto d
	}
	hC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	el = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[59])))
	hE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[92])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, ac)
	a = m.M
	if hF < 0 {
		w = n
		x = ek
		y = l
		z = ac
		A = p
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	eo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eo {
		goto al
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eq {
		goto am
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	bI = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[62])))
	eu = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	hH = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93])))
	c = Fn6427(m, 0, hG, eu, eu, hH)
	a = m.M
	if c == 0 {
		d = 1
		e = 21
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		E = 22
		F = c
		goto e
	}
	ev = 0
	aQ = 22
	ew = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[104])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[105])))
	hK = m.Env.PyDict_SetItem(m, v, hI, hJ)
	a = m.M
	if hK < ev {
		q = aQ
		r = c
		s = ev
		t = v
		goto c
	}
	ex = 0
	ey = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[95])))
	hM = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[96])))
	hN = m.Env.PyDict_SetItem(m, v, hL, hM)
	a = m.M
	if hN < ex {
		q = aQ
		r = c
		s = ex
		t = v
		goto c
	}
	ez = 0
	eA = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[97])))
	hP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[98])))
	hQ = m.Env.PyDict_SetItem(m, v, hO, hP)
	a = m.M
	if hQ < ez {
		q = aQ
		r = c
		s = ez
		t = v
		goto c
	}
	bJ = 0
	eB = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[99])))
	hS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[106])))
	hT = m.Env.PyDict_SetItem(m, v, hR, hS)
	a = m.M
	if hT < bJ {
		q = aQ
		r = c
		s = bJ
		t = v
		goto c
	}
	aR = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	hV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[93])))
	hW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	hX = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[108])))
	N = Fn6428(m, aR+771376, hU, hV, hW, hX)
	a = m.M
	if N == 0 {
		q = aQ
		r = c
		s = bJ
		t = v
		goto c
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = v
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
	if aS == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h0 = m.G11
	h1 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[109])))
	if hZ != h0 {
		goto aS
	}
	h2 = m.Env.PyDict_SetItem(m, c, eC, N)
	a = m.M
	eD = h2
aT:
	eE = 0
	if eE <= eD {
		goto aU
	}
	w = N
	x = 22
	y = c
	z = 0
	A = eE
	goto d
aS:
	h3 = m.Env.PyObject_SetItem(m, c, eC, N)
	a = m.M
	eD = h3
	goto aT
aU:
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		E = 27
		F = c
		goto e
	}
	bK = 0
	eH = 27
	eI = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[99])))
	h5 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[110])))
	h6 = m.Env.PyDict_SetItem(m, O, h4, h5)
	a = m.M
	if !(bK <= h6) {
		w = O
		x = eH
		y = c
		z = bK
		A = 0
		goto d
	}
	aT = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[111])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[93])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[59])))
	ia = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[112])))
	P = Fn6428(m, aT+771392, h7, h8, h9, ia)
	a = m.M
	if P == 0 {
		w = O
		x = eH
		y = c
		z = bK
		A = 0
		goto d
	}
	ib = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = O
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aU {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU + 1
	if aU == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = m.G11
	ie = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[113])))
	if ic != id {
		goto aV
	}
	ig = m.Env.PyDict_SetItem(m, c, eJ, P)
	a = m.M
	eK = ig
aW:
	eL = 0
	if eL <= eK {
		goto aX
	}
	q = 27
	r = c
	s = eL
	t = P
	goto c
aV:
	ih = m.Env.PyObject_SetItem(m, c, eJ, P)
	a = m.M
	eK = ih
	goto aW
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eM {
		goto ap
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eN
	if eN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ap:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		E = 31
		F = c
		goto e
	}
	bL = 0
	eO = 31
	eP = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[99])))
	ij = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[114])))
	ik = m.Env.PyDict_SetItem(m, Q, ii, ij)
	a = m.M
	if ik < bL {
		q = eO
		r = c
		s = bL
		t = Q
		goto c
	}
	aV = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[115])))
	im = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[93])))
	in = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
	io = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[116])))
	R = Fn6428(m, aV+771408, il, im, in, io)
	a = m.M
	if R == 0 {
		q = eO
		r = c
		s = bL
		t = Q
		goto c
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aW {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW + 1
	if aW == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ir = m.G11
	is = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[117])))
	if iq != ir {
		goto aY
	}
	it = m.Env.PyDict_SetItem(m, c, eQ, R)
	a = m.M
	eR = it
aZ:
	eS = 0
	if eS <= eR {
		goto a0
	}
	w = R
	x = 31
	y = c
	z = 0
	A = eS
	goto d
aY:
	iu = m.Env.PyObject_SetItem(m, c, eQ, R)
	a = m.M
	eR = iu
	goto aZ
a0:
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto aq
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	eV = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[62])))
	iw = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[103])))
	ix = m.G8
	ad = Fn6429(m, ix, iw, iv, c)
	a = m.M
	if ad == 0 {
		E = 21
		F = c
		goto e
	}
	iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	eW = 0
	eX = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[59])))
	iA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[103])))
	iB = m.Env.PyDict_SetItem(m, iz, iA, ad)
	a = m.M
	if !(eW <= iB) {
		w = ad
		x = 21
		y = c
		z = 0
		A = eW
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eY {
		goto ar
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eZ
	if eZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto as
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	if e1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		goto g
	}
	e2 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[59])))
	iD = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[118])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, aG)
	a = m.M
	if !(0 <= iE) {
		E = 1
		F = aG
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e3 {
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e4
	if e4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto f
ax:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ != 0 {
		goto f
	}
	iK = m.G1
	iL = m.G3
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	m.Env.PyErr_SetString(m, iM, iK+56053)
	a = m.M
	goto f
az:
	fn = 0
	goto aA
}
func Fn7208(m *base.Module, l0 int32) int32 {
	a := m.M
	var fi, g, fj, bn, fk, fl, fm, bo, bp, aB, aN, bq, br, bs, bt, bu int32
	var bv, aO, fn, fo, fp, fq, aP, bw, aQ, bx, fr, by, aR, fs, bz, ft int32
	var bA, bB, bC, bD, bE, bF, bG, aS, p, aj, bH, bI, aT, fu, fv, L int32
	var aC, D, fw, fx, bJ, bK, fy, bL, bM, aU, ak, fz, fA, aV, aD, aW int32
	var aX, aE, aF, aY, aG, aZ, a0, fB, fC, bN, bO, aH, fD, aI, bP, bQ int32
	var fE, bR, bS, fF, al, bT, fG, bU, fH, bV, fI, bW, fJ, bX, bY, bZ int32
	var a1, a2, a3, fK, fL, fM, b0, fN, b1, fO, b2, fP, b3, fQ, am, an int32
	var b4, b5, b6, b7, b8, fR, b9, fS, fT, fU, ca, ao, cb, cc, cd, ce int32
	var fV, fW, a4, fX, fY, fZ, cf, cg, ch, ci, cj, ck, cl, f0, f1, f2 int32
	var f3, f4, a5, f5, f6, f7, f8, a6, f9, ga, cm, gb, gc, y, a7, gd int32
	var ge, gf, gg, gh, gi, cn, gj, N, gk, E, co, gl, cp, O, cq, gm int32
	var gn, gp, cr, cs, ct, cu, cv, gq, gr, F, cw, gs, cx, P, cy, gt int32
	var gu, gv, cz, cA, cB, cC, aJ, gw, gx, gy, gz, q, a8, cD, cE, Q int32
	var cF, R, cG, gA, gB, gC, cH, cI, S, cJ, gD, gE, gF, cK, cL, T int32
	var cM, gG, gH, gI, cN, cO, cP, cQ, a9, gJ, gK, gL, u, cR, cS, aK int32
	var cT, U, cU, gM, gN, gO, cV, cW, V, cX, gP, gQ, gR, cY, cZ, c0 int32
	var c1, c2, gS, gT, G, c3, gU, c4, W, c5, gV, gW, gX, c6, c7, c8 int32
	var c9, ba, gY, gZ, g0, v, da, db, aL, dc, X, dd, g1, g2, g3, de int32
	var df, Y, dg, g4, g5, g6, dh, di, dj, dk, ap, g7, g8, g9, ha, l int32
	var aq, dl, dm, dn, do, w, dp, Z, dq, hb, hc, hd, dr, ds, aa, dt int32
	var he, hf, hg, du, dv, ab, dw, hh, hi, hj, dx, dy, ac, dz, hk, hl int32
	var hm, dA, dB, ad, dC, hn, ho, hp, dD, dE, dF, dG, dH, hq, hr, H int32
	var dI, hs, dJ, ae, dK, ht, hu, hv, dL, dM, dN, dO, dP, hw, hx, b int32
	var I, n, dQ, dR, hy, hz, hA, dS, dT, hB, hC, hD, dU, dV, hE, hF int32
	var hG, dW, dX, hH, hI, hJ, bb, ar, hK, hL, hM, hN, x, hO, hP, bc int32
	var dY, as, hQ, hR, hS, dZ, hT, hU, d0, d1, d2, d3, af, r, d4, d5 int32
	var hV, hW, hX, d6, d7, hY, hZ, h0, d8, d9, h1, h2, h3, bd, at, h4 int32
	var h5, h6, h7, z, h8, au, h9, ia, ib, ea, ic, id, eb, ec, ed, ee int32
	var J, o, ef, eg, ie, ig, ih, eh, ei, ii, ij, ik, ej, ek, il, im int32
	var in, be, el, io, ip, iq, av, ir, is, it, iu, A, iv, aw, iw, ix int32
	var iy, em, iz, iA, en, eo, ep, eq, ag, s, er, es, iB, iC, iD, et int32
	var eu, iE, iF, iG, bf, ev, iH, iI, iJ, ax, iK, iL, iM, iN, B, iO int32
	var ay, iP, iQ, iR, ew, iS, iT, ex, ey, ez, eA, ah, t, eB, eC, iU int32
	var iV, iW, eD, eE, iX, iY, iZ, bg, eF, i0, i1, i2, az, i3, i4, i5 int32
	var i6, C, i7, aA, i8, i9, ja, eG, jb, jc, eH, eI, eJ, eK, eL, eM int32
	var jd, je, K, jf, eN, eO, jg, jh, ji, eP, eQ, eR, eS, ai, eT, eU int32
	var jj, jk, jl, eV, eW, j, k, eX, eY, eZ, f, c, d, e, e0, e1 int32
	var e2, e3, e4, e5, e6, bh, bi, e7, e8, jm, jn, jo, bj, bk, e9, fa int32
	var fb, fc, h, i, jp, fd, jq, jr, bl, fe, aM, js, ff, fg, jt, ju int32
	var jv, jw, jx, jy, fh, bm int32
	var jz int64
	_, _, _, _, _, _, _ = fr, hO, h8, iv, iO, i7, jf
	fi = m.G0
	g = fi - 256
	m.G0 = g
	fj = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[119])))
	if bn == 0 {
		goto ad
	}
	if bn != l0 {
		goto ae
	}
	bm = 0
n:
	m.G0 = g + 256
	return bm
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bo + 1
af:
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[119]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[120]))) = aB
	aN = 0
	if aB != 0 {
		goto ag
	}
	h = aN
	i = 1
b:
	jp = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[119])))
	if fd == 0 {
		goto ah
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[120])))
	if h^1|base.B2i32(jr == 0) != 0 {
		aM = fd
		goto ai
	}
	bl = m.G1
	Fn7221(m, bl+15799, i, bl+1444)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
	if fe == 0 {
		goto e
	}
	aM = fe
ai:
	js = m.G1
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[119]))) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto e
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
e:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[119])))
	if jy != 0 {
		goto aj
	}
	fh = -1
ak:
	bm = fh
	goto n
ae:
	fk = m.G1
	fl = m.G6
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	m.Env.PyErr_SetString(m, fm, fk+100251)
	a = m.M
	bm = -1
	goto n
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bq + 1
al:
	br = m.G1
	bs = m.Env.PyImport_AddModuleRef(m, br+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[121]))) = bs
	if bs == 0 {
		h = aN
		i = 1
		goto b
	}
	bt = m.G1
	bu = m.Env.PyImport_AddModuleRef(m, bt+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[122]))) = bu
	if bu == 0 {
		h = aN
		i = 1
		goto b
	}
	bv = 0
	aO = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[119])))
	fo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121])))
	fp = m.Env.PyObject_SetAttrString(m, fn, aO+84169, fo)
	a = m.M
	if !(bv <= fp) {
		h = bv
		i = 1
		goto b
	}
	fq = m.G7
	aP = *(*int32)(unsafe.Add(a, uint32(fq)))
	if aP&-65536 == 51314688 {
		goto am
	}
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(aP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(aP)>>(uint(bw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aQ + 15804
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aQ + 46433
	bx = g + 48
	fr = m.Env.PyOS_snprintf(m, bx, int32(200), aQ+68343, g+bw)
	a = m.M
	by = 1
	aR = 0
	fs = m.Env.PyErr_WarnEx(m, aR, bx, by)
	a = m.M
	if fs < aR {
		h = aR
		i = by
		goto b
	}
am:
	bz = 0
	ft = m.G1
	bA = m.Env.PyTuple_New(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[123]))) = bA
	if bA == 0 {
		h = bz
		i = 1
		goto b
	}
	bB = 0
	bC = m.G1
	bD = m.Env.PyBytes_FromStringAndSize(m, bC+104833, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[124]))) = bD
	if bD == 0 {
		h = bB
		i = 1
		goto b
	}
	bE = 0
	bF = m.G1
	bG = m.Env.PyUnicode_FromStringAndSize(m, bF+104833, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[125]))) = bG
	if bG == 0 {
		h = bE
		i = 1
		goto b
	}
	aS = 0
	p = m.Env.PyBytes_FromStringAndSize(m, aS, int32(1361))
	a = m.M
	if p == aS {
		h = aS
		i = 1
		goto b
	}
	aj = p + 16
	bH = 0
	bI = bH
	aT = bH
an:
	fu = m.G1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+454992+aT))))
	L = bI
	aC = fv | 65280
	D = aT + 1
ao:
	if aC&1 == 0 {
		goto ap
	}
	fw = m.G1
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw+454992+D))))
	*(*uint8)(unsafe.Add(a, uint32(aj+L))) = uint8(fx)
	bJ = 1
	aE = L + bJ
	aF = D + bJ
aq:
	if 1361 <= uint32(aE) {
		goto ar
	}
	if aC&512 == 0 {
		bI = aE
		aT = aF
		goto an
	}
	L = aE
	aC = int32(uint32(aC) >> 1)
	D = aF
	goto ao
ar:
	if aF != 866 {
		goto as
	}
	aY = 0
	aG = aY
	aZ = aY
	a0 = aY
at:
	fB = m.G1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+454608+aG))))
	bN = fC & 63
	bO = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, aj+aZ, bN, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aH
	if aH == bO {
		aI = aH
		goto o
	}
	if uint32(a0) < 10 {
		aI = aH
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aI = fD
o:
	if aI != 0 {
		goto au
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	h = 0
	i = 1
	goto b
ap:
	bK = D + 2
	fy = m.G1
	bL = fy + 454992 + D
	bM = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	aU = bM & 255
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bL+1))))
	if bM <= -1 {
		goto av
	}
	aV = bK
	aD = ak
	aW = aU
q:
	aX = aD + 3
	if aX == 0 {
		goto aw
	}
	base.MemoryCopy(m, aj+L, aj+(L-(aW+aD))+-3, aX)
aw:
	aE = aX + L
	aF = aV
	goto aq
av:
	if !(base.I32_extend8_s(ak) < 0) {
		aV = bK
		aD = ak & 31
		aW = ak<<2&384 + aU
		goto q
	}
	fz = m.G1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+454992+D+2))))
	aV = D + 3
	aD = fA
	aW = ak<<7&16256 + aU
	goto q
r:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = fb
	i = fc
	goto b
as:
	jm = m.G1
	jn = m.G6
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.Env.PyErr_SetString(m, jo, jm+67512)
	a = m.M
	bj = 1
	bk = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e9 {
		h = bk
		i = bj
		goto b
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fa
	if fa != 0 {
		h = bk
		i = bj
		goto b
	}
	fb = bk
	fc = bj
	goto r
ax:
	fF = m.G1
	al = aj + bR
	bT = m.Env.PyBytes_FromStringAndSize(m, al, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[126]))) = bT
	if bT == 0 {
		goto f
	}
	fG = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, al+93, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[127]))) = bU
	if bU == 0 {
		goto f
	}
	fH = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, al+154, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[128]))) = bV
	if bV == 0 {
		goto f
	}
	fI = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, al+166, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[129]))) = bW
	if bW == 0 {
		goto f
	}
	fJ = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, al+175, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[130]))) = bX
	if bX == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	a1 = 140
ay:
	a2 = 1
	a3 = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK+936084+a1)))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		h = a3
		i = a2
		goto b
	}
	b0 = a1 + 4
	if b0 != 544 {
		a1 = b0
		goto ay
	}
	fN = m.G1
	b1 = m.Env.PyLong_FromLong(m, int32(204))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[131]))) = b1
	if b1 == 0 {
		h = a3
		i = a2
		goto b
	}
	fO = m.G1
	b2 = m.Env.PyLong_FromLong(m, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[132]))) = b2
	if b2 == 0 {
		h = a3
		i = a2
		goto b
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP != 0 {
		goto d
	}
	b3 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if b3 == 0 {
		goto g
	}
	fQ = m.G1
	am = m.Env.PyUnicode_FromStringAndSize(m, fQ+94257, int32(9))
	a = m.M
	if am == 0 {
		goto g
	}
	an = m.Env.PyObject_GetItem(m, b3, am)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		goto g
	}
	b6 = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	if b6 == -1 {
		goto g
	}
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[133]))) = b6
az:
	fU = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = fU
	ca = 1
	ao = m.Env.PyTuple_Pack(m, ca, g)
	a = m.M
	if ao == 0 {
		goto aA
	}
	cb = m.G1
	cc = Fn7209(m, 0, cb+784768, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[134]))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cd {
		a4 = cc
		goto aB
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	if ce != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[134])))
	a4 = fW
aB:
	if a4 != 0 {
		cf = a4
		goto v
	}
aA:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aD
	}
	h = ca
	i = 1
	goto b
au:
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(fE+936084+aG+140))) = aI
	bR = aZ + bN
	bS = a0 + 1
	if bS != 96 {
		aG = aG + 4
		aZ = bR
		a0 = bS
		goto at
	}
	goto ax
f:
	bh = 1
	bi = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		h = bi
		i = bh
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 == 0 {
		fb = bi
		fc = bh
		goto r
	}
	h = bi
	i = bh
	goto b
d:
	e6 = 1
	h = e6
	i = e6
	goto b
g:
	b9 = 1
	fS = m.G1
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[133]))) = b9
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto az
	}
	h = b9
	i = 1
	goto b
v:
	cg = m.G1
	ch = 0
	ci = Fn7209(m, cf, cg+784856, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[135]))) = ci
	if ci == ch {
		goto aE
	}
	cj = m.G1
	ck = 0
	cl = Fn7209(m, ck, cj+784876, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[136]))) = cl
	if cl != 0 {
		goto aF
	}
aE:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 != 0 {
		goto d
	}
aF:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		goto d
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[137])))
	if f4 == 0 {
		goto aG
	}
	a5 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[119])))
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[138])))
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[139])))
	f8 = m.Env.PyObject_SetAttr(m, f5, f6, f7)
	a = m.M
	if f8 < 0 {
		goto d
	}
aG:
	a6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a6 == 0 {
		goto d
	}
	f9 = m.G1
	ga = m.Env.PyDict_GetItemString(m, a6, f9+15804)
	a = m.M
	if ga != 0 {
		goto aH
	}
	cm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[119])))
	gc = m.Env.PyDict_SetItemString(m, a6, cm+15804, gb)
	a = m.M
	if gc < 0 {
		goto d
	}
aH:
	y = m.G1
	a7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140]))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141]))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142]))) = a7
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143]))) = y + 936592
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144]))) = y + 936508
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145]))) = y + 936496
	gd = Fn7210(m)
	a = m.M
	if gd < 0 {
		goto d
	}
	ge = Fn7211(m)
	a = m.M
	if ge < 0 {
		goto d
	}
	gf = Fn7212(m)
	a = m.M
	if gf < 0 {
		goto d
	}
	gg = Fn7213(m)
	a = m.M
	if gg < 0 {
		goto d
	}
	gh = Fn7214(m)
	a = m.M
	if gh < 0 {
		goto d
	}
	gi = Fn7215(m)
	a = m.M
	if gi < 0 {
		goto d
	}
	cn = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gj
	N = 1
	gk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[147])))
	E = Fn7216(m, gk, g+48, N)
	a = m.M
	if E != 0 {
		goto aI
	}
	h = N
	i = 3
	goto b
aD:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[134])))
	cf = fZ
	goto v
aI:
	co = 3
	gl = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[146])))
	O = Fn7217(m, E, cp)
	a = m.M
	if O == 0 {
		j = E
		k = co
		goto c
	}
	cq = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[120])))
	gp = m.Env.PyDict_SetItem(m, gn, cp, O)
	a = m.M
	if gp < cq {
		f = E
		c = co
		d = cq
		e = O
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	ct = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	cv = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[149])))
	F = Fn7216(m, gr, g+48, 1)
	a = m.M
	if F != 0 {
		goto aJ
	}
	h = 1
	i = 4
	goto b
a:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e0 {
		goto y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e1
	if e1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if e == 0 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto h
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		h = N
		i = c
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		h = N
		i = c
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		h = N
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = N
	i = c
	goto b
z:
	f = eX
	c = eY
	d = eZ
	e = 0
	goto a
c:
	eX = j
	eY = k
	eZ = 0
	goto z
aJ:
	cw = 4
	gs = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[148])))
	P = Fn7217(m, F, cx)
	a = m.M
	if P == 0 {
		j = F
		k = cw
		goto c
	}
	cy = 0
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[120])))
	gv = m.Env.PyDict_SetItem(m, gu, cx, P)
	a = m.M
	if gv < cy {
		f = F
		c = cw
		d = cy
		e = P
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	cB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	aJ = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[153])))
	q = Fn7216(m, gz, g+48, 3)
	a = m.M
	if q == 0 {
		h = 1
		i = 6
		goto b
	}
	a8 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[152])))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[151])))
	Q = 6
	cF = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[150])))
	R = Fn7217(m, q, cF)
	a = m.M
	if R == 0 {
		j = q
		k = Q
		goto c
	}
	cG = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[120])))
	gC = m.Env.PyDict_SetItem(m, gB, cF, R)
	a = m.M
	if gC < cG {
		f = q
		c = Q
		d = cG
		e = R
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cH {
		goto C
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cI
	if cI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	S = Fn7217(m, q, cE)
	a = m.M
	if S == 0 {
		j = q
		k = Q
		goto c
	}
	cJ = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[120])))
	gF = m.Env.PyDict_SetItem(m, gE, cE, S)
	a = m.M
	if gF < cJ {
		f = q
		c = Q
		d = cJ
		e = S
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	T = Fn7217(m, q, cD)
	a = m.M
	if T == 0 {
		j = q
		k = Q
		goto c
	}
	cM = 0
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[120])))
	gI = m.Env.PyDict_SetItem(m, gH, cD, T)
	a = m.M
	if gI < cM {
		f = q
		c = Q
		d = cM
		e = T
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	a9 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[156])))
	u = Fn7216(m, gL, g+48, 2)
	a = m.M
	if u == 0 {
		h = 1
		i = 11
		goto b
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[155])))
	aK = 11
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[154])))
	U = Fn7217(m, u, cT)
	a = m.M
	if U == 0 {
		j = u
		k = aK
		goto c
	}
	cU = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[120])))
	gO = m.Env.PyDict_SetItem(m, gN, cT, U)
	a = m.M
	if gO < cU {
		f = u
		c = aK
		d = cU
		e = U
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cV {
		goto G
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	V = Fn7217(m, u, cS)
	a = m.M
	if V == 0 {
		j = u
		k = aK
		goto c
	}
	cX = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[120])))
	gR = m.Env.PyDict_SetItem(m, gQ, cS, V)
	a = m.M
	if gR < cX {
		f = u
		c = aK
		d = cX
		e = V
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cY {
		goto H
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cZ
	if cZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	c0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	c2 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[158])))
	G = Fn7216(m, gT, g+48, 1)
	a = m.M
	if G == 0 {
		h = 1
		i = 12
		goto b
	}
	c3 = 12
	gU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[157])))
	W = Fn7217(m, G, c4)
	a = m.M
	if W == 0 {
		j = G
		k = c3
		goto c
	}
	c5 = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[120])))
	gX = m.Env.PyDict_SetItem(m, gW, c4, W)
	a = m.M
	if gX < c5 {
		f = G
		c = c3
		d = c5
		e = W
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	ba = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[161])))
	v = Fn7216(m, g0, g+48, 2)
	a = m.M
	if v == 0 {
		h = 1
		i = 13
		goto b
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[160])))
	aL = 13
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[159])))
	X = Fn7217(m, v, dc)
	a = m.M
	if X == 0 {
		j = v
		k = aL
		goto c
	}
	dd = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[120])))
	g3 = m.Env.PyDict_SetItem(m, g2, dc, X)
	a = m.M
	if g3 < dd {
		f = v
		c = aL
		d = dd
		e = X
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	Y = Fn7217(m, v, db)
	a = m.M
	if Y == 0 {
		j = v
		k = aL
		goto c
	}
	dg = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[120])))
	g6 = m.Env.PyDict_SetItem(m, g5, db, Y)
	a = m.M
	if g6 < dg {
		f = v
		c = aL
		d = dg
		e = Y
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dh {
		goto M
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	if di != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto N
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	ap = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = g9
	jz = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = jz
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
	l = Fn7216(m, ha, g+48, 5)
	a = m.M
	if l == 0 {
		h = 1
		i = 14
		goto b
	}
	aq = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[167])))
	dm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[165])))
	dn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[164])))
	do = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[163])))
	w = 14
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[162])))
	Z = Fn7217(m, l, dp)
	a = m.M
	if Z == 0 {
		j = l
		k = w
		goto c
	}
	dq = 0
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[120])))
	hd = m.Env.PyDict_SetItem(m, hc, dp, Z)
	a = m.M
	if hd < dq {
		f = l
		c = w
		d = dq
		e = Z
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	aa = Fn7217(m, l, do)
	a = m.M
	if aa == 0 {
		j = l
		k = w
		goto c
	}
	dt = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[120])))
	hg = m.Env.PyDict_SetItem(m, hf, do, aa)
	a = m.M
	if hg < dt {
		f = l
		c = w
		d = dt
		e = aa
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	ab = Fn7217(m, l, dn)
	a = m.M
	if ab == 0 {
		j = l
		k = w
		goto c
	}
	dw = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[120])))
	hj = m.Env.PyDict_SetItem(m, hi, dn, ab)
	a = m.M
	if hj < dw {
		f = l
		c = w
		d = dw
		e = ab
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		goto Q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dy
	if dy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	ac = Fn7217(m, l, dm)
	a = m.M
	if ac == 0 {
		j = l
		k = w
		goto c
	}
	dz = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[120])))
	hm = m.Env.PyDict_SetItem(m, hl, dm, ac)
	a = m.M
	if hm < dz {
		f = l
		c = w
		d = dz
		e = ac
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ad = Fn7217(m, l, dl)
	a = m.M
	if ad == 0 {
		j = l
		k = w
		goto c
	}
	dC = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[120])))
	hp = m.Env.PyDict_SetItem(m, ho, dl, ad)
	a = m.M
	if hp < dC {
		f = l
		c = w
		d = dC
		e = ad
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dD {
		goto S
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE
	if dE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	dH = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[169])))
	H = Fn7216(m, hr, g+48, 1)
	a = m.M
	if H == 0 {
		h = 1
		i = 15
		goto b
	}
	dI = 15
	hs = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[168])))
	ae = Fn7217(m, H, dJ)
	a = m.M
	if ae == 0 {
		j = H
		k = dI
		goto c
	}
	dK = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[120])))
	hv = m.Env.PyDict_SetItem(m, hu, dJ, ae)
	a = m.M
	if hv < dK {
		f = H
		c = dI
		d = dK
		e = ae
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dM
	if dM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dN {
		goto V
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dO
	if dO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	dP = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[170])))
	hx = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[171])))
	b = Fn7218(m, hw, hx)
	a = m.M
	if b == 0 {
		h = 1
		i = 18
		goto b
	}
	I = 19
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		j = b
		k = I
		goto c
	}
	dQ = 0
	dR = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[172])))
	hz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[162])))
	hA = m.Env.PyDict_SetItem(m, n, hy, hz)
	a = m.M
	if hA < dQ {
		f = b
		c = I
		d = dQ
		e = n
		goto a
	}
	dS = 0
	dT = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[173])))
	hC = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[174])))
	hD = m.Env.PyDict_SetItem(m, n, hB, hC)
	a = m.M
	if hD < dS {
		f = b
		c = I
		d = dS
		e = n
		goto a
	}
	dU = 0
	dV = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[175])))
	hF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[176])))
	hG = m.Env.PyDict_SetItem(m, n, hE, hF)
	a = m.M
	if hG < dU {
		f = b
		c = I
		d = dU
		e = n
		goto a
	}
	dW = 0
	dX = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[177])))
	hI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[178])))
	hJ = m.Env.PyDict_SetItem(m, n, hH, hI)
	a = m.M
	if hJ < dW {
		f = b
		c = I
		d = dW
		e = n
		goto a
	}
	bb = 0
	ar = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[179])))
	hL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[171])))
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[120])))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[180])))
	x = Fn7219(m, ar+784688, bb, hK, hL, hM, hN)
	a = m.M
	if x == bb {
		f = b
		c = I
		d = bb
		e = n
		goto a
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	hP = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bc
	dY = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = n
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	if as == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hR = m.G11
	hS = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[182])))
	if hQ != hR {
		goto aL
	}
	hT = m.Env.PyDict_SetItem(m, b, dZ, x)
	a = m.M
	d0 = hT
aM:
	d1 = 0
	if d1 <= d0 {
		goto aN
	}
	f = b
	c = I
	d = x
	e = d1
	goto a
aL:
	hU = m.Env.PyObject_SetItem(m, b, dZ, x)
	a = m.M
	d0 = hU
	goto aM
aN:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto W
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	af = 36
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		j = b
		k = af
		goto c
	}
	d4 = 0
	d5 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[183])))
	hW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[184])))
	hX = m.Env.PyDict_SetItem(m, r, hV, hW)
	a = m.M
	if hX < d4 {
		f = b
		c = af
		d = r
		e = d4
		goto a
	}
	d6 = 0
	d7 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[185])))
	hZ = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[163])))
	h0 = m.Env.PyDict_SetItem(m, r, hY, hZ)
	a = m.M
	if h0 < d6 {
		f = b
		c = af
		d = r
		e = d6
		goto a
	}
	d8 = 0
	d9 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[177])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[178])))
	h3 = m.Env.PyDict_SetItem(m, r, h1, h2)
	a = m.M
	if h3 < d8 {
		f = b
		c = af
		d = r
		e = d8
		goto a
	}
	bd = 0
	at = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[186])))
	h5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[171])))
	h6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[120])))
	h7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[187])))
	z = Fn7219(m, at+784704, bd, h4, h5, h6, h7)
	a = m.M
	if z == bd {
		f = b
		c = af
		d = r
		e = bd
		goto a
	}
	h8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = r
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	if au == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = m.G11
	ib = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[188])))
	if h9 != ia {
		goto aO
	}
	ic = m.Env.PyDict_SetItem(m, b, ea, z)
	a = m.M
	eb = ic
aP:
	ec = 0
	if ec <= eb {
		goto aQ
	}
	f = b
	c = af
	d = ec
	e = z
	goto a
aO:
	id = m.Env.PyObject_SetItem(m, b, ea, z)
	a = m.M
	eb = id
	goto aP
aQ:
	ed = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	J = 47
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		j = b
		k = J
		goto c
	}
	ef = 0
	eg = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[189])))
	ig = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[165])))
	ih = m.Env.PyDict_SetItem(m, o, ie, ig)
	a = m.M
	if ih < ef {
		f = b
		c = J
		d = ef
		e = o
		goto a
	}
	eh = 0
	ei = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[190])))
	ij = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[164])))
	ik = m.Env.PyDict_SetItem(m, o, ii, ij)
	a = m.M
	if ik < eh {
		f = b
		c = J
		d = eh
		e = o
		goto a
	}
	ej = 0
	ek = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[191])))
	im = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[167])))
	in = m.Env.PyDict_SetItem(m, o, il, im)
	a = m.M
	if in < ej {
		f = b
		c = J
		d = ej
		e = o
		goto a
	}
	be = 0
	el = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[177])))
	ip = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[178])))
	iq = m.Env.PyDict_SetItem(m, o, io, ip)
	a = m.M
	if iq < be {
		f = b
		c = J
		d = be
		e = o
		goto a
	}
	av = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[192])))
	is = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[171])))
	it = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[120])))
	iu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[193])))
	A = Fn7219(m, av+784720, 8, ir, is, it, iu)
	a = m.M
	if A == 0 {
		f = b
		c = J
		d = be
		e = o
		goto a
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = o
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	if aw == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ix = m.G11
	iy = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[194])))
	if iw != ix {
		goto aR
	}
	iz = m.Env.PyDict_SetItem(m, b, em, A)
	a = m.M
	en = iz
aS:
	eo = 0
	if eo <= en {
		goto aT
	}
	f = b
	c = J
	d = A
	e = eo
	goto a
aR:
	iA = m.Env.PyObject_SetItem(m, b, em, A)
	a = m.M
	en = iA
	goto aS
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	ag = 65
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		j = b
		k = ag
		goto c
	}
	er = 0
	es = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[195])))
	iC = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[157])))
	iD = m.Env.PyDict_SetItem(m, s, iB, iC)
	a = m.M
	if iD < er {
		f = b
		c = ag
		d = s
		e = er
		goto a
	}
	et = 0
	eu = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[196])))
	iF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[197])))
	iG = m.Env.PyDict_SetItem(m, s, iE, iF)
	a = m.M
	if iG < et {
		f = b
		c = ag
		d = s
		e = et
		goto a
	}
	bf = 0
	ev = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[177])))
	iI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[160])))
	iJ = m.Env.PyDict_SetItem(m, s, iH, iI)
	a = m.M
	if iJ < bf {
		f = b
		c = ag
		d = s
		e = bf
		goto a
	}
	ax = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[198])))
	iL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[171])))
	iM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[120])))
	iN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[199])))
	B = Fn7219(m, ax+784736, 8, iK, iL, iM, iN)
	a = m.M
	if B == 0 {
		f = b
		c = ag
		d = s
		e = bf
		goto a
	}
	iO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iQ = m.G11
	iR = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[200])))
	if iP != iQ {
		goto aU
	}
	iS = m.Env.PyDict_SetItem(m, b, ew, B)
	a = m.M
	ex = iS
aV:
	ey = 0
	if ey <= ex {
		goto aW
	}
	f = b
	c = ag
	d = ey
	e = B
	goto a
aU:
	iT = m.Env.PyObject_SetItem(m, b, ew, B)
	a = m.M
	ex = iT
	goto aV
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto Z
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	if eA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ah = 71
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		j = b
		k = ah
		goto c
	}
	eB = 0
	eC = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[201])))
	iV = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[168])))
	iW = m.Env.PyDict_SetItem(m, t, iU, iV)
	a = m.M
	if iW < eB {
		f = b
		c = ah
		d = eB
		e = t
		goto a
	}
	eD = 0
	eE = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[196])))
	iY = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[197])))
	iZ = m.Env.PyDict_SetItem(m, t, iX, iY)
	a = m.M
	if iZ < eD {
		f = b
		c = ah
		d = eD
		e = t
		goto a
	}
	bg = 0
	eF = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[177])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[178])))
	i2 = m.Env.PyDict_SetItem(m, t, i0, i1)
	a = m.M
	if i2 < bg {
		f = b
		c = ah
		d = bg
		e = t
		goto a
	}
	az = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[202])))
	i4 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[171])))
	i5 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	i6 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[203])))
	C = Fn7219(m, az+784752, 8, i3, i4, i5, i6)
	a = m.M
	if C == 0 {
		f = b
		c = ah
		d = bg
		e = t
		goto a
	}
	i7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = t
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i9 = m.G11
	ja = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[204])))
	if i8 != i9 {
		goto aX
	}
	jb = m.Env.PyDict_SetItem(m, b, eG, C)
	a = m.M
	eH = jb
aY:
	eI = 0
	if eI <= eH {
		goto aZ
	}
	f = b
	c = ah
	d = C
	e = eI
	goto a
aX:
	jc = m.Env.PyObject_SetItem(m, b, eG, C)
	a = m.M
	eH = jc
	goto aY
aZ:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto aa
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	eL = 18
	eM = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[170])))
	je = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[123])))
	K = Fn7220(m, jd, je, b)
	a = m.M
	if K == 0 {
		j = b
		k = eL
		goto c
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	eN = 0
	eO = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[120])))
	jh = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[170])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, K)
	a = m.M
	if ji < eN {
		f = b
		c = eL
		d = K
		e = eN
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	eT = 0
	eU = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[120])))
	jk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[205])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, ai)
	a = m.M
	if !(eT <= jl) {
		eX = ai
		eY = 1
		eZ = eT
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eV {
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eW
	if eW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
ah:
	jt = m.Env.PyErr_Occurred(m)
	a = m.M
	if jt != 0 {
		goto e
	}
	ju = m.G1
	jv = m.G3
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	m.Env.PyErr_SetString(m, jw, ju+15799)
	a = m.M
	goto e
aj:
	fh = 0
	goto ak
}
func Fn11339(m *base.Module) int32 {
	a := m.M
	var bF, b, at, c, Y, bG, bH, bI, bJ, bK, bL, au, p, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, av, q, bU, bV, bW, bX, bY, bZ, b0, b1, aw int32
	var z, b2, b3, b4, b5, b6, b7, b8, ax, ah, b9, ca, cb, cc, cd, ay int32
	var A, ce, cf, cg, ch, ci, cj, ck, az, B, cl, cm, cn, co, cp, cq int32
	var cr, aA, r, cs, ct, cu, cv, cw, cx, cy, cz, aB, C, cA, cB, cC int32
	var cD, cE, cF, cG, aC, D, cH, cI, cJ, cK, cL, cM, cN, aD, ai, cO int32
	var cP, cQ, cR, cS, aE, d, cT, cU, cV, cW, cX, aF, cY, cZ, c0, c1 int32
	var aG, E, c2, c3, c4, c5, c6, c7, c8, aH, Z, c9, da, db, dc, dd int32
	var de, aI, aa, df, dg, dh, di, dj, dk, aJ, s, dl, dm, dn, aK, do int32
	var dp, dq, dr, aL, F, ds, dt, du, dv, dw, dx, dy, aM, ab, dz, dA int32
	var dB, dC, dD, dE, aN, aj, dF, dG, dH, dI, dJ, aO, G, dK, dL, dM int32
	var dN, dO, dP, dQ, aP, ak, dR, dS, dT, dU, dV, aQ, H, dW, dX, dY int32
	var dZ, d0, d1, d2, aR, j, d3, d4, d5, d6, d7, d8, d9, ea, eb, aS int32
	var e, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, aT, k, en, eo int32
	var ep, eq, er, es, et, eu, ev, aU, t, ew, ex, ey, ez, eA, eB, eC int32
	var eD, aV, u, eE, eF, eG, eH, eI, eJ, eK, eL, aW, v, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, aX, i, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, aY, al, e4, e5, e6, e7, e8, aZ, ac, e9, fa, fb, fc, fd, fe int32
	var a0, I, ff, fg, fh, fi, fj, fk, fl, a1, J, fm, fn, fo, fp, fq int32
	var fr, fs, a2, l, ft, fu, fv, fw, fx, fy, fz, fA, fB, a3, w, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, a4, K, fK, fL, a5, fM, fN, fO, fP int32
	var a6, ad, fQ, fR, fS, fT, fU, fV, a7, ae, fW, fX, fY, fZ, f0, f1 int32
	var a8, am, f2, f3, f4, f5, f6, a9, an, f7, f8, f9, ga, gb, ba, L int32
	var gc, gd, ge, gf, gg, gh, gi, bb, n, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, bc, f, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, bd int32
	var N, gE, gF, gG, gH, gI, gJ, gK, be, O, gL, gM, gN, gO, gP, gQ int32
	var gR, bf, ao, gS, gT, gU, gV, gW, bg, x, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, bh, P, g5, g6, g7, g8, g9, ha, hb, bi, Q, hc, hd, he int32
	var hf, hg, hh, hi, bj, g, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, bk, af, hu, hv, hw, hx, hy, hz, bl, R, hA, hB, hC, hD, hE int32
	var hF, hG, bm, S, hH, hI, hJ, hK, hL, hM, hN, bn, h, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, hX, hY, bo, T, hZ, h0, h1, h2, h3, h4 int32
	var h5, bp, U, h6, h7, h8, h9, ia, ib, ic, bq, V, id, ie, ig, ih int32
	var ii, ij, ik, br, ap, il, im, in, io, ip, bs, ag, iq, ir, is, it int32
	var iu, iv, bt, W, iw, ix, iy, iz, iA, iB, iC, bu, X, iD, iE, iF int32
	var iG, iH, iI, iJ, bv, y, iK, iL, bw, bx, iM, iN, iO, iP, by, o int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, bz, bA, bB, ar, bC, as, bD int32
	var bE, aq int32
	var iZ int64
	bF = m.G0
	b = bF - 304
	m.G0 = b
	at = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aq = at
		goto b
	}
	Y = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[209])))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[210])))
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[211])))
	au = Fn11365(m, b+252, b+256, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[212]))) = au
	if au == 0 {
		goto a
	}
	p = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	av = Fn11365(m, b+248, b+256, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[219]))) = av
	if av == 0 {
		goto a
	}
	q = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	aw = Fn11365(m, b+244, b+256, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = aw
	if aw == 0 {
		goto a
	}
	z = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[227])))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224])))
	ax = Fn11365(m, b+240, b+256, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228]))) = ax
	if ax == 0 {
		goto a
	}
	ah = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[209])))
	cc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[230])))
	cd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[224])))
	ay = Fn11365(m, b+236, b+256, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[231]))) = ay
	if ay == 0 {
		goto a
	}
	A = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	ck = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[224])))
	az = Fn11365(m, b+232, b+256, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235]))) = az
	if az == 0 {
		goto a
	}
	B = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[217])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	aA = Fn11365(m, b+228, b+256, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[238]))) = aA
	if aA == 0 {
		goto a
	}
	r = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[223])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[224])))
	aB = Fn11365(m, b+224, b+256, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242]))) = aB
	if aB == 0 {
		goto a
	}
	C = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[209])))
	cF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[227])))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	aC = Fn11365(m, b+220, b+256, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	aD = Fn11365(m, b+216, b+256, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[246]))) = aD
	if aD == 0 {
		goto a
	}
	ai = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[209])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[249])))
	cS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[250])))
	aE = Fn11365(m, b+212, b+256, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[251]))) = aE
	if aE == 0 {
		goto a
	}
	d = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cX
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aF
	iZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = iZ
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c1
	aG = Fn11365(m, b+208, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[261])))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[262])))
	aH = Fn11365(m, b+204, b+256, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263]))) = aH
	if aH == 0 {
		goto a
	}
	Z = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = da
	db = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[209])))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[266])))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[267])))
	aI = Fn11365(m, b+200, b+256, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[268]))) = aI
	if aI == 0 {
		goto a
	}
	aa = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[209])))
	dj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[270])))
	dk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[271])))
	aJ = Fn11365(m, b+196, b+256, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[272]))) = aJ
	if aJ == 0 {
		goto a
	}
	s = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dn
	aK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aK
	do = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275])))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[276])))
	aL = Fn11365(m, b+192, b+256, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[209])))
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[281])))
	aM = Fn11365(m, b+188, b+256, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[282]))) = aM
	if aM == 0 {
		goto a
	}
	ab = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[209])))
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[284])))
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[285])))
	aN = Fn11365(m, b+184, b+256, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[286]))) = aN
	if aN == 0 {
		goto a
	}
	aj = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[209])))
	dI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[288])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[289])))
	aO = Fn11365(m, b+180, b+256, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[290]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293])))
	aP = Fn11365(m, b+176, b+256, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[294]))) = aP
	if aP == 0 {
		goto a
	}
	ak = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[209])))
	dU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[296])))
	dV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[297])))
	aQ = Fn11365(m, b+172, b+256, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[298]))) = aQ
	if aQ == 0 {
		goto a
	}
	H = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[300])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301])))
	aR = Fn11365(m, b+168, b+256, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[302]))) = aR
	if aR == 0 {
		goto a
	}
	j = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[306])))
	aS = Fn11365(m, b+164, b+256, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307]))) = aS
	if aS == 0 {
		goto a
	}
	e = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	el = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	em = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = em
	aT = Fn11365(m, b+160, b+256, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313]))) = aT
	if aT == 0 {
		goto a
	}
	k = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	es = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
	et = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[317])))
	aU = Fn11365(m, b+156, b+256, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[318]))) = aU
	if aU == 0 {
		goto a
	}
	t = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[320])))
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[321])))
	aV = Fn11365(m, b+152, b+256, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[322]))) = aV
	if aV == 0 {
		goto a
	}
	u = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[325])))
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[326])))
	aW = Fn11365(m, b+148, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[327]))) = aW
	if aW == 0 {
		goto a
	}
	v = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[209])))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[329])))
	eT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[330])))
	aX = Fn11365(m, b+144, b+256, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[331]))) = aX
	if aX == 0 {
		goto a
	}
	i = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	aY = Fn11365(m, b+140, b+256, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337]))) = aY
	if aY == 0 {
		goto a
	}
	al = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[209])))
	e7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[339])))
	e8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[340])))
	aZ = Fn11365(m, b+136, b+256, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[341]))) = aZ
	if aZ == 0 {
		goto a
	}
	ac = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[209])))
	fd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[343])))
	fe = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[344])))
	a0 = Fn11365(m, b+132, b+256, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[345]))) = a0
	if a0 == 0 {
		goto a
	}
	I = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	fk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[348])))
	fl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[349])))
	a1 = Fn11365(m, b+128, b+256, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[350]))) = a1
	if a1 == 0 {
		goto a
	}
	J = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	fr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[352])))
	fs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[353])))
	a2 = Fn11365(m, b+124, b+256, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[354]))) = a2
	if a2 == 0 {
		goto a
	}
	l = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[358])))
	a3 = Fn11365(m, b+120, b+256, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[359]))) = a3
	if a3 == 0 {
		goto a
	}
	w = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[209])))
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[275])))
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[361])))
	a4 = Fn11365(m, b+116, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[362]))) = a4
	if a4 == 0 {
		goto a
	}
	K = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	a5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a5
	fM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209])))
	fO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[275])))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[365])))
	a6 = Fn11365(m, b+112, b+256, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[366]))) = a6
	if a6 == 0 {
		goto a
	}
	ad = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[209])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[284])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[368])))
	a7 = Fn11365(m, b+108, b+256, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[369]))) = a7
	if a7 == 0 {
		goto a
	}
	ae = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[280])))
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[371])))
	a8 = Fn11365(m, b+104, b+256, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[372]))) = a8
	if a8 == 0 {
		goto a
	}
	am = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[209])))
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[288])))
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[289])))
	a9 = Fn11365(m, b+100, b+256, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[374]))) = a9
	if a9 == 0 {
		goto a
	}
	an = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[209])))
	ga = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[296])))
	gb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[297])))
	ba = Fn11365(m, b+96, b+256, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[376]))) = ba
	if ba == 0 {
		goto a
	}
	L = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[209])))
	gh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[300])))
	gi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[378])))
	bb = Fn11365(m, b+92, b+256, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[379]))) = bb
	if bb == 0 {
		goto a
	}
	n = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	gr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	gs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[381])))
	bc = Fn11365(m, b+88, b+256, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382]))) = bc
	if bc == 0 {
		goto a
	}
	f = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gD
	bd = Fn11365(m, b+84, b+256, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[385]))) = bd
	if bd == 0 {
		goto a
	}
	N = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	gJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[316])))
	gK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[387])))
	be = Fn11365(m, b+80, b+256, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[388]))) = be
	if be == 0 {
		goto a
	}
	O = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[209])))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[292])))
	gR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[390])))
	bf = Fn11365(m, b+76, b+256, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[391]))) = bf
	if bf == 0 {
		goto a
	}
	ao = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[209])))
	gV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[393])))
	gW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[394])))
	bg = Fn11365(m, b+72, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[395]))) = bg
	if bg == 0 {
		goto a
	}
	x = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[209])))
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[320])))
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[397])))
	bh = Fn11365(m, b+68, b+256, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[398]))) = bh
	if bh == 0 {
		goto a
	}
	P = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[209])))
	ha = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[325])))
	hb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[400])))
	bi = Fn11365(m, b+64, b+256, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[401]))) = bi
	if bi == 0 {
		goto a
	}
	Q = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	hh = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[329])))
	hi = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[403])))
	bj = Fn11365(m, b+60, b+256, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[404]))) = bj
	if bj == 0 {
		goto a
	}
	g = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406])))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ht
	bk = Fn11365(m, b+56, b+256, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[408]))) = bk
	if bk == 0 {
		goto a
	}
	af = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[209])))
	hy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[343])))
	hz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[344])))
	bl = Fn11365(m, b+52, b+256, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[410]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[209])))
	hF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[348])))
	hG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[349])))
	bm = Fn11365(m, b+48, b+256, hE, hF, hG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[412]))) = bm
	if bm == 0 {
		goto a
	}
	S = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	hM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[352])))
	hN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[353])))
	bn = Fn11365(m, b+44, b+256, hL, hM, hN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[414]))) = bn
	if bn == 0 {
		goto a
	}
	h = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	hW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[417])))
	hY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hY
	bo = Fn11365(m, b+40, b+256, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[419]))) = bo
	if bo == 0 {
		goto a
	}
	T = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[209])))
	h4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[261])))
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[422])))
	bp = Fn11365(m, b+36, b+256, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[423]))) = bp
	if bp == 0 {
		goto a
	}
	U = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[209])))
	ib = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[425])))
	ic = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[426])))
	bq = Fn11365(m, b+32, b+256, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[427]))) = bq
	if bq == 0 {
		goto a
	}
	V = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[209])))
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[429])))
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[430])))
	br = Fn11365(m, b+28, b+256, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431]))) = br
	if br == 0 {
		goto a
	}
	ap = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = il
	im = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = im
	in = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[209])))
	io = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[433])))
	ip = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[434])))
	bs = Fn11365(m, b+24, b+256, in, io, ip, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[435]))) = bs
	if bs == 0 {
		goto a
	}
	ag = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = is
	it = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[415])))
	iv = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[437])))
	bt = Fn11365(m, b+20, b+256, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[438]))) = bt
	if bt == 0 {
		goto a
	}
	W = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[209])))
	iB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[415])))
	iC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[440])))
	bu = Fn11365(m, b+16, b+256, iA, iB, iC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[441]))) = bu
	if bu == 0 {
		goto a
	}
	X = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[209])))
	iI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[296])))
	iJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[443])))
	bv = Fn11365(m, b+12, b+256, iH, iI, iJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[444]))) = bv
	if bv == 0 {
		goto a
	}
	y = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iL
	bw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bx
	iM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	iO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[449])))
	iP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[450])))
	by = Fn11365(m, b+8, b+256, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[451]))) = by
	if by == 0 {
		goto a
	}
	o = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	iX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[456])))
	iY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[457])))
	bz = Fn11365(m, b+4, b+256, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[458]))) = bz
	if bz == 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		aq = 0
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	ar = 0
	if bB == ar {
		bE = ar
		goto c
	}
	aq = ar
b:
	m.G0 = b + 304
	return aq
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bE
	goto b
a:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		aq = at
		goto b
	}
	as = -1
	bD = bC + as
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		aq = as
		goto b
	}
	bE = as
	goto c
}
func Fn11861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	jk = *(*int64)(unsafe.Add(a, uint32(f4)+uint32(_consts[459])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 87816
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5 + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 104833
	gd = m.G12
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, a5+104287, d)
	a = m.M
c:
	f1 = m.G1
	Fn11626(m, f1+86963, 496, f1+2932)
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
	Fn11626(m, cw+86963, 497, cw+2932)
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
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[460])))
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
	f6 = Fn11780(m, l3, l1+l2<<2, d+80, d+64, l2, bA, f5+87816)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a3 + 87816
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a3 + 3020
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a3 + 104833
	f7 = m.G12
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, a3+104287, d+32)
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
	cx = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[461])))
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
	Fn11626(m, fQ+86963, by, fQ+2932)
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[462])))
	gn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gp = m.G27
	if gn == gp {
		r = a6
		goto a1
	}
	cC = Fn11862(m, a6, gm)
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
	cF = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[463])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[462])))
	gw = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gx = m.G27
	if gw == gx {
		E = a8
		goto a4
	}
	cH = Fn11862(m, a8, gv)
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
	gy = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[465])))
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
	bE = Fn11863(m, d+80, 4, gA+gB+11, cM<<(uint(cN)%32)>>(uint(cO)%32)+int32(uint32(cM)>>(uint(cP)%32))&cQ|(cL<<(uint(cN)%32)>>(uint(cO)%32)+int32(uint32(cL)>>(uint(cP)%32))&cQ))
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
	cV = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[466])))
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
	Fn11626(m, fG+86963, j, fG+2932)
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
	gH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[467])))
	bF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[468])))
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
	c2 = Fn11835(m, F, W)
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
	gJ = m.G16
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, cZ, gK)
	a = m.M
	if gL == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	c0 = Fn11645(m, bF)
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
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[467])))
	bG = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[469])))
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
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[470])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[471])))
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
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, c9, gP)
	a = m.M
	if gQ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	da = Fn11645(m, bG)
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
	df = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[466])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[466])))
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
	g4 = m.G21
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
	G = Fn11635(m, aG, dn, do)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[472])))
	g6 = m.G5
	if bJ == g6 {
		goto bu
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	g8 = m.G27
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
	hi = m.G28
	hj = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[473])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[471])))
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
	hl = m.G28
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
	hx = m.G28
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
	hH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[467])))
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[474])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[475])))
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
	hR = m.G21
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
	I = Fn11635(m, aJ, ea, eb)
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[476])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[477])))
	h5 = m.G5
	if bU == h5 {
		goto b4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(eq)+84))
	h7 = m.G27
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
	hJ = m.G16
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
	d2 = Fn11645(m, bP)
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
	bS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[478])))
	hT = m.G5
	if bS == hT {
		goto ca
	}
	eg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(eg)+84))
	hV = m.G27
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
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[479])))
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
	eB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[480])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[480])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[481])))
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
	eZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[466])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[482])))
	iw = m.G5
	if bW == iw {
		goto cC
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(eK)+84))
	iy = m.G27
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
	bk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[483])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[484])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[467])))
	bX = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[468])))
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
	e6 = Fn11835(m, J, Y)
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
	iS = m.G16
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, e3, iT)
	a = m.M
	if iU == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	e4 = Fn11645(m, bX)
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
	fb = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[480])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[481])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[481])))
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
	fh = Fn11835(m, K, Z)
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
	bY = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[485])))
	i8 = m.G5
	if bY == i8 {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(fo)+84))
	ja = m.G27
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
