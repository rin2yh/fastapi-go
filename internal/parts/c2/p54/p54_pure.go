//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p53"
	"unsafe"
)

func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h2, b, cy, h3, bq, cz, bI, cA, bJ, cB, h4, h5, bK, cC, bL, cD int32
	var br, h6, h7, h8, h9, ia, cE, bM, bN, cF, ib, cG, cH, bO, V, W int32
	var ic, id, ie, ig, cI, ih, cJ, h, c, ii, cK, ij, ik, o, cL, il int32
	var im, in, io, J, cM, cN, cO, cP, bs, ip, iq, cQ, bt, ir, is, cR int32
	var cS, cT, it, bP, iu, aq, cU, cV, iv, iw, ix, cW, K, cX, iy, bQ int32
	var iz, ar, cY, cZ, iA, iB, iC, c0, z, iD, iE, bR, bS, c1, c2, c3 int32
	var c4, X, c5, as, c6, iF, iG, Y, c7, c8, c9, da, bT, db, at, dc int32
	var dd, de, df, iH, iI, au, dg, dh, di, dj, dk, dl, dm, dn, do, bu int32
	var iJ, iK, dp, dq, dr, iL, bU, iM, av, ds, dt, iN, iO, iP, du, L int32
	var dv, iQ, bV, iR, aw, dw, dx, iS, iT, iU, dy, A, iV, iW, bW, bX int32
	var dz, dA, dB, dC, Z, dD, ax, dE, iX, iY, aa, dF, dG, dH, dI, bY int32
	var bZ, ay, dJ, dK, dL, dM, iZ, i0, az, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, i1, i2, dY, b0, b1, dZ, bv, i3, i4, d0, d1, d2 int32
	var d3, i5, b2, i6, aA, d4, d5, i7, i8, i9, d6, B, d7, ja, b3, jb int32
	var aB, d8, d9, jc, jd, je, ea, C, jf, jg, b4, b5, eb, ec, ed, ee int32
	var ef, aC, ab, eg, jh, ji, ac, eh, ei, ej, ek, b6, el, aD, em, en int32
	var eo, ep, jj, jk, aE, eq, er, es, et, eu, ev, ew, ex, ey, jl, ez int32
	var jm, eA, jn, jo, P, eB, N, jp, jq, eC, eD, eE, aF, eF, jr, b7 int32
	var js, aG, eG, eH, jt, ju, jv, eI, D, jw, jx, b8, b9, eJ, eK, eL int32
	var eM, ad, eN, aH, eO, jy, eP, eQ, eR, eS, f, ca, eT, bw, jz, jA int32
	var eU, jB, jC, d, eV, jD, jE, ae, jF, aI, cb, eW, cc, eX, eY, eZ int32
	var e0, aJ, e1, cd, ce, cf, jG, jH, cg, e2, e3, jI, e4, e5, jJ, jK int32
	var e6, e7, bx, jL, jM, e8, e9, fa, jN, ch, jO, aK, fb, fc, jP, jQ int32
	var jR, fd, w, Q, jS, by, af, fe, ff, ag, fg, fh, fi, fj, jT, jU int32
	var aL, fk, fl, jV, jW, aM, fm, fn, fo, fp, fq, fr, fs, ft, jX, ci int32
	var jY, aN, fu, fv, jZ, j0, j1, fw, E, R, fx, j2, cj, ah, fy, fz int32
	var ai, fA, fB, fC, fD, j3, j4, aO, fE, fF, j5, j6, aP, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, j7, j8, fQ, fR, fS, fT, fU, fV, fW int32
	var j9, ka, kb, kc, fX, fY, fZ, f0, f1, f2, f3, aQ, f4, bz, f5, f6 int32
	var f7, kd, ck, ke, aR, f8, f9, kf, kg, kh, ga, O, gb, ki, cl, kj int32
	var aS, gc, gd, kk, kl, km, ge, F, kn, ko, cm, cn, gf, gg, gh, gi int32
	var aj, gj, aT, gk, kp, kq, ak, gl, gm, gn, gp, bA, co, al, gq, gr int32
	var gs, gt, gu, aU, gv, gw, gx, kr, ks, aV, gy, gz, gA, gB, gC, gD int32
	var gE, gF, kt, cp, ku, aW, gG, gH, kv, kw, kx, gI, G, gJ, ky, cq int32
	var kz, aX, gK, gL, kA, kB, kC, gM, H, kD, kE, cr, cs, gN, gO, gP int32
	var gQ, am, gR, aY, gS, kF, kG, an, gT, gU, gV, gW, bB, gX, ao, gY int32
	var gZ, g0, g1, g2, aZ, g3, g4, kH, kI, a0, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, a1, a2 int32
	var a3, a4, a5, a6, a7, hp, ct, a8, hq, hr, cu, cv, cw, hs, ht, hu int32
	var hv, hw, hx, hy, a9, ba, bb, bc, ap, bd, be, hz, bf, bg, bh, bi int32
	var hA, p, q, r, s, t, u, hB, i, j, v, k, l, n, I, x int32
	var y, bC, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, cx int32
	var bj, bk, bl, bm, hP, hQ, S, T, U, hR, hS, g, e, bD, hT, hU int32
	var bE, hV, hW, bn, bF, kJ, kK, kL, bG, hX, hY, bH, hZ, h0, h1, bo int32
	var bp int32
	var kM int64
	_, _, _ = h8, kb, kL
	h2 = m.G0
	b = h2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cy = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h3
	kM = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kM
	if l3 == 0 {
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto j
	}
	if bq == 0 {
		goto K
	}
	cz = l1 + l2<<2
	switch l2 {
	case 0:
		goto bv
	case 1:
		goto L
	case 2:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br + 54333
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br + 27185
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, br+122245, b+16)
	a = m.M
k:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bH == 0 {
		goto q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hZ {
		goto q
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h0
	if h0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	h1 = m.G1
	Fn3370(m, h1+54317, 822, h1+3301)
	a = m.M
	bo = 0
	bp = b
l:
	m.G0 = bp + 96
	return bo
j:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bG == 0 {
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hX {
		goto k
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hY
	if hY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF + 54333
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF + 27185
	kJ = m.G10
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_Format(m, kK, bF+122245, b+48)
	a = m.M
	goto j
by:
	bn = V + 2
	goto e
bz:
	bn = V + 3
	goto e
m:
	ih = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[2])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if cK == 0 {
		goto bA
	}
	ij = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	o = ij
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	cL = 823
	if o == 0 {
		ap = cL
		goto d
	}
	il = m.G22
	if o == il {
		goto M
	}
	im = m.G21
	if o == im {
		goto M
	}
	in = m.G5
	if o != in {
		goto bC
	}
M:
	io = m.G22
	cN = base.B2i32(o == io)
bD:
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto N
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if cN == bs {
		goto r
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[3])))
	cQ = Fn3541(m, h, iq)
	a = m.M
	if 0 <= cQ {
		goto bE
	}
	bd = bs
	be = 828
n:
	hz = 0
	bf = bd
	bg = hz
	bh = hz
	bi = be
o:
	hA = 0
	p = bf
	q = bg
	r = bh
	s = hA
	t = hA
	u = bi
b:
	hB = 0
	i = p
	j = q
	v = b
	k = r
	l = s
	n = t
	I = u
	x = hB
	y = hB
c:
	bC = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if bC == 0 {
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		goto s
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hE {
		goto t
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hF
	if hF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if l == 0 {
		goto u
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hG {
		goto u
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hH
	if hH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	hI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hI {
		goto v
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hJ
	if hJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hK {
		goto w
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hL
	if hL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hM {
		goto x
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hN
	if hN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	hO = m.G1
	Fn3370(m, hO+54317, I, hO+3301)
	a = m.M
	cx = 0
	if y == cx {
		S = cx
		T = v
		U = x
		goto y
	}
	bj = cx
	bk = v
	bl = x
	bm = y
O:
	hP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hP {
		S = bj
		T = bk
		U = bl
		goto y
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hQ
	if hQ != 0 {
		S = bj
		T = bk
		U = bl
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	S = bj
	T = bk
	U = bl
y:
	if U == 0 {
		g = S
		e = T
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hR {
		g = S
		e = T
		goto a
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hS
	if hS != 0 {
		g = S
		e = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = S
	e = T
a:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if bD == 0 {
		goto z
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hT {
		goto z
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hU
	if hU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if bE == 0 {
		bo = g
		bp = e
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hV {
		bo = g
		bp = e
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hW
	if hW != 0 {
		bo = g
		bp = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bo = g
	bp = e
	goto l
P:
	cE = (2 - l2) & 3
	if cE == 0 {
		bO = l2
		goto bF
	}
	bM = l2
	bN = b + 72 + l2<<2
	cF = cE
bG:
	ib = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ib == 0 {
		bn = bM
		goto e
	}
	cG = bM + 1
	cH = cF + -1
	if cH != 0 {
		bM = cG
		bN = bN + 4
		cF = cH
		goto bG
	}
	bO = cG
bF:
	if uint32(l2+1) < 3 {
		goto m
	}
	V = bO
	W = b + 72 + bO<<2
bH:
	ic = *(*int32)(unsafe.Add(a, uint32(W)))
	if ic == 0 {
		bn = V
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if id != 0 {
		goto bI
	}
	bn = V + 1
	goto e
bv:
	h9 = m.G1
	ia = Fn3462(m, l3, cz, b+80, b+72, l2, bq, h9+54333)
	a = m.M
	if ia < 0 {
		goto j
	}
	goto P
K:
	if l2 != 2 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cC {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cC + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cD + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	goto m
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cB + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	h4 = m.G1
	h5 = Fn3462(m, l3, cz, b+80, b+72, l2, bq, h4+54333)
	a = m.M
	if h5 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto P
bw:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cA + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	goto L
bI:
	ie = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if ie == 0 {
		goto by
	}
	ig = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if ig == 0 {
		goto bz
	}
	cI = V + 4
	if cI != 2 {
		V = cI
		W = W + 16
		goto bH
	}
	goto m
bA:
	ik = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	o = ik
	goto bB
d:
	bd = 0
	be = ap
	goto n
bC:
	J = 0
	cM = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cM < J {
		i = J
		j = J
		v = b
		k = J
		l = J
		n = J
		I = cL
		x = J
		y = J
		goto c
	}
	cN = cM
	goto bD
f:
	p = a9
	q = ba
	r = bb
	s = 0
	t = c
	u = bc
	goto b
Q:
	hy = 0
	a9 = hy
	ba = hy
	bb = bt
	bc = 830
	goto f
R:
	p = hv
	q = 0
	r = hw
	s = K
	t = c
	u = hx
	goto b
S:
	hv = 0
	hw = bt
	hx = 830
	goto R
T:
	bf = c
	bg = 0
	bh = bu
	bi = 833
	goto o
U:
	hu = 0
	p = c
	q = hu
	r = hs
	s = hu
	t = L
	u = ht
	goto b
V:
	hs = bu
	ht = 833
	goto U
A:
	bf = cu
	bg = cv
	bh = c
	bi = cw
	goto o
W:
	cu = 0
	cv = bv
	cw = 837
	goto A
X:
	cu = B
	cv = bv
	cw = 837
	goto A
Y:
	cu = hq
	cv = 0
	cw = hr
	goto A
r:
	jl = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[4])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eA == 0 {
		goto bN
	}
	jn = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	P = jn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	eB = 839
	if P == 0 {
		bd = bs
		be = eB
		goto n
	}
	N = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[5])))
	eC = Fn3541(m, P, jq)
	a = m.M
	if eC < N {
		i = N
		j = N
		v = b
		k = N
		l = N
		n = N
		I = eB
		x = N
		y = N
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eD {
		goto Z
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if eC == aF {
		goto bP
	}
	eF = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[6])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[7])))
	js = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jr, b7, js)
	a = m.M
	if aG == 0 {
		goto bQ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		D = aG
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eG + 1
	D = aG
aa:
	jw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = m.G27
	if jw == jx {
		goto bR
	}
	ad = 0
	eN = b + 84
	aH = D
	eO = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	jy = Fn3379(m, aH, eN, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jy
	if ad == 0 {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eP {
		goto B
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eQ
	if eQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	eR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eR {
		goto ab
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eS
	if eS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ab:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f == 0 {
		goto C
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	eT = m.Env.PyObject_Size(m, f)
	a = m.M
	if eT == -1 {
		ct = ca
		goto D
	}
	bw = m.Env.PyLong_FromSsize_t(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	if bw == 0 {
		ct = ca
		goto D
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	jA = m.G24
	if jz == jA {
		d = bw
		goto bT
	}
	eU = 0
	jB = Fn3554(m, b+92)
	a = m.M
	if jB < eU {
		ct = eU
		goto D
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = jC
bT:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	jD = m.G5
	jE = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[8])))
	if d == jD {
		goto ac
	}
	jF = m.G5
	if ae == jF {
		goto ac
	}
	if d == ae {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aI != cb {
		goto bU
	}
	aJ = int32(uint32(aI) >> 3)
bV:
	if aJ == 0 {
		goto p
	}
	if aJ == 1 {
		goto bW
	}
	e1 = aJ<<2 + 8
	cd = d + e1
	ce = ae + e1
	cf = aJ
bX:
	jG = *(*int32)(unsafe.Add(a, uint32(cd)))
	jH = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = jG - jH
	if uint32(cf) < 2 {
		aQ = cg
		goto ad
	}
	e2 = -4
	if cg == 0 {
		cd = cd + e2
		ce = ce + e2
		cf = cf + -1
		goto bX
	}
	aQ = cg
ad:
	if aQ == 0 {
		goto p
	}
	if aI&2 != 0 {
		goto bY
	}
	f4 = aQ
bZ:
	bz = f4
E:
	f5 = int32(uint32(bz) >> 31)
b0:
	if f5 == 0 {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
b1:
	f7 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[6])))
	ck = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[9])))
	ke = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kd, ck, ke)
	a = m.M
	if aR == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f8 {
		O = aR
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f8 + 1
	O = aR
ae:
	gb = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[6])))
	cl = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[10])))
	kj = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cl, kj)
	a = m.M
	if aS == 0 {
		goto b3
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gc {
		F = aS
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gc + 1
	F = aS
af:
	kn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ko = m.G27
	if kn == ko {
		goto b4
	}
	aj = 0
	gj = b + 84
	aT = F
	gk = -2147483646
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kq
	ak = Fn3379(m, aT, gj, gk)
	a = m.M
	if aj == 0 {
		goto F
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto F
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	gn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gn {
		goto ag
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gp
	if gp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	bA = 843
	co = 0
	if ak == co {
		hh = co
		hi = bA
		goto ah
	}
	al = Fn3481(m, O, ak, 0)
	a = m.M
	if al != 0 {
		goto b6
	}
	i = co
	j = ak
	v = b
	k = c
	l = O
	n = 0
	I = bA
	x = d
	y = f
	goto c
bE:
	if cQ == 0 {
		goto ai
	}
	bt = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[12])))
	cR = Fn3553(m, h, is)
	a = m.M
	if bt <= cR {
		goto b7
	}
	b0 = bt
	b1 = 829
aj:
	dZ = 0
	bf = dZ
	bg = dZ
	bh = b0
	bi = b1
	goto o
b8:
	if dY == 0 {
		goto r
	}
	bv = 0
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[13])))
	d0 = Fn3553(m, h, i4)
	a = m.M
	if bv <= d0 {
		goto b9
	}
	d1 = 0
	bf = d1
	bg = bv
	bh = d1
	bi = dX
	goto o
ai:
	dW = 0
	dX = 836
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[14])))
	dY = Fn3529(m, i2, h)
	a = m.M
	if dW <= dY {
		goto b8
	}
	b0 = dW
	b1 = dX
	goto aj
b7:
	if cR == 0 {
		goto ca
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
cb:
	cT = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[6])))
	bP = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[15])))
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, it, bP, iu)
	a = m.M
	if aq == 0 {
		goto cc
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		K = aq
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU + 1
	K = aq
ak:
	cX = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[6])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[10])))
	iz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bQ, iz)
	a = m.M
	if ar == 0 {
		goto cd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		z = ar
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY + 1
	z = ar
al:
	iD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iE = m.G27
	if iD == iE {
		goto ce
	}
	X = 0
	c5 = b + 84
	as = z
	c6 = -2147483646
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iG
	Y = Fn3379(m, as, c5, c6)
	a = m.M
	if X == 0 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
am:
	bT = 830
	db = 0
	if Y != 0 {
		goto cg
	}
	hv = db
	hw = 0
	hx = bT
	goto R
ca:
	bu = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[16])))
	dp = Fn3553(m, h, iK)
	a = m.M
	if bu <= dp {
		goto ch
	}
	b0 = bu
	b1 = 832
	goto aj
cc:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto ci
	}
	iv = m.G13
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, cV, iw)
	a = m.M
	if ix == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cW = Fn3383(m, bP)
	a = m.M
	if cW == 0 {
		goto Q
	}
	K = cW
	goto ak
cd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto cj
	}
	iA = m.G13
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, cZ, iB)
	a = m.M
	if iC == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	c0 = Fn3383(m, bQ)
	a = m.M
	if c0 == 0 {
		goto S
	}
	z = c0
	goto al
ce:
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c1 + 1
ck:
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
cl:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	X = bS
	c5 = b + 80
	as = bR
	c6 = 3
	goto cf
cg:
	at = Fn3481(m, K, Y, 0)
	a = m.M
	if at == 0 {
		p = db
		q = Y
		r = 0
		s = K
		t = c
		u = bT
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	au = m.Env.PyObject_VectorcallMethod(m, iI, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	if au == 0 {
		ap = bT
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		goto as
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dl
	if dl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	dm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		g = dm
		e = b
		goto a
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = dn + 1
	g = do
	e = b
	goto a
ch:
	if dp == 0 {
		goto ai
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
cm:
	dr = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[6])))
	bU = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[18])))
	iM = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bU, iM)
	a = m.M
	if av == 0 {
		goto cn
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		L = av
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
	L = av
at:
	dv = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[6])))
	bV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[10])))
	iR = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, bV, iR)
	a = m.M
	if aw == 0 {
		goto co
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		A = aw
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw + 1
	A = aw
au:
	iV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iW = m.G27
	if iV == iW {
		goto cp
	}
	Z = 0
	dD = b + 84
	ax = A
	dE = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	aa = Fn3379(m, ax, dD, dE)
	a = m.M
	if Z == 0 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	dH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	bY = 833
	bZ = 0
	if aa == bZ {
		hs = bZ
		ht = bY
		goto U
	}
	ay = Fn3481(m, L, aa, 0)
	a = m.M
	if ay != 0 {
		goto cr
	}
	p = c
	q = aa
	r = bZ
	s = 0
	t = L
	u = bY
	goto b
cn:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto cs
	}
	iN = m.G13
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, dt, iO)
	a = m.M
	if iP == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	du = Fn3383(m, bU)
	a = m.M
	if du == 0 {
		goto T
	}
	L = du
	goto at
co:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ct
	}
	iS = m.G13
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dx, iT)
	a = m.M
	if iU == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	dy = Fn3383(m, bV)
	a = m.M
	if dy == 0 {
		goto V
	}
	A = dy
	goto au
cp:
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dz + 1
cu:
	dA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dA {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dA + 1
cv:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	Z = bX
	dD = b + 80
	ax = bW
	dE = 3
	goto cq
cr:
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	az = m.Env.PyObject_VectorcallMethod(m, i0, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	if az == 0 {
		ap = bY
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		g = dT
		e = b
		goto a
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU + 1
	g = dV
	e = b
	goto a
b9:
	if d0 == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
cw:
	d3 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[6])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[20])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i5, b2, i6)
	a = m.M
	if aA == 0 {
		goto cx
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		B = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 1
	B = aA
aC:
	d7 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[6])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[10])))
	jb = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ja, b3, jb)
	a = m.M
	if aB == 0 {
		goto cy
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d8 {
		C = aB
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8 + 1
	C = aB
aD:
	jf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jg = m.G27
	if jf == jg {
		goto cz
	}
	ef = b + 84
	aC = C
	ab = 0
	eg = -2147483646
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ji
	ac = Fn3379(m, aC, ef, eg)
	a = m.M
	if ab == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto aE
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	b6 = 837
	if ac == 0 {
		hq = B
		hr = b6
		goto Y
	}
	el = 0
	aD = Fn3481(m, B, ac, el)
	a = m.M
	if aD != 0 {
		goto cB
	}
	p = B
	q = ac
	r = c
	s = el
	t = 0
	u = b6
	goto b
cx:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto cC
	}
	i7 = m.G13
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, d5, i8)
	a = m.M
	if i9 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	d6 = Fn3383(m, b2)
	a = m.M
	if d6 == 0 {
		goto W
	}
	B = d6
	goto aC
cy:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cD
	}
	jc = m.G13
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, d9, jd)
	a = m.M
	if je == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ea = Fn3383(m, b3)
	a = m.M
	if ea == 0 {
		goto X
	}
	C = ea
	goto aD
cz:
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eb {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eb + 1
cE:
	ec = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ec {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ec + 1
cF:
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto aF
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aF:
	ef = b + 80
	aC = b4
	ab = b5
	eg = 3
	goto cA
cB:
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		goto aH
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ep
	if ep != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aE = m.Env.PyObject_VectorcallMethod(m, jk, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto aI
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aE == 0 {
		ap = b6
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ex {
		g = ew
		e = b
		goto a
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex + 1
	g = ey
	e = b
	goto a
bN:
	jo = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	P = jo
	goto bO
C:
	bd = 0
	be = 840
	goto n
D:
	a8 = 0
	i = ct
	j = a8
	v = b
	k = a8
	l = a8
	n = a8
	I = 841
	x = a8
	y = f
	goto c
g:
	hp = 0
	i = a1
	j = a2
	v = a3
	k = a4
	l = hp
	n = hp
	I = a5
	x = a6
	y = a7
	goto c
aL:
	a1 = hm
	a2 = 0
	a3 = b
	a4 = hn
	a5 = ho
	a6 = d
	a7 = f
	goto g
aM:
	hm = hk
	hn = 0
	ho = hl
	goto aL
aN:
	hm = 0
	hn = c
	ho = 843
	goto aL
ah:
	hj = 0
	i = hh
	j = hj
	v = b
	k = c
	l = O
	n = hj
	I = hi
	x = d
	y = f
	goto c
aO:
	hh = 0
	hi = 843
	goto ah
aP:
	hk = 0
	hl = hg
	goto aM
aQ:
	hf = 0
	a1 = hf
	a2 = c
	a3 = b
	a4 = hf
	a5 = 845
	a6 = d
	a7 = f
	goto g
aR:
	a1 = 0
	a2 = c
	a3 = b
	a4 = G
	a5 = 845
	a6 = d
	a7 = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hc = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < hd {
		bj = hc
		bk = b
		bl = d
		bm = f
		goto O
	}
	he = m.G5
	*(*int32)(unsafe.Add(a, uint32(he))) = hd + 1
	bj = he
	bk = b
	bl = d
	bm = f
	goto O
aS:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	goto h
p:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gE + 1
cG:
	gF = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[6])))
	cp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[22])))
	ku = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kt, cp, ku)
	a = m.M
	if aW == 0 {
		goto cH
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gG {
		G = aW
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gG + 1
	G = aW
aT:
	gJ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[6])))
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[10])))
	kz = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ky, cq, kz)
	a = m.M
	if aX == 0 {
		goto cI
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gK {
		H = aX
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gK + 1
	H = aX
aU:
	kD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kE = m.G27
	if kD == kE {
		goto cJ
	}
	am = 0
	gR = b + 84
	aY = H
	gS = -2147483646
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kG
	an = Fn3379(m, aY, gR, gS)
	a = m.M
	if am == 0 {
		goto J
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gT {
		goto J
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gU
	if gU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	gV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gV {
		goto aV
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gW
	if gW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	bB = 845
	gX = 0
	if an != 0 {
		goto cL
	}
	a1 = gX
	a2 = c
	a3 = b
	a4 = G
	a5 = bB
	a6 = d
	a7 = f
	goto g
aW:
	f3 = 0
	p = f0
	q = f3
	r = f1
	s = aF
	t = f3
	u = f2
	goto b
aX:
	fZ = 0
	a9 = fX
	ba = fZ
	bb = fZ
	bc = fY
	goto f
aY:
	fX = bx
	fY = 848
	goto aX
aZ:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fW + 65843
	j9 = m.G4
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, fW+122409, b)
	a = m.M
	kc = m.G5
	p = kc
	q = fS
	r = fT
	s = aF
	t = fU
	u = fV
	goto b
a0:
	f0 = 0
	f1 = c
	f2 = 850
	goto aW
a1:
	p = fQ
	q = fR
	r = c
	s = 0
	t = E
	u = cj
	goto b
bW:
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aQ = j7 - j8
	goto ad
bP:
	e5 = 847
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[14])))
	e6 = Fn3529(m, jK, h)
	a = m.M
	if 0 <= e6 {
		goto cM
	}
	e7 = 0
	f0 = e7
	f1 = e7
	f2 = e5
	goto aW
bQ:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cN
	}
	jt = m.G13
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, eH, ju)
	a = m.M
	if jv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eI = Fn3383(m, b7)
	a = m.M
	if eI == 0 {
		goto C
	}
	D = eI
	goto aa
