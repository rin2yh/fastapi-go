//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p57"
	"unsafe"
)

func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, hQ, b, hR, bT, bU, c1, hS, hT, W, bc, hU, hV, hW, bd, c2 int32
	var D, c3, c4, c5, hX, hY, c, c6, c7, bV, be, hZ, h0, h1, c8, c9 int32
	var da, h2, h3, db, dc, bW, dd, h4, bX, bY, de, h5, bZ, bf, df, h6 int32
	var b0, b1, dg, h7, dh, bg, di, dj, aH, h8, h9, ia, ib, b2, dk, dl int32
	var ic, id, ie, bh, dm, bi, dn, aI, do, bj, dp, aJ, dq, b3, b4, b5 int32
	var b6, b7, dr, ds, h, dt, du, dv, ig, ih, ap, aq, dw, ii, b8, E int32
	var ij, aK, ik, ar, il, aL, dx, im, in, dy, dz, as, o, i, k, X int32
	var dA, dB, dC, io, at, dD, ip, aM, iq, f, dE, dF, dG, dH, ir, is int32
	var dI, dJ, bk, dK, it, b9, ca, dL, iu, dM, cb, dN, dO, aN, iv, iw int32
	var ix, iy, cc, dP, dQ, iz, iA, iB, aO, dR, bl, dS, cd, dT, ce, cf int32
	var dU, dV, j, dW, dX, dY, iC, bm, aP, iD, iE, au, dZ, iF, d0, iG int32
	var iH, d1, d2, d, z, d3, d4, d5, d6, A, d7, iI, av, bn, iJ, iK int32
	var r, d8, d9, Y, ea, eb, ec, iL, ed, iM, ee, iN, iO, B, iP, ef int32
	var iQ, eg, iR, iS, eh, iT, iU, iV, iW, ei, ej, cg, aw, ek, el, ch int32
	var em, iX, ci, iY, aQ, en, eo, iZ, i0, i1, ep, s, eq, er, es, et int32
	var i2, i3, i4, i5, p, F, eu, ev, i6, i7, bo, bp, ew, ex, ey, ez int32
	var eA, eB, ax, eC, g, eD, eE, bq, cj, eF, eG, eH, eI, i8, i9, eJ int32
	var eK, br, eL, ja, eM, bs, eN, eO, aR, jb, jc, jd, je, ck, eP, eQ int32
	var jf, jg, jh, aS, eR, aT, eS, cl, cm, eT, eU, l, eV, eW, cn, ji int32
	var co, ay, aU, eX, eY, eZ, e0, jj, e1, e2, jk, jl, jm, e3, jn, jo int32
	var e4, e5, e6, e7, e, q, e8, e9, fa, Z, jp, cp, aa, jq, fb, cq int32
	var fc, cr, fd, jr, ab, ac, ad, fe, js, jt, ff, fg, fh, ju, az, fi int32
	var fj, fk, fl, fm, fn, fo, aA, jv, jw, jx, jy, cs, aV, jz, G, jA int32
	var fp, jB, fq, jC, jD, t, fr, fs, jE, bt, jF, jG, jH, ft, H, fu int32
	var jI, jJ, jK, fv, aW, fw, fx, jL, jM, ct, cu, fy, fz, fA, fB, cv int32
	var fC, aX, fD, aB, fE, fF, fG, fH, cw, jN, fI, fJ, fK, fL, jO, jP int32
	var fM, fN, fO, fP, jQ, jR, fQ, jS, aY, fR, jT, fS, jU, jV, jW, jX int32
	var jY, cx, fT, jZ, fU, j0, j1, ae, fV, j2, j3, bu, fW, fX, fY, cy int32
	var j4, j5, aC, fZ, f0, f1, f2, j6, j7, f3, f4, f5, af, aD, j8, j9 int32
	var I, ka, f6, kb, f7, kc, kd, n, f8, f9, ga, ke, bv, kf, kg, kh int32
	var gb, J, gc, ki, kj, kk, gd, aZ, ge, gf, kl, km, cz, cA, gg, gh int32
	var gi, gj, cB, gk, a0, gl, aE, gm, gn, gp, gq, cC, kn, gr, gs, ko int32
	var gt, kp, kq, gu, C, cD, a1, gv, kr, cE, gw, ks, bw, gx, gy, kt int32
	var cF, cG, cH, cI, cJ, cK, gz, cL, cM, cN, cO, cP, gA, gB, gC, cQ int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, a2, a3, a4, gN, gO, gP int32
	var gQ, cR, bx, by, bz, bA, bB, bC, bD, K, L, gR, gS, gT, gU, gV int32
	var bE, gW, gX, gY, aF, cS, cT, bF, gZ, g0, cU, ku, kv, kw, kx, ky int32
	var cV, cW, cX, a5, g1, g2, g3, g4, aG, a6, a7, a8, a9, g5, g6, kz int32
	var kA, kB, kC, kD, g7, ba, cY, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var N, u, v, O, P, Q, ag, w, R, x, y, S, T, U, V, bG int32
	var hh, hi, hj, hk, hl, hm, bH, hn, ho, hp, hq, bI, hr, hs, ht, hu int32
	var hv, hw, hx, cZ, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, hy, hz, ah int32
	var ai, aj, ak, al, am, an, ao, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, bS, hO, hP, bb int32
	var kE int64
	_, _, _, _, _, _, _, _, _, _, _ = hW, h1, ib, ie, iy, iB, je, jh, jm, ky, kD
	c0 = 0
	hQ = m.G0
	b = hQ - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c0
	hR = m.G1
	kE = *(*int64)(unsafe.Add(a, uint32(hR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kE
	if l3 == c0 {
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto c
	}
	if bT == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be + 73282
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be + 107070
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, be+106450, b+144)
	a = m.M
c:
	g7 = m.G1
	Fn619(m, g7+73205, 152, g7+2155)
	a = m.M
	bb = 0
h:
	m.G0 = b + 240
	return bb
i:
	if ai == 0 {
		goto n
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hA {
		goto n
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hB
	if hB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if al == 0 {
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hC {
		goto o
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hD
	if hD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if ak == 0 {
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hE {
		goto p
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hF
	if hF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if am == 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hG {
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hH
	if hH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	if aj == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hI {
		goto r
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hJ
	if hJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	hM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hM {
		goto t
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hN
	if hN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bS == 0 {
		bb = ah
		goto h
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hO {
		bb = ah
		goto h
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hP
	if hP != 0 {
		bb = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bb = ah
	goto h
R:
	hy = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hy {
		ah = bJ
		ai = bK
		aj = bL
		ak = bM
		al = bN
		am = bP
		an = bQ
		ao = bR
		goto i
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hz
	if hz != 0 {
		ah = bJ
		ai = bK
		aj = bL
		ak = bM
		al = bN
		am = bP
		an = bQ
		ao = bR
		goto i
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	ah = bJ
	ai = bK
	aj = bL
	ak = bM
	al = bN
	am = bP
	an = bQ
	ao = bR
	goto i
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bG == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto v
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bH == 0 {
		goto x
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hn {
		goto x
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ho
	if ho != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hp {
		goto y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hq
	if hq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bI == 0 {
		goto z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hr {
		goto z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hs
	if hs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
z:
	if w == 0 {
		goto A
	}
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ht {
		goto A
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hu
	if hu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto B
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	hx = m.G1
	Fn619(m, hx+73205, ag, hx+2155)
	a = m.M
	cZ = 0
	if S == cZ {
		ah = cZ
		ai = O
		aj = P
		ak = Q
		al = R
		am = T
		an = U
		ao = V
		goto i
	}
	bJ = cZ
	bK = O
	bL = P
	bM = Q
	bN = R
	bO = S
	bP = T
	bQ = U
	bR = V
	goto R
S:
	N = 0
	u = hc
	v = hd
	O = N
	P = N
	Q = N
	ag = 173
	w = he
	R = N
	x = hf
	y = hg
	S = N
	T = N
	U = N
	V = N
	goto b
T:
	hc = g8
	hd = g9
	he = 0
	hf = ha
	hg = hb
	goto S
d:
	cY = 0
	g8 = ba
	g9 = cY
	ha = cY
	hb = cY
	goto T
aY:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h2 = m.G13
	if da == h2 {
		goto aZ
	}
	h3 = m.G11
	if da != h3 {
		goto a0
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if db != 5 {
		aH = db
		goto U
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dd {
		bX = dc
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dd + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bX = h4
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	de = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < de {
		bZ = bX
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = de + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = h5
a2:
	bf = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < df {
		b0 = bZ
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = df + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = h6
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bf
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dg {
		dh = b0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dg + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dh = h7
a4:
	bg = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < di {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = di + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bg
	b3 = bW
	b4 = bY
	b5 = b1
	b6 = bf
	b7 = bg
V:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto W
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	as = b3
	o = b4
	i = b5
	k = b6
	X = b7
C:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		at = o
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dC + 1
	io = *(*int32)(unsafe.Add(a, uint32(b)+228))
	at = io
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = at
	dD = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ip
	aM = 0
	iq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	f = m.Env.PyObject_VectorcallMethod(m, iq, b+216, int32(-2147483646), aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f
	if at == aM {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
D:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	if f == dG {
		a5 = aM
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ir = m.G13
	if dH == ir {
		goto a7
	}
	is = m.G11
	if dH != is {
		goto a8
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dI != 3 {
		aN = dI
		goto Y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dK {
		b9 = dJ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dK + 1
	it = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = it
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bk
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dL {
		dM = b9
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dL + 1
	iu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dM = iu
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dN {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dN + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cb
	ce = bk
	cf = ca
Z:
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	d = ce
	z = cf
E:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto ab
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d5 {
		goto ac
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d6
	if d6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	A = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		av = k
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d7 + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	av = iI
bc:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = av
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[3])))
	r = m.Env.PyObject_VectorcallMethod(m, iK, b+216, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = r
	if av == bn {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if r != 0 {
		goto bd
	}
	Y = 0
	u = bn
	v = Y
	O = d
	P = Y
	Q = i
	ag = 175
	w = Y
	R = k
	x = Y
	y = Y
	S = z
	T = A
	U = Y
	V = Y
	goto b
be:
	if W == 0 {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c8 {
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c9
	if c9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
G:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c4 + 1
bf:
	c5 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	c = m.Env.PyObject_VectorcallMethod(m, hY, b+216, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto ad
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c7
	if c7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	bV = 0
	if c != 0 {
		goto aY
	}
	ba = bV
	goto d
P:
	if l2 != 1 {
		goto aX
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c2 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c2 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	D = bd
	goto G
Q:
	hS = m.G1
	hT = Fn705(m, l3, l1+l2<<2, b+216, b+200, l2, bT, hS+73282)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hT < 0 {
		goto be
	}
	if l2 != 0 {
		D = W
		goto G
	}
	if W != 0 {
		D = W
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bc + 73282
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc + 107070
	hU = m.G16
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, bc+106450, b+176)
	a = m.M
	goto c
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c1 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bU
	goto Q
f:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g5 {
		goto ae
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g6
	if g6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	kz = Fn734(m)
	a = m.M
	if kz != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	kA = m.G1
	kB = m.G34
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_Format(m, kC, kA+55352, b+128)
	a = m.M
bi:
	g8 = aq
	g9 = a7
	ha = 0
	hb = a6
	goto T
a0:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		ba = bV
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dv
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aq != 0 {
		goto bj
	}
	dw = 0
	a6 = dv
	a7 = dw
	a8 = ig + 29262
	a9 = dw
	goto f
bk:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dm {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dm + 1
bl:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dn {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dn + 1
bm:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aI
	do = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < do {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = do + 1
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dp + 1
bo:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aJ
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		b3 = bh
		b4 = bi
		b5 = bj
		b6 = aI
		b7 = aJ
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dq + 1
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = aI
	b7 = aJ
	goto V
U:
	if aH < 6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 5
	h8 = m.G1
	h9 = m.G34
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+106534, b+96)
	a = m.M
	ba = bV
	goto d
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dj == 5 {
		goto bk
	}
	aH = dj
	goto U
bp:
	b2 = 0
	if aH < b2 {
		ba = b2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	dk = m.G1
	if aH == 1 {
		goto bq
	}
	dl = 29262
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk + dl
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, dk+55352, b+112)
	a = m.M
	ba = b2
	goto d
bq:
	dl = 107070
	goto br
bj:
	ii = m.G1
	b8 = 0
	E = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		a6 = 0
		a7 = b8
		a8 = ii + 107070
		a9 = 1
		goto f
	}
	ij = m.G1
	aK = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aK == 0 {
		a6 = E
		a7 = b8
		a8 = ij + 29262
		a9 = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	ik = m.G1
	ar = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		a6 = E
		a7 = b8
		a8 = ik + 29262
		a9 = 3
		goto f
	}
	il = m.G1
	aL = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aL == 0 {
		a6 = E
		a7 = ar
		a8 = il + 29262
		a9 = 4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aL
	dx = 0
	im = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	in = Fn733(m, im, 5)
	a = m.M
	if !(dx <= in) {
		hc = aq
		hd = ar
		he = h
		hf = dx
		hg = E
		goto S
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		as = aq
		o = E
		i = ar
		k = aK
		X = aL
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		as = aq
		o = E
		i = ar
		k = aK
		X = aL
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	as = aq
	o = E
	i = ar
	k = aK
	X = aL
	goto C
ag:
	aG = 0
	u = g2
	v = g3
	O = o
	P = aG
	Q = i
	ag = 174
	w = aG
	R = k
	x = aG
	y = g4
	S = X
	T = aG
	U = aG
	V = aG
	goto b
e:
	g1 = 0
	g2 = a5
	g3 = g1
	g4 = g1
	goto ag
H:
	g2 = cV
	g3 = cX
	g4 = cW
	goto ag
I:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto ah
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	cU = 0
	ku = Fn734(m)
	a = m.M
	if ku == cU {
		goto bs
	}
	cV = cU
	cW = 0
	cX = bF
	goto H
a8:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j == 0 {
		a5 = aM
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto ai
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dY
	iC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(iC)+112))
	aP = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aP
	iD = m.G1
	if aP != 0 {
		goto bt
	}
	cS = iD + 29262
	cT = 0
	bF = dY
	goto I
bu:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aO
	dR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dR + 1
bv:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dS + 1
bw:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cd
	dT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dT {
		ce = aO
		cf = bl
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dT + 1
	ce = aO
	cf = bl
	goto Z
Y:
	if aN < 4 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	iv = m.G1
	iw = m.G34
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_Format(m, ix, iv+106534, b+48)
	a = m.M
	a5 = aM
	goto e
a7:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dO == 3 {
		goto bu
	}
	aN = dO
	goto Y
bx:
	cc = 0
	if aN < cc {
		a5 = cc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	dP = m.G1
	if aN == 1 {
		goto by
	}
	dQ = 29262
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP + dQ
	iz = m.G34
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, dP+55352, b+64)
	a = m.M
	a5 = cc
	goto e
by:
	dQ = 107070
	goto bz
bt:
	iE = m.G1
	au = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if au == 0 {
		cS = iE + 107070
		cT = 1
		bF = 0
		goto I
	}
	dZ = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dZ
	iF = m.G1
	if dZ == 0 {
		cS = iF + 29262
		cT = 2
		bF = au
		goto I
	}
	d0 = 0
	iG = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iH = Fn733(m, iG, 3)
	a = m.M
	if iH < d0 {
		cV = d0
		cW = j
		cX = au
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		d = aP
		z = au
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	if d2 != 0 {
		d = aP
		z = au
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = aP
	z = au
	goto E
bd:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto aj
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	if eb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ec
	iL = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[6])))
	iM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ee == ec {
		goto bA
	}
	iN = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, i, ed)
	a = m.M
	B = iN
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = B
	if B != 0 {
		goto bC
	}
	gW = 0
bD:
	gX = gW
	gY = 0
bE:
	aF = 0
	u = gX
	v = aF
	O = d
	P = aF
	Q = i
	ag = 177
	w = aF
	R = r
	x = aF
	y = gY
	S = z
	T = A
	U = aF
	V = aF
	goto b
bA:
	iO = m.Env.PyObject_GetAttr(m, i, ed)
	a = m.M
	B = iO
	goto bB
bC:
	iP = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[7])))
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(iQ)+64))
	if eg == 0 {
		goto bF
	}
	iR = m.G1
	iS = m.Env.Py_EnterRecursiveCall(m, iR+14230)
	a = m.M
	if iS != 0 {
		goto ak
	}
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, B, ef, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eh != 0 {
		aw = eh
		goto al
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT != 0 {
		goto ak
	}
	iU = m.G1
	iV = m.G24
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetString(m, iW, iU+53042)
	a = m.M
ak:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ei
	gW = ei
	goto bD
al:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto am
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ch
	em = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[8])))
	ci = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[9])))
	iY = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ci, iY)
	a = m.M
	if aQ == ch {
		goto bG
	}
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < en {
		s = aQ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en + 1
	s = aQ
an:
	eq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+52))
	es = *(*int32)(unsafe.Add(a, uint32(eq)+56))
	if es == 0 {
		goto ao
	}
	et = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if et == 0 {
		goto ao
	}
	i2 = m.T0[et].(func(*base.Module, int32, int32) int32)(m, s, r)
	a = m.M
	p = i2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p
	F = 178
	if p != 0 {
		goto bH
	}
	e4 = 0
	e5 = s
bI:
	gS = e4
	gT = e5
	gU = F
	gV = 0
bJ:
	bE = 0
	u = gS
	v = gT
	O = d
	P = aw
	Q = i
	ag = gU
	w = bE
	R = r
	x = bE
	y = gV
	S = z
	T = A
	U = bE
	V = bE
	goto b
bF:
	ej = 0
	cg = m.Env.PyObject_Call(m, B, ef, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cg
	if cg != 0 {
		aw = cg
		goto al
	}
	gX = 0
	gY = ej
	goto bE
a:
	gR = 0
	gS = K
	gT = gR
	gU = L
	gV = gR
	goto bJ
aq:
	K = 0
	L = 178
	goto a
bG:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bK
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, eo, i0)
	a = m.M
	if i1 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	ep = Fn622(m, ci)
	a = m.M
	if ep == 0 {
		goto aq
	}
	s = ep
	goto an
ao:
	if er == 0 {
		goto bL
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(er)+12))
	if i3 != 0 {
		i4 = Fn713(m, s, r)
		a = m.M
		p = i4
		goto ap
	}
bL:
	i5 = Fn714(m, s, r)
	a = m.M
	p = i5
	goto ap
j:
	e8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e8 {
		goto ar
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e9
	if e9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ar:
	fa = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	cp = jp
bM:
	aa = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aa == 0 {
		goto bN
	}
	jq = m.G5
	if aa != jq {
		goto bO
	}
bN:
	fb = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if fb != 0 {
		cp = fb
		goto bM
	}
	cq = 0
	ab = cq
	ac = cq
	ad = cq
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fe + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	ff = m.Env.PyObject_VectorcallMethod(m, jt, b+216, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		az = ff
		goto bR
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bS:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+232))
	az = ju
bR:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fi
	if az == fi {
		goto bT
	}
	if ac == 0 {
		goto J
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fj {
		goto J
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fk
	if fk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	if ab == 0 {
		goto K
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fl {
		goto K
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fm
	if fm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	if ad == 0 {
		C = az
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fn {
		C = az
		goto k
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fo
	if fo != 0 {
		C = az
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	C = az
k:
	cD = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cD
	if cD != 0 {
		goto bU
	}
	a1 = 0
	u = a1
	v = a1
	O = d
	P = e
	Q = i
	ag = 191
	w = a1
	R = r
	x = a1
	y = a1
	S = z
	T = A
	U = C
	V = q
	goto b
bV:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		e = ay
		q = aU
		goto j
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		e = ay
		q = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = ay
	q = aU
	goto j
bH:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto as
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ev
	if ev != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	i6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i7 = m.G32
	if i6 == i7 {
		goto bW
	}
	eA = p
	eB = b + 220
	ax = 0
	eC = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ax
	g = Fn611(m, eA, eB, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g
	if ax == 0 {
		goto L
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	cj = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eF {
		goto at
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eG
	if eG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
at:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eH
	if g == eH {
		K = bq
		L = F
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i8 = m.G13
	if eI == i8 {
		goto bY
	}
	i9 = m.G11
	if eI != i9 {
		goto bZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eJ != 2 {
		aR = eJ
		goto au
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eL {
		eM = eK
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = eL + 1
	ja = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eM = ja
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eN + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	cl = br
	cm = bs
av:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto aw
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	e = cl
	q = cm
	goto j
bW:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ew {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew + 1
b2:
	ex = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ex {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ex + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bp
	ey = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ey {
		goto ax
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ez
	if ez != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	eA = bp
	eB = b + 216
	ax = bo
	eC = 2
	goto bX
bZ:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l == 0 {
		K = bq
		L = F
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cn
	ji = *(*int32)(unsafe.Add(a, uint32(l)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	ay = m.T0[co].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ay
	if ay == cn {
		eX = cn
		goto b4
	}
	aU = m.T0[co].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aU
	if aU != 0 {
		goto b5
	}
	eX = 1
b4:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		goto az
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eZ
	if eZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
az:
	e0 = 0
	jj = Fn734(m)
	a = m.M
	if jj != 0 {
		K = e0
		L = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX
	e1 = m.G1
	if ay != 0 {
		goto b6
	}
	e2 = 29262
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e1 + e2
	jk = m.G34
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, e1+55352, b+32)
	a = m.M
	K = e0
	L = F
	goto a
b8:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aS
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR + 1
b9:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aT
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		cl = aS
		cm = aT
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eS + 1
	cl = aS
	cm = aT
	goto av
au:
	if aR < 3 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jb = m.G1
	jc = m.G34
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, jb+106534, b)
	a = m.M
	K = bq
	L = F
	goto a
bY:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eO == 2 {
		goto b8
	}
	aR = eO
	goto au
ca:
	ck = 0
	if aR < ck {
		K = ck
		L = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	eP = m.G1
	if aR == 1 {
		goto cb
	}
	eQ = 29262
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eP + eQ
	jf = m.G34
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, eP+55352, b+16)
	a = m.M
	K = ck
	L = F
	goto a
cb:
	eQ = 107070
	goto cc
b5:
	e3 = 0
	jn = m.T0[co].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jo = Fn733(m, jn, 2)
	a = m.M
	if e3 <= jo {
		goto bV
	}
	e4 = e3
	e5 = l
	goto bI
b6:
	e2 = 107070
	goto b7
bO:
	fc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fc {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fc + 1
cd:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fd {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fd + 1
ce:
	jr = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	ac = cr
	ad = jr
	goto bP
l:
	Fn729(m, Z, ac, ab, ad)
	a = m.M
	u = bx
	v = by
	O = d
	P = e
	Q = i
	ag = bz
	w = bA
	R = r
	x = bB
	y = bC
	S = z
	T = A
	U = bD
	V = q
	goto b
aA:
	cR = 0
	bx = gN
	by = gO
	bz = gP
	bA = cR
	bB = cR
	bC = gQ
	bD = cR
	goto l
g:
	gN = a2
	gO = 0
	gP = a3
	gQ = a4
	goto aA
aB:
	gM = 0
	bx = gJ
	by = gK
	bz = gL
	bA = t
	bB = gM
	bC = aA
	bD = gM
	goto l
aC:
	gI = 0
	gJ = gI
	gK = gI
	gL = 184
	goto aB
aD:
	a2 = gG
	a3 = gH
	a4 = 0
	goto g
aE:
	gN = gD
	gO = gE
	gP = gF
	gQ = 0
	goto aA
aF:
	cQ = 0
	bx = gA
	by = cQ
	bz = gB
	bA = gC
	bB = cQ
	bC = cQ
	bD = bu
	goto l
M:
	bx = cL
	by = cM
	bz = cN
	bA = 0
	bB = cO
	bC = cP
	bD = bu
	goto l
N:
	gz = 0
	cL = cI
	cM = gz
	cN = cJ
	cO = gz
	cP = cK
	goto M
O:
	cI = cG
	cJ = cH
	cK = 0
	goto N
bT:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aA
	jv = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn598(m, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aA
	jw = m.G50
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn735(m, Z, jx)
	a = m.M
	if jy == aA {
		goto cf
	}
	cs = m.G1
	Fn619(m, cs+73205, 181, cs+2155)
	a = m.M
	Fn723(m, Z, b+232, b+236, b+228)
	a = m.M
	aV = 183
	jz = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[11])))
	G = Fn610(m, jz)
	a = m.M
	if G != 0 {
		goto cg
	}
	a2 = 0
	a3 = aV
	a4 = aA
	goto g
aG:
	Fn729(m, Z, ac, ab, ad)
	a = m.M
	C = gu
	goto k
cf:
	aY = 0
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	if fR == aY {
		fS = aY
		goto ch
	}
	jT = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	fS = jT
ch:
	jU = m.G51
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.G52
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = Fn654(m, fS, jX, jV)
	a = m.M
	if jY != 0 {
		goto ci
	}
	a2 = aY
	a3 = 181
	a4 = 0
	goto g
cg:
	jA = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[12])))
	jB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fq == 0 {
		goto cj
	}
	jC = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, G, fp)
	a = m.M
	t = jC
ck:
	if t == 0 {
		a2 = G
		a3 = aV
		a4 = aA
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	jE = m.G1
	bt = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bt == 0 {
		goto aC
	}
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[13])))
	jG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jH = m.G33
	if jG == jH {
		H = bt
		goto cl
	}
	ft = Fn736(m, bt, jF)
	a = m.M
	if ft == 0 {
		goto aC
	}
	H = ft
cl:
	fu = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = H
	jK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aW = Fn737(m, b+216, jK+56, fv<<25>>31+int32(uint32(fv)>>2)&7)
	a = m.M
	if aW != 0 {
		goto cm
	}
	gJ = H
	gK = 0
	gL = aV
	goto aB
cj:
	jD = m.Env.PyObject_GetAttr(m, G, fp)
	a = m.M
	t = jD
	goto ck
cm:
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	jL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jM = m.G32
	if jL == jM {
		goto cn
	}
	cv = 0
	fC = -2147483647
	aX = t
	fD = fa
co:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	aB = Fn611(m, aX, fD, fC)
	a = m.M
	Fn598(m, cv)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fE {
		goto aJ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fF
	if fF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	fG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fG {
		goto aK
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fH
	if fH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	cw = 0
	if aB == cw {
		gG = cw
		gH = aV
		goto aD
	}
	jN = Fn738(m, q, aB)
	a = m.M
	if jN == -1 {
		gD = cw
		gE = aB
		gF = aV
		goto aE
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fI {
		goto aL
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fJ
	if fJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aL:
	fK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fK {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fK + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	fL = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	fM = 0
	fN = m.Env.PyObject_VectorcallMethod(m, jP, b+204, int32(-2147483645), fM)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto aM
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	if fP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if fN != 0 {
		goto cq
	}
	a2 = fM
	a3 = 185
	a4 = 0
	goto g
cn:
	ct = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fy {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fy + 1
cr:
	fz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fz + 1
cs:
	fA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	cv = cu
	fC = 2
	aX = ct
	fD = b + 204
	goto co
cq:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn598(m, jQ)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn598(m, jR)
	a = m.M
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fQ
	jS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn598(m, jS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fQ
	gu = fN
	goto aG
ci:
	cx = m.G1
	Fn619(m, cx+73205, 181, cx+2155)
	a = m.M
	Fn723(m, Z, b+228, b+236, b+232)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if fU == 0 {
		goto ct
	}
	j0 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, e, fT)
	a = m.M
	ae = j0
cu:
	fV = 187
	if ae == 0 {
		gG = aY
		gH = fV
		goto aD
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[7])))
	bu = Fn653(m, ae, j3)
	a = m.M
	if bu == 0 {
		gD = aY
		gE = ae
		gF = fV
		goto aE
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto aO
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cv:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cy
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	aC = m.Env.PyObject_VectorcallMethod(m, j5, b+216, int32(-2147483647), cy)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto aP
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	if f0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	f1 = 188
	if aC == 0 {
		cG = cy
		cH = f1
		goto O
	}
	f2 = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[17])))
	f3 = Fn739(m, aC, j7)
	a = m.M
	if f3 < f2 {
		gA = f2
		gB = f1
		gC = aC
		goto aF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f4 {
		goto aQ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f5
	if f5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aQ:
	if f3 == 0 {
		goto m
	}
	af = 189
	aD = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[11])))
	I = Fn610(m, j9)
	a = m.M
	if I == aD {
		cG = aD
		cH = af
		goto O
	}
	ka = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[18])))
	kb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if f7 == 0 {
		goto cw
	}
	kc = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, I, f6)
	a = m.M
	n = kc
cx:
	if n != 0 {
		goto cy
	}
	f8 = 0
	cL = aD
	cM = f8
	cN = af
	cO = I
	cP = f8
	goto M
ct:
	j1 = m.Env.PyObject_GetAttr(m, e, fT)
	a = m.M
	ae = j1
	goto cu
m:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn598(m, ko)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn598(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn598(m, kq)
	a = m.M
	gu = bu
	goto aG
cw:
	kd = m.Env.PyObject_GetAttr(m, I, f6)
	a = m.M
	n = kd
	goto cx
cy:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	ke = m.G1
	bv = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bv == 0 {
		cI = aD
		cJ = af
		cK = n
		goto N
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[13])))
	kg = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kh = m.G33
	if kg == kh {
		J = bv
		goto cz
	}
	gb = Fn736(m, bv, kf)
	a = m.M
	if gb == 0 {
		cI = aD
		cJ = af
		cK = n
		goto N
	}
	J = gb
cz:
	gc = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = J
	kk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aZ = Fn737(m, b+216, kk+58, gd<<25>>31+int32(uint32(gd)>>2)&7)
	a = m.M
	if aZ == 0 {
		cL = aD
		cM = 0
		cN = af
		cO = J
		cP = n
		goto M
	}
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	kl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	km = m.G32
	if kl == km {
		goto cA
	}
	cB = 0
	gk = -2147483647
	a0 = n
	gl = fa
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aZ
	aE = Fn611(m, a0, gl, gk)
	a = m.M
	Fn598(m, cB)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gm {
		goto aT
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gn
	if gn != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aT:
	gp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gp {
		goto aU
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq
	if gq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aU:
	cC = 0
	if aE == cC {
		cG = cC
		cH = af
		goto O
	}
	kn = Fn738(m, q, aE)
	a = m.M
	if kn == -1 {
		gA = cC
		gB = af
		gC = aE
		goto aF
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gr {
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gs
	if gs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto m
cA:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gg {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = gg + 1
cC:
	gh = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = gh + 1
cD:
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gi {
		goto aV
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gj
	if gj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	cB = cA
	gk = 2
	a0 = cz
	gl = b + 204
	goto cB
bU:
	gv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gv {
		cE = cD
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gv + 1
	kr = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cE = kr
cE:
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = C
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		bw = cE
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gw + 1
	ks = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bw = ks
cF:
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = d
	gx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gx {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gx + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(bw)+24)) = A
	gy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gy {
		cF = bw
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gy + 1
	kt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cF = kt
cH:
	*(*int32)(unsafe.Add(a, uint32(cF)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bJ = cF
	bK = d
	bL = e
	bM = i
	bN = r
	bO = z
	bP = A
	bQ = C
	bR = q
	goto R
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	kv = m.G1
	kw = m.G34
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, kv+55352, b+80)
	a = m.M
	cV = cU
	cW = 0
	cX = bF
	goto H
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, gy, b, gz, bq, br, cq, bs, gA, gB, D, bb, gC, gD, gE, bc int32
	var cr, i, cs, bt, E, ct, bd, gF, gG, gH, cu, cv, cw, gI, bu, gJ int32
	var an, cx, cy, gK, gL, gM, cz, F, cA, cB, cC, cD, cE, cF, cG, gN int32
	var bv, gO, ao, cH, cI, gP, gQ, gR, cJ, u, gS, gT, bw, bx, cK, cL int32
	var cM, cN, ap, cO, aa, cP, n, cQ, cR, cS, cT, cU, gU, gV, cV, cW int32
	var be, cX, gW, cY, by, cZ, c0, aq, gX, gY, gZ, g0, bz, c1, c2, c3 int32
	var g1, g2, g3, bf, c4, bA, c5, bB, c6, c7, ar, as, c8, c9, p, da int32
	var db, g4, bC, G, at, dc, g5, g6, dd, de, df, dg, dh, au, av, di int32
	var dj, dk, dl, dm, c, d, g7, g8, g9, ha, dn, do, dp, hb, hc, y int32
	var hd, dq, he, dr, hf, hg, v, ds, dt, hh, hi, bD, bE, du, dv, dw int32
	var dx, bF, aw, dy, dz, hj, hk, ax, dA, dB, dC, bG, dD, dE, dF, bH int32
	var dG, ay, l, hl, dH, bI, hm, hn, ho, hp, az, bJ, dI, dJ, hq, dK int32
	var hr, hs, ht, hu, hv, dL, hw, dM, hx, aA, dN, hy, dO, aB, dP, dQ int32
	var dR, hz, bK, hA, aC, dS, dT, hB, hC, hD, dU, bL, H, dV, hE, bM int32
	var hF, aD, dW, dX, hG, hH, hI, dY, I, dZ, d0, d1, d2, d3, d4, hJ int32
	var hK, z, hL, d5, hM, d6, hN, hO, s, d7, d8, hP, ab, d9, hQ, hR int32
	var ea, A, eb, ec, ed, hS, hT, ee, hU, hV, hW, hX, hY, hZ, bN, bO int32
	var ef, eg, eh, ei, bP, ej, ek, aE, aF, el, em, en, eo, ep, bQ, eq int32
	var er, es, et, eu, ev, h0, bR, h1, aG, ew, ex, h2, h3, h4, ey, w int32
	var h5, h6, bS, bT, ez, eA, eB, eC, ac, aH, eD, eE, j, eF, eG, eH int32
	var eI, eJ, h7, h8, eK, eL, bg, eM, h9, eN, bU, eO, eP, aI, ia, ib int32
	var ic, id, bV, eQ, eR, eS, ie, ig, ih, bh, eT, bW, eU, eV, eW, bX int32
	var aJ, aK, eX, eY, q, eZ, e0, ii, bY, B, aL, ij, ik, e1, e2, e3 int32
	var e4, e5, J, K, e6, e7, e8, e9, fa, fb, fc, il, fd, fe, im, in int32
	var io, x, ip, iq, bZ, b0, ff, fg, fh, fi, ad, fj, aM, fk, k, fl int32
	var fm, fn, fo, fp, ir, is, fq, fr, bi, fs, it, ft, b1, fu, fv, aN int32
	var iu, iv, iw, ix, b2, fw, fx, fy, iy, iz, iA, bj, fz, b3, fA, fB int32
	var fC, b4, aO, aP, fD, fE, r, fF, fG, iB, b5, C, aQ, fH, iC, iD int32
	var fI, fJ, fK, fL, fM, L, N, fN, fO, fP, fQ, o, t, iE, O, fR int32
	var iF, fS, fT, fU, iG, iH, iI, iJ, iK, iL, iM, iN, fV, fW, bk, fX int32
	var fY, fZ, f0, f1, f2, f3, iO, f4, f5, iP, iQ, iR, ae, af, ag, bl int32
	var bm, bn, bo, f6, f7, f8, iS, f9, ga, iT, iU, iV, b6, b7, gb, gc int32
	var gd, b8, b9, ca, cb, cc, ge, P, aR, aS, aT, aU, aV, aW, gf, gg int32
	var cd, ce, cf, cg, ch, ci, ah, ai, aj, ak, al, am, gh, gi, Q, R int32
	var S, T, U, aX, aY, aZ, a0, a1, gj, gk, a2, a3, a4, a5, cj, V int32
	var W, X, Y, Z, gl, gm, ck, cl, cm, cn, co, e, f, g, h, gn int32
	var a6, a7, a8, a9, gp, gq, gr, gs, gt, gu, bp, gv, gw, gx, ba int32
	var iW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gH, g0, g3, hX, id, ih, io, ix, iA, iK, iR, iV
	cp = 0
	gy = m.G0
	b = gy - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cp
	gz = m.G1
	iW = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iW
	if l3 == cp {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto b
	}
	if bq == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd + 74331
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd + 107070
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, bd+106450, b+176)
	a = m.M
b:
	gx = m.G1
	Fn780(m, gx+74304, 1413, gx+2244)
	a = m.M
	ba = 0
f:
	m.G0 = b + 240
	return ba
D:
	if a8 == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	if a6 == 0 {
		goto q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a7 == 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gt {
		goto r
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gu
	if gu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bp == 0 {
		ba = a9
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gv {
		ba = a9
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gw
	if gw != 0 {
		ba = a9
		goto f
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ba = a9
	goto f
a:
	gn = m.G1
	Fn780(m, gn+74304, h, gn+2244)
	a = m.M
	a6 = e
	a7 = f
	a8 = g
	a9 = bt
	goto D
aO:
	cw = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[22])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bu, gJ)
	a = m.M
	if an == 0 {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		F = an
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cx + 1
	F = an
E:
	cA = 0
	cB = m.Env.PySequence_Contains(m, F, E)
	a = m.M
	if cA <= cB {
		goto aQ
	}
	b8 = E
	b9 = i
	ca = F
	cb = cA
	cc = 1429
F:
	ge = 0
	P = b8
	aR = b9
	aS = ca
	aT = cb
	aU = cc
	aV = ge
	aW = ge
g:
	gf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gf {
		goto G
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gg
	if gg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	cd = aS
	ce = aR
	cf = aV
	cg = aT
	ch = aU
	ci = aW
aR:
	if cd == 0 {
		Q = ce
		R = cf
		S = cg
		T = ch
		U = ci
		goto c
	}
	ah = cd
	ai = ce
	aj = cf
	ak = cg
	al = ch
	am = ci
s:
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		Q = ai
		R = aj
		S = ak
		T = al
		U = am
		goto c
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		Q = ai
		R = aj
		S = ak
		T = al
		U = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	R = aj
	S = ak
	T = al
	U = am
c:
	if U == 0 {
		a2 = Q
		a3 = R
		a4 = S
		a5 = T
		goto t
	}
	aX = Q
	aY = R
	aZ = S
	a0 = T
	a1 = U
H:
	gj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gj {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto t
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gk
	if gk != 0 {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto t
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
t:
	cj = 0
	if a3 == cj {
		e = cj
		f = a2
		g = a4
		h = a5
		goto a
	}
	V = cj
	W = a2
	X = a3
	Y = a4
	Z = a5
h:
	gl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gl {
		e = V
		f = W
		g = Y
		h = Z
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		e = V
		f = W
		g = Y
		h = Z
		goto a
	}
	ck = V
	cl = W
	cm = X
	cn = Y
	co = Z
I:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = ck
	f = cl
	g = cn
	h = co
	goto a
aS:
	if D == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
u:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aT:
	bt = 0
	E = Fn948(m, i, bt, bt)
	a = m.M
	if E != 0 {
		goto aO
	}
	ct = 0
	e = ct
	f = i
	g = ct
	h = 1429
	goto a
B:
	if l2 != 1 {
		goto aN
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cr + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	i = bc
	goto u
C:
	bs = 0
	gA = m.G1
	gB = Fn927(m, l3, l1+l2<<2, b+232, bs, b+228, l2, bq, gA+74331, bs)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gB < bs {
		goto aS
	}
	if l2 != 0 {
		i = D
		goto u
	}
	if D != 0 {
		i = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb + 74331
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bb + 107070
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, bb+106450, b+208)
	a = m.M
	goto b
aM:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	goto C
J:
	gd = 0
	b8 = E
	b9 = i
	ca = gd
	cb = gd
	cc = 1429
	goto F
aP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aW
	}
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cy, gL)
	a = m.M
	if gM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cz = Fn783(m, bu)
	a = m.M
	if cz == 0 {
		goto J
	}
	F = cz
	goto E
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto K
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if cB != 1 {
		goto aX
	}
	cG = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[22])))
	bv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[26])))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bv, gO)
	a = m.M
	if ao == 0 {
		goto aY
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		u = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH + 1
	u = ao
M:
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gT = m.G32
	if gS == gT {
		goto aZ
	}
	ap = u
	cO = b + 236
	aa = 0
	cP = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
	n = Fn772(m, ap, cO, cP)
	a = m.M
	if aa == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if n == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = m.G13
	if cU == gU {
		goto a1
	}
	gV = m.G11
	if cU != gV {
		goto a2
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cV != 2 {
		aq = cV
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cX {
		cY = cW
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cX + 1
	gW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = gW
a3:
	by = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if cZ <= 1073741823 {
		bB = by
		c6 = cZ
		c7 = be
		goto P
	}
	ar = by
	as = be
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		au = ar
		av = as
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 == 0 {
		df = ar
		dg = n
		dh = as
		goto R
	}
	au = ar
	av = as
i:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto S
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	c = au
	d = av
T:
	g7 = m.G26
	if c == g7 {
		goto U
	}
	g8 = m.G14
	if c == g8 {
		goto U
	}
	g9 = m.G5
	if c != g9 {
		goto a4
	}
U:
	ha = m.G26
	dp = base.B2i32(c == ha)
a5:
	if dp != 0 {
		goto a6
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[27])))
	y = Fn769(m, hc)
	a = m.M
	if y != 0 {
		goto a7
	}
	e = 0
	f = c
	g = d
	h = 1434
	goto a
w:
	gc = 0
	e = gc
	f = i
	g = gc
	h = 1430
	goto a
x:
	gb = 0
	ah = n
	ai = i
	aj = b6
	ak = gb
	al = b7
	am = gb
	goto s
V:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto W
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	iS = Fn1035(m)
	a = m.M
	if iS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f6
	f9 = m.G1
	if G != 0 {
		goto a9
	}
	ga = 29262
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9 + ga
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, f9+55352, b+160)
	a = m.M
a8:
	Q = i
	R = 0
	S = 0
	T = 1430
	U = G
	goto c
aX:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		c = i
		d = dk
		goto T
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	c = i
	d = dm
	goto T
aY:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bb
	}
	gP = m.G20
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cI, gQ)
	a = m.M
	if gR == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cJ = Fn783(m, bv)
	a = m.M
	if cJ == 0 {
		goto w
	}
	u = cJ
	goto M
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cK {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cK + 1
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cL + 1
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	ap = bw
	cO = b + 232
	aa = bx
	cP = 2
	goto a0
R:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	au = df
	av = dh
	goto i
be:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	g4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	G = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if G != 0 {
		goto bf
	}
	f6 = 0
	goto V
Z:
	b6 = 0
	b7 = 1430
	goto x
a2:
	p = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if p != 0 {
		goto be
	}
	goto Z
P:
	*(*int32)(unsafe.Add(a, uint32(bB))) = c6 + 1
	ar = bB
	as = c7
	goto Q
bg:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c4 + 1
bh:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= c5 {
		ar = bA
		as = bf
		goto Q
	}
	bB = bA
	c6 = c5
	c7 = bf
	goto P
O:
	if aq < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	gX = m.G1
	gY = m.G34
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+106534, b+128)
	a = m.M
	goto Z
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c0 == 2 {
		goto bg
	}
	aq = c0
	goto O
bi:
	bz = 0
	c1 = 1430
	if aq < bz {
		b6 = bz
		b7 = c1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	c2 = m.G1
	if aq == 1 {
		goto bj
	}
	c3 = 29262
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2 + c3
	g1 = m.G34
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, c2+55352, b+144)
	a = m.M
	b6 = bz
	b7 = c1
	goto x
bj:
	c3 = 107070
	goto bk
bf:
	at = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if at == 0 {
		f6 = 1
		goto V
	}
	dc = 0
	g5 = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	g6 = Fn1038(m, g5, 2)
	a = m.M
	if !(dc <= g6) {
		P = at
		aR = i
		aS = 0
		aT = dc
		aU = 1430
		aV = p
		aW = G
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		au = at
		av = G
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		au = at
		av = G
		goto i
	}
	df = at
	dg = p
	dh = G
	goto R
a4:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dn <= do {
		dp = do
		goto a5
	}
	e = dn
	f = c
	g = d
	h = 1433
	goto a
a6:
	ay = 0
	l = Fn948(m, c, ay, ay)
	a = m.M
	if l != 0 {
		goto bl
	}
	e = ay
	f = c
	g = d
	h = 1436
	goto a
a7:
	hd = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[28])))
	he = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dr == 0 {
		goto bm
	}
	hf = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, y, dq)
	a = m.M
	v = hf
bn:
	if v != 0 {
		goto bo
	}
	aX = c
	aY = 0
	aZ = d
	a0 = 1434
	a1 = y
	goto H
bm:
	hg = m.Env.PyObject_GetAttr(m, y, dq)
	a = m.M
	v = hg
	goto bn
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto aa
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	hh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hi = m.G32
	if hh == hi {
		goto bp
	}
	bF = 0
	aw = v
	dy = b + 236
	dz = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hk
	ax = Fn772(m, aw, dy, dz)
	a = m.M
	Fn746(m, bF)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		goto ab
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ab:
	dC = 1434
	bG = 0
	if ax == bG {
		e = bG
		f = c
		g = d
		h = dC
		goto a
	}
	dD = 0
	Fn815(m, ax, dD, dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		e = bG
		f = c
		g = d
		h = dC
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	bH = 0
	dG = 1434
	if dF == bH {
		ck = bH
		cl = c
		cm = ax
		cn = d
		co = dG
		goto I
	}
	e = bH
	f = c
	g = d
	h = dG
	goto a
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
br:
	dv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dv {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dv + 1
bs:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	bF = bE
	aw = bD
	dy = b + 232
	dz = 2
	goto bq
bl:
	hl = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[24])))
	if l == dH {
		goto ad
	}
	bI = 0
	hm = m.G5
	if l == hm {
		aB = bI
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ho = m.G33
	if hn != ho {
		goto bt
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hp != 1 {
		aB = bI
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = az & 32
	dI = int32(uint32(az)>>2) & 7
	if dI == 1 {
		goto bu
	}
	if dI != 2 {
		goto bv
	}
	if bJ == 0 {
		goto bw
	}
	if az&64 != 0 {
		goto bx
	}
	dJ = 28
by:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(l+dJ))))
	aA = hq
k:
	if aA == 34 {
		goto ad
	}
	aB = bI
j:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto ae
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if aB == 0 {
		goto bz
	}
	dR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[22])))
	bK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[30])))
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bK, hA)
	a = m.M
	if aC == 0 {
		goto bA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		x = aC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dS + 1
	x = aC
af:
	ip = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iq = m.G32
	if ip == iq {
		goto bB
	}
	ad = 0
	fj = b + 236
	aM = x
	fk = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
	k = Fn772(m, aM, fj, fk)
	a = m.M
	if ad == 0 {
		goto y
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fl {
		goto y
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fm
	if fm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto ag
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	if k != 0 {
		goto bD
	}
	e = 0
	f = c
	g = d
	h = 1437
	goto a
ad:
	aB = 1
	goto j
bt:
	dN = 0
	hy = m.Env.PyObject_RichCompare(m, l, dH, int32(2))
	a = m.M
	dO = Fn963(m, hy)
	a = m.M
	if dN <= dO {
		aB = dO
		goto j
	}
	cd = l
	ce = c
	cf = 0
	cg = d
	ch = 1436
	ci = dN
	goto aR
bv:
	if bJ == 0 {
		goto bE
	}
	if az&64 != 0 {
		goto bF
	}
	dL = 28
bG:
	dM = l + dL
bH:
	hx = *(*int32)(unsafe.Add(a, uint32(dM)))
	aA = hx
	goto k
bw:
	hu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
	aA = hv
	goto k
bu:
	if bJ == 0 {
		goto bI
	}
	if az&64 != 0 {
		goto bJ
	}
	dK = 28
bK:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l+dK))))
	aA = hr
	goto k
bx:
	dJ = 20
	goto by
bI:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	aA = ht
	goto k
bJ:
	dK = 20
	goto bK
bE:
	hw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = hw
	goto bH
bF:
	dL = 20
	goto bG
l:
	ah = bm
	ai = c
	aj = bn
	ak = d
	al = bo
	am = 0
	goto s
d:
	bl = 0
	if ae == bl {
		Q = c
		R = bl
		S = d
		T = af
		U = ag
		goto c
	}
	P = ae
	aR = c
	aS = bl
	aT = d
	aU = af
	aV = bl
	aW = ag
	goto g
ah:
	f0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f0 {
		goto ai
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f1
	if f1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	f2 = 0
	f3 = 1437
	iO = Fn1035(m)
	a = m.M
	if iO != 0 {
		ae = C
		af = f3
		ag = f2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	f4 = m.G1
	if C != 0 {
		goto bL
	}
	f5 = 29262
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4 + f5
	iP = m.G34
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, f4+55352, b+112)
	a = m.M
	ae = C
	af = f3
	ag = f2
	goto d
e:
	iE = m.G5
	if d == iE {
		goto m
	}
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O != 0 {
		goto bN
	}
	e = o
	f = t
	g = d
	h = 1444
	goto a
aj:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = fP
	t = fQ
	goto e
bz:
	bL = 0
	H = Fn948(m, c, bL, bL)
	a = m.M
	if H != 0 {
		goto bO
	}
	e = bL
	f = c
	g = d
	h = 1438
	goto a
bA:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ak
	}
	hB = m.G20
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dT, hC)
	a = m.M
	if hD != 0 {
		goto bP
	}
	e = ay
	f = c
	g = d
	h = 1437
	goto a
ak:
	dU = Fn783(m, bK)
	a = m.M
	if dU != 0 {
		x = dU
		goto af
	}
	e = ay
	f = c
	g = d
	h = 1437
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bO:
	dV = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[22])))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[25])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bM, hF)
	a = m.M
	if aD == 0 {
		goto bQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		I = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW + 1
	I = aD
al:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, I, H)
	a = m.M
	if dZ <= d0 {
		goto bR
	}
	ah = H
	ai = c
	aj = I
	ak = d
	al = 1438
	am = dZ
	goto s
am:
	bm = H
	bn = 0
	bo = 1438
	goto l
bQ:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bS
	}
	hG = m.G20
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dX, hH)
	a = m.M
	if hI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dY = Fn783(m, bM)
	a = m.M
	if dY == 0 {
		goto am
	}
	I = dY
	goto al
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if d0 != 1 {
		goto bT
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[27])))
	z = Fn769(m, hK)
	a = m.M
	if z != 0 {
		goto bU
	}
	e = 0
	f = c
	g = d
	h = 1439
	goto a
bT:
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[22])))
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[31])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bR, h1)
	a = m.M
	if aG == 0 {
		goto bV
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		w = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew + 1
	w = aG
ap:
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h6 = m.G32
	if h5 == h6 {
		goto bW
	}
	ac = 0
	aH = w
	eD = b + 236
	eE = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	j = Fn772(m, aH, eD, eE)
	a = m.M
	if ac == 0 {
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eF {
		goto z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eG
	if eG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	eH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	if j == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h7 = m.G13
	if eJ == h7 {
		goto bY
	}
	h8 = m.G11
	if eJ != h8 {
		goto bZ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eK != 2 {
		aI = eK
		goto ar
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		eN = eL
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eM + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eN = h9
b0:
	bU = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eO <= 1073741823 {
		eV = bg
		eW = eO
		bX = bU
		goto as
	}
	aJ = bg
	aK = bU
at:
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		J = aJ
		K = aK
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY == 0 {
		e3 = aJ
		e4 = j
		e5 = aK
		goto au
	}
	J = aJ
	K = aK
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		o = J
		t = K
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		o = J
		t = K
		goto e
	}
	fP = J
	fQ = K
	goto aj
bU:
	hL = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[28])))
	hM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if d6 == 0 {
		goto b1
	}
	hN = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, z, d5)
	a = m.M
	s = hN
b2:
	if s != 0 {
		goto b3
	}
	b8 = z
	b9 = c
	ca = 0
	cb = d
	cc = 1439
	goto F
b1:
	hO = m.Env.PyObject_GetAttr(m, z, d5)
	a = m.M
	s = hO
	goto b2
b3:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	hP = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[32])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	ea = 0
	A = m.Env.PyObject_VectorcallMethod(m, hR, b+232, int32(-2147483646), ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	if A == 0 {
		aX = c
		aY = ea
		aZ = d
		a0 = 1440
		a1 = s
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hS = m.G33
	if ed == hS {
		goto b5
	}
	hT = m.G5
	if A != hT {
		ee = m.G1
		hU = *(*int32)(unsafe.Add(a, uint32(ed)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ee + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = hU
		hV = m.G16
		hW = *(*int32)(unsafe.Add(a, uint32(hV)))
		hX = m.Env.PyErr_Format(m, hW, ee+29027, b)
		a = m.M
		ae = A
		af = 1440
		ag = s
		goto d
	}
b5:
	hY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hZ = m.G32
	if hY == hZ {
		goto b6
	}
	bP = 0
	ej = b + 236
	ek = -2147483647
	aE = s
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	aF = Fn772(m, aE, ej, ek)
	a = m.M
	Fn746(m, bP)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ay:
	ep = 1439
	bQ = 0
	if aF == bQ {
		e = bQ
		f = c
		g = d
		h = ep
		goto a
	}
	eq = 0
	Fn815(m, aF, eq, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		e = bQ
		f = c
		g = d
		h = ep
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	et = 0
	eu = 1439
	if es != 0 {
		e = et
		f = c
		g = d
		h = eu
		goto a
	}
	ck = et
	cl = c
	cm = aF
	cn = d
	co = eu
	goto I
b6:
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ef {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ef + 1
b8:
	eg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg + 1
b9:
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	bP = bO
	ej = b + 232
	ek = 2
	aE = bN
	goto b7
A:
	e = 0
	f = c
	g = d
	h = 1442
	goto a
bV:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto ca
	}
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, ex, h3)
	a = m.M
	if h4 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ey = Fn783(m, bR)
	a = m.M
	if ey == 0 {
		goto A
	}
	w = ey
	goto ap
bW:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ez {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ez + 1
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eA {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eA + 1
cc:
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	ac = bT
	aH = bS
	eD = b + 232
	eE = 2
	goto bX
aB:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	fb = 0
	fc = 1442
	il = Fn1035(m)
	a = m.M
	if il != 0 {
		ae = B
		af = fc
		ag = fb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	fd = m.G1
	if B != 0 {
		goto cd
	}
	fe = 29262
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd + fe
	im = m.G34
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fd+55352, b+64)
	a = m.M
	ae = B
	af = fc
	ag = fb
	goto d
au:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	J = e3
	K = e5
	goto n
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eZ {
		goto aD
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e0
	if e0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	B = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if B != 0 {
		goto cg
	}
	e8 = 0
	goto aB
aE:
	V = 0
	W = c
	X = j
	Y = d
	Z = 1442
	goto h
bZ:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto cf
	}
	goto aE
as:
	*(*int32)(unsafe.Add(a, uint32(bX))) = eW + 1
	aJ = eV
	aK = bX
	goto at
ch:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eT + 1
ci:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741824 <= eU {
		aJ = bh
		aK = bW
		goto at
	}
	eV = bh
	eW = eU
	bX = bW
	goto as
ar:
	if aI < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ia = m.G1
	ib = m.G34
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, ia+106534, b+32)
	a = m.M
	goto aE
bY:
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eP == 2 {
		goto ch
	}
	aI = eP
	goto ar
cj:
	bV = 0
	eQ = 1442
	if aI < bV {
		V = bV
		W = c
		X = j
		Y = d
		Z = eQ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eR = m.G1
	if aI == 1 {
		goto ck
	}
	eS = 29262
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + eS
	ie = m.G34
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, eR+55352, b+48)
	a = m.M
	V = bV
	W = c
	X = j
	Y = d
	Z = eQ
	goto h
ck:
	eS = 107070
	goto cl
cg:
	aL = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aL == 0 {
		e8 = 1
		goto aB
	}
	ij = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ik = Fn1038(m, ij, 2)
	a = m.M
	if !(0 <= ik) {
		P = B
		aR = c
		aS = q
		aT = d
		aU = 1442
		aV = 0
		aW = aL
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		J = B
		K = aL
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		J = B
		K = aL
		goto n
	}
	e3 = B
	e4 = q
	e5 = aL
	goto au
cd:
	fe = 107070
	goto ce
bB:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ff {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ff + 1
cm:
	fg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fg + 1
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	ad = b0
	fj = b + 232
	aM = bZ
	fk = 2
	goto bC
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ir = m.G13
	if fp == ir {
		goto co
	}
	is = m.G11
	if fp != is {
		goto cp
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fq != 2 {
		aN = fq
		goto aG
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fs {
		ft = fr
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fs + 1
	it = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ft = it
cq:
	b1 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fu <= 1073741823 {
		fB = bi
		fC = fu
		b4 = b1
		goto aH
	}
	aO = bi
	aP = b1
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fD {
		L = aO
		N = aP
		goto o
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	if fE == 0 {
		fK = aO
		fL = k
		fM = aP
		goto aJ
	}
	L = aO
	N = aP
o:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		o = L
		t = N
		goto e
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		o = L
		t = N
		goto e
	}
	fP = L
	fQ = N
	goto aj
aJ:
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	L = fK
	N = fM
	goto o
cr:
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		goto aK
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fG
	if fG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	iB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iB)+112))
	C = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if C != 0 {
		goto cs
	}
	fZ = 0
	goto ah
aL:
	bm = k
	bn = 0
	bo = 1437
	goto l
cp:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto cr
	}
	goto aL
aH:
	*(*int32)(unsafe.Add(a, uint32(b4))) = fC + 1
	aO = fB
	aP = b4
	goto aI
ct:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
cu:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= fA {
		aO = bj
		aP = b3
		goto aI
	}
	fB = bj
	fC = fA
	b4 = b3
	goto aH
aG:
	if aN < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	iu = m.G1
	iv = m.G34
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, iu+106534, b+80)
	a = m.M
	goto aL
co:
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fv == 2 {
		goto ct
	}
	aN = fv
	goto aG
cv:
	b2 = 0
	fw = 1437
	if aN < b2 {
		bm = k
		bn = b2
		bo = fw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	fx = m.G1
	if aN == 1 {
		goto cw
	}
	fy = 29262
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx + fy
	iy = m.G34
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, fx+55352, b+96)
	a = m.M
	bm = k
	bn = b2
	bo = fw
	goto l
cw:
	fy = 107070
	goto cx
cs:
	aQ = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aQ == 0 {
		fZ = 1
		goto ah
	}
	fH = 0
	iC = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	iD = Fn1038(m, iC, 2)
	a = m.M
	if !(fH <= iD) {
		P = C
		aR = c
		aS = fH
		aT = d
		aU = 1437
		aV = aQ
		aW = r
		goto g
	}
	fI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fI {
		L = C
		N = aQ
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fJ
	if fJ != 0 {
		L = C
		N = aQ
		goto o
	}
	fK = C
	fL = r
	fM = aQ
	goto aJ
m:
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk != 0 {
		goto cy
	}
	e = o
	f = t
	g = d
	h = 1445
	goto a
bN:
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fR + 1
cz:
	iF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(iF))) = d
	fS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+56))
	if fT == 0 {
		goto cA
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	if fU != 0 {
		goto cB
	}
cA:
	iG = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iG
	iH = m.G1
	iI = m.G16
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+10760, b+16)
	a = m.M
cC:
	V = o
	W = t
	X = O
	Y = d
	Z = 1444
	goto h
cD:
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto m
cB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[34])))
	iN = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, o, iM, O)
	a = m.M
	if 0 <= iN {
		goto cD
	}
	goto cC
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fX + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = o
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fY + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = t
	a6 = o
	a7 = t
	a8 = d
	a9 = bk
	goto D
bL:
	f5 = 107070
	goto bM
a9:
	ga = 107070
	goto ba
}
func Fn2572(m *base.Module) int32 {
	a := m.M
	var bQ, b, aB, c, L, bR, bS, bT, bU, bV, bW, bX, aC, h, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aD, f, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aE, am, cp, cq, cr int32
	var cs, ct, aF, C, cu, cv, cw, cx, cy, cz, cA, cB, aG, N, cC, cD int32
	var cE, cF, cG, cH, cI, aH, k, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aI, an, cV, cW, cX, cY, cZ, aJ, i, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, aK, ab, dd, de, df, dg, dh int32
	var di, aL, ao, dj, dk, dl, dm, dn, aM, t, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, aN, ap, dx, dy, dz, dA, dB, aO, z, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, aP, aq, dK, dL, dM, dN, dO, aQ, ac, dP, dQ, dR int32
	var dS, dT, dU, aR, ar, dV, dW, dX, dY, dZ, aS, ad, d0, d1, d2, d3 int32
	var d4, d5, aT, l, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, aU int32
	var O, eh, ei, ej, ek, el, em, en, aV, D, eo, ep, eq, er, es, et int32
	var eu, ev, aW, as, ew, ex, ey, ez, eA, aX, at, eB, eC, eD, eE, eF int32
	var aY, ae, eG, eH, eI, eJ, eK, eL, aZ, n, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, a0, A, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, a1, E, e7, e8, e9, fa, fb, fc, fd, a2, P, fe, ff, fg, fh int32
	var fi, fj, fk, a3, Q, fl, fm, fn, fo, fp, fq, fr, a4, R, fs, ft int32
	var fu, fv, fw, fx, fy, a5, B, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var a6, S, fI, fJ, fK, fL, fM, fN, fO, a7, au, fP, fQ, fR, fS, fT int32
	var a8, u, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, a9, p, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, ba, v, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, bb, F, gq, gr, gs, gt, gu, gv, gw, gx, bc int32
	var af, gy, gz, gA, gB, gC, gD, bd, ag, gE, gF, gG, gH, gI, gJ, be int32
	var av, gK, gL, gM, gN, gO, bf, ah, gP, gQ, gR, gS, gT, gU, bg, j int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, bh, o, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bi, q, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, hu, bj, e, hv, hw, hx, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, bk, r, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, bl, s, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, bm, G, h5, h6, h7, h8, h9, ia, ib, ic, bn, H, id, ie int32
	var ig, ih, ii, ij, ik, il, bo, d, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, bp, w, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, bq, T, iO, iP, iQ, iR, iS, iT, iU, br int32
	var U, iV, iW, iX, iY, iZ, i0, i1, bs, V, i2, i3, i4, i5, i6, i7 int32
	var i8, bt, I, i9, ja, jb, jc, jd, je, jf, jg, bu, aw, jh, ji, jj int32
	var jk, jl, bv, ai, jm, jn, jo, jp, jq, jr, bw, x, js, jt, ju, jv int32
	var jw, jx, jy, jz, jA, jB, bx, J, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var by, K, jK, jL, jM, jN, jO, jP, jQ, jR, bz, g, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, bA, aj, j6, j7, j8, j9 int32
	var ka, kb, bB, ak, kc, kd, ke, kf, kg, kh, bC, al, ki, kj, kk, kl int32
	var km, kn, bD, y, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, bE, W int32
	var ky, kz, kA, kB, kC, kD, kE, bF, X, kF, kG, kH, kI, kJ, kK, kL int32
	var bG, Y, kM, kN, kO, kP, kQ, kR, kS, bH, ax, kT, kU, kV, kW, kX int32
	var bI, Z, kY, kZ, k0, k1, k2, k3, k4, bJ, aa, k5, k6, k7, k8, k9 int32
	var la, lb, bK, bL, bM, az, bN, aA, bO, bP, ay int32
	var lc, ld, le, lf, lg int64
	bQ = m.G0
	b = bQ - 352
	m.G0 = b
	aB = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ay = aB
		goto b
	}
	L = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	bW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	aC = Fn2592(m, b+284, b+288, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42]))) = aC
	if aC == 0 {
		goto a
	}
	h = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aD = Fn2592(m, b+280, b+288, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))) = aD
	if aD == 0 {
		goto a
	}
	f = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	aE = Fn2592(m, b+276, b+288, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	cs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[41])))
	aF = Fn2592(m, b+272, b+288, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64]))) = aF
	if aF == 0 {
		goto a
	}
	C = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	aG = Fn2592(m, b+268, b+288, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72]))) = aG
	if aG == 0 {
		goto a
	}
	N = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	aH = Fn2592(m, b+264, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cU
	aI = Fn2592(m, b+260, b+288, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))) = aI
	if aI == 0 {
		goto a
	}
	an = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
	cY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	aJ = Fn2592(m, b+256, b+288, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92]))) = aJ
	if aJ == 0 {
		goto a
	}
	i = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	aK = Fn2592(m, b+252, b+288, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = aK
	if aK == 0 {
		goto a
	}
	ab = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[39])))
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[108])))
	di = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[109])))
	aL = Fn2592(m, b+248, b+288, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110]))) = aL
	if aL == 0 {
		goto a
	}
	ao = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[112])))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[113])))
	aM = Fn2592(m, b+244, b+288, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[114]))) = aM
	if aM == 0 {
		goto a
	}
	t = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ds
	lc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = lc
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	aN = Fn2592(m, b+240, b+288, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))) = aN
	if aN == 0 {
		goto a
	}
	ap = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39])))
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[124])))
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[125])))
	aO = Fn2592(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126]))) = aO
	if aO == 0 {
		goto a
	}
	z = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dF
	ld = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ld
	dG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	aP = Fn2592(m, b+232, b+288, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131]))) = aP
	if aP == 0 {
		goto a
	}
	aq = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[133])))
	dO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	aQ = Fn2592(m, b+228, b+288, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[135]))) = aQ
	if aQ == 0 {
		goto a
	}
	ac = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	dT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[137])))
	dU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	aR = Fn2592(m, b+224, b+288, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[139]))) = aR
	if aR == 0 {
		goto a
	}
	ar = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	dY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[141])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[142])))
	aS = Fn2592(m, b+220, b+288, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143]))) = aS
	if aS == 0 {
		goto a
	}
	ad = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	aT = Fn2592(m, b+216, b+288, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147]))) = aT
	if aT == 0 {
		goto a
	}
	l = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ec
	le = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = base.I64_rotl(le, int64(32))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	ee = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	ef = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	eg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eg
	aU = Fn2592(m, b+212, b+288, ef, ee, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))) = aU
	if aU == 0 {
		goto a
	}
	O = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	em = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[158])))
	en = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[159])))
	aV = Fn2592(m, b+208, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[160]))) = aV
	if aV == 0 {
		goto a
	}
	D = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = er
	es = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = es
	et = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	aW = Fn2592(m, b+204, b+288, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[164]))) = aW
	if aW == 0 {
		goto a
	}
	as = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	ez = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[166])))
	eA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[167])))
	aX = Fn2592(m, b+200, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[168]))) = aX
	if aX == 0 {
		goto a
	}
	at = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	eE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[170])))
	eF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[171])))
	aY = Fn2592(m, b+196, b+288, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[172]))) = aY
	if aY == 0 {
		goto a
	}
	ae = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[176])))
	aZ = Fn2592(m, b+192, b+288, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177]))) = aZ
	if aZ == 0 {
		goto a
	}
	n = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	eV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	eW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	eX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eX
	a0 = Fn2592(m, b+188, b+288, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186]))) = a0
	if a0 == 0 {
		goto a
	}
	A = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[189])))
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[190])))
	a1 = Fn2592(m, b+184, b+288, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191]))) = a1
	if a1 == 0 {
		goto a
	}
	E = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e7
	lf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = lf
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	a2 = Fn2592(m, b+180, b+288, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195]))) = a2
	if a2 == 0 {
		goto a
	}
	P = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	fj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[197])))
	fk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[198])))
	a3 = Fn2592(m, b+176, b+288, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[199]))) = a3
	if a3 == 0 {
		goto a
	}
	Q = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	fq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[201])))
	fr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[202])))
	a4 = Fn2592(m, b+172, b+288, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203]))) = a4
	if a4 == 0 {
		goto a
	}
	R = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	fx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[205])))
	fy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206])))
	a5 = Fn2592(m, b+168, b+288, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207]))) = a5
	if a5 == 0 {
		goto a
	}
	B = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	fH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	a6 = Fn2592(m, b+164, b+288, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[212]))) = a6
	if a6 == 0 {
		goto a
	}
	S = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	fN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214])))
	fO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	a7 = Fn2592(m, b+160, b+288, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[216]))) = a7
	if a7 == 0 {
		goto a
	}
	au = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	fS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[218])))
	fT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[219])))
	a8 = Fn2592(m, b+156, b+288, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[220]))) = a8
	if a8 == 0 {
		goto a
	}
	u = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222])))
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[223])))
	a9 = Fn2592(m, b+152, b+288, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224]))) = a9
	if a9 == 0 {
		goto a
	}
	p = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	gc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	gd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	ge = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ge
	ba = Fn2592(m, b+148, b+288, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231]))) = ba
	if ba == 0 {
		goto a
	}
	v = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	gn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	gp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	bb = Fn2592(m, b+144, b+288, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235]))) = bb
	if bb == 0 {
		goto a
	}
	F = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[239])))
	gx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	bc = Fn2592(m, b+140, b+288, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241]))) = bc
	if bc == 0 {
		goto a
	}
	af = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[243])))
	gD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[244])))
	bd = Fn2592(m, b+136, b+288, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[245]))) = bd
	if bd == 0 {
		goto a
	}
	ag = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	gI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[247])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[244])))
	be = Fn2592(m, b+132, b+288, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[248]))) = be
	if be == 0 {
		goto a
	}
	av = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	gN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[250])))
	gO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[251])))
	bf = Fn2592(m, b+128, b+288, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[252]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	gT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[254])))
	gU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[255])))
	bg = Fn2592(m, b+124, b+288, gS, gT, gU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[256]))) = bg
	if bg == 0 {
		goto a
	}
	j = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	bh = Fn2592(m, b+120, b+288, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	hh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	hi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	hj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hj
	bi = Fn2592(m, b+116, b+288, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268]))) = bi
	if bi == 0 {
		goto a
	}
	q = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	hs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[269])))
	ht = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	hu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hu
	bj = Fn2592(m, b+112, b+288, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[272]))) = bj
	if bj == 0 {
		goto a
	}
	e = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hD
	lg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = lg
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	bk = Fn2592(m, b+108, b+288, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281]))) = bk
	if bk == 0 {
		goto a
	}
	r = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	hR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[283])))
	hS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[284])))
	hT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hT
	bl = Fn2592(m, b+104, b+288, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[286]))) = bl
	if bl == 0 {
		goto a
	}
	s = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	h3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[289])))
	h4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h4
	bm = Fn2592(m, b+100, b+288, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	ib = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[294])))
	ic = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[295])))
	bn = Fn2592(m, b+96, b+288, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[296]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[299])))
	il = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[300])))
	bo = Fn2592(m, b+92, b+288, ij, ik, il, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301]))) = bo
	if bo == 0 {
		goto a
	}
	d = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	bp = Fn2592(m, b+88, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310]))) = bp
	if bp == 0 {
		goto a
	}
	w = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	iM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[313])))
	iN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[314])))
	bq = Fn2592(m, b+84, b+288, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[315]))) = bq
	if bq == 0 {
		goto a
	}
	T = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	iT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[317])))
	iU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[318])))
	br = Fn2592(m, b+80, b+288, iS, iT, iU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[319]))) = br
	if br == 0 {
		goto a
	}
	U = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	i0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[322])))
	i1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[323])))
	bs = Fn2592(m, b+76, b+288, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[324]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	i7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	i8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[327])))
	bt = Fn2592(m, b+72, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[328]))) = bt
	if bt == 0 {
		goto a
	}
	I = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	jf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	jg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[330])))
	bu = Fn2592(m, b+68, b+288, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[331]))) = bu
	if bu == 0 {
		goto a
	}
	aw = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	jk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[112])))
	jl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[333])))
	bv = Fn2592(m, b+64, b+288, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[334]))) = bv
	if bv == 0 {
		goto a
	}
	ai = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	jq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[336])))
	jr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[337])))
	bw = Fn2592(m, b+60, b+288, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[338]))) = bw
	if bw == 0 {
		goto a
	}
	x = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	jA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343])))
	jB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[344])))
	bx = Fn2592(m, b+56, b+288, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[345]))) = bx
	if bx == 0 {
		goto a
	}
	J = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	jI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[350])))
	jJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[351])))
	by = Fn2592(m, b+52, b+288, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[352]))) = by
	if by == 0 {
		goto a
	}
	K = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
	jQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[354])))
	jR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[355])))
	bz = Fn2592(m, b+48, b+288, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[356]))) = bz
	if bz == 0 {
		goto a
	}
	g = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	bA = Fn2592(m, b+44, b+288, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364]))) = bA
	if bA == 0 {
		goto a
	}
	aj = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[39])))
	ka = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[366])))
	kb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[367])))
	bB = Fn2592(m, b+40, b+288, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[368]))) = bB
	if bB == 0 {
		goto a
	}
	ak = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
	kg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[370])))
	kh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[371])))
	bC = Fn2592(m, b+36, b+288, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[372]))) = bC
	if bC == 0 {
		goto a
	}
	al = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[39])))
	km = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[374])))
	kn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[375])))
	bD = Fn2592(m, b+32, b+288, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[376]))) = bD
	if bD == 0 {
		goto a
	}
	y = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	kw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	kx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381])))
	bE = Fn2592(m, b+28, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	kD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[384])))
	kE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[385])))
	bF = Fn2592(m, b+24, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[386]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[39])))
	kK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[388])))
	kL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[389])))
	bG = Fn2592(m, b+20, b+288, kJ, kK, kL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[390]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
	kR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[392])))
	kS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[393])))
	bH = Fn2592(m, b+16, b+288, kQ, kR, kS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[394]))) = bH
	if bH == 0 {
		goto a
	}
	ax = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	kW = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[396])))
	kX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[397])))
	bI = Fn2592(m, b+12, b+288, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[398]))) = bI
	if bI == 0 {
		goto a
	}
	Z = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	k3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[401])))
	k4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[402])))
	bJ = Fn2592(m, b+8, b+288, k2, k3, k4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[403]))) = bJ
	if bJ == 0 {
		goto a
	}
	aa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	la = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[354])))
	lb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[405])))
	bK = Fn2592(m, b+4, b+288, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[406]))) = bK
	if bK == 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		ay = 0
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	az = 0
	if bM == az {
		bP = az
		goto c
	}
	ay = az
