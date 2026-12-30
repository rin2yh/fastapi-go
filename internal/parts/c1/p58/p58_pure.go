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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be + 72909
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be + 106664
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, be+106044, b+144)
	a = m.M
c:
	g7 = m.G1
	Fn619(m, g7+72832, 152, g7+2155)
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
	Fn619(m, hx+72832, ag, hx+2155)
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
	hT = Fn705(m, l3, l1+l2<<2, b+216, b+200, l2, bT, hS+72909)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bc + 72909
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc + 106664
	hU = m.G16
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, bc+106044, b+176)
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
	kD = m.Env.PyErr_Format(m, kC, kA+55209, b+128)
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
	a8 = ig + 29040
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
	ib = m.Env.PyErr_Format(m, ia, h8+106128, b+96)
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
	dl = 29040
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk + dl
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, dk+55209, b+112)
	a = m.M
	ba = b2
	goto d
bq:
	dl = 106664
	goto br
bj:
	ii = m.G1
	b8 = 0
	E = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		a6 = 0
		a7 = b8
		a8 = ii + 106664
		a9 = 1
		goto f
	}
	ij = m.G1
	aK = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aK == 0 {
		a6 = E
		a7 = b8
		a8 = ij + 29040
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
		a8 = ik + 29040
		a9 = 3
		goto f
	}
	il = m.G1
	aL = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aL == 0 {
		a6 = E
		a7 = ar
		a8 = il + 29040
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
	cS = iD + 29040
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
	iy = m.Env.PyErr_Format(m, ix, iv+106128, b+48)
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
	dQ = 29040
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP + dQ
	iz = m.G34
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, dP+55209, b+64)
	a = m.M
	a5 = cc
	goto e
by:
	dQ = 106664
	goto bz
bt:
	iE = m.G1
	au = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if au == 0 {
		cS = iE + 106664
		cT = 1
		bF = 0
		goto I
	}
	dZ = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dZ
	iF = m.G1
	if dZ == 0 {
		cS = iF + 29040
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
	iS = m.Env.Py_EnterRecursiveCall(m, iR+14034)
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
	m.Env.PyErr_SetString(m, iW, iU+52899)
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
	e2 = 29040
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e1 + e2
	jk = m.G34
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, e1+55209, b+32)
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
	je = m.Env.PyErr_Format(m, jd, jb+106128, b)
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
	eQ = 29040
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eP + eQ
	jf = m.G34
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, eP+55209, b+16)
	a = m.M
	K = ck
	L = F
	goto a
cb:
	eQ = 106664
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
	e2 = 106664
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
	Fn619(m, cs+72832, 181, cs+2155)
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
	Fn619(m, cx+72832, 181, cx+2155)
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
	ky = m.Env.PyErr_Format(m, kx, kv+55209, b+80)
	a = m.M
	cV = cU
	cW = 0
	cX = bF
	goto H
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, hX, b, hY, b0, b1, cU, b2, hZ, h0, ad, bo, h1, h2, h3, bp int32
	var cV, f, cW, h4, h5, h6, h7, bq, h8, h9, ia, cX, cY, cZ, c0, c1 int32
	var br, j, ib, c2, ic, id, ie, ig, aB, b3, c3, c4, ih, c5, ii, ij int32
	var ik, il, im, c6, in, c7, io, aC, c8, ip, c9, bs, da, db, iq, ir int32
	var T, is, dc, it, dd, iu, iv, J, b4, de, df, iw, an, dg, ix, iy int32
	var dh, U, di, dj, dk, iz, iA, dl, iB, iC, iD, iE, dm, iF, iG, b5 int32
	var b6, dn, do, dp, dq, dr, b7, ds, aD, aE, dt, du, dv, dw, bt, dx int32
	var dy, dz, dA, iH, b8, iI, aF, dB, dC, iJ, iK, iL, dD, N, iM, iN int32
	var b9, ca, dE, dF, dG, dH, dI, ao, aG, dJ, dK, e, dL, dM, dN, dO int32
	var dP, dQ, dR, iO, iP, iQ, iR, iS, iT, iU, dS, dT, dU, bu, c, d int32
	var iV, iW, iX, dV, iY, dW, dX, dY, k, dZ, iZ, d0, i0, i1, i2, i3 int32
	var aH, cb, d1, d2, i4, d3, i5, i6, i7, i8, i9, d4, ja, d5, jb, aI int32
	var d6, jc, d7, bv, d8, d9, ea, ae, eb, jd, cc, je, aJ, ec, ed, jf int32
	var jg, jh, ee, af, ef, eg, eh, ei, ej, ek, el, ji, cd, jj, aK, em int32
	var en, jk, jl, jm, eo, ep, l, eq, jn, er, jo, jp, jq, jr, aL, ce int32
	var es, et, js, eu, jt, ju, jv, jw, jx, ev, jy, ew, jz, aM, ex, jA int32
	var ey, aN, ez, eA, jB, eB, jC, cf, jD, aO, eC, eD, jE, jF, jG, eE int32
	var jH, cg, jI, aP, eF, eG, jJ, jK, jL, eH, jM, eI, eJ, jN, eK, jO int32
	var eL, jP, jQ, s, eM, jR, ch, jS, aQ, eN, eO, jT, jU, jV, eP, O int32
	var jW, eQ, jX, eR, jY, jZ, P, eS, eT, j0, j1, ci, cj, eU, eV, eW int32
	var eX, eY, aR, ap, eZ, j2, j3, K, e0, e1, e2, e3, j4, j5, e4, bw int32
	var e5, j6, e6, j7, j8, j9, ck, bx, e7, e8, e9, fa, fb, fc, by, fd int32
	var fe, ff, fg, fh, ka, kb, kc, kd, ke, kf, kg, cl, bz, fi, cm, fj int32
	var fk, Q, kh, ki, cn, co, fl, fm, fn, fo, aS, fp, aq, fq, g, fr int32
	var fs, ft, fu, fv, kj, kk, fw, fx, bA, fy, kl, fz, cp, fA, fB, aT int32
	var km, kn, ko, kp, cq, fC, fD, fE, kq, kr, ks, bB, fF, cr, fG, cs int32
	var fH, fI, aU, aV, fJ, fK, A, fL, fM, kt, ct, V, aW, fN, ku, kv int32
	var fO, fP, fQ, fR, fS, ag, ah, fT, fU, fV, fW, fX, fY, fZ, f0, kw int32
	var f1, f2, kx, ky, kz, R, kA, kB, cu, cv, f3, f4, f5, f6, aX, f7 int32
	var ar, f8, h, f9, ga, gb, gc, gd, kC, kD, ge, gf, bC, gg, kE, gh int32
	var cw, gi, gj, aY, kF, kG, kH, kI, cx, gk, gl, gm, kJ, kK, kL, bD int32
	var gn, cy, gp, cz, gq, gr, aZ, a0, gs, gt, B, gu, gv, kM, cA, W int32
	var a1, gw, kN, kO, gx, gy, gz, gA, gB, ai, aj, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, kP, gK, gL, kQ, kR, kS, S, kT, kU, cB, cC, gM, gN int32
	var gO, gP, a2, gQ, as, gR, i, gS, gT, gU, gV, gW, kV, kW, gX, gY int32
	var bE, gZ, kX, g0, cD, g1, g2, a3, kY, kZ, k0, k1, cE, g3, g4, g5 int32
	var k2, k3, k4, bF, g6, cF, g7, cG, g8, g9, a4, a5, ha, hb, C, hc int32
	var hd, k5, cH, X, a6, he, k6, k7, hf, hg, hh, hi, hj, ak, al, hk int32
	var hl, hm, hn, cI, cJ, D, n, k8, k9, ho, bG, hp, la, lb, lc, ld int32
	var hq, bH, hr, hs, ht, hu, hv, hw, le, hx, hy, lf, lg, lh, cK, cL int32
	var cM, cN, cO, hz, bI, bJ, bK, bL, bM, bN, bO, a7, at, a8, a9, ba int32
	var bb, bc, bd, hA, hB, be, bf, bg, bh, bi, bP, bj, hC, hD, cP, cQ int32
	var cR, hE, hF, hG, hH, hI, L, hJ, au, av, aw, ax, ay, az, t, u int32
	var v, w, x, y, hK, hL, E, F, G, H, I, bQ, bR, bS, bT, bU int32
	var bV, hM, hN, o, p, q, r, z, hO, cS, Y, Z, aa, ab, ac, hP int32
	var hQ, bW, bX, bY, am, hR, hS, bk, aA, bl, hT, hU, bZ, hV, hW, bm int32
	var bn int32
	var li int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = h3, ia, iE, iS, ke, kp, ks, kz, kI, kL, kS, k1, k4, lh
	cT = 0
	hX = m.G0
	b = hX - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cT
	hY = m.G1
	li = *(*int64)(unsafe.Add(a, uint32(hY)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = li
	if l3 == cT {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto f
	}
	if b0 == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq + 10707
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq + 106664
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, bq+106044, b+192)
	a = m.M
f:
	c0 = m.G1
	Fn780(m, c0+10680, 1286, c0+2244)
	a = m.M
	bm = 0
	bn = b
j:
	m.G0 = bn + 256
	return bm
R:
	if bl == 0 {
		goto v
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hT {
		goto v
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hU
	if hU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+244))
	if bZ == 0 {
		bm = bk
		bn = aA
		goto j
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hV {
		bm = bk
		bn = aA
		goto j
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hW
	if hW != 0 {
		bm = bk
		bn = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bm = bk
	bn = aA
	goto j
k:
	if am == 0 {
		goto w
	}
	hR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hR {
		goto w
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hS
	if hS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	bk = bX
	aA = bY
	bl = bW
	goto R
g:
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		bW = Y
		bX = Z
		bY = aa
		am = ac
		goto k
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hQ
	if hQ != 0 {
		bW = Y
		bX = Z
		bY = aa
		am = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bW = Y
	bX = Z
	bY = aa
	am = ac
	goto k
a:
	hO = m.G1
	Fn780(m, hO+10680, z, hO+2244)
	a = m.M
	cS = 0
	if q == cS {
		bW = o
		bX = cS
		bY = p
		am = r
		goto k
	}
	Y = o
	Z = cS
	aa = p
	ab = q
	ac = r
	goto g
S:
	hM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hM {
		o = bQ
		p = bR
		q = bS
		r = bT
		z = bV
		goto a
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hN
	if hN != 0 {
		o = bQ
		p = bR
		q = bS
		r = bT
		z = bV
		goto a
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	o = bQ
	p = bR
	q = bS
	r = bT
	z = bV
	goto a
c:
	if H == 0 {
		o = E
		p = b
		q = F
		r = G
		z = I
		goto a
	}
	bQ = E
	bR = b
	bS = F
	bT = G
	bU = H
	bV = I
	goto S
b:
	hK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hK {
		E = t
		F = v
		G = w
		H = x
		I = y
		goto c
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hL
	if hL != 0 {
		E = t
		F = v
		G = w
		H = x
		I = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	E = t
	F = v
	G = w
	H = x
	I = y
	goto c
h:
	if av == 0 {
		E = au
		F = aw
		G = ax
		H = ay
		I = az
		goto c
	}
	t = au
	u = av
	v = aw
	w = ax
	x = ay
	y = az
	goto b
d:
	hJ = m.G1
	Fn780(m, hJ+10680, L, hJ+2244)
	a = m.M
	bk = 0
	aA = b
	bl = f
	goto R
T:
	if c1 == 0 {
		goto U
	}
	br = 0
	j = Fn948(m, f, br, br)
	a = m.M
	if j != 0 {
		goto bd
	}
	L = 1292
	goto d
be:
	cZ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cZ {
		c1 = cZ
		goto T
	}
	L = 1292
	goto d
bf:
	if ad == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
x:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cW + 1
bg:
	h4 = m.G26
	if f == h4 {
		goto V
	}
	h5 = m.G14
	if f == h5 {
		goto V
	}
	h6 = m.G5
	if f != h6 {
		goto be
	}
V:
	h7 = m.G26
	c1 = base.B2i32(f == h7)
	goto T
P:
	if l2 != 1 {
		goto bc
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp
	f = bp
	goto x
Q:
	b2 = 0
	hZ = m.G1
	h0 = Fn927(m, l3, l1+l2<<2, b+248, b2, b+244, l2, b0, hZ+10707, b2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if h0 < b2 {
		goto bf
	}
	if l2 != 0 {
		f = ad
		goto x
	}
	if ad != 0 {
		f = ad
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+240))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo + 10707
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bo + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bo + 106664
	h1 = m.G16
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, bo+106044, b+224)
	a = m.M
	goto f
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	goto Q
W:
	hI = m.G1
	Fn780(m, hI+10680, hG, hI+2244)
	a = m.M
	Y = hF
	Z = 0
	aa = b
	ab = e
	ac = hH
	goto g
y:
	hE = m.G1
	Fn780(m, hE+10680, cQ, hE+2244)
	a = m.M
	Y = cP
	Z = 0
	aa = b
	ab = e
	ac = cR
	goto g
X:
	hC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hC {
		au = be
		av = bf
		aw = bg
		ax = bh
		ay = bi
		az = bj
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hD
	if hD != 0 {
		au = be
		av = bf
		aw = bg
		ax = bh
		ay = bi
		az = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	if bf != 0 {
		t = be
		u = bf
		v = bg
		w = bh
		x = bi
		y = bj
		goto b
	}
	E = be
	F = bg
	G = bh
	H = bi
	I = bj
	goto c
l:
	hA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hA {
		goto Y
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hB
	if hB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	if bc == 0 {
		au = a7
		av = a8
		aw = a9
		ax = ba
		ay = bb
		az = bd
		goto h
	}
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bP = bc
	bj = bd
	goto X
m:
	a7 = bI
	at = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = 0
	bc = bN
	bd = bO
	goto l
z:
	hz = 0
	bI = cK
	bJ = cL
	bK = hz
	bL = cM
	bM = cN
	bN = hz
	bO = cO
	goto m
U:
	dA = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[22])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[23])))
	iI = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iH, b8, iI)
	a = m.M
	if aF == 0 {
		goto bj
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dB {
		N = aF
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB + 1
	N = aF
Z:
	iM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iN = m.G32
	if iM == iN {
		goto bk
	}
	dI = b + 252
	ao = 0
	aG = N
	dJ = -2147483648
bl:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ao
	e = Fn772(m, aG, dI, dJ)
	a = m.M
	if ao == dK {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		goto aa
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	if e != 0 {
		goto bm
	}
	L = 1295
	goto d
bd:
	ib = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[24])))
	if j == c2 {
		bs = br
		goto B
	}
	ic = m.G5
	if j == ic {
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ie = m.G33
	if id != ie {
		goto bn
	}
	ig = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ig != 1 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b3 = aB & 32
	c3 = int32(uint32(aB)>>2) & 7
	if c3 == 1 {
		goto bo
	}
	if c3 != 2 {
		goto bp
	}
	if b3 == 0 {
		goto bq
	}
	if aB&64 != 0 {
		goto br
	}
	c4 = 28
bs:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(j+c4))))
	aC = ih
n:
	if aC == 40 {
		bs = br
		goto B
	}
ab:
	bs = 1
B:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if bs == 0 {
		goto U
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[25])))
	T = Fn769(m, ir)
	a = m.M
	if T != 0 {
		goto bt
	}
	L = 1293
	goto d
bn:
	c8 = 0
	ip = m.Env.PyObject_RichCompare(m, j, c2, int32(3))
	a = m.M
	c9 = Fn963(m, ip)
	a = m.M
	if c8 <= c9 {
		bs = c9
		goto B
	}
	cK = f
	cL = j
	cM = c8
	cN = 0
	cO = 1292
	goto z
bp:
	if b3 == 0 {
		goto bu
	}
	if aB&64 != 0 {
		goto bv
	}
	c6 = 28
bw:
	c7 = j + c6
bx:
	io = *(*int32)(unsafe.Add(a, uint32(c7)))
	aC = io
	goto n
bq:
	il = *(*int32)(unsafe.Add(a, uint32(j)+28))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	aC = im
	goto n
bo:
	if b3 == 0 {
		goto by
	}
	if aB&64 != 0 {
		goto bz
	}
	c5 = 28
bA:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(j+c5))))
	aC = ii
	goto n
br:
	c4 = 20
	goto bs
by:
	ij = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	aC = ik
	goto n
bz:
	c5 = 20
	goto bA
bu:
	in = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c7 = in
	goto bx
bv:
	c6 = 20
	goto bw
bt:
	is = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[26])))
	it = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dd == 0 {
		goto bB
	}
	iu = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, T, dc)
	a = m.M
	J = iu
