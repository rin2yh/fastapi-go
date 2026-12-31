//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p58"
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be + 73659
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be + 107423
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, be+106803, b+144)
	a = m.M
c:
	g7 = m.G1
	Fn619(m, g7+73582, 152, g7+2155)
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
	Fn619(m, hx+73582, ag, hx+2155)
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
	hT = Fn705(m, l3, l1+l2<<2, b+216, b+200, l2, bT, hS+73659)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bc + 73659
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc + 107423
	hU = m.G16
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, bc+106803, b+176)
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
	kD = m.Env.PyErr_Format(m, kC, kA+55889, b+128)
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
	a8 = ig + 29060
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
	ib = m.Env.PyErr_Format(m, ia, h8+106887, b+96)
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
	dl = 29060
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk + dl
	ic = m.G34
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, dk+55889, b+112)
	a = m.M
	ba = b2
	goto d
bq:
	dl = 107423
	goto br
bj:
	ii = m.G1
	b8 = 0
	E = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		a6 = 0
		a7 = b8
		a8 = ii + 107423
		a9 = 1
		goto f
	}
	ij = m.G1
	aK = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aK == 0 {
		a6 = E
		a7 = b8
		a8 = ij + 29060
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
		a8 = ik + 29060
		a9 = 3
		goto f
	}
	il = m.G1
	aL = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aL == 0 {
		a6 = E
		a7 = ar
		a8 = il + 29060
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
	cS = iD + 29060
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
	iy = m.Env.PyErr_Format(m, ix, iv+106887, b+48)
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
	dQ = 29060
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP + dQ
	iz = m.G34
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, dP+55889, b+64)
	a = m.M
	a5 = cc
	goto e
by:
	dQ = 107423
	goto bz
bt:
	iE = m.G1
	au = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if au == 0 {
		cS = iE + 107423
		cT = 1
		bF = 0
		goto I
	}
	dZ = m.T0[bm].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dZ
	iF = m.G1
	if dZ == 0 {
		cS = iF + 29060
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
	m.Env.PyErr_SetString(m, iW, iU+53319)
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
	e2 = 29060
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e1 + e2
	jk = m.G34
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, e1+55889, b+32)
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
	je = m.Env.PyErr_Format(m, jd, jb+106887, b)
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
	eQ = 29060
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eP + eQ
	jf = m.G34
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, eP+55889, b+16)
	a = m.M
	K = ck
	L = F
	goto a
cb:
	eQ = 107423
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
	e2 = 107423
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
	Fn619(m, cs+73582, 181, cs+2155)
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
	Fn619(m, cx+73582, 181, cx+2155)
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
	ky = m.Env.PyErr_Format(m, kx, kv+55889, b+80)
	a = m.M
	cV = cU
	cW = 0
	cX = bF
	goto H
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, h6, b, h7, bQ, bR, cU, bS, h8, h9, N, aZ, ia, ib, ic, a0 int32
	var cV, i, a1, cW, cX, cY, id, bT, ie, at, cZ, a2, ig, ih, ii, c0 int32
	var c1, c2, ij, ik, il, c3, bU, c4, B, im, in, a3, a4, c5, c6, c7 int32
	var c8, c9, ad, au, da, db, j, dc, dd, de, df, dg, bV, a5, bW, C int32
	var io, bX, O, ip, dh, bY, di, bZ, dj, iq, P, k, o, dk, dl, ir int32
	var b0, is, av, dm, dn, it, iu, iv, do, b1, dp, D, iw, ix, a6, a7 int32
	var dq, dr, ds, dt, ae, aw, du, dv, g, dw, dx, a8, dy, dz, dA, iy int32
	var iz, dB, dC, a9, dD, iA, dE, ba, dF, dG, ax, iB, iC, iD, iE, b2 int32
	var dH, dI, iF, iG, iH, ay, dJ, az, dK, aA, aB, dL, p, dM, dN, b3 int32
	var iI, b4, E, aC, dO, dP, dQ, iJ, dR, dS, iK, iL, iM, iN, iO, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, F, G, aD, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, l, bb, ec, ed, ee, ef, bc, eg, eh, bd, ei int32
	var ej, H, b5, ek, af, el, ag, em, v, c, en, iP, b6, iQ, aE, eo int32
	var ep, iR, iS, iT, eq, b7, Q, iU, er, iV, es, iW, iX, d, et, eu int32
	var iY, iZ, i0, i1, ev, i2, ew, b8, ex, b9, ca, ey, ez, cb, eA, i3 int32
	var aF, eB, cc, cd, eC, i4, eD, ce, ah, i5, i6, i7, be, cf, eE, cg int32
	var eF, i8, eG, ch, eH, i9, eI, aG, ci, ja, bf, eJ, eK, eL, jb, jc int32
	var bg, eM, eN, eO, eP, eQ, eR, bh, eS, R, jd, cj, S, je, eT, ck int32
	var eU, cl, eV, jf, ai, w, x, eW, eX, jg, cm, jh, aH, eY, eZ, ji int32
	var jj, jk, cn, co, cp, I, jl, jm, bi, bj, e0, e1, e2, e3, aj, aI int32
	var e4, e5, h, e6, e7, bk, e8, e9, fa, jn, jo, fb, fc, bl, fd, jp int32
	var fe, bm, ff, fg, aJ, jq, jr, js, jt, cq, fh, fi, ju, jv, jw, cr int32
	var aK, fj, aL, fk, cs, ct, fl, fm, fn, q, fo, fp, cu, jx, cv, J int32
	var aM, fq, fr, fs, ft, jy, fu, fv, jz, jA, jB, jC, jD, fw, fx, T int32
	var U, fy, fz, fA, fB, fC, fD, fE, fF, fG, bn, fH, fI, fJ, bo, fK int32
	var fL, fM, bp, fN, fO, fP, bq, fQ, fR, fS, fT, fU, fV, fW, r, s int32
	var br, fX, fY, fZ, f0, f1, f2, bs, f3, f4, K, cw, f5, ak, f6, al int32
	var f7, y, e, f8, jE, cx, jF, aN, f9, ga, jG, jH, jI, gb, z, jJ int32
	var gc, jK, gd, jL, jM, f, ge, gf, gg, jN, jO, jP, jQ, gh, jR, gi int32
	var cy, gj, cz, cA, gk, gl, cB, gm, jS, aO, gn, cC, cD, gp, jT, gq int32
	var cE, am, jU, jV, jW, bt, cF, gr, cG, gs, jX, gt, cH, gu, jY, gv int32
	var aP, cI, jZ, bu, gw, gx, j0, j1, bv, gy, gz, gA, gB, gC, gD, V int32
	var bw, j2, cJ, j3, aQ, gE, gF, j4, j5, j6, gG, A, j7, gH, j8, gI int32
	var j9, ka, t, gJ, gK, kb, an, gL, kc, kd, cK, L, gM, gN, gO, gP int32
	var ke, kf, gQ, kg, kh, ki, kj, kk, kl, cL, cM, gR, gS, gT, gU, aR int32
	var ao, gV, gW, aS, gX, gY, gZ, g0, g1, g2, aT, g3, g4, g5, ap, cN int32
	var cO, g6, g7, g8, W, X, Y, Z, g9, bx, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, aU, aV, aW, aX, hk, by, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, n, u, km, kn, hu, bz, hv, ko, hw, kp, kq, kr, cP int32
	var bA, hx, hy, bB, hz, hA, ks, cQ, hB, hC, hD, hE, bC, bD, bE, aq int32
	var cR, ar, as, bF, hF, hG, bG, hH, hI, bH, hJ, hK, bI, hL, hM, bJ int32
	var hN, hO, bK, hP, hQ, hR, hS, hT, hU, hV, hW, hX, cS, bL, bM, bN int32
	var bO, hY, hZ, aa, ab, ac, h0, h1, h2, h3, bP, h4, h5, aY int32
	var kt int64
	_, _, _, _, _, _, _, _, _, _, _ = ic, ii, iE, iH, iM, jc, jt, jw, jB, j1, kj
	cT = 0
	h6 = m.G0
	b = h6 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	h7 = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(h7)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kt
	if l3 == cT {
		goto av
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto c
	}
	if bQ == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 18363
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 107423
	ig = m.G16
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, a2+106803, b+112)
	a = m.M
c:
	c4 = m.G1
	Fn780(m, c4+18336, 2005, c4+2244)
	a = m.M
	aY = 0
l:
	m.G0 = b + 208
	return aY