b:
	m.G0 = b + 352
	return ay
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = bP
	goto b
a:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		ay = aB
		goto b
	}
	aA = -1
	bO = bN + aA
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		ay = aA
		goto b
	}
	bP = aA
	goto c
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iZ, b, dR, i0, co, cp, dS, i1, i2, dT, i3, dU, i4, dV, cq, i5 int32
	var bs, i6, i7, i8, bt, dW, dX, cr, dY, i9, dZ, ja, d0, ab, j, d1 int32
	var jb, jc, jd, je, bu, jf, jg, jh, bv, d2, d3, d4, d5, d6, d7, d8 int32
	var ji, cs, jj, aE, d9, ea, jk, jl, jm, eb, J, jn, ec, jo, ed, jp int32
	var jq, G, ee, ef, eg, bw, eh, jr, ei, ej, ac, js, jt, ek, el, em int32
	var en, eo, l, ep, ju, jv, eq, er, es, et, eu, bx, by, jw, ev, ct int32
	var r, bz, aF, S, s, jx, jy, ew, jz, cu, ex, cv, ey, cw, ez, cx int32
	var eA, eB, jA, jB, jC, eC, eD, eE, eF, eG, eH, eI, jD, cy, jE, aG int32
	var eJ, eK, jF, jG, jH, eL, eM, K, jI, jJ, cz, cA, eN, eO, eP, eQ int32
	var ah, aH, eR, eS, d, eT, eU, eV, eW, cB, eX, eY, eZ, jK, cC, jL int32
	var aI, e0, e1, jM, jN, jO, e2, L, jP, e3, jQ, e4, jR, jS, N, e5 int32
	var e6, jT, jU, cD, cE, e7, e8, e9, fa, fb, ai, aJ, fc, f, fd, fe int32
	var ff, fg, cF, fh, jV, cG, jW, aK, fi, fj, jX, jY, jZ, fk, O, j0 int32
	var j1, cH, cI, fl, fm, fn, fo, fp, aj, aL, fq, g, fr, fs, ft, fu int32
	var fv, fw, j2, cJ, j3, aM, fx, fy, j4, j5, j6, fz, H, j7, fA, j8 int32
	var fB, j9, ka, ak, aN, kb, kc, cK, cL, fC, fD, fE, fF, fG, al, aO int32
	var fH, h, fI, fJ, fK, fL, fM, fN, fO, fP, kd, cM, fQ, ke, kf, bA int32
	var fR, kg, kh, fS, fT, fU, bB, ki, fV, i, cN, bC, n, c, P, kj int32
	var kk, fW, kl, cO, fX, cP, fY, fZ, cQ, cR, f0, f1, km, kn, ko, f2 int32
	var f3, f4, f5, t, kp, kq, f6, kr, bD, cS, f7, f8, f9, ga, gb, aP int32
	var gc, gd, cT, cU, cV, ks, kt, cW, ge, ku, kv, kw, kx, cX, gf, ky int32
	var kz, cY, ad, gg, gh, cZ, kA, c0, gi, kB, kC, gj, kD, gk, ae, bE int32
	var gl, gm, gn, kE, c1, kF, aQ, gp, gq, kG, kH, kI, gr, Q, kJ, kK int32
	var c2, c3, gs, gt, gu, gv, gw, aR, am, gx, k, gy, gz, gA, gB, o int32
	var gC, gD, gE, gF, kL, kM, p, gG, gH, q, gI, kN, kO, an, c4, gJ int32
	var gK, gL, kP, kQ, kR, kS, kT, kU, kV, kW, gM, gN, kX, ao, e, gO int32
	var gP, gQ, kY, bF, kZ, gR, k0, gS, k1, gT, gU, k2, gV, k3, k4, gW int32
	var gX, gY, gZ, g0, k5, g1, k6, g2, k7, g3, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, c5, li, g4, lj, g5, g6, g7, lk, g8, g9, ha, ll int32
	var hb, lm, hc, hd, he, ln, hf, lo, hg, hh, lp, hi, hj, hk, lq, hl int32
	var lr, hm, ls, hn, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, bG, c6 int32
	var E, lD, c7, c8, bH, ho, af, hp, hq, c9, da, F, hr, hs, lE, lF int32
	var ht, hu, T, lG, db, lH, lI, hv, hw, hx, bI, hy, hz, hA, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, hB int32
	var bJ, u, v, w, x, y, z, A, B, C, D, hC, hD, hE, bK, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, hF, aS, ap, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, hG, hH, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var hI, hJ, a2, a3, a4, a5, a6, a7, a8, a9, ba, ag, hK, lJ, bb, lK int32
	var lL, lM, lN, lO, bc, hL, hM, lP, lQ, bd, hN, hO, hP, hQ, dC, dD int32
	var hR, hS, hT, hU, hV, aq, hW, be, bf, hX, hY, hZ, h0, h1, h2, h3 int32
	var lR, dE, lS, bg, h4, h5, lT, lU, lV, h6, R, lW, lX, dF, dG, h7 int32
	var h8, h9, ia, ib, ar, bh, ic, as, id, ie, ig, ih, lY, ii, lZ, ij int32
	var l4, l5, dH, ik, il, im, in, io, ip, iq, dI, bV, ir, is, it, at int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, iu, iv, bi, bj, bk, bl, bm int32
	var bn, bo, bp, b5, b6, b7, b8, b9, ca, cb, cc, cd, iw, ix, ce, cf int32
	var cg, ch, ci, cj, ck, cl, iy, au, av, aw, iz, iA, iB, iC, dJ, dK int32
	var dL, dM, dN, iD, ax, ay, az, aA, aB, aC, aD, iE, U, V, W, I int32
	var X, Y, Z, aa, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int32
	var cm, iR, iS, cn, iT, iU, bq, br int32
	var l6, dO, l7, l8, iV, iW int64
	var l9, ma, mb, iX, dP, mc, iY, dQ, md float64
	_, _, _, _, _ = i8, jh, js, lg, lB
	iZ = m.G0
	b = iZ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dR = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	l6 = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l6
	if l3 == 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto q
	}
	if co == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 25100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 107070
	jf = m.G16
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bu+106450, b+32)
	a = m.M
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bv == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	d4 = m.G1
	Fn3061(m, d4+25088, 149, d4+1860)
	a = m.M
	bq = 0
	br = b