bC:
	if J != 0 {
		goto bD
	}
	b4 = 0
	t = f
	u = T
	v = b4
	w = b4
	x = b4
	y = 1293
	goto b
bB:
	iv = m.Env.PyObject_GetAttr(m, T, dc)
	a = m.M
	J = iv
	goto bC
bD:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	iw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[27])))
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dg + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = an
	dh = 0
	U = m.Env.PyObject_VectorcallMethod(m, iy, b+248, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	if U == 0 {
		bQ = f
		bR = b
		bS = 0
		bT = dh
		bU = J
		bV = 1294
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iz = m.G33
	if dk == iz {
		goto bF
	}
	iA = m.G5
	if U != iA {
		dl = m.G1
		iB = *(*int32)(unsafe.Add(a, uint32(dk)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = dl + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = iB
		iC = m.G16
		iD = *(*int32)(unsafe.Add(a, uint32(iC)))
		iE = m.Env.PyErr_Format(m, iD, dl+28805, b+176)
		a = m.M
		dm = 0
		au = f
		av = U
		aw = dm
		ax = dm
		ay = J
		az = 1294
		goto h
	}
bF:
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = m.G32
	if iF == iG {
		goto bG
	}
	dr = b + 252
	b7 = 0
	ds = -2147483647
	aD = J
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = U
	aE = Fn772(m, aD, dr, ds)
	a = m.M
	Fn746(m, b7)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	bt = 1293
	if aE == 0 {
		L = bt
		goto d
	}
	dx = 0
	Fn815(m, aE, dx, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		L = bt
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		L = bt
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	L = bt
	goto d
bG:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bI:
	do = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < do {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = do + 1
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	dr = b + 248
	b7 = b6
	ds = 2
	aD = b5
	goto bH
bj:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ai
	}
	iJ = m.G20
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, dC, iK)
	a = m.M
	if iL != 0 {
		goto bK
	}
	L = 1295
	goto d
ai:
	dD = Fn783(m, b8)
	a = m.M
	if dD != 0 {
		N = dD
		goto Z
	}
	L = 1295
	goto d
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bk:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dE {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dE + 1
bL:
	dF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dF + 1
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dI = b + 248
	ao = ca
	aG = b9
	dJ = 1
	goto bl
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	if dQ == 0 {
		goto bN
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if dR != 0 {
		goto bO
	}
bN:
	iO = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = iO
	iP = m.G1
	iQ = m.G16
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, iP+71107, b)
	a = m.M
bP:
	hF = f
	hG = 1296
	hH = 0
	goto W
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	bu = b + 252
	c = dS
	d = 0
i:
	iV = m.G5
	iW = m.G14
	iX = m.G26
	dV = base.B2i32(c == iX) | (base.B2i32(c == iW) | base.B2i32(c == iV))
	if dV != 1 {
		goto bR
	}
	iY = m.G26
	dX = base.B2i32(c == iY)
bS:
	if dX == 0 {
		goto al
	}
	dY = 0
	k = Fn948(m, c, dY, dY)
	a = m.M
	if k != 0 {
		goto bT
	}
	cm = 1297
am:
	fj = m.G1
	Fn780(m, fj+10680, cm, fj+2244)
	a = m.M
	Y = c
	Z = 0
	aa = b
	ab = e
	ac = d
	goto g
bO:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[29])))
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, iU)
	a = m.M
	if dS != 0 {
		goto bQ
	}
	goto bP
an:
	cK = c
	cL = ae
	cM = e
	cN = d
	cO = 1298
	goto z
ao:
	hu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	hw = 1299
	le = Fn1035(m)
	a = m.M
	if le != 0 {
		E = c
		F = e
		G = d
		H = X
		I = hw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	hx = m.G1
	if X != 0 {
		goto bU
	}
	hy = 29040
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx + hy
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, hx+55209, b+64)
	a = m.M
	E = c
	F = e
	G = d
	H = X
	I = hw
	goto c
bW:
	cP = D
	cQ = 1304
	cR = n
	goto y
bR:
	dW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dW {
		dX = dW
		goto bS
	}
	cP = c
	cQ = 1297
	cR = d
	goto y
e:
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k9 = m.G11
	if k8 != k9 {
		goto bX
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ho <= bG {
		goto aq
	}
	if bG <= ho>>1 {
		goto aq
	}
	hp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hp + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bG + 1
	la = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bG<<2))) = n
	c = D
	d = n
	goto i
C:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = cI
	n = cJ
	goto e
D:
	kT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kU = m.G32
	if kT == kU {
		goto bZ
	}
	a2 = S
	gQ = -2147483647
	as = 0
	gR = bu
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = as
	i = Fn772(m, a2, gR, gQ)
	a = m.M
	if as == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
E:
	gU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gU {
		goto ar
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gV
	if gV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ar:
	if i != 0 {
		goto b1
	}
	o = c
	p = b
	q = e
	r = d
	z = 1299
	goto a
F:
	kA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kB = m.G32
	if kA == kB {
		goto b2
	}
	aX = R
	f7 = -2147483647
	ar = 0
	f8 = bu
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
	h = Fn772(m, aX, f8, f7)
	a = m.M
	if ar == 0 {
		goto G
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto G
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	gb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gb {
		goto as
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gc
	if gc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
as:
	if h != 0 {
		goto b4
	}
	o = c
	p = b
	q = e
	r = d
	z = 1301
	goto a
H:
	kh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ki = m.G32
	if kh == ki {
		goto b5
	}
	aS = Q
	fp = -2147483647
	aq = 0
	fq = bu
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
	g = Fn772(m, aS, fq, fp)
	a = m.M
	if aq == 0 {
		goto I
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fr {
		goto I
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fs
	if fs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	ft = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	if g != 0 {
		goto b7
	}
	o = c
	p = b
	q = e
	r = d
	z = 1303
	goto a
J:
	t = c
	u = s
	v = e
	w = d
	x = 0
	y = 1306
	goto b
au:
	bI = c
	bJ = K
	bK = s
	bL = e
	bM = d
	bN = fk
	bO = 1306
	goto m
al:
	if dV == 0 {
		goto b8
	}
	jM = m.G26
	eJ = base.B2i32(c == jM)
b9:
	if eJ != 0 {
		goto ca
	}
	jN = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[30])))
	jO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eL == 0 {
		goto cb
	}
	jP = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, e, eK)
	a = m.M
	s = jP
cc:
	if s != 0 {
		goto cd
	}
	cP = c
	cQ = 1306
	cR = d
	goto y
bT:
	dZ = 0
	iZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[31])))
	if k == d0 {
		bv = dZ
		goto K
	}
	i0 = m.G5
	if k == i0 {
		goto av
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i2 = m.G33
	if i1 != i2 {
		goto ce
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i3 != 1 {
		goto av
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cb = aH & 32
	d1 = int32(uint32(aH)>>2) & 7
	if d1 == 1 {
		goto cf
	}
	if d1 != 2 {
		goto cg
	}
	if cb == 0 {
		goto ch
	}
	if aH&64 != 0 {
		goto ci
	}
	d2 = 28
cj:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(k+d2))))
	aI = i4
o:
	if aI == 41 {
		bv = dZ
		goto K
	}
av:
	bv = 1
K:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	if bv == 0 {
		goto al
	}
	ea = 0
	ae = Fn948(m, c, ea, ea)
	a = m.M
	if ae != 0 {
		goto ck
	}
	o = c
	p = b
	q = e
	r = d
	z = 1298
	goto a
ce:
	d6 = 0
	jc = m.Env.PyObject_RichCompare(m, k, d0, int32(3))
	a = m.M
	d7 = Fn963(m, jc)
	a = m.M
	if d6 <= d7 {
		bv = d7
		goto K
	}
	bI = c
	bJ = k
	bK = 0
	bL = e
	bM = d
	bN = d6
	bO = 1297
	goto m
cg:
	if cb == 0 {
		goto cl
	}
	if aH&64 != 0 {
		goto cm
	}
	d4 = 28
cn:
	d5 = k + d4
co:
	jb = *(*int32)(unsafe.Add(a, uint32(d5)))
	aI = jb
	goto o
ch:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(i8))))
	aI = i9
	goto o
cf:
	if cb == 0 {
		goto cp
	}
	if aH&64 != 0 {
		goto cq
	}
	d3 = 28
cr:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+d3))))
	aI = i5
	goto o
ci:
	d2 = 20
	goto cj
cp:
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	aI = i7
	goto o
cq:
	d3 = 20
	goto cr
cl:
	ja = *(*int32)(unsafe.Add(a, uint32(k)+28))
	d5 = ja
	goto co
cm:
	d4 = 20
	goto cn
ck:
	eb = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[32])))
	je = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cc, je)
	a = m.M
	if aJ == 0 {
		goto cs
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		af = aJ
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec + 1
	af = aJ
ax:
	ef = 0
	eg = m.Env.PySequence_Contains(m, af, ae)
	a = m.M
	if ef <= eg {
		goto ct
	}
	bI = c
	bJ = ae
	bK = af
	bL = e
	bM = d
	bN = ef
	bO = 1298
	goto m
cs:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto cu
	}
	jf = m.G20
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, ed, jg)
	a = m.M
	if jh == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	ee = Fn783(m, cc)
	a = m.M
	if ee == 0 {
		goto an
	}
	af = ee
	goto ax
ct:
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	if eg != 1 {
		goto cv
	}
	el = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[22])))
	cd = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[33])))
	jj = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cd, jj)
	a = m.M
	if aK == 0 {
		goto cw
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		S = aK
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = em + 1
	S = aK
	goto D
cv:
	ep = 0
	l = Fn948(m, c, ep, ep)
	a = m.M
	if l != 0 {
		goto cx
	}
	o = c
	p = b
	q = e
	r = d
	z = 1300
	goto a
cw:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto aA
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, en, jl)
	a = m.M
	if jm != 0 {
		goto cy
	}
	o = c
	p = b
	q = e
	r = d
	z = 1299
	goto a
aA:
	eo = Fn783(m, cd)
	a = m.M
	if eo != 0 {
		S = eo
		goto D
	}
	o = c
	p = b
	q = e
	r = d
	z = 1299
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cx:
	eq = 1
	jn = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[24])))
	if l == er {
		aN = eq
		goto p
	}
	jo = m.G5
	if l != jo {
		goto cz
	}
	aN = 0
p:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto aB
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eA
	if eA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	jB = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[22])))
	if aN == 0 {
		goto cA
	}
	jC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[34])))
	jD = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cf, jD)
	a = m.M
	if aO == 0 {
		goto cB
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		R = aO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC + 1
	R = aO
	goto F
cz:
	jp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jq = m.G33
	if jp != jq {
		goto cC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jr != 1 {
		goto cD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = aL & 32
	es = int32(uint32(aL)>>2) & 7
	if es == 1 {
		goto cE
	}
	if es != 2 {
		goto cF
	}
	if ce == 0 {
		goto cG
	}
	if aL&64 != 0 {
		goto cH
	}
	et = 28
cI:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(l+et))))
	aM = js
q:
	if aM == 40 {
		aN = eq
		goto p
	}
cD:
	aN = 0
	goto p
cC:
	ex = 0
	jA = m.Env.PyObject_RichCompare(m, l, er, int32(2))
	a = m.M
	ey = Fn963(m, jA)
	a = m.M
	if ey < ex {
		au = c
		av = l
		aw = e
		ax = d
		ay = ex
		az = 1300
		goto h
	}
	aN = ey
	goto p
cF:
	if ce == 0 {
		goto cJ
	}
	if aL&64 != 0 {
		goto cK
	}
	ev = 28
cL:
	ew = l + ev
cM:
	jz = *(*int32)(unsafe.Add(a, uint32(ew)))
	aM = jz
	goto q
cG:
	jw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw))))
	aM = jx
	goto q
cE:
	if ce == 0 {
		goto cN
	}
	if aL&64 != 0 {
		goto cO
	}
	eu = 28
cP:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l+eu))))
	aM = jt
	goto q
cH:
	et = 20
	goto cI
cN:
	ju = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	aM = jv
	goto q
cO:
	eu = 20
	goto cP
cJ:
	jy = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = jy
	goto cM
cK:
	ev = 20
	goto cL
cA:
	jH = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[35])))
	jI = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cg, jI)
	a = m.M
	if aP == 0 {
		goto cQ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		Q = aP
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF + 1
	Q = aP
	goto H
cB:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aC
	}
	jE = m.G20
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, eD, jF)
	a = m.M
	if jG != 0 {
		goto cR
	}
	o = c
	p = b
	q = e
	r = d
	z = 1301
	goto a
aC:
	eE = Fn783(m, cf)
	a = m.M
	if eE != 0 {
		R = eE
		goto F
	}
	o = c
	p = b
	q = e
	r = d
	z = 1301
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cQ:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto aD
	}
	jJ = m.G20
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, eG, jK)
	a = m.M
	if jL != 0 {
		goto cS
	}
	o = c
	p = b
	q = e
	r = d
	z = 1303
	goto a
aD:
	eH = Fn783(m, cg)
	a = m.M
	if eH != 0 {
		Q = eH
		goto H
	}
	o = c
	p = b
	q = e
	r = d
	z = 1303
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b8:
	eI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= eI {
		eJ = eI
		goto b9
	}
	cm = 1305
	goto am
ca:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+56))
	if fg == 0 {
		goto cT
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if fh != 0 {
		goto cU
	}
cT:
	ka = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ka
	kb = m.G1
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, kb+71107, b+16)
	a = m.M
cV:
	cm = 1309
	goto am
cb:
	jQ = m.Env.PyObject_GetAttr(m, e, eK)
	a = m.M
	s = jQ
	goto cc
cd:
	eM = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[22])))
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[25])))
	jS = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jR, ch, jS)
	a = m.M
	if aQ == 0 {
		goto cW
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		O = aQ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN + 1
	O = aQ
aE:
	jW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[36])))
	jX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if eR == 0 {
		goto cX
	}
	jY = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	P = jY
cY:
	if P != 0 {
		goto cZ
	}
	be = c
	bf = s
	bg = e
	bh = d
	bi = 0
	bP = O
	bj = 1306
	goto X
cW:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto c0
	}
	jT = m.G20
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, eO, jU)
	a = m.M
	if jV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	eP = Fn783(m, ch)
	a = m.M
	if eP == 0 {
		goto J
	}
	O = eP
	goto aE
cX:
	jZ = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	P = jZ
	goto cY