m:
	if ab == 0 {
		goto q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h0 {
		goto q
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h1
	if h1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if ac == 0 {
		goto r
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h2 {
		goto r
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h3
	if h3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bP == 0 {
		aY = aa
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h4 {
		aY = aa
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h5
	if h5 != 0 {
		aY = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aY = aa
	goto l
ax:
	hY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hY {
		aa = bM
		ab = bN
		ac = bO
		goto m
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hZ
	if hZ != 0 {
		aa = bM
		ab = bN
		ac = bO
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	aa = bM
	ab = bN
	ac = bO
	goto m
s:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bF == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto t
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bG == 0 {
		goto u
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hH {
		goto u
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hI
	if hI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bH == 0 {
		goto v
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hJ {
		goto v
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hK
	if hK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
v:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bI == 0 {
		goto w
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hL {
		goto w
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hM
	if hM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == 0 {
		goto x
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hN {
		goto x
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hO
	if hO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
x:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bK == 0 {
		goto y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hP {
		goto y
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hQ
	if hQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hR {
		goto z
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hS
	if hS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if ar == 0 {
		goto A
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto A
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hV {
		goto B
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hW
	if hW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	hX = m.G1
	Fn780(m, hX+18336, cR, hX+2244)
	a = m.M
	cS = 0
	if bC == cS {
		aa = cS
		ab = bD
		ac = bE
		goto m
	}
	bL = bC
	bM = cS
	bN = bD
	bO = bE
	goto ax
bk:
	bW = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bX = io
bl:
	O = *(*int32)(unsafe.Add(a, uint32(bX)))
	if O == 0 {
		goto bm
	}
	ip = m.G5
	if O != ip {
		goto bn
	}
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dh != 0 {
		bX = dh
		goto bl
	}
	bY = 0
	P = bY
	k = bY
	o = bY
bo:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dk
	dl = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[22])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[23])))
	is = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ir, b0, is)
	a = m.M
	if av == dk {
		goto bp
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = av
	D = av
br:
	iw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ix = m.G32
	if iw == ix {
		goto bs
	}
	ae = 0
	aw = D
	du = bW
	dv = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	g = Fn772(m, aw, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	if ae == 0 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto ay
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if g == 0 {
		l = a8
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = m.G13
	if dA == iy {
		goto bu
	}
	iz = m.G11
	if dA != iz {
		goto bv
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dB != 2 {
		ax = dB
		goto az
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dD {
		dE = dC
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dD + 1
	iA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = iA
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	aA = a9
	aB = ba
aA:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if dL <= 1073741823 {
		goto by
	}
	F = aA
	G = aB
	aD = b + 196
n:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto aB
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d4
	if d4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	if k == d5 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if o == 0 {
		n = F
		u = G
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		n = F
		u = G
		goto d
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		n = F
		u = G
		goto d
	}
	hs = F
	ht = G
bz:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = hs
	u = ht
d:
	km = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kn = m.G11
	if km != kn {
		goto bA
	}
	hu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hu <= bz {
		goto aC
	}
	if bz <= hu>>1 {
		goto aC
	}
	hv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hv + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bz + 1
	ko = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(ko+bz<<2))) = n
o:
	bB = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB != 0 {
		goto bC
	}
	hC = 0
	hD = 2032
bD:
	hE = 0
	bC = j
	bD = n
	bE = u
	aq = hC
	cR = hD
	ar = hE
	as = hE
	goto s
F:
	a5 = 0
	bC = a5
	bD = a5
	bE = i
	aq = bV
	cR = 2022
	ar = a5
	as = a5
	goto s
aD:
	im = *(*int32)(unsafe.Add(a, uint32(B)+4))
	in = m.G32
	if im == in {
		goto bE
	}
	c9 = b + 204
	ad = 0
	au = B
	da = -2147483648
bF:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
	j = Fn772(m, au, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	if ad == db {
		goto G
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto G
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto aE
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if j != 0 {
		goto bk
	}
	bV = de
	goto F
bG:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aF
	}
	ij = m.G20
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, c2, ik)
	a = m.M
	if il != 0 {
		goto bH
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c3
	bV = c3
	goto F
bI:
	if N == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
H:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cW + 1
bJ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[22])))
	bT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[24])))
	ie = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, id, bT, ie)
	a = m.M
	if at == cX {
		goto bG
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	B = at
	goto aD
av:
	if l2 != 1 {
		goto bj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cV {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	i = a0
	goto H
aw:
	bS = 0
	h8 = m.G1
	h9 = Fn927(m, l3, l1+l2<<2, b+200, bS, b+172, l2, bQ, h8+18363, bS)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if h9 < bS {
		goto bI
	}
	if l2 != 0 {
		i = N
		goto H
	}
	if N != 0 {
		i = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 18363
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 107423
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aZ+106803, b+144)
	a = m.M
	goto c
bi:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bR
	goto aw
aF:
	bU = Fn783(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	if bU != 0 {
		B = bU
		goto aD
	}
	bV = 0
	goto F
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bE:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c5 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5 + 1
bN:
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c6 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c6 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		goto aG
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	c9 = b + 200
	ad = a3
	au = a4
	da = 1
	goto bF
bn:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = di + 1
bP:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dj + 1
bQ:
	iq = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	k = bZ
	o = iq
	goto bo
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bb == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ed
	if ed != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto J
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bc == 0 {
		goto K
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eg {
		goto K
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eh
	if eh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto L
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ei {
		goto L
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ej
	if ej != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	H = *(*int32)(unsafe.Add(a, uint32(C)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H != 0 {
		goto bR
	}
	ek = 0
	v = ek
	c = ek
M:
	en = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[22])))
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[25])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iP, b6, iQ)
	a = m.M
	if aE == 0 {
		goto bS
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	Q = aE
bU:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[26])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto bV
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, Q, er)
	a = m.M
	d = iW
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	if d == 0 {
		goto aH
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if c == d {
		bf = 1
		goto N
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if -1 < iZ {
		goto O
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i0&64 == 0 {
		goto O
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < ev {
		goto aJ
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i2&64 == 0 {
		goto aJ
	}
	ew = 1
	if c == d {
		aF = ew
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if b8 == 0 {
		goto bX
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if 1 <= ex {
		goto bY
	}
	eB = 0
bZ:
	bf = eB
N:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aK
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	if H == eL {
		goto aL
	}
	jb = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if jb == v {
		goto aL
	}
	jc = m.Env.PyException_SetTraceback(m, H, v)
	a = m.M
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = H
	if bg == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
P:
	if c == 0 {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if v == 0 {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	if bf != 0 {
		goto b0
	}
	hh = bh
	hi = 2024
b1:
	hj = 0
	aU = hh
	aV = hi
	aW = hj
	aX = hj
p:
	hk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	by = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = P
	if by == 0 {
		goto S
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto S
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hm
	if hm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hn {
		goto T
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ho
	if ho != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	hp = 0
	if o == hp {
		goto U
	}
	hq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hq {
		goto U
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hr
	if hr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	bC = j
	bD = hp
	bE = i
	aq = aU
	cR = aV
	ar = aW
	as = aX
	goto s
bp:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto aM
	}
	it = m.G20
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dn, iu)
	a = m.M
	if iv != 0 {
		goto b2
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	l = do
	goto a
aM:
	b1 = Fn783(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	dp = 0
	if b1 == dp {
		l = dp
		goto a
	}
	D = b1
	goto br
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
bs:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dq {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dq + 1
b3:
	dr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dr {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dr + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto aN
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	ae = a6
	aw = a7
	du = b + 200
	dv = 2
	goto bt
aO:
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	F = dY
	G = dZ
	aD = d1
	goto n
by:
	dW = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	dX = b + 196
	if dW != 0 {
		F = aA
		G = aB
		aD = dX
		goto n
	}
	dY = aA
	dZ = aB
	d0 = g
	d1 = dX
	goto aO
bv:
	p = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		l = a8
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto aP
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	iI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	E = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if E == b3 {
		dO = b3
		goto b5
	}
	aC = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aC
	if aC != 0 {
		goto b6
	}
	dO = 1
b5:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto aQ
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iJ = Fn1035(m)
	a = m.M
	if iJ != 0 {
		l = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dO
	dR = m.G1
	if E != 0 {
		goto b7
	}
	dS = 29060
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR + dS
	iK = m.G34
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_Format(m, iL, dR+55889, b+96)
	a = m.M
	l = E
	goto a
b9:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ay
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ + 1
ca:
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		aA = ay
		aB = az
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dK + 1
	aA = ay
	aB = az
	goto aA
az:
	if ax < 3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	iB = m.G1
	iC = m.G34
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+106887, b+64)
	a = m.M
	l = a8
	goto a
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dG == 2 {
		goto b9
	}
	ax = dG
	goto az
cb:
	b2 = 0
	if ax < b2 {
		l = b2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	dH = m.G1
	if ax == 1 {
		goto cc
	}
	dI = 29060
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH + dI
	iF = m.G34
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dH+55889, b+80)
	a = m.M
	l = b2
	goto a
cc:
	dI = 107423
	goto cd
b6:
	iN = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iO = Fn1038(m, iN, 2)
	a = m.M
	if iO < 0 {
		l = E
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if dT <= 1073741823 {
		goto ce
	}
	F = E
	G = aC
	aD = b + 184
	goto n
b7:
	dS = 107423
	goto b8
ce:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	dV = b + 184
	if dU == 0 {
		dY = E
		dZ = aC
		d0 = p
		d1 = dV
		goto aO
	}
	F = E
	G = aC
	aD = dV
	goto n
bR:
	af = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = af
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
cf:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	if ag == 0 {
		v = 0
		c = af
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		v = ag
		c = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = em + 1
	v = ag
	c = af
	goto M
aR:
	hh = hg
	hi = 2025
	goto b1
aH:
	hg = 0
	goto aR
bS:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aS
	}
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ep, iS)
	a = m.M
	if iT != 0 {
		goto cg
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eq
	hg = eq
	goto aR
aS:
	b7 = Fn783(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b7
	if b7 == 0 {
		goto aH
	}
	Q = b7
	goto bU
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bV:
	iX = m.Env.PyObject_GetAttr(m, Q, er)
	a = m.M
	d = iX
	goto bW
O:
	ja = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	bf = ja
	goto N
aJ:
	if ev&67108864 == 0 {
		goto O
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cc {
		goto ch
	}
	ci = 0
aT:
	bf = ci
	goto N
f:
	eB = aF
	goto bZ
bX:
	cb = c
ci:
	if cb == 0 {
		goto cj
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if eA != d {
		cb = eA
		goto ci
	}
	aF = ew
	goto f
bY:
	b9 = b8 + 16
	ca = ex + -1
ck:
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ez = base.B2i32(ey == d)
	if ey == d {
		aF = ez
		goto f
	}
	if ca != 0 {
		b9 = b9 + 4
		ca = ca + -1
		goto ck
	}
	aF = ez
	goto f
cj:
	i3 = m.G23
	aF = base.B2i32(d == i3)
	goto f
ch:
	cd = d + 16
	eC = cc
cl:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if c == i4 {
		goto cm
	}
	eD = eC + -1
	if eD != 0 {
		cd = cd + 4
		eC = eD
		goto cl
	}
	ce = 0
cn:
	ah = *(*int32)(unsafe.Add(a, uint32(d+16+ce<<2)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+84))
	if -1 < i6 {
		goto g
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i7&64 == 0 {
		goto g
	}
	be = 1
	if c == ah {
		aG = be
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cf == 0 {
		goto co
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if eE < 1 {
		goto g
	}
	cg = cf + 16
	eF = eE
cp:
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if i8 == ah {
		aG = be
		goto h
	}
	eG = eF + -1
	if eG == 0 {
		goto g
	}
	cg = cg + 4
	eF = eG
	goto cp
cm:
	ci = 1
	goto aT
h:
	ci = aG
	goto aT
cq:
	aG = 0
	goto h
g:
	eI = ce + 1
	if eI != cc {
		ce = eI
		goto cn
	}
	goto cq
co:
	ch = c
cr:
	if ch == 0 {
		goto cs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if eH != ah {
		ch = eH
		goto cr
	}
	aG = be
	goto h
cs:
	i9 = m.G23
	if ah == i9 {
		aG = be
		goto h
	}
	goto g
b0:
	eS = m.G1
	Fn780(m, eS+18336, 2024, eS+2244)
	a = m.M
	Fn941(m, C, b+192, b+188, b+196)
	a = m.M
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(R)+92))
	cj = jd
ct:
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	if S == 0 {
		goto cu
	}
	je = m.G5
	if S != je {
		goto cv
	}
cu:
	eT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if eT != 0 {
		cj = eT
		goto ct
	}
	ck = 0
	ai = ck
	w = ck
	x = ck
cw:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eW
	eX = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[22])))
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[27])))
	jh = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cm, jh)
	a = m.M
	if aH == eW {
		goto cx
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eY {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eY + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	I = aH
cz:
	jl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jm = m.G32
	if jl == jm {
		goto cA
	}
	aj = 0
	aI = I
	e4 = -2147483647
	e5 = bW
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	h = Fn772(m, aI, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	if aj == 0 {
		goto V
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto aU
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	if h == 0 {
		cr = bk
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jn = m.G13
	if fa == jn {
		goto cC
	}
	jo = m.G11
	if fa != jo {
		goto cD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != 2 {
		aJ = fb
		goto aV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fd {
		fe = fc
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fd + 1
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fe = jp
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ff {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ff + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	cs = bl
	ct = bm
aW:
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto aX
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	T = cs
	U = ct
X:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fA
	if w == fA {
		goto Y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fB {
		goto Y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fC
	if fC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	if ai == 0 {
		goto Z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fD {
		goto Z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	if x == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto aa
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bn == 0 {
		goto ab
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fH {
		goto ab
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fI
	if fI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	bo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bo == fJ {
		goto ac
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto ac
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ac:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bp == fM {
		goto ad
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fN {
		goto ad
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fO
	if fO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	fP = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = P
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fQ
	if bq == fQ {
		goto ae
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fR {
		goto ae
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fS
	if fS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto af
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if o == 0 {
		n = T
		u = U
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		n = T
		u = U
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW == 0 {
		hs = T
		ht = U
		goto bz
	}
	n = T
	u = U
	goto d
cv:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eU + 1
cG:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
cH:
	jf = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ai = S
	w = cl
	x = jf
	goto cw
b:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto ag
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto ag
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fY
	if fY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	if r == 0 {
		goto ah
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		goto ah
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f1 {
		goto ai
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f2
	if f2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs == 0 {
		goto aj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f3 {
		goto aj
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	K = *(*int32)(unsafe.Add(a, uint32(R)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = K
	if K != 0 {
		goto cI
	}
	f5 = 0
	y = f5
	e = f5
ak:
	f8 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[22])))
	cx = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[25])))
	jF = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cx, jF)
	a = m.M
	if aN == 0 {
		goto cJ
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f9 {
		z = aN
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = f9 + 1
	z = aN
aZ:
	jJ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[26])))
	jK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if gd == 0 {
		goto cK
	}
	jL = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, z, gc)
	a = m.M
	f = jL
cL:
	if f != 0 {
		goto cM
	}
	ge = 0
	W = ge
	X = 2028
	Y = ge
	Z = z
al:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ai
	if bx == 0 {
		goto am
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ha {
		goto am
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hb
	if hb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
am:
	if w == 0 {
		goto an
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	if x == 0 {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	he = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < he {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hf
	if hf != 0 {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aU = W
	aV = X
	aW = Y
	aX = Z
	goto p
cx:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto a0
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eZ, jj)
	a = m.M
	if jk != 0 {
		goto cN
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	r = cn
	s = cn
	goto b
a0:
	co = Fn783(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	cp = 0
	if co == cp {
		r = cp
		s = cp
		goto b
	}
	I = co
	goto cz
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cA:
	bi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0 + 1
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e1 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bj
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a1:
	aj = bi
	aI = bj
	e4 = 2
	e5 = b + 200
	goto cB
cD:
	fn = 0
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q == fn {
		r = bk
		s = fn
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		goto a2
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	if fp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a2:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	jx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(jx)+112))
	J = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if J == cu {
		fq = cu
		goto cQ
	}
	aM = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	if aM != 0 {
		goto cR
	}
	fq = 1
cQ:
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto a3
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fs
	if fs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	ft = 0
	jy = Fn1035(m)
	a = m.M
	if jy != 0 {
		r = J
		s = ft
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	fu = m.G1
	if J != 0 {
		goto cS
	}
	fv = 29060
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu + fv
	jz = m.G34
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, fu+55889, b+48)
	a = m.M
	r = J
	s = ft
	goto b
cU:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj + 1
cV:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	fk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fk {
		cs = aK
		ct = aL
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fk + 1
	cs = aK
	ct = aL
	goto aW
W:
	r = cr
	s = 0
	goto b
aV:
	if aJ < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	jq = m.G1
	jr = m.G34
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+106887, b+16)
	a = m.M
	r = bk
	s = 0
	goto b
cC:
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg == 2 {
		goto cU
	}
	aJ = fg
	goto aV
cW:
	cq = 0
	if aJ < cq {
		cr = cq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	fh = m.G1
	if aJ == 1 {
		goto cX
	}
	fi = 29060
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fh + fi
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fh+55889, b+32)
	a = m.M
	cr = cq
	goto W
cX:
	fi = 107423
	goto cY
cR:
	jC = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jD = Fn1038(m, jC, 2)
	a = m.M
	if 0 <= jD {
		goto cZ
	}
	r = J
	s = q
	goto b
cS:
	fv = 107423
	goto cT
cZ:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		T = J
		U = aM
		goto X
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		T = J
		U = aM
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = J
	U = aM
	goto X
cI:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	f6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f6 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6 + 1
c0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	if al == 0 {
		y = 0
		e = ak
		goto ak
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f7 {
		y = al
		e = ak
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = f7 + 1
	y = al
	e = ak
	goto ak
a4:
	W = g6
	X = g7
	Y = g8
	Z = 0
	goto al
ao:
	g6 = cN
	g7 = cO
	g8 = 0
	goto a4
a5:
	cN = 0
	cO = 2028
	goto ao
cJ:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto c1
	}
	jG = m.G20
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, ga, jH)
	a = m.M
	if jI == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gb = Fn783(m, cx)
	a = m.M
	if gb == 0 {
		goto a5
	}
	z = gb
	goto aZ
cK:
	jM = m.Env.PyObject_GetAttr(m, z, gc)
	a = m.M
	f = jM
	goto cL
cM:
	gf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	if e == f {
		bu = 1
		goto ap
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if -1 < jO {
		goto aq
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jP&64 == 0 {
		goto aq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(jQ)+84))
	if -1 < gh {
		goto a7
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if jR&64 == 0 {
		goto a7
	}
	gi = 1
	if e == f {
		aO = gi
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if cy == 0 {
		goto c2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= gj {
		goto c3
	}
	gn = 0
c4:
	bu = gn
ap:
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gw {
		goto a8
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gx
	if gx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	if K == 0 {
		goto a9
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if j0 == y {
		goto a9
	}
	j1 = m.Env.PyException_SetTraceback(m, K, y)
	a = m.M
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(R)+88))
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = K
	if bv == 0 {
		goto ar
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		goto ar
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gz
	if gz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	if e == 0 {
		goto as
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gA {
		goto as
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gB
	if gB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if y == 0 {
		goto at
	}
	gC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gC {
		goto at
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gD
	if gD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	if bu != 0 {
		goto c5
	}
	cN = V
	cO = 2027
	goto ao
aq:
	jZ = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	bu = jZ
	goto ap
a7:
	if gh&67108864 == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
ba:
	bu = cI
	goto ap
i:
	gn = aO
	goto c4
c2:
	cB = e
c7:
	if cB == 0 {
		goto c8
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if gm != f {
		cB = gm
		goto c7
	}
	aO = gi
	goto i
c3:
	cz = cy + 16
	cA = gj + -1
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	gl = base.B2i32(gk == f)
	if gk == f {
		aO = gl
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	aO = gl
	goto i
c8:
	jS = m.G23
	aO = base.B2i32(f == jS)
	goto i
c6:
	cD = f + 16
	gp = cC
da:
	jT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if e == jT {
		goto db
	}
	gq = gp + -1
	if gq != 0 {
		cD = cD + 4
		gp = gq
		goto da
	}
	cE = 0
dc:
	am = *(*int32)(unsafe.Add(a, uint32(f+16+cE<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+84))
	if -1 < jV {
		goto j
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if jW&64 == 0 {
		goto j
	}
	bt = 1
	if e == am {
		aP = bt
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if cF == 0 {
		goto dd
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if gr < 1 {
		goto j
	}
	cG = cF + 16
	gs = gr
de:
	jX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jX == am {
		aP = bt
		goto k
	}
	gt = gs + -1
	if gt == 0 {
		goto j
	}
	cG = cG + 4
	gs = gt
	goto de
db:
	cI = 1
	goto ba
k:
	cI = aP
	goto ba
df:
	aP = 0
	goto k
j:
	gv = cE + 1
	if gv != cC {
		cE = gv
		goto dc
	}
	goto df
dd:
	cH = e
dg:
	if cH == 0 {
		goto dh
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if gu != am {
		cH = gu
		goto dg
	}
	aP = bt
	goto k
dh:
	jY = m.G23
	if am == jY {
		aP = bt
		goto k
	}
	goto j
c5:
	bw = m.G1
	Fn780(m, bw+18336, 2027, bw+2244)
	a = m.M
	Fn941(m, R, b+176, b+184, b+180)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[22])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[25])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cJ, j3)
	a = m.M
	if aQ == 0 {
		goto di
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gE {
		A = aQ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE + 1
	A = aQ
bb:
	j7 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[26])))
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gI == 0 {
		goto dj
	}
	j9 = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, A, gH)
	a = m.M
	t = j9
dk:
	if t != 0 {
		goto dl
	}
	g6 = V
	g7 = 2029
	g8 = A
	goto a4
e:
	cN = ap
	cO = 2029
	goto ao
di:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto dm
	}
	j4 = m.G20
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gF, j5)
	a = m.M
	if j6 == 0 {
		ap = V
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gG = Fn783(m, cJ)
	a = m.M
	if gG == 0 {
		ap = V
		goto e
	}
	A = gG
	goto bb
dj:
	ka = m.Env.PyObject_GetAttr(m, A, gH)
	a = m.M
	t = ka
	goto dk
dl:
	gJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[28])))
	gL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gL {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gL + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = an
	cK = 0
	L = m.Env.PyObject_VectorcallMethod(m, kd, b+200, int32(-2147483646), cK)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gM {
		goto bd
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gN
	if gN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bd:
	gO = 2030
	if L == 0 {
		W = t
		X = gO
		Y = 0
		Z = cK
		goto al
	}
	gP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ke = m.G33
	if gP == ke {
		goto do
	}
	kf = m.G5
	if L != kf {
		gQ = m.G1
		kg = *(*int32)(unsafe.Add(a, uint32(gP)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gQ + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
		kh = m.G16
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, gQ+28825, b)
		a = m.M
		W = t
		X = gO
		Y = L
		Z = cK
		goto al
	}
do:
	kk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kl = m.G32
	if kk == kl {
		goto dp
	}
	aR = t
	ao = 0
	gV = -2147483647
	gW = bW
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	aS = Fn772(m, aR, gW, gV)
	a = m.M
	if ao == 0 {
		goto au
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto be
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto bf
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bf:
	aT = 0
	if aS == aT {
		ap = aT
		goto e
	}
	g3 = 0
	Fn815(m, aS, g3, g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		ap = aT
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		ap = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ap = aT
	goto e
dp:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gR {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gR + 1
dr:
	gS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gS {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gS + 1
ds:
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto bg
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bg:
	aR = cL
	ao = cM
	gV = 2
	gW = b + 200
	goto dq
bh:
	hC = hB
	hD = 2031
	goto bD
bA:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cP = 0
	bA = m.Env.PyObject_VectorcallMethod(m, kr, b+200, int32(-2147483646), cP)
	a = m.M
	if bA == cP {
		hB = cP
		goto bh
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto o
aC:
	hw = 0
	kp = m.Env.PyList_Append(m, j, n)
	a = m.M
	if hw <= kp {
		goto o
	}
	hB = hw
	goto bh
bC:
	hz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hz {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hz + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = j
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		cQ = bB
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
	ks = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cQ = ks
du:
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bL = j
	bM = cQ
	bN = n
	bO = u
	goto ax
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, P, fr, ar, aP, aQ, bH, aR, bI, aS, bJ, aT, bK, aU, bL int32
	var aV, bM, aW, bN, aX, bO, aY, bP, aZ, bQ, a0, fs, ft, bR, fu, as int32
	var bS, Q, bT, fv, bU, fw, bV, R, bW, fx, bX, fy, bY, S, bZ, fz int32
	var b0, fA, b1, T, b2, fB, b3, fC, b4, U, b5, fD, b6, fE, b7, V int32
	var fF, a1, fG, a2, fH, a3, fI, a4, b8, a5, b9, a6, ca, a7, cb, a8 int32
	var cc, a9, cd, ba, ce, bb, cf, bc, cg, bd, ch, ci, fJ, at, cj, be int32
	var ck, fK, cl, fL, cm, bf, cn, fM, co, fN, cp, bg, cq, fO, cr, fP int32
	var cs, bh, ct, fQ, cu, fR, cv, bi, cw, fS, cx, fT, cy, Z, fU, cz int32
	var cA, fV, fW, fX, d, C, D, E, F, G, fY, fZ, h, c, cB, cC int32
	var f0, bj, f1, aa, cD, cE, f2, f3, f4, cF, n, f5, f6, bk, bl, cG int32
	var cH, cI, cJ, ab, W, cK, cL, au, cM, cN, cO, cP, cQ, cR, f7, ac int32
	var f8, f9, bm, ga, gb, gc, gd, cS, o, ge, gf, gg, gh, gi, bn, cT int32
	var cU, cV, cW, gj, bo, gk, ad, cX, cY, gl, gm, gn, cZ, gp, ae, gq int32
	var gr, bp, gs, gt, gu, gv, c0, p, gw, gx, gy, gz, gA, bq, c1, c2 int32
	var c3, c4, gB, br, gC, af, c5, c6, gD, gE, gF, c7, gG, ag, gH, gI int32
	var bs, gJ, gK, gL, gM, c8, q, gN, gO, gP, gQ, gR, bt, c9, da, db int32
	var dc, dd, gS, gT, av, de, df, dg, dh, bu, di, aw, gU, ah, gV, gW int32
	var bv, gX, gY, gZ, g0, dj, r, g1, g2, g3, g4, g5, bw, dk, dl, dm int32
	var g6, g7, g8, dn, do, dp, ai, dq, g9, dr, ha, ds, hb, hc, i, hd int32
	var dt, he, du, bx, hf, hg, dv, hh, hi, hj, hk, dw, ax, dx, dy, dz int32
	var dA, s, t, dB, dC, u, hl, dD, hm, dE, hn, ho, v, dF, dG, hp int32
	var hq, by, bz, dH, dI, dJ, dK, X, H, dL, dM, hr, dN, hs, I, dO int32
	var k, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, ht, hu int32
	var ay, d2, d3, d4, d5, w, hv, d6, hw, d7, hx, hy, j, d8, d9, hz int32
	var ea, hA, eb, hB, hC, x, hD, ec, hE, ed, hF, hG, y, ee, ef, hH int32
	var hI, az, J, eg, eh, ei, ej, hJ, ek, bA, hK, el, em, K, aj, ak int32
	var en, eo, l, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, hL int32
	var hM, aA, eB, eC, eD, eE, aB, aC, g, eF, hN, hO, aD, eG, eH, eI int32
	var eJ, hP, hQ, hR, eK, hS, bB, hT, al, eL, eM, hU, hV, hW, eN, z int32
	var hX, hY, bC, bD, eO, eP, eQ, eR, Y, eS, am, eT, aE, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aF, an, ao, aG, e7, e8 int32
	var aH, aI, aJ, L, N, O, e9, fa, A, B, fb, fc, fd, fe, e, f int32
	var ff, ap, bE, fg, fh, bF, aK, fi, fj, fk, aL, aM, hZ, h0, h1, aN int32
	var bG, aO, fl, fm, fn, fo, fp int32
	var aq, h2, h3, h4, h5, h6 int64
	_, _, _ = fU, fX, h1
	fq = m.G0
	b = fq - 160
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	h2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == 0 {
		goto A
	}
	ar = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < ar {
		aN = ar
		goto m
	}
	if aP == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 9984
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 29060
	fU = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aP
	}
	cz = Z + 7696
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if l2 < 4 {
		goto aR
	}
	cA = 10
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, Z+106803, b)
	a = m.M
	aN = 0
m:
	bG = aN
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(b+112+bG)))
	if aO == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	fn = bG + 4
	if fn != 40 {
		bG = fn
		goto aT
	}
	fo = m.G1
	Fn1659(m, fo+9963, 220, fo+2352)
	a = m.M
	fp = 0
aU:
	m.G0 = b + 160
	return fp
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 9984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 29060
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, aM+106803, b+32)
	a = m.M
	aN = ar
	goto m
c:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[38])))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[39])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if aa == 0 {
		goto aW
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		n = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
	n = aa
L:
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aX
	}
	ab = n
	W = 0
	cK = b + 64 | 4
	cL = -2147483644
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	au = Fn1658(m, ab, cK, cL)
	a = m.M
	if W == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	if au != 0 {
		goto aZ
	}
	e = c
	f = 223
a:
	ff = m.G1
	Fn1659(m, ff+9963, f, ff+2352)
	a = m.M
	ap = e
	bE = 0
N:
	fg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	bF = 0
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(b+112+bF)))
	if aK == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	fk = bF + 4
	if fk != 40 {
		bF = fk
		goto a0
	}
	fp = bE
	goto aU
A:
	switch l2 + -4 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	case 6:
		goto a1
	default:
		goto aO
	}
B:
	a0 = 0
	fs = m.G1
	ft = Fn1705(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aP, fs+9984, a0)
	a = m.M
	if ft < a0 {
		aN = ar
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bR != 0 {
		Q = bR
		goto a2
	}
	fu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[37])))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	Q = as
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bT != 0 {
		R = bT
		goto a4
	}
	fv = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bU {
		goto a5
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bU + 1
a5:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	R = bV
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		S = bW
		goto a6
	}
	fx = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < bX {
		goto a7
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = bX + 1
a7:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	S = bY
a6:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		T = bZ
		goto a8
	}
	fz = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b0 {
		goto a9
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b0 + 1
a9:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	T = b1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		U = b2
		goto ba
	}
	fB = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b3 {
		goto bb
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b3 + 1
bb:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b4
	U = b4
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b5 != 0 {
		V = b5
		goto bc
	}
	fD = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b6 {
		goto bd
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = b6 + 1
bd:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	V = b7
bc:
	if 3 < uint32(l2) {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fF != 0 {
		goto be
	}
	aL = l2
	goto f
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto B
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	goto C
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	goto D
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	goto E
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto F
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto G
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto H
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto J
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	goto K
be:
	a1 = l2 + 1
	if a1 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+112+a1<<2)))
	if fG == 0 {
		aL = a1
		goto f
	}
	a2 = l2 + 2
	if a2 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b+112+a2<<2)))
	if fH == 0 {
		aL = a2
		goto f
	}
	a3 = l2 + 3
	if a3 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b+112+a3<<2)))
	if fI == 0 {
		aL = a3
		goto f
	}
	d = Q
	C = V
	D = R
	E = S
	F = T
	G = U
	goto c
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ch {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		be = ci
		goto bt
	}
	fJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[37])))
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	be = at
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ck != 0 {
		bf = ck
		goto bv
	}
	fK = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cl {
		goto bw
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cl + 1
bw:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	bf = cm
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cn != 0 {
		bg = cn
		goto bx
	}
	fM = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < co {
		goto by
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = co + 1
by:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	bg = cp
bx:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq != 0 {
		bh = cq
		goto bz
	}
	fO = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cr {
		goto bA
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cr + 1
bA:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	bh = cs
bz:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ct != 0 {
		bi = ct
		goto bB
	}
	fQ = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cu {
		goto bC
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cu + 1
bC:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	bi = cv
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cw != 0 {
		d = be
		C = cw
		D = bf
		E = bg
		F = bh
		G = bi
		goto c
	}
	fS = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cx {
		goto bD
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cx + 1
bD:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cy
	d = be
	C = cy
	D = bf
	E = bg
	F = bh
	G = bi
	goto c
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	goto P
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	goto Q
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cb {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cb + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	goto R
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ca {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ca + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	goto S
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b9 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	goto T
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	goto U
aP:
	cz = Z + 8377
	goto aQ
aR:
	cA = 4
	goto aS
aW:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto V
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cE, f3)
	a = m.M
	if f4 != 0 {
		goto bK
	}
	e = c
	f = 223
	goto a
V:
	cF = Fn1665(m, bj)
	a = m.M
	if cF != 0 {
		n = cF
		goto L
	}
	e = c
	f = 223
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aX:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cG + 1
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cH + 1
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ab = bk
	W = bl
	cK = b + 64
	cL = 5
	goto aY
aZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[37])))
	f8 = m.G5
	if ac != f8 {
		goto bN
	}
	f9 = m.G5
	if d != f9 {
		goto g
	}
q:
	cW = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[38])))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[40])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ad == 0 {
		goto bO
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		w = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
	w = ad
Y:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[41])))
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bP
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	j = hx
bQ:
	if j != 0 {
		goto bR
	}
	e5 = w
	e6 = 0
bS:
	aF = e5
	an = 225
	ao = e6
bT:
	aG = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	if ao != 0 {
		L = aG
		N = an
		O = ao
		goto e
	}
	A = aG
	B = an
h:
	if A == 0 {
		e = c
		f = B
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		e = c
		f = B
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		e = c
		f = B
		goto a
	}
	fd = A
	fe = B
bU:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	e = c
	f = fe
	goto a
e:
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		A = L
		B = N
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fa
	if fa != 0 {
		A = L
		B = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = L
	B = N
	goto h
r:
	if aJ == 0 {
		A = aH
		B = aI
		goto h
	}
	L = aH
	N = aI
	O = aJ
	goto e
s:
	e = g
	f = 239
	goto a
bV:
	L = y
	N = 225
	O = j
	goto e
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = y
	N = 225
	O = az
	goto e
b:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aD = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if aD != 0 {
		goto bY
	}
	e = g
	f = 237
	goto a
i:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	g = aC
	goto b
bZ:
	gp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[43])))
	gq = m.G5
	if ae != gq {
		goto b0
	}
	gr = m.G5
	if d != gr {
		goto j
	}
t:
	c4 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[38])))
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[40])))
	gC = *(*int32)(unsafe.Add(a, uint32(br)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gB, br, gC)
	a = m.M
	if af == 0 {
		goto b1
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c5 {
		u = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c5 + 1
	u = af
ab:
	hl = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[44])))
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dE == 0 {
		goto b2
	}
	hn = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, u, dD)
	a = m.M
	v = hn
b3:
	if v != 0 {
		goto b4
	}
	aF = u
	an = 231
	ao = 0
	goto bT
ac:
	if cV == 0 {
		goto bZ
	}
	goto q
g:
	cS = 224
	o = m.Env.PyObject_RichCompare(m, d, ac, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = cS
		goto a
	}
	ge = m.G26
	if o == ge {
		goto ad
	}
	gf = m.G14
	if o == gf {
		goto ad
	}
	gg = m.G5
	if o != gg {
		goto b5
	}
ad:
	gh = m.G26
	bn = base.B2i32(o == gh)
b6:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	if bn < 0 {
		e = c
		f = cS
		goto a
	}
	cV = bn
	goto ac
bN:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G25
	if bm == ga {
		goto g
	}
	gb = m.G27
	if bm != gb {
		goto b7
	}
	if d == ac {
		goto q
	}
	goto g
b7:
	gc = m.G33
	if bm != gc {
		goto g
	}
	if d == ac {
		goto q
	}
	gd = m.Env.PyUnicode_Equal(m, d, ac)
	a = m.M
	cV = base.B2i32(gd != 0)
	goto ac
b5:
	gi = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bn = gi
	goto b6
bO:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	gl = m.G20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cY, gm)
	a = m.M
	if gn != 0 {
		goto b8
	}
	e = c
	f = 225
	goto a
af:
	cZ = Fn1665(m, bo)
	a = m.M
	if cZ != 0 {
		w = cZ
		goto Y
	}
	e = c
	f = 225
	goto a
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
b9:
	gG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[45])))
	gH = m.G5
	if ag != gH {
		goto ca
	}
	gI = m.G5
	if d != gI {
		goto k
	}
u:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cb:
	dd = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gT, b+64, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if av != 0 {
		goto cc
	}
	e = c
	f = 234
	goto a
ah:
	if c3 == 0 {
		goto b9
	}
	goto t
j:
	c0 = 227
	p = m.Env.PyObject_RichCompare(m, d, ae, int32(2))
	a = m.M
	if p == 0 {
		e = c
		f = c0
		goto a
	}
	gw = m.G26
	if p == gw {
		goto ai
	}
	gx = m.G14
	if p == gx {
		goto ai
	}
	gy = m.G5
	if p != gy {
		goto cd
	}
ai:
	gz = m.G26
	bq = base.B2i32(p == gz)
ce:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	if bq < 0 {
		e = c
		f = c0
		goto a
	}
	c3 = bq
	goto ah
b0:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G25
	if bp == gs {
		goto j
	}
	gt = m.G27
	if bp != gt {
		goto cf
	}
	if d == ae {
		goto t
	}
	goto j
cf:
	gu = m.G33
	if bp != gu {
		goto j
	}
	if d == ae {
		goto t
	}
	gv = m.Env.PyUnicode_Equal(m, d, ae)
	a = m.M
	c3 = base.B2i32(gv != 0)
	goto ah
cd:
	gA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bq = gA
	goto ce
b1:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ak
	}
	gD = m.G20
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c6, gE)
	a = m.M
	if gF != 0 {
		goto cg
	}
	e = c
	f = 231
	goto a
ak:
	c7 = Fn1665(m, br)
	a = m.M
	if c7 != 0 {
		u = c7
		goto ab
	}
	e = c
	f = 231
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ch:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		aw = bu
		goto ci
	}
	di = bu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	aw = di
ci:
	gU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[48])))
	gV = m.G5
	if ah != gV {
		goto cj
	}
	gW = m.G5
	if d != gW {
		goto l
	}
	ai = aw
v:
	if 1073741823 < ai {
		goto w
	}
	dq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g9 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[47])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if ds == 0 {
		goto ck
	}
	hb = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, c, dr)
	a = m.M
	i = hb
cl:
	if i != 0 {
		goto cm
	}
	e = c
	f = 236
	goto a
al:
	if db == 0 {
		goto ch
	}
	goto u
k:
	c8 = 233
	q = m.Env.PyObject_RichCompare(m, d, ag, int32(2))
	a = m.M
	if q == 0 {
		e = c
		f = c8
		goto a
	}
	gN = m.G26
	if q == gN {
		goto am
	}
	gO = m.G14
	if q == gO {
		goto am
	}
	gP = m.G5
	if q != gP {
		goto cn
	}
am:
	gQ = m.G26
	bt = base.B2i32(q == gQ)
co:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if bt < 0 {
		e = c
		f = c8
		goto a
	}
	db = bt
	goto al
ca:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gJ = m.G25
	if bs == gJ {
		goto k
	}
	gK = m.G27
	if bs != gK {
		goto cp
	}
	if d == ag {
		goto u
	}
	goto k
cp:
	gL = m.G33
	if bs != gL {
		goto k
	}
	if d == ag {
		goto u
	}
	gM = m.Env.PyUnicode_Equal(m, d, ag)
	a = m.M
	db = base.B2i32(gM != 0)
	goto al
cn:
	gR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bt = gR
	goto co
cc:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		g = av
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh == 0 {
		aB = c
		aC = av
		goto i
	}
	g = av
	goto b
d:
	dB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dB {
		e = c
		f = t
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dC
	if dC == 0 {
		fd = s
		fe = t
		goto bU
	}
	e = c
	f = t
	goto a
ao:
	if dm == 0 {
		goto cq
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = g6
	goto v
l:
	dj = 235
	r = m.Env.PyObject_RichCompare(m, d, ah, int32(2))
	a = m.M
	if r != 0 {
		goto cr
	}
	s = d
	t = dj
	goto d
cj:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G25
	if bv == gX {
		goto l
	}
	gY = m.G27
	if bv != gY {
		goto cs
	}
	if d == ah {
		ai = aw
		goto v
	}
	goto l
cs:
	gZ = m.G33
	if bv != gZ {
		goto l
	}
	if d == ah {
		ai = aw
		goto v
	}
	g0 = m.Env.PyUnicode_Equal(m, d, ah)
	a = m.M
	dm = base.B2i32(g0 != 0)
	goto ao
cr:
	g1 = m.G26
	if r == g1 {
		goto ap
	}
	g2 = m.G14
	if r == g2 {
		goto ap
	}
	g3 = m.G5
	if r != g3 {
		goto ct
	}
ap:
	g4 = m.G26
	bw = base.B2i32(r == g4)
cu:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	if 0 <= bw {
		dm = bw
		goto ao
	}
	s = d
	t = dj
	goto d
ct:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = g5
	goto cu
cq:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[49])))
	dn = Fn1724(m, d, g8)
	a = m.M
	if !(0 <= dn) {
		s = d
		t = 235
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	if dn != 0 {
		goto w
	}
	g = c
	goto b
ck:
	hc = m.Env.PyObject_GetAttr(m, c, dr)
	a = m.M
	i = hc
	goto cl
cm:
	hd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[50])))
	he = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if du == 0 {
		goto cv
	}
	bx = 236
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+14034)
	a = m.M
	if hg != 0 {
		s = i
		t = bx
		goto d
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		ax = dv
		goto as
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		s = i
		t = bx
		goto d
	}
	hi = m.G1
	hj = m.G24
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+53319)
	a = m.M
	s = i
	t = bx
	goto d
as:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		g = ax
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		g = ax
		goto b
	}
	aB = c
	aC = ax
	goto i
cv:
	dw = m.Env.PyObject_Call(m, i, dt, int32(0))
	a = m.M
	if dw != 0 {
		ax = dw
		goto as
	}
	s = i
	t = 236
	goto d
b2:
	ho = m.Env.PyObject_GetAttr(m, u, dD)
	a = m.M
	v = ho
	goto b3
b4:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	hp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hq = m.G32
	if hp == hq {
		goto cw
	}
	X = v
	H = 0
	dL = b + 64 | 4
	dM = -2147483647
cx:
	hr = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hr
	dN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	hs = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[51])))
	if I == 0 {
		dW = X
		dX = H
		goto cy
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
cz:
	k = m.Env.PyObject_Vectorcall(m, X, dL, dM, I)
	a = m.M
	if H == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if k != 0 {
		goto cA
	}
	dV = 0
	dW = dV
	dX = dV
cy:
	aH = dW
	aI = 231
	aJ = dX
	goto r
cw:
	by = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dH {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dH + 1
cB:
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dI {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dI + 1
cC:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	X = by
	H = bz
	dL = b + 64
	dM = 2
	goto cx
cA:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 + 1
cD:
	d1 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ay = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if ay == 0 {
		e = k
		f = 232
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		g = ay
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 == 0 {
		aB = k
		aC = ay
		goto i
	}
	g = ay
	goto b
bP:
	hy = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	j = hy
	goto bQ
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aA
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hz = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[52])))
	hA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eb == 0 {
		goto cE
	}
	hB = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	x = hB
cF:
	if x != 0 {
		goto cG
	}
	L = 0
	N = 225
	O = j
	goto e
cE:
	hC = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	x = hC
	goto cF
cG:
	hD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[53])))
	hE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ed == 0 {
		goto cH
	}
	hF = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, x, ec)
	a = m.M
	y = hF
cI:
	if y == 0 {
		e5 = x
		e6 = j
		goto bS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	hH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hI = m.G32
	if hH != hI {
		goto cJ
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eg + 1
cK:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eh + 1
cL:
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto aC
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ej
	if ej != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	hJ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[54])))
	if ek == 0 {
		goto bW
	}
	em = b + 64
	K = ek
	aj = az
	ak = J
	en = 2
cM:
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eo {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eo + 1
cN:
	l = m.Env.PyObject_Vectorcall(m, aj, em, en, K)
	a = m.M
	if ak == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aE
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto aF
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	if l != 0 {
		goto cO
	}
	e = c
	f = 225
	goto a
cH:
	hG = m.Env.PyObject_GetAttr(m, x, ec)
	a = m.M
	y = hG
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[54])))
	if el == bA {
		goto bV
	}
	em = b + 68
	K = el
	aj = j
	ak = bA
	en = -2147483647
	goto cM
cO:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ez + 1
cP:
	eA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aA = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto aH
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	if aA == 0 {
		e = l
		f = 226
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		g = aA
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		g = aA
		goto b
	}
	aB = l
	aC = aA
	goto i
bY:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[55])))
	hR = m.Env.PyObject_SetItem(m, h, hQ, d)
	a = m.M
	if !(0 <= hR) {
		e = g
		f = 238
		goto a
	}
	eK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[38])))
	bB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[56])))
	hT = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bB, hT)
	a = m.M
	if al == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		z = al
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eL + 1
	z = al
