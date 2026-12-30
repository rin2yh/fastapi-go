//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p53"
	"unsafe"
)

func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, hB, b, cF, bz, bA, cG, bB, cH, bC, cI, hC, cJ, hD, cK, hE int32
	var cL, hF, cM, bD, cN, hG, aY, cO, bE, hH, aZ, hI, hJ, hK, a0, cP int32
	var cQ, a1, cR, cS, a2, cT, bF, bG, bH, cU, hL, cV, hM, cW, bI, hN int32
	var a3, cX, g, c, a4, bJ, cY, hO, cZ, ae, hP, c0, c1, c2, hQ, hR int32
	var hS, a5, c3, c4, a6, c5, c6, c7, c8, hT, hU, hV, hW, c9, hX, da int32
	var bK, hY, db, dc, dd, hZ, h0, de, bL, df, dg, h1, dh, h2, di, dj int32
	var bM, dk, dl, e, h3, h4, h5, h6, dm, dn, do, h7, h8, h9, ia, dp int32
	var ib, dq, bN, dr, af, h, ao, ic, id, bO, bP, ie, ig, ih, ii, ap int32
	var bQ, ds, ij, dt, ik, il, im, du, in, io, ip, iq, a7, ir, is, aq int32
	var dv, dw, bR, it, bS, dx, iu, iv, a8, dy, dz, iw, dA, ix, ag, iy int32
	var iz, iA, iB, iC, dB, dC, dD, a9, bT, iD, iE, iF, dE, dF, iG, iH int32
	var l, ba, dG, dH, dI, bb, dJ, iI, iJ, dK, dL, dM, bc, iK, dN, iL int32
	var bU, bd, be, bf, dO, bg, bh, ar, n, D, d, S, iM, iN, dP, iO int32
	var bV, dQ, bW, dR, dS, bX, bi, bY, dT, iP, iQ, iR, dU, dV, bZ, dW int32
	var dX, k, iS, iT, iU, dY, iV, dZ, d0, d1, iW, d2, d3, iX, iY, d4 int32
	var iZ, d5, d6, i0, i1, d7, d8, i2, d9, i3, ea, i4, eb, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, ec, je, T, ed, i, b0, ee, ef, eg, eh int32
	var jf, ei, ej, jg, jh, ji, jj, ek, jk, el, b1, em, jl, b2, en, jm int32
	var jn, U, eo, ep, b3, b4, f, eq, er, es, et, jo, jp, eu, b5, ev int32
	var ew, ex, jq, jr, js, jt, ju, jv, jw, jx, G, jy, jz, o, ey, jA int32
	var ez, jB, eA, eB, eC, jC, eD, eE, jD, eF, jE, eG, eH, jF, eI, eJ int32
	var jG, eK, jH, eL, jI, eM, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, eN int32
	var jS, jT, ah, eO, b6, bj, as, p, b7, eP, eQ, jU, jV, jW, j, jX int32
	var eR, jY, eS, eT, eU, jZ, eV, eW, j0, j1, eX, j2, eY, eZ, j3, j4 int32
	var e0, e1, j5, e2, j6, e3, j7, e4, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, e5, kh, H, e6, b8, e7, e8, e9, fa, ki, bk, bl, fb, b9, fc int32
	var kj, kk, kl, fd, km, ca, kn, at, fe, ko, kp, cb, ff, kq, kr, I int32
	var ks, cc, kt, ku, kv, kw, cd, kx, ky, fg, fh, kz, kA, kB, fi, bm int32
	var fj, fk, fl, kC, ce, au, fm, kD, kE, av, kF, cf, V, kG, fn, cg int32
	var fo, ch, fp, kH, W, u, v, fq, kI, kJ, J, kK, kL, kM, K, fr int32
	var kN, kO, kP, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var X, aw, fF, fG, fH, fI, kQ, ai, Y, L, kR, fJ, kS, kT, kU, kV int32
	var kW, ci, fK, fL, cj, kX, fM, ck, fN, kY, kZ, k0, k1, fO, fP, fQ int32
	var cl, cm, k2, k3, k4, k5, aj, fR, bn, fS, fT, fU, fV, bo, k6, cn int32
	var k7, Z, k8, k9, ak, fW, la, lb, lc, fX, fY, fZ, f0, ld, f1, le int32
	var lf, aa, co, cp, cq, f2, bp, f3, f4, f5, f6, f7, f8, f9, ax, ay int32
	var az, aA, aB, lg, lh, ga, cr, li, lj, cs, gb, gc, gd, ge, ab, gf int32
	var gg, lk, gh, ll, ct, lm, aC, gi, gj, ln, lo, lp, gk, E, lq, lr int32
	var cu, cv, gl, gm, gn, gp, gq, al, aD, gr, w, gs, gt, gu, gv, cw int32
	var gw, cx, ls, lt, am, gx, cy, gy, gz, gA, cz, aE, gB, gC, cA, aF int32
	var lu, lv, aG, gD, gE, gF, gG, gH, gI, an, gJ, gK, gL, N, F, O int32
	var gM, ac, lw, lx, ly, gN, gO, gP, bq, cB, lz, lA, lB, gQ, gR, lC int32
	var lD, q, gS, gT, gU, gV, gW, lE, lF, gX, aH, gY, cC, gZ, g0, g1 int32
	var g2, g3, g4, g5, lG, g6, lH, g7, lI, lJ, lK, lL, g8, g9, ha, hb int32
	var hc, hd, aI, aJ, aK, aL, aM, br, bs, cD, r, s, t, cE, x, y int32
	var z, A, B, C, bt, he, hf, aN, ad, aO, P, Q, aP, aQ, bu, hg int32
	var hh, bv, hi, hj, hk, hl, hm, hn, ho, aR, aS, R, aT, aU, hp, hq int32
	var hr, hs, ht, hu, bw, hv, hw, bx, hx, hy, by, hz, hA, aV, aW int32
	var lM, lN int64
	var lO, lP, lQ, lR float64
	_, _, _, _, _, _, _, _, _ = hK, hP, hS, ii, ix, iC, jd, jR, kg
	aX = 0
	hB = m.G0
	b = hB - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	cF = m.G1
	lM = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lN
	if l3 == aX {
		goto ap
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto z
	}
	if bz == 0 {
		goto ap
	}
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 67884
	hP = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto br
	}
	c0 = ae + 5130
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	if l2 < 1 {
		goto bt
	}
	c1 = 3
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	if l2 < 1 {
		goto bv
	}
	c2 = ae + 21920
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	hQ = m.G12
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, ae+104287, b)
	a = m.M
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a5 == 0 {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c3 {
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c4
	if c4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if a6 == 0 {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
B:
	c7 = m.G1
	Fn3622(m, c7+67870, 128, c7+2194)
	a = m.M
	aV = 0
	aW = b
n:
	m.G0 = aW + 192
	return aV
at:
	if aT == 0 {
		goto C
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hp {
		goto C
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hq
	if hq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	if aS == 0 {
		goto D
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hr {
		goto D
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hs
	if hs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	if aU == 0 {
		goto E
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ht {
		goto E
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hu
	if hu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+168))
	if bw == 0 {
		goto F
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hv {
		goto F
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hw
	if hw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bx == 0 {
		goto G
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hx {
		goto G
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hy
	if hy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(R)+176))
	if by == 0 {
		aV = aR
		aW = R
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hz {
		aV = aR
		aW = R
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hA
	if hA != 0 {
		aV = aR
		aW = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aV = aR
	aW = R
	goto n
h:
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	if bu == 0 {
		goto H
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hg {
		goto H
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hh
	if hh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
H:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+180))
	if bv == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hi {
		goto I
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hj
	if hj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
I:
	if Q == 0 {
		goto J
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hk {
		goto J
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hl
	if hl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	if P == 0 {
		goto K
	}
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto K
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	ho = m.G1
	Fn3622(m, ho+67870, aQ, ho+2194)
	a = m.M
	aR = 0
	aS = aN
	R = ad
	aT = aO
	aU = aP
	goto at
c:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bt == 0 {
		aN = x
		ad = b
		aO = y
		P = z
		Q = A
		aP = B
		aQ = C
		goto h
	}
	he = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < he {
		aN = x
		ad = b
		aO = y
		P = z
		Q = A
		aP = B
		aQ = C
		goto h
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hf
	if hf != 0 {
		aN = x
		ad = b
		aO = y
		P = z
		Q = A
		aP = B
		aQ = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aN = x
	ad = b
	aO = y
	P = z
	Q = A
	aP = B
	aQ = C
	goto h
a:
	cE = 0
	x = cE
	y = cE
	z = r
	A = cE
	B = s
	C = t
	goto c
o:
	cD = 0
	x = cD
	y = cD
	z = br
	A = cD
	B = ab
	C = bs
	goto c
au:
	br = 0
	bs = 167
	goto o
av:
	br = 0
	bs = cw
	goto o
i:
	x = aI
	y = aM
	z = aJ
	A = 0
	B = aK
	C = aL
	goto c
p:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gM
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 0 {
		goto bx
	}
	lw = m.G1
	lx = m.G6
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	m.Env.PyErr_SetString(m, ly, lw+43478)
	a = m.M
	aI = N
	aJ = gM
	aK = F
	aL = 173
	aM = O
	goto i
aw:
	N = gK
	F = gL
	O = 0
	goto p
e:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gJ
	gK = gJ
	gL = an
	goto aw
b:
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+87)))
	if lh&16 != 0 {
		goto by
	}
	ab = c
bz:
	gf = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		goto bA
	}
	lk = m.G28
	*(*int32)(unsafe.Add(a, uint32(lk))) = gg + 1
bA:
	gh = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[2])))
	ct = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[3])))
	lm = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ll, ct, lm)
	a = m.M
	if aC == 0 {
		goto bB
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gi {
		E = aC
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gi + 1
	E = aC
ax:
	lq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lr = m.G21
	if lq == lr {
		goto bC
	}
	gq = b + 148
	al = 0
	aD = E
	gr = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	w = Fn3608(m, aD, gq, gr)
	a = m.M
	if al == 0 {
		goto L
	}
	gs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto ay
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	cw = 167
	if w == 0 {
		goto av
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gw + 1
bE:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	am = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto M
	}
	cy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		gz = cy
		goto bF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto M
	}
	gz = gy
bF:
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gA
	if gA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if am == 0 {
		br = cx
		bs = cw
		goto o
	}
	cz = 0
	aE = Fn3720(m, ab, am, cz)
	a = m.M
	if aE == cz {
		br = cz
		bs = cw
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[5])))
	aG = m.Env.PyObject_VectorcallMethod(m, lv, b+144, int32(-2147483646), cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aG
	if aF == cA {
		goto N
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gD {
		goto N
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gE
	if gE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gF {
		goto aA
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gG
	if gG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aA:
	if aG == 0 {
		goto av
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gH {
		an = aG
		goto e
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gI
	if gI != 0 {
		an = aG
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	an = aG
	goto e
j:
	aN = ax
	ad = b
	aO = ay
	P = 0
	Q = az
	aP = aA
	aQ = aB
	goto h
O:
	f2 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = W
	if bp == 0 {
		goto P
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f3 {
		goto P
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f4
	if f4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
P:
	if v == 0 {
		goto Q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto Q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	f7 = 0
	if u == f7 {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f8 {
		goto R
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f9
	if f9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	x = f7
	y = 0
	z = co
	A = cp
	B = c
	C = cq
	goto c
d:
	co = aw
	cp = 0
	cq = aa
	goto O
f:
	bo = m.G1
	Fn3622(m, bo+67870, 160, bo+2194)
	a = m.M
	Fn3718(m, av, b+188, b+180, b+184)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k6
	cn = 163
	k7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	Z = Fn3604(m, k7, b+144, 1)
	a = m.M
	if Z == 0 {
		aa = cn
		goto d
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[6])))
	ak = Fn3605(m, Z, k9)
	a = m.M
	if ak == 0 {
		co = aw
		cp = Z
		cq = cn
		goto O
	}
	fW = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[2])))
	lb = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[3])))
	lc = m.Env.PyDict_SetItem(m, la, lb, ak)
	a = m.M
	if 0 <= lc {
		goto bG
	}
	co = ak
	cp = Z
	cq = cn
	goto O
k:
	fU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fU {
		an = c
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fV
	if fV != 0 {
		an = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	an = c
	goto e
aB:
	fP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cl
	if fO == cl {
		gK = cl
		gL = c
		goto aw
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cm
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k3
	k4 = m.G12
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	aj = Fn3608(m, k5, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aj
	fR = 170
	if aj == cm {
		r = cm
		s = c
		t = fR
		goto a
	}
	bn = 0
	Fn3655(m, aj, bn, bn, bn)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	r = bn
	s = c
	t = fR
	goto a
bH:
	k0 = m.G36
	k1 = m.Env.PyType_IsSubtype(m, cd, k0)
	a = m.M
	fO = base.B2i32(k1 == 0)
	goto aB
S:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(av)+92))
	cf = kF
bI:
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	if V == 0 {
		goto bJ
	}
	kG = m.G5
	if V != kG {
		goto bK
	}
bJ:
	fn = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if fn != 0 {
		cf = fn
		goto bI
	}
	cg = 0
	W = cg
	u = cg
	v = cg
bL:
	fq = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[9])))
	J = Fn3604(m, kJ, b+144, 1)
	a = m.M
	if J != 0 {
		goto bM
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	X = kK
T:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aw
	if X == aw {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(av)+88))
	kQ = m.G3
	ai = 160
	if fI == fH {
		aa = ai
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	L = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if Y == L {
		goto f
	}
	kR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kR)+84))
	if fJ&67108864 == 0 {
		goto bN
	}
	kS = Fn3717(m, Y, L)
	a = m.M
	if kS == 0 {
		aa = ai
		goto d
	}
	goto f
aE:
	if 1073741823 < ce {
		goto aF
	}
	fm = ce + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	kD = m.G5
	if au != kD {
		goto b
	}
	goto S
bO:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aG
	}
	kz = m.G16
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fh, kA)
	a = m.M
	if kB != 0 {
		goto bP
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fi
	fj = fi
	fk = 156
bQ:
	fl = 0
	ax = fl
	ay = fj
	az = fl
	aA = c
	aB = fk
	goto j
bR:
	fg = fe + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	ce = fg
	au = at
	goto aE
V:
	kp = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ff {
		I = cb
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ff + 1
	kq = m.G5
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	I = kr
bS:
	ks = m.Env.PyObject_IsInstance(m, c, I)
	a = m.M
	if ks != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	ku = m.G29
	if cc == ku {
		goto k
	}
	if kt&16777216 != 0 {
		goto k
	}
	kv = m.G29
	kw = m.Env.PyType_IsSubtype(m, cc, kv)
	a = m.M
	if kw != 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+87)))
	if kx&24 != 0 {
		goto k
	}
	ky = m.G36
	if cd != ky {
		goto bH
	}
	fO = 0
	goto aB
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(b9)+84))
	if fc&268435456 != 0 {
		goto W
	}
	kj = m.G36
	if b9 == kj {
		goto W
	}
	if fc&134217728 != 0 {
		goto W
	}
	kk = m.G36
	kl = m.Env.PyType_IsSubtype(m, b9, kk)
	a = m.M
	if kl == 0 {
		goto V
	}
W:
	fd = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[2])))
	ca = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[3])))
	kn = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, km, ca, kn)
	a = m.M
	if at == 0 {
		goto bO
	}
	fe = *(*int32)(unsafe.Add(a, uint32(at)))
	if fe < 1073741824 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ko = m.G5
	if at == ko {
		goto S
	}
	goto b
aI:
	if dr == 0 {
		goto bT
	}
	af = 0
	h = Fn3715(m, e, af, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	ao = 148
	if h == af {
		r = af
		s = e
		t = ao
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+4))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+87)))
	if id&16 == 0 {
		goto bU
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bO == 1 {
		goto bV
	}
	bP = 0
	if bO < bP {
		r = bP
		s = e
		t = ao
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	ie = m.G1
	ig = m.G22
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+63744, b+96)
	a = m.M
	r = bP
	s = e
	t = ao
	goto a
bW:
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h7 = m.G28
	if do != h7 {
		goto bX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h8&-6 != 8 {
		goto V
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = base.B2i32(h9 == 2)
aJ:
	if bN != 0 {
		goto aH
	}
	goto V
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	h3 = m.G9
	if e == h3 {
		goto aL
	}
	h4 = m.G10
	if e == h4 {
		goto aL
	}
	h5 = m.G5
	if e != h5 {
		goto bY
	}
aL:
	h6 = m.G9
	dr = base.B2i32(e == h6)
	goto aI
aM:
	if 1073741823 < bM {
		goto aN
	}
	dl = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	e = dk
	goto aK
bZ:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		e = c
		goto aK
	}
	dj = di + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	bM = dj
	dk = c
	goto aM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = h2
	dk = bL
	goto aM
X:
	h1 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[10])))
	if g != dh {
		goto bW
	}
	goto aH
aO:
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(hY)+84))
	if db&402653184 == 0 {
		goto X
	}
	if db&134217728 == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
b1:
	dd = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	de = 0
	bL = m.Env.PyObject_VectorcallMethod(m, h0, b+144, int32(-2147483646), de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto aP
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if bL != 0 {
		goto b0
	}
	r = de
	s = c
	t = 147
	goto a
b2:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hT = m.G28
	if c8 != hT {
		goto b3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hU&-6 != 8 {
		goto X
	}
	hV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = base.B2i32(hV == 1)
aQ:
	if bK == 0 {
		goto X
	}
	goto aO
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bJ
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
b4:
	hO = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[13])))
	if g != cZ {
		goto b2
	}
	goto aO
ap:
	switch l2 + -1 {
	case 0:
		bF = aX
		bG = 0
		goto aR
	case 1:
		cS = aX
		goto aS
	case 2:
		goto b5
	default:
		goto bq
	}
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a0 == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto m
aq:
	hC = m.G1
	cJ = 0
	hD = Fn3708(m, l3, l1+l2<<2, b+144, b+168, l2, bz, hC+67884, cJ)
	a = m.M
	if hD < cJ {
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cK != 0 {
		bD = cK
		goto b6
	}
	hE = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cL {
		goto b7
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cL + 1
b7:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cM
	bD = cM
b6:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cN != 0 {
		bE = cN
		goto b8
	}
	hG = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[10])))
	cO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cO + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	bE = aY
b8:
	if l2 != 0 {
		g = bE
		c = bD
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hH != 0 {
		g = bE
		c = bD
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ + 67884
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ + 104833
	hI = m.G12
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, aZ+104287, b+112)
	a = m.M
	goto z
ar:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cI {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cI + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	goto aq
as:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cH + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	goto ar
bp:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cG + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bA
	goto as
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cU {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cU + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	if bG != 0 {
		bI = bG
		goto ce
	}
	hL = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < cV {
		goto cf
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = cV + 1
cf:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	bI = cW
ce:
	if bF != 0 {
		g = bF
		c = bI
		goto q
	}
	hN = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[10])))
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cX {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cX + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	g = a3
	c = bI
	goto q
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cT {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cT + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	bF = cS
	bG = a2
	goto aR
b5:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cR {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	cS = a1
	goto aS
br:
	c0 = ae + 5883
	goto bs
bt:
	c1 = 1
	goto bu
bv:
	c2 = ae + 104833
	goto bw
b3:
	hW = m.G29
	if c8 == hW {
		lO = *(*float64)(unsafe.Add(a, uint32(g)+8))
		bK = base.F64_eq(lO, float64(1))
		goto aQ
	}
	c9 = 0
	hX = m.Env.PyObject_RichCompare(m, g, cZ, int32(2))
	a = m.M
	da = Fn3714(m, hX)
	a = m.M
	if c9 <= da {
		bK = da
		goto aQ
	}
	r = c9
	s = c
	t = 146
	goto a
bY:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dm <= dn {
		dr = dn
		goto aI
	}
	r = dm
	s = e
	t = 148
	goto a
bX:
	ia = m.G29
	if do == ia {
		lP = *(*float64)(unsafe.Add(a, uint32(g)+8))
		bN = base.F64_eq(lP, float64(2))
		goto aJ
	}
	dp = 0
	ib = m.Env.PyObject_RichCompare(m, g, dh, int32(2))
	a = m.M
	dq = Fn3714(m, ib)
	a = m.M
	if dp <= dq {
		bN = dq
		goto aJ
	}
	r = dp
	s = c
	t = 154
	goto a
Y:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dy
	dz = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[14])))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[15])))
	ix = m.Env.PyObject_GetOptionalAttr(m, iw, dA, b+144)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ag != 0 {
		goto cj
	}
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA
	iz = m.G1
	iA = m.G13
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+67487, b+32)
	a = m.M
ck:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dB
	bk = dB
	bl = 149
Z:
	fb = 0
	x = fb
	y = a8
	z = bk
	A = fb
	B = e
	C = bl
	goto c
bT:
	it = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[16])))
	dx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dx {
		a8 = bS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dx + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[16])))
	a8 = iv
	goto Y
l:
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dv {
		goto aT
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dw
	if dw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	bR = m.Env.PyLong_FromLong(m, aq<<7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	if bR == 0 {
		r = af
		s = e
		t = ao
		goto a
	}
	a8 = bR
	goto Y
cl:
	ir = *(*int32)(unsafe.Add(a, uint32(h)+28))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	aq = is
	goto l
aa:
	if a7 == -1 {
		r = af
		s = e
		t = ao
		goto a
	}
	aq = a7
	goto l
bU:
	iq = Fn3716(m, h)
	a = m.M
	a7 = iq
	goto aa
bV:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bQ = ap & 32
	switch int32(uint32(ap)>>2)&7 + -1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	if bQ == 0 {
		goto co
	}
	if ap&64 != 0 {
		goto cp
	}
	du = 28
cq:
	in = *(*int32)(unsafe.Add(a, uint32(h+du)))
	a7 = in
	goto aa
cn:
	if bQ == 0 {
		goto cr
	}
	if ap&64 != 0 {
		goto cs
	}
	dt = 28
ct:
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(h+dt))))
	aq = ik
	goto l
cm:
	if bQ == 0 {
		goto cl
	}
	if ap&64 != 0 {
		goto cu
	}
	ds = 28
cv:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(h+ds))))
	aq = ij
	goto l
cu:
	ds = 20
	goto cv
cr:
	il = *(*int32)(unsafe.Add(a, uint32(h)+28))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	aq = im
	goto l
cs:
	dt = 20
	goto ct
co:
	io = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	a7 = ip
	goto aa
cp:
	du = 20
	goto cq
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dC = b + 148
	dD = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[17])))
	bT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[18])))
	if bT != iD {
		goto cw
	}
	dE = 24
cx:
	dF = *(*int32)(unsafe.Add(a, uint32(a9+dE)))
	if dF == 0 {
		goto aU
	}
	iG = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, dC, -2147483646, 0)
	a = m.M
	l = iG
cy:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto aV
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aV:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dI
	bb = 149
	if l == dI {
		bk = ba
		bl = bb
		goto Z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iI = m.G32
	if dJ == iI {
		goto cz
	}
	iJ = m.G31
	if dJ != iJ {
		goto cA
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l
	dK = *(*int32)(unsafe.Add(a, uint32(l)))
	if dK <= 1073741823 {
		goto cB
	}
	bg = l
	bh = 0
	ar = 0
ab:
	n = 0
	D = bg
	d = a8
	S = bh
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if ar != 0 {
		goto cD
	}
	iM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iN = m.G32
	dP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if iM != iN {
		goto cE
	}
	if dP <= S {
		goto r
	}
	iO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(iO+S<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dQ < 1073741824 {
		dS = dQ
		bX = bV
		goto aW
	}
	bi = bV
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi
	f = bi
	eq = S + 1
cF:
	if n == 0 {
		goto ac
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto ac
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jo = m.G28
	jp = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[19])))
	if et != jo {
		goto cG
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5&1 == 0 {
		goto cH
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ev {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ev + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	o = d
cJ:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jA = m.G28
	if ey != jA {
		goto ad
	}
	ez = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(ez) {
		goto cK
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eA = jB * (1 - ez&3)
	if eA != 0 {
		goto cL
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		b6 = eB
		bj = f
		goto ae
	}
	as = f
af:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	p = as
cM:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eP {
		goto aY
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eQ
	if eQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jV = m.G28
	jW = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[20])))
	if jU != jV {
		goto cN
	}
	jX = m.G5
	if j == jX {
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(eR) {
		goto cO
	}
	jY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eS = jY * (1 - eR&3)
	if eS != 0 {
		goto cP
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eT {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eT + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	e6 = p
cR:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	e7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e7 {
		goto aZ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e8
	if e8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e9 {
		goto a0
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a0:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+180))
	n = f
	D = ki
	d = e6
	S = eq
	goto cC
aU:
	iH = m.Env.PyObject_VectorcallDict(m, a9, dC, int32(-2147483646), int32(0))
	a = m.M
	l = iH
	goto cy
cw:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+85)))
	if iE&8 == 0 {
		goto aU
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	dE = iF
	goto cx
a1:
	if 1073741823 < bU {
		bg = bd
		bh = be
		ar = bf
		goto ab
	}
	dO = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		bg = bd
		bh = be
		ar = bf
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bg = bd
	bh = be
	ar = bf
	goto ab
cA:
	bc = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	if bc == 0 {
		bk = ba
		bl = bb
		goto Z
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iK)+112))
	if dN == 0 {
		bk = ba
		bl = bb
		goto Z
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l)))
	bU = iL
	bd = bc
	be = -1
	bf = dN
	goto a1
cB:
	dL = dK + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dL
	dM = 0
	bU = dL
	bd = l
	be = dM
	bf = dM
	goto a1
cS:
	ax = f
	ay = d
	az = 0
	aA = e
	aB = 150
	goto j
ah:
	x = n
	y = d
	z = b3
	A = 0
	B = e
	C = b4
	goto c
r:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto a2
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	dW = 151
	dX = m.Env.PyObject_Size(m, e)
	a = m.M
	if dX == -1 {
		b3 = bZ
		b4 = dW
		goto ah
	}
	k = m.Env.PyLong_FromSsize_t(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	if k == 0 {
		b3 = bZ
		b4 = dW
		goto ah
	}
	iS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iT = m.G28
	if iS != iT {
		goto cT
	}
	iU = m.G5
	if k == iU {
		goto ai
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dY) {
		goto cU
	}
	iV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dZ = iV * (1 - dY&3)
	if dZ != 0 {
		goto cV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 + 1
cW:
	T = k
s:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	if T != 0 {
		i = T
		goto a3
	}
	ax = n
	ay = d
	az = 0
	aA = e
	aB = 151
	goto j
cD:
	bY = m.T0[ar].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bY
	if bY != 0 {
		f = bY
		eq = S
		goto cF
	}
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto r
	}
	iP = m.G23
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = Fn3644(m, dT, iQ)
	a = m.M
	if iR != 0 {
		goto cX
	}
	b3 = 0
	b4 = bb
	goto ah
aW:
	*(*int32)(unsafe.Add(a, uint32(bX))) = dS + 1
	bi = bX
	goto aX
cE:
	if dP <= S {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D+S<<2+16)))
	dR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dR {
		bi = bW
		goto aX
	}
	dS = dR
	bX = bW
	goto aW
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ee {
		goto a4
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ef
	if ef != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto a5
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eh
	if eh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	jf = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[21])))
	if i == ei {
		goto a6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jg = m.G28
	if ej != jg {
		goto cY
	}
	jh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jh&-6 != 10 {
		goto cZ
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = base.B2i32(ji == 1)
a7:
	if b1 != 0 {
		goto a6
	}
cZ:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		U = i
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = em + 1
	U = i
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if eo <= 1073741823 {
		goto c0
	}
	N = n
	F = U
	O = i
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	i = d
	goto a3
a8:
	*(*int32)(unsafe.Add(a, uint32(d))) = ed + 1
	goto ak
cT:
	je = m.Env.PyNumber_InPlaceXor(m, d, k)
	a = m.M
	T = je
	goto s
ai:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	if d7 == 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+56))
	if d8 == 0 {
		goto t
	}
	i2 = m.G37
	d9 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	if i2 != d9 {
		T = d9
		goto s
	}
	i3 = m.G37
	ea = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < ea {
		goto t
	}
	i4 = m.G37
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = eb
	if eb != 0 {
		goto t
	}
	i5 = m.G37
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 15710
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i7
	ja = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 144
	jb = m.G12
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, ja+104678, b+80)
	a = m.M
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ec
	ax = n
	ay = d
	az = ec
	aA = e
	aB = 151
	goto j
