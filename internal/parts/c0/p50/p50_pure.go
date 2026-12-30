//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p49"
	"unsafe"
)

func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, ir, b, dH, ck, cl, dI, cm, dJ, cn, dK, co, is, it, dL, iu int32
	var dM, iv, dN, a6, iw, cp, ix, a7, dO, cq, cr, dP, cs, dQ, iy, dR int32
	var iz, dS, aq, iA, dT, dU, iB, iC, iD, F, z, dV, j, dW, iE, dX int32
	var iF, ct, iG, ar, dY, dZ, iH, iI, iJ, iK, iL, d0, A, iM, iN, cu int32
	var cv, d1, d2, d3, d4, U, d5, as, d6, d7, a8, d8, d9, ea, eb, iO int32
	var iP, ec, iQ, ed, iR, c, ee, iS, cw, iT, at, ef, eg, iU, iV, iW int32
	var eh, B, iX, iY, cx, cy, ei, ej, ek, el, V, H, em, en, iZ, i0 int32
	var I, eo, d, ep, eq, er, es, et, eu, ev, ew, ex, W, ey, ez, eA int32
	var cz, i1, i2, w, eB, eC, eD, i3, i4, i5, i6, eE, eF, eG, eH, eI int32
	var eJ, cA, i7, i8, x, eK, eL, eM, i9, ja, jb, jc, eN, eO, eP, eQ int32
	var eR, eS, eT, jd, cB, je, au, eU, eV, jf, jg, jh, eW, X, ji, jj int32
	var eX, eY, eZ, e0, e1, e2, jk, e3, jl, e4, jm, jn, J, av, jo, e5 int32
	var jp, e6, jq, jr, Y, cC, js, jt, i, e7, e8, e9, fa, fb, fc, fd int32
	var ju, jv, fe, ff, a9, fg, jw, fh, cD, fi, fj, aw, jx, jy, jz, jA int32
	var cE, fk, fl, fm, jB, jC, jD, ba, fn, cF, fo, fp, fq, cG, ax, ay int32
	var fr, fs, q, ft, fu, fv, jE, cH, K, az, fw, jF, jG, fx, fy, fz int32
	var fA, fB, r, s, C, t, fC, fD, bb, cI, jH, jI, jJ, fE, fF, jK int32
	var jL, p, bc, fG, jM, jN, fH, fI, fJ, bd, cJ, jO, fK, fL, cK, cL int32
	var cM, cN, fM, jP, cO, be, bf, bg, fN, l, bh, aA, fO, L, N, O int32
	var jQ, jR, fP, jS, cP, fQ, cQ, fR, fS, cR, cS, fT, fU, jT, jU, jV int32
	var cT, fV, fW, jW, jX, P, fX, fY, jY, jZ, v, fZ, j0, h, f0, j1 int32
	var f1, j2, j3, j4, j5, cU, j6, j7, j8, j9, f2, f3, f4, f5, Q, f6 int32
	var ka, cV, f7, kb, kc, D, kd, ke, cW, cX, f8, f9, ga, gb, gc, cY int32
	var aB, gd, kf, ge, gf, gg, gh, gi, gj, k, gk, gl, kg, kh, gm, gn int32
	var bi, gp, ki, gq, cZ, gr, gs, aC, kj, kk, kl, km, c0, gt, gu, kn int32
	var ko, kp, bj, gv, c1, gw, gx, gy, c2, aD, aE, gz, gA, u, gB, gC int32
	var kq, c3, R, aF, gD, kr, ks, gE, gF, gG, gH, gI, n, o, gJ, gK int32
	var gL, gM, kt, ku, gN, gO, e, kv, kw, gP, gQ, f, kx, ky, gR, kz int32
	var gS, gT, gU, kA, gV, gW, kB, kC, gX, kD, gY, gZ, kE, kF, g0, g1 int32
	var kG, g2, kH, g3, kI, g4, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, g, c4, g5, g6, g7, g8, g9, kU, kV, ha, hb, hc, c5, kW, c6 int32
	var bk, hd, E, kX, c7, kY, c8, he, hf, bl, hg, c9, bm, bn, bo, bp int32
	var aG, hh, hi, hj, kZ, hk, hl, k0, k1, k2, hm, hn, ho, bq, hp, da int32
	var db, dc, dd, Z, aa, ab, ac, ad, ae, af, hq, hr, hs, k3, ht, hu int32
	var k4, k5, k6, aH, br, de, df, dg, dh, di, dj, dk, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, ag, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, hG, hH, bs, hI, hJ, hK, hL, hM, hN, hO, hP, du, dv, hQ, dw int32
	var dx, dy, dz, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, hR, hS, ah, ai, aj, G, ak, al, am int32
	var an, ao, hT, hU, bD, bE, bF, bG, bH, bI, bJ, bK, hV, hW, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var hX, hY, bU, bV, bW, bX, bY, bZ, b0, S, hZ, h0, dA, dB, dC, b1 int32
	var b2, b3, b4, b5, b6, b7, h1, dD, dE, dF, dG, a1, a2, a3, h2, h3 int32
	var h4, h5, h6, h7, b8, b9, ca, cb, h8, h9, T, ap, y, ia, ib, cc int32
	var ic, id, cd, ie, ig, ce, ih, ii, ij, cf, k7, k8, k9, cg, ik, il int32
	var ch, im, in, ci, io, ip, iq, a4, a5 int32
	var la, lb int64
	_, _, _, _, _, _, _, _, _, _, _ = iA, iD, jA, jD, j5, km, kp, kR, k2, k6, k9
	cj = 0
	ir = m.G0
	b = ir - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dH = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lb
	if l3 == cj {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck < 0 {
		goto o
	}
	if ck == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 31230
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 24710
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 5792
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	if l2 < 2 {
		goto be
	}
	dU = 3
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	iB = m.G10
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aq+98279, b)
	a = m.M
e:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
q:
	iq = m.G1
	Fn393(m, iq+31211, 3475, iq+1936)
	a = m.M
	a4 = 0
	a5 = b
f:
	m.G0 = a5 + 224
	return a4
o:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ik {
		goto e
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = il
	if il != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 31230
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 24710
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+98279, b+160)
	a = m.M
	goto o
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dV + 1
bg:
	j = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dW + 1
bh:
	iE = m.G5
	if F != iE {
		c = F
		goto r
	}
	dX = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[2])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[3])))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ct, iG)
	a = m.M
	if ar == 0 {
		goto bi
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		A = ar
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY + 1
	A = ar
U:
	iM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iN = m.G43
	if iM == iN {
		goto bj
	}
	U = 0
	d5 = b + 212
	as = A
	d6 = -2147483648
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	a8 = Fn404(m, as, d5, d6)
	a = m.M
	if U == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	iO = m.G5
	if a8 == 0 {
		dB = iO
		goto t
	}
	iP = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < ec {
		c = a8
		goto r
	}
	iQ = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ed
	if ed != 0 {
		c = a8
		goto r
	}
	iR = m.G5
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	c = a8
r:
	ee = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[4])))
	iT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, cw, iT)
	a = m.M
	if at == 0 {
		goto bl
	}
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		B = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ef + 1
	B = at
W:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iY = m.G43
	if iX == iY {
		goto bm
	}
	V = B
	H = 0
	em = b + 212
	en = -2147483647
bn:
	iZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H
	i0 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[5])))
	if I == 0 {
		ew = V
		ex = H
		goto bo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eo + 1
bp:
	d = m.Env.PyObject_Vectorcall(m, V, em, en, I)
	a = m.M
	if H == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if d != 0 {
		goto bq
	}
	ev = 0
	ew = ev
	ex = ev
bo:
	W = 0
	aI = W
	aJ = ew
	aK = z
	aL = W
	aM = ex
	aN = W
	aO = 3483
	aP = W
	aQ = W
	aR = W
v:
	if aJ == 0 {
		ah = aI
		ai = aK
		aj = aL
		G = aM
		ak = aN
		al = aO
		am = aP
		an = aQ
		ao = aR
		goto g
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	bA = aP
	bB = aQ
	bC = aR
br:
	hR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hR {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hS
	if hS != 0 {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ah = bt
	ai = bv
	aj = bw
	G = bx
	ak = by
	al = bz
	am = bA
	an = bB
	ao = bC
g:
	if G == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if ah == 0 {
		aS = ai
		aT = b
		aU = c
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto x
	}
	bD = ah
	bE = ai
	bF = aj
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
bs:
	hV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hV {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hW
	if hW != 0 {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aS = bE
	aT = b
	aU = c
	aV = bF
	aW = bG
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
x:
	if aV == 0 {
		bU = aS
		bV = aT
		bW = aU
		bX = aW
		bY = aX
		bZ = aY
		b0 = aZ
		S = a0
		goto y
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
bt:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hX {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hY
	if hY != 0 {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bU = bL
	bV = bM
	bW = bN
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	S = bT
y:
	if S == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b1 = bW
	b2 = bU
	b3 = bV
	b4 = bX
	b5 = bY
	b6 = bZ
	b7 = b0
A:
	h1 = m.G1
	Fn393(m, h1+31211, b5, h1+1936)
	a = m.M
	dD = 0
	dE = b1
	dF = b2
	dG = b3
	a1 = b4
	a2 = b6
	a3 = b7
bu:
	if a2 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h2 {
		goto B
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h3
	if h3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h4 {
		goto C
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5
	if h5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto D
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if dF == 0 {
		T = dD
		ap = dE
		y = dG
		goto E
	}
	b8 = dD
	b9 = dE
	ca = dF
	cb = dG
bv:
	h8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h8 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h9
	if h9 != 0 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	T = b8
	ap = b9
	y = cb
E:
	ia = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ia {
		goto Z
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ib
	if ib != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if cc == 0 {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if cd == 0 {
		goto G
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto G
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if ce == 0 {
		a4 = T
		a5 = y
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ih {
		a4 = T
		a5 = y
		goto f
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ii
	if ii != 0 {
		a4 = T
		a5 = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = T
	a5 = y
	goto f
P:
	switch l2 + -2 {
	case 0:
		cq = cj
		goto aa
	case 1:
		goto bw
	default:
		goto bb
	}
Q:
	co = 0
	is = m.G1
	it = Fn529(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+31230, co)
	a = m.M
	if it < co {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dL != 0 {
		a6 = dL
		goto bx
	}
	iu = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < dM {
		goto by
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = dM + 1
by:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dN
	a6 = dN
bx:
	if 1 < uint32(l2) {
		F = a6
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if iw == 0 {
		ij = l2
		goto T
	}
	cp = l2 + 1
	if cp == 2 {
		F = a6
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+192+cp<<2)))
	if ix == 0 {
		ij = cp
		goto T
	}
	F = a6
	goto b
R:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dK {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dK + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	goto Q
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dJ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	goto R
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cl
	goto S
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dQ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	if cq != 0 {
		F = cq
		goto b
	}
	iy = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < dR {
		goto bE
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = dR + 1
bE:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	F = dS
	goto b
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	cq = a7
	goto aa
bc:
	dT = aq + 6863
	goto bd
be:
	dU = 2
	goto bf
t:
	dC = 0
	b1 = dB
	b2 = z
	b3 = b
	b4 = dC
	b5 = 3481
	b6 = dC
	b7 = dC
	goto A
bi:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bG
	}
	iH = m.G11
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.G5
	iK = m.Env.PyErr_GivenExceptionMatches(m, dZ, iI)
	a = m.M
	if iK == 0 {
		dB = iJ
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	iL = m.G5
	d0 = Fn415(m, ct)
	a = m.M
	if d0 == 0 {
		dB = iL
		goto t
	}
	A = d0
	goto U
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d2 + 1
bI:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ab
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	U = cv
	d5 = b + 208
	as = cu
	d6 = 1
	goto bk
ac:
	dA = 0
	b1 = c
	b2 = z
	b3 = b
	b4 = dA
	b5 = 3483
	b6 = dA
	b7 = dA
	goto A
bl:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bJ
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eg, iV)
	a = m.M
	if iW == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	eh = Fn415(m, cw)
	a = m.M
	if eh == 0 {
		goto ac
	}
	B = eh
	goto W
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ei {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ei + 1
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ej + 1
bL:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	V = cx
	H = cy
	em = b + 208
	en = 2
	goto bn
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eA + 1
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	w = m.Env.PyObject_VectorcallMethod(m, i2, b+208, int32(-2147483647), cz)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eD = 3485
	if w == 0 {
		du = cz
		dv = eD
		goto H
	}
	i3 = m.G31
	if w == i3 {
		goto ag
	}
	i4 = m.G30
	if w == i4 {
		goto ag
	}
	i5 = m.G5
	if w != i5 {
		goto bN
	}
ag:
	i6 = m.G31
	eG = base.B2i32(w == i6)
bO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if eG == 0 {
		goto ai
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ + 1
bP:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	x = m.Env.PyObject_VectorcallMethod(m, i8, b+208, int32(-2147483647), cA)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if x != 0 {
		goto bQ
	}
	eM = 0
	dw = eM
	dx = eD
	dy = eM
	dz = cA
ak:
	b1 = c
	b2 = d
	b3 = b
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	goto A
H:
	hQ = 0
	dw = du
	dx = dv
	dy = hQ
	dz = hQ
	goto ak
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hO {
		goto am
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hP
	if hP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
am:
	aI = hG
	aJ = hH
	aK = d
	aL = hI
	aM = hJ
	aN = 0
	aO = hK
	aP = hL
	aQ = hM
	aR = hN
	goto v
an:
	if dn != 0 {
		hG = dl
		hH = dm
		bs = dn
		hI = do
		hJ = dp
		hK = dq
		hL = dr
		hM = ds
		hN = dt
		goto al
	}
	aI = dl
	aJ = dm
	aK = d
	aL = do
	aM = dp
	aN = 0
	aO = dq
	aP = dr
	aQ = ds
	aR = dt
	goto v
ao:
	ag = 0
	dl = ag
	dm = ag
	dn = hE
	do = hF
	dp = ag
	dq = 3485
	dr = ag
	ds = ag
	dt = ag
	goto an
bN:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eF < eE {
		hE = w
		hF = eE
		goto ao
	}
	eG = eF
	goto bO
ap:
	bt = hv
	bu = hw
	bv = d
	bw = hx
	bx = hy
	by = hz
	bz = hA
	bA = hB
	bB = hC
	bC = hD
	goto br
I:
	dk = 0
	hv = de
	hw = df
	hx = dg
	hy = dh
	hz = dk
	hA = di
	hB = dk
	hC = dk
	hD = dj
	goto ap
aq:
	br = 0
	de = br
	df = c
	dg = br
	dh = br
	di = 3486
	dj = br
	goto I
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e2 + 1
bS:
	jk = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[7])))
	jl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e4 == 0 {
		goto bT
	}
	jm = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, j, e3)
	a = m.M
	J = jm
bU:
	if J != 0 {
		goto bV
	}
	av = 0
	bD = j
	bE = d
	bF = av
	bG = av
	bH = 3489
	bI = av
	bJ = av
	bK = av
	goto bs
ai:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eS + 1
bW:
	eT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[2])))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[8])))
	je = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cB, je)
	a = m.M
	if au == 0 {
		goto bX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		X = au
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
	X = au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	eX = m.Env.PyObject_VectorcallMethod(m, jj, b+208, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto at
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if eX == 0 {
		goto bY
	}
	b8 = eX
	b9 = c
	ca = d
	cb = b
	goto bv
bQ:
	i9 = m.G31
	if x == i9 {
		goto au
	}
	ja = m.G30
	if x == ja {
		goto au
	}
	jb = m.G5
	if x != jb {
		goto bZ
	}
au:
	jc = m.G31
	eP = base.B2i32(x == jc)
b0:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if eP != 0 {
		goto bR
	}
	goto ai
bZ:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eO < eN {
		hE = x
		hF = eN
		goto ao
	}
	eP = eO
	goto b0
bX:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto b1
	}
	jf = m.G11
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, eV, jg)
	a = m.M
	if jh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eW = Fn415(m, cB)
	a = m.M
	if eW == 0 {
		goto aq
	}
	X = eW
	goto ar
bY:
	du = 0
	dv = 3486
	goto H
bT:
	jn = m.Env.PyObject_GetAttr(m, j, e3)
	a = m.M
	J = jn
	goto bU
bV:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[7])))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto b2
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, d, e5)
	a = m.M
	Y = jq
b3:
	if Y != 0 {
		goto b4
	}
	cC = 0
	de = j
	df = J
	dg = cC
	dh = cC
	di = 3489
	dj = cC
	goto I
b2:
	jr = m.Env.PyObject_GetAttr(m, d, e5)
	a = m.M
	Y = jr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	i = m.Env.PyObject_VectorcallMethod(m, jt, b+208, int32(-2147483644), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	if i == 0 {
		du = 0
		dv = 3489
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ju = m.G21
	if fd == ju {
		goto b5
	}
	jv = m.G20
	if fd != jv {
		goto b6
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fe != 2 {
		aw = fe
		goto az
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fg {
		fh = ff
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fg + 1
	jw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fh = jw
b7:
	cD = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fi <= 1073741823 {
		fp = fi
		fq = a9
		cG = cD
		goto aA
	}
	ax = a9
	ay = cD
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fr {
		r = ax
		s = ay
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	if fs == 0 {
		fz = i
		fA = ax
		fB = ay
		goto aC
	}
	r = ax
	s = ay
h:
	C = 0
	t = m.Env.PyList_New(m, C)
	a = m.M
	if t == C {
		Z = C
		aa = C
		ab = C
		ac = C
		ad = C
		ae = C
		af = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fC = b + 212
	fD = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[11])))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[12])))
	if cI != jH {
		goto b8
	}
	fE = 24
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bb+fE)))
	if fF == 0 {
		goto aD
	}
	jK = m.T0[fF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bb, fC, -2147483646, 0)
	a = m.M
	p = jK
ca:
	if p != 0 {
		goto cb
	}
	bc = 0
	cK = bc
	cL = bc
	cM = bc
	cN = bc
aE:
	fM = 0
	Z = cK
	aa = cL
	ab = 0
	ac = cM
	ad = fM
	ae = fM
	af = cN
c:
	Fn373(m, ad)
	a = m.M
	Fn373(m, ae)
	a = m.M
	dl = Z
	dm = aa
	dn = t
	do = ab
	dp = ac
	dq = 3492
	dr = r
	ds = s
	dt = af
	goto an
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto aG
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	k3 = Fn558(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 24710
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+49421, b+144)
	a = m.M
cc:
	aH = 0
	ah = aH
	ai = d
	aj = 0
	G = K
	ak = aH
	al = 3489
	am = aH
	an = aH
	ao = aH
	goto g
J:
	Z = da
	aa = db
	ab = dc
	ac = l
	ad = L
	ae = N
	af = dd
	goto c
i:
	hp = 0
	da = hp
	db = k
	dc = bq
	dd = hp
	goto J
aH:
	da = hm
	db = 0
	dc = hn
	dd = ho
	goto J
aI:
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto aJ
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	kZ = Fn558(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 24710
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+49421, b+80)
	a = m.M
cf:
	hm = R
	hn = 0
	ho = 0
	goto aH
j:
	aG = 0
	hG = aG
	hH = aG
	bs = bm
	hI = aG
	hJ = aG
	hK = bn
	hL = bo
	hM = bp
	hN = aG
	goto al
aC:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	r = fA
	s = fB
	goto h
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	jE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	K = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if K != 0 {
		goto cj
	}
	hq = 0
	goto aF
aL:
	ft = 0
	bm = i
	bn = 3489
	bo = ft
	bp = ft
	goto j
b6:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ci
	}
	goto aL
aA:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fp + 1
	ax = fq
	ay = cG
	goto aB
ck:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn + 1
cl:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= fo {
		ax = ba
		ay = cF
		goto aB
	}
	fp = fo
	fq = ba
	cG = cF
	goto aA
az:
	if aw < 3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	jx = m.G1
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+98363, b+112)
	a = m.M
	goto aL
b5:
	fj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fj == 2 {
		goto ck
	}
	aw = fj
	goto az
cm:
	cE = 0
	fk = 3489
	if !(cE <= aw) {
		bm = i
		bn = fk
		bo = cE
		bp = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	fl = m.G1
	if aw == 1 {
		goto cn
	}
	fm = 24710
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+49421, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 98896
	goto co
cj:
	az = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if az == 0 {
		hq = 1
		goto aF
	}
	fw = 0
	jF = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jG = Fn561(m, jF)
	a = m.M
	if !(fw <= jG) {
		de = q
		df = az
		dg = fw
		dh = K
		di = 3489
		dj = 0
		goto I
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fx {
		r = K
		s = az
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fy
	if fy != 0 {
		r = K
		s = az
		goto h
	}
	fz = q
	fA = K
	fB = az
	goto aC
aD:
	jL = m.Env.PyObject_VectorcallDict(m, bb, fC, int32(-2147483646), int32(0))
	a = m.M
	p = jL
	goto ca
b8:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+85)))
	if jI&8 == 0 {
		goto aD
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	fE = jJ
	goto b9
k:
	fO = 0
	L = fO
	N = fO
	O = bh
cp:
	if aA != 0 {
		goto cq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jQ != jR {
		goto cr
	}
	if fP <= O {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(jS+O<<2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fQ < 1073741824 {
		fS = fQ
		cR = cP
		goto aM
	}
	cS = cP
aN:
	k = cS
	gk = O + 1
cs:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kg = m.G21
	if gl == kg {
		goto ct
	}
	kh = m.G20
	if gl != kh {
		goto cu
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gm != 2 {
		aC = gm
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		gq = gn
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp + 1
	ki = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gq = ki
cv:
	cZ = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gr <= 1073741823 {
		gx = gr
		gy = bi
		c2 = cZ
		goto aP
	}
	aD = bi
	aE = cZ
aQ:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		n = aD
		o = aE
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gA
	if gA == 0 {
		gG = k
		gH = aD
		gI = aE
		goto aR
	}
	n = aD
	o = aE
m:
	if L == 0 {
		goto K
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if N == 0 {
		goto L
	}
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gL {
		goto L
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		e = n
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gN + 1
	e = n
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kw = m.G36
	if kv != kw {
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		f = o
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gP + 1
	f = o
aT:
	kx = m.G5
	if e == kx {
		goto cy
	}
	ky = m.G5
	if f == ky {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gR) {
		goto cz
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gS = kz * (1 - gR&3)
	if gS != 0 {
		goto cA
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gT + 1
	g = f
a:
	if g != 0 {
		goto cB
	}
	c4 = f
aU:
	g5 = 0
	Z = g5
	aa = e
	ab = c4
	ac = l
	ad = n
	ae = o
	af = g5
	goto c
aV:
	if 1073741823 < cO {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	fN = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = be
	bh = bf
	aA = bg
	goto k
cC:
	jP = *(*int32)(unsafe.Add(a, uint32(p)))
	cO = jP
	be = bd
	bf = -1
	bg = fK
	goto aV
cb:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jM = m.G20
	if fG == jM {
		goto cD
	}
	jN = m.G21
	if fG != jN {
		goto cE
	}
cD:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if fH <= 1073741823 {
		goto cF
	}
	l = p
	bh = 0
	aA = 0
	goto k
cE:
	bd = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bd != 0 {
		goto cG
	}
	cJ = 0
	cK = cJ
	cL = p
	cM = cJ
	cN = cJ
	goto aE
cF:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	fJ = 0
	cO = fI
	be = p
	bf = fJ
	bg = fJ
	goto aV
cG:
	jO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jO)+112))
	if fK != 0 {
		goto cC
	}
	fL = 0
	cK = fL
	cL = p
	cM = bd
	cN = fL
	goto aE
cH:
	c9 = 0
	Z = c9
	aa = c9
	ab = hg
	ac = l
	ad = n
	ae = o
	af = c9
	goto c
l:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aW
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	Fn373(m, L)
	a = m.M
	Fn373(m, N)
	a = m.M
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[13])))
	P = m.Env.PyUnicode_Join(m, jX, t)
	a = m.M
	if P != 0 {
		goto cI
	}
	bm = t
	bn = 3492
	bo = r
	bp = s
	goto j
cq:
	fT = m.T0[aA].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fT != 0 {
		k = fT
		gk = O
		goto cs
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto l
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = Fn445(m, fU, jU)
	a = m.M
	if jV != 0 {
		goto cJ
	}
	cT = 0
	hm = cT
	hn = cT
	ho = cT
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS + 1
	cS = cR
	goto aN
cr:
	if fP <= O {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l+16+O<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fR {
		cS = cQ
		goto aN
	}
	fS = fR
	cR = cQ
	goto aM
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cI:
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto aX
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[14])))
	v = Fn387(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[15])))
	h = Fn765(m, fZ+772520, P, j0)
	a = m.M
	if h != 0 {
		goto cK
	}
	bL = d
	bM = b
	bN = c
	bO = v
	bP = P
	bQ = 3493
	bR = r
	bS = s
	bT = 0
	goto bt
aY:
	dw = P
	dx = 3493
	dy = r
	dz = s
	goto ak
cK:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j1 = m.G17
	if f0 != j1 {
		f1 = m.G1
		j2 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+24481, b+96)
		a = m.M
		cU = 0
		hv = cU
		hw = h
		hx = v
		hy = cU
		hz = P
		hA = 3493
		hB = r
		hC = s
		hD = cU
		goto ap
	}
	j6 = m.G31
	if h == j6 {
		goto aZ
	}
	j7 = m.G30
	if h == j7 {
		goto aZ
	}
	j8 = m.G5
	if h != j8 {
		goto cL
	}
aZ:
	j9 = m.G31
	f5 = base.B2i32(h == j9)
cM:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if f5 != 0 {
		goto cN
	}
	if 1073741823 < Q {
		goto a0
	}
	f6 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	ka = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[15])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f7 {
		D = cV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f7 + 1
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[15])))
	D = kc
d:
	kd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ke = m.G43
	if kd == ke {
		goto cO
	}
	gc = -2147483645
	cY = 0
	aB = v
	gd = b + 208 | 4
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	kf = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	gf = Fn404(m, aB, gd, gc)
	a = m.M
	Fn373(m, cY)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if gf == 0 {
		goto aY
	}
	dD = gf
	dE = c
	dF = d
	dG = b
	a1 = P
	a2 = r
	a3 = s
	goto bu
cL:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if f2 <= f3 {
		f5 = f3
		goto cM
	}
	f4 = 0
	aI = f4
	aJ = h
	aK = d
	aL = v
	aM = f2
	aN = P
	aO = 3493
	aP = r
	aQ = s
	aR = f4
	goto v
cN:
	if 1073741823 < Q {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	if Q == 1073741823 {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = h
	goto d
cO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = f8 + 1
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = f9 + 1
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ga {
		goto a3
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gb
	if gb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	gc = 4
	cY = cX
	aB = cW
	gd = b + 208
	goto cP
aR:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	n = gH
	o = gI
	goto m
cu:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto cS
	}
	bq = 0
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gx + 1
	aD = gy
	aE = c2
	goto aQ
cT:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv + 1
cU:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gw {
		aD = bj
		aE = c1
		goto aQ
	}
	gx = gw
	gy = bj
	c2 = c1
	goto aP
aO:
	if aC < 3 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kj = m.G1
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, kj+98363, b+48)
	a = m.M
	bq = 0
	goto i
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gs == 2 {
		goto cT
	}
	aC = gs
	goto aO
cV:
	c0 = 0
	if aC < c0 {
		bq = c0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	gt = m.G1
	if aC == 1 {
		goto cW
	}
	gu = 24710
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+49421, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 98896
	goto cX
cS:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(kq)+112))
	R = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if R == 0 {
		hh = 0
		goto aI
	}
	aF = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aF == 0 {
		hh = 1
		goto aI
	}
	gD = 0
	kr = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ks = Fn561(m, kr)
	a = m.M
	if !(gD <= ks) {
		da = R
		db = gD
		dc = aF
		dd = u
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		n = R
		o = aF
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		n = R
		o = aF
		goto m
	}
	gG = u
	gH = R
	gI = aF
	goto aR
a5:
	goto cH
cw:
	gO = m.Env.PyNumber_Long(m, n)
	a = m.M
	if gO != 0 {
		e = gO
		goto aS
	}
	hg = 0
	goto a5
cB:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		goto a7
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kV = m.G17
	if kU != kV {
		goto cY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if ha <= 1073741823 {
		goto cZ
	}
	E = g
N:
	kX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kX <= c7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c7 + 1
	kY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(kY+c7<<2))) = E
	bl = 0
O:
	if bl == 0 {
		L = n
		N = o
		O = gk
		goto cp
	}
	hg = E
	goto a5
cx:
	gQ = m.Env.PyNumber_Long(m, o)
	a = m.M
	if gQ != 0 {
		f = gQ
		goto aT
	}
	c4 = 0
	goto aU
cy:
	kS = m.G5
	kT = m.Env.PyNumber_Or(m, kS, f)
	a = m.M
	g = kT
	goto a
M:
	kF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kF)+48))
	if g0 == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+60))
	if g1 == 0 {
		goto n
	}
	kG = m.G41
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if kG != g2 {
		g = g2
		goto a
	}
	kH = m.G41
	g3 = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < g3 {
		goto n
	}
	kI = m.G41
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = g4
	if g4 != 0 {
		goto n
	}
	kJ = m.G41
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 124
	kK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	kP = m.G10
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+98679, b+32)
	a = m.M
	c4 = f
	goto aU