bR:
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eJ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eJ + 1
cO:
	eK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eK {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eK + 1
cP:
	eL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eL {
		goto a2
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eM
	if eM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	ad = b9
	eN = b + 80
	aH = b8
	eO = 2
	goto bS
ac:
	e3 = 0
	jI = m.Env.PyObject_RichCompare(m, d, ae, e3)
	a = m.M
	e4 = Fn3472(m, jI)
	a = m.M
	if e3 <= e4 {
		f5 = e4
		goto b0
	}
	hk = eV
	hl = 842
	goto aM
bU:
	eW = 3
	cc = aI & eW
	eX = cb & eW
	if !(uint32(cc) <= uint32(eX)) {
		bz = -1
		goto E
	}
	if !(uint32(eX) <= uint32(cc)) {
		bz = 1
		goto E
	}
	eY = 3
	eZ = int32(uint32(aI) >> (uint(eY) % 32))
	e0 = (eZ - int32(uint32(cb)>>(uint(eY)%32))) * (1 - cc)
	if e0 != 0 {
		bz = e0
		goto E
	}
	aJ = eZ
	goto bV
cM:
	if e6 == 0 {
		goto a3
	}
	bx = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[13])))
	e8 = Fn3553(m, h, jM)
	a = m.M
	if e8 < bx {
		bd = bx
		be = e5
		goto n
	}
	if e8 == 0 {
		goto a3
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
cQ:
	fa = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[6])))
	ch = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[23])))
	jO = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jN, ch, jO)
	a = m.M
	if aK == 0 {
		goto cR
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fb {
		w = aK
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb + 1
	w = aK
a4:
	Q = m.Env.PyObject_Repr(m, h)
	a = m.M
	if Q != 0 {
		goto cS
	}
	a9 = bx
	ba = w
	bb = 0
	bc = 848
	goto f
i:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		g = fN
		e = b
		goto a
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = fO + 1
	g = fP
	e = b
	goto a
a5:
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	goto i
a3:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fs + 1
cT:
	ft = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[6])))
	ci = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[24])))
	jY = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jX, ci, jY)
	a = m.M
	if aN == 0 {
		goto cU
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		E = aN
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
	E = aN
a6:
	R = m.Env.PyObject_Repr(m, h)
	a = m.M
	if R != 0 {
		goto cV
	}
	fx = 0
	p = fx
	q = fx
	r = c
	s = aF
	t = E
	u = 850
	goto b
cR:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cW
	}
	jP = m.G13
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fc, jQ)
	a = m.M
	if jR == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fd = Fn3383(m, ch)
	a = m.M
	if fd == 0 {
		goto aY
	}
	w = fd
	goto a4
cS:
	jS = m.G5
	if Q == jS {
		fS = w
		fT = 0
		fU = c
		fV = 848
		goto aZ
	}
	by = 848
	af = m.Env.PyUnicode_AsASCIIString(m, Q)
	a = m.M
	if af == 0 {
		a9 = Q
		ba = w
		bb = 0
		bc = by
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto a7
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a7:
	ag = m.Env.PyNumber_Add(m, w, af)
	a = m.M
	if ag == 0 {
		a9 = 0
		ba = w
		bb = af
		bc = by
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto a8
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto a9
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a9:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[25])))
	aL = m.Env.PyNumber_Add(m, ag, jU)
	a = m.M
	if aL == 0 {
		fX = ag
		fY = by
		goto aX
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto ba
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, jW, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto bb
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	if fn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	fo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fo {
		goto bc
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fp
	if fp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bc:
	if aM == 0 {
		ap = by
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fq {
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr
	if fr == 0 {
		fM = aM
		goto a5
	}
	goto i
cU:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cX
	}
	jZ = m.G13
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, fv, j0)
	a = m.M
	if j1 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fw = Fn3383(m, ci)
	a = m.M
	if fw == 0 {
		goto a0
	}
	E = fw
	goto a6
cV:
	j2 = m.G5
	if R == j2 {
		fS = 0
		fT = c
		fU = E
		fV = 850
		goto aZ
	}
	cj = 850
	ah = m.Env.PyUnicode_AsASCIIString(m, R)
	a = m.M
	if ah == 0 {
		fQ = R
		fR = 0
		goto a1
	}
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		goto bd
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fz
	if fz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bd:
	ai = m.Env.PyNumber_Add(m, E, ah)
	a = m.M
	if ai == 0 {
		fQ = 0
		fR = ah
		goto a1
	}
	fA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fA {
		goto be
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fB
	if fB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	fC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fC {
		goto bf
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fD
	if fD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bf:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[26])))
	aO = m.Env.PyNumber_Add(m, ai, j4)
	a = m.M
	if aO == 0 {
		hq = ai
		hr = cj
		goto Y
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fE {
		goto bg
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fF
	if fF != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, j6, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto bh
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	fI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fI {
		goto bi
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ
	if fJ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bi:
	if aP == 0 {
		ap = cj
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto i
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto i
	}
	fM = aP
	goto a5
bY:
	f4 = 0 - aQ
	goto bZ
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cY
	}
	kf = m.G13
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, f9, kg)
	a = m.M
	if kh == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	ga = Fn3383(m, ck)
	a = m.M
	if ga == 0 {
		goto aN
	}
	O = ga
	goto ae
b3:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto cZ
	}
	kk = m.G13
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, gd, kl)
	a = m.M
	if km == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	ge = Fn3383(m, cl)
	a = m.M
	if ge == 0 {
		goto aO
	}
	F = ge
	goto af
b4:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gf {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gf + 1
c0:
	gg = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gg + 1
c1:
	gh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gh {
		goto bj
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gi
	if gi != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bj:
	aj = cn
	gj = b + 80
	aT = cm
	gk = 3
	goto b5
b6:
	gq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gq {
		goto bk
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	gs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gs {
		goto bl
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gt
	if gt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	gu = 0
	aU = Fn3481(m, al, f, gu)
	a = m.M
	if aU == 0 {
		gv = 0
		i = gu
		j = gv
		v = b
		k = c
		l = gv
		n = al
		I = bA
		x = d
		y = f
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gw {
		goto bm
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gx
	if gx != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aV = m.Env.PyObject_VectorcallMethod(m, ks, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto bn
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	if gz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	gA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gA {
		goto bo
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gB
	if gB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bo:
	if aV == 0 {
		hg = bA
		goto aP
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD == 0 {
		hb = aV
		goto aS
	}
	goto h
cH:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto c2
	}
	kv = m.G13
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_GivenExceptionMatches(m, gH, kw)
	a = m.M
	if kx == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	gI = Fn3383(m, cp)
	a = m.M
	if gI == 0 {
		goto aQ
	}
	G = gI
	goto aT
cI:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto c3
	}
	kA = m.G13
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, gL, kB)
	a = m.M
	if kC == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	gM = Fn3383(m, cq)
	a = m.M
	if gM == 0 {
		goto aR
	}
	H = gM
	goto aU
cJ:
	cr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gN {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gN + 1
c4:
	gO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gO {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO + 1
c5:
	gP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gP {
		goto bp
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gQ
	if gQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bp:
	am = cs
	gR = b + 80
	aY = cr
	gS = 3
	goto cK
cL:
	ao = Fn3481(m, G, an, 0)
	a = m.M
	if ao == 0 {
		i = gX
		j = c
		v = b
		k = G
		l = 0
		n = an
		I = bB
		x = d
		y = f
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gY {
		goto bq
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gZ
	if gZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bq:
	g0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g0 {
		goto br
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	if g1 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	g2 = 0
	aZ = Fn3481(m, ao, f, g2)
	a = m.M
	if aZ == 0 {
		a1 = ao
		a2 = c
		a3 = b
		a4 = g2
		a5 = bB
		a6 = d
		a7 = f
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto bs
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	a0 = m.Env.PyObject_VectorcallMethod(m, kI, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	g5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g5 {
		goto bt
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g6
	if g6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bt:
	g7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g7 {
		goto bu
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g8
	if g8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bu:
	if a0 == 0 {
		hg = bB
		goto aP
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g9 {
		goto h
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ha
	if ha != 0 {
		goto h
	}
	hb = a0
	goto aS
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dU, b, dV, aD, aE, a8, dW, dX, x, an, dY, dZ, d0, ao, a9 int32
	var c, aF, ba, aG, d1, bb, d2, aH, d3, Q, bc, ap, d4, d5, d6, bd int32
	var be, bf, d7, d8, d9, ea, eb, bg, ec, ed, bh, ee, aI, ef, R, bi int32
	var bj, eg, eh, ei, bk, bl, ej, ek, aq, bm, bn, bo, bp, l, el, bq int32
	var em, br, en, eo, g, bs, bt, bu, ep, aJ, eq, S, bv, bw, er, es int32
	var et, bx, n, by, eu, aK, ev, T, bz, bA, ew, ex, ey, bB, y, ez int32
	var eA, aL, aM, bC, bD, bE, bF, bG, bH, z, K, bI, eB, A, bJ, ar int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, v, as, h, bW int32
	var eC, eD, bX, bY, bZ, at, eE, b0, eF, au, aN, av, aw, b1, ax, e int32
	var U, i, f, eG, eH, b2, eI, aO, b3, aP, b4, b5, aQ, aR, b6, b7 int32
	var eJ, eK, eL, b8, b9, ca, cb, cc, cd, aS, V, d, ce, cf, cg, ch int32
	var eM, eN, j, ci, cj, ck, eO, eP, eQ, eR, cl, cm, cn, co, eS, eT int32
	var eU, cp, eV, eW, B, eX, cq, cr, C, D, cs, ct, o, p, cu, cv int32
	var cw, cx, cy, q, cz, eY, aT, eZ, W, cA, cB, e0, e1, e2, cC, k int32
	var cD, e3, aU, e4, X, cE, cF, e5, e6, e7, cG, L, e8, e9, aV, aW int32
	var cH, cI, cJ, cK, N, cL, cM, Y, r, cN, cO, cP, cQ, cR, cS, cT int32
	var fa, aX, fb, Z, cU, cV, fc, fd, fe, cW, s, ff, fg, aY, aZ, cX int32
	var cY, cZ, c0, O, aa, c1, c2, ay, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, fh, a0, dc, dd, de, df, dg, dh, a1, a2, az, ab, ac, ad, di int32
	var dj, dk, a3, dl, dm, dn, do, dp, dq, dr, ds, dt, E, F, G, H int32
	var ae, af, ag, ah, ai, du, dv, aA, I, aB, J, dw, dx, dy, dz, dA int32
	var dB, t, fi, fj, a4, a5, dC, dD, dE, dF, P, aj, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, a6, ak, al, dP, u, w, dQ, dR, aC, dS, dT int32
	var am int32
	var fk int64
	_, _ = d0, d6
	a7 = 0
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dV = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	if l3 == a7 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto a
	}
	if aD == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 56106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 122704
	d4 = m.G10
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_Format(m, d5, ap+122245, b)
	a = m.M
a:
	dB = m.G1
	Fn3766(m, dB+56045, 335, dB+3044)
	a = m.M
	am = 0
g:
	m.G0 = b + 80
	return am
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == 0 {
		am = u
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		am = u
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		am = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	am = u
	goto g
d:
	dP = m.G1
	Fn3766(m, dP+56045, ak, dP+3044)
	a = m.M
	u = 0
	w = al
	goto b
k:
	ak = 345
	al = a6
	goto d
l:
	fi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fj = m.G27
	if fi == fj {
		goto as
	}
	P = 0
	aj = t
	dG = b + 68
	dH = -2147483648
at:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	dJ = Fn3765(m, aj, dG, dH)
	a = m.M
	if P == dI {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
m:
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	dO = m.G5
	if dJ != 0 {
		u = dJ
		w = dO
		goto b
	}
	a6 = dO
	goto k
au:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+87)))
	if ed&32 != 0 {
		goto av
	}
	bh = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[28])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
	ef = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aI, ef)
	a = m.M
	if R == 0 {
		goto aw
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		l = R
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	l = R
D:
	el = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[30])))
	em = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if br == 0 {
		goto ax
	}
	en = m.T0[br].(func(*base.Module, int32, int32) int32)(m, l, bq)
	a = m.M
	g = en
ay:
	if g != 0 {
		goto az
	}
	a1 = l
	a2 = 0
E:
	az = a1
	ab = 0
	ac = a2
	ad = 0
aA:
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	dk = 348
	a3 = 0
	if ab == a3 {
		E = dk
		F = a3
		G = ac
		H = ad
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		E = dk
		F = a3
		G = ac
		H = ad
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	dn = 348
	do = 0
	if dm != 0 {
		E = dn
		F = do
		G = ac
		H = ad
		goto e
	}
	dp = dn
	dq = do
	dr = ab
	ds = ac
	dt = ad
aB:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	E = dp
	F = dq
	G = ds
	H = dt
e:
	if G == 0 {
		aA = E
		I = F
		aB = c
		J = H
		goto n
	}
	ae = E
	af = F
	ag = c
	ah = G
	ai = H
G:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		aA = ae
		I = af
		aB = ag
		J = ai
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		aA = ae
		I = af
		aB = ag
		J = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aA = ae
	I = af
	aB = ag
	J = ai
n:
	if J == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	dA = m.G1
	Fn3766(m, dA+56045, aA, dA+3044)
	a = m.M
	u = 0
	w = aB
	goto b
aC:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aD
	}
	d7 = m.G13
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.G5
	ea = m.Env.PyErr_GivenExceptionMatches(m, bf, d8)
	a = m.M
	if ea == 0 {
		a6 = d9
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	eb = m.G5
	bg = Fn3769(m, aH)
	a = m.M
	if bg != 0 {
		t = bg
		goto l
	}
	a6 = eb
	goto k
aE:
	if x == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		aG = aF
		goto aF
	}
	ba = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	aG = ba
aF:
	d1 = m.G5
	if c != d1 {
		goto au
	}
	bb = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[31])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aH, d3)
	a = m.M
	if Q == 0 {
		goto aC
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		t = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc + 1
	t = Q
	goto l
z:
	if l2 != 1 {
		goto ar
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto q
A:
	dW = m.G1
	dX = Fn3849(m, l3, l1+l2<<2, b+64, b+60, l2, aD, dW+56106)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dX < 0 {
		goto aE
	}
	if l2 != 0 {
		c = x
		goto q
	}
	if x != 0 {
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 56106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 122704
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, an+122245, b+32)
	a = m.M
	goto a
aq:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto A
H:
	dh = 0
	ae = 348
	af = dh
	ag = c
	ah = g
	ai = dh
	goto G
I:
	dg = m.G1
	Fn3766(m, dg+56045, df, dg+3044)
	a = m.M
	u = 0
	w = c
	goto b
f:
	cz = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[28])))
	aT = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[32])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aT, eZ)
	a = m.M
	if W == 0 {
		goto aI
	}
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		k = W
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cA + 1
	k = W
J:
	cD = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[31])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e3, aU, e4)
	a = m.M
	if X == 0 {
		goto aJ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		L = X
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE + 1
	L = X
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e9 = m.G27
	if e8 == e9 {
		goto aK
	}
	N = 0
	cL = b + 68
	cM = -2147483646
	Y = k
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	r = Fn3765(m, Y, cL, cM)
	a = m.M
	if N == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto M
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	if r == 0 {
		goto s
	}
	cT = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	aX = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[33])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aX, fb)
	a = m.M
	if Z == 0 {
		goto aM
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
	s = Z
N:
	ff = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fg = m.G27
	if ff == fg {
		goto aN
	}
	O = 0
	aa = s
	c1 = b + 68
	c2 = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	ay = Fn3765(m, aa, c1, c2)
	a = m.M
	if O == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	if ay == 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c9 <= 1073741823 {
		goto aP
	}
	u = r
	w = q
	goto b
Q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = cy
	goto f
av:
	if 1073741823 < aG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
aQ:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto R
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if aq != 0 {
		goto aR
	}
	ak = 353
	al = c
	goto d
aw:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto S
	}
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bj, eh)
	a = m.M
	if ei != 0 {
		goto aS
	}
	ak = 348
	al = c
	goto d
S:
	bk = Fn3769(m, aI)
	a = m.M
	if bk != 0 {
		l = bk
		goto D
	}
	ak = 348
	al = c
	goto d
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aR:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		q = aq
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		q = aq
		goto f
	}
	cy = aq
	goto Q
ax:
	eo = m.Env.PyObject_GetAttr(m, l, bq)
	a = m.M
	g = eo
	goto ay
az:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto T
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	bu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[28])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[35])))
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aJ, eq)
	a = m.M
	if S == 0 {
		goto aT
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bv {
		n = S
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bv + 1
	n = S
U:
	by = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	aK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[36])))
	ev = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aK, ev)
	a = m.M
	if T == 0 {
		goto aU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bz {
		y = T
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bz + 1
	y = T
V:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G27
	if ez == eA {
		goto aV
	}
	bG = b + 64 | 4
	bH = -2147483646
	z = 0
	K = g
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bI = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eB
	A = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[38])))
	if A == 0 {
		az = n
		ab = z
		ac = K
		ad = y
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ + 1
aX:
	ar = m.Env.PyObject_Vectorcall(m, K, bG, bH, A)
	a = m.M
	if z == 0 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	if ar != 0 {
		goto aY
	}
	df = 348
	goto I
aT:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aZ
	}
	er = m.G13
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bw, es)
	a = m.M
	if et == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bx = Fn3769(m, aJ)
	a = m.M
	if bx == 0 {
		goto H
	}
	n = bx
	goto U