j:
	m.G0 = br + 112
	return bq
f:
	if Y == 0 {
		goto s
	}
	iF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iF {
		goto s
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iG
	if iG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if Z == 0 {
		goto t
	}
	iH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iH {
		goto t
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iI
	if iI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iJ {
		goto u
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iK
	if iK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	if W == 0 {
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iN {
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iO
	if iO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iP {
		goto x
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iQ
	if iQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	cm = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if cm == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if cn == 0 {
		bq = V
		br = I
		goto j
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iT {
		bq = V
		br = I
		goto j
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iU
	if iU != 0 {
		bq = V
		br = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bq = V
	br = I
	goto j
c:
	iE = m.G1
	Fn3061(m, iE+25088, az, iE+1860)
	a = m.M
	U = ax
	V = 0
	W = ay
	I = b
	X = aA
	Y = aB
	Z = aC
	aa = aD
	goto f
z:
	iD = 0
	ax = iD
	ay = iD
	az = dJ
	aA = dK
	aB = dL
	aC = dM
	aD = dN
	goto c
ah:
	dJ = iz
	dK = iA
	dL = iB
	dM = iC
	dN = 0
	goto z
d:
	iz = au
	iA = av
	iB = aw
	iC = 0
	goto ah
ai:
	if d7 != 0 {
		goto bk
	}
	d8 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[409])))
	cs = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[410])))
	jj = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cs, jj)
	a = m.M
	if aE == 0 {
		goto bl
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		J = aE
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9 + 1
	J = aE
aj:
	jn = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[411])))
	jo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if ed == 0 {
		goto bm
	}
	jp = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, J, ec)
	a = m.M
	G = jp
bn:
	if G != 0 {
		goto bo
	}
	ir = J
	is = j
	it = 168
bp:
	at = 0
	bW = at
	bX = at
	bY = ir
	bZ = at
	b0 = is
	b1 = at
	b2 = it
	b3 = at
	b4 = at