a8:
	kD = m.G36
	gY = *(*int32)(unsafe.Add(a, uint32(kD)+48))
	if gY == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+60))
	if gZ == 0 {
		goto M
	}
	kE = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	g = kE
	goto a
cz:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kC&1 == 0 {
		goto a8
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gX {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gX + 1
	g = e
	goto a
cA:
	gU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(gU) {
		goto a8
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gV = kA * (1 - gU&3)
	if gV != 0 {
		goto c1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	g = e
	goto a
c1:
	kB = m.Env.PyLong_FromSsize_t(m, gV|gS)
	a = m.M
	g = kB
	goto a
a9:
	if 1073741823 < c6 {
		E = bk
		goto N
	}
	hd = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		E = bk
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = bk
	goto N
cY:
	hc = m.Env.PyObject_Str(m, g)
	a = m.M
	if hc != 0 {
		goto c2
	}
	c5 = 0
	Z = g
	aa = c5
	ab = c5
	ac = l
	ad = n
	ae = o
	af = c5
	goto c
cZ:
	hb = ha + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	c6 = hb
	bk = g
	goto a9
c2:
	kW = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = kW
	bk = hc
	goto a9
c0:
	c8 = m.Env.PyList_Append(m, t, E)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < he {
		bl = c8
		goto O
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hf
	if hf != 0 {
		bl = c8
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = c8
	goto O
cg:
	hl = 98896
	goto ch
cd:
	hu = 98896
	goto ce
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, ir, b, dH, ck, cl, dI, cm, dJ, cn, dK, co, is, it, dL, iu int32
	var dM, iv, dN, a6, iw, cp, ix, a7, dO, cq, cr, dP, cs, dQ, iy, dR int32
	var iz, dS, aq, iA, dT, dU, iB, iC, iD, F, z, dV, j, dW, iE, dX int32
	var iF, ct, iG, ar, dY, dZ, iH, iI, iJ, iK, iL, d0, A, iM, iN, cu int32
	var cv, d1, d2, d3, d4, U, d5, as, d6, d7, a8, d8, d9, ea, eb, iO int32
	var iP, ec, iQ, ed, iR, c, ee, iS, cw, iT, at, ef, eg, iU, iV, iW int32
	var eh, B, iX, iY, cx, cy, ei, ej, ek, el, V, H, em, en, iZ, i0 int32
	var I, eo, d, ep, eq, er, es, et, eu, ev, ew, ex, W, ey, ez, eA int32
	var cz, i1, i2, w, eB, eC, eD, i3, i4, i5, i6, eE, eF, eG, eH, eI int32
	var eJ, cA, i7, i8, x, eK, eL, eM, i9, ja, jb, jc, eN, eO, eP, eQ int32
	var eR, eS, eT, jd, cB, je, au, eU, eV, jf, jg, jh, eW, X, ji, jj int32
	var eX, eY, eZ, e0, e1, e2, jk, e3, jl, e4, jm, jn, J, av, jo, e5 int32
	var jp, e6, jq, jr, Y, cC, js, jt, i, e7, e8, e9, fa, fb, fc, fd int32
	var ju, jv, fe, ff, a9, fg, jw, fh, cD, fi, fj, aw, jx, jy, jz, jA int32
	var cE, fk, fl, fm, jB, jC, jD, ba, fn, cF, fo, fp, fq, cG, ax, ay int32
	var fr, fs, q, ft, fu, fv, jE, cH, K, az, fw, jF, jG, fx, fy, fz int32
	var fA, fB, r, s, C, t, fC, fD, bb, cI, jH, jI, jJ, fE, fF, jK int32
	var jL, p, bc, fG, jM, jN, fH, fI, fJ, bd, cJ, jO, fK, fL, cK, cL int32
	var cM, cN, fM, jP, cO, be, bf, bg, fN, l, bh, aA, fO, L, N, O int32
	var jQ, jR, fP, jS, cP, fQ, cQ, fR, fS, cR, cS, fT, fU, jT, jU, jV int32
	var cT, fV, fW, jW, jX, P, fX, fY, jY, jZ, v, fZ, j0, h, f0, j1 int32
	var f1, j2, j3, j4, j5, cU, j6, j7, j8, j9, f2, f3, f4, f5, Q, f6 int32
	var ka, cV, f7, kb, kc, D, kd, ke, cW, cX, f8, f9, ga, gb, gc, cY int32
	var aB, gd, kf, ge, gf, gg, gh, gi, gj, k, gk, gl, kg, kh, gm, gn int32
	var bi, gp, ki, gq, cZ, gr, gs, aC, kj, kk, kl, km, c0, gt, gu, kn int32
	var ko, kp, bj, gv, c1, gw, gx, gy, c2, aD, aE, gz, gA, u, gB, gC int32
	var kq, c3, R, aF, gD, kr, ks, gE, gF, gG, gH, gI, n, o, gJ, gK int32
	var gL, gM, kt, ku, gN, gO, e, kv, kw, gP, gQ, f, kx, ky, gR, kz int32
	var gS, gT, gU, kA, gV, gW, kB, kC, gX, kD, gY, gZ, kE, kF, g0, g1 int32
	var kG, g2, kH, g3, kI, g4, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, g, c4, g5, g6, g7, g8, g9, kU, kV, ha, hb, hc, c5, kW, c6 int32
	var bk, hd, E, kX, c7, kY, c8, he, hf, bl, hg, c9, bm, bn, bo, bp int32
	var aG, hh, hi, hj, kZ, hk, hl, k0, k1, k2, hm, hn, ho, bq, hp, da int32
	var db, dc, dd, Z, aa, ab, ac, ad, ae, af, hq, hr, hs, k3, ht, hu int32
	var k4, k5, k6, aH, br, de, df, dg, dh, di, dj, dk, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, ag, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, hG, hH, bs, hI, hJ, hK, hL, hM, hN, hO, hP, du, dv, hQ, dw int32
	var dx, dy, dz, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, hR, hS, ah, ai, aj, G, ak, al, am int32
	var an, ao, hT, hU, bD, bE, bF, bG, bH, bI, bJ, bK, hV, hW, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var hX, hY, bU, bV, bW, bX, bY, bZ, b0, S, hZ, h0, dA, dB, dC, b1 int32
	var b2, b3, b4, b5, b6, b7, h1, dD, dE, dF, dG, a1, a2, a3, h2, h3 int32
	var h4, h5, h6, h7, b8, b9, ca, cb, h8, h9, T, ap, y, ia, ib, cc int32
	var ic, id, cd, ie, ig, ce, ih, ii, ij, cf, k7, k8, k9, cg, ik, il int32
	var ch, im, in, ci, io, ip, iq, a4, a5 int32
	var la, lb int64
	_, _, _, _, _, _, _, _, _, _, _ = iA, iD, jA, jD, j5, km, kp, kR, k2, k6, k9
	cj = 0
	ir = m.G0
	b = ir - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dH = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lb
	if l3 == cj {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ck < 0 {
		goto o
	}
	if ck == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 29559
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 24710
	iA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	dT = aq + 5792
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	if l2 < 2 {
		goto be
	}
	dU = 3
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	iB = m.G10
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, aq+98279, b)
	a = m.M
e:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
q:
	iq = m.G1
	Fn393(m, iq+29540, 3495, iq+1936)
	a = m.M
	a4 = 0
	a5 = b
f:
	m.G0 = a5 + 224
	return a4
o:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ik {
		goto e
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = il
	if il != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = ij
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf + 29559
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf + 24710
	k7 = m.G10
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, cf+98279, b+160)
	a = m.M
	goto o
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dV + 1
bg:
	j = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dW + 1
bh:
	iE = m.G5
	if F != iE {
		c = F
		goto r
	}
	dX = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[2])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[3])))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ct, iG)
	a = m.M
	if ar == 0 {
		goto bi
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dY {
		A = ar
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY + 1
	A = ar
U:
	iM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iN = m.G43
	if iM == iN {
		goto bj
	}
	U = 0
	d5 = b + 212
	as = A
	d6 = -2147483648
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = U
	a8 = Fn404(m, as, d5, d6)
	a = m.M
	if U == d7 {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d8 {
		goto s
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d9
	if d9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	iO = m.G5
	if a8 == 0 {
		dB = iO
		goto t
	}
	iP = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < ec {
		c = a8
		goto r
	}
	iQ = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = ed
	if ed != 0 {
		c = a8
		goto r
	}
	iR = m.G5
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	c = a8
r:
	ee = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[4])))
	iT = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iS, cw, iT)
	a = m.M
	if at == 0 {
		goto bl
	}
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		B = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ef + 1
	B = at
W:
	iX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iY = m.G43
	if iX == iY {
		goto bm
	}
	V = B
	H = 0
	em = b + 212
	en = -2147483647
bn:
	iZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = H
	i0 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[5])))
	if I == 0 {
		ew = V
		ex = H
		goto bo
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eo + 1
bp:
	d = m.Env.PyObject_Vectorcall(m, V, em, en, I)
	a = m.M
	if H == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto X
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = es
	if es != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		goto Y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	if d != 0 {
		goto bq
	}
	ev = 0
	ew = ev
	ex = ev
bo:
	W = 0
	aI = W
	aJ = ew
	aK = z
	aL = W
	aM = ex
	aN = W
	aO = 3503
	aP = W
	aQ = W
	aR = W
v:
	if aJ == 0 {
		ah = aI
		ai = aK
		aj = aL
		G = aM
		ak = aN
		al = aO
		am = aP
		an = aQ
		ao = aR
		goto g
	}
	bt = aI
	bu = aJ
	bv = aK
	bw = aL
	bx = aM
	by = aN
	bz = aO
	bA = aP
	bB = aQ
	bC = aR
br:
	hR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hR {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hS
	if hS != 0 {
		ah = bt
		ai = bv
		aj = bw
		G = bx
		ak = by
		al = bz
		am = bA
		an = bB
		ao = bC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	ah = bt
	ai = bv
	aj = bw
	G = bx
	ak = by
	al = bz
	am = bA
	an = bB
	ao = bC
g:
	if G == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if ah == 0 {
		aS = ai
		aT = b
		aU = c
		aV = aj
		aW = ak
		aX = al
		aY = am
		aZ = an
		a0 = ao
		goto x
	}
	bD = ah
	bE = ai
	bF = aj
	bG = ak
	bH = al
	bI = am
	bJ = an
	bK = ao
bs:
	hV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hV {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hW
	if hW != 0 {
		aS = bE
		aT = b
		aU = c
		aV = bF
		aW = bG
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aS = bE
	aT = b
	aU = c
	aV = bF
	aW = bG
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
x:
	if aV == 0 {
		bU = aS
		bV = aT
		bW = aU
		bX = aW
		bY = aX
		bZ = aY
		b0 = aZ
		S = a0
		goto y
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
bt:
	hX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hX {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hY
	if hY != 0 {
		bU = bL
		bV = bM
		bW = bN
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		S = bT
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bU = bL
	bV = bM
	bW = bN
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	S = bT
y:
	if S == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	b1 = bW
	b2 = bU
	b3 = bV
	b4 = bX
	b5 = bY
	b6 = bZ
	b7 = b0
A:
	h1 = m.G1
	Fn393(m, h1+29540, b5, h1+1936)
	a = m.M
	dD = 0
	dE = b1
	dF = b2
	dG = b3
	a1 = b4
	a2 = b6
	a3 = b7
bu:
	if a2 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h2 {
		goto B
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h3
	if h3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h4 {
		goto C
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5
	if h5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h6 {
		goto D
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = h7
	if h7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if dF == 0 {
		T = dD
		ap = dE
		y = dG
		goto E
	}
	b8 = dD
	b9 = dE
	ca = dF
	cb = dG
bv:
	h8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h8 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h9
	if h9 != 0 {
		T = b8
		ap = b9
		y = cb
		goto E
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	T = b8
	ap = b9
	y = cb
E:
	ia = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ia {
		goto Z
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ib
	if ib != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cc = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if cc == 0 {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	cd = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if cd == 0 {
		goto G
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ie {
		goto G
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ig
	if ig != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if ce == 0 {
		a4 = T
		a5 = y
		goto f
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ih {
		a4 = T
		a5 = y
		goto f
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ii
	if ii != 0 {
		a4 = T
		a5 = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	a4 = T
	a5 = y
	goto f
P:
	switch l2 + -2 {
	case 0:
		cq = cj
		goto aa
	case 1:
		goto bw
	default:
		goto bb
	}
Q:
	co = 0
	is = m.G1
	it = Fn529(m, l3, l1+l2<<2, b+208, co, b+192, l2, ck, is+29559, co)
	a = m.M
	if it < co {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dL != 0 {
		a6 = dL
		goto bx
	}
	iu = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < dM {
		goto by
	}
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(iv))) = dM + 1
by:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dN
	a6 = dN
bx:
	if 1 < uint32(l2) {
		F = a6
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if iw == 0 {
		ij = l2
		goto T
	}
	cp = l2 + 1
	if cp == 2 {
		F = a6
		goto b
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b+192+cp<<2)))
	if ix == 0 {
		ij = cp
		goto T
	}
	F = a6
	goto b
R:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	dK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dK {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dK + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	goto Q
S:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dJ + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cm
	goto R
ba:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dI + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cl
	goto S
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dQ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	if cq != 0 {
		F = cq
		goto b
	}
	iy = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < dR {
		goto bE
	}
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(iz))) = dR + 1
bE:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	F = dS
	goto b
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dO + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	cq = a7
	goto aa
bc:
	dT = aq + 6863
	goto bd
be:
	dU = 2
	goto bf
t:
	dC = 0
	b1 = dB
	b2 = z
	b3 = b
	b4 = dC
	b5 = 3501
	b6 = dC
	b7 = dC
	goto A
bi:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bG
	}
	iH = m.G11
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.G5
	iK = m.Env.PyErr_GivenExceptionMatches(m, dZ, iI)
	a = m.M
	if iK == 0 {
		dB = iJ
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	iL = m.G5
	d0 = Fn415(m, ct)
	a = m.M
	if d0 == 0 {
		dB = iL
		goto t
	}
	A = d0
	goto U
bj:
	cu = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d2 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d2 + 1
bI:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto ab
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	if d4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	U = cv
	d5 = b + 208
	as = cu
	d6 = 1
	goto bk
ac:
	dA = 0
	b1 = c
	b2 = z
	b3 = b
	b4 = dA
	b5 = 3503
	b6 = dA
	b7 = dA
	goto A
bl:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bJ
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, eg, iV)
	a = m.M
	if iW == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	eh = Fn415(m, cw)
	a = m.M
	if eh == 0 {
		goto ac
	}
	B = eh
	goto W
bm:
	cx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ei {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ei + 1
bK:
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ej + 1
bL:
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ad
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	V = cx
	H = cy
	em = b + 208
	en = 2
	goto bn
bq:
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eA + 1
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	w = m.Env.PyObject_VectorcallMethod(m, i2, b+208, int32(-2147483647), cz)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eD = 3505
	if w == 0 {
		du = cz
		dv = eD
		goto H
	}
	i3 = m.G31
	if w == i3 {
		goto ag
	}
	i4 = m.G30
	if w == i4 {
		goto ag
	}
	i5 = m.G5
	if w != i5 {
		goto bN
	}
ag:
	i6 = m.G31
	eG = base.B2i32(w == i6)
bO:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if eG == 0 {
		goto ai
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ + 1
bP:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	x = m.Env.PyObject_VectorcallMethod(m, i8, b+208, int32(-2147483647), cA)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if x != 0 {
		goto bQ
	}
	eM = 0
	dw = eM
	dx = eD
	dy = eM
	dz = cA
ak:
	b1 = c
	b2 = d
	b3 = b
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	goto A
H:
	hQ = 0
	dw = du
	dx = dv
	dy = hQ
	dz = hQ
	goto ak
al:
	hO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hO {
		goto am
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hP
	if hP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
am:
	aI = hG
	aJ = hH
	aK = d
	aL = hI
	aM = hJ
	aN = 0
	aO = hK
	aP = hL
	aQ = hM
	aR = hN
	goto v
an:
	if dn != 0 {
		hG = dl
		hH = dm
		bs = dn
		hI = do
		hJ = dp
		hK = dq
		hL = dr
		hM = ds
		hN = dt
		goto al
	}
	aI = dl
	aJ = dm
	aK = d
	aL = do
	aM = dp
	aN = 0
	aO = dq
	aP = dr
	aQ = ds
	aR = dt
	goto v
ao:
	ag = 0
	dl = ag
	dm = ag
	dn = hE
	do = hF
	dp = ag
	dq = 3505
	dr = ag
	ds = ag
	dt = ag
	goto an
bN:
	eE = 0
	eF = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eF < eE {
		hE = w
		hF = eE
		goto ao
	}
	eG = eF
	goto bO
ap:
	bt = hv
	bu = hw
	bv = d
	bw = hx
	bx = hy
	by = hz
	bz = hA
	bA = hB
	bB = hC
	bC = hD
	goto br
I:
	dk = 0
	hv = de
	hw = df
	hx = dg
	hy = dh
	hz = dk
	hA = di
	hB = dk
	hC = dk
	hD = dj
	goto ap
aq:
	br = 0
	de = br
	df = c
	dg = br
	dh = br
	di = 3506
	dj = br
	goto I
bR:
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e2 + 1
bS:
	jk = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[7])))
	jl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e4 == 0 {
		goto bT
	}
	jm = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, j, e3)
	a = m.M
	J = jm
bU:
	if J != 0 {
		goto bV
	}
	av = 0
	bD = j
	bE = d
	bF = av
	bG = av
	bH = 3509
	bI = av
	bJ = av
	bK = av
	goto bs
ai:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eS + 1
bW:
	eT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[2])))
	cB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[8])))
	je = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cB, je)
	a = m.M
	if au == 0 {
		goto bX
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		X = au
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
	X = au
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	eX = m.Env.PyObject_VectorcallMethod(m, jj, b+208, int32(-2147483646), int32(0))
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e0 {
		goto at
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	if eX == 0 {
		goto bY
	}
	b8 = eX
	b9 = c
	ca = d
	cb = b
	goto bv
bQ:
	i9 = m.G31
	if x == i9 {
		goto au
	}
	ja = m.G30
	if x == ja {
		goto au
	}
	jb = m.G5
	if x != jb {
		goto bZ
	}
au:
	jc = m.G31
	eP = base.B2i32(x == jc)
b0:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	if eP != 0 {
		goto bR
	}
	goto ai
bZ:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eO < eN {
		hE = x
		hF = eN
		goto ao
	}
	eP = eO
	goto b0
bX:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto b1
	}
	jf = m.G11
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, eV, jg)
	a = m.M
	if jh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eW = Fn415(m, cB)
	a = m.M
	if eW == 0 {
		goto aq
	}
	X = eW
	goto ar
bY:
	du = 0
	dv = 3506
	goto H
bT:
	jn = m.Env.PyObject_GetAttr(m, j, e3)
	a = m.M
	J = jn
	goto bU
bV:
	jo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[7])))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if e6 == 0 {
		goto b2
	}
	jq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, d, e5)
	a = m.M
	Y = jq
b3:
	if Y != 0 {
		goto b4
	}
	cC = 0
	de = j
	df = J
	dg = cC
	dh = cC
	di = 3509
	dj = cC
	goto I
b2:
	jr = m.Env.PyObject_GetAttr(m, d, e5)
	a = m.M
	Y = jr
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = j
	i = m.Env.PyObject_VectorcallMethod(m, jt, b+208, int32(-2147483644), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto ay
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	if i == 0 {
		du = 0
		dv = 3509
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ju = m.G21
	if fd == ju {
		goto b5
	}
	jv = m.G20
	if fd != jv {
		goto b6
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fe != 2 {
		aw = fe
		goto az
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fg {
		fh = ff
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fg + 1
	jw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fh = jw
b7:
	cD = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(cD)))
	if fi <= 1073741823 {
		fp = fi
		fq = a9
		cG = cD
		goto aA
	}
	ax = a9
	ay = cD
aB:
	fr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fr {
		r = ax
		s = ay
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fs
	if fs == 0 {
		fz = i
		fA = ax
		fB = ay
		goto aC
	}
	r = ax
	s = ay
h:
	C = 0
	t = m.Env.PyList_New(m, C)
	a = m.M
	if t == C {
		Z = C
		aa = C
		ab = C
		ac = C
		ad = C
		ae = C
		af = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fC = b + 212
	fD = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[11])))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[12])))
	if cI != jH {
		goto b8
	}
	fE = 24
b9:
	fF = *(*int32)(unsafe.Add(a, uint32(bb+fE)))
	if fF == 0 {
		goto aD
	}
	jK = m.T0[fF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bb, fC, -2147483646, 0)
	a = m.M
	p = jK
ca:
	if p != 0 {
		goto cb
	}
	bc = 0
	cK = bc
	cL = bc
	cM = bc
	cN = bc
aE:
	fM = 0
	Z = cK
	aa = cL
	ab = 0
	ac = cM
	ad = fM
	ae = fM
	af = cN
c:
	Fn373(m, ad)
	a = m.M
	Fn373(m, ae)
	a = m.M
	dl = Z
	dm = aa
	dn = t
	do = ab
	dp = ac
	dq = 3512
	dr = r
	ds = s
	dt = af
	goto an
aF:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto aG
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	k3 = Fn558(m)
	a = m.M
	if k3 != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hq
	ht = m.G1
	if K != 0 {
		goto cd
	}
	hu = 24710
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ht + hu
	k4 = m.G25
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, ht+49421, b+144)
	a = m.M
cc:
	aH = 0
	ah = aH
	ai = d
	aj = 0
	G = K
	ak = aH
	al = 3509
	am = aH
	an = aH
	ao = aH
	goto g
J:
	Z = da
	aa = db
	ab = dc
	ac = l
	ad = L
	ae = N
	af = dd
	goto c
i:
	hp = 0
	da = hp
	db = k
	dc = bq
	dd = hp
	goto J
aH:
	da = hm
	db = 0
	dc = hn
	dd = ho
	goto J
aI:
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto aJ
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	kZ = Fn558(m)
	a = m.M
	if kZ != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hh
	hk = m.G1
	if R != 0 {
		goto cg
	}
	hl = 24710
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hk + hl
	k0 = m.G25
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, hk+49421, b+80)
	a = m.M
cf:
	hm = R
	hn = 0
	ho = 0
	goto aH
j:
	aG = 0
	hG = aG
	hH = aG
	bs = bm
	hI = aG
	hJ = aG
	hK = bn
	hL = bo
	hM = bp
	hN = aG
	goto al
aC:
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	r = fA
	s = fB
	goto h
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	jE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	K = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if K != 0 {
		goto cj
	}
	hq = 0
	goto aF
aL:
	ft = 0
	bm = i
	bn = 3509
	bo = ft
	bp = ft
	goto j
b6:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ci
	}
	goto aL
aA:
	*(*int32)(unsafe.Add(a, uint32(cG))) = fp + 1
	ax = fq
	ay = cG
	goto aB
ck:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fn {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fn + 1
cl:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= fo {
		ax = ba
		ay = cF
		goto aB
	}
	fp = fo
	fq = ba
	cG = cF
	goto aA
az:
	if aw < 3 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	jx = m.G1
	jy = m.G25
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, jx+98363, b+112)
	a = m.M
	goto aL
b5:
	fj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fj == 2 {
		goto ck
	}
	aw = fj
	goto az
cm:
	cE = 0
	fk = 3509
	if !(cE <= aw) {
		bm = i
		bn = fk
		bo = cE
		bp = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	fl = m.G1
	if aw == 1 {
		goto cn
	}
	fm = 24710
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fl + fm
	jB = m.G25
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, fl+49421, b+128)
	a = m.M
	bm = i
	bn = fk
	bo = cE
	bp = 0
	goto j
cn:
	fm = 98896
	goto co
cj:
	az = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if az == 0 {
		hq = 1
		goto aF
	}
	fw = 0
	jF = m.T0[cH].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jG = Fn561(m, jF)
	a = m.M
	if !(fw <= jG) {
		de = q
		df = az
		dg = fw
		dh = K
		di = 3509
		dj = 0
		goto I
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fx {
		r = K
		s = az
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fy
	if fy != 0 {
		r = K
		s = az
		goto h
	}
	fz = q
	fA = K
	fB = az
	goto aC
aD:
	jL = m.Env.PyObject_VectorcallDict(m, bb, fC, int32(-2147483646), int32(0))
	a = m.M
	p = jL
	goto ca
b8:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+85)))
	if jI&8 == 0 {
		goto aD
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cI)+28))
	fE = jJ
	goto b9
k:
	fO = 0
	L = fO
	N = fO
	O = bh