aU:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto a0
	}
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bA, ex)
	a = m.M
	if ey == 0 {
		a1 = n
		a2 = g
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bB = Fn3769(m, aK)
	a = m.M
	if bB == 0 {
		a1 = n
		a2 = g
		goto E
	}
	y = bB
	goto V
aV:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bC + 1
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
a2:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto aa
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	bG = b + 64
	bH = 3
	z = aM
	K = aL
	goto aW
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bU {
		goto ab
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bV
	if bV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		df = 349
		goto I
	}
	as = 0
	h = m.Env.PyObject_Dir(m, c)
	a = m.M
	if h == as {
		o = as
		p = as
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G28
	if bW == eC {
		goto a3
	}
	eD = m.G29
	if bW != eD {
		goto a4
	}
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX <= 1073741823 {
		goto a5
	}
	ax = 0
	e = h
	U = 0
w:
	i = ax
	f = 0
h:
	if U != 0 {
		goto a6
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = m.G28
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eG != eH {
		goto a7
	}
	if b2 <= i {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(eI+i<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if b3 < 1073741824 {
		b5 = b3
		aQ = aO
		goto ac
	}
	aR = aO
ad:
	V = i + 1
	d = aR
a8:
	if f == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cg + 1
a9:
	ch = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), int32(0))
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	ck = 0
	if j != 0 {
		goto ba
	}
	C = d
	D = ck
j:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		o = e
		p = D
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		o = e
		p = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	p = D
c:
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cu {
		E = 349
		F = o
		G = p
		H = as
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cv
	cw = 349
	cx = 0
	if cv != 0 {
		E = cw
		F = o
		G = p
		H = cx
		goto e
	}
	dp = cw
	dq = o
	dr = v
	ds = p
	dt = cx
	goto aB
af:
	if 1073741823 < aN {
		ax = au
		e = av
		U = aw
		goto w
	}
	b1 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		ax = au
		e = av
		U = aw
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ax = au
	e = av
	U = aw
	goto w
a4:
	at = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if at != 0 {
		goto bb
	}
	o = 0
	p = h
	goto c
a5:
	bY = bX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	bZ = 0
	au = bZ
	aN = bY
	av = h
	aw = bZ
	goto af
bb:
	eE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eE)+112))
	if b0 == 0 {
		o = at
		p = h
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	au = -1
	aN = eF
	av = at
	aw = b0
	goto af
bc:
	aS = 0
	if f == aS {
		o = e
		p = aS
		goto c
	}
	C = f
	D = aS
	goto j
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto ag
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if f == 0 {
		goto y
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		q = v
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd == 0 {
		cy = v
		goto Q
	}
	q = v
	goto f
a6:
	b6 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b6 != 0 {
		V = i
		d = b6
		goto a8
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto i
	}
	eJ = m.G18
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = Fn3788(m, b7, eK)
	a = m.M
	if eL == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ac:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5 + 1
	aR = aQ
	goto ad
a7:
	if b2 <= i {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+16+i<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b4 {
		aR = aP
		goto ad
	}
	b5 = b4
	aQ = aP
	goto ac
ba:
	eO = m.G22
	if j == eO {
		goto ah
	}
	eP = m.G21
	if j == eP {
		goto ah
	}
	eQ = m.G5
	if j != eQ {
		goto bd
	}
ah:
	eR = m.G22
	cm = base.B2i32(j == eR)
be:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		goto ai
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if cm != 0 {
		i = V
		f = d
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+87)))
	if eT&16 == 0 {
		goto aj
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cp == 0 {
		goto aj
	}
	eV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	B = eV
bf:
	if B != 0 {
		goto bg
	}
	C = d
	D = ck
	goto j
bd:
	cl = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cl {
		cm = cl
		goto be
	}
	C = d
	D = j
	goto j
aj:
	eW = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	B = eW
	goto bf
bg:
	eX = m.Env.PyDict_SetItem(m, v, d, B)
	a = m.M
	if eX != 0 {
		C = d
		D = B
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cq {
		i = V
		f = d
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cr
	if cr != 0 {
		i = V
		f = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = V
	f = d
	goto h
s:
	ak = 355
	al = q
	goto d
aI:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bh
	}
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cB, e1)
	a = m.M
	if e2 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cC = Fn3769(m, aT)
	a = m.M
	if cC == 0 {
		goto s
	}
	k = cC
	goto J
ak:
	de = 0
	ae = 355
	af = de
	ag = q
	ah = k
	ai = de
	goto G
aJ:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bi
	}
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cF, e6)
	a = m.M
	if e7 == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cG = Fn3769(m, aU)
	a = m.M
	if cG == 0 {
		goto ak
	}
	L = cG
	goto K
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH + 1
bj:
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cI {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	N = aW
	cL = b + 64
	cM = 3
	Y = aV
	goto aL
am:
	if 1073741823 < a0 {
		goto an
	}
	dd = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	u = dc
	w = q
	goto b
u:
	db = m.G1
	Fn3766(m, db+56045, 356, db+3044)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = fh
	dc = 0
	goto am
aM:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bl
	}
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, cV, fd)
	a = m.M
	if fe == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cW = Fn3769(m, aX)
	a = m.M
	if cW == 0 {
		goto u
	}
	s = cW
	goto N
aN:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cX + 1
bm:
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	O = aZ
	aa = aY
	c1 = b + 64
	c2 = 2
	goto aO
aP:
	da = c9 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	a0 = da
	dc = r
	goto am
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dC + 1
bo:
	dD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dD {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dD + 1
bp:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	P = a5
	aj = a4
	dG = b + 64
	dH = 1
	goto at
}
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hs, b, bM, ht, a6, cq, bN, cr, hu, hv, bO, hw, hx, hy, hz, a7 int32
	var hA, hB, hC, hD, hE, hF, a8, hG, hH, hI, cs, p, ct, a9, aD, cu int32
	var hJ, bP, hK, aE, cv, cw, hL, hM, hN, cx, bQ, J, hO, hP, ba, bR int32
	var cy, cz, cA, cB, aF, al, cC, cD, cE, d, cF, cG, cH, cI, bS, bT int32
	var am, l, aG, cJ, hQ, hR, cK, G, cL, cM, cN, an, hS, cO, cP, V int32
	var hT, cQ, cR, hU, hV, cS, f, hW, cT, cU, W, cV, cW, cX, bb, hX int32
	var X, cY, hY, bc, bU, cZ, c0, c1, c2, aH, ao, c3, c4, c5, aI, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, bd, hZ, bV, Y, h0, df, bW, dg int32
	var bX, dh, h1, be, x, y, di, h2, dj, h3, dk, h4, h5, i, bf, dl int32
	var h6, dm, h7, h8, h9, dn, ia, ib, do, ic, dp, dq, dr, ds, Z, dt int32
	var du, id, ie, bY, bZ, dv, dw, ig, bg, bh, aJ, b0, b1, ih, ii, dx int32
	var dy, b2, dz, dA, dB, dC, g, c, z, A, e, n, aK, ij, aL, dD int32
	var dE, dF, j, dG, dH, ik, dI, il, dJ, im, in, q, io, ip, iq, ir int32
	var dK, dL, dM, dN, is, dO, it, dP, iu, iv, iw, dQ, ix, iy, iz, iA int32
	var aa, dR, dS, dT, dU, dV, dW, dX, dY, iB, dZ, iC, d0, iD, d1, iE int32
	var iF, h, d2, d3, d4, iG, b3, iH, aM, d5, d6, iI, iJ, iK, d7, b4 int32
	var ab, iL, d8, iM, d9, iN, iO, H, ea, eb, iP, ec, iQ, ed, iR, iS int32
	var bi, ac, iT, ee, iU, ef, iV, iW, o, iX, iY, b5, eg, eh, b6, iZ int32
	var aN, b7, ei, ej, ad, ek, el, em, en, i0, eo, i1, i2, ep, b8, i3 int32
	var i4, i5, i6, eq, b9, ap, er, es, et, eu, ev, ew, ex, ca, ey, i7 int32
	var cb, i8, aO, ez, eA, i9, ja, jb, eB, cc, ae, jc, eC, jd, eD, je int32
	var jf, I, eE, eF, eG, jg, jh, aq, aP, eH, eI, cd, ce, eJ, eK, af int32
	var bj, bk, bl, ji, bm, eL, eM, eN, eO, ar, eP, eQ, eR, jj, eS, jk int32
	var eT, jl, jm, ag, eU, jn, cf, jo, aQ, eV, eW, jp, jq, jr, cg, ah int32
	var js, eX, jt, eY, ju, jv, ai, eZ, e0, jw, K, e1, jx, jy, k, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, jz, ff, jA, fg int32
	var jB, jC, aj, fh, fi, jD, jE, fj, jF, fk, jG, jH, aR, fl, as, jI int32
	var fm, jJ, fn, jK, jL, fo, fp, fq, ch, fr, jM, ci, jN, aS, fs, ft int32
	var jO, jP, jQ, fu, cj, L, jR, jS, bn, bo, fv, fw, fx, fy, aT, at int32
	var fz, fA, aU, fB, fC, fD, fE, fF, fG, fH, fI, jT, fJ, fK, fL, jU int32
	var ck, fM, fN, cl, bp, fO, aV, r, s, t, u, v, bq, aW, B, C int32
	var D, E, F, au, cm, br, fP, fQ, fR, bs, fS, fT, fU, bt, fV, fW int32
	var fX, fY, fZ, bu, f0, f1, f2, bv, f3, f4, f5, av, aw, ax, ak, jV int32
	var f6, jW, jX, jY, f7, jZ, j0, j1, j2, w, f8, f9, ga, gb, gc, j3 int32
	var j4, j5, j6, j7, cn, gd, ge, j8, co, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, bw, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var ay, az, aA, aB, aC, gC, gD, bx, gE, gF, gG, gH, gI, gJ, by, N int32
	var O, P, Q, R, S, T, U, bz, gK, gL, bA, gM, gN, bB, gO, gP int32
	var bC, gQ, gR, bD, gS, gT, gU, aX, aY, aZ, a0, a1, a2, a3, a4, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, bE, g9, ha int32
	var bF, hb, hc, bG, hd, he, bH, hf, hg, cp, hh, j9, ka, kb, kc, kd int32
	var bI, hi, hj, bJ, hk, hl, bK, hm, hn, bL, ho, hp, hq, a5 int32
	var hr, ke, kf int64
	_, _, _, _, _ = hz, hC, hI, h9, kd
	hs = m.G0
	b = hs - 192
	m.G0 = b
	hr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hr
	bM = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ht
	ke = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kf
	if l3 == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto c
	}
	if a6 == 0 {
		goto ah
	}
	cq = l1 + l2<<2
	switch l2 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7 + 25701
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7 + 122704
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, a7+122245, b+16)
	a = m.M
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == 0 {
		goto k
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hk {
		goto k
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hl
	if hl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bK == 0 {
		goto l
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hm {
		goto l
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hn
	if hn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bL == 0 {
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ho {
		goto m
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hp
	if hp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
m:
	hq = m.G1
	Fn4655(m, hq+25674, 817, hq+2246)
	a = m.M
	a5 = 0
h:
	m.G0 = b + 192
	return a5
c:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bI == 0 {
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hi {
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hj
	if hj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto g
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs != 0 {
		goto bi
	}
	cp = b + 112 | 4
aj:
	hh = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hh + 25701
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka
	kb = m.G10
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, hh+107563, b+48)
	a = m.M
	goto c
bf:
	hD = m.G1
	hE = Fn4764(m, l3, cq, b+112, b+144, l2, a6, hD+25701)
	a = m.M
	if hE < 0 {
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hF != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8 + 25701
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8 + 122704
	hG = m.G10
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, a8+122245, b+80)
	a = m.M
	goto c
ah:
	if l2 != 1 {
		goto bh
	}
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bO + 25701
	hw = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hw
	hx = m.G10
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, bO+107563, b)
	a = m.M
	goto c
bg:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cr {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cr + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	hu = m.G1
	hv = Fn4764(m, l3, cq, b+112, b+144, l2, a6, hu+25701)
	a = m.M
	if hv < 0 {
		goto c
	}
	goto ai
bi:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == 0 {
		cp = b + 112 | 8
		goto aj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ct == 0 {
		cp = b + 112 | 12
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	cu = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[45])))
	bP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[46])))
	hK = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bP, hK)
	a = m.M
	if aE == aD {
		goto bk
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	J = aE
bm:
	hO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hP = m.G27
	if hO == hP {
		goto bn
	}
	aF = J
	al = 0
	cC = b + 116
	cD = -2147483648
bo:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = Fn4652(m, aF, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if al == cE {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ak:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bS
	if d != 0 {
		goto bp
	}
	bT = bS
al:
	am = 0
	N = am
	O = am
	P = bT
	Q = am
	R = am
	S = 835
	T = am
	U = am
b:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bz == 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gK {
		goto o
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gL
	if gL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
o:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bA == 0 {
		goto p
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gM {
		goto p
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gN
	if gN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bB == 0 {
		goto q
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gO {
		goto q
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gP
	if gP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bC == 0 {
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gQ {
		goto r
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR
	if gR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bD == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
s:
	gU = m.G1
	Fn4655(m, gU+25674, S, gU+2246)
	a = m.M
	aX = 0
	aY = N
	aZ = O
	a0 = P
	a1 = Q
	a2 = R
	a3 = T
	a4 = U
bq:
	if aY == 0 {
		goto t
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gV {
		goto t
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gW
	if gW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	if aZ == 0 {
		goto u
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gX {
		goto u
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gY
	if gY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gZ {
		goto v
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g0
	if g0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g1 {
		goto w
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g2
	if g2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a4 == 0 {
		goto x
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g3 {
		goto x
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g4
	if g4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g5 {
		goto y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g6
	if g6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g7 {
		goto z
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g8
	if g8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE == 0 {
		goto A
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g9 {
		goto A
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ha
	if ha != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bF == 0 {
		goto B
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hb {
		goto B
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hc
	if hc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bG == 0 {
		goto C
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hd {
		goto C
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = he
	if he != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bH == 0 {
		a5 = aX
		goto h
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hf {
		a5 = aX
		goto h
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hg
	if hg != 0 {
		a5 = aX
		goto h
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a5 = aX
	goto h
bp:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	if l != 0 {
		goto br
	}
	aG = 0
	N = d
	O = aG
	P = bS
	Q = aG
	R = aG
	S = 837
	T = aG
	U = aG
	goto b
bk:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto am
	}
	hL = m.G13
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cw, hM)
	a = m.M
	if hN != 0 {
		goto bs
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	bT = cx
	goto al
am:
	bQ = Fn4658(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bQ
	if bQ != 0 {
		J = bQ
		goto bm
	}
	bT = 0
	goto al
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bn:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cy + 1
bt:
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto an
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	aF = ba
	al = bR
	cC = b + 112
	cD = 1
	goto bo
br:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	cK = 0
	G = m.Env.PyObject_VectorcallMethod(m, hR, b+112, int32(-2147483646), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	an = 838
	if G == cN {
		goto d
	}
	hS = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[48])))
	V = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if V == 0 {
		goto bw
	}
	hT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hT)+136))
	if cQ != 0 {
		goto bx
	}
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cR {
		f = V
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cR + 1
	f = V
ap:
	hW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[49])))
	W = m.Env.X_PyType_Lookup(m, cT, cU)
	a = m.M
	if W == 0 {
		goto by
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+136))
	if cW != 0 {
		goto bz
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	X = W
	cY = cV
bB:
	hY = m.G27
	if cY == hY {
		goto bC
	}
	aH = X
	ao = 0
	c3 = b + 116
	c4 = -2147483648
bD:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	aI = Fn4652(m, aH, c3, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	if ao == c5 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	if aI == da {
		goto E
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bV = hZ
bE:
	Y = *(*int32)(unsafe.Add(a, uint32(bV)))
	if Y == 0 {
		goto bF
	}
	h0 = m.G5
	if Y != h0 {
		goto bG
	}
bF:
	df = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if df != 0 {
		bV = df
		goto bE
	}
	bW = 0
	be = bW
	x = bW
	y = bW
bH:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	h2 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[50])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dk == di {
		goto bI
	}
	h4 = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, a9, dj)
	a = m.M
	i = h4
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	bf = 0
	dl = 839
	if i == bf {
		bq = bf
		goto F
	}
	h6 = m.G5
	if i != h6 {
		goto bK
	}
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm + 19817
	h7 = m.G4
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, dm+122409, b+64)
	a = m.M
	bq = bf
F:
	aW = 0
	B = aW
	C = aW
	D = aW
	E = aW
	F = aW
	au = bq
	cm = dl
at:
	br = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if br == 0 {
		goto G
	}
	fP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fP {
		goto G
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fQ
	if fQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fR
	bs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bs == fR {
		goto H
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fS {
		goto H
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fT
	if fT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	bt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bt == fU {
		goto I
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fV {
		goto I
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fW
	if fW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fX
	if au == fX {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bu == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
K:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f2
	bv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bv == f2 {
		goto L
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto L
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
L:
	f5 = m.G1
	Fn4655(m, f5+25674, cm, f5+2246)
	a = m.M
	Fn4798(m, bd, b+188, b+172, b+168)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ak = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	if ak == 0 {
		goto M
	}
	jV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(jV)+64))
	if f6 != 0 {
		goto bL
	}
	jW = m.Env.PyObject_Call(m, f, ak, int32(0))
	a = m.M
	w = jW
au:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gc
	if w == gc {
		goto M
	}
	j3 = m.G22
	if w == j3 {
		goto ax
	}
	j4 = m.G21
	if w == j4 {
		goto ax
	}
	j5 = m.G5
	if w != j5 {
		goto bM
	}
ax:
	j6 = m.G22
	cn = base.B2i32(w == j6)
bN:
	gd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gd {
		goto ay
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ge
	if ge != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	if cn < 0 {
		goto M
	}
	if cn != 0 {
		goto bO
	}
	j8 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4678(m, j8, av, aw, ax)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
M:
	gD = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = be
	if bx == 0 {
		goto N
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gE {
		goto N
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gF
	if gF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
N:
	if y == 0 {
		goto O
	}
	gG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gG {
		goto O
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gH
	if gH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if x == 0 {
		N = d
		O = l
		P = B
		Q = C
		R = D
		S = an
		T = E
		U = F
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gI {
		N = d
		O = l
		P = B
		Q = C
		R = D
		S = an
		T = E
		U = F
		goto b
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gJ
	if gJ != 0 {
		N = d
		O = l
		P = B
		Q = C
		R = D
		S = an
		T = E
		U = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	N = d
	O = l
	P = B
	Q = C
	R = D
	S = an
	T = E
	U = F
	goto b
d:
	by = 0
	N = d
	O = l
	P = cK
	Q = by
	R = by
	S = an
	T = by
	U = by
	goto b
bx:
	cS = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, V, G, cO)
	a = m.M
	if cS == 0 {
		goto d
	}
	f = cS
	goto ap
bw:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetObject(m, hV, cP)
	a = m.M
	goto d
e:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gC + 1
bP:
	aX = l
	aY = d
	aZ = l
	a0 = ay
	a1 = az
	a2 = aA
	a3 = aB
	a4 = aC
	goto bq
az:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ay = gw
	az = gx
	aA = gy
	aB = gz
	aC = gA
	goto e
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	c = g
	z = g
	A = g
	e = g
	n = g
	aK = b2
bQ:
	ij = Fn4774(m, aK, dz, b+176, b+180, b+184, dA)
	a = m.M
	switch ij + 1 {
	case 0:
		B = c
		C = z
		D = A
		E = e
		F = n
		au = g
		cm = dl
		goto at
	case 1:
		goto bR
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if A == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dF
	j = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if z == dF {
		goto Q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	ik = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[51])))
	il = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dJ == 0 {
		goto bS
	}
	im = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, j, dI)
	a = m.M
	q = im
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	if q != 0 {
		goto bU
	}
	r = c
	s = e
	t = n
	u = g
	v = 840
a:
	B = r
	C = j
	D = aL
	E = s
	F = t
	au = u
	cm = v
	goto at
aC:
	b2 = Z
	dz = 0
	dA = ds
	goto aA
E:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
by:
	ih = m.G4
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	m.Env.PyErr_SetObject(m, ii, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	goto E
bz:
	bb = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, W, G, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	if bb == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = bb
	cY = hX
	goto bB
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cZ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cZ + 1
bV:
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c0 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c1 {
		goto aD
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c2
	if c2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	aH = bc
	ao = bU
	c3 = b + 112
	c4 = 1
	goto bD
bG:
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dg + 1
bX:
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dh + 1
bY:
	h1 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	be = Y
	x = h1
	y = bX
	goto bH
bI:
	h5 = m.Env.PyObject_GetAttr(m, a9, dj)
	a = m.M
	i = h5
	goto bJ
bK:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ia = m.G9
	ib = m.G1
	if dn == ia {
		goto bZ
	}
	do = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[52])))
	ic = m.G33
	if dn != ic {
		goto b0
	}
bZ:
	dp = m.Env.PyDict_Size(m, i)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if dq <= 1073741823 {
		goto b1
	}
	aJ = i
	b0 = dp
	b1 = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aJ
	if aJ == 0 {
		bq = bf
		goto F
	}
	b2 = aJ
	dz = b0
	dA = b1
	goto aA
b0:
	if do == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ds = 0
	Z = m.Env.PyObject_VectorcallMethod(m, do, b+112, int32(-2147483647), ds)
	a = m.M
	if Z != 0 {
		goto b3
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	bq = dt
	goto F
b1:
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq + dr
	aJ = i
	b0 = dp
	b1 = dr
	goto aE
i:
	aJ = bg
	b0 = bh
	b1 = 0
	goto aE
b2:
	ig = m.Env.PyObject_GetIter(m, i)
	a = m.M
	bg = ig
	bh = 0
	goto i
b3:
	du = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	id = m.G29
	if du == id {
		goto aC
	}
	ie = m.G28
	if du == ie {
		goto aC
	}
	bY = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	bZ = 0
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		bg = bY
		bh = bZ
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		bg = bY
		bh = bZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bg = bY
	bh = bZ
	goto i
f:
	r = c
	s = e
	t = h
	u = aV
	v = 844
	goto a
aF:
	r = c
	s = e
	t = h
	u = ac
	v = fO
	goto a
aG:
	fO = 844
	goto aF
j:
	r = c
	s = ap
	t = h
	u = bp
	v = 848
	goto a
R:
	r = c
	s = ar
	t = h
	u = d
	v = cl
	goto a
aH:
	cl = 852
	goto R
aI:
	r = k
	s = ar
	t = h
	u = fM
	v = fN
	goto a
S:
	fM = 0
	fN = ck
	goto aI
T:
	ck = 856
	goto S
aJ:
	ck = 857
	goto S
b4:
	ck = 858
	goto S
aK:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	c = fJ
	z = j
	A = aL
	e = fK
	n = fL
	aK = jU
	goto bQ
b5:
	iC = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[53])))
	iD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if d1 == 0 {
		goto b6
	}
	iE = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, j, d0)
	a = m.M
	h = iE
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	if h != 0 {
		goto b8
	}
	r = c
	s = e
	t = n
	u = g
	v = 843
	goto a
aL:
	r = c
	s = e
	t = n
	u = 0
	v = dZ
	goto a
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto aN
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	if dX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dY
	if dV == dY {
		goto b5
	}
	iB = m.Env.PyDict_SetItem(m, l, aL, j)
	a = m.M
	if 0 <= iB {
		fJ = c
		fK = e
		fL = n
		goto aK
	}
	dZ = 841
	goto aL
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dL {
		goto aO
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dM
	if dM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dN
	Fn4632(m, y)
	a = m.M
	Fn4632(m, be)
	a = m.M
	Fn4632(m, x)
	a = m.M
	is = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[54])))
	it = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(it)+64))
	if dP != 0 {
		goto b9
	}
	iu = m.Env.PyObject_Call(m, f, dO, int32(0))
	a = m.M
	aa = iu
U:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto aP
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	if aa == 0 {
		N = d
		O = l
		P = c
		Q = z
		R = A
		S = an
		T = e
		U = n
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dT {
		ay = c
		az = z
		aA = A
		aB = e
		aC = n
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dU
	if dU != 0 {
		ay = c
		az = z
		aA = A
		aB = e
		aC = n
		goto e
	}
	gw = c
	gx = z
	gy = A
	gz = e
	gA = n
	gB = aa
	goto az
bS:
	in = m.Env.PyObject_GetAttr(m, j, dI)
	a = m.M
	q = in
	goto bT
bU:
	io = m.G22
	if q == io {
		goto aQ
	}
	ip = m.G21
	if q == ip {
		goto aQ
	}
	iq = m.G5
	if q != iq {
		goto ca
	}
aQ:
	ir = m.G22
	dV = base.B2i32(q == ir)
	goto aM
ca:
	dK = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dK {
		dV = dK
		goto aM
	}
	dZ = 840
	goto aL
b9:
	iv = m.G1
	iw = m.Env.Py_EnterRecursiveCall(m, iv+12537)
	a = m.M
	if iw != 0 {
		aa = dN
		goto U
	}
	dQ = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, f, dO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dQ != 0 {
		aa = dQ
		goto U
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto cb
	}
	iy = m.G1
	iz = m.G16
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+50997)
	a = m.M
cb:
	aa = 0
	goto U
b6:
	iF = m.Env.PyObject_GetAttr(m, j, d0)
	a = m.M
	h = iF
	goto b7
b8:
	if n == 0 {
		goto V
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto V
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	d4 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[55])))
	iH = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b3, iH)
	a = m.M
	if aM == 0 {
		goto cc
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d5 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	ab = aM
ce:
	iL = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[56])))
	iM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if d9 == 0 {
		goto cf
	}
	iN = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, ab, d8)
	a = m.M
	H = iN
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H == 0 {
		aV = g
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto aR
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	iP = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[57])))
	iQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ed == 0 {
		goto ch
	}
	iR = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	bi = iR
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	if bi != 0 {
		goto cj
	}
	r = c
	s = e
	t = h
	u = g
	v = 845
	goto a
cc:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto aS
	}
	iI = m.G13
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, d6, iJ)
	a = m.M
	if iK != 0 {
		goto ck
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d7
	aV = d7
	goto f
aS:
	b4 = Fn4658(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b4
	if b4 == 0 {
		aV = g
		goto f
	}
	ab = b4
	goto ce
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cf:
	iO = m.Env.PyObject_GetAttr(m, ab, d8)
	a = m.M
	H = iO
	goto cg
ch:
	iS = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	bi = iS
	goto ci
cj:
	ac = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ac == 0 {
		aV = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bi
	iT = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[58])))
	iU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if ef == 0 {
		goto cl
	}
	iV = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, p, ee)
	a = m.M
	o = iV
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	if o != 0 {
		goto cn
	}
	fO = 846
	goto aF
cl:
	iW = m.Env.PyObject_GetAttr(m, p, ee)
	a = m.M
	o = iW
	goto cm
cn:
	iX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iY = m.G29
	if iX != iY {
		goto co
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		eh = b5
		goto cp
	}
	eg = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eg
	eh = eg
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	aN = o
	b7 = eh
cq:
	if 1073741823 < b7 {
		goto aT
	}
	ei = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ei
	if ei != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ej
	ad = m.Env.PyNumber_Add(m, ac, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	if ad == ej {
		goto aG
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ek {
		goto aU
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = el
	if el != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	em = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < em {
		goto aV
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = en
	if en != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aV:
	i0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+64))
	if eo == 0 {
		goto cr
	}
	i1 = m.G1
	i2 = m.Env.Py_EnterRecursiveCall(m, i1+12537)
	a = m.M
	if i2 != 0 {
		goto W
	}
	ep = 0
	b8 = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, H, ad, ep)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b8 == ep {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	ap = b8
ct:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto aW
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < et {
		goto aX
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu
	if eu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ev
	if e == ev {
		goto X
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ca
	ey = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[45])))
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[59])))
	i8 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, i7, cb, i8)
	a = m.M
	if aO == ca {
		goto cu
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	ae = aO
cw:
	jc = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[60])))
	jd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eD == 0 {
		goto cx
	}
	je = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, ae, eC)
	a = m.M
	I = je
cy:
	if I == 0 {
		bp = g
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto aY
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aY:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eG
	jg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jh = m.G27
	if jg == jh {
		goto cz
	}
	af = I
	bj = eG
	bk = -2147483646
	bl = b + 116
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	ji = Fn4652(m, af, bl, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ji
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto Z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eN {
		goto aZ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eO
	if eO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ar != 0 {
		goto cA
	}
	bp = 0
	goto j
co:
	b6 = m.Env.PySequence_Tuple(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	if b6 == 0 {
		goto aG
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = b6
	b7 = iZ
	goto cq
cr:
	b9 = m.Env.PyObject_Call(m, H, ad, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if b9 != 0 {
		ap = b9
		goto ct
	}
	r = c
	s = e
	t = h
	u = 0
	v = 844
	goto a
W:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	aV = eq
	goto f
cs:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 != 0 {
		goto W
	}
	i4 = m.G1
	i5 = m.G16
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetString(m, i6, i4+50997)
	a = m.M
	goto W
cu:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto a0
	}
	i9 = m.G13
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, eA, ja)
	a = m.M
	if jb != 0 {
		goto cB
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	bp = eB
	goto j
a0:
	cc = Fn4658(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	if cc == 0 {
		bp = g
		goto j
	}
	ae = cc
	goto cw
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cx:
	jf = m.Env.PyObject_GetAttr(m, ae, eC)
	a = m.M
	I = jf
	goto cy
cz:
	aq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aq
	aP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eH + 1
cC:
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eI + 1
cD:
	cd = 3
	ce = b + 112
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eJ {
		af = aP
		bj = aq
		bk = cd
		bl = ce
		goto Y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eK
	if eK != 0 {
		af = aP
		bj = aq
		bk = cd
		bl = ce
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	af = aP
	bj = aq
	bk = cd
	bl = ce
	goto Y
cA:
	eP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eP {
		goto a1
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eQ
	if eQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
cE:
	jj = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[61])))
	jk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if eT == 0 {
		goto cF
	}
	jl = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, j, eS)
	a = m.M
	ag = jl
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	if ag != 0 {
		goto cH
	}
	cl = 851
	goto R
cF:
	jm = m.Env.PyObject_GetAttr(m, j, eS)
	a = m.M
	ag = jm
	goto cG
cH:
	eU = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[45])))
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[62])))
	jo = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cf, jo)
	a = m.M
	if aQ == 0 {
		goto cI
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eV {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	ah = aQ
cK:
	js = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[63])))
	jt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eY == 0 {
		goto cL
	}
	ju = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, ah, eX)
	a = m.M
	ai = ju
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	if ai == 0 {
		goto aH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eZ {
		goto a2
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e0
	if e0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	jw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	if K != 0 {
		goto cN
	}
	fb = d
cO:
	r = c
	s = ar
	t = h
	u = fb
	v = 849
	goto a
cI:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto a3
	}
	jp = m.G13
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, eW, jq)
	a = m.M
	if jr != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	cl = 852
	goto R
a3:
	cg = Fn4658(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	if cg == 0 {
		goto aH
	}
	ah = cg
	goto cK
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cL:
	jv = m.Env.PyObject_GetAttr(m, ah, eX)
	a = m.M
	ai = jv
	goto cM
cQ:
	if c == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	jz = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[53])))
	jA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if fg == fe {
		goto cR
	}
	jB = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, k, ff)
	a = m.M
	aj = jB
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	if aj == 0 {
		goto T
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fh {
		goto a4
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fi
	if fi != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	jD = m.G5
	if aj == jD {
		goto cT
	}
	jE = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[53])))
	jF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fk == 0 {
		goto cU
	}
	jG = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, k, fj)
	a = m.M
	aR = jG
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	if aR == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	as = aR
cW:
	jI = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[53])))
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jJ)+76))
	if fn == 0 {
		goto cX
	}
	jK = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, k, fm, as)
	a = m.M
	fo = jK