aJ:
	hX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hY = m.G32
	if hX == hY {
		goto cR
	}
	Y = 0
	eS = b + 64 | 4
	am = z
	eT = -2147483643
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aE = Fn1658(m, am, eS, eT)
	a = m.M
	if Y == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto aK
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aK:
	if aE == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aL:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 <= 1073741823 {
		goto cT
	}
	ap = g
	bE = e0
	goto N
cQ:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto cU
	}
	hU = m.G20
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eM, hV)
	a = m.M
	if hW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eN = Fn1665(m, bB)
	a = m.M
	if eN == 0 {
		goto s
	}
	z = eN
	goto aJ
cR:
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eO + 1
cV:
	eP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eP {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eP + 1
cW:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto aM
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	Y = bD
	eS = b + 64
	am = bC
	eT = 6
	goto cS
cT:
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ap = g
	bE = e2
	goto N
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
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i0
	l6 = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu + 24898
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu + 107423
	jf = m.G16
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bu+106803, b+32)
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
	Fn3061(m, d4+24886, 149, d4+1860)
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
	Fn3061(m, iE+24886, az, iE+1860)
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
	ji = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[59])))
	cs = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[60])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[61])))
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
	Fn3061(m, iy+24886, cj, iy+1860)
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
	i2 = Fn3150(m, l3, l1+l2<<2, b+88, b+104, l2, co, i1+24898)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs + 24898
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs + 107423
	i6 = m.G16
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bs+106803, b+64)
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
	lR = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[59])))
	dE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[62])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[63])))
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
	Fn3061(m, im+24886, ik, im+1860)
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
	Fn3061(m, hO+34679, hN, hO+1860)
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
	lK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[64])))
	lL = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[65])))
	lM = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[66])))
	lN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[67])))
	lO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[68])))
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
	bw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[69])))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[70])))
	if eh < 1 {
		goto bM
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if jr == 28 {
		ei = m.G1
		ej = eh + -1
		*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[70]))) = ej
		ac = *(*int32)(unsafe.Add(a, uint32(ei+933412+ej<<2)+1392))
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
	jD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[59])))
	cy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[71])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	cC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[60])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[61])))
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
	jV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[59])))
	cG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[62])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[59])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[72])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[63])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[73])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fQ {
		bA = cM
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fQ + 1
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[73])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[59])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[74])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[75])))
	gi = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gi {
		gj = c0
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gi + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[75])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[77])))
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
	an = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[78])))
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
	lg = m.Env.PyErr_Format(m, lf, ld+107203, b)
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
	lB = m.Env.PyErr_Format(m, lA, ly+107203, b+16)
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
	cc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[79])))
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
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[79]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[80]))) = a3
	bt = 0
	if a3 != 0 {
		goto aD
	}
	c = 1
	d = bt