cp:
	if aA != 0 {
		goto cq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jR = m.G20
	fP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jQ != jR {
		goto cr
	}
	if fP <= O {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(jS+O<<2)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fQ < 1073741824 {
		fS = fQ
		cR = cP
		goto aM
	}
	cS = cP
aN:
	k = cS
	gk = O + 1
cs:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kg = m.G21
	if gl == kg {
		goto ct
	}
	kh = m.G20
	if gl != kh {
		goto cu
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gm != 2 {
		aC = gm
		goto aO
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gp {
		gq = gn
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gp + 1
	ki = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gq = ki
cv:
	cZ = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gr <= 1073741823 {
		gx = gr
		gy = bi
		c2 = cZ
		goto aP
	}
	aD = bi
	aE = cZ
aQ:
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		n = aD
		o = aE
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gA
	if gA == 0 {
		gG = k
		gH = aD
		gI = aE
		goto aR
	}
	n = aD
	o = aE
m:
	if L == 0 {
		goto K
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if N == 0 {
		goto L
	}
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gL {
		goto L
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	kt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		e = n
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gN + 1
	e = n
aS:
	kv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kw = m.G36
	if kv != kw {
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		f = o
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gP + 1
	f = o
aT:
	kx = m.G5
	if e == kx {
		goto cy
	}
	ky = m.G5
	if f == ky {
		goto M
	}
	gR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(gR) {
		goto cz
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gS = kz * (1 - gR&3)
	if gS != 0 {
		goto cA
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		g = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gT + 1
	g = f
a:
	if g != 0 {
		goto cB
	}
	c4 = f
aU:
	g5 = 0
	Z = g5
	aa = e
	ab = c4
	ac = l
	ad = n
	ae = o
	af = g5
	goto c
aV:
	if 1073741823 < cO {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	fN = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		l = be
		bh = bf
		aA = bg
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = be
	bh = bf
	aA = bg
	goto k
cC:
	jP = *(*int32)(unsafe.Add(a, uint32(p)))
	cO = jP
	be = bd
	bf = -1
	bg = fK
	goto aV
cb:
	fG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jM = m.G20
	if fG == jM {
		goto cD
	}
	jN = m.G21
	if fG != jN {
		goto cE
	}
cD:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if fH <= 1073741823 {
		goto cF
	}
	l = p
	bh = 0
	aA = 0
	goto k
cE:
	bd = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bd != 0 {
		goto cG
	}
	cJ = 0
	cK = cJ
	cL = p
	cM = cJ
	cN = cJ
	goto aE
cF:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	fJ = 0
	cO = fI
	be = p
	bf = fJ
	bg = fJ
	goto aV
cG:
	jO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jO)+112))
	if fK != 0 {
		goto cC
	}
	fL = 0
	cK = fL
	cL = p
	cM = bd
	cN = fL
	goto aE
cH:
	c9 = 0
	Z = c9
	aa = c9
	ab = hg
	ac = l
	ad = n
	ae = o
	af = c9
	goto c
l:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aW
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	Fn373(m, L)
	a = m.M
	Fn373(m, N)
	a = m.M
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[13])))
	P = m.Env.PyUnicode_Join(m, jX, t)
	a = m.M
	if P != 0 {
		goto cI
	}
	bm = t
	bn = 3512
	bo = r
	bp = s
	goto j
cq:
	fT = m.T0[aA].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fT != 0 {
		k = fT
		gk = O
		goto cs
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto l
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = Fn445(m, fU, jU)
	a = m.M
	if jV != 0 {
		goto cJ
	}
	cT = 0
	hm = cT
	hn = cT
	ho = cT
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fS + 1
	cS = cR
	goto aN
cr:
	if fP <= O {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l+16+O<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fR {
		cS = cQ
		goto aN
	}
	fS = fR
	cR = cQ
	goto aM
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cI:
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		goto aX
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[14])))
	v = Fn387(m, jZ)
	a = m.M
	if v == 0 {
		goto aY
	}
	fZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[15])))
	h = Fn765(m, fZ+772520, P, j0)
	a = m.M
	if h != 0 {
		goto cK
	}
	bL = d
	bM = b
	bN = c
	bO = v
	bP = P
	bQ = 3513
	bR = r
	bS = s
	bT = 0
	goto bt
aY:
	dw = P
	dx = 3513
	dy = r
	dz = s
	goto ak
cK:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j1 = m.G17
	if f0 != j1 {
		f1 = m.G1
		j2 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = j2
		j3 = m.G10
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
		j5 = m.Env.PyErr_Format(m, j4, f1+24481, b+96)
		a = m.M
		cU = 0
		hv = cU
		hw = h
		hx = v
		hy = cU
		hz = P
		hA = 3513
		hB = r
		hC = s
		hD = cU
		goto ap
	}
	j6 = m.G31
	if h == j6 {
		goto aZ
	}
	j7 = m.G30
	if h == j7 {
		goto aZ
	}
	j8 = m.G5
	if h != j8 {
		goto cL
	}
aZ:
	j9 = m.G31
	f5 = base.B2i32(h == j9)
cM:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if f5 != 0 {
		goto cN
	}
	if 1073741823 < Q {
		goto a0
	}
	f6 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	ka = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[15])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f7 {
		D = cV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f7 + 1
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[15])))
	D = kc
d:
	kd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ke = m.G43
	if kd == ke {
		goto cO
	}
	gc = -2147483645
	cY = 0
	aB = v
	gd = b + 208 | 4
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	kf = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	gf = Fn404(m, aB, gd, gc)
	a = m.M
	Fn373(m, cY)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if gf == 0 {
		goto aY
	}
	dD = gf
	dE = c
	dF = d
	dG = b
	a1 = P
	a2 = r
	a3 = s
	goto bu
cL:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if f2 <= f3 {
		f5 = f3
		goto cM
	}
	f4 = 0
	aI = f4
	aJ = h
	aK = d
	aL = v
	aM = f2
	aN = P
	aO = 3513
	aP = r
	aQ = s
	aR = f4
	goto v
cN:
	if 1073741823 < Q {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	if Q == 1073741823 {
		D = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = h
	goto d
cO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f8 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = f8 + 1
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < f9 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = f9 + 1
cR:
	ga = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ga {
		goto a3
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gb
	if gb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	gc = 4
	cY = cX
	aB = cW
	gd = b + 208
	goto cP
aR:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	n = gH
	o = gI
	goto m
cu:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto cS
	}
	bq = 0
	goto i
aP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gx + 1
	aD = gy
	aE = c2
	goto aQ
cT:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gv + 1
cU:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gw {
		aD = bj
		aE = c1
		goto aQ
	}
	gx = gw
	gy = bj
	c2 = c1
	goto aP
aO:
	if aC < 3 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kj = m.G1
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, kj+98363, b+48)
	a = m.M
	bq = 0
	goto i
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gs == 2 {
		goto cT
	}
	aC = gs
	goto aO
cV:
	c0 = 0
	if aC < c0 {
		bq = c0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	gt = m.G1
	if aC == 1 {
		goto cW
	}
	gu = 24710
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + gu
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, gt+49421, b+64)
	a = m.M
	bq = c0
	goto i
cW:
	gu = 98896
	goto cX
cS:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gB {
		goto a4
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a4:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(kq)+112))
	R = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if R == 0 {
		hh = 0
		goto aI
	}
	aF = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aF == 0 {
		hh = 1
		goto aI
	}
	gD = 0
	kr = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	ks = Fn561(m, kr)
	a = m.M
	if !(gD <= ks) {
		da = R
		db = gD
		dc = aF
		dd = u
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		n = R
		o = aF
		goto m
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		n = R
		o = aF
		goto m
	}
	gG = u
	gH = R
	gI = aF
	goto aR
a5:
	goto cH
cw:
	gO = m.Env.PyNumber_Long(m, n)
	a = m.M
	if gO != 0 {
		e = gO
		goto aS
	}
	hg = 0
	goto a5
cB:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto a6
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g7
	if g7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		goto a7
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kV = m.G17
	if kU != kV {
		goto cY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if ha <= 1073741823 {
		goto cZ
	}
	E = g
N:
	kX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kX <= c7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c7 + 1
	kY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(kY+c7<<2))) = E
	bl = 0
O:
	if bl == 0 {
		L = n
		N = o
		O = gk
		goto cp
	}
	hg = E
	goto a5
cx:
	gQ = m.Env.PyNumber_Long(m, o)
	a = m.M
	if gQ != 0 {
		f = gQ
		goto aT
	}
	c4 = 0
	goto aU
cy:
	kS = m.G5
	kT = m.Env.PyNumber_Xor(m, kS, f)
	a = m.M
	g = kT
	goto a
M:
	kF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kF)+48))
	if g0 == 0 {
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g1 == 0 {
		goto n
	}
	kG = m.G41
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if kG != g2 {
		g = g2
		goto a
	}
	kH = m.G41
	g3 = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < g3 {
		goto n
	}
	kI = m.G41
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = g4
	if g4 != 0 {
		goto n
	}
	kJ = m.G41
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 94
	kK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kL
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 208
	kP = m.G10
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+98679, b+32)
	a = m.M
	c4 = f
	goto aU
a8:
	kD = m.G36
	gY = *(*int32)(unsafe.Add(a, uint32(kD)+48))
	if gY == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+56))
	if gZ == 0 {
		goto M
	}
	kE = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	g = kE
	goto a
cz:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kC&1 == 0 {
		goto a8
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gX {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gX + 1
	g = e
	goto a
cA:
	gU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(gU) {
		goto a8
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gV = kA * (1 - gU&3)
	if gV != 0 {
		goto c1
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	g = e
	goto a
c1:
	kB = m.Env.PyLong_FromSsize_t(m, gV^gS)
	a = m.M
	g = kB
	goto a
a9:
	if 1073741823 < c6 {
		E = bk
		goto N
	}
	hd = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		E = bk
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = bk
	goto N
cY:
	hc = m.Env.PyObject_Str(m, g)
	a = m.M
	if hc != 0 {
		goto c2
	}
	c5 = 0
	Z = g
	aa = c5
	ab = c5
	ac = l
	ad = n
	ae = o
	af = c5
	goto c
cZ:
	hb = ha + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = hb
	c6 = hb
	bk = g
	goto a9
c2:
	kW = *(*int32)(unsafe.Add(a, uint32(g)))
	c6 = kW
	bk = hc
	goto a9
c0:
	c8 = m.Env.PyList_Append(m, t, E)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < he {
		bl = c8
		goto O
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hf
	if hf != 0 {
		bl = c8
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = c8
	goto O
cg:
	hl = 98896
	goto ch
cd:
	hu = 98896
	goto ce
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fm, n, bn, fn, aW, aX, bo, aY, bp, aZ, fo, fp, bq, fq, br, fr int32
	var bs, a0, fs, aI, ft, fu, fv, aJ, bt, bu, aK, bv, a1, a2, bw, fw int32
	var bx, fx, by, f, an, bz, bA, fy, a3, fz, ao, bB, Y, fA, bC, bD int32
	var bE, fB, fC, fD, aL, bF, bG, bH, bI, fE, fF, fG, bJ, y, fH, bK int32
	var fI, bL, fJ, fK, A, aM, bM, fL, fM, a4, a5, bN, bO, bP, bQ, bR int32
	var Z, ap, bS, d, bT, bU, bV, bW, a6, fN, fO, fP, fQ, a7, aq, bX int32
	var fR, fS, ar, bY, bZ, fT, a8, b0, fU, b1, b2, S, b3, b4, b5, fV int32
	var fW, b, b6, b7, b8, fX, fY, b9, fZ, f0, f1, e, ca, cb, f2, f3 int32
	var cc, f4, f5, f6, c, cd, f7, f8, ce, f9, ga, gb, aa, cf, cg, gc int32
	var gd, ge, F, ch, gf, gg, gh, ci, cj, ck, gi, gj, cl, gk, gl, gm int32
	var v, gn, gp, gq, gr, cm, cn, co, B, cp, cq, cr, cs, gs, gt, gu int32
	var as, gv, gw, at, ct, cu, cv, cw, cx, cy, cz, gx, gy, gz, gA, au int32
	var gB, gC, av, cA, cB, gD, cC, cD, cE, gE, cF, cG, cH, cI, a9, gF int32
	var gG, cJ, aw, cK, gH, ba, cL, gI, gJ, C, gK, gL, gM, cM, cN, cO int32
	var gN, gO, gP, gQ, cP, cQ, cR, gR, bb, cS, gS, gT, D, gU, gV, gW int32
	var cT, cU, cV, cW, gX, gY, cX, gZ, g0, g1, ab, cY, cZ, g2, c0, g3 int32
	var g4, g5, c1, g6, g7, c2, g8, g9, ha, q, hb, hc, hd, he, c3, c4 int32
	var T, c5, hf, bc, c6, hg, hh, r, hi, hj, c7, c8, c9, hk, bd, aN int32
	var da, G, hl, hm, hn, db, dc, dd, ho, hp, de, hq, hr, hs, ac, df int32
	var dg, ht, dh, hu, hv, di, hw, hx, hy, w, hz, hA, dj, dk, dl, hB int32
	var be, aO, dm, H, hC, hD, hE, dn, do, dp, hF, hG, dq, hH, hI, hJ int32
	var x, hK, dr, ds, hL, hM, hN, hO, dt, aP, du, dv, dw, hP, hQ, dx int32
	var hR, hS, hT, ad, dy, dz, dA, hU, dB, hV, hW, dC, hX, hY, hZ, I int32
	var h0, dD, dE, dF, dG, dH, dI, h1, h2, h3, dJ, h4, h5, dK, h6, h7 int32
	var h8, p, h9, dL, bf, ia, ib, ic, id, ax, bg, dM, dN, ie, dO, ig int32
	var ih, ii, ij, ik, dP, il, dQ, im, ay, in, dR, dS, az, dT, dU, dV int32
	var io, ip, iq, ir, dW, is, bh, it, aA, dX, dY, iu, iv, iw, ix, iy int32
	var dZ, d0, iz, iA, d1, iB, iC, iD, ae, d2, d3, iE, d4, iF, iG, iH int32
	var J, iI, bi, d5, iJ, iK, d6, d7, iL, bj, d8, iM, iN, iO, d9, ea int32
	var iP, iQ, iR, eb, ec, ed, iS, iT, iU, z, iV, ee, iW, ef, iX, iY int32
	var E, aQ, eg, iZ, i0, bk, bl, eh, ei, ej, ek, af, aB, el, em, en int32
	var eo, ep, eq, er, es, i1, i2, et, i3, eu, i4, o, ev, i5, i6, ew int32
	var i7, i8, i9, ag, ex, ey, ja, jb, jc, aC, jd, je, aD, ez, eA, eB int32
	var eC, eD, eE, eF, eG, jf, jg, eH, jh, ji, jj, U, jk, jl, jm, eI int32
	var eJ, eK, jn, jo, eL, jp, jq, jr, V, js, jt, ju, eM, eN, eO, jv int32
	var jw, eP, jx, jy, jz, W, jA, jB, jC, eQ, eR, X, eS, jD, jE, eT int32
	var jF, jG, jH, ah, eU, eV, jI, eW, jJ, jK, jL, eX, s, t, u, eY int32
	var eZ, jM, e0, e1, e2, aE, aF, e3, e4, K, L, N, O, P, Q, R int32
	var aR, aS, aT, e5, e6, bm, g, h, i, j, k, l, e7, ai, aj, ak int32
	var aG, al, am, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, aU, fi, fj int32
	var aV, fk, fl, aH int32
	var jN int64
	var jO float64
	_, _, _ = fv, fA, fD
	fm = m.G0
	n = fm - 80
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = 0
	bn = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = fn
	jN = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = jN
	if l3 == 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto n
	}
	if aW == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 34352
	fA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bC = Y + 5792
aE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bC
	if l2 < 1 {
		goto aF
	}
	bD = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bD
	if l2 < 1 {
		goto aH
	}
	bE = Y + 24710
aI:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, Y+98279, n)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aL == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	bH = m.G1
	Fn393(m, bH+34341, 6261, bH+1936)
	a = m.M
	aH = 0
h:
	m.G0 = n + 80
	return aH
p:
	if ai == 0 {
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if am == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aU == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if aV == 0 {
		aH = aj
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		aH = aj
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		aH = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	aH = aj
	goto h
a:
	e7 = m.G1
	Fn393(m, e7+34341, l, e7+1936)
	a = m.M
	ai = g
	aj = 0
	ak = h
	aG = i
	al = j
	am = k
	goto p
L:
	bm = 0
	g = bm
	h = bm
	i = f
	j = e6
	k = bm
	l = 6280
	goto a
v:
	e6 = 0
	goto L
w:
	fH = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[20])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if bL == 0 {
		goto aJ
	}
	fJ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, y, bK)
	a = m.M
	A = fJ
aK:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if A == 0 {
		goto aL
	}
	if 1073741823 < aM {
		goto M
	}
	bM = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fM = m.G43
	if fL == fM {
		goto aM
	}
	bR = n + 60
	Z = 0
	ap = A
	bS = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = Z
	d = Fn404(m, ap, bR, bS)
	a = m.M
	if Z == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	a6 = 0
	if d == a6 {
		e6 = a6
		goto L
	}
	fN = m.G5
	if d != fN {
		goto aO
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[21])))
	fQ = m.G5
	a7 = 6282
	aq = m.Env.PyNumber_Add(m, fP, an)
	a = m.M
	if aq == 0 {
		aR = fQ
		aS = a6
		aT = a7
		goto i
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bX
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aq
	fR = m.G25
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ar = Fn404(m, fS, n+60, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	fT = m.G5
	if ar == 0 {
		aR = fT
		aS = bX
		aT = a7
		goto i
	}
	a8 = 0
	Fn406(m, ar, a8, a8)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	fU = m.G5
	if 1073741823 < b0 {
		aR = fU
		aS = a8
		aT = a7
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1
	b2 = m.G5
	S = 0
	b3 = 6282
	if b1 == S {
		K = b2
		L = ar
		N = S
		O = f
		P = S
		Q = S
		R = b3
		goto c
	}
	g = b2
	h = S
	i = f
	j = S
	k = S
	l = b3
	goto a
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aQ
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, bI, fF)
	a = m.M
	if fG == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bJ = Fn415(m, a3)
	a = m.M
	if bJ == 0 {
		goto v
	}
	y = bJ
	goto w
j:
	an = *(*int32)(unsafe.Add(a, uint32(n)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bz + 1
aR:
	bA = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[19])))
	fz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a3, fz)
	a = m.M
	if ao == 0 {
		goto aP
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		y = ao
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
	y = ao
	goto w
H:
	switch l2 + -1 {
	case 0:
		a1 = 0
		goto P
	case 1:
		goto aS
	default:
		goto aC
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if aJ == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto g
I:
	aZ = 0
	fo = m.G1
	fp = Fn529(m, l3, l1+l2<<2, n+56, aZ, n+72, l2, aW, fo+34352, aZ)
	a = m.M
	if fp < aZ {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if bq != 0 {
		a0 = bq
		goto aT
	}
	fq = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < br {
		goto aU
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = br + 1
aU:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = bs
	a0 = bs
aT:
	if l2 != 0 {
		f = a0
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if fs != 0 {
		f = a0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aI + 34352
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aI + 6863
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = aI + 98896
	ft = m.G10
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, aI+98279, n+32)
	a = m.M
	goto n
J:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bp {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bp + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = aY
	goto I
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bo {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bo + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aX
	goto J
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bw + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = a2
	if a1 != 0 {
		f = a1
		goto j
	}
	fw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bx {
		goto aY
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bx + 1
aY:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = by
	f = by
	goto j
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aK
	a1 = aK
	goto P
aD:
	bC = Y + 6863
	goto aE
aF:
	bD = 1
	goto aG
aH:
	bE = Y + 98896
	goto aI
aJ:
	fK = m.Env.PyObject_GetAttr(m, y, bK)
	a = m.M
	A = fK
	goto aK
i:
	e5 = 0
	g = aR
	h = e5
	i = f
	j = aS
	k = e5
	l = aT
	goto a
c:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	g = K
	h = N
	i = O
	j = P
	k = Q
	l = R
	goto a
y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e3 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = aF
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e4
	if e4 != 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = aF
		goto a
	}
	K = d
	L = aE
	N = b
	O = f
	P = c
	Q = e
	R = aF
	goto c
a0:
	jM = m.G5
	if aQ <= 1073741823 {
		goto a1
	}
	g = d
	h = b
	i = jM
	j = c
	k = e
	l = 6326
	goto a
b:
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eY {
		g = d
		h = b
		i = t
		j = c
		k = e
		l = u
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eZ
	if eZ == 0 {
		K = d
		L = s
		N = b
		O = t
		P = c
		Q = e
		R = u
		goto c
	}
	g = d
	h = b
	i = t
	j = c
	k = e
	l = u
	goto a
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if cq == 0 {
		goto a2
	}
	gs = m.G5
	if e == gs {
		goto a3
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[22])))
	as = m.Env.PyNumber_Add(m, gu, an)
	a = m.M
	if as != 0 {
		goto a4
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6295
	goto a
aL:
	if 1073741823 < aM {
		goto v
	}
	co = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	B = 0
	cp = 6280
	if co == B {
		K = B
		L = y
		N = B
		O = f
		P = B
		Q = B
		R = cp
		goto c
	}
	g = B
	h = B
	i = f
	j = B
	k = B
	l = cp
	goto a
aM:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bN + 1
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bR = n + 56
	Z = a5
	ap = a4
	bS = 2
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a7:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = b5
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = d
	b = m.Env.PyObject_VectorcallMethod(m, fW, n+56, int32(-2147483647), b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	if b == 0 {
		aR = d
		aS = 0
		aT = 6285
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fX = m.G9
	fY = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[24])))
	if b8 == fX {
		goto a8
	}
	fZ = m.G28
	if b8 != fZ {
		goto a9
	}
a8:
	f0 = Fn787(m, b, b9)
	a = m.M
	e = f0
ba:
	if e != 0 {
		goto bb
	}
	ca = 0
	g = d
	h = b
	i = f
	j = ca
	k = ca
	l = 6289
	goto a
a9:
	f1 = m.Env.PyObject_GetItem(m, b, b9)
	a = m.M
	e = f1
	goto ba
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f2 = m.G9
	f3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[25])))
	if cb == f2 {
		goto bc
	}
	f4 = m.G28
	if cb != f4 {
		goto bd
	}
bc:
	f5 = Fn787(m, b, cc)
	a = m.M
	c = f5
be:
	if c != 0 {
		goto bf
	}
	g = d
	h = b
	i = f
	j = 0
	k = e
	l = 6290
	goto a
bd:
	f6 = m.Env.PyObject_GetItem(m, b, cc)
	a = m.M
	c = f6
	goto be
bf:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f7 = m.G9
	f8 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[26])))
	if cd == f7 {
		goto bg
	}
	f9 = m.G28
	if cd != f9 {
		goto bh
	}
bg:
	ga = Fn787(m, b, ce)
	a = m.M
	aa = ga
bi:
	if aa != 0 {
		goto bj
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6291
	goto a
bh:
	gb = m.Env.PyObject_GetItem(m, b, ce)
	a = m.M
	aa = gb
	goto bi
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	gc = m.G5
	gd = m.G31
	ge = m.G30
	if aa == gc {
		goto bk
	}
	F = gd
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ch + 1
bm:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[26])))
	gh = m.Env.PyObject_SetItem(m, b, gg, F)
	a = m.M
	if 0 <= gh {
		goto bn
	}
	s = F
	t = f
	u = 6291
	goto b
bk:
	F = ge
	goto bl
bn:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gi = m.G9
	gj = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[26])))
	if ck == gi {
		goto bo
	}
	gk = m.G28
	if ck != gk {
		goto bp
	}
bo:
	gl = Fn787(m, b, cl)
	a = m.M
	v = gl
bq:
	if v != 0 {
		goto br
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6292
	goto a
bp:
	gm = m.Env.PyObject_GetItem(m, b, cl)
	a = m.M
	v = gm
	goto bq
br:
	gn = m.G31
	if v == gn {
		goto W
	}
	gp = m.G30
	if v == gp {
		goto W
	}
	gq = m.G5
	if v != gq {
		goto bs
	}
W:
	gr = m.G31
	cq = base.B2i32(v == gr)
	goto Q
bs:
	cm = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cm {
		cq = cm
		goto Q
	}
	cn = 6292
	if v != 0 {
		s = v
		t = f
		u = cn
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cn
	goto a
d:
	if aw == 0 {
		goto bt
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		C = e
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
	C = e
z:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[24])))
	gM = m.Env.PyObject_SetItem(m, b, gL, C)
	a = m.M
	if 0 <= gM {
		goto bu
	}
	cM = 6299
	if C != 0 {
		s = C
		t = f
		u = cM
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cM
	goto a
a2:
	cI = m.G31
	a9 = base.B2i32(e == cI)
	if e == cI {
		aw = a9
		goto d
	}
	gF = m.G30
	if e == gF {
		aw = a9
		goto d
	}
	gG = m.G5
	if e == gG {
		aw = a9
		goto d
	}
	cJ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cJ {
		aw = cJ
		goto d
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6299
	goto a
a3:
	gx = m.G5
	if c == gx {
		aw = 0
		goto d
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[27])))
	gA = m.G5
	au = m.Env.PyNumber_Add(m, gz, an)
	a = m.M
	if au != 0 {
		goto bv
	}
	g = d
	h = b
	i = f
	j = c
	k = gA
	l = 6298
	goto a
a4:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = as
	gv = m.G25
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	at = Fn404(m, gw, n+60, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	cv = 6294
	if at == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = cv
		goto a
	}
	cw = 0
	Fn406(m, at, cw, cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cx {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = cv
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cy
	cz = 6294
	if cy == 0 {
		K = d
		L = at
		N = b
		O = f
		P = c
		Q = e
		R = cz
		goto c
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cz
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = au
	gB = m.G25
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	av = Fn404(m, gC, n+60, -2147483647)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	gD = m.G5
	cC = 6297
	if av == 0 {
		g = d
		h = b
		i = f
		j = c
		k = gD
		l = cC
		goto a
	}
	cD = 0
	Fn406(m, av, cD, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	gE = m.G5
	if 1073741823 < cE {
		g = d
		h = b
		i = f
		j = c
		k = gE
		l = cC
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cF
	cG = m.G5
	cH = 6297
	if cF == 0 {
		K = d
		L = av
		N = b
		O = f
		P = c
		Q = cG
		R = cH
		goto c
	}
	g = d
	h = b
	i = f
	j = c
	k = cG
	l = cH
	goto a
bt:
	gH = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[28])))
	cL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cL {
		C = ba
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cL + 1
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[28])))
	C = gJ
	goto z
bu:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	gN = m.G31
	if c == gN {
		goto aa
	}
	gO = m.G30
	if c == gO {
		goto aa
	}
	gP = m.G5
	if c != gP {
		goto bw
	}
aa:
	gQ = m.G31
	cQ = base.B2i32(c == gQ)
bx:
	if cQ == 0 {
		goto by
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		D = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
	D = c
A:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[25])))
	gW = m.Env.PyObject_SetItem(m, b, gV, D)
	a = m.M
	if 0 <= gW {
		goto bz
	}
	cT = 6303
	if D != 0 {
		s = D
		t = f
		u = cT
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = cT
	goto a
bw:
	cP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cP {
		cQ = cP
		goto bx
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6303
	goto a
by:
	gR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[29])))
	cS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cS {
		D = bb
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cS + 1
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[29])))
	D = gT
	goto A
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gX = m.G9
	gY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[30])))
	if cW == gX {
		goto bA
	}
	gZ = m.G28
	if cW != gZ {
		goto bB
	}
bA:
	g0 = Fn787(m, b, cX)
	a = m.M
	ab = g0
bC:
	if ab != 0 {
		goto bD
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6306
	goto a
bB:
	g1 = m.Env.PyObject_GetItem(m, b, cX)
	a = m.M
	ab = g1
	goto bC
bD:
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	g2 = m.G5
	if ab != g2 {
		goto bE
	}
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[30])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[31])))
	g5 = m.Env.PyObject_SetItem(m, b, g3, g4)
	a = m.M
	if !(0 <= g5) {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6307
		goto a
	}
bE:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g6 = m.G9
	g7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[32])))
	if c1 == g6 {
		goto bF
	}
	g8 = m.G28
	if c1 != g8 {
		goto bG
	}
bF:
	g9 = Fn787(m, b, c2)
	a = m.M
	q = g9
bH:
	if q != 0 {
		goto bI
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6310
	goto a
bG:
	ha = m.Env.PyObject_GetItem(m, b, c2)
	a = m.M
	q = ha
	goto bH
bI:
	hb = m.G31
	if q == hb {
		goto ad
	}
	hc = m.G30
	if q == hc {
		goto ad
	}
	hd = m.G5
	if q != hd {
		goto bJ
	}
ad:
	he = m.G31
	c4 = base.B2i32(q == he)
bK:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if c4 != 0 {
		goto bL
	}
	if 1073741823 < T {
		goto ae
	}
	c5 = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	hf = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[15])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c6 {
		r = bc
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c6 + 1
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[15])))
	r = hh
e:
	hi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hj = m.G36
	if hi != hj {
		goto bM
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c7 <= 1073741823 {
		goto bN
	}
	G = r
B:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[32])))
	hn = m.Env.PyObject_SetItem(m, b, hm, G)
	a = m.M
	if 0 <= hn {
		goto bO
	}
	aE = G
	aF = 6310
	goto y
bJ:
	c3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= c3 {
		c4 = c3
		goto bK
	}
	aE = q
	aF = 6310
	goto y