cY:
	if fo < 0 {
		goto T
	}
	fp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fp {
		goto a5
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fq
	if fq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	fr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[45])))
	ci = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[65])))
	jN = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jM, ci, jN)
	a = m.M
	if aS == ch {
		goto cZ
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fs {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fs + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	L = aS
c1:
	jR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jS = m.G27
	if jR == jS {
		goto c2
	}
	aT = L
	at = 0
	fz = -2147483645
	fA = b + 112 | 4
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	aU = Fn4652(m, aT, fA, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	if at == 0 {
		goto ab
	}
	fB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fB {
		goto ab
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fC
	if fC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fD {
		goto a6
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fE
	if fE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a6:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fF
	if aU == fF {
		goto aJ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fG {
		goto a7
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fH
	if fH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a7:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fI
	jT = m.Env.PyDict_SetItem(m, l, aL, k)
	a = m.M
	if jT < fI {
		goto b4
	}
	fJ = k
	fK = ar
	fL = h
	goto aK
cN:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = e1 + 1
c4:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[66])))
	k = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483645), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e2 {
		goto a8
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a8:
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		goto a9
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto ba
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto bb
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	if k != 0 {
		goto cQ
	}
	fb = fa
	goto cO
cR:
	jC = m.Env.PyObject_GetAttr(m, k, ff)
	a = m.M
	aj = jC
	goto cS
cT:
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fl + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	as = h
	goto cW
cU:
	jH = m.Env.PyObject_GetAttr(m, k, fj)
	a = m.M
	aR = jH
	goto cV
cX:
	jL = m.Env.PyObject_SetAttr(m, k, fm, as)
	a = m.M
	fo = jL
	goto cY
cZ:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bc
	}
	jO = m.G13
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ft, jP)
	a = m.M
	if jQ != 0 {
		goto c6
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fu
	fM = fu
	fN = 857
	goto aI
bc:
	cj = Fn4658(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cj
	if cj == 0 {
		goto aJ
	}
	L = cj
	goto c1
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c2:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fv {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fv + 1
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fw + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto bd
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	aT = bo
	at = bn
	fz = 4
	fA = b + 112
	goto c3
bL:
	jX = m.G1
	jY = m.Env.Py_EnterRecursiveCall(m, jX+12537)
	a = m.M
	if jY != 0 {
		goto be
	}
	f7 = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, f, ak, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f7 != 0 {
		w = f7
		goto au
	}
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ != 0 {
		goto be
	}
	j0 = m.G1
	j1 = m.G16
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	m.Env.PyErr_SetString(m, j2, j0+50997)
	a = m.M
be:
	w = 0
	goto au
bM:
	j7 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cn = j7
	goto bN
bO:
	if av == 0 {
		goto ac
	}
	gf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gf {
		goto ac
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gg
	if gg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	if aw == gh {
		goto ad
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gi {
		goto ad
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj
	if gj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ad:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gk
	if ax == gk {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	gn = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = be
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gp
	if bw == gp {
		goto af
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		goto af
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	if gr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
af:
	if y == 0 {
		goto ag
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto ag
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gt
	if gt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if x == 0 {
		ay = B
		az = C
		aA = D
		aB = E
		aC = F
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		ay = B
		az = C
		aA = D
		aB = E
		aC = F
		goto e
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		ay = B
		az = C
		aA = D
		aB = E
		aC = F
		goto e
	}
	gw = B
	gx = C
	gy = D
	gz = E
	gA = F
	gB = x
	goto az
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ha, b, aK, hb, cr, bo, bp, cs, bq, ct, br, cu, bs, cv, bt, cw int32
	var bu, cx, hc, hd, cy, aL, cz, L, he, bv, hf, bw, hg, bx, hh, by int32
	var hi, aM, cA, bz, bA, cB, bB, cC, bC, cD, bD, cE, bE, cF, aN, cG int32
	var ar, hj, cH, cI, hk, hl, hm, w, hn, cJ, cK, bF, j, bG, cL, ho int32
	var bH, hp, as, cM, cN, hq, hr, hs, aO, bI, bJ, A, ht, hu, aP, aQ int32
	var cO, cP, cQ, cR, cS, ad, at, cT, cU, d, cV, cW, bK, cX, cY, cZ int32
	var c0, hv, bL, hw, au, c1, c2, hx, hy, hz, c3, x, hA, c4, hB, c5 int32
	var hC, hD, N, bM, c6, c7, c8, c9, da, hE, B, db, hF, hG, bN, dc int32
	var dd, de, df, dg, dh, di, dj, hH, O, dk, hI, hJ, bO, dl, dm, dn int32
	var do, dp, c, dq, dr, hK, bP, hL, av, ds, dt, hM, hN, hO, du, bQ int32
	var C, hP, dv, hQ, dw, hR, hS, ae, hT, hU, aR, bR, dx, dy, dz, dA int32
	var aw, af, dB, dC, ax, dD, dE, dF, dG, dH, dI, dJ, bS, dK, dL, dM int32
	var hV, dN, hW, dO, hX, hY, o, n, dP, hZ, h0, ag, dQ, bT, dR, dS int32
	var dT, aS, h1, dU, dV, P, h2, dW, dX, h3, h4, dY, i, dZ, h5, d0 int32
	var d1, Q, bU, d2, d3, bV, h6, D, bW, h7, aT, bX, d4, d5, d6, d7 int32
	var d8, ay, d9, ea, eb, aU, aV, ec, ed, ee, ef, eg, eh, bY, ei, ej int32
	var ek, aW, h8, bZ, R, h9, el, b0, em, b1, en, ia, S, r, s, eo int32
	var ib, ep, ic, eq, id, ie, y, T, er, ig, ih, ii, E, es, ij, ik int32
	var ah, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, il, eJ, im, eK, in, aX, eL, eM, U, aY, eN, eO, F, az, aZ int32
	var eP, eQ, eR, eS, eT, b2, b3, b4, ai, io, eU, ip, iq, ir, eV, is int32
	var it, iu, iv, p, eW, eX, eY, eZ, iw, ix, iy, iz, iA, b5, e0, e1 int32
	var iB, b6, e2, a0, e3, e4, e5, e6, aA, e7, e8, iC, iD, e9, iE, iF int32
	var iG, iH, aj, fa, fb, fc, fd, iI, iJ, b7, fe, ff, fg, k, fh, b8 int32
	var iK, iL, t, fi, fj, fk, fl, iM, iN, iO, iP, fm, fn, fo, fp, fq int32
	var b9, fr, iQ, iR, z, ca, fs, iS, iT, iU, iV, iW, ak, aB, ft, fu int32
	var cb, cc, fv, fw, V, aC, a1, a2, cd, fx, fy, fz, fA, fB, q, fC int32
	var fD, iX, ce, iY, aD, fE, fF, iZ, i0, i1, fG, cf, W, i2, fH, i3 int32
	var fI, i4, i5, l, fJ, fK, fL, fM, i6, i7, i8, fN, i9, cg, ja, aE int32
	var fO, fP, jb, jc, jd, fQ, u, je, fR, jf, fS, jg, jh, al, fT, ji int32
	var jj, ch, ci, fU, fV, fW, fX, aF, am, fY, fZ, cj, f0, f1, f2, f3 int32
	var f4, f5, jk, jl, a3, ck, f6, f7, f8, f9, ga, an, gb, gc, jm, X int32
	var gd, jn, jo, cl, ge, gf, gg, gh, gi, gj, aG, gk, cm, cn, co, cp int32
	var gl, gm, G, H, I, J, K, gn, gp, a4, a5, a6, a7, e, f, g int32
	var h, Y, Z, aa, ab, ac, a8, gq, gr, gs, gt, gu, aH, gv, a9, gw int32
	var gx, ba, gy, gz, gA, gB, gC, ao, ap, aq, v, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, bb, gL, gM, bc, gN, gO, bd, gP, gQ, be, gR, gS, bf int32
	var gT, gU, bg, gV, gW, aI, bh, jp, jq, jr, bi, gX, gY, bj, gZ, g0 int32
	var bk, g1, g2, bl, g3, g4, bm, g5, g6, bn, g7, g8, g9, aJ int32
	var cq, js, jt, ju int64
	_, _, _, _, _ = hj, hm, iU, i8, jr
	ha = m.G0
	b = ha - 176
	m.G0 = b
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	aK = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hb
	js = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto j
	}
	if bo == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 84230
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 27185
	hj = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto a6
	}
	cH = ar + 6388
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 5 {
		goto a8
	}
	cI = 6
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	hk = m.G10
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, ar+122245, b)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bj == 0 {
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk == 0 {
		goto l
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g1 {
		goto l
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g2
	if g2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == 0 {
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g3 {
		goto m
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g4
	if g4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bm == 0 {
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g5 {
		goto n
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g6
	if g6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bn == 0 {
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto o
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
o:
	g9 = m.G1
	Fn4944(m, g9+84179, 1756, g9+3579)
	a = m.M
	aJ = 0
g:
	m.G0 = b + 176
	return aJ
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi == 0 {
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gX {
		goto f
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gY
	if gY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 84230
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 27185
	jp = m.G10
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, bh+122245, b+64)
	a = m.M
	goto j
b:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	cL = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[71])))
	bH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[72])))
	hp = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bH, hp)
	a = m.M
	if as == bG {
		goto ba
	}
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cM + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	A = as
bc:
	ht = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hu = m.G27
	if ht == hu {
		goto bd
	}
	cS = b + 100
	ad = 0
	at = A
	cT = -2147483648
be:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	d = Fn4931(m, at, cS, cT)
	a = m.M
	if ad == cU {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if d != 0 {
		goto bf
	}
	cZ = 0
	e = cZ
	f = bK
	g = cZ
	h = 1776
a:
	Y = e
	Z = f
	aa = 0
	ab = g
	ac = h
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a8 == 0 {
		goto q
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gq {
		goto q
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	gs = ab
	gt = Y
	gu = Z
	aH = aa
	gv = ac
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 == 0 {
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gw {
		goto r
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gx
	if gx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	if aH == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	gC = m.G1
	Fn4944(m, gC+84179, gv, gC+3579)
	a = m.M
	ao = gs
	ap = gt
	aq = gu
	v = 0
ad:
	if ap == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gD {
		goto u
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gE
	if gE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if aq == 0 {
		goto v
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto v
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gG
	if gG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if ao == 0 {
		goto w
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gH {
		goto w
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gI
	if gI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto x
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gL {
		goto y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gM
	if gM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gO
	if gO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd == 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gP {
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gQ
	if gQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if be == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gR {
		goto B
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gS
	if gS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto C
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gT {
		goto C
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gU
	if gU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		aJ = v
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gV {
		aJ = v
		goto g
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gW
	if gW != 0 {
		aJ = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aJ = v
	goto g
V:
	switch l2 + -5 {
	case 0:
		bz = 0
		goto ae
	case 1:
		goto bh
	default:
		goto a5
	}
W:
	hc = m.G1
	hd = Fn5146(m, l3, l1+l2<<2, b+96, b+128, l2, bo, hc+84230)
	a = m.M
	if hd < 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cy != 0 {
		L = cy
		goto bi
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	L = aL
bi:
	if 4 < uint32(l2) {
		w = L
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if he != 0 {
		goto bk
	}
	aI = l2
	goto d
X:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto W
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	goto X
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	goto Y
aa:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	goto Z
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	goto aa
a4:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cs {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cs + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	goto ab
bk:
	bv = l2 + 1
	if bv == 5 {
		w = L
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+128+bv<<2)))
	if hf == 0 {
		aI = bv
		goto d
	}
	bw = l2 + 2
	if bw == 5 {
		w = L
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b+128+bw<<2)))
	if hg == 0 {
		aI = bw
		goto d
	}
	bx = l2 + 3
	if bx == 5 {
		w = L
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b+128+bx<<2)))
	if hh == 0 {
		aI = bx
		goto d
	}
	by = l2 + 4
	if by == 5 {
		w = L
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b+128+by<<2)))
	if hi == 0 {
		aI = by
		goto d
	}
	w = L
	goto b
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cB + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cD + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cF + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if bz != 0 {
		w = bz
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	w = aN
	goto b
bh:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	bz = aM
	goto ae
a6:
	cH = ar + 6849
	goto a7
a8:
	cI = 5
	goto a9
ba:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto af
	}
	hq = m.G13
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, cN, hr)
	a = m.M
	if hs != 0 {
		goto by
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aO
	e = aO
	f = aO
	g = aO
	h = 1776
	goto a
af:
	bI = Fn4947(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	if bI != 0 {
		A = bI
		goto bc
	}
	bJ = 0
	e = bJ
	f = bJ
	g = bJ
	h = 1776
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cO {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cO + 1
bz:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cS = b + 96
	ad = aP
	at = aQ
	cT = 1
	goto be
bf:
	c0 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[71])))
	bL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[73])))
	hw = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bL, hw)
	a = m.M
	if au == 0 {
		goto bB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		x = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	x = au
ah:
	hA = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[74])))
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if c5 == 0 {
		goto bC
	}
	hC = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, x, c4)
	a = m.M
	N = hC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto bE
	}
	bM = 0
	G = bM
	H = bM
	I = bM
	J = x
	K = 1778
e:
	gn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gn {
		a4 = G
		a5 = H
		a6 = I
		a7 = K
		goto D
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gp
	if gp != 0 {
		a4 = G
		a5 = H
		a6 = I
		a7 = K
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	a4 = G
	a5 = H
	a6 = I
	a7 = K
D:
	Y = d
	Z = a5
	aa = a6
	ab = a4
	ac = a7
	goto c
ai:
	e = d
	f = bK
	g = 0
	h = 1778
	goto a
bB:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bF
	}
	hx = m.G13
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, c2, hy)
	a = m.M
	if hz == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c3 = Fn4947(m, bL)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	x = c3
	goto ah
bC:
	hD = m.Env.PyObject_GetAttr(m, x, c4)
	a = m.M
	N = hD
	goto bD
aj:
	Y = d
	Z = c
	aa = 0
	ab = q
	ac = 1797
	goto c
bE:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto al
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if w != N {
		goto bG
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hE = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B == 0 {
		dh = d
		goto bI
	}
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = db + 1
bJ:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[76])))
	bN = m.Env.PyObject_VectorcallMethod(m, hG, b+96, int32(-2147483646), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	if bN != 0 {
		c = bN
		goto ao
	}
	dh = dg
bI:
	di = 0
	cm = di
	cn = di
	co = dh
	cp = 1779
bK:
	gl = 0
	if co != 0 {
		G = cm
		H = cn
		I = gl
		J = co
		K = cp
		goto e
	}
	a4 = cm
	a5 = cn
	a6 = gl
	a7 = cp
	goto D
ap:
	G = q
	H = c
	I = 0
	J = l
	K = 1801
	goto e
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gm {
		ao = q
		ap = d
		aq = c
		v = aG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gm + 1
	ao = q
	ap = d
	aq = c
	v = aG
	goto ad
ao:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[71])))
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[77])))
	hL = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bP, hL)
	a = m.M
	if av == dq {
		goto bM
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	C = av
bO:
	hP = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[78])))
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dw == 0 {
		goto bP
	}
	hR = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, j, dv)
	a = m.M
	ae = hR
bQ:
	if ae != 0 {
		goto bR
	}
	e = d
	f = c
	g = 0
	h = 1782
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[75])))
	if O == 0 {
		goto bT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dk + 1
bU:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[79])))
	bO = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	if bO != 0 {
		c = bO
		goto ao
	}
bT:
	dp = 0
	e = d
	f = dp
	g = dp
	h = 1781
	goto a
bV:
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
as:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dM
	hV = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[80])))
	hW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dO == dM {
		goto bW
	}
	hX = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, dN)
	a = m.M
	o = hX
bX:
	n = 1784
	if o != 0 {
		goto bY
	}
	e = d
	f = c
	g = 0
	h = n
	goto a
E:
	gs = 0
	gt = d
	gu = c
	aH = bS
	gv = 1782
	goto bg
bM:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto at
	}
	hM = m.G13
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, dt, hN)
	a = m.M
	if hO != 0 {
		goto bZ
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	bS = du
	goto E
at:
	bQ = Fn4947(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	if bQ != 0 {
		C = bQ
		goto bO
	}
	bS = 0
	goto E
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bP:
	hS = m.Env.PyObject_GetAttr(m, j, dv)
	a = m.M
	ae = hS
	goto bQ
bR:
	hT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hU = m.G27
	if hT == hU {
		goto b0
	}
	aw = C
	af = 0
	dB = b + 96 | 4
	dC = -2147483645
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ax = Fn4931(m, aw, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	if af == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
au:
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dJ
	if ax != 0 {
		goto bV
	}
	bS = dJ
	goto E
b0:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dx {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dx + 1
b2:
	dy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dy {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dy + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto aw
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	aw = aR
	af = bR
	dB = b + 96
	dC = 4
	goto b1
bW:
	hY = m.Env.PyObject_GetAttr(m, j, dN)
	a = m.M
	o = hY
	goto bX
bY:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dP + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ag = m.Env.PyObject_VectorcallMethod(m, h0, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if dQ < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
G:
	aS = 0
	if ag == aS {
		e = d
		f = c
		g = aS
		h = n
		goto a
	}
	h1 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[82])))
	P = m.Env.X_PyType_Lookup(m, dU, dV)
	a = m.M
	if P == 0 {
		goto b6
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(h2)+136))
	if dW != 0 {
		goto b7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		i = P
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dX + 1
	i = P
ax:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dZ
	h5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[83])))
	Q = m.Env.X_PyType_Lookup(m, d0, d1)
	a = m.M
	if Q == dZ {
		goto b8
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)+136))
	if d2 != 0 {
		goto b9
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		D = Q
		bW = bU
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3 + 1
	D = Q
	bW = bU
ay:
	h7 = m.G27
	if bW == h7 {
		goto ca
	}
	d8 = 0
	ay = D
	d9 = b + 100
	ea = -2147483648
cb:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	aU = Fn4931(m, ay, d9, ea)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aV == eb {
		goto H
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ec {
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed
	if ed != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	if aU == 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ei = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aB:
	ek = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	bZ = h8
cc:
	R = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if R == 0 {
		goto cd
	}
	h9 = m.G5
	if R != h9 {
		goto ce
	}
cd:
	el = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if el != 0 {
		bZ = el
		goto cc
	}
	b0 = 0
	S = b0
	r = b0
	s = b0
cf:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
cg:
	ib = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[84])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if eq == 0 {
		goto ch
	}
	id = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	y = id
ci:
	if y != 0 {
		goto cj
	}
	U = 1786
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aY == 0 {
		F = j
		az = U
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		F = j
		az = U
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO
	if eO != 0 {
		F = j
		az = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	F = j
	az = U
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ == 0 {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	if F == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	eT = m.G1
	Fn4944(m, eT+84179, az, eT+3579)
	a = m.M
	Fn5254(m, aW, b+168, b+164, b+172)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ai = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ai == 0 {
		goto M
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(io)+64))
	if eU != 0 {
		goto ck
	}
	ip = m.Env.PyObject_Call(m, i, ai, int32(0))
	a = m.M
	p = ip
aC:
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		goto aD
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aE:
	if p == 0 {
		goto M
	}
	iw = m.G22
	if p == iw {
		goto aF
	}
	ix = m.G21
	if p == ix {
		goto aF
	}
	iy = m.G5
	if p != iy {
		goto cl
	}
aF:
	iz = m.G22
	b5 = base.B2i32(p == iz)
cm:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto aG
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	if b5 < 0 {
		goto M
	}
	if b5 != 0 {
		goto cn
	}
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, iB, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
M:
	e2 = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = S
	if a0 == 0 {
		goto N
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	if r == 0 {
		goto O
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		goto O
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	aA = 0
	if s == aA {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = d
	f = c
	g = aA
	h = n
	goto a
b5:
	bT = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dS = bT
cp:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto G
co:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR
	goto cp
b7:
	dY = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, P, ag, dU)
	a = m.M
	if dY == 0 {
		e = d
		f = c
		g = aS
		h = n
		goto a
	}
	i = dY
	goto ax
b6:
	h3 = m.G4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetObject(m, h4, dV)
	a = m.M
	e = d
	f = c
	g = aS
	h = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cq:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	t = m.Env.PyObject_VectorcallMethod(m, iL, b+96, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fk
	fl = 1794
	if t == fk {
		Y = d
		Z = c
		aa = b8
		ab = k
		ac = fl
		goto c
	}
	iM = m.G22
	if t == iM {
		goto aI
	}
	iN = m.G21
	if t == iN {
		goto aI
	}
	iO = m.G5
	if t != iO {
		goto cr
	}
aI:
	iP = m.G22
	fo = base.B2i32(t == iP)
cs:
	fp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if fo == b9 {
		goto ct
	}
	q = k
cu:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	fD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[71])))
	ce = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[86])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == fC {
		goto cv
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fE + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	W = aD
cx:
	i2 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[87])))
	i3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if fI == 0 {
		goto cy
	}
	i4 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, W, fH)
	a = m.M
	l = i4
cz:
	if l == 0 {
		goto aj
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fJ {
		goto aK
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fK
	if fK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	if q != 0 {
		goto cA
	}
	fM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM + 84287
	i6 = m.G41
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, fM+8717, b+48)
	a = m.M
	G = 0
	H = c
	I = fL
	J = l
	K = 1799
	goto e
cn:
	Fn4894(m, b2)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fg
	Fn4894(m, b3)
	a = m.M
	Fn4894(m, b4)
	a = m.M
	Fn5258(m, aW, r, S, s)
	a = m.M
	k = fg
	goto i
I:
	b7 = 0
	fe = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fe {
		e = d
		f = c
		g = b7
		h = n
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ff
	if ff != 0 {
		e = d
		f = c
		g = b7
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = d
	f = c
	g = b7
	h = n
	goto a
b8:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, d1)
	a = m.M
	goto I
b9:
	bV = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, Q, ag, d0)
	a = m.M
	if bV == 0 {
		goto I
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	D = bV
	bW = h6
	goto ay
ca:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d4 + 1
cB:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
cC:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto aL
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	d8 = aT
	ay = bX
	d9 = b + 96
	ea = 1
	goto cb
ce:
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < em {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = em + 1
cD:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = en + 1
cE:
	ia = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = R
	r = b1
	s = ia
	goto cf
ch:
	ie = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	y = ie
	goto ci
P:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	if aj == 0 {
		e = d
		f = c
		g = ah
		h = n
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fc {
		k = ah
		goto i
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fd
	if fd != 0 {
		k = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	k = ah
	goto i
cF:
	iC = m.G1
	iD = m.Env.Py_EnterRecursiveCall(m, iC+12537)
	a = m.M
	if iD != 0 {
		goto aN
	}
	e9 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, i, eJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e9 != 0 {
		aj = e9
		goto P
	}
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto aN
	}
	iF = m.G1
	iG = m.G16
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+50997)
	a = m.M
aN:
	aj = 0
	goto P
cj:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	if T != 0 {
		goto cG
	}
	aX = 1787
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		U = aX
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		U = aX
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	U = aX
	goto J
cG:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
cI:
	ig = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(ig))) = c
	ih = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	ii = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	if E == 0 {
		goto cJ
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = es + 1
cK:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[89])))
	ah = m.Env.PyObject_VectorcallMethod(m, ik, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto aO
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aP
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		goto aQ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ah != 0 {
		goto cL
	}
	F = ez
	az = 1785
	goto h
cJ:
	aX = 1785
	goto cH
cL:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eC
	if r == eC {
		goto Q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto Q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if S == 0 {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto R
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	il = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[90])))
	im = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(im)+64))
	if eK != 0 {
		goto cF
	}
	in = m.Env.PyObject_Call(m, i, eJ, int32(0))
	a = m.M
	aj = in
	goto P
ck:
	iq = m.G1
	ir = m.Env.Py_EnterRecursiveCall(m, iq+12537)
	a = m.M
	if ir != 0 {
		goto aS
	}
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, i, ai, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eV != 0 {
		p = eV
		goto aC
	}
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto aS
	}
	it = m.G1
	iu = m.G16
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.Env.PyErr_SetString(m, iv, it+50997)
	a = m.M
aS:
	p = 0
	goto aC
cl:
	iA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	b5 = iA
	goto cm
cr:
	fm = 0
	fn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fn < fm {
		Y = d
		Z = c
		aa = fm
		ab = k
		ac = fl
		goto c
	}
	fo = fn
	goto cs