cZ:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	j0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	j1 = m.G32
	if j0 == j1 {
		goto c1
	}
	eY = -2147483647
	aR = P
	ap = 0
	eZ = bu
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ap
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j3
	K = Fn772(m, aR, eZ, eY)
	a = m.M
	if ap == 0 {
		goto L
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e0 {
		goto L
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e1
	if e1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aG:
	if K == 0 {
		goto J
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j5 = m.G11
	if j4 != j5 {
		goto c3
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e4 <= bw {
		goto aH
	}
	if bw <= e4>>1 {
		goto aH
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = e5 + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bw + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(j6+bw<<2))) = K
r:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		goto aI
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto aJ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if by != 0 {
		goto c5
	}
	hF = c
	hG = 1308
	hH = d
	goto W
c1:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eU {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eU + 1
c6:
	eV = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eV {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eV + 1
c7:
	eW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eW {
		goto aK
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eX
	if eX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aK:
	eY = 2
	aR = ci
	ap = cj
	eZ = b + 248
	goto c2
c3:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = s
	ck = 0
	bx = m.Env.PyObject_VectorcallMethod(m, j9, b+248, int32(-2147483646), ck)
	a = m.M
	if bx == ck {
		fk = ck
		goto au
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto r
aH:
	e6 = 0
	j7 = m.Env.PyList_Append(m, s, K)
	a = m.M
	if e6 <= j7 {
		goto r
	}
	fk = e6
	goto au
c5:
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fd {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fd + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = e
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fe + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = c
	Y = c
	Z = by
	aa = b
	ab = e
	ac = d
	goto g
cU:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[29])))
	cl = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, c, kg)
	a = m.M
	if cl == 0 {
		goto cV
	}
	bz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bz == 0 {
		cK = c
		cL = cl
		cM = e
		cN = d
		cO = 1309
		goto z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fi + 1
da:
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = e
	Y = c
	Z = bz
	aa = b
	ab = e
	ac = d
	goto g
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fl {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fl + 1
db:
	fm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fm {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fm + 1
dc:
	fn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	aS = cn
	fp = 2
	aq = co
	fq = b + 248
	goto b6
b7:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kj = m.G13
	if fv == kj {
		goto dd
	}
	kk = m.G11
	if fv != kk {
		goto de
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fw != 2 {
		aT = fw
		goto aM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fy {
		fz = fx
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fy + 1
	kl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fz = kl
df:
	cp = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if fA <= 1073741823 {
		cs = cp
		fH = bA
		fI = fA
		goto aN
	}
	aU = cp
	aV = bA
aO:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fJ {
		ag = aU
		ah = aV
		goto s
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fK
	if fK == 0 {
		fQ = aU
		fR = g
		fS = aV
		goto aP
	}
	ag = aU
	ah = aV
s:
	if d == 0 {
		goto M
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto M
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if fV <= 1073741823 {
		goto dg
	}
	D = ag
	n = ah
	goto e
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	f0 = 1303
	kw = Fn1035(m)
	a = m.M
	if kw != 0 {
		E = c
		F = e
		G = d
		H = V
		I = f0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fX
	f1 = m.G1
	if V != 0 {
		goto dh
	}
	f2 = 29040
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1 + f2
	kx = m.G34
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, f1+55209, b+112)
	a = m.M
	E = c
	F = e
	G = d
	H = V
	I = f0
	goto c
aP:
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	ag = fQ
	ah = fS
	goto s
dj:
	fL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(kt)+112))
	V = m.T0[ct].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if V != 0 {
		goto dk
	}
	fX = 0
	goto aQ
aT:
	t = c
	u = g
	v = e
	w = d
	x = 0
	y = 1303
	goto b
de:
	A = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if A != 0 {
		goto dj
	}
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(cs))) = fI + 1
	aU = cs
	aV = fH
	goto aO
dl:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fF {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fF + 1
dm:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= fG {
		aU = cr
		aV = bB
		goto aO
	}
	cs = cr
	fH = bB
	fI = fG
	goto aN
aM:
	if aT < 3 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	km = m.G1
	kn = m.G34
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, km+106128, b+80)
	a = m.M
	goto aT
dd:
	fB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fB == 2 {
		goto dl
	}
	aT = fB
	goto aM
dn:
	cq = 0
	fC = 1303
	if aT < cq {
		t = c
		u = g
		v = e
		w = d
		x = cq
		y = fC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	fD = m.G1
	if aT == 1 {
		goto do
	}
	fE = 29040
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fD + fE
	kq = m.G34
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, fD+55209, b+96)
	a = m.M
	t = c
	u = g
	v = e
	w = d
	x = cq
	y = fC
	goto b
do:
	fE = 106664
	goto dp
dk:
	aW = m.T0[ct].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aW == 0 {
		fX = 1
		goto aQ
	}
	fN = 0
	ku = m.T0[ct].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	kv = Fn1038(m, ku, 2)
	a = m.M
	if !(fN <= kv) {
		a7 = c
		at = aW
		a8 = fN
		a9 = e
		ba = d
		bb = V
		bc = A
		bd = 1303
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fO {
		ag = aW
		ah = V
		goto s
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fP
	if fP != 0 {
		ag = aW
		ah = V
		goto s
	}
	fQ = aW
	fR = A
	fS = V
	goto aP
dg:
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fW
	if fW != 0 {
		D = ag
		n = ah
		goto e
	}
	cI = ag
	cJ = ah
	goto C
dh:
	f2 = 106664
	goto di
b2:
	cu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < f3 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f3 + 1
dq:
	f4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < f4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = f4 + 1
dr:
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f5 {
		goto aU
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f6
	if f6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	aX = cu
	f7 = 2
	ar = cv
	f8 = b + 248
	goto b3
b4:
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kC = m.G13
	if gd == kC {
		goto ds
	}
	kD = m.G11
	if gd != kD {
		goto dt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ge != 2 {
		aY = ge
		goto aV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gg {
		gh = gf
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gg + 1
	kE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gh = kE
du:
	cw = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if gi <= 1073741823 {
		cz = cw
		gq = bC
		gr = gi
		goto aW
	}
	aZ = cw
	a0 = bC
aX:
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gs {
		ai = aZ
		aj = a0
		goto t
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gt
	if gt == 0 {
		gz = aZ
		gA = h
		gB = a0
		goto aY
	}
	ai = aZ
	aj = a0
t:
	if d == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if gE <= 1073741823 {
		goto dv
	}
	D = ai
	n = aj
	goto e
aZ:
	gH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gH {
		goto a0
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gI
	if gI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	gJ = 1301
	kP = Fn1035(m)
	a = m.M
	if kP != 0 {
		E = c
		F = e
		G = d
		H = W
		I = gJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gG
	gK = m.G1
	if W != 0 {
		goto dw
	}
	gL = 29040
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gK + gL
	kQ = m.G34
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, gK+55209, b+160)
	a = m.M
	E = c
	F = e
	G = d
	H = W
	I = gJ
	goto c
aY:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	ai = gz
	aj = gB
	goto t
dy:
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto a1
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	kM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(kM)+112))
	W = m.T0[cA].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if W != 0 {
		goto dz
	}
	gG = 0
	goto aZ
a2:
	t = c
	u = h
	v = e
	w = d
	x = 0
	y = 1301
	goto b
dt:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if B != 0 {
		goto dy
	}
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(cz))) = gr + 1
	aZ = cz
	a0 = gq
	goto aX
dA:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gn {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gn + 1
dB:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= gp {
		aZ = cy
		a0 = bD
		goto aX
	}
	cz = cy
	gq = bD
	gr = gp
	goto aW
aV:
	if aY < 3 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	kF = m.G1
	kG = m.G34
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, kF+106128, b+128)
	a = m.M
	goto a2
ds:
	gj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gj == 2 {
		goto dA
	}
	aY = gj
	goto aV
dC:
	cx = 0
	gk = 1301
	if aY < cx {
		t = c
		u = h
		v = e
		w = d
		x = cx
		y = gk
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	gl = m.G1
	if aY == 1 {
		goto dD
	}
	gm = 29040
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gl + gm
	kJ = m.G34
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_Format(m, kK, gl+55209, b+144)
	a = m.M
	t = c
	u = h
	v = e
	w = d
	x = cx
	y = gk
	goto b
dD:
	gm = 106664
	goto dE
dz:
	a1 = m.T0[cA].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if a1 == 0 {
		gG = 1
		goto aZ
	}
	gw = 0
	kN = m.T0[cA].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	kO = Fn1038(m, kN, 2)
	a = m.M
	if !(gw <= kO) {
		a7 = c
		at = a1
		a8 = gw
		a9 = e
		ba = d
		bb = W
		bc = B
		bd = 1301
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gx {
		ai = a1
		aj = W
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		ai = a1
		aj = W
		goto t
	}
	gz = a1
	gA = B
	gB = W
	goto aY
dv:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF == 0 {
		cI = ai
		cJ = aj
		goto C
	}
	D = ai
	n = aj
	goto e
dw:
	gL = 106664
	goto dx
bZ:
	cB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gM {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gM + 1
dF:
	gN = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gN {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gN + 1
dG:
	gO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gO {
		goto a3
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gP
	if gP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	a2 = cB
	gQ = 2
	as = cC
	gR = b + 248
	goto b0
b1:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kV = m.G13
	if gW == kV {
		goto dH
	}
	kW = m.G11
	if gW != kW {
		goto dI
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gX != 2 {
		a3 = gX
		goto a4
	}
	gY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gZ {
		g0 = gY
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gZ + 1
	kX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g0 = kX
dJ:
	cD = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g1 <= 1073741823 {
		cG = cD
		g8 = bE
		g9 = g1
		goto a5
	}
	a4 = cD
	a5 = bE
a6:
	ha = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ha {
		ak = a4
		al = a5
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hb
	if hb == 0 {
		hh = a4
		hi = i
		hj = a5
		goto a7
	}
	ak = a4
	al = a5
u:
	if d == 0 {
		goto O
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		goto O
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hl
	if hl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if hm <= 1073741823 {
		goto dK
	}
	D = ak
	n = al
	goto e
a7:
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	ak = hh
	al = hj
	goto u
dL:
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto a8
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hd
	if hd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	k5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(k5)+112))
	X = m.T0[cH].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if X != 0 {
		goto dM
	}
	ht = 0
	goto ao
a9:
	t = c
	u = i
	v = e
	w = d
	x = 0
	y = 1299
	goto b
dI:
	C = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if C != 0 {
		goto dL
	}
	goto a9
a5:
	*(*int32)(unsafe.Add(a, uint32(cG))) = g9 + 1
	a4 = cG
	a5 = g8
	goto a6
dN:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = g6 + 1
dO:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= g7 {
		a4 = cF
		a5 = bF
		goto a6
	}
	cG = cF
	g8 = bF
	g9 = g7
	goto a5
a4:
	if a3 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	kY = m.G1
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+106128, b+32)
	a = m.M
	goto a9
dH:
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g2 == 2 {
		goto dN
	}
	a3 = g2
	goto a4
dP:
	cE = 0
	g3 = 1299
	if a3 < cE {
		t = c
		u = i
		v = e
		w = d
		x = cE
		y = g3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	g4 = m.G1
	if a3 == 1 {
		goto dQ
	}
	g5 = 29040
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4 + g5
	k2 = m.G34
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, g4+55209, b+48)
	a = m.M
	t = c
	u = i
	v = e
	w = d
	x = cE
	y = g3
	goto b
dQ:
	g5 = 106664
	goto dR
dM:
	a6 = m.T0[cH].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if a6 == 0 {
		ht = 1
		goto ao
	}
	he = 0
	k6 = m.T0[cH].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	k7 = Fn1038(m, k6, 2)
	a = m.M
	if !(he <= k7) {
		a7 = c
		at = a6
		a8 = he
		a9 = e
		ba = d
		bb = X
		bc = C
		bd = 1299
		goto l
	}
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		ak = a6
		al = X
		goto u
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hg
	if hg != 0 {
		ak = a6
		al = X
		goto u
	}
	hh = a6
	hi = C
	hj = X
	goto a7
dK:
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		D = ak
		n = al
		goto e
	}
	cI = ak
	cJ = al
	goto C
ba:
	goto bW
bX:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e
	hq = 0
	bH = m.Env.PyObject_VectorcallMethod(m, ld, b+248, int32(-2147483646), hq)
	a = m.M
	if bH == hq {
		goto ba
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hr {
		c = D
		d = n
		goto i
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hs
	if hs != 0 {
		c = D
		d = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	c = D
	d = n
	goto i
aq:
	lb = m.Env.PyList_Append(m, e, n)
	a = m.M
	if 0 <= lb {
		c = D
		d = n
		goto i
	}
	goto ba
bU:
	hy = 106664
	goto bV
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
	bR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	bW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	aC = Fn2592(m, b+284, b+288, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46]))) = aC
	if aC == 0 {
		goto a
	}
	h = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	aD = Fn2592(m, b+280, b+288, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57]))) = aD
	if aD == 0 {
		goto a
	}
	f = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	aE = Fn2592(m, b+276, b+288, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[43])))
	cs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[67])))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	aF = Fn2592(m, b+272, b+288, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[68]))) = aF
	if aF == 0 {
		goto a
	}
	C = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	aG = Fn2592(m, b+268, b+288, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76]))) = aG
	if aG == 0 {
		goto a
	}
	N = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	aH = Fn2592(m, b+264, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	cT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cU
	aI = Fn2592(m, b+260, b+288, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92]))) = aI
	if aI == 0 {
		goto a
	}
	an = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[43])))
	cY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	cZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	aJ = Fn2592(m, b+256, b+288, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[96]))) = aJ
	if aJ == 0 {
		goto a
	}
	i = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	aK = Fn2592(m, b+252, b+288, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109]))) = aK
	if aK == 0 {
		goto a
	}
	ab = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = de
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	dh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[112])))
	di = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	aL = Fn2592(m, b+248, b+288, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114]))) = aL
	if aL == 0 {
		goto a
	}
	ao = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[43])))
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[116])))
	dn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117])))
	aM = Fn2592(m, b+244, b+288, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[118]))) = aM
	if aM == 0 {
		goto a
	}
	t = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ds
	lc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = lc
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	aN = Fn2592(m, b+240, b+288, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126]))) = aN
	if aN == 0 {
		goto a
	}
	ap = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[43])))
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[128])))
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[129])))
	aO = Fn2592(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[130]))) = aO
	if aO == 0 {
		goto a
	}
	z = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dF
	ld = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ld
	dG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	aP = Fn2592(m, b+232, b+288, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135]))) = aP
	if aP == 0 {
		goto a
	}
	aq = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[43])))
	dN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	dO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	aQ = Fn2592(m, b+228, b+288, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[139]))) = aQ
	if aQ == 0 {
		goto a
	}
	ac = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[43])))
	dT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[141])))
	dU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[142])))
	aR = Fn2592(m, b+224, b+288, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[143]))) = aR
	if aR == 0 {
		goto a
	}
	ar = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	dY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[145])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[146])))
	aS = Fn2592(m, b+220, b+288, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[147]))) = aS
	if aS == 0 {
		goto a
	}
	ad = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	aT = Fn2592(m, b+216, b+288, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[151]))) = aT
	if aT == 0 {
		goto a
	}
	l = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ec
	le = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = base.I64_rotl(le, int64(32))
	ed = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	ee = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	ef = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	eg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eg
	aU = Fn2592(m, b+212, b+288, ef, ee, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))) = aU
	if aU == 0 {
		goto a
	}
	O = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	em = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	en = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
	aV = Fn2592(m, b+208, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164]))) = aV
	if aV == 0 {
		goto a
	}
	D = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = er
	es = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = es
	et = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	eu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166])))
	ev = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	aW = Fn2592(m, b+204, b+288, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168]))) = aW
	if aW == 0 {
		goto a
	}
	as = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[43])))
	ez = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[170])))
	eA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171])))
	aX = Fn2592(m, b+200, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[172]))) = aX
	if aX == 0 {
		goto a
	}
	at = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[43])))
	eE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174])))
	eF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	aY = Fn2592(m, b+196, b+288, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[176]))) = aY
	if aY == 0 {
		goto a
	}
	ae = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[179])))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	aZ = Fn2592(m, b+192, b+288, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[181]))) = aZ
	if aZ == 0 {
		goto a
	}
	n = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	eV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	eW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	eX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eX
	a0 = Fn2592(m, b+188, b+288, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190]))) = a0
	if a0 == 0 {
		goto a
	}
	A = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	a1 = Fn2592(m, b+184, b+288, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195]))) = a1
	if a1 == 0 {
		goto a
	}
	E = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e7
	lf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = lf
	e8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[43])))
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[198])))
	a2 = Fn2592(m, b+180, b+288, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199]))) = a2
	if a2 == 0 {
		goto a
	}
	P = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	fj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201])))
	fk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[202])))
	a3 = Fn2592(m, b+176, b+288, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[203]))) = a3
	if a3 == 0 {
		goto a
	}
	Q = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[43])))
	fq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205])))
	fr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[206])))
	a4 = Fn2592(m, b+172, b+288, fp, fq, fr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207]))) = a4
	if a4 == 0 {
		goto a
	}
	R = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[43])))
	fx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[209])))
	fy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[210])))
	a5 = Fn2592(m, b+168, b+288, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[211]))) = a5
	if a5 == 0 {
		goto a
	}
	B = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	fH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	a6 = Fn2592(m, b+164, b+288, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216]))) = a6
	if a6 == 0 {
		goto a
	}
	S = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[43])))
	fN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[218])))
	fO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[219])))
	a7 = Fn2592(m, b+160, b+288, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[220]))) = a7
	if a7 == 0 {
		goto a
	}
	au = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[43])))
	fS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[222])))
	fT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[223])))
	a8 = Fn2592(m, b+156, b+288, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[224]))) = a8
	if a8 == 0 {
		goto a
	}
	u = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	a9 = Fn2592(m, b+152, b+288, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228]))) = a9
	if a9 == 0 {
		goto a
	}
	p = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	gc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	gd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	ge = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ge
	ba = Fn2592(m, b+148, b+288, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235]))) = ba
	if ba == 0 {
		goto a
	}
	v = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	gn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	gp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238])))
	bb = Fn2592(m, b+144, b+288, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239]))) = bb
	if bb == 0 {
		goto a
	}
	F = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[243])))
	gx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244])))
	bc = Fn2592(m, b+140, b+288, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245]))) = bc
	if bc == 0 {
		goto a
	}
	af = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[43])))
	gC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[247])))
	gD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[248])))
	bd = Fn2592(m, b+136, b+288, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[249]))) = bd
	if bd == 0 {
		goto a
	}
	ag = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[43])))
	gI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[251])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[248])))
	be = Fn2592(m, b+132, b+288, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[252]))) = be
	if be == 0 {
		goto a
	}
	av = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	gN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[254])))
	gO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[255])))
	bf = Fn2592(m, b+128, b+288, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[256]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[43])))
	gT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[258])))
	gU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[259])))
	bg = Fn2592(m, b+124, b+288, gS, gT, gU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[260]))) = bg
	if bg == 0 {
		goto a
	}
	j = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	bh = Fn2592(m, b+120, b+288, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	hh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269])))
	hi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
	hj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hj
	bi = Fn2592(m, b+116, b+288, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272]))) = bi
	if bi == 0 {
		goto a
	}
	q = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[43])))
	hs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273])))
	ht = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[274])))
	hu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hu
	bj = Fn2592(m, b+112, b+288, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276]))) = bj
	if bj == 0 {
		goto a
	}
	e = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hD
	lg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = lg
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	bk = Fn2592(m, b+108, b+288, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285]))) = bk
	if bk == 0 {
		goto a
	}
	r = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	hR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[287])))
	hS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	hT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hT
	bl = Fn2592(m, b+104, b+288, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[290]))) = bl
	if bl == 0 {
		goto a
	}
	s = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	h3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	h4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h4
	bm = Fn2592(m, b+100, b+288, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
	ib = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[298])))
	ic = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[299])))
	bn = Fn2592(m, b+96, b+288, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[300]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[43])))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[303])))
	il = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[304])))
	bo = Fn2592(m, b+92, b+288, ij, ik, il, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[305]))) = bo
	if bo == 0 {
		goto a
	}
	d = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	iD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	bp = Fn2592(m, b+88, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314]))) = bp
	if bp == 0 {
		goto a
	}
	w = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	iM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[317])))
	iN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[318])))
	bq = Fn2592(m, b+84, b+288, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[319]))) = bq
	if bq == 0 {
		goto a
	}
	T = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	iT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[321])))
	iU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[322])))
	br = Fn2592(m, b+80, b+288, iS, iT, iU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[323]))) = br
	if br == 0 {
		goto a
	}
	U = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
	i0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[326])))
	i1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[327])))
	bs = Fn2592(m, b+76, b+288, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[328]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[43])))
	i7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	i8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[331])))
	bt = Fn2592(m, b+72, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[332]))) = bt
	if bt == 0 {
		goto a
	}
	I = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	jf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	jg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[334])))
	bu = Fn2592(m, b+68, b+288, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[335]))) = bu
	if bu == 0 {
		goto a
	}
	aw = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[43])))
	jk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[116])))
	jl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[337])))
	bv = Fn2592(m, b+64, b+288, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[338]))) = bv
	if bv == 0 {
		goto a
	}
	ai = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[43])))
	jq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[340])))
	jr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[341])))
	bw = Fn2592(m, b+60, b+288, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[342]))) = bw
	if bw == 0 {
		goto a
	}
	x = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	jA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[347])))
	jB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348])))
	bx = Fn2592(m, b+56, b+288, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[349]))) = bx
	if bx == 0 {
		goto a
	}
	J = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[43])))
	jI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[354])))
	jJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[355])))
	by = Fn2592(m, b+52, b+288, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[356]))) = by
	if by == 0 {
		goto a
	}
	K = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	jQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[358])))
	jR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[359])))
	bz = Fn2592(m, b+48, b+288, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[360]))) = bz
	if bz == 0 {
		goto a
	}
	g = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366])))
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[367])))
	bA = Fn2592(m, b+44, b+288, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[368]))) = bA
	if bA == 0 {
		goto a
	}
	aj = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	ka = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[370])))
	kb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[371])))
	bB = Fn2592(m, b+40, b+288, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[372]))) = bB
	if bB == 0 {
		goto a
	}
	ak = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[43])))
	kg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[374])))
	kh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[375])))
	bC = Fn2592(m, b+36, b+288, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[376]))) = bC
	if bC == 0 {
		goto a
	}
	al = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[43])))
	km = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[378])))
	kn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[379])))
	bD = Fn2592(m, b+32, b+288, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[380]))) = bD
	if bD == 0 {
		goto a
	}
	y = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	kw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[384])))
	kx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[385])))
	bE = Fn2592(m, b+28, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[386]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	kD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[388])))
	kE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[389])))
	bF = Fn2592(m, b+24, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[390]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[43])))
	kK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[392])))
	kL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[393])))
	bG = Fn2592(m, b+20, b+288, kJ, kK, kL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[394]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	kR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[396])))
	kS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[397])))
	bH = Fn2592(m, b+16, b+288, kQ, kR, kS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[398]))) = bH
	if bH == 0 {
		goto a
	}
	ax = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[43])))
	kW = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[400])))
	kX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[401])))
	bI = Fn2592(m, b+12, b+288, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[402]))) = bI
	if bI == 0 {
		goto a
	}
	Z = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[43])))
	k3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[405])))
	k4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[406])))
	bJ = Fn2592(m, b+8, b+288, k2, k3, k4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[407]))) = bJ
	if bJ == 0 {
		goto a
	}
	aa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
	la = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[358])))
	lb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[409])))
	bK = Fn2592(m, b+4, b+288, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[410]))) = bK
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
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fx, e, fy, bq, br, bT, fz, fA, aq, aX, fB, fC, fD, aY, bU int32
	var bs, bV, F, bW, aZ, fE, fF, fG, bX, bY, g, bZ, O, a0, Z, bt int32
	var b0, fH, bu, fI, aJ, b1, b2, fJ, fK, fL, b3, P, fM, b4, fN, b5 int32
	var fO, fP, Q, a1, b6, b7, fQ, fR, bv, bw, b8, b9, ca, cb, ay, aK int32
	var cc, cd, w, ce, cf, cg, ch, ci, fS, fT, cj, ck, cl, cm, cn, a2 int32
	var a3, fU, co, bx, fV, a4, by, a5, a6, cp, a7, c, aL, bz, bA, cq int32
	var cr, d, cs, aa, o, v, fW, fX, ct, fY, bB, cu, bC, cv, cw, bD int32
	var bE, cx, cy, fZ, f0, f1, cz, cA, az, cB, x, cC, cD, f2, f3, f4 int32
	var cE, cF, cG, f5, bF, a8, cH, ab, aM, cI, cJ, cK, a9, f, cL, cM int32
	var cN, f6, bG, f7, aN, cO, cP, f8, f9, ga, cQ, R, gb, gc, bH, bI int32
	var cR, cS, cT, cU, cV, aO, aA, cW, b, cX, cY, cZ, c0, aB, c1, c2 int32
	var gd, ge, c3, gf, c4, gg, gh, C, gi, gj, gk, gl, c5, c6, c7, c8 int32
	var c9, gm, da, gn, db, gp, gq, D, gr, gs, gt, gu, dc, dd, de, df int32
	var dg, gv, gw, gx, dh, gy, di, gz, gA, ac, dj, gB, gC, aC, dk, dl int32
	var dm, dn, do, gD, gE, dp, gF, gG, gH, dq, gI, dr, gJ, gK, G, ds int32
	var ba, dt, gL, gM, du, dv, gN, dw, gO, dx, gP, gQ, y, H, gR, gS int32
	var gT, gU, dy, dz, dA, dB, dC, gV, dD, gW, dE, gX, gY, I, dF, bb int32
	var dG, gZ, g0, dH, dI, g1, dJ, g2, dK, g3, g4, z, g5, g6, g7, g8 int32
	var dL, dM, dN, dO, dP, g9, dQ, ha, dR, hb, hc, E, dS, dT, dU, hd int32
	var he, aD, dV, bJ, dW, dX, dY, hf, dZ, d0, hg, d1, hh, d2, hi, hj int32
	var A, hk, hl, hm, hn, d3, d4, d5, d6, d7, ho, d8, hp, d9, hq, hr int32
	var J, ea, bc, eb, hs, ht, ec, ed, hu, ee, hv, ef, hw, hx, B, hy int32
	var hz, hA, hB, eg, eh, ei, ej, ek, el, hC, bK, hD, aP, em, en, hE int32
	var hF, hG, eo, K, hH, ep, hI, eq, hJ, hK, aE, hL, hM, bL, bM, er int32
	var es, et, eu, aQ, ev, aF, ew, aG, ex, ey, ez, eA, eB, eC, hN, eD int32
	var eE, eF, hO, bN, hP, aR, eG, eH, hQ, hR, hS, eI, L, hT, eJ, hU int32
	var eK, hV, hW, aH, eL, hX, hY, bO, bP, eM, eN, eO, eP, eQ, aS, aI int32
	var eR, bd, eS, eT, eU, eV, eW, eX, bQ, eY, eZ, hZ, ad, S, ae, af int32
	var ag, ah, ai, e0, e1, aT, aU, e2, p, q, r, s, t, u, e3, e4 int32
	var T, U, V, W, X, h, i, j, k, l, n, aj, ak, al, am, an int32
	var ao, e5, e6, be, bf, bg, bh, ar, e7, e8, e9, bR, fa, fb, fc, bi int32
	var bj, bk, bl, bm, bn, bo, fd, N, as, at, au, av, aw, ax, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ap, Y int32
	var bp, fu, fv, fw, aV, aW int32
	var h0 int64
	_, _ = fD, fG
	bS = 0
	fx = m.G0
	e = fx - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bS
	fy = m.G1
	h0 = *(*int64)(unsafe.Add(a, uint32(fy)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = h0
	if l3 == bS {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto e
	}
	if bq == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 24576
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aZ + 106664
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aZ+106044, e)
	a = m.M
e:
	fw = m.G1
	Fn5720(m, fw+24554, 543, fw+1906)
	a = m.M
	aV = 0
	aW = e
h:
	m.G0 = aW + 64
	return aV
f:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if bp == 0 {
		aV = ap
		aW = Y
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fu {
		aV = ap
		aW = Y
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fv
	if fv != 0 {
		aV = ap
		aW = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	aV = ap
	aW = Y
	goto h
aL:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aM
	}
	fb = 547
	fc = bV
aN:
	bi = 0
	bj = fb
	bk = bi
	bl = fc
	bm = bi
	bn = bi
	bo = bi
p:
	fd = m.G1
	Fn5720(m, fd+24554, bj, fd+1906)
	a = m.M
	N = 0
	as = bk
	at = e
	au = bl
	av = bm
	aw = bn
	ax = bo
q:
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if av == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	if aw == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	if au == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if N != 0 {
		goto aO
	}
	ap = 0
	Y = at
	goto f
aP:
	if aq == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY
	if bY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
x:
	bV = 0
	F = m.Env.PyList_New(m, bV)
	a = m.M
	if F != 0 {
		goto aL
	}
	bW = m.G1
	Fn5720(m, bW+24554, 546, bW+1906)
	a = m.M
	ap = 0
	Y = e
	goto f
L:
	if l2 != 1 {
		goto aK
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aY
	bs = aY
	goto x
M:
	fz = m.G1
	fA = Fn5817(m, l3, l1+l2<<2, e+56, e+52, l2, bq, fz+24576)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fA < 0 {
		goto aP
	}
	if l2 != 0 {
		bs = aq
		goto x
	}
	if aq != 0 {
		bs = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aX + 24576
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aX + 106664
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aX+106044, e+32)
	a = m.M
	goto e
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = br
	goto M
aM:
	bZ = 0
	O = m.Env.PyList_New(m, bZ)
	a = m.M
	if O == 0 {
		fb = 548
		fc = bZ
		goto aN
	}
	a0 = 0
	Z = m.Env.PyList_New(m, a0)
	a = m.M
	if Z == 0 {
		bt = 0
		bj = 549
		bk = bt
		bl = a0
		bm = O
		bn = bt
		bo = bt
		goto p
	}
	b0 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[412])))
	bu = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[413])))
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bu, fI)
	a = m.M
	if aJ == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		P = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
	P = aJ