bL:
	if 1073741823 < T {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
	if T == 1073741823 {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		r = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = q
	goto e
af:
	if 1073741823 < bd {
		G = aN
		goto B
	}
	da = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		G = aN
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	G = aN
	goto B
bM:
	c9 = m.Env.PyNumber_Long(m, r)
	a = m.M
	if c9 != 0 {
		goto bP
	}
	s = r
	t = f
	u = 6310
	goto b
bN:
	c8 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	bd = c8
	aN = r
	goto af
bP:
	hk = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = hk
	aN = c9
	goto af
bO:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto ag
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G9
	hp = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[33])))
	if dd == ho {
		goto bQ
	}
	hq = m.G28
	if dd != hq {
		goto bR
	}
bQ:
	hr = Fn787(m, b, de)
	a = m.M
	ac = hr
bS:
	if ac != 0 {
		goto bT
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6311
	goto a
bR:
	hs = m.Env.PyObject_GetItem(m, b, de)
	a = m.M
	ac = hs
	goto bS
bT:
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	ht = m.G5
	if ac == ht {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G9
	hv = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[33])))
	if dh == hu {
		goto bU
	}
	hw = m.G28
	if dh != hw {
		goto bV
	}
bU:
	hx = Fn787(m, b, di)
	a = m.M
	w = hx
bW:
	if w != 0 {
		goto bX
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6312
	goto a
k:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = m.G9
	hG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[33])))
	if dp == hF {
		goto bY
	}
	hH = m.G28
	if dp != hH {
		goto bZ
	}
bY:
	hI = Fn787(m, b, dq)
	a = m.M
	x = hI
b0:
	if x != 0 {
		goto b1
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6316
	goto a
bV:
	hy = m.Env.PyObject_GetItem(m, b, di)
	a = m.M
	w = hy
	goto bW
bX:
	hz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hA = m.G36
	if hz != hA {
		goto b2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if dj <= 1073741823 {
		goto b3
	}
	H = w
C:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[33])))
	hE = m.Env.PyObject_SetItem(m, b, hD, H)
	a = m.M
	if 0 <= hE {
		goto b4
	}
	s = H
	t = f
	u = 6312
	goto b
ai:
	if 1073741823 < be {
		H = aO
		goto C
	}
	dm = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		H = aO
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = aO
	goto C
b2:
	dl = m.Env.PyNumber_Long(m, w)
	a = m.M
	if dl != 0 {
		goto b5
	}
	aE = w
	aF = 6312
	goto y
b3:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	be = dk
	aO = w
	goto ai
b5:
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	be = hB
	aO = dl
	goto ai
b4:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto k
bZ:
	hJ = m.Env.PyObject_GetItem(m, b, dq)
	a = m.M
	x = hJ
	goto b0
b1:
	hK = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[16])))
	if x != dr {
		goto b6
	}
	aP = 1
D:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if aP == 0 {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hP = m.G9
	hQ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[34])))
	if dw == hP {
		goto b7
	}
	hR = m.G28
	if dw != hR {
		goto b8
	}
b7:
	hS = Fn787(m, b, dx)
	a = m.M
	ad = hS
b9:
	dy = 6317
	if ad == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = dy
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		goto ak
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	hU = m.G5
	if ad == hU {
		goto ca
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hV = m.G9
	hW = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[34])))
	if dB == hV {
		goto cb
	}
	hX = m.G28
	if dB != hX {
		goto cc
	}
cb:
	hY = Fn787(m, b, dC)
	a = m.M
	I = hY
cd:
	if I == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = dy
		goto a
	}
	h0 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[35])))
	if I != dD {
		goto ce
	}
	dF = 0
cf:
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	if dF != 0 {
		goto E
	}
ca:
	dI = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[33])))
	h2 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[36])))
	h3 = m.Env.PyObject_SetItem(m, b, h1, h2)
	a = m.M
	if 0 <= h3 {
		goto E
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6318
	goto a
b6:
	ds = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hL = m.G36
	if ds == hL {
		hM = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aP = hM & 1
		goto D
	}
	hN = m.G35
	if ds == hN {
		jO = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aP = base.F64_eq(jO, float64(0))
		goto D
	}
	hO = m.Env.PyObject_RichCompare(m, x, dr, int32(2))
	a = m.M
	dt = Fn428(m, hO)
	a = m.M
	if 0 <= dt {
		aP = dt
		goto D
	}
	s = x
	t = f
	u = 6316
	goto b
f:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if az == 0 {
		goto cg
	}
	dV = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[34])))
	ip = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[37])))
	iq = m.Env.PyObject_SetItem(m, b, io, ip)
	a = m.M
	if 0 <= iq {
		goto ch
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6324
	goto a
an:
	az = 1
	goto f
ci:
	s = I
	t = f
	u = 6317
	goto b
E:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h4 = m.G9
	h5 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[34])))
	if dJ == h4 {
		goto cj
	}
	h6 = m.G28
	if dJ != h6 {
		goto ck
	}
cj:
	h7 = Fn787(m, b, dK)
	a = m.M
	p = h7
cl:
	if p != 0 {
		goto cm
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6322
	goto a
b8:
	hT = m.Env.PyObject_GetItem(m, b, dx)
	a = m.M
	ad = hT
	goto b9
cc:
	hZ = m.Env.PyObject_GetItem(m, b, dC)
	a = m.M
	I = hZ
	goto cd
ce:
	dE = m.Env.PyUnicode_Contains(m, dD, I)
	a = m.M
	if dE < 0 {
		goto ci
	}
	dF = base.B2i32(dE != 1)
	goto cf
ck:
	h8 = m.Env.PyObject_GetItem(m, b, dK)
	a = m.M
	p = h8
	goto cl
cm:
	h9 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[38])))
	if p == dL {
		goto an
	}
	bf = 0
	ia = m.G5
	if p == ia {
		az = bf
		goto f
	}
	ib = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ic = m.G17
	if ib != ic {
		goto cn
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if id != 1 {
		az = bf
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bg = ax & 32
	dM = int32(uint32(ax)>>2) & 7
	if dM == 1 {
		goto co
	}
	if dM != 2 {
		goto cp
	}
	if bg == 0 {
		goto cq
	}
	if ax&64 != 0 {
		goto cr
	}
	dN = 28
cs:
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(p+dN))))
	ay = ie
l:
	if ay == 110 {
		goto an
	}
	az = bf
	goto f
cn:
	in = m.Env.PyObject_RichCompare(m, p, dL, int32(2))
	a = m.M
	dR = Fn428(m, in)
	a = m.M
	if 0 <= dR {
		az = dR
		goto f
	}
	dS = 6322
	if p != 0 {
		s = p
		t = f
		u = dS
		goto b
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = dS
	goto a
cp:
	if bg == 0 {
		goto ct
	}
	if ax&64 != 0 {
		goto cu
	}
	dP = 28
cv:
	dQ = p + dP
cw:
	im = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ay = im
	goto l
cq:
	ij = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(ij))))
	ay = ik
	goto l
co:
	if bg == 0 {
		goto cx
	}
	if ax&64 != 0 {
		goto cy
	}
	dO = 28
cz:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(p+dO))))
	ay = ig
	goto l
cr:
	dN = 20
	goto cs
cx:
	ih = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	ay = ii
	goto l
cy:
	dO = 20
	goto cz
ct:
	il = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dQ = il
	goto cw
cu:
	dP = 20
	goto cv
m:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G9
	jE = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[39])))
	if eS == jD {
		goto cA
	}
	jF = m.G28
	if eS != jF {
		goto cB
	}
cA:
	jG = Fn787(m, b, eT)
	a = m.M
	ah = jG
cC:
	if ah != 0 {
		goto cD
	}
	g = d
	h = b
	i = X
	j = c
	k = e
	l = 6339
	goto a
ao:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G9
	i6 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[40])))
	if ev == i5 {
		goto cE
	}
	i7 = m.G28
	if ev != i7 {
		goto cF
	}
cE:
	i8 = Fn787(m, b, ew)
	a = m.M
	ag = i8
cG:
	if ag != 0 {
		goto cH
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6327
	goto a
F:
	iV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[41])))
	iW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if ef == 0 {
		goto cI
	}
	iX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, z, ee)
	a = m.M
	E = iX
cJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if E == 0 {
		goto a0
	}
	if 1073741823 < aQ {
		goto ap
	}
	eg = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	iZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i0 = m.G43
	if iZ == i0 {
		goto cK
	}
	af = 0
	aB = E
	el = n + 60
	em = -2147483648
cL:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = en
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = af
	eo = Fn404(m, aB, el, em)
	a = m.M
	if af == en {
		goto G
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ep {
		goto G
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eq
	if eq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	i1 = m.G5
	if eo != 0 {
		goto cM
	}
	g = d
	h = b
	i = i1
	j = c
	k = e
	l = 6326
	goto a
cg:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G9
	iA = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[40])))
	if d0 == iz {
		goto cN
	}
	iB = m.G28
	if d0 != iB {
		goto cO
	}
cN:
	iC = Fn787(m, b, d1)
	a = m.M
	ae = iC
cP:
	if ae != 0 {
		goto cQ
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6334
	goto a
ch:
	ir = m.G5
	if f != ir {
		o = f
		goto ao
	}
	dW = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	bh = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[42])))
	it = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, is, bh, it)
	a = m.M
	if aA == 0 {
		goto cR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		z = aA
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX + 1
	z = aA
	goto F
cR:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ar
	}
	iu = m.G11
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.G5
	ix = m.Env.PyErr_GivenExceptionMatches(m, dY, iv)
	a = m.M
	if ix != 0 {
		goto cS
	}
	g = d
	h = b
	i = iw
	j = c
	k = e
	l = 6326
	goto a
ar:
	iy = m.G5
	dZ = Fn415(m, bh)
	a = m.M
	if dZ != 0 {
		z = dZ
		goto F
	}
	g = d
	h = b
	i = iy
	j = c
	k = e
	l = 6326
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
cO:
	iD = m.Env.PyObject_GetItem(m, b, d1)
	a = m.M
	ae = iD
	goto cP
cQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	iE = m.G5
	if ae != iE {
		goto cT
	}
	d4 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[40])))
	iG = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[13])))
	iH = m.Env.PyObject_SetItem(m, b, iF, iG)
	a = m.M
	if !(0 <= iH) {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6335
		goto a
	}
cT:
	J = m.Env.PyList_New(m, int32(2))
	a = m.M
	if J == 0 {
		g = d
		h = b
		i = f
		j = c
		k = e
		l = 6336
		goto a
	}
	iI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[43])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d5 {
		d6 = bi
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d5 + 1
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[43])))
	d6 = iK
cU:
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6
	iL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[16])))
	d8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d8 {
		d9 = bj
		ea = d7
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d8 + 1
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[16])))
	iO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = iN
	ea = iO
cV:
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = d9
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[44])))
	iR = m.Env.PyObject_SetItem(m, b, iQ, J)
	a = m.M
	if !(0 <= iR) {
		s = J
		t = f
		u = 6336
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto at
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
at:
	ed = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[45])))
	iT = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[46])))
	iU = m.Env.PyObject_SetItem(m, b, iS, iT)
	a = m.M
	if 0 <= iU {
		X = f
		goto m
	}
	g = d
	h = b
	i = f
	j = c
	k = e
	l = 6337
	goto a
cI:
	iY = m.Env.PyObject_GetAttr(m, z, ee)
	a = m.M
	E = iY
	goto cJ
cK:
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eh + 1
cW:
	ei = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ei + 1
cX:
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ej {
		goto au
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ek
	if ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	af = bl
	aB = bk
	el = n + 56
	em = 1
	goto cL
cM:
	i2 = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < et {
		goto av
	}
	i3 = m.G5
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = eu
	if eu != 0 {
		goto av
	}
	i4 = m.G5
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
av:
	o = eo
	goto ao
cF:
	i9 = m.Env.PyObject_GetItem(m, b, ew)
	a = m.M
	ag = i9
	goto cG
cH:
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto aw
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	ja = m.G5
	if ag == ja {
		goto cY
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[47])))
	aC = m.Env.PyNumber_Add(m, jc, an)
	a = m.M
	if aC != 0 {
		goto cZ
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6329
	goto a
cY:
	eG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jf = m.G9
	jg = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[40])))
	if eG == jf {
		goto c0
	}
	jh = m.G28
	if eG != jh {
		goto c1
	}
c0:
	ji = Fn787(m, o, eH)
	a = m.M
	U = ji
c2:
	if U != 0 {
		goto c3
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6330
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = aC
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	aD = Fn404(m, je, n+60, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ez {
		goto ax
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eA
	if eA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	eB = 6328
	if aD == 0 {
		g = d
		h = b
		i = o
		j = c
		k = e
		l = eB
		goto a
	}
	eC = 0
	Fn406(m, aD, eC, eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		g = d
		h = b
		i = o
		j = c
		k = e
		l = eB
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eE
	eF = 6328
	if eE == 0 {
		K = d
		L = aD
		N = b
		O = o
		P = c
		Q = e
		R = eF
		goto c
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = eF
	goto a
c1:
	jj = m.Env.PyObject_GetItem(m, o, eH)
	a = m.M
	U = jj
	goto c2
c3:
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[40])))
	jm = m.Env.PyObject_SetItem(m, b, jl, U)
	a = m.M
	if !(0 <= jm) {
		s = U
		t = o
		u = 6330
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ay:
	eK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jn = m.G9
	jo = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[44])))
	if eK == jn {
		goto c4
	}
	jp = m.G28
	if eK != jp {
		goto c5
	}
c4:
	jq = Fn787(m, o, eL)
	a = m.M
	V = jq
c6:
	if V != 0 {
		goto c7
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6331
	goto a
c5:
	jr = m.Env.PyObject_GetItem(m, o, eL)
	a = m.M
	V = jr
	goto c6
c7:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[44])))
	ju = m.Env.PyObject_SetItem(m, b, jt, V)
	a = m.M
	if !(0 <= ju) {
		s = V
		t = o
		u = 6331
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
az:
	eO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jv = m.G9
	jw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[45])))
	if eO == jv {
		goto c8
	}
	jx = m.G28
	if eO != jx {
		goto c9
	}
c8:
	jy = Fn787(m, o, eP)
	a = m.M
	W = jy
da:
	if W != 0 {
		goto db
	}
	g = d
	h = b
	i = o
	j = c
	k = e
	l = 6332
	goto a
c9:
	jz = m.Env.PyObject_GetItem(m, o, eP)
	a = m.M
	W = jz
	goto da
db:
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[45])))
	jC = m.Env.PyObject_SetItem(m, b, jB, W)
	a = m.M
	if !(0 <= jC) {
		s = W
		t = o
		u = 6332
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eQ {
		X = o
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eR
	if eR != 0 {
		X = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = o
	goto m
cB:
	jH = m.Env.PyObject_GetItem(m, b, eT)
	a = m.M
	ah = jH
	goto cC
cD:
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		goto aA
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eV
	if eV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	jI = m.G5
	if ah != jI {
		goto dc
	}
	eW = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[39])))
	jK = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[13])))
	jL = m.Env.PyObject_SetItem(m, b, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		g = d
		h = b
		i = X
		j = c
		k = e
		l = 6340
		goto a
	}
dc:
	eX = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(eX <= 1073741823) {
		ai = d
		aj = b
		ak = b
		aG = X
		al = c
		am = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = eX + 1
	ai = d
	aj = b
	ak = b
	aG = X
	al = c
	am = e
	goto p
a1:
	e0 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e0
	e1 = m.G5
	e2 = 6326
	if e0 != 0 {
		g = d
		h = b
		i = e1
		j = c
		k = e
		l = e2
		goto a
	}
	K = d
	L = z
	N = b
	O = e1
	P = c
	Q = e
	R = e2
	goto c
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, g8, b, c, g9, ha, bo, cq, hb, hc, hd, cr, he, cs, hf, hg int32
	var ct, cu, cv, hh, bp, hi, an, cw, cx, hj, hk, hl, cy, bq, cz, cA int32
	var hm, br, hn, ao, cB, cC, ho, hp, hq, cD, bs, bt, hr, cE, cF, bu int32
	var bv, bw, bx, cG, hs, ht, by, bz, cH, hu, bA, cI, cJ, cK, cL, cM int32
	var cN, cO, E, hv, cP, hw, cQ, hx, hy, i, aE, cR, cS, hz, hA, aF int32
	var aG, cT, cU, cV, cW, T, ap, cX, cY, hB, cZ, F, c0, c1, aH, c2 int32
	var c3, c4, hC, c5, c6, G, hD, c7, c8, c9, y, da, hE, db, dc, H int32
	var dd, de, df, aI, hF, I, dg, hG, aJ, aK, dh, di, dj, dk, aq, U int32
	var dl, dm, bB, V, dn, do, dp, dq, dr, ds, dt, du, dv, hH, aL, dw int32
	var dx, bC, bD, aM, dy, W, bE, dz, dA, hI, bF, J, hJ, dB, bG, dC int32
	var bH, dD, hK, aN, aO, aP, hL, dE, hM, dF, X, Y, ar, Z, aQ, dG int32
	var hN, hO, hP, bI, as, dH, dI, bJ, dJ, dK, dL, dM, dN, dO, hQ, dP int32
	var aR, dQ, dR, hR, bK, bL, aa, n, ab, dS, aS, dT, dU, dV, dW, dX int32
	var dY, dZ, bM, d0, hS, d1, hT, d2, hU, hV, d3, hW, hX, j, at, z int32
	var o, A, hY, hZ, h0, h1, h2, bN, d4, d5, h3, h4, h5, h6, bO, ac int32
	var p, q, d6, aT, d7, d8, d9, ea, au, aU, eb, ec, aV, ed, ee, ef int32
	var aW, eg, eh, ei, aX, ej, ek, el, aY, em, en, eo, ep, eq, er, es int32
	var h7, et, h8, eu, h9, ia, ib, ev, ic, id, ie, ig, K, ew, ex, bP int32
	var ey, ez, eA, eB, eC, ih, aZ, eD, eE, bQ, bR, eF, eG, eH, ii, ij int32
	var ik, eI, il, im, in, io, L, eJ, eK, bS, eL, eM, eN, eO, eP, ip int32
	var a0, eQ, eR, bT, bU, a1, eS, av, iq, ir, N, bV, bW, eT, eU, is int32
	var it, B, iu, iv, a2, a3, eV, eW, eX, eY, aw, ad, eZ, e0, iw, e1 int32
	var bX, e2, e3, e4, e5, e6, bY, e7, e8, O, e9, bZ, ix, iy, k, fa int32
	var fb, fc, fd, iz, iA, iB, iC, fe, ff, fg, fh, fi, b0, a4, fj, a5 int32
	var iD, iE, b1, iF, fk, iG, iH, r, fl, iI, iJ, a6, b2, fm, fn, fo int32
	var fp, ax, fq, b3, fr, iK, fs, ae, ft, fu, b4, fv, fw, fx, fy, b5 int32
	var fz, fA, iL, b6, P, iM, fB, b7, fC, b8, fD, iN, b9, s, t, Q int32
	var fE, fF, iO, iP, fG, fH, fI, fJ, a7, fK, fL, fM, fN, fO, fP, C int32
	var ca, fQ, af, fR, ag, fS, u, g, fT, iQ, cb, iR, ay, fU, fV, iS int32
	var iT, iU, fW, v, iV, fX, iW, fY, iX, iY, h, fZ, f0, iZ, i0, i1 int32
	var i2, f1, i3, f2, cc, f3, cd, ce, f4, f5, cf, f6, i4, az, f7, cg int32
	var ch, f8, i5, f9, ci, ah, i6, i7, i8, a8, cj, ga, ck, gb, i9, gc int32
	var cl, gd, ja, ge, aA, cm, jb, a9, gf, gg, gh, jc, jd, ba, gi, gj int32
	var gk, gl, gm, gn, bb, gp, bc, gq, ai, je, jf, aj, gr, w, jg, gs int32
	var gt, cn, gu, aB, gv, co, gw, aC, aD, gx, cp, gy, gz, gA, gB, bd int32
	var gC, gD, gE, gF, gG, gH, ak, be, bf, jh, ji, bg, gI, gJ, gK, gL int32
	var gM, gN, bh, D, R, S, gO, bi, gP, gQ, gR, gS, gT, gU, d, e int32
	var f, bj, gV, gW, al, x, am, bk, gX, gY, bl, gZ, g0, g1, g2, bm int32
	var g3, g4, jj, g5, jk, g6 int32
	var g7, bn int64
	_, _ = jd, ji
	l = 0
	g8 = m.G0
	b = g8 - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g9 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	default:
		g6 = l
	}
ba:
	m.G0 = b + 48
	return g6
c:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g6 = jk
	goto ba
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4723(m, l0)
	a = m.M
	goto c
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bk == 0 {
		goto m
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gX {
		goto m
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gY
	if gY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gZ {
		goto n
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g0
	if g0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g1 {
		goto o
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g2
	if g2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bm == 0 {
		goto p
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g3 {
		goto p
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g4
	if g4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	jj = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if jj == 0 {
		goto b
	}
	g5 = m.G1
	Fn4925(m)
	a = m.M
	Fn4709(m, g5+31172, am, g5+1425)
	a = m.M
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bj == 0 {
		al = d
		x = e
		am = f
		goto d
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gV {
		al = d
		x = e
		am = f
		goto d
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gW
	if gW != 0 {
		al = d
		x = e
		am = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	al = d
	x = e
	am = f
	goto d
ad:
	iL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b6 = iL
bb:
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	if P == 0 {
		goto bc
	}
	iM = m.G5
	if P != iM {
		goto bd
	}
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if fB != 0 {
		b6 = fB
		goto bb
	}
	b7 = 0
	b9 = b7
	s = b7
	t = b7
be:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fE + 1
bf:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	fG = m.Env.PyObject_VectorcallMethod(m, iP, b+4, int32(-2147483647), fF)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fH {
		goto ae
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fI
	if fI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if fG == 0 {
		goto bg
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fG
	if a7 == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		goto r
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if t == 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fO {
		goto b
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fP
	if fP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
af:
	iu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iv = m.G43
	if iu == iv {
		goto bh
	}
	aw = B
	ad = 0
	eZ = b + 8
	e0 = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	iw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw
	e1 = 0
	bX = Fn4697(m, aw, eZ, e0, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	if ad == e1 {
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		goto s
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e5 {
		goto ag
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e6
	if e6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if bX != 0 {
		goto bj
	}
	d = l1
	e = e4
	f = 483
	goto a
bk:
	is = m.G4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetObject(m, it, c6)
	a = m.M
	d = l1
	e = aH
	f = aE
	goto a
f:
	bV = 0
	bW = 494
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		d = l1
		e = bV
		f = bW
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		d = l1
		e = bV
		f = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	d = l1
	e = bV
	f = bW
	goto a
bl:
	iq = m.G4
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	m.Env.PyErr_SetObject(m, ir, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	N = y
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	goto b
ah:
	if 1073741823 < bU {
		av = a1
		goto g
	}
	eS = bU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eS
	if eS != 0 {
		av = a1
		goto g
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	av = a1
	goto g
t:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto ai
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	bS = 0
	eL = 494
	if L == bS {
		d = l1
		e = bS
		f = eL
		goto a
	}
	eM = Fn4924(m, l0, L, b+44)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aj
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	if eM == 1 {
		goto bm
	}
	if eM != 0 {
		d = l1
		e = bS
		f = eL
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(eP)))
	bT = eP
	bU = ip
	a1 = bM
	goto ah
bn:
	ij = m.G1
	ik = m.Env.Py_EnterRecursiveCall(m, ij+15237)
	a = m.M
	if ik != 0 {
		goto ak
	}
	eI = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, n, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eI != 0 {
		L = eI
		goto t
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto ak
	}
	im = m.G1
	in = m.G12
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetString(m, io, im+46857)
	a = m.M
ak:
	L = 0
	goto t
h:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		goto b
	}
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(ii))) = eH + 1
	goto b
al:
	if 1073741823 < bR {
		goto h
	}
	eF = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eF
	if eF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto h
bo:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aV == 0 {
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		goto u
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ef
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aW == ef {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ei
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == ei {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = at
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	if aY == em {
		goto x
	}
	en = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < en {
		goto x
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eo
	if eo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		goto z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if o == 0 {
		goto h
	}
	h7 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[49])))
	h8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(h8)+64))
	if eu != 0 {
		goto bp
	}
	h9 = m.Env.PyObject_Call(m, o, et, int32(0))
	a = m.M
	K = h9
am:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto an
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	bP = 0
	ey = 494
	if K == bP {
		d = l1
		e = bP
		f = ey
		goto a
	}
	ez = Fn4924(m, l0, K, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	if ez == 1 {
		goto bq
	}
	if ez != 0 {
		d = l1
		e = bP
		f = ey
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(eC)))
	bQ = eC
	bR = ih
	goto al
e:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ac
	if aT == 0 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d7 {
		goto A
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d8
	if d8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	au = 0
	aU = 494
	if q == au {
		d = l1
		e = au
		f = aU
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eb {
		d = l1
		e = au
		f = aU
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	if ec != 0 {
		d = l1
		e = au
		f = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = l1
	e = au
	f = aU
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hY = m.G31
	if j == hY {
		goto ap
	}
	hZ = m.G30
	if j == hZ {
		goto ap
	}
	h0 = m.G5
	if j != h0 {
		goto br
	}
ap:
	h1 = m.G31
	bN = base.B2i32(j == h1)
bs:
	d4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	if bN < 0 {
		ac = at
		p = z
		q = A
		goto e
	}
	if bN != 0 {
		goto bo
	}
	h3 = m.Env.PyThreadState_Get(m)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4719(m, h3, h4, h5, h6)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	ac = at
	p = z
	q = A
	goto e
bt:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hV
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	hW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hW
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d3
	hX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto c
D:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bL
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	if aS == dT {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if ab == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d0
	if n == d0 {
		av = bM
		goto g
	}
	hS = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[49])))
	hT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hT)+64))
	if d2 != 0 {
		goto bn
	}
	hU = m.Env.PyObject_Call(m, n, d1, int32(0))
	a = m.M
	L = hU
	goto t
bu:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bK = hR
	bL = aN
	aa = aO
	n = W
	ab = aP
	goto D
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dQ {
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dR
	if dR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
ar:
	aQ = 0
	Fn4672(m, aQ)
	a = m.M
	Fn4672(m, aQ)
	a = m.M
	Fn4672(m, dF)
	a = m.M
	Fn4672(m, aQ)
	a = m.M
	dG = m.G1
	Fn4709(m, dG+31125, 495, dG+1425)
	a = m.M
	Fn4888(m, l1, b+40, b+28, b+32)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hP
	bI = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	if bI == aQ {
		ac = X
		p = Y
		q = Z
		goto e
	}
	as = Fn4745(m, ar, bI, 0)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	if as == dL {
		ac = X
		p = Y
		q = Z
		goto e
	}
	dM = Fn4924(m, l0, as, b+44)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	if dM == 1 {
		goto bt
	}
	if dM != 0 {
		ac = X
		p = Y
		q = Z
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	j = hQ
	at = X
	z = Y
	o = dP
	A = Z
	goto C
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bF = hI
bw:
	J = *(*int32)(unsafe.Add(a, uint32(bF)))
	if J == 0 {
		goto bx
	}
	hJ = m.G5
	if J != hJ {
		goto by
	}
bx:
	dB = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if dB != 0 {
		bF = dB
		goto bw
	}
	bG = 0
	aN = bG
	aO = bG
	aP = bG
bz:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dE = Fn4924(m, l0, hL, b+44)
	a = m.M
	if dE == 1 {
		goto bv
	}
	if dE == 0 {
		goto bu
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dF = hM
	X = aN
	Y = aO
	ar = W
	Z = aP
	goto ar
aw:
	if 1073741823 < bD {
		W = aM
		goto l
	}
	dy = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dy
	if dy != 0 {
		W = aM
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	W = aM
	goto l
ax:
	hv = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[50])))
	hw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cQ == 0 {
		goto bA
	}
	hx = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, E, cP)
	a = m.M
	i = hx
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	aE = 494
	if i != 0 {
		goto bC
	}
	d = l1
	e = 0
	f = aE
	goto a
ay:
	d = l1
	e = 0
	f = 494
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cM
	if l2 != 0 {
		goto bD
	}
	d = l1
	e = cM
	f = 494
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	if l2 == 0 {
		goto ay
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cJ {
		goto h
	}
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cK
	bQ = l2
	bR = cK
	goto al
a7:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bn
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bn
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bn
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hu
	if l2 == 0 {
		ac = bz
		p = by
		q = bA
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cI {
		j = l2
		at = bz
		z = by
		o = cH
		A = bA
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cI + 1
	j = l2
	at = bz
	z = by
	o = cH
	A = bA
	goto C
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = g7
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g7
	if l2 != 0 {
		goto bE
	}
	dF = 0
	X = bv
	Y = bu
	ar = bx
	Z = bw
	goto ar
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hr
	if l2 == 0 {
		N = bt
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		W = bt
		goto l
	}
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cF
	bC = l2
	bD = cF
	aM = bt
	goto aw
az:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	cA = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[51])))
	br = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[52])))
	hn = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hm, br, hn)
	a = m.M
	if ao == cz {
		goto bF
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	E = ao
	goto ax
a4:
	if l2 != 0 {
		goto ad
	}
	d = l1
	e = 0
	f = 488
	goto a
a3:
	ha = m.G5
	if l2 == ha {
		goto bH
	}
	bo = 0
	cq = 449
	if l2 == bo {
		d = l1
		e = bo
		f = cq
		goto a
	}
	hb = m.G1
	hc = m.G10
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetString(m, hd, hb+64609)
	a = m.M
	d = l1
	e = bo
	f = cq
	goto a
bH:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	he = m.G5
	if cr == he {
		goto az
	}
	cs = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[53])))
	ct = Fn4934(m, cr, hg)
	a = m.M
	if !(cs <= ct) {
		d = l1
		e = cs
		f = 482
		goto a
	}
	if ct == 0 {
		goto az
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	cv = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[51])))
	bp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[54])))
	hi = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bp, hi)
	a = m.M
	if an == cu {
		goto bI
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	B = an
	goto af
bI:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aA
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, cx, hk)
	a = m.M
	if hl != 0 {
		goto bK
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	d = l1
	e = cy
	f = 483
	goto a
aA:
	bq = Fn4712(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bq != 0 {
		B = bq
		goto af
	}
	d = l1
	e = 0
	f = 483
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bF:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto aB
	}
	ho = m.G11
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, cC, hp)
	a = m.M
	if hq != 0 {
		goto bL
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	d = l1
	e = cD
	f = 494
	goto a
aB:
	bs = Fn4712(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	if bs != 0 {
		E = bs
		goto ax
	}
	goto ay
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cG {
		bK = l2
		bL = bv
		aa = bu
		n = bx
		ab = bw
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cG + 1
	bK = l2
	bL = bv
	aa = bu
	n = bx
	ab = bw
	goto D
bD:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cN {
		av = cL
		goto g
	}
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cO
	bT = l2
	bU = cO
	a1 = cL
	goto ah
bA:
	hy = m.Env.PyObject_GetAttr(m, E, cP)
	a = m.M
	i = hy
	goto bB
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cR {
		goto aC
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cS
	if cS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hA = m.G43
	if hz == hA {
		goto bM
	}
	T = 0
	ap = i
	cX = b + 8
	cY = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	hB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	cZ = 0
	F = Fn4697(m, ap, cX, cY, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	if T == cZ {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c2 {
		goto aD
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3
	if c3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	if F == c4 {
		d = l1
		e = aH
		f = aE
		goto a
	}
	hC = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	G = m.Env.X_PyType_Lookup(m, c5, c6)
	a = m.M
	if G == 0 {
		goto bk
	}
	hD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(hD)+136))
	if c7 != 0 {
		goto bO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		y = G
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = c8 + 1
	y = G
aE:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[56])))
	H = m.Env.X_PyType_Lookup(m, db, dc)
	a = m.M
	if H == da {
		goto bl
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+136))
	if de != 0 {
		goto bP
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = df + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	I = H
	dg = dd
bR:
	hG = m.G43
	if dg == hG {
		goto bS
	}
	aq = I
	U = 0
	dl = b + 8
	dm = -2147483648
bT:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = Fn4697(m, aq, dl, dm, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	if U == bB {
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto J
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto aF
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	if V == dr {
		N = y
		goto f
	}
	ds = Fn4924(m, l0, V, b+44)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dt {
		goto aG
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = du
	if du != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if ds == 1 {
		goto bU
	}
	if ds != 0 {
		N = y
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(dv)))
	bC = dv
	bD = hH
	aM = y
	goto aw
bM:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cT {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT + 1
bV:
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cU + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto aH
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	T = aF
	ap = aG
	cX = b + 4
	cY = 2
	goto bN
bO:
	c9 = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, G, F, c5)
	a = m.M
	if c9 == 0 {
		d = l1
		e = aH
		f = aE
		goto a
	}
	y = c9
	goto aE
bP:
	aI = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, H, F, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if aI == 0 {
		N = y
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I = aI
	dg = hF
	goto bR
bS:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dh {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh + 1
bX:
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	aq = aK
	U = aJ
	dl = b + 4
	dm = 1
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto K
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dx
	if dx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
by:
	dC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dC + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dD + 1
b0:
	hK = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	aN = J
	aO = bH
	aP = hK
	goto bz
br:
	h2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	bN = h2
	goto bs
bp:
	ia = m.G1
	ib = m.Env.Py_EnterRecursiveCall(m, ia+15237)
	a = m.M
	if ib != 0 {
		goto aJ
	}
	ev = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, o, et, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ev != 0 {
		K = ev
		goto am
	}
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic != 0 {
		goto aJ
	}
	id = m.G1
	ie = m.G12
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetString(m, ig, id+46857)
	a = m.M
aJ:
	K = 0
	goto am
bq:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto c
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a0 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto c
bh:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV + 1
b1:
	eW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eW {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	eX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	aw = a3
	ad = a2
	eZ = b + 4
	e0 = 2
	goto bi
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	e7 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e7 {
		goto aL
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e8
	if e8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aL:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = e9 + 1
b3:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	k = m.Env.PyObject_VectorcallMethod(m, iy, b+4, int32(-2147483647), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = 485
	if k == fc {
		d = l1
		e = bZ
		f = fd
		goto a
	}
	iz = m.G31
	if k == iz {
		goto aN
	}
	iA = m.G30
	if k == iA {
		goto aN
	}
	iB = m.G5
	if k != iB {
		goto b4
	}
aN:
	iC = m.G31
	fg = base.B2i32(k == iC)
b5:
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	if fg == b0 {
		goto b6
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fj {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fj + 1
b7:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[48])))
	b1 = m.Env.PyObject_VectorcallMethod(m, iE, b+4, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn4672(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	if b1 != 0 {
		goto b8
	}
	al = l1
	x = a5
	am = 486
	goto d
b4:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if ff < fe {
		d = l1
		e = fe
		f = fd
		goto a
	}
	fg = ff
	goto b5
b6:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fk
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[58])))
	r = Fn4696(m, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	fl = 488
	if r == fk {
		d = l1
		e = b0
		f = fl
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iJ = m.G43
	if iI == iJ {
		goto b9
	}
	ax = r
	fq = b + 8
	b3 = 0
	fr = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	iK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iK
	fs = 0
	ae = Fn4697(m, ax, fq, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn4672(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ft {
		goto aP
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu
	if fu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aP:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4
	if ae == b4 {
		d = l1
		e = b4
		f = fl
		goto a
	}
	fv = Fn4924(m, l0, ae, b+44)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aQ
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	if fv == 1 {
		goto cb
	}
	if fv == 0 {
		goto cc
	}
	al = l1
	x = fy
	am = 488
	goto d
b8:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	Fn4672(m, iF)
	a = m.M
	goto b
b9:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fm {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fm + 1
cd:
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fn + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto aR
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	ax = a6
	fq = b + 4
	b3 = b2
	fr = 2
	goto ca
cc:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fz {
		goto aS
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fA
	if fA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ad
cb:
	Fn4733(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
bd:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fC + 1
cf:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fD + 1
cg:
	iN = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	b9 = P
	s = b8
	t = iN
	goto be
bg:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if C != 0 {
		goto ch
	}
	fQ = 0
	u = fQ
	g = fQ
N:
	fT = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[51])))
	cb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[59])))
	iR = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cb, iR)
	a = m.M
	if ay == 0 {
		goto ci
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fU {
		v = ay
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fU + 1
	v = ay
aT:
	iV = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[60])))
	iW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fY == 0 {
		goto cj
	}
	iX = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, v, fX)
	a = m.M
	h = iX
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if h != 0 {
		goto cl
	}
	D = l1
	R = v
	S = 491
O:
	gO = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = b9
	if bi == 0 {
		goto P
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gP {
		goto P
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gQ
	if gQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	if s == 0 {
		goto Q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gR {
		goto Q
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gS
	if gS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		d = D
		e = R
		f = S
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		d = D
		e = R
		f = S
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		d = D
		e = R
		f = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = D
	e = R
	f = S
	goto a
ch:
	af = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	fR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fR + 1
cm:
	ag = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	if ag == 0 {
		u = 0
		g = af
		goto N
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		u = ag
		g = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fS + 1
	u = ag
	g = af
	goto N
aU:
	D = l1
	R = 0
	S = 491
	goto O
ci:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto cn
	}
	iS = m.G11
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, fV, iT)
	a = m.M
	if iU == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fW = Fn4712(m, cb)
	a = m.M
	if fW == 0 {
		goto aU
	}
	v = fW
	goto aT
cj:
	iY = m.Env.PyObject_GetAttr(m, v, fX)
	a = m.M
	h = iY
	goto ck
cl:
	fZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fZ {
		goto aV
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f0
	if f0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aV:
	if g == h {
		a9 = 1
		goto R
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if -1 < i0 {
		goto S
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if i1&64 == 0 {
		goto S
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(i2)+84))
	if -1 < f1 {
		goto aW
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if i3&64 == 0 {
		goto aW
	}
	f2 = 1
	if g == h {
		az = f2
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cc == 0 {
		goto co
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if 1 <= f3 {
		goto cp
	}
	f7 = 0
cq:
	a9 = f7
R:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gg
	if gg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gh
	if C == gh {
		goto aY
	}
	jc = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if jc == u {
		goto aY
	}
	jd = m.Env.PyException_SetTraceback(m, C, u)
	a = m.M
aY:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = C
	if ba == 0 {
		goto T
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	gk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gk {
		goto U
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gl
	if gl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if u == 0 {
		goto V
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto V
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	if a9 != 0 {
		goto cr
	}
	D = l1
	R = bb
	S = 490
	goto O
S:
	jb = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	a9 = jb
	goto R
aW:
	if f1&67108864 == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cg {
		goto cs
	}
	cm = 0
aZ:
	a9 = cm
	goto R
i:
	f7 = az
	goto cq
co:
	cf = g
ct:
	if cf == 0 {
		goto cu
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if f6 != h {
		cf = f6
		goto ct
	}
	az = f2
	goto i
cp:
	cd = cc + 16
	ce = f3 + -1
cv:
	f4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	f5 = base.B2i32(f4 == h)
	if f4 == h {
		az = f5
		goto i
	}
	if ce != 0 {
		cd = cd + 4
		ce = ce + -1
		goto cv
	}
	az = f5
	goto i
cu:
	i4 = m.G14
	az = base.B2i32(h == i4)
	goto i
cs:
	ch = h + 16
	f8 = cg
cw:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == i5 {
		goto cx
	}
	f9 = f8 + -1
	if f9 != 0 {
		ch = ch + 4
		f8 = f9
		goto cw
	}
	ci = 0
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(h+16+ci<<2)))
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+84))
	if -1 < i7 {
		goto j
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i8&64 == 0 {
		goto j
	}
	a8 = 1
	if g == ah {
		aA = a8
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cj == 0 {
		goto cz
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ga < 1 {
		goto j
	}
	ck = cj + 16
	gb = ga
cA:
	i9 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if i9 == ah {
		aA = a8
		goto k
	}
	gc = gb + -1
	if gc == 0 {
		goto j
	}
	ck = ck + 4
	gb = gc
	goto cA
cx:
	cm = 1
	goto aZ
k:
	cm = aA
	goto aZ
cB:
	aA = 0
	goto k
j:
	ge = ci + 1
	if ge != cg {
		ci = ge
		goto cy
	}
	goto cB
cz:
	cl = g
cC:
	if cl == 0 {
		goto cD
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if gd != ah {
		cl = gd
		goto cC
	}
	aA = a8
	goto k
cD:
	ja = m.G14
	if ah == ja {
		aA = a8
		goto k
	}
	goto j
cr:
	gp = m.G1
	Fn4709(m, gp+31125, 490, gp+1425)
	a = m.M
	Fn4888(m, l1, b+32, b+36, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gq + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	ai = 0
	je = m.G70
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	Fn4743(m, jf, ai, ai, bc)
	a = m.M
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	w = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	if w == ai {
		goto cF
	}
	jg = m.G5
	if w != jg {
		goto cG
	}
cF:
	if w == 0 {
		goto W
	}
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto W
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gt
	if gt != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gw = 0
	aC = gw
	aD = gw
	gx = ai
cH:
	Fn4888(m, aj, b+24, b+20, b+16)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a0:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gx
	if bd == gA {
		goto X
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gC {
		goto X
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD
	if gD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
X:
	if aD == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	if aC == 0 {
		goto Z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gG {
		goto Z
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gH
	if gH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bf == 0 {
		goto a1
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if jh == ak {
		goto a1
	}
	ji = m.Env.PyException_SetTraceback(m, bf, ak)
	a = m.M
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	*(*int32)(unsafe.Add(a, uint32(aj)+88)) = bf
	if bg == 0 {
		goto aa
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		goto aa
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gJ
	if gJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aa:
	if be == 0 {
		goto ab
	}
	gK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gK {
		goto ab
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gL
	if gL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	if ak == 0 {
		goto ac
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gM {
		goto ac
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gN
	if gN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	D = aj
	R = bh
	S = 492
	goto O
cG:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gu {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gu + 1
cI:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aB != 0 {
		goto cJ
	}
	co = 0
a2:
	aC = co
	aD = cn
	gx = w
	goto cH
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gv {
		co = aB
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gv + 1
	co = aB
	goto a2
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i5, b, dI, dJ, i6, cn, aE, i7, i8, am, i9, dK, ja, dL, bJ, jb int32
	var jc, jd, dM, dN, dO, dP, dQ, dR, je, dS, bK, dT, bL, dU, jf, dV int32
	var dW, N, jg, co, jh, dX, dY, dZ, d0, d1, c, d2, d3, ji, jj, bM int32
	var jk, p, d4, d5, jl, jm, jn, d6, r, jo, d7, jp, d8, jq, jr, s int32
	var t, d9, ea, js, jt, cp, cq, eb, ec, ed, ee, aF, an, ef, eg, cr int32
	var o, eh, ei, ej, ek, el, cs, ju, jv, u, em, en, eo, ep, aG, ao int32
	var jw, jx, bN, eq, er, es, et, eu, ev, ct, ew, jy, ex, ey, jz, jA int32
	var jB, ez, v, jC, eA, jD, eB, jE, jF, w, F, eC, eD, jG, jH, cu int32
	var cv, eE, eF, eG, eH, aH, ap, eI, eJ, cw, l, eK, eL, eM, eN, eO int32
	var jI, eP, jJ, cx, jK, aI, eQ, eR, jL, jM, jN, eS, x, jO, jP, cy int32
	var cz, eT, eU, eV, eW, aJ, aq, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, i, e8, aK, jQ, jR, jS, jT, f, e9, jU, jV, cA, aL, fa int32
	var jW, fb, jX, h, fc, fd, jY, cB, fe, jZ, j0, ff, j1, cC, fg, j2 int32
	var j3, fh, fi, e, j4, fj, j5, j6, cD, fk, fl, j7, fm, cE, cF, j int32
	var aM, y, cG, fn, g, fo, fp, fq, fr, fs, ft, j8, cH, j9, aN, fu int32
	var fv, ka, kb, kc, fw, z, kd, ke, cI, cJ, fx, fy, fz, fA, ar, O int32
	var fB, fC, kf, P, fD, d, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, kg, fP, kh, cK, ki, aO, fQ, fR, kj, kk, kl, km, kn, fS, A int32
	var ko, fT, kp, fU, kq, kr, B, fV, ks, cL, fW, fX, kt, ku, cM, cN int32
	var fY, fZ, f0, f1, aP, f2, as, f3, f4, bO, f5, f6, f7, f8, kv, kw int32
	var f9, kx, ga, ky, k, kz, gb, kA, gc, kB, kC, kD, kE, gd, ge, G int32
	var gf, kF, kG, at, cO, gg, gh, gi, kH, kI, kJ, kK, kL, kM, kN, kO int32
	var kP, kQ, kR, aQ, kS, kT, gj, gk, kU, kV, gl, gm, gn, gp, gq, kW int32
	var au, cP, cQ, gr, gs, Q, kX, gt, gu, kY, kZ, q, gv, gw, gx, k0 int32
	var k1, k2, k3, gy, gz, gA, gB, gC, gD, bP, gE, k4, k5, k6, gF, k7 int32
	var cR, k8, aR, gG, gH, k9, la, lb, gI, C, lc, gJ, ld, gK, le, lf int32
	var D, gL, gM, gN, lg, lh, cS, cT, gO, gP, gQ, gR, aS, av, gS, gT int32
	var gU, bQ, gV, gW, gX, gY, gZ, g0, g1, li, lj, bR, g2, g3, g4, g5 int32
	var n, H, aT, g6, bS, g7, lk, ll, g8, lm, ln, aU, aV, cU, aw, g9 int32
	var ha, lo, cV, lp, aW, hb, hc, lq, lr, ls, hd, E, lt, lu, cW, cX int32
	var he, hf, hg, hh, hi, ax, hj, R, lv, lw, S, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, cY, hw, hx, cZ, hy, hz, lx, hA, aX int32
	var hB, c0, ly, ay, hC, hD, hE, c1, bT, hF, hG, hH, lz, lA, hI, c2 int32
	var hJ, c3, hK, lB, hL, az, aA, hM, hN, c4, c5, hO, hP, hQ, bU, bV int32
	var bW, hR, hS, hT, hU, c6, c7, c8, c9, da, db, dc, dd, de, hV, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, hW, hX, hY, hZ, h0, h1 int32
	var bX, h2, h3, h4, h5, h6, h7, h8, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, a9, h9, ia, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var ib, ic, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, id, ie, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, ig, ih, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, ii, bI, ij, ik, I, J, K, L, il, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, dp, dq, dr, ds, dt, du, dv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, iJ, iK, aB, af, ag, aC, ah, aD, ai, aj, ak, al, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, ck, iZ, i0, i1, i2 int32
	var cl, cm int32
	var lC, dH, lD, lE, i3, i4 int64
	var lF float64
	_, _ = jd, jg
	i5 = m.G0
	b = i5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dI + 1
a0:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i6 = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(i6)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lC
	if l2 == 0 {
		goto N
	}
	cn = m.Env.PyDict_Size(m, l2)
	a = m.M
	if cn <= -1 {
		goto b
	}
	if cn == 0 {
		goto N
	}
	aE = 0
	i7 = m.G1
	i8 = Fn4877(m, l2, aE, b+48, aE, b+44, aE, cn, i7+34459, aE)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i8 < aE {
		goto a1
	}
	if am != 0 {
		bK = am
		goto a2
	}
	i9 = m.G30
	dK = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741824 <= dK {
		goto O
	}
	dR = dK
a3:
	je = m.G30
	*(*int32)(unsafe.Add(a, uint32(je))) = dR + 1
O:
	dS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dS
	bK = dS
a2:
	dT = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[62])))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[63])))
	if dU < 1 {
		goto P
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if jf != 28 {
		goto P
	}
	dV = m.G1
	dW = dU + -1
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[63]))) = dW
	N = *(*int32)(unsafe.Add(a, uint32(dV+810052+dW<<2)+2492))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(N))) = dH
	jg = m.Env.PyObject_Init(m, N, bL)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	c = N
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bK
	d2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d2 + 1
a5:
	d3 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[51])))
	bM = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[64])))
	jk = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, jj, bM, jk)
	a = m.M
	if ji != 0 {
		goto a6
	}
	if p == 0 {
		goto a7
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		r = p
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d4 + 1
	r = p
Q:
	jo = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[65])))
	jp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d8 == 0 {
		goto a8
	}
	jq = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, r, d7)
	a = m.M
	s = jq
a9:
	if s != 0 {
		goto ba
	}
	t = 0
	bY = t
	bZ = t
	b0 = t
	b1 = r
	b2 = t
	b3 = 827
	b4 = t
	b5 = t
	b6 = t
	b7 = t
	b8 = t
bb:
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		ba = bY
		bb = bZ
		bc = b0
		bd = b2
		be = b3
		bf = b4
		bg = b5
		bh = b6
		bi = b7
		bj = b8
		goto l
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		ba = bY
		bb = bZ
		bc = b0
		bd = b2
		be = b3
		bf = b4
		bg = b5
		bh = b6
		bi = b7
		bj = b8
		goto l
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	ba = bY
	bb = bZ
	bc = b0
	bd = b2
	be = b3
	bf = b4
	bg = b5
	bh = b6
	bi = b7
	bj = b8
l:
	if bc == 0 {
		T = l1
		U = ba
		V = b
		W = c
		X = bb
		Y = bd
		Z = be
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		goto m
	}
	bk = l1
	bl = ba
	bm = b
	bn = c
	bo = bb
	bp = bc
	bq = bd
	br = be
	bs = bf
	bt = bg
	bu = bh
	bv = bi
	bw = bj
R:
	id = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < id {
		T = bk
		U = bl
		V = bm
		W = bn
		X = bo
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ie
	if ie != 0 {
		T = bk
		U = bl
		V = bm
		W = bn
		X = bo
		Y = bq
		Z = br
		aa = bs
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	T = bk
	U = bl
	V = bm
	W = bn
	X = bo
	Y = bq
	Z = br
	aa = bs
	ab = bt
	ac = bu
	ad = bv
	ae = bw
m:
	if ae == 0 {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ig {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ih
	if ih != 0 {
		bx = T
		by = U
		bz = V
		bA = W
		bB = X
		bC = Y
		bD = Z
		bE = aa
		bF = ab
		bG = ac
		bH = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bx = T
	by = U
	bz = V
	bA = W
	bB = X
	bC = Y
	bD = Z
	bE = aa
	bF = ab
	bG = ac
	bH = ad
g:
	ix = bx
	iy = by
	iz = bz
	iA = bA
	iB = bB
	iC = bH
	iD = bC
	iE = bD
	iF = bE
	iG = bG
	iH = bF
bc:
	iI = m.G1
	Fn4709(m, iI+34445, iE, iI+1425)
	a = m.M
	dw = ix
	dx = iy
	dy = iz
	dz = iA
	dA = iB
	dB = 0
	dC = iC
	dD = iD
	dE = iF
	dF = iG
	dG = iH
bd:
	if dD == 0 {
		aB = dw
		af = dx
		ag = dy
		aC = dz
		ah = dA
		aD = dB
		ai = dC
		aj = dE
		ak = dF
		al = dG
		goto n
	}
	b9 = dw
	ca = dx
	cb = dy
	cc = dz
	cd = dA
	ce = dB
	cf = dC
	cg = dD
	ch = dE
	ci = dF
	cj = dG
be:
	iJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iJ {
		aB = b9
		af = ca
		ag = cb
		aC = cc
		ah = cd
		aD = ce
		ai = cf
		aj = ch
		ak = ci
		al = cj
		goto n
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iK
	if iK != 0 {
		aB = b9
		af = ca
		ag = cb
		aC = cc
		ah = cd
		aD = ce
		ai = cf
		aj = ch
		ak = ci
		al = cj
		goto n
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aB = b9
	af = ca
	ag = cb
	aC = cc
	ah = cd
	aD = ce
	ai = cf
	aj = ch
	ak = ci
	al = cj
n:
	if aj == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iL {
		goto o
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iM
	if iM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if al == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ai == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	if ah == 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iT {
		goto s
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iU
	if iU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	if af == 0 {
		goto t
	}
	iV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iV {
		goto t
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iW
	if iW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	iX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iX {
		goto S
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iY
	if iY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	if ck == 0 {
		goto u
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
u:
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i1 {
		cl = ag
		cm = aD
		goto v
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i2
	if i2 != 0 {
		cl = ag
		cm = aD
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	cl = ag
	cm = aD
v:
	m.G0 = cl + 64
	return cm
b:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dO {
		goto T
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP
	if dP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
T:
	dQ = m.G1
	Fn4709(m, dQ+34445, 796, dQ+1425)
	a = m.M
	cl = b
	cm = 0
	goto v
a1:
	if am == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dM {
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dN
	if dN != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto b
N:
	if dJ < 0 {
		goto bf
	}
	ja = m.G30
	dL = *(*int32)(unsafe.Add(a, uint32(ja)))
	if dL < 1073741824 {
		dR = dL
		goto a3
	}
	goto O
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ + 34459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ + 24710
	jb = m.G10
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_Format(m, jc, bJ+98279, b)
	a = m.M
	goto b
w:
	iw = 0
	ix = l1
	iy = iw
	iz = b
	iA = dp
	iB = iw
	iC = dq
	iD = dr
	iE = ds
	iF = dt
	iG = du
	iH = dv
	goto bc
U:
	dp = iq
	dq = 0
	dr = ir
	ds = is
	dt = it
	du = iu
	dv = iv
	goto w
V:
	iq = il
	ir = im
	is = in
	it = io
	iu = 0
	iv = ip
	goto U
a:
	il = I
	im = J
	in = K
	io = L
	ip = 0
	goto V
P:
	co = 0
	jh = *(*int32)(unsafe.Add(a, uint32(bL)+152))
	dX = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, bL, co)
	a = m.M
	if dX != 0 {
		c = dX
		goto a4
	}
	dY = 796
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if !(d0 <= 1073741823) {
		I = dZ
		J = co
		K = dY
		L = 0
		goto a
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	I = d1
	J = co
	K = dY
	L = 0
	goto a
W:
	ik = 0
	I = c
	J = ik
	K = ij
	L = ik
	goto a
x:
	ij = 827
	goto W
X:
	bI = 0
	b9 = l1
	ca = bI
	cb = b
	cc = c
	cd = bI
	ce = ii
	cf = bI
	cg = o
	ch = 0
	ci = bI
	cj = bI
	goto be
Y:
	ij = 832
	goto W
Z:
	I = c
	J = l
	K = 834
	L = eO
	goto a
a6:
	if p == 0 {
		goto bg
	}
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		v = p
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ex + 1
	v = p
aa:
	jC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[66])))
	jD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if eB == 0 {
		goto bh
	}
	jE = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, v, eA)
	a = m.M
	w = jE
bi:
	if w != 0 {
		goto bj
	}
	F = 0
	bk = l1
	bl = F
	bm = b
	bn = c
	bo = F
	bp = v
	bq = F
	br = 832
	bs = F
	bt = F
	bu = F
	bv = F
	bw = F
	goto R
a7:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bk
	}
	jl = m.G11
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, d5, jm)
	a = m.M
	if jn == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	d6 = Fn4712(m, bM)
	a = m.M
	if d6 == 0 {
		goto x
	}
	r = d6
	goto Q
a8:
	jr = m.Env.PyObject_GetAttr(m, r, d7)
	a = m.M
	s = jr
	goto a9
ba:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	js = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jt = m.G43
	if js == jt {
		goto bl
	}
	aF = s
	an = 0
	ef = b + 52
	eg = -2147483648
bm:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	o = Fn4697(m, aF, ef, eg, cr)
	a = m.M
	if an == cr {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ej {
		goto ac
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ek
	if ek != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	if o == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < el {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = el + 1
bn:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	u = m.Env.PyObject_VectorcallMethod(m, jv, b+48, int32(-2147483647), cs)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if u != 0 {
		goto bo
	}
	I = c
	J = o
	K = 828
	L = cs
	goto a
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eb + 1
bp:
	ec = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ec {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ec + 1
bq:
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	aF = cp
	an = cq
	ef = b + 48
	eg = 1
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	eo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eo {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eo + 1
br:
	ep = 0
	aG = m.Env.PyList_New(m, ep)
	a = m.M
	if aG == 0 {
		ao = 0
		bk = l1
		bl = ao
		bm = b
		bn = c
		bo = ao
		bp = u
		bq = o
		br = 829
		bs = ao
		bt = ao
		bu = ao
		bv = ao
		bw = ep
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	bN = m.Env.PyObject_VectorcallMethod(m, jx, b+48, int32(-2147483646), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto af
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < es {
		goto ag
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = et
	if et != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	if bN == 0 {
		I = c
		J = o
		K = 829
		L = 0
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eu {
		goto ah
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ev
	if ev != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ew {
		ii = ct
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ew + 1
	jy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ii = jy
	goto X
bg:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bs
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, ey, jA)
	a = m.M
	if jB == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ez = Fn4712(m, bM)
	a = m.M
	if ez == 0 {
		goto Y
	}
	v = ez
	goto aa
bh:
	jF = m.Env.PyObject_GetAttr(m, v, eA)
	a = m.M
	w = jF
	goto bi
bj:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	jG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jH = m.G43
	if jG == jH {
		goto bt
	}
	aH = w
	ap = 0
	eI = b + 52
	eJ = -2147483648
bu:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	l = Fn4697(m, aH, eI, eJ, cw)
	a = m.M
	if ap == cw {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aj:
	eO = 0
	if l != 0 {
		goto bv
	}
	I = c
	J = 0
	K = 832
	L = eO
	goto a
bt:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eE + 1
bw:
	eF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eF + 1
bx:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto ak
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eH
	if eH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	aH = cu
	ap = cv
	eI = b + 48
	eJ = 1
	goto bu
bv:
	jI = m.G5
	if l == jI {
		goto by
	}
	eP = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[51])))
	cx = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[69])))
	jK = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cx, jK)
	a = m.M
	if aI == 0 {
		goto bz
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eQ {
		x = aI
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eQ + 1
	x = aI
al:
	jO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jP = m.G43
	if jO == jP {
		goto bA
	}
	aJ = x
	aq = 0
	eX = b + 52
	eY = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	eZ = 0
	e0 = Fn4697(m, aJ, eX, eY, eZ)
	a = m.M
	if aq == eZ {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	if e0 != 0 {
		i = e0
		goto B
	}
	I = c
	J = l
	K = 834
	L = 0
	goto a
B:
	e8 = 0
	aK = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	jR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	jS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	jT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	f = Fn4698(m, aK+693168, e8, jQ, c, jR, jS, jT)
	a = m.M
	if f != 0 {
		goto bC
	}
	il = c
	im = l
	in = 838
	io = i
	ip = e8
	goto V
by:
	e5 = m.G5
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < e6 {
		i = e5
		goto B
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = e6 + 1
	i = e7
	goto B
bz:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto bD
	}
	jL = m.G11
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, eR, jM)
	a = m.M
	if jN == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eS = Fn4712(m, cx)
	a = m.M
	if eS == 0 {
		goto Z
	}
	x = eS
	goto al
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eT + 1
bE:
	eU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eU + 1
bF:
	eV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eV {
		goto an
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	aJ = cy
	aq = cz
	eX = b + 48
	eY = 2
	goto bB
bC:
	e9 = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[73])))
	cA = m.Env.PyObject_CallObject(m, jV, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cA
	if cA != 0 {
		goto bG
	}
	aL = 0
	c6 = aL
	c7 = aL
	c8 = l
	c9 = 838
	da = f
	db = aL
	dc = aL
	dd = e9
	de = aL
ao:
	hV = 0
	aY = c6
	aZ = c7
	a0 = hV
	a1 = hV
	a2 = c8
	a3 = c9
	a4 = da
	a5 = db
	a6 = dc
	a7 = dd
	a8 = de
h:
	hW = aY
	hX = aZ
	hY = a0
	hZ = a1
	h0 = a2
	h1 = a3
	bX = a4
	h2 = a5
	h3 = a6
	h4 = 0
	h5 = a7
	h6 = a8
bH:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto ap
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ap:
	df = hW
	dg = hX
	dh = hY
	di = hZ
	dj = h0
	dk = h1
	dl = h5
	dm = h2
	dn = h3
	do = h4
	a9 = h6
bI:
	if a9 == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	if di == 0 {
		ba = df
		bb = dg
		bc = dh
		bd = dj
		be = dk
		bf = i
		bg = dl
		bh = dm
		bi = dn
		bj = do
		goto l
	}
	bY = df
	bZ = dg
	b0 = dh
	b1 = di
	b2 = dj
	b3 = dk
	b4 = i
	b5 = dl
	b6 = dm
	b7 = dn
	b8 = do
	goto bb
bG:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		fb = cA
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fa + 1
	jW = *(*int32)(unsafe.Add(a, uint32(f)+56))
	fb = jW
bJ:
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = i
	jX = m.G2
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = jX + 2704
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		iq = c
		ir = l
		is = 899
		it = i
		iu = 0
		iv = f
		goto U
	}
	fc = 0
	fd = m.Env.PyList_New(m, fc)
	a = m.M
	if fd == 0 {
		dp = c
		dq = fc
		dr = l
		ds = 900
		dt = i
		du = h
		dv = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fd
	jY = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[53])))
	fe = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fe {
		ff = cB
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fe + 1
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[53])))
	ff = j0
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ff
	j1 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[53])))
	fg = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fg {
		fh = cC
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fg + 1
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[53])))
	fh = j3
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fh
	fi = 0
	e = m.Env.PyList_New(m, fi)
	a = m.M
	if e == 0 {
		dp = c
		dq = fi
		dr = l
		ds = 903
		dt = i
		du = h
		dv = f
		goto w
	}
	j4 = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < fj {
		goto bM
	}
	j5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j5))) = fj + 1
bM:
	j6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j6
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cD {
		fl = cD
		goto bN
	}
	fk = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fk
	fl = fk
bN:
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j7 {
		goto bO
	}
	fm = 0
	aU = fm
	aV = fm
	cU = fl
	aw = l
bP:
	if 1073741823 < cU {
		goto aq
	}
	g9 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g9
	if g9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aq:
	ha = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[51])))
	cV = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[74])))
	lp = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cV, lp)
	a = m.M
	if aW == 0 {
		goto bQ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hb {
		E = aW
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hb + 1
	E = aW
ar:
	lt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lu = m.G43
	if lt == lu {
		goto bR
	}
	hi = -2147483647
	ax = E
	hj = b + 52
	R = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	lv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lv
	lw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[75])))
	if S == 0 {
		ht = ax
		hu = R
		goto bT
	}
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hk + 1
bU:
	hl = m.Env.PyObject_Vectorcall(m, ax, hj, hi, S)
	a = m.M
	if R == 0 {
		goto D
	}
	hm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hm {
		goto D
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hn
	if hn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	ho = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ho {
		goto as
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hp
	if hp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	hq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hq {
		goto at
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hr
	if hr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	if hl != 0 {
		goto bV
	}
	hs = 0
	ht = hs
	hu = hs
bT:
	hv = 0
	df = aU
	dg = aV
	dh = hv
	di = hv
	dj = aw
	dk = 931
	dl = f
	dm = h
	dn = e
	do = ht
	a9 = hu
	goto bI
au:
	c6 = hR
	c7 = g
	c8 = hS
	c9 = hT
	da = l1
	db = h
	dc = e
	dd = f
	de = hU
	goto ao
i:
	hR = bU
	hS = bV
	hT = bW
	hU = fr
	goto au
av:
	bU = j
	bV = y
	bW = 907
	goto i
aw:
	hR = d
	hS = hO
	hT = hP
	hU = hQ
	goto au
E:
	hO = c4
	hP = c5
	hQ = 0
	goto aw
ax:
	c4 = hN
	c5 = 909
	goto E
c:
	hM = 0
	aY = d
	aZ = g
	a0 = hM
	a1 = az
	a2 = k
	a3 = aA
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = hM
	goto h
ay:
	az = Q
	aA = 922
	goto c
bO:
	cE = b + 52
	cF = 0
	j = cF
	aM = cF
	y = l
	cG = l1 + 16
	fn = cF
bW:
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fo + 1
bX:
	if aM == 0 {
		goto F
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fp {
		goto F
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fq
	if fq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	fr = 0
	fs = m.Env.PyDict_Contains(m, h, g)
	a = m.M
	if fr <= fs {
		goto bY
	}
	bU = j
	bV = y
	bW = 906
	goto i
bZ:
	ln = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = n
	aV = g
	cU = ln
	aw = H
	goto bP
bY:
	if fs != 0 {
		goto b0
	}
	ft = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[51])))
	cH = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[54])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cH, j9)
	a = m.M
	if aN == 0 {
		goto b1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		z = aN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
	z = aN
az:
	kd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ke = m.G43
	if kd == ke {
		goto b2
	}
	ar = z
	O = 0
	fB = cE
	fC = -2147483647
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	kf = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[75])))
	if P == 0 {
		fL = ar
		fM = O
		goto b4
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fD {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fD + 1
b5:
	d = m.Env.PyObject_Vectorcall(m, ar, fB, fC, P)
	a = m.M
	if O == 0 {
		goto G
	}
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto G
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if d != 0 {
		goto b6
	}
	fK = 0
	fL = fK
	fM = fK
b4:
	aY = j
	aZ = g
	a0 = fL
	a1 = fM
	a2 = y
	a3 = 907
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = 0
	goto h
d:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if g6 <= bS {
		goto aC
	}
	if bS <= g6>>1 {
		goto aC
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g7 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g7 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = bS + 1
	lk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(lk+bS<<2))) = n
b8:
	g8 = fn + 1
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g8 < lm {
		j = n
		aM = g
		y = H
		cG = cG + 4
		fn = g8
		goto bW
	}
	goto bZ
H:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	gr = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gr {
		goto aD
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gs
	if gs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aD:
	Q = 0
	kX = m.Env.PyDict_SetItem(m, h, g, d)
	a = m.M
	if Q <= kX {
		goto b9
	}
	az = Q
	aA = 917
	goto c
e:
	if au != 0 {
		cP = au
		goto H
	}
	c4 = k
	c5 = 916
	goto E
ca:
	gp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if gh != 0 {
		goto cb
	}
	gq = gp
cc:
	kW = m.Env.PyLong_FromLong(m, gq+1)
	a = m.M
	au = kW
	goto e
b0:
	kP = m.Env.PyDict_GetItemRef(m, h, g, b+48)
	a = m.M
	if kP != 0 {
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+87)))
	if kR&4 == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aQ = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if aQ == 0 {
		goto f
	}
	kS = m.G54
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetObject(m, kT, aQ)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gj {
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gk
	if gk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
f:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if gl != 0 {
		goto ce
	}
	bU = j
	bV = y
	bW = 927
	goto i
b1:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cf
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fv, kb)
	a = m.M
	if kc == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fw = Fn4712(m, cH)
	a = m.M
	if fw == 0 {
		goto av
	}
	z = fw
	goto az
b2:
	cI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fx {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fx + 1
cg:
	fy = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fy + 1
ch:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	ar = cI
	O = cJ
	fB = b + 48
	fC = 2
	goto b3
b6:
	if j == 0 {
		goto I
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto I
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	kg = m.G5
	if y != kg {
		k = y
		goto j
	}
	fP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[51])))
	cK = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[76])))
	ki = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cK, ki)
	a = m.M
	if aO == 0 {
		goto ci
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fQ {
		A = aO
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fQ + 1
	A = aO
aF:
	ko = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[77])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fU == 0 {
		goto cj
	}
	kq = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, A, fT)
	a = m.M
	B = kq