ct:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[91])))
	z = Fn4925(m, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	ca = 1795
	if z == fr {
		Y = d
		Z = c
		aa = b9
		ab = k
		ac = ca
		goto c
	}
	if k == 0 {
		fs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs + 84287
		iS = m.G41
		iT = *(*int32)(unsafe.Add(a, uint32(iS)))
		iU = m.Env.PyErr_Format(m, iT, fs+8717, b+32)
		a = m.M
		e = d
		f = c
		g = 0
		h = ca
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iW = m.G27
	if iV == iW {
		goto cM
	}
	V = z
	aC = 0
	a1 = -2147483646
	a2 = ek
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	cd = Fn4931(m, V, a2, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	Fn4894(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto aT
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	if cd == fz {
		e = d
		f = c
		g = k
		h = ca
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fA {
		goto aU
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fB
	if fB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q = cd
	goto cu
cM:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ft + 1
cN:
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fu + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	cb = 3
	cc = b + 96
	fv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fv {
		V = ak
		aC = aB
		a1 = cb
		a2 = cc
		goto T
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	if fw != 0 {
		V = ak
		aC = aB
		a1 = cb
		a2 = cc
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	V = ak
	aC = aB
	a1 = cb
	a2 = cc
	goto T
cv:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aV
	}
	iZ = m.G13
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, fF, i0)
	a = m.M
	if i1 != 0 {
		goto cP
	}
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	Y = d
	Z = c
	aa = fG
	ab = q
	ac = 1797
	goto c
aV:
	cf = Fn4947(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	if cf == 0 {
		goto aj
	}
	W = cf
	goto cx
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cy:
	i5 = m.Env.PyObject_GetAttr(m, W, fH)
	a = m.M
	l = i5
	goto cz
cA:
	fN = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[71])))
	cg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[92])))
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cg, ja)
	a = m.M
	if aE == 0 {
		goto cQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fO {
		u = aE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fO + 1
	u = aE
aW:
	je = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[93])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fS == 0 {
		goto cR
	}
	jg = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	al = jg
cS:
	fT = 1801
	if al == 0 {
		G = q
		H = c
		I = u
		J = l
		K = fT
		goto e
	}
	ji = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jj = m.G27
	if ji == jj {
		goto cT
	}
	aF = u
	am = 0
	fY = -2147483647
	fZ = ek
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	cj = Fn4931(m, aF, fZ, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	if am == 0 {
		goto U
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f0 {
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f1
	if f1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	f2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f2 {
		goto aX
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	if f3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	f4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aY:
	if cj != 0 {
		goto cV
	}
	G = q
	H = c
	I = 0
	J = l
	K = fT
	goto e
cQ:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto cW
	}
	jb = m.G13
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fP, jc)
	a = m.M
	if jd == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fQ = Fn4947(m, cg)
	a = m.M
	if fQ == 0 {
		goto ap
	}
	u = fQ
	goto aW
cR:
	jh = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	al = jh
	goto cS
cT:
	ch = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fU {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fU + 1
cX:
	fV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fV + 1
cY:
	fW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	aF = ch
	am = ci
	fY = 2
	fZ = b + 96
	goto cU
cV:
	jk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jl = m.G27
	if jk == jl {
		goto cZ
	}
	ga = 0
	an = l
	gb = -2147483648
	gc = b + 96 | 4
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	jm = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[94])))
	if X == 0 {
		gk = an
		goto c1
	}
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gd + 1
c2:
	jn = m.Env.PyObject_Vectorcall(m, an, gc, gb, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4894(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ge = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ge {
		goto a0
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gf
	if gf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aG != 0 {
		goto bL
	}
	gk = 0
c1:
	cm = q
	cn = c
	co = gk
	cp = 1797
	goto bK
cZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f6 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f6 + 1
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f7 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f7 + 1
c4:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f8 {
		goto a3
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	if f9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ga = a3
	an = ck
	gb = 1
	gc = b + 96
	goto c0
}
func Fn9482(m *base.Module) int32 {
	a := m.M
	var e3, b, bF, e4, bG, aL, e5, e6, bH, bI, e7, bJ, bK, bL, e8, bM int32
	var bN, e9, bO, fa, fb, bP, bQ, fc, bR, bS, c, fd, fe, ff, fg, fh int32
	var bT, aM, fi, fj, bU, bV, fk, bW, d, fl, fm, fn, bX, e, fo, fp int32
	var fq, bY, aN, fr, bZ, b0, f, fs, ft, fu, b1, aO, fv, b2, b3, aP int32
	var b4, fw, b5, g, fx, fy, fz, b6, b7, aQ, b8, h, fA, fB, fC, b9 int32
	var aR, ca, fD, cb, i, fE, fF, fG, cc, aS, fH, cd, ce, j, fI, fJ int32
	var fK, cf, aT, fL, cg, k, fM, fN, fO, ch, l, fP, fQ, fR, ci, n int32
	var fS, fT, fU, cj, o, fV, fW, fX, ck, p, fY, fZ, f0, cl, q, f1 int32
	var f2, f3, cm, aU, cn, f4, co, aV, f5, cp, cq, r, f6, f7, f8, cr int32
	var cs, aW, ct, aX, cu, f9, cv, s, ga, gb, gc, cw, aY, cx, gd, cy int32
	var t, ge, gf, gg, cz, u, gh, gi, gj, cA, v, gk, gl, gm, cB, aZ int32
	var gn, cC, cD, w, gp, gq, gr, cE, a0, cF, gs, cG, x, gt, gu, gv int32
	var cH, a1, gw, cI, cJ, y, gx, gy, gz, cK, z, gA, gB, gC, cL, A int32
	var gD, gE, gF, cM, B, gG, gH, gI, cN, cO, a2, cP, C, gJ, gK, gL int32
	var cQ, a3, gM, cR, cS, D, gN, gO, gP, cT, a4, cU, gQ, cV, a5, cW int32
	var gR, cX, cY, a6, cZ, a7, c0, gS, c1, E, gT, gU, gV, c2, F, gW int32
	var gX, gY, c3, c4, a8, c5, a9, c6, gZ, c7, G, g0, g1, g2, c8, ba int32
	var c9, g3, da, H, g4, g5, g6, db, bb, g7, dc, dd, I, g8, g9, ha int32
	var de, bc, df, hb, dg, J, hc, hd, he, dh, bd, di, hf, dj, K, hg int32
	var hh, hi, dk, L, hj, hk, hl, dl, N, hm, hn, ho, dm, O, hp, hq int32
	var hr, dn, be, hs, do, dp, bf, ht, dq, dr, bg, ds, hu, dt, du, bh int32
	var dv, bi, dw, hv, dx, P, hw, hx, hy, dy, Q, hz, hA, hB, dz, R int32
	var hC, hD, hE, dA, S, hF, hG, hH, dB, T, hI, hJ, hK, dC, U, hL int32
	var hM, hN, dD, bj, dE, hO, dF, bk, dG, hP, dH, bl, dI, hQ, dJ, V int32
	var hR, hS, hT, dK, bm, hU, dL, dM, W, hV, hW, hX, dN, bn, dO, hY int32
	var dP, X, hZ, h0, h1, dQ, Y, h2, h3, h4, dR, Z, h5, h6, h7, dS int32
	var aa, h8, h9, ia, dT, ab, ib, ic, id, dU, ac, ie, ig, ih, dV, ad int32
	var ii, ij, ik, dW, bo, dX, il, dY, ae, im, in, io, dZ, af, ip, iq int32
	var ir, d0, ag, is, it, iu, d1, ah, iv, iw, ix, d2, bp, d3, iy, d4 int32
	var ai, iz, iA, iB, d5, bq, d6, iC, d7, aj, iD, iE, iF, d8, ak, iG int32
	var iH, iI, d9, al, iJ, iK, iL, ea, am, iM, iN, iO, eb, an, iP, iQ int32
	var iR, ec, br, ed, iS, ee, bs, iT, ef, eg, ao, iU, iV, iW, eh, ap int32
	var iX, iY, iZ, ei, aq, i0, i1, i2, ej, ar, i3, i4, i5, ek, as, i6 int32
	var i7, i8, el, bt, em, i9, en, at, ja, jb, jc, eo, bu, ep, jd, eq int32
	var bv, je, er, es, bw, jf, et, eu, au, jg, jh, ji, ev, av, jj, jk int32
	var jl, ew, aw, jm, jn, jo, ex, ax, jp, jq, jr, ey, ay, js, jt, ju int32
	var ez, az, jv, jw, jx, eA, aA, jy, jz, jA, eB, eC, bx, eD, aB, jB int32
	var jC, jD, eE, aC, jE, jF, jG, eF, aD, jH, jI, jJ, eG, by, jK, eH int32
	var eI, aE, jL, jM, jN, eJ, aF, jO, jP, jQ, eK, aG, jR, jS, jT, eL int32
	var bz, jU, eM, eN, bA, eO, jV, eP, aH, jW, jX, jY, eQ, aI, jZ, j0 int32
	var j1, eR, bB, eS, j2, eT, aJ, j3, j4, j5, eU, eV, bC, eW, eX, bD int32
	var eY, bE, eZ, j6, e0, aK, j7, j8, j9, e1, e2 int32
	var ka int64
	e3 = m.G0
	b = e3 - 32
	m.G0 = b
	bF = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[96]))) = bG
	if bG == 0 {
		goto a
	}
	aL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[99]))) = bH
	if bH == 0 {
		goto a
	}
	bI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[100])))
	bJ = m.G5
	bK = m.Env.PySlice_New(m, bJ, e7, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[103]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[105]))) = bO
	if bO == 0 {
		goto a
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	fb = m.G1
	bP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[106]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[107])))
	bR = m.G5
	bS = m.Env.PySlice_New(m, bR, fc, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[108]))) = bS
	if bS == 0 {
		goto a
	}
	c = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	bT = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = bT
	if bT == 0 {
		goto a
	}
	aM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[116]))) = bU
	if bU == 0 {
		goto a
	}
	bV = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	bW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[118]))) = bW
	if bW == 0 {
		goto a
	}
	d = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	bX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121]))) = bX
	if bX == 0 {
		goto a
	}
	e = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = bY
	if bY == 0 {
		goto a
	}
	aN = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[127]))) = b0
	if b0 == 0 {
		goto a
	}
	f = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = b1
	if b1 == 0 {
		goto a
	}
	aO = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	b3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[131]))) = b3
	if b3 == 0 {
		goto a
	}
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	fw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	b5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134]))) = b5
	if b5 == 0 {
		goto a
	}
	g = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	b6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))) = b6
	if b6 == 0 {
		goto a
	}
	b7 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[138]))) = b8
	if b8 == 0 {
		goto a
	}
	h = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	b9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140]))) = b9
	if b9 == 0 {
		goto a
	}
	aR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	fD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[141]))) = cb
	if cb == 0 {
		goto a
	}
	i = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fG
	cc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145]))) = cc
	if cc == 0 {
		goto a
	}
	aS = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[148]))) = ce
	if ce == 0 {
		goto a
	}
	j = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	cf = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))) = cf
	if cf == 0 {
		goto a
	}
	aT = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	ka = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ka
	cg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[155]))) = cg
	if cg == 0 {
		goto a
	}
	k = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	ch = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156]))) = ch
	if ch == 0 {
		goto a
	}
	l = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	ci = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160]))) = ci
	if ci == 0 {
		goto a
	}
	n = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fU
	cj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162]))) = cj
	if cj == 0 {
		goto a
	}
	o = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fX
	ck = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166]))) = ck
	if ck == 0 {
		goto a
	}
	p = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	cl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167]))) = cl
	if cl == 0 {
		goto a
	}
	q = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	cm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170]))) = cm
	if cm == 0 {
		goto a
	}
	aU = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	f4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f4
	co = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[172]))) = co
	if co == 0 {
		goto a
	}
	aV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[173]))) = cq
	if cq == 0 {
		goto a
	}
	r = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f8
	cr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176]))) = cr
	if cr == 0 {
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	ct = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[178]))) = ct
	if ct == 0 {
		goto a
	}
	aX = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f9
	cv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179]))) = cv
	if cv == 0 {
		goto a
	}
	s = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gc
	cw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183]))) = cw
	if cw == 0 {
		goto a
	}
	aY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	gd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[184]))) = cy
	if cy == 0 {
		goto a
	}
	t = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	cz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187]))) = cz
	if cz == 0 {
		goto a
	}
	u = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gj
	cA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189]))) = cA
	if cA == 0 {
		goto a
	}
	v = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gm
	cB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193]))) = cB
	if cB == 0 {
		goto a
	}
	aZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[194]))) = cD
	if cD == 0 {
		goto a
	}
	w = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gr
	cE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198]))) = cE
	if cE == 0 {
		goto a
	}
	a0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	gs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[201]))) = cG
	if cG == 0 {
		goto a
	}
	x = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gv
	cH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204]))) = cH
	if cH == 0 {
		goto a
	}
	a1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gw
	cI = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[206]))) = cJ
	if cJ == 0 {
		goto a
	}
	y = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gz
	cK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209]))) = cK
	if cK == 0 {
		goto a
	}
	z = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	cL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212]))) = cL
	if cL == 0 {
		goto a
	}
	A = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gF
	cM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214]))) = cM
	if cM == 0 {
		goto a
	}
	B = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	cN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[216]))) = cN
	if cN == 0 {
		goto a
	}
	cO = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	cP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[217]))) = cP
	if cP == 0 {
		goto a
	}
	C = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	cQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	cS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[222]))) = cS
	if cS == 0 {
		goto a
	}
	D = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	cT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223]))) = cT
	if cT == 0 {
		goto a
	}
	a4 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	gQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	cV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[224]))) = cV
	if cV == 0 {
		goto a
	}
	a5 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	gR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	cX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[225]))) = cX
	if cX == 0 {
		goto a
	}
	cY = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	cZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[226]))) = cZ
	if cZ == 0 {
		goto a
	}
	a7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	gS = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gS
	c1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[227]))) = c1
	if c1 == 0 {
		goto a
	}
	E = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gV
	c2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228]))) = c2
	if c2 == 0 {
		goto a
	}
	F = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	c3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231]))) = c3
	if c3 == 0 {
		goto a
	}
	c4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	c5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[233]))) = c5
	if c5 == 0 {
		goto a
	}
	a9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	gZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gZ
	c7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[234]))) = c7
	if c7 == 0 {
		goto a
	}
	G = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	c8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236]))) = c8
	if c8 == 0 {
		goto a
	}
	ba = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	g3 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g3
	da = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[237]))) = da
	if da == 0 {
		goto a
	}
	H = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g6
	db = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[239]))) = db
	if db == 0 {
		goto a
	}
	bb = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	dd = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[241]))) = dd
	if dd == 0 {
		goto a
	}
	I = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ha
	de = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[244]))) = de
	if de == 0 {
		goto a
	}
	bc = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	hb = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	dg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[245]))) = dg
	if dg == 0 {
		goto a
	}
	J = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = he
	dh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[247]))) = dh
	if dh == 0 {
		goto a
	}
	bd = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hf
	dj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[248]))) = dj
	if dj == 0 {
		goto a
	}
	K = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hi
	dk = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[249]))) = dk
	if dk == 0 {
		goto a
	}
	L = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hl
	dl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252]))) = dl
	if dl == 0 {
		goto a
	}
	N = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ho
	dm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253]))) = dm
	if dm == 0 {
		goto a
	}
	O = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hr
	dn = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[255]))) = dn
	if dn == 0 {
		goto a
	}
	be = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	do = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[256]))) = dp
	if dp == 0 {
		goto a
	}
	bf = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	dq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	dr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[258]))) = dr
	if dr == 0 {
		goto a
	}
	bg = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	hu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hu
	dt = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[259]))) = dt
	if dt == 0 {
		goto a
	}
	du = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	dv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[260]))) = dv
	if dv == 0 {
		goto a
	}
	bi = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	hv = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	dx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[262]))) = dx
	if dx == 0 {
		goto a
	}
	P = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	dy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[265]))) = dy
	if dy == 0 {
		goto a
	}
	Q = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	dz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[267]))) = dz
	if dz == 0 {
		goto a
	}
	R = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hE
	dA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[269]))) = dA
	if dA == 0 {
		goto a
	}
	S = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hH
	dB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[270]))) = dB
	if dB == 0 {
		goto a
	}
	T = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hK
	dC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[273]))) = dC
	if dC == 0 {
		goto a
	}
	U = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hN
	dD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[275]))) = dD
	if dD == 0 {
		goto a
	}
	bj = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = dE
	hO = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	dF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[276]))) = dF
	if dF == 0 {
		goto a
	}
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG
	hP = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hP
	dH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[277]))) = dH
	if dH == 0 {
		goto a
	}
	bl = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	hQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hQ
	dJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[278]))) = dJ
	if dJ == 0 {
		goto a
	}
	V = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hT
	dK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[279]))) = dK
	if dK == 0 {
		goto a
	}
	bm = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	dM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[280]))) = dM
	if dM == 0 {
		goto a
	}
	W = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX
	dN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[282]))) = dN
	if dN == 0 {
		goto a
	}
	bn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	hY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hY
	dP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[283]))) = dP
	if dP == 0 {
		goto a
	}
	X = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h1
	dQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[285]))) = dQ
	if dQ == 0 {
		goto a
	}
	Y = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h4
	dR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[288]))) = dR
	if dR == 0 {
		goto a
	}
	Z = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h7
	dS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[291]))) = dS
	if dS == 0 {
		goto a
	}
	aa = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ia
	dT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[294]))) = dT
	if dT == 0 {
		goto a
	}
	ab = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = id
	dU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296]))) = dU
	if dU == 0 {
		goto a
	}
	ac = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ih
	dV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[297]))) = dV
	if dV == 0 {
		goto a
	}
	ad = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ik
	dW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[301]))) = dW
	if dW == 0 {
		goto a
	}
	bo = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	il = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il
	dY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[303]))) = dY
	if dY == 0 {
		goto a
	}
	ae = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	in = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = io
	dZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[304]))) = dZ
	if dZ == 0 {
		goto a
	}
	af = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ir
	d0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[306]))) = d0
	if d0 == 0 {
		goto a
	}
	ag = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = is
	it = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	d1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[308]))) = d1
	if d1 == 0 {
		goto a
	}
	ah = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ix
	d2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[309]))) = d2
	if d2 == 0 {
		goto a
	}
	bp = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iy
	d4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[310]))) = d4
	if d4 == 0 {
		goto a
	}
	ai = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iB
	d5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[312]))) = d5
	if d5 == 0 {
		goto a
	}
	bq = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	iC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	d7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[313]))) = d7
	if d7 == 0 {
		goto a
	}
	aj = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iF
	d8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[316]))) = d8
	if d8 == 0 {
		goto a
	}
	ak = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iI
	d9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[317]))) = d9
	if d9 == 0 {
		goto a
	}
	al = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iL
	ea = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[319]))) = ea
	if ea == 0 {
		goto a
	}
	am = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iO
	eb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[321]))) = eb
	if eb == 0 {
		goto a
	}
	an = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iR
	ec = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[323]))) = ec
	if ec == 0 {
		goto a
	}
	br = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ed
	iS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iS
	ee = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[326]))) = ee
	if ee == 0 {
		goto a
	}
	bs = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	ef = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ef
	eg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[328]))) = eg
	if eg == 0 {
		goto a
	}
	ao = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iW
	eh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[329]))) = eh
	if eh == 0 {
		goto a
	}
	ap = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	ei = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[332]))) = ei
	if ei == 0 {
		goto a
	}
	aq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	ej = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[334]))) = ej
	if ej == 0 {
		goto a
	}
	ar = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i5
	ek = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[336]))) = ek
	if ek == 0 {
		goto a
	}
	as = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i8
	el = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[339]))) = el
	if el == 0 {
		goto a
	}
	bt = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	i9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	en = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[341]))) = en
	if en == 0 {
		goto a
	}
	at = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jc
	eo = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[342]))) = eo
	if eo == 0 {
		goto a
	}
	bu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ep
	jd = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jd
	eq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[343]))) = eq
	if eq == 0 {
		goto a
	}
	bv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = je
	er = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er
	es = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[344]))) = es
	if es == 0 {
		goto a
	}
	bw = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jf
	et = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[345]))) = eu
	if eu == 0 {
		goto a
	}
	au = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ji
	ev = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[347]))) = ev
	if ev == 0 {
		goto a
	}
	av = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jl
	ew = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[349]))) = ew
	if ew == 0 {
		goto a
	}
	aw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jo
	ex = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[351]))) = ex
	if ex == 0 {
		goto a
	}
	ax = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	ey = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[355]))) = ey
	if ey == 0 {
		goto a
	}
	ay = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ju
	ez = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[358]))) = ez
	if ez == 0 {
		goto a
	}
	az = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jx
	eA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[359]))) = eA
	if eA == 0 {
		goto a
	}
	aA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jA
	eB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[362]))) = eB
	if eB == 0 {
		goto a
	}
	eC = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	eD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[363]))) = eD
	if eD == 0 {
		goto a
	}
	aB = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	eE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[364]))) = eE
	if eE == 0 {
		goto a
	}
	aC = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jG
	eF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[367]))) = eF
	if eF == 0 {
		goto a
	}
	aD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jJ
	eG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[368]))) = eG
	if eG == 0 {
		goto a
	}
	by = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	eH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[369]))) = eI
	if eI == 0 {
		goto a
	}
	aE = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jN
	eJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[370]))) = eJ
	if eJ == 0 {
		goto a
	}
	aF = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jQ
	eK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[372]))) = eK
	if eK == 0 {
		goto a
	}
	aG = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jT
	eL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[373]))) = eL
	if eL == 0 {
		goto a
	}
	bz = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jU
	eM = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[374]))) = eN
	if eN == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	jV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jV
	eP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[375]))) = eP
	if eP == 0 {
		goto a
	}
	aH = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jY
	eQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[378]))) = eQ
	if eQ == 0 {
		goto a
	}
	aI = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j1
	eR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[381]))) = eR
	if eR == 0 {
		goto a
	}
	bB = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eS
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j2
	eT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[382]))) = eT
	if eT == 0 {
		goto a
	}
	aJ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j5
	eU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[383]))) = eU
	if eU == 0 {
		goto a
	}
	eV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	eW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[384]))) = eW
	if eW == 0 {
		goto a
	}
	eX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	eY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[385]))) = eY
	if eY == 0 {
		goto a
	}
	bE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	j6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j6
	e0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[386]))) = e0
	if e0 == 0 {
		goto a
	}
	aK = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j9
	e1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[387]))) = e1
	if e1 != 0 {
		e2 = 0
		goto b
	}
a:
	e2 = -1