O:
	fM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[414])))
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if b5 == 0 {
		goto aT
	}
	fO = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, P, b4)
	a = m.M
	Q = fO
aU:
	if Q != 0 {
		goto aV
	}
	a1 = 0
	p = a1
	q = P
	r = a1
	s = a1
	t = a1
	u = 550
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		T = p
		U = r
		V = s
		W = t
		X = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = p
	U = r
	V = s
	W = t
	X = u
c:
	h = T
	i = U
	j = V
	k = W
	l = X
	n = 0
a:
	if j == 0 {
		be = i
		bf = k
		bg = h
		bh = l
		ar = n
		goto y
	}
	aj = i
	ak = j
	al = k
	am = h
	an = l
	ao = n
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e5 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e6
	if e6 != 0 {
		be = aj
		bf = al
		bg = am
		bh = an
		ar = ao
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	be = aj
	bf = al
	bg = am
	bh = an
	ar = ao
y:
	if ar == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	e9 = m.G1
	Fn5720(m, e9+24554, bh, e9+1906)
	a = m.M
	N = 0
	as = be
	at = e
	au = bf
	av = O
	aw = Z
	ax = bg
	goto q
A:
	fa = 0
	bj = 550
	bk = fa
	bl = bR
	bm = O
	bn = Z
	bo = fa
	goto p
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aW
	}
	fJ = m.G20
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, b2, fK)
	a = m.M
	if fL == 0 {
		bR = a0
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	b3 = Fn5723(m, bu)
	a = m.M
	if b3 == 0 {
		bR = a0
		goto A
	}
	P = b3
	goto O
aT:
	fP = m.Env.PyObject_GetAttr(m, P, b4)
	a = m.M
	Q = fP
	goto aU
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fR = m.G32
	if fQ == fR {
		goto aX
	}
	ay = 0
	aK = Q
	cc = e + 60
	cd = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bs
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ay
	w = Fn5718(m, aK, cc, cd)
	a = m.M
	if ay == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if w != 0 {
		goto aZ
	}
	bR = 0
	goto A
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = b8 + 1
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	ay = bw
	aK = bv
	cc = e + 56
	cd = 2
	goto aY
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fS = m.G11
	if ci == fS {
		goto a2
	}
	fT = m.G13
	if ci != fT {
		goto a3
	}
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if cj <= 1073741823 {
		goto a4
	}
	a7 = 0
	c = w
	aL = 0
C:
	bz = e + 60
	bA = 0
	cq = a7
	cr = bA
	d = bA
	cs = bA
a5:
	aa = cq
	o = cr
	v = cs
S:
	if aL != 0 {
		goto a6
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G11
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fW != fX {
		goto a7
	}
	if ct <= aa {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fY+aa<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cu < 1073741824 {
		cw = cu
		bD = bB
		goto T
	}
	bE = bB
U:
	a9 = aa + 1
	f = bE
a8:
	if v == 0 {
		goto D
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto D
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cN = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[412])))
	bG = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[415])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bG, f7)
	a = m.M
	if aN == 0 {
		goto a9
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cO {
		R = aN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO + 1
	R = aN
V:
	gb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gc = m.G32
	if gb == gc {
		goto ba
	}
	cV = -2147483647
	aO = R
	aA = 0
	cW = bz
bb:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aA
	b = Fn5718(m, aO, cW, cV)
	a = m.M
	if aA == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
E:
	cZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cZ {
		goto W
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c0
	if c0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
W:
	aB = 0
	if b == aB {
		e2 = aB
		goto X
	}
	if o == 0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto F
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	gd = m.G5
	if b == gd {
		aa = a9
		o = b
		v = f
		goto S
	}
	ge = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[416])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c4 == 0 {
		goto bc
	}
	gg = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, b, c3)
	a = m.M
	C = gg
bd:
	if C != 0 {
		goto be
	}
	aT = 554
	aU = aB
j:
	aj = f
	ak = c
	al = d
	am = b
	an = aT
	ao = aU
	goto g
X:
	aj = f
	ak = c
	al = d
	am = o
	an = 551
	ao = e2
	goto g
Y:
	e2 = 0
	goto X
d:
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e0 {
		goto Z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e1
	if e1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ae != 0 {
		p = ad
		q = ae
		r = af
		s = ag
		t = ah
		u = ai
		goto b
	}
	T = ad
	U = af
	V = ag
	W = ah
	X = ai
	goto c
aa:
	if 1073741823 < by {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	cp = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		a7 = a4
		c = a5
		aL = a6
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a7 = a4
	c = a5
	aL = a6
	goto C
a3:
	cm = 550
	cn = 0
	a2 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if a2 != 0 {
		goto bf
	}
	a3 = 0
	ad = a3
	S = w
	ae = a3
	af = cn
	ag = a3
	ah = a3
	ai = cm
	goto d
a4:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	cl = 0
	a4 = cl
	by = ck
	a5 = w
	a6 = cl
	goto aa
bf:
	fU = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	if co == 0 {
		bx = 0
		ad = bx
		S = w
		ae = bx
		af = cn
		ag = a2
		ah = bx
		ai = cm
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = -1
	by = fV
	a5 = a2
	a6 = co
	goto aa
ab:
	h = b
	i = f
	j = c
	k = d
	l = 567
	n = H
	goto a
ac:
	h = b
	i = f
	j = c
	k = d
	l = 568
	n = H
	goto a
bg:
	h = b
	i = f
	j = c
	k = bd
	l = 569
	n = bQ
	goto a
bh:
	gm = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[417])))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if db == 0 {
		goto bi
	}
	gp = m.T0[db].(func(*base.Module, int32, int32) int32)(m, b, da)
	a = m.M
	D = gp
bj:
	if D != 0 {
		goto bk
	}
	aT = 555
	aU = aB
	goto j
i:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	az = m.Env.PyNumber_Add(m, F, g)
	a = m.M
	if az != 0 {
		goto bl
	}
	bj = 572
	bk = v
	bl = d
	bm = O
	bn = Z
	bo = o
	goto p
a6:
	cx = m.T0[aL].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cx != 0 {
		a9 = aa
		f = cx
		goto a8
	}
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto i
	}
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn5742(m, cy, f0)
	a = m.M
	if f1 != 0 {
		goto bm
	}
	aj = v
	ak = c
	al = d
	am = o
	an = 550
	ao = 0
	goto g
T:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
	bE = bD
	goto U
a7:
	if ct <= aa {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+16+aa<<2)))
	cv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cv {
		bE = bC
		goto U
	}
	cw = cv
	bD = bC
	goto T
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bl:
	cB = 0
	x = m.Env.PyNumber_Add(m, az, O)
	a = m.M
	if x == 0 {
		aj = v
		ak = az
		al = d
		am = o
		an = 572
		ao = cB
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = m.G11
	if f2 != f3 {
		goto af
	}
	f4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if f4 == 0 {
		goto af
	}
	cE = *(*int32)(unsafe.Add(a, uint32(x)))
	if cE <= 1073741823 {
		goto bn
	}
	ab = x
G:
	aM = m.Env.PyNumber_Add(m, Z, ab)
	a = m.M
	if aM != 0 {
		goto bo
	}
	aj = v
	ak = ab
	al = d
	am = o
	an = 571
	ao = cB
	goto g
ag:
	if 1073741823 < bF {
		ab = a8
		goto G
	}
	cH = bF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		ab = a8
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ab = a8
	goto G
af:
	cG = m.Env.PySequence_List(m, x)
	a = m.M
	if cG != 0 {
		goto bp
	}
	p = o
	q = x
	r = v
	s = 0
	t = d
	u = 571
	goto b
bn:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	bF = cF
	a8 = x
	goto ag
bp:
	f5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bF = f5
	a8 = cG
	goto ag
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		N = aM
		as = v
		at = e
		au = d
		av = O
		aw = Z
		ax = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
	N = aM
	as = v
	at = e
	au = d
	av = O
	aw = Z
	ax = o
	goto q
a9:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bq
	}
	f8 = m.G20
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cP, f9)
	a = m.M
	if ga == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cQ = Fn5723(m, bG)
	a = m.M
	if cQ == 0 {
		goto Y
	}
	R = cQ
	goto V
ba:
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cR + 1
br:
	cS = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cS + 1
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ai:
	cV = 2
	aO = bH
	aA = bI
	cW = e + 56
	goto bb
bc:
	gh = m.Env.PyObject_GetAttr(m, b, c3)
	a = m.M
	C = gh
	goto bd
be:
	gi = m.G26
	if C == gi {
		goto aj
	}
	gj = m.G14
	if C == gj {
		goto aj
	}
	gk = m.G5
	if C != gk {
		goto bt
	}
aj:
	gl = m.G26
	c7 = base.B2i32(C == gl)
bu:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	if c7 == 0 {
		aa = a9
		o = b
		v = f
		goto S
	}
	goto bh
bt:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto bu
	}
	ad = b
	S = C
	ae = c5
	af = f
	ag = c
	ah = d
	ai = 554
	goto d
bi:
	gq = m.Env.PyObject_GetAttr(m, b, da)
	a = m.M
	D = gq
	goto bj
bk:
	gr = m.G26
	if D == gr {
		goto al
	}
	gs = m.G14
	if D == gs {
		goto al
	}
	gt = m.G5
	if D != gt {
		goto bv
	}
al:
	gu = m.G26
	de = base.B2i32(D == gu)
bw:
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	if de == 0 {
		goto k
	}
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[418])))
	if gw == 0 {
		goto an
	}
	gx = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[417])))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if di == 0 {
		goto bx
	}
	gz = m.T0[di].(func(*base.Module, int32, int32) int32)(m, b, dh)
	a = m.M
	ac = gz
by:
	if ac != 0 {
		goto bz
	}
	aT = 556
	aU = aB
	goto j
bv:
	dc = 0
	dd = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dc <= dd {
		de = dd
		goto bw
	}
	ad = b
	S = D
	ae = dc
	af = f
	ag = c
	ah = d
	ai = 555
	goto d
k:
	gN = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[419])))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dx == 0 {
		goto bA
	}
	gP = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, b, dw)
	a = m.M
	y = gP
bB:
	H = 0
	if y != 0 {
		goto bC
	}
	h = b
	i = f
	j = c
	k = d
	l = 560
	n = H
	goto a
an:
	gH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[417])))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dr == 0 {
		goto bD
	}
	gJ = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, b, dq)
	a = m.M
	G = gJ
bE:
	if G != 0 {
		goto bF
	}
	aT = 559
	aU = aB
	goto j
bx:
	gA = m.Env.PyObject_GetAttr(m, b, dh)
	a = m.M
	ac = gA
	goto by
bz:
	dj = 556
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[420])))
	aC = Fn5715(m, gC)
	a = m.M
	if aC == 0 {
		ad = b
		S = ac
		ae = 0
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dk = m.Env.PyObject_IsInstance(m, ac, aC)
	a = m.M
	if dk == -1 {
		ad = b
		S = ac
		ae = aC
		af = f
		ag = c
		ah = d
		ai = dj
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto ap
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = do
	if do != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	if dk != 0 {
		goto an
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[421])))
	dp = 0
	gF = m.G12
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	Fn5753(m, gG, gE, dp)
	a = m.M
	aT = 556
	aU = dp
	goto j
bD:
	gK = m.Env.PyObject_GetAttr(m, b, dq)
	a = m.M
	G = gK
	goto bE
bF:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ds <= ba {
		goto aq
	}
	if ba <= ds>>1 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dt + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ba + 1
	gL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+ba<<2))) = G
bH:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto k
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto k
aq:
	gM = m.Env.PyList_Append(m, F, G)
	a = m.M
	if gM != -1 {
		goto bH
	}
	p = b
	q = G
	r = f
	s = c
	t = d
	u = 559
	goto b
bA:
	gQ = m.Env.PyObject_GetAttr(m, b, dw)
	a = m.M
	y = gQ
	goto bB
bC:
	gR = m.G26
	if y == gR {
		goto ar
	}
	gS = m.G14
	if y == gS {
		goto ar
	}
	gT = m.G5
	if y != gT {
		goto bI
	}
ar:
	gU = m.G26
	dA = base.B2i32(y == gU)
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if dA == 0 {
		goto l
	}
	gV = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[419])))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dE == 0 {
		goto bK
	}
	gX = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, b, dD)
	a = m.M
	I = gX
bL:
	if I != 0 {
		goto bM
	}
	h = b
	i = f
	j = c
	k = d
	l = 561
	n = H
	goto a
bI:
	dy = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= dy {
		dA = dy
		goto bJ
	}
	dz = 560
	if y != 0 {
		p = b
		q = y
		r = f
		s = c
		t = d
		u = dz
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dz
	goto c
l:
	g1 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[422])))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dK == 0 {
		goto bN
	}
	g3 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, b, dJ)
	a = m.M
	z = g3
bO:
	if z != 0 {
		goto bP
	}
	h = b
	i = f
	j = c
	k = d
	l = 562
	n = H
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, b, dD)
	a = m.M
	I = gY
	goto bL
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dF <= bb {
		goto at
	}
	if bb <= dF>>1 {
		goto at
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dG + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bb<<2))) = I
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dH {
		goto l
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dI
	if dI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto l
at:
	g0 = m.Env.PyList_Append(m, g, I)
	a = m.M
	if g0 != -1 {
		goto bR
	}
	p = b
	q = I
	r = f
	s = c
	t = d
	u = 561
	goto b
bN:
	g4 = m.Env.PyObject_GetAttr(m, b, dJ)
	a = m.M
	z = g4
	goto bO
bP:
	g5 = m.G26
	if z == g5 {
		goto au
	}
	g6 = m.G14
	if z == g6 {
		goto au
	}
	g7 = m.G5
	if z != g7 {
		goto bS
	}
au:
	g8 = m.G26
	dN = base.B2i32(z == g8)
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto av
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if dN == 0 {
		goto m
	}
	g9 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[422])))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dR == 0 {
		goto bU
	}
	hb = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, b, dQ)
	a = m.M
	E = hb
bV:
	dS = 563
	if E == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dT + 1
bW:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dU
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = E
	aD = m.Env.PyObject_VectorcallMethod(m, he, e+56, int32(-2147483647), dU)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto H
	}
	bJ = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		dX = bJ
		goto bX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW
bX:
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if aD == 0 {
		h = b
		i = f
		j = c
		k = d
		l = dS
		n = H
		goto a
	}
	hf = m.Env.PyList_Extend(m, g, aD)
	a = m.M
	if hf != -1 {
		goto bY
	}
	p = b
	q = aD
	r = f
	s = c
	t = d
	u = 563
	goto b
bS:
	dL = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= dL {
		dN = dL
		goto bT
	}
	dM = 562
	if z != 0 {
		p = b
		q = z
		r = f
		s = c
		t = d
		u = dM
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = dM
	goto c
m:
	hg = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[424])))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if d2 == 0 {
		goto bZ
	}
	hi = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, b, d1)
	a = m.M
	A = hi
b0:
	if A != 0 {
		goto b1
	}
	h = b
	i = f
	j = c
	k = d
	l = 564
	n = H
	goto a
bU:
	hc = m.Env.PyObject_GetAttr(m, b, dQ)
	a = m.M
	E = hc
	goto bV
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto m
bZ:
	hj = m.Env.PyObject_GetAttr(m, b, d1)
	a = m.M
	A = hj
	goto b0
b1:
	hk = m.G26
	if A == hk {
		goto aw
	}
	hl = m.G14
	if A == hl {
		goto aw
	}
	hm = m.G5
	if A != hm {
		goto b2
	}
aw:
	hn = m.G26
	d5 = base.B2i32(A == hn)
b3:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d6 {
		goto ax
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	if d5 == 0 {
		goto n
	}
	ho = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[424])))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if d9 == 0 {
		goto b4
	}
	hq = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, b, d8)
	a = m.M
	J = hq
b5:
	if J != 0 {
		goto b6
	}
	h = b
	i = f
	j = c
	k = d
	l = 565
	n = H
	goto a
b2:
	d3 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= d3 {
		d5 = d3
		goto b3
	}
	d4 = 564
	if A != 0 {
		p = b
		q = A
		r = f
		s = c
		t = d
		u = d4
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = d4
	goto c
n:
	hu = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[425])))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if ef == 0 {
		goto b7
	}
	hw = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, b, ee)
	a = m.M
	B = hw
b8:
	if B != 0 {
		goto b9
	}
	h = b
	i = f
	j = c
	k = d
	l = 566
	n = H
	goto a
b4:
	hr = m.Env.PyObject_GetAttr(m, b, d8)
	a = m.M
	J = hr
	goto b5
b6:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea <= bc {
		goto ay
	}
	if bc <= ea>>1 {
		goto ay
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eb + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hs+bc<<2))) = J
cb:
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto n
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto n
ay:
	ht = m.Env.PyList_Append(m, g, J)
	a = m.M
	if ht != -1 {
		goto cb
	}
	p = b
	q = J
	r = f
	s = c
	t = d
	u = 565
	goto b
b7:
	hx = m.Env.PyObject_GetAttr(m, b, ee)
	a = m.M
	B = hx
	goto b8
b9:
	hy = m.G26
	if B == hy {
		goto az
	}
	hz = m.G14
	if B == hz {
		goto az
	}
	hA = m.G5
	if B != hA {
		goto cc
	}
az:
	hB = m.G26
	ei = base.B2i32(B == hB)
cd:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	if ei == 0 {
		goto o
	}
	el = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[412])))
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[426])))
	hD = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bK, hD)
	a = m.M
	if aP == 0 {
		goto ce
	}
	em = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < em {
		K = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = em + 1
	K = aP
aB:
	hH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[425])))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if eq == 0 {
		goto cf
	}
	hJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, b, ep)
	a = m.M
	aE = hJ