ck:
	fV = 909
	ks = m.G5
	if B != 0 {
		goto cl
	}
	cL = 0
	hW = d
	hX = g
	hY = cL
	hZ = cL
	h0 = ks
	h1 = fV
	bX = l1
	h2 = h
	h3 = e
	h4 = A
	h5 = f
	h6 = cL
	goto bH
j:
	if d == g {
		goto aG
	}
	kz = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[78])))
	kA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kA)+76))
	if gc == 0 {
		goto cm
	}
	kB = m.G30
	kC = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, d, gb, kB)
	a = m.M
	gd = kC
cn:
	ge = 0
	if ge <= gd {
		goto aG
	}
	az = ge
	aA = 915
	goto c
ci:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto co
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.G5
	km = m.Env.PyErr_GivenExceptionMatches(m, fR, kk)
	a = m.M
	if km == 0 {
		hN = kl
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	kn = m.G5
	fS = Fn4712(m, cK)
	a = m.M
	if fS == 0 {
		hN = kn
		goto ax
	}
	A = fS
	goto aF
cj:
	kr = m.Env.PyObject_GetAttr(m, A, fT)
	a = m.M
	B = kr
	goto ck
cl:
	fW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fW {
		goto aH
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fX
	if fX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aH:
	kt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ku = m.G43
	if kt == ku {
		goto cp
	}
	aP = B
	f2 = cE
	as = 0
	f3 = -2147483647
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	f4 = 0
	bO = Fn4697(m, aP, f2, f3, f4)
	a = m.M
	if as == f4 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	f7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f7 {
		goto aI
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f8
	if f8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aI:
	kv = m.G5
	if bO != 0 {
		goto cr
	}
	hO = kv
	hP = fV
	hQ = 0
	goto aw
cp:
	cM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fY {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fY + 1
cs:
	fZ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fZ + 1
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	aP = cM
	f2 = b + 48
	as = cN
	f3 = 2
	goto cq
cr:
	kw = m.G5
	f9 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < f9 {
		k = bO
		goto j
	}
	kx = m.G5
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = ga
	if ga != 0 {
		k = bO
		goto j
	}
	ky = m.G5
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
	k = bO
	goto j
aG:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kF = m.G36
	kG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[79])))
	if gf != kF {
		goto cu
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cO&1 == 0 {
		goto cv
	}
	gg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gg {
		cP = at
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gg + 1
	cP = at
	goto H
cm:
	kD = m.G30
	kE = m.Env.PyObject_SetAttr(m, d, gb, kD)
	a = m.M
	gd = kE
	goto cn
cu:
	kM = m.G35
	if gf != kM {
		goto cw
	}
	lF = *(*float64)(unsafe.Add(a, uint32(G)+8))
	kN = m.Env.PyFloat_FromDouble(m, base.F64_add(lF, float64(1)))
	a = m.M
	au = kN
	goto e
cv:
	gh = cO & 2
	gi = int32(uint32(cO) >> 3)
	if gi == 1 {
		goto ca
	}
	if gi != 2 {
		goto cx
	}
	lD = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	lE = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	i3 = lD<<30 | lE
	if gh != 0 {
		goto cy
	}
	i4 = i3
cz:
	kH = m.Env.PyLong_FromLongLong(m, i4+1)
	a = m.M
	au = kH
	goto e
cx:
	kI = m.G36
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+48))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, G, at)
	a = m.M
	au = kL
	goto e
cy:
	i4 = 0 - i3
	goto cz
cw:
	kO = m.Env.PyNumber_InPlaceAdd(m, G, at)
	a = m.M
	au = kO
	goto e
cd:
	kU = m.G54
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	m.Env.PyErr_SetObject(m, kV, g)
	a = m.M
	goto f
ce:
	if j == 0 {
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		goto K
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gn
	if gn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	n = gl
	H = y
	goto d
cb:
	gq = 0 - gp
	goto cc
b9:
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
cA:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gu
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	q = m.Env.PyObject_VectorcallMethod(m, kZ, b+48, int32(-2147483647), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	gx = 918
	if q == 0 {
		az = Q
		aA = gx
		goto c
	}
	k0 = m.G31
	if q == k0 {
		goto aL
	}
	k1 = m.G30
	if q == k1 {
		goto aL
	}
	k2 = m.G5
	if q != k2 {
		goto cB
	}
aL:
	k3 = m.G31
	gA = base.B2i32(q == k3)
cC:
	gB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gB {
		goto aM
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gC
	if gC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if gA == 0 {
		goto cD
	}
	gD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gD <= bP {
		goto aN
	}
	if bP <= gD>>1 {
		goto aN
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gE + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bP + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bP<<2))) = d
	n = d
	H = k
	goto d
cB:
	gy = 0
	gz = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gy <= gz {
		gA = gz
		goto cC
	}
	aY = d
	aZ = g
	a0 = gy
	a1 = 0
	a2 = k
	a3 = gx
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = q
	goto h
cD:
	k6 = m.G5
	if i == k6 {
		goto k
	}
	gF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[51])))
	cR = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[76])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cR, k8)
	a = m.M
	if aR == 0 {
		goto cF
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gG {
		C = aR
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gG + 1
	C = aR
aO:
	lc = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[80])))
	ld = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gK == 0 {
		goto cG
	}
	le = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, C, gJ)
	a = m.M
	D = le
cH:
	gL = 922
	if D != 0 {
		goto cI
	}
	aY = d
	aZ = g
	a0 = C
	a1 = Q
	a2 = k
	a3 = gL
	a4 = l1
	a5 = h
	a6 = e
	a7 = f
	a8 = 0
	goto h
aN:
	k5 = m.Env.PyList_Append(m, e, d)
	a = m.M
	if k5 != -1 {
		n = d
		H = k
		goto d
	}
	az = Q
	aA = 919
	goto c
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g1 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	bR = m.Env.PyObject_VectorcallMethod(m, lj, b+48, int32(-2147483646), int32(0))
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto aP
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	if bR != 0 {
		goto cK
	}
	az = Q
	aA = 923
	goto c
cF:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto cL
	}
	k9 = m.G11
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gH, la)
	a = m.M
	if lb == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gI = Fn4712(m, cR)
	a = m.M
	if gI == 0 {
		goto ay
	}
	C = gI
	goto aO
cG:
	lf = m.Env.PyObject_GetAttr(m, C, gJ)
	a = m.M
	D = lf
	goto cH