a9:
	iZ = m.G28
	d5 = *(*int32)(unsafe.Add(a, uint32(iZ)+48))
	if d5 == 0 {
		goto ai
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+56))
	if d6 == 0 {
		goto ai
	}
	i0 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, d, k)
	a = m.M
	T = i0
	goto s
cU:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if iY&1 == 0 {
		goto a9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d4 < 1073741824 {
		ed = d4
		goto a8
	}
	goto ak
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(d1) {
		goto a9
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d2 = iW * (1 - d1&3)
	if d2 != 0 {
		goto c1
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= d3 {
		goto ak
	}
	ed = d3
	goto a8
c1:
	iX = m.Env.PyLong_FromSsize_t(m, d2^dZ)
	a = m.M
	T = iX
	goto s
a6:
	jl = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[22])))
	en = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < en {
		U = b2
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = en + 1
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[22])))
	U = jn
	goto aj
cY:
	jj = m.G29
	if ej == jj {
		lQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
		b1 = base.F64_eq(lQ, float64(-1))
		goto a7
	}
	ek = 0
	jk = m.Env.PyObject_RichCompare(m, i, ei, int32(2))
	a = m.M
	el = Fn3714(m, jk)
	a = m.M
	if ek <= el {
		b1 = el
		goto a7
	}
	aI = n
	aJ = ek
	aK = e
	aL = 152
	aM = i
	goto i
c0:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep != 0 {
		N = n
		F = U
		O = i
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = n
	F = U
	O = i
	goto p
ba:
	goto cS
ae:
	*(*int32)(unsafe.Add(a, uint32(bj))) = b6 + 1
	as = bj
	goto af
bb:
	x = f
	y = d
	z = eO
	A = 0
	B = e
	C = 150
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ah
	if ah != 0 {
		p = ah
		goto cM
	}
	eO = 0
	goto bb
c2:
	jT = m.Env.PyLong_FromSsize_t(m, eD^eA)
	a = m.M
	ah = jT
	goto u
c3:
	jS = m.Env.PyNumber_Xor(m, G, f)
	a = m.M
	ah = jS
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	if G == 0 {
		goto ba
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jz = m.G28
	if jy != jz {
		goto c3
	}
	o = G
	goto cJ
c4:
	ju = m.G28
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+48))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+8))
	jx = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, eu, d)
	a = m.M
	G = jx
	goto v
cG:
	jr = m.G29
	if et != jr {
		goto c5
	}
	lR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	js = m.Env.PyFloat_FromDouble(m, base.F64_mul(lR, float64(1.000003e+06)))
	a = m.M
	G = js
	goto v
cH:
	if b5&-8 != 8 {
		goto c4
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b5&2 != 0 {
		goto c6
	}
	ex = ew
c7:
	jq = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ex)*1000003)
	a = m.M
	G = jq
	goto v
c6:
	ex = 0 - ew
	goto c7
c5:
	jt = m.Env.PyNumber_Multiply(m, eu, d)
	a = m.M
	G = jt
	goto v
ad:
	eI = *(*int32)(unsafe.Add(a, uint32(ey)+48))
	if eI == 0 {
		goto w
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eJ == 0 {
		goto w
	}
	jG = m.G37
	eK = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, o, f)
	a = m.M
	if jG != eK {
		ah = eK
		goto u
	}
	jH = m.G37
	eL = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < eL {
		goto w
	}
	jI = m.G37
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = eM
	if eM != 0 {
		goto w
	}
	jJ = m.G37
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 94
	jK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jL
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	jP = m.G12
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+104678, b+48)
	a = m.M
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eN
	eO = eN
	goto bb
bc:
	jE = m.G28
	eG = *(*int32)(unsafe.Add(a, uint32(jE)+48))
	if eG == 0 {
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+56))
	if eH == 0 {
		goto ad
	}
	jF = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, o, f)
	a = m.M
	ah = jF
	goto u
cK:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if jD&1 == 0 {
		goto bc
	}
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= eF {
		as = o
		goto af
	}
	b6 = eF
	bj = o
	goto ae
cL:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eC) {
		goto bc
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eD = jC * (1 - eC&3)
	if eD != 0 {
		goto c2
	}
	eE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= eE {
		as = o
		goto af
	}
	b6 = eE
	bj = o
	goto ae
g:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H == 0 {
		goto ba
	}
	e6 = H
	goto cR
al:
	H = j
	goto g
cN:
	kh = m.Env.PyNumber_And(m, p, j)
	a = m.M
	H = kh
	goto g
ag:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(j4)+48))
	if e0 == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+52))
	if e1 == 0 {
		goto x
	}
	j5 = m.G37
	e2 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, p, j)
	a = m.M
	if j5 != e2 {
		H = e2
		goto g
	}
	j6 = m.G37
	e3 = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < e3 {
		goto x
	}
	j7 = m.G37
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = e4
	if e4 != 0 {
		goto x
	}
	j8 = m.G37
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 38
	j9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ka
	kd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	ke = m.G12
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, kd+104678, b+64)
	a = m.M
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e5
	ax = f
	ay = d
	az = e5
	aA = e
	aB = 150
	goto j
bd:
	j2 = m.G28
	eY = *(*int32)(unsafe.Add(a, uint32(j2)+48))
	if eY == 0 {
		goto ag
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+52))
	if eZ == 0 {
		goto ag
	}
	j3 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, p, j)
	a = m.M
	H = j3
	goto g
cO:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if j1&1 == 0 {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eX + 1
	H = j
	goto g
cP:
	eU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(eU) {
		goto bd
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eV = jZ * (1 - eU&3)
	if eV != 0 {
		goto c8
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eW + 1
	goto al
c8:
	j0 = m.Env.PyLong_FromSsize_t(m, eV&eS)
	a = m.M
	H = j0
	goto g
c9:
	kC = *(*int32)(unsafe.Add(a, uint32(bm)))
	ce = kC
	au = bm
	goto aE
aG:
	bm = Fn3625(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bm
	if bm != 0 {
		goto c9
	}
	fj = 0
	fk = 156
	goto bQ
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	kE = m.G5
	if au != kE {
		goto b
	}
	goto S
bK:
	fo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fo {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fo + 1
da:
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fp {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fp + 1
db:
	kH = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	u = kH
	v = ch
	goto bL
bM:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[6])))
	K = Fn3605(m, J, kM)
	a = m.M
	if K == 0 {
		goto be
	}
	fr = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[2])))
	kO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	kP = m.Env.PyDict_SetItem(m, kN, kO, K)
	a = m.M
	if kP < 0 {
		goto be
	}
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto bf
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto bg
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fw
	if v == fw {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if W == 0 {
		goto an
	}
	fz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fz {
		goto an
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fA
	if fA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	if u == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto b
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
be:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		X = K
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		X = K
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	X = K
	goto T
bN:
	kT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+84))
	if -1 < kU {
		goto y
	}
	if -1 < fJ {
		goto y
	}
	kV = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if kV&1073741824 == 0 {
		goto y
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if kW&64 == 0 {
		goto y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if ci == 0 {
		goto dc
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if fK < 1 {
		aa = ai
		goto d
	}
	fL = fK
	cj = ci + 16
dd:
	kX = *(*int32)(unsafe.Add(a, uint32(cj)))
	if kX == L {
		goto f
	}
	fM = fL + -1
	if fM == 0 {
		aa = ai
		goto d
	}
	fL = fM
	cj = cj + 4
	goto dd
y:
	kZ = m.Env.PyErr_GivenExceptionMatches(m, Y, L)
	a = m.M
	if kZ == 0 {
		aa = ai
		goto d
	}
	goto f
dc:
	ck = Y
de:
	if ck == 0 {
		goto df
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ck)+128))
	if fN == L {
		goto f
	}
	ck = fN
	goto de
df:
	kY = m.G18
	if L != kY {
		aa = ai
		goto d
	}
	goto f
bG:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fX {
		goto bh
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fY
	if fY != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bh:
	fZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fZ {
		goto bi
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0
	if f0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bi:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn3595(m, ld)
	a = m.M
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f1
	le = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn3595(m, le)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn3595(m, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f1
	Fn3719(m, av, v, W, u)
	a = m.M
	goto b
by:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + 1
dg:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	cs = m.Env.PyObject_VectorcallMethod(m, lj, b+144, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cs
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto bj
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if cs == 0 {
		r = cr
		s = c
		t = 166
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto bk
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ge
	if ge != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	ab = cs
	goto bz
bB:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto dh
	}
	ln = m.G16
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, gj, lo)
	a = m.M
	if lp == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	gk = Fn3625(m, ct)
	a = m.M
	if gk == 0 {
		goto au
	}
	E = gk
	goto ax
bC:
	cu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = gl + 1
di:
	gm = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = gm + 1
dj:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gn {
		goto bl
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	if gp != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bl:
	gq = b + 144
	al = cv
	aD = cu
	gr = 2
	goto bD
bx:
	gN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gN {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gN + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	gO = b + 148
	gP = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[24])))
	cB = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[18])))
	if cB != lz {
		goto dl
	}
	gQ = 24
dm:
	gR = *(*int32)(unsafe.Add(a, uint32(bq+gQ)))
	if gR == 0 {
		goto bm
	}
	lC = m.T0[gR].(func(*base.Module, int32, int32, int32, int32) int32)(m, bq, gO, -2147483646, 0)
	a = m.M
	q = lC
dn:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
	gT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gT {
		goto bn
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gU
	if gU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	gV = 173
	if q == 0 {
		aI = N
		aJ = gS
		aK = F
		aL = gV
		aM = O
		goto i
	}
	gW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gW {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gW + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	gX = 0
	aH = m.Env.PyObject_VectorcallMethod(m, lF, b+144, int32(-2147483646), gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto ao
	}
	cC = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		g0 = cC
		goto dp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto ao
	}
	g0 = gZ
dp:
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g2
	if aH == g2 {
		aI = N
		aJ = gX
		aK = F
		aL = gV
		aM = O
		goto i
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g3 {
		goto bo
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g4
	if g4 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bo:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g5
	lG = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[26])))
	lH = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(lH)+76))
	if g7 == g5 {
		goto dq
	}
	lI = m.G5
	lJ = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, a4, g6, lI)
	a = m.M
	g8 = lJ
dr:
	g9 = 0
	if g9 <= g8 {
		goto ds
	}
	aI = N
	aJ = g9
	aK = F
	aL = 174
	aM = O
	goto i
bm:
	lD = m.Env.PyObject_VectorcallDict(m, bq, gO, int32(-2147483646), int32(0))
	a = m.M
	q = lD
	goto dn
dl:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+85)))
	if lA&8 == 0 {
		goto bm
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cB)+28))
	gQ = lB
	goto dm
dq:
	lK = m.G5
	lL = m.Env.PyObject_SetAttr(m, a4, g6, lK)
	a = m.M
	g8 = lL
	goto dr
ds:
	ha = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < hb {
		hd = ha
		goto dt
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = hb + 1
	hd = hc
dt:
	aR = hd
	aS = N
	R = b
	aT = O
	aU = F
	goto at
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, h3, b, cL, bW, bX, cM, bY, cN, h4, cO, h5, cP, h6, cQ, h7 int32
	var cR, a2, h8, bZ, h9, b0, cS, b1, cT, ia, cU, ib, cV, a3, ic, id int32
	var ie, i, a4, c, G, cW, cX, ig, b2, ih, au, cY, cZ, ii, ij, ik int32
	var c0, b3, Q, il, c1, im, c2, in, io, n, b4, c3, c4, c5, ip, iq int32
	var q, c6, b5, c7, c8, c9, ir, is, it, iu, da, db, dc, dd, de, df int32
	var dg, iv, b6, iw, av, dh, di, ix, iy, iz, dj, b7, R, iA, dk, iB int32
	var dl, iC, iD, f, aw, dm, dn, do, dp, iE, b8, iF, ax, dq, dr, iG int32
	var iH, iI, ds, w, iJ, dt, iK, du, iL, iM, o, dv, dw, dx, iN, iO int32
	var dy, ad, dz, b9, dA, dB, dC, iP, iQ, ca, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, d, dN, iR, cb, iS, ay, dO, dP, iT, iU, iV, dQ int32
	var cc, az, iW, iX, dR, dS, dT, aA, dU, dV, iY, cd, iZ, aB, dW, dX int32
	var i0, i1, i2, dY, ce, S, i3, dZ, i4, d0, i5, i6, x, d1, d2, d3 int32
	var i7, i8, a5, cf, d4, d5, d6, d7, d8, aC, d9, ea, eb, i9, a6, ec int32
	var ed, ee, ef, eg, g, eh, ei, ja, cg, jb, aD, ej, ek, jc, jd, je int32
	var el, ch, T, jf, em, jg, en, jh, ji, r, eo, ep, eq, jj, jk, a7 int32
	var ci, er, es, et, eu, ae, aE, ev, ew, ex, h, ey, ez, eA, eB, a8 int32
	var a9, ba, bb, eC, jl, cj, jm, aF, eD, eE, jn, jo, jp, eF, ck, U int32
	var jq, eG, jr, eH, js, jt, y, eI, eJ, af, ju, jv, jw, eK, jx, eL int32
	var eM, eN, jy, cl, jz, aG, eO, eP, jA, jB, jC, eQ, cm, V, jD, eR int32
	var jE, eS, jF, jG, W, eT, eU, eV, cn, eW, eX, eY, eZ, p, ag, jH int32
	var co, X, jI, e0, cp, e1, cq, e2, jJ, bc, s, t, e3, e4, jK, cr int32
	var jL, aH, e5, e6, jM, jN, jO, e7, z, jP, e8, jQ, e9, jR, jS, u int32
	var fa, fb, jT, jU, ah, ai, fc, fd, cs, ct, fe, ff, H, Y, bd, be int32
	var fg, aI, fh, fi, fj, fk, fl, fm, fn, fo, fp, bf, fq, fr, fs, ft int32
	var fu, fv, aJ, bg, fw, fx, v, fy, bh, fz, fA, fB, bi, fC, fD, fE int32
	var fF, fG, fH, jV, bj, Z, I, jW, fI, jX, jY, jZ, j0, j1, cu, fJ int32
	var cv, fK, j2, fL, cw, fM, j3, j4, cx, fN, e, fO, j5, fP, j6, fQ int32
	var j7, j8, J, cy, fR, j9, cz, ka, aK, fS, fT, kb, kc, kd, fU, A int32
	var ke, fV, kf, fW, kg, kh, aa, fX, fY, fZ, f0, f1, f2, f3, f4, ki int32
	var f5, f6, f7, kj, f8, kk, f9, kl, km, B, bk, bl, kn, ko, K, kp int32
	var ga, kq, gb, kr, ks, ab, gc, gd, ge, gf, gg, gh, gi, gj, kt, ku int32
	var kv, bm, bn, bo, gk, gl, gm, bp, gn, gp, gq, gr, gs, bq, gt, gu int32
	var gv, br, gw, gx, gy, gz, gA, gB, gC, C, D, E, gD, gE, kw, cA int32
	var kx, aL, gF, gG, ky, kz, kA, gH, cB, L, kB, kC, bs, bt, gI, gJ int32
	var gK, gL, aM, aj, gM, gN, kD, ac, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var gW, cC, gX, gY, cD, gZ, kE, cE, kF, aN, g0, g1, kG, kH, kI, g2 int32
	var F, kJ, kK, bu, cF, g3, g4, g5, g6, g7, g8, ak, g9, kL, aO, ha int32
	var kM, bv, hb, hc, cG, hd, he, hf, hg, bw, hh, hi, hj, hk, al, am int32
	var an, hl, hm, hn, ao, ap, aq, ar, bx, as, ho, hp, kN, kO, kP, kQ int32
	var kR, kS, at, aP, hq, by, bz, bA, bB, bC, bD, aQ, aR, hr, cH, cI int32
	var hs, bE, bF, j, k, l, ht, bG, bH, bI, bJ, bK, cJ, aS, N, O int32
	var P, aT, aU, aV, aW, bL, hu, hv, bM, hw, hx, bN, hy, hz, hA, hB int32
	var hC, hD, hE, hF, hG, bO, aX, aY, aZ, a0, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, bP, hP, hQ, bQ, hR, hS, bR, hT, hU, hV, bS, kT, kU, kV int32
	var bT, hW, hX, bU, hY, hZ, bV, h0, h1, h2, a1 int32
	var kW, kX int64
	_, _ = ie, kV
	cK = 0
	h3 = m.G0
	b = h3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cL = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kX
	if l3 == cK {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bW < 0 {
		goto o
	}
	if bW == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 96794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 21920
	ic = m.G12
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, a3+104287, b)
	a = m.M
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == 0 {
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hY {
		goto p
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hZ
	if hZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
p:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		goto q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h0 {
		goto q
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h1
	if h1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
q:
	h2 = m.G1
	Fn4346(m, h2+96787, 493, h2+2225)
	a = m.M
	a1 = 0
i:
	m.G0 = b + 144
	return a1
o:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT == 0 {
		goto h
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hW {
		goto h
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hX
	if hX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS + 96794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS + 21920
	kT = m.G12
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, bS+104287, b+32)
	a = m.M
	goto o
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bg:
	cX = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[29])))
	b2 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[30])))
	ih = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ig, b2, ih)
	a = m.M
	if au == 0 {
		goto bh
	}
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cY + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	Q = au
bj:
	il = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[31])))
	im = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if c2 == 0 {
		goto bk
	}
	in = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, Q, c1)
	a = m.M
	n = in
bl:
	b4 = 504
	if n == 0 {
		bE = c
		bF = b4
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c5 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	q = m.Env.PyObject_VectorcallMethod(m, iq, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c6 < 1073741824 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
r:
	if q == 0 {
		bE = c
		bF = b4
		goto k
	}
	ir = m.G9
	if q == ir {
		goto ae
	}
	is = m.G10
	if q == is {
		goto ae
	}
	it = m.G5
	if q != it {
		goto bo
	}
ae:
	iu = m.G9
	dc = base.B2i32(q == iu)
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = df
	if dc == df {
		d = c
		goto ag
	}
	dg = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[29])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[30])))
	iw = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b6, iw)
	a = m.M
	if av == 0 {
		goto bq
	}
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dh + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	R = av
bs:
	iA = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[31])))
	iB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dl == 0 {
		goto bt
	}
	iC = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, R, dk)
	a = m.M
	f = iC
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	aw = 505
	if f == 0 {
		bE = c
		bF = aw
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
bv:
	dp = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[29])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[30])))
	iF = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b8, iF)
	a = m.M
	if ax == 0 {
		goto bw
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		w = ax
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq + 1
	w = ax
ai:
	iJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[31])))
	iK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if du == 0 {
		goto bx
	}
	iL = m.T0[du].(func(*base.Module, int32, int32) int32)(m, w, dt)
	a = m.M
	o = iL
by:
	if o != 0 {
		goto bz
	}
	bG = c
	bH = f
	bI = w
	bJ = 0
	bK = aw
s:
	cJ = 0
	aS = bG
	N = bH
	O = bI
	P = bJ
	aT = cJ
	aU = cJ
	aV = bK
	aW = cJ
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bL == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
t:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == 0 {
		goto u
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hw {
		goto u
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hx
	if hx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
u:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN == 0 {
		goto v
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hy {
		goto v
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hz
	if hz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	hA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hA {
		goto w
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hB
	if hB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if O == 0 {
		goto x
	}
	hC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hC {
		goto x
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hD
	if hD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if P == 0 {
		goto y
	}
	hE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hE {
		goto y
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hF
	if hF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	hG = m.G1
	Fn4346(m, hG+96787, aV, hG+2225)
	a = m.M
	bO = aS
	aX = 0
	aY = aT
	aZ = aU
	a0 = aW
bA:
	if aZ == 0 {
		goto z
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hH {
		goto z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hI
	if hI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
z:
	if aY == 0 {
		goto A
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hJ {
		goto A
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hK
	if hK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	if a0 == 0 {
		goto B
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hL {
		goto B
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hM
	if hM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	hN = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hN {
		goto aj
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hO
	if hO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bP == 0 {
		goto C
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hP {
		goto C
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hQ
	if hQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bQ == 0 {
		goto D
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hR {
		goto D
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hS
	if hS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
D:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR == 0 {
		a1 = aX
		goto i
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hT {
		a1 = aX
		goto i
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hU
	if hU != 0 {
		a1 = aX
		goto i
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a1 = aX
	goto i
Z:
	if l2 != 2 {
		goto bf
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cT + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	ia = m.G9
	cU = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < cU {
		goto bD
	}
	ib = m.G9
	*(*int32)(unsafe.Add(a, uint32(ib))) = cU + 1
bD:
	cV = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	i = cV
	goto j
aa:
	h4 = m.G1
	cO = 0
	h5 = Fn4490(m, l3, l1+l2<<2, b+80, b+64, l2, bW, h4+96794, cO)
	a = m.M
	if h5 < cO {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cP != 0 {
		a2 = cP
		goto bE
	}
	h6 = m.G9
	cQ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < cQ {
		goto bF
	}
	h7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(h7))) = cQ + 1
bF:
	cR = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cR
	a2 = cR
bE:
	if 1 < uint32(l2) {
		i = a2
		goto j
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if h8 == 0 {
		hV = l2
		goto ac
	}
	bZ = l2 + 1
	if bZ == 2 {
		i = a2
		goto j
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b+64+bZ<<2)))
	if h9 == 0 {
		hV = bZ
		goto ac
	}
	i = a2
	goto j
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cN + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	goto aa
be:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cM + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	goto ab
a:
	ht = 0
	bG = j
	bH = ht
	bI = ht
	bJ = k
	bK = l
	goto s
bh:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto ak
	}
	ii = m.G16
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cZ, ij)
	a = m.M
	if ik != 0 {
		goto bI
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	j = c
	k = c0
	l = 504
	goto a
ak:
	b3 = Fn4370(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	if b3 != 0 {
		Q = b3
		goto bj
	}
	j = c
	k = 0
	l = 504
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bk:
	io = m.Env.PyObject_GetAttr(m, Q, c1)
	a = m.M
	n = io
	goto bl
k:
	j = bE
	k = 0
	l = bF
	goto a
bn:
	b5 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c8 = b5
bK:
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto r
bJ:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto r
	}
	c8 = c7
	goto bK
bo:
	da = 0
	db = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if db < da {
		j = c
		k = da
		l = b4
		goto a
	}
	dc = db
	goto bp
al:
	hs = 0
	bG = c
	bH = f
	bI = hs
	bJ = hs
	bK = aw
	goto s
ag:
	dN = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[29])))
	cb = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[33])))
	iS = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iR, cb, iS)
	a = m.M
	if ay == 0 {
		goto bL
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dO {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	az = ay
bN:
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[34])))
	dR = m.Env.PyObject_HasAttrWithError(m, az, iX)
	a = m.M
	if dR == -1 {
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
an:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if dR == aA {
		C = aA
		D = aA
		E = aA
		goto e
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dU
	dV = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[29])))
	cd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[30])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cd, iZ)
	a = m.M
	if aB == dU {
		goto bO
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	S = aB
bQ:
	i3 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[35])))
	i4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if d0 == 0 {
		goto bR
	}
	i5 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, S, dZ)
	a = m.M
	x = i5
bS:
	d1 = 508
	if x == 0 {
		bE = d
		bF = d1
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = m.G21
	if i7 == i8 {
		goto bT
	}
	d8 = 0
	aC = x
	d9 = b + 84
	ea = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	eb = 0
	i9 = Fn4371(m, aC, d9, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i9
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a6 == eb {
		goto E
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto E
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ed
	if ed != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto ap
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	g = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if g == 0 {
		j = d
		k = ee
		l = d1
		goto a
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[29])))
	cg = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	jb = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cg, jb)
	a = m.M
	if aD == eh {
		goto bV
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	T = aD
bX:
	jf = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[35])))
	jg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if en == 0 {
		goto bY
	}
	jh = m.T0[en].(func(*base.Module, int32, int32) int32)(m, T, em)
	a = m.M
	r = jh
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	eo = 509
	if r != 0 {
		goto b0
	}
	a9 = 0
	ba = eo
F:
	bb = 0
	aS = d
	N = bb
	O = bb
	P = a9
	aT = bb
	aU = g
	aV = ba
	aW = bb
	goto l
bq:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto aq
	}
	ix = m.G16
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, di, iy)
	a = m.M
	if iz != 0 {
		goto b1
	}
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	j = c
	k = dj
	l = 505
	goto a
aq:
	b7 = Fn4370(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b7
	if b7 != 0 {
		R = b7
		goto bs
	}
	j = c
	k = 0
	l = 505
	goto a
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	iD = m.Env.PyObject_GetAttr(m, R, dk)
	a = m.M
	f = iD
	goto bu
bw:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto b2
	}
	iG = m.G16
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, dr, iH)
	a = m.M
	if iI == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	ds = Fn4370(m, b8)
	a = m.M
	if ds == 0 {
		goto al
	}
	w = ds
	goto ai
bx:
	iM = m.Env.PyObject_GetAttr(m, w, dt)
	a = m.M
	o = iM
	goto by
bz:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto ar
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dx + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	dy = 0
	ad = m.Env.PyObject_VectorcallMethod(m, iO, b+80, int32(-2147483646), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto G
	}
	b9 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		dB = b9
		goto b4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA
b4:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if ad == 0 {
		bG = c
		bH = f
		bI = 0
		bJ = dy
		bK = aw
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	ca = m.Env.PyObject_VectorcallMethod(m, iQ, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
at:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	if ca == dK {
		j = c
		k = dH
		l = aw
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto av
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	d = ca
	goto ag
H:
	cI = 0
	aS = d
	N = cI
	O = cI
	P = cH
	aT = h
	aU = g
	aV = 510
	aW = cI
	goto l
f:
	hr = 0
	aS = d
	N = hr
	O = hr
	P = aQ
	aT = h
	aU = g
	aV = aR
	aW = y
	goto l
m:
	aS = d
	N = 0
	O = by
	P = bz
	aT = bA
	aU = bB
	aV = bC
	aW = bD
	goto l
g:
	Fn4348(m, ag, s, bc, t)
	a = m.M
	hq = 0
	by = hq
	bz = hq
	bA = h
	bB = g
	bC = aP
	bD = p
	goto m
c:
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	Fn4328(m, ao)
	a = m.M
	Fn4328(m, aq)
	a = m.M
	Fn4328(m, ar)
	a = m.M
	Fn4496(m, bx, b+116, b+112, b+108)
	a = m.M
	Fn4347(m, bx, b+128, b+124, b+120)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto aw
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hp
	if hp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4348(m, bx, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4391(m, bx, kQ, kR, kS)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	aP = ap
	goto g
ax:
	ao = J
	ap = cy
	aq = 0
	ar = hn
	goto c
ay:
	hn = 0
	goto ax
az:
	by = 0
	bz = hm
	bA = C
	bB = D
	bC = 529
	bD = E
	goto m
I:
	hm = 0
	goto az
aA:
	hl = 0
	by = hl
	bz = hl
	bA = C
	bB = D
	bC = 530
	bD = E
	goto m
d:
	bO = d
	aX = d
	aY = al
	aZ = am
	a0 = an
	goto bA
e:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gD
	gE = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[29])))
	cA = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[38])))
	kx = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, kw, cA, kx)
	a = m.M
	if aL == gD {
		goto b5
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gF + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	L = aL
b7:
	kB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kC = m.G21
	if kB == kC {
		goto b8
	}
	aM = L
	aj = 0
	gM = b + 80 | 4
	gN = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	kD = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[39])))
	if ac == 0 {
		goto I
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gO + 1
ca:
	gP = m.Env.PyObject_Vectorcall(m, aM, gM, gN, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gP
	if aj == 0 {
		goto J
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto J
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gS {
		goto aB
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gT
	if gT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	gU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gU {
		goto aC
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gV
	if gV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gW
	if gP == gW {
		goto I
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gX {
		goto aD
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gY
	if gY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aD:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	gZ = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[29])))
	cE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[40])))
	kF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kE, cE, kF)
	a = m.M
	if aN == cD {
		goto cb
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g0 {
		F = aN
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g0 + 1
	F = aN
aE:
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kK = m.G21
	if kJ == kK {
		goto cc
	}
	g7 = 0
	g8 = b + 80 | 4
	ak = F
	g9 = -2147483646
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g7
	kL = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	if aO == 0 {
		hh = ak
		goto ce
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ha {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ha + 1
cf:
	kM = m.Env.PyObject_Vectorcall(m, ak, g8, g9, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kM
	bv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bv == 0 {
		goto K
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hb {
		goto K
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hc
	if hc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hd {
		goto aF
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = he
	if he != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hf {
		goto aG
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hg
	if hg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bw != 0 {
		goto cg
	}
	hh = 0
ce:
	by = 0
	bz = hh
	bA = C
	bB = D
	bC = 530
	bD = E
	goto m
bO:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto aH
	}
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, dX, i1)
	a = m.M
	if i2 != 0 {
		goto ch
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dY
	j = d
	k = dY
	l = 508
	goto a
am:
	j = d
	k = 0
	l = 507
	goto a
bL:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aI
	}
	iT = m.G16
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dP, iU)
	a = m.M
	if iV != 0 {
		goto ci
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dQ
	j = d
	k = dQ
	l = 507
	goto a
aI:
	cc = Fn4370(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc
	if cc == 0 {
		goto am
	}
	az = cc
	goto bN
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
aH:
	ce = Fn4370(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	if ce != 0 {
		S = ce
		goto bQ
	}
	j = d
	k = 0
	l = 508
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
bR:
	i6 = m.Env.PyObject_GetAttr(m, S, dZ)
	a = m.M
	x = i6
	goto bS
bT:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	cf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d4 + 1
cj:
	d5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d5 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d5 + 1
ck:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d6 {
		goto aJ
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d7
	if d7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	d8 = a5
	aC = cf
	d9 = b + 80
	ea = 2
	goto bU
cl:
	eC = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[29])))
	cj = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[33])))
	jm = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cj, jm)
	a = m.M
	if aF == 0 {
		goto cm
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aF
	U = aF
co:
	jq = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[41])))
	jr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if eH == 0 {
		goto cp
	}
	js = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, U, eG)
	a = m.M
	y = js
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	if y == 0 {
		cH = a8
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto aK
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	ju = m.G5
	jv = m.G10
	jw = m.G9
	eK = base.B2i32(i == jw) | (base.B2i32(i == jv) | base.B2i32(i == ju))
	if eK != 1 {
		goto cr
	}
	jx = m.G9
	eM = base.B2i32(i == jx)
cs:
	if eM == 0 {
		goto ct
	}
	p = y
cu:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	co = jH
cv:
	X = *(*int32)(unsafe.Add(a, uint32(co)))
	if X == 0 {
		goto cw
	}
	jI = m.G5
	if X != jI {
		goto cx
	}
cw:
	e0 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if e0 != 0 {
		co = e0
		goto cv
	}
	cp = 0
	bc = cp
	s = cp
	t = cp
cy:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e3
	e4 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[29])))
	cr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[33])))
	jL = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jK, cr, jL)
	a = m.M
	if aH == e3 {
		goto cz
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		z = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5 + 1
	z = aH
aL:
	jP = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[34])))
	jQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if e9 == 0 {
		goto cA
	}
	jR = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, z, e8)
	a = m.M
	u = jR
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		v = z
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	jT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jU = m.G21
	if jT == jU {
		goto cC
	}
	H = 0
	Y = u
	bd = b + 80 | 4
	be = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	fg = 0
	aI = Fn4371(m, Y, bd, be, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	if H == fg {
		goto M
	}
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fh {
		goto M
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fi
	if fi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fj {
		goto aN
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fk
	if fk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aN:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl
	if aI == fl {
		goto cD
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fm {
		goto aO
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fn
	if fn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
cE:
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = bc
	if bf == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if s == 0 {
		goto O
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fs {
		goto O
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ft
	if ft != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if t == 0 {
		al = h
		am = g
		an = p
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fu {
		al = h
		am = g
		an = p
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fv
	if fv != 0 {
		al = h
		am = g
		an = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	al = h
	am = g
	an = p
	goto d
bV:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto aP
	}
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, ek, jd)
	a = m.M
	if je != 0 {
		goto cF
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	a9 = el
	ba = 509
	goto F
aP:
	ch = Fn4370(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	if ch != 0 {
		T = ch
		goto bX
	}
	a9 = 0
	ba = 509
	goto F
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bY:
	ji = m.Env.PyObject_GetAttr(m, T, em)
	a = m.M
	r = ji
	goto bZ
b0:
	ep = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ep {
		goto aQ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eq
	if eq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jk = m.G21
	if jj == jk {
		goto cG
	}
	ae = 0
	aE = r
	ev = b + 84
	ew = -2147483647
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	ex = 0
	h = Fn4371(m, aE, ev, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	if ae == ex {
		goto P
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	eA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aR:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a8
	if h != 0 {
		goto cl
	}
	a9 = a8
	ba = eo
	goto F
cG:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	er = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = er + 1
cI:
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = es + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	et = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	ae = ci
	aE = a7
	ev = b + 80
	ew = 2
	goto cH
cm:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aT
	}
	jn = m.G16
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eE, jo)
	a = m.M
	if jp != 0 {
		goto cK
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eF
	cH = eF
	goto H
aT:
	ck = Fn4370(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck == 0 {
		cH = a8
		goto H
	}
	U = ck
	goto co
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cp:
	jt = m.Env.PyObject_GetAttr(m, U, eG)
	a = m.M
	y = jt
	goto cq
cr:
	eL = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= eL {
		eM = eL
		goto cs
	}
	aQ = af
	aR = 511
	goto f
ct:
	eN = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[29])))
	cl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[33])))
	jz = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jy, cl, jz)
	a = m.M
	if aG == 0 {
		goto cL
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eO + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	V = aG
cN:
	jD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[42])))
	jE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eS == 0 {
		goto cO
	}
	jF = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, V, eR)
	a = m.M
	W = jF
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	eT = 512
	if W == 0 {
		aQ = af
		aR = eT
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eU {
		goto aU
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eV
	if eV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aU:
	cn = Fn4364(m, y, W, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	if cn == 0 {
		aQ = af
		aR = eT
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		goto aV
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eX
	if eX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eY {
		goto aW
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eZ
	if eZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	p = cn
	goto cu
cL:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto aX
	}
	jA = m.G16
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_GivenExceptionMatches(m, eP, jB)
	a = m.M
	if jC != 0 {
		goto cQ
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eQ
	aQ = eQ
	aR = 512
	goto f
aX:
	cm = Fn4370(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	if cm != 0 {
		V = cm
		goto cN
	}
	aQ = af
	aR = 512
	goto f
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cO:
	jG = m.Env.PyObject_GetAttr(m, V, eR)
	a = m.M
	W = jG
	goto cP
cx:
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e1 + 1
cR:
	cq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e2 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e2 + 1
cS:
	jJ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	bc = X
	s = cq
	t = jJ
	goto cy
b:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == fy {
		goto Q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fz {
		goto Q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fA
	if fA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
Q:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fB
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi == fB {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
R:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fE
	if v == fE {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fF {
		goto S
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	if fG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	fH = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	jV = m.G55
	bj = 514
	if fH == 0 {
		aP = bj
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	I = *(*int32)(unsafe.Add(a, uint32(jV)))
	if Z == I {
		goto T
	}
	jW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jW)+84))
	if fI&67108864 == 0 {
		goto cT
	}
	jX = Fn4368(m, Z, I)
	a = m.M
	cx = jX
aY:
	if cx == 0 {
		aP = bj
		goto g
	}
T:
	fN = m.G1
	Fn4346(m, fN+96787, 514, fN+2225)
	a = m.M
	Fn4347(m, ag, b+136, b+132, b+140)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fO {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fO + 1
cU:
	j5 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[43])))
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if fQ == 0 {
		goto cV
	}
	j7 = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, e, fP)
	a = m.M
	J = j7
cW:
	cy = 517
	if J != 0 {
		goto cX
	}
	bn = cy
	bo = 0
U:
	gk = 0
	ao = gk
	ap = bn
	aq = gk
	ar = bo
	goto c
cz:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aZ
	}
	jM = m.G16
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_GivenExceptionMatches(m, e6, jN)
	a = m.M
	if jO != 0 {
		goto cY
	}
	v = 0
	goto b
aZ:
	e7 = Fn4370(m, cr)
	a = m.M
	if e7 != 0 {
		z = e7
		goto aL
	}
	v = 0
	goto b
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cA:
	jS = m.Env.PyObject_GetAttr(m, z, e8)
	a = m.M
	u = jS
	goto cB
cC:
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fc {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fc + 1
cZ:
	fd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fd {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fd + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	cs = 4
	ct = b + 80
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fe {
		H = ah
		Y = ai
		bd = ct
		be = cs
		goto L
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	if ff != 0 {
		H = ah
		Y = ai
		bd = ct
		be = cs
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	H = ah
	Y = ai
	bd = ct
	be = cs
	goto L
cD:
	aJ = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bg == aJ {
		v = aJ
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fw {
		v = aJ
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fx
	if fx != 0 {
		v = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	v = aJ
	goto b
cT:
	jY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+84))
	if -1 < jZ {
		goto n
	}
	if -1 < fI {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if j0&1073741824 == 0 {
		goto n
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if j1&64 == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if cu == 0 {
		goto c1
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if fJ < 1 {
		aP = bj
		goto g
	}
	cv = cu + 16
	fK = fJ
c2:
	j2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if j2 == I {
		goto T
	}
	fL = fK + -1
	if fL == 0 {
		aP = bj
		goto g
	}
	cv = cv + 4
	fK = fL
	goto c2
n:
	j4 = m.Env.PyErr_GivenExceptionMatches(m, Z, I)
	a = m.M
	cx = j4
	goto aY
c1:
	cw = Z
c3:
	if cw == 0 {
		goto c4
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if fM != I {
		cw = fM
		goto c3
	}
	goto T
c4:
	j3 = m.G18
	cx = base.B2i32(I == j3)
	goto aY
cV:
	j8 = m.Env.PyObject_GetAttr(m, e, fP)
	a = m.M
	J = j8
	goto cW
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bp == 0 {
		goto V
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gn {
		goto V
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gp
	if gp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gs
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq == gs {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
W:
	gv = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	br = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bc
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gw
	if br == gw {
		goto X
	}
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		goto X
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	if s == 0 {
		goto Y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		goto Y
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	if t == 0 {
		C = h
		D = g
		E = p
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gB {
		C = h
		D = g
		E = p
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gC
	if gC != 0 {
		C = h
		D = g
		E = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = h
	D = g
	E = p
	goto e
cX:
	fR = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[29])))
	cz = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[33])))
	ka = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, j9, cz, ka)
	a = m.M
	if aK == 0 {
		goto c5
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fS {
		A = aK
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS + 1
	A = aK
a3:
	ke = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[44])))
	kf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fW == 0 {
		goto c6
	}
	kg = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, A, fV)
	a = m.M
	aa = kg
c7:
	if aa == 0 {
		hn = A
		goto ax
	}
	fX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a4:
	fZ = 0
	f0 = Fn4491(m, J, aa)
	a = m.M
	if f0 < fZ {
		ao = J
		ap = cy
		aq = aa
		ar = fZ
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f1 {
		goto a5
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f2
	if f2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto a6
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	if f0 == 0 {
		goto c8
	}
	if eK == 0 {
		goto c9
	}
	ki = m.G9
	f7 = base.B2i32(i == ki)
da:
	if f7 == 0 {
		goto a0
	}
c8:
	kj = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[43])))
	kk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if f9 == 0 {
		goto db
	}
	kl = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, e, f8)
	a = m.M
	B = kl
dc:
	bk = 0
	bl = 522
	if B == bk {
		bn = bl
		bo = bk
		goto U
	}
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[33])))
	K = Fn4350(m, ko)
	a = m.M
	if K != 0 {
		goto dd
	}
	ao = 0
	ap = bl
	aq = B
	ar = bk
	goto c
c5:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto de
	}
	kb = m.G16
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, fT, kc)
	a = m.M
	if kd == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fU = Fn4370(m, cz)
	a = m.M
	if fU == 0 {
		goto ay
	}
	A = fU
	goto a3
c6:
	kh = m.Env.PyObject_GetAttr(m, A, fV)
	a = m.M
	aa = kh
	goto c7
c9:
	f5 = 0
	f6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f5 <= f6 {
		f7 = f6
		goto da
	}
	bn = 518
	bo = f5
	goto U
db:
	km = m.Env.PyObject_GetAttr(m, e, f8)
	a = m.M
	B = km
	goto dc
dd:
	kp = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[45])))
	kq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if gb == 0 {
		goto df
	}
	kr = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, K, ga)
	a = m.M
	ab = kr
dg:
	if ab == 0 {
		ao = K
		ap = bl
		aq = B
		ar = bk
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gc {
		goto a7
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gd
	if gd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a7:
	ge = 0
	gf = Fn4491(m, B, ab)
	a = m.M
	if ge <= gf {
		goto dh
	}
	ao = ge
	ap = bl
	aq = B
	ar = ab
	goto c
df:
	ks = m.Env.PyObject_GetAttr(m, K, ga)
	a = m.M
	ab = ks
	goto dg
dh:
	gg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gg {
		goto a8
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gh
	if gh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a8:
	gi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gi {
		goto a9
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gj
	if gj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a9:
	if gf != 0 {
		goto a0
	}
	kt = m.Env.PyThreadState_Get(m)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4391(m, kt, ku, e, kv)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bm
	bn = 527
	bo = bm
	goto U
b5:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto ba
	}
	ky = m.G16
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, gG, kz)
	a = m.M
	if kA != 0 {
		goto di
	}
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gH
	hm = gH
	goto az
ba:
	cB = Fn4370(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	if cB == 0 {
		goto I
	}
	L = cB
	goto b7
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
b8:
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gI {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gI + 1
dj:
	gJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gJ + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		goto bb
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gL
	if gL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	aM = bt
	aj = bs
	gM = b + 80
	gN = 3
	goto b9
cb:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dl
	}
	kG = m.G16
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, g1, kH)
	a = m.M
	if kI == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	g2 = Fn4370(m, cE)
	a = m.M
	if g2 == 0 {
		goto aA
	}
	F = g2
	goto aE
cc:
	bu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = g3 + 1
dm:
	g4 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < g4 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = g4 + 1
dn:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g5 {
		goto bc
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g6
	if g6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	g7 = bu
	g8 = b + 80
	ak = cF
	g9 = 3
	goto cd
cg:
	hi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hi {
		goto bd
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hj
	if hj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		al = C
		am = D
		an = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hk + 1
	al = C
	am = D
	an = E
	goto d
}
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, lq, b, lr, eC, eD, fR, eE, ls, lt, aq, do, lu, lv, lw, dp int32
	var fS, n, lx, fT, ly, fU, lz, dq, lA, lB, lC, fV, fW, lD, h, o int32
	var aa, lE, fX, lF, lG, j, ai, fY, lH, fZ, lI, f0, lJ, lK, u, lL int32
	var ar, lM, f1, lN, lO, lP, D, f2, f3, lQ, lR, f4, lS, f5, f6, f7 int32
	var f8, as, lT, f9, lU, lV, eF, eG, ga, gb, lW, dr, ds, dt, eH, eI int32
	var lX, p, gc, gd, ge, gf, gg, lY, gh, e, du, dv, c, d, lZ, l4 int32
	var eJ, gi, l5, eK, eL, gj, l6, gk, l7, eM, l8, eN, gl, l9, eO, ma int32
	var mb, eP, gm, gn, eQ, gp, eR, gq, gr, mc, md, me, dw, gs, gt, gu int32
	var gv, gw, gx, mf, eS, mg, bw, gy, gz, mh, mi, mj, gA, E, gB, mk int32
	var eT, ml, bx, gC, gD, mm, mn, mo, gE, at, mp, mq, eU, eV, gF, gG int32
	var gH, gI, gJ, au, gK, aF, mr, av, gL, eW, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, eX, gU, gV, gW, aw, q, ms, mt, gX, mu, gY, mv, mw, aG int32
	var eY, gZ, g0, mx, g1, my, eZ, mz, by, g2, g3, mA, mB, mC, g4, B int32
	var g5, mD, e0, mE, bz, g6, g7, mF, mG, mH, g8, F, mI, g9, mJ, ha int32
	var mK, mL, ab, bA, mM, mN, dx, bB, hb, hc, hd, he, mO, hf, e1, mP int32
	var hg, bC, hh, ax, hi, bD, hj, G, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, mQ, mR, hu, dy, hv, mS, hw, mT, mU, mV, e2, dz, hx, hy int32
	var hz, hA, mW, hB, mX, hC, mY, mZ, ay, g, hD, hE, hF, hG, hH, m0 int32
	var e3, m1, bE, hI, hJ, m2, m3, m4, hK, H, hL, m5, e4, m6, bF, hM int32
	var hN, m7, m8, m9, hO, az, na, nb, e5, e6, hP, hQ, hR, hS, hT, hU int32
	var aA, aH, nc, aB, hV, I, hW, hX, hY, hZ, h0, h1, h2, h3, e7, h4 int32
	var h5, h6, aI, nd, ne, h7, dA, h8, nf, h9, ng, nh, ni, e8, dB, ia int32
	var ib, ic, id, nj, ie, nk, ig, nl, nm, aJ, e9, nn, no, C, ih, ii int32
	var np, nq, ij, ik, il, im, in, dC, nr, io, ip, ns, fa, dD, dE, dF int32
	var iq, k, dG, bG, fb, i, v, w, x, ac, nt, nu, ir, nv, fc, is int32
	var fd, it, fe, iu, ff, iv, iw, nw, nx, ny, ix, iy, iz, l, dH, iA int32
	var nz, nA, iB, iC, dI, iD, nB, fg, dJ, iE, nC, iF, fh, iG, iH, bH int32
	var nD, nE, nF, nG, iI, iJ, iK, nH, nI, nJ, dK, iL, dL, iM, fi, iN int32
	var iO, iP, iQ, fj, bI, bJ, bK, iR, iS, A, iT, iU, nK, nL, dM, aK int32
	var iV, nM, aL, nN, bL, iW, nO, nP, iX, iY, iZ, i0, i1, i2, s, z int32
	var y, i3, i4, i5, i6, i7, i8, aj, i9, nQ, nR, ja, jb, aC, aD, jc int32
	var jd, je, jf, nS, nT, nU, nV, nW, fk, nX, nY, jg, fl, nZ, jh, ji int32
	var jj, ad, n0, jk, jl, jm, n1, n2, jn, n3, n4, n5, n6, jo, dN, jp int32
	var jq, jr, js, jt, ju, aM, n7, n8, n9, aN, dO, dP, dQ, jv, jw, jx int32
	var jy, jz, fm, fn, fo, jA, jB, oa, ob, oc, od, oe, jC, dR, jD, jE int32
	var fp, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, fq, dS int32
	var dT, fr, jS, jT, jU, jV, jW, aO, bM, t, of, og, bN, bO, jX, bP int32
	var jY, jZ, j0, bQ, dU, oh, oi, oj, ok, ol, j1, j2, j3, om, on, oo int32
	var ae, j4, j5, j6, op, fs, aE, bR, j7, oq, j8, j9, or, os, ot, ou int32
	var ov, ft, fu, fv, ka, kb, r, f, kc, kd, ke, kf, fw, kg, kh, ow int32
	var ki, kj, ox, oy, oz, oA, kk, af, oB, oC, oD, oE, oF, fx, kl, km int32
	var kn, fy, oG, fz, ko, kp, oH, oI, ag, oJ, oK, oL, oM, oN, fA, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, oO, kz, fB, fC, ak, al, am, an int32
	var ao, ap, ah, dV, dW, dX, aP, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, J, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var kS, kT, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, kU, kV, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, kW, kX, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, kY, kZ, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, k0, k1, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, k2, db, dc, bv, dd, de, df, dg, dh, di, dj, dk, dl, k3, k4 int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, eB, ln, lo, lp, dm, dn int32
	var oP int64
	var oQ float64
	_, _, _, _, _, _, _, _, _ = lw, lC, lP, nG, nJ, oe, om, oo, ot
	fQ = 0
	lq = m.G0
	b = lq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fQ
	lr = m.G1
	oP = *(*int64)(unsafe.Add(a, uint32(lr)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oP
	if l3 == fQ {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eC < 0 {
		goto e
	}
	if eC == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dq + 45261
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq + 104833
	lA = m.G12
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, dq+104287, b+112)
	a = m.M
e:
	lp = m.G1
	Fn5366(m, lp+45228, 63, lp+1486)
	a = m.M
	dm = b
	dn = 0
g:
	m.G0 = dm + 208
	return dn
Z:
	o = 0
	if h != 0 {
		goto bt
	}
	aa = 0
	bi = aa
	bj = aa
	bk = b
	bl = aa
	bm = aa
	bn = h
	bo = o
	bp = 64
	bq = aa
	br = aa
	bs = aa
	bt = aa
	bu = aa
f:
	k2 = m.G1
	Fn5366(m, k2+45228, bp, k2+1486)
	a = m.M
	db = bi
	dc = bj
	bv = bk
	dd = bl
	de = bm
	df = bn
	dg = bo
	dh = bq
	di = br
	dj = bs
	dk = bt
	dl = bu
bu:
	if df == 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < k3 {
		goto s
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = k4
	if k4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
s:
	if dl == 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
t:
	if dk == 0 {
		goto u
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k7 {
		goto u
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k8
	if k8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
u:
	if db == 0 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k9 {
		goto v
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = la
	if la != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
v:
	if dd == 0 {
		goto w
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lb {
		goto w
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lc
	if lc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
w:
	if dc == 0 {
		goto x
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ld {
		goto x
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = le
	if le != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	if de == 0 {
		goto y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lf {
		goto y
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lg
	if lg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
y:
	if dj == 0 {
		goto z
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lh {
		goto z
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = li
	if li != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
z:
	if di == 0 {
		goto A
	}
	lj = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lj {
		goto A
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lk
	if lk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
A:
	if dh == 0 {
		goto B
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ll {
		goto B
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lm
	if lm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
B:
	eB = *(*int32)(unsafe.Add(a, uint32(bv)+172))
	if eB == 0 {
		dm = bv
		dn = dg
		goto g
	}
	ln = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ln {
		dm = bv
		dn = dg
		goto g
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lo
	if lo != 0 {
		dm = bv
		dn = dg
		goto g
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
	dm = bv
	dn = dg
	goto g
bv:
	lD = m.Env.PyObject_GetAttr(m, n, fT)
	a = m.M
	h = lD
	goto Z
bw:
	if aq == 0 {
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		goto e
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW
	if fW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
C:
	lx = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[47])))
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fU == 0 {
		goto bv
	}
	lz = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, n, fT)
	a = m.M
	h = lz
	goto Z
X:
	if l2 != 1 {
		goto bs
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	fS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fS + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	n = dp
	goto C
Y:
	eE = 0
	ls = m.G1
	lt = Fn5454(m, l3, l1+l2<<2, b+176, eE, b+172, l2, eC, ls+45261, eE)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if lt < eE {
		goto bw
	}
	if l2 != 0 {
		n = aq
		goto C
	}
	if aq != 0 {
		n = aq
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do + 45261
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = do + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = do + 104833
	lu = m.G12
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, do+104287, b+144)
	a = m.M
	goto e
br:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	fR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < fR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = fR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eD
	goto Y
bt:
	lE = m.G5
	fX = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < fX {
		goto bz
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = fX + 1
bz:
	lG = m.G5
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		ai = 0
		bi = ai
		bj = ai
		bk = b
		bl = ai
		bm = ai
		bn = h
		bo = o
		bp = 66
		bq = ai
		br = ai
		bs = ai
		bt = ai
		bu = lG
		goto f
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fY
	lH = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[48])))
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if f0 == fY {
		goto bA
	}
	lJ = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, n, fZ)
	a = m.M
	u = lJ
bB:
	lL = m.G5
	if u != 0 {
		goto bC
	}
	ar = 0
	bi = ar
	bj = ar
	bk = b
	bl = ar
	bm = ar
	bn = h
	bo = o
	bp = 68
	bq = ar
	br = ar
	bs = ar
	bt = j
	bu = lL
	goto f
bA:
	lK = m.Env.PyObject_GetAttr(m, n, fZ)
	a = m.M
	u = lK
	goto bB
bC:
	lM = m.G5
	if u != lM {
		goto bD
	}
	f1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f1 + 16426
	lN = m.G4
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, f1+104538, b)
	a = m.M
	D = 0
	f2 = m.G5
	aQ = D
	aR = D
	aS = D
	aT = f2
	aU = 68
	aV = D
	aW = D
	aX = D
	aY = f2
	aZ = D
	a0 = D
	a1 = D
	a2 = D
	a3 = D
D:
	kS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kS {
		b6 = aQ
		b7 = aR
		b8 = aS
		b9 = aU
		ca = aV
		cb = aW
		cc = aX
		cd = aY
		ce = aZ
		cf = a0
		cg = a1
		ch = a2
		ci = a3
		goto E
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kT
	if kT != 0 {
		b6 = aQ
		b7 = aR
		b8 = aS
		b9 = aU
		ca = aV
		cb = aW
		cc = aX
		cd = aY
		ce = aZ
		cf = a0
		cg = a1
		ch = a2
		ci = a3
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	b6 = aQ
	b7 = aR
	b8 = aS
	b9 = aU
	ca = aV
	cb = aW
	cc = aX
	cd = aY
	ce = aZ
	cf = a0
	cg = a1
	ch = a2
	ci = a3
E:
	if ce == 0 {
		cw = b6
		cx = b7
		cy = b8
		cz = b9
		cA = ca
		cB = cb
		cC = cc
		cD = cd
		cE = cf
		cF = cg
		cG = ch
		cH = ci
		goto F
	}
	cj = b6
	ck = b7
	cl = b8
	cm = b9
	cn = ca
	co = cb
	cp = cc
	cq = cd
	cr = ce
	cs = cf
	ct = cg
	cu = ch
	cv = ci
aa:
	kU = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kU {
		cw = cj
		cx = ck
		cy = cl
		cz = cm
		cA = cn
		cB = co
		cC = cp
		cD = cq
		cE = cs
		cF = ct
		cG = cu
		cH = cv
		goto F
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kV
	if kV != 0 {
		cw = cj
		cx = ck
		cy = cl
		cz = cm
		cA = cn
		cB = co
		cC = cp
		cD = cq
		cE = cs
		cF = ct
		cG = cu
		cH = cv
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	cw = cj
	cx = ck
	cy = cl
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cs
	cF = ct
	cG = cu
	cH = cv
F:
	if cF == 0 {
		cI = cw
		cJ = cx
		cK = b
		cL = cy
		cM = h
		cN = o
		cO = cz
		cP = cA
		cQ = cB
		cR = cC
		cS = j
		cT = cD
		cU = cE
		cV = cG
		cW = cH
		goto G
	}
	d8 = cw
	d9 = cx
	ea = b
	eb = cy
	ec = h
	ed = o
	ee = cz
	ef = cA
	eg = cB
	eh = cC
	ei = j
	ej = cD
	ek = cE
	el = cF
	em = cG
	en = cH
bE:
	kW = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < kW {
		cI = d8
		cJ = d9
		cK = ea
		cL = eb
		cM = ec
		cN = ed
		cO = ee
		cP = ef
		cQ = eg
		cR = eh
		cS = ei
		cT = ej
		cU = ek
		cV = em
		cW = en
		goto G
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = kX
	if kX != 0 {
		cI = d8
		cJ = d9
		cK = ea
		cL = eb
		cM = ec
		cN = ed
		cO = ee
		cP = ef
		cQ = eg
		cR = eh
		cS = ei
		cT = ej
		cU = ek
		cV = em
		cW = en
		goto G
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	cI = d8
	cJ = d9
	cK = ea
	cL = eb
	cM = ec
	cN = ed
	cO = ee
	cP = ef
	cQ = eg
	cR = eh
	cS = ei
	cT = ej
	cU = ek
	cV = em
	cW = en
G:
	if cI == 0 {
		a4 = cJ
		a5 = cK
		a6 = cL
		a7 = cM
		a8 = cN
		a9 = cO
		ba = cP
		bb = cQ
		bc = cR
		bd = cS
		be = cT
		bf = cU
		bg = cV
		bh = cW
		goto h
	}
	K = cI
	L = cJ
	N = cK
	O = cL
	P = cM
	Q = cN
	R = cO
	S = cP
	T = cQ
	U = cR
	V = cS
	W = cT
	X = cU
	Y = cV
	Z = cW
c:
	kY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kY {
		a4 = L
		a5 = N
		a6 = O
		a7 = P
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = Y
		bh = Z
		goto h
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kZ
	if kZ != 0 {
		a4 = L
		a5 = N
		a6 = O
		a7 = P
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = X
		bg = Y
		bh = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	a4 = L
	a5 = N
	a6 = O
	a7 = P
	a8 = Q
	a9 = R
	ba = S
	bb = T
	bc = U
	bd = V
	be = W
	bf = X
	bg = Y
	bh = Z
h:
	if bf == 0 {
		eo = a4
		ep = a5
		eq = a6
		er = a7
		es = a8
		et = a9
		eu = ba
		ev = bb
		ew = bc
		ex = bd
		ey = be
		ez = bg
		eA = bh
		goto H
	}
	cX = a4
	cY = a5
	cZ = a6
	c0 = a7
	c1 = a8
	c2 = a9
	c3 = ba
	c4 = bb
	c5 = bc
	c6 = bd
	c7 = be
	c8 = bf
	c9 = bg
	da = bh
ab:
	k0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k0 {
		eo = cX
		ep = cY
		eq = cZ
		er = c0
		es = c1
		et = c2
		eu = c3
		ev = c4
		ew = c5
		ex = c6
		ey = c7
		ez = c9
		eA = da
		goto H
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k1
	if k1 != 0 {
		eo = cX
		ep = cY
		eq = cZ
		er = c0
		es = c1
		et = c2
		eu = c3
		ev = c4
		ew = c5
		ex = c6
		ey = c7
		ez = c9
		eA = da
		goto H
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	eo = cX
	ep = cY
	eq = cZ
	er = c0
	es = c1
	et = c2
	eu = c3
	ev = c4
	ew = c5
	ex = c6
	ey = c7
	ez = c9
	eA = da
H:
	fD = eo
	fE = ep
	fF = eq
	fG = ez
	fH = er
	fI = es
	fJ = et
	fK = eu
	fL = ev
	fM = ew
	fN = ex
	fO = ey
	fP = eA
ac:
	bi = fD
	bj = fP
	bk = fE
	bl = fF
	bm = fG
	bn = fH
	bo = fI
	bp = fJ
	bq = fK
	br = fL
	bs = fM
	bt = fN
	bu = fO
	goto f
bD:
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lQ = m.G11
	lR = m.G1
	if f3 == lQ {
		goto bF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[49])))
	lS = m.G33
	if f3 != lS {
		goto bG
	}
bF:
	f5 = m.Env.PyDict_Size(m, u)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f6 <= 1073741823 {
		goto bH
	}
	dt = u
	eH = f5
	eI = 1
ad:
	lX = m.G5
	if dt != 0 {
		p = dt
		gc = eH
		gd = eI
		goto ae
	}
	kP = 0
	kQ = 68
	kR = lX
bI:
	J = 0
	bS = J
	bT = kP
	bU = J
	bV = u
	bW = kQ
	bX = J
	bY = J
	bZ = J
	b0 = kR
	b1 = J
	b2 = J
	b3 = J
	b4 = J
	b5 = J
I:
	if bV == 0 {
		b6 = bS
		b7 = bT
		b8 = bU
		b9 = bW
		ca = bX
		cb = bY
		cc = bZ
		cd = b0
		ce = b1
		cf = b2
		cg = b3
		ch = b4
		ci = b5
		goto E
	}
	aQ = bS
	aR = bT
	aS = bU
	aT = bV
	aU = bW
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = b1
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	goto D
ae:
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto af
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	gg = b + 176 | 4
	lY = m.G5
	gh = 0
	e = lY
	du = gh
	dv = gh
J:
	c = du
	d = dv
bJ:
	if gd == 0 {
		goto bK
	}
	lZ = m.Env.PyDict_Size(m, p)
	a = m.M
	if gc != lZ {
		goto bL
	}
	l4 = m.Env.PyDict_Next(m, p, b+200, b+176, b+204)
	a = m.M
	if l4 == 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gi = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < gi {
		eK = eJ
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = gi + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eK = l5
bM:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gj = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < gj {
		r = eL
		f = eK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = gj + 1
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	r = l6
	f = eK
d:
	if c == 0 {
		goto K
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kc {
		goto K
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kd
	if kd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ke {
		goto L
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kf
	if kf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		kh = fw
		goto bN
	}
	kg = fw + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = kg
	kh = kg
bN:
	ow = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[50])))
	if f == ki {
		fz = kh
		goto bO
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ox = m.G28
	if kj != ox {
		goto bP
	}
	oy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if oy&-6 != 8 {
		goto ag
	}
	oz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fy = base.B2i32(oz == 500)
ah:
	if fy == 0 {
		goto ag
	}
	oG = *(*int32)(unsafe.Add(a, uint32(f)))
	fz = oG
bO:
	if 1073741823 < fz {
		goto M
	}
	ko = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ko
	if ko != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	kv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = kv + 1
bQ:
	kw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kw {
		e = r
		du = f
		dv = r
		goto J
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kx
	if kx != 0 {
		e = r
		du = f
		dv = r
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = r
	du = f
	dv = r
	goto J
ai:
	p = as
	gc = 0
	gd = 0
	goto ae
bG:
	if f4 == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	f8 = 0
	as = m.Env.PyObject_VectorcallMethod(m, f4, b+176, int32(-2147483647), f8)
	a = m.M
	lT = m.G5
	if as != 0 {
		goto bS
	}
	kP = f8
	kQ = 68
	kR = lT
	goto bI
bH:
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = f6 + f7
	dt = u
	eH = f5
	eI = f7
	goto ad
i:
	dt = dr
	eH = ds
	eI = 0
	goto ad
bR:
	lW = m.Env.PyObject_GetIter(m, u)
	a = m.M
	dr = lW
	ds = 0
	goto i
bS:
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lU = m.G31
	if f9 == lU {
		goto ai
	}
	lV = m.G32
	if f9 == lV {
		goto ai
	}
	eF = m.Env.PyObject_GetIter(m, as)
	a = m.M
	eG = 0
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ga {
		dr = eF
		ds = eG
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gb
	if gb != 0 {
		dr = eF
		ds = eG
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	dr = eF
	ds = eG
	goto i
aj:
	bS = kC
	bT = kD
	bU = kF
	bV = kE
	bW = kG
	bX = kH
	bY = kI
	bZ = kJ
	b0 = e
	b1 = kK
	b2 = kL
	b3 = kM
	b4 = kN
	b5 = kO
	goto I
j:
	kA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kA {
		goto ak
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kB
	if kB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ak:
	kC = d7
	kD = dV
	kE = dW
	kF = dX
	kG = dZ
	kH = d0
	kI = d1
	kJ = d2
	kK = d6
	kL = d3
	kM = dY
	kN = d4
	kO = d5
	goto aj
b:
	ah = 0
	dV = al
	dW = ah
	dX = am
	aP = an
	dY = ah
	dZ = ao
	d0 = ah
	d1 = ah
	d2 = ah
	d3 = ah
	d4 = ah
	d5 = ap
	d6 = ah
	d7 = ah
	goto j
N:
	ak = 0
	dV = f
	dW = f
	dX = r
	aP = p
	dY = ak
	dZ = fB
	d0 = ak
	d1 = ak
	d2 = ak
	d3 = ak
	d4 = ak
	d5 = fC
	d6 = ak
	d7 = ak
	goto j
al:
	fB = kz
	fC = 0
	goto N
bT:
	al = f
	am = r
	an = p
	ao = 72
	ap = ky
	goto b
k:
	of = *(*int32)(unsafe.Add(a, uint32(t)+4))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(of)+87)))
	if og&4 == 0 {
		goto bU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bN != 2 {
		goto bV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jX {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = jX + 1
bW:
	bP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jY + 1
bX:
	jZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jZ {
		r = bP
		f = bO
		goto d
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j0
	if j0 != 0 {
		r = bP
		f = bO
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = bP
	f = bO
	goto d
am:
	al = c
	am = d
	an = p
	ao = 68
	ap = 0
	goto b
an:
	bM = 0
	bi = c
	bj = bM
	bk = b
	bl = d
	bm = bM
	bn = h
	bo = o
	bp = 74
	bq = bM
	br = bM
	bs = bM
	bt = j
	bu = e
	goto f
ao:
	aO = 0
	cj = aO
	ck = c
	cl = d
	cm = jT
	cn = aO
	co = aO
	cp = aO
	cq = e
	cr = jU
	cs = aO
	ct = aO
	cu = jV
	cv = jW
	goto aa
ap:
	jS = 0
	jT = 74
	jU = E
	jV = jS
	jW = jS
	goto ao
l:
	fr = 0
	bi = c
	bj = q
	bk = b
	bl = d
	bm = fr
	bn = h
	bo = o
	bp = dS
	bq = dT
	br = fr
	bs = fr
	bt = j
	bu = e
	goto f
aq:
	dS = 76
	dT = eY
	goto l
ar:
	fq = 0
	K = jN
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = jO
	S = fq
	T = fq
	U = jP
	V = j
	W = e
	X = fq
	Y = jQ
	Z = jR
	goto c
as:
	jN = jJ
	jO = jK
	jP = 0
	jQ = jL
	jR = jM
	goto ar
at:
	jJ = B
	jK = 76
	jL = 0
	jM = q
	goto as
au:
	jT = jG
	jU = jH
	jV = jI
	jW = q
	goto ao
av:
	jG = 76
	jH = G
	jI = jF
	goto au
aw:
	fp = 0
	fD = c
	fE = b
	fF = d
	fG = fp
	fH = h
	fI = o
	fJ = jD
	fK = jE
	fL = fp
	fM = fp
	fN = j
	fO = e
	fP = g
	goto ac
ax:
	jD = 78
	jE = 0
	goto aw
ay:
	dR = 0
	cX = c
	cY = b
	cZ = d
	c0 = h
	c1 = o
	c2 = 78
	c3 = dR
	c4 = dR
	c5 = dR
	c6 = j
	c7 = e
	c8 = H
	c9 = dR
	da = g
	goto ab
az:
	jJ = I
	jK = 78
	jL = jC
	jM = g
	goto as
O:
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto aA
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jB
	if jB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	oa = Fn5462(m)
	a = m.M
	if oa != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn
	ob = m.G1
	oc = m.G22
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_Format(m, od, ob+45284, b+96)
	a = m.M
bY:
	kC = 0
	kD = c
	kE = fm
	kF = d
	kG = 81
	kH = v
	kI = w
	kJ = x
	kK = 0
	kL = k
	kM = aK
	kN = i
	kO = g
	goto aj
aB:
	aQ = jv
	aR = c
	aS = d
	aT = aD
	aU = jw
	aV = jx
	aW = s
	aX = z
	aY = e
	aZ = jy
	a0 = k
	a1 = jz
	a2 = i
	a3 = g
	goto D
m:
	jv = dO
	jw = dP
	jx = y
	jy = dQ
	jz = 0
	goto aB
aC:
	dO = jl
	dP = jm
	dQ = ad
	goto m
bZ:
	aN = 0
	dV = c
	dW = ab
	dX = d
	aP = bB
	dY = F
	dZ = 76
	d0 = aN
	d1 = aN
	d2 = aN
	d3 = aN
	d4 = aN
	d5 = q
	d6 = aN
	d7 = dx
	goto j
bL:
	n7 = m.G1
	n8 = m.G6
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	m.Env.PyErr_SetString(m, n9, n7+39568)
	a = m.M
	goto am
a:
	gv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gv {
		goto aD
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gw
	if gw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aD:
	gx = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[51])))
	eS = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[52])))
	mg = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, mf, eS, mg)
	a = m.M
	if bw == 0 {
		goto b0
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gy {
		E = bw
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gy + 1
	E = bw
aE:
	gB = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[51])))
	eT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[53])))
	ml = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mk, eT, ml)
	a = m.M
	if bx == 0 {
		goto b1
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gC {
		at = bx
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gC + 1
	at = bx
aF:
	mp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mq = m.G21
	if mp == mq {
		goto b2
	}
	gJ = -2147483647
	au = 0
	gK = gg
	aF = E
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	mr = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[54])))
	if av == 0 {
		gU = au
		gV = aF
		gW = at
		goto b4
	}
	gL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gL + 1
b5:
	eW = m.Env.PyObject_Vectorcall(m, aF, gK, gJ, av)
	a = m.M
	if au == 0 {
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gM {
		goto P
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gN
	if gN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	gO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gO {
		goto aG
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gP
	if gP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	gQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gQ {
		goto aH
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gR
	if gR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	gS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gS {
		goto aI
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gT
	if gT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	if eW != 0 {
		goto b6
	}
	eX = 0
	gU = eX
	gV = eX
	gW = eX
b4:
	aw = 0
	bS = aw
	bT = c
	bU = d
	bV = gU
	bW = 74
	bX = aw
	bY = aw
	bZ = aw
	b0 = e
	b1 = gV
	b2 = aw
	b3 = gW
	b4 = aw
	b5 = aw
	goto I
bK:
	gk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l7 = m.G31
	if gk != l7 {
		goto b7
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	l8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if l8 <= eM {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eM + 1
	eN = *(*int32)(unsafe.Add(a, uint32(p+16+eM<<2)))
	gl = *(*int32)(unsafe.Add(a, uint32(eN)))
	if gl < 1073741824 {
		gn = gl
		eQ = eN
		goto aJ
	}
	t = eN
	goto k
b8:
	gp = m.Env.PyIter_Next(m, p)
	a = m.M
	if gp != 0 {
		t = gp
		goto k
	}
	eR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(eR)+88))
	if gq == 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	if gr == 0 {
		goto a
	}
	mc = m.G23
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = Fn5398(m, gr, md)
	a = m.M
	if me == 0 {
		goto am
	}
	dw = *(*int32)(unsafe.Add(a, uint32(eR)+88))
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(eR)+88)) = gs
	if dw == gs {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gt {
		goto a
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = gu
	if gu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(eQ))) = gn + 1
	t = eQ
	goto k
b7:
	l9 = m.G32
	if gk != l9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ma = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ma <= eO {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO + 1
	mb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(mb+eO<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741824 <= gm {
		t = eP
		goto k
	}
	gn = gm
	eQ = eP
	goto aJ
b0:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto b9
	}
	mh = m.G16
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_GivenExceptionMatches(m, gz, mi)
	a = m.M
	if mj == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	gA = Fn5368(m, eS)
	a = m.M
	if gA == 0 {
		goto an
	}
	E = gA
	goto aE
b1:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto ca
	}
	mm = m.G16
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_GivenExceptionMatches(m, gD, mn)
	a = m.M
	if mo == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	gE = Fn5368(m, eT)
	a = m.M
	if gE == 0 {
		goto ap
	}
	at = gE
	goto aF
b2:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < gF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = gF + 1
cb:
	gG = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < gG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = gG + 1
cc:
	gH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gH {
		goto aK
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gI
	if gI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aK:
	gJ = 2
	au = eV
	gK = b + 176
	aF = eU
	goto b3
b6:
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		al = c
		am = d
		an = eW
		ao = 74
		ap = 0
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(ms))) = eW
	mt = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[55])))
	mu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gY == 0 {
		goto cd
	}
	mv = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, n, gX)
	a = m.M
	aG = mv
ce:
	eY = 0
	if aG != 0 {
		goto cf
	}
	dS = 75
	dT = eY
	goto l
cd:
	mw = m.Env.PyObject_GetAttr(m, n, gX)
	a = m.M
	aG = mw
	goto ce
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gZ {
		goto aL
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g0
	if g0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	mx = m.G5
	if aG == mx {
		goto n
	}
	g1 = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[51])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[52])))
	mz = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, my, eZ, mz)
	a = m.M
	if by == 0 {
		goto cg
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g2 {
		B = by
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g2 + 1
	B = by
aM:
	g5 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[51])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[56])))
	mE = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mD, e0, mE)
	a = m.M
	if bz == 0 {
		goto ch
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g6 {
		F = bz
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g6 + 1
	F = bz
aN:
	mI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[55])))
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(mJ)+72))
	if ha == 0 {
		goto ci
	}
	mK = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, n, g9)
	a = m.M
	ab = mK
cj:
	if ab != 0 {
		goto ck
	}
	bA = 0
	d8 = B
	d9 = c
	ea = b
	eb = d
	ec = h
	ed = o
	ee = 76
	ef = bA
	eg = bA
	eh = bA
	ei = j
	ej = e
	ek = bA
	el = F
	em = bA
	en = q
	goto bE
cl:
	aM = 0
	aQ = B
	aR = c
	aS = d
	aT = ab
	aU = 76
	aV = aM
	aW = aM
	aX = aM
	aY = e
	aZ = aM
	a0 = aM
	a1 = F
	a2 = aM
	a3 = q
	goto D
n:
	mW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[57])))
	mX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hC == 0 {
		goto cm
	}
	mY = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, n, hB)
	a = m.M
	ay = mY
cn:
	if ay != 0 {
		goto co
	}
	dS = 77
	dT = eY
	goto l
cg:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cp
	}
	mA = m.G16
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, g3, mB)
	a = m.M
	if mC == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	g4 = Fn5368(m, eZ)
	a = m.M
	if g4 == 0 {
		goto aq
	}
	B = g4
	goto aM
ch:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto cq
	}
	mF = m.G16
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, g7, mG)
	a = m.M
	if mH == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	g8 = Fn5368(m, e0)
	a = m.M
	if g8 == 0 {
		goto at
	}
	F = g8
	goto aN
ci:
	mL = m.Env.PyObject_GetAttr(m, n, g9)
	a = m.M
	ab = mL
	goto cj
ck:
	mM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mN = m.G21
	if mM != mN {
		goto cr
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hb + 1
cs:
	hc = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hc {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hc + 1
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hd {
		goto aO
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = he
	if he != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	mO = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[58])))
	if hf == 0 {
		goto bZ
	}
	bC = bB
	hh = b + 176
	ax = hf
	hi = 2
	bD = dx
cu:
	hj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hj + 1
cv:
	G = m.Env.PyObject_Vectorcall(m, bD, hh, hi, ax)
	a = m.M
	if bC == 0 {
		goto Q
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hk {
		goto Q
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hl
	if hl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	hm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hm {
		goto aP
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hn
	if hn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	ho = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ho {
		goto aQ
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hp
	if hp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aQ:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hq {
		goto aR
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hr
	if hr != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aR:
	hs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hs {
		goto aS
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ht
	if ht != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aS:
	if G != 0 {
		goto cw
	}
	dS = 76
	dT = 0
	goto l
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	mP = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[58])))
	if hg == e1 {
		goto cl
	}
	bC = e1
	hh = b + 180
	ax = hg
	hi = -2147483647
	bD = B
	goto cu
cw:
	mQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mR = m.G32
	if mQ != mR {
		goto cx
	}
	hu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hu <= dy {
		goto aT
	}
	if dy <= hu>>1 {
		goto aT
	}
	hv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hv {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hv + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dy + 1
	mS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(mS+dy<<2))) = G
o:
	hz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hz {
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hA
	if hA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto n
cx:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	e2 = 0
	dz = m.Env.PyObject_VectorcallMethod(m, mV, b+176, int32(-2147483646), e2)
	a = m.M
	if dz == e2 {
		jF = e2
		goto av
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto o
aT:
	hw = 0
	mT = m.Env.PyList_Append(m, q, G)
	a = m.M
	if hw <= mT {
		goto o
	}
	jF = hw
	goto av
cm:
	mZ = m.Env.PyObject_GetAttr(m, n, hB)
	a = m.M
	ay = mZ
	goto cn
co:
	g = m.Env.PyNumber_InPlaceAdd(m, q, ay)
	a = m.M
	if g == 0 {
		jG = 77
		jH = ay
		jI = 0
		goto au
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hD {
		goto aU
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hE
	if hE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	hF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hF {
		goto aV
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hG
	if hG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	hH = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[51])))
	e3 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[52])))
	m1 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, m0, e3, m1)
	a = m.M
	if bE == 0 {
		goto cz
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hI {
		H = bE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hI + 1
	H = bE
aW:
	hL = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[51])))
	e4 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[60])))
	m6 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, m5, e4, m6)
	a = m.M
	if bF == 0 {
		goto cA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hM {
		az = bF
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hM + 1
	az = bF
aX:
	na = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nb = m.G21
	if na == nb {
		goto cB
	}
	hT = -2147483647
	hU = gg
	aA = 0
	aH = H
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aA
	nc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[61])))
	if aB == 0 {
		h4 = az
		h5 = aA
		h6 = aH
		goto cD
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hV {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV + 1
cE:
	I = m.Env.PyObject_Vectorcall(m, aH, hU, hT, aB)
	a = m.M
	if aA == 0 {
		goto R
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hW {
		goto R
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hX
	if hX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto aY
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aY:
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h0 {
		goto aZ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h1
	if h1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h2 {
		goto a0
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h3
	if h3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	if I != 0 {
		goto cF
	}
	e7 = 0
	h4 = e7
	h5 = e7
	h6 = e7
cD:
	aI = 0
	bS = aI
	bT = c
	bU = d
	bV = h4
	bW = 78
	bX = aI
	bY = aI
	bZ = aI
	b0 = e
	b1 = h5
	b2 = h6
	b3 = aI
	b4 = aI
	b5 = g
	goto I
cz:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto cG
	}
	m2 = m.G16
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, hJ, m3)
	a = m.M
	if m4 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	hK = Fn5368(m, e3)
	a = m.M
	if hK == 0 {
		goto ax
	}
	H = hK
	goto aW
cA:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cH
	}
	m7 = m.G16
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, hN, m8)
	a = m.M
	if m9 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	hO = Fn5368(m, e4)
	a = m.M
	if hO == 0 {
		goto ay
	}
	az = hO
	goto aX
cB:
	e5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < hP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = hP + 1
cI:
	hQ = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < hQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = hQ + 1
cJ:
	hR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hR {
		goto a1
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hS
	if hS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	hT = 2
	hU = b + 176
	aA = e6
	aH = e5
	goto cC
cF:
	nd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ne = m.G32
	if nd != ne {
		goto cK
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h7 <= dA {
		goto a2
	}
	if dA <= h7>>1 {
		goto a2
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = h8 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = dA + 1
	nf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(nf+dA<<2))) = I
p:
	ic = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ic {
		goto a3
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = id
	if id != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	nj = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[62])))
	nk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if ig == 0 {
		goto cM
	}
	nl = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, n, ie)
	a = m.M
	aJ = nl