bq:
	iu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iu {
		bi = bW
		bj = bX
		bk = bZ
		bl = b0
		bm = b1
		bn = b2
		bo = b3
		bp = b4
		goto A
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iv
	if iv != 0 {
		bi = bW
		bj = bX
		bk = bZ
		bl = b0
		bm = b1
		bn = b2
		bo = b3
		bp = b4
		goto A
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bi = bW
	bj = bX
	bk = bZ
	bl = b0
	bm = b1
	bn = b2
	bo = b3
	bp = b4
A:
	if bk == 0 {
		ce = bi
		cf = bj
		cg = b
		ch = bl
		ci = bm
		cj = bn
		ck = bo
		cl = bp
		goto B
	}
	b5 = bi
	b6 = bj
	b7 = b
	b8 = bk
	b9 = bl
	ca = bm
	cb = bn
	cc = bo
	cd = bp
br:
	iw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iw {
		ce = b5
		cf = b6
		cg = b7
		ch = b9
		ci = ca
		cj = cb
		ck = cc
		cl = cd
		goto B
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ix
	if ix != 0 {
		ce = b5
		cf = b6
		cg = b7
		ch = b9
		ci = ca
		cj = cb
		ck = cc
		cl = cd
		goto B
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	ce = b5
	cf = b6
	cg = b7
	ch = b9
	ci = ca
	cj = cb
	ck = cc
	cl = cd
B:
	iy = m.G1
	Fn3061(m, iy+25088, cj, iy+1860)
	a = m.M
	U = ce
	V = 0
	W = cf
	I = cg
	X = ch
	Y = ci
	Z = ck
	aa = cl
	goto f
bs:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto ai
	}
	au = 167
	av = j
	aw = d5
	goto d
C:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
bt:
	jb = m.G26
	if ab == jb {
		goto ak
	}
	jc = m.G14
	if ab == jc {
		goto ak
	}
	jd = m.G5
	if ab != jd {
		goto bs
	}
ak:
	je = m.G26
	d7 = base.B2i32(ab == je)
	goto ai
af:
	if l2 != 1 {
		goto bj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dY + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	i9 = m.G26
	dZ = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < dZ {
		goto bv
	}
	ja = m.G26
	*(*int32)(unsafe.Add(a, uint32(ja))) = dZ + 1
bv:
	d0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d0
	ab = d0
	goto C
q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto i
ag:
	i1 = m.G1
	i2 = Fn3150(m, l3, l1+l2<<2, b+88, b+104, l2, co, i1+25100)
	a = m.M
	if i2 < 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dT != 0 {
		cq = dT
		goto bw
	}
	i3 = m.G26
	dU = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < dU {
		goto bx
	}
	i4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(i4))) = dU + 1
bx:
	dV = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV
	cq = dV
bw:
	if l2 != 0 {
		ab = cq
		goto C
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i5 != 0 {
		ab = cq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs + 25100
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs + 107070
	i6 = m.G16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bs+106450, b+64)
	a = m.M
	goto q
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dS + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	goto ag
D:
	au = 168
	av = j
	aw = 0
	goto d
E:
	bV = 0
	b5 = bV
	b6 = 0
	b7 = b
	b8 = G
	b9 = j
	ca = bV
	cb = hN
	cc = bV
	cd = bV
	goto br
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bf = Fn3059(m, be, hV, hW)
	a = m.M
	if aq == 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hX {
		goto F
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hY
	if hY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	hZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
am:
	h1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h1 {
		goto an
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = h2
	if h2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
an:
	if bf == 0 {
		goto D
	}
	h3 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[409])))
	dE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[412])))
	lS = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lR, dE, lS)
	a = m.M
	if bg == 0 {
		goto bz
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h4 {
		R = bg
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h4 + 1
	R = bg
ao:
	lW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lX = m.G32
	if lW == lX {
		goto bA
	}
	ib = b + 92
	ar = 0
	bh = R
	ic = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	as = Fn3059(m, bh, ib, ic)
	a = m.M
	if ar == 0 {
		goto G
	}
	id = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < id {
		goto G
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ie
	if ie != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	ig = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ig {
		goto ap
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ih
	if ih != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ap:
	if as == 0 {
		goto H
	}
	lY = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[413])))
	lZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if ij == 0 {
		goto bC
	}
	l4 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, as, ii)
	a = m.M
	dH = l4
bD:
	if dH != 0 {
		in = dH
		io = as
		goto bE
	}
	ik = 170
	il = as
bF:
	im = m.G1
	Fn3061(m, im+25088, ik, im+1860)
	a = m.M
	in = 0
	io = il
bE:
	ip = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ip {
		goto aq
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iq
	if iq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	dI = 0
	U = dI
	V = in
	W = dI
	I = b
	X = j
	Y = io
	Z = 0
	aa = dI
	goto f
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hR + 1
bH:
	hS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hS + 1
bI:
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto ar
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	hV = b + 88
	aq = dD
	hW = 2
	be = dC
	goto al
I:
	hN = 168
	hO = m.G1
	Fn3061(m, hO+34789, hN, hO+1860)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hP {
		goto E
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hQ
	if hQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto E
as:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = j
	hK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hK + 1
bJ:
	lJ = m.G2
	bb = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[414])))
	lL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[415])))
	lM = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[416])))
	lN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[417])))
	lO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[418])))
	bc = Fn3166(m, lK, lJ+1567, lL, ag, lM, lN, lO)
	a = m.M
	if bc == 0 {
		bd = ag
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hL {
		goto at
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM
	if hM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	lP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lQ = m.G32
	if lP == lQ {
		goto bG
	}
	hV = b + 92
	aq = 0
	hW = -2147483647
	be = G
	goto al
bk:
	eo = 0
	l = m.Env.PyList_New(m, eo)
	a = m.M
	if l != 0 {
		goto bK
	}
	au = 172
	av = j
	aw = eo
	goto d
bl:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto bL
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, ea, jl)
	a = m.M
	if jm == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	eb = Fn3064(m, cs)
	a = m.M
	if eb == 0 {
		goto D
	}
	J = eb
	goto aj
bm:
	jq = m.Env.PyObject_GetAttr(m, J, ec)
	a = m.M
	G = jq
	goto bn
bo:
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	eg = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[419])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[420])))
	if eh < 1 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if jr == 28 {
		ei = m.G1
		ej = eh + -1
		*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[420]))) = ej
		ac = *(*int32)(unsafe.Add(a, uint32(ei+930628+ej<<2)+1392))
		*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 0
		dO = 0
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = dO
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dO
		*(*int64)(unsafe.Add(a, uint32(ac))) = dO
		js = m.Env.PyObject_Init(m, ac, bw)
		a = m.M
		m.Env.PyObject_GC_Track(m, ac)
		a = m.M
		ag = ac
		goto as
	}
bM:
	jt = *(*int32)(unsafe.Add(a, uint32(bw)+152))
	ek = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, bw, 0)
	a = m.M
	if ek != 0 {
		ag = ek
		goto as
	}
	el = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < em {
		bd = el
		goto I
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = em + 1
	bd = en
	goto I
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ju = m.G11
	if ep == ju {
		goto bN
	}
	jv = m.G13
	if ep != jv {
		goto bO
	}
bN:
	eq = 0
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		ct = eq
		r = j
		bz = eq
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
	es = 0
	ct = es
	r = j
	bz = es
av:
	aF = b + 92
	S = ct
	s = 0
aw:
	if bz != 0 {
		goto bP
	}
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jy = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jx != jy {
		goto bQ
	}
	if ew <= S {
		goto k
	}
	jz = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(jz+S<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cu)))
	if ex < 1073741824 {
		cw = cu
		ez = ex
		goto ax
	}
	cx = cu
ay:
	da = S + 1
	F = cx
bR:
	if s == 0 {
		goto J
	}
	hr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hr {
		goto J
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hs
	if hs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	lE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lF = m.G33
	if lE != lF {
		goto bS
	}
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		T = F
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ht + 1
	T = F
az:
	lG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lG <= db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = db + 1
	lH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(lH+db<<2))) = T
	S = da
	s = F
	goto aw
l:
	if a4 == 0 {
		bi = a2
		bj = a3
		bk = a5
		bl = a6
		bm = a7
		bn = a8
		bo = a9
		bp = ba
		goto A
	}
	bW = a2
	bX = a3
	bY = a4
	bZ = a5
	b0 = a6
	b1 = a7
	b2 = a8
	b3 = a9
	b4 = ba
	goto bq
aA:
	hI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hI {
		a2 = bL
		a3 = bM
		a4 = bN
		a5 = bP
		a6 = bQ
		a7 = bR
		a8 = bS
		a9 = bT
		ba = bU
		goto l
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hJ
	if hJ != 0 {
		a2 = bL
		a3 = bM
		a4 = bN
		a5 = bP
		a6 = bQ
		a7 = bR
		a8 = bS
		a9 = bT
		ba = bU
		goto l
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	a2 = bL
	a3 = bM
	a4 = bN
	a5 = bP
	a6 = bQ
	a7 = bR
	a8 = bS
	a9 = bT
	ba = bU
	goto l
m:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hG {
		goto aB
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	if hH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	if aV == 0 {
		a2 = aS
		a3 = aT
		a4 = aU
		a5 = aW
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		goto l
	}
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
	bU = a1
	goto aA
K:
	hF = 0
	aS = dt
	ap = du
	aT = dv
	aU = dw
	aV = hF
	aW = hF
	aX = dx
	aY = dy
	aZ = dz
	a0 = dA
	a1 = dB
	goto m
aC:
	bK = 0
	dt = bK
	du = l
	dv = bK
	dw = hC
	dx = j
	dy = hD
	dz = hE
	dA = bK
	dB = bK
	goto K
a:
	aS = u
	ap = v
	aT = w
	aU = x
	aV = 0
	aW = y
	aX = z
	aY = A
	aZ = B
	a0 = C
	a1 = D
	goto m
L:
	bJ = 0
	u = bJ
	v = l
	w = bJ
	x = r
	y = hy
	z = j
	A = 0
	B = 172
	C = bJ
	D = bJ
	goto a
M:
	hB = 0
	aS = dk
	ap = dl
	aT = dm
	aU = hB
	aV = dn
	aW = hB
	aX = do
	aY = dp
	aZ = dq
	a0 = dr
	a1 = ds
	goto m
N:
	dk = dc
	dl = dd
	dm = de
	dn = 0
	do = df
	dp = dg
	dq = dh
	dr = di
	ds = dj
	goto M
bO:
	et = 172
	eu = 0
	bx = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bx == 0 {
		by = 0
		dc = by
		dd = l
		de = by
		df = j
		dg = eu
		dh = et
		di = by
		dj = by
		goto N
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jw)+112))
	if ev == 0 {
		hC = bx
		hD = eu
		hE = et
		goto aC
	}
	ct = -1
	r = bx
	bz = ev
	goto av
aD:
	hz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hz {
		goto L
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hA
	if hA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto L
aE:
	bI = hx
	hy = 0
	goto aD
O:
	jI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jJ = m.G32
	if jI == jJ {
		goto bU
	}
	ah = 0
	aH = K
	eR = -2147483647
	eS = aF
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	d = Fn3059(m, aH, eS, eR)
	a = m.M
	if ah == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	cB = 0
	if d != 0 {
		goto bW
	}
	au = 173
	av = l
	aw = cB
	goto d
aG:
	au = 173
	av = l
	aw = 0
	goto d
bX:
	eM = 0
	if s == eM {
		goto bY
	}
	hx = s
	goto aE
k:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto aH
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	if s == 0 {
		goto Q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto aI
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	eI = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[409])))
	cy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[421])))
	jE = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cy, jE)
	a = m.M
	if aG == 0 {
		goto bZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eJ {
		K = aG
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eJ + 1
	K = aG
	goto O
bP:
	eA = m.T0[bz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eA != 0 {
		da = S
		F = eA
		goto bR
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto k
	}
	jA = m.G15
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = Fn3083(m, eB, jB)
	a = m.M
	if jC == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(cw))) = ez + 1
	cx = cw
	goto ay
bQ:
	if ew <= S {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(r+16+S<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ey {
		cx = cv
		goto ay
	}
	cw = cv
	ez = ey
	goto ax
bZ:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b0
	}
	jF = m.G20
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, eK, jG)
	a = m.M
	if jH == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eL = Fn3064(m, cy)
	a = m.M
	if eL != 0 {
		K = eL
		goto O
	}
	goto aG
bY:
	hC = r
	hD = eM
	hE = 172
	goto aC
bU:
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eN + 1
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eO + 1
b2:
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto aJ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	ah = cA
	aH = cz
	eR = 2
	eS = b + 88
	goto bV
bW:
	eX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	eZ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[409])))
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[410])))
	jL = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jK, cC, jL)
	a = m.M
	if aI == 0 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		L = aI
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e0 + 1
	L = aI
aL:
	jP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[411])))
	jQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if e4 == 0 {
		goto b4
	}
	jR = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, L, e3)
	a = m.M
	N = jR
b5:
	if N != 0 {
		goto b6
	}
	ir = L
	is = d
	it = 174
	goto bp
R:
	au = 174
	av = d
	aw = c9
	goto d
b3:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto b7
	}
	jM = m.G20
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_GivenExceptionMatches(m, e1, jN)
	a = m.M
	if jO == 0 {
		c9 = cB
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	e2 = Fn3064(m, cC)
	a = m.M
	if e2 == 0 {
		c9 = cB
		goto R
	}
	L = e2
	goto aL
b4:
	jS = m.Env.PyObject_GetAttr(m, L, e3)
	a = m.M
	N = jS
	goto b5
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e5 {
		goto aM
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e6
	if e6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jU = m.G32
	if jT == jU {
		goto b8
	}
	fb = -2147483647
	ai = 0
	aJ = N
	fc = aF
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	f = Fn3059(m, aJ, fc, fb)
	a = m.M
	if ai == 0 {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fd {
		goto S
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fe
	if fe != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	ff = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	cF = 0
	if f == cF {
		c9 = cF
		goto R
	}
	fh = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[409])))
	cG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[412])))
	jW = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jV, cG, jW)
	a = m.M
	if aK == 0 {
		goto ca
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		O = aK
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 1
	O = aK
aO:
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j1 = m.G32
	if j0 == j1 {
		goto cb
	}
	fp = -2147483647
	aj = 0
	aL = O
	fq = aF
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	g = Fn3059(m, aL, fq, fp)
	a = m.M
	if aj == 0 {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aP:
	fv = 0
	if g != 0 {
		goto cd
	}
	dJ = 175
	dK = d
	dL = 0
	dM = f
	dN = fv
	goto z
b8:
	cD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < e7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = e7 + 1
ce:
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e8 + 1
cf:
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto aQ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	fb = 2
	ai = cE
	aJ = cD
	fc = b + 88
	goto b9
aR:
	iz = 175
	iA = d
	iB = cF
	iC = f
	goto ah
ca:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cg
	}
	jX = m.G20
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, fj, jY)
	a = m.M
	if jZ == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fk = Fn3064(m, cG)
	a = m.M
	if fk == 0 {
		goto aR
	}
	O = fk
	goto aO
cb:
	cH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fl {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fl + 1
ch:
	fm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fm {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fm + 1
ci:
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fn {
		goto aS
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fo
	if fo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	fp = 2
	aj = cI
	aL = cH
	fq = b + 88
	goto cc
cd:
	fw = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[409])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[422])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cJ, j3)
	a = m.M
	if aM == 0 {
		goto cj
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		H = aM
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx + 1
	H = aM
aT:
	j7 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[413])))
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if fB == 0 {
		goto ck
	}
	j9 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, g, fA)
	a = m.M
	ak = j9
cl:
	if ak != 0 {
		goto cm
	}
	aN = 0
	bL = aN
	bM = aN
	bN = aN
	bO = H
	bP = aN
	bQ = d
	bR = g
	bS = 176
	bT = f
	bU = aN
	goto aA
aU:
	dJ = 176
	dK = d
	dL = g
	dM = f
	dN = fv
	goto z
cj:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto cn
	}
	j4 = m.G20
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, fy, j5)
	a = m.M
	if j6 == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fz = Fn3064(m, cJ)
	a = m.M
	if fz == 0 {
		goto aU
	}
	H = fz
	goto aT
ck:
	ka = m.Env.PyObject_GetAttr(m, g, fA)
	a = m.M
	ak = ka
	goto cl
cm:
	kb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kc = m.G32
	if kb == kc {
		goto co
	}
	fG = -2147483647
	al = 0
	aO = H
	fH = aF
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	h = Fn3059(m, aO, fH, fG)
	a = m.M
	if al == 0 {
		goto U
	}
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fI {
		goto U
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fJ
	if fJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
U:
	fK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fK {
		goto aV
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fL
	if fL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	fM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fM {
		goto aW
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fN
	if fN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aW:
	fO = 0
	if h != 0 {
		goto cq
	}
	fP = 0
	ax = fP
	ay = fO
	az = 176
	aA = d
	aB = g
	aC = f
	aD = fP
	goto c
co:
	cK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fC + 1
cr:
	fD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fD + 1
cs:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fE {
		goto aX
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fF
	if fF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	fG = 2
	al = cL
	aO = cK
	fH = b + 88
	goto cp
cq:
	kd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[423])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fQ {
		bA = cM
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fQ + 1
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[423])))
	bA = kf
ct:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kg = m.G11
	if fR == kg {
		goto cu
	}
	kh = m.G13
	if fR != kh {
		goto cv
	}
cu:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		i = d
		cN = fS
		bC = fS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fT + 1
	fU = 0
	i = d
	cN = fU
	bC = fU
aY:
	n = 0
	c = bA
	P = cN
V:
	if bC != 0 {
		goto cw
	}
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kj != kk {
		goto cx
	}
	if fW <= P {
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(kl+P<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fX < 1073741824 {
		fZ = fX
		cQ = cO
		goto aZ
	}
	cR = cO
a0:
	ae = cR
	bE = P + 1
cy:
	if n == 0 {
		goto W
	}
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	gn = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[409])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[424])))
	kF = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kE, c1, kF)
	a = m.M
	if aQ == 0 {
		goto cz
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gp {
		Q = aQ
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gp + 1
	Q = aQ
a1:
	kJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kK = m.G32
	if kJ == kK {
		goto cA
	}
	gw = -2147483647
	aR = Q
	am = 0
	gx = aF
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	k = Fn3059(m, aR, gx, gw)
	a = m.M
	if am == 0 {
		goto X
	}
	gy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gy {
		goto X
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gz
	if gz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	gA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gA {
		goto a2
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gB
	if gB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	o = 0
	if k != 0 {
		goto cC
	}
	dt = c
	du = i
	dv = ae
	dw = o
	dx = d
	dy = g
	dz = 184
	dA = f
	dB = h
	goto K
cv:
	bB = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if bB == 0 {
		ax = bA
		ay = fO
		az = 181
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ki)+112))
	if fV != 0 {
		i = bB
		cN = -1
		bC = fV
		goto aY
	}
	dc = bA
	dd = bB
	de = 0
	df = d
	dg = g
	dh = 181
	di = f
	dj = h
	goto N
cD:
	dk = c
	dl = i
	dm = ae
	dn = 0
	do = d
	dp = g
	dq = 184
	dr = f
	ds = h
	goto M
n:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	f4 = 187
	f5 = m.Env.PyObject_Size(m, h)
	a = m.M
	if f5 == -1 {
		ax = c
		ay = n
		az = f4
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	t = m.Env.PyLong_FromSsize_t(m, f5)
	a = m.M
	if t == 0 {
		ax = c
		ay = n
		az = f4
		aA = d
		aB = g
		aC = f
		aD = h
		goto c
	}
	kp = m.G5
	if t != kp {
		goto cE
	}
	kq = m.G5
	if c != kq {
		goto a4
	}
	ad = 0
e:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gg {
		goto a5
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gh
	if gh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a5:
	if ad == 0 {
		goto cF
	}
	cZ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if cZ != 0 {
		goto cG
	}
	ax = c
	ay = n
	az = 188
	aA = d
	aB = g
	aC = f
	aD = h
	goto c
cw:
	f0 = m.T0[bC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if f0 != 0 {
		ae = f0
		bE = P
		goto cy
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto n
	}
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn3083(m, f1, kn)
	a = m.M
	if ko != 0 {
		goto cH
	}
	dc = c
	dd = i
	de = n
	df = d
	dg = g
	dh = 181
	di = f
	dj = h
	goto N
aZ:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fZ + 1
	cR = cQ
	goto a0
cx:
	if fW <= P {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i+16+P<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fY {
		cR = cP
		goto a0
	}
	fZ = fY
	cQ = cP
	goto aZ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
Y:
	ad = base.B2i32(cY != 0)
	goto e
cI:
	ky = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = ky - kz
	goto Y
a6:
	gf = 0
	if gf <= cX {
		ad = cX
		goto e
	}
	dk = c
	dl = t
	dm = n
	dn = gf
	do = d
	dp = g
	dq = 187
	dr = f
	ds = h
	goto M
a4:
	kw = m.Env.PyObject_RichCompare(m, t, c, int32(3))
	a = m.M
	kx = Fn3167(m, kw)
	a = m.M
	cX = kx
	goto a6
cE:
	if t == c {
		ad = 0
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = m.G27
	if f6 != kr {
		goto cJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD != cS {
		goto cK
	}
	aP = int32(uint32(bD) >> 3)
cL:
	gc = 0
	if aP == gc {
		ad = gc
		goto e
	}
	if aP == 1 {
		goto cI
	}
	gd = aP<<2 + 8
	cT = aP
	cU = t + gd
	cV = c + gd
cM:
	ks = *(*int32)(unsafe.Add(a, uint32(cU)))
	kt = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = ks - kt
	if uint32(cT) < 2 {
		cY = cW
		goto Y
	}
	ge = -4
	if cW == 0 {
		cT = cT + -1
		cU = cU + ge
		cV = cV + ge
		goto cM
	}
	cY = cW
	goto Y
cJ:
	ku = m.G25
	if f6 != ku {
		goto a4
	}
	kv = Fn3171(m, t, c)
	a = m.M
	cX = kv
	goto a6
cK:
	f7 = 3
	f8 = bD & f7
	if f8 != cS&f7 {
		ad = 1
		goto e
	}
	f9 = 1
	ga = 3
	gb = int32(uint32(bD) >> (uint(ga) % 32))
	if base.B2i32(gb-int32(uint32(cS)>>(uint(ga)%32)) != 0)&base.B2i32(f8 != f9) != 0 {
		ad = f9
		goto e
	}
	aP = gb
	goto cL
cF:
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gk + 1
cN:
	U = c
	V = h
	W = n
	I = b
	X = d
	Y = g
	Z = f
	aa = h
	goto f
cG:
	kA = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[425])))
	gi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gi {
		gj = c0
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gi + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[425])))
	gj = kC
cO:
	kD = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	*(*int32)(unsafe.Add(a, uint32(kD))) = gj
	U = c
	V = cZ
	W = n
	I = b
	X = d
	Y = g
	Z = f
	aa = h
	goto f
a7:
	goto cD
cz:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cP
	}
	kG = m.G20
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, gq, kH)
	a = m.M
	if kI == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	gr = Fn3064(m, c1)
	a = m.M
	if gr == 0 {
		goto a7
	}
	Q = gr
	goto a1
cA:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gs {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gs + 1
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gt {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = gt + 1
cR:
	gu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gu {
		goto a8
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gv
	if gv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a8:
	gw = 2
	aR = c2
	am = c3
	gx = b + 88
	goto cB
cC:
	gC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gC {
		goto a9
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gD
	if gD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	gE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gE {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gE + 1
cS:
	gF = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	p = m.Env.PyObject_VectorcallMethod(m, kM, b+88, int32(-2147483646), int32(0))
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gG {
		goto ba
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gH
	if gH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	q = 186
	if p == 0 {
		dt = c
		du = i
		dv = k
		dw = o
		dx = d
		dy = g
		dz = q
		dA = f
		dB = h
		goto K
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kN = m.G27
	kO = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[428])))
	if gI != kN {
		goto cT
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if c4&1 == 0 {
		goto cU
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gJ {
		e = an
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gJ + 1
	e = an
bb:
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto bc
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gP
	if gP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bc:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G25
	if gQ != kY {
		goto cV
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kZ = m.G25
	if bF != kZ {
		goto cW
	}
	ma = *(*float64)(unsafe.Add(a, uint32(e)+8))
	mb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(ma, mb))
	a = m.M
	if gR != 0 {
		E = gR
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
g:
	if ao != 0 {
		e = ao
		goto bb
	}
	aS = c
	ap = i
	aT = k
	aU = o
	aV = p
	aW = 0
	aX = d
	aY = g
	aZ = q
	a0 = f
	a1 = h
	goto m
cX:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if gK != 0 {
		goto cY
	}
	gN = gM
cZ:
	kX = m.Env.PyLong_FromLong(m, gN+1)
	a = m.M
	ao = kX
	goto g
cT:
	kU = m.G25
	if gI != kU {
		goto c0
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	kV = m.Env.PyFloat_FromDouble(m, base.F64_add(l9, float64(1)))
	a = m.M
	ao = kV
	goto g
cU:
	gK = c4 & 2
	gL = int32(uint32(c4) >> 3)
	if gL == 1 {
		goto cX
	}
	if gL != 2 {
		goto c1
	}
	l7 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	l8 = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	iV = l7<<30 | l8
	if gK != 0 {
		goto c2
	}
	iW = iV
c3:
	kP = m.Env.PyLong_FromLongLong(m, iW+1)
	a = m.M
	ao = kP
	goto g
c1:
	kQ = m.G27
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+48))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, an, p)
	a = m.M
	ao = kT
	goto g
c2:
	iW = 0 - iV
	goto c3
c0:
	kW = m.Env.PyNumber_Add(m, an, p)
	a = m.M
	ao = kW
	goto g
cY:
	gN = 0 - gM
	goto cZ
h:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hp {
		n = k
		c = af
		P = bE
		goto V
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hq
	if hq != 0 {
		n = k
		c = af
		P = bE
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	c = af
	P = bE
	goto V
bd:
	if 1073741823 < c8 {
		af = bH
		goto h
	}
	ho = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		af = bH
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	af = bH
	goto h
be:
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	c8 = c7
	bH = e
	goto bd
b:
	lD = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = lD
	bH = E
	goto bd
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
	E = c
	goto b
aa:
	if bG != 0 {
		E = bG
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
cV:
	lh = m.G27
	if gQ != lh {
		goto c4
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	li = m.G27
	if c5 != li {
		goto c5
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(g4) {
		goto c6
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = lj * (1 - g4&3)
	if g5 != 0 {
		goto c7
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if g6 <= 1073741823 {
		goto c8
	}
	af = e
	goto h
cW:
	k0 = m.G27
	if bF != k0 {
		goto c9
	}
	gS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gS) {
		goto da
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gT = k1 * (1 - gS&3)
	if gT != 0 {
		goto db
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if gU < 1073741824 {
		c6 = gU
		goto Z
	}
	E = c
	goto b
c9:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if k3&1 == 0 {
		goto ab
	}
	k4 = m.G25
	gW = *(*int32)(unsafe.Add(a, uint32(k4)+48))
	if gW == 0 {
		goto ab
	}
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if gX == 0 {
		goto ab
	}
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gY != 0 {
		E = gY
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ac:
	mc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gV = m.Env.PyFloat_FromDouble(m, base.F64_add(dP, mc))
	a = m.M
	if gV != 0 {
		E = gV
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
db:
	dP = base.F64_convert_i32_s(gT)
	goto ac
da:
	iX = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(iX, float64(-1)) != 0 {
		dP = iX
		goto ac
	}
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		dP = float64(-1)
		goto ac
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ab:
	gZ = *(*int32)(unsafe.Add(a, uint32(bF)+48))
	if gZ == 0 {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 == 0 {
		goto o
	}
	k5 = m.G39
	g1 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if k5 != g1 {
		bG = g1
		goto aa
	}
	k6 = m.G39
	g2 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < g2 {
		goto o
	}
	k7 = m.G39
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = g3
	if g3 != 0 {
		goto o
	}
	k8 = m.G39
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = la
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, ld+106850, b)
	a = m.M
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c4:
	lC = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	bG = lC
	goto aa
ad:
	hj = *(*int32)(unsafe.Add(a, uint32(c5)+48))
	if hj == 0 {
		goto p
	}
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if hk == 0 {
		goto p
	}
	lq = m.G39
	hl = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if lq != hl {
		bG = hl
		goto aa
	}
	lr = m.G39
	hm = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < hm {
		goto p
	}
	ls = m.G39
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = hn
	if hn != 0 {
		goto p
	}
	lt = m.G39
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lv
	ly = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	lz = m.G16
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, ly+106850, b+16)
	a = m.M
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c5:
	ln = m.G25
	if c5 != ln {
		goto ad
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(hf) {
		goto dc
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hg = lo * (1 - hf&3)
	if hg != 0 {
		goto dd
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if hh <= 1073741823 {
		goto de
	}
	af = e
	goto h
bf:
	lm = m.G27
	hc = *(*int32)(unsafe.Add(a, uint32(lm)+48))
	if hc == 0 {
		goto ad
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if hd == 0 {
		goto ad
	}
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if he != 0 {
		E = he
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
c6:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ll&1 == 0 {
		goto bf
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if hb < 1073741824 {
		c6 = hb
		goto Z
	}
	E = c
	goto b
c7:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(g7) {
		goto bf
	}
	lk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g8 = lk * (1 - g7&3)
	if g8 != 0 {
		goto df
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= g9 {
		E = c
		goto b
	}
	c6 = g9
	goto Z
c8:
	c7 = g6 + 1
	goto be
df:
	ha = m.Env.PyLong_FromSsize_t(m, g8+g5)
	a = m.M
	if ha != 0 {
		E = ha
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
ae:
	md = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hi = m.Env.PyFloat_FromDouble(m, base.F64_add(dQ, md))
	a = m.M
	if hi != 0 {
		E = hi
		goto b
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
dd:
	dQ = base.F64_convert_i32_s(hg)
	goto ae
dc:
	iY = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(iY, float64(-1)) != 0 {
		dQ = iY
		goto ae
	}
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp == 0 {
		dQ = float64(-1)
		goto ae
	}
	u = c
	v = i
	w = k
	x = o
	y = e
	z = d
	A = g
	B = q
	C = f
	D = h
	goto a
de:
	c7 = hh + 1
	goto be
bS:
	hu = m.Env.PyObject_Str(m, F)
	a = m.M
	if hu == 0 {
		hx = F
		goto aE
	}
	T = hu
	goto az
bT:
	lI = m.Env.PyList_Append(m, l, T)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	if lI == 0 {
		S = da
		s = F
		goto aw
	}
	bI = F
	hy = T
	goto aD
H:
	ik = 169
	il = 0
	goto bF
bz:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto dg
	}
	lT = m.G20
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, h5, lU)
	a = m.M
	if lV == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	h6 = Fn3064(m, dE)
	a = m.M
	if h6 == 0 {
		goto H
	}
	R = h6
	goto ao
bA:
	dF = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < h7 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = h7 + 1
dh:
	h8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < h8 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = h8 + 1
di:
	h9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h9 {
		goto bh
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ia
	if ia != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	ib = b + 88
	ar = dG
	bh = dF
	ic = 2
	goto bB
bC:
	l5 = m.Env.PyObject_GetAttr(m, as, ii)
	a = m.M
	dH = l5
	goto bD
}
func Fn4152(m *base.Module, l0 int32) int32 {
	a := m.M
	var gV, b, gW, cc, gX, gY, gZ, cd, ce, a3, bt, cf, cg, ch, ci, cj int32
	var ck, bu, g0, g1, g2, g3, bv, cl, bw, cm, g4, cn, bx, g5, co, g6 int32
	var cp, cq, cr, cs, ct, cu, cv, by, r, aC, cw, cx, bz, g7, g8, af int32
	var a4, L, g9, ha, cy, cz, hb, cA, cB, bA, aD, hc, hd, bB, a5, bC int32
	var bD, a6, a7, bE, a8, bF, bG, he, hf, cC, cD, a9, hg, ba, cE, cF int32
	var hh, cG, cH, hi, aE, cI, hj, cJ, hk, cK, hl, cL, hm, cM, cN, cO int32
	var bH, cP, hn, ho, hp, cQ, cR, hq, cS, hr, cT, aF, cU, cV, cW, cX int32
	var hs, ht, bI, hu, hv, hw, cY, cZ, c0, c1, c2, c3, c4, hx, hy, hz int32
	var bJ, hA, c5, c6, c7, bK, c8, c9, bL, da, db, dc, dd, hB, hC, hD int32
	var bM, hE, hF, hG, hH, bN, hI, hJ, de, hK, hL, E, bO, hM, hN, hO int32
	var hP, hQ, hR, df, hS, dg, hT, N, dh, hU, di, ag, dj, hV, hW, hX int32
	var dk, dl, dm, dn, do, dp, hY, A, dq, dr, bb, ds, ah, dt, hZ, h0 int32
	var h1, du, dv, ai, dw, h2, h3, h4, dx, dy, dz, dA, dB, h5, dC, h6 int32
	var O, dD, h7, dE, aj, dF, h8, h9, ia, dG, dH, dI, dJ, dK, ib, dL int32
	var ic, P, dM, id, dN, ak, dO, ie, ig, ih, dP, dQ, dR, dS, dT, ii int32
	var aG, ij, Q, dU, ik, dV, al, dW, il, im, in, dX, dY, dZ, d0, bc int32
	var io, ip, am, d1, iq, ir, is, d2, d3, bP, it, iu, s, bQ, d4, d5 int32
	var an, d6, ao, d7, iv, iw, ix, d8, d9, ap, ea, iy, iz, iA, eb, ec int32
	var aq, ed, iB, iC, iD, ee, ef, eg, eh, bR, iE, iF, iG, B, ei, ej int32
	var bd, ek, ar, el, iH, iI, iJ, em, en, as, eo, iK, iL, iM, ep, eq int32
	var er, es, et, iN, eu, iO, R, ev, iP, ew, at, ex, iQ, iR, iS, ey int32
	var ez, eA, eB, eC, iT, eD, iU, S, eE, iV, eF, au, eG, iW, iX, iY int32
	var eH, eI, eJ, eK, eL, iZ, j, i0, T, eM, i1, eN, av, eO, i2, i3 int32
	var i4, eP, eQ, eR, eS, eT, i5, i6, aH, i7, i8, aw, eU, eV, bS, eW int32
	var i9, ja, jb, eX, eY, bT, jc, jd, je, U, eZ, e0, jf, jg, V, jh int32
	var e1, e2, ji, jj, jk, e3, e4, e5, e6, e7, e8, jl, jm, aI, jn, jo int32
	var ax, e9, fa, fb, fc, jp, jq, jr, fd, fe, js, jt, F, be, v, ff int32
	var fg, fh, ju, jv, jw, bU, fi, jx, jy, jz, aJ, jA, jB, jC, jD, W int32
	var jE, aK, ay, fj, fk, fl, fm, fn, fo, jF, jG, jH, fp, fq, jI, jJ int32
	var C, t, fr, bf, fs, jK, jL, jM, ft, fu, jN, jO, jP, bV, fv, jQ int32
	var jR, jS, aL, jT, jU, jV, jW, X, jX, aM, az, fw, fx, fy, fz, fA int32
	var fB, jY, jZ, j0, fC, fD, fE, fF, j1, j2, e, K, fG, fH, j3, j4 int32
	var j5, j6, j7, j8, fI, j9, ka, fJ, fK, fL, fM, kb, kc, kd, fN, ke int32
	var kf, kg, kh, fO, bW, bX, G, fP, fQ, ki, kj, kk, fR, fS, kl, km int32
	var kn, bY, aN, ko, kp, kq, kr, H, ks, aO, kt, ku, kv, fT, kw, kx int32
	var fU, fV, fW, fX, bg, I, fY, fZ, ky, kz, kA, bZ, aP, kB, kC, kD int32
	var kE, J, kF, aQ, kG, kH, kI, f0, kJ, kK, f1, f2, f3, f4, f5, kL int32
	var kM, Y, kN, f6, f7, kO, kP, kQ, f8, f9, ga, gb, kR, kS, D, u int32
	var gc, bh, gd, kT, kU, kV, ge, gf, kW, kX, kY, b0, gg, kZ, k0, k1 int32
	var aR, k2, k3, k4, k5, Z, k6, aS, aA, gh, gi, gj, gk, gl, gm, k7 int32
	var k8, k9, gn, gp, aB, gq, gr, la, lb, lc, gs, gt, b1, gu, gv, b2 int32
	var b3, b4, k, l, n, o, gw, p, q, gx, f, g, h, i, gy, bi int32
	var aT, bj, bk, bl, bm, gz, gA, aa, ab, ac, ad, ae, gB, gC, aU, aV int32
	var aW, aX, w, x, y, z, gD, gE, aY, aZ, a0, bn, bo, bp, gF, gG int32
	var a1, a2, bq, br, b5, gH, gI, gJ, b6, b7, gK, gL, ld, le, lf, b8 int32
	var b9, gM, gN, gO, gP, c, d, lg, gQ, lh, li, ca, gR, bs, lj, gS int32
	var gT, lk, ll, lm, ln, lo, lp, gU, cb int32
	var lq, lr int64
	_, _, _, _, _, _, _, _ = g4, jh, jE, jX, ks, kF, kN, k6
	gV = m.G0
	b = gV - 256
	m.G0 = b
	gW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[429])))
	if cc == 0 {
		goto aA
	}
	if cc != l0 {
		goto aB
	}
	cb = 0
v:
	m.G0 = b + 256
	return cb
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
aC:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[429]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[430]))) = a3
	bt = 0
	if a3 != 0 {
		goto aD
	}
	c = 1
	d = bt
a:
	lg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[429])))
	if gQ == 0 {
		goto aE
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[430])))
	if d^1|base.B2i32(li == 0) != 0 {
		bs = gQ
		goto aF
	}
	ca = m.G1
	Fn4167(m, ca+4495, c, ca+843)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[429])))
	if gR == 0 {
		goto g
	}
	bs = gR
aF:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[429]))) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
g:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[429])))
	if lp != 0 {
		goto aG
	}
	gU = -1
aH:
	cb = gU
	goto v
aB:
	gX = m.G1
	gY = m.G6
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+99631)
	a = m.M
	cb = -1
	goto v
aD:
	cf = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cf + 1
aI:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[431]))) = ch
	if ch == 0 {
		c = 1
		d = bt
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[432]))) = cj
	if cj == 0 {
		c = 1
		d = bt
		goto a
	}
	ck = 0
	bu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[429])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[431])))
	g2 = m.Env.PyObject_SetAttrString(m, g0, bu+88218, g1)
	a = m.M
	if !(ck <= g2) {
		c = 1
		d = ck
		goto a
	}
	g3 = m.G7
	bv = *(*int32)(unsafe.Add(a, uint32(g3)))
	if bv&-65536 == 51314688 {
		goto aJ
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bv) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bv)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw + 4500
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw + 57751
	cm = b + 48
	g4 = m.Env.PyOS_snprintf(m, cm, int32(200), bw+79204, b+cl)
	a = m.M
	cn = 1
	bx = 0
	g5 = m.Env.PyErr_WarnEx(m, bx, cm, cn)
	a = m.M
	if g5 < bx {
		c = cn
		d = bx
		goto a
	}