cI:
	gM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gM {
		goto aQ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gN
	if gN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	lg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lh = m.G43
	if lg == lh {
		goto cM
	}
	aS = D
	av = 0
	gS = -2147483646
	gT = cE
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	gU = 0
	bQ = Fn4697(m, aS, gT, gS, gU)
	a = m.M
	if av == gU {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	gX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gX {
		goto aR
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gY
	if gY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	if bQ == 0 {
		c4 = k
		c5 = gL
		goto E
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto k
cM:
	cS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gO {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gO + 1
cO:
	gP = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gP {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gP + 1
cP:
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gQ {
		goto aS
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gR
	if gR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aS:
	aS = cS
	av = cT
	gS = 3
	gT = b + 48
	goto cN
cK:
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if !(g4 <= 1073741823) {
		n = d
		H = k
		goto d
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g5
	if g5 != 0 {
		n = d
		H = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	n = d
	H = k
	goto d
aC:
	ll = m.Env.PyList_Append(m, aT, n)
	a = m.M
	if ll != -1 {
		goto b8
	}
	bU = n
	bV = H
	bW = 929
	goto i
aT:
	bx = l1
	by = aU
	bz = b
	bA = c
	bB = aV
	bC = aw
	bD = 931
	bE = i
	bF = f
	bG = h
	bH = e
	goto g
bQ:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto cQ
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, hc, lr)
	a = m.M
	if ls == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	hd = Fn4712(m, cV)
	a = m.M
	if hd == 0 {
		goto aT
	}
	E = hd
	goto ar
bR:
	cW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	he = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < he {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = he + 1
cR:
	hf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hf + 1
cS:
	hg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hg {
		goto aU
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hh
	if hh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	hi = 2
	ax = cW
	hj = b + 48
	R = cX
	goto bS
bV:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hl
	hw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hw {
		goto aV
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hx
	if hx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aV:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		hz = cZ
		goto cT
	}
	hy = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hy
	hz = hy
cT:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if lx < 1 {
		hI = aU
		c2 = hz
		goto aW
	}
	hA = 0
	aX = aU
	hB = hA
	c0 = hA
cU:
	ly = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ly+c0)))
	hC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = hC + 1
cV:
	if aX == 0 {
		goto M
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hD {
		goto M
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hE
	if hE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	bT = Fn4697(m, f, b+52, -2147483647, c1)
	a = m.M
	if bT != 0 {
		goto cW
	}
	c6 = ay
	c7 = aV
	c8 = aw
	c9 = 938
	da = e
	db = h
	dc = e
	dd = f
	de = c1
	goto ao
aW:
	if 1073741823 < c2 {
		goto aX
	}
	hJ = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hJ
	if hJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aX:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hK {
		hL = c3
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hK + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = lB
cX:
	dw = l1
	dx = hI
	dy = b
	dz = c
	dA = aV
	dB = hL
	dC = e
	dD = aw
	dE = i
	dF = h
	dG = f
	goto bd
aY:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = ay
	c2 = lA
	goto aW
cW:
	hF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hF {
		goto aZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hG
	if hG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aZ:
	hH = hB + 1
	lz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hH < lz {
		aX = ay
		hB = hH
		c0 = c0 + 4
		goto cU
	}
	goto aY
	goto aY
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, gE, b, k, au, av, b9, bc, ca, bd, cb, be, cc, bf, cd, bg int32
	var ce, bh, cf, bi, cg, gF, gG, bj, ch, bk, ci, bl, cj, bm, ck, bn int32
	var cl, bo, cm, bp, cn, aw, gH, gI, gJ, gK, gL, co, cp, bq, br, gM int32
	var bs, bt, I, J, gN, gO, gP, gQ, cq, cr, gR, gS, gT, gU, K, c int32
	var bu, cs, gV, ct, gW, cu, gX, bv, gY, ab, cv, cw, gZ, g0, g1, g2 int32
	var g3, cx, q, g4, cy, g5, cz, g6, g7, D, cA, cB, cC, cD, cE, g8 int32
	var cF, g9, bw, ha, ac, cG, cH, hb, hc, hd, he, hf, cI, r, hg, cJ int32
	var hh, cK, hi, hj, n, cL, cM, cN, cO, hk, hl, o, cP, bx, cQ, cR int32
	var cS, hm, hn, ho, hp, hq, cT, cU, cV, cW, hr, cX, hs, by, ht, ad int32
	var cY, cZ, hu, hv, hw, hx, hy, c0, s, hz, c1, hA, c2, hB, hC, t int32
	var c3, c4, hD, hE, bz, bA, c5, c6, c7, c8, c9, L, ae, da, bB, e int32
	var db, dc, dd, de, hF, df, hG, hH, dg, dh, ax, di, hI, dj, bC, dk int32
	var dl, af, hJ, hK, hL, hM, dm, dn, do, hN, hO, hP, ay, dp, bD, dq int32
	var dr, bE, ds, ag, ah, dt, du, l, dv, dw, hQ, bF, z, ai, hR, hS int32
	var dx, dy, dz, dA, dB, aj, ak, dC, dD, hT, dE, hU, dF, hV, d, f int32
	var dG, hW, bG, hX, al, dH, dI, hY, hZ, h0, dJ, u, h1, dK, h2, dL int32
	var h3, h4, p, bH, dM, dN, h, bI, dO, h5, h6, h7, dP, h8, h9, ia int32
	var dQ, ib, ic, id, dR, ie, ig, ih, dS, ii, ij, ik, il, dT, im, in int32
	var io, bJ, ip, iq, ir, is, it, iu, dU, dV, iv, iw, bK, bL, dW, dX int32
	var dY, dZ, bM, d0, am, d1, E, d2, d3, d4, d5, ix, d6, iy, d7, iz int32
	var iA, d8, d9, ea, eb, iB, ec, bN, iC, iD, az, ed, ee, ef, eg, eh int32
	var bO, iE, iF, N, ei, ej, an, aA, ek, iG, F, el, iH, iI, A, em int32
	var en, eo, ep, bP, bQ, bR, iJ, eq, iK, er, iL, iM, v, es, iN, et int32
	var iO, eu, iP, iQ, ev, ew, bS, bT, bU, bV, ex, ey, ez, eA, eB, iR int32
	var eC, iS, eD, eE, eF, eG, bW, eH, O, bX, bY, bZ, b0, aB, aC, eI int32
	var eJ, eK, eL, eM, eN, P, Q, b1, R, S, T, U, aD, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, w, b2, iT, eZ, e0, b3, e1, ao int32
	var e2, b4, e3, x, y, b5, iU, e4, e5, iV, iW, aE, e6, e7, e8, e9 int32
	var fa, fb, iX, iY, aF, fc, fd, fe, ff, fg, aG, fh, fi, fj, fk, fl int32
	var fm, V, aH, aI, iZ, i0, aJ, fn, fo, fp, fq, fr, fs, ft, ap, fu int32
	var aK, fv, fw, fx, fy, fz, fA, aL, fB, fC, fD, aM, fE, fF, fG, aN int32
	var fH, fI, aq, fJ, fK, fL, fM, fN, i1, fO, fP, i2, i3, i4, B, C int32
	var fQ, i5, fR, i6, fS, fT, fU, aO, aP, aQ, aR, fV, fW, W, X, Y int32
	var aS, aT, aU, fX, fY, G, H, i7, fZ, i8, f0, i9, f1, ja, g, i int32
	var j, f2, jb, b6, b7, aV, aW, f3, Z, aa, f4, f5, aX, f6, f7, aY int32
	var f8, f9, aZ, ga, gb, a0, gc, gd, a1, ge, gf, a2, gg, gh, a3, gi int32
	var gj, gk, gl, ar, a4, jc, jd, je, a5, gm, gn, a6, gp, gq, a7, gr int32
	var gs, a8, gt, gu, a9, gv, gw, ba, gx, gy, bb, gz, gA, gB, gC, gD int32
	var as int32
	var b8, jf, jg, jh, ji int64
	_, _, _, _, _, _ = gJ, hM, hP, i0, i4, je
	at = 0
	gE = m.G0
	b = gE - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b8
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == at {
		as = at
		goto e
	}
	au = m.G1
	jf = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ji
	if l3 == 0 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto f
	}
	if av == 0 {
		goto Z
	}
	b9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw + 8992
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw + 24710
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, aw+98279, b+48)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a6 == 0 {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gp {
		goto o
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gq
	if gq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a7 == 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gr {
		goto p
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gs
	if gs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a8 == 0 {
		goto q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gt {
		goto q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gu
	if gu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gv {
		goto r
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gw
	if gw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto s
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gx {
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gy
	if gy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bb == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	gB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= gB {
		goto ag
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gC
	if gC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	gD = m.G1
	Fn5456(m, gD+8892, 849, gD+939)
	a = m.M
	as = at
e:
	m.G0 = b + 192
	return as
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 == 0 {
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gm {
		goto g
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gn
	if gn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4 + 8992
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4 + 24710
	jc = m.G10
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, a4+98279, b+80)
	a = m.M
	goto f
a6:
	ar = J + 2
	goto c
a7:
	ar = J + 3
	goto c
a8:
	ar = l2 + br
	goto c
h:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bu
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
a9:
	gV = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < ct {
		goto ba
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = ct + 1
ba:
	cu = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[86])))
	bv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[87])))
	gY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bv, gY)
	a = m.M
	if ab == 0 {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cv {
		q = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv + 1
	q = ab
ah:
	g4 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[88])))
	g5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cz == 0 {
		goto bc
	}
	g6 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, q, cy)
	a = m.M
	D = g6
bd:
	if D != 0 {
		goto be
	}
	fS = q
	fT = 851
bf:
	fU = 0
	aO = fS
	aP = fU
	aQ = fU
	aR = fT
bg:
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fV {
		W = aP
		X = aQ
		Y = aR
		goto i
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fW
	if fW != 0 {
		W = aP
		X = aQ
		Y = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	W = aP
	X = aQ
	Y = aR
i:
	if X == 0 {
		G = W
		H = Y
		goto u
	}
	aS = W
	aT = X
	aU = Y
bh:
	fX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fX {
		G = aS
		H = aU
		goto u
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fY
	if fY != 0 {
		G = aS
		H = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	G = aS
	H = aU
u:
	i7 = m.G5
	if G != 0 {
		goto bi
	}
	g = i7
	i = c
	j = H
a:
	f2 = m.G1
	Fn5456(m, f2+8892, j, f2+939)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = jb
	b7 = g
	aV = 0
	aW = i
bj:
	if 1073741823 < b6 {
		Z = aV
		aa = aW
		goto v
	}
	f3 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = f3
	if f3 != 0 {
		Z = aV
		aa = aW
		goto v
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	Z = aV
	aa = aW
v:
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto ai
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aX == 0 {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f6 {
		goto w
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f7
	if f7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aY == 0 {
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f8 {
		goto x
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f9
	if f9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aZ == 0 {
		goto y
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ga {
		goto y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gb
	if gb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a0 == 0 {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a1 == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a2 == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a3 == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= gk {
		as = Z
		goto e
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		as = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	as = Z
	goto e
aj:
	co = 3
	cp = l2 & co
	if cp == co {
		bt = l2
		goto bk
	}
	bq = b + 144 + l2<<2
	br = 0
bl:
	gM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if gM == 0 {
		goto a8
	}
	bs = br + 1
	if cp^bs != 3 {
		bq = bq + 4
		br = bs
		goto bl
	}
	bt = l2 + bs
bk:
	if uint32(l2+-4) < 3 {
		goto h
	}
	I = b + 144 + bt<<2
	J = bt
bm:
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if gN == 0 {
		ar = J
		goto c
	}
	gO = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gO != 0 {
		goto bn
	}
	ar = J + 1
	goto c
a3:
	gK = m.G1
	gL = Fn5575(m, l3, b9, b+112, k, b+144, l2, av, gK+8992, 1)
	a = m.M
	if gL < 0 {
		goto f
	}
	goto aj
Z:
	if l2 != 7 {
		goto a5
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ch {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ch + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cj {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bp
	goto h
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cg + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	gF = m.G1
	gG = Fn5575(m, l3, b9, b+112, k, b+144, l2, av, gF+8992, 1)
	a = m.M
	if gG < 0 {
		goto f
	}
	if 6 < uint32(l2) {
		goto h
	}
	goto aj
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cf {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cf + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	goto aa
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	goto ab
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cd {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	goto ac
ae:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cc {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cc + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	goto ad
af:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	goto ae
a4:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ca {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ca + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	goto af
bn:
	gP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gP == 0 {
		goto a6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gQ == 0 {
		goto a7
	}
	cq = J + 4
	if cq != 7 {
		I = I + 16
		J = cq
		goto bm
	}
	goto h
bb:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto ak
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.G5
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cw, g0)
	a = m.M
	if g2 != 0 {
		goto bC
	}
	g = g1
	i = c
	j = 851
	goto a
ak:
	g3 = m.G5
	cx = Fn5459(m, bv)
	a = m.M
	if cx != 0 {
		q = cx
		goto ah
	}
	g = g3
	i = c
	j = 851
	goto a
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bc:
	g7 = m.Env.PyObject_GetAttr(m, q, cy)
	a = m.M
	D = g7
	goto bd
al:
	ja = m.G5
	g = ja
	i = c
	j = f1
	goto a
be:
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto am
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	cC = Fn5595(m, c, D)
	a = m.M
	if 0 <= cC {
		goto bD
	}
	B = D
	C = 851
d:
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	i5 = m.G5
	if 1073741823 < fQ {
		g = i5
		i = c
		j = C
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	i6 = m.G5
	if fR != 0 {
		g = i6
		i = c
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f1 = C
	goto al
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto an
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cE
	if cE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	g8 = m.G5
	if cC == 0 {
		d = g8
		f = c
		goto D
	}
	cF = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[86])))
	bw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[89])))
	ha = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bw, ha)
	a = m.M
	if ac == 0 {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		r = ac
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	r = ac
ao:
	hg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[90])))
	hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cK == 0 {
		goto bF
	}
	hi = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, r, cJ)
	a = m.M
	n = hi
bG:
	if n != 0 {
		goto bH
	}
	aS = 0
	aT = r
	aU = 851
	goto bh
ap:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto aq
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	fM = 0
	fN = 856
	i1 = Fn5614(m)
	a = m.M
	if i1 != 0 {
		W = fM
		X = z
		Y = fN
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	fO = m.G1
	if z != 0 {
		goto bI
	}
	fP = 24710
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fO + fP
	i2 = m.G25
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, fO+49421, b+32)
	a = m.M
	W = fM
	X = z
	Y = fN
	goto i
D:
	dG = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[86])))
	bG = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[87])))
	hX = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bG, hX)
	a = m.M
	if al == 0 {
		goto bK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		u = al
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dH + 1
	u = al
ar:
	h1 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[91])))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dL == 0 {
		goto bL
	}
	h3 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, u, dK)
	a = m.M
	p = h3
bM:
	bH = 858
	if p != 0 {
		goto bN
	}
	bP = u
	bQ = bH
	bR = 0
as:
	eJ = bP
	eK = 0
	eL = bQ
	eM = bR
bO:
	eN = 0
	P = eJ
	Q = eK
	b1 = eL
	R = eN
	S = eN
	T = eM
at:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	if R == aD {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
E:
	if S == 0 {
		goto F
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto F
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eR
	if eR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	if P == 0 {
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eT
	if eT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto H
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV
	if eV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if T == 0 {
		goto I
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto I
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	eY = *(*int32)(unsafe.Add(a, uint32(U)+92))
	w = *(*int32)(unsafe.Add(a, uint32(eY)))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(eY))) = b2
	if w == b2 {
		goto bP
	}
	iT = m.G5
	if w != iT {
		goto bQ
	}
bP:
	if w == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	e3 = 0
	x = e3
	y = e3
	b5 = b2
bR:
	Fn5593(m, U, b+188, b+184, b+180)
	a = m.M
	iU = m.G5
	if d == iU {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e4 + 1
bS:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e5
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	aE = m.Env.PyObject_VectorcallMethod(m, iW, b+112, int32(-2147483647), e5)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	if aE != 0 {
		goto bT
	}
	ap = 867
bU:
	fu = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = b5
	if aK == 0 {
		goto K
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto K
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if y == 0 {
		goto L
	}
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fz {
		goto M
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fA
	if fA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aL == 0 {
		goto N
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		goto N
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fC
	if fC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	aM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aM == fD {
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fE {
		goto O
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fF
	if fF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
O:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fG
	aN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aN == fG {
		aq = ap
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fH {
		aq = ap
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fI
	if fI != 0 {
		aq = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aq = ap
k:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	g = d
	i = f
	j = aq
	goto a
bE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto av
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.G5
	he = m.Env.PyErr_GivenExceptionMatches(m, cH, hc)
	a = m.M
	if he != 0 {
		goto bV
	}
	g = hd
	i = c
	j = 851
	goto a
av:
	hf = m.G5
	cI = Fn5459(m, bw)
	a = m.M
	if cI != 0 {
		r = cI
		goto ao
	}
	g = hf
	i = c
	j = 851
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bF:
	hj = m.Env.PyObject_GetAttr(m, r, cJ)
	a = m.M
	n = hj
	goto bG
bH:
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cN + 1
bW:
	cO = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	o = m.Env.PyObject_VectorcallMethod(m, hl, b+112, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto P
	}
	bx = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		cR = bx
		goto bX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto P
	}
	cR = cQ
bX:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	hm = m.G5
	if o == 0 {
		g = hm
		i = c
		j = 851
		goto a
	}
	hn = m.G31
	if o == hn {
		goto ax
	}
	ho = m.G30
	if o == ho {
		goto ax
	}
	hp = m.G5
	if o != hp {
		goto bY
	}
ax:
	hq = m.G31
	cU = base.B2i32(o == hq)
bZ:
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto ay
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cW
	if cW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	hr = m.G5
	if cU == 0 {
		d = hr
		f = c
		goto D
	}
	cX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[86])))
	by = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[95])))
	ht = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, hs, by, ht)
	a = m.M
	if ad == 0 {
		goto b0
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cY {
		s = ad
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY + 1
	s = ad
az:
	hz = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[96])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if c2 == 0 {
		goto b1
	}
	hB = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	t = hB
b2:
	if t != 0 {
		goto b3
	}
	fS = s
	fT = 856
	goto bf
bY:
	cT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cT {
		cU = cT
		goto bZ
	}
	B = o
	C = 851
	goto d
b0:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aA
	}
	hu = m.G11
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.G5
	hx = m.Env.PyErr_GivenExceptionMatches(m, cZ, hv)
	a = m.M
	if hx != 0 {
		goto b4
	}
	g = hw
	i = c
	j = 856
	goto a
aA:
	hy = m.G5
	c0 = Fn5459(m, by)
	a = m.M
	if c0 != 0 {
		s = c0
		goto az
	}
	g = hy
	i = c
	j = 856
	goto a
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b1:
	hC = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	t = hC
	goto b2
b3:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto aB
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	hD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hE = m.G43
	if hD == hE {
		goto b5
	}
	c9 = b + 116
	L = 0
	ae = t
	da = -2147483648
b6:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	e = Fn5445(m, ae, c9, da, bB)
	a = m.M
	if L == bB {
		goto Q
	}
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto aC
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	hF = m.G5
	if e != 0 {
		goto b7
	}
	g = hF
	i = c
	j = 856
	goto a
b5:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c5 + 1
b8:
	c6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < c6 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c6 + 1
b9:
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c7 {
		goto aD
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c8
	if c8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	c9 = b + 112
	L = bA
	ae = bz
	da = 1
	goto b6
b7:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = m.G21
	if df == hG {
		goto ca
	}
	hH = m.G20
	if df != hH {
		goto cb
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dg != 2 {
		af = dg
		goto aE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < di {
		dj = dh
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = di + 1
	hI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dj = hI
cc:
	bC = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dk <= 1073741823 {
		dr = dk
		bE = bC
		ds = ax
		goto aF
	}
	ag = bC
	ah = ax
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		aj = ag
		ak = ah
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du == 0 {
		dz = e
		dA = ag
		dB = ah
		goto aH
	}
	aj = ag
	ak = ah
l:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aI
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	hT = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < dE {
		goto aJ
	}
	hU = m.G5
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = dF
	if dF != 0 {
		goto aJ
	}
	hV = m.G5
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
aJ:
	d = aj
	f = ak
	goto D
aH:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aj = dA
	ak = dB
	goto l
cb:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto cd
	}
	B = e
	C = 856
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dr + 1
	ag = bE
	ah = ds
	goto aG
ce:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dp {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp + 1
cf:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741824 <= dq {
		ag = bD
		ah = ay
		goto aG
	}
	dr = dq
	bE = bD
	ds = ay
	goto aF
aE:
	if af < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hJ = m.G1
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, hJ+98363, b)
	a = m.M
	B = e
	C = 856
	goto d
ca:
	dl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dl == 2 {
		goto ce
	}
	af = dl
	goto aE
cg:
	dm = 856
	if af < 0 {
		B = e
		C = dm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	dn = m.G1
	if af == 1 {
		goto ch
	}
	do = 24710
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn + do
	hN = m.G25
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, dn+49421, b+16)
	a = m.M
	B = e
	C = dm
	goto d
ch:
	do = 98896
	goto ci
cd:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto aK
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(hQ)+112))
	z = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if z == 0 {
		fJ = 0
		goto ap
	}
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ai == 0 {
		fJ = 1
		goto ap
	}
	hR = m.T0[bF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hS = Fn5617(m, hR)
	a = m.M
	if !(0 <= hS) {
		aO = l
		aP = ai
		aQ = z
		aR = 856
		goto bg
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		aj = ai
		ak = z
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		aj = ai
		ak = z
		goto l
	}
	dz = l
	dA = ai
	dB = z
	goto aH
m:
	eI = 0
	eJ = eI
	eK = eI
	eL = aB
	eM = aC
	goto bO
aL:
	aB = 858
	aC = 0
	goto m
bK:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cj
	}
	hY = m.G11
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dI, hZ)
	a = m.M
	if h0 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dJ = Fn5459(m, bG)
	a = m.M
	if dJ == 0 {
		goto aL
	}
	u = dJ
	goto ar
bL:
	h4 = m.Env.PyObject_GetAttr(m, u, dK)
	a = m.M
	p = h4
	goto bM
R:
	P = bX
	Q = bY
	b1 = bZ
	R = p
	S = 0
	T = b0
	goto at
b:
	bX = 0
	bY = O
	bZ = 859
	b0 = h
	goto R
n:
	eF = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		Z = eF
		aa = f
		goto v
	}
	bW = m.G5
	eH = eG + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eH
	b6 = eH
	b7 = bW
	aV = bW
	aW = f
	goto bj
ck:
	ey = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aM:
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto aN
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	iR = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < eC {
		goto cl
	}
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(iS))) = eC + 1
cl:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto n
S:
	ex = 0
	P = ex
	Q = bS
	b1 = bT
	R = ex
	S = bU
	T = bV
	goto at
cm:
	iJ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[97])))
	iK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if er == 0 {
		goto cn
	}
	iL = m.T0[er].(func(*base.Module, int32, int32) int32)(m, K, eq)
	a = m.M
	v = iL
co:
	if v != 0 {
		goto cp
	}
	es = 0
	bS = es
	bT = an
	bU = A
	bV = es
	goto S
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto aO
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aO:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		bI = 0
		bX = bI
		bY = bI
		bZ = 859
		b0 = bI
		goto R
	}
	dO = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[98])))
	h7 = m.Env.PyDict_SetItem(m, h, h6, gT)
	a = m.M
	if h7 < dO {
		O = dO
		goto b
	}
	dP = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[99])))
	ia = m.Env.PyDict_SetItem(m, h, h9, f)
	a = m.M
	if ia < dP {
		O = dP
		goto b
	}
	dQ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[100])))
	id = m.Env.PyDict_SetItem(m, h, ic, gS)
	a = m.M
	if id < dQ {
		O = dQ
		goto b
	}
	dR = 0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[101])))
	ih = m.Env.PyDict_SetItem(m, h, ig, gR)
	a = m.M
	if ih < dR {
		O = dR
		goto b
	}
	dS = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[102])))
	ik = m.G30
	il = m.Env.PyDict_SetItem(m, h, ij, ik)
	a = m.M
	if il < dS {
		O = dS
		goto b
	}
	dT = 0
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[103])))
	io = m.Env.PyDict_SetItem(m, h, in, cr)
	a = m.M
	if io < dT {
		O = dT
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	iq = m.G28
	if bJ == iq {
		goto aP
	}
	if ip&536870912 != 0 {
		goto aP
	}
	ir = m.G28
	is = m.Env.PyType_IsSubtype(m, bJ, ir)
	a = m.M
	if is == 0 {
		goto cq
	}
aP:
	it = Fn5609(m, h, k)
	a = m.M
	dU = it
cr:
	dV = 0
	if dV <= dU {
		goto cs
	}
	bX = h
	bY = 0
	bZ = 860
	b0 = dV
	goto R
cq:
	iu = Fn5610(m, h, k)
	a = m.M
	dU = iu
	goto cr
cs:
	iv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iw = m.G43
	if iv == iw {
		goto ct
	}
	bM = 0
	d0 = b + 116
	am = p
	d1 = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	E = Fn5445(m, am, d0, d1, h)
	a = m.M
	Fn5428(m, bM)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		goto aQ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	d4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d4 {
		goto aR
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d5
	if d5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aR:
	if E != 0 {
		goto cv
	}
	aB = bH
	aC = 0
	goto m
ct:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dW + 1
cw:
	dX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dX + 1
cx:
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dY {
		goto aS
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	bM = bL
	d0 = b + 112
	am = bK
	d1 = 2
	goto cu
cv:
	ix = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[97])))
	iy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(iy)+76))
	if d7 == 0 {
		goto cy
	}
	iz = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, K, d6, E)
	a = m.M
	d8 = iz
cz:
	d9 = 0
	if d9 <= d8 {
		goto cA
	}
	bS = 0
	bT = bH
	bU = E
	bV = d9
	goto S
cy:
	iA = m.Env.PyObject_SetAttr(m, K, d6, E)
	a = m.M
	d8 = iA
	goto cz
cA:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aT
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	iB = m.G5
	if d == iB {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ec + 1
cB:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	az = m.Env.PyObject_VectorcallMethod(m, iD, b+112, int32(-2147483647), bN)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ed {
		goto aU
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	if ee != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	if az == 0 {
		aB = 862
		aC = bN
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ef {
		goto aV
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eg
	if eg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aV:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
cC:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	N = m.Env.PyObject_VectorcallMethod(m, iF, b+112, int32(-2147483647), bO)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto aW
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	an = 863
	if N == 0 {
		aB = an
		aC = bO
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	ek = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iG
	F = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[106])))
	if F == aA {
		bP = N
		bQ = an
		bR = aA
		goto as
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = el + 1
cD:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[107])))
	A = m.Env.PyObject_Vectorcall(m, iI, b+112|4, int32(-2147483646), F)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto aX
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = en
	if en != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto aY
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aY:
	if A != 0 {
		goto cm
	}
	bP = 0
	bQ = an
	bR = aA
	goto as
cn:
	iM = m.Env.PyObject_GetAttr(m, K, eq)
	a = m.M
	v = iM
	goto co
cp:
	iN = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[99])))
	iO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+76))
	if eu == 0 {
		goto cE
	}
	iP = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, v, et, A)
	a = m.M
	ev = iP
cF:
	ew = 0
	if ew <= ev {
		goto ck
	}
	bS = v
	bT = an
	bU = A
	bV = ew
	goto S
cE:
	iQ = m.Env.PyObject_SetAttr(m, v, et, A)
	a = m.M
	ev = iQ
	goto cF
bQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < e1 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = e1 + 1
cG:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ao != 0 {
		goto cH
	}
	b4 = 0
aZ:
	x = b4
	y = b3
	b5 = w
	goto bR
cH:
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e2 {
		b4 = ao
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2 + 1
	b4 = ao
	goto aZ
j:
	fg = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = b5
	if aG == 0 {
		goto T
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fh {
		goto T
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fi
	if fi != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto U
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	V = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aI == 0 {
		goto a0
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if iZ == V {
		goto a0
	}
	i0 = m.Env.PyException_SetTraceback(m, aI, V)
	a = m.M
a0:
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = aI
	if aJ == 0 {
		goto W
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fn {
		goto W
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fo
	if fo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	if aH == 0 {
		goto X
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fp {
		goto X
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fq
	if fq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto Y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ft
	aq = b1
	goto k
bT:
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fa {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fa + 1
cI:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aF = m.Env.PyObject_VectorcallMethod(m, iY, b+112, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	if aF == 0 {
		ap = 868
		goto bU
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fe {
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ff
	if ff != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto j
bI:
	fP = 98896
	goto bJ
bi:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	i8 = m.G5
	if !(fZ <= 1073741823) {
		g = i8
		i = c
		j = H
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f0
	i9 = m.G5
	if f0 != 0 {
		g = i9
		i = c
		j = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f1 = H
	goto al
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, N, bv, O, P, ae, Q, af, R, ag, S, ah, T, bw, bx int32
	var ai, by, v, aj, w, ak, bz, x, al, y, bA, U, bB, V, z, am int32
	var an, A, ao, W, X, Y, ap, Z, aq, bC, B, ar, aa, bD, C, as int32
	var o, bE, at, au, bF, bG, bH, p, q, av, bI, n, bJ, ab, bK, r int32
	var aw, ax, bL, bM, bN, ay, c, bO, az, bP, aA, bQ, bR, d, bS, aB int32
	var bT, aC, bU, bV, g, bW, aD, bX, aE, bY, bZ, e, aF, aG, b0, b1 int32
	var ac, ad, aH, aI, aJ, aK, h, f, aL, aM, b2, l, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, s, aZ, a0, a1, i, k, j, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, t, D, bb, bc, E, bd, be, F int32
	var bf, bg, G, bh, bi, bj, H, b3, b4, b5, I, bk, bl, J, bm, bn int32
	var K, bo, bp, L, bq, br, bs, u int32
	var bt, b6, b7 int64
	_, _, _ = bE, bH, b5
	bu = m.G0
	b = bu - 112
	m.G0 = b
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	N = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	b6 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	at = o + 5792
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 2 {
		goto K
	}
	au = 4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, o+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bs = m.G1
	Fn5925(m, bs+88540, 135, bs+1863)
	a = m.M
	u = 0
e:
	m.G0 = b + 112
	return u
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if I == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+98279, b+32)
	a = m.M
	goto f
b:
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[113])))
	ab = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[114])))
	bK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, ab, bK)
	a = m.M
	if r == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		c = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aw + 1
	c = r
v:
	bO = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[115])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aA == 0 {
		goto N
	}
	bQ = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, n, az)
	a = m.M
	d = bQ
O:
	if d == 0 {
		goto w
	}
	bS = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[115])))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aC == 0 {
		goto P
	}
	bU = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, n, aB)
	a = m.M
	g = bU
Q:
	if g == 0 {
		goto w
	}
	bW = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[116])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aE == 0 {
		goto R
	}
	bY = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, g, aD)
	a = m.M
	e = bY
S:
	if e != 0 {
		goto T
	}
	i = g
	k = c
	j = 0
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if d == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a:
	ba = m.G1
	Fn5925(m, ba+88540, 154, ba+1863)
	a = m.M
	t = 0
U:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		u = t
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		u = t
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		u = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	u = t
	goto e
p:
	V = 0
	switch l2 + -2 {
	case 0:
		W = V
		X = V
		goto y
	case 1:
		an = V
		goto z
	case 2:
		goto V
	default:
		goto H
	}
q:
	T = 0
	bw = m.G1
	bx = Fn5967(m, l3, l1+l2<<2, b+80, T, b+64, l2, O, bw+88623, T)
	a = m.M
	if bx < T {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai != 0 {
		w = ai
		goto W
	}
	by = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[111])))
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = v
W:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		y = ak
		goto Y
	}
	bz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[112])))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	y = x
Y:
	if 1 < uint32(l2) {
		p = w
		q = y
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bA == 0 {
		bj = l2
		goto u
	}
	U = l2 + 1
	if U == 2 {
		p = w
		q = y
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+64+U<<2)))
	if bB == 0 {
		bj = U
		goto u
	}
	p = w
	q = y
	goto b
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto s
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto t
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if W != 0 {
		aa = W
		goto ag
	}
	bC = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[111])))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aa = B
ag:
	if X != 0 {
		p = aa
		q = X
		goto b
	}
	bD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[112])))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	p = aa
	q = C
	goto b
z:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	W = A
	X = an
	goto y
V:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	an = z
	goto z
I:
	at = o + 6863
	goto J
K:
	au = 2
	goto L
M:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto al
	}
	bL = m.G11
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ax, bM)
	a = m.M
	if bN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ay = Fn5924(m, ab)
	a = m.M
	if ay == 0 {
		goto a
	}
	c = ay
	goto v
N:
	bR = m.Env.PyObject_GetAttr(m, n, az)
	a = m.M
	d = bR
	goto O
w:
	a1 = 0
	i = a1
	k = c
	j = a1
	goto c
P:
	bV = m.Env.PyObject_GetAttr(m, n, aB)
	a = m.M
	g = bV
	goto Q