cN:
	if aJ != 0 {
		goto cO
	}
	jD = 80
	jE = 0
	goto aw
cK:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	e8 = 0
	dB = m.Env.PyObject_VectorcallMethod(m, ni, b+176, int32(-2147483646), e8)
	a = m.M
	if dB == e8 {
		jC = e8
		goto az
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ia {
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ib
	if ib != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	goto p
a2:
	h9 = 0
	ng = m.Env.PyList_Append(m, g, I)
	a = m.M
	if h9 <= ng {
		goto p
	}
	jC = h9
	goto az
cM:
	nm = m.Env.PyObject_GetAttr(m, n, ie)
	a = m.M
	aJ = nm
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e9
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[63])))
	C = Fn5362(m, no, b+180, -2147483647, e9)
	a = m.M
	if C == 0 {
		ih = 0
		fD = c
		fE = b
		fF = d
		fG = aJ
		fH = h
		fI = o
		fJ = 81
		fK = e9
		fL = ih
		fM = ih
		fN = j
		fO = e
		fP = g
		goto ac
	}
	ii = *(*int32)(unsafe.Add(a, uint32(C)+4))
	np = m.G32
	if ii == np {
		goto cP
	}
	nq = m.G31
	if ii != nq {
		goto cQ
	}
cP:
	ij = *(*int32)(unsafe.Add(a, uint32(C)))
	if ij <= 1073741823 {
		goto cR
	}
	k = C
	dG = 0
	bG = 0
S:
	fb = 0
	i = aJ
	v = fb
	w = fb
	x = fb
	ac = dG
T:
	if bG != 0 {
		goto cS
	}
	nt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nu = m.G32
	ir = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nt != nu {
		goto cT
	}
	if ir <= ac {
		goto q
	}
	nv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(nv+ac<<2)))
	is = *(*int32)(unsafe.Add(a, uint32(fc)))
	if is < 1073741824 {
		fe = fc
		iu = is
		goto a4
	}
	ff = fc
a5:
	l = ff
	dH = ac + 1