cg:
	if aE != 0 {
		goto ch
	}
	ad = b
	S = K
	ae = 0
	af = f
	ag = c
	ah = d
	ai = 567
	goto d
cc:
	eg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= eg {
		ei = eg
		goto cd
	}
	eh = 566
	if B != 0 {
		p = b
		q = B
		r = f
		s = c
		t = d
		u = eh
		goto b
	}
	T = b
	U = f
	V = c
	W = d
	X = eh
	goto c
o:
	eF = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[412])))
	bN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[427])))
	hP = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bN, hP)
	a = m.M
	if aR == 0 {
		goto ci
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		L = aR
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG + 1
	L = aR
aC:
	hT = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[428])))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if eK == 0 {
		goto cj
	}
	hV = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, b, eJ)
	a = m.M
	aH = hV
ck:
	eL = 568
	if aH != 0 {
		goto cl
	}
	h = b
	i = f
	j = c
	k = d
	l = eL
	n = L
	goto a
ce:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cm
	}
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, en, hF)
	a = m.M
	if hG == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eo = Fn5723(m, bK)
	a = m.M
	if eo == 0 {
		goto ab
	}
	K = eo
	goto aB
cf:
	hK = m.Env.PyObject_GetAttr(m, b, ep)
	a = m.M
	aE = hK
	goto cg
ch:
	hL = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hM = m.G32
	if hL == hM {
		goto cn
	}
	aQ = K
	ev = -2147483647
	aF = 0
	ew = bz
co:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aF
	aG = Fn5718(m, aQ, ew, ev)
	a = m.M
	if aF == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ez {
		goto aD
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eA
	if eA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	if aG != 0 {
		goto cp
	}
	T = b
	U = f
	V = c
	W = d
	X = 567
	goto c
cn:
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = er + 1
cq:
	es = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < es {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = es + 1
cr:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aF
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	aQ = bL
	ev = 2
	aF = bM
	ew = e + 56
	goto co
cp:
	hN = m.Env.PyList_Extend(m, Z, aG)
	a = m.M
	if hN == -1 {
		p = b
		q = aG
		r = f
		s = c
		t = d
		u = 567
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto o
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
ci:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cs
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, eH, hR)
	a = m.M
	if hS == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	eI = Fn5723(m, bN)
	a = m.M
	if eI == 0 {
		goto ac
	}
	L = eI
	goto aC
cj:
	hW = m.Env.PyObject_GetAttr(m, b, eJ)
	a = m.M
	aH = hW
	goto ck
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hY = m.G32
	if hX == hY {
		goto ct
	}
	eQ = -2147483647
	aS = L
	aI = 0
	eR = bz
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aI
	bd = Fn5718(m, aS, eR, eQ)
	a = m.M
	if aI == 0 {
		goto J
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eS {
		goto J
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eT
	if eT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
J:
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	bQ = 0
	if bd == bQ {
		h = b
		i = f
		j = c
		k = d
		l = eL
		n = bQ
		goto a
	}
	if d == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	hZ = m.Env.PyList_Extend(m, O, bd)
	a = m.M
	if hZ != -1 {
		cq = a9
		cr = b
		d = bd
		cs = f
		goto a5
	}
	goto bg
ct:
	bO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
cv:
	eN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eN + 1
cw:
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eO {
		goto aI
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eP
	if eP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eQ = 2
	aS = bO
	aI = bP
	eR = e + 56
	goto cu
aO:
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fs {
		ap = N
		Y = at
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ft
	if ft != 0 {
		ap = N
		Y = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ap = N
	Y = at
	goto f
}
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, hh, b, hi, bH, bI, cE, bJ, hj, hk, V, aX, hl, hm, hn, aY int32
	var cF, c, bK, ho, cG, hp, cH, hq, aZ, hr, hs, ht, cI, cJ, hu, w int32
	var cK, a0, hv, hw, G, cL, bL, cM, cN, cO, cP, an, hx, cQ, hy, cR int32
	var hz, hA, W, cS, H, cT, cU, cV, hB, a1, hC, cW, hD, hE, a2, ao int32
	var hF, cX, hG, hH, D, X, hI, cY, cZ, Y, hJ, c0, c1, hK, hL, c2 int32
	var g, hM, c3, c4, Z, c5, c6, c7, a3, hN, aa, c8, hO, a4, bM, c9 int32
	var da, db, dc, ay, ap, dd, de, bN, az, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, aA, hP, bO, ab, hQ, dp, bP, dq, bQ, dr, hR, a5, s int32
	var t, hS, ds, hT, dt, hU, hV, x, du, dv, hW, hX, f, dw, bR, dx int32
	var dy, dz, bS, dA, aq, dB, dC, hY, dD, hZ, dE, h0, h1, ac, dF, bT int32
	var dG, dH, dI, h2, dJ, h3, dK, h4, h5, a6, bU, d, h6, dL, h7, dM int32
	var h8, h9, I, dN, ia, dO, ib, dP, ic, id, u, dQ, dR, dS, ie, ig int32
	var dT, dU, dV, a7, ih, dW, ii, a8, bV, a9, ba, dX, bb, bc, aB, aC int32
	var A, E, h, i, J, y, ij, ik, dY, il, bW, dZ, bX, d0, d1, bY int32
	var bd, bZ, d2, im, in, io, d3, d4, d5, ip, d6, iq, d7, ir, is, d8 int32
	var d9, it, ea, iu, eb, iv, iw, ec, ed, ee, b0, b1, e, be, ef, eg int32
	var eh, ix, b2, iy, aD, ei, iz, ej, ek, iA, iB, iC, el, bf, em, iD int32
	var aE, b3, en, eo, ep, eq, er, iE, b4, iF, aF, es, et, iG, iH, iI int32
	var eu, F, iJ, ev, iK, ew, iL, iM, B, ex, ey, iN, iO, aG, ez, b5 int32
	var eA, eB, eC, iP, iQ, bg, b6, eD, eE, eF, eG, eH, eI, aH, eJ, eK int32
	var iR, bh, eL, eM, eN, eO, eP, eQ, eR, Q, eS, bi, eT, iS, iT, eU int32
	var eV, iU, bj, eW, iV, b7, iW, aI, eX, eY, iX, iY, iZ, eZ, b8, aJ int32
	var bk, e0, e1, e2, e3, i0, e4, i1, e5, i2, e6, i3, v, e7, i4, e8 int32
	var i5, e9, i6, i7, ad, i8, i9, R, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, ja, b9, jb, aK, fk, fl, jc, jd, je, fm, ca, fn, fo, jf int32
	var jg, K, fp, fq, cb, fr, fs, ft, fu, bl, fv, jh, ji, fw, jj, ae int32
	var jk, fx, jl, fy, jm, jn, af, jo, jp, cc, aL, fz, fA, cd, ce, fB int32
	var fC, L, bm, bn, jq, ag, fD, bo, S, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, cf, fM, fN, fO, fP, fQ, bp, fR, jr, js, jt, fS, ju, jv, fT int32
	var fU, ar, bq, br, bs, cg, bt, bu, fV, bv, fW, fX, fY, fZ, f0, f1 int32
	var jw, f2, jx, f3, jy, jz, jA, f4, jB, jC, jD, jE, as, f5, f6, f7 int32
	var f8, T, U, aM, bw, bx, at, l, n, o, j, p, k, z, q, r int32
	var by, f9, ga, gb, gc, gd, ge, gf, bz, gg, gh, bA, gi, gj, gk, au int32
	var N, av, aw, jF, gl, jG, jH, jI, gm, jJ, jK, jL, jM, C, gn, gp int32
	var gq, gr, jN, jO, jP, jQ, jR, ch, gs, gt, jS, bB, aN, gu, bC, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bD, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, ci, cj, ck, cl, cm, cn int32
	var co, O, P, aO, cp, cq, cr, cs, ct, ax, cu, cv, bE, gV, gW, bF int32
	var gX, gY, gZ, g0, g1, cw, cx, cy, cz, cA, cB, cC, aP, aQ, aR, aS int32
	var aT, aU, aV, g2, g3, ah, ai, aj, ak, al, am, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, bG, he, hf, hg, aW int32
	var jT int64
	_, _ = hn, ht
	cD = 0
	hh = m.G0
	b = hh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	hi = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(hi)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jT
	if l3 == cD {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto d
	}
	if bH == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 24720
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + 106664
	hr = m.G16
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aZ+106044, b)
	a = m.M
d:
	hg = m.G1
	Fn6255(m, hg+24688, 1832, hg+2714)
	a = m.M
	aW = 0
e:
	m.G0 = b + 80
	return aW
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w != 0 {
		goto a8
	}
	cP = 0
a9:
	an = 0
	cp = an
	cq = an
	cr = an
	cs = an
	ct = 1833
	ax = cP
	cu = an
	cv = an
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bE == 0 {
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gV {
		goto i
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gW
	if gW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
i:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bF == 0 {
		goto j
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gX {
		goto j
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gY
	if gY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
j:
	if ax == 0 {
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	g1 = m.G1
	Fn6255(m, g1+24688, ct, g1+2714)
	a = m.M
	cw = cp
	cx = cq
	cy = 0
	cz = cr
	cA = cs
	cB = cu
	cC = cv
ba:
	if cw == 0 {
		ah = cx
		ai = cy
		aj = cz
		ak = cA
		al = cB
		am = cC
		goto l
	}
	aP = cw
	aQ = cx
	aR = cy
	aS = cz
	aT = cA
	aU = cB
	aV = cC
ae:
	g2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g2 {
		ah = aQ
		ai = aR
		aj = aS
		ak = aT
		al = aU
		am = aV
		goto l
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g3
	if g3 != 0 {
		ah = aQ
		ai = aR
		aj = aS
		ak = aT
		al = aU
		am = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ah = aQ
	ai = aR
	aj = aS
	ak = aT
	al = aU
	am = aV
l:
	if am == 0 {
		goto m
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		goto m
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if ah == 0 {
		goto n
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g6 {
		goto n
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g7
	if g7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	if aj == 0 {
		goto o
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g8 {
		goto o
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g9
	if g9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if ak == 0 {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ha {
		goto p
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hb
	if hb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if al == 0 {
		goto q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hc {
		goto q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hd
	if hd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG == 0 {
		aW = ai
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < he {
		aW = ai
		goto e
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hf
	if hf != 0 {
		aW = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aW = ai
	goto e
bb:
	hu = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	w = hu
	goto ac
bc:
	if V == 0 {
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cJ
	if cJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
r:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	ho = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[430])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if cH == bK {
		goto bb
	}
	hq = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	w = hq
	goto ac
aa:
	if l2 != 1 {
		goto a7
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	c = aY
	goto r
ab:
	bJ = 0
	hj = m.G1
	hk = Fn6687(m, l3, l1+l2<<2, b+56, bJ, b+52, l2, bH, hj+24720, bJ)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hk < bJ {
		goto bc
	}
	if l2 != 0 {
		c = V
		goto r
	}
	if V != 0 {
		c = V
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 24720
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 106664
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aX+106044, b+32)
	a = m.M
	goto d
a6:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	goto ab
bf:
	hx = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[431])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if cR == 0 {
		goto bg
	}
	hz = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	W = hz
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	cS = 1834
	if W == 0 {
		O = cS
		P = a0
		goto b
	}
	H = 0
	cT = Fn6847(m, G, W)
	a = m.M
	if cT < H {
		O = cS
		P = H
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if cT == 0 {
		goto bi
	}
	hC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[432])))
	if a1 == 0 {
		goto bj
	}
	hD = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	a2 = hD
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	if a2 != 0 {
		goto bl
	}
	O = 1835
	P = H
b:
	aO = 0
	cp = G
	cq = aO
	cr = aO
	cs = aO
	ct = O
	ax = P
	cu = aO
	cv = aO
	goto ad
a8:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cK + 1
bm:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	G = m.Env.PyObject_VectorcallMethod(m, hw, b+56, int32(-2147483647), a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto s
	}
	bL = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		cN = bL
		goto bn
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto s
	}
	cN = cM
bn:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if G != 0 {
		goto bf
	}
	cP = a0
	goto a9
bg:
	hA = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	W = hA
	goto bh
bi:
	hF = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[434])))
	if a1 == 0 {
		goto bo
	}
	hG = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	D = hG
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	X = 1836
	if D == 0 {
		O = X
		P = H
		goto b
	}
	hI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[435])))
	Y = m.Env.X_PyType_Lookup(m, cY, cZ)
	a = m.M
	if Y == 0 {
		goto bq
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(hJ)+136))
	if c0 != 0 {
		goto br
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		g = Y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1 + 1
	g = Y
ag:
	hM = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[436])))
	Z = m.Env.X_PyType_Lookup(m, c3, c4)
	a = m.M
	if Z == 0 {
		goto bs
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+136))
	if c6 != 0 {
		goto bt
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c7 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c7 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = Z
	c8 = c5
bv:
	hO = m.G32
	if c8 == hO {
		goto bw
	}
	ay = aa
	ap = 0
	dd = -2147483648
	de = b + 60
bx:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	az = Fn6235(m, ay, de, dd, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	if ap == bN {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	dh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	if az == dj {
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		goto aj
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	do = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	bO = hP
by:
	ab = *(*int32)(unsafe.Add(a, uint32(bO)))
	if ab == 0 {
		goto bz
	}
	hQ = m.G5
	if ab != hQ {
		goto bA
	}
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if dp != 0 {
		bO = dp
		goto by
	}
	bP = 0
	a5 = bP
	s = bP
	t = bP
bB:
	hS = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[430])))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dt == 0 {
		goto bC
	}
	hU = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	x = hU
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x != 0 {
		goto bE
	}
	dA = 0
bF:
	aq = 0
	l = aq
	n = aq
	o = aq
	j = dA
	p = aq
	k = aq
	z = 1837
	q = G
	r = aq
a:
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if by == 0 {
		goto v
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f9 {
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ga
	if ga != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
v:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gb
	if j == gb {
		goto w
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto w
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bA == 0 {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gi {
		goto z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gj
	if gj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
z:
	gk = m.G1
	Fn6255(m, gk+24688, z, gk+2714)
	a = m.M
	Fn6697(m, aA, b+76, b+68, b+72)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if aw == 0 {
		aN = N
		goto A
	}
	jF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jF)+64))
	if gl != 0 {
		goto bG
	}
	jG = m.Env.PyObject_Call(m, g, aw, int32(0))
	a = m.M
	C = jG
ak:
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gn {
		goto al
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gp
	if gp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
am:
	if C == 0 {
		aN = N
		goto A
	}
	jN = m.G26
	if C == jN {
		goto an
	}
	jO = m.G14
	if C == jO {
		goto an
	}
	jP = m.G5
	if C != jP {
		goto bH
	}
an:
	jQ = m.G26
	ch = base.B2i32(C == jQ)
bI:
	gs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gs {
		goto ao
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gt
	if gt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if ch < 0 {
		aN = N
		goto A
	}
	if ch != 0 {
		goto bJ
	}
	jS = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6286(m, jS, au, N, av)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	aN = bB
A:
	gu = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = a5
	if bC == 0 {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gv {
		goto B
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gw
	if gw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	gx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gx {
		goto C
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gy
	if gy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if t != 0 {
		goto bK
	}
ap:
	ci = l
	cj = n
	ck = o
	cl = aN
	cm = p
	cn = r
	co = q
aq:
	cp = co
	cq = ci
	cr = cj
	cs = ck
	ct = X
	ax = cl
	cu = cm
	cv = cn
	goto ad
bj:
	hE = m.Env.PyObject_GetAttr(m, c, cW)
	a = m.M
	a2 = hE
	goto bk
bl:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	aP = G
	aQ = ao
	aR = a2
	aS = ao
	aT = ao
	aU = ao
	aV = ao
	goto ae
bo:
	hH = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	D = hH
	goto bp
br:
	c2 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, Y, D, cY)
	a = m.M
	if c2 == 0 {
		O = X
		P = H
		goto b
	}
	g = c2
	goto ag
bq:
	hK = m.G4
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	m.Env.PyErr_SetObject(m, hL, cZ)
	a = m.M
	O = X
	P = H
	goto b
f:
	at = 0
	l = at
	n = at
	o = at
	j = bw
	p = at
	k = at
	z = bx
	q = f
	r = at
	goto a
g:
	aM = 0
	l = aM
	n = aM
	o = aM
	j = bU
	p = aM
	k = aM
	z = dN
	q = f
	r = d
	goto a
c:
	l = e
	n = y
	o = h
	j = T
	p = i
	k = 0
	z = U
	q = f
	r = d
	goto a
ar:
	T = bk
	U = 1851
	goto c
D:
	fV = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = a5
	if bv == 0 {
		goto E
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		goto E
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fX
	if fX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
E:
	if s == 0 {
		goto F
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto F
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if t == 0 {
		goto G
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto G
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	jw = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[437])))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(jx)+64))
	if f3 != 0 {
		goto bL
	}
	jy = m.Env.PyObject_Call(m, g, f2, int32(0))
	a = m.M
	as = jy
as:
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f5 {
		goto at
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f6
	if f6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	if as != 0 {
		goto bM
	}
	ci = bu
	cj = bt
	ck = bq
	cl = 0
	cm = br
	cn = bs
	co = f
	goto aq
bN:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	bq = ar
	br = ar
	bs = ar
	cg = a6
	bt = ar
	bu = ar
	goto D
u:
	fT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fT {
		O = X
		P = H
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fU
	if fU != 0 {
		O = X
		P = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = X
	P = H
	goto b
bs:
	ju = m.G4
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	m.Env.PyErr_SetObject(m, jv, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto u
bt:
	a3 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, Z, D, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if a3 == 0 {
		goto u
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	aa = a3
	c8 = hN
	goto bv
bw:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c9 + 1
bO:
	da = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < da {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = da + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	db = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < db {
		goto au
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc
	if dc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	ay = a4
	ap = bM
	dd = 1
	de = b + 56
	goto bx
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dq {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq + 1
bQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dr {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dr + 1
bR:
	hR = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	a5 = ab
	s = bQ
	t = hR
	goto bB
bC:
	hV = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	x = hV
	goto bD
bS:
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto av
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	hY = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[431])))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dE == 0 {
		goto bT
	}
	h0 = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	ac = h0
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	dF = 1838
	if ac == 0 {
		bw = bS
		bx = dF
		goto f
	}
	bT = 0
	dG = Fn6847(m, f, ac)
	a = m.M
	if dG < bT {
		bw = bT
		bx = dF
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dH {
		goto aw
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dI
	if dI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if dG == 0 {
		goto bV
	}
	h2 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[432])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dK == 0 {
		goto bW
	}
	h4 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, c, dJ)
	a = m.M
	a6 = h4
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	if a6 != 0 {
		goto bN
	}
	bw = bT
	bx = 1839
	goto f
bE:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = du + 1
bY:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	f = m.Env.PyObject_VectorcallMethod(m, hX, b+56, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	dw = *(*int32)(unsafe.Add(a, uint32(x)))
	if dw < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
H:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	if f != 0 {
		goto bS
	}
	dA = bS
	goto bF
bZ:
	bR = dw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dy = bR
b1:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto H
b0:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dx {
		goto H
	}
	dy = dx
	goto b1
bT:
	h1 = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	ac = h1
	goto bU
bV:
	bU = 0
	d = m.Env.PyList_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto b2
	}
	bw = bU
	bx = 1840
	goto f
bW:
	h5 = m.Env.PyObject_GetAttr(m, c, dJ)
	a = m.M
	a6 = h5
	goto bX
b2:
	h6 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[430])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if dM == 0 {
		goto b3
	}
	h8 = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	I = h8
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	dN = 1841
	if I == 0 {
		goto g
	}
	ia = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[438])))
	ib = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dP == 0 {
		goto b5
	}
	ic = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, I, dO)
	a = m.M
	u = ic
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u == 0 {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto ax
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	dS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ie = m.G11
	if dS == ie {
		goto b7
	}
	ig = m.G13
	if dS != ig {
		goto b8
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if dT <= 1073741823 {
		goto b9
	}
	bb = u
	bc = 0
	aB = 0
I:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	A = bb
	E = aC
	h = aC
	i = aC
	J = bc
	y = aC
J:
	if aB != 0 {
		goto ca
	}
	ij = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ik = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ij != ik {
		goto cb
	}
	if dY <= J {
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(il+J<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dZ < 1073741824 {
		d1 = dZ
		bY = bW
		goto ay
	}
	bd = bW
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	e = bd
	be = J + 1
cc:
	if E == 0 {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	eh = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[439])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[440])))
	iy = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ix, b2, iy)
	a = m.M
	if aD == 0 {
		goto cd
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ei < 1073741824 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iz == aD {
		goto L
	}
	bj = e + 4
aA:
	eW = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[439])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[441])))
	iW = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iV, b7, iW)
	a = m.M
	if aI == 0 {
		goto cf
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = aI
ch:
	bk = 0
	e0 = m.Env.PyObject_IsInstance(m, e, aJ)
	a = m.M
	if e0 == -1 {
		e6 = bk
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e1 {
		goto aC
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e2
	if e2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aC:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e3
	if e0 == e3 {
		goto ci
	}
	i0 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[442])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e5 == 0 {
		goto cj
	}
	i2 = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	v = i2
ck:
	if v == 0 {
		goto ar
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e7 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e7 + 1
cl:
	i4 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[442])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	e9 = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if e9 == 0 {
		goto cm
	}
	i6 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, e, e8)
	a = m.M
	ad = i6
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if ad != 0 {
		goto co
	}
	l = e
	n = y
	o = h
	j = v
	p = i
	k = v
	z = 1851
	q = f
	r = d
	goto a
b3:
	h9 = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	I = h9
	goto b4
b5:
	id = m.Env.PyObject_GetAttr(m, I, dO)
	a = m.M
	u = id
	goto b6
aD:
	if 1073741823 < bV {
		bb = a8
		bc = a9
		aB = ba
		goto I
	}
	dX = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dX
	if dX != 0 {
		bb = a8
		bc = a9
		aB = ba
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bb = a8
	bc = a9
	aB = ba
	goto I
b8:
	a7 = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	if a7 == 0 {
		goto g
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	if dW == 0 {
		goto g
	}
	ii = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = a7
	bV = ii
	a9 = -1
	ba = dW
	goto aD
b9:
	dU = dT + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	dV = 0
	a8 = u
	bV = dU
	a9 = dV
	ba = dV
	goto aD
cp:
	fS = 0
	l = e
	n = R
	o = S
	j = fS
	p = i
	k = fS
	z = 1856
	q = f
	r = d
	goto a
M:
	l = E
	n = y
	o = h
	j = b0
	p = i
	k = 0
	z = b1
	q = f
	r = d
	goto a
h:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto aE
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	ip = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[432])))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iq)+76))
	if d7 == d5 {
		goto cq
	}
	ir = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, c, d6, d)
	a = m.M
	d8 = ir
cr:
	d9 = 0
	if d9 <= d8 {
		goto cs
	}
	b0 = d9
	b1 = 1861
	goto M
ca:
	bZ = m.T0[aB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	if bZ != 0 {
		e = bZ
		be = J
		goto cc
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto h
	}
	im = m.G15
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = Fn6292(m, d2, in)
	a = m.M
	if io != 0 {
		goto ct
	}
	b0 = 0
	b1 = dN
	goto M
ay:
	*(*int32)(unsafe.Add(a, uint32(bY))) = d1 + 1
	bd = bY
	goto az
cb:
	if dY <= J {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A+J<<2+16)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d0 {
		bd = bX
		goto az
	}
	d1 = d0
	bY = bX
	goto ay
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
cq:
	is = m.Env.PyObject_SetAttr(m, c, d6, d)
	a = m.M
	d8 = is
	goto cr
cs:
	it = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[431])))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iu)+76))
	if eb == 0 {
		goto cu
	}
	iv = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, c, ea, f)
	a = m.M
	ec = iv
cv:
	ed = 0
	if ed <= ec {
		goto cw
	}
	b0 = ed
	b1 = 1862
	goto M
cu:
	iw = m.Env.PyObject_SetAttr(m, c, ea, f)
	a = m.M
	ec = iw
	goto cv
cw:
	ee = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ee <= 1073741823) {
		bq = h
		br = i
		bs = d
		cg = d
		bt = y
		bu = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ee + 1
	bq = h
	br = i
	bs = d
	cg = d
	bt = y
	bu = E
	goto D
L:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	er = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[439])))
	b4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[443])))
	iF = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b4, iF)
	a = m.M
	if aF == eq {
		goto cx
	}
	es = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < es {
		F = aF
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = es + 1
	F = aF
aF:
	iJ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[442])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if ew == 0 {
		goto cy
	}
	iL = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	B = iL