aJ:
	co = 0
	g6 = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[433]))) = cp
	if cp == 0 {
		c = 1
		d = co
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+107070, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[434]))) = cs
	if cs == 0 {
		c = 1
		d = cq
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+107070, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[435]))) = cv
	if cv == 0 {
		c = 1
		d = ct
		goto a
	}
	by = 0
	r = m.Env.PyBytes_FromStringAndSize(m, by, int32(1389))
	a = m.M
	if r == by {
		c = 1
		d = by
		goto a
	}
	aC = r + 16
	cw = 0
	cx = cw
	bz = cw
aK:
	g7 = m.G1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+313376+bz))))
	af = cx
	a4 = g8 | 65280
	L = bz + 1
aL:
	if a4&1 == 0 {
		goto aM
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+313376+L))))
	*(*uint8)(unsafe.Add(a, uint32(aC+af))) = uint8(ha)
	cy = 1
	a6 = af + cy
	a7 = L + cy
aN:
	if 1389 <= uint32(a6) {
		goto aO
	}
	if a4&512 == 0 {
		cx = a6
		bz = a7
		goto aK
	}
	af = a6
	a4 = int32(uint32(a4) >> 1)
	L = a7
	goto aL
aO:
	if a7 != 940 {
		goto aP
	}
	bE = 0
	a8 = bE
	bF = bE
	bG = bE
aQ:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+312976+a8))))
	cC = hf & 63
	cD = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aC+bF, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	if a9 == cD {
		ba = a9
		goto w
	}
	if uint32(bG) < 11 {
		ba = a9
		goto w
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = hg
w:
	if ba != 0 {
		goto aR
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto x
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	c = 1
	d = 0
	goto a
aM:
	cz = L + 2
	hb = m.G1
	cA = hb + 313376 + L
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bA = cB & 255
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aS
	}
	bB = cz
	a5 = aD
	bC = bA
y:
	bD = a5 + 3
	if bD == 0 {
		goto aT
	}
	base.MemoryCopy(m, aC+af, aC+(af-(bC+a5))+-3, bD)
aT:
	a6 = bD + af
	a7 = bB
	goto aN
aS:
	if !(base.I32_extend8_s(aD) < 0) {
		bB = cz
		a5 = aD & 31
		bC = aD<<2&384 + bA
		goto y
	}
	hc = m.G1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+313376+L+2))))
	bB = L + 3
	a5 = hd
	bC = aD<<7&16256 + bA
	goto y
z:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = gO
	d = gP
	goto a
aP:
	ld = m.G1
	le = m.G6
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	m.Env.PyErr_SetString(m, lf, ld+77708)
	a = m.M
	b8 = 1
	b9 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gM {
		c = b8
		d = b9
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gN
	if gN != 0 {
		c = b8
		d = b9
		goto a
	}
	gO = b8
	gP = b9
	goto z
aU:
	hi = m.G1
	aE = aC + cG
	cI = m.Env.PyBytes_FromStringAndSize(m, aE, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[436]))) = cI
	if cI == 0 {
		goto h
	}
	hj = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, aE+8, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[437]))) = cJ
	if cJ == 0 {
		goto h
	}
	hk = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, aE+18, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[438]))) = cK
	if cK == 0 {
		goto h
	}
	hl = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, aE+28, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[439]))) = cL
	if cL == 0 {
		goto h
	}
	hm = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, aE+117, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[440]))) = cM
	if cM == 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cN {
		goto A
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cO
	if cO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = 140
aV:
	cP = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn+940036+bH)))
	hp = m.Env.PyObject_Hash(m, ho)
	a = m.M
	if hp == -1 {
		goto aW
	}
	cQ = bH + 4
	if cQ == 556 {
		goto aX
	}
	bH = cQ
	goto aV
aR:
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(hh+940036+a8+140))) = ba
	cG = bF + cC
	cH = bG + 1
	if cH != 99 {
		a8 = a8 + 4
		bF = cG
		bG = cH
		goto aQ
	}
	goto aU
h:
	b6 = 1
	b7 = 0
	gK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gK {
		c = b6
		d = b7
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gL
	if gL == 0 {
		gO = b6
		gP = b7
		goto z
	}
	c = b6
	d = b7
	goto a
aX:
	cR = 1
	hq = m.G1
	cS = m.Env.PyLong_FromLong(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[441]))) = cS
	if cS == 0 {
		c = cR
		d = cP
		goto a
	}
	hr = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hr
	cT = 1
	aF = m.Env.PyTuple_Pack(m, cT, b)
	a = m.M
	if aF == 0 {
		goto aY
	}
	cU = m.G1
	cV = Fn4153(m, 0, cU+765056, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[442]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		bI = cV
		goto aZ
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cX
	if cX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[442])))
	bI = ht
aZ:
	if bI != 0 {
		cY = bI
		goto B
	}
aY:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto a1
	}
	c = 1
	d = cT
	goto a
aW:
	c = 1
	d = cP
	goto a
B:
	cZ = m.G1
	c0 = 0
	c1 = Fn4153(m, cY, cZ+765144, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[443]))) = c1
	if c1 == c0 {
		goto a2
	}
	c2 = m.G1
	c3 = 0
	c4 = Fn4153(m, c3, c2+765164, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[444]))) = c4
	if c4 != 0 {
		goto a3
	}
a2:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx != 0 {
		goto c
	}
a3:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz != 0 {
		goto c
	}
	bJ = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[442])))
	c5 = 0
	c6 = Fn4153(m, hA, bJ+765744, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[445]))) = c6
	if c6 == c5 {
		goto m
	}
	c7 = m.G1
	bK = 0
	c8 = Fn4153(m, bK, c7+765764, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[446]))) = c8
	if c8 == bK {
		goto m
	}
	c9 = m.G1
	bL = 0
	da = Fn4153(m, bL, c9+765784, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[447]))) = da
	if da == bL {
		goto m
	}
	db = m.G1
	dc = 0
	dd = Fn4153(m, dc, db+765804, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[448]))) = dd
	if dd != 0 {
		goto a4
	}
m:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto c
	}
a4:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[449])))
	if hD == 0 {
		goto a5
	}
	bM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[429])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[450])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[451])))
	hH = m.Env.PyObject_SetAttr(m, hE, hF, hG)
	a = m.M
	if hH < 0 {
		goto c
	}
a5:
	bN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bN == 0 {
		goto c
	}
	hI = m.G1
	hJ = m.Env.PyDict_GetItemString(m, bN, hI+4500)
	a = m.M
	if hJ != 0 {
		goto a6
	}
	de = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[429])))
	hL = m.Env.PyDict_SetItemString(m, bN, de+4500, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
a6:
	E = m.G1
	bO = m.G9
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[452]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[453]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[454]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[455]))) = E + 940560
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[456]))) = E + 940492
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[457]))) = E + 940460
	hM = Fn4154(m)
	a = m.M
	if hM < 0 {
		goto c
	}
	hN = Fn4155(m)
	a = m.M
	if hN < 0 {
		goto c
	}
	hO = Fn4156(m)
	a = m.M
	if hO < 0 {
		goto c
	}
	hP = Fn4157(m)
	a = m.M
	if hP < 0 {
		goto c
	}
	hQ = Fn4158(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn4159(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	df = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	dg = 1
	hT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[459])))
	N = Fn4160(m, hT, b+48, dg)
	a = m.M
	if N != 0 {
		goto a7
	}
	c = 1
	d = dg
	goto a
a1:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[442])))
	cY = hw
	goto B
c:
	gJ = 1
	c = gJ
	d = gJ
	goto a
a7:
	dh = 1
	hU = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[458])))
	ag = Fn4161(m, N, di)
	a = m.M
	if ag == 0 {
		p = dh
		q = N
		goto d
	}
	dj = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[430])))
	hX = m.Env.PyDict_SetItem(m, hW, di, ag)
	a = m.M
	if hX < dj {
		k = dh
		l = N
		n = dj
		o = ag
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	do = m.G1
	lq = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lq
	dp = 2
	hY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[461])))
	A = Fn4160(m, hY, b+48, dp)
	a = m.M
	if A != 0 {
		goto a8
	}
	c = dp
	d = 1
	goto a
E:
	b5 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gH {
		c = bq
		d = b5
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gI
	if gI != 0 {
		c = bq
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	c = bq
	d = b5
	goto a
j:
	if a2 != 0 {
		bq = a1
		br = a2
		goto E
	}
	c = a1
	d = 1
	goto a
F:
	gF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gF {
		a1 = bn
		a2 = bo
		goto j
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gG
	if gG != 0 {
		a1 = bn
		a2 = bo
		goto j
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	a1 = bn
	a2 = bo
	goto j
k:
	if a0 == 0 {
		a1 = aY
		a2 = aZ
		goto j
	}
	bn = aY
	bo = aZ
	bp = a0
	goto F
f:
	gD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gD {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gE
	if gE != 0 {
		aY = w
		aZ = x
		a0 = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aY = w
	aZ = x
	a0 = z
	goto k
l:
	if aW == 0 {
		aY = aU
		aZ = aV
		a0 = aX
		goto k
	}
	w = aU
	x = aV
	y = aW
	z = aX
	goto f
i:
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		aU = aa
		aV = ab
		aW = ad
		aX = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aU = aa
	aV = ab
	aW = ad
	aX = ae
	goto l
n:
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto G
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	if bk == 0 {
		aU = bi
		aV = bj
		aW = bl
		aX = bm
		goto l
	}
	aa = bi
	ab = bj
	ac = bk
	ad = bl
	ae = bm
	goto i
b:
	gy = 0
	bi = f
	aT = g
	bj = h
	bk = gy
	bl = gy
	bm = i
	goto n
d:
	gx = 0
	f = p
	g = q
	h = gx
	i = gx
	goto b
e:
	gw = 0
	bi = k
	aT = l
	bj = n
	bk = o
	bl = gw
	bm = gw
	goto n
a8:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[462])))
	bb = 2
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[460])))
	ah = Fn4161(m, A, ds)
	a = m.M
	if ah == 0 {
		p = bb
		q = A
		goto d
	}
	dt = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[430])))
	h1 = m.Env.PyDict_SetItem(m, h0, ds, ah)
	a = m.M
	if h1 < dt {
		k = bb
		l = A
		n = dt
		o = ah
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	ai = Fn4161(m, A, dr)
	a = m.M
	if ai == 0 {
		p = bb
		q = A
		goto d
	}
	dw = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[430])))
	h4 = m.Env.PyDict_SetItem(m, h3, dr, ai)
	a = m.M
	if h4 < dw {
		k = bb
		l = A
		n = dw
		o = ai
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		goto I
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dy
	if dy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto J
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	dB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	dC = 1
	h6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[461])))
	O = Fn4160(m, h6, b+48, dC)
	a = m.M
	if O == 0 {
		c = 3
		d = dC
		goto a
	}
	dD = 3
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[463])))
	aj = Fn4161(m, O, dE)
	a = m.M
	if aj == 0 {
		p = dD
		q = O
		goto d
	}
	dF = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[430])))
	ia = m.Env.PyDict_SetItem(m, h9, dE, aj)
	a = m.M
	if ia < dF {
		k = dD
		l = O
		n = dF
		o = aj
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto K
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	dI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	dK = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	dL = 1
	ic = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[465])))
	P = Fn4160(m, ic, b+48, dL)
	a = m.M
	if P == 0 {
		c = 4
		d = dL
		goto a
	}
	dM = 4
	id = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[464])))
	ak = Fn4161(m, P, dN)
	a = m.M
	if ak == 0 {
		p = dM
		q = P
		goto d
	}
	dO = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[430])))
	ih = m.Env.PyDict_SetItem(m, ig, dN, ak)
	a = m.M
	if ih < dO {
		k = dM
		l = P
		n = dO
		o = ak
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto M
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	dT = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	aG = 1
	ij = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[467])))
	Q = Fn4160(m, ij, b+48, aG)
	a = m.M
	if Q == 0 {
		c = 5
		d = aG
		goto a
	}
	dU = 5
	ik = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[466])))
	al = Fn4161(m, Q, dV)
	a = m.M
	if al == 0 {
		p = dU
		q = Q
		goto d
	}
	dW = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[430])))
	in = m.Env.PyDict_SetItem(m, im, dV, al)
	a = m.M
	if in < dW {
		k = dU
		l = Q
		n = dW
		o = al
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	bc = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[468])))
	am = Fn4160(m, ip, bc, bc)
	a = m.M
	if am == 0 {
		c = 7
		d = aG
		goto a
	}
	d1 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[430])))
	ir = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[469])))
	is = m.Env.PyDict_SetItem(m, iq, ir, am)
	a = m.M
	if !(0 <= is) {
		f = 7
		g = am
		h = bc
		i = 0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	bP = m.G1
	lr = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lr
	it = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[469])))
	s = Fn4160(m, iu, b+48, 3)
	a = m.M
	if s == 0 {
		c = 8
		d = aG
		goto a
	}
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[471])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[472])))
	an = 8
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[470])))
	ao = Fn4161(m, s, d6)
	a = m.M
	if ao == 0 {
		b2 = an
		b3 = s
		b4 = bc
		goto o
	}
	d7 = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[430])))
	ix = m.Env.PyDict_SetItem(m, iw, d6, ao)
	a = m.M
	if ix < d7 {
		k = an
		l = s
		n = d7
		o = ao
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	ap = Fn4161(m, s, d5)
	a = m.M
	if ap == 0 {
		p = an
		q = s
		goto d
	}
	ea = 0
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[430])))
	iA = m.Env.PyDict_SetItem(m, iz, d5, ap)
	a = m.M
	if iA < ea {
		k = an
		l = s
		n = ea
		o = ap
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	aq = Fn4161(m, s, d4)
	a = m.M
	if aq == 0 {
		p = an
		q = s
		goto d
	}
	ed = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[430])))
	iD = m.Env.PyDict_SetItem(m, iC, d4, aq)
	a = m.M
	if iD < ed {
		k = an
		l = s
		n = ed
		o = aq
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	bR = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[475])))
	B = Fn4160(m, iG, b+48, 2)
	a = m.M
	if B != 0 {
		goto a9
	}
	c = 9
	d = aG
	goto a
o:
	f = b2
	g = b3
	h = b4
	i = 0
	goto b