a:
	lg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[79])))
	if gQ == 0 {
		goto aE
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[80])))
	if d^1|base.B2i32(li == 0) != 0 {
		bs = gQ
		goto aF
	}
	ca = m.G1
	Fn4167(m, ca+4495, c, ca+843)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[79])))
	if gR == 0 {
		goto g
	}
	bs = gR
aF:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[79]))) = 0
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
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[79])))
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
	m.Env.PyErr_SetString(m, gZ, gX+99984)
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
	ch = m.Env.PyImport_AddModuleRef(m, cg+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[81]))) = ch
	if ch == 0 {
		c = 1
		d = bt
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[82]))) = cj
	if cj == 0 {
		c = 1
		d = bt
		goto a
	}
	ck = 0
	bu = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[81])))
	g2 = m.Env.PyObject_SetAttrString(m, g0, bu+88571, g1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw + 58132
	cm = b + 48
	g4 = m.Env.PyOS_snprintf(m, cm, int32(200), bw+79590, b+cl)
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
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[83]))) = cp
	if cp == 0 {
		c = 1
		d = co
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+107423, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[84]))) = cs
	if cs == 0 {
		c = 1
		d = cq
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+107423, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[85]))) = cv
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
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+313728+bz))))
	af = cx
	a4 = g8 | 65280
	L = bz + 1