cz:
	ex = 0
	if B == ex {
		goto aG
	}
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ey + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aG = m.Env.PyObject_VectorcallMethod(m, iO, b+56, int32(-2147483646), int32(0))
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto N
	}
	b5 = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b5
	if b5 != 0 {
		eB = b5
		goto cB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA
cB:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eC
	if eC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if aG == 0 {
		goto aG
	}
	iP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iQ = m.G32
	if iP == iQ {
		goto cC
	}
	eH = 0
	eI = -2147483646
	aH = F
	eJ = do
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eH
	eK = 0
	iR = Fn6235(m, aH, eJ, eI, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iR
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == eK {
		goto O
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eL {
		goto O
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eM
	if eM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eN {
		goto aH
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO
	if eO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aH:
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eP {
		goto aI
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eQ
	if eQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	eR = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		goto cE
	}
	T = eR
	U = 1845
	goto c
aJ:
	en = e + 4
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 1073741823 < b3 {
		goto aK
	}
	ep = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ep
	if ep != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if eo == aE {
		goto L
	}
	bj = en
	goto aA
cd:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto aL
	}
	iA = m.G20
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, ek, iB)
	a = m.M
	if iC != 0 {
		goto cF
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = el
cG:
	T = em
	U = 1842
	goto c
ce:
	ej = ei + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej
	aE = aD
	b3 = ej
	goto aJ
cH:
	iD = *(*int32)(unsafe.Add(a, uint32(bf)))
	aE = bf
	b3 = iD
	goto aJ
aL:
	bf = Fn6258(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	if bf != 0 {
		goto cH
	}
	em = 0
	goto cG
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if eo != aE {
		bj = en
		goto aA
	}
	goto L
aM:
	T = 0
	U = 1845
	goto c
cx:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cI
	}
	iG = m.G20
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, et, iH)
	a = m.M
	if iI == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	eu = Fn6258(m, b4)
	a = m.M
	if eu == 0 {
		goto aM
	}
	F = eu
	goto aF
cy:
	iM = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	B = iM
	goto cz
aG:
	l = e
	n = y
	o = h
	j = ex
	p = i
	k = F
	z = 1846
	q = f
	r = d
	goto a
cC:
	bg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	b6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eD {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eD + 1
cJ:
	eE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eE {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eE + 1
cK:
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	eH = bg
	eI = 3
	aH = b6
	eJ = b + 56
	goto cD
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eS <= bi {
		goto aO
	}
	if bi <= eS>>1 {
		goto aO
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eT {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eT + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi + 1
	iS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iS+bi<<2))) = Q
cM:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto aP
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = iU
	E = e
	J = be
	goto J
aO:
	iT = m.Env.PyList_Append(m, d, Q)
	a = m.M
	if iT != -1 {
		goto cM
	}
	T = eR
	U = 1844
	goto c
aQ:
	jk = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[430])))
	jl = *(*int32)(unsafe.Add(a, uint32(bj)))
	fy = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if fy == 0 {
		goto cN
	}
	jm = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, e, fx)
	a = m.M
	af = jm
cO:
	if af != 0 {
		goto cP
	}
	l = e
	n = R
	o = h
	j = bk
	p = i
	k = 0
	z = 1853
	q = f
	r = d
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fo + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, jg, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fp {
		goto aR
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	if fq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	if K != 0 {
		goto cR
	}
	T = cb
	U = 1858
	goto c
cj:
	i3 = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	v = i3
	goto ck
aB:
	T = e6
	U = 1850
	goto c
cf:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aS
	}
	iX = m.G20
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, eY, iY)
	a = m.M
	if iZ != 0 {
		goto cS
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	T = eZ
	U = 1850
	goto c
aS:
	b8 = Fn6258(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	if b8 != 0 {
		aJ = b8
		goto ch
	}
	e6 = 0
	goto aB
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cm:
	i7 = m.Env.PyObject_GetAttr(m, e, e8)
	a = m.M
	ad = i7
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	R = m.Env.PyObject_VectorcallMethod(m, i9, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	fc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fc {
		goto aU
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fd
	if fd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto aV
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aV:
	if R == 0 {
		goto ar
	}
	if y == 0 {
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fg {
		goto P
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fh
	if fh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	fj = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[439])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[441])))
	jb = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ja, b9, jb)
	a = m.M
	if aK == fi {
		goto cT
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	ae = aK
	goto aQ
cT:
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl == 0 {
		goto aW
	}
	jc = m.G20
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, fl, jd)
	a = m.M
	if je != 0 {
		goto cV
	}
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fm
	fn = fm
cW:
	l = e
	n = R
	o = h
	j = fn
	p = i
	k = 0
	z = 1852
	q = f
	r = d
	goto a
aW:
	ca = Fn6258(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	if ca != 0 {
		ae = ca
		goto aQ
	}
	fn = bk
	goto cW
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cR:
	if i == 0 {
		goto Q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	if fs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ft = m.G5
	if K == ft {
		fw = ft
		goto cX
	}
	fu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fu <= bl {
		goto aX
	}
	if bl <= fu>>1 {
		goto aX
	}
	fv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fv {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fv + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl + 1
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jh+bl<<2))) = K
cZ:
	fw = K
cX:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = jj
	E = e
	i = fw
	J = be
	goto J
c0:
	l = e
	n = y
	o = h
	j = cb
	p = K
	k = 0
	z = 1860
	q = f
	r = d
	goto a
aX:
	ji = m.Env.PyList_Append(m, d, K)
	a = m.M
	if ji == -1 {
		goto c0
	}
	goto cZ
cN:
	jn = m.Env.PyObject_GetAttr(m, e, fx)
	a = m.M
	af = jn
	goto cO
cP:
	jo = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jp = m.G32
	if jo == jp {
		goto c1
	}
	L = 0
	bm = -2147483648
	bn = do
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	jq = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[447])))
	if ag == 0 {
		fM = L
		fN = af
		goto c2
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fD + 1
c3:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = m.Env.PyObject_Vectorcall(m, bo, bn, bm, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	if L == 0 {
		goto S
	}
	fE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fE {
		goto S
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fF
	if fF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
S:
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fG {
		goto aY
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fH
	if fH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fI {
		goto aZ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fJ
	if fJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aZ:
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a0:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	if S != 0 {
		goto c4
	}
	fM = cf
	fN = cf
c2:
	l = e
	n = R
	o = h
	j = fM
	p = i
	k = fN
	z = 1852
	q = f
	r = d
	goto a
c1:
	cc = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fz {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fz + 1
c5:
	fA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fA {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fA + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = 1
	ce = b + 56
	fB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fB {
		L = aL
		bm = cd
		bn = ce
		goto R
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fC
	if fC != 0 {
		L = aL
		bm = cd
		bn = ce
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = aL
	bm = cd
	bn = ce
	goto R
c4:
	if h == 0 {
		goto T
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fO {
		goto T
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fP
	if fP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fQ <= bp {
		goto a1
	}
	if bp <= fQ>>1 {
		goto a1
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fR + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp + 1
	jr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jr+bp<<2))) = S
c8:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = jt
	E = e
	h = S
	J = be
	y = R
	goto J
a1:
	js = m.Env.PyList_Append(m, d, S)
	a = m.M
	if js == -1 {
		goto cp
	}
	goto c8
bL:
	jz = m.G1
	jA = m.Env.Py_EnterRecursiveCall(m, jz+14034)
	a = m.M
	if jA != 0 {
		goto a2
	}
	f4 = m.T0[f3].(func(*base.Module, int32, int32, int32) int32)(m, g, f2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f4 != 0 {
		as = f4
		goto as
	}
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB != 0 {
		goto a2
	}
	jC = m.G1
	jD = m.G24
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	m.Env.PyErr_SetString(m, jE, jC+52899)
	a = m.M
a2:
	as = 0
	goto as
bM:
	f7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f7 {
		goto a3
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f8
	if f8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a3:
	aP = f
	aQ = bu
	aR = cg
	aS = bt
	aT = bq
	aU = br
	aV = bs
	goto ae
a4:
	cw = q
	cx = l
	cy = gU
	cz = n
	cA = o
	cB = p
	cC = r
	goto ba
c9:
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = gQ + 1
	gU = gT
	goto a4
bK:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto ap
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ci = l
	cj = n
	ck = o
	cl = aN
	cm = p
	cn = r
	co = q
	goto aq
bJ:
	if au == 0 {
		goto U
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto U
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	if N == gB {
		goto V
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gC {
		goto V
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	if gD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gE
	if av == gE {
		goto W
	}
	gF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	gH = *(*int32)(unsafe.Add(a, uint32(aA)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = a5
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gI
	if bD == gI {
		goto X
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gJ {
		goto X
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gK
	if gK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gL {
		goto Y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gM
	if gM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		goto Z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gN {
		goto Z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gO
	if gO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	gP = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if gQ <= 1073741823 {
		goto c9
	}
	gU = gP
	goto a4
bG:
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+14034)
	a = m.M
	if jI != 0 {
		goto a5
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, g, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		C = gm
		goto ak
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto a5
	}
	jK = m.G1
	jL = m.G24
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+52899)
	a = m.M
a5:
	C = 0
	goto ak
bH:
	jR = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	ch = jR
	goto bI
}
func Fn9651(m *base.Module, l0 int32) int32 {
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
	ch = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[448])))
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
	m.Env.PyErr_SetString(m, gq, gn+105327)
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
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[448]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[449]))) = aS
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
	cm = m.Env.PyImport_AddModuleRef(m, cl+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[450]))) = cm
	if cm == 0 {
		ac = w
		goto f
	}
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[451]))) = co
	if co == 0 {
		ac = w
		goto f
	}
	cp = 0
	bn = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[448])))
	gs = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[450])))
	gt = m.Env.PyObject_SetAttrString(m, gr, bn+87812, gs)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp + 79593
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bp + 57452
	cr = b + 64
	gv = m.Env.PyOS_snprintf(m, cr, int32(200), bp+78831, b+cq)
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
	gg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[448])))
	if gg == 0 {
		goto an
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[449])))
	if aR^1|base.B2i32(lR == 0) != 0 {
		bm = gg
		goto ao
	}
	ce = m.G1
	Fn9664(m, ce+79588, aQ, ce+3039)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[448])))
	if gh == 0 {
		v = q
		goto e
	}
	bm = gh