a9:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[474])))
	bd = 9
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[473])))
	ar = Fn4161(m, B, ek)
	a = m.M
	if ar == 0 {
		p = bd
		q = B
		goto d
	}
	el = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[430])))
	iJ = m.Env.PyDict_SetItem(m, iI, ek, ar)
	a = m.M
	if iJ < el {
		k = bd
		l = B
		n = el
		o = ar
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto V
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	as = Fn4161(m, B, ej)
	a = m.M
	if as == 0 {
		p = bd
		q = B
		goto d
	}
	eo = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[430])))
	iM = m.Env.PyDict_SetItem(m, iL, ej, as)
	a = m.M
	if iM < eo {
		k = bd
		l = B
		n = eo
		o = as
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		goto W
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	et = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	eu = 1
	iO = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[477])))
	R = Fn4160(m, iO, b+48, eu)
	a = m.M
	if R == 0 {
		c = 10
		d = eu
		goto a
	}
	ev = 10
	iP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[476])))
	at = Fn4161(m, R, ew)
	a = m.M
	if at == 0 {
		p = ev
		q = R
		goto d
	}
	ex = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[430])))
	iS = m.Env.PyDict_SetItem(m, iR, ew, at)
	a = m.M
	if iS < ex {
		k = ev
		l = R
		n = ex
		o = at
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eA {
		goto Z
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eB
	if eB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	eC = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	eD = 1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[477])))
	S = Fn4160(m, iU, b+48, eD)
	a = m.M
	if S == 0 {
		c = 11
		d = eD
		goto a
	}
	eE = 11
	iV = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[478])))
	au = Fn4161(m, S, eF)
	a = m.M
	if au == 0 {
		p = eE
		q = S
		goto d
	}
	eG = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[430])))
	iY = m.Env.PyDict_SetItem(m, iX, eF, au)
	a = m.M
	if iY < eG {
		k = eE
		l = S
		n = eG
		o = au
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	eL = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	j = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[477])))
	T = Fn4160(m, i0, b+48, j)
	a = m.M
	if T == 0 {
		c = 12
		d = j
		goto a
	}
	eM = 12
	i1 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[479])))
	av = Fn4161(m, T, eN)
	a = m.M
	if av == 0 {
		p = eM
		q = T
		goto d
	}
	eO = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[430])))
	i4 = m.Env.PyDict_SetItem(m, i3, eN, av)
	a = m.M
	if i4 < eO {
		k = eM
		l = T
		n = eO
		o = av
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eP {
		goto ac
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eQ
	if eQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto ad
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	eT = 16
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[464])))
	aH = Fn4162(m, i6)
	a = m.M
	if aH == 0 {
		c = eT
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	aw = Fn4163(m, aH, b+52, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto ae
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	if aw == 0 {
		c = eT
		d = j
		goto a
	}
	bS = 0
	eW = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[430])))
	ja = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[480])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, aw)
	a = m.M
	if !(bS <= jb) {
		f = 16
		g = aw
		h = bS
		i = 0
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	bT = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[481])))
	jd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[482])))
	je = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[483])))
	U = Fn4164(m, jc, jd, je)
	a = m.M
	if U == 0 {
		c = 22
		d = j
		goto a
	}
	eZ = 22
	e0 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[481])))
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[433])))
	V = Fn4165(m, jf, jg, U)
	a = m.M
	if V == 0 {
		b2 = eZ
		b3 = U
		b4 = bS
		goto o
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e1 = 0
	e2 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[430])))
	jj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[481])))
	jk = m.Env.PyDict_SetItem(m, ji, jj, V)
	a = m.M
	if !(e1 <= jk) {
		e3 = 0
		bi = eZ
		aT = U
		bj = e1
		bk = e3
		bl = V
		bm = e3
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	e8 = 27
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[473])))
	aI = Fn4162(m, jm)
	a = m.M
	if aI == 0 {
		c = e8
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jo
	ax = Fn4163(m, aI, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	if ax == 0 {
		c = e8
		d = j
		goto a
	}
	fb = 0
	fc = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[430])))
	jq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[485])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, ax)
	a = m.M
	if !(fb <= jr) {
		f = 27
		g = ax
		h = fb
		i = 0
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[463])))
	F = Fn4162(m, jt)
	a = m.M
	if F == 0 {
		c = 32
		d = j
		goto a
	}
	be = 32
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		ff = 0
		w = be
		x = ff
		y = F
		z = ff
		goto f
	}
	fg = 0
	fh = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[486])))
	jv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[487])))
	jw = m.Env.PyDict_SetItem(m, v, ju, jv)
	a = m.M
	if jw < fg {
		w = be
		x = fg
		y = F
		z = v
		goto f
	}
	bU = 0
	fi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[488])))
	jy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[489])))
	jz = m.Env.PyDict_SetItem(m, v, jx, jy)
	a = m.M
	if jz < bU {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	aJ = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[490])))
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[482])))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[430])))
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[491])))
	W = Fn4166(m, aJ+764976, 8, jA, jB, jC, jD)
	a = m.M
	if W == 0 {
		w = be
		x = bU
		y = F
		z = v
		goto f
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	if aK == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	ay = Fn4163(m, F, b+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fj {
		goto ak
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fk
	if fk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if ay == 0 {
		c = 32
		d = j
		goto a
	}
	fn = 0
	fo = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[430])))
	jG = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[490])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, ay)
	a = m.M
	if !(fn <= jH) {
		f = 32
		g = ay
		h = fn
		i = 0
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto am
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[463])))
	C = Fn4162(m, jJ)
	a = m.M
	if C == 0 {
		c = 64
		d = j
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		bq = 64
		br = C
		goto E
	}
	fr = 0
	bf = 64
	fs = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[486])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[492])))
	jM = m.Env.PyDict_SetItem(m, t, jK, jL)
	a = m.M
	if !(fr <= jM) {
		aa = bf
		ab = C
		ac = t
		ad = fr
		ae = 0
		goto i
	}
	ft = 0
	fu = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[493])))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[470])))
	jP = m.Env.PyDict_SetItem(m, t, jN, jO)
	a = m.M
	if !(ft <= jP) {
		aa = bf
		ab = C
		ac = t
		ad = ft
		ae = 0
		goto i
	}
	bV = 0
	fv = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[488])))
	jR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[489])))
	jS = m.Env.PyDict_SetItem(m, t, jQ, jR)
	a = m.M
	if !(bV <= jS) {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	aL = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[494])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[482])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[430])))
	jW = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[495])))
	X = Fn4166(m, aL+764992, 8, jT, jU, jV, jW)
	a = m.M
	if X == 0 {
		aa = bf
		ab = C
		ac = t
		ad = bV
		ae = 0
		goto i
	}
	jX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM + 1
	if aM == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	az = Fn4163(m, C, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if az == 0 {
		c = 64
		d = j
		goto a
	}
	fA = 0
	fB = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[430])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[494])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, az)
	a = m.M
	if !(fA <= j0) {
		f = 64
		g = az
		h = fA
		i = 0
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ap:
	fE = 0
	fF = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[496])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[482])))
	e = Fn4164(m, j1, j2, fE)
	a = m.M
	if e == 0 {
		c = 83
		d = j
		goto a
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		gv = fE
		goto aq
	}
	fG = 0
	fH = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[497])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[498])))
	j5 = m.Env.PyDict_SetItem(m, K, j3, j4)
	a = m.M
	if j5 < fG {
		gu = fG
		goto ar
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[499])))
	if j6 != j7 {
		goto ba
	}
	j9 = m.Env.PyDict_SetItem(m, e, fI, K)
	a = m.M
	fJ = j9
bb:
	fK = 0
	if fJ < fK {
		gu = fK
		goto ar
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto as
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kc = m.G9
	kd = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[497])))
	if kb != kc {
		goto bc
	}
	ke = m.G5
	kf = m.Env.PyDict_SetItem(m, e, fN, ke)
	a = m.M
	fO = kf
bd:
	bW = 0
	if bW <= fO {
		goto be
	}
	f = 84
	g = e
	h = bW
	i = 0
	goto b
aq:
	f = 83
	g = e
	h = gv
	i = 0
	goto b
ar:
	f = 83
	g = e
	h = K
	i = gu
	goto b
ba:
	ka = m.Env.PyObject_SetItem(m, e, fI, K)
	a = m.M
	fJ = ka
	goto bb
bc:
	kg = m.G5
	kh = m.Env.PyObject_SetItem(m, e, fN, kg)
	a = m.M
	fO = kh
	goto bd
be:
	bX = 86
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		b2 = bX
		b3 = e
		b4 = bW
		goto o
	}
	fP = 0
	fQ = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[500])))
	kj = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[501])))
	kk = m.Env.PyDict_SetItem(m, G, ki, kj)
	a = m.M
	if kk < fP {
		b1 = fP
		goto r
	}
	fR = 0
	fS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[488])))
	km = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[502])))
	kn = m.Env.PyDict_SetItem(m, G, kl, km)
	a = m.M
	if kn < fR {
		b1 = fR
		goto r
	}
	bY = 0
	aN = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[503])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[482])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[430])))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[504])))
	H = Fn4166(m, aN+765008, bY, ko, kp, kq, kr)
	a = m.M
	if H == bY {
		b1 = bY
		goto r
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ku = m.G9
	kv = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[505])))
	if kt != ku {
		goto bf
	}
	kw = m.Env.PyDict_SetItem(m, e, fT, H)
	a = m.M
	fU = kw
bg:
	fV = 0
	if fV <= fU {
		goto bh
	}
	f = bX
	g = e
	h = fV
	i = H
	goto b
r:
	f = bX
	g = e
	h = G
	i = b1
	goto b
bf:
	kx = m.Env.PyObject_SetItem(m, e, fT, H)
	a = m.M
	fU = kx
	goto bg
bh:
	fW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	bg = 90
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		p = bg
		q = e
		goto d
	}
	fY = 0
	fZ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[488])))
	kz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[471])))
	kA = m.Env.PyDict_SetItem(m, I, ky, kz)
	a = m.M
	if kA < fY {
		f = bg
		g = e
		h = fY
		i = I
		goto b
	}
	bZ = 0
	aP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[506])))
	kC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[482])))
	kD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[430])))
	kE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[507])))
	J = Fn4166(m, aP+765024, bZ, kB, kC, kD, kE)
	a = m.M
	if J == bZ {
		f = bg
		g = e
		h = bZ
		i = I
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = I
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	if aQ == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kH = m.G9
	kI = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[508])))
	if kG != kH {
		goto bi
	}
	kJ = m.Env.PyDict_SetItem(m, e, f0, J)
	a = m.M
	f1 = kJ
bj:
	f2 = 0
	if f2 <= f1 {
		goto bk
	}
	f = bg
	g = e
	h = J
	i = f2
	goto b
bi:
	kK = m.Env.PyObject_SetItem(m, e, f0, J)
	a = m.M
	f1 = kK
	goto bj
bk:
	f3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	f5 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[496])))
	kM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[433])))
	Y = Fn4165(m, kL, kM, e)
	a = m.M
	if Y == 0 {
		gv = 0
		goto aq
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	f6 = 0
	f7 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[430])))
	kP = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[496])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, Y)
	a = m.M
	if !(f6 <= kQ) {
		f = 83
		g = e
		h = Y
		i = f6
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[463])))
	D = Fn4162(m, kS)
	a = m.M
	if D == 0 {
		c = 102
		d = j
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		bn = 102
		bo = 0
		bp = D
		goto F
	}
	gc = 0
	bh = 102
	gd = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[486])))
	kU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[492])))
	kV = m.Env.PyDict_SetItem(m, u, kT, kU)
	a = m.M
	if kV < gc {
		w = bh
		x = gc
		y = u
		z = D
		goto f
	}
	ge = 0
	gf = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[509])))
	kX = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[496])))
	kY = m.Env.PyDict_SetItem(m, u, kW, kX)
	a = m.M
	if kY < ge {
		w = bh
		x = ge
		y = u
		z = D
		goto f
	}
	b0 = 0
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[488])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[489])))
	k1 = m.Env.PyDict_SetItem(m, u, kZ, k0)
	a = m.M
	if k1 < b0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	aR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[510])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[482])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[430])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[511])))
	Z = Fn4166(m, aR+765040, 8, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		w = bh
		x = b0
		y = u
		z = D
		goto f
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = u
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	if aS == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aA = Fn4163(m, D, b+52, -2147483647)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gk
	if gk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	if aA == 0 {
		c = 102
		d = j
		goto a
	}
	gl = 0
	gm = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[430])))
	k8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[510])))
	k9 = m.Env.PyDict_SetItem(m, k7, k8, aA)
	a = m.M
	if !(gl <= k9) {
		f = 102
		g = aA
		h = gl
		i = 0
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c
	}
	gq = 0
	gr = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[430])))
	lb = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[512])))
	lc = m.Env.PyDict_SetItem(m, la, lb, aB)
	a = m.M
	if !(gq <= lc) {
		f = 1
		g = aB
		h = gq
		i = 0
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gs {
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gt
	if gt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto g
aE:
	lk = m.Env.PyErr_Occurred(m)
	a = m.M
	if lk != 0 {
		goto g
	}
	ll = m.G1
	lm = m.G3
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+4495)
	a = m.M
	goto g
aG:
	gU = 0
	goto aH
}
func Fn9682(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, gl, b, gm, ch, gn, gp, gq, ci, cj, aS, w, ck, cl, cm, cn int32
	var co, cp, bn, gr, gs, gt, gu, bo, cq, bp, cr, gv, bq, gw, br, gx int32
	var cs, bs, ct, cu, bt, cv, cw, bu, h, ar, cx, cy, bv, gy, gz, ad int32
	var aT, R, gA, gB, cz, cA, gC, cB, cC, bw, as, gD, gE, bx, aU, by int32
	var bz, aV, aW, bA, bB, aX, bC, gF, gG, cD, cE, aY, gH, aZ, cF, cG int32
	var gI, cH, cI, bD, a0, cJ, cK, cL, bE, cM, cN, cO, cP, cQ, bF, a1 int32
	var gJ, gK, gL, cR, gM, cS, gN, cT, gO, cU, gP, cV, at, cW, cX, cY int32
	var cZ, gQ, gR, c0, gS, gT, bG, c1, gU, c2, gV, gW, gX, c3, bH, gY int32
	var gZ, g0, g1, bI, g2, g3, c4, c5, g4, g5, c6, g6, c7, g7, c8, g8 int32
	var c9, g9, da, ha, db, hb, dc, a2, hc, au, a3, hd, he, ae, dd, hf int32
	var hg, hh, de, df, hi, hj, x, bJ, bK, hk, dg, hl, dh, hm, hn, S int32
	var di, dj, av, dk, ho, hp, hq, dl, dm, hr, hs, y, bL, ht, dn, hu int32
	var do, hv, hw, T, dp, dq, a4, dr, hx, hy, hz, hA, ds, dt, a5, hB int32
	var hC, hD, hE, hF, hG, a6, du, hH, hI, hJ, hK, a7, dv, hL, hM, hN int32
	var hO, dw, hP, bM, hQ, U, hR, hS, af, dx, hT, hU, hV, dy, dz, dA int32
	var dB, hW, hX, hY, hZ, h0, h1, aw, h2, h3, bN, ag, dC, h4, h5, h6 int32
	var dD, dE, h7, bO, h8, h9, V, ia, ib, ic, a8, id, ie, ig, ih, dF int32
	var ii, ij, ik, il, im, in, io, ip, iq, dG, ah, a9, ir, ai, dH, dI int32
	var dJ, dK, is, it, iu, dL, dM, ax, ba, iv, aj, dN, dO, dP, dQ, iw int32
	var ix, iy, dR, dS, bP, dT, dU, iz, iA, iB, iC, dV, ay, iD, iE, iF int32
	var iG, z, iH, dW, dX, iI, iJ, iK, dY, dZ, d0, az, iL, iM, iN, iO int32
	var A, iP, d1, d2, iQ, iR, iS, d3, d4, d5, aA, iT, iU, iV, iW, r int32
	var iX, iY, bQ, d6, d7, d8, iZ, i0, i1, d9, ea, bR, i2, i3, i4, c int32
	var i5, i6, eb, ec, ed, i7, i8, ee, ef, g, i9, ja, eg, eh, ei, jb int32
	var jc, ej, ek, bS, aB, jd, je, jf, jg, s, el, jh, ji, bT, em, jj int32
	var jk, jl, en, jm, jn, eo, ep, eq, er, bU, aC, jo, jp, jq, jr, B int32
	var es, js, jt, ju, jv, et, jw, jx, eu, ev, ew, ex, bV, aD, jy, jz int32
	var jA, jB, C, ey, jC, jD, jE, jF, ez, jG, jH, eA, bW, eB, eC, jI int32
	var jJ, bX, jK, jL, bY, ak, jM, jN, jO, eD, jP, jQ, eE, eF, eG, eH int32
	var bZ, aE, jR, jS, jT, jU, D, eI, jV, jW, jX, jY, eJ, jZ, j0, eK int32
	var eL, eM, eN, b0, aF, j1, j2, j3, j4, E, eO, j5, j6, j7, j8, eP int32
	var j9, ka, eQ, eR, eS, eT, aG, b1, aH, kb, kc, kd, ke, al, kf, bb int32
	var kg, kh, W, eU, eV, ki, kj, kk, eW, kl, km, eX, eY, eZ, e0, b2 int32
	var aI, kn, ko, kp, kq, F, e1, kr, ks, kt, ku, e2, kv, kw, e3, e4 int32
	var e5, e6, b3, aJ, kx, ky, kz, kA, G, e7, kB, kC, kD, kE, e8, kF int32
	var kG, e9, fa, fb, fc, b4, aK, kH, kI, kJ, kK, H, fd, kL, kM, kN int32
	var kO, fe, kP, kQ, ff, fg, fh, fi, b5, aL, kR, kS, kT, kU, I, fj int32
	var kV, kW, kX, kY, fk, kZ, k0, fl, fm, fn, fo, b6, aM, k1, k2, k3 int32
	var k4, J, fp, k5, k6, k7, k8, fq, k9, la, fr, b7, fs, ft, fu, lb int32
	var lc, X, fv, ld, b8, fw, le, lf, lg, fx, fy, fz, fA, fB, aN, lh int32
	var li, lj, lk, K, ll, lm, b9, fC, fD, fE, ln, lo, lp, fF, fG, fH int32
	var aO, lq, lr, ls, lt, Y, lu, fI, fJ, lv, lw, lx, fK, fL, fM, aP int32
	var ly, lz, lA, lB, Z, lC, fN, fO, lD, lE, lF, fP, fQ, am, fR, fS int32
	var fT, fU, lG, lH, lI, fV, fW, fX, ca, cb, cc, aa, ab, d, e, f int32
	var t, u, bc, bd, be, lJ, lK, lL, p, fY, fZ, f0, lM, lN, lO, cd int32
	var f1, f2, f3, ac, i, j, f4, an, ao, ap, aq, f5, bf, bg, bh, bi int32
	var bj, f6, f7, k, l, n, o, bk, f8, f9, L, N, O, P, bl, ga int32
	var gb, gc, gd, ge, gf, q, aQ, aR, lP, gg, lQ, lR, ce, gh, bm, lS int32
	var gi, gj, lT, lU, lV, lW, v, lX, lY, gk, cf, cg int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gv, iH, iP, iX, jh, js, jC, jV, j5, kf, kr, kB, kL, kV, k5, ld
	_, _, _ = ll, lu, lC
	Q = 0
	gl = m.G0
	b = gl - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	gm = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[513])))
	if ch == Q {
		goto aj
	}
	if ch == l0 {
		cf = b
		cg = Q
		goto o
	}
	gn = m.G1
	gp = m.G6
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.Env.PyErr_SetString(m, gq, gn+105733)
	a = m.M
	cf = b
	cg = -1
o:
	m.G0 = cf + 272
	return cg
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ci {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci + 1
ak:
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[513]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[514]))) = aS
	w = 1
	if aS == 0 {
		ac = w
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ck {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck + 1
al:
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[515]))) = cm
	if cm == 0 {
		ac = w
		goto f
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[516]))) = co
	if co == 0 {
		ac = w
		goto f
	}
	cp = 0
	bn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[513])))
	gs = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[515])))
	gt = m.Env.PyObject_SetAttrString(m, gr, bn+88218, gs)
	a = m.M
	if gt < cp {
		i = cp
		j = w
		goto b
	}
	gu = m.G7
	bo = *(*int32)(unsafe.Add(a, uint32(gu)))
	if bo&-65536 == 51314688 {
		goto p
	}
	cq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bo) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bo)>>(uint(cq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp + 79966
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 57751
	cr = b + 64
	gv = m.Env.PyOS_snprintf(m, cr, int32(200), bp+79204, b+cq)
	a = m.M
	bq = 0
	gw = m.Env.PyErr_WarnEx(m, bq, cr, int32(1))
	a = m.M
	if bq <= gw {
		goto p
	}
	i = bq
	j = 1
b:
	f4 = 0
	an = i
	ao = j
	ap = f4
	aq = f4
i:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f5 == 0 {
		k = an
		l = ao
		n = ap
		o = aq
		goto g
	}
	bf = an
	bg = ao
	bh = ap
	bi = f5
	bj = aq
am:
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f6 {
		k = bf
		l = bg
		n = bh
		o = bj
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f7
	if f7 != 0 {
		k = bf
		l = bg
		n = bh
		o = bj
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	k = bf
	l = bg
	n = bh
	o = bj
g:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bk == 0 {
		L = k
		N = l
		O = n
		P = o
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f8 {
		L = k
		N = l
		O = n
		P = o
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f9
	if f9 != 0 {
		L = k
		N = l
		O = n
		P = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	L = k
	N = l
	O = n
	P = o
j:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bl == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		goto m
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gb
	if gb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		goto n
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gd
	if gd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if L == 0 {
		q = b
		aQ = N
		aR = P
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ge {
		q = b
		aQ = N
		aR = P
		goto k
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gf
	if gf != 0 {
		q = b
		aQ = N
		aR = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = b
	aQ = N
	aR = P
k:
	lP = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[513])))
	if gg == 0 {
		goto an
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[514])))
	if aR^1|base.B2i32(lR == 0) != 0 {
		bm = gg
		goto ao
	}
	ce = m.G1
	Fn9695(m, ce+79961, aQ, ce+3039)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[513])))
	if gh == 0 {
		v = q
		goto e
	}
	bm = gh
ao:
	lS = m.G1
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[513]))) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gi {
		v = q
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gj
	if gj != 0 {
		v = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	v = q
e:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[513])))
	if lY != 0 {
		goto ap
	}
	gk = -1
aq:
	cf = v
	cg = gk
	goto o
f:
	i = 0
	j = ac
	goto b
p:
	br = 0
	gx = m.G1
	cs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[517]))) = cs
	if cs == br {
		i = br
		j = w
		goto b
	}
	bs = 0
	ct = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ct+107070, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[518]))) = cu
	if cu == bs {
		i = bs
		j = w
		goto b
	}
	bt = 0
	cv = m.G1
	cw = m.Env.PyUnicode_FromStringAndSize(m, cv+107070, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[519]))) = cw
	if cw == bt {
		i = bt
		j = w
		goto b
	}
	bu = 0
	h = m.Env.PyBytes_FromStringAndSize(m, bu, int32(2748))
	a = m.M
	if h == bu {
		i = bu
		j = w
		goto b
	}
	ar = h + 16
	cx = 0
	cy = cx
	bv = cx
ar:
	gy = m.G1
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy+516704+bv))))
	ad = cy
	aT = gz | 65280
	R = bv + 1
as:
	if aT&1 == 0 {
		goto at
	}
	gA = m.G1
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA+516704+R))))
	*(*uint8)(unsafe.Add(a, uint32(ar+ad))) = uint8(gB)
	cz = 1
	aV = ad + cz
	aW = R + cz
au:
	if 2748 <= uint32(aV) {
		goto av
	}
	if aT&512 == 0 {
		cy = aV
		bv = aW
		goto ar
	}
	ad = aV
	aT = int32(uint32(aT) >> 1)
	R = aW
	goto as
av:
	if aW != 2113 {
		goto aw
	}
	bA = 0
	bB = bA
	aX = bA
	bC = bA
ax:
	gF = m.G1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+516112+aX))))
	cD = gG & 127
	cE = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bB, cD, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aY == cE {
		aZ = aY
		goto q
	}
	if uint32(bC) < 16 {
		aZ = aY
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = gH
q:
	if aZ != 0 {
		goto ay
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	i = 0
	j = 1
	goto b
at:
	cA = R + 2
	gC = m.G1
	cB = gC + 516704 + R
	cC = int32(*(*int8)(unsafe.Add(a, uint32(cB))))
	bw = cC & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cB+1))))
	if cC <= -1 {
		goto az
	}
	bx = cA
	aU = as
	by = bw
s:
	bz = aU + 3
	if bz == 0 {
		goto aA
	}
	base.MemoryCopy(m, ar+ad, ar+(ad-(by+aU))+-3, bz)
aA:
	aV = bz + ad
	aW = bx
	goto au
az:
	if !(base.I32_extend8_s(as) < 0) {
		bx = cA
		aU = as & 31
		by = as<<2&384 + bw
		goto s
	}
	gD = m.G1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+516704+R+2))))
	bx = R + 3
	aU = gE
	by = as<<7&16256 + bw
	goto s
t:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = 0
	j = f3
	goto b
aw:
	lM = m.G1
	lN = m.G6
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+77708)
	a = m.M
	cd = 1
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		i = 0
		j = cd
		goto b
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 != 0 {
		i = 0
		j = cd
		goto b
	}
	f3 = cd
	goto t
aB:
	bD = cH
	a0 = -88
aC:
	cJ = m.G1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+516608+a0+88))))
	cL = m.Env.PyBytes_FromStringAndSize(m, ar+bD, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ+989476+a0+792))) = cL
	if cL != 0 {
		goto aD
	}
	bE = 1
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		i = 0
		j = bE
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		i = 0
		j = bE
		goto b
	}
	f3 = bE
	goto t
ay:
	gI = m.G1
	*(*int32)(unsafe.Add(a, uint32(gI+989476+aX+220))) = aZ
	cH = bB + cD
	cI = bC + 1
	if cI != 121 {
		bB = cH
		aX = aX + 4
		bC = cI
		goto ax
	}
	goto aB
aE:
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bF = 220
aF:
	a1 = 1
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+989476+bF)))
	gL = m.Env.PyObject_Hash(m, gK)
	a = m.M
	if gL == -1 {
		ac = a1
		goto f
	}
	cR = bF + 4
	if cR != 792 {
		bF = cR
		goto aF
	}
	gM = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[520]))) = cS
	if cS == 0 {
		ac = a1
		goto f
	}
	gN = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[521]))) = cT
	if cT == 0 {
		ac = a1
		goto f
	}
	gO = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[522]))) = cU
	if cU == 0 {
		ac = a1
		goto f
	}
	gP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gP
	cV = 1
	at = m.Env.PyTuple_Pack(m, cV, b)
	a = m.M
	if at == 0 {
		goto aG
	}
	cW = m.G1
	cX = Fn9683(m, 0, cW+861952, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[523]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		c0 = cX
		goto aH
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aI:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[523])))
	c0 = gR
aH:
	if c0 != 0 {
		goto aJ
	}
aG:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS != 0 {
		fY = cV
		goto v
	}
aJ:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT != 0 {
		goto w
	}
	bG = m.G1
	c1 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[523])))
	c2 = Fn9683(m, gU, bG+862040, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[524]))) = c2
	if c2 != 0 {
		goto aK
	}
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		p = c1
		goto c
	}
aK:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[525])))
	if gX == 0 {
		goto aL
	}
	c3 = 0
	bH = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[513])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[526])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[527])))
	g1 = m.Env.PyObject_SetAttr(m, gY, gZ, g0)
	a = m.M
	if g1 < c3 {
		p = c3
		goto c
	}
aL:
	bI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bI == 0 {
		goto w
	}
	g2 = m.G1
	g3 = m.Env.PyDict_GetItemString(m, bI, g2+79966)
	a = m.M
	if g3 != 0 {
		goto aM
	}
	c4 = 0
	c5 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[513])))
	g5 = m.Env.PyDict_SetItemString(m, bI, c5+79966, g4)
	a = m.M
	if g5 < c4 {
		p = c4
		goto c
	}
aM:
	c6 = 0
	g6 = Fn9684(m)
	a = m.M
	if g6 < c6 {
		p = c6
		goto c
	}
	c7 = 0
	g7 = Fn9685(m)
	a = m.M
	if g7 < c7 {
		p = c7
		goto c
	}
	c8 = 0
	g8 = Fn9686(m)
	a = m.M
	if g8 < c8 {
		p = c8
		goto c
	}
	c9 = 0
	g9 = Fn9687(m)
	a = m.M
	if g9 < c9 {
		p = c9
		goto c
	}
	da = 0
	ha = Fn9688(m)
	a = m.M
	if ha < da {
		p = da
		goto c
	}
	db = 0
	hb = Fn9689(m)
	a = m.M
	if hb < db {
		p = db
		goto c
	}
	dc = 0
	a2 = 1
	hc = Fn9690(m)
	a = m.M
	if dc <= hc {
		goto aN
	}
	d = dc
	e = 1
	f = a2
a:
	an = d
	ao = e
	ap = 0
	aq = f
	goto i
aD:
	cO = a0 + 4
	if cO != 0 {
		bD = bD + cK
		a0 = cO
		goto aC
	}
	goto aE
x:
	an = fZ
	ao = f0
	ap = 0
	aq = 1
	goto i
v:
	fZ = 0
	f0 = fY
	goto x
w:
	fY = 1
	goto v
c:
	fZ = p
	f0 = 1
	goto x
l:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9698(m, au, lJ, lK, lL)
	a = m.M
	an = bc
	ao = bd
	ap = be
	aq = a2
	goto i
d:
	bc = t
	bd = u
	be = 0
	goto l