aL:
	if a4&1 == 0 {
		goto aM
	}
	g9 = m.G1
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9+313728+L))))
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
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+313328+a8))))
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
	cA = hb + 313728 + L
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
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc+313728+L+2))))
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
	m.Env.PyErr_SetString(m, lf, ld+78094)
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
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[86]))) = cI
	if cI == 0 {
		goto h
	}
	hj = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, aE+8, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[87]))) = cJ
	if cJ == 0 {
		goto h
	}
	hk = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, aE+18, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[88]))) = cK
	if cK == 0 {
		goto h
	}
	hl = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, aE+28, int32(89))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[89]))) = cL
	if cL == 0 {
		goto h
	}
	hm = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, aE+117, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[90]))) = cM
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn+942820+bH)))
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
	*(*int32)(unsafe.Add(a, uint32(hh+942820+a8+140))) = ba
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
	*(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[91]))) = cS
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
	cV = Fn4153(m, 0, cU+766720, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[92]))) = cV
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
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[92])))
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
	c1 = Fn4153(m, cY, cZ+766808, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[93]))) = c1
	if c1 == c0 {
		goto a2
	}
	c2 = m.G1
	c3 = 0
	c4 = Fn4153(m, c3, c2+766828, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[94]))) = c4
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
	hA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[92])))
	c5 = 0
	c6 = Fn4153(m, hA, bJ+767408, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[95]))) = c6
	if c6 == c5 {
		goto m
	}
	c7 = m.G1
	bK = 0
	c8 = Fn4153(m, bK, c7+767428, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[96]))) = c8
	if c8 == bK {
		goto m
	}
	c9 = m.G1
	bL = 0
	da = Fn4153(m, bL, c9+767448, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[97]))) = da
	if da == bL {
		goto m
	}
	db = m.G1
	dc = 0
	dd = Fn4153(m, dc, db+767468, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[98]))) = dd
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[99])))
	if hD == 0 {
		goto a5
	}
	bM = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[79])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[100])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[101])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[79])))
	hL = m.Env.PyDict_SetItemString(m, bN, de+4500, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
a6:
	E = m.G1
	bO = m.G9
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104]))) = bO
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = E + 943344
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106]))) = E + 943276
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107]))) = E + 943244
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
	hS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	dg = 1
	hT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[109])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[92])))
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
	di = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[108])))
	ag = Fn4161(m, N, di)
	a = m.M
	if ag == 0 {
		p = dh
		q = N
		goto d
	}
	dj = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[80])))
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
	lq = *(*int64)(unsafe.Add(a, uint32(do)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lq
	dp = 2
	hY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[111])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[112])))
	bb = 2
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[110])))
	ah = Fn4161(m, A, ds)
	a = m.M
	if ah == 0 {
		p = bb
		q = A
		goto d
	}
	dt = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[80])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[80])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	dC = 1
	h6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[111])))
	O = Fn4160(m, h6, b+48, dC)
	a = m.M
	if O == 0 {
		c = 3
		d = dC
		goto a
	}
	dD = 3
	h7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[113])))
	aj = Fn4161(m, O, dE)
	a = m.M
	if aj == 0 {
		p = dD
		q = O
		goto d
	}
	dF = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[80])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	dL = 1
	ic = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[115])))
	P = Fn4160(m, ic, b+48, dL)
	a = m.M
	if P == 0 {
		c = 4
		d = dL
		goto a
	}
	dM = 4
	id = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[114])))
	ak = Fn4161(m, P, dN)
	a = m.M
	if ak == 0 {
		p = dM
		q = P
		goto d
	}
	dO = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[80])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ii
	aG = 1
	ij = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[117])))
	Q = Fn4160(m, ij, b+48, aG)
	a = m.M
	if Q == 0 {
		c = 5
		d = aG
		goto a
	}
	dU = 5
	ik = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[116])))
	al = Fn4161(m, Q, dV)
	a = m.M
	if al == 0 {
		p = dU
		q = Q
		goto d
	}
	dW = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[80])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[118])))
	am = Fn4160(m, ip, bc, bc)
	a = m.M
	if am == 0 {
		c = 7
		d = aG
		goto a
	}
	d1 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[80])))
	ir = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[119])))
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
	lr = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lr
	it = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[119])))
	s = Fn4160(m, iu, b+48, 3)
	a = m.M
	if s == 0 {
		c = 8
		d = aG
		goto a
	}
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[121])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[122])))
	an = 8
	d6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[80])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[80])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[80])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[125])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[124])))
	bd = 9
	ek = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[123])))
	ar = Fn4161(m, B, ek)
	a = m.M
	if ar == 0 {
		p = bd
		q = B
		goto d
	}
	el = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[80])))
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
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[80])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iN
	eu = 1
	iO = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[127])))
	R = Fn4160(m, iO, b+48, eu)
	a = m.M
	if R == 0 {
		c = 10
		d = eu
		goto a
	}
	ev = 10
	iP = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[126])))
	at = Fn4161(m, R, ew)
	a = m.M
	if at == 0 {
		p = ev
		q = R
		goto d
	}
	ex = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[80])))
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
	iT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	eD = 1
	iU = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[127])))
	S = Fn4160(m, iU, b+48, eD)
	a = m.M
	if S == 0 {
		c = 11
		d = eD
		goto a
	}
	eE = 11
	iV = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[128])))
	au = Fn4161(m, S, eF)
	a = m.M
	if au == 0 {
		p = eE
		q = S
		goto d
	}
	eG = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[80])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	j = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[127])))
	T = Fn4160(m, i0, b+48, j)
	a = m.M
	if T == 0 {
		c = 12
		d = j
		goto a
	}
	eM = 12
	i1 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[129])))
	av = Fn4161(m, T, eN)
	a = m.M
	if av == 0 {
		p = eM
		q = T
		goto d
	}
	eO = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[80])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[114])))
	aH = Fn4162(m, i6)
	a = m.M
	if aH == 0 {
		c = eT
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[130])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[80])))
	ja = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[130])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[131])))
	jd = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[132])))
	je = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[133])))
	U = Fn4164(m, jc, jd, je)
	a = m.M
	if U == 0 {
		c = 22
		d = j
		goto a
	}
	eZ = 22
	e0 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[131])))
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[83])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[80])))
	jj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[131])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[123])))
	aI = Fn4162(m, jm)
	a = m.M
	if aI == 0 {
		c = e8
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[134])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[80])))
	jq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[135])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[113])))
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
	ju = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[136])))
	jv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[137])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[138])))
	jy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[139])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[132])))
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[80])))
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[141])))
	W = Fn4166(m, aJ+766640, 8, jA, jB, jC, jD)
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
	jF = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[80])))
	jG = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[140])))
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
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[113])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[136])))
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[142])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[143])))
	jO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[120])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[138])))
	jR = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[139])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[144])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[132])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[80])))
	jW = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[145])))
	X = Fn4166(m, aL+766656, 8, jT, jU, jV, jW)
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
	jY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[80])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[144])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[146])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[132])))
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
	j3 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[147])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[148])))
	j5 = m.Env.PyDict_SetItem(m, K, j3, j4)
	a = m.M
	if j5 < fG {
		gu = fG
		goto ar
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[149])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[147])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[150])))
	kj = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[151])))
	kk = m.Env.PyDict_SetItem(m, G, ki, kj)
	a = m.M
	if kk < fP {
		b1 = fP
		goto r
	}
	fR = 0
	fS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[138])))
	km = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[152])))
	kn = m.Env.PyDict_SetItem(m, G, kl, km)
	a = m.M
	if kn < fR {
		b1 = fR
		goto r
	}
	bY = 0
	aN = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[153])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[132])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[80])))
	kr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[154])))
	H = Fn4166(m, aN+766672, bY, ko, kp, kq, kr)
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
	fT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[155])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[138])))
	kz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[121])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[156])))
	kC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	kD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[80])))
	kE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[157])))
	J = Fn4166(m, aP+766688, bZ, kB, kC, kD, kE)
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
	f0 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[158])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[146])))
	kM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[83])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[80])))
	kP = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[146])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[113])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[136])))
	kU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[142])))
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
	kW = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[159])))
	kX = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[146])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[138])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[139])))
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
	k2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[160])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[80])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	Z = Fn4166(m, aR+766704, 8, k2, k3, k4, k5)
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
	k7 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[80])))
	k8 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[160])))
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
	la = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[80])))
	lb = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[162])))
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
	jT = *(*int64)(unsafe.Add(a, uint32(hi)+uint32(_consts[163])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 24740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + 107423
	hr = m.G16
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aZ+106803, b)
	a = m.M
d:
	hg = m.G1
	Fn6255(m, hg+24708, 1832, hg+2714)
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
	Fn6255(m, g1+24708, ct, g1+2714)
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
	cG = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[164])))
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
	hk = Fn6687(m, l3, l1+l2<<2, b+56, bJ, b+52, l2, bH, hj+24740, bJ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 24740
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 107423
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aX+106803, b+32)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[165])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[166])))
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[167])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[168])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[169])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[170])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[164])))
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
	Fn6255(m, gk+24708, z, gk+2714)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[171])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[165])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[166])))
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
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[167])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[164])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[172])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[173])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[174])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[173])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[175])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[176])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[176])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[166])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[165])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[173])))
	b4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[177])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[176])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[178])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[164])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[179])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[180])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[173])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[175])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[181])))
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
	m.Env.PyErr_SetString(m, jE, jC+53319)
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
	m.Env.PyErr_SetString(m, jM, jK+53319)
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
func Fn9855(m *base.Module, l0 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[182])))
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
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[182]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[183]))) = H
	Q = 0
	if H != 0 {
		goto A
	}
	j = Q
	k = 1