ao:
	lS = m.G1
	*(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[448]))) = 0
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[448])))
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
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[452]))) = cs
	if cs == br {
		i = br
		j = w
		goto b
	}
	bs = 0
	ct = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, ct+106664, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[453]))) = cu
	if cu == bs {
		i = bs
		j = w
		goto b
	}
	bt = 0
	cv = m.G1
	cw = m.Env.PyUnicode_FromStringAndSize(m, cv+106664, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[454]))) = cw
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
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy+515616+bv))))
	ad = cy
	aT = gz | 65280
	R = bv + 1
as:
	if aT&1 == 0 {
		goto at
	}
	gA = m.G1
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA+515616+R))))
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
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+515024+aX))))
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
	cB = gC + 515616 + R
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
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+515616+R+2))))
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
	m.Env.PyErr_SetString(m, lO, lM+77335)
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
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+515520+a0+88))))
	cL = m.Env.PyBytes_FromStringAndSize(m, ar+bD, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ+987620+a0+792))) = cL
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
	*(*int32)(unsafe.Add(a, uint32(gI+987620+aX+220))) = aZ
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ+987620+bF)))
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
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[455]))) = cS
	if cS == 0 {
		ac = a1
		goto f
	}
	gN = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[456]))) = cT
	if cT == 0 {
		ac = a1
		goto f
	}
	gO = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[457]))) = cU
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
	cX = Fn9652(m, 0, cW+860400, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[458]))) = cX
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[458])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[458])))
	c2 = Fn9652(m, gU, bG+860488, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[459]))) = c2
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[460])))
	if gX == 0 {
		goto aL
	}
	c3 = 0
	bH = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[448])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[461])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[462])))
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
	g3 = m.Env.PyDict_GetItemString(m, bI, g2+79593)
	a = m.M
	if g3 != 0 {
		goto aM
	}
	c4 = 0
	c5 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[448])))
	g5 = m.Env.PyDict_SetItemString(m, bI, c5+79593, g4)
	a = m.M
	if g5 < c4 {
		p = c4
		goto c
	}
aM:
	c6 = 0
	g6 = Fn9653(m)
	a = m.M
	if g6 < c6 {
		p = c6
		goto c
	}
	c7 = 0
	g7 = Fn9654(m)
	a = m.M
	if g7 < c7 {
		p = c7
		goto c
	}
	c8 = 0
	g8 = Fn9655(m)
	a = m.M
	if g8 < c8 {
		p = c8
		goto c
	}
	c9 = 0
	g9 = Fn9656(m)
	a = m.M
	if g9 < c9 {
		p = c9
		goto c
	}
	da = 0
	ha = Fn9657(m)
	a = m.M
	if ha < da {
		p = da
		goto c
	}
	db = 0
	hb = Fn9658(m)
	a = m.M
	if hb < db {
		p = db
		goto c
	}
	dc = 0
	a2 = 1
	hc = Fn9659(m)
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
	Fn9667(m, au, lJ, lK, lL)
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
	Fn9660(m, au, b+60, b+56, b+52)
	a = m.M
	a3 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[463])))
	ae = Fn9661(m, he, a3, a3)
	a = m.M
	if ae == a3 {
		goto y
	}
	dd = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[449])))
	hg = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[464])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[464])))
	x = Fn9662(m, hj)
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
	dg = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[465])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[449])))
	hp = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[465])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[464])))
	y = Fn9662(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	bL = 14
	if y == 0 {
		t = av
		u = bL
		goto d
	}
	ht = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[466])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[449])))
	hy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[467])))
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
	Fn9650(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9650(m, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	hD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9650(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
aS:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9660(m, aw, b+52, b+56, b+60)
	a = m.M
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[468])))
	bN = 0
	ag = Fn9661(m, h3, bN, bN)
	a = m.M
	if ag == bN {
		goto E
	}
	dC = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[449])))
	h5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[468])))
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
	Fn9650(m, h7)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9650(m, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9650(m, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
aT:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dG
	ah = Fn9668(m)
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
	Fn9650(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hE = m.G3
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn9663(m, au, hF)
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
	Fn9664(m, a6+79593, 7, a6+3039)
	a = m.M
	Fn9665(m, au, b+48, b+44, b+40)
	a = m.M
	du = 0
	hH = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[449])))
	hI = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[464])))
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
	hL = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[449])))
	hM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[467])))
	hN = m.G5
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(a7 <= hO) {
		t = a7
		u = 10
		goto d
	}
	dw = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hP
	bM = 11
	hQ = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[470])))
	U = Fn9661(m, hQ, b+64, 1)
	a = m.M
	if U == 0 {
		t = a7
		u = bM
		goto d
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[469])))
	af = Fn9666(m, U, hS)
	a = m.M
	if af == 0 {
		bc = a7
		bd = bM
		be = U
		goto l
	}
	dx = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[449])))
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[465])))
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
	Fn9650(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9650(m, hX)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9650(m, hY)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9667(m, au, hZ, h0, h1)
	a = m.M
	goto aS
E:
	V = 0
	Fn9650(m, V)
	a = m.M
	Fn9650(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Fn9650(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	Fn9650(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	Fn9650(m, V)
	a = m.M
	ia = m.G3
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn9663(m, aw, ib)
	a = m.M
	if ic != 0 {
		goto aW
	}
	dF = 17
aX:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9667(m, aw, ii, ij, ik)
	a = m.M
	d = 0
	e = dF
	f = a2
	goto a
aY:
	il = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9650(m, il)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9650(m, im)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9650(m, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9667(m, aw, io, ip, iq)
	a = m.M
	goto aT
aW:
	a8 = m.G1
	Fn9664(m, a8+79593, 17, a8+3039)
	a = m.M
	Fn9665(m, aw, b+40, b+44, b+48)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[449])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[468])))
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
	ai = Fn9669(m, ir, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn9650(m, a9)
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
	is = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[449])))
	it = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[471])))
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
	ax = Fn9670(m)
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
	aj = Fn9669(m, iv, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9650(m, ba)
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
	iw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[449])))
	ix = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[472])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[449])))
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[473])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[474])))
	iE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[475])))
	iF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[449])))
	iG = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[476])))
	z = Fn9671(m, ay+860128, iD, dV, iE, iF, iG)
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
	iI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[449])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[474])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[477])))
	iM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[475])))
	iN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[449])))
	iO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[478])))
	A = Fn9671(m, az+860144, iL, d0, iM, iN, iO)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[449])))
	iR = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[477])))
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
	iT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[479])))
	iU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[475])))
	iV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[449])))
	iW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[480])))
	r = Fn9671(m, aA+860160, iT, d5, iU, iV, iW)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bQ
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d6 + 1
a1:
	d7 = 0
	d8 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[449])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[479])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[482])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[475])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[483])))
	c = Fn9672(m, i2, i3, i4)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[457])))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[484])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[485])))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[486])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[487])))
	je = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[475])))
	jf = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[449])))
	jg = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[488])))
	s = Fn9671(m, aB+860176, jd, bS, je, jf, jg)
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
	bT = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[489])))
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
	en = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[490])))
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
	jo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[491])))
	jp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[475])))
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[449])))
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[492])))
	B = Fn9671(m, aC+860192, jo, bU, jp, jq, jr)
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
	et = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[493])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[494])))
	jz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[475])))
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[449])))
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[495])))
	C = Fn9671(m, aD+860208, jy, bV, jz, jA, jB)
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
	ez = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[496])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[496])))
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
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[496])))
	bY = Fn9662(m, jL)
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
	eD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[497])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[498])))
	jS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[475])))
	jT = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[449])))
	jU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[499])))
	D = Fn9671(m, aE+860224, jR, bZ, jS, jT, jU)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[500])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[501])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[475])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[449])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[502])))
	E = Fn9671(m, aF+860240, j1, b0, j2, j3, j4)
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
	eP = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[503])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[504])))
	kc = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[475])))
	kd = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[449])))
	ke = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[505])))
	al = Fn9671(m, aH+860256, kb, aG, kc, kd, ke)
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[506])))
	W = Fn9669(m, kh, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	Fn9650(m, bb)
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
	eW = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[507])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[508])))
	ko = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[475])))
	kp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[449])))
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[509])))
	F = Fn9671(m, aI+860272, kn, b2, ko, kp, kq)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[510])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[511])))
	ky = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[475])))
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[449])))
	kA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[512])))
	G = Fn9671(m, aJ+860288, kx, b3, ky, kz, kA)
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
	e8 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[513])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[514])))
	kI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[475])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[449])))
	kK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[515])))
	H = Fn9671(m, aK+860304, kH, b4, kI, kJ, kK)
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
	fe = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[516])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[517])))
	kS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[475])))
	kT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[449])))
	kU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[518])))
	I = Fn9671(m, aL+860320, kR, b5, kS, kT, kU)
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
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[519])))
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
	k1 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[520])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[475])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[449])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[521])))
	J = Fn9671(m, aM+860336, k1, b6, k2, k3, k4)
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
	fq = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[522])))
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
	lb = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[482])))
	lc = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[452])))
	X = Fn9673(m, lb, lc, c)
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
	le = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[449])))
	lf = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[482])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[523])))
	li = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[475])))
	lj = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[449])))
	lk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[524])))
	K = Fn9671(m, aN+860352, lh, 0, li, lj, lk)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = b9
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + 1
bz:
	fD = 0
	fE = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[449])))
	lo = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[523])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[519])))
	lr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[475])))
	ls = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[449])))
	lt = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[525])))
	Y = Fn9671(m, aO+860368, lq, fH, lr, ls, lt)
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
	lv = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[449])))
	lw = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[519])))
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
	ly = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[526])))
	lz = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[475])))
	lA = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[449])))
	lB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[527])))
	Z = Fn9671(m, aP+860384, ly, fM, lz, lA, lB)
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
	lD = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[449])))
	lE = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[526])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[449])))
	lH = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[528])))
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
	m.Env.PyErr_SetString(m, lW, lU+79588)
	a = m.M
	v = q
	goto e
ap:
	gk = 0
	goto aq
}
func Fn11016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ik = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ik
	kQ = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[530])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bE + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE + 29040
	in = m.G16
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, bE+106044, b)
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
	Fn10704(m, ii+84446, 881, ii+3421)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce + 86521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce + 29040
	kN = m.G16
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, ce+106044, b+32)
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
	ix = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[531])))
	cq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[532])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[533])))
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
	Fn10704(m, hU+84446, w, hU+3421)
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
	ir = Fn10893(m, l3, do, b+56, cm, b+72, l2, bD, iq+86521, cm)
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
	im = Fn10893(m, l3, do, b+56, cj, b+72, l2, bD, il+86521, cj)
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
	dB = Fn10711(m, cq)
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
	dH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[534])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[535])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[536])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[538])))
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
	iQ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[531])))
	ct = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[539])))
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
	an = Fn10696(m, a1, d8, d7, d9)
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
	d2 = Fn10711(m, ct)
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
	ee = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[540])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[536])))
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
	i2 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[531])))
	cw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[539])))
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
	ao = Fn10696(m, a3, et, es, eu)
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
	ez = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[541])))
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
	en = Fn10711(m, cw)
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
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[542])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[544])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[540])))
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
	js = Fn10727(m, eX, jr)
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[545])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[541])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[545])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[538])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[544])))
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
	J = Fn10963(m, aI, bN, bN)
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
	jP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[548])))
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
	B = Fn10963(m, aJ, cM, cM)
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
	jR = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[531])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[549])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[550])))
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
	f0 = Fn10711(m, cN)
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
	E = Fn10696(m, a9, f9, ga, gb)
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
	gi = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[540])))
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
		j8 = Fn11017(m, K, E)
		a = m.M
		o = j8
		goto aP
	}
cG:
	j9 = Fn11018(m, K, E)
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[551])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[552])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[553])))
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
	N = Fn10963(m, aL, cT, cT)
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
	kw = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[548])))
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
	F = Fn10963(m, aM, bR, bR)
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
	Fn10661(m, i)
	a = m.M
	cV = 904
	cW = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[549])))
	aj = Fn10698(m, kz)
	a = m.M
	if aj == cW {
		c0 = cW
		c1 = cV
		c2 = F
		goto E
	}
	kA = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[554])))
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
	ak = Fn10696(m, bb, ha, g9, 0)
	a = m.M
	Fn10661(m, cZ)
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
	Fn10661(m, g)
	a = m.M
	kG = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[541])))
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
	aN = Fn11019(m, ap, ak)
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[551])))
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
	kM = Fn11020(m, aN, aO)
	a = m.M
	if kM != -1 {
		goto c5
	}
	hk = aO
	goto c4
}