cU:
	iA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nz = m.G31
	if iA == nz {
		goto cV
	}
	nA = m.G32
	if iA != nA {
		goto cW
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iB != 3 {
		bH = iB
		goto a6
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iD {
		fg = iC
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = iD + 1
	nB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fg = nB
cX:
	dJ = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iE {
		iF = fg
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iE + 1
	nC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iF = nC
cY:
	fh = *(*int32)(unsafe.Add(a, uint32(iF)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if iG <= 1073741823 {
		iO = dJ
		iP = iG
		iQ = dI
		fj = fh
		goto a7
	}
	bI = dJ
	bJ = dI
	bK = fh
a8:
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iR {
		s = bI
		z = bJ
		y = bK
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iS
	if iS == 0 {
		iZ = l
		i0 = bI
		i1 = bJ
		i2 = bK
		goto a9
	}
	s = bI
	z = bJ
	y = bK
r:
	if x == 0 {
		goto U
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i3 {
		goto U
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i4
	if i4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	if w == 0 {
		goto V
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i5 {
		goto V
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i6
	if i6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if v == 0 {
		goto W
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i7 {
		goto W
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i8
	if i8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	aj = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto cZ
	}
	a4 = c
	a5 = b
	a6 = d
	a7 = h
	a8 = o
	a9 = 82
	ba = y
	bb = s
	bc = z
	bd = j
	be = e
	bf = k
	bg = i
	bh = g
	goto h
ba:
	if 1073741823 < fa {
		k = dD
		dG = dE
		bG = dF
		goto S
	}
	iq = fa + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iq
	if iq != 0 {
		k = dD
		dG = dE
		bG = dF
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = dD
	dG = dE
	bG = dF
	goto S
cQ:
	im = 81
	in = 0
	dC = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dC != 0 {
		goto c0
	}
	jN = C
	jO = im
	jP = in
	jQ = aJ
	jR = g
	goto ar
cR:
	ik = ij + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ik
	il = 0
	fa = ik
	dD = C
	dE = il
	dF = il
	goto ba
c0:
	nr = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nr)+112))
	if io == 0 {
		ip = 0
		K = C
		L = c
		N = b
		O = d
		P = h
		Q = o
		R = im
		S = ip
		T = ip
		U = in
		V = j
		W = e
		X = dC
		Y = aJ
		Z = g
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(C)))
	fa = ns
	dD = dC
	dE = -1
	dF = io
	goto ba
q:
	ix = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ix {
		goto bb
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iy
	if iy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	iz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iz {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iz + 1
c1:
	db = c
	dc = g
	bv = b
	dd = d
	de = i
	df = h
	dg = i
	dh = v
	di = w
	dj = x
	dk = j
	dl = e
	goto bu
cS:
	iv = m.T0[bG].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if iv != 0 {
		l = iv
		dH = ac
		goto cU
	}
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto q
	}
	nw = m.G23
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = Fn5398(m, iw, nx)
	a = m.M
	if ny != 0 {
		goto c2
	}
	cX = c
	cY = b
	cZ = d
	c0 = h
	c1 = o
	c2 = 81
	c3 = v
	c4 = w
	c5 = x
	c6 = j
	c7 = e
	c8 = k
	c9 = i
	da = g
	goto ab
a4:
	*(*int32)(unsafe.Add(a, uint32(fe))) = iu + 1
	ff = fe
	goto a5
cT:
	if ir <= ac {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k+16+ac<<2)))
	it = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < it {
		ff = fd
		goto a5
	}
	fe = fd
	iu = it
	goto a4
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a9:
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	s = i0
	z = i1
	y = i2
	goto r
cW:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto c3
	}
	K = l
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = 81
	S = v
	T = w
	U = x
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
a7:
	*(*int32)(unsafe.Add(a, uint32(fj))) = iP + 1
	bI = iO
	bJ = iQ
	bK = fj
	goto a8
c4:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iL {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iL + 1
c5:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < iM {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = iM + 1
c6:
	fi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741824 <= iN {
		bI = dL
		bJ = dK
		bK = fi
		goto a8
	}
	iO = dL
	iP = iN
	iQ = dK
	fj = fi
	goto a7
a6:
	if bH < 4 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	nD = m.G1
	nE = m.G22
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_Format(m, nF, nD+104371, b+64)
	a = m.M
	K = l
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = 81
	S = v
	T = w
	U = x
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
cV:
	iH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iH == 3 {
		goto c4
	}
	bH = iH
	goto a6
c7:
	iI = 81
	if bH < 0 {
		K = l
		L = c
		N = b
		O = d
		P = h
		Q = o
		R = iI
		S = v
		T = w
		U = x
		V = j
		W = e
		X = k
		Y = i
		Z = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	iJ = m.G1
	if bH == 1 {
		goto c8
	}
	iK = 21920
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iJ + iK
	nH = m.G22
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = m.Env.PyErr_Format(m, nI, iJ+45284, b+80)
	a = m.M
	K = l
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = iI
	S = v
	T = w
	U = x
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
c8:
	iK = 104833
	goto c9
c3:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto bc
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bc:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(nL)+112))
	aK = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aK == 0 {
		iV = 0
		fm = iV
		fn = nK + 21920
		fo = iV
		goto O
	}
	nM = m.G1
	aL = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aL == 0 {
		fm = 0
		fn = nM + 104833
		fo = 1
		goto O
	}
	nN = m.G1
	bL = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bL == 0 {
		fm = aL
		fn = nN + 21920
		fo = 2
		goto O
	}
	iW = 0
	nO = m.T0[dM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	nP = Fn5461(m, nO, 3)
	a = m.M
	if !(iW <= nP) {
		dV = c
		dW = aL
		dX = d
		aP = A
		dY = aK
		dZ = 81
		d0 = v
		d1 = w
		d2 = x
		d3 = k
		d4 = i
		d5 = g
		d6 = bL
		d7 = iW
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iX {
		s = aL
		z = aK
		y = bL
		goto r
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iY
	if iY != 0 {
		s = aL
		z = aK
		y = bL
		goto r
	}
	iZ = A
	i0 = aL
	i1 = aK
	i2 = bL
	goto a9
cZ:
	i9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i9 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i9 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = i
	nQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nR = m.G31
	if nQ != nR {
		goto db
	}
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ja {
		aC = s
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ja + 1
	aC = s
bd:
	aD = m.Env.PyNumber_Add(m, aj, aC)
	a = m.M
	if aD != 0 {
		goto dc
	}
	cj = aj
	ck = c
	cl = d
	cm = 82
	cn = y
	co = s
	cp = z
	cq = e
	cr = aC
	cs = k
	ct = 0
	cu = i
	cv = g
	goto aa
db:
	jb = m.Env.PySequence_Tuple(m, s)
	a = m.M
	if jb != 0 {
		aC = jb
		goto bd
	}
	K = aj
	L = c
	N = b
	O = d
	P = h
	Q = o
	R = 82
	S = y
	T = s
	U = z
	V = j
	W = e
	X = k
	Y = i
	Z = g
	goto c
dc:
	jc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jc {
		goto be
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jd
	if jd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
be:
	je = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < je {
		goto bf
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jf
	if jf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bf:
	nS = m.G5
	if y == nS {
		nT = m.G1
		nU = m.G12
		nV = *(*int32)(unsafe.Add(a, uint32(nU)))
		m.Env.PyErr_SetString(m, nV, nT+56954)
		a = m.M
		nW = m.G5
		fk = 0
		jv = fk
		jw = 82
		jx = nW
		jy = fk
		jz = fk
		goto aB
	}
	nX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nY = m.G11
	if nX != nY {
		goto dd
	}
	jg = m.Env.PyDict_Copy(m, y)
	a = m.M
	if jg != 0 {
		ad = jg
		goto bg
	}
	ji = 82
	jj = 0
de:
	dO = 0
	dP = ji
	dQ = jj
	goto m
bg:
	n0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(n0)+64))
	if jk == 0 {
		goto df
	}
	jl = 0
	jm = 82
	n1 = m.G1
	n2 = m.Env.Py_EnterRecursiveCall(m, n1+11065)
	a = m.M
	if n2 != 0 {
		goto aC
	}
	jn = m.T0[jk].(func(*base.Module, int32, int32, int32) int32)(m, z, aD, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jn != 0 {
		dN = jn
		goto bh
	}
	n3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n3 != 0 {
		goto aC
	}
	n4 = m.G1
	n5 = m.G19
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	m.Env.PyErr_SetString(m, n6, n4+43629)
	a = m.M
	dO = jl
	dP = jm
	dQ = ad
	goto m
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	nZ = m.G11
	jh = Fn5362(m, nZ, b+180, -2147483647, fl)
	a = m.M
	if jh != 0 {
		ad = jh
		goto bg
	}
	ji = 82
	jj = fl
	goto de
bh:
	jp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jp {
		goto bi
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jq
	if jq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	jr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jr {
		goto bj
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = js
	if js != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bj:
	jt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jt {
		i = dN
		v = y
		w = s
		x = z
		ac = dH
		goto T
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ju
	if ju != 0 {
		i = dN
		v = y
		w = s
		x = z
		ac = dH
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	i = dN
	v = y
	w = s
	x = z
	ac = dH
	goto T
df:
	jo = m.Env.PyObject_Call(m, z, aD, ad)
	a = m.M
	if jo != 0 {
		dN = jo
		goto bh
	}
	dO = 0
	dP = 82
	dQ = ad
	goto m
bU:
	ae = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if ae != 0 {
		goto dg
	}
	j4 = 0
	ft = j4
	fu = j4
	fv = t
bk:
	Fn5351(m, ae)
	a = m.M
	Fn5351(m, fu)
	a = m.M
	Fn5351(m, ft)
	a = m.M
	Fn5351(m, fv)
	a = m.M
	al = c
	am = d
	an = p
	ao = 68
	ap = 0
	goto b
bV:
	bQ = 0
	dU = 68
	if bN < bQ {
		al = c
		am = d
		an = p
		ao = dU
		ap = bQ
		goto b
	}
	oh = m.G5
	if t == oh {
		oi = m.G1
		oj = m.G12
		ok = *(*int32)(unsafe.Add(a, uint32(oj)))
		m.Env.PyErr_SetString(m, ok, oi+61332)
		a = m.M
		al = c
		am = d
		an = p
		ao = dU
		ap = bQ
		goto b
	}
	ol = m.G22
	j1 = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1 < uint32(bN) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	j2 = m.G1
	if bN == 1 {
		goto di
	}
	j3 = 21920
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j2 + j3
	om = m.Env.PyErr_Format(m, j1, j2+45284, b+32)
	a = m.M
	al = c
	am = d
	an = p
	ao = dU
	ap = bQ
	goto b
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	on = m.G1
	oo = m.Env.PyErr_Format(m, j1, on+104371, b+48)
	a = m.M
	al = c
	am = d
	an = p
	ao = dU
	ap = bQ
	goto b
di:
	j3 = 104833
	goto dj
dk:
	ka = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ka {
		r = bR
		f = aE
		goto d
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kb
	if kb != 0 {
		r = bR
		f = aE
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	r = bR
	f = aE
	goto d
dg:
	j5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j5 {
		goto bl
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j6
	if j6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	op = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(op)+112))
	aE = m.T0[fs].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if aE != 0 {
		goto dl
	}
	j7 = 0
dm:
	oq = Fn5462(m)
	a = m.M
	if oq != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j7
	j8 = m.G1
	if aE != 0 {
		goto do
	}
	j9 = 21920
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j8 + j9
	or = m.G22
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_Format(m, os, j8+45284, b+16)
	a = m.M
dn:
	ft = 0
	fu = aE
	fv = 0
	goto bk
dq:
	ou = m.T0[fs].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	ov = Fn5461(m, ou, 2)
	a = m.M
	if ov == 0 {
		goto dk
	}
	ft = bR
	fu = aE
	fv = 0
	goto bk
dl:
	bR = m.T0[fs].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if bR != 0 {
		goto dq
	}
	j7 = 1
	goto dm
do:
	j9 = 104833
	goto dp
dr:
	ky = 0
	oO = m.Env.PyDict_SetItem(m, j, f, r)
	a = m.M
	if ky <= oO {
		c = f
		d = r
		goto bJ
	}
	goto bT
ag:
	kp = 69
	oH = m.G16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	ag = m.Env.PyObject_RichCompare(m, f, oI, int32(2))
	a = m.M
	if ag == 0 {
		kz = kp
		goto al
	}
	oJ = m.G9
	if ag == oJ {
		goto bm
	}
	oK = m.G10
	if ag == oK {
		goto bm
	}
	oL = m.G5
	if ag != oL {
		goto ds
	}
bm:
	oM = m.G9
	fA = base.B2i32(ag == oM)
dt:
	kq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bn:
	ks = 0
	if fA < ks {
		fB = kp
		fC = ks
		goto N
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kt {
		goto bo
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ku
	if ku != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bo:
	if fA == 0 {
		goto dr
	}
	goto M
bP:
	oA = m.G29
	if kj == oA {
		oQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
		fy = base.F64_eq(oQ, float64(500))
		goto ah
	}
	kk = 69
	af = m.Env.PyObject_RichCompare(m, f, ki, int32(2))
	a = m.M
	if af == 0 {
		kz = kk
		goto al
	}
	oB = m.G9
	if af == oB {
		goto bp
	}
	oC = m.G10
	if af == oC {
		goto bp
	}
	oD = m.G5
	if af != oD {
		goto du
	}
bp:
	oE = m.G9
	fx = base.B2i32(af == oE)
dv:
	kl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kl {
		goto bq
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = km
	if km != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bq:
	kn = 0
	if fx < kn {
		fB = kk
		fC = kn
		goto N
	}
	fy = fx
	goto ah
du:
	oF = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	fx = oF
	goto dv
ds:
	oN = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	fA = oN
	goto dt
}
func Fn5787(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, d, P, Q, R, S, T, U, v, e, V, W, X int32
	var Y, Z, aa, w, f, ab, ac, ad, ae, af, ag, x, g, ah, ai, aj int32
	var ak, al, am, y, h, an, ao, ap, aq, ar, as, z, i, at, au, av int32
	var aw, ax, ay, A, j, az, aA, aB, aC, aD, aE, B, k, aF, aG, aH int32
	var aI, aJ, aK, C, l, aL, aM, aN, aO, aP, aQ, D, n, aR, aS, aT int32
	var aU, aV, aW, E, o, aX, aY, aZ, a0, a1, a2, F, p, a3, a4, a5 int32
	var a6, a7, a8, G, q, a9, ba, bb, bc, bd, be, H, I, J, s, K int32
	var t, L, N, r int32
	O = m.G0
	b = O - 64
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		r = u
		goto b
	}
	d = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	v = Fn5799(m, b+52, b+56, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	w = Fn5799(m, b+48, b+56, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	x = Fn5799(m, b+44, b+56, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	y = Fn5799(m, b+40, b+56, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	z = Fn5799(m, b+36, b+56, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	A = Fn5799(m, b+32, b+56, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	B = Fn5799(m, b+28, b+56, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	C = Fn5799(m, b+24, b+56, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = C
	if C == 0 {
		goto a
	}
	l = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	D = Fn5799(m, b+20, b+56, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	E = Fn5799(m, b+16, b+56, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	F = Fn5799(m, b+12, b+56, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	G = Fn5799(m, b+8, b+56, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	be = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	H = Fn5799(m, b+4, b+56, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))) = H
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		r = 0
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	s = 0
	if J == s {
		N = s
		goto c
	}
	r = s
b:
	m.G0 = b + 64
	return r
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		r = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		r = t
		goto b
	}
	N = t
	goto c
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, hf, b, c, hg, hh, bx, cw, hi, hj, hk, by, cx, hl, hm, cy int32
	var hn, ho, hp, o, hq, aA, hr, hs, bz, ht, hu, hv, hw, cz, x, hx int32
	var hy, hz, hA, hB, bA, cA, cB, cC, aB, cD, cE, cF, L, cG, hC, hD int32
	var hE, cH, bB, cI, cJ, bC, cK, cL, N, cM, hF, hG, hH, cN, ag, cO int32
	var cP, cQ, cR, cS, cT, aU, cU, cV, bD, cW, cX, hI, cY, bE, hJ, cZ int32
	var hK, hL, O, c0, c1, hM, P, c2, bF, hN, hO, ah, c3, c4, c5, c6 int32
	var c7, c8, aV, c9, da, bG, db, dc, dd, de, hP, Q, df, ai, I, dg int32
	var hQ, hR, J, dh, di, dj, dk, aW, hS, dl, hT, dm, hU, hV, y, dn int32
	var do, hW, dp, hX, dq, hY, hZ, dr, bH, h0, h1, h2, h3, ds, bI, bJ int32
	var t, dt, du, dv, dw, h4, h5, aj, dx, bK, dy, dz, dA, bL, h6, aC int32
	var h7, h8, q, dB, dC, dD, h9, ia, bM, dE, bN, ib, aX, aY, dF, aZ int32
	var ic, id, ie, dG, a0, dH, ig, ih, ii, bO, aD, dI, dJ, dK, bP, dL int32
	var dM, ij, ik, il, im, dN, in, io, r, ip, iq, ir, bQ, is, z, bR int32
	var it, iu, a1, bS, dO, dP, dQ, dR, dS, aE, bT, dT, ak, dU, dV, dW int32
	var dX, dY, dZ, a2, iv, iw, ix, d0, iy, iz, A, iA, iB, a3, bU, d1 int32
	var d2, d3, d4, aF, bV, d5, d6, d7, al, d8, d9, a4, ea, iC, iD, am int32
	var bW, iE, iF, B, iG, iH, a5, bX, eb, ec, ed, ee, bY, aG, ef, eg int32
	var eh, an, ei, ej, ek, el, em, en, iI, eo, bZ, ep, b0, aH, eq, er int32
	var es, iJ, b1, R, iK, et, b2, eu, b3, ev, iL, i, C, a6, ew, ex int32
	var iM, iN, iO, b4, ey, iP, iQ, iR, aI, iS, iT, iU, iV, a7, aJ, S int32
	var ez, eA, eB, iW, b5, iX, aK, eC, eD, iY, iZ, i0, eE, b6, eF, i1 int32
	var eG, i2, b7, b8, b9, ca, i3, cb, i4, i5, cc, eH, i6, eI, eJ, ao int32
	var eK, eL, eM, D, i7, eN, cd, i8, eO, i9, ja, ap, ce, jb, jc, a8 int32
	var a9, eP, eQ, eR, eS, aL, aq, eT, eU, jd, ar, eV, eW, eX, eY, eZ int32
	var e0, cf, je, jf, jg, aM, e1, e2, e3, e4, cg, e5, e6, aN, jh, ji int32
	var E, aO, jj, e7, ch, jk, e8, jl, jm, T, jn, jo, as, at, e9, fa int32
	var ci, fb, fc, aP, U, ba, bb, jp, au, fd, fe, cj, ff, fg, fh, jq int32
	var av, fi, fj, fk, fl, fm, fn, ck, fo, fp, jr, aQ, aR, fq, fr, fs int32
	var bc, ft, fu, fv, fw, fx, js, jt, ju, k, n, j, bd, fy, fz, fA int32
	var fB, fC, be, fD, fE, bf, fF, fG, bg, fH, fI, fJ, cl, cm, cn, V int32
	var aw, jv, fK, jw, jx, jy, fL, jz, jA, jB, jC, W, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, jD, jE, fU, jF, u, X, Y, K, Z, jG, jH, jI int32
	var jJ, jK, co, fV, fW, jL, cp, F, fX, bh, jM, bi, fY, fZ, f0, f1 int32
	var aS, bj, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bk, jN, gd int32
	var bl, ge, gf, gg, gh, gi, gj, gk, aa, jO, gl, jP, gm, jQ, jR, jS int32
	var gn, jT, jU, jV, jW, ab, gp, gq, bm, gr, gs, gt, gu, cq, jX, bn int32
	var gv, gw, cr, cs, gx, aT, gy, gz, gA, bo, gB, gC, gD, bp, gE, gF int32
	var jY, gG, ct, jZ, gH, j0, j1, ac, gI, gJ, j2, ad, gK, cu, j3, j4 int32
	var ax, gL, gM, gN, gO, gP, gQ, gR, gS, cv, gT, gU, ay, ae, gV, gW int32
	var j5, bq, gX, gY, e, f, d, g, h, br, gZ, g0, v, G, l, p int32
	var H, bs, g1, g2, bt, g3, g4, bu, g5, g6, g7, g8, bv, g9, ha, j6 int32
	var hb, af, az, w, j7, hc, hd int32
	var he, bw int64
	s = 0
	hf = m.G0
	b = hf - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hg {
	case 0:
		goto a7
	case 1:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	case 8:
		goto bf
	default:
		hc = b
		hd = s
	}
bg:
	m.G0 = hc + 48
	return hd
c:
	j7 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	hc = w
	hd = j7
	goto bg
f:
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = -1
	Fn8118(m, af)
	a = m.M
	w = az
	goto c
d:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if bs == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g1 {
		goto n
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = g2
	if g2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if bt == 0 {
		goto o
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto o
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bu == 0 {
		goto p
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g5 {
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g6
	if g6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g7 {
		goto q
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g8
	if g8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if bv == 0 {
		goto r
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < g9 {
		goto r
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ha
	if ha != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
r:
	j6 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	if j6 == 0 {
		af = v
		az = l
		goto f
	}
	Fn8346(m, 0)
	a = m.M
	hb = m.G1
	Fn8105(m, hb+93909, H, hb+1715)
	a = m.M
	af = v
	az = l
	goto f
a:
	br = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if br == 0 {
		v = e
		G = f
		l = d
		p = g
		H = h
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gZ {
		v = e
		G = f
		l = d
		p = g
		H = h
		goto d
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g0
	if g0 != 0 {
		v = e
		G = f
		l = d
		p = g
		H = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	v = e
	G = f
	l = d
	p = g
	H = h
	goto d
bh:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gX {
		goto s
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gY
	if gY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	w = b
	goto c
i:
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < gW {
		af = ay
		az = ae
		goto f
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = gW + 1
	af = ay
	az = ae
	goto f
g:
	jY = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[110])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if gH == 0 {
		goto bi
	}
	j0 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, ct, gG)
	a = m.M
	ac = j0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	if ac != 0 {
		goto bk
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 289
	goto a
X:
	if aT == 0 {
		goto t
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gy {
		goto t
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gz
	if gz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
t:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gA
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bo == gA {
		goto u
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gB {
		goto u
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gC
	if gC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gD
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bp == gD {
		goto v
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gE {
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gF
	if gF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
Y:
	if 1073741823 < cs {
		goto g
	}
	gx = cs + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gx
	if gx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		goto g
	}
	jO = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[111])))
	jP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(jP)+64))
	if gm != 0 {
		goto bl
	}
	jQ = m.Env.PyObject_Call(m, aa, gl, int32(0))
	a = m.M
	ab = jQ
Z:
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gp {
		goto aa
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gq
	if gq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	gr = 280
	if ab == bm {
		e = l0
		f = l1
		d = b
		g = bm
		h = gr
		goto a
	}
	gs = Fn8345(m, l0, ab, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gt {
		goto ab
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gu
	if gu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	if gs == 1 {
		goto bm
	}
	if gs != 0 {
		e = l0
		f = l1
		d = b
		g = bm
		h = gr
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jX = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = cq
	cs = jX
	goto Y
ac:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto e
bn:
	if X == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f6
	if Y == f6 {
		goto x
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f7 {
		goto x
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f8
	if f8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9
	if Z == f9 {
		goto y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ga {
		goto y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gb
	if gb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(gc)))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(gc))) = jN
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gd
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bk == gd {
		goto z
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ge {
		goto z
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gf
	if gf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bl == 0 {
		goto A
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gg {
		goto A
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gh
	if gh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
A:
	if K == 0 {
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gi {
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gj
	if gj != 0 {
		goto e
	}
	gk = K
	goto ac
h:
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(fX)))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(fX))) = jM
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bh == 0 {
		goto B
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fY {
		goto B
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fZ
	if fZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bi == 0 {
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f0 {
		goto C
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f1
	if f1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	aS = 0
	bj = 280
	if F == aS {
		e = l0
		f = l1
		d = b
		g = aS
		h = bj
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f2 {
		e = l0
		f = l1
		d = b
		g = aS
		h = bj
		goto a
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f3
	if f3 != 0 {
		e = l0
		f = l1
		d = b
		g = aS
		h = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = l0
	f = l1
	d = b
	g = aS
	h = bj
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	jG = m.G9
	if u == jG {
		goto ad
	}
	jH = m.G10
	if u == jH {
		goto ad
	}
	jI = m.G5
	if u != jI {
		goto bo
	}
ad:
	jJ = m.G9
	co = base.B2i32(u == jJ)
bp:
	fV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fV {
		goto ae
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fW
	if fW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ae:
	if co < 0 {
		F = K
		goto h
	}
	if co != 0 {
		goto bn
	}
	jL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8136(m, jL, X, Y, Z)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cp
	F = K
	goto h
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == 0 {
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fy {
		goto E
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fz
	if fz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fA
	if k == fA {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if be == 0 {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bf == 0 {
		goto H
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fF {
		goto H
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fG
	if fG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bg == 0 {
		goto I
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fH {
		goto I
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fI
	if fI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	fJ = m.G1
	Fn8105(m, fJ+93289, n, fJ+1715)
	a = m.M
	Fn8348(m, l1, b+28, b+36, b+24)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if V == 0 {
		F = j
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jv)+64))
	if fK != 0 {
		goto bq
	}
	jw = m.Env.PyObject_Call(m, aw, V, int32(0))
	a = m.M
	W = jw
af:
	fM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fM {
		goto ag
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fN
	if fN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto ah
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fQ
	if W == fQ {
		F = j
		goto h
	}
	fR = Fn8345(m, l0, W, b+44)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fS {
		goto ai
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fT
	if fT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	if fR == 1 {
		goto br
	}
	if fR != 0 {
		F = j
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	u = jD
	X = cl
	Y = cm
	K = j
	Z = cn
	goto D
bs:
	js = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jt
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	ju = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ju
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	w = b
	goto c
aj:
	if aQ == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bc == fs {
		goto K
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ft {
		goto K
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fu
	if fu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	if aR == fv {
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fx
	if fx == 0 {
		gk = aR
		goto ac
	}
	goto e
ak:
	i7 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[112])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eO == 0 {
		goto bt
	}
	i9 = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, cd, eN)
	a = m.M
	ap = i9
bu:
	ce = 286
	if ap == 0 {
		k = D
		n = ce
		j = i
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jc = m.G21
	if jb == jc {
		goto bv
	}
	aL = D
	aq = 0
	eT = es
	eU = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	jd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jd
	ar = Fn8096(m, aL, eT, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	if aq == 0 {
		goto L
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eX {
		goto al
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eY
	if eY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	eZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
am:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cf
	if ar == cf {
		k = cf
		n = ce
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	je = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aM = m.Env.PyObject_VectorcallMethod(m, jg, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
	e1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e1 {
		goto an
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e2
	if e2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto ao
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e4
	if e4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	if aM == cg {
		k = cg
		n = ce
		j = i
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e5 {
		goto ap
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e6
	if e6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[114])))
	E = Fn8098(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	aO = 287
	if E == aN {
		k = aN
		n = aO
		j = i
		goto b
	}
	jj = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[115])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e8 == 0 {
		goto bx
	}
	jl = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, ch, e7)
	a = m.M
	T = jl
by:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	if T == 0 {
		k = aN
		n = aO
		j = i
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jo = m.G21
	if jn == jo {
		goto bz
	}
	aP = 0
	U = E
	ba = -2147483646
	bb = es
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	jp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	au = Fn8096(m, U, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	Fn8067(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cj
	ff = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	if au == fh {
		k = cj
		n = aO
		j = i
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = Fn8366(m, jq, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if av == 0 {
		k = cj
		n = aO
		j = i
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto as
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fk
	fl = Fn8345(m, l0, av, b+44)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fm {
		goto at
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fn
	if fn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if fl == 1 {
		goto bs
	}
	if fl != 0 {
		k = fk
		n = aO
		j = i
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fo = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fo {
		goto au
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fp
	if fp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = jr
	aR = i
	goto aj
bf:
	if l2 != 0 {
		ay = l0
		ae = b
		goto i
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 290
	goto a
k:
	eK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
av:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	e = l0
	f = l1
	d = b
	g = eM
	h = 280
	goto a
be:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i6
	if l2 != 0 {
		goto bA
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 280
	goto a
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bw
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bw
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i4
	cc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bw
	if l2 == 0 {
		F = cc
		goto h
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eH {
		u = l2
		X = b9
		Y = ca
		K = cc
		Z = cb
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eH + 1
	u = l2
	X = b9
	Y = ca
	K = cc
	Z = cb
	goto D
N:
	k = 0
	n = b7
	j = b8
	goto b
bc:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	he = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = he
	eG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i2
	if l2 != 0 {
		aQ = eF
		aR = eG
		goto aj
	}
	b7 = 287
	b8 = eG
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eq {
		goto aw
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = er
	if er != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	es = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = iJ
bB:
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	if R == 0 {
		goto bC
	}
	iK = m.G5
	if R != iK {
		goto bD
	}
bC:
	et = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if et != 0 {
		b1 = et
		goto bB
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	i = b2
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b0
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	a6 = 282
	if C == 0 {
		b7 = a6
		b8 = i
		goto N
	}
	ew = 0
	ex = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[116])))
	iN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[117])))
	iO = m.Env.PyDict_SetItem(m, C, iM, iN)
	a = m.M
	if iO < ew {
		k = ew
		n = a6
		j = i
		goto b
	}
	b4 = 0
	ey = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[118])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[119])))
	iR = m.Env.PyDict_SetItem(m, C, iP, iQ)
	a = m.M
	if iR < b4 {
		k = b4
		n = a6
		j = i
		goto b
	}
	aI = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[120])))
	iT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	iU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[122])))
	iV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[123])))
	a7 = Fn8095(m, aI+806356, 8, iS, c, iT, iU, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	if a7 == 0 {
		k = b4
		n = a6
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = C
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ + 1
	if aJ == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	ez = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ez {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ez + 1
bF:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eA
	eB = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[122])))
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[114])))
	iX = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b5, iX)
	a = m.M
	if aK == eA {
		goto bG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	D = aK
	goto ak
bb:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	if l2 == 0 {
		ao = eo
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ep {
		b0 = l2
		aH = bZ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ep + 1
	b0 = l2
	aH = bZ
	goto O
bI:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[124])))
	A = Fn8098(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if A != 0 {
		goto bJ
	}
	v = l0
	G = l1
	l = b
	p = d0
	H = 280
	goto d
Q:
	r = 0
	Fn8067(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	Fn8067(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	Fn8067(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn8067(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn8067(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	ip = m.G55
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = Fn8363(m, l1, iq)
	a = m.M
	if ir != 0 {
		goto bK
	}
	a2 = 276
R:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8364(m, l1, iv, iw, ix)
	a = m.M
	e = l0
	f = l1
	d = b
	g = r
	h = a2
	goto a
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(c)+44))
	io = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = in
	if l2 != 0 {
		aT = dN
		goto X
	}
	goto Q
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = df + 1
bM:
	ai = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	I = 272
	if ai == 0 {
		e = l0
		f = l1
		d = b
		g = Q
		h = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	dg = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	J = m.Env.PyObject_VectorcallMethod(m, hR, b, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ax:
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dj {
		goto ay
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dk
	if dk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	if J == aW {
		e = l0
		f = l1
		d = b
		g = aW
		h = I
		goto a
	}
	hS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[126])))
	hT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dm == 0 {
		goto bN
	}
	hU = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, J, dl)
	a = m.M
	y = hU
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	if y == 0 {
		e = l0
		f = l1
		d = b
		g = aW
		h = I
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	hW = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[127])))
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hX)+64))
	if dq == 0 {
		goto bP
	}
	hY = m.G1
	hZ = m.Env.Py_EnterRecursiveCall(m, hY+11065)
	a = m.M
	if hZ != 0 {
		goto S
	}
	dr = 0
	bH = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, y, dp, dr)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bH == dr {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	t = bH
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto aA
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dv + 1
bS:
	dw = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	aj = m.Env.PyObject_VectorcallMethod(m, h5, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		goto T
	}
	bK = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		dz = bK
		goto bT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto T
	}
	dz = dy
bT:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bL
	if aj == bL {
		e = l0
		f = l1
		d = b
		g = bL
		h = I
		goto a
	}
	h6 = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	q = Fn8096(m, h8, b+4, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	Fn8067(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	if q == dD {
		e = l0
		f = l1
		d = b
		g = aC
		h = I
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ia = m.G31
	if h9 != ia {
		goto bU
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if bM <= 1073741823 {
		goto bV
	}
	aX = bM
	aY = q
aC:
	if 1073741823 < aX {
		goto aD
	}
	dF = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dF
	if dF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[131])))
	ie = m.Env.PyObject_RichCompare(m, aY, id, int32(5))
	a = m.M
	dG = Fn8328(m, ie)
	a = m.M
	if aZ <= dG {
		goto bW
	}
	e = l0
	f = l1
	d = b
	g = aZ
	h = 274
	goto a
j:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < de {
		af = l0
		az = b
		goto f
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = de + 1
	af = l0
	az = b
	goto f
bX:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	db = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto j
a9:
	if l2 != 0 {
		goto j
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 269
	goto a
aE:
	hI = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[110])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if cZ == 0 {
		goto bY
	}
	hK = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, bE, cY)
	a = m.M
	O = hK
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	if O != 0 {
		goto b0
	}
	v = l0
	G = l1
	l = b
	p = 0
	H = 268
	goto d
b1:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cW {
		goto aF
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = cX
	if cX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto aE
a8:
	if l2 != 0 {
		goto aE
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 267
	goto a
a7:
	hh = m.G5
	if l2 == hh {
		goto b2
	}
	bx = 0
	cw = 264
	if l2 == bx {
		e = l0
		f = l1
		d = b
		g = bx
		h = cw
		goto a
	}
	hi = m.G1
	hj = m.G12
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+57674)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bx
	h = cw
	goto a
b2:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hl = m.G11
	hm = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[132])))
	if cx == hl {
		goto b3
	}
	hn = m.G33
	if cx != hn {
		goto b4
	}
b3:
	ho = Fn8344(m, by, cy)
	a = m.M
	o = ho
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		goto b6
	}
	v = l0
	G = l1
	l = b
	p = 0
	H = 265
	goto d
b4:
	hp = m.Env.PyObject_GetItem(m, by, cy)
	a = m.M
	o = hp
	goto b5
b6:
	hq = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[133])))
	hr = m.G5
	if aA != hr {
		goto b7
	}
	hs = m.G5
	if o != hs {
		goto l
	}
	aB = 1
m:
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto aG
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cE
	if cE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	if aB == cF {
		goto bL
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
b8:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hC
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	cH = 0
	bB = m.Env.PyObject_VectorcallMethod(m, hE, b, int32(-2147483646), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto aH
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bB != 0 {
		goto b9
	}
	e = l0
	f = l1
	d = b
	g = cH
	h = 266
	goto a
l:
	cz = 265
	x = m.Env.PyObject_RichCompare(m, o, aA, int32(2))
	a = m.M
	if x != 0 {
		goto ca
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = cz
	goto a
b7:
	bz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ht = m.G29
	if bz == ht {
		goto l
	}
	hu = m.G28
	if bz != hu {
		goto cb
	}
	if o != aA {
		goto l
	}
	aB = 1
	goto m
cb:
	hv = m.G27
	if bz != hv {
		goto l
	}
	if o == aA {
		aB = 1
		goto m
	}
	hw = m.Env.PyUnicode_Equal(m, o, aA)
	a = m.M
	aB = base.B2i32(hw != 0)
	goto m
ca:
	hx = m.G9
	if x == hx {
		goto aI
	}
	hy = m.G10
	if x == hy {
		goto aI
	}
	hz = m.G5
	if x != hz {
		goto cc
	}
aI:
	hA = m.G9
	bA = base.B2i32(x == hA)
cd:
	cA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cA {
		goto aJ
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cB
	if cB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	cC = 0
	if bA < cC {
		e = l0
		f = l1
		d = b
		g = cC
		h = cz
		goto a
	}
	aB = bA
	goto m
cc:
	hB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bA = hB
	goto cd
b9:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bB
	cK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cK {
		goto aK
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cL
	if cL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cM + 1
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cN = 0
	ag = m.Env.PyObject_VectorcallMethod(m, hH, b, int32(-2147483646), cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		goto aL
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cP
	if cP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if ag == 0 {
		e = l0
		f = l1
		d = b
		g = cN
		h = 267
		goto a
	}
	cQ = Fn8345(m, l0, ag, b+44)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto aM
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cT
	if cQ == 1 {
		goto cf
	}
	if cQ == 0 {
		goto b1
	}
	v = l0
	G = l1
	l = b
	p = cT
	H = 267
	goto d
cf:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cU {
		goto U
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cV
	if cV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = b
	goto c
bY:
	hL = m.Env.PyObject_GetAttr(m, bE, cY)
	a = m.M
	O = hL
	goto bZ
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto aN
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	hM = m.G5
	if O == hM {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c2 + 1
cg:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	ah = m.Env.PyObject_VectorcallMethod(m, hO, b, int32(-2147483647), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto aO
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if ah == 0 {
		e = l0
		f = l1
		d = b
		g = bF
		h = 269
		goto a
	}
	c5 = Fn8345(m, l0, ah, b+44)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto aP
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aP:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
	if c5 == 1 {
		goto ch
	}
	if c5 == 0 {
		goto bX
	}
	v = l0
	G = l1
	l = b
	p = c8
	H = 269
	goto d
ch:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	w = b
	goto c
bN:
	hV = m.Env.PyObject_GetAttr(m, J, dl)
	a = m.M
	y = hV
	goto bO
bP:
	bI = 0
	bJ = m.Env.PyObject_Call(m, y, dp, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	if bJ == bI {
		e = l0
		f = l1
		d = b
		g = bI
		h = I
		goto a
	}
	t = bJ
	goto bR
S:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds
	e = l0
	f = l1
	d = b
	g = ds
	h = I
	goto a
bQ:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 != 0 {
		goto S
	}
	h1 = m.G1
	h2 = m.G19
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.Env.PyErr_SetString(m, h3, h1+43629)
	a = m.M
	goto S
bU:
	bN = m.Env.PySequence_Tuple(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	if bN == 0 {
		e = l0
		f = l1
		d = b
		g = aC
		h = I
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = ib
	aY = bN
	goto aC
bV:
	dE = bM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	aX = dE
	aY = q
	goto aC
bW:
	if dG == 0 {
		goto bI
	}
	Fn8362(m, l1, b+20, b+16, b+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dH {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dH + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	ig = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ig
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[112])))
	bO = 0
	aD = m.Env.PyObject_VectorcallMethod(m, ii, b, int32(-2147483646), bO)
	a = m.M
	Fn8067(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	if aD == bO {
		goto Q
	}
	dI = Fn8345(m, l0, aD, b+44)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dJ {
		goto aQ
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK
	if dK != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if dI == 1 {
		goto cj
	}
	if dI != 0 {
		goto Q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dL {
		goto aR
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dM
	if dM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aT = ij
	goto X
cj:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = il
	im = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = im
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	w = b
	goto c
bK:
	bQ = m.G1
	Fn8105(m, bQ+93289, 276, bQ+1715)
	a = m.M
	Fn8348(m, l1, b+32, b+40, b+36)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[135])))
	z = Fn8098(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	bR = 278
	if z == 0 {
		a2 = bR
		goto R
	}
	it = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iu = m.G21
	if it == iu {
		goto ck
	}
	dS = b + 4
	aE = z
	bT = 0
	dT = -2147483648
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	ak = Fn8096(m, aE, dS, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	Fn8067(m, bT)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dU {
		goto aS
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV
	if dV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dW
	if ak == dW {
		a2 = bR
		goto R
	}
	dX = 0
	Fn8141(m, ak, dX, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dY {
		goto aT
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dZ
	if dZ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a2 = bR
	goto R
ck:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dO {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dO + 1
cm:
	dP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dP {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dP + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto aU
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	dS = b
	aE = a1
	bT = bS
	dT = 1
	goto cl
bJ:
	iA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iB = m.G21
	if iA == iB {
		goto co
	}
	aF = A
	bV = 0
	d5 = -2147483648
	d6 = b + 4
cp:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	al = Fn8096(m, aF, d6, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	Fn8067(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d8 {
		goto aV
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9
	if d9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aV:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	ea = 280
	if al == a4 {
		e = l0
		f = l1
		d = b
		g = a4
		h = ea
		goto a
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[136])))
	am = Fn8365(m, al, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	if am == 0 {
		e = l0
		f = l1
		d = b
		g = a4
		h = ea
		goto a
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[137])))
	B = Fn8365(m, al, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	if B == bW {
		ao = am
		goto k
	}
	iG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iH = m.G21
	if iG == iH {
		goto cq
	}
	bY = bW
	aG = B
	ef = b + 4
	eg = -2147483648
cr:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	an = Fn8096(m, aG, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	Fn8067(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto aW
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ek
	if an == ek {
		ao = am
		goto k
	}
	el = Fn8345(m, l0, an, b+44)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < em {
		goto aX
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = en
	if en != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if el == 1 {
		goto cs
	}
	if el != 0 {
		ao = am
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = iI
	aH = al
	goto O
co:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d1 + 1
ct:
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d2 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d2 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto aY
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aY:
	aF = a3
	bV = bU
	d5 = 1
	d6 = b
	goto cp
cq:
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eb {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eb + 1
cv:
	ec = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ec {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ec + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto aZ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	bY = bX
	aG = a5
	ef = b
	eg = 1
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = al
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	w = b
	goto c
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eu + 1
cx:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	ev = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ev {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ev + 1
cy:
	iL = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	i = iL
	goto bE
bG:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto a0
	}
	iY = m.G16
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, eD, iZ)
	a = m.M
	if i0 != 0 {
		goto cz
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eE
	k = eE
	n = 286
	j = i
	goto b
a0:
	b6 = Fn8112(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b6
	if b6 != 0 {
		D = b6
		goto ak
	}
	b7 = 286
	b8 = i
	goto N
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eI {
		goto g
	}
	eJ = eI + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eJ
	cr = l2
	cs = eJ
	goto Y
bt:
	ja = m.Env.PyObject_GetAttr(m, cd, eN)
	a = m.M
	ap = ja
	goto bu
bv:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eP {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eP + 1
cA:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		goto a1
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	aL = a9
	aq = a8
	eT = b
	eU = 3
	goto bw
bx:
	jm = m.Env.PyObject_GetAttr(m, ch, e7)
	a = m.M
	T = jm
	goto by
bz:
	as = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e9 + 1
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fa {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fa + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	ci = 3
	fb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fb {
		aP = as
		U = at
		ba = ci
		bb = b
		goto M
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fc
	if fc != 0 {
		aP = as
		U = at
		ba = ci
		bb = b
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aP = as
	U = at
	ba = ci
	bb = b
	goto M
bq:
	jx = m.G1
	jy = m.Env.Py_EnterRecursiveCall(m, jx+11065)
	a = m.M
	if jy != 0 {
		goto a2
	}
	fL = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, aw, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fL != 0 {
		W = fL
		goto af
	}
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz != 0 {
		goto a2
	}
	jA = m.G1
	jB = m.G19
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	m.Env.PyErr_SetString(m, jC, jA+43629)
	a = m.M
a2:
	W = 0
	goto af
br:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cm
	jE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jE
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fU
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fU
	jF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	w = b
	goto c
bo:
	jK = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	co = jK
	goto bp
bl:
	jR = m.G1
	jS = m.Env.Py_EnterRecursiveCall(m, jR+11065)
	a = m.M
	if jS != 0 {
		goto a3
	}
	gn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, aa, gl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gn != 0 {
		ab = gn
		goto Z
	}
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto a3
	}
	jU = m.G1
	jV = m.G19
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	m.Env.PyErr_SetString(m, jW, jU+43629)
	a = m.M
a3:
	ab = 0
	goto Z
bm:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gv {
		goto W
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gw
	if gw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	w = b
	goto c
bi:
	j1 = m.Env.PyObject_GetAttr(m, ct, gG)
	a = m.M
	ac = j1
	goto bj
bk:
	gI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gI {
		goto a4
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gJ
	if gJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a4:
	j2 = m.G5
	if ac == j2 {
		ay = l0
		ae = b
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	gK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gK {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gK + 1
cE:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ax = m.Env.PyObject_VectorcallMethod(m, j4, b, int32(-2147483647), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a5:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	gO = 290
	if ax == gN {
		e = l0
		f = l1
		d = b
		g = cu
		h = gO
		goto a
	}
	gP = Fn8345(m, l0, ax, b+44)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gS
	if gP == 1 {
		goto bh
	}
	if gP != 0 {
		e = l0
		f = l1
		d = b
		g = gS
		h = gO
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gT {
		ay = l0
		ae = b
		goto i
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gU
	if gU != 0 {
		ay = l0
		ae = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	ay = l0
	ae = b
	goto i
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, ix, b, c2, bw, c3, bZ, c4, b0, c5, b1, c6, iy, iz, b2, c7 int32
	var b3, c8, b4, c9, bx, iA, iB, iC, iD, iE, da, db, b5, b6, iF, b7 int32
	var b8, ar, as, iG, iH, iI, iJ, dc, dd, by, aN, at, iK, iL, de, iM int32
	var b9, iN, aO, df, dg, iO, iP, iQ, dh, p, iR, iS, ca, cb, di, dj int32
	var dk, dl, aP, au, dm, dn, bz, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var iT, cc, iU, aQ, dx, dy, iV, iW, iX, dz, q, iY, iZ, cd, ce, dA int32
	var dB, dC, dD, aR, av, dE, dF, bA, dG, dH, dI, dJ, cf, dK, dL, dM int32
	var i0, cg, i1, aS, dN, dO, i2, i3, i4, dP, r, i5, dQ, i6, dR, i7 int32
	var i8, L, dS, bB, dT, dU, dV, i9, ch, ja, aT, dW, dX, jb, jc, jd int32
	var dY, s, je, dZ, jf, d0, jg, jh, T, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ji, ea, jj, ci, jk, aU, eb, ec, jl, jm, jn, ed, t, jo int32
	var ee, jp, ef, jq, jr, u, eg, eh, js, jt, cj, ck, ei, ej, ek, el int32
	var aw, U, em, en, ju, eo, jv, V, ep, bC, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, cl, jw, cm, jx, aV, eC, jy, eD, eE, jz int32
	var jA, jB, cn, jC, aW, co, eF, jD, jE, cp, N, jF, cq, W, jG, eG int32
	var cr, eH, cs, eI, jH, bD, h, i, eJ, jI, ct, jJ, aX, eK, eL, jK int32
	var jL, jM, eM, v, jN, eN, jO, eO, jP, jQ, g, eP, eQ, eR, eS, jR int32
	var cu, jS, aY, eT, eU, jT, jU, jV, eV, X, jW, jX, cv, cw, eW, eX int32
	var eY, eZ, ax, e0, Y, e1, jY, Z, e2, w, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, jZ, cx, j0, aZ, fc, fd, j1, j2, j3, fe, x, j4, ff int32
	var j5, fg, j6, j7, y, fh, fi, j8, j9, cy, cz, fj, fk, fl, fm, ay int32
	var a0, fn, fo, ka, kb, bE, fp, fq, fr, fs, ft, fu, fv, kc, cA, kd int32
	var a1, fw, fx, ke, kf, kg, fy, z, kh, fz, ki, fA, kj, kk, A, fB int32
	var fC, fD, kl, km, cB, cC, fE, fF, fG, fH, a2, az, fI, fJ, bF, fK int32
	var fL, fM, fN, fO, fP, fQ, kn, fR, ko, kp, fS, fT, a3, O, kq, kr int32
	var P, ks, fU, kt, fV, ku, kv, B, fW, fX, kw, kx, cD, cE, fY, fZ int32
	var f0, f1, a4, f2, cF, f3, bG, f4, f5, f6, f7, ky, kz, kA, kB, kC int32
	var kD, cG, cH, kE, kF, kG, kH, f8, kI, kJ, f9, ga, a5, bH, cI, cJ int32
	var gb, gc, a6, a7, gd, ge, aa, gf, gg, a8, kK, cK, gh, ab, Q, kL int32
	var gi, kM, kN, kO, kP, kQ, cL, gj, cM, gk, kR, gl, cN, gm, kS, kT int32
	var cO, cP, kU, bI, gn, bJ, gp, gq, gr, bK, gs, gt, gu, gv, gw, gx int32
	var gy, kV, cQ, kW, a9, gz, gA, kX, kY, kZ, gB, C, k0, gC, k1, gD int32
	var k2, k3, D, gE, gF, k4, k5, cR, cS, gG, gH, gI, gJ, aA, gK, ac int32
	var gL, k6, ad, gM, c, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var k7, cT, k8, ba, gY, gZ, k9, la, lb, g0, E, lc, g1, ld, g2, le int32
	var lf, j, g3, g4, lg, g5, lh, g6, li, lj, aB, cU, lk, ll, cV, cW int32
	var g7, g8, g9, ha, bb, hb, aC, hc, k, hd, he, hf, hg, hh, hi, lm int32
	var ln, lo, lp, hj, hk, hl, hm, hn, lq, lr, R, ls, ho, lt, hp, lu int32
	var lv, F, hq, hr, lw, lx, cX, cY, hs, ht, hu, hv, aD, bL, hw, hx int32
	var hy, ly, ae, hz, bM, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var af, hL, hM, hN, bc, bd, be, hO, hP, hQ, G, H, I, J, hR, bN int32
	var hS, hT, hU, hV, bf, hW, hX, ag, ah, ai, aj, ak, hY, hZ, h0, h1 int32
	var h2, h3, h4, cZ, bg, bh, bi, bj, bk, h5, h6, aE, aF, aG, aH, aI int32
	var aJ, bl, bm, bn, bo, bp, bq, br, h7, h8, al, am, an, ao, ap, aq int32
	var h9, ia, aK, aL, aM, S, bs, ib, ic, id, c0, bO, bP, bQ, bR, ie int32
	var ig, d, e, ih, l, n, o, ii, ij, K, f, bS, ik, il, bT, im int32
	var in, bU, io, ip, bt, bV, lz, lA, lB, bW, iq, ir, bX, is, it, bY int32
	var iu, iv, iw, bu, bv int32
	var lC, lD int64
	_, _ = iC, lB
	c1 = 0
	ix = m.G0
	b = ix - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	c2 = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lD
	if l3 == c1 {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto j
	}
	if bw == 0 {
		goto Q
	}
	c3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bj
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto bk
	default:
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx + 21920
	iA = m.G12
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, bx+104287, b)
	a = m.M
k:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bX == 0 {
		goto r
	}
	is = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < is {
		goto r
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = it
	if it != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
r:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bY == 0 {
		goto s
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iu {
		goto s
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iv
	if iv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
s:
	iw = m.G1
	Fn9652(m, iw+11676, 309, iw+2501)
	a = m.M
	bu = 0
	bv = b
l:
	m.G0 = bv + 128
	return bu
j:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bW == 0 {
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iq {
		goto k
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ir
	if ir != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bV + 11685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV + 21920
	lz = m.G12
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_Format(m, lA, bV+104287, b+32)
	a = m.M
	goto j
bm:
	bt = as + 2
	goto h
bn:
	bt = as + 3
	goto h
bo:
	bt = l2 + b6
	goto h
m:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	iK = m.G5
	iL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[140])))
	if aN != iK {
		goto bp
	}
	iM = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[141])))
	iN = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, de, b9, iN)
	a = m.M
	if aO == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		p = aO
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
	p = aO
T:
	iR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iS = m.G21
	if iR == iS {
		goto br
	}
	aP = p
	au = 0
	dm = b + 84
	dn = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	bz = Fn9646(m, aP, dm, dn)
	a = m.M
	if au == 0 {
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto t
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	dq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
U:
	if bz == 0 {
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
V:
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		K = du
		f = b
		goto i
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	K = dw
	f = b
i:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if bS == 0 {
		goto v
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ik {
		goto v
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = il
	if il != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bT == 0 {
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < im {
		goto w
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = in
	if in != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bU == 0 {
		bu = K
		bv = f
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < io {
		bu = K
		bv = f
		goto l
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ip
	if ip != 0 {
		bu = K
		bv = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	bu = K
	bv = f
	goto l
W:
	da = 3
	db = l2 & da
	if db == da {
		b8 = l2
		goto bt
	}
	b5 = b + 64 + l2<<2
	b6 = 0
bu:
	iF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iF == 0 {
		goto bo
	}
	b7 = b6 + 1
	if db^b7 != 3 {
		b5 = b5 + 4
		b6 = b7
		goto bu
	}
	b8 = l2 + b7
bt:
	if uint32(l2) < 3 {
		goto m
	}
	ar = b + 64 + b8<<2
	as = b8
bv:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if iG == 0 {
		bt = as
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if iH != 0 {
		goto bw
	}
	bt = as + 1
	goto h
bj:
	iD = m.G1
	iE = Fn9778(m, l3, c3, b+80, b+64, l2, bw, iD+11685)
	a = m.M
	if iE < 0 {
		goto j
	}
	goto W
Q:
	if l2 != 3 {
		goto bl
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c8 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c9 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	goto m
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	iy = m.G1
	iz = Fn9778(m, l3, c3, b+80, b+64, l2, bw, iy+11685)
	a = m.M
	if iz < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto W
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c5 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c5 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	goto R
bk:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c4 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	goto S
bw:
	iI = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if iI == 0 {
		goto bm
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if iJ == 0 {
		goto bn
	}
	dc = as + 4
	if dc != 3 {
		ar = ar + 16
		as = dc
		goto bv
	}
	goto m
b:
	if n == 0 {
		K = l
		f = o
		goto i
	}
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		K = l
		f = o
		goto i
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		K = l
		f = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	K = l
	f = o
	goto i
a:
	ih = m.G1
	Fn9652(m, ih+11676, d, ih+2501)
	a = m.M
	l = 0
	n = e
	o = b
	goto b
u:
	d = 314
	e = 0
	goto a
bp:
	iT = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[142])))
	iU = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, de, cc, iU)
	a = m.M
	if aQ == 0 {
		goto bD
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dx {
		q = aQ
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dx + 1
	q = aQ
X:
	iY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iZ = m.G21
	if iY == iZ {
		goto bE
	}
	aR = q
	av = 0
	dE = b + 84
	dF = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	bA = Fn9646(m, aR, dE, dF)
	a = m.M
	if av == 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dG {
		goto x
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dH
	if dH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		goto Y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	cf = 0
	if bA != 0 {
		goto bG
	}
	d = 316
	e = cf
	goto a
bq:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bH
	}
	iO = m.G16
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, dg, iP)
	a = m.M
	if iQ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dh = Fn9665(m, b9)
	a = m.M
	if dh == 0 {
		goto u
	}
	p = dh
	goto T
br:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	di = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < di {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = di + 1
bI:
	dj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dj {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dj + 1
bJ:
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	aP = ca
	au = cb
	dm = b + 80
	dn = 2
	goto bs
aa:
	d = 316
	e = 0
	goto a
bD:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bK
	}
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dy, iW)
	a = m.M
	if iX == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dz = Fn9665(m, cc)
	a = m.M
	if dz == 0 {
		goto aa
	}
	q = dz
	goto X
bE:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dA + 1
bL:
	dB = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dB {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dB + 1
bM:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto ab
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	aR = cd
	av = ce
	dE = b + 80
	dF = 2
	goto bF
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dK {
		goto ac
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dL
	if dL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ac:
	dM = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[140])))
	cg = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[143])))
	i1 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, i0, cg, i1)
	a = m.M
	if aS == 0 {
		goto bN
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dN {
		r = aS
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dN + 1
	r = aS
ad:
	i5 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[144])))
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if dR == 0 {
		goto bO
	}
	i7 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, r, dQ)
	a = m.M
	L = i7
bP:
	dS = 317
	bB = 0
	if L == bB {
		h3 = r
		h4 = dS
		goto ae
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	dV = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[140])))
	ch = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[143])))
	ja = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, i9, ch, ja)
	a = m.M
	if aT == 0 {
		goto bQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		s = aT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dW + 1
	s = aT
ag:
	je = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[145])))
	jf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if d0 == 0 {
		goto bR
	}
	jg = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, s, dZ)
	a = m.M
	T = jg
bS:
	if T != 0 {
		goto bT
	}
	d1 = 0
	bg = s
	bh = d1
	bi = L
	bj = d1
	bk = dS
ah:
	h5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h5 {
		aE = bh
		aF = bi
		aG = b
		aH = bj
		aI = bk
		aJ = bB
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h6
	if h6 != 0 {
		aE = bh
		aF = bi
		aG = b
		aH = bj
		aI = bk
		aJ = bB
		goto n
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aE = bh
	aF = bi
	aG = b
	aH = bj
	aI = bk
	aJ = bB
n:
	if aF != 0 {
		goto bU
	}
	aK = aE
	aL = aG
	aM = aH
	S = aJ
	bs = aI
o:
	if S == 0 {
		goto y
	}
	ib = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ib {
		goto y
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ic
	if ic != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	id = m.G1
	Fn9652(m, id+11676, bs, id+2501)
	a = m.M
	c0 = 0
	if aM == c0 {
		l = c0
		n = aK
		o = aL
		goto b
	}
	bO = c0
	bP = aK
	bQ = aL
	bR = aM
bV:
	ie = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ie {
		l = bO
		n = bP
		o = bQ
		goto b
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ig
	if ig != 0 {
		l = bO
		n = bP
		o = bQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	l = bO
	n = bP
	o = bQ
	goto b
bN:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto ai
	}
	i2 = m.G16
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_GivenExceptionMatches(m, dO, i3)
	a = m.M
	if i4 != 0 {
		goto bW
	}
	d = 317
	e = cf
	goto a
ai:
	dP = Fn9665(m, cg)
	a = m.M
	if dP != 0 {
		r = dP
		goto ad
	}
	d = 317
	e = cf
	goto a
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bO:
	i8 = m.Env.PyObject_GetAttr(m, r, dQ)
	a = m.M
	L = i8
	goto bP
p:
	if an == 0 {
		aK = al
		aL = am
		aM = ao
		S = ap
		bs = aq
		goto o
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h9 {
		aK = al
		aL = am
		aM = ao
		S = ap
		bs = aq
		goto o
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ia
	if ia != 0 {
		aK = al
		aL = am
		aM = ao
		S = ap
		bs = aq
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aK = al
	aL = am
	aM = ao
	S = ap
	bs = aq
	goto o
z:
	h7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h7 {
		al = bl
		am = bn
		an = bo
		ao = bp
		ap = bq
		aq = br
		goto p
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = h8
	if h8 != 0 {
		al = bl
		am = bn
		an = bo
		ao = bp
		ap = bq
		aq = br
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	al = bl
	am = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	goto p
ae:
	cZ = 0
	bg = h3
	bh = cZ
	bi = cZ
	bj = cZ
	bk = h4
	goto ah
aj:
	h2 = 0
	bl = h2
	bm = L
	bn = b
	bo = hZ
	bp = h2
	bq = h0
	br = h1
	goto z
ak:
	hY = 0
	hZ = hY
	h0 = hY
	h1 = 317
	goto aj
bQ:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bX
	}
	jb = m.G16
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, dX, jc)
	a = m.M
	if jd == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dY = Fn9665(m, ch)
	a = m.M
	if dY == 0 {
		goto ak
	}
	s = dY
	goto ag
bR:
	jh = m.Env.PyObject_GetAttr(m, s, dZ)
	a = m.M
	T = jh
	goto bS
bT:
	d2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	d4 = 0
	d5 = m.Env.PySequence_Contains(m, T, L)
	a = m.M
	if !(d4 <= d5) {
		hZ = T
		h0 = d4
		h1 = 317
		goto aj
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d6 {
		goto am
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d7
	if d7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	ji = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[140])))
	if d5 != 1 {
		goto bY
	}
	jj = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[143])))
	jk = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ea, ci, jk)
	a = m.M
	if aU == 0 {
		goto bZ
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eb {
		t = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eb + 1
	t = aU
ao:
	jo = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[144])))
	jp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if ef == 0 {
		goto b0
	}
	jq = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, t, ee)
	a = m.M
	u = jq
b1:
	if u != 0 {
		goto b2
	}
	h3 = t
	h4 = 318
	goto ae
ap:
	d = 318
	e = 0
	goto a
aq:
	d = 322
	e = 0
	goto a
c:
	if ag != 0 {
		bg = ag
		bh = ah
		bi = ai
		bj = aj
		bk = ak
		goto ah
	}
	aE = ah
	aF = ai
	aG = b
	aH = aj
	aI = ak
	aJ = 0
	goto n
d:
	hR = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = bD
	if bN == 0 {
		goto A
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hU {
		goto B
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hV
	if hV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bf = 0
	if i == bf {
		ag = G
		ah = bf
		ai = H
		aj = I
		ak = J
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hW {
		ag = G
		ah = bf
		ai = H
		aj = I
		ak = J
		goto c
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hX
	if hX != 0 {
		ag = G
		ah = bf
		ai = H
		aj = I
		ak = J
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ag = G
	ah = bf
	ai = H
	aj = I
	ak = J
	goto c
C:
	hQ = 0
	G = hQ
	H = cK
	I = hQ
	J = gh
	goto d
ar:
	d = 335
	e = 0
	goto a
D:
	hO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hO {
		d = bc
		e = bd
		goto a
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hP
	if hP != 0 {
		d = bc
		e = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	d = bc
	e = bd
	goto a
e:
	hL = m.G5
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < hM {
		l = hL
		n = af
		o = b
		goto b
	}
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = hM + 1
	l = hN
	n = af
	o = b
	goto b
as:
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
	af = hJ
	goto e
bY:
	jw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[146])))
	jx = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ea, cm, jx)
	a = m.M
	if aV == 0 {
		goto b3
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eC < 1073741824 {
		goto b4
	}
	jy = m.G5
	if aV != jy {
		goto E
	}
f:
	gy = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[140])))
	cQ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[143])))
	kW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cQ, kW)
	a = m.M
	if a9 == 0 {
		goto b5
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gz {
		C = a9
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gz + 1
	C = a9
at:
	k0 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[147])))
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if gD == 0 {
		goto b6
	}
	k2 = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, C, gC)
	a = m.M
	D = k2
b7:
	if D != 0 {
		goto b8
	}
	bc = 335
	bd = 0
	be = C
	goto D
bZ:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto b9
	}
	jl = m.G16
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, ec, jm)
	a = m.M
	if jn == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	ed = Fn9665(m, ci)
	a = m.M
	if ed == 0 {
		goto ap
	}
	t = ed
	goto ao
b0:
	jr = m.Env.PyObject_GetAttr(m, t, ee)
	a = m.M
	u = jr
	goto b1
b2:
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	js = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jt = m.G21
	if js == jt {
		goto ca
	}
	aw = u
	U = 0
	em = b + 80 | 4
	en = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	ju = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	eo = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jv
	V = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[149])))
	if V != 0 {
		goto cc
	}
	ex = U
	ey = aw
cd:
	ez = 0
	aE = ez
	aF = ex
	aG = b
	aH = ez
	aI = 318
	aJ = ey
	goto n
ca:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ei {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ei + 1
ce:
	ej = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ej {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ej + 1
cf:
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto av
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	aw = cj
	U = ck
	em = b + 80
	en = 3
	goto cb
cg:
	eA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eA {
		af = 0
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eB
	cl = 0
	if eB == cl {
		hJ = cl
		hK = bC
		goto as
	}
	af = cl
	goto e
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ep + 1
ch:
	bC = m.Env.PyObject_Vectorcall(m, aw, em, en, V)
	a = m.M
	if U == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < es {
		goto aw
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = et
	if et != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eu {
		goto ax
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ev
	if ev != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	if bC != 0 {
		goto cg
	}
	ew = 0
	ex = ew
	ey = ew
	goto cd
E:
	cp = b + 84
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(N)+92))
	cq = jF
ci:
	W = *(*int32)(unsafe.Add(a, uint32(cq)))
	if W == 0 {
		goto cj
	}
	jG = m.G5
	if W != jG {
		goto ck
	}
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if eG != 0 {
		cq = eG
		goto ci
	}
	cr = 0
	bD = cr
	h = cr
	i = cr
cl:
	eJ = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[140])))
	ct = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[143])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jI, ct, jJ)
	a = m.M
	if aX == 0 {
		goto cm
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eK {
		v = aX
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK + 1
	v = aX
ay:
	jN = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[150])))
	jO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eO == 0 {
		goto cn
	}
	jP = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, v, eN)
	a = m.M
	g = jP
co:
	if g != 0 {
		goto cp
	}
	eP = 0
	bH = v
	cI = eP
	cJ = eP
cq:
	gb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gb {
		goto az
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gc
	if gc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
az:
	if cI == 0 {
		aa = cJ
		goto G
	}
	a6 = cI
	a7 = cJ
aA:
	gd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gd {
		aa = a7
		goto G
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge
	if ge != 0 {
		aa = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aa = a7
G:
	if aa == 0 {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	kK = m.G55
	cK = 0
	gh = 324
	if a8 == cK {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(kK)))
	if ab != Q {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = 0
	bJ = a8
cs:
	gp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gp {
		goto H
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gq
	if gq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	gr = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = bD
	if bK == 0 {
		goto I
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gs {
		goto I
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gt
	if gt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto J
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		goto f
	}
	gw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gw {
		goto f
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gx
	if gx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
aB:
	if 1073741823 < co {
		goto aC
	}
	eF = co + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eF
	if eF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	jD = m.G5
	if aW != jD {
		goto E
	}
	goto f
b3:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto ct
	}
	jz = m.G16
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, eE, jA)
	a = m.M
	if jB == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	cn = Fn9665(m, cm)
	a = m.M
	if cn == 0 {
		goto aq
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cn)))
	aW = cn
	co = jC
	goto aB
b4:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eD
	aW = aV
	co = eD
	goto aB
aC:
	jE = m.G5
	if aW == jE {
		goto f
	}
	goto E
ck:
	eH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eH {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eH + 1
cu:
	cs = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eI {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eI + 1
cv:
	jH = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	bD = W
	h = cs
	i = jH
	goto cl
cm:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto cw
	}
	jK = m.G16
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, eL, jL)
	a = m.M
	if jM == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eM = Fn9665(m, ct)
	a = m.M
	if eM == 0 {
		goto g
	}
	v = eM
	goto ay
cn:
	jQ = m.Env.PyObject_GetAttr(m, v, eN)
	a = m.M
	g = jQ
	goto co
cp:
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto aD
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	eS = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[140])))
	cu = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[146])))
	jS = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cu, jS)
	a = m.M
	if aY == 0 {
		goto cx
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eT {
		X = aY
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eT + 1
	X = aY
aE:
	jW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jX = m.G21
	if jW == jX {
		goto cy
	}
	ax = g
	e0 = b + 80 | 4
	Y = 0
	e1 = -2147483646
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	jY = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[151])))
	if Z == 0 {
		bH = X
		cI = ax
		cJ = Y
		goto cq
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e2 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2 + 1
cA:
	w = m.Env.PyObject_Vectorcall(m, ax, e0, e1, Z)
	a = m.M
	if Y == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	e9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e9 {
		goto aH
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fa
	if fa != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	if w == 0 {
		goto g
	}
	fb = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[140])))
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[143])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cx, j0)
	a = m.M
	if aZ == 0 {
		goto cB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fc {
		x = aZ
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc + 1
	x = aZ
aI:
	j4 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[144])))
	j5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fg == 0 {
		goto cC
	}
	j6 = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, x, ff)
	a = m.M
	y = j6
cD:
	if y == 0 {
		fT = x
		goto aJ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	j8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j9 = m.G21
	if j8 == j9 {
		goto cE
	}
	ay = 0
	a0 = y
	fn = -2147483646
	fo = cp
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kb
	bE = Fn9646(m, a0, fo, fn)
	a = m.M
	if ay == 0 {
		goto L
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto L
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	fr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fr {
		goto aL
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fs
	if fs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aL:
	if bE == 0 {
		goto M
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aM:
	fv = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[140])))
	cA = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[143])))
	kd = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kc, cA, kd)
	a = m.M
	if a1 == 0 {
		goto cG
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fw {
		z = a1
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fw + 1
	z = a1
aN:
	kh = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[152])))
	ki = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fA == 0 {
		goto cH
	}
	kj = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, z, fz)
	a = m.M
	A = kj
cI:
	fB = 331
	if A != 0 {
		goto cJ
	}
	G = 0
	H = z
	I = w
	J = fB
	goto d
cx:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aO
	}
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, eU, jU)
	a = m.M
	if jV != 0 {
		goto cK
	}
	a6 = g
	a7 = 0
	goto aA
aO:
	eV = Fn9665(m, cu)
	a = m.M
	if eV != 0 {
		X = eV
		goto aE
	}
	a6 = g
	a7 = 0
	goto aA
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cy:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eW + 1
cL:
	eX = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eX {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eX + 1
cM:
	eY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	ax = cv
	e0 = b + 80
	Y = cw
	e1 = 3
	goto cz
aJ:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	Fn9627(m, fT)
	a = m.M
	Fn9799(m, a3, b+112, b+108, b+104)
	a = m.M
	Fn9653(m, a3, b+124, b+120, b+116)
	a = m.M
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[143])))
	P = Fn9644(m, kr)
	a = m.M
	if P == O {
		cH = O
		goto aQ
	}
	ks = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[152])))
	kt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fV == 0 {
		goto cN
	}
	ku = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, P, fU)
	a = m.M
	B = ku
cO:
	if B != 0 {
		goto cP
	}
	cH = P
aQ:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9654(m, a3, kE, kF, kG)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9627(m, kH)
	a = m.M
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f8
	kI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9627(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f8
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9627(m, kJ)
	a = m.M
	f9 = cH
	ga = 331
cQ:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	G = f9
	H = a5
	I = w
	J = ga
	goto d
M:
	fT = 0
	goto aJ
cB:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto cR
	}
	j1 = m.G16
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fd, j2)
	a = m.M
	if j3 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	fe = Fn9665(m, cx)
	a = m.M
	if fe == 0 {
		goto M
	}
	x = fe
	goto aI
cC:
	j7 = m.Env.PyObject_GetAttr(m, x, ff)
	a = m.M
	y = j7
	goto cD
cE:
	cy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fj {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fj + 1
cS:
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fk {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fk + 1
cT:
	fl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fl {
		goto aR
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fm
	if fm != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	ay = cz
	a0 = cy
	fn = 3
	fo = b + 80
	goto cF
aS:
	fS = 0
	G = fS
	H = fS
	I = w
	J = 331
	goto d
cG:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto cU
	}
	ke = m.G16
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, fx, kf)
	a = m.M
	if kg == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	fy = Fn9665(m, cA)
	a = m.M
	if fy == 0 {
		goto aS
	}
	z = fy
	goto aN
cH:
	kk = m.Env.PyObject_GetAttr(m, z, fz)
	a = m.M
	A = kk
	goto cI
cJ:
	fC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aT:
	kl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	km = m.G21
	if kl == km {
		goto cV
	}
	a2 = A
	az = 0
	fI = -2147483647
	fJ = cp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	bF = Fn9646(m, a2, fJ, fI)
	a = m.M
	if az == 0 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fK {
		goto N
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fL
	if fL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fM {
		goto aU
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fN
	if fN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aU:
	if bF != 0 {
		goto cX
	}
	fO = 0
	G = fO
	H = fO
	I = w
	J = fB
	goto d
cV:
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fE {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fE + 1
cY:
	fF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fF + 1
cZ:
	fG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fG {
		goto aV
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fH
	if fH != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	a2 = cB
	az = cC
	fI = 2
	fJ = b + 80
	goto cW
cX:
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto aW
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aW:
	kn = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < fR {
		goto c0
	}
	ko = m.G5
	*(*int32)(unsafe.Add(a, uint32(ko))) = fR + 1
c0:
	Fn9654(m, N, h, bD, i)
	a = m.M
	kp = m.G5
	bO = kp
	bP = 0
	bQ = b
	bR = w
	goto bV
cN:
	kv = m.Env.PyObject_GetAttr(m, P, fU)
	a = m.M
	B = kv
	goto cO
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fW {
		goto aX
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fX
	if fX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	kw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kx = m.G21
	if kw == kx {
		goto c1
	}
	a4 = B
	f2 = -2147483647
	cF = 0
	f3 = cp
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	bG = Fn9646(m, a4, f3, f2)
	a = m.M
	Fn9627(m, cF)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	if bG != 0 {
		goto c3
	}
	cH = 0
	goto aQ
c1:
	cD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fY + 1
c4:
	fZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fZ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fZ + 1
c5:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aZ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	a4 = cD
	f2 = 2
	cF = cE
	f3 = b + 80
	goto c2
c3:
	f6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f6 {
		goto a0
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7
	if f7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a0:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9654(m, a3, ky, kz, kA)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9687(m, a3, kB, kC, kD)
	a = m.M
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cG
	f9 = cG
	ga = 329
	goto cQ
cr:
	kL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kL)+84))
	if gi&67108864 == 0 {
		goto c6
	}
	kM = Fn9670(m, ab, Q)
	a = m.M
	cO = kM
a1:
	cP = 0
	if cO == cP {
		G = cP
		H = cK
		I = cP
		J = gh
		goto d
	}
	kU = *(*int32)(unsafe.Add(a, uint32(N)+88))
	bI = kU
a2:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = gn
	if bI == gn {
		goto H
	}
	bJ = bI
	goto cs
c6:
	kN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+84))
	if -1 < kO {
		goto q
	}
	if -1 < gi {
		goto q
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if kP&1073741824 == 0 {
		goto q
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if kQ&64 == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if cL == 0 {
		goto c7
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if gj < 1 {
		goto C
	}
	cM = cL + 16
	gk = gj
c8:
	kR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if kR == Q {
		bI = a8
		goto a2
	}
	gl = gk + -1
	if gl == 0 {
		goto C
	}
	cM = cM + 4
	gk = gl
	goto c8
q:
	kT = m.Env.PyErr_GivenExceptionMatches(m, ab, Q)
	a = m.M
	cO = kT
	goto a1
c7:
	cN = ab
c9:
	if cN == 0 {
		goto da
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	if gm != Q {
		cN = gm
		goto c9
	}
	bI = a8
	goto a2
da:
	kS = m.G18
	cO = base.B2i32(Q == kS)
	goto a1
b5:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto db
	}
	kX = m.G16
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, gA, kY)
	a = m.M
	if kZ == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	gB = Fn9665(m, cQ)
	a = m.M
	if gB == 0 {
		goto ar
	}
	C = gB
	goto at
b6:
	k3 = m.Env.PyObject_GetAttr(m, C, gC)
	a = m.M
	D = k3
	goto b7
b8:
	gE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gE {
		goto a3
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	if gF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a3:
	k4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	k5 = m.G21
	if k4 == k5 {
		goto dc
	}
	aA = D
	gK = b + 84
	ac = 0
	gL = -2147483647
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	k6 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[151])))
	if ad == 0 {
		gU = aA
		gV = ac
		goto de
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gM {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM + 1
df:
	c = m.Env.PyObject_Vectorcall(m, aA, gK, gL, ad)
	a = m.M
	if ac == 0 {
		goto O
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gN {
		goto O
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gO
	if gO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	gP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	gR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gR {
		goto a5
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gS
	if gS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	if c != 0 {
		goto dg
	}
	gT = 0
	gU = gT
	gV = gT
de:
	gW = 0
	ag = gU
	ah = gW
	ai = gV
	aj = gW
	ak = 335
	goto c
dc:
	cR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gG {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gG + 1
dh:
	gH = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gH + 1
di:
	gI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gI {
		goto a6
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gJ
	if gJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a6:
	aA = cR
	gK = b + 80
	ac = cS
	gL = 2
	goto dd
dg:
	gX = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[140])))
	cT = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[153])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cT, k8)
	a = m.M
	if ba == 0 {
		goto dj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		E = ba
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
	E = ba
a7:
	lc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[154])))
	ld = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if g2 == 0 {
		goto dk
	}
	le = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, E, g1)
	a = m.M
	j = le
dl:
	if j != 0 {
		goto dm
	}
	bc = 336
	bd = c
	be = E
	goto D
dj:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto a8
	}
	k9 = m.G16
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gZ, la)
	a = m.M
	if lb != 0 {
		goto dn
	}
	d = 336
	e = c
	goto a
a8:
	g0 = Fn9665(m, cT)
	a = m.M
	if g0 != 0 {
		E = g0
		goto a7
	}
	d = 336
	e = c
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dk:
	lf = m.Env.PyObject_GetAttr(m, E, g1)
	a = m.M
	j = lf
	goto dl
dm:
	g3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a9:
	lg = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[155])))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if g6 == 0 {
		goto do
	}
	li = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, c, g5)
	a = m.M
	aB = li
dp:
	if aB != 0 {
		goto dq
	}
	cU = 0
	bl = c
	bm = j
	bn = b
	bo = cU
	bp = cU
	bq = cU
	br = 336
	goto z
do:
	lj = m.Env.PyObject_GetAttr(m, c, g5)
	a = m.M
	aB = lj
	goto dp
dq:
	lk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ll = m.G21
	if lk == ll {
		goto dr
	}
	bb = j
	hb = b + 84
	aC = 0
	hc = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	k = Fn9646(m, bb, hb, hc)
	a = m.M
	if aC == 0 {
		goto P
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hd {
		goto P
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = he
	if he != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hf {
		goto ba
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hg
	if hg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ba:
	hh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hh {
		goto bb
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hi
	if hi != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bb:
	if k != 0 {
		goto dt
	}
	d = 336
	e = c
	goto a
dr:
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g7 + 1
du:
	g8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g8 + 1
dv:
	g9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g9 {
		goto bc
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ha
	if ha != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bc:
	bb = cV
	hb = b + 80
	aC = cW
	hc = 2
	goto ds
dt:
	lm = m.G9
	if k == lm {
		goto bd
	}
	ln = m.G10
	if k == ln {
		goto bd
	}
	lo = m.G5
	if k != lo {
		goto dw
	}
bd:
	lp = m.G9
	hl = base.B2i32(k == lp)
dx:
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hm {
		goto be
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	if hn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	if hl != 0 {
		af = c
		goto e
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[143])))
	R = Fn9644(m, lr)
	a = m.M
	if R != 0 {
		goto dy
	}
	d = 337
	e = c
	goto a
dw:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hj <= hk {
		hl = hk
		goto dx
	}
	al = c
	am = b
	an = k
	ao = 0
	ap = hj
	aq = 336
	goto p
dy:
	ls = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[144])))
	lt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if hp == 0 {
		goto dz
	}
	lu = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, R, ho)
	a = m.M
	F = lu
dA:
	if F != 0 {
		goto dB
	}
	bc = 337
	bd = c
	be = R
	goto D
dz:
	lv = m.Env.PyObject_GetAttr(m, R, ho)
	a = m.M
	F = lv
	goto dA
dB:
	hq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hq {
		goto bf
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hr
	if hr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	lw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lx = m.G21
	if lw == lx {
		goto dC
	}
	aD = F
	bL = 0
	hw = b + 80 | 4
	hx = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	hy = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ly
	ae = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[151])))
	if ae == 0 {
		hF = aD
		hG = bL
		goto dE
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hz {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hz + 1
dF:
	bM = m.Env.PyObject_Vectorcall(m, aD, hw, hx, ae)
	a = m.M
	Fn9627(m, bL)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto bg
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hB
	if hB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bg:
	hC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hC {
		goto bh
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hD
	if hD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bh:
	if bM != 0 {
		goto dG
	}
	hE = 0
	hF = hE
	hG = hE
dE:
	ag = hF
	ah = c
	ai = hG
	aj = 0
	ak = 337
	goto c
dC:
	cX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hs {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hs + 1
dH:
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ht {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ht + 1
dI:
	hu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hu {
		goto bi
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hv
	if hv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	aD = cX
	bL = cY
	hw = b + 80
	hx = 3
	goto dD
dG:
	hH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hH {
		af = c
		goto e
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hI
	if hI != 0 {
		af = c
		goto e
	}
	hJ = c
	hK = bM
	goto as
bU:
	bl = aE
	bm = aF
	bn = aG
	bo = 0
	bp = aH
	bq = aJ
	br = aI
	goto z
}
func Fn10301(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, hC, b, hD, ci, hE, cj, hF, hG, j, hH, hI, hJ, hK, ck, cl int32
	var cm, cn, bm, hL, hM, hN, hO, ax, co, cp, cq, hP, cr, hQ, cs, hR int32
	var hS, h, bn, ct, cu, hT, hU, n, cv, bo, cw, cx, cy, cz, hV, hW int32
	var hX, hY, cA, cB, cC, cD, aQ, hZ, h0, h1, h2, ay, cE, cF, cG, cH int32
	var cI, h3, bp, h4, az, cJ, cK, h5, h6, h7, bq, y, h8, cL, cM, G int32
	var h9, cN, cO, cP, f, cQ, ia, cR, cS, H, cT, cU, cV, aR, ib, I int32
	var cW, ic, aS, aT, cX, cY, cZ, c0, aA, aj, c1, c2, c3, aB, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, br, aU, id, bs, J, ie, de, bt int32
	var df, bu, dg, ig, K, L, N, dh, ih, bv, ii, aC, di, dj, ij, ik int32
	var il, dk, bw, dl, ak, im, dm, dn, do, dp, dq, dr, ds, dt, du, in int32
	var dv, io, dw, ip, iq, ir, dx, is, it, iu, iv, al, dy, dz, dA, dB int32
	var iw, ix, bx, dC, dD, iy, iz, by, aV, dE, bz, bA, bB, am, s, dF int32
	var dG, dH, dI, dJ, iA, iB, iC, iD, iE, bC, dK, dL, iF, bD, dM, iG int32
	var dN, iH, dO, iI, iJ, O, dP, dQ, iK, dR, iL, bE, iM, aD, dS, dT int32
	var iN, iO, iP, bF, P, iQ, dU, iR, dV, iS, iT, t, bG, dW, dX, iU int32
	var dY, iV, dZ, iW, iX, k, d0, d1, iY, iZ, i0, i1, d2, d3, d4, d5 int32
	var d6, d7, d8, i2, bH, i3, aE, d9, ea, i4, i5, i6, bI, eb, ec, i7 int32
	var bJ, i8, aF, ed, ee, i9, ja, jb, bK, Q, jc, ef, jd, eg, je, jf int32
	var o, eh, ei, ej, jg, jh, an, ao, ek, el, bL, em, en, aW, z, R int32
	var aX, eo, S, ep, eq, er, es, et, ji, eu, jj, ev, jk, jl, ew, ex int32
	var ey, T, jm, ez, jn, eA, jo, jp, p, bM, eB, eC, jq, jr, ap, aq int32
	var eD, eE, bN, eF, eG, aY, A, U, aZ, eH, V, eI, eJ, eK, eL, eM int32
	var js, eN, jt, eO, ju, jv, eP, eQ, eR, eS, a0, jw, bO, W, jx, eT int32
	var bP, eU, bQ, eV, jy, ar, u, v, eW, eX, jz, bR, jA, aG, eY, eZ int32
	var jB, jC, jD, e0, bS, e1, l, jE, e2, jF, e3, jG, jH, X, aH, jI int32
	var e4, jJ, e5, jK, jL, Y, jM, e6, jN, e7, jO, jP, Z, jQ, jR, a1 int32
	var a2, e8, e9, fa, fb, as, aa, fc, fd, jS, B, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, jT, aI, aJ, fs, ft, bT, fu int32
	var fv, fw, fx, fy, fz, fA, fB, jU, fC, jV, fD, jW, jX, i, fE, fF int32
	var fG, jY, jZ, aK, fH, bU, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, q int32
	var r, fR, a3, fS, fT, C, w, fU, a4, fV, fW, fX, a5, fY, fZ, f0 int32
	var f1, f2, f3, a6, f4, f5, f6, a7, f7, f8, f9, ga, j0, ab, D, j1 int32
	var gb, j2, j3, j4, j5, j6, bV, gc, bW, gd, j7, ge, bX, gf, j8, j9 int32
	var bY, a8, ka, bZ, kb, aL, gg, gh, kc, kd, ke, b0, E, kf, gi, gj int32
	var ac, kg, gk, gl, kh, ki, gm, g, gn, kj, gp, gq, ad, gr, gs, gt int32
	var a9, kk, ae, gu, kl, ba, bb, gv, gw, gx, gy, aM, at, gz, gA, gB int32
	var aN, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bc, km, b1, af, kn, gL int32
	var b2, gM, b3, gN, ko, ag, ah, ai, gO, kp, b4, kq, aO, gP, gQ, kr int32
	var ks, kt, gR, b5, gS, au, ku, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var kv, kw, bd, g2, g3, g4, g5, kx, ky, b6, g6, g7, b7, av, g8, b8 int32
	var b9, ca, aw, x, g9, ha, hb, hc, hd, kz, kA, kB, kC, kD, cb, he int32
	var hf, kE, cc, cd, kF, kG, kH, kI, ce, e, hg, be, hh, hi, hj, hk int32
	var hl, hm, c, bf, hn, ho, cf, cg, d, bg, hp, hq, aP, bh, hr, hs int32
	var bi, ht, hu, bj, hv, hw, bk, hx, hy, bl, hz, hA, hB, ch int32
	F = 0
	hC = m.G0
	b = hC - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	hD = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[156])))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cj == F {
		goto a2
	}
	hF = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, l0, ci)
	a = m.M
	j = hF
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j != 0 {
		goto a4
	}
	d = 1122
b:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bg == 0 {
		aP = d
		goto e
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hp {
		aP = d
		goto e
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hq
	if hq != 0 {
		aP = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aP = d
e:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bh == 0 {
		goto k
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hr {
		goto k
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hs
	if hs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bi == 0 {
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ht {
		goto l
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hu
	if hu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
l:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bj == 0 {
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hv {
		goto m
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hw
	if hw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk == 0 {
		goto n
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hx {
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hy
	if hy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bl == 0 {
		goto o
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hz {
		goto o
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hA
	if hA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	hB = m.G1
	Fn10080(m, hB+6704, aP, hB+2360)
	a = m.M
	ch = 0
V:
	m.G0 = b + 48
	return ch
a2:
	hG = m.Env.PyObject_GetAttr(m, l0, ci)
	a = m.M
	j = hG
	goto a3
a4:
	hH = m.G9
	if j == hH {
		goto W
	}
	hI = m.G10
	if j == hI {
		goto W
	}
	hJ = m.G5
	if j != hJ {
		goto a5
	}
W:
	hK = m.G9
	cl = base.B2i32(j == hK)
a6:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if cl != 0 {
		goto a7
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hM
	hN = m.G6
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	ax = Fn10092(m, hO, b+4, -2147483647)
	a = m.M
	Fn10064(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if ax != 0 {
		goto a8
	}
	aP = 1123
	goto e
p:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	d = cg
	goto b
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bf == 0 {
		d = c
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hn {
		d = c
		goto b
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ho
	if ho != 0 {
		d = c
		goto b
	}
	cf = bf
	cg = c
	goto p
a5:
	ck = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ck {
		cl = ck
		goto a6
	}
	c = 1122
	goto a
a7:
	hP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[158])))
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if cs == 0 {
		goto a9
	}
	hR = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, l0, cr)
	a = m.M
	h = hR
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	bn = 1125
	if h == 0 {
		c = bn
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ct + 1
bb:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	n = m.Env.PyObject_VectorcallMethod(m, hU, b, int32(-2147483647), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if cv < 1073741824 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
q:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	if n == cz {
		c = bn
		goto a
	}
	hV = m.G9
	if n == hV {
		goto Y
	}
	hW = m.G10
	if n == hW {
		goto Y
	}
	hX = m.G5
	if n != hX {
		goto bd
	}
Y:
	hY = m.G9
	cB = base.B2i32(n == hY)
be:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if cB == 0 {
		goto bf
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0
	h1 = m.G6
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ay = Fn10092(m, h2, b+4, -2147483647)
	a = m.M
	Fn10064(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	cE = 1126
	if ay == aQ {
		d = cE
		goto b
	}
	Fn10206(m, ay, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cF {
		d = cE
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cG
	cH = 1126
	if cG == 0 {
		cf = ay
		cg = cH
		goto p
	}
	d = cH
	goto b
a8:
	Fn10206(m, ax, 0)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ax)))
	if !(co <= 1073741823) {
		d = 1123
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cp
	cq = 1123
	if cp == 0 {
		cf = ax
		cg = cq
		goto p
	}
	d = cq
	goto b
a9:
	hS = m.Env.PyObject_GetAttr(m, l0, cr)
	a = m.M
	h = hS
	goto ba
bc:
	bo = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cx = bo
bh:
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto q
bg:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto q
	}
	cx = cw
	goto bh
bd:
	cA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cA < 0 {
		c = bn
		goto a
	}
	cB = cA
	goto be
bf:
	cI = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[161])))
	bp = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[162])))
	h4 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, h3, bp, h4)
	a = m.M
	if az == 0 {
		goto bi
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cJ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	y = az
bk:
	h8 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[163])))
	G = m.Env.X_PyType_Lookup(m, cL, cM)
	a = m.M
	if G == 0 {
		goto bl
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(h9)+136))
	if cN != 0 {
		goto bm
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		f = G
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + 1
	f = G
aa:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	ia = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[164])))
	H = m.Env.X_PyType_Lookup(m, cR, cS)
	a = m.M
	if H == cQ {
		goto bn
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+136))
	if cU != 0 {
		goto bo
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cV + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = H
	cW = cT
bq:
	ic = m.G21
	if cW == ic {
		goto br
	}
	aA = I
	aj = 0
	c1 = b + 4
	c2 = -2147483648
bs:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	aB = Fn10092(m, aA, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	if aj == c3 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ab:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	if aB == c8 {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	dd = 4
	br = b + dd
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bs = id
bt:
	J = *(*int32)(unsafe.Add(a, uint32(bs)))
	if J == 0 {
		goto bu
	}
	ie = m.G5
	if J != ie {
		goto bv
	}
bu:
	de = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if de != 0 {
		bs = de
		goto bt
	}
	bt = 0
	K = bt
	L = bt
	N = bt
bw:
	dh = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[161])))
	bv = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[165])))
	ii = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bv, ii)
	a = m.M
	if aC == 0 {
		goto bx
	}
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = di + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	ak = aC
bz:
	im = m.Env.PyObject_SetItem(m, ak, l0, l0)
	a = m.M
	if 0 <= im {
		goto bA
	}
	by = ak
ae:
	Fn10064(m, by)
	a = m.M
	aV = 0
	Fn10064(m, aV)
	a = m.M
	Fn10064(m, aV)
	a = m.M
	Fn10064(m, aV)
	a = m.M
	dE = m.G1
	Fn10080(m, dE+6704, 1129, dE+2360)
	a = m.M
	Fn10081(m, aU, b+44, b+36, b+32)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	am = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	if am == aV {
		goto t
	}
	s = Fn10093(m, f, am, 0)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	dH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dH {
		goto ag
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ag:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if s == dJ {
		goto t
	}
	iA = m.G9
	if s == iA {
		goto ah
	}
	iB = m.G10
	if s == iB {
		goto ah
	}
	iC = m.G5
	if s != iC {
		goto bB
	}
ah:
	iD = m.G9
	bC = base.B2i32(s == iD)
bC:
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if bC < 0 {
		goto t
	}
	if bC != 0 {
		goto bD
	}
	iF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, iF, bz, bA, bB)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD
t:
	Fn10082(m, aU, L, K, N)
	a = m.M
u:
	c = 1128
	goto a
bi:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto aj
	}
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, cK, h6)
	a = m.M
	if h7 != 0 {
		goto bE
	}
	d = 1128
	goto b
aj:
	bq = Fn10099(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	if bq != 0 {
		y = bq
		goto bk
	}
	d = 1128
	goto b
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
ak:
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	bO = jw
bF:
	W = *(*int32)(unsafe.Add(a, uint32(bO)))
	if W == 0 {
		goto bG
	}
	jx = m.G5
	if W != jx {
		goto bH
	}
bG:
	eT = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if eT != 0 {
		bO = eT
		goto bF
	}
	bP = 0
	ar = bP
	u = bP
	v = bP
bI:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eW
	eX = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[161])))
	bR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[166])))
	jA = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jz, bR, jA)
	a = m.M
	if aG == eW {
		goto bJ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	l = aG
bL:
	jE = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[167])))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if e3 == 0 {
		goto bM
	}
	jG = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, l0, e2)
	a = m.M
	X = jG
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	aH = 1142
	if X == 0 {
		q = l
		r = aH
		goto d
	}
	jI = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[168])))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if e5 == 0 {
		goto bO
	}
	jK = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	Y = jK
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	if Y != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	C = l
	w = 1142
f:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fU
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a4 == fU {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a5 == fX {
		goto w
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fY {
		goto w
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fZ
	if fZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0
	if C == f0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f3
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6 == f3 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a7 == f6 {
		goto z
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		goto z
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
z:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	j0 = m.G16
	if ga == f9 {
		e = w
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j0)))
	if ab == D {
		goto A
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(j1)+84))
	if gb&67108864 == 0 {
		goto bR
	}
	j2 = Fn10097(m, ab, D)
	a = m.M
	bY = j2
al:
	if bY == 0 {
		e = w
		goto c
	}
A:
	a8 = m.G1
	Fn10080(m, a8+6704, w, a8+2360)
	a = m.M
	Fn10081(m, a0, b+32, b+40, b+20)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[161])))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[162])))
	kb = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, ka, bZ, kb)
	a = m.M
	if aL == 0 {
		goto bS
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gg {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	E = aL
bU:
	kf = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[163])))
	ac = m.Env.X_PyType_Lookup(m, gi, gj)
	a = m.M
	if ac == 0 {
		goto bV
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kg)+136))
	if gk != 0 {
		goto bW
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gl {
		g = ac
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl + 1
	g = ac
am:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gn
	kj = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[164])))
	ad = m.Env.X_PyType_Lookup(m, gp, gq)
	a = m.M
	if ad == gn {
		goto bX
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+136))
	if gs != 0 {
		goto bY
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gt {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	ae = ad
	gu = gr
b0:
	kl = m.G21
	if gu == kl {
		goto b1
	}
	aM = ae
	at = 0
	gz = -2147483648
	gA = br
b2:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aN = Fn10092(m, aM, gA, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	if at == gB {
		goto B
	}
	gC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gC {
		goto B
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gD
	if gD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gE {
		goto an
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gF
	if gF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gG
	if aN == gG {
		goto C
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gH {
		goto ao
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gI
	if gI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gJ {
		goto ap
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gK
	if gK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	b1 = km
b3:
	af = *(*int32)(unsafe.Add(a, uint32(b1)))
	if af == 0 {
		goto b4
	}
	kn = m.G5
	if af != kn {
		goto b5
	}
b4:
	gL = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if gL != 0 {
		b1 = gL
		goto b3
	}
	b2 = 0
	ag = b2
	ah = b2
	ai = b2
b6:
	gO = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[161])))
	b4 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[165])))
	kq = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kp, b4, kq)
	a = m.M
	if aO == 0 {
		goto b7
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gP {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gP + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	au = aO
b9:
	ku = m.Env.PyObject_DelItem(m, au, l0)
	a = m.M
	if 0 <= ku {
		goto ca
	}
	b7 = au
aq:
	av = 0
	Fn10064(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	Fn10064(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	Fn10064(m, b7)
	a = m.M
	Fn10064(m, av)
	a = m.M
	g8 = m.G1
	Fn10080(m, g8+6704, 1146, g8+2360)
	a = m.M
	Fn10081(m, bc, b+24, b+28, b+44)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	if aw == av {
		goto D
	}
	x = Fn10093(m, g, aw, 0)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g9 {
		goto ar
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ha
	if ha != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hb {
		goto as
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hc
	if hc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hd
	if x == hd {
		goto D
	}
	kz = m.G9
	if x == kz {
		goto at
	}
	kA = m.G10
	if x == kA {
		goto at
	}
	kB = m.G5
	if x != kB {
		goto cb
	}
at:
	kC = m.G9
	cb = base.B2i32(x == kC)
cc:
	he = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < he {
		goto au
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hf
	if hf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	if cb < 0 {
		goto D
	}
	if cb != 0 {
		goto cd
	}
	kE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, kE, b8, b9, ca)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cc
D:
	Fn10082(m, bc, ag, ah, ai)
	a = m.M
	e = 1145
c:
	hg = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	be = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = ar
	if be == 0 {
		goto E
	}
	hh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hh {
		goto E
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hi
	if hi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	if u == 0 {
		goto F
	}
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto F
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if v == 0 {
		c = e
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hl {
		c = e
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hm
	if hm != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = e
	goto a
av:
	iQ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[169])))
	iR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dV == 0 {
		goto ce
	}
	iS = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, P, dU)
	a = m.M
	t = iS
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	bG = 1133
	if t == 0 {
		c = bG
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aw:
	iU = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[170])))
	iV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if dZ == 0 {
		goto cg
	}
	iW = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, t, dY)
	a = m.M
	k = iW
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		c = bG
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto ax
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	iY = m.G9
	if k == iY {
		goto ay
	}
	iZ = m.G10
	if k == iZ {
		goto ay
	}
	i0 = m.G5
	if k != i0 {
		goto ci
	}
ay:
	i1 = m.G9
	d3 = base.B2i32(k == i1)
cj:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d6
	if d3 == d6 {
		goto ck
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	d8 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[161])))
	bH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[171])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, i2, bH, i3)
	a = m.M
	if aE == d7 {
		goto cl
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = d9 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	T = aE
cn:
	jm = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[172])))
	jn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eA == 0 {
		goto co
	}
	jo = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, T, ez)
	a = m.M
	p = jo
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bM = 1135
	if p == 0 {
		c = bM
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jr = m.G21
	if jq == jr {
		goto cq
	}
	aY = -2147483648
	A = 0
	U = p
	aZ = br
G:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	V = Fn10092(m, U, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if A == eH {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eK {
		goto aB
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eM
	if V == eM {
		c = bM
		goto a
	}
	js = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[173])))
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jt)+76))
	if eO == 0 {
		goto cr
	}
	ju = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, l0, eN, V)
	a = m.M
	eP = ju
cs:
	if eP < 0 {
		c = bM
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eQ {
		goto g
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eR
	if eR != 0 {
		goto g
	}
	eS = V
ct:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ak
h:
	iG = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[173])))
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dO == 0 {
		goto cu
	}
	iI = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, l0, dN)
	a = m.M
	O = iI
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O != 0 {
		goto cw
	}
	c = 1131
	goto a
bl:
	iy = m.G4
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	m.Env.PyErr_SetObject(m, iz, cM)
	a = m.M
	goto u
bm:
	cP = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, G, y, cL)
	a = m.M
	if cP == 0 {
		goto u
	}
	f = cP
	goto aa
s:
	bx = 1128
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		c = bx
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		c = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bx
	goto a
bn:
	iw = m.G4
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetObject(m, ix, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto s
bo:
	aR = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, H, y, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	if aR == 0 {
		goto s
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	I = aR
	cW = ib
	goto bq
br:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cX + 1
cx:
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cY {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cY + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto aC
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	aA = aT
	aj = aS
	c1 = b
	c2 = 1
	goto bs
bv:
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = df + 1
cz:
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
cA:
	ig = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	L = bu
	N = ig
	goto bw
bx:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto aD
	}
	ij = m.G16
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dj, ik)
	a = m.M
	if il != 0 {
		goto cB
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	by = dk
	goto ae
aD:
	bw = Fn10099(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw
	dl = 0
	if bw == dl {
		by = dl
		goto ae
	}
	ak = bw
	goto bz
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bA:
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto aE
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	if L == do {
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dp {
		goto I
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dq
	if dq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	if K == 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if N == 0 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = du
	if du != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	in = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[174])))
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(io)+64))
	if dw != 0 {
		goto cC
	}
	ip = m.Env.PyObject_Call(m, f, dv, int32(0))
	a = m.M
	al = ip
aF:
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dy {
		goto aG
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if al == 0 {
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dA {
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dB
	if dB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto h
cC:
	iq = m.G1
	ir = m.Env.Py_EnterRecursiveCall(m, iq+11065)
	a = m.M
	if ir != 0 {
		goto aH
	}
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, f, dv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dx != 0 {
		al = dx
		goto aF
	}
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto aH
	}
	it = m.G1
	iu = m.G19
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.Env.PyErr_SetString(m, iv, it+43629)
	a = m.M
aH:
	al = 0
	goto aF
bD:
	Fn10064(m, bz)
	a = m.M
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dM
	Fn10064(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dM
	Fn10064(m, bB)
	a = m.M
	Fn10082(m, aU, L, K, N)
	a = m.M
	goto h
bB:
	iE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bC = iE
	goto bC
cu:
	iJ = m.Env.PyObject_GetAttr(m, l0, dN)
	a = m.M
	O = iJ
	goto cv
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dP {
		goto aI
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ
	if dQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	iK = m.G5
	if O != iK {
		goto ak
	}
	dR = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[161])))
	bE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[175])))
	iM = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bE, iM)
	a = m.M
	if aD == 0 {
		goto cD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dS {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dS + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	P = aD
	goto av
cD:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aJ
	}
	iN = m.G16
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, dT, iO)
	a = m.M
	if iP != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	c = 1133
	goto a