R:
	bZ = m.Env.PyObject_GetAttr(m, g, aD)
	a = m.M
	e = bZ
	goto S
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto A
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G43
	if b0 == b1 {
		goto am
	}
	h = c
	f = 0
	aL = b + 80 | 4
	aM = -2147483644
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b2 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[117])))
	if l == 0 {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aN + 1
ap:
	aO = m.Env.PyObject_Vectorcall(m, h, aL, aM, l)
	a = m.M
	if f == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aO == 0 {
		goto a
	}
	t = aO
	goto U
am:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aH + 1
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	h = ac
	f = ad
	aL = b + 80
	aM = 5
	goto an
ao:
	s = 0
	if f == s {
		i = s
		k = h
		j = e
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		i = s
		k = h
		j = e
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		i = s
		k = h
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = s
	k = h
	j = e
	goto c
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hv, b, bG, hw, a3, cM, bH, cN, bI, cO, bJ, cP, bK, cQ, bL, hx int32
	var hy, bM, cR, bN, cS, bO, cT, bP, cU, a4, hz, hA, hB, bQ, hC, hD int32
	var cV, cW, bR, cX, bS, hE, cY, cZ, bT, ak, al, hF, hG, hH, hI, c0 int32
	var c1, bU, bV, O, c, T, c2, P, bW, c3, c4, hJ, hK, am, c5, c6 int32
	var bX, hL, hM, hN, c7, c8, hO, hP, hQ, hR, c9, da, db, dc, aK, an int32
	var dd, hS, hT, de, df, dg, hU, dh, hV, di, hW, hX, d, dj, dk, dl int32
	var hY, hZ, dm, dn, do, a5, dp, h0, dq, bY, bZ, a6, A, U, q, h1 int32
	var h2, dr, h3, b0, ds, b1, dt, du, b2, b3, dv, dw, h4, h5, h6, dx int32
	var dy, dz, dA, dB, h7, dC, dD, dE, a7, b4, dF, k, dG, dH, h8, dI int32
	var h9, dJ, ia, ib, j, b5, V, b6, dK, ao, dL, ic, id, ie, r, dM int32
	var dN, dO, dP, ig, ih, dQ, dR, dS, ii, a8, b7, dT, t, dU, ij, dV int32
	var ik, il, dW, b8, im, in, io, ip, dX, b9, ap, dY, dZ, d0, d1, aL int32
	var iq, ca, ir, is, d2, d3, d4, u, v, w, x, y, d5, d6, d7, it int32
	var B, h, W, iu, cb, X, iv, d8, cc, d9, cd, ea, iw, C, aq, D int32
	var eb, ix, iy, ec, ed, ee, a9, ce, ef, iz, eg, cf, Y, ba, iA, iB int32
	var E, l, bb, Q, iC, iD, eh, iE, cg, ei, ch, ej, ci, ek, cj, el int32
	var em, en, iF, iG, iH, ck, eo, ep, eq, er, es, et, eu, ev, ew, e int32
	var bc, ex, ey, iI, ez, iJ, eA, iK, iL, s, iM, iN, iO, iP, eB, eC int32
	var eD, eE, eF, iQ, eG, iR, eH, iS, iT, Z, cl, ar, eI, eJ, eK, eL int32
	var eM, eN, iU, eO, iV, eP, iW, iX, aa, eQ, eR, eS, iY, bd, eT, eU int32
	var as, at, au, eV, eW, eX, aM, aN, iZ, be, cm, cn, aO, aP, aQ, eY int32
	var eZ, f, ab, bf, e0, e1, bg, e2, e3, R, co, e4, av, e5, aw, e6 int32
	var F, g, e7, i0, cp, i1, aR, e8, e9, i2, i3, i4, fa, G, i5, fb int32
	var i6, fc, i7, i8, H, fd, fe, ff, i9, fg, ja, fh, jb, jc, i, fi int32
	var fj, jd, je, jf, jg, fk, jh, fl, cq, fm, fn, cr, fo, ji, fp, cs int32
	var fq, jj, aS, fr, ct, cu, fs, jk, ft, cv, ax, jl, jm, jn, bh, cw int32
	var fu, cx, fv, jo, fw, cy, fx, jp, fy, aT, cz, jq, bi, fz, fA, jr int32
	var js, bj, fB, fC, fD, fE, fF, fG, bk, fH, ay, fI, jt, z, fJ, fK int32
	var ju, jv, jw, fL, jx, fM, jy, fN, jz, jA, ac, cA, cB, jB, ad, fO int32
	var jC, jD, aU, fP, fQ, fR, fS, fT, fU, jE, jF, S, fV, fW, fX, fY int32
	var az, cC, fZ, jG, jH, f0, jI, jJ, jK, jL, aV, jM, jN, aW, f1, f2 int32
	var f3, f4, aA, aB, cD, f5, f6, f7, f8, ae, af, ag, ah, bl, aX, bm int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, I, cE, jO, gi, gj, cF, gk int32
	var aY, gl, cG, gm, aZ, a0, gn, gp, gq, gr, bn, gs, gt, gu, gv, gw int32
	var gx, aC, bo, bp, jP, jQ, bq, gy, gz, gA, gB, gC, gD, br, cH, cI int32
	var aD, aE, aF, gE, bs, gF, gG, gH, gI, cJ, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, cK, cL, ai, aj, bt, J, n, o, p, K, L int32
	var N, bu, gU, gV, bv, gW, gX, gY, gZ, bw, g0, g1, g2, g3, g4, g5 int32
	var g6, aG, aH, aI, aJ, g7, g8, g9, ha, hb, hc, bx, hd, he, by, hf int32
	var hg, bz, hh, hi, bA, hj, hk, a1, bB, jR, jS, jT, bC, hl, hm, bD int32
	var hn, ho, bE, hp, hq, bF, hr, hs, ht, a2 int32
	var hu, jU, jV int64
	_, _, _, _, _, _ = hB, js, jw, jL, jQ, jT
	hv = m.G0
	b = hv - 176
	m.G0 = b
	hu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hu
	bG = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hw
	jU = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jV
	if l3 == 0 {
		goto an
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto k
	}
	if a3 == 0 {
		goto an
	}
	cM = l1 + l2<<2
	switch l2 {
	case 0:
		goto bf
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 14241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 24710
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, a4+98279, b+32)
	a = m.M
l:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bD == 0 {
		goto r
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hn {
		goto r
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ho
	if ho != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hp {
		goto s
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hq
	if hq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
s:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bF == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
t:
	ht = m.G1
	Fn8843(m, ht+14220, 98, ht+1735)
	a = m.M
	a2 = 0
m:
	m.G0 = b + 176
	return a2
k:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto l
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 14241
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 24710
	jR = m.G10
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, bB+98279, b+64)
	a = m.M
	goto k
bi:
	a1 = al + 2
	goto e
bj:
	a1 = al + 3
	goto e
n:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bk:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	bW = 99
	if P == 0 {
		ai = T
		aj = bW
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c3 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bV
	c4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c4 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bU
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[121])))
	am = m.Env.PyUnicode_Join(m, hK, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	if am == 0 {
		ai = T
		aj = bW
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto ar
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[122])))
	hN = m.Env.PyObject_SetItem(m, O, hM, am)
	a = m.M
	if hN < bX {
		ai = bX
		aj = bW
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto as
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hO = m.G31
	if c == hO {
		goto at
	}
	hP = m.G30
	if c == hP {
		goto at
	}
	hQ = m.G5
	if c != hQ {
		goto bn
	}
at:
	hR = m.G31
	db = base.B2i32(c == hR)
bo:
	if db != 0 {
		goto bp
	}
	dc = 0
	as = dc
	at = dc
	au = c
o:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if eW <= 1073741823 {
		goto bq
	}
	aG = as
	aH = eV
	aI = at
	aJ = au
au:
	if aI == 0 {
		goto u
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g7 {
		goto u
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8
	if g8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		goto v
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aJ == 0 {
		goto w
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hb {
		goto w
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hc
	if hc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bx == 0 {
		goto x
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto x
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by == 0 {
		goto y
	}
	hf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hf {
		goto y
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hg
	if hg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
y:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bz == 0 {
		goto z
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hh {
		goto z
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hi
	if hi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA == 0 {
		a2 = aH
		goto m
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hj {
		a2 = aH
		goto m
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hk
	if hk != 0 {
		a2 = aH
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a2 = aH
	goto m
av:
	cV = 0
	cW = (cV - l2) & 3
	if cW == cV {
		bT = l2
		goto br
	}
	bR = b + 128 + l2<<2
	cX = cW
	bS = l2
bs:
	hE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hE == 0 {
		a1 = bS
		goto e
	}
	cY = bS + 1
	cZ = cX + -1
	if cZ != 0 {
		bR = bR + 4
		cX = cZ
		bS = cY
		goto bs
	}
	bT = cY
br:
	if uint32(l2+-1) < 3 {
		goto n
	}
	ak = b + 128 + bT<<2
	al = bT
bt:
	hF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hF == 0 {
		a1 = al
		goto e
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if hG != 0 {
		goto bu
	}
	a1 = al + 1
	goto e
bf:
	bQ = 0
	hC = m.G1
	hD = Fn8889(m, l3, cM, b+96, bQ, b+128, l2, a3, hC+14241, bQ)
	a = m.M
	if hD < bQ {
		goto k
	}
	goto av
an:
	if l2 != 4 {
		goto bh
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	goto n
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cQ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cQ + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = 0
	hx = m.G1
	hy = Fn8889(m, l3, cM, b+96, bL, b+128, l2, a3, hx+14241, bL)
	a = m.M
	if hy < bL {
		goto k
	}
	if 3 < uint32(l2) {
		goto n
	}
	goto av
ap:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	goto ao
aq:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cO {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cO + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bI
	goto ap
bg:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cN {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cN + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	goto aq
bu:
	hH = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if hH == 0 {
		goto bi
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if hI == 0 {
		goto bj
	}
	c0 = 4
	c1 = al + c0
	if c1 != c0 {
		ak = ak + 16
		al = c1
		goto bt
	}
	goto n
a:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bu == 0 {
		goto A
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gU {
		goto A
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gV
	if gV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
A:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bv == 0 {
		goto B
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gW {
		goto B
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gX
	if gX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	gY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gY {
		goto C
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gZ
	if gZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bw == 0 {
		goto D
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g0 {
		goto D
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g1
	if g1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g2 {
		goto E
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g4 {
		goto F
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g5
	if g5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	g6 = m.G1
	Fn8843(m, g6+14220, N, g6+1735)
	a = m.M
	aG = J
	aH = 0
	aI = K
	aJ = L
	goto au
b:
	bt = 0
	J = bt
	n = ai
	o = bt
	p = bt
	K = bt
	L = c
	N = aj
	goto a
bn:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bo
	}
	ai = c9
	aj = 100
	goto b
G:
	cL = 0
	J = cL
	n = dj
	o = cL
	p = cL
	K = d
	L = c
	N = cK
	goto a
aw:
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	J = gM
	n = gN
	o = gO
	p = gP
	K = gQ
	L = gR
	N = gS
	goto a
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bf == 0 {
		goto H
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e0 {
		goto H
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e1
	if e1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bg == 0 {
		goto I
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e2 {
		goto I
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e3
	if e3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	R = *(*int32)(unsafe.Add(a, uint32(W)+88))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	if R != 0 {
		goto bD
	}
	e4 = 0
	F = e4
	g = e4
J:
	e7 = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[123])))
	cp = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[124])))
	i1 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, i0, cp, i1)
	a = m.M
	if aR == 0 {
		goto bE
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		G = aR
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8 + 1
	G = aR
ax:
	i5 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[125])))
	i6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fc == 0 {
		goto bF
	}
	i7 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, G, fb)
	a = m.M
	H = i7
bG:
	fd = 110
	if H == 0 {
		cH = G
		cI = fd
		goto K
	}
	fe = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fe {
		goto ay
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ff
	if ff != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	i9 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[126])))
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if fh == 0 {
		goto bH
	}
	jb = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, H, fg)
	a = m.M
	i = jb
bI:
	if i != 0 {
		goto bJ
	}
	aD = 0
	aE = H
	aF = fd
az:
	gE = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = aq
	if bs == 0 {
		goto L
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gF {
		goto L
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gG
	if gG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	gH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gH {
		goto M
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gI
	if gI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	cJ = 0
	if C == cJ {
		J = f
		n = aD
		o = aE
		p = cJ
		K = B
		L = h
		N = aF
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gJ {
		J = f
		n = aD
		o = aE
		p = cJ
		K = B
		L = h
		N = aF
		goto a
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gK
	gL = 0
	if gK != 0 {
		J = f
		n = aD
		o = aE
		p = gL
		K = B
		L = h
		N = aF
		goto a
	}
	gM = f
	gN = aD
	gO = aE
	gP = gL
	gQ = B
	gR = h
	gS = aF
	gT = C
	goto aw
aA:
	if aP == 0 {
		f = aO
		ab = aQ
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		f = aO
		ab = aQ
		goto d
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		f = aO
		ab = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = aO
	ab = aQ
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	aO = e
	aP = be
	aQ = cm
	goto aA
f:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aO = aM
	aP = iZ
	aQ = aN
	goto aA
bp:
	aK = 0
	an = Fn8902(m, c, aK, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	dd = 101
	if an == aK {
		ai = aK
		aj = dd
		goto b
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[127])))
	de = m.Env.PyObject_HasAttrWithError(m, an, hT)
	a = m.M
	if de == -1 {
		ai = aK
		aj = dd
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		goto aB
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	if de != 0 {
		B = 0
		h = c
		goto aC
	}
	hU = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[128])))
	hV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if di == 0 {
		goto bK
	}
	hW = m.T0[di].(func(*base.Module, int32, int32) int32)(m, O, dh)
	a = m.M
	d = hW
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	if d != 0 {
		goto bM
	}
	ai = 0
	aj = 102
	goto b
aC:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(W)+92))
	cb = iu
bN:
	X = *(*int32)(unsafe.Add(a, uint32(cb)))
	if X == 0 {
		goto bO
	}
	iv = m.G5
	if X != iv {
		goto bP
	}
bO:
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if d8 != 0 {
		cb = d8
		goto bN
	}
	cc = 0
	C = cc
	aq = cc
	D = cc
bQ:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ix = m.G20
	if eb == ix {
		goto bR
	}
	iy = m.G21
	if eb != iy {
		goto bS
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	ec = 0
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ed {
		cf = ec
		Y = h
		ba = ec
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ed + 1
	ee = 0
	cf = ee
	Y = h
	ba = ee
aD:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	E = cf
	l = 0
	bb = iB
	Q = iA
O:
	if ba != 0 {
		goto bT
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iD = m.G20
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if iC != iD {
		goto bU
	}
	if eh <= E {
		goto aE
	}
	iE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(iE+E<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ei < 1073741824 {
		ci = cg
		ek = ei
		goto aF
	}
	cj = cg
aG:
	e = cj
	bc = E + 1
bV:
	if l == 0 {
		goto P
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto P
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	iI = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[129])))
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eA == 0 {
		goto bW
	}
	iK = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, e, ez)
	a = m.M
	s = iK
bX:
	if s == 0 {
		goto bY
	}
	iM = m.G31
	if s == iM {
		goto aH
	}
	iN = m.G30
	if s == iN {
		goto aH
	}
	iO = m.G5
	if s != iO {
		goto bZ
	}
aH:
	iP = m.G31
	eC = base.B2i32(s == iP)
b0:
	eD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	if eC == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	iQ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[129])))
	iR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eH == eF {
		goto b2
	}
	iS = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, e, eG)
	a = m.M
	Z = iS
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	if Z != 0 {
		goto b4
	}
	f = e
	ab = 108
	goto d
bK:
	hX = m.Env.PyObject_GetAttr(m, O, dh)
	a = m.M
	d = hX
	goto bL
bM:
	dj = 0
	dk = m.Env.PyList_New(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	if dk == 0 {
		cK = 103
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hY = m.G20
	if dl == hY {
		goto b5
	}
	hZ = m.G21
	if dl != hZ {
		goto b6
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		bY = c
		bZ = dm
		a6 = dm
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	do = 0
	bY = c
	bZ = do
	a6 = do
aJ:
	A = bY
	U = bZ
	q = 0
b7:
	if a6 != 0 {
		goto b8
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h2 = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if h1 != h2 {
		goto b9
	}
	if dr <= U {
		goto p
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(h3+U<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(b0)))
	if ds < 1073741824 {
		du = ds
		b2 = b0
		goto aK
	}
	b3 = b0
aL:
	dF = U + 1
	k = b3
ca:
	if q == 0 {
		goto Q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	h8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[130])))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dJ == 0 {
		goto cb
	}
	ia = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	j = ia
cc:
	b5 = 0
	V = 103
	if j != 0 {
		goto cd
	}
	b6 = 0
	u = b6
	v = b6
	w = b6
	x = V
	y = k
c:
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if d5 <= 1073741823 {
		goto ce
	}
	J = 0
	n = u
	o = v
	p = w
	K = d
	L = c
	N = x
	goto a
b6:
	a5 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	dp = 104
	if a5 == 0 {
		cK = dp
		goto G
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	if dq == 0 {
		cK = dp
		goto G
	}
	bY = a5
	bZ = -1
	a6 = dq
	goto aJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(b)+172))
	A = it
	U = dF
	q = k
	goto b7
cf:
	dE = 104
	a7 = 0
	if q != 0 {
		u = a7
		v = a7
		w = a7
		x = dE
		y = q
		goto c
	}
	b4 = 0
	J = b4
	n = b4
	o = a7
	p = b4
	K = d
	L = c
	N = dE
	goto a
p:
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto aN
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	if q == dz {
		goto R
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aO
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	B = d
	h = h7
	goto aC
b8:
	dv = m.T0[a6].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dv != 0 {
		dF = U
		k = dv
		goto ca
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto p
	}
	h4 = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = Fn8910(m, dw, h5)
	a = m.M
	if h6 == 0 {
		goto cf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aK:
	*(*int32)(unsafe.Add(a, uint32(b2))) = du + 1
	b3 = b2
	goto aL
b9:
	if dr <= U {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A+U<<2+16)))
	dt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dt {
		b3 = b1
		goto aL
	}
	du = dt
	b2 = b1
	goto aK
cb:
	ib = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	j = ib
	goto cc
cd:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dK + 1
cg:
	ao = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ao == 0 {
		u = 0
		v = j
		w = d
		x = V
		y = k
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dL + 1
ch:
	ic = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(ic))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	r = m.Env.PyObject_VectorcallMethod(m, ie, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto aP
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto aQ
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	if r == 0 {
		u = 0
		v = j
		w = b5
		x = V
		y = k
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ih = m.G21
	if ig != ih {
		goto ci
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if dQ <= 1073741823 {
		goto cj
	}
	t = r
S:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	ij = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ij)+64))
	if dV == dU {
		goto ck
	}
	ik = m.G1
	il = m.Env.Py_EnterRecursiveCall(m, ik+15237)
	a = m.M
	if il != 0 {
		goto T
	}
	dW = 0
	b8 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, j, t, dW)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b8 == dW {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	ap = b8
cm:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto aR
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d0 {
		goto aS
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d1
	if d1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iq = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if iq <= ca {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ca + 1
	ir = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+ca<<2))) = ap
	goto aM
aT:
	if 1073741823 < b7 {
		t = a8
		goto S
	}
	dT = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	if dT != 0 {
		t = a8
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = a8
	goto S
ci:
	dS = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if dS != 0 {
		goto co
	}
	u = 0
	v = j
	w = b5
	x = V
	y = k
	goto c
cj:
	dR = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	a8 = r
	b7 = dR
	goto aT
co:
	ii = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = dS
	b7 = ii
	goto aT
ck:
	b9 = m.Env.PyObject_Call(m, j, t, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	if b9 != 0 {
		ap = b9
		goto cm
	}
	u = t
	v = j
	w = 0
	x = V
	y = k
	goto c
T:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	u = t
	v = j
	w = dX
	x = V
	y = k
	goto c
cl:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im != 0 {
		goto T
	}
	in = m.G1
	io = m.G12
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	m.Env.PyErr_SetString(m, ip, in+46857)
	a = m.M
	goto T
cn:
	is = m.Env.PyList_Append(m, aL, ap)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d2 {
		goto aU
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d3
	if d3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	if is == 0 {
		goto aM
	}
	d4 = 0
	u = d4
	v = d4
	w = b5
	x = V
	y = k
	goto c
ce:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	d7 = 0
	if d6 != 0 {
		J = d7
		n = u
		o = v
		p = w
		K = d
		L = c
		N = x
		goto a
	}
	gM = d7
	gN = u
	gO = v
	gP = w
	gQ = d
	gR = c
	gS = x
	gT = y
	goto aw
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = d9 + 1
cp:
	cd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ea {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ea + 1
cq:
	iw = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	C = iw
	aq = X
	D = cd
	goto bQ
bS:
	a9 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	ce = 0
	ef = 106
	if a9 == ce {
		aM = ce
		aN = ef
		goto f
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(iz)+112))
	if eg == 0 {
		aM = ce
		aN = ef
		goto f
	}
	cf = -1
	Y = a9
	ba = eg
	goto aD
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eo = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eo {
		goto aV
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ep
	if ep != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aV:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eq
	if D == eq {
		goto V
	}
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto V
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	if aq == 0 {
		goto W
	}
	et = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < et {
		goto W
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eu
	if eu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	if C == 0 {
		as = l
		at = B
		au = h
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		as = l
		at = B
		au = h
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		as = l
		at = B
		au = h
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	as = l
	at = B
	au = h
	goto o
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bb
	goto U
bT:
	el = m.T0[ba].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if el != 0 {
		e = el
		bc = E
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == em {
		goto U
	}
	iF = m.G22
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = Fn8910(m, en, iG)
	a = m.M
	if iH != 0 {
		goto cr
	}
	aM = l
	aN = 106
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(ci))) = ek + 1
	cj = ci
	goto aG
bU:
	if eh <= E {
		goto aE
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Y+16+E<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ej {
		cj = ch
		goto aG
	}
	ci = ch
	ek = ej
	goto aF
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bW:
	iL = m.Env.PyObject_GetAttr(m, e, ez)
	a = m.M
	s = iL
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	f = e
	ab = 107
	goto d
bZ:
	eB = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto b0
	}
	be = s
	cm = 107
	cn = Q
	goto N
b1:
	iU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[127])))
	iV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eP == 0 {
		goto cs
	}
	iW = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, e, eO)
	a = m.M
	aa = iW
ct:
	eQ = 109
	if aa != 0 {
		goto cu
	}
	eR = 0
	be = eR
	cm = eQ
	cn = eR
	goto N
b2:
	iT = m.Env.PyObject_GetAttr(m, e, eG)
	a = m.M
	Z = iT
	goto b3
b4:
	cl = 0
	ar = Fn8902(m, Z, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	eI = 108
	if ar == cl {
		aM = e
		aN = eI
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aW
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eL
	Fn8899(m, ar, eL)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto aX
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	aM = e
	aN = eI
	goto f
cs:
	iX = m.Env.PyObject_GetAttr(m, e, eO)
	a = m.M
	aa = iX
	goto ct
cu:
	eS = 0
	iY = m.Env.PyObject_SetItem(m, O, aa, e)
	a = m.M
	if !(eS <= iY) {
		be = eS
		cm = eQ
		cn = aa
		goto N
	}
	bd = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eT {
		E = bc
		l = e
		bb = bd
		Q = bd
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eU
	if eU != 0 {
		E = bc
		l = e
		bb = 0
		Q = bd
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	E = bc
	l = e
	bb = 0
	Q = bd
	goto O
bq:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	aG = as
	aH = eX
	aI = at
	aJ = au
	goto au
bD:
	av = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e5 + 1
cv:
	aw = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	if aw == 0 {
		F = 0
		g = av
		goto J
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e6 {
		F = aw
		g = av
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = e6 + 1
	F = aw
	g = av
	goto J
K:
	aD = cH
	aE = 0
	aF = cI
	goto az
aY:
	cH = 0
	cI = 110
	goto K
bE:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cw
	}
	i2 = m.G11
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_GivenExceptionMatches(m, e9, i3)
	a = m.M
	if i4 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fa = Fn8849(m, cp)
	a = m.M
	if fa == 0 {
		goto aY
	}
	G = fa
	goto ax
bF:
	i8 = m.Env.PyObject_GetAttr(m, G, fb)
	a = m.M
	H = i8
	goto bG
bH:
	jc = m.Env.PyObject_GetAttr(m, H, fg)
	a = m.M
	i = jc
	goto bI
bJ:
	fi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fi {
		goto aZ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fj
	if fj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	if g == i {
		bi = 1
		goto q
	}
	jd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < je {
		goto X
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if jf&64 == 0 {
		goto X
	}
	jg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jg)+84))
	if -1 < fk {
		goto a0
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jh&64 == 0 {
		goto a0
	}
	fl = 1
	if g == i {
		aS = fl
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cq == 0 {
		goto cx
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	if fn < 1 {
		aS = fm
		goto g
	}
	cr = cq + 16
	fo = fn
cy:
	ji = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ji == i {
		goto cz
	}
	fp = fo + -1
	if fp == 0 {
		aS = fm
		goto g
	}
	cr = cr + 4
	fo = fp
	goto cy
q:
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fz {
		goto a1
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fA
	if fA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	if R == 0 {
		goto a2
	}
	jr = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if jr == F {
		goto a2
	}
	js = m.Env.PyException_SetTraceback(m, R, F)
	a = m.M
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = R
	if bj == 0 {
		goto Y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto Y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fC
	if fC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Y:
	if g == 0 {
		goto Z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto Z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if F == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fF {
		goto aa
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fG
	if fG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	if bi != 0 {
		goto cA
	}
	aD = bk
	aE = 0
	aF = ab
	goto az
X:
	jq = m.Env.PyErr_GivenExceptionMatches(m, g, i)
	a = m.M
	bi = jq
	goto q
a0:
	if fk&67108864 == 0 {
		goto X
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= ct {
		goto cB
	}
	cz = 0
a3:
	bi = cz
	goto q
a4:
	bi = fr
	goto q
g:
	fr = aS
	goto a4
cx:
	cs = g
cC:
	if cs == 0 {
		goto cD
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if fq != i {
		cs = fq
		goto cC
	}
	aS = fl
	goto g
cz:
	fr = 1
	goto a4
cD:
	jj = m.G14
	aS = base.B2i32(i == jj)
	goto g
cB:
	cu = i + 16
	fs = ct
cE:
	jk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if g == jk {
		goto cF
	}
	ft = fs + -1
	if ft != 0 {
		cu = cu + 4
		fs = ft
		goto cE
	}
	cv = 0
cG:
	ax = *(*int32)(unsafe.Add(a, uint32(i+16+cv<<2)))
	jl = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+84))
	if -1 < jm {
		goto h
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if jn&64 == 0 {
		goto h
	}
	bh = 1
	if g == ax {
		aT = bh
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cw == 0 {
		goto cH
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if fu < 1 {
		goto h
	}
	cx = cw + 16
	fv = fu
cI:
	jo = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jo == ax {
		aT = bh
		goto i
	}
	fw = fv + -1
	if fw == 0 {
		goto h
	}
	cx = cx + 4
	fv = fw
	goto cI
cF:
	cz = 1
	goto a3
i:
	cz = aT
	goto a3
cJ:
	aT = 0
	goto i
h:
	fy = cv + 1
	if fy != ct {
		cv = fy
		goto cG
	}
	goto cJ
cH:
	cy = g
cK:
	if cy == 0 {
		goto cL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cy)+128))
	if fx != ax {
		cy = fx
		goto cK
	}
	aT = bh
	goto i
cL:
	jp = m.G14
	if ax == jp {
		aT = bh
		goto i
	}
	goto h
cA:
	fH = m.G1
	Fn8843(m, fH+14220, ab, fH+1735)
	a = m.M
	Fn8918(m, W, b+172, b+164, b+168)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fI {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fI + 1
cM:
	jt = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[132])))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fJ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ + 1
cN:
	if f != 0 {
		goto cO
	}
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fK + 35942
	ju = m.G27
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fK+11032, b)
	a = m.M
	aA = z
	aB = 112
j:
	cD = 0
	ae = cD
	af = aA
	ag = cD
	ah = cD
	bl = aB
ab:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bm
	if af == bm {
		goto ac
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f9 {
		goto ac
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ga
	if ga != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	if ah == 0 {
		goto ad
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gb {
		goto ad
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gc
	if gc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if ae == 0 {
		goto ae
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gd {
		goto ae
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge
	if ge != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ae:
	if ag == 0 {
		goto af
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto af
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	gh = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	I = *(*int32)(unsafe.Add(a, uint32(gh)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(gh))) = cE
	if I == cE {
		goto cP
	}
	jO = m.G5
	if I != jO {
		goto cQ
	}
cP:
	if I == 0 {
		goto ag
	}
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto ag
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	gm = 0
	aZ = gm
	a0 = gm
	gn = cE
cR:
	Fn8918(m, aX, b+160, b+156, b+152)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gp {
		goto a5
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gq
	if gq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a5:
	gr = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gn
	if bn == 0 {
		goto ah
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gs {
		goto ah
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gt
	if gt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ah:
	if aZ == 0 {
		goto ai
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gu {
		goto ai
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gv
	if gv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ai:
	if a0 == 0 {
		goto aj
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gw {
		goto aj
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gx
	if gx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bp == 0 {
		goto a6
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if jP == aC {
		goto a6
	}
	jQ = m.Env.PyException_SetTraceback(m, bp, aC)
	a = m.M
a6:
	bq = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	*(*int32)(unsafe.Add(a, uint32(aX)+88)) = bp
	if bq == 0 {
		goto ak
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gy {
		goto ak
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gz
	if gz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ak:
	if bo == 0 {
		goto al
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gA {
		goto al
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gB
	if gB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
al:
	if aC == 0 {
		goto am
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gC {
		goto am
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gD
	if gD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	cH = br
	cI = bl
	goto K
a7:
	f8 = 0
	ae = f8
	af = f5
	ag = f6
	ah = f8
	bl = f7
	goto ab
cO:
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fL + 1
cS:
	jx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[128])))
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fN == 0 {
		goto cT
	}
	jz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, O, fM)
	a = m.M
	ac = jz
cU:
	cA = 112
	cB = 0
	if ac != 0 {
		goto cV
	}
	ae = 0
	af = z
	ag = cB
	ah = f
	bl = cA
	goto ab
cT:
	jA = m.Env.PyObject_GetAttr(m, O, fM)
	a = m.M
	ac = jA
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	jB = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[133])))
	if ad == 0 {
		ae = ac
		af = z
		ag = cB
		ah = f
		bl = cA
		goto ab
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fO + 1
cW:
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[134])))
	aU = m.Env.PyObject_VectorcallMethod(m, jD, b+96, int32(-2147483647), ad)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto a8
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fR {
		goto a9
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fS
	if fS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fT {
		goto ba
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fU
	if fU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	if aU == 0 {
		f5 = z
		f6 = cB
		f7 = cA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	S = m.Env.PyObject_VectorcallMethod(m, jF, b+96, int32(-2147483646), int32(0))
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto bb
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bb:
	fX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fX {
		goto bc
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY
	if fY != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bc:
	az = 111
	cC = 0
	if S == cC {
		aA = cC
		aB = az
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jG = m.G17
	if fZ == jG {
		goto cX
	}
	jH = m.G5
	if S != jH {
		f0 = m.G1
		jI = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = f0 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jI
		jJ = m.G10
		jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
		jL = m.Env.PyErr_Format(m, jK, f0+24481, b+16)
		a = m.M
		f5 = cC
		f6 = S
		f7 = az
		goto a7
	}
cX:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	jM = m.G25
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	aW = Fn8842(m, jN, b+100, -2147483647)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f1 {
		goto bd
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f2
	if f2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	if aW == 0 {
		aA = aV
		aB = az
		goto j
	}
	Fn8899(m, aW, ay)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f3 {
		aA = aV
		aB = az
		goto j
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f4
	if f4 != 0 {
		aA = aV
		aB = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aA = aV
	aB = az
	goto j
cQ:
	cF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gk {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gk + 1
cY:
	aY = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aY != 0 {
		goto cZ
	}
	cG = 0
be:
	aZ = cF
	a0 = cG
	gn = I
	goto cR
cZ:
	gl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gl {
		cG = aY
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gl + 1
	cG = aY
	goto be
}