b:
	oA = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[182])))
	if eY == 0 {
		goto B
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[183])))
	if j^1|base.B2i32(oC == 0) != 0 {
		P = eY
		goto C
	}
	ai = m.G1
	Fn9866(m, ai+53151, k, ai+3278)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[182])))
	if eZ == 0 {
		goto e
	}
	P = eZ
C:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[182]))) = 0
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[182])))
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
	m.Env.PyErr_SetString(m, e7, e5+104491)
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
	ap = m.Env.PyImport_AddModuleRef(m, ao+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[184]))) = ap
	if ap == 0 {
		j = Q
		k = 1
		goto b
	}
	aq = m.G1
	ar = m.Env.PyImport_AddModuleRef(m, aq+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185]))) = ar
	if ar == 0 {
		j = Q
		k = 1
		goto b
	}
	as = 0
	R = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	e9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
	fa = m.Env.PyObject_SetAttrString(m, e8, R+88571, e9)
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
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = T + 53156
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = T + 58132
	au = i + 48
	fc = m.Env.PyOS_snprintf(m, au, int32(200), T+79590, i+at)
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
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[186]))) = ax
	if ax == 0 {
		j = aw
		k = 1
		goto b
	}
	ay = 0
	az = m.G1
	aA = m.Env.PyBytes_FromStringAndSize(m, az+107423, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[187]))) = aA
	if aA == 0 {
		j = ay
		k = 1
		goto b
	}
	V = 0
	aB = m.G1
	aC = m.Env.PyUnicode_FromStringAndSize(m, aB+107423, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[188]))) = aC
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
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aD+522944+I))))
	aE = ff & 63
	aF = 0
	J = m.Env.PyUnicode_DecodeUTF8(m, aD+523312+X, aE, aF)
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
	*(*int32)(unsafe.Add(a, uint32(fh+993572+I+128))) = K
	aG = X + aE
	aH = Y + 1
	if aH != 90 {
		I = I + 4
		X = aG
		Y = aH
		goto H
	}
	aI = m.G1
	Z = aI + 523312 + aG
	aJ = m.Env.PyBytes_FromStringAndSize(m, Z, int32(231))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[189]))) = aJ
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
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[190]))) = aK
	if aK == 0 {
		j = z
		k = L
		goto b
	}
	fj = m.G1
	aL = m.Env.PyBytes_FromStringAndSize(m, Z+263, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[191]))) = aL
	if aL == 0 {
		j = z
		k = L
		goto b
	}
	aa = 128
I:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+993572+aa)))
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
	ab = fn + 524164
J:
	if 29 < uint32(A) {
		goto K
	}
	fo = m.G1
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo+524192+A))))
	ac = fp
i:
	ft = m.G1
	aN = m.Env.PyLong_FromLong(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft+993572+N+1020))) = aN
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
	aR = Fn9856(m, 0, aQ+866784, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[192]))) = aR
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
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[192])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr+524288+N+272)))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[193])))
	if fB == 0 {
		goto O
	}
	ad = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[182])))
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[194])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[195])))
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
	fH = m.Env.PyDict_GetItemString(m, ae, fG+53156)
	a = m.M
	if fH != 0 {
		goto P
	}
	aV = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[182])))
	fJ = m.Env.PyDict_SetItemString(m, ae, aV+53156, fI)
	a = m.M
	if fJ < 0 {
		goto d
	}
P:
	n = m.G1
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[196]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198]))) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199]))) = n + 994012
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200]))) = n + 993976
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201]))) = n + 993968
	fK = Fn9857(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	fL = Fn9858(m)
	a = m.M
	if fL < 0 {
		goto d
	}
	fM = Fn9859(m)
	a = m.M
	if fM < 0 {
		goto d
	}
	C = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[202])))
	aW = 0
	t = Fn9860(m, fO, aW, aW)
	a = m.M
	if t == 0 {
		j = C
		k = 5
		goto b
	}
	ag = 0
	aX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[183])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[203])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[205])))
	q = Fn9860(m, fT, i+48, 1)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[204])))
	u = Fn9861(m, q, fV)
	a = m.M
	if u == 0 {
		e = q
		c = a1
		d = ag
		goto a
	}
	a2 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[183])))
	fX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[206])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = f0
	v = Fn9862(m, i+48, 2)
	a = m.M
	if v == 0 {
		l = 9
		goto c
	}
	a8 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[183])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[209])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[210])))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	p = Fn9863(m, D+866736, f4, f5, f6, f7)
	a = m.M
	if p == 0 {
		l = 12
		goto c
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	f9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = ah
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
S:
	bd = 0
	be = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[183])))
	gb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[207])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[213])))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[214])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[215])))
	gh = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[216])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[217])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[218])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[219])))
	gn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[220])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[221])))
	gr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[222])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[223])))
	gu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[224])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[225])))
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[226])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[227])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[228])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[229])))
	gD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[230])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[231])))
	gG = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[232])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[233])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[234])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[235])))
	gM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[236])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[237])))
	gP = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[238])))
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
	gR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[239])))
	gS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[240])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[241])))
	gV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[242])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[243])))
	gY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[244])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[245])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[246])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[247])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[248])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[249])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[250])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[251])))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[252])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[253])))
	hd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[254])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[255])))
	hg = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[256])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[257])))
	hj = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[258])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[259])))
	hm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[260])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[261])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[262])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[263])))
	hs = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[264])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[265])))
	hv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[266])))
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
	hx = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[267])))
	hy = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[268])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[269])))
	hB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[270])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[271])))
	hE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[272])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[273])))
	hH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[274])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[275])))
	hK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[276])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[277])))
	hN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[278])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[279])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[280])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[183])))
	hT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[281])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[282])))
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
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[283])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[284])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[285])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[286])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[287])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[288])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[289])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[290])))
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
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[291])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[292])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[293])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[294])))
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
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[295])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[296])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[297])))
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
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[298])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[299])))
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
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[300])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[301])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[302])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[303])))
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[304])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[305])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[306])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[307])))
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[308])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[217])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[219])))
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[221])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[223])))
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[225])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[227])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[229])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[231])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[233])))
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
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[235])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[237])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[239])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[241])))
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[243])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[245])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[247])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[249])))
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
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[251])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[253])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[255])))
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
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[257])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[259])))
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
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[261])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[263])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[265])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[267])))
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[269])))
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
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[271])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[273])))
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[275])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[277])))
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[279])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[309])))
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[310])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[311])))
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
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[312])))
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[313])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[314])))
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[315])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[316])))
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[317])))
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
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[318])))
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[319])))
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
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[320])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[321])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[322])))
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
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[323])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[324])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[325])))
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
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[326])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[327])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[328])))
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
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[329])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[330])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[331])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[332])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[333])))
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
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[334])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[335])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[336])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[337])))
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
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[338])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[339])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[340])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[341])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[342])))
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
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[343])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[344])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[345])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[346])))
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
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[347])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[348])))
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[349])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[350])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[351])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[352])))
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
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[353])))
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[354])))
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
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[355])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[356])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[357])))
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
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[358])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[359])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[360])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[361])))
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
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[362])))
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
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[363])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[364])))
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[365])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[366])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[367])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[368])))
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
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[369])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[370])))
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
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[371])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[372])))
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
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[373])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[374])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[375])))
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
	n3 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[183])))
	n4 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[376])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[377])))
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	n8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[183])))
	n9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[378])))
	r = Fn9863(m, E+866752, n6, n7, n8, n9)
	a = m.M
	if r == 0 {
		l = 91
		goto c
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	ex = 0
	ey = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[183])))
	oc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[377])))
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
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[203])))
	o = Fn9864(m, of)
	a = m.M
	if o == 0 {
		l = F
		goto c
	}
	og = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[379])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = ol
	x = Fn9865(m, w, i+52, -2147483647)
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
	om = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[183])))
	on = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[381])))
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
	op = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	oq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
	or = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	os = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[382])))
	s = Fn9863(m, G+866768, op, oq, or, os)
	a = m.M
	if s == 0 {
		l = 122
		goto c
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	eK = 0
	eL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[183])))
	ov = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[208])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[183])))
	oy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[383])))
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
	m.Env.PyErr_SetString(m, oH, oF+53151)
	a = m.M
	goto e
D:
	e2 = 0
	goto E
}