aJ:
	bF = Fn10099(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	if bF != 0 {
		P = bF
		goto av
	}
	c = 1133
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	iT = m.Env.PyObject_GetAttr(m, P, dU)
	a = m.M
	t = iT
	goto cf
cg:
	iX = m.Env.PyObject_GetAttr(m, t, dY)
	a = m.M
	k = iX
	goto ch
ci:
	d2 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if d2 < 0 {
		c = bG
		goto a
	}
	d3 = d2
	goto cj
ck:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eb
	ec = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[161])))
	bJ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[171])))
	i8 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i7, bJ, i8)
	a = m.M
	if aF == eb {
		goto cG
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ed + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	Q = aF
cI:
	jc = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[176])))
	jd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eg == 0 {
		goto cJ
	}
	je = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, Q, ef)
	a = m.M
	o = je
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	eh = 1138
	if o == 0 {
		d = eh
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jh = m.G21
	if jg == jh {
		goto cL
	}
	aW = -2147483648
	z = 0
	R = o
	aX = br
L:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	S = Fn10092(m, R, aX, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	if z == eo {
		goto M
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < er {
		goto aL
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = es
	if es != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = et
	if S == et {
		d = eh
		goto b
	}
	ji = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[173])))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jj)+76))
	if ev == 0 {
		goto cM
	}
	jk = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, l0, eu, S)
	a = m.M
	ew = jk
