//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p35"
	"unsafe"
)

func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, g5, b, c, g6, g7, g8, cq, cr, cs, g9, bB, ha, ak, ct, cu int32
	var hb, hc, hd, he, bC, hf, hg, bD, cv, cw, bE, cx, cy, hh, hi, hj int32
	var hk, hl, hm, Y, cz, cA, hn, cB, cC, ho, hp, cD, hq, hr, w, hs int32
	var ht, aN, aO, cE, cF, cG, cH, cI, al, cJ, Z, cK, aa, cL, cM, cN int32
	var cO, hu, cP, cQ, cR, hv, aP, cS, cT, bF, cU, cV, H, cW, cX, hw int32
	var hx, am, cY, cZ, hy, c0, c1, bG, c2, hz, bH, hA, an, c3, c4, hB int32
	var hC, hD, hE, bI, hF, x, hG, hH, aQ, aR, c5, c6, c7, c8, c9, ao int32
	var da, ab, db, bJ, dc, dd, de, df, hI, hJ, dg, bK, hK, dh, hL, hM int32
	var i, hN, hO, hP, ap, di, aS, dj, hQ, hR, hS, dk, hT, aT, dl, dm int32
	var dn, do, I, dp, dq, hU, hV, aq, dr, ds, hW, dt, du, hX, bL, y int32
	var hY, dv, ar, dw, aU, dx, hZ, as, aV, at, J, dy, dz, h0, h1, au int32
	var dA, dB, dC, dD, dE, dF, bM, dG, dH, av, dI, dJ, dK, aW, dL, dM int32
	var dN, aX, dO, dP, bN, dQ, h2, bO, h3, aw, dR, aY, dS, dT, dU, h4 int32
	var h5, h6, h7, bP, h8, bQ, bR, bS, ax, h9, ia, ib, ic, dV, aZ, dW int32
	var K, id, ie, q, dX, ig, ih, ii, ij, dY, dZ, d0, d1, ik, a0, ay int32
	var il, a1, im, in, l, d2, d3, io, ip, iq, d4, a2, d5, bT, d6, d7 int32
	var d8, d9, ea, ir, is, n, eb, it, iu, iv, iw, ec, ed, ee, ef, ix int32
	var eg, bU, iy, eh, iz, iA, o, bV, ei, bW, iB, iC, z, ej, bX, ek int32
	var el, em, en, bY, iD, iE, a3, eo, ep, eq, er, es, iF, iG, iH, iI int32
	var a4, h, p, j, k, iJ, iK, iL, iM, iN, t, iO, iP, a5, a6, et int32
	var eu, ev, ew, ex, az, bZ, ey, iQ, iR, L, ez, N, eA, eB, eC, eD int32
	var eE, iS, iT, A, iU, iV, u, iW, iX, a7, b0, eF, eG, eH, eI, aA int32
	var b1, eJ, eK, aB, eL, eM, eN, eO, eP, eQ, eR, a8, eS, b2, eT, iY int32
	var aC, eU, eV, eW, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, b3 int32
	var eX, eY, ja, jb, a9, B, b4, b5, aD, eZ, e0, e1, ba, e2, e3, e4 int32
	var bb, e5, e6, e7, jc, e8, jd, e9, je, O, ac, b6, b7, bc, fa, b8 int32
	var b9, ca, aE, v, fb, fc, fd, fe, jf, jg, jh, ji, jj, cb, ff, fg int32
	var jk, cc, jl, jm, jn, jo, jp, fh, jq, jr, js, jt, P, fi, fj, fk int32
	var fl, fm, fn, cd, ju, jv, jw, ad, ce, cf, fo, bd, jx, be, bf, fp int32
	var fq, fr, fs, ft, fu, ae, bg, bh, jy, jz, bi, fv, fw, fx, fy, fz int32
	var fA, af, r, jA, jB, jC, jD, ag, jE, jF, jG, C, jH, jI, bj, bk int32
	var fB, fC, fD, fE, ah, aF, fF, fG, jJ, jK, Q, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, jL, jM, R, fP, fQ, S, jN, fR, fS, cg, jO, jP, jQ int32
	var jR, bl, jS, fT, fU, T, fV, fW, fX, bm, jT, fY, U, jU, bn, ch int32
	var fZ, f0, f1, f2, ai, aG, f3, f4, f5, aH, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, jV, ci, D, jW, gf, aI, gg, bo, gh, jX, aJ, aK, bp int32
	var V, gi, gj, jY, jZ, aj, gk, gl, gm, gn, gp, gq, cj, gr, gs, aL int32
	var gt, gu, gv, bq, gw, gx, gy, br, gz, gA, j0, bs, gB, gC, bt, bu int32
	var bv, bw, gD, ck, cl, cm, aM, bx, s, gE, gF, gG, gH, j1, j2, j3 int32
	var j4, j5, cn, gI, gJ, gK, j6, co, j7, cp, W, j8, gL, j9, gM, ka int32
	var kb, kc, gN, kd, ke, kf, kg, X, gO, gP, kh, gQ, gR, gS, gT, ki int32
	var kj, kk, gU, gV, kl, d, e, f, by, gW, gX, E, F, G, bz, gY int32
	var gZ, bA, g0, g1, km, kn, ko, g2 int32
	var g3, g4 int64
	_ = jz
	g = 0
	g5 = m.G0
	b = g5 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g6 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	default:
		g2 = g
	}
bb:
	m.G0 = b + 64
	return g2
e:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g2 = ko
	goto bb
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto e
d:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bz == 0 {
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gY {
		goto j
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gZ
	if gZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
j:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bA == 0 {
		goto k
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g0 {
		goto k
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g1
	if g1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
k:
	km = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if km == 0 {
		goto g
	}
	kn = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, kn+14406, F, G)
	a = m.M
	goto g
a:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by == 0 {
		E = d
		F = e
		G = f
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gW {
		E = d
		F = e
		G = f
		goto d
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gX
	if gX != 0 {
		E = d
		F = e
		G = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	E = d
	F = e
	G = f
	goto d
l:
	gU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gU {
		goto R
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gV
	if gV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kl = m.G1
	d = l1
	e = 360
	f = kl + 2329
	goto a
bc:
	kj = m.G4
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.Env.PyErr_SetObject(m, kk, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto l
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W == 0 {
		goto h
	}
	j8 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[0])))
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(j9)+64))
	if gM != 0 {
		goto bd
	}
	ka = m.Env.PyObject_Call(m, W, gL, int32(0))
	a = m.M
	X = ka
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	gO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kh = m.G1
	if X != 0 {
		goto be
	}
	d = l1
	e = 360
	f = kh + 2329
	goto a
m:
	bw = 0
	Fn3951(m, bw)
	a = m.M
	Fn3951(m, bw)
	a = m.M
	Fn3951(m, bw)
	a = m.M
	gD = m.G1
	Fn3995(m, gD+14304, 361, gD+2329)
	a = m.M
	Fn4208(m, l1, b+48, b+56, b+52)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aM == bw {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = Fn4030(m, bx, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	gE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gE {
		goto V
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gF
	if gF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gG {
		goto W
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gH
	if gH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	if s == 0 {
		goto n
	}
	j1 = m.G31
	if s == j1 {
		goto X
	}
	j2 = m.G30
	if s == j2 {
		goto X
	}
	j3 = m.G5
	if s != j3 {
		goto bf
	}
X:
	j4 = m.G31
	cn = base.B2i32(s == j4)
bg:
	gI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gI {
		goto Y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gJ
	if gJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gK
	if cn < gK {
		goto n
	}
	if cn != 0 {
		goto bh
	}
	j6 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4023(m, j6, ck, cl, cm)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
n:
	Fn4214(m, l1, bt, bv, bu)
	a = m.M
	j7 = m.G1
	d = l1
	e = 360
	f = j7 + 2329
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gB {
		goto o
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gC
	if gC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
Z:
	if aL == 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gt {
		goto p
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gu
	if gu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gv
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bq == gv {
		goto q
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gw {
		goto q
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gx
	if gx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if br == gy {
		goto r
	}
	gz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gz {
		goto r
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gA
	if gA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto S
aa:
	jH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jI = m.G43
	if jH == jI {
		goto bj
	}
	ah = 0
	aF = C
	fF = b + 4
	fG = -2147483648
bk:
	jJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	jK = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	if Q == 0 {
		goto bl
	}
	fH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fH {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fH + 1
bm:
	fI = m.Env.PyObject_Vectorcall(m, aF, fF, fG, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	if ah == 0 {
		goto s
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fJ {
		goto s
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fK
	if fK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		goto ab
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	fN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fN {
		goto ac
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fO
	if fO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if fI != 0 {
		goto bn
	}
bl:
	jL = m.G1
	d = l1
	e = 360
	f = jL + 2329
	goto a
c:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4214(m, r, jA, jB, jC)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3951(m, jD)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	jE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3951(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	jF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3951(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	jG = m.G1
	d = r
	e = 360
	f = jG + 2329
	goto a
t:
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fo)))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jx
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == 0 {
		goto u
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fp {
		goto u
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fq
	if fq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	if bf == 0 {
		goto v
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fr {
		goto v
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fs
	if fs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	if be == 0 {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ft {
		goto w
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fu
	if fu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bh == 0 {
		goto ad
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if jy == ae {
		goto ad
	}
	jz = m.Env.PyException_SetTraceback(m, bh, ae)
	a = m.M
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = bh
	if bi == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto z
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	d = ad
	e = ce
	f = cf
	goto a
bo:
	Fn3951(m, b8)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	Fn3951(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	Fn3951(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	ju = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4214(m, O, ju, jv, jw)
	a = m.M
	ad = O
	ce = b6
	cf = b7
	goto t
ae:
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fm {
		r = j
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fn
	if fn != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = j
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fi {
		goto af
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fj
	if fj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if P == 0 {
		r = a9
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fk {
		goto ag
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fl
	if fl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ad = a9
	ce = b4
	cf = b5
	goto t
bp:
	jo = m.G1
	jp = m.Env.Py_EnterRecursiveCall(m, jo+19374)
	a = m.M
	if jp != 0 {
		goto ah
	}
	fh = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, B, e8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fh != 0 {
		P = fh
		goto A
	}
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq != 0 {
		goto ah
	}
	jr = m.G1
	js = m.G12
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	m.Env.PyErr_SetString(m, jt, jr+55649)
	a = m.M
ah:
	P = 0
	goto A
B:
	bc = 0
	Fn3951(m, bc)
	a = m.M
	Fn3951(m, bc)
	a = m.M
	Fn3951(m, bc)
	a = m.M
	fa = m.G1
	Fn3995(m, fa+14304, 361, fa+2329)
	a = m.M
	Fn4208(m, O, b+52, b+48, b+56)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aE == bc {
		goto C
	}
	v = Fn4030(m, ac, aE)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto ai
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	fd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aj:
	if v == 0 {
		goto C
	}
	jf = m.G31
	if v == jf {
		goto ak
	}
	jg = m.G30
	if v == jg {
		goto ak
	}
	jh = m.G5
	if v != jh {
		goto bq
	}
ak:
	ji = m.G31
	cb = base.B2i32(v == ji)
br:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	if cb < 0 {
		goto C
	}
	if cb != 0 {
		goto bo
	}
	jk = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4023(m, jk, b8, b9, ca)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
C:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4214(m, O, jl, jm, jn)
	a = m.M
	r = O
	goto c
am:
	if aD == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ba == e1 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
E:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bb == e4 {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e5 {
		goto F
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e6
	if e6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	if B == e7 {
		ad = a9
		ce = b4
		cf = b5
		goto t
	}
	jc = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[0])))
	jd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jd)+64))
	if e9 != 0 {
		goto bp
	}
	je = m.Env.PyObject_Call(m, B, e8, int32(0))
	a = m.M
	P = je
	goto A
G:
	ax = 0
	Fn3951(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn3951(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3951(m, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ia = m.G70
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn4273(m, l1, ib)
	a = m.M
	if ic != 0 {
		goto bs
	}
	h = 349
	p = 0
b:
	Fn4214(m, l1, bQ, bR, bS)
	a = m.M
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3951(m, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	Fn3951(m, p)
	a = m.M
	Fn3951(m, k)
	a = m.M
	Fn3951(m, k)
	a = m.M
	Fn3951(m, k)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3951(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	iL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3951(m, iL)
	a = m.M
	Fn4277(m, j, b+40, b+28, b+24)
	a = m.M
	Fn4208(m, j, b+36, b+32, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[2])))
	t = Fn3985(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	if t == k {
		r = j
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iP = m.G43
	if iO == iP {
		goto bt
	}
	ex = b + 4
	az = t
	bZ = 0
	ey = -2147483648
bu:
	iQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	iR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	if L == 0 {
		r = j
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ez {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ez + 1
bv:
	N = m.Env.PyObject_Vectorcall(m, az, ex, ey, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	Fn3951(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto ao
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eD
	if eD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ao:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	if N == eE {
		r = j
		goto c
	}
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[3])))
	A = Fn4278(m, N, iT)
	a = m.M
	if A == 0 {
		r = j
		goto c
	}
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[4])))
	u = Fn4278(m, N, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	if u == 0 {
		goto ae
	}
	iW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iX = m.G43
	if iW == iX {
		goto bw
	}
	aA = u
	b1 = 0
	eJ = b + 4
	eK = -2147483648
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	aB = Fn3987(m, aA, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn3951(m, b1)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eL {
		goto ap
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eM
	if eM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	if aB == eN {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eO {
		goto aq
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eP
	if eP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	eQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eQ {
		goto ar
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eR
	if eR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn4213(m, j, b+20, b+16, b+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eS + 1
by:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	eT = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[5])))
	aC = m.Env.PyObject_VectorcallMethod(m, iY, b, int32(-2147483647), b2)
	a = m.M
	Fn3951(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	if aC != 0 {
		goto bz
	}
	O = j
	ac = A
	b6 = h
	b7 = eT + 2329
	goto B
bA:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto as
	}
	h4 = m.G11
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dU, h5)
	a = m.M
	if h6 != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h7 = m.G1
	E = l1
	F = 360
	G = h7 + 2329
	goto d
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
at:
	if av == 0 {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aW == dK {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
J:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dN
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aX == dN {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	dQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[6])))
	bO = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[2])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bO, h3)
	a = m.M
	if aw == bN {
		goto bA
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	C = aw
	goto aa
au:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cW + 1
bE:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	am = m.Env.PyObject_VectorcallMethod(m, hx, b, int32(-2147483647), cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hy = m.G1
	if am != 0 {
		goto bF
	}
	d = l1
	e = 344
	f = hy + 2329
	goto a
aw:
	hs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = m.G43
	if hs == ht {
		goto bG
	}
	cI = b + 4
	al = w
	cJ = -2147483648
	Z = 0
bH:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = Fn3987(m, al, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if Z == cK {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto ax
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hu = m.G1
	if aa != 0 {
		goto bI
	}
	d = l1
	e = 343
	f = hu + 2329
	goto a
bJ:
	cD = m.G1
	hq = m.G10
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.Env.PyErr_SetString(m, hr, cD+78268)
	a = m.M
	d = l1
	e = cq
	f = cD + 2329
	goto a
ba:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g4
	hk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g4
	hm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hm
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	ho = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hp
	if l2 != 0 {
		a9 = l1
		B = cB
		b4 = cz
		b5 = cA
		aD = cC
		goto am
	}
	O = l1
	ac = cB
	b6 = cz
	b7 = cA
	goto B
a9:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g3
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	if l2 != 0 {
		aL = bE
		goto Z
	}
	bt = bE
	bu = cy
	bv = cx
	goto m
a8:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	if l2 != 0 {
		av = bD
		goto at
	}
	bQ = bD
	bR = cw
	bS = cv
	goto G
a7:
	hg = m.G1
	if l2 != 0 {
		goto au
	}
	d = l1
	e = 343
	f = hg + 2329
	goto a
a6:
	g7 = m.G5
	if l2 == g7 {
		goto bK
	}
	g8 = m.G1
	cq = 341
	if l2 != 0 {
		goto bJ
	}
	d = l1
	e = cq
	f = g8 + 2329
	goto a
bK:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	cs = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[8])))
	ha = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bB, ha)
	a = m.M
	if ak == cr {
		goto bL
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	w = ak
	goto aw
bL:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto ay
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cu, hc)
	a = m.M
	if hd != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	he = m.G1
	d = l1
	e = 343
	f = he + 2329
	goto a
ay:
	bC = Fn3998(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hf = m.G1
	if bC != 0 {
		w = bC
		goto aw
	}
	d = l1
	e = 343
	f = hf + 2329
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bG:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cE + 1
bO:
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cF + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto az
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	cI = b
	al = aO
	cJ = 1
	Z = aN
	goto bH
bI:
	cP = Fn4229(m, l0, aa, b+60)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto aA
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hv = m.G1
	if cP == 1 {
		goto bQ
	}
	if cP != 0 {
		E = l1
		F = 343
		G = hv + 2329
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cU {
		goto aB
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = cV
	if cV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto au
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
bF:
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto aC
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c1
	if c1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aC:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	c2 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[6])))
	bH = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[9])))
	hA = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bH, hA)
	a = m.M
	if an == bG {
		goto bR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	x = an
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hH = m.G43
	if hG == hH {
		goto bU
	}
	c9 = b + 4
	ao = x
	da = -2147483648
	ab = 0
bV:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	bJ = Fn3987(m, ao, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	if ab == db {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto aD
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hI = m.G1
	if bJ != 0 {
		goto bW
	}
	d = l1
	e = 345
	f = hI + 2329
	goto a
bR:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aE
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, c4, hC)
	a = m.M
	if hD != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hE = m.G1
	d = l1
	e = 345
	f = hE + 2329
	goto a
aE:
	bI = Fn3998(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hF = m.G1
	if bI != 0 {
		x = bI
		goto bT
	}
	d = l1
	e = 345
	f = hF + 2329
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bU:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5 + 1
bY:
	c6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c6 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c6 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto aF
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	c9 = b
	ao = aR
	da = 1
	ab = aQ
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	hJ = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[10])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dh == 0 {
		goto b0
	}
	hL = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bK, dg)
	a = m.M
	i = hL
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	hN = m.G1
	if i != 0 {
		goto b2
	}
	E = l1
	F = 346
	G = hN + 2329
	goto d
b0:
	hM = m.Env.PyObject_GetAttr(m, bK, dg)
	a = m.M
	i = hM
	goto b1
b2:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hP = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hO != hP {
		goto b3
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if di <= aS {
		goto aG
	}
	if aS <= di>>1 {
		goto aG
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dj + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ+aS<<2))) = ap
i:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto aH
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp + 1
b5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aq = m.Env.PyObject_VectorcallMethod(m, hV, b, int32(-2147483647), dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dr {
		goto aI
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hW = m.G1
	if aq != 0 {
		goto b6
	}
	d = l1
	e = 347
	f = hW + 2329
	goto a
b3:
	dk = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aT = m.Env.PyObject_VectorcallMethod(m, hT, b, int32(-2147483646), int32(0))
	a = m.M
	if aT != 0 {
		goto b7
	}
	d = l1
	e = 346
	f = dk + 2329
	goto a
aG:
	hR = m.G1
	hS = m.Env.PyList_Append(m, i, ap)
	a = m.M
	if 0 <= hS {
		goto i
	}
	d = l1
	e = 346
	f = hR + 2329
	goto a
b7:
	dl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dl {
		goto i
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dm
	if dm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
b6:
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto aJ
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = hX
b8:
	y = *(*int32)(unsafe.Add(a, uint32(bL)))
	if y == 0 {
		goto b9
	}
	hY = m.G5
	if y != hY {
		goto ca
	}
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if dv != 0 {
		bL = dv
		goto b8
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = ar
	aV = ar
	at = ar
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dy + 1
cc:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	au = m.Env.PyObject_VectorcallMethod(m, h1, b, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto aK
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	if au == dC {
		bQ = as
		bR = aV
		bS = at
		goto G
	}
	dD = Fn4229(m, l0, au, b+60)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto aL
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if dD == 1 {
		goto bC
	}
	if dD != 0 {
		bQ = as
		bR = aV
		bS = at
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dG {
		goto aM
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dH
	if dH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	av = as
	goto at
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dw {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dw + 1
cd:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dx {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx + 1
ce:
	hZ = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	as = aU
	aV = y
	at = hZ
	goto cb
as:
	bP = Fn3998(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	h8 = m.G1
	if bP != 0 {
		C = bP
		goto aa
	}
	E = l1
	F = 360
	G = h8 + 2329
	goto d
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bs:
	dV = m.G1
	Fn3995(m, dV+14304, 349, dV+2329)
	a = m.M
	Fn4208(m, l1, b+56, b+52, b+48)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dW + 1
cf:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14])))
	q = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483647), K)
	a = m.M
	Fn3951(m, aZ)
	a = m.M
	dX = 351
	if q == K {
		h = dX
		p = K
		goto b
	}
	ig = m.G31
	if q == ig {
		goto aN
	}
	ih = m.G30
	if q == ih {
		goto aN
	}
	ii = m.G5
	if q != ii {
		goto cg
	}
aN:
	ij = m.G31
	dZ = base.B2i32(q == ij)
ch:
	d0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aO:
	ik = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[10])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	il = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dZ != 0 {
		goto ci
	}
	if a1 == 0 {
		goto cj
	}
	im = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ay, a0)
	a = m.M
	l = im
ck:
	d2 = 352
	if l == 0 {
		h = d2
		p = K
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d3 + 1
cl:
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = io
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d4 = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, iq, b, int32(-2147483646), d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto O
	}
	bT = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		d7 = bT
		goto cm
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6
cm:
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if a2 == 0 {
		h = d2
		p = d4
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d9 {
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ea
	if ea == 0 {
		es = a2
		goto aP
	}
f:
	iF = m.Env.PyThreadState_Get(m)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4023(m, iF, iG, iH, iI)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	h = 358
	p = a4
	goto b
cg:
	dY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto ch
	}
	h = dX
	p = q
	goto b
aP:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	goto f
ci:
	if a1 == 0 {
		goto cn
	}
	ir = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ay, a0)
	a = m.M
	n = ir
co:
	eb = 353
	if n == 0 {
		h = eb
		p = K
		goto b
	}
	it = m.G31
	if n == it {
		goto aQ
	}
	iu = m.G30
	if n == iu {
		goto aQ
	}
	iv = m.G5
	if n != iv {
		goto cp
	}
aQ:
	iw = m.G31
	ed = base.B2i32(n == iw)
cq:
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		goto aR
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ef
	if ef != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	if ed == 0 {
		goto f
	}
	ix = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[10])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if eh == 0 {
		goto cr
	}
	iz = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, bU, eg)
	a = m.M
	o = iz
cs:
	bV = 356
	if o == 0 {
		h = bV
		p = K
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ei {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ei + 1
ct:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	z = m.Env.PyObject_VectorcallMethod(m, iC, b, int32(-2147483647), bW)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ej {
		goto P
	}
	bX = ej + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		el = bX
		goto cu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto P
	}
	el = ek
cu:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = em
	if em != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if z == 0 {
		h = bV
		p = bW
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = en + 1
cv:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[17])))
	a3 = m.Env.PyObject_VectorcallMethod(m, iE, b, int32(-2147483647), bY)
	a = m.M
	Fn3951(m, z)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		goto aS
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aS:
	if a3 == 0 {
		h = bV
		p = bY
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eq {
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = er
	if er != 0 {
		goto f
	}
	es = a3
	goto aP
cj:
	in = m.Env.PyObject_GetAttr(m, ay, a0)
	a = m.M
	l = in
	goto ck
cn:
	is = m.Env.PyObject_GetAttr(m, ay, a0)
	a = m.M
	n = is
	goto co
cp:
	ec = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ec {
		ed = ec
		goto cq
	}
	h = eb
	p = n
	goto b
cr:
	iA = m.Env.PyObject_GetAttr(m, bU, eg)
	a = m.M
	o = iA
	goto cs
bt:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = et + 1
cw:
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eu {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eu + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	ex = b
	az = a6
	bZ = a5
	ey = 1
	goto bu
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eF + 1
cy:
	eG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eG {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eG + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto aU
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aU:
	aA = a7
	b1 = b0
	eJ = b
	eK = 1
	goto bx
bz:
	eU = Fn4229(m, l0, aC, b+60)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iZ = m.G1
	if eU == 1 {
		goto cA
	}
	if eU != 0 {
		O = j
		ac = A
		b6 = h
		b7 = iZ + 2329
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eX {
		goto aW
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eY
	if eY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = j
	B = A
	b4 = h
	b5 = ja + 2329
	aD = jb
	goto am
cA:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i6
	i7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i7 + 2329
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i9
	Fn4016(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
bq:
	jj = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cb = jj
	goto br
bj:
	bj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fB + 1
cB:
	fC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fC {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fC + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	fD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fD {
		goto aX
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fE
	if fE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	ah = bj
	aF = bk
	fF = b
	fG = 1
	goto bk
bn:
	jM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[3])))
	S = m.Env.X_PyType_Lookup(m, fP, fQ)
	a = m.M
	if S == 0 {
		goto cD
	}
	jN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(jN)+136))
	if fR != 0 {
		goto cE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fS + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	bl = S
cG:
	jS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[4])))
	T = m.Env.X_PyType_Lookup(m, fT, fU)
	a = m.M
	if T == 0 {
		goto bc
	}
	fV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+136))
	if fW != 0 {
		goto cH
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fX + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	fY = fV
	U = T
cJ:
	jU = m.G43
	if fY == jU {
		goto cK
	}
	ai = 0
	aG = U
	f3 = b + 4
	f4 = -2147483648
cL:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aH = Fn3987(m, aG, f3, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if ai == f5 {
		goto Q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f6 {
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f7
	if f7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	f8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f8 {
		goto aY
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f9
	if f9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aY:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	if aH == ga {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gb {
		goto aZ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gc
	if gc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	gd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gd {
		goto a0
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ge
	if ge != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ci = jV
cM:
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	if D == 0 {
		goto cN
	}
	jW = m.G5
	if D != jW {
		goto cO
	}
cN:
	gf = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gf != 0 {
		ci = gf
		goto cM
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	aJ = aI
	aK = aI
	bp = aI
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	gi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gi + 1
cQ:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gj
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	aj = m.Env.PyObject_VectorcallMethod(m, jZ, b, int32(-2147483647), gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	gk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a1:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gm
	if aj == gm {
		bt = aJ
		bu = aK
		bv = bp
		goto m
	}
	gn = Fn4229(m, l0, aj, b+60)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if gn == 1 {
		goto bi
	}
	if gn != 0 {
		bt = aJ
		bu = aK
		bv = bp
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aL = aJ
	goto Z
cD:
	jP = m.G4
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.Env.PyErr_SetObject(m, jQ, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	jR = m.G1
	d = l1
	e = 360
	f = jR + 2329
	goto a
cE:
	cg = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, S, R, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	jO = m.G1
	if cg != 0 {
		bl = cg
		goto cG
	}
	d = l1
	e = 360
	f = jO + 2329
	goto a
cH:
	bm = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, T, R, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	if bm == 0 {
		goto l
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fY = jT
	U = bm
	goto cJ
cK:
	bn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fZ + 1
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0 + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f1 {
		goto a4
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f2
	if f2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	ai = ch
	aG = bn
	f3 = b
	f4 = 1
	goto cL
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gg + 1
cT:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	gh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gh + 1
cU:
	jX = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aJ = bo
	aK = jX
	bp = D
	goto cP
bh:
	Fn3951(m, ck)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	Fn3951(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn3951(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	Fn4214(m, l1, bt, bv, bu)
	a = m.M
	goto S
bf:
	j5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	cn = j5
	goto bg
h:
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < gT {
		goto g
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = gT + 1
	goto g
bd:
	kb = m.G1
	kc = m.Env.Py_EnterRecursiveCall(m, kb+19374)
	a = m.M
	if kc != 0 {
		goto a5
	}
	gN = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, W, gL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gN != 0 {
		X = gN
		goto T
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd != 0 {
		goto a5
	}
	ke = m.G1
	kf = m.G12
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	m.Env.PyErr_SetString(m, kg, ke+55649)
	a = m.M
a5:
	X = 0
	goto T
be:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gQ {
		goto h
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gR
	if gR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto h
}
func Fn9461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jO, b, dA, jP, bh, dB, cd, dC, ce, dD, cf, jQ, jR, cg, dE, ch int32
	var dF, bi, jS, jT, jU, ci, jV, jW, dG, cj, ck, dH, jX, dI, dJ, cl int32
	var aw, ax, jY, jZ, j0, j1, dK, d, c, z, j2, dL, j3, dM, j4, j5 int32
	var Y, j6, cm, dN, dO, j7, j, dP, cn, Z, j8, dQ, co, cp, aa, j9 int32
	var dR, cq, dS, cr, dT, ka, ab, A, B, dU, kb, kc, ay, dV, dW, dX int32
	var kd, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, bj, d8, ke, g, kf int32
	var ac, kg, q, kh, ki, kj, aU, cs, ct, d9, ea, cu, cv, eb, cw, kk int32
	var cx, ec, kl, ed, cy, ee, cz, cA, ef, eg, cB, eh, km, l, bk, kn int32
	var ko, ei, ej, ek, az, bl, bm, kp, kq, bn, el, em, en, eo, ep, eq int32
	var bo, kr, ks, er, kt, aA, es, bp, bq, ad, L, ku, et, kv, kw, kx int32
	var ky, kz, cC, kA, eu, ev, cD, kB, ew, cE, ex, kC, kD, cF, ey, cG int32
	var ez, kE, ae, n, k, kF, eA, kG, eB, eC, kH, kI, cH, eD, eE, kJ int32
	var kK, eF, eG, kL, kM, br, eH, eI, eJ, kN, eK, kO, eL, kP, kQ, eM int32
	var eN, kR, kS, bs, eO, eP, eQ, kT, eR, kU, eS, kV, cI, e, kW, kX int32
	var kY, eT, eU, eV, kZ, k0, f, eW, eX, k1, k2, eY, k3, eZ, k4, e0 int32
	var k5, k6, k7, e1, k8, e2, k9, e3, la, lb, aB, lc, ld, aV, e4, e5 int32
	var e6, e7, e8, e9, bt, cJ, fa, fb, af, ag, fc, le, lf, bu, fd, fe int32
	var ff, fg, fh, fi, fj, N, O, fk, fl, fm, fn, fo, fp, fq, P, Q int32
	var R, bv, r, s, F, bw, fr, lg, h, lh, ah, li, t, lj, lk, ll int32
	var aW, cK, cL, fs, ft, cM, cN, fu, cO, lm, cP, fv, ln, fw, cQ, fx int32
	var cR, cS, fy, fz, cT, fA, lo, o, bx, lp, lq, fB, fC, fD, aC, by int32
	var bz, lr, ls, bA, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, lt, ai, S, lu, fT, lv, lw, lx, ly, lz, cU, fU, cV int32
	var fV, lA, fW, cW, fX, lB, lC, cX, fY, G, fZ, aj, lD, cY, T, lE int32
	var f0, aX, f1, bB, f2, lF, aY, aD, aZ, f3, u, f4, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP, lQ, bC, f5, f6, f7, f8, f9, ga, gb, bD int32
	var gc, gd, cZ, ge, gf, H, c0, gg, lR, i, lS, ak, lT, v, lU, lV int32
	var lW, a0, c1, c2, gh, gi, c3, c4, gj, c5, lX, c6, gk, lY, gl, c7 int32
	var gm, c8, c9, gn, gp, da, gq, lZ, p, bE, l4, l5, gr, gs, gt, aE int32
	var bF, bG, l6, l7, bH, gu, gv, gw, gx, gy, gz, bI, gA, l8, al, am int32
	var U, l9, gB, ma, mb, mc, md, me, db, gC, gD, dc, mf, gE, dd, gF int32
	var mg, mh, de, bJ, mi, df, mj, a1, gG, gH, mk, ml, mm, gI, I, mn int32
	var gJ, mo, gK, mp, mq, J, gL, gM, gN, mr, ms, dg, dh, gO, gP, gQ int32
	var gR, aF, gS, an, gT, mt, gU, mu, ao, gV, bK, gW, gX, gY, gZ, g0 int32
	var g1, g2, mv, mw, mx, g3, g4, g5, g6, g7, g8, g9, my, di, mz, mA int32
	var mB, mC, mD, ha, hb, bL, hc, hd, he, bM, hf, hg, hh, bN, hi, hj int32
	var hk, bO, hl, hm, hn, ho, hp, hq, hr, aG, aH, hs, aI, aJ, dj, aK int32
	var aL, aM, aN, ht, bP, hu, hv, hw, hx, hy, hz, a2, bQ, bR, hA, hB int32
	var hC, bS, hD, hE, hF, bT, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var K, dk, mE, hQ, hR, dl, hS, a3, hT, dm, hU, hV, a4, a5, hW, hX int32
	var hY, bU, hZ, h0, h1, h2, h3, h4, aO, bV, bW, mF, mG, bX, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, ap int32
	var aq, ar, as, dn, V, in, bY, io, ip, iq, ir, mH, is, mI, it, iu int32
	var mJ, iv, do, iw, ix, dp, mK, dq, mL, a6, iy, iz, mM, mN, mO, iA int32
	var mP, dr, mQ, iB, iC, at, mR, iD, mS, iE, mT, mU, C, mV, iF, iG int32
	var iH, mW, mX, bZ, ds, iI, iJ, iK, iL, a7, au, iM, iN, mY, iO, mZ int32
	var W, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, m0, dt, iZ, i0, aP int32
	var m1, m2, m3, D, E, i1, i2, i3, w, x, y, i4, b0, i5, i6, i7 int32
	var i8, i9, ja, jb, b1, jc, jd, je, jf, jg, jh, ji, du, dv, dw, dx int32
	var dy, dz, a8, a9, aQ, ba, bb, bc, b2, jj, jk, jl, av, bd, jm, jn int32
	var jo, b3, jp, jq, b4, jr, js, b5, jt, ju, jv, jw, b6, jx, jy, b7 int32
	var jz, jA, m4, aR, aS, X, aT, jB, jC, jD, jE, b8, jF, jG, b9, jH int32
	var jI, be, ca, m5, m6, m7, cb, jJ, jK, cc, jL, jM, jN, bf, bg int32
	var m8 int64
	_, _, _, _, _, _ = jU, kq, ls, l7, mG, m7
	jO = m.G0
	b = jO - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dA = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jP
	m8 = *(*int64)(unsafe.Add(a, uint32(dA)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m8
	if l3 == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto k
	}
	if bh == 0 {
		goto aG
	}
	dB = l1 + l2<<2
	switch l2 {
	case 0:
		goto bx
	case 1:
		goto aH
	case 2:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 39831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 30434
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, bi+123345, b)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cc == 0 {
		goto w
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jL {
		goto w
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jM
	if jM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	jN = m.G1
	Fn8947(m, jN+39797, 1901, jN+967)
	a = m.M
	bf = 0
	bg = b
m:
	m.G0 = bg + 128
	return bf
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cb == 0 {
		goto l
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jJ {
		goto l
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jK
	if jK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca + 39831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca + 30434
	m5 = m.G10
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, ca+123345, b+32)
	a = m.M
	goto k
bA:
	be = aw + 2
	goto h
bB:
	be = aw + 3
	goto h
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	j2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[20])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if dM == z {
		goto bC
	}
	j4 = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	Y = j4
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	j6 = m.G1
	if Y != 0 {
		goto bE
	}
	cm = 0
	jl = cm
	av = b
	bd = cm
	jm = cm
	jn = j6 + 967
	jo = 1925
bF:
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+120))
	if b3 == 0 {
		goto x
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jp {
		goto x
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jq
	if jq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+116))
	if b4 == 0 {
		goto y
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jr {
		goto y
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = js
	if js != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if b5 == 0 {
		goto z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jt {
		goto z
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ju
	if ju != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
z:
	if bd == 0 {
		goto A
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jv {
		goto A
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jw
	if jw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+108))
	if b6 == 0 {
		goto B
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jx {
		goto B
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jy
	if jy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(av)+104))
	if b7 == 0 {
		goto C
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jz {
		goto C
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jA
	if jA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	m4 = m.G1
	Fn8947(m, m4+39797, jo, jn)
	a = m.M
	aR = 0
	aS = jl
	X = av
	aT = jm
aI:
	if aT == 0 {
		goto D
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jB {
		goto D
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jC
	if jC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	if aS == 0 {
		goto E
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jD {
		goto E
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jE
	if jE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if b8 == 0 {
		goto F
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jF {
		goto F
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG
	if jG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+60))
	if b9 == 0 {
		bf = aR
		bg = X
		goto m
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jH {
		bf = aR
		bg = X
		goto m
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jI
	if jI != 0 {
		bf = aR
		bg = X
		goto m
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bf = aR
	bg = X
	goto m
aJ:
	dG = (2 - l2) & 3
	if dG == 0 {
		cl = l2
		goto bG
	}
	cj = l2
	ck = b + 56 + l2<<2
	dH = dG
bH:
	jX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jX == 0 {
		be = cj
		goto h
	}
	dI = cj + 1
	dJ = dH + -1
	if dJ != 0 {
		cj = dI
		ck = ck + 4
		dH = dJ
		goto bH
	}
	cl = dI
bG:
	if uint32(l2+1) < 3 {
		goto n
	}
	aw = cl
	ax = b + 56 + cl<<2
bI:
	jY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if jY == 0 {
		be = aw
		goto h
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if jZ != 0 {
		goto bJ
	}
	be = aw + 1
	goto h
bx:
	ci = 0
	jV = m.G1
	jW = Fn9245(m, l3, dB, b+64, ci, b+56, l2, bh, jV+39831, ci)
	a = m.M
	if jW < ci {
		goto k
	}
	goto aJ
aG:
	if l2 != 2 {
		goto bz
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dE + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	goto n
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dD {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dD + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = 0
	jQ = m.G1
	jR = Fn9245(m, l3, dB, b+64, cf, b+56, l2, bh, jQ+39831, cf)
	a = m.M
	if jR < cf {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto aJ
by:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	goto aH
bJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if j0 == 0 {
		goto bA
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if j1 == 0 {
		goto bB
	}
	dK = aw + 4
	if dK != 2 {
		aw = dK
		ax = ax + 16
		goto bI
	}
	goto n
bC:
	j5 = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	Y = j5
	goto bD
bE:
	dN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dN {
		goto aK
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dO
	if dO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j7 = m.G5
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if Y == j7 {
		goto bO
	}
	cn = dP
bP:
	Z = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Z == 0 {
		goto bQ
	}
	j8 = m.G5
	if Z != j8 {
		goto bR
	}
bQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if dQ != 0 {
		cn = dQ
		goto bP
	}
	co = 0
	ae = co
	n = co
	k = co
bS:
	kF = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < eA {
		goto bT
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = eA + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
bU:
	eC = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cH = m.Env.PyObject_VectorcallMethod(m, kI, b+64, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto aL
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kJ = m.G5
	if cH != 0 {
		goto bV
	}
	P = 0
	Q = kJ
	R = 1939
f:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	r = P
	s = Q
	F = R
G:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	fr = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if fr == bw {
		h = bw
		goto bW
	}
	lg = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	h = lg
bW:
	lh = m.G74
	ah = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = m.G75
	if h == ah {
		goto H
	}
	t = *(*int32)(unsafe.Add(a, uint32(li)))
	if h == t {
		goto H
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+84))
	if -1 < lk {
		goto aM
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ll&64 == 0 {
		goto aM
	}
	if ah == 0 {
		goto bX
	}
	aW = 1
	if h == ah {
		o = aW
		goto a
	}
	if h == t {
		o = aW
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cK != 0 {
		goto bY
	}
	cL = h
bZ:
	if cL == 0 {
		goto b0
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if fs != ah {
		cL = fs
		goto bZ
	}
	o = aW
a:
	bx = o
I:
	fB = bx
b1:
	if fB == 0 {
		goto b2
	}
H:
	fC = m.G1
	Fn8947(m, fC+39797, F, fC+967)
	a = m.M
	Fn8948(m, j, b+124, b+116, b+120)
	a = m.M
	fD = m.Env.PyThreadState_Get(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bz == 0 {
		goto aN
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	if lr == aC {
		goto aN
	}
	ls = m.Env.PyException_SetTraceback(m, bz, aC)
	a = m.M
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(fD)+88))
	*(*int32)(unsafe.Add(a, uint32(fD)+88)) = bz
	if bA == 0 {
		goto J
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto J
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
J:
	if by == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
K:
	fI = 1955
	fJ = b + 120
	fK = b + 116
	fL = b + 124
	if aC == 0 {
		ap = fJ
		aq = fI
		ar = fK
		as = fL
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fM {
		ap = fJ
		aq = fI
		ar = fK
		as = fL
		goto g
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fN
	fO = b + 120
	fP = b + 116
	fQ = b + 124
	fR = 1955
	if fN == 0 {
		ii = fO
		ij = aC
		ik = fR
		il = fP
		im = fQ
		goto aO
	}
	ap = fO
	aq = fR
	ar = fP
	as = fQ
g:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = dn
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	*(*int32)(unsafe.Add(a, uint32(ap))) = dn
	V = aq
o:
	in = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ae
	if bY == 0 {
		goto L
	}
	io = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < io {
		goto L
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ip
	if ip != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	iq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iq {
		goto M
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ir
	if ir != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	mH = m.G1
	is = 0
	if n != 0 {
		goto b3
	}
	du = r
	dv = b
	dw = is
	dx = s
	dy = mH + 967
	dz = V
aP:
	a8 = dx
	a9 = du
	aQ = dv
	ba = dw
	bb = dy
	bc = dz
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)+124))
	if b2 == 0 {
		goto N
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jj {
		goto N
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jk
	if jk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
N:
	jl = a9
	av = aQ
	bd = ba
	jm = a8
	jn = bb
	jo = bc
	goto bF
aQ:
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	du = jc
	dv = jd
	dw = je
	dx = jf
	dy = jh
	dz = ji
	goto aP
e:
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = ab
	if b0 == 0 {
		goto O
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i5 {
		goto O
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i6
	if i6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
O:
	if A == 0 {
		goto P
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i7 {
		goto P
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i8
	if i8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	i9 = 0
	if B != 0 {
		goto b4
	}
	a8 = 0
	a9 = i9
	aQ = b
	ba = w
	bb = x
	bc = y
	goto p
d:
	i1 = m.G5
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < i2 {
		aR = i1
		aS = D
		X = b
		aT = E
		goto aI
	}
	i3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i3))) = i2 + 1
	aR = i3
	aS = D
	X = b
	aT = E
	goto aI
q:
	dp = m.G1
	Fn8947(m, dp+39797, bp, bq)
	a = m.M
	Fn8948(m, j, b+116, b+120, b+124)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[23])))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[24])))
	mL = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dq, mL)
	a = m.M
	if a6 == 0 {
		goto b5
	}
	iy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iy {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iy + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	at = a6
b7:
	mR = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[25])))
	mS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if iE == 0 {
		goto b8
	}
	mT = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, at, iD)
	a = m.M
	C = mT
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	mV = m.G1
	iF = 1934
	if C != 0 {
		goto ca
	}
	w = aA
	x = mV + 967
	y = iF
	goto e
bR:
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ey + 1
cb:
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ez {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ez + 1
cc:
	kE = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	ae = Z
	n = kE
	k = cG
	goto bS
bO:
	cp = dP
cd:
	aa = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aa == 0 {
		goto ce
	}
	j9 = m.G5
	if aa != j9 {
		goto cf
	}
ce:
	dR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if dR != 0 {
		cp = dR
		goto cd
	}
	cq = 0
	ab = cq
	A = cq
	B = cq
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, kc, b+64, int32(-2147483646), int32(0))
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto aR
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dX
	kd = m.G1
	if ay == dX {
		goto ci
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dY {
		goto aS
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dZ
	if dZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aS:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	if A == d0 {
		goto Q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if ab == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	d5 = 0
	if B == d5 {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	D = d5
	E = 0
	goto d
cf:
	dS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dS + 1
cj:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dT {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dT + 1
ck:
	ka = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	A = cr
	B = ka
	goto cg
ci:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if d8 == bj {
		g = bj
		goto cl
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	g = ke
cl:
	kf = m.G74
	ac = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = m.G75
	if g == ac {
		goto T
	}
	q = *(*int32)(unsafe.Add(a, uint32(kg)))
	if g == q {
		goto T
	}
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+84))
	if -1 < ki {
		goto aT
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kj&64 == 0 {
		goto aT
	}
	if ac == 0 {
		goto cm
	}
	aU = 1
	if g == ac {
		l = aU
		goto b
	}
	if g == q {
		l = aU
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cs != 0 {
		goto cn
	}
	ct = g
co:
	if ct == 0 {
		goto cp
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if d9 != ac {
		ct = d9
		goto co
	}
	l = aU
b:
	bk = l
U:
	ei = bk
cq:
	if ei == 0 {
		goto cr
	}
T:
	ej = m.G1
	Fn8947(m, ej+39797, 1927, ej+967)
	a = m.M
	Fn8948(m, j, b+124, b+120, b+116)
	a = m.M
	ek = m.Env.PyThreadState_Get(m)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto aU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if kp == az {
		goto aU
	}
	kq = m.Env.PyException_SetTraceback(m, bm, az)
	a = m.M
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(ek)+88))
	*(*int32)(unsafe.Add(a, uint32(ek)+88)) = bm
	if bn == 0 {
		goto V
	}
	el = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < el {
		goto V
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = em
	if em != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
V:
	if bl == 0 {
		goto W
	}
	en = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < en {
		goto W
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eo
	if eo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
W:
	if az == 0 {
		goto X
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
X:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	kr = m.G1
	w = bo
	x = kr + 967
	y = 1929
	goto e
cr:
	ks = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j)+88))
	kt = m.G70
	aA = 0
	es = 1927
	if er != 0 {
		goto cs
	}
	w = aA
	x = ks + 967
	y = es
	goto e
aT:
	kn = m.Env.PyErr_GivenExceptionMatches(m, g, ac)
	a = m.M
	if kn != 0 {
		goto T
	}
	ko = m.Env.PyErr_GivenExceptionMatches(m, g, q)
	a = m.M
	ei = ko
	goto cq
cm:
	ed = 1
	if g == q {
		l = ed
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= ee {
		goto cu
	}
	bk = 0
	goto U
cp:
	kk = m.G14
	if ac == kk {
		l = aU
		goto b
	}
	cx = g
cv:
	if cx == 0 {
		goto cw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if ec != q {
		cx = ec
		goto cv
	}
	l = aU
	goto b
cn:
	ea = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if !(1 <= ea) {
		bk = 0
		goto U
	}
	cu = cs + 16
	cv = ea + -1
cx:
	eb = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = base.B2i32(eb == ac) | base.B2i32(eb == q)
	if cw != 0 {
		l = cw
		goto b
	}
	if cv != 0 {
		cu = cu + 4
		cv = cv + -1
		goto cx
	}
	l = cw
	goto b
cw:
	kl = m.G14
	bk = base.B2i32(q == kl)
	goto U
ct:
	cB = g
cy:
	if cB == 0 {
		goto cz
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if eh != q {
		cB = eh
		goto cy
	}
	l = ed
	goto b
cu:
	cz = cy + 16
	cA = ee + -1
cA:
	ef = *(*int32)(unsafe.Add(a, uint32(cz)))
	eg = base.B2i32(ef == q)
	if ef == q {
		l = eg
		goto b
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto cA
	}
	l = eg
	goto b
cz:
	km = m.G14
	l = base.B2i32(q == km)
	goto b
cs:
	if ay != 0 {
		goto cB
	}
	bp = 1927
cC:
	if ay != 0 {
		goto cD
	}
	bq = kd + 967
cE:
	ad = *(*int32)(unsafe.Add(a, uint32(er)+4))
	L = *(*int32)(unsafe.Add(a, uint32(kt)))
	if ad == L {
		goto q
	}
	ku = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ku)+84))
	if et&67108864 == 0 {
		goto cF
	}
	kv = Fn8965(m, ad, L)
	a = m.M
	cF = kv
aV:
	if cF != 0 {
		goto q
	}
	w = aA
	x = bq
	y = bp
	goto e
cB:
	bp = 0
	goto cC
cD:
	bq = 0
	goto cE
cF:
	kw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+84))
	if -1 < kx {
		goto r
	}
	if -1 < et {
		goto r
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if ky&1073741824 == 0 {
		goto r
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if kz&64 == 0 {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cC == 0 {
		goto cG
	}
	kA = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if 1 <= eu {
		goto cH
	}
	w = aA
	x = kA + 967
	y = es
	goto e
r:
	kD = m.Env.PyErr_GivenExceptionMatches(m, ad, L)
	a = m.M
	cF = kD
	goto aV
cG:
	cE = ad
cI:
	if cE == 0 {
		goto cJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if ex == L {
		goto q
	}
	cE = ex
	goto cI
cH:
	ev = eu
	cD = cC + 16
cK:
	kB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if kB == L {
		goto q
	}
	ew = ev + -1
	if ew != 0 {
		ev = ew
		cD = cD + 4
		goto cK
	}
	w = aA
	x = bq
	y = bp
	goto e
cJ:
	kC = m.G14
	cF = base.B2i32(L == kC)
	goto aV
aW:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = iw
	E = ix
	goto d
bV:
	kK = m.G5
	if cH != kK {
		e = cH
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
cL:
	eG = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = m.Env.PyObject_VectorcallMethod(m, kM, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aX
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eJ = m.G5
	if br != 0 {
		goto cM
	}
	P = eJ
	Q = eJ
	R = 1944
	goto f
i:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fk
	if k == fk {
		goto Z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fl {
		goto Z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fm
	if fm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	if ae == 0 {
		goto aa
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fn {
		goto aa
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fo
	if fo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	if n == 0 {
		D = N
		E = O
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fp {
		D = N
		E = O
		goto d
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fq
	if fq != 0 {
		D = N
		E = O
		goto d
	}
	iw = N
	ix = O
	goto aW
aY:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	N = fh
	O = fi
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fc + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[20])))
	bu = m.Env.PyObject_VectorcallMethod(m, lf, b+64, int32(-2147483645), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aZ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bu != 0 {
		goto cO
	}
	P = ag
	Q = af
	R = 1953
	goto f
Y:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[28])))
	kY = m.Env.PyObject_HasAttrWithError(m, e, kX)
	a = m.M
	eT = m.G5
	switch kY + 1 {
	case 0:
		P = e
		Q = eT
		R = 1948
		goto f
	case 1:
		af = eT
		ag = e
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eU + 1
cP:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, k0, b+64, int32(-2147483647), eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto a0
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k1 = m.G5
	if f != 0 {
		goto cQ
	}
	P = e
	Q = k1
	R = 1949
	goto f
cM:
	kN = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < eK {
		goto a1
	}
	kO = m.G5
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = eL
	if eL != 0 {
		goto a1
	}
	kP = m.G5
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
a1:
	kQ = m.G5
	if br != kQ {
		e = br
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
cR:
	eN = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bs = m.Env.PyObject_VectorcallMethod(m, kS, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto a2
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eQ = m.G5
	if bs == 0 {
		P = eQ
		Q = eQ
		R = 1947
		goto f
	}
	kT = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < eR {
		goto a3
	}
	kU = m.G5
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = eS
	if eS != 0 {
		goto a3
	}
	kV = m.G5
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
a3:
	cI = m.G5
	if bs == cI {
		af = cI
		ag = cI
		goto s
	}
	e = bs
	goto Y
cQ:
	k2 = m.G5
	eY = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < eY {
		goto a4
	}
	k3 = m.G5
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = eZ
	if eZ != 0 {
		goto a4
	}
	k4 = m.G5
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
a4:
	e0 = m.G5
	if f == e0 {
		af = e0
		ag = e
		goto s
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[30])))
	k7 = m.Env.PyObject_HasAttrWithError(m, f, k6)
	a = m.M
	switch k7 + 1 {
	case 0:
		P = e
		Q = f
		R = 1950
		goto f
	case 1:
		af = f
		ag = e
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e1 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e1 + 1
cS:
	k8 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[20])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if e3 == 0 {
		goto cT
	}
	la = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	aB = la
cU:
	if aB == 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aV = m.Env.PyObject_VectorcallMethod(m, ld, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e4 {
		goto a5
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e5
	if e5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto a6
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aV != 0 {
		goto cW
	}
	P = e
	Q = f
	R = 1951
	goto f
cT:
	lb = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	aB = lb
	goto cU
cV:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	cJ = 1951
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		r = e
		s = f
		F = cJ
		goto G
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		r = e
		s = f
		F = cJ
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = e
	s = f
	F = cJ
	goto G
cW:
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e8 {
		N = e
		O = f
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e9
	if e9 == 0 {
		fh = e
		fi = f
		fj = aV
		goto aY
	}
	N = e
	O = f
	goto i
cO:
	ff = *(*int32)(unsafe.Add(a, uint32(bu)))
	if !(ff <= 1073741823) {
		N = ag
		O = af
		goto i
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fg
	if fg != 0 {
		N = ag
		O = af
		goto i
	}
	fh = ag
	fi = af
	fj = bu
	goto aY
aO:
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	ap = ii
	aq = ik
	ar = il
	as = im
	goto g
b2:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+88))
	lt = m.G70
	if fS == 0 {
		V = F
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	S = *(*int32)(unsafe.Add(a, uint32(lt)))
	if ai == S {
		goto ab
	}
	lu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(lu)+84))
	if fT&67108864 == 0 {
		goto cX
	}
	lv = Fn8965(m, ai, S)
	a = m.M
	cX = lv
a7:
	if cX == 0 {
		V = F
		goto o
	}
ab:
	fY = m.G1
	Fn8947(m, fY+39797, F, fY+967)
	a = m.M
	Fn8948(m, j, b+120, b+116, b+124)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fZ + 1
cY:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	cY = lD
cZ:
	T = *(*int32)(unsafe.Add(a, uint32(cY)))
	if T == 0 {
		goto c0
	}
	lE = m.G5
	if T != lE {
		goto c1
	}
c0:
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if f0 != 0 {
		cY = f0
		goto cZ
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = aX
	aD = aX
	aZ = aX
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f3 + 1
c3:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto c4
	}
	f4 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[31])))
	lH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[32])))
	lI = m.Env.PyDict_SetItem(m, u, lG, lH)
	a = m.M
	if lI < 0 {
		goto ac
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[33])))
	lL = m.Env.PyDict_SetItem(m, u, lK, G)
	a = m.M
	if lL < 0 {
		goto ac
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[34])))
	lO = m.Env.PyDict_SetItem(m, u, lN, d)
	a = m.M
	if lO < 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bC = m.Env.PyObject_VectorcallMethod(m, lQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto a8
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f6
	if f6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto a9
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bC != 0 {
		goto c5
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	H = 1960
ad:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	gg = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if gg == c0 {
		i = c0
		goto c6
	}
	lR = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	i = lR
c6:
	lS = m.G74
	ak = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = m.G75
	if i == ak {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(lT)))
	if i == v {
		goto ae
	}
	lU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+84))
	if -1 < lV {
		goto ba
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lW&64 == 0 {
		goto ba
	}
	if ak == 0 {
		goto c7
	}
	a0 = 1
	if i == ak {
		p = a0
		goto c
	}
	if i == v {
		p = a0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if c1 != 0 {
		goto c8
	}
	c2 = i
c9:
	if c2 == 0 {
		goto da
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if gh != ak {
		c2 = gh
		goto c9
	}
	p = a0
c:
	bE = p
af:
	gr = bE
db:
	if gr == 0 {
		goto dc
	}
ae:
	gs = m.G1
	Fn8947(m, gs+39797, H, gs+967)
	a = m.M
	Fn8948(m, aj, b+112, b+108, b+104)
	a = m.M
	gt = m.Env.PyThreadState_Get(m)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG == 0 {
		goto bb
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if l6 == aE {
		goto bb
	}
	l7 = m.Env.PyException_SetTraceback(m, bG, aE)
	a = m.M
bb:
	bH = *(*int32)(unsafe.Add(a, uint32(gt)+88))
	*(*int32)(unsafe.Add(a, uint32(gt)+88)) = bG
	if bH == 0 {
		goto ag
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto ag
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ag:
	if bF == 0 {
		goto ah
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gw {
		goto ah
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gx
	if gx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ah:
	if aE == 0 {
		goto ai
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gy {
		goto ai
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gz
	if gz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	aG = 1966
	aH = bI
j:
	hs = 0
	aI = hs
	aJ = aG
	dj = aY
	aK = aD
	aL = aZ
	aM = hs
	aN = aH
bc:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = dj
	if bP == 0 {
		goto aj
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hu {
		goto aj
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hv
	if hv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aj:
	if aL == 0 {
		goto ak
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hw {
		goto ak
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hx
	if hx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ak:
	if aK == 0 {
		goto al
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hy {
		goto al
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hz
	if hz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
al:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR == bQ {
		goto am
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hA {
		goto am
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hB
	if hB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
am:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hC
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == hC {
		goto an
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto an
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
an:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bT == hF {
		goto ao
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hG {
		goto ao
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hH
	if hH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ao:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hI
	if aM == hI {
		goto ap
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hJ {
		goto ap
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hK
	if hK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	if aI == 0 {
		goto aq
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hL {
		goto aq
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hM
	if hM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	if aN == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ar:
	hP = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	K = *(*int32)(unsafe.Add(a, uint32(hP)))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(hP))) = dk
	if K == dk {
		goto dd
	}
	mE = m.G5
	if K != mE {
		goto de
	}
dd:
	if K == 0 {
		goto as
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hQ {
		goto as
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hR
	if hR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	hU = 0
	hV = dk
	a4 = hU
	a5 = hU
df:
	Fn8948(m, a2, b+92, b+96, b+100)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hW {
		goto bd
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bd:
	hY = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hV
	if bU == 0 {
		goto at
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hZ {
		goto at
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h0
	if h0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
at:
	if a5 == 0 {
		goto au
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h1 {
		goto au
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h2
	if h2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	if a4 == 0 {
		goto av
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h3 {
		goto av
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h4
	if h4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bW == 0 {
		goto be
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	if mF == aO {
		goto be
	}
	mG = m.Env.PyException_SetTraceback(m, bW, aO)
	a = m.M
be:
	bX = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	*(*int32)(unsafe.Add(a, uint32(a2)+88)) = bW
	if bX == 0 {
		goto aw
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h5 {
		goto aw
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h6
	if h6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aw:
	if bV == 0 {
		goto ax
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ax:
	h9 = b + 100
	ia = b + 96
	ib = b + 92
	if aO == 0 {
		ap = h9
		aq = aJ
		ar = ia
		as = ib
		goto g
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ic {
		ap = h9
		aq = aJ
		ar = ia
		as = ib
		goto g
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = id
	ie = b + 100
	ig = b + 96
	ih = b + 92
	if id != 0 {
		ap = ie
		aq = aJ
		ar = ig
		as = ih
		goto g
	}
	ii = ie
	ij = aO
	ik = aJ
	il = ig
	im = ih
	goto aO
aM:
	lp = m.Env.PyErr_GivenExceptionMatches(m, h, ah)
	a = m.M
	if lp != 0 {
		goto H
	}
	lq = m.Env.PyErr_GivenExceptionMatches(m, h, t)
	a = m.M
	fB = lq
	goto b1
bX:
	fw = 1
	if h == t {
		o = fw
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cQ == 0 {
		goto dg
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if 1 <= fx {
		goto dh
	}
	bx = 0
	goto I
b0:
	lm = m.G14
	if ah == lm {
		o = aW
		goto a
	}
	cP = h
di:
	if cP == 0 {
		goto dj
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if fv != t {
		cP = fv
		goto di
	}
	o = aW
	goto a
bY:
	ft = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if !(1 <= ft) {
		bx = 0
		goto I
	}
	cM = cK + 16
	cN = ft + -1
dk:
	fu = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = base.B2i32(fu == ah) | base.B2i32(fu == t)
	if cO != 0 {
		o = cO
		goto a
	}
	if cN != 0 {
		cM = cM + 4
		cN = cN + -1
		goto dk
	}
	o = cO
	goto a
dj:
	ln = m.G14
	bx = base.B2i32(t == ln)
	goto I
dg:
	cT = h
dl:
	if cT == 0 {
		goto dm
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if fA != t {
		cT = fA
		goto dl
	}
	o = fw
	goto a
dh:
	cR = cQ + 16
	cS = fx + -1
dn:
	fy = *(*int32)(unsafe.Add(a, uint32(cR)))
	fz = base.B2i32(fy == t)
	if fy == t {
		o = fz
		goto a
	}
	if cS != 0 {
		cR = cR + 4
		cS = cS + -1
		goto dn
	}
	o = fz
	goto a
dm:
	lo = m.G14
	o = base.B2i32(t == lo)
	goto a
cX:
	lw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+84))
	if -1 < lx {
		goto t
	}
	if -1 < fT {
		goto t
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	if ly&1073741824 == 0 {
		goto t
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if lz&64 == 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+172))
	if cU == 0 {
		goto do
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if fU < 1 {
		V = F
		goto o
	}
	cV = cU + 16
	fV = fU
dp:
	lA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if lA == S {
		goto ab
	}
	fW = fV + -1
	if fW == 0 {
		V = F
		goto o
	}
	cV = cV + 4
	fV = fW
	goto dp
t:
	lC = m.Env.PyErr_GivenExceptionMatches(m, ai, S)
	a = m.M
	cX = lC
	goto a7
do:
	cW = ai
dq:
	if cW == 0 {
		goto dr
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if fX != S {
		cW = fX
		goto dq
	}
	goto ab
dr:
	lB = m.G14
	cX = base.B2i32(S == lB)
	goto a7
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	f1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f1 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f1 + 1
ds:
	bB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	f2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = f2 + 1
dt:
	lF = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	aY = T
	aD = lF
	aZ = bB
	goto c2
bf:
	aG = 1970
	aH = al
	goto j
bg:
	ha = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bh:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bL == 0 {
		goto ay
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hc {
		goto ay
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hd
	if hd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ay:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = he
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == he {
		goto az
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
az:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hh
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == hh {
		goto aA
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hi {
		goto aA
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hj
	if hj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aA:
	hk = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = ae
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	if bO == hl {
		goto aB
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aB:
	if k == 0 {
		goto aC
	}
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto aC
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	if n == 0 {
		D = r
		E = s
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hq {
		D = r
		E = s
		goto d
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hr
	if hr == 0 {
		iw = r
		ix = s
		goto aW
	}
	D = r
	E = s
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cZ = 1961
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		H = cZ
		goto ad
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		H = cZ
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = cZ
	goto ad
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto u
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto u
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto u
c5:
	ga = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ga {
		goto bi
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gb
	if gb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bi:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	Fn8899(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	Fn8899(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn8899(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	goto bg
dc:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	l8 = m.G70
	al = 0
	if gA == al {
		aG = H
		aH = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l8)))
	if am == U {
		goto aD
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(l9)+84))
	if gB&67108864 == 0 {
		goto du
	}
	ma = Fn8965(m, am, U)
	a = m.M
	de = ma
bj:
	if de == 0 {
		aG = H
		aH = al
		goto j
	}
aD:
	bJ = m.G1
	Fn8947(m, bJ+39797, H, bJ+967)
	a = m.M
	Fn8948(m, aj, b+104, b+108, b+112)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[23])))
	df = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[24])))
	mj = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, df, mj)
	a = m.M
	if a1 == 0 {
		goto dv
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		I = a1
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gG + 1
	I = a1
bk:
	mn = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[25])))
	mo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if gK == 0 {
		goto dw
	}
	mp = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, I, gJ)
	a = m.M
	J = mp
dx:
	gL = 1970
	if J != 0 {
		goto dy
	}
	aI = I
	aJ = gL
	dj = aY
	aK = aD
	aL = aZ
	aM = 0
	aN = al
	goto bc
ba:
	l4 = m.Env.PyErr_GivenExceptionMatches(m, i, ak)
	a = m.M
	if l4 != 0 {
		goto ae
	}
	l5 = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	gr = l5
	goto db
c7:
	gl = 1
	if i == v {
		p = gl
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if c7 == 0 {
		goto dz
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if 1 <= gm {
		goto dA
	}
	bE = 0
	goto af
da:
	lX = m.G14
	if ak == lX {
		p = a0
		goto c
	}
	c6 = i
dB:
	if c6 == 0 {
		goto dC
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c6)+128))
	if gk != v {
		c6 = gk
		goto dB
	}
	p = a0
	goto c
c8:
	gi = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if !(1 <= gi) {
		bE = 0
		goto af
	}
	c3 = c1 + 16
	c4 = gi + -1
dD:
	gj = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = base.B2i32(gj == ak) | base.B2i32(gj == v)
	if c5 != 0 {
		p = c5
		goto c
	}
	if c4 != 0 {
		c3 = c3 + 4
		c4 = c4 + -1
		goto dD
	}
	p = c5
	goto c
dC:
	lY = m.G14
	bE = base.B2i32(v == lY)
	goto af
dz:
	da = i
dE:
	if da == 0 {
		goto dF
	}
	gq = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if gq != v {
		da = gq
		goto dE
	}
	p = gl
	goto c
dA:
	c8 = c7 + 16
	c9 = gm + -1
dG:
	gn = *(*int32)(unsafe.Add(a, uint32(c8)))
	gp = base.B2i32(gn == v)
	if gn == v {
		p = gp
		goto c
	}
	if c9 != 0 {
		c8 = c8 + 4
		c9 = c9 + -1
		goto dG
	}
	p = gp
	goto c
dF:
	lZ = m.G14
	p = base.B2i32(v == lZ)
	goto c
du:
	mb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+84))
	if -1 < mc {
		goto v
	}
	if -1 < gB {
		goto v
	}
	md = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if md&1073741824 == 0 {
		goto v
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if me&64 == 0 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if db == 0 {
		goto dH
	}
	gC = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if gC < 1 {
		aG = H
		aH = al
		goto j
	}
	gD = gC
	dc = db + 16
dI:
	mf = *(*int32)(unsafe.Add(a, uint32(dc)))
	if mf == U {
		goto aD
	}
	gE = gD + -1
	if gE == 0 {
		aG = H
		aH = al
		goto j
	}
	gD = gE
	dc = dc + 4
	goto dI
v:
	mh = m.Env.PyErr_GivenExceptionMatches(m, am, U)
	a = m.M
	de = mh
	goto bj
dH:
	dd = am
dJ:
	if dd == 0 {
		goto dK
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if gF != U {
		dd = gF
		goto dJ
	}
	goto aD
dK:
	mg = m.G14
	de = base.B2i32(U == mg)
	goto bj
dv:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto dL
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gH, ml)
	a = m.M
	if mm == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gI = Fn8967(m, df)
	a = m.M
	if gI == 0 {
		goto bf
	}
	I = gI
	goto bk
dw:
	mq = m.Env.PyObject_GetAttr(m, I, gJ)
	a = m.M
	J = mq
	goto dx
dy:
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto bl
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gN
	if gN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	mr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ms = m.G43
	if mr == ms {
		goto dM
	}
	aF = J
	gS = b + 68
	an = 0
	gT = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	mt = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mt
	gU = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mu
	ao = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[36])))
	if ao != 0 {
		goto dO
	}
	g3 = aY
	g4 = aD
	g5 = aZ
	g6 = an
	g7 = aF
dP:
	aI = 0
	aJ = gL
	dj = g3
	aK = g4
	aL = g5
	aM = g6
	aN = g7
	goto bc
dM:
	dg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gO {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gO + 1
dQ:
	gP = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gP {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gP + 1
dR:
	gQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gQ {
		goto bm
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gR
	if gR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	aF = dg
	gS = b + 64
	an = dh
	gT = 2
	goto dN
dS:
	g8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g8 {
		goto bn
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g9
	if g9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bn:
	my = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8899(m, my)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	mz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn8899(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	mA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn8899(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	mB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8949(m, aj, mB, mC, mD)
	a = m.M
	goto bg
dO:
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gV + 1
dT:
	bK = m.Env.PyObject_Vectorcall(m, aF, gS, gT, ao)
	a = m.M
	if an == 0 {
		goto aE
	}
	gW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gW {
		goto aE
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gX
	if gX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aE:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto bo
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bo:
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto bp
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bp:
	if bK != 0 {
		goto dS
	}
	g2 = 0
	mv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g3 = mw
	g4 = mv
	g5 = mx
	g6 = g2
	g7 = g2
	goto dP
de:
	dl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hS {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hS + 1
dU:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if a3 != 0 {
		goto dV
	}
	dm = 0
bq:
	hV = K
	a4 = dm
	a5 = dl
	goto df
dV:
	hT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hT {
		dm = a3
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hT + 1
	dm = a3
	goto bq
b3:
	mI = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(it <= 1073741823) {
		du = r
		dv = b
		dw = is
		dx = s
		dy = mI + 967
		dz = V
		goto aP
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iu
	mJ = m.G1
	iv = mJ + 967
	do = 0
	if iu == do {
		jc = r
		jd = b
		je = do
		jf = s
		jg = n
		jh = iv
		ji = V
		goto aQ
	}
	a8 = s
	a9 = r
	aQ = b
	ba = do
	bb = iv
	bc = V
	goto p
b5:
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz == 0 {
		goto br
	}
	mM = m.G11
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, iz, mN)
	a = m.M
	if mO != 0 {
		goto dW
	}
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iA
	mP = m.G1
	iB = iA
	iC = mP + 967
dX:
	w = iB
	x = iC
	y = 1934
	goto e
br:
	dr = Fn8967(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dr
	mQ = m.G1
	if dr != 0 {
		at = dr
		goto b7
	}
	iB = aA
	iC = mQ + 967
	goto dX
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
b8:
	mU = m.Env.PyObject_GetAttr(m, at, iD)
	a = m.M
	C = mU
	goto b9
ca:
	iG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iG {
		goto bs
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iH
	if iH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bs:
	mW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mX = m.G43
	if mW == mX {
		goto dY
	}
	a7 = C
	au = 0
	iM = -2147483647
	iN = b + 68
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	mY = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mY
	iO = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mZ
	W = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if W == 0 {
		iY = au
		goto d0
	}
	iP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iP {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = iP + 1
d1:
	iQ = m.Env.PyObject_Vectorcall(m, a7, iN, iM, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iQ
	if au == 0 {
		goto aF
	}
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto aF
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	iT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iT {
		goto bt
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iU
	if iU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bt:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iW {
		goto bu
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iX
	if iX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if iQ != 0 {
		goto d2
	}
	iY = iV
d0:
	m0 = m.G1
	w = iY
	x = m0 + 967
	y = iF
	goto e
dY:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iI {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = iI + 1
d3:
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iJ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iJ + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	iK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bv:
	a7 = bZ
	au = ds
	iM = 2
	iN = b + 64
	goto dZ
d2:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < iZ {
		goto bw
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = i0
	if i0 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bw:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8899(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8899(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8899(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	Fn8949(m, j, A, ab, B)
	a = m.M
	D = aP
	E = aP
	goto d
b4:
	ja = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(ja <= 1073741823) {
		a8 = 0
		a9 = i9
		aQ = b
		ba = w
		bb = x
		bc = y
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jb
	b1 = 0
	if jb != 0 {
		a8 = b1
		a9 = b1
		aQ = b
		ba = w
		bb = x
		bc = y
		goto p
	}
	jc = b1
	jd = b
	je = w
	jf = b1
	jg = B
	jh = x
	ji = y
	goto aQ
}
func Fn11071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, jb, b, jc, b2, b3, c3, jd, je, aw, bl, jf, jg, jh, bm, c4 int32
	var c, ax, ji, jj, jk, c5, jl, c6, jm, bn, jn, jo, jp, c7, c8, jq int32
	var G, c9, jr, js, jt, ju, da, db, dc, dd, de, jv, jw, b4, jx, jy int32
	var jz, df, jA, dg, jB, jC, H, jD, jE, jF, jG, dh, di, dj, dk, dl int32
	var dm, dn, do, S, jH, b5, ay, jI, dp, b6, dq, b7, dr, jJ, ah, q int32
	var r, jK, ds, jL, dt, jM, jN, I, du, b8, dv, dw, jO, jP, e, dx int32
	var b9, dy, dz, dA, dB, dC, jQ, dD, jR, dE, jS, jT, A, dF, dG, jU int32
	var jV, W, d, dH, ca, dI, dJ, dK, dL, dM, B, jW, jX, dN, jY, jZ int32
	var j0, bo, cb, dO, dP, dQ, dR, dS, a4, dT, dU, cc, cd, ce, j1, j2 int32
	var cf, dV, j3, j4, cg, j5, j6, ch, az, dW, dX, j7, dY, j8, dZ, j9 int32
	var ka, i, d0, d1, ci, kb, d2, d3, a5, kc, a6, d4, d5, kd, ke, bp int32
	var d6, d7, d8, d9, ea, eb, ec, ed, kf, ee, kg, ef, kh, ki, aA, aB int32
	var eg, eh, kj, ei, kk, ej, kl, km, ek, el, em, en, aR, kn, ko, bq int32
	var eo, ep, eq, er, kp, es, kq, et, kr, ks, J, eu, kt, ku, kv, kw int32
	var ev, ew, kx, ky, kz, kA, kB, ex, ey, ez, kC, eA, kD, eB, kE, kF int32
	var t, cj, eC, kG, eD, kH, eE, kI, kJ, aC, kK, kL, br, eF, eG, eH int32
	var eI, X, eJ, eK, eL, eM, eN, kM, eO, kN, eP, kO, kP, aS, eQ, eR int32
	var kQ, kR, eS, kS, eT, kT, kU, C, eU, eV, kV, kW, kX, bs, eW, ck int32
	var eX, eY, eZ, cl, e0, e1, kY, e2, kZ, e3, k0, k1, K, bt, k2, k3 int32
	var k4, k5, e4, e5, e6, e7, e8, k6, e9, k7, fa, k8, k9, L, la, lb int32
	var lc, ld, fb, fc, fd, fe, ff, le, fg, lf, fh, lg, lh, aD, cm, li int32
	var lj, aE, fi, fj, lk, fk, ll, fl, lm, ln, fm, fn, fo, fp, fq, lo int32
	var lp, lq, fr, a7, fs, ft, fu, fv, lr, fw, ls, fx, lt, lu, N, fy int32
	var lv, lw, lx, ly, fz, fA, fB, fC, fD, fE, lz, fF, lA, fG, lB, lC int32
	var s, bu, bv, fH, lD, lE, ai, lF, fI, lG, fJ, lH, lI, aF, fK, fL int32
	var lJ, lK, a8, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, aj, ak, bw, bx, f3, f4, u, v, w, x, by, f5 int32
	var f6, aG, f, g, T, f7, bz, f8, f9, ga, gb, gc, gd, lL, j, lM int32
	var aH, lN, O, lO, lP, lQ, a9, cn, co, ge, gf, cp, cq, gg, cr, lR int32
	var cs, gh, lS, gi, ct, gj, cu, cv, gk, gl, cw, gm, lT, D, bA, lU int32
	var lV, gn, cx, gp, lW, gq, lX, lY, y, cy, gr, gs, lZ, l4, l5, gt int32
	var l6, l7, gu, bB, gv, cz, gw, gx, gy, gz, gA, l8, gB, l9, cA, gC int32
	var gD, cB, gE, gF, cC, gG, gH, gI, bC, gJ, gK, gL, gM, gN, ma, gO int32
	var mb, gP, mc, md, gQ, me, k, mf, aI, mg, P, mh, mi, mj, ba, cD int32
	var cE, gR, gS, cF, cG, gT, cH, mk, cI, gU, ml, gV, cJ, gW, cK, cL int32
	var gX, gY, cM, gZ, mm, E, bD, mn, mo, g0, g1, g2, aT, bE, bF, mp int32
	var mq, bG, g3, g4, g5, g6, g7, g8, bH, g9, mr, bb, aJ, al, ms, ha int32
	var mt, mu, mv, mw, mx, cN, hb, cO, hc, my, hd, cP, he, mz, mA, cQ int32
	var hf, z, hg, mB, hh, mC, hi, mD, mE, F, cR, hj, mF, hk, mG, hl int32
	var mH, mI, aU, mJ, mK, bI, hm, hn, ho, hp, hq, hr, cS, hs, ht, mL int32
	var hu, mM, hv, mN, mO, Q, hw, hx, cT, mP, mQ, bJ, hy, cU, hz, hA int32
	var hB, hC, hD, hE, hF, hG, mR, hH, mS, mT, hI, hJ, hK, hL, mU, mV int32
	var bK, bL, hM, hN, hO, hP, mW, hQ, mX, hR, mY, mZ, aV, hS, hT, m0 int32
	var m1, hU, m2, hV, m3, m4, R, hW, hX, m5, m6, hY, bM, hZ, cV, h0 int32
	var h1, h2, h3, h4, h5, h6, m7, h7, h8, h9, m8, h, U, bc, bN, ia int32
	var cW, ib, ic, id, ie, Y, cX, m9, ig, ih, cY, ii, bd, ij, cZ, ik int32
	var be, bf, il, im, in, io, bO, ip, iq, ir, is, it, iu, aW, bP, bQ int32
	var na, nb, bR, iv, iw, ix, iy, iz, iA, bS, l, n, o, p, aX, aY int32
	var aZ, a0, a1, Z, aa, ab, ac, ad, ae, af, iB, bT, iC, iD, iE, iF int32
	var iG, iH, a2, a3, iI, iJ, iK, iL, iM, iN, c0, am, an, ao, ap, aq int32
	var ar, as, iO, iP, iQ, iR, iS, c1, at, bg, au, bh, bi, av, bU, iT int32
	var iU, iV, iW, bV, iX, iY, bW, iZ, i0, i1, i2, i3, bX, bY, bZ, b0 int32
	var aK, aL, aM, aN, i4, i5, aO, aP, aQ, i6, i7, ag, V, b1, i8, i9 int32
	var ja, bj, bk int32
	var nc int64
	_, _, _, _, _, _ = jh, jp, kB, l5, mq, nb
	c2 = 0
	jb = m.G0
	b = jb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	jc = m.G1
	nc = *(*int64)(unsafe.Add(a, uint32(jc)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nc
	if l3 == c2 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto g
	}
	if b2 == 0 {
		goto al
	}
	switch l2 {
	case 0:
		goto am
	case 1:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 85512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 123923
	jn = m.G10
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bn+123345, b+32)
	a = m.M
g:
	ja = m.G1
	Fn10781(m, ja+85463, 1146, ja+933)
	a = m.M
	bj = 0
	bk = b
q:
	m.G0 = bk + 128
	return bj
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if b1 == 0 {
		bj = ag
		bk = V
		goto q
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i8 {
		bj = ag
		bk = V
		goto q
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i9
	if i9 != 0 {
		bj = ag
		bk = V
		goto q
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bj = ag
	bk = V
	goto q
r:
	if aQ == 0 {
		ag = aO
		V = aP
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i6 {
		ag = aO
		V = aP
		goto h
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i7
	if i7 != 0 {
		ag = aO
		V = aP
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ag = aO
	V = aP
	goto h
j:
	i4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < i4 {
		aO = aK
		aP = aL
		aQ = aN
		goto r
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i5
	if i5 != 0 {
		aO = aK
		aP = aL
		aQ = aN
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aO = aK
	aP = aL
	aQ = aN
	goto r
v:
	if bZ == 0 {
		aO = bX
		aP = bY
		aQ = b0
		goto r
	}
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	goto j
k:
	bU = *(*int32)(unsafe.Add(a, uint32(at)+124))
	if bU == 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iT {
		goto w
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iU
	if iU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
w:
	if av == 0 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iV {
		goto x
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iW
	if iW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(at)+120))
	if bV == 0 {
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iX {
		goto y
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iY
	if iY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
y:
	bW = *(*int32)(unsafe.Add(a, uint32(at)+116))
	if bW == 0 {
		goto z
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iZ {
		goto z
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0
	if i0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i1 {
		goto A
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i2
	if i2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	i3 = m.G1
	Fn10781(m, i3+85463, bi, i3+933)
	a = m.M
	bX = 0
	bY = at
	bZ = bg
	b0 = bh
	goto v
an:
	c1 = 0
	at = b
	bg = iR
	au = c1
	bh = c1
	bi = iS
	av = c1
	goto k
ao:
	iR = 0
	iS = iQ
	goto an
l:
	if am == 0 {
		at = an
		bg = ao
		au = ap
		bh = aq
		bi = ar
		av = as
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iO {
		at = an
		bg = ao
		au = ap
		bh = aq
		bi = ar
		av = as
		goto k
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iP
	if iP != 0 {
		at = an
		bg = ao
		au = ap
		bh = aq
		bi = ar
		av = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	at = an
	bg = ao
	au = ap
	bh = aq
	bi = ar
	av = as
	goto k
ap:
	c0 = 0
	am = iL
	an = b
	ao = c0
	ap = c0
	aq = iM
	ar = iN
	as = c0
	goto l
aq:
	jz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[39])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if dg == 0 {
		goto bt
	}
	jB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	H = jB
bu:
	if H != 0 {
		goto bv
	}
	iQ = 1148
	goto ao
ar:
	c9 = 1147
	if G == 0 {
		iQ = c9
		goto ao
	}
	jr = m.G31
	if G == jr {
		goto as
	}
	js = m.G30
	if G == js {
		goto as
	}
	jt = m.G5
	if G != jt {
		goto bw
	}
as:
	ju = m.G31
	dc = base.B2i32(G == ju)
bx:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if dc != 0 {
		goto aq
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[40])))
	b4 = 0
	jx = m.G23
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	Fn10831(m, jy, jw, b4, b4)
	a = m.M
	iR = b4
	iS = c9
	goto an
by:
	jq = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	G = jq
	goto ar
bz:
	if aw == 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
B:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[41])))
	if jj == ax {
		goto aq
	}
	jk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[42])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if c6 == 0 {
		goto by
	}
	jm = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	G = jm
	goto ar
al:
	if l2 != 1 {
		goto bs
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c4 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	c = bm
	goto B
am:
	jd = m.G1
	je = Fn10947(m, l3, l1+l2<<2, b+88, b+84, l2, b2, jd+85512)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if je < 0 {
		goto bz
	}
	if l2 != 0 {
		c = aw
		goto B
	}
	if aw != 0 {
		c = aw
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 85512
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl + 123923
	jf = m.G10
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bl+123345, b+64)
	a = m.M
	goto g
br:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c3 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	goto am
bw:
	da = 0
	db = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if da <= db {
		dc = db
		goto bx
	}
	iL = G
	iM = da
	iN = 1147
	goto ap
bt:
	jC = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	H = jC
	goto bu
bv:
	jD = m.G31
	if H == jD {
		goto au
	}
	jE = m.G30
	if H == jE {
		goto au
	}
	jF = m.G5
	if H != jF {
		goto bC
	}
au:
	jG = m.G31
	dj = base.B2i32(H == jG)
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	if dj == 0 {
		goto bE
	}
	dm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		ag = dm
		V = b
		goto h
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = dn + 1
	ag = do
	V = b
	goto h
bC:
	dh = 0
	di = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if dh <= di {
		dj = di
		goto bD
	}
	iL = H
	iM = dh
	iN = 1148
	goto ap
bE:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(S)+92))
	b5 = jH
bF:
	ay = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ay == 0 {
		goto bG
	}
	jI = m.G5
	if ay != jI {
		goto bH
	}
bG:
	dp = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if dp != 0 {
		b5 = dp
		goto bF
	}
	b6 = 0
	ah = b6
	q = b6
	r = b6
bI:
	jK = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[42])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if dt == 0 {
		goto bJ
	}
	jM = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	I = jM
bK:
	du = 1151
	if I != 0 {
		goto bL
	}
	b8 = 0
	u = b8
	v = b8
	w = du
	x = b8
b:
	by = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if by == 0 {
		goto C
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f5 {
		goto C
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f6
	if f6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
C:
	aG = x
	f = u
	g = v
	T = w
D:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f7
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz == f7 {
		goto E
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f8 {
		goto E
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f9
	if f9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
E:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ga
	if aG == ga {
		goto F
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gb {
		goto F
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc
	if gc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	gd = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if gd != 0 {
		goto bM
	}
	j = 0
bN:
	lM = m.G80
	aH = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = m.G79
	if j == aH {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(lN)))
	if j == O {
		goto G
	}
	lO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+84))
	if -1 < lP {
		goto aw
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if lQ&64 == 0 {
		goto aw
	}
	if aH == 0 {
		goto bO
	}
	a9 = 1
	if j == aH {
		D = a9
		goto c
	}
	if j == O {
		D = a9
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cn != 0 {
		goto bP
	}
	co = j
bQ:
	if co == 0 {
		goto bR
	}
	ge = *(*int32)(unsafe.Add(a, uint32(co)+128))
	if ge != aH {
		co = ge
		goto bQ
	}
	D = a9
c:
	bA = D
H:
	gn = bA
bS:
	if gn == 0 {
		goto bT
	}
G:
	cx = m.G1
	Fn10781(m, cx+85463, T, cx+933)
	a = m.M
	Fn10782(m, S, b+124, b+120, b+116)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[42])))
	lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if gq == 0 {
		goto bU
	}
	lX = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	y = lX
bV:
	cy = 1158
	if y != 0 {
		goto bW
	}
	l = f
	n = g
	o = cy
	p = 0
a:
	aX = l
	aY = 0
	aZ = n
	a0 = o
	a1 = p
m:
	Z = 0
	aa = b
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
	af = a1
n:
	iB = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = ah
	if bT == 0 {
		goto I
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iC {
		goto I
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iD
	if iD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	iE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iE {
		goto J
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iF
	if iF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if r == 0 {
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = af
		goto l
	}
	iG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iG {
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = af
		goto l
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iH
	if iH != 0 {
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	am = Z
	an = aa
	ao = ab
	ap = ac
	aq = ad
	ar = ae
	as = af
	goto l
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dq + 1
bX:
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dr {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dr + 1
bY:
	jJ = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	ah = ay
	q = b7
	r = jJ
	goto bI
bJ:
	jN = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	I = jN
	goto bK
o:
	iI = m.G5
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < iJ {
		bX = iI
		bY = b
		bZ = a2
		b0 = a3
		goto v
	}
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(iK))) = iJ + 1
	bX = iK
	bY = b
	bZ = a2
	b0 = a3
	goto v
bL:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dv + 1
bZ:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	e = m.Env.PyObject_VectorcallMethod(m, jP, b+88, int32(-2147483647), dw)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if dx < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
K:
	dB = 0
	if e != 0 {
		goto b1
	}
	dC = 0
	u = dC
	v = dC
	w = du
	x = dB
	goto b
b0:
	b9 = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dz = b9
b3:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto K
b2:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy
	goto b3
b1:
	jQ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[44])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dE == 0 {
		goto b4
	}
	jS = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	A = jS
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	dF = 1152
	if A != 0 {
		goto b6
	}
	u = e
	v = 0
	w = dF
	x = dB
	goto b
b4:
	jT = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	A = jT
	goto b5
b6:
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	W = 0
	d = m.Env.PyObject_VectorcallMethod(m, jV, b+88, int32(-2147483646), W)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto L
	}
	ca = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		dJ = ca
		goto b8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI
b8:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d == 0 {
		u = e
		v = 0
		w = dF
		x = W
		goto b
	}
	dL = 1153
	dM = m.Env.PyObject_Size(m, e)
	a = m.M
	if dM == -1 {
		u = e
		v = d
		w = dL
		x = W
		goto b
	}
	B = m.Env.PyLong_FromSsize_t(m, dM)
	a = m.M
	if B == 0 {
		u = e
		v = d
		w = dL
		x = W
		goto b
	}
	jW = m.G5
	if B != jW {
		goto b9
	}
	jX = m.G5
	if d != jX {
		goto ax
	}
	az = 0
i:
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto ay
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	if az == 0 {
		goto s
	}
	j7 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[42])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dZ == 0 {
		goto ca
	}
	j9 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	i = j9
cb:
	if i != 0 {
		goto cc
	}
	u = e
	v = d
	w = 1155
	x = W
	goto b
az:
	f3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f3 {
		u = e
		v = d
		w = bx
		x = W
		goto b
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f4
	if f4 != 0 {
		u = e
		v = d
		w = bx
		x = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	u = e
	v = d
	w = bx
	x = W
	goto b
M:
	az = base.B2i32(ch != 0)
	goto i
cd:
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ch = j5 - j6
	goto M
aA:
	if 0 <= cg {
		az = cg
		goto i
	}
	bw = B
	bx = 1153
	goto az
ax:
	j3 = m.Env.PyObject_RichCompare(m, d, B, int32(3))
	a = m.M
	j4 = Fn10977(m, j3)
	a = m.M
	cg = j4
	goto aA
b9:
	if d == B {
		az = 0
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jY = m.G35
	if dN == jY {
		jZ = Fn11072(m, d, B)
		a = m.M
		cg = jZ
		goto aA
	}
	j0 = m.G36
	if dN != j0 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bo != cb {
		goto ce
	}
	a4 = int32(uint32(bo) >> 3)
cf:
	dT = 0
	if a4 == dT {
		az = dT
		goto i
	}
	if a4 == 1 {
		goto cd
	}
	dU = a4<<2 + 8
	cc = a4
	cd = d + dU
	ce = B + dU
cg:
	j1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	j2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = j1 - j2
	if uint32(cc) < 2 {
		ch = cf
		goto M
	}
	dV = -4
	if cf == 0 {
		cc = cc + -1
		cd = cd + dV
		ce = ce + dV
		goto cg
	}
	ch = cf
	goto M
ce:
	dO = 3
	dP = bo & dO
	if dP != cb&dO {
		az = 1
		goto i
	}
	dQ = 1
	dR = 3
	dS = int32(uint32(bo) >> (uint(dR) % 32))
	if base.B2i32(dS-int32(uint32(cb)>>(uint(dR)%32)) != 0)&base.B2i32(dP != dQ) != 0 {
		az = dQ
		goto i
	}
	a4 = dS
	goto cf
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto aC
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	if ex != 0 {
		goto N
	}
	kC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[46])))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eB == 0 {
		goto ch
	}
	kE = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, eA)
	a = m.M
	t = kE
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	cj = 1172
	if t == 0 {
		l = e
		n = d
		o = cj
		p = aR
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eC + 1
cj:
	kG = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[47])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if eE == 0 {
		goto ck
	}
	kI = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, c, eD)
	a = m.M
	aC = kI
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC != 0 {
		goto cm
	}
	Z = t
	aa = b
	ab = e
	ac = 0
	ad = d
	ae = cj
	af = aR
	goto n
aD:
	kx = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kx
	ky = m.G1
	kz = m.G10
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, ky+81690, b+16)
	a = m.M
	aG = i
	f = e
	g = d
	T = 1155
	goto D
s:
	kf = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[48])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if ef == 0 {
		goto cn
	}
	kh = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	aA = kh
co:
	if aA != 0 {
		goto cp
	}
	u = e
	v = d
	w = 1156
	x = W
	goto b
ca:
	ka = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	i = ka
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d0 + 1
cq:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if ci == 0 {
		goto aD
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if kb == 0 {
		goto aD
	}
	d2 = 1155
	d3 = m.G5
	a5 = m.Env.PySlice_New(m, d, d3, d3)
	a = m.M
	if a5 == 0 {
		aG = i
		f = e
		g = d
		T = d2
		goto D
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	a6 = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto aE
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d5
	if d5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	if a6 == 0 {
		aG = i
		f = e
		g = d
		T = d2
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bp = m.Env.PyObject_VectorcallMethod(m, ke, b+88, int32(-2147483646), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if bp == 0 {
		u = e
		v = d
		w = 1155
		x = 0
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ed
	if ed != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto s
cn:
	ki = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	aA = ki
	goto co
cp:
	aB = Fn11068(m, aA, d)
	a = m.M
	if aB == 0 {
		bw = aA
		bx = 1156
		goto az
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eg {
		goto aI
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh
	if eh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aI:
	kj = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[48])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kk)+76))
	if ej == 0 {
		goto cr
	}
	kl = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, c, ei, aB)
	a = m.M
	ek = kl
cs:
	if 0 <= ek {
		goto ct
	}
	u = e
	v = d
	w = 1156
	x = aB
	goto b
cr:
	km = m.Env.PyObject_SetAttr(m, c, ei, aB)
	a = m.M
	ek = km
	goto cs
ct:
	el = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
cu:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bq = m.Env.PyObject_VectorcallMethod(m, ko, b+88, int32(-2147483647), aR)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		goto aK
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	if ep != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if bq == 0 {
		l = e
		n = d
		o = 1170
		p = aR
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eq {
		goto aL
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = er
	if er != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aL:
	kp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[42])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if et == 0 {
		goto cv
	}
	kr = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	J = kr
cw:
	eu = 1171
	if J == 0 {
		l = e
		n = d
		o = eu
		p = aR
		goto a
	}
	kt = m.G31
	if J == kt {
		goto aM
	}
	ku = m.G30
	if J == ku {
		goto aM
	}
	kv = m.G5
	if J != kv {
		goto cx
	}
aM:
	kw = m.G31
	ex = base.B2i32(J == kw)
	goto aB
cv:
	ks = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	J = ks
	goto cw
cx:
	ev = 0
	ew = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if ev <= ew {
		ex = ew
		goto aB
	}
	aX = e
	aY = ev
	aZ = d
	a0 = eu
	a1 = J
	goto m
f:
	aX = e
	aY = aj
	aZ = d
	a0 = ak
	a1 = 0
	goto m
N:
	if q == 0 {
		goto O
	}
	fX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fX {
		goto O
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fY
	if fY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if ah == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	if r == 0 {
		a2 = e
		a3 = d
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		a2 = e
		a3 = d
		goto o
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		a2 = e
		a3 = d
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a2 = e
	a3 = d
	goto o
ch:
	kF = m.Env.PyObject_GetAttr(m, c, eA)
	a = m.M
	t = kF
	goto ci
ck:
	kJ = m.Env.PyObject_GetAttr(m, c, eD)
	a = m.M
	aC = kJ
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	br = m.Env.PyObject_VectorcallMethod(m, kL, b+88, int32(-2147483646), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eH {
		goto aO
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI
	if eI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto aP
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aP:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	if br == eL {
		aj = X
		ak = cj
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eM {
		goto aQ
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eN
	if eN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aQ:
	kM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[52])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if eP == 0 {
		goto cy
	}
	kO = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	aS = kO
cz:
	if aS != 0 {
		goto cA
	}
	aX = e
	aY = X
	aZ = d
	a0 = 1173
	a1 = 0
	goto m
cy:
	kP = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	aS = kP
	goto cz
cA:
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto aR
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	kQ = m.G5
	if aS == kQ {
		goto Q
	}
	kR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[52])))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if eT == 0 {
		goto cB
	}
	kT = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, eS)
	a = m.M
	C = kT
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	eU = 1174
	if C == 0 {
		aj = X
		ak = eU
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eV + 1
cD:
	kV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kV
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	bs = m.Env.PyObject_VectorcallMethod(m, kX, b+88, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if eW < 1073741824 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
R:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	if bs == cl {
		l = e
		n = d
		o = eU
		p = cl
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e0 {
		goto Q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e1
	if e1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	kY = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[54])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if e3 == 0 {
		goto cF
	}
	k0 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	K = k0
cG:
	bt = 1176
	if K == 0 {
		aj = X
		ak = bt
		goto f
	}
	k2 = m.G31
	if K == k2 {
		goto aS
	}
	k3 = m.G30
	if K == k3 {
		goto aS
	}
	k4 = m.G5
	if K != k4 {
		goto cH
	}
aS:
	k5 = m.G31
	e6 = base.B2i32(K == k5)
cI:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto aT
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	if e6 == 0 {
		goto aU
	}
	k6 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[39])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fa == 0 {
		goto cJ
	}
	k8 = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	L = k8
cK:
	if L == 0 {
		aj = X
		ak = bt
		goto f
	}
	la = m.G31
	if L == la {
		goto aV
	}
	lb = m.G30
	if L == lb {
		goto aV
	}
	lc = m.G5
	if L != lc {
		goto cL
	}
aV:
	ld = m.G31
	fd = base.B2i32(L == ld)
cM:
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	if fd != 0 {
		goto aU
	}
	le = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[39])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if fh == 0 {
		goto cN
	}
	lg = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, c, fg)
	a = m.M
	aD = lg
cO:
	cm = 1177
	if aD == 0 {
		aj = X
		ak = cm
		goto f
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[55])))
	aE = Fn10963(m, aD, lj, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	if aE == 0 {
		aX = e
		aY = X
		aZ = d
		a0 = cm
		a1 = aD
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fi {
		goto aX
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fj
	if fj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aX:
	lk = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[39])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ll)+76))
	if fl == 0 {
		goto cP
	}
	lm = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, c, fk, aE)
	a = m.M
	fm = lm
cQ:
	fn = 0
	if fm < fn {
		l = e
		n = d
		o = cm
		p = fn
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fo {
		goto aY
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fp
	if fp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aY:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fq {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fq + 1
cR:
	lo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lo
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fr = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, lq, b+88, int32(-2147483646), fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto aZ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ft
	if ft != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	if a7 != 0 {
		goto cS
	}
	l = e
	n = d
	o = 1178
	p = fr
	goto a
cB:
	kU = m.Env.PyObject_GetAttr(m, c, eS)
	a = m.M
	C = kU
	goto cC
cE:
	ck = eW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eY = ck
cU:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto R
cT:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
	goto cU
cF:
	k1 = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	K = k1
	goto cG
cH:
	e4 = 0
	e5 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if e4 <= e5 {
		e6 = e5
		goto cI
	}
	Z = e4
	aa = b
	ab = e
	ac = 0
	ad = d
	ae = bt
	af = K
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto N
a0:
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	goto p
aU:
	lr = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[57])))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fx == 0 {
		goto cV
	}
	lt = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	N = lt
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	fy = 1179
	if N == 0 {
		aj = X
		ak = fy
		goto f
	}
	lv = m.G31
	if N == lv {
		goto a1
	}
	lw = m.G30
	if N == lw {
		goto a1
	}
	lx = m.G5
	if N != lx {
		goto cX
	}
a1:
	ly = m.G31
	fB = base.B2i32(N == ly)
cY:
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fE
	if fB == fE {
		goto N
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[44])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cZ
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	s = lB
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	bu = 1180
	bv = 0
	if s == bv {
		aj = bv
		ak = bu
		goto f
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fH + 1
c1:
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[58])))
	ai = Fn10785(m, lE)
	a = m.M
	if ai == 0 {
		aX = e
		aY = bv
		aZ = d
		a0 = bu
		a1 = s
		goto m
	}
	lF = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[59])))
	lG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fJ == 0 {
		goto c2
	}
	lH = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, ai, fI)
	a = m.M
	aF = lH
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	if aF == 0 {
		Z = ai
		aa = b
		ab = e
		ac = bv
		ad = d
		ae = bu
		af = s
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fK {
		goto a3
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fL
	if fL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	a8 = m.Env.PyObject_VectorcallMethod(m, lK, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		goto a4
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	fO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fO {
		goto a5
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fP
	if fP != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		goto a6
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fT
	if a8 == fT {
		aj = fQ
		ak = bu
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fV
	if fV != 0 {
		goto p
	}
	fW = a8
	goto a0
cJ:
	k9 = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	L = k9
	goto cK
cL:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if fb <= fc {
		fd = fc
		goto cM
	}
	Z = fb
	aa = b
	ab = e
	ac = 0
	ad = d
	ae = bt
	af = L
	goto n
cN:
	lh = m.Env.PyObject_GetAttr(m, c, fg)
	a = m.M
	aD = lh
	goto cO
cP:
	ln = m.Env.PyObject_SetAttr(m, c, fk, aE)
	a = m.M
	fm = ln
	goto cQ
cS:
	fu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fv
	if fv == 0 {
		fW = a7
		goto a0
	}
	goto p
cV:
	lu = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	N = lu
	goto cW
cX:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if fA < fz {
		l = e
		n = d
		o = fy
		p = fz
		goto a
	}
	fB = fA
	goto cY
cZ:
	lC = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	s = lC
	goto c0
c2:
	lI = m.Env.PyObject_GetAttr(m, ai, fI)
	a = m.M
	aF = lI
	goto c3
bM:
	lL = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	j = lL
	goto bN
bT:
	gQ = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if gQ != 0 {
		goto c4
	}
	k = 0
c5:
	mf = m.G74
	aI = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = m.G75
	if k == aI {
		goto S
	}
	P = *(*int32)(unsafe.Add(a, uint32(mg)))
	if k == P {
		goto S
	}
	mh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+84))
	if -1 < mi {
		goto a7
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if mj&64 == 0 {
		goto a7
	}
	if aI == 0 {
		goto c6
	}
	ba = 1
	if k == aI {
		E = ba
		goto d
	}
	if k == P {
		E = ba
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cD != 0 {
		goto c7
	}
	cE = k
c8:
	if cE == 0 {
		goto c9
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if gR != aI {
		cE = gR
		goto c8
	}
	E = ba
d:
	bD = E
T:
	g0 = bD
da:
	if g0 == 0 {
		goto db
	}
S:
	g1 = m.G1
	Fn10781(m, g1+85463, T, g1+933)
	a = m.M
	Fn10782(m, S, b+116, b+120, b+124)
	a = m.M
	g2 = m.Env.PyThreadState_Get(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == 0 {
		goto a8
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if mp == aT {
		goto a8
	}
	mq = m.Env.PyException_SetTraceback(m, bF, aT)
	a = m.M
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(g2)+88))
	*(*int32)(unsafe.Add(a, uint32(g2)+88)) = bF
	if bG == 0 {
		goto U
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g3 {
		goto U
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g4
	if g4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
U:
	if bE == 0 {
		goto V
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g5 {
		goto V
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g6
	if g6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
V:
	if aT == 0 {
		goto W
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g7 {
		goto W
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g8
	if g8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
W:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	l = f
	n = g
	o = 1161
	p = bH
	goto a
aw:
	lU = m.Env.PyErr_GivenExceptionMatches(m, j, aH)
	a = m.M
	if lU != 0 {
		goto G
	}
	lV = m.Env.PyErr_GivenExceptionMatches(m, j, O)
	a = m.M
	gn = lV
	goto bS
bO:
	gi = 1
	if j == O {
		D = gi
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ct == 0 {
		goto dc
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if 1 <= gj {
		goto dd
	}
	bA = 0
	goto H
bR:
	lR = m.G14
	if aH == lR {
		D = a9
		goto c
	}
	cs = j
de:
	if cs == 0 {
		goto df
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if gh != O {
		cs = gh
		goto de
	}
	D = a9
	goto c
bP:
	gf = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if !(1 <= gf) {
		bA = 0
		goto H
	}
	cp = cn + 16
	cq = gf + -1
dg:
	gg = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = base.B2i32(gg == aH) | base.B2i32(gg == O)
	if cr != 0 {
		D = cr
		goto c
	}
	if cq != 0 {
		cp = cp + 4
		cq = cq + -1
		goto dg
	}
	D = cr
	goto c
df:
	lS = m.G14
	bA = base.B2i32(O == lS)
	goto H
dc:
	cw = j
dh:
	if cw == 0 {
		goto di
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if gm != O {
		cw = gm
		goto dh
	}
	D = gi
	goto c
dd:
	cu = ct + 16
	cv = gj + -1
dj:
	gk = *(*int32)(unsafe.Add(a, uint32(cu)))
	gl = base.B2i32(gk == O)
	if gk == O {
		D = gl
		goto c
	}
	if cv != 0 {
		cu = cu + 4
		cv = cv + -1
		goto dj
	}
	D = gl
	goto c
di:
	lT = m.G14
	D = base.B2i32(O == lT)
	goto c
bU:
	lY = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	y = lY
	goto bV
bW:
	gr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gr {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gr + 1
dk:
	if f == 0 {
		gs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = gs + 41351
		lZ = m.G27
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
		l5 = m.Env.PyErr_Format(m, l4, gs+11168, b)
		a = m.M
		gt = 0
		Z = y
		aa = b
		ab = gt
		ac = y
		ad = g
		ae = cy
		af = gt
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	gu = 0
	bB = m.Env.PyObject_VectorcallMethod(m, l7, b+88, int32(-2147483646), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gv {
		goto X
	}
	cz = gv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		gx = cz
		goto dl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gw {
		goto X
	}
	gx = gw
dl:
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gy
	if gy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if bB == 0 {
		l = f
		n = g
		o = cy
		p = gu
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gz {
		goto a9
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gA
	if gA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a9:
	l8 = m.G5
	gB = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < gB {
		goto dm
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = gB + 1
dm:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gC = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gC {
		goto ba
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gD
	if gD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bc:
	gI = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = ah
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	if bC == gJ {
		goto Y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gK {
		goto Y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gL
	if gL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	if q == 0 {
		goto Z
	}
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gM {
		goto Z
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gN
	if gN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	ma = m.G5
	if r == 0 {
		aK = ma
		aL = b
		aM = f
		aN = g
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	mb = m.G5
	if 1073741823 < gO {
		aK = mb
		aL = b
		aM = f
		aN = g
		goto j
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gP
	mc = m.G5
	if gP != 0 {
		aK = mc
		aL = b
		aM = f
		aN = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	md = m.G5
	aK = md
	aL = b
	aM = f
	aN = g
	goto j
c4:
	me = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	k = me
	goto c5
db:
	g9 = *(*int32)(unsafe.Add(a, uint32(S)+88))
	mr = m.G70
	bb = 0
	if g9 == bb {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	al = *(*int32)(unsafe.Add(a, uint32(mr)))
	if aJ == al {
		goto aa
	}
	ms = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ms)+84))
	if ha&67108864 == 0 {
		goto dn
	}
	mt = Fn10800(m, aJ, al)
	a = m.M
	cQ = mt
bd:
	if cQ == 0 {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
aa:
	hf = m.G1
	Fn10781(m, hf+85463, T, hf+933)
	a = m.M
	Fn10782(m, S, b+124, b+120, b+116)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hg + 1
do:
	mB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[46])))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mC)+72))
	if hi == 0 {
		goto dp
	}
	mD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, hh)
	a = m.M
	F = mD
dq:
	cR = 1163
	if F != 0 {
		goto dr
	}
	h = 0
	U = cR
e:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	if h == bN {
		goto t
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ia {
		goto t
	}
	cW = ia + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		ic = cW
		goto ds
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ib {
		goto t
	}
	ic = ib
ds:
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ie = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ie)))
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(ie))) = cX
	if Y == cX {
		goto dt
	}
	m9 = m.G5
	if Y != m9 {
		goto du
	}
dt:
	if Y == 0 {
		goto ab
	}
	ig = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ig {
		goto ab
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ih
	if ih != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	ik = 0
	be = ik
	bf = ik
	il = cX
dv:
	Fn10782(m, bc, b+112, b+108, b+104)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < im {
		goto be
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = in
	if in != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	io = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = il
	if bO == 0 {
		goto ac
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ip {
		goto ac
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iq
	if iq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ac:
	if bf == 0 {
		goto ad
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ir {
		goto ad
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = is
	if is != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ad:
	if be == 0 {
		goto ae
	}
	it = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < it {
		goto ae
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iu
	if iu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto bf
	}
	na = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if na == aW {
		goto bf
	}
	nb = m.Env.PyException_SetTraceback(m, bQ, aW)
	a = m.M
bf:
	bR = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = bQ
	if bR == 0 {
		goto af
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iv {
		goto af
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iw
	if iw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	if bP == 0 {
		goto ag
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ix {
		goto ag
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iy
	if iy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ag:
	if aW == 0 {
		goto ah
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iz {
		goto ah
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iA
	if iA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	l = f
	n = g
	o = U
	p = bS
	goto a
a7:
	mn = m.Env.PyErr_GivenExceptionMatches(m, k, aI)
	a = m.M
	if mn != 0 {
		goto S
	}
	mo = m.Env.PyErr_GivenExceptionMatches(m, k, P)
	a = m.M
	g0 = mo
	goto da
c6:
	gV = 1
	if k == P {
		E = gV
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cJ == 0 {
		goto dw
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= gW {
		goto dx
	}
	bD = 0
	goto T
c9:
	mk = m.G14
	if aI == mk {
		E = ba
		goto d
	}
	cI = k
dy:
	if cI == 0 {
		goto dz
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if gU != P {
		cI = gU
		goto dy
	}
	E = ba
	goto d
c7:
	gS = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if !(1 <= gS) {
		bD = 0
		goto T
	}
	cF = cD + 16
	cG = gS + -1
dA:
	gT = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = base.B2i32(gT == aI) | base.B2i32(gT == P)
	if cH != 0 {
		E = cH
		goto d
	}
	if cG != 0 {
		cF = cF + 4
		cG = cG + -1
		goto dA
	}
	E = cH
	goto d
dz:
	ml = m.G14
	bD = base.B2i32(P == ml)
	goto T
dw:
	cM = k
dB:
	if cM == 0 {
		goto dC
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if gZ != P {
		cM = gZ
		goto dB
	}
	E = gV
	goto d
dx:
	cK = cJ + 16
	cL = gW + -1
dD:
	gX = *(*int32)(unsafe.Add(a, uint32(cK)))
	gY = base.B2i32(gX == P)
	if gX == P {
		E = gY
		goto d
	}
	if cL != 0 {
		cK = cK + 4
		cL = cL + -1
		goto dD
	}
	E = gY
	goto d
dC:
	mm = m.G14
	E = base.B2i32(P == mm)
	goto d
dn:
	mu = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+84))
	if -1 < mv {
		goto u
	}
	if -1 < ha {
		goto u
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if mw&1073741824 == 0 {
		goto u
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if mx&64 == 0 {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	if cN == 0 {
		goto dE
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if hb < 1 {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
	cO = cN + 16
	hc = hb
dF:
	my = *(*int32)(unsafe.Add(a, uint32(cO)))
	if my == al {
		goto aa
	}
	hd = hc + -1
	if hd == 0 {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
	cO = cO + 4
	hc = hd
	goto dF
u:
	mA = m.Env.PyErr_GivenExceptionMatches(m, aJ, al)
	a = m.M
	cQ = mA
	goto bd
dE:
	cP = aJ
dG:
	if cP == 0 {
		goto dH
	}
	he = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if he != al {
		cP = he
		goto dG
	}
	goto aa
dH:
	mz = m.G14
	cQ = base.B2i32(al == mz)
	goto bd
dp:
	mE = m.Env.PyObject_GetAttr(m, c, hh)
	a = m.M
	F = mE
	goto dq
dr:
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hj + 1
dI:
	mF = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[47])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hl == 0 {
		goto dJ
	}
	mH = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	aU = mH
dK:
	if aU == 0 {
		h = F
		U = cR
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bI = m.Env.PyObject_VectorcallMethod(m, mK, b+88, int32(-2147483646), int32(0))
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hm {
		goto bg
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hn
	if hn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ho {
		goto bh
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	if hp != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bh:
	hq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hq {
		goto bi
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hr
	if hr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	cS = 0
	if bI == cS {
		h = cS
		U = cR
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bj:
	mL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[42])))
	mM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if hv == 0 {
		goto dL
	}
	mN = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, c, hu)
	a = m.M
	Q = mN
dM:
	hw = 1164
	if Q == 0 {
		h = cS
		U = hw
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = hx + 1
dN:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bJ = m.Env.PyObject_VectorcallMethod(m, mQ, b+88, int32(-2147483647), cT)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hy {
		goto ai
	}
	cU = hy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		hA = cU
		goto dO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hz {
		goto ai
	}
	hA = hz
dO:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hB
	if hB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	if bJ == 0 {
		h = cT
		U = hw
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hC {
		goto bk
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hD
	if hD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bk:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[62])))
	hG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[48])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(mR)+76))
	if hH == 0 {
		goto dP
	}
	mS = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, c, hG, hF)
	a = m.M
	hI = mS
dQ:
	hJ = 0
	if hJ <= hI {
		goto dR
	}
	h = hJ
	U = 1165
	goto e
dJ:
	mI = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	aU = mI
	goto dK
dL:
	mO = m.Env.PyObject_GetAttr(m, c, hu)
	a = m.M
	Q = mO
	goto dM
dP:
	mT = m.Env.PyObject_SetAttr(m, c, hG, hF)
	a = m.M
	hI = mT
	goto dQ
dR:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	hL = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bK = 0
	bL = m.Env.PyObject_VectorcallMethod(m, mV, b+88, int32(-2147483645), bK)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hM {
		goto bl
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	if hN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bl:
	if bL == 0 {
		h = bK
		U = 1166
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hO {
		goto bm
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP
	if hP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bm:
	mW = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[52])))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hR == 0 {
		goto dT
	}
	mY = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, c, hQ)
	a = m.M
	aV = mY
dU:
	if aV != 0 {
		goto dV
	}
	h = bK
	U = 1167
	goto e
dT:
	mZ = m.Env.PyObject_GetAttr(m, c, hQ)
	a = m.M
	aV = mZ
	goto dU
dV:
	hS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hS {
		goto bn
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hT
	if hT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bn:
	m0 = m.G5
	if aV == m0 {
		goto aj
	}
	m1 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[52])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hV == 0 {
		goto dW
	}
	m3 = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	R = m3
dX:
	hW = 1168
	if R == 0 {
		h = bK
		U = hW
		goto e
	}
	hX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hX + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	hY = 0
	bM = m.Env.PyObject_VectorcallMethod(m, m6, b+88, int32(-2147483646), hY)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hZ {
		goto ak
	}
	cV = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		h1 = cV
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto ak
	}
	h1 = h0
dZ:
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	if bM == 0 {
		h = hY
		U = hW
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h3 {
		goto aj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = h4
	if h4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aj:
	h5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h5 {
		goto bo
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h6
	if h6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10759(m, m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h7 {
		goto bp
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h8
	if h8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bp:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h9
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10759(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h9
	Fn10783(m, S, q, ah, r)
	a = m.M
	a2 = f
	a3 = g
	goto o
dW:
	m4 = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	R = m4
	goto dX
du:
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ii {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ii + 1
d0:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bd != 0 {
		goto d1
	}
	cZ = 0
bq:
	be = cZ
	bf = cY
	il = Y
	goto dv
d1:
	ij = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ij {
		cZ = bd
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ij + 1
	cZ = bd
	goto bq
}
func Fn12657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jd, b, bB, je, cv, cw, dh, cx, di, cy, dj, cz, dk, cA, dl, cB int32
	var dm, cC, jf, jg, dn, jh, do, ji, dp, aH, dq, jj, dr, jk, ds, aI int32
	var jl, cD, jm, cE, jn, cF, jo, cG, bC, dt, du, bD, dv, cH, cI, cJ int32
	var dw, cK, dx, cL, dy, cM, dz, jp, dA, jq, dB, cN, jr, dC, js, dD int32
	var a7, jt, dE, dF, ju, jv, jw, ag, U, ah, jx, jy, jz, c, dG, dH int32
	var B, jA, dI, dJ, bE, cO, jB, jC, jD, dK, dL, jE, jF, u, dM, dN int32
	var dO, dP, jG, jH, bF, dQ, cP, dR, dS, dT, dU, dV, jI, dW, jJ, dX int32
	var jK, jL, ai, dY, jM, jN, jO, dZ, d0, jP, d1, jQ, d2, jR, jS, d3 int32
	var d4, d5, jT, jU, aj, d6, d7, jV, d8, jW, d9, jX, jY, ea, eb, ec int32
	var ed, jZ, ee, j0, ef, j1, j2, eg, j3, ak, j4, eh, j5, ei, j6, j7 int32
	var ej, ek, el, em, en, eo, ep, j8, eq, j9, ka, er, kb, es, kc, et int32
	var kd, ke, kf, kg, eu, kh, ki, V, kj, ev, kk, ew, kl, km, w, x int32
	var ex, ey, kn, ez, ko, eA, kp, kq, aJ, cQ, kr, ks, cR, cS, eB, eC int32
	var eD, eE, cT, eF, eG, a8, n, eH, eI, eJ, eK, kt, eL, ku, eM, kv int32
	var kw, o, kx, ky, W, kz, eN, kA, eO, kB, kC, C, X, eP, eQ, kD int32
	var kE, cU, cV, eR, eS, eT, eU, a9, eV, cW, eW, f, eX, eY, eZ, kF int32
	var kG, Y, kH, e0, kI, e1, kJ, kK, D, e2, e3, e4, e5, e6, bG, e7 int32
	var e8, kL, kM, cX, cY, e9, fa, fb, fc, ba, fd, fe, cZ, d, ff, fg int32
	var c0, kN, kO, Z, kP, fh, kQ, fi, kR, kS, E, fj, fk, kT, kU, c1 int32
	var c2, fl, fm, fn, fo, bb, fp, fq, c3, e, fr, fs, c4, kV, kW, kX int32
	var kY, ft, fu, kZ, k0, k1, k2, fv, fw, k3, k4, k5, k6, fx, fy, k7 int32
	var fz, k8, fA, k9, la, lb, lc, fB, fC, ld, fD, le, fE, lf, lg, lh int32
	var li, fF, fG, lj, fH, lk, fI, ll, lm, ln, lo, fJ, fK, bH, lp, lq int32
	var bI, lr, ls, bc, aK, fL, fM, lt, lu, aa, lv, fN, lw, fO, lx, ly int32
	var y, fP, fQ, lz, fR, lA, fS, lB, lC, aL, fT, fU, fV, bJ, lD, lE int32
	var c5, c6, fW, fX, fY, fZ, f0, c7, f1, bd, lF, bK, f2, f3, f4, f5 int32
	var f6, f7, f8, lG, f9, lH, ga, lI, lJ, r, gb, lK, gc, lL, gd, lM int32
	var lN, F, lO, ge, lP, gf, lQ, lR, aM, gg, gh, gi, gj, lS, lT, bL int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, lU, lV, ab, lW, gu, lX, gv int32
	var lY, lZ, q, gw, gx, c8, gy, l4, l5, gz, gA, l6, l7, gB, gC, l8 int32
	var l9, gD, gE, ma, mb, gF, gG, mc, md, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, me, mf, mg, mh, gP, gQ, gR, gS, mi, gT, mj, gU, mk, ml, al int32
	var mm, mn, G, gV, gW, be, g, mo, mp, mq, mr, gX, gY, ms, mt, mu int32
	var mv, gZ, g0, mw, mx, ac, my, g1, mz, g2, mA, mB, v, g3, g4, g5 int32
	var g6, mC, mD, z, g7, c9, g8, g9, ha, mE, mF, mG, mH, hb, hc, hd int32
	var he, mI, mJ, mK, mL, hf, hg, mM, hh, mN, hi, mO, mP, p, hj, mQ int32
	var hk, mR, hl, mS, mT, H, da, mU, hm, mV, hn, mW, mX, ad, ho, hp int32
	var hq, mY, hr, mZ, hs, m0, m1, am, ht, m2, hu, m3, hv, m4, m5, aN int32
	var m6, m7, bM, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, m8 int32
	var m9, hI, na, hJ, nb, nc, s, hK, nd, ne, ae, nf, hL, ng, hM, nh int32
	var ni, aO, hN, hO, hP, nj, nk, nl, bN, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, bO, h1, h2, h3, h4, h5, h6, h7, bf, h8, h9, ia int32
	var ib, ic, id, db, h, i, j, k, l, ie, I, J, K, L, N, O int32
	var P, Q, A, R, S, T, ig, ih, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, ii, ij, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, ik, il, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, b0, b1, b2, b3, b4, b5, b6, b7, b8, im, in, an int32
	var ao, ap, aq, ar, as, at, au, io, ip, dc, dd, de, bz, b9, ca, cb int32
	var cc, cd, ce, cf, cg, iq, ir, is, it, iu, iv, iw, ix, iy, iz, av int32
	var aw, ax, aZ, ay, az, aA, iA, df, a0, a1, a2, a3, a4, a5, a6, iB int32
	var iC, aB, aC, aD, aE, aF, aG, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, t, iN, af, ch, iO, iP, ci, iQ, iR, cj, iS, iT, ck, iU, iV int32
	var cl, iW, iX, cm, iY, iZ, cn, co, nm, nn, no, cp, i0, i1, cq, i2 int32
	var i3, cr, i4, i5, cs, i6, i7, ct, i8, i9, cu, ja, jb, jc, bA int32
	var dg, np, nq, nr int64
	_, _, _ = jt, jw, no
	jd = m.G0
	b = jd - 128
	m.G0 = b
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	bB = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	np = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nr
	if l3 == 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto p
	}
	if cv == 0 {
		goto O
	}
	switch l2 {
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
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 30434
	jt = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto a9
	}
	dE = a7 + 6331
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	if l2 < 4 {
		goto bb
	}
	dF = 6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	ju = m.G10
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, a7+123345, b)
	a = m.M
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cq == 0 {
		goto q
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i2 {
		goto q
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i3
	if i3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto r
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i4 {
		goto r
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i5
	if i5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
r:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto s
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < i6 {
		goto s
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = i7
	if i7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
t:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto u
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ja {
		goto u
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jb
	if jb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
u:
	jc = m.G1
	Fn12445(m, jc+99456, 632, jc+903)
	a = m.M
	bA = 0
i:
	m.G0 = b + 128
	return bA
p:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto h
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i0 {
		goto h
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i1
	if i1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 30434
	nm = m.G10
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, co+123345, b+32)
	a = m.M
	goto p
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 0 {
		goto bd
	}
	jx = m.G1
	jy = m.G6
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	m.Env.PyErr_SetString(m, jz, jx+54851)
	a = m.M
	t = 633
b:
	iN = m.G1
	Fn12445(m, iN+99456, t, iN+903)
	a = m.M
	af = 0
k:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ch == 0 {
		goto v
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iO {
		goto v
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iP
	if iP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
v:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ci == 0 {
		goto w
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		goto w
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cj == 0 {
		goto x
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iS {
		goto x
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iT
	if iT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ck == 0 {
		goto y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iU {
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iV
	if iV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cl == 0 {
		goto z
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iW {
		goto z
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iX
	if iX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cm == 0 {
		bA = af
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iY {
		bA = af
		goto i
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iZ
	if iZ != 0 {
		bA = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bA = af
	goto i
O:
	cG = 0
	switch l2 + -4 {
	case 0:
		cH = cG
		cI = cG
		goto V
	case 1:
		du = cG
		goto W
	case 2:
		goto be
	default:
		goto a8
	}
P:
	cC = 0
	jf = m.G1
	jg = Fn12564(m, l3, l1+l2<<2, b+64, cC, b+96, l2, cv, jf+103078, cC)
	a = m.M
	if jg < cC {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn != 0 {
		aH = dn
		goto bf
	}
	jh = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < do {
		goto bg
	}
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(ji))) = do + 1
bg:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
	aH = dp
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		aI = dq
		goto bh
	}
	jj = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < dr {
		goto bi
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = dr + 1
bi:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	aI = ds
bh:
	if 3 < uint32(l2) {
		ag = aI
		U = aH
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jl != 0 {
		goto bj
	}
	cn = l2
	goto j
Q:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	goto P
R:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dl + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	goto Q
S:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dk {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dk + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	goto R
T:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dj + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	goto S
U:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	di = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < di {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = di + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	goto T
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dh {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dh + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	goto U
bj:
	cD = l2 + 1
	if cD == 4 {
		ag = aI
		U = aH
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b+96+cD<<2)))
	if jm == 0 {
		cn = cD
		goto j
	}
	cE = l2 + 2
	if cE == 4 {
		ag = aI
		U = aH
		goto c
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b+96+cE<<2)))
	if jn == 0 {
		cn = cE
		goto j
	}
	cF = l2 + 3
	if cF == 4 {
		ag = aI
		U = aH
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b+96+cF<<2)))
	if jo == 0 {
		cn = cF
		goto j
	}
	ag = aI
	U = aH
	goto c
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dx + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < dy {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = dy + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dz {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dz + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	if cI != 0 {
		cN = cI
		goto bu
	}
	jp = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < dA {
		goto bv
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = dA + 1
bv:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dB
	cN = dB
bu:
	if cH != 0 {
		ag = cH
		U = cN
		goto c
	}
	jr = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < dC {
		goto bw
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = dC + 1
bw:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	ag = dD
	U = cN
	goto c
W:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dv + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	cH = du
	cI = bD
	goto V
be:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dt + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	du = bC
	goto W
a9:
	dE = a7 + 7301
	goto ba
bb:
	dF = 4
	goto bc
bd:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG + 1
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dI = b + 68
	dJ = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[70])))
	cO = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[71])))
	if cO != jB {
		goto bA
	}
	dK = 24
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(bE+dK)))
	if dL == 0 {
		goto X
	}
	jE = m.T0[dL].(func(*base.Module, int32, int32, int32, int32) int32)(m, bE, dI, -2147483646, 0)
	a = m.M
	u = jE
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dM {
		goto Y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dN
	if dN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	dO = 633
	if u == 0 {
		t = dO
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dP + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bF = m.Env.PyObject_VectorcallMethod(m, jH, b+64, int32(-2147483645), int32(0))
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto A
	}
	cP = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		dS = cP
		goto bE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bE:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bF == 0 {
		t = dO
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dU {
		goto Z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dV
	if dV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	jI = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[73])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if dX == 0 {
		goto bF
	}
	jK = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	ai = jK
bG:
	if ai != 0 {
		goto bH
	}
	t = 634
	goto b
X:
	jF = m.Env.PyObject_VectorcallDict(m, bE, dI, int32(-2147483646), int32(0))
	a = m.M
	u = jF
	goto bC
bA:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+85)))
	if jC&8 == 0 {
		goto X
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	dK = jD
	goto bB
bF:
	jL = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	ai = jL
	goto bG
bH:
	dY = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[74])))
	jO = m.Env.PyObject_SetItem(m, ai, jN, B)
	a = m.M
	if dY <= jO {
		goto bI
	}
	dc = ai
	dd = dY
	de = 634
aa:
	bz = 0
	b9 = dc
	ca = dd
	cb = bz
	cc = bz
	cd = de
	ce = bz
	cf = bz
	cg = bz
bJ:
	iq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iq {
		av = ca
		aw = cb
		ax = cc
		aZ = cd
		ay = ce
		az = cf
		aA = cg
		goto g
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ir
	if ir != 0 {
		av = ca
		aw = cb
		ax = cc
		aZ = cd
		ay = ce
		az = cf
		aA = cg
		goto g
	}
	is = b9
	it = ca
	iu = cb
	iv = cc
	iw = cd
	ix = ce
	iy = cf
	iz = cg
bK:
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	av = it
	aw = iu
	ax = iv
	aZ = iw
	ay = ix
	az = iy
	aA = iz
g:
	iA = m.G1
	Fn12445(m, iA+99456, aZ, iA+903)
	a = m.M
	df = 0
	if av == df {
		aB = df
		aC = aw
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto B
	}
	a0 = df
	a1 = av
	a2 = aw
	a3 = ax
	a4 = ay
	a5 = az
	a6 = aA
C:
	iB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iB {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		aF = a5
		aG = a6
		goto B
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iC
	if iC != 0 {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		aF = a5
		aG = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aB = a0
	aC = a2
	aD = a3
	aE = a4
	aF = a5
	aG = a6
B:
	if aC == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if aD == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if aF == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if aE == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if aG == 0 {
		af = aB
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iL {
		af = aB
		goto k
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iM
	if iM != 0 {
		af = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = aB
	goto k
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto ab
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0
	if d0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	jP = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[75])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(jQ)+76))
	if d2 == 0 {
		goto bL
	}
	jR = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, d1, B)
	a = m.M
	d3 = jR
bM:
	if 0 <= d3 {
		goto bN
	}
	t = 635
	goto b
bL:
	jS = m.Env.PyObject_SetAttr(m, c, d1, B)
	a = m.M
	d3 = jS
	goto bM
bN:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d4 + 1
bO:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aj = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto ac
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if aj == 0 {
		t = 636
		goto b
	}
	jV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[77])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if d9 == 0 {
		goto bP
	}
	jX = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, c, d8, aj)
	a = m.M
	ea = jX
bQ:
	eb = 0
	if eb <= ea {
		goto bR
	}
	dc = aj
	dd = eb
	de = 636
	goto aa
bP:
	jY = m.Env.PyObject_SetAttr(m, c, d8, aj)
	a = m.M
	ea = jY
	goto bQ
bR:
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ec {
		goto ad
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ed
	if ed != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	jZ = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[78])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if ef == 0 {
		goto bS
	}
	j1 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, dH)
	a = m.M
	eg = j1
bT:
	if 0 <= eg {
		goto bU
	}
	t = 637
	goto b
bS:
	j2 = m.Env.PyObject_SetAttr(m, c, ee, dH)
	a = m.M
	eg = j2
	goto bT
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j3 = m.G38
	ak = Fn12434(m, j3, b+68, -2147483648, 0)
	a = m.M
	if ak == 0 {
		t = 638
		goto b
	}
	j4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[79])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if ei == 0 {
		goto bV
	}
	j6 = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, c, eh, ak)
	a = m.M
	ej = j6
bW:
	ek = 0
	if ek <= ej {
		goto bX
	}
	dc = ak
	dd = ek
	de = 638
	goto aa
bV:
	j7 = m.Env.PyObject_SetAttr(m, c, eh, ak)
	a = m.M
	ej = j7
	goto bW
bX:
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto ae
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[80])))
	ep = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[81])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if eq == 0 {
		goto bY
	}
	j9 = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, ep, eo)
	a = m.M
	er = j9
bZ:
	if 0 <= er {
		goto b0
	}
	t = 639
	goto b
bY:
	ka = m.Env.PyObject_SetAttr(m, c, ep, eo)
	a = m.M
	er = ka
	goto bZ
b0:
	kb = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[82])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if et == 0 {
		goto b1
	}
	kd = m.G30
	ke = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, c, es, kd)
	a = m.M
	eu = ke
b2:
	if 0 <= eu {
		goto b3
	}
	t = 640
	goto b
b1:
	kf = m.G30
	kg = m.Env.PyObject_SetAttr(m, c, es, kf)
	a = m.M
	eu = kg
	goto b2
b3:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[83])))
	V = Fn12432(m, ki)
	a = m.M
	if V == 0 {
		t = 642
		goto b
	}
	kj = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[84])))
	kk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if ew == 0 {
		goto b4
	}
	kl = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, V, ev)
	a = m.M
	w = kl
b5:
	if w != 0 {
		goto b6
	}
	x = 0
	I = x
	J = x
	K = x
	L = x
	N = 642
	O = x
	P = x
	Q = x
	A = V
	R = x
	S = x
	T = x
d:
	ig = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ig {
		goto af
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ih
	if ih != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	if T == 0 {
		bg = I
		bh = J
		bi = K
		bj = L
		bk = N
		bl = O
		bm = P
		bn = Q
		bo = R
		bp = S
		goto H
	}
	bP = I
	bQ = J
	bR = K
	bS = L
	bT = N
	bU = O
	bV = P
	bW = Q
	bX = R
	bY = S
	bZ = T
b7:
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ii {
		bg = bP
		bh = bQ
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		bn = bW
		bo = bX
		bp = bY
		goto H
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ij
	if ij != 0 {
		bg = bP
		bh = bQ
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		bn = bW
		bo = bX
		bp = bY
		goto H
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bg = bP
	bh = bQ
	bi = bR
	bj = bS
	bk = bT
	bl = bU
	bm = bV
	bn = bW
	bo = bX
	bp = bY
H:
	if bp == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		bw = bm
		bx = bn
		by = bo
		goto I
	}
	aP = bg
	aQ = bh
	aR = bi
	aS = bj
	aT = bk
	aU = bl
	aV = bm
	aW = bn
	aX = bo
	aY = bp
J:
	ik = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ik {
		bq = aP
		br = aQ
		bs = aR
		bt = aS
		bu = aT
		bv = aU
		bw = aV
		bx = aW
		by = aX
		goto I
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = il
	if il != 0 {
		bq = aP
		br = aQ
		bs = aR
		bt = aS
		bu = aT
		bv = aU
		bw = aV
		bx = aW
		by = aX
		goto I
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	bq = aP
	br = aQ
	bs = aR
	bt = aS
	bu = aT
	bv = aU
	bw = aV
	bx = aW
	by = aX
I:
	if by == 0 {
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = bx
		goto K
	}
	b0 = bq
	b1 = br
	b2 = bs
	b3 = bt
	b4 = bu
	b5 = bv
	b6 = bw
	b7 = bx
	b8 = by
b8:
	im = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < im {
		an = b0
		ao = b1
		ap = b2
		aq = b3
		ar = b4
		as = b5
		at = b6
		au = b7
		goto K
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = in
	if in != 0 {
		an = b0
		ao = b1
		ap = b2
		aq = b3
		ar = b4
		as = b5
		at = b6
		au = b7
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	an = b0
	ao = b1
	ap = b2
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = b7
K:
	if an == 0 {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	is = an
	it = ao
	iu = ap
	iv = aq
	iw = ar
	ix = as
	iy = at
	iz = au
	goto bK
b4:
	km = m.Env.PyObject_GetAttr(m, V, ev)
	a = m.M
	w = km
	goto b5
b6:
	ex = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	kn = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[77])))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eA == 0 {
		goto b9
	}
	kp = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	aJ = kp
ca:
	if aJ != 0 {
		goto cb
	}
	cQ = 0
	e2 = cQ
	e3 = cQ
	e4 = cQ
	e5 = 642
	e6 = w
cc:
	bG = 0
	b0 = bG
	b1 = e2
	b2 = e3
	b3 = e4
	b4 = e5
	b5 = bG
	b6 = bG
	b7 = bG
	b8 = e6
	goto b8
b9:
	kq = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	aJ = kq
	goto ca
a:
	ie = m.G1
	Fn12445(m, ie+99456, h, ie+903)
	a = m.M
	a0 = 0
	a1 = n
	a2 = o
	a3 = i
	a4 = j
	a5 = k
	a6 = l
	goto C
ah:
	db = 0
	h = ic
	i = db
	j = db
	k = db
	l = id
	goto a
ai:
	ic = ib
	id = 0
	goto ah
aj:
	ia = 0
	h = 645
	i = f
	j = ia
	k = ia
	l = h9
	goto a
cd:
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e7 {
		goto ak
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e8
	if e8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	kL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kM = m.G43
	if kL == kM {
		goto ce
	}
	ba = D
	fd = -2147483647
	fe = b + 68
	cZ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	d = Fn12434(m, ba, fe, fd, 0)
	a = m.M
	Fn12417(m, cZ)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
al:
	c0 = 0
	if d == c0 {
		h9 = c0
		goto aj
	}
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[85])))
	Z = Fn12432(m, kO)
	a = m.M
	if Z == 0 {
		h8 = c0
		goto am
	}
	kP = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[86])))
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fi == 0 {
		goto cg
	}
	kR = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, Z, fh)
	a = m.M
	E = kR
ch:
	if E != 0 {
		goto ci
	}
	fT = 646
	fU = 0
	fV = Z
cj:
	bJ = 0
	bP = bJ
	bQ = n
	bR = o
	bS = f
	bT = fT
	bU = fU
	bV = d
	bW = bJ
	bX = bJ
	bY = bJ
	bZ = fV
	goto b7
cb:
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ks = m.G43
	if kr == ks {
		goto ck
	}
	cT = 0
	eF = b + 68
	eG = -2147483647
	a8 = w
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	n = Fn12434(m, a8, eF, eG, 0)
	a = m.M
	Fn12417(m, cT)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto an
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto ao
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ao:
	if n != 0 {
		goto cm
	}
	t = 642
	goto b
ck:
	cR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eB {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eB + 1
cn:
	eC = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eC {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eC + 1
co:
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		goto ap
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eE
	if eE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	cT = cS
	eF = b + 64
	eG = 2
	a8 = cR
	goto cl
cm:
	kt = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[87])))
	ku = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if eM == 0 {
		goto cp
	}
	kv = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, n, eL)
	a = m.M
	o = kv
cq:
	if o != 0 {
		goto cr
	}
	ib = 643
	goto ai
cp:
	kw = m.Env.PyObject_GetAttr(m, n, eL)
	a = m.M
	o = kw
	goto cq
cr:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[85])))
	W = Fn12432(m, ky)
	a = m.M
	if W == 0 {
		ib = 644
		goto ai
	}
	kz = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[88])))
	kA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if eO == 0 {
		goto cs
	}
	kB = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, W, eN)
	a = m.M
	C = kB
ct:
	if C != 0 {
		goto cu
	}
	X = 0
	I = X
	J = n
	K = o
	L = X
	N = 644
	O = X
	P = X
	Q = X
	A = W
	R = X
	S = X
	T = X
	goto d
cs:
	kC = m.Env.PyObject_GetAttr(m, W, eN)
	a = m.M
	C = kC
	goto ct
cu:
	eP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eP {
		goto aq
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eQ
	if eQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	kD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kE = m.G43
	if kD == kE {
		goto cv
	}
	a9 = C
	eV = b + 68
	cW = 0
	eW = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	f = Fn12434(m, a9, eV, eW, 0)
	a = m.M
	Fn12417(m, cW)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eX {
		goto ar
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eY
	if eY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ar:
	eZ = 0
	if f != 0 {
		goto cx
	}
	ic = 644
	id = eZ
	goto ah
cv:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eR + 1
cy:
	eS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eS {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eS + 1
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	a9 = cU
	eV = b + 64
	cW = cV
	eW = 2
	goto cw
cx:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[85])))
	Y = Fn12432(m, kG)
	a = m.M
	if Y == 0 {
		h9 = eZ
		goto aj
	}
	kH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[89])))
	kI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if e1 == 0 {
		goto cA
	}
	kJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, Y, e0)
	a = m.M
	D = kJ
cB:
	if D != 0 {
		goto cd
	}
	e2 = n
	e3 = o
	e4 = f
	e5 = 645
	e6 = Y
	goto cc
cA:
	kK = m.Env.PyObject_GetAttr(m, Y, e0)
	a = m.M
	D = kK
	goto cB
ce:
	cX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e9 + 1
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fa {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fa + 1
cD:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto at
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ba = cX
	fd = 2
	fe = b + 64
	cZ = cY
	goto cf
am:
	h = 646
	i = f
	j = 0
	k = d
	l = h8
	goto a
cg:
	kS = m.Env.PyObject_GetAttr(m, Z, fh)
	a = m.M
	E = kS
	goto ch
L:
	h = 647
	i = f
	j = e
	k = d
	l = 0
	goto a
au:
	bf = 0
	I = bf
	J = n
	K = o
	L = f
	N = h6
	O = e
	P = d
	Q = bf
	A = h7
	R = bf
	S = bf
	T = bf
	goto d
cE:
	lD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lE = m.G43
	if lD == lE {
		goto cF
	}
	f0 = b + 68
	c7 = 0
	f1 = -2147483646
	bd = y
cG:
	lF = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bK = Fn12434(m, bd, f0, f1, 0)
	a = m.M
	Fn12417(m, c7)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f2 {
		goto av
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f3
	if f3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	f4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f4 {
		goto aw
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	if f5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	f6 = 0
	if bK != 0 {
		goto cH
	}
	h = 654
	i = f
	j = e
	k = d
	l = f6
	goto a
ci:
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fj {
		goto ax
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	kT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kU = m.G43
	if kT == kU {
		goto cI
	}
	bb = E
	fp = -2147483647
	fq = b + 68
	c3 = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	e = Fn12434(m, bb, fq, fp, 0)
	a = m.M
	Fn12417(m, c3)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	c4 = 0
	if e == c4 {
		h8 = c4
		goto am
	}
	kV = m.G31
	if f == kV {
		goto az
	}
	kW = m.G30
	if f == kW {
		goto az
	}
	kX = m.G5
	if f != kX {
		goto cK
	}
az:
	kY = m.G31
	fu = base.B2i32(f == kY)
cL:
	if fu != 0 {
		goto M
	}
	kZ = m.G31
	if d == kZ {
		goto aA
	}
	k0 = m.G30
	if d == k0 {
		goto aA
	}
	k1 = m.G5
	if d != k1 {
		goto cM
	}
aA:
	k2 = m.G31
	fw = base.B2i32(d == k2)
cN:
	if fw != 0 {
		goto M
	}
	k3 = m.G31
	if e == k3 {
		goto aB
	}
	k4 = m.G30
	if e == k4 {
		goto aB
	}
	k5 = m.G5
	if e != k5 {
		goto cO
	}
aB:
	k6 = m.G31
	fy = base.B2i32(e == k6)
cP:
	if fy != 0 {
		goto M
	}
	k7 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[75])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(k8)+76))
	if fA == 0 {
		goto cQ
	}
	k9 = m.G5
	la = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, c, fz, k9)
	a = m.M
	fB = la
cR:
	fC = 0
	if fC <= fB {
		goto cS
	}
	h = 648
	i = f
	j = e
	k = d
	l = fC
	goto a
cI:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fl {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fl + 1
cT:
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fm {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fm + 1
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	bb = c1
	fp = 2
	fq = b + 64
	c3 = c2
	goto cJ
cK:
	ft = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ft < 0 {
		goto L
	}
	fu = ft
	goto cL
M:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[83])))
	aa = Fn12432(m, lu)
	a = m.M
	if aa != 0 {
		goto cV
	}
	h = 654
	i = f
	j = e
	k = d
	l = c4
	goto a
cM:
	fv = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fv < 0 {
		goto L
	}
	fw = fv
	goto cN
cO:
	fx = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fx < 0 {
		goto L
	}
	fy = fx
	goto cP
cQ:
	lb = m.G5
	lc = m.Env.PyObject_SetAttr(m, c, fz, lb)
	a = m.M
	fB = lc
	goto cR
cS:
	ld = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[77])))
	le = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if fE == 0 {
		goto cW
	}
	lf = m.G5
	lg = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, c, fD, lf)
	a = m.M
	fF = lg
cX:
	fG = 0
	if fG <= fF {
		goto cY
	}
	h = 649
	i = f
	j = e
	k = d
	l = fG
	goto a
cW:
	lh = m.G5
	li = m.Env.PyObject_SetAttr(m, c, fD, lh)
	a = m.M
	fF = li
	goto cX
cY:
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[78])))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lk)+76))
	if fI == 0 {
		goto cZ
	}
	ll = m.G5
	lm = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, c, fH, ll)
	a = m.M
	fJ = lm
c0:
	fK = 0
	if fK <= fJ {
		goto c1
	}
	h = 650
	i = f
	j = e
	k = d
	l = fK
	goto a
cZ:
	ln = m.G5
	lo = m.Env.PyObject_SetAttr(m, c, fH, ln)
	a = m.M
	fJ = lo
	goto c0
c1:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	bI = 651
	lr = m.G25
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	bc = Fn12434(m, ls, b+68, -2147483647, bH)
	a = m.M
	if bc == bH {
		h = bI
		i = f
		j = e
		k = d
		l = bH
		goto a
	}
	aK = 0
	Fn12435(m, bc, aK, aK, aK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		h = bI
		i = f
		j = e
		k = d
		l = aK
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		h = bI
		i = f
		j = e
		k = d
		l = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	h = bI
	i = f
	j = e
	k = d
	l = aK
	goto a
cV:
	lv = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[91])))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fO == 0 {
		goto c2
	}
	lx = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, aa, fN)
	a = m.M
	y = lx
c3:
	if y != 0 {
		goto c4
	}
	h6 = 654
	h7 = aa
	goto au
c2:
	ly = m.Env.PyObject_GetAttr(m, aa, fN)
	a = m.M
	y = ly
	goto c3
c4:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto aD
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	lz = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[77])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fS == 0 {
		goto c5
	}
	lB = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	aL = lB
c6:
	if aL != 0 {
		goto cE
	}
	fT = 654
	fU = e
	fV = y
	goto cj
c5:
	lC = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	aL = lC
	goto c6
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fW {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fW + 1
c7:
	fX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fX {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX + 1
c8:
	fY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	f0 = b + 64
	c7 = c6
	f1 = 3
	bd = c5
	goto cG
cH:
	f7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aF:
	lG = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[92])))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if ga == 0 {
		goto c9
	}
	lI = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	r = lI
da:
	if r != 0 {
		goto db
	}
	h = 655
	i = f
	j = e
	k = d
	l = f6
	goto a
c9:
	lJ = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	r = lJ
	goto da
db:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gb + 1
dc:
	lK = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[78])))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gd == 0 {
		goto dd
	}
	lM = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, c, gc)
	a = m.M
	F = lM
de:
	if F != 0 {
		goto df
	}
	gg = 0
dg:
	gh = 0
	I = gh
	J = n
	K = o
	L = f
	N = 655
	O = e
	P = d
	Q = gh
	A = r
	R = gg
	S = 0
	T = r
	goto d
dd:
	lN = m.Env.PyObject_GetAttr(m, c, gc)
	a = m.M
	F = lN
	goto de
dh:
	gi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bL = m.Env.PyObject_VectorcallMethod(m, lT, b+64, int32(-2147483645), int32(0))
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gk {
		goto aH
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	if gl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto aI
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto aJ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	gr = 0
	if bL != 0 {
		goto di
	}
	h = 655
	i = f
	j = e
	k = d
	l = gr
	goto a
df:
	lO = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[94])))
	lP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gf == 0 {
		goto dj
	}
	lQ = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, F, ge)
	a = m.M
	aM = lQ
dk:
	if aM != 0 {
		goto dh
	}
	gg = F
	goto dg
dj:
	lR = m.Env.PyObject_GetAttr(m, F, ge)
	a = m.M
	aM = lR
	goto dk
di:
	gs = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aK:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[95])))
	ab = Fn12432(m, lV)
	a = m.M
	if ab == 0 {
		h = 668
		i = f
		j = e
		k = d
		l = gr
		goto a
	}
	lW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[96])))
	lX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if gv == 0 {
		goto dl
	}
	lY = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, ab, gu)
	a = m.M
	q = lY
dm:
	if q != 0 {
		goto dn
	}
	h6 = 668
	h7 = ab
	goto au
dl:
	lZ = m.Env.PyObject_GetAttr(m, ab, gu)
	a = m.M
	q = lZ
	goto dm
dn:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aL
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	c8 = 0
	gy = 668
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[97])))
	gz = Fn12433(m, q, l5)
	a = m.M
	if gz < c8 {
		h2 = gy
		h3 = c8
		h4 = q
		goto aM
	}
	if gz != 0 {
		goto l
	}
	gA = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[98])))
	gB = Fn12433(m, q, l7)
	a = m.M
	if gB < gA {
		bO = gA
		goto m
	}
	if gB != 0 {
		goto l
	}
	gC = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[99])))
	gD = Fn12433(m, q, l9)
	a = m.M
	if gD < gC {
		bO = gC
		goto m
	}
	if gD != 0 {
		goto l
	}
	gE = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[100])))
	gF = Fn12433(m, q, mb)
	a = m.M
	if gF < gE {
		bO = gE
		goto m
	}
	if gF != 0 {
		goto l
	}
	gG = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[101])))
	gH = Fn12433(m, q, md)
	a = m.M
	if gH < gG {
		bO = gG
		goto m
	}
	gI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gI {
		goto aN
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gJ
	if gJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	if gH != 0 {
		goto n
	}
	gK = m.G30
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < gL {
		g = gK
		goto e
	}
	gM = m.G30
	*(*int32)(unsafe.Add(a, uint32(gM))) = gL + 1
	g = gM
e:
	mo = m.G31
	if e == mo {
		goto aO
	}
	mp = m.G30
	if e == mp {
		goto aO
	}
	mq = m.G5
	if e != mq {
		goto do
	}
aO:
	mr = m.G31
	gY = base.B2i32(e == mr)
dp:
	if gY != 0 {
		goto aP
	}
	ms = m.G31
	if d == ms {
		goto aQ
	}
	mt = m.G30
	if d == mt {
		goto aQ
	}
	mu = m.G5
	if d != mu {
		goto dq
	}
aQ:
	mv = m.G31
	g0 = base.B2i32(d == mv)
dr:
	if g0 == 0 {
		goto f
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[95])))
	ac = Fn12432(m, mx)
	a = m.M
	if ac != 0 {
		goto ds
	}
	h = 671
	i = f
	j = e
	k = d
	l = g
	goto a
aM:
	h5 = 0
	aP = h5
	aQ = n
	aR = o
	aS = f
	aT = h2
	aU = e
	aV = d
	aW = h5
	aX = h3
	aY = h4
	goto J
m:
	h1 = 0
	aP = bO
	aQ = n
	aR = o
	aS = f
	aT = gy
	aU = e
	aV = d
	aW = h1
	aX = h1
	aY = q
	goto J
n:
	me = m.G31
	if d == me {
		goto aR
	}
	mf = m.G30
	if d == mf {
		goto aR
	}
	mg = m.G5
	if d != mg {
		goto dt
	}
aR:
	mh = m.G31
	gR = base.B2i32(d == mh)
du:
	if gR != 0 {
		goto dv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
	g = d
	goto e
l:
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
dt:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gP <= gQ {
		gR = gQ
		goto du
	}
	h = 669
	i = f
	j = e
	k = d
	l = gP
	goto a
dv:
	mi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[102])))
	mj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gU == 0 {
		goto dw
	}
	mk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, n, gT)
	a = m.M
	al = mk
dx:
	if al != 0 {
		goto dy
	}
	h = 669
	i = f
	j = e
	k = d
	l = 0
	goto a
dw:
	ml = m.Env.PyObject_GetAttr(m, n, gT)
	a = m.M
	al = ml
	goto dx
dy:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[80])))
	G = Fn12658(m, al, mn)
	a = m.M
	if G == 0 {
		h2 = 669
		h3 = 0
		h4 = al
		goto aM
	}
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gV {
		goto aS
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gW
	if gW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	if be == 1073741823 {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		g = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = G
	goto e
do:
	gX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= gX {
		gY = gX
		goto dp
	}
	h = 670
	i = f
	j = e
	k = d
	l = g
	goto a
f:
	m8 = m.G5
	if U == m8 {
		goto o
	}
	m9 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[92])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hJ == 0 {
		goto dz
	}
	nb = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, c, hI)
	a = m.M
	s = nb
dA:
	if s != 0 {
		goto dB
	}
	h = 679
	i = f
	j = e
	k = d
	l = g
	goto a
aP:
	mM = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[92])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if hi == 0 {
		goto dC
	}
	mO = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, hh)
	a = m.M
	p = mO
dD:
	if p != 0 {
		goto dE
	}
	h = 674
	i = f
	j = e
	k = d
	l = g
	goto a
dq:
	gZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto dr
	}
	h = 670
	i = f
	j = e
	k = d
	l = g
	goto a
ds:
	my = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[96])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if g2 == 0 {
		goto dF
	}
	mA = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, ac, g1)
	a = m.M
	v = mA
dG:
	if v != 0 {
		goto dH
	}
	aP = 0
	aQ = n
	aR = o
	aS = f
	aT = 671
	aU = e
	aV = d
	aW = g
	aX = c8
	aY = ac
	goto J
dF:
	mB = m.Env.PyObject_GetAttr(m, ac, g1)
	a = m.M
	v = mB
	goto dG
dH:
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g3 {
		goto aT
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g4
	if g4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	g5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g5 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g5 + 1
dI:
	g6 = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	z = m.Env.PyObject_VectorcallMethod(m, mD, b+64, int32(-2147483646), int32(0))
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g7 {
		goto N
	}
	c9 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		g9 = c9
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g8 {
		goto N
	}
	g9 = g8
dJ:
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ha
	if ha != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if z == 0 {
		h = 671
		i = f
		j = e
		k = d
		l = g
		goto a
	}
	mE = m.G31
	if z == mE {
		goto aU
	}
	mF = m.G30
	if z == mF {
		goto aU
	}
	mG = m.G5
	if z != mG {
		goto dK
	}
aU:
	mH = m.G31
	hc = base.B2i32(z == mH)
dL:
	hd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hd {
		goto aV
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = he
	if he != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	if hc != 0 {
		goto f
	}
	mI = m.G31
	if g == mI {
		goto aW
	}
	mJ = m.G30
	if g == mJ {
		goto aW
	}
	mK = m.G5
	if g != mK {
		goto dM
	}
aW:
	mL = m.G31
	hg = base.B2i32(g == mL)
dN:
	if hg != 0 {
		goto f
	}
	goto aP
dK:
	hb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= hb {
		hc = hb
		goto dL
	}
	b9 = z
	ca = n
	cb = o
	cc = f
	cd = 671
	ce = e
	cf = d
	cg = g
	goto bJ
dM:
	hf = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= hf {
		hg = hf
		goto dN
	}
	h = 672
	i = f
	j = e
	k = d
	l = g
	goto a
dC:
	mP = m.Env.PyObject_GetAttr(m, c, hh)
	a = m.M
	p = mP
	goto dD
dE:
	hj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hj {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hj + 1
dO:
	mQ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[92])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hl == 0 {
		goto dP
	}
	mS = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	H = mS
dQ:
	da = 0
	if H != 0 {
		goto dR
	}
	ho = 0
dS:
	I = da
	J = n
	K = o
	L = f
	N = 674
	O = e
	P = d
	Q = g
	A = p
	R = 0
	S = ho
	T = p
	goto d
dP:
	mT = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	H = mT
	goto dQ
dT:
	hp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hp {
		goto aX
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hq
	if hq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	mY = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[77])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if hs == 0 {
		goto dU
	}
	m0 = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	am = m0
dV:
	ht = 675
	if am != 0 {
		goto dW
	}
	I = da
	J = n
	K = o
	L = f
	N = ht
	O = e
	P = d
	Q = g
	A = p
	R = ad
	S = 0
	T = p
	goto d
dR:
	mU = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[105])))
	mV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hn == 0 {
		goto dX
	}
	mW = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, H, hm)
	a = m.M
	ad = mW
dY:
	if ad != 0 {
		goto dT
	}
	ho = H
	goto dS
dX:
	mX = m.Env.PyObject_GetAttr(m, H, hm)
	a = m.M
	ad = mX
	goto dY
dU:
	m1 = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	am = m1
	goto dV
dW:
	m2 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[106])))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if hv == 0 {
		goto dZ
	}
	m4 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, c, hu)
	a = m.M
	aN = m4
d0:
	if aN != 0 {
		goto d1
	}
	I = da
	J = n
	K = o
	L = f
	N = ht
	O = e
	P = d
	Q = g
	A = p
	R = ad
	S = am
	T = p
	goto d
dZ:
	m5 = m.Env.PyObject_GetAttr(m, c, hu)
	a = m.M
	aN = m5
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bM = m.Env.PyObject_VectorcallMethod(m, m7, b+64, int32(-2147483644), int32(0))
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hw {
		goto aY
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hx
	if hx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aY:
	hy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hy {
		goto aZ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hz
	if hz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto a0
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hB
	if hB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hC {
		goto a1
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hD
	if hD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	hE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bM == 0 {
		h = 674
		i = f
		j = e
		k = d
		l = g
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hG {
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hH
	if hH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto f
o:
	hY = m.G5
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < hZ {
		a0 = hY
		a1 = n
		a2 = o
		a3 = f
		a4 = e
		a5 = d
		a6 = g
		goto C
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ + 1
	a0 = h0
	a1 = n
	a2 = o
	a3 = f
	a4 = e
	a5 = d
	a6 = g
	goto C
dz:
	nc = m.Env.PyObject_GetAttr(m, c, hI)
	a = m.M
	s = nc
	goto dA
dB:
	hK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hK + 1
d2:
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[107])))
	ae = Fn12432(m, ne)
	a = m.M
	if ae != 0 {
		goto d3
	}
	hN = 0
d4:
	I = s
	J = n
	K = o
	L = f
	N = 679
	O = e
	P = d
	Q = g
	A = s
	R = 0
	S = hN
	T = 0
	goto d
d5:
	hO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hO {
		goto a3
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hP
	if hP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bN = m.Env.PyObject_VectorcallMethod(m, nl, b+64, int32(-2147483644), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hQ {
		goto a4
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hR
	if hR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	hS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hS {
		goto a5
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hT
	if hT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	hU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hU {
		goto a6
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hV
	if hV != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	if bN != 0 {
		goto d6
	}
	h = 679
	i = f
	j = e
	k = d
	l = g
	goto a
d3:
	nf = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[108])))
	ng = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hM == 0 {
		goto d7
	}
	nh = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ae, hL)
	a = m.M
	aO = nh
d8:
	if aO != 0 {
		goto d5
	}
	hN = ae
	goto d4
d7:
	ni = m.Env.PyObject_GetAttr(m, ae, hL)
	a = m.M
	aO = ni
	goto d8
d6:
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto o
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto o
}
func Fn12957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c7, jd, b, bd, c8, je, jf, c9, x, da, db, dc, jg, jh, dd, de int32
	var df, dg, bX, dh, bY, ji, di, jj, bZ, be, bf, dj, bg, aF, dk, b0 int32
	var b1, r, K, L, jk, jl, dl, jm, b2, dm, b3, dn, b4, do, b5, dp int32
	var dq, jn, jo, jp, dr, ds, jq, aG, jr, js, b6, jt, ju, jv, jw, dt int32
	var G, jx, jy, jz, jA, jB, b7, du, dv, dw, jC, b8, dx, jD, jE, dy int32
	var dz, dA, H, b9, dB, dC, dD, jF, ar, ca, jG, jH, i, dE, dF, dG int32
	var dH, jI, jJ, jK, jL, dI, dJ, N, jM, jN, jO, cb, dK, jP, jQ, cc int32
	var dL, cd, dM, jR, jS, jT, jU, aH, ce, dN, dO, jV, jW, jX, jY, aI int32
	var cf, dP, dQ, jZ, dR, dS, dT, aJ, cg, dU, dV, dW, dX, j0, dY, dZ int32
	var j1, j2, s, l, d0, j3, d1, j4, j5, j6, j7, aK, ch, d2, d3, j8 int32
	var d4, j9, ka, kb, kc, kd, d5, ke, d6, kf, aL, kg, d7, aM, d8, d9 int32
	var ci, ea, eb, d, h, ec, kh, cj, ki, aN, ed, ee, kj, kk, kl, ck int32
	var aO, aP, aQ, ef, eg, ab, km, eh, kn, ei, ko, kp, C, t, ej, ek int32
	var kq, kr, as, aR, el, em, cl, en, eo, O, ac, bh, bi, ep, I, eq int32
	var er, es, et, eu, ks, ev, ew, ad, kt, ex, ey, ku, kv, ez, j, kw int32
	var eA, eB, ae, eC, eD, eE, bj, kx, af, eF, ky, bk, cm, eG, eH, eI int32
	var eJ, aS, at, eK, eL, eM, aT, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var aU, kz, cn, ag, kA, eW, co, eX, cp, eY, kB, P, o, p, eZ, e0 int32
	var kC, cq, kD, aV, e1, e2, kE, kF, kG, e3, cr, kH, kI, e4, e5, ah int32
	var kJ, e6, kK, e7, kL, kM, D, e8, e9, aW, fa, kN, cs, fb, kO, kP int32
	var fc, kQ, ct, fd, kR, kS, fe, kT, kU, bl, cu, ff, fg, fh, fi, fj int32
	var aX, fk, fl, kV, kW, kX, bm, fm, fn, cv, fo, fp, fq, fr, bn, fs int32
	var ft, au, kY, cw, ai, kZ, fu, cx, fv, cy, fw, k0, Q, y, z, fx int32
	var k1, k2, av, aY, fy, fz, cz, fA, fB, v, bo, bp, E, k3, R, fC int32
	var aZ, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, bq, br, fX, fY, fZ, f0, k4, f1, aj, S, k5 int32
	var f2, k6, k7, k8, k9, la, cA, f3, f4, cB, f5, lb, f6, cC, f7, lc int32
	var ld, cD, cE, f8, u, le, cF, ak, lf, f9, cG, ga, cH, gb, lg, bs int32
	var bt, bu, gc, lh, li, J, lj, lk, a0, a1, gd, ge, cI, gf, gg, A int32
	var bv, w, bw, ll, al, gh, bx, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, lm, gt, ln, cJ, gu, gv, cK, gw, gx, cL, gy, gz, gA, gB, am int32
	var gC, gD, gE, gF, T, gG, a2, gH, a3, gI, n, F, gJ, lo, cM, lp int32
	var a4, gK, gL, lq, lr, ls, gM, q, lt, lu, lv, lw, gN, lx, gO, cN int32
	var gP, gQ, cO, gR, ly, gS, cP, gT, lz, a5, gU, cQ, cR, gV, lA, gW int32
	var cS, aw, lB, lC, lD, by, cT, gX, cU, gY, lE, gZ, cV, g0, lF, g1 int32
	var a6, cW, lG, bz, g2, g3, lH, lI, bA, g4, g5, g6, g7, g8, g9, bB int32
	var ha, hb, hc, lJ, hd, lK, cX, he, hf, cY, hg, hh, cZ, hi, hj, lL int32
	var lM, lN, c0, bC, hk, hl, hm, lO, c1, lP, lQ, hn, ho, hp, hq, hr int32
	var hs, lR, ht, lS, hu, lT, lU, lV, hv, lW, lX, lY, lZ, ax, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, bD, hH, hI, hJ, hK, hL, hM int32
	var l5, hN, l6, hO, l7, l8, l9, hP, ma, mb, mc, md, ay, hQ, hR, hS int32
	var me, hT, mf, mg, c2, hU, bE, bF, bG, bH, hV, bI, hW, hX, hY, hZ int32
	var h0, h1, bJ, bK, bL, bM, h2, h3, h4, U, V, W, bN, h5, h6, h7 int32
	var h8, h9, ia, ib, a7, bO, ic, id, bP, ie, ig, ih, az, aA, aB, aC int32
	var mh, ii, mi, mj, mk, ij, ml, mm, mn, mo, B, ik, il, im, in, mp int32
	var mq, mr, ms, mt, c3, io, ip, mu, c4, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, bQ, iz, iA, iB, iC, iD, iE, iF, iG, X, k, an, iH, iI int32
	var mv, mw, aD, aE, iJ, iK, c5, iL, iM, bR, Y, bS, ao, mx, my, ap int32
	var iN, c6, iO, iP, iQ, iR, iS, iT, iU, iV, bT, iW, iX, iY, iZ, i0 int32
	var i1, e, c, f, g, bU, i2, i3, a8, aq, a9, ba, bV, i4, i5, bW int32
	var i6, i7, i8, Z, bb, aa, bc, i9, ja, jb, jc int32
	_ = lI
	c7 = 0
	jd = m.G0
	b = jd - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c7
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bd < 1073741824 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
aB:
	c8 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c9 = 0
	x = m.Env.PyObject_VectorcallMethod(m, jf, b, int32(-2147483646), c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < da {
		goto aC
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = db
	if db != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if x != 0 {
		goto bJ
	}
	a8 = l1
	aq = b
	a9 = c9
	ba = 52
l:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bV == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
x:
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bW == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	i8 = m.G1
	Fn12914(m, i8+79719, ba, i8+2255)
	a = m.M
	Z = a8
	bb = aq
	aa = a9
	bc = 0
m:
	if aa == 0 {
		goto z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i9 {
		goto z
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ja
	if ja != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jb {
		goto A
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jc
	if jc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	m.G0 = bb + 32
	return bc
bI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if bd == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 2
	goto aB
bJ:
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jg = m.G20
	if dc == jg {
		goto bK
	}
	jh = m.G21
	if dc != jh {
		goto bL
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	dd = 0
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		bg = dd
		aF = dd
		goto B
	}
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	dg = 0
	bZ = df
	be = dg
	bf = dg
bM:
	if 1073741823 < bZ {
		bg = be
		aF = bf
		goto B
	}
	dj = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		bg = be
		aF = bf
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bg = be
	aF = bf
B:
	dk = 4
	b0 = b + dk
	b1 = b | dk
	r = 0
	K = bg
aD:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF != 0 {
		goto bN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if jk != jl {
		goto bO
	}
	if dl <= K {
		goto n
	}
	jm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(jm+K<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dm < 1073741824 {
		b4 = b2
		do = dm
		goto aE
	}
	b5 = b2
aF:
	H = b5
	b9 = K + 1
bP:
	if r == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		ar = H
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dD + 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = jF
bQ:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[111])))
	i = m.Env.PyObject_VectorcallMethod(m, jH, b, int32(-2147483647), ca)
	a = m.M
	if ar == ca {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if i != 0 {
		goto bR
	}
	e = l1
	c = b
	f = H
	g = 53
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bU == 0 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i2 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3
	if i3 != 0 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a8 = e
	aq = c
	a9 = f
	ba = g
	goto l
aG:
	km = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[112])))
	kn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ei == 0 {
		goto bS
	}
	ko = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, ab, eh)
	a = m.M
	C = ko
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	t = 61
	if C == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kr = m.G43
	if kq == kr {
		goto bU
	}
	O = 0
	ac = C
	bh = b0
	bi = -2147483648
E:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	I = Fn12936(m, ac, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if O == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < es {
		goto aI
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = et
	if et != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eu
	if I == eu {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	ks = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[113])))
	ad = m.Env.X_PyType_Lookup(m, ev, ew)
	a = m.M
	if ad == 0 {
		goto bV
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kt)+136))
	if ex != 0 {
		goto bW
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		j = ad
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ey + 1
	j = ad
aJ:
	kw = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[114])))
	ae = m.Env.X_PyType_Lookup(m, eA, eB)
	a = m.M
	if ae == 0 {
		goto bX
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+136))
	if eD != 0 {
		goto bY
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = ae
	eF = eC
b0:
	ky = m.G43
	if eF == ky {
		goto b1
	}
	aS = af
	at = 0
	eK = -2147483648
	eL = b0
b2:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aT = Fn12936(m, aS, eL, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	if at == eM {
		goto G
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto G
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR
	if aT == eR {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto aL
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aL:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto aM
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eV
	if eV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cn = kz
b3:
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ag == 0 {
		goto b4
	}
	kA = m.G5
	if ag != kA {
		goto b5
	}
b4:
	eW = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if eW != 0 {
		cn = eW
		goto b3
	}
	co = 0
	P = co
	o = co
	p = co
b6:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eZ
	e0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[115])))
	cq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[116])))
	kD = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cq, kD)
	a = m.M
	if aV == eZ {
		goto b7
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e1 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	ah = aV
b9:
	kJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[117])))
	kK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if e7 == 0 {
		goto ca
	}
	kL = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, ah, e6)
	a = m.M
	D = kL
cb:
	if D == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto aO
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aO:
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	if aW != 0 {
		goto cc
	}
	fa = 0
	bJ = fa
	bK = D
	bL = fa
	bM = 62
cd:
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		U = bJ
		V = bL
		W = bM
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		U = bJ
		V = bL
		W = bM
		goto o
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	U = bJ
	V = bL
	W = bM
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bN == 0 {
		goto I
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h5 {
		goto I
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6
	if h6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h7
	if U == h7 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h8 {
		goto J
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h9
	if h9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if V == 0 {
		a7 = W
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ia {
		a7 = W
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ib
	if ib != 0 {
		a7 = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	a7 = W
p:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO == 0 {
		goto K
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ic {
		goto K
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = id
	if id != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bP == 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ie {
		goto L
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig
	if ig != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
L:
	ih = m.G1
	Fn12914(m, ih+79719, a7, ih+2255)
	a = m.M
	Fn12965(m, aU, b+20, b+24, b+28)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aC == 0 {
		goto M
	}
	mh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if ii != 0 {
		goto ce
	}
	mi = m.Env.PyObject_Call(m, j, aC, int32(0))
	a = m.M
	B = mi
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ik {
		goto aQ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = il
	if il != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	im = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < im {
		goto aR
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = in
	if in != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	if B == 0 {
		goto M
	}
	mp = m.G31
	if B == mp {
		goto aS
	}
	mq = m.G30
	if B == mq {
		goto aS
	}
	mr = m.G5
	if B != mr {
		goto cf
	}
aS:
	ms = m.G31
	c3 = base.B2i32(B == ms)
cg:
	io = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < io {
		goto aT
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ip
	if ip != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	if c3 < 0 {
		goto M
	}
	if c3 != 0 {
		goto ch
	}
	mu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn12968(m, mu, az, aA, aB)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
M:
	iV = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = P
	if bT == 0 {
		goto N
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iW {
		goto N
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iX
	if iX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	iY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iY {
		goto O
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iZ
	if iZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if o == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i1
	if i1 != 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
P:
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		e = l1
		c = b
		f = aO
		g = aQ
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg
	if eg != 0 {
		e = l1
		c = b
		f = aO
		g = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = l1
	c = b
	f = aO
	g = aQ
	goto a
bL:
	bX = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	dh = 52
	bY = 0
	if bX == bY {
		aO = bY
		aP = x
		aQ = dh
		goto P
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	if di == 0 {
		aO = bY
		aP = x
		aQ = dh
		goto P
	}
	jj = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = jj
	be = -1
	bf = di
	goto bM
c:
	ec = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[115])))
	cj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[116])))
	ki = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cj, ki)
	a = m.M
	if aN == 0 {
		goto ci
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	ab = aN
	goto aG
ck:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ea {
		goto aU
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = eb
	if eb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = l1
	h = i
	goto c
n:
	dr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dr {
		goto aV
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ds
	if ds != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	jq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[118])))
	jr = m.G5
	if aG != jr {
		goto cl
	}
	js = m.G5
	if l3 != js {
		goto q
	}
	d = l1
	h = r
	goto c
bN:
	dp = m.T0[aF].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if dp != 0 {
		H = dp
		b9 = K
		goto bP
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto n
	}
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn12908(m, dq, jo)
	a = m.M
	if jp != 0 {
		goto cm
	}
	e = l1
	c = b
	f = r
	g = 52
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b4))) = do + 1
	b5 = b4
	goto aF
bO:
	if dl <= K {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L+K<<2+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dn {
		b5 = b3
		goto aF
	}
	b4 = b3
	do = dn
	goto aE
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aW:
	if dw == 0 {
		d = l1
		h = r
		goto c
	}
	jC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[119])))
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dx {
		dy = b8
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dx + 1
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[119])))
	dy = jE
cn:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dz {
		goto aX
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dA
	if dA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aX:
	d = dy
	h = r
	goto c
q:
	dt = 57
	G = m.Env.PyObject_RichCompare(m, l3, aG, int32(3))
	a = m.M
	if G == 0 {
		e = l1
		c = b
		f = r
		g = dt
		goto a
	}
	jx = m.G31
	if G == jx {
		goto aY
	}
	jy = m.G30
	if G == jy {
		goto aY
	}
	jz = m.G5
	if G != jz {
		goto co
	}
aY:
	jA = m.G31
	b7 = base.B2i32(G == jA)
cp:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto aZ
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	if b7 < 0 {
		e = l1
		c = b
		f = r
		g = dt
		goto a
	}
	dw = b7
	goto aW
cl:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jt = m.G35
	if b6 == jt {
		goto q
	}
	ju = m.G36
	if b6 != ju {
		goto cq
	}
	if l3 == aG {
		d = l1
		h = r
		goto c
	}
	goto q
cq:
	jv = m.G17
	if b6 != jv {
		goto q
	}
	if l3 == aG {
		d = l1
		h = r
		goto c
	}
	jw = m.Env.PyUnicode_Equal(m, l3, aG)
	a = m.M
	dw = base.B2i32(jw == 0)
	goto aW
co:
	jB = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	b7 = jB
	goto cp
bR:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto a0
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	jI = m.G31
	if i == jI {
		goto a1
	}
	jJ = m.G30
	if i == jJ {
		goto a1
	}
	jK = m.G5
	if i != jK {
		goto cr
	}
a1:
	jL = m.G31
	dJ = base.B2i32(i == jL)
cs:
	if dJ == 0 {
		r = i
		K = b9
		goto aD
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G20
	if N != jM {
		goto ct
	}
	jN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jN == 0 {
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(jO)))
	dK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dK < 1073741824 {
		cd = cb
		dM = dK
		goto a2
	}
	l = cb
Q:
	d0 = 0
	j3 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[120])))
	if l == d1 {
		aM = d0
		goto r
	}
	j4 = m.G5
	if l != j4 {
		goto cu
	}
	aM = 1
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto a3
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	if aM == 0 {
		r = i
		K = b9
		goto aD
	}
	goto ck
cr:
	dI = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto cs
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
b:
	if s != 0 {
		l = s
		goto Q
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
e:
	j2 = Fn12962(m, i, 0)
	a = m.M
	s = j2
	goto b
cv:
	jR = m.G9
	if N != jR {
		goto cw
	}
	jS = m.G9
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+56))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	aH = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aH != 0 {
		goto cx
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dM + 1
	l = cd
	goto Q
ct:
	jP = m.G21
	if N != jP {
		goto cv
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jQ == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= dL {
		l = cc
		goto Q
	}
	cd = cc
	dM = dL
	goto a2
cw:
	jV = m.G28
	if N != jV {
		goto cy
	}
	jW = m.G28
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+56))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	aI = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aI != 0 {
		goto cz
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
cx:
	ce = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dN {
		s = ce
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dO
	if dO != 0 {
		s = ce
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	s = ce
	goto b
cy:
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+84))
	dR = jZ & 96
	if dR == 32 {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if dS == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto R
	}
	aJ = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aJ != 0 {
		goto cA
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
cz:
	cf = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		s = cf
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dQ
	if dQ != 0 {
		s = cf
		goto b
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	s = cf
	goto b
R:
	dW = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if dW == 0 {
		goto a4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if dX == 0 {
		goto a4
	}
	j0 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	s = j0
	goto b
cA:
	cg = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		s = cg
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		s = cg
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	s = cg
	goto b
a4:
	if dR != 32 {
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if dY == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto e
	}
	j1 = Fn12961(m, i, dZ, 0)
	a = m.M
	s = j1
	goto b
cu:
	j5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j6 = m.G17
	if j5 != j6 {
		goto cB
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j7 != 1 {
		goto cC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ch = aK & 32
	d2 = int32(uint32(aK)>>2) & 7
	if d2 == 1 {
		goto cD
	}
	if d2 != 2 {
		goto cE
	}
	if ch == 0 {
		goto cF
	}
	if aK&64 != 0 {
		goto cG
	}
	d3 = 28
cH:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(l+d3))))
	aL = j8
s:
	if aL == 35 {
		aM = d0
		goto r
	}
cC:
	aM = 1
	goto r
cB:
	kg = m.Env.PyObject_RichCompare(m, l, d1, int32(3))
	a = m.M
	d7 = Fn12963(m, kg)
	a = m.M
	if d7 < 0 {
		aO = i
		aP = l
		aQ = 54
		goto P
	}
	aM = d7
	goto r
cE:
	if ch == 0 {
		goto cI
	}
	if aK&64 != 0 {
		goto cJ
	}
	d5 = 28
cK:
	d6 = l + d5
cL:
	kf = *(*int32)(unsafe.Add(a, uint32(d6)))
	aL = kf
	goto s
cF:
	kc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	aL = kd
	goto s
cD:
	if ch == 0 {
		goto cM
	}
	if aK&64 != 0 {
		goto cN
	}
	d4 = 28
cO:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+d4))))
	aL = j9
	goto s
cG:
	d3 = 20
	goto cH
cM:
	ka = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	aL = kb
	goto s
cN:
	d4 = 20
	goto cO
cI:
	ke = *(*int32)(unsafe.Add(a, uint32(l)+28))
	d6 = ke
	goto cL
cJ:
	d5 = 20
	goto cK
ci:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto a5
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, ee, kk)
	a = m.M
	if kl != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = d
	c = b
	f = h
	g = 61
	goto a
a5:
	ck = Fn12913(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	if ck != 0 {
		ab = ck
		goto aG
	}
	e = d
	c = b
	f = h
	g = 61
	goto a
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
bS:
	kp = m.Env.PyObject_GetAttr(m, ab, eh)
	a = m.M
	C = kp
	goto bT
bU:
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < el {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = el + 1
cQ:
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < em {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = em + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	cl = 1
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		O = aR
		ac = as
		bh = b
		bi = cl
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		O = aR
		ac = as
		bh = b
		bi = cl
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = aR
	ac = as
	bh = b
	bi = cl
	goto E
bW:
	ez = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, ad, I, ev)
	a = m.M
	if ez == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	j = ez
	goto aJ
bV:
	ku = m.G4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetObject(m, kv, ew)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
d:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iI {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iI + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l0
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mw = m.G43
	if mv == mw {
		goto cT
	}
	bR = -2147483645
	Y = iH
	bS = b1
	ao = l0
S:
	mx = m.G30
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = mx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	my = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[121])))
	if ap == 0 {
		goto cU
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = iN + 1
cV:
	c6 = m.Env.PyObject_Vectorcall(m, ao, bS, bR, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c6
	if Y == 0 {
		goto T
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iO {
		goto T
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iP
	if iP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iQ {
		goto a6
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iR
	if iR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a6:
	iS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iS {
		goto a7
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iT
	if iT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	if c6 != 0 {
		goto cW
	}
cU:
	e = X
	c = k
	f = an
	g = 75
	goto a
a8:
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
	X = d
	k = b
	an = h
	goto d
a9:
	U = 0
	V = h4
	W = 62
	goto o
aN:
	h4 = 0
	goto a9
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e4 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e5
	if e5 != 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
bX:
	kH = m.G4
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetObject(m, kI, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto H
bY:
	bj = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	if bj == 0 {
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	af = bj
	eF = kx
	goto b0
b1:
	bk = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eG + 1
cX:
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	eI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eI {
		goto ba
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eJ
	if eJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	aS = bk
	at = cm
	eK = 1
	eL = b
	goto b2
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX + 1
cZ:
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eY {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eY + 1
c0:
	kB = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	P = ag
	o = kB
	p = cp
	goto b6
b7:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto bb
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e2, kF)
	a = m.M
	if kG != 0 {
		goto c1
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	h4 = e3
	goto a9
bb:
	cr = Fn12913(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	if cr != 0 {
		ah = cr
		goto b9
	}
	goto aN
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
ca:
	kM = m.Env.PyObject_GetAttr(m, ah, e6)
	a = m.M
	D = kM
	goto cb
cc:
	kN = m.G88
	cs = *(*int32)(unsafe.Add(a, uint32(kN)))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fb {
		fc = cs
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fb + 1
	kO = m.G88
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	fc = kP
c2:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = fc
	kQ = m.G55
	ct = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fd {
		fe = ct
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fd + 1
	kR = m.G55
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fe = kS
c3:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = fe
	kT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kU = m.G43
	if kT == kU {
		goto c4
	}
	fj = 0
	aX = D
	fk = b0
	fl = -2147483646
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kW
	kX = Fn12936(m, aX, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kX
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bm == 0 {
		goto U
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fm {
		goto U
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn
	if fn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fo {
		goto bc
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fp
	if fp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bd
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bn != 0 {
		goto c6
	}
	a7 = 62
	goto p
c4:
	bl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	cu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ff {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ff + 1
c7:
	fg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fg {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fg + 1
c8:
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto be
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fi
	if fi != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	fj = bl
	aX = cu
	fk = b
	fl = 3
	goto c5
c6:
	fs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fs {
		goto bf
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ft
	if ft != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(au)+92))
	cw = kY
c9:
	ai = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ai == 0 {
		goto da
	}
	kZ = m.G5
	if ai != kZ {
		goto db
	}
da:
	fu = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if fu != 0 {
		cw = fu
		goto c9
	}
	cx = 0
	Q = cx
	y = cx
	z = cx
dc:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fx {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx + 1
dd:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k2 = m.G43
	if k1 == k2 {
		goto de
	}
	v = 0
	bo = -2147483645
	bp = b1
	E = l0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	k3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if R == 0 {
		goto df
	}
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fC + 1
dg:
	aZ = m.Env.PyObject_Vectorcall(m, E, bp, bo, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	if v == 0 {
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fD {
		goto W
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fE
	if fE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fF {
		goto bg
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fG
	if fG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bh
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fI
	if fI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fJ
	if aZ == fJ {
		goto dh
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto bi
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fL
	if fL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fM
	if y == fM {
		goto X
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		goto X
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fO
	if fO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if Q == 0 {
		goto Y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Y
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if p == 0 {
		goto Z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hn {
		goto Z
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ho
	if ho != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto aa
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	hr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hr {
		goto ab
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hs
	if hs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	lR = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[124])))
	lS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(lS)+64))
	if hu != 0 {
		goto di
	}
	lT = m.Env.PyObject_Call(m, j, ht, int32(0))
	a = m.M
	ax = lT
bj:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto bk
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bk:
	if ax == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hy {
		X = d
		k = b
		an = h
		goto d
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz
	if hz != 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iG = ax
	goto a8
db:
	fv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fv {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv + 1
dj:
	cy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fw {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fw + 1
dk:
	k0 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	Q = ai
	y = cy
	z = k0
	goto dc
de:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fy {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fy + 1
dl:
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fz + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	cz = 4
	fA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fA {
		v = aY
		bo = cz
		bp = b
		E = av
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB
	if fB != 0 {
		v = aY
		bo = cz
		bp = b
		E = av
		goto V
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	v = aY
	bo = cz
	bp = b
	E = av
	goto V
ac:
	hV = *(*int32)(unsafe.Add(a, uint32(au)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = Q
	if bI == 0 {
		goto ad
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hW {
		goto ad
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hX
	if hX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ad:
	if y == 0 {
		goto ae
	}
	hY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hY {
		goto ae
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hZ
	if hZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	if z == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	if bF == 0 {
		U = bE
		V = bG
		W = bH
		goto o
	}
	bJ = bE
	bK = bF
	bL = bG
	bM = bH
	goto cd
ag:
	hU = 0
	bE = hU
	bF = bq
	bG = hU
	bH = c2
	goto ac
f:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hF
	Fn12967(m, u, bt, bs, bu)
	a = m.M
	Fn12967(m, au, y, Q, z)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = P
	if bD == hF {
		goto ah
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hH {
		goto ah
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hI
	if hI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ah:
	if p == 0 {
		goto ai
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		goto ai
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	if o == 0 {
		goto aj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	l5 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[124])))
	l6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(l6)+64))
	if hO != 0 {
		goto dn
	}
	l7 = m.Env.PyObject_Call(m, j, hN, int32(0))
	a = m.M
	ay = l7
bl:
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hQ {
		goto bm
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hR
	if hR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bm:
	if ay == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	me = m.G5
	if 1073741823 < hS {
		Z = d
		bb = b
		aa = h
		bc = me
		goto m
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	mf = m.G5
	if hT != 0 {
		Z = d
		bb = b
		aa = h
		bc = mf
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	mg = m.G5
	Z = d
	bb = b
	aa = h
	bc = mg
	goto m
bn:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	goto f
bo:
	Fn12967(m, u, bt, bs, bu)
	a = m.M
	bE = hA
	bF = hB
	bG = hC
	bH = hD
	goto ac
u:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if br == bq {
		goto ak
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto ak
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fY
	if fY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ak:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	k4 = m.G58
	f1 = 64
	if f0 == fZ {
		c2 = f1
		goto ag
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k4)))
	if aj == S {
		goto al
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(k5)+84))
	if f2&67108864 == 0 {
		goto do
	}
	k6 = Fn12964(m, aj, S)
	a = m.M
	cD = k6
bp:
	cE = 0
	if cD == cE {
		bE = cE
		bF = bq
		bG = cE
		bH = f1
		goto ac
	}
al:
	f8 = m.G1
	Fn12914(m, f8+79719, 64, f8+2255)
	a = m.M
	Fn12965(m, au, b+28, b+24, b+20)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(u)+92))
	cF = le
dp:
	ak = *(*int32)(unsafe.Add(a, uint32(cF)))
	if ak == 0 {
		goto dq
	}
	lf = m.G5
	if ak != lf {
		goto dr
	}
dq:
	f9 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if f9 != 0 {
		cF = f9
		goto dp
	}
	cG = 0
	bs = cG
	bt = cG
	bu = cG
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gc {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc + 1
dt:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[109])))
	J = m.Env.PyNumber_Add(m, d, li)
	a = m.M
	if J == 0 {
		am = l0
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lk = m.G43
	if lj == lk {
		goto du
	}
	A = l0
	bv = b1
	w = 0
	bw = -2147483645
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	ll = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[123])))
	if al == 0 {
		goto dv
	}
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gh + 1
dw:
	bx = m.Env.PyObject_Vectorcall(m, A, bv, bw, al)
	a = m.M
	if w == 0 {
		goto an
	}
	gi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gi {
		goto an
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	gk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gk {
		goto bq
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gl
	if gl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	gm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gm {
		goto br
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gn
	if gn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gp {
		goto bs
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gq
	if gq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	if bx == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gr {
		goto bt
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gs
	if gs != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bt:
	lm = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < gt {
		goto dx
	}
	ln = m.G5
	*(*int32)(unsafe.Add(a, uint32(ln))) = gt + 1
dx:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gu {
		goto bu
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gv
	if gv != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gw = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gw {
		goto bv
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gx
	if gx != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gy {
		goto f
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gz
	if gz != 0 {
		goto f
	}
	hE = cL
	goto bn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto u
df:
	if v == 0 {
		goto ao
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto ao
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto u
do:
	k7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+84))
	if -1 < k8 {
		goto v
	}
	if -1 < f2 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if k9&1073741824 == 0 {
		goto v
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if la&64 == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cA == 0 {
		goto dy
	}
	f3 = 64
	f4 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if f4 < 1 {
		c2 = f3
		goto ag
	}
	cB = cA + 16
	f5 = f4
dz:
	lb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if lb == S {
		goto al
	}
	f6 = f5 + -1
	if f6 == 0 {
		c2 = f3
		goto ag
	}
	cB = cB + 4
	f5 = f6
	goto dz
v:
	ld = m.Env.PyErr_GivenExceptionMatches(m, aj, S)
	a = m.M
	cD = ld
	goto bp
dy:
	cC = aj
dA:
	if cC == 0 {
		goto dB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if f7 != S {
		cC = f7
		goto dA
	}
	goto al
dB:
	lc = m.G14
	cD = base.B2i32(S == lc)
	goto bp
dr:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga + 1
dC:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gb + 1
dD:
	lg = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	bs = ak
	bt = cH
	bu = lg
	goto ds
h:
	T = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	if T != 0 {
		goto dE
	}
	gG = 0
	n = gG
	F = gG
ap:
	gJ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[115])))
	cM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[125])))
	lp = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cM, lp)
	a = m.M
	if a4 == 0 {
		goto dF
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gK {
		q = a4
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gK + 1
	q = a4
bw:
	if n == q {
		bz = 1
		goto w
	}
	lt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+84))
	if -1 < lu {
		goto aq
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if lv&64 == 0 {
		goto aq
	}
	lw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lw)+84))
	if -1 < gN {
		goto bx
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if lx&64 == 0 {
		goto bx
	}
	gO = 1
	if n == q {
		a5 = gO
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cN == 0 {
		goto dG
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if gQ < 1 {
		a5 = gP
		goto i
	}
	cO = cN + 16
	gR = gQ
dH:
	ly = *(*int32)(unsafe.Add(a, uint32(cO)))
	if ly == q {
		goto dI
	}
	gS = gR + -1
	if gS == 0 {
		a5 = gP
		goto i
	}
	cO = cO + 4
	gR = gS
	goto dH
g:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		goto by
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
by:
	if J == 0 {
		goto h
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gE {
		goto h
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	if gF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
du:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
dJ:
	ge = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ge {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ge + 1
dK:
	cI = 4
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gf {
		A = a0
		bv = b
		w = a1
		bw = cI
		goto am
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gg
	if gg != 0 {
		A = a0
		bv = b
		w = a1
		bw = cI
		goto am
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	A = a0
	bv = b
	w = a1
	bw = cI
	goto am
dv:
	if w == 0 {
		am = A
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		am = A
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		am = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	am = A
	goto g
dE:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gH + 1
dL:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if a3 == 0 {
		n = a2
		F = 0
		goto ap
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gI {
		n = a2
		F = a3
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gI + 1
	n = a2
	F = a3
	goto ap
dF:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto dM
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, gL, lr)
	a = m.M
	if ls == 0 {
		goto dN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	gM = Fn12913(m, cM)
	a = m.M
	if gM != 0 {
		q = gM
		goto bw
	}
dN:
	hA = T
	hB = n
	hC = F
	hD = 69
	goto bo
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g2 {
		goto bz
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	if g3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bz:
	if T == 0 {
		goto bA
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if lH == F {
		goto bA
	}
	lI = m.Env.PyException_SetTraceback(m, T, F)
	a = m.M
bA:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = T
	if bA == 0 {
		goto ar
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g4 {
		goto ar
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g5
	if g5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ar:
	if n == 0 {
		goto as
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g6 {
		goto as
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	if g7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if F == 0 {
		goto at
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g8 {
		goto at
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g9
	if g9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if bz == 0 {
		goto dO
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+88))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = ha
	if bB == ha {
		goto au
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto au
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
au:
	lJ = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < hd {
		goto dP
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = hd + 1
dP:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	he = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < he {
		goto bB
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hf
	if hf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hg {
		goto bC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hh
	if hh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hi {
		goto f
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hj
	if hj == 0 {
		hE = cZ
		goto bn
	}
	goto f
aq:
	lG = m.Env.PyErr_GivenExceptionMatches(m, n, q)
	a = m.M
	bz = lG
	goto w
bx:
	if gN&67108864 == 0 {
		goto aq
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= cQ {
		goto dQ
	}
	cW = 0
bD:
	bz = cW
	goto w
bE:
	bz = gU
	goto w
i:
	gU = a5
	goto bE
dG:
	cP = n
dR:
	if cP == 0 {
		goto dS
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if gT != q {
		cP = gT
		goto dR
	}
	a5 = gO
	goto i
dI:
	gU = 1
	goto bE
dS:
	lz = m.G14
	a5 = base.B2i32(q == lz)
	goto i
dQ:
	cR = q + 16
	gV = cQ
dT:
	lA = *(*int32)(unsafe.Add(a, uint32(cR)))
	if n == lA {
		goto dU
	}
	gW = gV + -1
	if gW != 0 {
		cR = cR + 4
		gV = gW
		goto dT
	}
	cS = 0
dV:
	aw = *(*int32)(unsafe.Add(a, uint32(q+16+cS<<2)))
	lB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+84))
	if -1 < lC {
		goto j
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if lD&64 == 0 {
		goto j
	}
	by = 1
	if n == aw {
		a6 = by
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cT == 0 {
		goto dW
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if gX < 1 {
		goto j
	}
	cU = cT + 16
	gY = gX
dX:
	lE = *(*int32)(unsafe.Add(a, uint32(cU)))
	if lE == aw {
		a6 = by
		goto k
	}
	gZ = gY + -1
	if gZ == 0 {
		goto j
	}
	cU = cU + 4
	gY = gZ
	goto dX
dU:
	cW = 1
	goto bD
k:
	cW = a6
	goto bD
dY:
	a6 = 0
	goto k
j:
	g1 = cS + 1
	if g1 != cQ {
		cS = g1
		goto dV
	}
	goto dY
dW:
	cV = n
dZ:
	if cV == 0 {
		goto d0
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if g0 != aw {
		cV = g0
		goto dZ
	}
	a6 = by
	goto k
d0:
	lF = m.G14
	if aw == lF {
		a6 = by
		goto k
	}
	goto j
dO:
	lL = m.G58
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = Fn12966(m, u, lM)
	a = m.M
	if lN == 0 {
		c0 = 0
		hA = c0
		hB = c0
		hC = c0
		hD = 67
		goto bo
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+88))
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = hk
	if bC == hk {
		goto av
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto av
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
av:
	Fn12967(m, u, bt, bs, bu)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn12899(m, lO)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	lP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12899(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12899(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	Fn12967(m, au, y, Q, z)
	a = m.M
	goto t
di:
	lU = m.G1
	lV = m.Env.Py_EnterRecursiveCall(m, lU+19374)
	a = m.M
	if lV != 0 {
		goto bF
	}
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, j, ht, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hv != 0 {
		ax = hv
		goto bj
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto bF
	}
	lX = m.G1
	lY = m.G12
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	m.Env.PyErr_SetString(m, lZ, lX+55649)
	a = m.M
bF:
	ax = 0
	goto bj
dn:
	l8 = m.G1
	l9 = m.Env.Py_EnterRecursiveCall(m, l8+19374)
	a = m.M
	if l9 != 0 {
		goto bG
	}
	hP = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, j, hN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hP != 0 {
		ay = hP
		goto bl
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma != 0 {
		goto bG
	}
	mb = m.G1
	mc = m.G12
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	m.Env.PyErr_SetString(m, md, mb+55649)
	a = m.M
bG:
	ay = 0
	goto bl
ce:
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+19374)
	a = m.M
	if mk != 0 {
		goto bH
	}
	ij = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, j, aC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ij != 0 {
		B = ij
		goto aP
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		goto bH
	}
	mm = m.G1
	mn = m.G12
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+55649)
	a = m.M
bH:
	B = 0
	goto aP
cf:
	mt = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	c3 = mt
	goto cg
ch:
	if az == 0 {
		goto aw
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = is
	if aA == is {
		goto ax
	}
	it = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < it {
		goto ax
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iu
	if iu != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iv
	if aB == iv {
		goto ay
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ay:
	iy = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = P
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iz
	if bQ == iz {
		goto az
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iA {
		goto az
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iB
	if iB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
az:
	if p == 0 {
		goto aA
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iC {
		goto aA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iD
	if iD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	if o == 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		X = d
		k = b
		an = h
		goto d
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iG = o
	goto a8
cT:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iJ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ + 1
d1:
	iK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iK + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	c5 = 4
	iL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iL {
		bR = c5
		Y = aD
		bS = k
		ao = aE
		goto S
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM
	if iM != 0 {
		bR = c5
		Y = aD
		bS = k
		ao = aE
		goto S
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	bR = c5
	Y = aD
	bS = k
	ao = aE
	goto S
cW:
	iU = 0
	Fn12899(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = iU
	Z = X
	bb = k
	aa = an
	bc = c6
	goto m
}
func Fn14081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, g6, b, c, g7, g8, cQ, g9, ha, hb, hc, ab, cR, hd, he, hf int32
	var cS, cT, hg, hh, N, cU, cV, cW, aL, hi, cX, cY, aw, hj, cZ, c0 int32
	var c1, h, hk, c2, c3, ax, c4, c5, c6, bp, hl, ay, c7, hm, bq, b1 int32
	var c8, c9, da, db, a3, aM, dc, dd, de, a4, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, hn, b2, az, ho, dp, b3, dq, b4, dr, hp, j, k int32
	var l, ds, dt, hq, b5, hr, a5, du, dv, hs, ht, hu, dw, b6, b7, b8 int32
	var b9, ca, cb, cc, dx, dy, ac, ad, ae, af, ag, ah, ai, aj, a6, dz int32
	var a7, hv, dA, hw, hx, hy, hz, hA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, hB, hC, cd, hD, ce, cf, dM, cg, ch, ci, cj, ck, dN int32
	var cl, cm, cn, co, dO, dP, hE, hF, dQ, dR, hG, hH, ak, hI, hJ, dS int32
	var hK, hL, hM, hN, K, dT, hO, cp, hP, dU, hQ, hR, dV, hS, hT, hU int32
	var hV, dW, a8, dX, dY, hW, hX, br, bs, dZ, d0, d1, d2, a9, aN, d3 int32
	var d4, aA, d5, d6, d7, d8, d9, ea, ba, hY, eb, ec, aB, hZ, ed, ee int32
	var ef, al, h0, eg, eh, aC, ei, ej, ek, bt, h1, el, aD, h2, bu, cq int32
	var em, en, eo, ep, aO, bb, eq, er, es, aP, et, eu, ev, ew, ex, ey int32
	var ez, eA, h3, h4, bv, eB, eC, O, aQ, bc, aR, aS, aT, aU, eD, eE int32
	var h5, cr, aE, h6, eF, cs, eG, ct, eH, h7, bd, be, bf, h8, cu, h9 int32
	var eI, eJ, eK, ia, ib, ic, id, ie, cv, ig, ih, aF, aG, aH, aI, aJ int32
	var cw, eL, eM, ii, ij, bw, z, A, B, C, D, E, F, G, aV, bg int32
	var eN, eO, eP, ik, bx, eQ, eR, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var by, eS, eT, cG, eU, il, bh, im, bz, eV, eW, in, eX, eY, eZ, e0 int32
	var e1, bi, io, e2, ip, iq, ir, is, it, iu, iv, iw, e3, e4, e5, n int32
	var o, p, q, r, s, v, t, x, e6, ix, iy, e7, iz, iA, iB, bj int32
	var bk, e8, e9, fa, fb, fc, fd, fe, iC, ff, iD, iE, fg, iF, L, am int32
	var an, bl, ao, ap, aq, aW, ar, iG, iH, iI, iJ, iK, cH, fh, fi, iL int32
	var iM, iN, iO, cI, P, Q, aX, R, S, T, U, fj, bA, fk, fl, fm int32
	var fn, bm, fo, fp, bB, fq, fr, fs, bC, ft, fu, fv, bD, fw, fx, fy int32
	var bE, fz, fA, fB, fC, fD, fE, fF, bF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, bG, fO, fP, V, W, X, Y, H, iP, fQ, iQ, fR, iR, iS, iT int32
	var fS, iU, iV, iW, iX, aK, fT, fU, cJ, fV, fW, fX, fY, iY, bH, fZ int32
	var f0, cK, cL, bI, bJ, bK, bL, f1, as, I, at, au, f2, f3, f4, f5 int32
	var f6, f7, d, g, f, i, e, bM, f8, f9, bN, ga, gb, gc, gd, bO int32
	var ge, gf, gg, iZ, i0, i1, aY, i2, gh, i3, i4, i5, gi, i6, i7, i8 int32
	var i9, J, gj, gk, gl, gm, ja, jb, jc, jd, je, cM, gn, gp, jf, jg int32
	var jh, ji, cN, gq, bP, gr, gs, gt, gu, bQ, gv, gw, bR, gx, gy, gz int32
	var bS, gA, gB, gC, bT, gD, gE, gF, bU, gG, gH, gI, gJ, gK, gL, gM int32
	var jj, gN, jk, gO, jl, jm, jn, gP, jo, jp, jq, jr, aZ, gQ, gR, gS int32
	var gT, gU, gV, gW, w, u, y, bV, gX, gY, bW, gZ, g0, bX, g1, g2 int32
	var js, g3, av, Z, g4, g5, jt, bn, bY, a0, ju, a1, a2 int32
	var cO, bZ, b0, bo, cP int64
	_, _, _ = hf, hM, ie
	aa = 0
	g6 = m.G0
	b = g6 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g7 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	case 4:
		goto aR
	case 5:
		goto aS
	default:
		a1 = b
		a2 = aa
	}
f:
	m.G0 = a1 + 64
	return a2
g:
	ju = *(*int32)(unsafe.Add(a, uint32(a0)+60))
	a1 = a0
	a2 = ju
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(bn)+56)) = -1
	Fn13817(m, bn)
	a = m.M
	a0 = bY
	goto g
d:
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z)+60)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < g5 {
		bn = av
		bY = Z
		goto k
	}
	jt = m.G5
	*(*int32)(unsafe.Add(a, uint32(jt))) = g5 + 1
	bn = av
	bY = Z
	goto k
b:
	bV = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if bV == 0 {
		goto l
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gX {
		goto l
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gY
	if gY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if bW == 0 {
		goto m
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gZ {
		goto m
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = g0
	if g0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if bX == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	js = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if js == 0 {
		bn = w
		bY = u
		goto k
	}
	Fn14073(m, 1)
	a = m.M
	g3 = m.G1
	Fn13806(m, g3+38788, y, g3+2798)
	a = m.M
	bn = w
	bY = u
	goto k
X:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	av = gU
	Z = gV
	goto d
aT:
	jj = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[126])))
	jk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(jk)+64))
	if gO != 0 {
		goto aU
	}
	jl = m.Env.PyObject_Call(m, I, gN, int32(0))
	a = m.M
	aZ = jl
Y:
	gQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gQ {
		goto Z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gR
	if gR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	if aZ != 0 {
		goto aV
	}
	w = l0
	u = b
	y = 92
	goto b
a:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bM == 0 {
		goto o
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f8 {
		goto o
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f9
	if f9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bN == 0 {
		goto p
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ga {
		goto p
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gb
	if gb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gc {
		goto q
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gd
	if gd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bO == 0 {
		goto r
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ge {
		goto r
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf
	if gf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
r:
	gg = m.G1
	Fn13806(m, gg+38751, 93, gg+2798)
	a = m.M
	Fn14074(m, l1, b+48, b+56, b+52)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i1
	aY = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if aY == 0 {
		goto s
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(i2)+64))
	if gh != 0 {
		goto aW
	}
	i3 = m.Env.PyObject_Call(m, f, aY, int32(0))
	a = m.M
	J = i3
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gj {
		goto ab
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gk
	if gk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	gl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gl {
		goto ac
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gm
	if gm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ac:
	if J == 0 {
		goto s
	}
	ja = m.G31
	if J == ja {
		goto ad
	}
	jb = m.G30
	if J == jb {
		goto ad
	}
	jc = m.G5
	if J != jc {
		goto aX
	}
ad:
	jd = m.G31
	cM = base.B2i32(J == jd)
aY:
	gn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gn {
		goto ae
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gp
	if gp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	if cM < 0 {
		goto s
	}
	if cM != 0 {
		goto aZ
	}
	jf = m.Env.PyThreadState_Get(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn13834(m, jf, jg, jh, ji)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
s:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = i
	if bP == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bQ = 92
	if e == 0 {
		w = l0
		u = b
		y = bQ
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gv {
		w = l0
		u = b
		y = bQ
		goto b
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gw
	if gw != 0 {
		w = l0
		u = b
		y = bQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	w = l0
	u = b
	y = bQ
	goto b
h:
	if as == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if at == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	if au == 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f6 {
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f7
	if f7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	if I != 0 {
		goto aT
	}
	av = l0
	Z = b
	goto d
af:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < cL {
		as = bI
		I = bJ
		at = bK
		au = bL
		goto h
	}
	f1 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = f1
	if f1 != 0 {
		as = bI
		I = bJ
		at = bK
		au = bL
		goto h
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	as = bI
	I = bJ
	at = bK
	au = bL
	goto h
i:
	if H == 0 {
		as = V
		I = W
		at = X
		au = Y
		goto h
	}
	iP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[126])))
	iQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(iQ)+64))
	if fR != 0 {
		goto a0
	}
	iR = m.Env.PyObject_Call(m, H, fQ, int32(0))
	a = m.M
	aK = iR
ag:
	fT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	cJ = 0
	if aK == cJ {
		d = V
		g = cJ
		f = W
		i = X
		e = Y
		goto a
	}
	fV = Fn14083(m, l0, aK, b+60)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fW {
		goto ai
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fX
	if fX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ai:
	if fV == 1 {
		goto a1
	}
	if fV != 0 {
		d = V
		g = cJ
		f = W
		i = X
		e = Y
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(fY)))
	cK = fY
	cL = iY
	bI = V
	bJ = W
	bK = X
	bL = Y
	goto af
aj:
	fO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fO {
		goto ak
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fP
	if fP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn13761(m, fH)
	a = m.M
	Fn13761(m, fI)
	a = m.M
	Fn13761(m, fN)
	a = m.M
	V = fG
	W = fJ
	X = fK
	Y = fL
	H = fM
	goto i
al:
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bh
	m.Env.PyObject_GC_Track(m, bF)
	a = m.M
	a1 = b
	a2 = bF
	goto f
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bB == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == fs {
		goto z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ft {
		goto z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fu
	if fu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
z:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fv
	bD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bD == fv {
		goto A
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
A:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bl
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	if bE == fz {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
B:
	if an == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	if ar == 0 {
		V = am
		W = ao
		X = ap
		Y = aq
		H = aW
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		V = am
		W = ao
		X = ap
		Y = aq
		H = aW
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		V = am
		W = ao
		X = ap
		Y = aq
		H = aW
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	V = am
	W = ao
	X = ap
	Y = aq
	H = aW
	goto i
e:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aX
	if bA == 0 {
		goto D
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fk {
		goto D
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fl
	if fl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	if Q == 0 {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	bm = 0
	if U == bm {
		d = P
		g = bm
		f = R
		i = S
		e = T
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fo {
		d = P
		g = bm
		f = R
		i = S
		e = T
		goto a
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	if fp != 0 {
		d = P
		g = bm
		f = R
		i = S
		e = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = P
	g = bm
	f = R
	i = S
	e = T
	goto a
F:
	iG = m.G31
	if L == iG {
		goto am
	}
	iH = m.G30
	if L == iH {
		goto am
	}
	iI = m.G5
	if L != iI {
		goto a3
	}
am:
	iJ = m.G31
	cH = base.B2i32(L == iJ)
a4:
	fh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fh {
		goto an
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	if cH < 0 {
		P = am
		Q = an
		aX = bl
		R = ao
		S = ap
		T = aq
		U = ar
		goto e
	}
	if cH != 0 {
		goto a2
	}
	iL = m.Env.PyThreadState_Get(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn13834(m, iL, iM, iN, iO)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	P = am
	Q = an
	aX = bl
	R = ao
	S = ap
	T = aq
	U = ar
	goto e
c:
	e6 = 0
	Fn13761(m, e6)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn13761(m, ix)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn13761(m, iy)
	a = m.M
	e7 = m.G1
	Fn13806(m, e7+38751, x, e7+2798)
	a = m.M
	Fn14074(m, l1, b+52, b+56, b+48)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iB
	bj = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if bj == e6 {
		P = n
		Q = o
		aX = p
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	bk = Fn13843(m, v, bj, 0)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto ao
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	fa = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fa {
		goto ap
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fb
	if fb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ap:
	if bk == 0 {
		P = n
		Q = o
		aX = p
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	fc = Fn14083(m, l0, bk, b+60)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aq:
	if fc == 1 {
		goto a5
	}
	if fc != 0 {
		P = n
		Q = o
		aX = p
		R = q
		S = r
		T = s
		U = t
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	L = iC
	am = n
	an = o
	bl = p
	ao = q
	ap = r
	aq = s
	aW = ff
	ar = t
	goto F
a6:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[127])))
	e3 = m.Env.X_PyObject_GC_New(m, iw)
	a = m.M
	if e3 != 0 {
		bF = e3
		goto al
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e4 {
		a1 = b
		a2 = aa
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e5
	if e5 != 0 {
		a1 = b
		a2 = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	a1 = b
	a2 = aa
	goto f
a7:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e1 == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	if bi == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	io = m.G63
	e2 = *(*int32)(unsafe.Add(a, uint32(io)))
	if bi == e2 {
		goto a8
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.G29
	if bi == iq {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if bi == is {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	it = Fn13840(m, bi, e2)
	a = m.M
	if it == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fG = z
	fH = A
	fI = B
	fJ = C
	fK = D
	fL = E
	fM = F
	fN = G
	bG = iu
	goto aj
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cx
	if by == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eS {
		goto H
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eT
	if eT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
H:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < eU {
		bh = cG
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = eU + 1
	il = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = il
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	im = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = im
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eV {
		goto I
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eW
	if eW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	in = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[128])))
	if eX == 0 {
		goto a6
	}
	eY = m.G1
	eZ = eX + -1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[128]))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(eY+1001828+eZ<<2+2924)))
	m.Env.X_Py_NewReference(m, e0)
	a = m.M
	bF = e0
	goto al
J:
	aV = 94
	bg = Fn14084(m, bw)
	a = m.M
	if bg == 0 {
		n = z
		o = A
		p = B
		q = C
		r = D
		s = E
		v = F
		t = G
		x = aV
		goto c
	}
	eN = Fn14083(m, l0, bg, b+60)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if eN == 1 {
		goto ba
	}
	if eN != 0 {
		goto a7
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cx = ik
	cy = z
	cz = A
	cA = B
	cB = C
	cC = D
	cD = E
	cE = F
	cF = G
	goto G
bb:
	ii = m.G4
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	m.Env.PyErr_SetObject(m, ij, ec)
	a = m.M
	d = j
	g = ba
	f = h
	i = k
	e = l
	goto a
j:
	cw = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		d = aF
		g = cw
		f = aG
		i = aH
		e = aI
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		d = aF
		g = cw
		f = aG
		i = aH
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aF
	g = cw
	f = aG
	i = aH
	e = aI
	goto a
bc:
	ig = m.G4
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	m.Env.PyErr_SetObject(m, ih, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aF = j
	aG = h
	aH = k
	aI = l
	aJ = al
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		goto as
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eE
	if eE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cr = h5
bd:
	aE = *(*int32)(unsafe.Add(a, uint32(cr)))
	if aE == 0 {
		goto be
	}
	h6 = m.G5
	if aE != h6 {
		goto bf
	}
be:
	eF = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if eF != 0 {
		cr = eF
		goto bd
	}
	cs = 0
	bd = cs
	be = cs
	bf = cs
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	h8 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[129])))
	if cu != h9 {
		goto bh
	}
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eI {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eI + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	bw = O
	z = aQ
	A = bd
	B = be
	C = aR
	D = aS
	E = aT
	F = aU
	G = bf
	goto J
at:
	hI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	if hJ != 0 {
		goto bj
	}
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dS + 92251
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, dS+76954, b+16)
	a = m.M
	d = j
	g = 0
	f = h
	i = k
	e = l
	goto a
bk:
	hG = m.G4
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetObject(m, hH, cY)
	a = m.M
	w = l0
	u = b
	y = aL
	goto b
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		w = l0
		u = b
		y = aL
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		w = l0
		u = b
		y = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = l0
	u = b
	y = aL
	goto b
bl:
	hE = m.G4
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	m.Env.PyErr_SetObject(m, hF, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto L
aS:
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cP
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cP
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	co = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cP
	if l2 != 0 {
		goto bm
	}
	d = cl
	g = 0
	f = cm
	i = co
	e = cn
	goto a
aR:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bo
	cd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bo
	ce = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bo
	dM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ci
	ck = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bo
	if l2 == ci {
		P = cf
		Q = ch
		aX = cj
		R = cd
		S = ce
		T = cg
		U = ck
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dN {
		L = l2
		am = cf
		an = ch
		bl = cj
		ao = cd
		ap = ce
		aq = cg
		aW = dM
		ar = ck
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dN + 1
	L = l2
	am = cf
	an = ch
	bl = cj
	ao = cd
	ap = ce
	aq = cg
	aW = dM
	ar = ck
	goto F
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b0
	dG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b0
	dI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b0
	dK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	if l2 == dD {
		goto bn
	}
	bw = dC
	z = dE
	A = dI
	B = dL
	C = dF
	D = dH
	E = dG
	F = dJ
	G = dK
	goto J
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bZ
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bZ
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bZ
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	if l2 != 0 {
		goto bo
	}
	a6 = 94
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dz == 0 {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	if a7 == 0 {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	hv = m.G63
	dA = *(*int32)(unsafe.Add(a, uint32(hv)))
	if a7 == dA {
		goto bp
	}
	hw = m.G22
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.G29
	if a7 == hx {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if a7 == hz {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
	hA = Fn13840(m, a7, dA)
	a = m.M
	if hA == 0 {
		n = ac
		o = ag
		p = aj
		q = ad
		r = af
		s = ae
		v = ah
		t = ai
		x = a6
		goto c
	}
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	fG = ac
	fH = ag
	fI = aj
	fJ = ad
	fK = af
	fL = ae
	fM = ah
	fN = ai
	bG = dy
	goto aj
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cO
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cO
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b8
	if l2 == 0 {
		aF = ca
		aG = b7
		aH = b9
		aI = cc
		aJ = cb
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dx {
		O = l2
		aQ = ca
		bc = b8
		aR = b7
		aS = b9
		aT = cc
		aU = cb
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dx + 1
	O = l2
	aQ = ca
	bc = b8
	aR = b7
	aS = b9
	aT = cc
	aU = cb
	goto K
aN:
	g8 = m.G5
	if l2 == g8 {
		goto bq
	}
	cQ = 91
	if l2 == 0 {
		w = l0
		u = b
		y = cQ
		goto b
	}
	g9 = m.G1
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+34428)
	a = m.M
	w = l0
	u = b
	y = cQ
	goto b
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	if ab == 0 {
		cR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cR + 66589
		hd = m.G15
		he = *(*int32)(unsafe.Add(a, uint32(hd)))
		hf = m.Env.PyErr_Format(m, he, cR+76954, b)
		a = m.M
		w = l0
		u = b
		y = 92
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS + 1
br:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	N = m.Env.PyObject_VectorcallMethod(m, hh, b+36, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto au
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	aL = 92
	if N == cW {
		w = l0
		u = b
		y = aL
		goto b
	}
	hi = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[131])))
	aw = m.Env.X_PyType_Lookup(m, cX, cY)
	a = m.M
	if aw == 0 {
		goto bk
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hj)+136))
	if cZ != 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		h = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c0 + 1
	h = aw
av:
	hk = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[132])))
	ax = m.Env.X_PyType_Lookup(m, c2, c3)
	a = m.M
	if ax == 0 {
		goto bl
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+136))
	if c5 != 0 {
		goto bt
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = ax
	c7 = c4
bv:
	hm = m.G43
	if c7 == hm {
		goto bw
	}
	a3 = ay
	aM = 0
	dc = b + 40
	dd = -2147483648
bx:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	a4 = Fn13804(m, a3, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if aM == de {
		goto M
	}
	df = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
M:
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dh {
		goto aw
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = di
	if di != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj
	if a4 == dj {
		goto L
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto ax
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dm {
		goto ay
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dn
	if dn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	do = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b2 = hn
by:
	az = *(*int32)(unsafe.Add(a, uint32(b2)))
	if az == 0 {
		goto bz
	}
	ho = m.G5
	if az != ho {
		goto bA
	}
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if dp != 0 {
		b2 = dp
		goto by
	}
	b3 = 0
	j = b3
	k = b3
	l = b3
bB:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ds
	dt = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[133])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[134])))
	hr = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, hq, b5, hr)
	a = m.M
	if a5 == ds {
		goto bC
	}
	du = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < du {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = du + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	ak = a5
	goto at
bs:
	c1 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, aw, N, cX)
	a = m.M
	if c1 == 0 {
		w = l0
		u = b
		y = aL
		goto b
	}
	h = c1
	goto av
bt:
	bp = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, ax, N, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	if bp == 0 {
		goto L
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ay = bp
	c7 = hl
	goto bv
bw:
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c8 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c8 + 1
bE:
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c9 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c9 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		goto az
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = db
	if db != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	a3 = bq
	aM = b1
	dc = b + 36
	dd = 1
	goto bx
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dq + 1
bG:
	b4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dr {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dr + 1
bH:
	hp = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	j = b4
	k = az
	l = hp
	goto bB
bC:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto aA
	}
	hs = m.G11
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, dv, ht)
	a = m.M
	if hu != 0 {
		goto bI
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	d = j
	g = dw
	f = h
	i = k
	e = l
	goto a
aA:
	b6 = Fn13809(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	if b6 != 0 {
		ak = b6
		goto at
	}
	d = j
	g = 0
	f = h
	i = k
	e = l
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bo:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dB {
		cx = l2
		cy = ac
		cz = ag
		cA = aj
		cB = ad
		cC = af
		cD = ae
		cE = ah
		cF = ai
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dB + 1
	cx = l2
	cy = ac
	cz = ag
	cA = aj
	cB = ad
	cC = af
	cD = ae
	cE = ah
	cF = ai
	goto G
bn:
	n = dE
	o = dI
	p = dL
	q = dF
	r = dH
	s = dG
	v = dJ
	t = dK
	x = 95
	goto c
bm:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dO {
		as = cl
		I = cm
		at = co
		au = cn
		goto h
	}
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dP
	cK = l2
	cL = dP
	bI = cl
	bJ = cm
	bK = co
	bL = cn
	goto af
bj:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = m.Env.PyDict_Copy(m, hN)
	a = m.M
	if K == 0 {
		d = j
		g = 0
		f = h
		i = k
		e = l
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hP)+64))
	if dU == 0 {
		goto bJ
	}
	hQ = m.G1
	hR = m.Env.Py_EnterRecursiveCall(m, hQ+19374)
	a = m.M
	if hR != 0 {
		d = j
		g = K
		f = h
		i = k
		e = l
		goto a
	}
	dV = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, cp, dT, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dV != 0 {
		a8 = dV
		goto aB
	}
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS != 0 {
		d = j
		g = K
		f = h
		i = k
		e = l
		goto a
	}
	hT = m.G1
	hU = m.G12
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetString(m, hV, hT+55649)
	a = m.M
	d = j
	g = K
	f = h
	i = k
	e = l
	goto a
aB:
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto aC
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hX = m.G43
	if hW == hX {
		goto bK
	}
	a9 = ak
	aN = 0
	d3 = do
	d4 = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	aA = Fn13804(m, a9, d3, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	if aN == 0 {
		goto N
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d5 {
		goto N
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d6
	if d6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d7 {
		goto aD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d8
	if d8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aD:
	d9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d9 {
		goto aE
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ea
	if ea != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aE:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	if aA == ba {
		d = j
		g = ba
		f = h
		i = k
		e = l
		goto a
	}
	hY = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[135])))
	aB = m.Env.X_PyType_Lookup(m, eb, ec)
	a = m.M
	if aB == 0 {
		goto bb
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hZ)+136))
	if ed != 0 {
		goto bM
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ee {
		al = aB
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee + 1
	al = aB
aF:
	h0 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[136])))
	aC = m.Env.X_PyType_Lookup(m, eg, eh)
	a = m.M
	if aC == 0 {
		goto bc
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+136))
	if ej != 0 {
		goto bN
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ek {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	el = ei
	aD = aC
bP:
	h2 = m.G43
	if el == h2 {
		goto bQ
	}
	aO = 0
	bb = aD
	eq = do
	er = -2147483648
bR:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	aP = Fn13804(m, bb, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	if aO == es {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	ev = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ev {
		goto aG
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ew
	if ew != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	if aP == ex {
		aF = j
		aG = h
		aH = k
		aI = l
		aJ = al
		goto j
	}
	ey = Fn14083(m, l0, aP, b+60)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ez {
		goto aH
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eA
	if eA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if ey == 1 {
		goto bS
	}
	if ey != 0 {
		aF = j
		aG = h
		aH = k
		aI = l
		aJ = al
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O = h3
	aQ = j
	bc = h4
	aR = h
	aS = k
	aT = l
	aU = al
	goto K
bJ:
	dW = m.Env.PyObject_Call(m, cp, dT, K)
	a = m.M
	if dW == 0 {
		d = j
		g = K
		f = h
		i = k
		e = l
		goto a
	}
	a8 = dW
	goto aB
bK:
	br = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dZ + 1
bT:
	d0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d0 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto aI
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aI:
	a9 = bs
	aN = br
	d3 = b + 36
	d4 = 2
	goto bL
bM:
	ef = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, aB, aA, eb)
	a = m.M
	if ef == 0 {
		d = j
		g = ba
		f = h
		i = k
		e = l
		goto a
	}
	al = ef
	goto aF
bN:
	bt = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, aC, aA, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		aF = j
		aG = h
		aH = k
		aI = l
		aJ = al
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	el = h1
	aD = bt
	goto bP
bQ:
	bu = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < em {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = em + 1
bV:
	en = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < en {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = en + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bu
	eo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	aO = cq
	bb = bu
	eq = b + 36
	er = 1
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eB {
		goto P
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eC
	if eC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a0 = b
	goto g
bf:
	eG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eG {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eG + 1
bX:
	ct = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eH + 1
bY:
	h7 = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	bd = ct
	be = aE
	bf = h7
	goto bg
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(cu)+40))
	if eJ == 0 {
		goto bZ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK != 0 {
		goto b0
	}
bZ:
	ia = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ia
	ib = m.G1
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ib+30297, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	n = aQ
	o = bd
	p = be
	q = aR
	r = aS
	s = aT
	v = aU
	t = bf
	x = 94
	goto c
b0:
	cv = m.T0[eK].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if cv != 0 {
		bw = cv
		z = aQ
		A = bd
		B = be
		C = aR
		D = aS
		E = aT
		F = aU
		G = bf
		goto J
	}
	n = aQ
	o = bd
	p = be
	q = aR
	r = aS
	s = aT
	v = aU
	t = bf
	x = 94
	goto c
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bx == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eQ {
		goto Q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eR
	if eR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a0 = b
	goto g
a5:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iD
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	iE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iE
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	iF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	a0 = b
	goto g
a3:
	iK = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	cH = iK
	goto a4
a0:
	iS = m.G1
	iT = m.Env.Py_EnterRecursiveCall(m, iS+19374)
	a = m.M
	if iT != 0 {
		goto aK
	}
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, H, fQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		aK = fS
		goto ag
	}
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU != 0 {
		goto aK
	}
	iV = m.G1
	iW = m.G12
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	m.Env.PyErr_SetString(m, iX, iV+55649)
	a = m.M
aK:
	aK = 0
	goto ag
a1:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bH == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fZ {
		goto R
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f0
	if f0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	a0 = b
	goto g
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bR == 0 {
		goto S
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gx {
		goto S
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gy
	if gy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
S:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == gz {
		goto T
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gA {
		goto T
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gB
	if gB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == gC {
		goto U
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gD {
		goto U
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gE
	if gE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
U:
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = i
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gG
	if bU == gG {
		goto V
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gH {
		goto V
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gI
	if gI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gJ {
		goto W
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gK
	if gK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if e == 0 {
		av = l0
		Z = b
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		av = l0
		Z = b
		goto d
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		av = l0
		Z = b
		goto d
	}
	gU = l0
	gV = b
	gW = e
	goto X
aW:
	i4 = m.G1
	i5 = m.Env.Py_EnterRecursiveCall(m, i4+19374)
	a = m.M
	if i5 != 0 {
		goto aL
	}
	gi = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, f, aY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gi != 0 {
		J = gi
		goto aa
	}
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 != 0 {
		goto aL
	}
	i7 = m.G1
	i8 = m.G12
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	m.Env.PyErr_SetString(m, i9, i7+55649)
	a = m.M
aL:
	J = 0
	goto aa
aX:
	je = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cM = je
	goto aY
aU:
	jm = m.G1
	jn = m.Env.Py_EnterRecursiveCall(m, jm+19374)
	a = m.M
	if jn != 0 {
		goto aM
	}
	gP = m.T0[gO].(func(*base.Module, int32, int32, int32) int32)(m, I, gN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gP != 0 {
		aZ = gP
		goto Y
	}
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo != 0 {
		goto aM
	}
	jp = m.G1
	jq = m.G12
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+55649)
	a = m.M
aM:
	aZ = 0
	goto Y
aV:
	gS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gS {
		av = l0
		Z = b
		goto d
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gT
	if gT != 0 {
		av = l0
		Z = b
		goto d
	}
	gU = l0
	gV = b
	gW = aZ
	goto X
}