b:
	m.G0 = b + 32
	return e2
}
func Fn10108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, hE, b, hF, b4, b5, c6, hG, hH, ad, bb, hI, hJ, hK, bc, c7 int32
	var c, ae, c8, c9, hL, b6, hM, aB, da, bd, hN, hO, hP, db, dc, dd int32
	var hQ, hR, hS, de, b7, df, aC, dg, dh, di, dj, dk, dl, dm, dn, hT int32
	var b8, hU, aD, do, dp, hV, hW, hX, dq, b9, G, hY, hZ, be, ca, dr int32
	var ds, dt, du, aE, dv, as, dw, h0, h1, d, dx, dy, dz, dA, dB, h2 int32
	var h3, x, h4, dC, h5, cb, h6, dD, y, cc, h7, h8, h9, ia, ib, bf int32
	var dE, dF, ic, aF, cd, dG, ce, dH, dI, dJ, dK, aG, dL, cf, cg, ch int32
	var id, ie, ci, dM, ig, ih, aH, dN, dO, ii, ij, dP, cj, ik, il, ck int32
	var dQ, dR, im, dS, dT, dU, g, dV, dW, in, cl, io, aI, dX, dY, ip int32
	var iq, ir, is, it, dZ, z, iu, d0, iv, d1, iw, ix, v, iy, d2, d3 int32
	var d4, d5, iz, iA, bg, bh, d6, d7, d8, d9, ea, at, eb, aJ, f, ec int32
	var ed, ee, ef, eg, eh, iB, cm, iC, ei, iD, iE, H, iF, iG, ej, iH int32
	var ek, iI, iJ, A, iK, el, em, iL, iM, bi, cn, en, eo, ep, eq, er int32
	var aK, es, et, eu, iN, iO, ev, ew, aL, iP, ex, ey, ez, iQ, eA, bj int32
	var iR, iS, e, eB, eC, iT, aM, eD, iU, iV, eE, iW, iX, iY, i, iZ int32
	var eF, i0, i1, i2, i3, eG, eH, i4, eI, eJ, eK, eL, eM, i5, i6, eN int32
	var i7, i8, i9, B, ja, co, bk, jb, eO, jc, eP, jd, je, af, jf, eQ int32
	var eR, cp, jg, jh, au, ji, eS, eT, eU, jj, jk, jl, jm, eV, eW, eX int32
	var jn, cq, jo, aN, eY, eZ, jp, jq, jr, e0, js, cr, jt, e1, e2, ju int32
	var jv, I, e3, e4, jw, jx, bl, av, e5, e6, jy, bm, jz, jA, jB, J int32
	var jC, e7, jD, e8, jE, jF, ag, jG, e9, fa, jH, jI, bn, cs, fb, fc int32
	var fd, fe, aO, ct, ff, fg, ah, fh, fi, fj, fk, fl, fm, cu, jJ, K int32
	var bo, cv, jK, fn, jL, jM, jN, jO, jP, ai, fo, cw, jQ, jR, L, N int32
	var jS, bp, fp, fq, fr, w, fs, ft, jT, jU, jV, fu, jW, O, jX, fv int32
	var fw, fx, fy, bq, jY, jZ, j0, j1, fz, aP, br, j2, j3, aw, fA, ax int32
	var j4, j5, cx, cy, bs, j6, j7, j8, j9, fB, fC, fD, fE, fF, fG, ka int32
	var kb, kc, kd, cz, bt, ke, P, kf, fH, kg, fI, kh, ki, C, fJ, fK int32
	var kj, kk, aQ, aR, fL, fM, cA, cB, fN, fO, bu, aj, aS, bv, fP, fQ int32
	var fR, kl, ay, fS, fT, fU, aT, aU, km, kn, ko, kp, fV, aV, aW, kq int32
	var cC, Q, R, S, cD, cE, cF, cG, fW, fX, fY, fZ, f0, f1, bw, aX int32
	var aY, f2, cH, aZ, f3, bx, f4, f5, kr, cI, ks, a0, f6, f7, kt, ku int32
	var kv, f8, cJ, f9, ga, ak, kw, gb, kx, gc, ky, kz, j, al, cK, gd int32
	var ge, gf, gg, kA, cL, kB, a1, gh, gi, kC, kD, kE, gj, cM, T, kF int32
	var kG, by, cN, gk, gl, gm, gn, a2, am, gp, gq, kH, U, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, bz, k, gB, gC, gD, gE, gF, gG, kI int32
	var kJ, cO, gH, cP, gI, gJ, gK, cQ, a3, gL, gM, kK, cR, kL, a4, gN int32
	var gO, kM, kN, kO, gP, D, kP, gQ, kQ, gR, kR, kS, E, cS, bA, bB int32
	var bC, bD, gS, gT, kT, kU, bE, cT, gU, gV, gW, gX, a5, gY, gZ, g0 int32
	var g1, kV, bF, g2, g3, g4, g5, g6, a6, g7, g8, g9, ha, hb, bG, bH int32
	var bI, bJ, bK, bL, cU, l, n, o, p, q, r, bM, bN, bO, an, s int32
	var V, W, h, t, u, X, Y, Z, aa, ab, bP, hc, hd, he, hf, bQ int32
	var hg, hh, hi, hj, hk, hl, bR, hm, hn, bS, ho, hp, hq, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, bT, bU, bV, bW, bX, bY, bZ, b0, hr, hs, a7 int32
	var az, a8, ao, ap, aq, ar, ht, hu, hv, hw, hx, hy, hz, hA, kW, b1 int32
	var c3, c4, b2, hB, ac, F, b3, hC, hD, a9, ba int32
	var kX int64
	var aA float64
	_, _, _ = hK, hP, jN
	c5 = 0
	hE = m.G0
	b = hE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	hF = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(hF)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kX
	if l3 == c5 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 < 0 {
		goto e
	}
	if b4 == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 62543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd + 122704
	hN = m.G10
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, bd+122245, b+16)
	a = m.M
e:
	df = m.G1
	Fn10019(m, df+62516, 137, df+3224)
	a = m.M
	a9 = 0
	ba = b
h:
	m.G0 = ba + 128
	return a9
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if b3 == 0 {
		a9 = ac
		ba = F
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hC {
		a9 = ac
		ba = F
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hD
	if hD != 0 {
		a9 = ac
		ba = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	a9 = ac
	ba = F
	goto h
P:
	if 1073741823 < c3 {
		ac = b1
		F = b2
		goto f
	}
	hB = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hB
	if hB != 0 {
		ac = b1
		F = b2
		goto f
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	ac = b1
	F = b2
	goto f
i:
	if ao == 0 {
		goto p
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ht {
		goto p
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hu
	if hu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	if ap == 0 {
		goto q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hv {
		goto q
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hw
	if hw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	if ar == 0 {
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hx {
		goto r
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hy
	if hy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	if aq == 0 {
		goto s
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hz {
		goto s
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hA
	if hA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if az == 0 {
		ac = a7
		F = a8
		goto f
	}
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	b1 = a7
	c3 = kW
	c4 = az
	b2 = a8
	goto P
Q:
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		a7 = bT
		az = bV
		a8 = bW
		ao = bX
		ap = bY
		aq = bZ
		ar = b0
		goto i
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs
	if hs != 0 {
		a7 = bT
		az = bV
		a8 = bW
		ao = bX
		ap = bY
		aq = bZ
		ar = b0
		goto i
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a7 = bT
	az = bV
	a8 = bW
	ao = bX
	ap = bY
	aq = bZ
	ar = b0
	goto i
R:
	if cW == 0 {
		a7 = cV
		az = cX
		a8 = cY
		ao = cZ
		ap = c0
		aq = c1
		ar = c2
		goto i
	}
	bT = cV
	bU = cW
	bV = cX
	bW = cY
	bX = cZ
	bY = c0
	bZ = c1
	b0 = c2
	goto Q
b:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+124))
	if bP == 0 {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if bQ == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hi {
		goto w
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hj
	if hj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hk {
		goto x
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hl
	if hl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if bR == 0 {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hm {
		goto y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hn
	if hn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if bS == 0 {
		goto z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ho {
		goto z
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hp
	if hp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
z:
	hq = m.G1
	Fn10019(m, hq+62516, Y, hq+3224)
	a = m.M
	cV = 0
	cW = V
	cX = W
	cY = h
	cZ = X
	c0 = Z
	c1 = aa
	c2 = ab
	goto R
j:
	an = 0
	s = an
	V = an
	W = c
	h = b
	t = an
	u = bN
	X = an
	Y = bO
	Z = an
	aa = an
	ab = an
	goto b
a5:
	dn = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[389])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[390])))
	hU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hT, b8, hU)
	a = m.M
	if aD == 0 {
		goto a6
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = do + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	G = aD
a8:
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hZ = m.G27
	if hY == hZ {
		goto a9
	}
	aE = G
	dv = b + 76
	as = 0
	dw = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	d = Fn10014(m, aE, dv, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if as == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	dz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
S:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	if d != 0 {
		goto bb
	}
	bN = dB
	bO = 147
	goto j
bc:
	dm = dk + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	b1 = c
	c3 = dm
	c4 = c
	b2 = b
	goto P
T:
	bN = dl
	bO = 144
	goto j
U:
	dl = 0
	goto T
V:
	dg = m.Env.PyObject_IsInstance(m, c, aC)
	a = m.M
	if dg == -1 {
		goto U
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dh {
		goto W
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if di != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dj
	if dg == dj {
		goto a5
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bc
	}
	ac = c
	F = b
	goto f
bd:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto X
	}
	hQ = m.G13
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, dd, hR)
	a = m.M
	if hS != 0 {
		goto be
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	dl = de
	goto T
bf:
	if ad == 0 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
B:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bg:
	c9 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[389])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[391])))
	hM = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hL, b6, hM)
	a = m.M
	if aB == 0 {
		goto bd
	}
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = da + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	aC = aB
	goto V
N:
	if l2 != 1 {
		goto a4
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c7 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c7 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	c = bc
	goto B
O:
	hG = m.G1
	hH = Fn10066(m, l3, l1+l2<<2, b+72, b+68, l2, b4, hG+62543)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if hH < 0 {
		goto bf
	}
	if l2 != 0 {
		c = ad
		goto B
	}
	if ad != 0 {
		c = ad
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 62543
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 122704
	hI = m.G10
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, bb+122245, b+48)
	a = m.M
	goto e
a3:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c6 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c6 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	goto O
X:
	b7 = Fn10021(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	if b7 != 0 {
		aC = b7
		goto V
	}
	goto U
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a6:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto Y
	}
	hV = m.G13
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dp, hW)
	a = m.M
	if hX != 0 {
		goto bk
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	bN = dq
	bO = 147
	goto j
Y:
	b9 = Fn10021(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	if b9 != 0 {
		G = b9
		goto a8
	}
	bN = 0
	bO = 147
	goto j
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a9:
	be = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dr {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dr + 1
bl:
	ds = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ds {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ds + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto Z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	aE = be
	dv = b + 72
	as = ca
	dw = 3
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h2 = m.G5
	if d == h2 {
		goto bn
	}
	h3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[392])))
	h4 = m.G5
	if x == h4 {
		goto aa
	}
	if d == x {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h5 = m.G25
	if dC != h5 {
		goto bo
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 15 < uint32(cb) {
		goto bp
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if base.F64_ge(aA, base.F64_convert_i32_s(h6*(1-cb&3))) == 0 {
		goto g
	}
d:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	gM = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[389])))
	cR = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[393])))
	kL = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cR, kL)
	a = m.M
	if a4 == gL {
		goto bq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gN {
		D = a4
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN + 1
	D = a4
ab:
	kP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[394])))
	kQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gR == 0 {
		goto br
	}
	kR = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, D, gQ)
	a = m.M
	E = kR
bs:
	cS = 151
	if E != 0 {
		goto bt
	}
	bA = d
	bB = c
	bC = D
	bD = cS
C:
	bH = bA
	bI = bB
	bJ = bC
	bK = 0
	bL = bD
D:
	l = 0
	n = bH
	o = bI
	p = bJ
	q = bK
	r = bL
a:
	bM = 0
	s = l
	V = n
	W = o
	h = b
	t = p
	u = q
	X = bM
	Y = r
	Z = bM
	aa = bM
	ab = bM
	goto b
ac:
	cU = 0
	l = cU
	n = d
	o = c
	p = cU
	q = cU
	r = 151
	goto a
bu:
	Fn10072(m, a6)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ad:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	l = bG
	n = d
	o = c
	p = bG
	q = bG
	r = cS
	goto a
ae:
	g9 = 0
	l = g9
	n = d
	o = c
	p = g9
	q = g7
	r = g8
	goto a
bt:
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto af
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gT
	if gT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	kT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kU = m.G27
	if kT == kU {
		goto bv
	}
	a5 = E
	gY = 0
	gZ = b + 76
	g0 = -2147483648
bw:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gY
	kV = Fn10014(m, a5, gZ, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == g1 {
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g2 {
		goto E
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g3
	if g3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g5 {
		goto ag
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g6
	if g6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 != 0 {
		goto bu
	}
	g7 = g4
	g8 = cS
	goto ae
g:
	f5 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[389])))
	cI = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[395])))
	ks = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cI, ks)
	a = m.M
	if a0 == 0 {
		goto bx
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = f6 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	ak = a0
bz:
	kw = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[396])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if gc == 0 {
		goto bA
	}
	ky = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, ak, gb)
	a = m.M
	j = ky
bB:
	al = 152
	if j != 0 {
		goto bC
	}
	cK = 0
	l = cK
	n = d
	o = c
	p = cK
	q = cK
	r = al
	goto a
ah:
	if f4 != 0 {
		goto d
	}
	goto g
k:
	f4 = int32(uint32(bx^-1) >> 31)
	goto ah
F:
	if aZ == 0 {
		goto d
	}
	if aF&2 != 0 {
		goto bD
	}
	f3 = aZ
bE:
	bx = f3
	goto k
ai:
	cH = 0
	l = cH
	n = f2
	o = g
	p = cH
	q = cH
	r = 157
	goto a
l:
	aY = 0
	s = aY
	V = aX
	W = g
	h = b
	t = aY
	u = bw
	X = aX
	Y = 159
	Z = aY
	aa = aY
	ab = aY
	goto b
aj:
	f1 = 0
	s = fW
	V = fX
	W = g
	h = b
	t = fY
	u = fZ
	X = f
	Y = f0
	Z = e
	aa = f1
	ab = f1
	goto b
G:
	fW = cD
	fX = cE
	fY = 0
	fZ = cF
	f0 = cG
	goto aj
c:
	cD = 0
	cE = Q
	cF = R
	cG = S
	goto G
ak:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + 1
bF:
	e4 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bl = 0
	av = m.Env.PyObject_VectorcallMethod(m, jx, b+72, int32(-2147483646), bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto al
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e6
	if e6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	jy = m.G5
	bm = 165
	if av == 0 {
		Q = jy
		R = bl
		S = bm
		goto c
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[393])))
	jB = m.G5
	J = Fn10012(m, jA)
	a = m.M
	if J == 0 {
		Q = jB
		R = bl
		S = bm
		goto c
	}
	jC = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[394])))
	jD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if e8 == 0 {
		goto bG
	}
	jE = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	ag = jE
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	jG = m.G5
	if ag != 0 {
		goto bI
	}
	fW = 0
	fX = jG
	fY = J
	fZ = bl
	f0 = bm
	goto aj
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aZ = ju - jv
	goto F
bn:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+87)))
	if ij&8 == 0 {
		g = c
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bK:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ck = m.Env.PyObject_VectorcallMethod(m, il, b+72, int32(-2147483647), cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	im = m.G5
	if ck != 0 {
		goto bL
	}
	dS = 0
	l = dS
	n = im
	o = c
	p = dS
	q = cj
	r = 155
	goto a
m:
	dN = 0
	if dN <= aH {
		f4 = aH
		goto ah
	}
	dO = 0
	l = dO
	n = d
	o = c
	p = dO
	q = dN
	r = 149
	goto a
aa:
	ig = m.Env.PyObject_RichCompare(m, d, x, int32(5))
	a = m.M
	ih = Fn10098(m, ig)
	a = m.M
	aH = ih
	goto m
bo:
	ic = m.G24
	if dC != ic {
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aF != cd {
		goto bM
	}
	aG = int32(uint32(aF) >> 3)
bN:
	if aG == 0 {
		goto d
	}
	if aG == 1 {
		goto bJ
	}
	dL = aG<<2 + 8
	cf = aG
	cg = d + dL
	ch = x + dL
bO:
	id = *(*int32)(unsafe.Add(a, uint32(cg)))
	ie = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = id - ie
	if uint32(cf) < 2 {
		aZ = ci
		goto F
	}
	dM = -4
	if ci == 0 {
		cf = cf + -1
		cg = cg + dM
		ch = ch + dM
		goto bO
	}
	aZ = ci
	goto F
bp:
	if uint64(base.I64_reinterpret_f64(aA)<<1) < 18437736874454810624 {
		goto bP
	}
	if base.F64_ge(aA, float64(0)) != 0 {
		goto d
	}
	goto g
bP:
	dD = cb & 3
	if base.F64_ge(aA, float64(0)) == 0 {
		goto bQ
	}
	if 1 < uint32(dD) {
		goto d
	}
	if base.F64_lt(aA, float64(1.073741824e+09)) != 0 {
		goto g
	}
bR:
	y = m.Env.PyObject_RichCompare(m, d, x, int32(5))
	a = m.M
	if y != 0 {
		goto bS
	}
	cc = 0
	l = cc
	n = d
	o = c
	p = cc
	q = cc
	r = 149
	goto a
bQ:
	if dD == 0 {
		goto g
	}
	if base.F64_gt(aA, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bR
bS:
	h7 = m.G22
	if y == h7 {
		goto ao
	}
	h8 = m.G21
	if y == h8 {
		goto ao
	}
	h9 = m.G5
	if y != h9 {
		goto bT
	}
ao:
	ia = m.G22
	bf = base.B2i32(y == ia)
bU:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		aH = bf
		goto m
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		aH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aH = bf
	goto m
bT:
	ib = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bf = ib
	goto bU
bM:
	dG = 3
	ce = aF & dG
	dH = cd & dG
	if !(uint32(ce) <= uint32(dH)) {
		bx = -1
		goto k
	}
	if !(uint32(dH) <= uint32(ce)) {
		bx = 1
		goto k
	}
	dI = 3
	dJ = int32(uint32(aF) >> (uint(dI) % 32))
	dK = (dJ - int32(uint32(cd)>>(uint(dI)%32))) * (1 - ce)
	if dK != 0 {
		bx = dK
		goto k
	}
	aG = dJ
	goto bN
am:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dV
	dW = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[389])))
	cl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[400])))
	io = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, in, cl, io)
	a = m.M
	if aI == dV {
		goto bV
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		z = aI
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX + 1
	z = aI
ap:
	iu = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[401])))
	iv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if d1 == 0 {
		goto bW
	}
	iw = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, z, d0)
	a = m.M
	v = iw
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	iy = m.G5
	d2 = 157
	if v != 0 {
		goto bY
	}
	d3 = 0
	l = z
	n = iy
	o = g
	p = d3
	q = d3
	r = d2
	goto a
bL:
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = ck
	goto am
bV:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bZ
	}
	ip = m.G13
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.G5
	is = m.Env.PyErr_GivenExceptionMatches(m, dY, iq)
	a = m.M
	if is == 0 {
		f2 = ir
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	it = m.G5
	dZ = Fn10021(m, cl)
	a = m.M
	if dZ == 0 {
		f2 = it
		goto ai
	}
	z = dZ
	goto ap
bW:
	ix = m.Env.PyObject_GetAttr(m, z, d0)
	a = m.M
	v = ix
	goto bX
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto ar
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	iz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iA = m.G27
	if iz == iA {
		goto b0
	}
	ea = b + 76
	at = 0
	eb = -2147483647
	aJ = v
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	f = Fn10014(m, aJ, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if at == 0 {
		goto H
	}
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ec {
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ed
	if ed != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto as
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg
	if eg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eh
	iB = m.G5
	if f == eh {
		bA = iB
		bB = g
		bC = ee
		bD = d2
		goto C
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	iC = m.G5
	if f != iC {
		goto b2
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[393])))
	H = Fn10012(m, iE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	iF = m.G5
	if H == ei {
		bw = cm
		aX = iF
		goto l
	}
	iG = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[394])))
	iH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if ek == 0 {
		goto b3
	}
	iI = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, H, ej)
	a = m.M
	A = iI
b4:
	iK = m.G5
	if A == 0 {
		bw = cm
		aX = iK
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < el {
		goto at
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	if em != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iM = m.G27
	if iL == iM {
		goto b5
	}
	er = 0
	aK = A
	es = b + 76
	et = -2147483648
b6:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	iN = Fn10014(m, aK, es, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10004(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iP = m.G5
	if aL != 0 {
		goto b7
	}
	bw = 0
	aX = iP
	goto l
b0:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d6 + 1
b8:
	d7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = d7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	ea = b + 72
	at = bg
	eb = 2
	aJ = bh
	goto b1
b2:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eA + 1
ca:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	e = m.Env.PyObject_VectorcallMethod(m, iS, b+72, int32(-2147483647), bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	iT = m.G5
	if e != 0 {
		goto cb
	}
	aM = 0
	s = aM
	V = iT
	W = g
	h = b
	t = aM
	u = bj
	X = f
	Y = 161
	Z = aM
	aa = aM
	ab = aM
	goto b
b3:
	iJ = m.Env.PyObject_GetAttr(m, H, ej)
	a = m.M
	A = iJ
	goto b4
b5:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < en {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = en + 1
cc:
	eo = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eo + 1
cd:
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto ax
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	er = bi
	aK = cn
	es = b + 72
	et = 1
	goto b6
b7:
	Fn10072(m, aL)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto ay
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ez
	iQ = m.G5
	bw = ez
	aX = iQ
	goto l
cb:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iU = m.G9
	iV = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[403])))
	if eD == iU {
		goto ce
	}
	iW = m.G33
	if eD != iW {
		goto cf
	}
ce:
	iX = Fn10109(m, e, eE)
	a = m.M
	i = iX
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	iZ = m.G5
	eF = 162
	if i == 0 {
		Q = iZ
		R = bj
		S = eF
		goto c
	}
	i0 = m.G22
	if i == i0 {
		goto az
	}
	i1 = m.G21
	if i == i1 {
		goto az
	}
	i2 = m.G5
	if i != i2 {
		goto ch
	}
az:
	i3 = m.G22
	eI = base.B2i32(i == i3)
ci:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	if eI == eL {
		goto cj
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i5 = m.G9
	i6 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[403])))
	if eM == i5 {
		goto ck
	}
	i7 = m.G33
	if eM != i7 {
		goto cl
	}
ck:
	i8 = Fn10109(m, e, eN)
	a = m.M
	B = i8
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	ja = m.G5
	co = 0
	bk = 163
	if B == co {
		Q = ja
		R = co
		S = bk
		goto c
	}
	jb = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[404])))
	jc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eP == 0 {
		goto cn
	}
	jd = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, B, eO)
	a = m.M
	af = jd