cN:
	if 0 <= ew {
		goto cO
	}
	c = 1138
	goto a
cl:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto aM
	}
	i4 = m.G16
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, ea, i5)
	a = m.M
	if i6 != 0 {
		goto cP
	}
	d = 1135
	goto b
aM:
	bI = Fn10099(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bI != 0 {
		T = bI
		goto cn
	}
	d = 1135
	goto b
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cG:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto aN
	}
	i9 = m.G16
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, ee, ja)
	a = m.M
	if jb != 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = 1138
	goto a
aN:
	bK = Fn10099(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	if bK != 0 {
		Q = bK
		goto cI
	}
	c = 1138
	goto a
cQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cJ:
	jf = m.Env.PyObject_GetAttr(m, Q, ef)
	a = m.M
	o = jf
	goto cK
cL:
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ek + 1
cR:
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < el {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = el + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	bL = 1
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		aW = bL
		z = an
		R = ao
		aX = b
		goto L
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		aW = bL
		z = an
		R = ao
		aX = b
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aW = bL
	z = an
	R = ao
	aX = b
	goto L
cM:
	jl = m.Env.PyObject_SetAttr(m, l0, eu, S)
	a = m.M
	ew = jl
	goto cN
cO:
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto g
	}
	eS = S
	goto ct
co:
	jp = m.Env.PyObject_GetAttr(m, T, ez)
	a = m.M
	p = jp
	goto cp
cq:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eD + 1
cT:
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eE + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	bN = 1
	eF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eF {
		aY = bN
		A = ap
		U = aq
		aZ = b
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eG
	if eG != 0 {
		aY = bN
		A = ap
		U = aq
		aZ = b
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aY = bN
	A = ap
	U = aq
	aZ = b
	goto G
cr:
	jv = m.Env.PyObject_SetAttr(m, l0, eN, V)
	a = m.M
	eP = jv
	goto cs
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eU + 1
cV:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eV {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eV + 1
cW:
	jy = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	ar = W
	u = bQ
	v = jy
	goto bI
d:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fR
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a3 == fR {
		C = q
		w = r
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fS {
		C = q
		w = r
		goto f
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fT
	if fT != 0 {
		C = q
		w = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	C = q
	w = r
	goto f
bJ:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aO
	}
	jB = m.G16
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eZ, jC)
	a = m.M
	if jD != 0 {
		goto cX
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = e0
cY:
	q = e1
	r = 1142
	goto d
aO:
	bS = Fn10099(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bS
	if bS != 0 {
		l = bS
		goto bL
	}
	e1 = 0
	goto cY
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bM:
	jH = m.Env.PyObject_GetAttr(m, l0, e2)
	a = m.M
	X = jH
	goto bN
bO:
	jL = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	Y = jL
	goto bP
bQ:
	jM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[177])))
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if e7 == 0 {
		goto cZ
	}
	jO = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, l0, e6)
	a = m.M
	Z = jO
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	if Z != 0 {
		goto c1
	}
	q = l
	r = 1143
	goto d
cZ:
	jP = m.Env.PyObject_GetAttr(m, l0, e6)
	a = m.M
	Z = jP
	goto c0
c1:
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G21
	if jQ == jR {
		goto c2
	}
	as = l
	aa = 0
	fc = b | dd
	fd = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	jS = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if B == 0 {
		aI = as
		aJ = aa
		goto c4
	}
	fe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fe {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fe + 1
c5:
	ff = m.Env.PyObject_Vectorcall(m, as, fc, fd, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ff
	if aa == 0 {
		goto N
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto N
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fi {
		goto aP
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fj
	if fj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fk {
		goto aQ
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fl
	if fl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto aR
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fo {
		goto aS
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fp
	if fp != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ff != 0 {
		goto c6
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aI = 0
	aJ = jT
c4:
	if aJ == 0 {
		q = aI
		r = aH
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fs {
		q = aI
		r = aH
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ft
	if ft != 0 {
		q = aI
		r = aH
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	q = aI
	r = aH
	goto d
c2:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e8 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e8 + 1
c7:
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = e9 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto aU
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	as = a2
	aa = a1
	fc = b
	fd = 2
	goto c3
c6:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fu {
		goto aV
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fv
	if fv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aV:
	if u == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fw {
		goto O
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fx
	if fx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if ar == 0 {
		goto P
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fy {
		goto P
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fz
	if fz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	if v == 0 {
		goto Q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fA {
		goto Q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fB
	if fB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	jU = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[158])))
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fD == 0 {
		goto c9
	}
	jW = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, l0, fC)
	a = m.M
	i = jW
da:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	fE = 1148
	if i == 0 {
		c = fE
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fF {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fF + 1
db:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aK = m.Env.PyObject_VectorcallMethod(m, jZ, b, int32(-2147483647), fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	fH = *(*int32)(unsafe.Add(a, uint32(i)))
	if fH < 1073741824 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
R:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fL
	if aK == fL {
		c = fE
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fM {
		goto aW
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fN
	if fN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aW:
	fO = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < fP {
		ch = fO
		goto V
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fP + 1
	ch = fQ
	goto V
c9:
	jX = m.Env.PyObject_GetAttr(m, l0, fC)
	a = m.M
	i = jX
	goto da
dc:
	bU = fH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fJ = bU
de:
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fK
	if fK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto R
dd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fI {
		goto R
	}
	fJ = fI
	goto de
bR:
	j3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+84))
	if -1 < j4 {
		goto i
	}
	if -1 < gb {
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if j5&1073741824 == 0 {
		goto i
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if j6&64 == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if bV == 0 {
		goto df
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if gc < 1 {
		e = w
		goto c
	}
	bW = bV + 16
	gd = gc
dg:
	j7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if j7 == D {
		goto A
	}
	ge = gd + -1
	if ge == 0 {
		e = w
		goto c
	}
	bW = bW + 4
	gd = ge
	goto dg
i:
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ab, D)
	a = m.M
	bY = j9
	goto al
df:
	bX = ab
dh:
	if bX == 0 {
		goto di
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bX)+128))
	if gf != D {
		bX = gf
		goto dh
	}
	goto A
di:
	j8 = m.G18
	bY = base.B2i32(D == j8)
	goto al
bS:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto aX
	}
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, gh, kd)
	a = m.M
	if ke != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = 1145
	goto c
aX:
	b0 = Fn10099(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b0
	if b0 != 0 {
		E = b0
		goto bU
	}
	e = 1145
	goto c
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bW:
	gm = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, ac, E, gi)
	a = m.M
	if gm != 0 {
		g = gm
		goto am
	}
	e = 1145
	goto c
bV:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, gj)
	a = m.M
	e = 1145
	goto c
j:
	kF = m.Env.PyThreadState_Get(m)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10170(m, kF, kG, kH, kI)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce
	e = 1147
	goto c
C:
	b6 = 1145
	g6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g6 {
		e = b6
		goto c
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g7
	if g7 != 0 {
		e = b6
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = b6
	goto c
bX:
	kx = m.G4
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetObject(m, ky, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto C
bY:
	a9 = m.T0[gs].(func(*base.Module, int32, int32, int32) int32)(m, ad, E, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	if a9 == 0 {
		goto C
	}
	kk = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ae = a9
	gu = kk
	goto b0
b1:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gv {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gv + 1
dk:
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gw + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto aY
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aY:
	aM = bb
	at = ba
	gz = 1
	gA = b
	goto b2
b5:
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gM + 1
dm:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gN + 1
dn:
	ko = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ag = b3
	ah = af
	ai = ko
	goto b6
b7:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto aZ
	}
	kr = m.G16
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, gQ, ks)
	a = m.M
	if kt != 0 {
		goto do
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gR
	b7 = gR
	goto aq
aZ:
	b5 = Fn10099(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	gS = 0
	if b5 == gS {
		b7 = gS
		goto aq
	}
	au = b5
	goto b9
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
ca:
	gT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gT {
		goto a0
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gU
	if gU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a0:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gV
	if ag == gV {
		goto S
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gW {
		goto S
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gX
	if gX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
S:
	if ah == 0 {
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gZ
	if gZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
T:
	if ai == 0 {
		goto U
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g0 {
		goto U
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g1
	if g1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[174])))
	bd = Fn10093(m, g, kw, 0)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g2 {
		goto a1
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g3
	if g3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a1:
	if bd == 0 {
		e = 1145
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g4 {
		goto j
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g5
	if g5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto j
cd:
	Fn10064(m, b8)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cd
	Fn10064(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	Fn10064(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	Fn10082(m, bc, ag, ah, ai)
	a = m.M
	goto j
cb:
	kD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	cb = kD
	goto cc
}