aN:
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9691(m, au, b+60, b+56, b+52)
	a = m.M
	a3 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[528])))
	ae = Fn9692(m, he, a3, a3)
	a = m.M
	if ae == a3 {
		goto y
	}
	dd = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[514])))
	hg = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[529])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, ae)
	a = m.M
	if hh < 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto z
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[529])))
	x = Fn9693(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bJ = 13
	bK = 0
	if x == bK {
		t = bK
		u = bJ
		goto d
	}
	hk = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[530])))
	hl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dh == 0 {
		goto aO
	}
	hm = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, x, dg)
	a = m.M
	S = hm
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	if S == 0 {
		t = bK
		u = bJ
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto A
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dk = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[514])))
	hp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[530])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, S)
	a = m.M
	if hq < av {
		t = av
		u = bJ
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[529])))
	y = Fn9693(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	bL = 14
	if y == 0 {
		t = av
		u = bL
		goto d
	}
	ht = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[531])))
	hu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if do == 0 {
		goto aQ
	}
	hv = m.T0[do].(func(*base.Module, int32, int32) int32)(m, y, dn)
	a = m.M
	T = hv
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	if T == 0 {
		t = av
		u = bL
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	dr = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[514])))
	hy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[532])))
	hz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hA = m.Env.PyDict_SetItem(m, hx, hy, hz)
	a = m.M
	if hA < a4 {
		bc = a4
		bd = bL
		be = a4
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	hB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9681(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9681(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	hD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9681(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
aS:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9691(m, aw, b+52, b+56, b+60)
	a = m.M
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[533])))
	bN = 0
	ag = Fn9692(m, h3, bN, bN)
	a = m.M
	if ag == bN {
		goto E
	}
	dC = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[514])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[533])))
	h6 = m.Env.PyDict_SetItem(m, h4, h5, ag)
	a = m.M
	if h6 < 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9681(m, h7)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9681(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9681(m, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
aT:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	ah = Fn9699(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	if ah != 0 {
		goto aU
	}
	d = dG
	e = 21
	f = a2
	goto a
y:
	Fn9681(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hE = m.G3
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn9694(m, au, hF)
	a = m.M
	if hG != 0 {
		goto aV
	}
	t = a3
	u = 7
	goto d
aO:
	hn = m.Env.PyObject_GetAttr(m, x, dg)
	a = m.M
	S = hn
	goto aP
aQ:
	hw = m.Env.PyObject_GetAttr(m, y, dn)
	a = m.M
	T = hw
	goto aR
aV:
	a6 = m.G1
	Fn9695(m, a6+79966, 7, a6+3039)
	a = m.M
	Fn9696(m, au, b+48, b+44, b+40)
	a = m.M
	du = 0
	hH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[514])))
	hI = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[529])))
	hJ = m.G5
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if !(du <= hK) {
		t = du
		u = 9
		goto d
	}
	a7 = 0
	dv = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[514])))
	hM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[532])))
	hN = m.G5
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(a7 <= hO) {
		t = a7
		u = 10
		goto d
	}
	dw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hP
	bM = 11
	hQ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[535])))
	U = Fn9692(m, hQ, b+64, 1)
	a = m.M
	if U == 0 {
		t = a7
		u = bM
		goto d
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[534])))
	af = Fn9697(m, U, hS)
	a = m.M
	if af == 0 {
		bc = a7
		bd = bM
		be = U
		goto l
	}
	dx = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[514])))
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[530])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, af)
	a = m.M
	if !(0 <= hV) {
		bc = af
		bd = bM
		be = U
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dz
	if dz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9681(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9681(m, hX)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9681(m, hY)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9698(m, au, hZ, h0, h1)
	a = m.M
	goto aS
E:
	V = 0
	Fn9681(m, V)
	a = m.M
	Fn9681(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Fn9681(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	Fn9681(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9681(m, V)
	a = m.M
	ia = m.G3
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn9694(m, aw, ib)
	a = m.M
	if ic != 0 {
		goto aW
	}
	dF = 17
aX:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9698(m, aw, ii, ij, ik)
	a = m.M
	d = 0
	e = dF
	f = a2
	goto a
aY:
	il = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9681(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9681(m, im)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9681(m, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9698(m, aw, io, ip, iq)
	a = m.M
	goto aT
aW:
	a8 = m.G1
	Fn9695(m, a8+79966, 17, a8+3039)
	a = m.M
	Fn9696(m, aw, b+40, b+44, b+48)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[514])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[533])))
	ig = m.G5
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if 0 <= ih {
		goto aY
	}
	dF = 19
	goto aX
aU:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ir = m.G42
	ai = Fn9700(m, ir, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9681(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	dH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dH {
		goto I
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dI
	if dI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ai != 0 {
		goto aZ
	}
	aa = 21
	ab = a9
h:
	k = 0
	l = aa
	n = ab
	o = 1
	goto g
aZ:
	dJ = 0
	dK = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[514])))
	it = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[536])))
	iu = m.Env.PyDict_SetItem(m, is, it, ai)
	a = m.M
	if !(dJ <= iu) {
		d = dJ
		e = 21
		f = 1
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	ax = Fn9701(m)
	a = m.M
	if ax == 0 {
		q = b
		aQ = 22
		aR = 1
		goto k
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	iv = m.G42
	aj = Fn9700(m, iv, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9681(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto K
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if aj == 0 {
		L = ba
		N = 22
		O = 0
		P = 1
		goto j
	}
	dP = 0
	dQ = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[514])))
	ix = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[537])))
	iy = m.Env.PyDict_SetItem(m, iw, ix, aj)
	a = m.M
	if !(dP <= iy) {
		d = dP
		e = 22
		f = 1
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dR {
		goto L
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dS
	if dS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	dT = 1
	dU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[514])))
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[538])))
	iB = m.G5
	iC = m.Env.PyDict_SetItem(m, iz, iA, iB)
	a = m.M
	if !(bP <= iC) {
		k = 0
		l = 26
		n = bP
		o = dT
		goto g
	}
	dV = 0
	ay = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[539])))
	iE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[540])))
	iF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[514])))
	iG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[541])))
	z = Fn9702(m, ay+861680, iD, dV, iE, iF, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	if z == 0 {
		k = 0
		l = 29
		n = dV
		o = dT
		goto g
	}
	iH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	dW = 0
	dX = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[514])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[539])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, z)
	a = m.M
	if dW <= iK {
		goto a0
	}
	ca = 29
	cb = dW
	cc = z
M:
	bf = 0
	bg = ca
	bh = cb
	bi = cc
	bj = 1
	goto am
a0:
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	d0 = 0
	az = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[542])))
	iM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[540])))
	iN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[514])))
	iO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[543])))
	A = Fn9702(m, az+861696, iL, d0, iM, iN, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	if A == 0 {
		aa = 39
		ab = d0
		goto h
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	d1 = 0
	d2 = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[514])))
	iR = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[542])))
	iS = m.Env.PyDict_SetItem(m, iQ, iR, A)
	a = m.M
	if !(d1 <= iS) {
		ca = 39
		cb = d1
		cc = A
		goto M
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	d5 = 0
	aA = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[544])))
	iU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[540])))
	iV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[514])))
	iW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[545])))
	r = Fn9702(m, aA+861712, iT, d5, iU, iV, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	if r == 0 {
		aa = 52
		ab = d5
		goto h
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	iY = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bQ
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d6 + 1
a1:
	d7 = 0
	d8 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[514])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[544])))
	i1 = m.Env.PyDict_SetItem(m, iZ, i0, r)
	a = m.M
	if !(d7 <= i1) {
		ca = 52
		cb = d7
		cc = r
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bR = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[547])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[540])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[548])))
	c = Fn9703(m, i2, i3, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	if c == 0 {
		aa = 73
		ab = 0
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i6 = m.G9
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[522])))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[549])))
	if i5 != i6 {
		goto a2
	}
	i7 = m.Env.PyDict_SetItem(m, c, ed, ec)
	a = m.M
	ee = i7
a3:
	ef = 0
	g = 1
	if ef <= ee {
		goto a4
	}
	d = ef
	e = 81
	f = g
	goto a
a2:
	i8 = m.Env.PyObject_SetItem(m, c, ed, ec)
	a = m.M
	ee = i8
	goto a3
a4:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = m.G9
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[550])))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[551])))
	if i9 != ja {
		goto a5
	}
	jb = m.Env.PyDict_SetItem(m, c, ei, eh)
	a = m.M
	ej = jb
a6:
	ek = 0
	if ek <= ej {
		goto a7
	}
	d = ek
	e = 83
	f = g
	goto a
a5:
	jc = m.Env.PyObject_SetItem(m, c, ei, eh)
	a = m.M
	ej = jc
	goto a6
a7:
	bS = 0
	aB = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[552])))
	je = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[540])))
	jf = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[514])))
	jg = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[553])))
	s = Fn9702(m, aB+861728, jd, bS, je, jf, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	el = 87
	if s == bS {
		d = bS
		e = el
		f = g
		goto a
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	ji = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bT
	em = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < em {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = em + 1
a8:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = m.G9
	jl = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[555])))
	if jj != jk {
		goto a9
	}
	jm = m.Env.PyDict_SetItem(m, c, en, s)
	a = m.M
	eo = jm
ba:
	ep = 0
	if eo < ep {
		d = ep
		e = el
		f = g
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto Q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bU = 0
	aC = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[556])))
	jp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[540])))
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[514])))
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[557])))
	B = Fn9702(m, aC+861744, jo, bU, jp, jq, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	es = 110
	if B == bU {
		d = bU
		e = es
		f = g
		goto a
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = m.G9
	jv = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[558])))
	if jt != ju {
		goto bb
	}
	jw = m.Env.PyDict_SetItem(m, c, et, B)
	a = m.M
	eu = jw
bc:
	ev = 0
	if eu < ev {
		d = ev
		e = es
		f = g
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ew {
		goto R
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ex
	if ex != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bV = 0
	aD = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[559])))
	jz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[540])))
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[514])))
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[560])))
	C = Fn9702(m, aD+861760, jy, bV, jz, jA, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	ey = 125
	if C == bV {
		d = bV
		e = ey
		f = g
		goto a
	}
	jC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = m.G9
	jF = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[561])))
	if jD != jE {
		goto bd
	}
	jG = m.Env.PyDict_SetItem(m, c, ez, C)
	a = m.M
	eA = jG
be:
	bW = 0
	if eA < bW {
		d = bW
		e = ey
		f = g
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[561])))
	bX = m.Env.PyObject_GetItem(m, c, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	if bX != 0 {
		ak = bX
		goto bf
	}
	jK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[561])))
	bY = Fn9693(m, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		fX = bW
		goto T
	}
	ak = bY
bf:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jN = m.G9
	jO = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[562])))
	if jM != jN {
		goto bg
	}
	jP = m.Env.PyDict_SetItem(m, c, eD, ak)
	a = m.M
	eE = jP
bh:
	eF = 0
	if eE < eF {
		fX = eF
		goto T
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eG {
		goto U
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eH
	if eH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	bZ = 0
	aE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[563])))
	jS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[540])))
	jT = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[514])))
	jU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[564])))
	D = Fn9702(m, aE+861776, jR, bZ, jS, jT, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	eI = 133
	if D == bZ {
		d = bZ
		e = eI
		f = g
		goto a
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = m.G9
	jY = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[565])))
	if jW != jX {
		goto bi
	}
	jZ = m.Env.PyDict_SetItem(m, c, eJ, D)
	a = m.M
	eK = jZ
bj:
	eL = 0
	if eK < eL {
		d = eL
		e = eI
		f = g
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	b0 = 0
	aF = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[566])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[540])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[514])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[567])))
	E = Fn9702(m, aF+861792, j1, b0, j2, j3, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	eO = 139
	if E == b0 {
		d = b0
		e = eO
		f = g
		goto a
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j7 = m.G9
	j8 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[568])))
	if j6 != j7 {
		goto bk
	}
	j9 = m.Env.PyDict_SetItem(m, c, eP, E)
	a = m.M
	eQ = j9
bl:
	eR = 0
	if eQ < eR {
		d = eR
		e = eO
		f = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	b1 = 161
	aH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[569])))
	kc = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[540])))
	kd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[514])))
	ke = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[570])))
	al = Fn9702(m, aH+861808, kb, aG, kc, kd, ke)
	a = m.M
	if al == aG {
		d = aG
		e = b1
		f = g
		goto a
	}
	kf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[571])))
	W = Fn9700(m, kh, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	Fn9681(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	eU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	if W == 0 {
		d = bb
		e = b1
		f = g
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = m.G9
	kk = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[572])))
	if ki != kj {
		goto bm
	}
	kl = m.Env.PyDict_SetItem(m, c, eW, W)
	a = m.M
	eX = kl
bn:
	eY = 0
	if eX < eY {
		d = eY
		e = b1
		f = g
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto Y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	b2 = 0
	aI = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[573])))
	ko = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[540])))
	kp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[514])))
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[574])))
	F = Fn9702(m, aI+861824, kn, b2, ko, kp, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	e1 = 168
	if F == b2 {
		d = b2
		e = e1
		f = g
		goto a
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = m.G9
	ku = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[575])))
	if ks != kt {
		goto bo
	}
	kv = m.Env.PyDict_SetItem(m, c, e2, F)
	a = m.M
	e3 = kv
bp:
	e4 = 0
	if e3 < e4 {
		d = e4
		e = e1
		f = g
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e6
	if e6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	b3 = 0
	aJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[576])))
	ky = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[540])))
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[514])))
	kA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[577])))
	G = Fn9702(m, aJ+861840, kx, b3, ky, kz, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	e7 = 173
	if G == b3 {
		d = b3
		e = e7
		f = g
		goto a
	}
	kB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G9
	kE = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[578])))
	if kC != kD {
		goto bq
	}
	kF = m.Env.PyDict_SetItem(m, c, e8, G)
	a = m.M
	e9 = kF
br:
	fa = 0
	if e9 < fa {
		d = fa
		e = e7
		f = g
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto aa
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	b4 = 0
	aK = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[579])))
	kI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[540])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[514])))
	kK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[580])))
	H = Fn9702(m, aK+861856, kH, b4, kI, kJ, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	fd = 191
	if H == b4 {
		d = b4
		e = fd
		f = g
		goto a
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kN = m.G9
	kO = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[581])))
	if kM != kN {
		goto bs
	}
	kP = m.Env.PyDict_SetItem(m, c, fe, H)
	a = m.M
	ff = kP
bt:
	fg = 0
	if ff < fg {
		d = fg
		e = fd
		f = g
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	b5 = 0
	aL = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[582])))
	kS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[540])))
	kT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[514])))
	kU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[583])))
	I = Fn9702(m, aL+861872, kR, b5, kS, kT, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	fj = 203
	if I == b5 {
		d = b5
		e = fj
		f = g
		goto a
	}
	kV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kX = m.G9
	kY = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[584])))
	if kW != kX {
		goto bu
	}
	kZ = m.Env.PyDict_SetItem(m, c, fk, I)
	a = m.M
	fl = kZ
bv:
	fm = 0
	if fl < fm {
		d = fm
		e = fj
		f = g
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto ac
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	b6 = 0
	aM = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[585])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[540])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[514])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[586])))
	J = Fn9702(m, aM+861888, k1, b6, k2, k3, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	fp = 213
	if J == b6 {
		d = b6
		e = fp
		f = g
		goto a
	}
	k5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k7 = m.G9
	k8 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[587])))
	if k6 != k7 {
		goto bw
	}
	k9 = m.Env.PyDict_SetItem(m, c, fq, J)
	a = m.M
	fr = k9
bx:
	b7 = 0
	if fr < b7 {
		d = b7
		e = fp
		f = g
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fs {
		goto ad
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ft
	if ft != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	fu = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[547])))
	lc = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[517])))
	X = Fn9704(m, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	fv = 73
	if X == 0 {
		d = b7
		e = fv
		f = g
		goto a
	}
	ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	b8 = 0
	fw = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[514])))
	lf = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[547])))
	lg = m.Env.PyDict_SetItem(m, le, lf, X)
	a = m.M
	if lg < b8 {
		an = b8
		ao = fv
		ap = b8
		aq = g
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fx {
		goto ae
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fy
	if fy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	aN = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[588])))
	li = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[540])))
	lj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[514])))
	lk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[589])))
	K = Fn9702(m, aN+861904, lh, 0, li, lj, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	if K != 0 {
		goto by
	}
	aa = 220
	ab = fz
	goto h
a9:
	jn = m.Env.PyObject_SetItem(m, c, en, s)
	a = m.M
	eo = jn
	goto ba
bb:
	jx = m.Env.PyObject_SetItem(m, c, et, B)
	a = m.M
	eu = jx
	goto bc
bd:
	jH = m.Env.PyObject_SetItem(m, c, ez, C)
	a = m.M
	eA = jH
	goto be
T:
	d = fX
	e = 131
	f = g
	goto a
bg:
	jQ = m.Env.PyObject_SetItem(m, c, eD, ak)
	a = m.M
	eE = jQ
	goto bh
bi:
	j0 = m.Env.PyObject_SetItem(m, c, eJ, D)
	a = m.M
	eK = j0
	goto bj
bk:
	ka = m.Env.PyObject_SetItem(m, c, eP, E)
	a = m.M
	eQ = ka
	goto bl
bm:
	km = m.Env.PyObject_SetItem(m, c, eW, W)
	a = m.M
	eX = km
	goto bn
bo:
	kw = m.Env.PyObject_SetItem(m, c, e2, F)
	a = m.M
	e3 = kw
	goto bp
bq:
	kG = m.Env.PyObject_SetItem(m, c, e8, G)
	a = m.M
	e9 = kG
	goto br
bs:
	kQ = m.Env.PyObject_SetItem(m, c, fe, H)
	a = m.M
	ff = kQ
	goto bt
bu:
	k0 = m.Env.PyObject_SetItem(m, c, fk, I)
	a = m.M
	fl = k0
	goto bv
bw:
	la = m.Env.PyObject_SetItem(m, c, fq, J)
	a = m.M
	fr = la
	goto bx
by:
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lm = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = b9
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + 1
bz:
	fD = 0
	fE = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[514])))
	lo = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[588])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, K)
	a = m.M
	if !(fD <= lp) {
		d = fD
		e = 220
		f = 1
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto ag
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	fH = 0
	aO = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[584])))
	lr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[540])))
	ls = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[514])))
	lt = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[590])))
	Y = Fn9702(m, aO+861920, lq, fH, lr, ls, lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	if Y == 0 {
		aa = 240
		ab = fH
		goto h
	}
	lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	fI = 0
	fJ = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[514])))
	lw = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[584])))
	lx = m.Env.PyDict_SetItem(m, lv, lw, Y)
	a = m.M
	if !(fI <= lx) {
		d = fI
		e = 240
		f = 1
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	fM = 0
	aP = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[591])))
	lz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[540])))
	lA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[514])))
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[592])))
	Z = Fn9702(m, aP+861936, ly, fM, lz, lA, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	if Z == 0 {
		aa = 276
		ab = fM
		goto h
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	fN = 0
	fO = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[514])))
	lE = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[591])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, Z)
	a = m.M
	if !(fN <= lF) {
		d = fN
		e = 276
		f = 1
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fP {
		goto ai
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fQ
	if fQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	am = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	if am == 0 {
		fR = 1
		fS = 0
		k = fS
		l = fR
		n = fS
		o = fR
		goto g
	}
	fT = 0
	fU = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[514])))
	lH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[593])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, am)
	a = m.M
	if lI < fT {
		p = fT
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fV {
		v = b
		goto e
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fW
	if fW != 0 {
		v = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = b
	goto e
an:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT != 0 {
		v = q
		goto e
	}
	lU = m.G1
	lV = m.G3
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	m.Env.PyErr_SetString(m, lW, lU+79961)
	a = m.M
	v = q
	goto e
ap:
	gk = 0
	goto aq
}
func Fn11047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ij, b, dn, ik, bD, do, ch, dp, ci, dq, cj, il, im, ck, dr, cl int32
	var ds, bE, in, io, ip, cm, iq, ir, dt, cn, co, du, is, dv, dw, cp int32
	var az, aA, it, iu, iv, iw, dx, dy, j, l, ix, cq, iy, aY, dz, dA int32
	var iz, iA, iB, dB, Z, iC, dC, iD, dD, iE, iF, n, ag, dE, dF, dG int32
	var iG, dH, iH, dI, iI, iJ, aB, iK, iL, H, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, cr, iM, iN, h, dR, cs, dS, dT, dU, am, dV, dW, iO, iP int32
	var bF, k, dX, dY, aZ, dZ, iQ, ct, iR, a0, d0, d1, iS, iT, iU, d2 int32
	var aa, iV, iW, cu, cv, d3, d4, d5, d6, a1, d7, d8, aC, iX, d9, an int32
	var ea, eb, ec, ed, iY, ee, iZ, ef, i0, i1, eg, eh, ei, ej, ek, i2 int32
	var cw, i3, a2, el, em, i4, i5, i6, en, ab, i7, i8, cx, cy, eo, ep int32
	var eq, er, a3, es, et, aD, i9, eu, ao, ev, ew, ex, ey, ja, ez, jb int32
	var eA, jc, jd, eB, eC, eD, eE, eF, cz, je, jf, z, eG, eH, eI, jg int32
	var jh, eJ, eK, eL, eM, eN, bG, cA, cB, cC, aE, ji, eO, a4, jj, cD int32
	var bH, bI, bJ, eP, bK, e, a5, eQ, jk, jl, jm, eR, a6, g, aF, aG int32
	var aH, f, i, p, A, ah, jn, jo, eS, jp, cE, eT, cF, eU, eV, cG int32
	var cH, eW, eX, jq, jr, js, eY, eZ, jt, e0, ju, e1, jv, jw, C, e2 int32
	var e3, e4, jx, jy, bL, e5, cI, e6, e7, e8, e9, fa, jz, fb, jA, fc int32
	var jB, jC, D, fd, fe, ff, jD, jE, bM, fg, cJ, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, d, ai, fq, fr, fs, ft, jF, jG, c, fu, fv, a7 int32
	var fw, fx, fy, fz, jH, jI, I, fA, fB, jJ, jK, jL, jM, fC, fD, fE int32
	var fF, fG, fH, fI, jN, jO, aI, fJ, fK, cK, bN, J, fL, fM, fN, fO int32
	var jP, jQ, aJ, fP, cL, fQ, fR, fS, cM, B, fT, fU, fV, fW, fX, jR int32
	var cN, jS, a8, fY, fZ, jT, jU, jV, f0, ac, jW, f1, jX, f2, jY, jZ int32
	var ad, f3, f4, j0, j1, cO, cP, f5, f6, f7, f8, aK, f9, a9, ga, gb int32
	var E, gc, gd, ge, gf, cQ, gg, gh, j2, gi, j3, gj, j4, j5, K, bO int32
	var gk, gl, gm, gn, j6, j7, j8, j9, o, gp, gq, gr, ka, kb, L, gs int32
	var gt, kc, kd, gu, bP, gv, ke, kf, kg, kh, bQ, gw, gx, gy, gz, gA int32
	var gB, gC, gD, gE, ki, ba, kj, kk, cR, kl, km, kn, ko, gF, ae, kp int32
	var kq, kr, ks, kt, cS, gG, gH, gI, gJ, gK, gL, gM, gN, ku, kv, aL int32
	var gO, gP, cT, N, gQ, gR, gS, gT, kw, kx, aM, gU, cU, gV, gW, gX int32
	var gY, bR, F, gZ, g0, cV, cW, ky, kz, aj, kA, g1, kB, g2, kC, kD int32
	var af, g3, g4, kE, kF, cX, cY, g5, g6, g7, g8, g9, ha, cZ, bb, ak int32
	var hb, hc, kG, hd, kH, he, kI, kJ, ap, aN, hf, hg, hh, kK, kL, aO int32
	var hi, hj, kM, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, aP, c0 int32
	var c1, c2, al, aq, ar, as, at, au, av, aw, ax, hv, hw, bc, bd, be int32
	var bf, bg, bh, bi, bj, hx, hy, aQ, aR, aS, aT, aU, aV, aW, c3, c4 int32
	var c5, c6, c7, c8, c9, bk, bl, bm, bn, bo, bp, bq, br, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, hz, hA, hB, O, P, Q, R, S, T, U, V int32
	var W, X, Y, G, hC, hD, b0, hE, hF, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, da, db, dc, dd, de, df, dg, dh, di, dj, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, hQ, hR, dk, dl, dm, cb, hS, hT, aX int32
	var q, r, s, t, u, v, w, x, y, hU, bs, bt, ay, bu, bv, bw int32
	var bx, by, bz, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7 int32
	var h8, cc, h9, ia, cd, ib, ic, bA, ce, kN, kO, kP, cf, id, ie, cg int32
	var ig, ih, ii, bB, bC int32
	var kQ int64
	_, _ = ip, kP
	ij = m.G0
	b = ij - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	dn = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ik
	kQ = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kQ
	if l3 == 0 {
		goto S
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto h
	}
	if bD == 0 {
		goto S
	}
	do = l1 + l2<<2
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto T
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bE + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE + 29262
	in = m.G16
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, bE+106450, b)
	a = m.M
i:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cg == 0 {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ig {
		goto q
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ih
	if ih != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
q:
	ii = m.G1
	Fn10735(m, ii+84852, 881, ii+3421)
	a = m.M
	bB = 0
	bC = b
j:
	m.G0 = bC + 80
	return bB
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf == 0 {
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < id {
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ie
	if ie != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce + 29262
	kN = m.G16
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, ce+106450, b+32)
	a = m.M
	goto h
a9:
	bA = az + 2
	goto d
ba:
	bA = az + 3
	goto d
k:
	dy = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ix = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[596])))
	cq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[597])))
	iy = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ix, cq, iy)
	a = m.M
	if aY == 0 {
		goto bb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dz {
		Z = aY
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dz + 1
	Z = aY
U:
	iC = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[598])))
	iD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dD == 0 {
		goto bc
	}
	iE = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, Z, dC)
	a = m.M
	n = iE
bd:
	if n != 0 {
		goto be
	}
	ag = 0
	b0 = Z
	hE = ag
	hF = ag
	hG = b
	hH = ag
	hI = ag
	hJ = ag
	hK = 890
	hL = ag
	hM = ag
	hN = ag