co:
	jf = m.G5
	if af == 0 {
		Q = jf
		R = co
		S = bk
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	cp = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[405])))
	au = Fn10016(m, af, jh, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	ji = m.G5
	if au == cp {
		cD = af
		cE = ji
		cF = cp
		cG = bk
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	eU = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[403])))
	jl = m.Env.PyObject_SetItem(m, e, jk, au)
	a = m.M
	jm = m.G5
	if jl < eU {
		Q = jm
		R = eU
		S = bk
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
cj:
	eX = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[389])))
	cq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[406])))
	jo = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cq, jo)
	a = m.M
	if aN == 0 {
		goto cp
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	I = aN
	goto ak
cf:
	iY = m.Env.PyObject_GetItem(m, e, eE)
	a = m.M
	i = iY
	goto cg
ch:
	eG = 0
	eH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	i4 = m.G5
	if eH < eG {
		Q = i4
		R = eG
		S = eF
		goto c
	}
	eI = eH
	goto ci
cl:
	i9 = m.Env.PyObject_GetItem(m, e, eN)
	a = m.M
	B = i9
	goto cm
cn:
	je = m.Env.PyObject_GetAttr(m, B, eO)
	a = m.M
	af = je
	goto co
cp:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aE
	}
	jp = m.G13
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, eZ, jq)
	a = m.M
	if jr != 0 {
		goto cr
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e0
	js = m.G5
	e1 = js
	e2 = e0
cs:
	cD = 0
	cE = e1
	cF = e2
	cG = 165
	goto G
aE:
	cr = Fn10021(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	jt = m.G5
	if cr != 0 {
		I = cr
		goto ak
	}
	e1 = jt
	e2 = 0
	goto cs
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bG:
	jF = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	ag = jF
	goto bH
bI:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	jH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jI = m.G27
	if jH == jI {
		goto ct
	}
	aO = I
	ct = 0
	ff = b + 76
	fg = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	ah = Fn10014(m, aO, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	Fn10004(m, ct)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fh {
		goto aG
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fi
	if fi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fj {
		goto aH
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fk
	if fk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fl {
		goto aI
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fm
	if fm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aI:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	jJ = m.G5
	if ah == cu {
		Q = jJ
		R = cu
		S = bm
		goto c
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bo = 0
	if K == bo {
		aV = bo
		aW = bo
		goto n
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	jK = m.G5
	if e != jK {
		goto cv
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 19817
	jL = m.G4
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, fn+122409, b)
	a = m.M
	aV = 0
	aW = cv
n:
	Fn10004(m, aV)
	a = m.M
	Fn10004(m, aW)
	a = m.M
	kq = m.G5
	cC = 0
	s = cC
	V = kq
	W = g
	h = b
	t = cC
	u = bo
	X = f
	Y = 166
	Z = e
	aa = cC
	ab = ah
	goto b
ct:
	bn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fb + 1
cw:
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fc + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	aO = bn
	ct = cs
	ff = b + 72
	fg = 3
	goto cu
cv:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[407])))
	ai = Fn10104(m, e, jP, b+104, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	fo = 0
	if ai == fo {
		aV = fo
		aW = cv
		goto n
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cw
	N = cw
aK:
	jS = Fn10103(m, ai, jR, b+108, b+112, b+116, jQ)
	a = m.M
	switch jS + 1 {
	case 0:
		aV = L
		aW = N
		goto n
	case 1:
		goto cy
	default:
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto I
	}
	fp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fp {
		goto I
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fq
	if fq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fr
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == fr {
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fs {
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jT = m.G5
	if w == jT {
		L = bp
		N = w
		goto aK
	}
	jU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jV = m.G24
	if jU != jV {
		goto cz
	}
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		O = w
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fu + 1
	O = w
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	if O == 0 {
		goto aM
	}
	jX = m.Env.PyDict_SetItem(m, K, bp, O)
	a = m.M
	if jX != 0 {
		goto aM
	}
	fv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	L = bp
	N = w
	goto aK
aM:
	aV = bp
	aW = w
	goto n
cy:
	fx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn10004(m, L)
	a = m.M
	Fn10004(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[397])))
	j0 = m.Env.PyDict_SetItem(m, K, jZ, ah)
	a = m.M
	j1 = m.G5
	if bq <= j0 {
		goto cA
	}
	fz = 0
	s = fz
	V = j1
	W = g
	h = b
	t = fz
	u = bq
	X = f
	Y = 167
	Z = e
	aa = K
	ab = ah
	goto b
cz:
	jW = m.Env.PyNumber_Long(m, w)
	a = m.M
	O = jW
	goto aL
cA:
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10078(m, aP, b+96, b+92, b+88)
	a = m.M
	br = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[391])))
	aw = Fn10012(m, j3)
	a = m.M
	if aw == br {
		cy = br
		goto aP
	}
	fA = 0
	ax = m.Env.PyDict_Copy(m, K)
	a = m.M
	if ax == fA {
		cy = fA
		goto aP
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[408])))
	cx = Fn10016(m, aw, j5, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if cx != 0 {
		goto cB
	}
	cy = ax
aP:
	Fn10004(m, aw)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	Fn10004(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10004(m, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10004(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	j8 = m.G17
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	fB = Fn10070(m, aP, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fB
	if fB != 0 {
		goto cC
	}
	aT = br
	aU = 170
o:
	km = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10073(m, aP, km, kn, ko)
	a = m.M
	kp = m.G5
	fV = 0
	s = fV
	V = kp
	W = g
	h = b
	t = aT
	u = fV
	X = f
	Y = aU
	Z = e
	aa = K
	ab = ah
	goto b
cC:
	cz = m.G1
	Fn10019(m, cz+62516, 170, cz+3224)
	a = m.M
	Fn10071(m, aP, b+116, b+120, b+124)
	a = m.M
	bt = 172
	ke = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[393])))
	P = Fn10012(m, ke)
	a = m.M
	if P == 0 {
		aT = br
		aU = bt
		goto o
	}
	kf = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[394])))
	kg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fI == 0 {
		goto cD
	}
	kh = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, P, fH)
	a = m.M
	C = kh
cE:
	if C != 0 {
		goto cF
	}
	aT = P
	aU = bt
	goto o
cB:
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		goto aR
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aR:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fG
	ka = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10073(m, aP, ka, kb, kc)
	a = m.M
	kd = m.G5
	bT = cx
	bU = kd
	bV = g
	bW = b
	bX = f
	bY = e
	bZ = K
	b0 = ah
	goto Q
cD:
	ki = m.Env.PyObject_GetAttr(m, P, fH)
	a = m.M
	C = ki
	goto cE
cF:
	fJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aS:
	kj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kk = m.G27
	if kj == kk {
		goto cG
	}
	bu = -2147483648
	aj = C
	aS = 0
	bv = b + 76
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	fP = Fn10014(m, aj, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fP
	Fn10004(m, aS)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		ay = fP
		goto cH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cI:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ay = kl
cH:
	if ay != 0 {
		goto cJ
	}
	aT = 0
	aU = bt
	goto o
cG:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL + 1
cK:
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fM {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fM + 1
cL:
	cA = 1
	cB = b + 72
	fN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fN {
		bu = cA
		aj = aQ
		aS = aR
		bv = cB
		goto K
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fO
	if fO != 0 {
		bu = cA
		aj = aQ
		aS = aR
		bv = cB
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bu = cA
	aj = aQ
	aS = aR
	bv = cB
	goto K
cJ:
	Fn10072(m, ay)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fU
	aT = fU
	aU = bt
	goto o
bD:
	f3 = 0 - aZ
	goto bE
bx:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto aU
	}
	kt = m.G13
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, f7, ku)
	a = m.M
	if kv != 0 {
		goto cM
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f8
	f9 = f8
cN:
	ga = 0
	l = ga
	n = d
	o = c
	p = ga
	q = f9
	r = 152
	goto a
aU:
	cJ = Fn10021(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	if cJ != 0 {
		ak = cJ
		goto bz
	}
	f9 = 0
	goto cN
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
bA:
	kz = m.Env.PyObject_GetAttr(m, ak, gb)
	a = m.M
	j = kz
	goto bB
bC:
	gd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gd {
		goto aV
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ge
	if ge != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	gg = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[389])))
	cL = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[409])))
	kB = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kA, cL, kB)
	a = m.M
	if a1 == gf {
		goto cO
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gh + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	T = a1
cQ:
	kF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kG = m.G27
	if kF == kG {
		goto cR
	}
	a2 = T
	am = 0
	gp = b + 76
	gq = -2147483648
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	kH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	if U == 0 {
		bH = d
		bI = c
		bJ = j
		bK = am
		bL = al
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gr {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gr + 1
cT:
	gs = m.Env.PyObject_Vectorcall(m, a2, gp, gq, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gs
	if am == 0 {
		goto L
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto L
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	gv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gy {
		goto aX
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gz
	if gz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aX:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gA
	if gs == gA {
		bH = d
		bI = c
		bJ = j
		bK = gx
		bL = al
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = Fn10093(m, j, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	if k == 0 {
		bA = d
		bB = c
		bC = j
		bD = al
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto aY
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	gD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gD {
		goto aZ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gE
	if gE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gF + 1
cU:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gG
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	cO = m.Env.PyObject_VectorcallMethod(m, kJ, b+72, int32(-2147483647), gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	gH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gH {
		goto M
	}
	cP = gH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		gJ = cP
		goto cV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto M
	}
	gJ = gI
cV:
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gK
	if gK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	if cO == cQ {
		g7 = cQ
		g8 = al
		goto ae
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	cV = cO
	cW = d
	cX = c
	cY = b
	cZ = a3
	c0 = a3
	c1 = a3
	c2 = a3
	goto R
cO:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto a0
	}
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, gi, kD)
	a = m.M
	if kE != 0 {
		goto cW
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gj
	bH = d
	bI = c
	bJ = j
	bK = gj
	bL = al
	goto D
a0:
	cM = Fn10021(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if cM == 0 {
		bA = d
		bB = c
		bC = j
		bD = al
		goto C
	}
	T = cM
	goto cQ
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cR:
	by = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gk {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gk + 1
cX:
	gl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gl {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gl + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	gm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a1:
	a2 = by
	am = cN
	gp = b + 72
	gq = 1
	goto cS
bq:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto cZ
	}
	kM = m.G13
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, gO, kN)
	a = m.M
	if kO == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gP = Fn10021(m, cR)
	a = m.M
	if gP == 0 {
		goto ac
	}
	D = gP
	goto ab
br:
	kS = m.Env.PyObject_GetAttr(m, D, gQ)
	a = m.M
	E = kS
	goto bs
bv:
	bE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	cT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gU {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gU + 1
c0:
	gV = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gV + 1
c1:
	gW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	a5 = cT
	gY = bE
	gZ = b + 72
	g0 = 1
	goto bw
}
func Fn10390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jq, b, bL, jr, cT, cU, ee, cV, ef, cW, eg, cX, eh, cY, ei, cZ int32
	var ej, c0, js, jt, ek, ju, el, jv, em, bM, en, jw, eo, jx, ep, bN int32
	var eq, jy, er, jz, es, bO, et, jA, eu, jB, ev, bP, jC, c1, jD, z int32
	var bQ, ew, ex, bR, ey, ez, eA, bS, eB, eC, eD, eE, bT, eF, c2, c3 int32
	var c4, c5, c6, eG, c7, eH, jE, eI, jF, eJ, c8, jG, eK, jH, eL, c9 int32
	var jI, eM, jJ, eN, da, jK, eO, jL, eP, bf, jM, eQ, eR, jN, jO, jP int32
	var D, l, d, E, eS, jQ, g, jR, db, jS, bg, eT, eU, jT, jU, jV int32
	var eV, F, jW, jX, dc, dd, eW, eX, eY, eZ, aF, e0, e1, aa, jY, ab int32
	var e2, h, e3, e4, e5, e6, e7, e8, e9, fa, fb, bh, fc, jZ, de, j0 int32
	var bi, fd, fe, j1, j2, j3, ff, n, fg, j4, df, j5, bj, fh, fi, j6 int32
	var j7, j8, fj, c, bk, j9, fk, ka, kb, dg, fl, kc, dh, fm, di, G int32
	var kd, ke, kf, kg, kh, bU, fn, fo, ki, fp, kj, bV, dj, fq, fr, fs int32
	var ft, fu, bl, fv, dk, dl, dm, kk, kl, dn, fw, km, do, fx, kn, dp int32
	var fy, dq, H, ko, kp, kq, kr, ks, bW, fz, fA, kt, ku, kv, kw, kx int32
	var fB, ky, kz, kA, kB, kC, fC, kD, kE, kF, kG, I, kH, kI, kJ, kK int32
	var kL, bX, fD, fE, dr, ds, Q, fF, kM, kN, fG, dt, e, fH, fI, fJ int32
	var kO, fK, kP, fL, kQ, kR, J, fM, du, kS, fN, kT, fO, kU, kV, bm int32
	var fP, fQ, r, kW, fR, kX, fS, kY, fT, kZ, k0, K, k1, fU, k2, fV int32
	var k3, k4, bn, fW, fX, fY, o, k5, fZ, k6, f0, k7, f1, k8, k9, L int32
	var f2, f3, la, f4, lb, f5, lc, ld, bo, f6, f7, u, le, f8, lf, f9 int32
	var lg, lh, N, ga, dv, li, gb, lj, gc, lk, ll, ac, gd, ge, gf, gg int32
	var gh, aG, lm, ln, dw, dx, gi, gj, gk, gl, ad, aH, gm, gn, lo, ae int32
	var gp, i, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var aI, gE, gF, gG, gH, gI, gJ, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var gK, lp, dH, lq, bp, gL, gM, lr, ls, lt, gN, v, lu, lv, lw, lx int32
	var gO, gP, gQ, gR, ly, gS, lz, gT, lA, lB, O, lC, gU, lD, gV, lE int32
	var lF, A, gW, gX, gY, bq, B, lG, lH, dI, dJ, gZ, g0, g1, g2, aJ int32
	var g3, af, g4, lI, ag, g5, j, g6, g7, g8, g9, ha, hb, hc, hd, dK int32
	var he, hf, hg, bY, lJ, hh, lK, hi, lL, lM, s, hj, lN, ah, hk, lO int32
	var lP, f, hl, hm, hn, ho, hp, hq, dL, hr, lQ, lR, lS, lT, hs, ht int32
	var hu, lU, dM, lV, br, hv, hw, lW, lX, lY, hx, hy, w, P, p, hz int32
	var lZ, l4, hA, hB, hC, bZ, l5, hD, hE, dN, t, b0, x, ai, l6, l7 int32
	var hF, l8, dO, hG, dP, hH, dQ, hI, dR, hJ, hK, l9, ma, mb, hL, hM int32
	var hN, hO, dS, mc, md, y, hP, hQ, hR, me, mf, hS, hT, hU, hV, mg int32
	var b1, dT, hW, C, mh, hX, mi, mj, dU, hY, mk, ml, mm, mn, dV, hZ int32
	var b2, h0, h1, h2, h3, dW, q, h4, h5, h6, h7, mo, mp, bs, bt, h8 int32
	var h9, dX, dY, ia, ib, R, aj, b3, b4, ak, ic, id, ie, ig, mq, dZ int32
	var mr, d0, ih, ii, b5, bu, d1, ij, ik, b6, b7, b8, aK, aL, aM, aN int32
	var d2, il, im, in, io, ip, d3, d4, d5, d6, iq, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, ir, is, b9, al, ca, cb, cc, cd, ce, cf, it, iu int32
	var iv, iw, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, d7, d8, d9, ix int32
	var iy, iz, ea, iA, iB, iC, iD, iE, eb, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, iF, iG, am, an, ao, ap, aq, ar, as, at, au, av, iH int32
	var iI, a7, S, a8, a9, ba, bb, bc, bd, be, iJ, iK, cq, cr, cs, ct int32
	var cu, cv, cw, cx, iL, iM, bv, bw, bx, by, bz, bA, bB, cy, cz, cA int32
	var cB, cC, cD, cE, iN, iO, bC, bD, bE, cF, bF, bG, iP, iQ, ec, aw int32
	var ax, ay, az, iR, T, U, V, W, X, Y, iS, iT, aA, aB, aC, aD int32
	var aE, iU, iV, iW, iX, iY, iZ, Z, k, cG, i0, i1, cH, i2, i3, cI int32
	var i4, i5, cJ, i6, i7, cK, i8, i9, cL, ja, jb, jc, cM, ms, mt, mu int32
	var cN, jd, je, cO, jf, jg, cP, jh, ji, cQ, jj, jk, cR, jl, jm, cS int32
	var jn, jo, jp, bH, bI int32
	var ed, mv, mw, mx int64
	var my, mz, bJ, bK float64
	_, _, _ = jM, jP, mu
	jq = m.G0
	b = jq - 128
	m.G0 = b
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	bL = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jr
	mv = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mx
	if l3 == 0 {
		goto ad
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cT < 0 {
		goto t
	}
	if cT == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 22618
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 27185
	jM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	eQ = bf + 6388
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	if l2 < 2 {
		goto bk
	}
	eR = 6
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	jN = m.G10
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, bf+122245, b)
	a = m.M
i:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cO == 0 {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jf {
		goto u
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jg
	if jg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
u:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cP == 0 {
		goto v
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jh {
		goto v
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ji
	if ji != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cQ == 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jj {
		goto w
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jk
	if jk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cR == 0 {
		goto x
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jl {
		goto x
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jm
	if jm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
x:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cS == 0 {
		goto y
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jn {
		goto y
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jo
	if jo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
y:
	jp = m.G1
	Fn10279(m, jp+22580, 50, jp+1946)
	a = m.M
	bH = 0
	bI = b
j:
	m.G0 = bI + 128
	return bH
t:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cN == 0 {
		goto i
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jd {
		goto i
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = je
	if je != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM + 22618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM + 27185
	ms = m.G10
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, cM+122245, b+32)
	a = m.M
	goto t
g:
	eS = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jR = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[415])))
	db = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[416])))
	jS = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, jR, db, jS)
	a = m.M
	if bg == 0 {
		goto bm
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eT {
		F = bg
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eT + 1
	F = bg
al:
	jW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jX = m.G27
	if jW == jX {
		goto bn
	}
	aF = F
	e0 = b + 68
	e1 = -2147483648
	aa = 0
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	jY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[417])))
	if ab == 0 {
		fa = aF
		fb = aa
		goto bp
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2 + 1
bq:
	h = m.Env.PyObject_Vectorcall(m, aF, e0, e1, ab)
	a = m.M
	if aa == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
an:
	if h != 0 {
		goto br
	}
	e9 = 0
	fa = e9
	fb = e9
bp:
	bh = 0
	dy = fa
	dz = bh
	dA = bh
	dB = bh
	dC = bh
	dD = fb
	dE = bh
	dF = 59
bs:
	dG = 0
	if dD == dG {
		b9 = dG
		al = dy
		ca = dz
		cb = dA
		cc = dB
		cd = dC
		ce = dE
		cf = dF
		goto A
	}
	aO = dG
	aP = dy
	aQ = dz
	aR = dA
	aS = dB
	aT = dC
	aU = dD
	aV = dE
	aW = dF
B:
	ir = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ir {
		b9 = aO
		al = aP
		ca = aQ
		cb = aR
		cc = aS
		cd = aT
		ce = aV
		cf = aW
		goto A
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = is
	if is != 0 {
		b9 = aO
		al = aP
		ca = aQ
		cb = aR
		cc = aS
		cd = aT
		ce = aV
		cf = aW
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	b9 = aO
	al = aP
	ca = aQ
	cb = aR
	cc = aS
	cd = aT
	ce = aV
	cf = aW
A:
	it = 0
	if al == it {
		goto C
	}
	iu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iu {
		goto C
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iv
	if iv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	iw = 0
	aX = b9
	aY = ca
	aZ = cb
	a0 = cc
	a1 = cd
	a2 = iw
	a3 = ce
	a4 = cf
	a5 = it
	a6 = iw
k:
	if aZ == 0 {
		am = aX
		an = aY
		ao = b
		ap = a0
		aq = a1
		ar = a2
		as = a3
		at = a4
		au = a5
		av = a6
		goto D
	}
	cg = aX
	ch = aY
	ci = aZ
	cj = a0
	ck = a1
	cl = a2
	cm = a3
	cn = a4
	co = a5
	cp = a6
bt:
	iF = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iF {
		am = cg
		an = ch
		ao = b
		ap = cj
		aq = ck
		ar = cl
		as = cm
		at = cn
		au = co
		av = cp
		goto D
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iG
	if iG != 0 {
		am = cg
		an = ch
		ao = b
		ap = cj
		aq = ck
		ar = cl
		as = cm
		at = cn
		au = co
		av = cp
		goto D
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	am = cg
	an = ch
	ao = b
	ap = cj
	aq = ck
	ar = cl
	as = cm
	at = cn
	au = co
	av = cp
D:
	if aq == 0 {
		a7 = am
		S = an
		a8 = ao
		a9 = ap
		ba = ar
		bb = as
		bc = at
		bd = au
		be = av
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iH {
		a7 = am
		S = an
		a8 = ao
		a9 = ap
		ba = ar
		bb = as
		bc = at
		bd = au
		be = av
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iI
	if iI != 0 {
		a7 = am
		S = an
		a8 = ao
		a9 = ap
		ba = ar
		bb = as
		bc = at
		bd = au
		be = av
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a7 = am
	S = an
	a8 = ao
	a9 = ap
	ba = ar
	bb = as
	bc = at
	bd = au
	be = av
l:
	if S == 0 {
		goto E
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iJ {
		goto E
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iK
	if iK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if a9 == 0 {
		bv = a7
		bw = a8
		bx = ba
		by = bb
		bz = bc
		bA = bd
		bB = be
		goto F
	}
	cq = a7
	cr = a8
	cs = a9
	ct = ba
	cu = bb
	cv = bc
	cw = bd
	cx = be
bu:
	iL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iL {
		bv = cq
		bw = cr
		bx = ct
		by = cu
		bz = cv
		bA = cw
		bB = cx
		goto F
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iM
	if iM != 0 {
		bv = cq
		bw = cr
		bx = ct
		by = cu
		bz = cv
		bA = cw
		bB = cx
		goto F
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bv = cq
	bw = cr
	bx = ct
	by = cu
	bz = cv
	bA = cw
	bB = cx
F:
	if bv == 0 {
		bC = bw
		bD = bx
		bE = by
		cF = bz
		bF = bA
		bG = bB
		goto G
	}
	cy = bv
	cz = bw
	cA = bx
	cB = by
	cC = bz
	cD = bA
	cE = bB
bv:
	iN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iN {
		bC = cz
		bD = cA
		bE = cB
		cF = cC
		bF = cD
		bG = cE
		goto G
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iO
	if iO != 0 {
		bC = cz
		bD = cA
		bE = cB
		cF = cC
		bF = cD
		bG = cE
		goto G
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	bC = cz
	bD = cA
	bE = cB
	cF = cC
	bF = cD
	bG = cE
G:
	iP = m.G1
	Fn10279(m, iP+22580, cF, iP+1946)
	a = m.M
	iQ = 0
	if bE != 0 {
		T = iQ
		U = bC
		V = bD
		W = bE
		X = bF
		Y = bG
		goto e
	}
	aA = iQ
	aB = bC
	aC = bD
	aD = bF
	aE = bG
H:
	if aD == 0 {
		goto I
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iU {
		goto I
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iV
	if iV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	if aE == 0 {
		goto J
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iW {
		goto J
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iX
	if iX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	if aC == 0 {
		Z = aA
		k = aB
		goto m
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iY {
		Z = aA
		k = aB
		goto m
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iZ
	if iZ != 0 {
		Z = aA
		k = aB
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Z = aA
	k = aB
m:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if cG == 0 {
		goto K
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i0 {
		goto K
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i1
	if i1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if cH == 0 {
		goto L
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i2 {
		goto L
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i3
	if i3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
L:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if cI == 0 {
		goto M
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < i4 {
		goto M
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = i5
	if i5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if cJ == 0 {
		goto N
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < i6 {
		goto N
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = i7
	if i7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
N:
	cK = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if cK == 0 {
		goto O
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i8 {
		goto O
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = i9
	if i9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
O:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if cL == 0 {
		bH = Z
		bI = k
		goto j
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ja {
		bH = Z
		bI = k
		goto j
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jb
	if jb != 0 {
		bH = Z
		bI = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bH = Z
	bI = k
	goto j
ad:
	z = 0
	switch l2 + -2 {
	case 0:
		c2 = z
		c3 = z
		c4 = z
		c5 = z
		goto ao
	case 1:
		eC = z
		eD = z
		eE = z
		goto ap
	case 2:
		ez = z
		eA = z
		goto aq
	case 3:
		ex = z
		goto ar
	case 4:
		goto bw
	default:
		goto bh
	}
ae:
	c0 = 0
	js = m.G1
	jt = Fn10384(m, l3, l1+l2<<2, b+64, c0, b+96, l2, cT, js+22618, c0)
	a = m.M
	if jt < c0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ek != 0 {
		bM = ek
		goto bx
	}
	ju = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < el {
		goto by
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = el + 1
by:
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	bM = em
bx:
	en = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if en != 0 {
		bN = en
		goto bz
	}
	jw = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < eo {
		goto bA
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = eo + 1
bA:
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ep
	bN = ep
bz:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eq != 0 {
		bO = eq
		goto bB
	}
	jy = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < er {
		goto bC
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = er + 1
bC:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	bO = es
bB:
	et = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if et != 0 {
		bP = et
		goto bD
	}
	jA = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < eu {
		goto bE
	}
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(jB))) = eu + 1
bE:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	bP = ev
bD:
	if 1 < uint32(l2) {
		D = bN
		l = bP
		d = bM
		E = bO
		goto g
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jC == 0 {
		jc = l2
		goto ak
	}
	c1 = l2 + 1
	if c1 == 2 {
		D = bN
		l = bP
		d = bM
		E = bO
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b+96+c1<<2)))
	if jD == 0 {
		jc = c1
		goto ak
	}
	D = bN
	l = bP
	d = bM
	E = bO
	goto g
af:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ej = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ej {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ej + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	goto ae
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ei {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ei + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	goto af
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eh + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	goto ag
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	goto ah
aj:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ef {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ef + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cV
	goto ai
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ee {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ee + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	goto aj
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eG + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eH + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c7
	if c4 != 0 {
		c8 = c4
		goto bN
	}
	jE = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < eI {
		goto bO
	}
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(jF))) = eI + 1
bO:
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	c8 = eJ
bN:
	if c2 != 0 {
		c9 = c2
		goto bP
	}
	jG = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < eK {
		goto bQ
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = eK + 1
bQ:
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eL
	c9 = eL
bP:
	if c5 != 0 {
		da = c5
		goto bR
	}
	jI = m.G5
	eM = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < eM {
		goto bS
	}
	jJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eM + 1
bS:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eN
	da = eN
bR:
	if c3 != 0 {
		D = c9
		l = c3
		d = c8
		E = da
		goto g
	}
	jK = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < eO {
		goto bT
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = eO + 1
bT:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eP
	D = c9
	l = eP
	d = c8
	E = da
	goto g
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eF {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eF + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	c2 = eC
	c3 = eD
	c4 = bT
	c5 = eE
	goto ao
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eB + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	eC = bS
	eD = ez
	eE = eA
	goto ap
ar:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ey {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ey + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	ez = ex
	eA = bR
	goto aq
bw:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ew {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ew + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	ex = bQ
	goto ar
bi:
	eQ = bf + 6849
	goto bj
bk:
	eR = 2
	goto bl
e:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		aA = T
		aB = U
		aC = V
		aD = X
		aE = Y
		goto H
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		aA = T
		aB = U
		aC = V
		aD = X
		aE = Y
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = T
	aB = U
	aC = V
	aD = X
	aE = Y
	goto H
b:
	iR = m.G1
	Fn10279(m, iR+22580, aw, iR+1946)
	a = m.M
	T = 0
	U = b
	V = ax
	W = h
	X = ay
	Y = az
	goto e
as:
	ec = 0
	aw = 60
	ax = ec
	ay = ec
	az = ec
	goto b
at:
	eb = 0
	cg = iA
	ch = iB
	ci = n
	cj = iC
	ck = iD
	cl = eb
	cm = h
	cn = iE
	co = eb
	cp = eb
	goto bt
au:
	ea = 0
	iA = ea
	iB = ea
	iC = iy
	iD = ea
	iE = iz
	goto at
av:
	iy = 0
	iz = 61
	goto au
P:
	ix = 0
	iA = ix
	iB = ix
	iC = d7
	iD = d8
	iE = d9
	goto at
Q:
	d7 = 0
	d8 = c
	d9 = 61
	goto P
R:
	iq = 0
	aO = iq
	aP = d3
	aQ = d4
	aR = n
	aS = iq
	aT = d5
	aU = r
	aV = h
	aW = d6
	goto B
aw:
	aO = 0
	aP = dv
	aQ = o
	aR = n
	aS = u
	aT = ip
	aU = r
	aV = h
	aW = ga
	goto B
ax:
	ip = 0
	goto aw
bY:
	gK = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[415])))
	dH = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[418])))
	lq = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dH, lq)
	a = m.M
	if bp == 0 {
		goto bZ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		v = bp
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gL + 1
	v = bp
ay:
	lu = m.G22
	if l == lu {
		goto az
	}
	lv = m.G21
	if l == lv {
		goto az
	}
	lw = m.G5
	if l != lw {
		goto b0
	}
az:
	lx = m.G22
	gQ = base.B2i32(l == lx)
b1:
	if gQ == 0 {
		goto b2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gR {
		B = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gR + 1
	B = l
h:
	lG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lH = m.G27
	if lG == lH {
		goto b3
	}
	aJ = v
	g3 = b + 68
	af = 0
	g4 = -2147483648
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	lI = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[419])))
	if ag != 0 {
		goto b5
	}
	he = aJ
	hf = af
	hg = B
b6:
	bY = 0
	aX = he
	aY = bY
	aZ = hf
	a0 = bY
	a1 = hg
	a2 = bY
	a3 = h
	a4 = 70
	a5 = i
	a6 = bY
	goto k
a:
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if e == 0 {
		goto b7
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		r = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
	r = d
n:
	kW = m.G5
	if D == kW {
		goto b8
	}
	fR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fR {
		o = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fR + 1
	o = D
o:
	k5 = m.G5
	if E == k5 {
		goto b9
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fZ {
		u = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fZ + 1
	u = E
p:
	le = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[420])))
	lf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if f9 == 0 {
		goto ca
	}
	lg = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, g, f8)
	a = m.M
	N = lg
cb:
	ga = 68
	dv = 0
	if N == dv {
		goto ax
	}
	li = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[421])))
	lj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gc == 0 {
		goto cc
	}
	lk = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ac = lk
cd:
	if ac != 0 {
		goto ce
	}
	aO = N
	aP = dv
	aQ = o
	aR = n
	aS = u
	aT = 0
	aU = r
	aV = h
	aW = ga
	goto B
S:
	e = base.B2i32(dt != 0)
	goto a
c:
	e = 0
	goto a
aB:
	fG = m.G1
	Fn10279(m, fG+22580, 59, fG+1946)
	a = m.M
	Z = 0
	k = b
	goto m
bm:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cf
	}
	jT = m.G13
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, eU, jU)
	a = m.M
	if jV == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eV = Fn10282(m, db)
	a = m.M
	if eV == 0 {
		goto aB
	}
	F = eV
	goto al
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < eW {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = eW + 1
cg:
	eX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eX {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eX + 1
ch:
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aC:
	aF = dc
	e0 = b + 64
	e1 = 1
	aa = dd
	goto bo
br:
	fc = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[415])))
	de = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[422])))
	j0 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, de, j0)
	a = m.M
	if bi == 0 {
		goto ci
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fd {
		n = bi
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fd + 1
	n = bi
aD:
	fg = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[415])))
	df = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[423])))
	j5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j4, df, j5)
	a = m.M
	if bj == 0 {
		goto cj
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fh {
		c = bj
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fh + 1
	c = bj
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j9 = m.G25
	if bk != j9 {
		goto ck
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ka = m.G25
	if fk != ka {
		goto cl
	}
	my = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(my, mz) != 0 {
		goto c
	}
	e = 1
	goto a
ci:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto cm
	}
	j1 = m.G13
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fe, j2)
	a = m.M
	if j3 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ff = Fn10282(m, de)
	a = m.M
	if ff == 0 {
		goto as
	}
	n = ff
	goto aD
cj:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cn
	}
	j6 = m.G13
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fi, j7)
	a = m.M
	if j8 == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fj = Fn10282(m, df)
	a = m.M
	if fj == 0 {
		goto av
	}
	c = fj
	goto aE
co:
	kM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = kM - kN
	goto S
d:
	fF = 0
	if fF <= Q {
		e = Q
		goto a
	}
	d7 = fF
	d8 = c
	d9 = 61
	goto P
T:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	Q = ds
	goto d
f:
	I = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if I == 0 {
		goto Q
	}
	kH = m.G22
	if I == kH {
		goto aF
	}
	kI = m.G21
	if I == kI {
		goto aF
	}
	kJ = m.G5
	if I != kJ {
		goto cp
	}
aF:
	kK = m.G22
	bX = base.B2i32(I == kK)
cq:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fD {
		Q = bX
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fE
	if fE != 0 {
		Q = bX
		goto d
	}
	dr = I
	ds = bX
	goto T
ck:
	ki = m.G24
	if bk != ki {
		goto cr
	}
	if d == c {
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = m.G24
	if fp != kj {
		goto cs
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bV != dj {
		goto ct
	}
	bl = int32(uint32(bV) >> 3)
cu:
	if bl != 0 {
		goto cv
	}
	e = 0
	goto a
cl:
	kb = m.G24
	if fk != kb {
		goto f
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dg) {
		goto cw
	}
	fl = 1
	kc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(bJ, base.F64_convert_i32_s(kc*(fl-dg&3))) != 0 {
		goto c
	}
	e = fl
	goto a
cw:
	dh = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bJ)<<1) {
		e = dh
		goto a
	}
	fm = dg & 3
	if base.F64_ge(bJ, float64(0)) == 0 {
		goto cx
	}
	di = 1
	if uint32(di) < uint32(fm) {
		e = di
		goto a
	}
	if base.F64_lt(bJ, float64(1.073741824e+09)) != 0 {
		e = di
		goto a
	}
cy:
	G = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if G == 0 {
		goto Q
	}
	kd = m.G22
	if G == kd {
		goto aG
	}
	ke = m.G21
	if G == ke {
		goto aG
	}
	kf = m.G5
	if G != kf {
		goto cz
	}
aG:
	kg = m.G22
	bU = base.B2i32(G == kg)
cA:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		Q = bU
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fo
	if fo == 0 {
		dr = G
		ds = bU
		goto T
	}
	Q = bU
	goto d
cx:
	if fm == 0 {
		e = dh
		goto a
	}
	if base.F64_gt(bJ, float64(-1.073741824e+09)) != 0 {
		e = dh
		goto a
	}
	goto cy
cz:
	kh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bU = kh
	goto cA
cr:
	kt = m.G26
	if bk != kt {
		goto cB
	}
	if d == c {
		goto c
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = m.G26
	if ku != kv {
		goto f
	}
	kw = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(kw == 0)
	goto a
cs:
	km = m.G25
	if fp != km {
		goto f
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(do) {
		goto cC
	}
	fx = 1
	kn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bK, base.F64_convert_i32_s(kn*(fx-do&3))) != 0 {
		e = fx
		goto a
	}
	goto c
ct:
	fq = 3
	fr = bV & fq
	if fr != dj&fq {
		e = 1
		goto a
	}
	fs = 1
	ft = 3
	fu = int32(uint32(bV) >> (uint(ft) % 32))
	if base.B2i32(fu-int32(uint32(dj)>>(uint(ft)%32)) != 0)&base.B2i32(fr != fs) != 0 {
		e = fs
		goto a
	}
	bl = fu
	goto cu
cv:
	if bl == 1 {
		goto co
	}
	fv = bl<<2 + 8
	dk = bl
	dl = d + fv
	dm = c + fv
cD:
	kk = *(*int32)(unsafe.Add(a, uint32(dl)))
	kl = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = kk - kl
	if uint32(dk) < 2 {
		dt = dn
		goto S
	}
	fw = -4
	if dn == 0 {
		dk = dk + -1
		dl = dl + fw
		dm = dm + fw
		goto cD
	}
	dt = dn
	goto S
cC:
	dp = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bK)<<1) {
		e = dp
		goto a
	}
	fy = do & 3
	if base.F64_ge(bK, float64(0)) == 0 {
		goto cE
	}
	dq = 1
	if uint32(dq) < uint32(fy) {
		e = dq
		goto a
	}
	if base.F64_lt(bK, float64(1.073741824e+09)) != 0 {
		e = dq
		goto a
	}
cF:
	H = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if H == 0 {
		goto Q
	}
	ko = m.G22
	if H == ko {
		goto aH
	}
	kp = m.G21
	if H == kp {
		goto aH
	}
	kq = m.G5
	if H != kq {
		goto cG
	}
aH:
	kr = m.G22
	bW = base.B2i32(H == kr)
cH:
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fz {
		Q = bW
		goto d
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fA
	if fA == 0 {
		dr = H
		ds = bW
		goto T
	}
	Q = bW
	goto d
cE:
	if fy == 0 {
		e = dp
		goto a
	}
	if base.F64_gt(bK, float64(-1.073741824e+09)) != 0 {
		e = dp
		goto a
	}
	goto cF
cG:
	ks = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bW = ks
	goto cH
cB:
	kx = m.G30
	if bk != kx {
		goto cI
	}
	if d == c {
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = m.G30
	if fB != ky {
		goto cJ
	}
	kz = Fn10391(m, d, c)
	a = m.M
	e = kz
	goto a
cI:
	kC = m.G31
	if bk != kC {
		goto f
	}
	if d == c {
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G31
	if fC != kD {
		goto cK
	}
	kE = Fn10393(m, d, c)
	a = m.M
	e = kE
	goto a
cJ:
	kA = m.G31
	if fB != kA {
		goto f
	}
	kB = Fn10392(m, d, c)
	a = m.M
	e = kB
	goto a
cK:
	kF = m.G30
	if fC != kF {
		goto f
	}
	kG = Fn10394(m, d, c)
	a = m.M
	e = kG
	goto a
cp:
	kL = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bX = kL
	goto cq
b7:
	kO = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[420])))
	kP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(kP)+72))
	if fL == 0 {
		goto cL
	}
	kQ = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, g, fK)
	a = m.M
	J = kQ
cM:
	fM = 61
	du = 0
	if J == du {
		iy = du
		iz = fM
		goto au
	}
	kS = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[424])))
	kT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fO == 0 {
		goto cN
	}
	kU = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, J, fN)
	a = m.M
	bm = kU
cO:
	if bm == 0 {
		d7 = du
		d8 = J
		d9 = fM
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		r = bm
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		r = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = bm
	goto n
cL:
	kR = m.Env.PyObject_GetAttr(m, g, fK)
	a = m.M
	J = kR
	goto cM
cN:
	kV = m.Env.PyObject_GetAttr(m, J, fN)
	a = m.M
	bm = kV
	goto cO
b8:
	kX = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[420])))
	kY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fT == 0 {
		goto cP
	}
	kZ = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, g, fS)
	a = m.M
	K = kZ
cQ:
	if K != 0 {
		goto cR
	}
	fW = 0
cS:
	d3 = 0
	d4 = 0
	d5 = fW
	d6 = 63
	goto R
cP:
	k0 = m.Env.PyObject_GetAttr(m, g, fS)
	a = m.M
	K = k0
	goto cQ
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fX {
		o = bn
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fY
	if fY != 0 {
		o = bn
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	o = bn
	goto o
cR:
	k1 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[425])))
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fV == 0 {
		goto cU
	}
	k3 = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, K, fU)
	a = m.M
	bn = k3
cV:
	if bn != 0 {
		goto cT
	}
	fW = K
	goto cS
cU:
	k4 = m.Env.PyObject_GetAttr(m, K, fU)
	a = m.M
	bn = k4
	goto cV
b9:
	k6 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[420])))
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if f1 == 0 {
		goto cW
	}
	k8 = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, g, f0)
	a = m.M
	L = k8
cX:
	f2 = 66
	f3 = 0
	if L != 0 {
		goto cY
	}
	d3 = f3
	d4 = o
	d5 = 0
	d6 = f2
	goto R
cW:
	k9 = m.Env.PyObject_GetAttr(m, g, f0)
	a = m.M
	L = k9
	goto cX
cY:
	la = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[426])))
	lb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if f5 == 0 {
		goto cZ
	}
	lc = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, L, f4)
	a = m.M
	bo = lc
c0:
	if bo != 0 {
		goto c1
	}
	d3 = f3
	d4 = o
	d5 = L
	d6 = f2
	goto R
cZ:
	ld = m.Env.PyObject_GetAttr(m, L, f4)
	a = m.M
	bo = ld
	goto c0
c1:
	f6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f6 {
		u = bo
		goto p
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f7
	if f7 != 0 {
		u = bo
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	u = bo
	goto p
ca:
	lh = m.Env.PyObject_GetAttr(m, g, f8)
	a = m.M
	N = lh
	goto cb
cc:
	ll = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ac = ll
	goto cd
ce:
	gd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	gf = m.Env.PyObject_Size(m, ac)
	a = m.M
	if gf == -1 {
		ip = ac
		goto aw
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	aG = m.Env.PyLong_FromSsize_t(m, gf)
	a = m.M
	if aG == 0 {
		goto ax
	}
	lm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ln = m.G27
	if lm == ln {
		goto c2
	}
	ad = 0
	aH = n
	gm = b + 64 | 4
	gn = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	lo = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[427])))
	if ae != 0 {
		goto c4
	}
	gE = ad
	gF = o
	gG = aH
	gH = u
	gI = aG
	gJ = r
c5:
	dy = gE
	dz = gF
	dA = gG
	dB = gH
	dC = gI
	dD = gJ
	dE = h
	dF = 60
	goto bs
c2:
	dw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gi + 1
c6:
	gj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gj {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gj + 1
c7:
	gk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gk {
		goto aK
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gl
	if gl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	ad = dx
	aH = dw
	gm = b + 64
	gn = 1
	goto c3
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gp {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gp + 1
c8:
	i = m.Env.PyObject_Vectorcall(m, aH, gm, gn, ae)
	a = m.M
	if ad == 0 {
		goto U
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	gs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gs {
		goto aL
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gt
	if gt != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	gu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gu {
		goto aM
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gv
	if gv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	gw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gw {
		goto aN
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gx
	if gx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	gy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gy {
		goto aO
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz
	if gz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	gC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gC {
		goto aQ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gD
	if gD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aQ:
	if i != 0 {
		goto bY
	}
	aI = 0
	gE = aI
	gF = aI
	gG = aI
	gH = aI
	gI = aI
	gJ = aI
	goto c5
aR:
	io = 0
	aw = 70
	ax = io
	ay = i
	az = io
	goto b
bZ:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c9
	}
	lr = m.G13
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, gM, ls)
	a = m.M
	if lt == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gN = Fn10282(m, dH)
	a = m.M
	if gN == 0 {
		goto aR
	}
	v = gN
	goto ay
aS:
	cy = v
	cz = b
	cA = in
	cB = h
	cC = 70
	cD = i
	cE = 0
	goto bv
b0:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gP < gO {
		in = gO
		goto aS
	}
	gQ = gP
	goto b1
b2:
	ly = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[420])))
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gT == 0 {
		goto da
	}
	lA = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, g, gS)
	a = m.M
	O = lA
db:
	if O != 0 {
		goto dc
	}
	in = 0
	goto aS
da:
	lB = m.Env.PyObject_GetAttr(m, g, gS)
	a = m.M
	O = lB
	goto db
dc:
	lC = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[428])))
	lD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if gV == 0 {
		goto dd
	}
	lE = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, O, gU)
	a = m.M
	A = lE
de:
	if A != 0 {
		goto df
	}
	gW = 0
	cq = v
	cr = b
	cs = O
	ct = gW
	cu = h
	cv = 70
	cw = i
	cx = gW
	goto bu
dd:
	lF = m.Env.PyObject_GetAttr(m, O, gU)
	a = m.M
	A = lF
	goto de
df:
	gX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gX {
		goto aT
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gY
	if gY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		B = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
	if bq == 1073741823 {
		B = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		B = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = A
	goto h
b3:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gZ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gZ + 1
dg:
	g0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = g0 + 1
dh:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto aU
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aU:
	aJ = dI
	g3 = b + 64
	af = dJ
	g4 = 1
	goto b4
di:
	lJ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[420])))
	lK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if hi == 0 {
		goto dj
	}
	lL = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, g, hh)
	a = m.M
	s = lL
dk:
	if s != 0 {
		goto dl
	}
	aw = 72
	ax = 0
	ay = i
	az = j
	goto b
b5:
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g5 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = g5 + 1
dm:
	j = m.Env.PyObject_Vectorcall(m, aJ, g3, g4, ag)
	a = m.M
	if af == 0 {
		goto V
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto V
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g7
	if g7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	g8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g8 {
		goto aV
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g9
	if g9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aV:
	ha = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	hc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hc {
		goto aX
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hd
	if hd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	if j != 0 {
		goto di
	}
	dK = 0
	he = dK
	hf = dK
	hg = dK
	goto b6
dj:
	lM = m.Env.PyObject_GetAttr(m, g, hh)
	a = m.M
	s = lM
	goto dk
dl:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hj + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	lN = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[429])))
	if ah == 0 {
		dL = s
		goto do
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hk {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hk + 1
dp:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[430])))
	f = m.Env.PyObject_VectorcallMethod(m, lP, b+64, int32(-2147483647), ah)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hl {
		goto aY
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hm
	if hm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	hn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hn {
		goto aZ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ho
	if ho != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	if f != 0 {
		goto dq
	}
	dL = 0
do:
	hr = 0
	a7 = dL
	S = dL
	a8 = b
	a9 = hr
	ba = hr
	bb = h
	bc = 72
	bd = i
	be = j
	goto l
dq:
	lQ = m.G22
	if f == lQ {
		goto a1
	}
	lR = m.G21
	if f == lR {
		goto a1
	}
	lS = m.G5
	if f != lS {
		goto dr
	}
a1:
	lT = m.G22
	ht = base.B2i32(f == lT)
ds:
	if ht == 0 {
		goto dt
	}
	hu = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[415])))
	dM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[431])))
	lV = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lU, dM, lV)
	a = m.M
	if br == 0 {
		goto du
	}
	hv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hv {
		w = br
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hv + 1
	w = br
a2:
	P = 0
	p = m.Env.PyList_New(m, P)
	a = m.M
	if p == P {
		aK = P
		aL = P
		aM = P
		aN = P
		goto W
	}
	hz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lZ = m.G28
	if hz == lZ {
		goto dv
	}
	l4 = m.G29
	if hz != l4 {
		goto dw
	}
dv:
	hA = 0
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hB {
		dN = hA
		t = f
		b0 = hA
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hB + 1
	hC = 0
	dN = hC
	t = f
	b0 = hC
a3:
	x = 0
	ai = dN
dx:
	if b0 != 0 {
		goto dy
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l7 = m.G28
	hF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l6 != l7 {
		goto dz
	}
	if hF <= ai {
		goto q
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(l8+ai<<2)))
	hG = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hG < 1073741824 {
		dQ = dO
		hI = hG
		goto a4
	}
	dR = dO
a5:
	q = dR
	h4 = ai + 1
dA:
	if x == 0 {
		goto X
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	h7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h7 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h7 + 1
dB:
	mo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mp = m.G27
	if mo == mp {
		goto dC
	}
	R = 0
	aj = q
	b3 = b + 68
	b4 = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	ak = Fn10267(m, aj, b3, b4)
	a = m.M
	if R == 0 {
		goto Z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ic {
		goto Z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = id
	if id != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	ie = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ie {
		goto a6
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ig
	if ig != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	if ak != 0 {
		goto dD
	}
	bu = q
	d1 = 0
a7:
	ij = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a8:
	aK = p
	aL = 0
	aM = t
	aN = d1
W:
	d2 = 76
	il = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < il {
		aX = aK
		aY = aL
		aZ = aM
		a0 = aN
		a1 = P
		a2 = f
		a3 = h
		a4 = d2
		a5 = i
		a6 = j
		goto k
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = im
	if im != 0 {
		aX = aK
		aY = aL
		aZ = aM
		a0 = aN
		a1 = P
		a2 = f
		a3 = h
		a4 = d2
		a5 = i
		a6 = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aX = aK
	aY = aL
	aZ = aM
	a0 = aN
	a1 = P
	a2 = f
	a3 = h
	a4 = d2
	a5 = i
	a6 = j
	goto k
dr:
	hs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= hs {
		ht = hs
		goto ds
	}
	aw = 75
	ax = f
	ay = i
	az = j
	goto b
dt:
	hy = m.Env.PyDict_New(m)
	a = m.M
	if hy != 0 {
		T = hy
		U = b
		V = f
		W = h
		X = i
		Y = j
		goto e
	}
	aw = 80
	ax = f
	ay = i
	az = j
	goto b
du:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto a9
	}
	lW = m.G13
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, hw, lX)
	a = m.M
	if lY != 0 {
		goto dE
	}
	aw = 76
	ax = f
	ay = i
	az = j
	goto b
a9:
	hx = Fn10282(m, dM)
	a = m.M
	if hx != 0 {
		w = hx
		goto a2
	}
	aw = 76
	ax = f
	ay = i
	az = j
	goto b
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
r:
	aK = b6
	aL = b7
	aM = b8
	aN = 0
	goto W
dw:
	bZ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if bZ != 0 {
		goto dF
	}
	hE = 0
dG:
	b6 = p
	b7 = 0
	b8 = hE
	goto r
dF:
	l5 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if hD != 0 {
		dN = -1
		t = bZ
		b0 = hD
		goto a3
	}
	hE = bZ
	goto dG
dH:
	bu = q
	d1 = ak
	goto a7
s:
	mh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if hX == 0 {
		goto dI
	}
	mi = m.G1
	mj = m.Env.Py_EnterRecursiveCall(m, mi+12537)
	a = m.M
	if mj != 0 {
		dW = dS
		goto aa
	}
	dU = 0
	hY = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, w, C, dU)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		b2 = hY
		goto ba
	}
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk != 0 {
		dW = dU
		goto aa
	}
	ml = m.G1
	mm = m.G16
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	m.Env.PyErr_SetString(m, mn, ml+50997)
	a = m.M
	b6 = C
	b7 = 0
	b8 = dU
	goto r
bb:
	if 1073741823 < dT {
		C = b1
		goto s
	}
	hW = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hW
	if hW != 0 {
		C = b1
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	C = b1
	goto s
dJ:
	mg = *(*int32)(unsafe.Add(a, uint32(y)))
	b1 = hU
	dT = mg
	goto bb
bc:
	b6 = 0
	b7 = hV
	b8 = dS
	goto r
dK:
	me = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mf = m.G29
	if me != mf {
		goto dL
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if hS <= 1073741823 {
		goto dM
	}
	C = y
	goto s
dN:
	hR = 0
	if x != 0 {
		bu = x
		d1 = hR
		goto a7
	}
	aK = p
	aL = 0
	aM = t
	aN = hR
	goto W
q:
	hL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hL {
		goto bd
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hM
	if hM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	if x == 0 {
		goto ab
	}
	hN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hN {
		goto ab
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hO
	if hO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	y = Fn10267(m, md, b+68, -2147483647)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
be:
	if y != 0 {
		goto dK
	}
	hV = 0
	goto bc
dy:
	hJ = m.T0[b0].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if hJ != 0 {
		q = hJ
		h4 = ai
		goto dA
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto q
	}
	l9 = m.G18
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = Fn10303(m, hK, ma)
	a = m.M
	if mb == 0 {
		goto dN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a4:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hI + 1
	dR = dQ
	goto a5
dz:
	if hF <= ai {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(t+16+ai<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hH {
		dR = dP
		goto a5
	}
	dQ = dP
	hI = hH
	goto a4
dL:
	hU = m.Env.PySequence_Tuple(m, y)
	a = m.M
	if hU != 0 {
		goto dJ
	}
	hV = y
	goto bc
dM:
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	b1 = y
	dT = hT
	goto bb
aa:
	b6 = C
	b7 = 0
	b8 = dW
	goto r
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h0 {
		goto bf
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h1
	if h1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bf:
	h2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h2 {
		T = b2
		U = b
		V = f
		W = h
		X = i
		Y = j
		goto e
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h3
	if h3 != 0 {
		T = b2
		U = b
		V = f
		W = h
		X = i
		Y = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	T = b2
	U = b
	V = f
	W = h
	X = i
	Y = j
	goto e
dI:
	dV = 0
	hZ = m.Env.PyObject_Call(m, w, C, dV)
	a = m.M
	if hZ == dV {
		dW = dV
		goto aa
	}
	b2 = hZ
	goto ba
dC:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h8 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = h8 + 1
dO:
	h9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h9 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h9 + 1
dP:
	dX = 2
	dY = b + 64
	ia = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ia {
		R = bt
		aj = bs
		b3 = dY
		b4 = dX
		goto Y
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ib
	if ib != 0 {
		R = bt
		aj = bs
		b3 = dY
		b4 = dX
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	R = bt
	aj = bs
	b3 = dY
	b4 = dX
	goto Y
dD:
	mq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mq <= dZ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dZ + 1
	mr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(mr+dZ<<2))) = ak
	b5 = 0
ac:
	if b5 == 0 {
		x = q
		ai = h4
		goto dx
	}
	goto dH
dQ:
	d0 = m.Env.PyList_Append(m, p, ak)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ih {
		b5 = d0
		goto ac
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ii
	if ii != 0 {
		b5 = d0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	b5 = d0
	goto ac
}