bf:
	hO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hO {
		goto V
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hP
	if hP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
V:
	da = hE
	db = hF
	dc = hG
	dd = hH
	de = hI
	df = hJ
	dg = hL
	dh = hK
	di = hM
	dj = hN
bg:
	if db == 0 {
		q = da
		r = dc
		s = dd
		t = de
		u = df
		v = dg
		w = dh
		x = di
		y = dj
		goto a
	}
	b1 = da
	b2 = db
	b3 = dc
	b4 = dd
	b5 = de
	b6 = df
	b7 = dg
	b8 = dh
	b9 = di
	ca = dj
bh:
	hQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hQ {
		q = b1
		r = b3
		s = b4
		t = b5
		u = b6
		v = b7
		w = b8
		x = b9
		y = ca
		goto a
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hR
	if hR != 0 {
		q = b1
		r = b3
		s = b4
		t = b5
		u = b6
		v = b7
		w = b8
		x = b9
		y = ca
		goto a
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	q = b1
	r = b3
	s = b4
	t = b5
	u = b6
	v = b7
	w = b8
	x = b9
	y = ca
a:
	hU = m.G1
	Fn10735(m, hU+84852, w, hU+3421)
	a = m.M
	bs = q
	bt = 0
	ay = r
	bu = s
	bv = t
	bw = u
	bx = v
	by = x
	bz = y
bi:
	if bx == 0 {
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hV {
		goto r
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hW
	if hW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	if bv == 0 {
		goto s
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hX {
		goto s
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hY
	if hY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	if bu == 0 {
		goto t
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hZ {
		goto t
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h0
	if h0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	if bs == 0 {
		goto u
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h1 {
		goto u
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h2
	if h2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	if by == 0 {
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h3 {
		goto v
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h4
	if h4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	if bz == 0 {
		goto w
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h5 {
		goto w
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h6
	if h6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h7 {
		goto x
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h8
	if h8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if cc == 0 {
		goto y
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h9 {
		goto y
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ia
	if ia != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
y:
	cd = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if cd == 0 {
		bB = bt
		bC = ay
		goto j
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ib {
		bB = bt
		bC = ay
		goto j
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ic
	if ic != 0 {
		bB = bt
		bC = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	bB = bt
	bC = ay
	goto j
W:
	dt = (2 - l2) & 3
	if dt == 0 {
		cp = l2
		goto bj
	}
	cn = l2
	co = b + 72 + l2<<2
	du = dt
bk:
	is = *(*int32)(unsafe.Add(a, uint32(co)))
	if is == 0 {
		bA = cn
		goto d
	}
	dv = cn + 1
	dw = du + -1
	if dw != 0 {
		cn = dv
		co = co + 4
		du = dw
		goto bk
	}
	cp = dv
bj:
	if uint32(l2+1) < 3 {
		goto k
	}
	az = cp
	aA = b + 72 + cp<<2
bl:
	it = *(*int32)(unsafe.Add(a, uint32(aA)))
	if it == 0 {
		bA = az
		goto d
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if iu != 0 {
		goto bm
	}
	bA = az + 1
	goto d
a6:
	cm = 0
	iq = m.G1
	ir = Fn10924(m, l3, do, b+56, cm, b+72, l2, bD, iq+86927, cm)
	a = m.M
	if ir < cm {
		goto h
	}
	goto W
S:
	if l2 != 2 {
		goto a8
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dr {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dr + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ds {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ds + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	goto k
T:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dq {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dq + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = 0
	il = m.G1
	im = Fn10924(m, l3, do, b+56, cj, b+72, l2, bD, il+86927, cj)
	a = m.M
	if im < cj {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto W
a7:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	goto T
bm:
	iv = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	if iv == 0 {
		goto a9
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if iw == 0 {
		goto ba
	}
	dx = az + 4
	if dx != 2 {
		az = dx
		aA = aA + 16
		goto bl
	}
	goto k
X:
	aX = 0
	q = aX
	r = b
	s = aX
	t = aX
	u = hS
	v = aX
	w = hT
	x = aX
	y = aX
	goto a
Y:
	hS = 0
	hT = 890
	goto X
bb:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto br
	}
	iz = m.G20
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, dA, iA)
	a = m.M
	if iB == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	dB = Fn10742(m, cq)
	a = m.M
	if dB == 0 {
		goto Y
	}
	Z = dB
	goto U
bc:
	iF = m.Env.PyObject_GetAttr(m, Z, dC)
	a = m.M
	n = iF
	goto bd
z:
	cb = 0
	q = cb
	r = b
	s = cb
	t = k
	u = dl
	v = h
	w = dm
	x = cb
	y = cb
	goto a
A:
	dl = dk
	dm = 892
	goto z
B:
	dl = 0
	dm = 893
	goto z
be:
	dE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dG + 1
bs:
	iG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[599])))
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dI == 0 {
		goto bt
	}
	iI = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, j, dH)
	a = m.M
	aB = iI
bu:
	if aB == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	H = m.Env.PyObject_VectorcallMethod(m, iL, b+56, int32(-2147483646), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	dL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dL {
		goto ab
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dM
	if dM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	dP = 890
	if H != 0 {
		goto bw
	}
	hS = 0
	hT = dP
	goto X
bt:
	iJ = m.Env.PyObject_GetAttr(m, j, dH)
	a = m.M
	aB = iJ
	goto bu
b:
	hC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hC {
		goto ad
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hD
	if hD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if O == 0 {
		da = P
		db = Q
		dc = R
		dd = S
		de = T
		df = U
		dg = W
		dh = V
		di = X
		dj = Y
		goto bg
	}
	b0 = O
	hE = P
	hF = Q
	hG = R
	hH = S
	hI = T
	hJ = U
	hK = V
	hL = W
	hM = X
	hN = Y
	goto bf
ae:
	O = hz
	P = c
	Q = hA
	R = b
	S = d
	T = k
	U = g
	V = hB
	W = h
	X = i
	Y = f
	G = e
	goto b
l:
	O = bS
	P = bT
	Q = 0
	R = b
	S = bU
	T = k
	U = bV
	V = bW
	W = h
	X = bX
	Y = bY
	G = bZ
	goto b
e:
	bS = bk
	bT = bm
	bU = bq
	bV = bl
	bW = bn
	bX = bo
	bY = bp
	bZ = br
	goto l
C:
	bk = 0
	bl = c3
	bm = c4
	bn = c5
	bo = c6
	bp = c7
	bq = c8
	br = c9
	goto e
f:
	if aW != 0 {
		c3 = aQ
		c4 = aR
		c5 = aS
		c6 = aT
		c7 = aU
		c8 = aV
		c9 = aW
		goto C
	}
	q = aR
	r = b
	s = aV
	t = k
	u = aQ
	v = h
	w = aS
	x = aT
	y = aU
	goto a
D:
	hx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hx {
		aQ = bc
		aR = bd
		aS = be
		aT = bf
		aU = bg
		aV = bh
		aW = bi
		goto f
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hy
	if hy != 0 {
		aQ = bc
		aR = bd
		aS = be
		aT = bf
		aU = bg
		aV = bh
		aW = bi
		goto f
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aQ = bc
	aR = bd
	aS = be
	aT = bf
	aU = bg
	aV = bh
	aW = bi
	goto f
c:
	hv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hv {
		goto af
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hw
	if hw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	if ax == 0 {
		aQ = aq
		aR = ar
		aS = as
		aT = at
		aU = au
		aV = av
		aW = aw
		goto f
	}
	bc = aq
	bd = ar
	be = as
	bf = at
	bg = au
	bh = av
	bi = aw
	bj = ax
	goto D
E:
	bS = c0
	bT = c
	bU = d
	bV = g
	bW = c1
	bX = c2
	bY = f
	bZ = e
	goto l
ag:
	c0 = 0
	c1 = 900
	c2 = B
	goto E
bv:
	ht = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ht {
		goto ah
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hu
	if hu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	aP = 0
	b1 = aP
	b2 = n
	b3 = b
	b4 = aP
	b5 = aP
	b6 = 0
	b7 = aP
	b8 = 890
	b9 = aP
	ca = aP
	goto bh
bw:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ + 1
bx:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	h = m.Env.PyObject_VectorcallMethod(m, iN, b+56, int32(-2147483647), cr)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dR {
		goto F
	}
	cs = dR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs != 0 {
		dT = cs
		goto by
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS
by:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	am = 0
	if h == am {
		q = am
		r = b
		s = am
		t = am
		u = cr
		v = am
		w = dP
		x = am
		y = am
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dV + 1
bz:
	dW = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bF = 0
	k = m.Env.PyObject_VectorcallMethod(m, iP, b+56, int32(-2147483646), bF)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto ai
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	if k == 0 {
		aZ = 0
		q = aZ
		r = b
		s = aZ
		t = aZ
		u = bF
		v = h
		w = 891
		x = aZ
		y = aZ
		goto a
	}
	dZ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[596])))
	ct = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[604])))
	iR = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, ct, iR)
	a = m.M
	if a0 == 0 {
		goto bA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d0 {
		aa = a0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = d0 + 1
	aa = a0
aj:
	iV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iW = m.G32
	if iV == iW {
		goto bB
	}
	a1 = aa
	d7 = -2147483647
	d8 = b + 60
	aC = 0
bC:
	iX = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	d9 = 0
	an = Fn10727(m, a1, d8, d7, d9)
	a = m.M
	if aC == d9 {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		goto ak
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ed
	if ed != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ak:
	if an != 0 {
		goto bD
	}
	dk = 0
	goto A
bA:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bE
	}
	iS = m.G20
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, d1, iT)
	a = m.M
	if iU == 0 {
		dk = bF
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	d2 = Fn10742(m, ct)
	a = m.M
	if d2 == 0 {
		dk = bF
		goto A
	}
	aa = d2
	goto aj
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d3 + 1
bF:
	d4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d4 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d4 + 1
bG:
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d5 {
		goto al
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d6
	if d6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	a1 = cu
	d7 = 2
	d8 = b + 56
	aC = cv
	goto bC
bD:
	iY = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[605])))
	iZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iZ)+76))
	if ef == 0 {
		goto bH
	}
	i0 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, l, ee, an)
	a = m.M
	eg = i0
bI:
	eh = 0
	if eh <= eg {
		goto bJ
	}
	cA = an
	cB = 892
	cC = eh
am:
	aE = 0
	al = cA
	aq = aE
	ar = aE
	as = cB
	at = aE
	au = aE
	av = cC
	aw = aE
	ax = aE
	goto c
bH:
	i1 = m.Env.PyObject_SetAttr(m, l, ee, an)
	a = m.M
	eg = i1
	goto bI
m:
	eQ = b + 60
	jk = m.G5
	jl = m.G14
	jm = m.G26
	eR = base.B2i32(k == jm)
	a6 = 0
	g = a6
	aF = a6
	aG = a6
	aH = bK
	f = a6
	i = a6
g:
	p = aF
	A = aG
	ah = aH
an:
	if a5 != 0 {
		goto bK
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jo = m.G11
	eS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jn != jo {
		goto bL
	}
	if eS <= ah {
		goto n
	}
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(jp+ah<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eT < 1073741824 {
		eV = eT
		cG = cE
		goto ao
	}
	cH = cE
ap:
	d = cH
	ai = ah + 1
bM:
	if A == 0 {
		goto H
	}
	fq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fq {
		goto H
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fr
	if fr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fs + 1
bN:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ft
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, jG, b+56, int32(-2147483647), ft)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto aq
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	if fv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	a7 = 0
	if c != 0 {
		goto bO
	}
	bS = a7
	bT = p
	bU = d
	bV = g
	bW = 896
	bX = i
	bY = f
	bZ = e
	goto l
ar:
	if 1073741823 < cD {
		bK = bH
		e = bI
		a5 = bJ
		goto m
	}
	eP = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		bK = bH
		e = bI
		a5 = bJ
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bK = bH
	e = bI
	a5 = bJ
	goto m
bP:
	ji = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	if eO != 0 {
		goto bQ
	}
	a4 = 0
	al = z
	aq = a4
	ar = a4
	as = eM
	at = a4
	au = a4
	av = eN
	aw = bG
	ax = a4
	goto c
bJ:
	ei = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ei {
		goto as
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ej
	if ej != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	ek = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[596])))
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[604])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cw, i3)
	a = m.M
	if a2 == 0 {
		goto bR
	}
	el = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < el {
		ab = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = el + 1
	ab = a2
at:
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i8 = m.G32
	if i7 == i8 {
		goto bS
	}
	a3 = ab
	es = -2147483647
	et = b + 60
	aD = 0
bT:
	i9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	eu = 0
	ao = Fn10727(m, a3, et, es, eu)
	a = m.M
	if aD == eu {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	ex = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
au:
	if ao == 0 {
		goto B
	}
	ja = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[606])))
	jb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jb)+76))
	if eA == 0 {
		goto bU
	}
	jc = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, l, ez, ao)
	a = m.M
	eB = jc
bV:
	eC = 0
	if eC <= eB {
		goto bW
	}
	cA = ao
	cB = 893
	cC = eC
	goto am
bR:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto bX
	}
	i4 = m.G20
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, em, i5)
	a = m.M
	if i6 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	en = Fn10742(m, cw)
	a = m.M
	if en == 0 {
		goto B
	}
	ab = en
	goto at
bS:
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eo {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eo + 1
bY:
	ep = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ep {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ep + 1
bZ:
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	a3 = cx
	es = 2
	et = b + 56
	aD = cy
	goto bT
bU:
	jd = m.Env.PyObject_SetAttr(m, l, ez, ao)
	a = m.M
	eB = jd
	goto bV
bW:
	eD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eF + 1
b0:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	z = m.Env.PyObject_VectorcallMethod(m, jf, b+56, int32(-2147483647), cz)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	if z == 0 {
		dl = cz
		dm = 895
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jg = m.G11
	if eI == jg {
		goto b1
	}
	jh = m.G13
	if eI != jh {
		goto b2
	}
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if eJ <= 1073741823 {
		goto b3
	}
	bK = 0
	e = z
	a5 = 0
	goto m
b2:
	eM = 895
	eN = 0
	bG = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bG != 0 {
		goto bP
	}
	cA = z
	cB = eM
	cC = eN
	goto am
b3:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	eL = 0
	cD = eK
	bH = eL
	bI = z
	bJ = eL
	goto ar
bQ:
	jj = *(*int32)(unsafe.Add(a, uint32(z)))
	cD = jj
	bH = -1
	bI = bG
	bJ = eO
	goto ar
ay:
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	g = hp
	aF = c
	aG = d
	aH = ai
	f = hq
	i = hs
	goto g
b4:
	gM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gM {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gM + 1
b5:
	gN = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aL = m.Env.PyObject_VectorcallMethod(m, kv, b+56, int32(-2147483646), int32(0))
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto az
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gP
	if gP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	if aL != 0 {
		goto b6
	}
	bk = a7
	bl = g
	bm = c
	bn = 903
	bo = i
	bp = f
	bq = d
	br = e
	goto e
n:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	jt = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[605])))
	ju = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if e1 == 0 {
		goto b7
	}
	jv = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, l, e0)
	a = m.M
	C = jv
b8:
	e2 = 907
	if C != 0 {
		goto b9
	}
	q = p
	r = b
	s = A
	t = k
	u = g
	v = h
	w = e2
	x = i
	y = f
	goto a
bK:
	eW = m.T0[a5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if eW != 0 {
		d = eW
		ai = ah
		goto bM
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto n
	}
	jq = m.G15
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn10758(m, eX, jr)
	a = m.M
	if js != 0 {
		goto ca
	}
	bS = 0
	bT = p
	bU = A
	bV = g
	bW = 895
	bX = i
	bY = f
	bZ = e
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eV + 1
	cH = cG
	goto ap
bL:
	if eS <= ah {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eU {
		cH = cF
		goto ap
	}
	eV = eU
	cG = cF
	goto ao
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
b7:
	jw = m.Env.PyObject_GetAttr(m, l, e0)
	a = m.M
	C = jw
	goto b8
b9:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = e3 + 1
cb:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	bL = m.Env.PyObject_VectorcallMethod(m, jy, b+56, int32(-2147483647), e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto J
	}
	cI = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		e7 = cI
		goto cc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto J
	}
	e7 = e6
cc:
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e8
	if e8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if bL == 0 {
		q = p
		r = b
		s = A
		t = k
		u = g
		v = h
		w = e2
		x = i
		y = f
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aB:
	jz = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[606])))
	jA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if fc == 0 {
		goto cd
	}
	jB = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, l, fb)
	a = m.M
	D = jB
ce:
	fd = 908
	if D != 0 {
		goto cf
	}
	q = p
	r = b
	s = A
	t = k
	u = g
	v = h
	w = fd
	x = i
	y = f
	goto a
cd:
	jC = m.Env.PyObject_GetAttr(m, l, fb)
	a = m.M
	D = jC
	goto ce
cf:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fe + 1
cg:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	bM = m.Env.PyObject_VectorcallMethod(m, jE, b+56, int32(-2147483647), ff)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fg {
		goto K
	}
	cJ = fg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		fi = cJ
		goto ch
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto K
	}
	fi = fh
ch:
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if bM == 0 {
		q = p
		r = b
		s = A
		t = k
		u = g
		v = h
		w = fd
		x = i
		y = f
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fk {
		goto aC
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fl
	if fl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aC:
	fm = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < fn {
		fp = fm
		goto ci
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = fn + 1
	fp = fo
ci:
	bs = p
	bt = fp
	ay = b
	bu = A
	bv = k
	bw = g
	bx = h
	by = i
	bz = f
	goto bi
bO:
	if p == 0 {
		goto L
	}
	fw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fw {
		goto L
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fy + 1
cj:
	fz = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	I = m.Env.PyObject_VectorcallMethod(m, jI, b+56, int32(-2147483646), int32(0))
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto aD
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if I == 0 {
		bk = a7
		bl = g
		bm = c
		bn = 897
		bo = i
		bp = f
		bq = d
		br = e
		goto e
	}
	jJ = m.G26
	if I == jJ {
		goto aE
	}
	jK = m.G14
	if I == jK {
		goto aE
	}
	jL = m.G5
	if I != jL {
		goto ck
	}
aE:
	jM = m.G26
	fE = base.B2i32(I == jM)
cl:
	fF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fF {
		goto aF
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fG
	if fG != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	if fE == 0 {
		goto cm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fH + 1
cn:
	fI = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, jO, b+56, int32(-2147483646), int32(0))
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	cK = 899
	if aI == 0 {
		bk = a7
		bl = g
		bm = c
		bn = cK
		bo = i
		bp = f
		bq = d
		br = e
		goto e
	}
	bN = 0
	J = Fn10994(m, aI, bN, bN)
	a = m.M
	if J == bN {
		hz = bN
		hA = aI
		hB = cK
		goto ae
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fL {
		goto aH
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fM
	if fM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aH:
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fN {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fN + 1
co:
	fO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	aJ = m.Env.PyObject_VectorcallMethod(m, jQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto M
	}
	cL = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cL
	if cL != 0 {
		fR = cL
		goto cp
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fQ {
		goto M
	}
	fR = fQ
cp:
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fS
	if fS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if aJ == 0 {
		c3 = g
		c4 = c
		c5 = cK
		c6 = i
		c7 = f
		c8 = d
		c9 = e
		goto C
	}
	cM = 0
	B = Fn10994(m, aJ, cM, cM)
	a = m.M
	if B != 0 {
		goto cq
	}
	al = aJ
	aq = g
	ar = c
	as = 899
	at = i
	au = f
	av = d
	aw = e
	ax = cM
	goto c
ck:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fC <= fD {
		fE = fD
		goto cl
	}
	al = I
	aq = g
	ar = c
	as = 897
	at = i
	au = f
	av = d
	aw = e
	ax = fC
	goto c
cm:
	if eR|(base.B2i32(k == jl)|base.B2i32(k == jk)) != 0 {
		gE = eR
		goto aI
	}
	gC = 0
	gD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gC <= gD {
		gE = gD
		goto aI
	}
	gJ = gC
	gK = 902
cr:
	O = 0
	P = c
	Q = gJ
	R = b
	S = d
	T = k
	U = g
	V = gK
	W = h
	X = i
	Y = f
	G = e
	goto b
cq:
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fT {
		goto aJ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fU
	if fU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aJ:
	if i == 0 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fV {
		goto N
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fW
	if fW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	fX = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[596])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[614])))
	jS = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cN, jS)
	a = m.M
	if a8 == 0 {
		goto cs
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fY {
		ac = a8
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fY + 1
	ac = a8
aK:
	jW = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[615])))
	jX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if f2 == 0 {
		goto ct
	}
	jY = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, ac, f1)
	a = m.M
	ad = jY
cu:
	if ad != 0 {
		goto cv
	}
	bc = g
	bd = c
	be = 900
	bf = B
	bg = f
	bh = d
	bi = e
	bj = ac
	goto D
cs:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto cw
	}
	jT = m.G20
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, fZ, jU)
	a = m.M
	if jV == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	f0 = Fn10742(m, cN)
	a = m.M
	if f0 == 0 {
		goto ag
	}
	ac = f0
	goto aK
ct:
	jZ = m.Env.PyObject_GetAttr(m, ac, f1)
	a = m.M
	ad = jZ
	goto cu
cv:
	f3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f3 {
		goto aL
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4
	if f4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	j0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j1 = m.G32
	if j0 == j1 {
		goto cx
	}
	aK = 0
	f9 = eQ
	a9 = ad
	ga = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	gb = 0
	E = Fn10727(m, a9, f9, ga, gb)
	a = m.M
	if aK == gb {
		goto O
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		goto O
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	ge = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aM:
	cQ = 0
	if E != 0 {
		goto cz
	}
	O = 0
	P = c
	Q = cQ
	R = b
	S = d
	T = k
	U = g
	V = 900
	W = h
	X = B
	Y = f
	G = e
	goto b
cx:
	cO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < f5 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = f5 + 1
cA:
	f6 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < f6 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = f6 + 1
cB:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aN
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	aK = cP
	f9 = b + 56
	a9 = cO
	ga = 2
	goto cy
cz:
	if f == 0 {
		goto P
	}
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	j2 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[605])))
	j3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if gj == 0 {
		goto cC
	}
	j4 = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, l, gi)
	a = m.M
	K = j4
cD:
	bO = 901
	if K != 0 {
		goto cE
	}
	O = 0
	P = c
	Q = cQ
	R = b
	S = d
	T = k
	U = g
	V = bO
	W = h
	X = B
	Y = E
	G = e
	goto b
cC:
	j5 = m.Env.PyObject_GetAttr(m, l, gi)
	a = m.M
	K = j5
	goto cD
cE:
	gk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+52))
	gm = *(*int32)(unsafe.Add(a, uint32(gk)+56))
	if gm == 0 {
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if gn == 0 {
		goto aO
	}
	j6 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, K, E)
	a = m.M
	o = j6
aP:
	if o != 0 {
		goto cF
	}
	O = K
	P = c
	Q = cQ
	R = b
	S = d
	T = k
	U = g
	V = bO
	W = h
	X = B
	Y = E
	G = e
	goto b
aO:
	if gl == 0 {
		goto cG
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	if j7 != 0 {
		j8 = Fn11048(m, K, E)
		a = m.M
		o = j8
		goto aP
	}
cG:
	j9 = Fn11049(m, K, E)
	a = m.M
	o = j9
	goto aP
cF:
	gp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gp {
		goto aQ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gq
	if gq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	gr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gr + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	L = m.Env.PyObject_VectorcallMethod(m, kb, b+56, int32(-2147483646), int32(0))
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gs {
		goto aR
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gt
	if gt != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	if L == 0 {
		O = 0
		P = c
		Q = o
		R = b
		S = d
		T = k
		U = g
		V = bO
		W = h
		X = B
		Y = E
		G = e
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kd = m.G11
	if kc != kd {
		goto cI
	}
	gu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gu <= bP {
		goto aS
	}
	if bP <= gu>>1 {
		goto aS
	}
	gv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gv {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gv + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bP + 1
	ke = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(ke+bP<<2))) = L
o:
	gy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	gA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gA {
		aF = c
		aG = d
		aH = ai
		f = E
		i = B
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gB
	if gB != 0 {
		aF = c
		aG = d
		aH = ai
		f = E
		i = B
		goto g
	}
	hp = g
	hq = E
	hr = L
	hs = B
	goto ay
cK:
	gw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gw {
		goto o
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gx
	if gx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto o
aU:
	O = L
	P = c
	Q = o
	R = b
	S = d
	T = k
	U = g
	V = bO
	W = h
	X = B
	Y = E
	G = e
	goto b
cI:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bQ = m.Env.PyObject_VectorcallMethod(m, kh, b+56, int32(-2147483646), int32(0))
	a = m.M
	if bQ != 0 {
		goto cK
	}
	goto aU
aS:
	kf = m.Env.PyList_Append(m, o, L)
	a = m.M
	if kf < 0 {
		goto aU
	}
	goto o
p:
	goto b4
aV:
	if gL == 0 {
		p = c
		A = d
		ah = ai
		goto an
	}
	goto p
aI:
	if gE == 0 {
		p = c
		A = d
		ah = ai
		goto an
	}
	ki = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[618])))
	kj = m.G5
	if ba != kj {
		goto cL
	}
	kk = m.G5
	if c == kk {
		goto p
	}
Q:
	gF = 902
	ae = m.Env.PyObject_RichCompare(m, c, ba, int32(2))
	a = m.M
	if ae == 0 {
		bk = a7
		bl = g
		bm = c
		bn = gF
		bo = i
		bp = f
		bq = d
		br = e
		goto e
	}
	kp = m.G26
	if ae == kp {
		goto aW
	}
	kq = m.G14
	if ae == kq {
		goto aW
	}
	kr = m.G5
	if ae != kr {
		goto cM
	}
aW:
	ks = m.G26
	cS = base.B2i32(ae == ks)
cN:
	gG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	gI = 0
	if gI <= cS {
		gL = cS
		goto aV
	}
	gJ = gI
	gK = gF
	goto cr
cL:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kl = m.G25
	if cR == kl {
		goto Q
	}
	km = m.G27
	if cR != km {
		goto cO
	}
	if c == ba {
		goto p
	}
	goto Q
cO:
	kn = m.G33
	if cR != kn {
		goto Q
	}
	if c == ba {
		goto p
	}
	ko = m.Env.PyUnicode_Equal(m, c, ba)
	a = m.M
	gL = base.B2i32(ko != 0)
	goto aV
cM:
	kt = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	cS = kt
	goto cN
b6:
	cT = 0
	N = Fn10994(m, aL, cT, cT)
	a = m.M
	if N == 0 {
		al = aL
		aq = g
		ar = c
		as = 903
		at = i
		au = f
		av = d
		aw = e
		ax = cT
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gQ {
		goto aY
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gR
	if gR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	gS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gS {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gS + 1
cP:
	gT = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	aM = m.Env.PyObject_VectorcallMethod(m, kx, b+56, int32(-2147483646), int32(0))
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gU {
		goto R
	}
	cU = gU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cU
	if cU != 0 {
		gW = cU
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gV {
		goto R
	}
	gW = gV
cQ:
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gX
	if gX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	gY = 903
	if aM == 0 {
		c3 = g
		c4 = c
		c5 = gY
		c6 = i
		c7 = f
		c8 = d
		c9 = e
		goto C
	}
	bR = 0
	F = Fn10994(m, aM, bR, bR)
	a = m.M
	if F == bR {
		hz = aM
		hA = bR
		hB = gY
		goto ae
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gZ {
		goto aZ
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g0
	if g0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aZ:
	Fn10692(m, i)
	a = m.M
	cV = 904
	cW = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[614])))
	aj = Fn10729(m, kz)
	a = m.M
	if aj == cW {
		c0 = cW
		c1 = cV
		c2 = F
		goto E
	}
	kA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[619])))
	kB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if g2 == 0 {
		goto cR
	}
	kC = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, aj, g1)
	a = m.M
	af = kC
cS:
	if af != 0 {
		goto cT
	}
	O = cW
	P = c
	Q = aj
	R = b
	S = d
	T = k
	U = g
	V = cV
	W = h
	X = F
	Y = f
	G = e
	goto b
cR:
	kD = m.Env.PyObject_GetAttr(m, aj, g1)
	a = m.M
	af = kD
	goto cS
cT:
	g3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g3 {
		goto a0
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g4
	if g4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a0:
	kE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kF = m.G32
	if kE == kF {
		goto cU
	}
	g9 = -2147483647
	ha = eQ
	cZ = 0
	bb = af
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	ak = Fn10727(m, bb, ha, g9, 0)
	a = m.M
	Fn10692(m, cZ)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hb {
		goto a1
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hc
	if hc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a1:
	if ak != 0 {
		goto cW
	}
	c0 = 0
	c1 = cV
	c2 = F
	goto E
cU:
	cX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < g5 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = g5 + 1
cX:
	g6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < g6 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = g6 + 1
cY:
	g7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g7 {
		goto a2
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g8
	if g8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a2:
	g9 = 2
	ha = b + 56
	cZ = cY
	bb = cX
	goto cV
cW:
	Fn10692(m, g)
	a = m.M
	kG = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[606])))
	kH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if he == 0 {
		goto cZ
	}
	kI = m.T0[he].(func(*base.Module, int32, int32) int32)(m, l, hd)
	a = m.M
	ap = kI
c0:
	if ap != 0 {
		goto c1
	}
	aQ = ak
	aR = c
	aS = 905
	aT = F
	aU = f
	aV = d
	aW = e
	goto f
cZ:
	kJ = m.Env.PyObject_GetAttr(m, l, hd)
	a = m.M
	ap = kJ
	goto c0
c1:
	aN = Fn11050(m, ap, ak)
	a = m.M
	if aN == 0 {
		bc = ak
		bd = c
		be = 905
		bf = F
		bg = f
		bh = d
		bi = e
		bj = ap
		goto D
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hf {
		goto a3
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hg
	if hg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hh + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aO = m.Env.PyObject_VectorcallMethod(m, kL, b+56, int32(-2147483646), int32(0))
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hi {
		goto a4
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hj
	if hj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	if aO != 0 {
		goto c3
	}
	hk = 0
c4:
	al = aN
	aq = ak
	ar = c
	as = 905
	at = F
	au = f
	av = d
	aw = e
	ax = hk
	goto c
c5:
	hl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hl {
		goto a5
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hm
	if hm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a5:
	hn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hn {
		g = ak
		aF = c
		aG = d
		aH = ai
		i = F
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ho
	if ho != 0 {
		g = ak
		aF = c
		aG = d
		aH = ai
		i = F
		goto g
	}
	hp = ak
	hq = f
	hr = aO
	hs = F
	goto ay
c3:
	kM = Fn11051(m, aN, aO)
	a = m.M
	if kM != -1 {
		goto c5
	}
	hk = aO
	goto c4
}
