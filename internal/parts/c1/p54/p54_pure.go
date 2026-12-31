//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p53"
	"unsafe"
)

func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, iR, b, iS, b0, b1, c6, b2, iT, iU, S, a8, iV, iW, iX, a9 int32
	var c7, k, ba, c8, c9, da, iY, b3, iZ, az, db, bb, i0, i1, i2, dc int32
	var dd, de, i3, i4, i5, df, b4, dg, E, i6, i7, bc, bd, dh, di, dj int32
	var dk, dl, aj, aA, dm, dn, c, do, dp, dq, dr, ds, b5, be, b6, F int32
	var i8, b7, T, i9, dt, b8, du, b9, dv, ja, U, l, o, dw, dx, jb int32
	var ca, jc, aB, dy, dz, jd, je, jf, dA, cb, dB, G, jg, jh, bf, bg int32
	var dC, dD, dE, dF, ak, aC, dG, dH, h, dI, dJ, bh, dK, dL, dM, ji int32
	var jj, dN, dO, bi, dP, jk, dQ, bj, dR, dS, aD, jl, jm, jn, jo, cc int32
	var dT, dU, jp, jq, jr, aE, dV, aF, dW, aG, aH, dX, p, dY, dZ, cd int32
	var js, ce, H, aI, d0, d1, d2, jt, d3, d4, ju, jv, jw, jx, jy, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ed, I, J, aJ, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, n, bk, eo, ep, eq, er, bl, es, et, bm, eu int32
	var ev, K, cf, ew, al, ex, am, ey, w, d, ez, jz, cg, jA, aK, eA int32
	var eB, jB, jC, jD, eC, ch, V, jE, eD, jF, eE, jG, jH, e, eF, eG int32
	var jI, jJ, jK, jL, eH, jM, eI, ci, eJ, cj, ck, eK, eL, cl, eM, jN int32
	var aL, eN, cm, cn, eO, jO, eP, co, an, jP, jQ, jR, bn, cp, eQ, cq int32
	var eR, jS, eS, cr, eT, jT, eU, aM, cs, jU, bo, eV, eW, eX, jV, jW int32
	var bp, eY, eZ, e0, e1, e2, e3, bq, e4, W, jX, ct, X, jY, e5, cu int32
	var e6, cv, e7, jZ, ao, x, y, e8, e9, j0, cw, j1, aN, fa, fb, j2 int32
	var j3, j4, cx, cy, cz, L, j5, j6, br, bs, fc, fd, fe, ff, ap, aO int32
	var fg, fh, i, fi, fj, bt, fk, fl, fm, j7, j8, fn, fo, bu, fp, j9 int32
	var fq, bv, fr, fs, aP, ka, kb, kc, kd, cA, ft, fu, ke, kf, kg, cB int32
	var aQ, fv, aR, fw, cC, cD, fx, fy, fz, q, fA, fB, cE, kh, cF, N int32
	var aS, fC, fD, fE, fF, ki, fG, fH, kj, kk, kl, km, kn, fI, fJ, Y int32
	var Z, fK, fL, fM, fN, fO, fP, fQ, fR, fS, bw, fT, fU, fV, bx, fW int32
	var fX, fY, by, fZ, f0, f1, bz, f2, f3, f4, f5, f6, f7, f8, r, s int32
	var bA, f9, ga, gb, gc, gd, ge, bB, gf, gg, O, cG, gh, aq, gi, ar int32
	var gj, z, f, gk, ko, cH, kp, aT, gl, gm, kq, kr, ks, gn, A, kt int32
	var gp, ku, gq, kv, kw, g, gr, gs, gt, kx, ky, kz, kA, gu, kB, gv int32
	var cI, gw, cJ, cK, gx, gy, cL, gz, kC, aU, gA, cM, cN, gB, kD, gC int32
	var cO, as, kE, kF, kG, bC, cP, gD, cQ, gE, kH, gF, cR, gG, kI, gH int32
	var aV, cS, kJ, bD, gI, gJ, kK, kL, bE, gK, gL, gM, gN, gO, gP, aa int32
	var bF, kM, cT, kN, aW, gQ, gR, kO, kP, kQ, gS, B, kR, gT, kS, gU int32
	var kT, kU, t, gV, gW, kV, at, gX, kW, kX, cU, P, gY, gZ, g0, g1 int32
	var kY, kZ, g2, k0, k1, k2, k3, k4, k5, cV, cW, g3, g4, g5, g6, aX int32
	var au, g7, g8, aY, g9, ha, hb, hc, hd, he, aZ, hf, hg, hh, av, cX int32
	var cY, hi, hj, hk, ab, ac, ad, ae, hl, bG, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, a0, a1, a2, a3, hw, bH, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, j, u, k6, hG, k7, hH, k8, k9, C, hI, bI, hJ, la int32
	var hK, hL, a4, lb, lc, hM, hN, hO, hP, af, hQ, ld, a5, le, lf, lg int32
	var lh, li, D, hR, hS, hT, hU, lj, lk, cZ, ll, lm, ln, a6, hV, hW int32
	var hX, hY, hZ, lo, lp, c0, v, h0, h1, h2, lq, lr, ls, lt, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, lu, ic, lv, lw, id, ie, lx, ly, ig int32
	var bJ, ih, lz, ii, lA, lB, lC, c1, bK, ij, ik, bL, il, im, lD, c2 int32
	var in, Q, R, io, bM, bN, bO, aw, c3, ax, ay, bP, ip, iq, bQ, ir int32
	var is, bR, it, iu, bS, iv, iw, bT, ix, iy, bU, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, c4, bV, bW, bX, bY, iI, iJ, ag, ah, ai, iK, iL int32
	var iM, iN, bZ, iO, iP, a7 int32
	var lE, iQ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iX, i2, jo, jr, jw, jW, kd, kg, kl, kL, k3, lb, lp
	c5 = 0
	iR = m.G0
	b = iR - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	iS = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(iS)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lE
	if l3 == c5 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto d
	}
	if b0 == 0 {
		goto ax
	}
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bb + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb + 107136
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, bb+106516, b+112)
	a = m.M
d:
	dg = m.G1
	Fn780(m, dg+4673, 1842, dg+2244)
	a = m.M
	a7 = 0
m:
	m.G0 = b + 208
	return a7
n:
	if ah == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bZ == 0 {
		a7 = ag
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iO {
		a7 = ag
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iP
	if iP != 0 {
		a7 = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a7 = ag
	goto m
az:
	iI = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iI {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iJ
	if iJ != 0 {
		ag = bW
		ah = bX
		ai = bY
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ag = bW
	ah = bX
	ai = bY
	goto n
t:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bP == 0 {
		goto u
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ip {
		goto u
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iq
	if iq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bQ == 0 {
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ir {
		goto v
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = is
	if is != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bR == 0 {
		goto w
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto w
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iu
	if iu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS == 0 {
		goto x
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iv {
		goto x
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iw
	if iw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bT == 0 {
		goto y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ix {
		goto y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iy
	if iy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
y:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bU == 0 {
		goto z
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto z
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto A
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iD {
		goto B
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if aw == 0 {
		goto C
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iF {
		goto C
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG
	if iG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	iH = m.G1
	Fn780(m, iH+4673, c3, iH+2244)
	a = m.M
	c4 = 0
	if bM == c4 {
		ag = c4
		ah = bN
		ai = bO
		goto n
	}
	bV = bM
	bW = c4
	bX = bN
	bY = bO
	goto az
bu:
	b6 = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b7 = i8
bv:
	T = *(*int32)(unsafe.Add(a, uint32(b7)))
	if T == 0 {
		goto bw
	}
	i9 = m.G5
	if T != i9 {
		goto bx
	}
bw:
	dt = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dt != 0 {
		b7 = dt
		goto bv
	}
	b8 = 0
	U = b8
	l = b8
	o = b8
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dw
	dx = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	jc = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jb, ca, jc)
	a = m.M
	if aB == dw {
		goto bz
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	G = aB
bB:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G32
	if jg == jh {
		goto bC
	}
	ak = 0
	aC = G
	dG = b6
	dH = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	h = Fn772(m, aC, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h
	if ak == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dK {
		goto aA
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dL
	if dL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	if h == 0 {
		n = bh
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ji = m.G13
	if dM == ji {
		goto bE
	}
	jj = m.G11
	if dM != jj {
		goto bF
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dN != 2 {
		aD = dN
		goto aB
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dP {
		dQ = dO
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dP + 1
	jk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dQ = jk
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	aG = bi
	aH = bj
aC:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if dX <= 1073741823 {
		goto bI
	}
	I = aG
	J = aH
	aJ = b + 196
o:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto aD
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	if l == eh {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if U == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	if o == 0 {
		j = I
		u = J
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		j = I
		u = J
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		j = I
		u = J
		goto e
	}
	hE = I
	hF = J
bJ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = hE
	u = hF
e:
	k6 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[3])))
	k7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if hH == 0 {
		goto bK
	}
	k8 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, j, hG)
	a = m.M
	C = k8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	if C != 0 {
		goto bM
	}
	Q = 0
	R = 1858
c:
	io = 0
	bM = c
	bN = j
	bO = u
	aw = Q
	c3 = R
	ax = io
	ay = io
	goto t
G:
	be = 0
	bM = be
	bN = be
	bO = k
	aw = b5
	c3 = 1848
	ax = be
	ay = be
	goto t
aE:
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i7 = m.G32
	if i6 == i7 {
		goto bN
	}
	dl = b + 204
	aj = 0
	aA = E
	dm = -2147483648
bO:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	c = Fn772(m, aA, dl, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	if aj == dn {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dr {
		goto aF
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ds
	if ds != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if c != 0 {
		goto bu
	}
	b5 = dq
	goto G
bP:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aG
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, de, i4)
	a = m.M
	if i5 != 0 {
		goto bQ
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	b5 = df
	goto G
bR:
	if S == 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dc {
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dd
	if dd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
I:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ba
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c8 + 1
bS:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c9
	da = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	b3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b3, iZ)
	a = m.M
	if az == c9 {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	E = az
	goto aE
ax:
	if l2 != 1 {
		goto bt
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	k = a9
	goto I
ay:
	b2 = 0
	iT = m.G1
	iU = Fn927(m, l3, l1+l2<<2, b+200, b2, b+172, l2, b0, iT+4700, b2)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if iU < b2 {
		goto bR
	}
	if l2 != 0 {
		k = S
		goto I
	}
	if S != 0 {
		k = S
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8 + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8 + 107136
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, a8+106516, b+144)
	a = m.M
	goto d
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto ay
aG:
	b4 = Fn783(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b4
	if b4 != 0 {
		E = b4
		goto aE
	}
	b5 = 0
	goto G
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dh + 1
bW:
	di = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < di {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = di + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	dj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	dl = b + 200
	aj = bc
	aA = bd
	dm = 1
	goto bO
bx:
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = du + 1
bY:
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dv + 1
bZ:
	ja = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	l = b9
	o = ja
	goto by
a:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eo {
		goto J
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bl == 0 {
		goto L
	}
	es = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < es {
		goto L
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = et
	if et != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	if K != 0 {
		goto b0
	}
	ew = 0
	w = ew
	d = ew
N:
	ez = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[5])))
	jA = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cg, jA)
	a = m.M
	if aK == 0 {
		goto b1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eA + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	V = aK
b3:
	jE = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[6])))
	jF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eE == 0 {
		goto b4
	}
	jG = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, V, eD)
	a = m.M
	e = jG
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	if e == 0 {
		goto aI
	}
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if d == e {
		bo = 1
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+84))
	if -1 < jJ {
		goto P
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jK&64 == 0 {
		goto P
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < eH {
		goto aK
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jM&64 == 0 {
		goto aK
	}
	eI = 1
	if d == e {
		aL = eI
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ci == 0 {
		goto b6
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if 1 <= eJ {
		goto b7
	}
	eN = 0
b8:
	bo = eN
O:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aL
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eX
	if K == eX {
		goto aM
	}
	jV = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if jV == w {
		goto aM
	}
	jW = m.Env.PyException_SetTraceback(m, K, w)
	a = m.M
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = K
	if bp == 0 {
		goto Q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eY {
		goto Q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eZ
	if eZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Q:
	if d == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if w == 0 {
		goto S
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto S
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bo != 0 {
		goto b9
	}
	ht = bq
	hu = 1850
ca:
	hv = 0
	a0 = ht
	a1 = hu
	a2 = hv
	a3 = hv
p:
	hw = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = U
	if bH == 0 {
		goto T
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hx {
		goto T
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hy
	if hy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hz {
		goto U
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hA
	if hA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	hB = 0
	if o == hB {
		goto V
	}
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hC {
		goto V
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hD
	if hD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	bM = c
	bN = hB
	bO = k
	aw = a0
	c3 = a1
	ax = a2
	ay = a3
	goto t
bz:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aN
	}
	jd = m.G20
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dz, je)
	a = m.M
	if jf != 0 {
		goto cb
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dA
	n = dA
	goto a
aN:
	cb = Fn783(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cb
	dB = 0
	if cb == dB {
		n = dB
		goto a
	}
	G = cb
	goto bB
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
cc:
	dD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dD {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dD + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto aO
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	ak = bf
	aC = bg
	dG = b + 200
	dH = 2
	goto bD
aP:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	I = ea
	J = eb
	aJ = ed
	goto o
bI:
	d8 = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 196
	if d8 != 0 {
		I = aG
		J = aH
		aJ = d9
		goto o
	}
	ea = aG
	eb = aH
	ec = h
	ed = d9
	goto aP
bF:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		n = bh
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aQ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aQ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	js = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(js)+112))
	H = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if H == cd {
		d0 = cd
		goto ce
	}
	aI = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	if aI != 0 {
		goto cf
	}
	d0 = 1
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aR
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jt = Fn1035(m)
	a = m.M
	if jt != 0 {
		n = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	d3 = m.G1
	if H != 0 {
		goto cg
	}
	d4 = 29060
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3 + d4
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, d3+55638, b+96)
	a = m.M
	n = H
	goto a
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV + 1
cj:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	dW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dW {
		aG = aE
		aH = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW + 1
	aG = aE
	aH = aF
	goto aC
aB:
	if aD < 3 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	jl = m.G1
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, jl+106600, b+64)
	a = m.M
	n = bh
	goto a
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dS == 2 {
		goto ci
	}
	aD = dS
	goto aB
ck:
	cc = 0
	if aD < cc {
		n = cc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	dT = m.G1
	if aD == 1 {
		goto cl
	}
	dU = 29060
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dT + dU
	jp = m.G34
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, dT+55638, b+80)
	a = m.M
	n = cc
	goto a
cl:
	dU = 107136
	goto cm
cf:
	jx = m.T0[ce].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	jy = Fn1038(m, jx, 2)
	a = m.M
	if jy < 0 {
		n = H
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d5 <= 1073741823 {
		goto cn
	}
	I = H
	J = aI
	aJ = b + 184
	goto o
cg:
	d4 = 107136
	goto ch
cn:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	d7 = b + 184
	if d6 == 0 {
		ea = H
		eb = aI
		ec = p
		ed = d7
		goto aP
	}
	I = H
	J = aI
	aJ = d7
	goto o
b0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = al
	ex = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ex {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ex + 1
co:
	am = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	if am == 0 {
		w = 0
		d = al
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ey {
		w = am
		d = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ey + 1
	w = am
	d = al
	goto N
aS:
	ht = hs
	hu = 1851
	goto ca
aI:
	hs = 0
	goto aS
b1:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aT
	}
	jB = m.G20
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eB, jC)
	a = m.M
	if jD != 0 {
		goto cp
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eC
	hs = eC
	goto aS
aT:
	ch = Fn783(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ch
	if ch == 0 {
		goto aI
	}
	V = ch
	goto b3
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
b4:
	jH = m.Env.PyObject_GetAttr(m, V, eD)
	a = m.M
	e = jH
	goto b5
P:
	jU = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	bo = jU
	goto O
aK:
	if eH&67108864 == 0 {
		goto P
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= cm {
		goto cq
	}
	cs = 0
aU:
	bo = cs
	goto O
g:
	eN = aL
	goto b8
b6:
	cl = d
cr:
	if cl == 0 {
		goto cs
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if eM != e {
		cl = eM
		goto cr
	}
	aL = eI
	goto g
b7:
	cj = ci + 16
	ck = eJ + -1
ct:
	eK = *(*int32)(unsafe.Add(a, uint32(cj)))
	eL = base.B2i32(eK == e)
	if eK == e {
		aL = eL
		goto g
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto ct
	}
	aL = eL
	goto g
cs:
	jN = m.G23
	aL = base.B2i32(e == jN)
	goto g
cq:
	cn = e + 16
	eO = cm
cu:
	jO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d == jO {
		goto cv
	}
	eP = eO + -1
	if eP != 0 {
		cn = cn + 4
		eO = eP
		goto cu
	}
	co = 0
cw:
	an = *(*int32)(unsafe.Add(a, uint32(e+16+co<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+84))
	if -1 < jQ {
		goto h
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if jR&64 == 0 {
		goto h
	}
	bn = 1
	if d == an {
		aM = bn
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cp == 0 {
		goto cx
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	if eQ < 1 {
		goto h
	}
	cq = cp + 16
	eR = eQ
cy:
	jS = *(*int32)(unsafe.Add(a, uint32(cq)))
	if jS == an {
		aM = bn
		goto i
	}
	eS = eR + -1
	if eS == 0 {
		goto h
	}
	cq = cq + 4
	eR = eS
	goto cy
cv:
	cs = 1
	goto aU
i:
	cs = aM
	goto aU
cz:
	aM = 0
	goto i
h:
	eU = co + 1
	if eU != cm {
		co = eU
		goto cw
	}
	goto cz
cx:
	cr = d
cA:
	if cr == 0 {
		goto cB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(cr)+128))
	if eT != an {
		cr = eT
		goto cA
	}
	aM = bn
	goto i
cB:
	jT = m.G23
	if an == jT {
		aM = bn
		goto i
	}
	goto h
b9:
	e4 = m.G1
	Fn780(m, e4+4673, 1850, e4+2244)
	a = m.M
	Fn941(m, F, b+192, b+188, b+196)
	a = m.M
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	ct = jX
cC:
	X = *(*int32)(unsafe.Add(a, uint32(ct)))
	if X == 0 {
		goto cD
	}
	jY = m.G5
	if X != jY {
		goto cE
	}
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if e5 != 0 {
		ct = e5
		goto cC
	}
	cu = 0
	ao = cu
	x = cu
	y = cu
cF:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e8
	e9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	cw = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[7])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cw, j1)
	a = m.M
	if aN == e8 {
		goto cG
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aN
	L = aN
cI:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cJ
	}
	ap = 0
	aO = L
	fg = -2147483647
	fh = b6
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	i = Fn772(m, aO, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	if ap == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto aV
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	if i == 0 {
		cB = bt
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j7 = m.G13
	if fm == j7 {
		goto cL
	}
	j8 = m.G11
	if fm != j8 {
		goto cM
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fn != 2 {
		aP = fn
		goto aW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		fq = fo
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = j9
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fr + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	cC = bu
	cD = bv
aX:
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fx {
		goto aY
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Y = cC
	Z = cD
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fK {
		goto aZ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fM
	if x == fM {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	if y == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bw == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bx == fV {
		goto ad
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fY
	by = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if by == fY {
		goto ae
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ae:
	f1 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = U
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	if bz == f2 {
		goto af
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto af
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if o == 0 {
		j = Y
		u = Z
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f7 {
		j = Y
		u = Z
		goto e
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f8
	if f8 == 0 {
		hE = Y
		hF = Z
		goto bJ
	}
	j = Y
	u = Z
	goto e
cE:
	e6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e6 + 1
cP:
	cv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
cQ:
	jZ = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ao = X
	x = cv
	y = jZ
	goto cF
b:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bA == 0 {
		goto ah
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto ah
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	if r == 0 {
		goto ai
	}
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto ai
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if s == 0 {
		goto aj
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto aj
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bB == 0 {
		goto ak
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gf {
		goto ak
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gg
	if gg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ak:
	O = *(*int32)(unsafe.Add(a, uint32(W)+88))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	if O != 0 {
		goto cR
	}
	gh = 0
	z = gh
	f = gh
al:
	gk = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[5])))
	kp = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cH, kp)
	a = m.M
	if aT == 0 {
		goto cS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		A = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gl + 1
	A = aT
a0:
	kt = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[6])))
	ku = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gq == 0 {
		goto cT
	}
	kv = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, A, gp)
	a = m.M
	g = kv
cU:
	if g != 0 {
		goto cV
	}
	gr = 0
	ab = gr
	ac = 1854
	ad = gr
	ae = A
am:
	hl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ao
	if bG == 0 {
		goto an
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hm {
		goto an
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hn
	if hn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
an:
	if x == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	if y == 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	a0 = ab
	a1 = ac
	a2 = ad
	a3 = ae
	goto p
cG:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto a1
	}
	j2 = m.G20
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, fb, j3)
	a = m.M
	if j4 != 0 {
		goto cW
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	r = cx
	s = cx
	goto b
a1:
	cy = Fn783(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = 0
	if cy == cz {
		r = cz
		s = cz
		goto b
	}
	L = cy
	goto cI
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
cX:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fd {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fd + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bs
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto a2
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	ap = br
	aO = bs
	fg = 2
	fh = b + 200
	goto cK
cM:
	fz = 0
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == fz {
		r = bt
		s = fz
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	kh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kh)+112))
	N = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N == cE {
		fC = cE
		goto cZ
	}
	aS = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aS
	if aS != 0 {
		goto c0
	}
	fC = 1
cZ:
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto a4
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	fF = 0
	ki = Fn1035(m)
	a = m.M
	if ki != 0 {
		r = N
		s = fF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	fG = m.G1
	if N != 0 {
		goto c1
	}
	fH = 29060
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	kj = m.G34
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_Format(m, kk, fG+55638, b+48)
	a = m.M
	r = N
	s = fF
	goto b
c3:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv + 1
c4:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aR
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		cC = aQ
		cD = aR
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fw + 1
	cC = aQ
	cD = aR
	goto aX
X:
	r = cB
	s = 0
	goto b
aW:
	if aP < 3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ka = m.G1
	kb = m.G34
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, ka+106600, b+16)
	a = m.M
	r = bt
	s = 0
	goto b
cL:
	fs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fs == 2 {
		goto c3
	}
	aP = fs
	goto aW
c5:
	cA = 0
	if aP < cA {
		cB = cA
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	ft = m.G1
	if aP == 1 {
		goto c6
	}
	fu = 29060
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft + fu
	ke = m.G34
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, ft+55638, b+32)
	a = m.M
	cB = cA
	goto X
c6:
	fu = 107136
	goto c7
c0:
	km = m.T0[cF].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	kn = Fn1038(m, km, 2)
	a = m.M
	if 0 <= kn {
		goto c8
	}
	r = N
	s = q
	goto b
c1:
	fH = 107136
	goto c2
c8:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		Y = N
		Z = aS
		goto Y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		Y = N
		Z = aS
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Y = N
	Z = aS
	goto Y
cR:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	gi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gi {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gi + 1
c9:
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	if ar == 0 {
		z = 0
		f = aq
		goto al
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gj {
		z = ar
		f = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gj + 1
	z = ar
	f = aq
	goto al
a5:
	ab = hi
	ac = hj
	ad = hk
	ae = 0
	goto am
ap:
	hi = cX
	hj = cY
	hk = 0
	goto a5
a6:
	cX = 0
	cY = 1854
	goto ap
cS:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	kq = m.G20
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, gm, kr)
	a = m.M
	if ks == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn783(m, cH)
	a = m.M
	if gn == 0 {
		goto a6
	}
	A = gn
	goto a0
cT:
	kw = m.Env.PyObject_GetAttr(m, A, gp)
	a = m.M
	g = kw
	goto cU
cV:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a7
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	if f == g {
		bD = 1
		goto aq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+84))
	if -1 < ky {
		goto ar
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kz&64 == 0 {
		goto ar
	}
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kA)+84))
	if -1 < gu {
		goto a8
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kB&64 == 0 {
		goto a8
	}
	gv = 1
	if f == g {
		aU = gv
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cI == 0 {
		goto db
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if 1 <= gw {
		goto dc
	}
	gA = 0
dd:
	bD = gA
aq:
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a9:
	if O == 0 {
		goto ba
	}
	kK = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if kK == z {
		goto ba
	}
	kL = m.Env.PyException_SetTraceback(m, O, z)
	a = m.M
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = O
	if bE == 0 {
		goto as
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto as
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gL
	if gL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
as:
	if f == 0 {
		goto at
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gM {
		goto at
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gN
	if gN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if z == 0 {
		goto au
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aa
	if bD != 0 {
		goto de
	}
	cX = aa
	cY = 1853
	goto ap
ar:
	kJ = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bD = kJ
	goto aq
a8:
	if gu&67108864 == 0 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= cM {
		goto df
	}
	cS = 0
bb:
	bD = cS
	goto aq
j:
	gA = aU
	goto dd
db:
	cL = f
dg:
	if cL == 0 {
		goto dh
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gz != g {
		cL = gz
		goto dg
	}
	aU = gv
	goto j
dc:
	cJ = cI + 16
	cK = gw + -1
di:
	gx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gy = base.B2i32(gx == g)
	if gx == g {
		aU = gy
		goto j
	}
	if cK != 0 {
		cJ = cJ + 4
		cK = cK + -1
		goto di
	}
	aU = gy
	goto j
dh:
	kC = m.G23
	aU = base.B2i32(g == kC)
	goto j
df:
	cN = g + 16
	gB = cM
dj:
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if f == kD {
		goto dk
	}
	gC = gB + -1
	if gC != 0 {
		cN = cN + 4
		gB = gC
		goto dj
	}
	cO = 0
dl:
	as = *(*int32)(unsafe.Add(a, uint32(g+16+cO<<2)))
	kE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+84))
	if -1 < kF {
		goto k
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if kG&64 == 0 {
		goto k
	}
	bC = 1
	if f == as {
		aV = bC
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cP == 0 {
		goto dm
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if gD < 1 {
		goto k
	}
	cQ = cP + 16
	gE = gD
dn:
	kH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kH == as {
		aV = bC
		goto l
	}
	gF = gE + -1
	if gF == 0 {
		goto k
	}
	cQ = cQ + 4
	gE = gF
	goto dn
dk:
	cS = 1
	goto bb
l:
	cS = aV
	goto bb
do:
	aV = 0
	goto l
k:
	gH = cO + 1
	if gH != cM {
		cO = gH
		goto dl
	}
	goto do
dm:
	cR = f
dp:
	if cR == 0 {
		goto dq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if gG != as {
		cR = gG
		goto dp
	}
	aV = bC
	goto l
dq:
	kI = m.G23
	if as == kI {
		aV = bC
		goto l
	}
	goto k
de:
	bF = m.G1
	Fn780(m, bF+4673, 1853, bF+2244)
	a = m.M
	Fn941(m, W, b+176, b+184, b+180)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	kN = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cT, kN)
	a = m.M
	if aW == 0 {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gQ {
		B = aW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gQ + 1
	B = aW
bc:
	kR = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[6])))
	kS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if gU == 0 {
		goto ds
	}
	kT = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, B, gT)
	a = m.M
	t = kT
dt:
	if t != 0 {
		goto du
	}
	hi = aa
	hj = 1855
	hk = B
	goto a5
f:
	cX = av
	cY = 1855
	goto ap
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dv
	}
	kO = m.G20
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, gR, kP)
	a = m.M
	if kQ == 0 {
		av = aa
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	gS = Fn783(m, cT)
	a = m.M
	if gS == 0 {
		av = aa
		goto f
	}
	B = gS
	goto bc
ds:
	kU = m.Env.PyObject_GetAttr(m, B, gT)
	a = m.M
	t = kU
	goto dt
du:
	gV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gV {
		goto bd
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gW
	if gW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bd:
	kV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[8])))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	cU = 0
	P = m.Env.PyObject_VectorcallMethod(m, kX, b+200, int32(-2147483646), cU)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto be
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	g0 = 1856
	if P == 0 {
		ab = t
		ac = g0
		ad = 0
		ae = cU
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kY = m.G33
	if g1 == kY {
		goto dx
	}
	kZ = m.G5
	if P != kZ {
		g2 = m.G1
		k0 = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k0
		k1 = m.G16
		k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
		k3 = m.Env.PyErr_Format(m, k2, g2+28825, b)
		a = m.M
		ab = t
		ac = g0
		ad = P
		ae = cU
		goto am
	}
dx:
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k5 = m.G32
	if k4 == k5 {
		goto dy
	}
	aX = t
	au = 0
	g7 = -2147483647
	g8 = b6
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = au
	aY = Fn772(m, aX, g8, g7)
	a = m.M
	if au == 0 {
		goto av
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hb {
		goto bf
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hc
	if hc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	hd = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bg:
	aZ = 0
	if aY == aZ {
		av = aZ
		goto f
	}
	hf = 0
	Fn815(m, aY, hf, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		av = aZ
		goto f
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		av = aZ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	av = aZ
	goto f
dy:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < g3 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = g3 + 1
dA:
	g4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < g4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = g4 + 1
dB:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto bh
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	aX = cV
	au = cW
	g7 = 2
	g8 = b + 200
	goto dz
bK:
	k9 = m.Env.PyObject_GetAttr(m, j, hG)
	a = m.M
	C = k9
	goto bL
bM:
	hI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[10])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[11])))
	if hJ < 1 {
		goto bi
	}
	la = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if la != 16 {
		goto bi
	}
	hK = m.G1
	hL = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[11]))) = hL
	a4 = *(*int32)(unsafe.Add(a, uint32(hK+911092+hL<<2)+uint32(_consts[12])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(a4))) = iQ
	lb = m.Env.PyObject_Init(m, a4, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a4)
	a = m.M
	af = a4
dC:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = C
	hQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ + 1
dD:
	ld = m.G2
	a5 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	lh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	li = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[17])))
	D = Fn939(m, le, ld+321, lf, af, lg, lh, li)
	a = m.M
	if D == 0 {
		a6 = af
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto bj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	hT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hT {
		goto bk
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hU
	if hU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	lk = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(lk)
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cZ
	if lj != cZ {
		ll = m.G1
		lm = m.G34
		ln = *(*int32)(unsafe.Add(a, uint32(lm)))
		m.Env.PyErr_SetString(m, ln, ll+58079)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		Q = cZ
		R = 1857
		goto c
	}
	lo = m.G5
	lp = Fn796(m, D, lo, b+200)
	a = m.M
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(c0)
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v
	h0 = 1857
	if v == c0 {
		Q = c0
		R = h0
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h1 {
		goto bl
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h2
	if h2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lq = m.G26
	if v == lq {
		goto bm
	}
	lr = m.G14
	if v == lr {
		goto bm
	}
	ls = m.G5
	if v != ls {
		goto dE
	}
bm:
	lt = m.G26
	h5 = base.B2i32(v == lt)
dF:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bn
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bn:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h8
	if h5 == h8 {
		goto bo
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[18])))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[19])))
	lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(lu)+76))
	if ic == 0 {
		goto dG
	}
	lv = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, c, ib, ia)
	a = m.M
	id = lv
dH:
	ie = 0
	if ie <= id {
		goto bo
	}
	Q = ie
	R = 1859
	goto c
aw:
	hV = 1857
	hW = m.G1
	Fn780(m, hW+33595, hV, hW+2244)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		goto bp
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hY
	if hY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bp:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hZ
	Q = hZ
	R = hV
	goto c
bi:
	lc = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	hM = m.T0[lc].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if hM != 0 {
		af = hM
		goto dC
	}
	hN = m.G5
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < hO {
		a6 = hN
		goto aw
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = hO + 1
	a6 = hP
	goto aw
dE:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if h4 < h3 {
		Q = h3
		R = h0
		goto c
	}
	h5 = h4
	goto dF
bo:
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ly = m.G11
	if lx != ly {
		goto dI
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ig <= bJ {
		goto bq
	}
	if bJ <= ig>>1 {
		goto bq
	}
	ih = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ih {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ih + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ + 1
	lz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lz+bJ<<2))) = j
q:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bL
	if bL != 0 {
		goto dK
	}
	Q = 0
	R = 1861
	goto c
dG:
	lw = m.Env.PyObject_SetAttr(m, c, ib, ia)
	a = m.M
	id = lw
	goto dH
br:
	Q = in
	R = 1860
	goto c
dI:
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	c1 = 0
	bK = m.Env.PyObject_VectorcallMethod(m, lC, b+200, int32(-2147483646), c1)
	a = m.M
	if bK == c1 {
		in = c1
		goto br
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ij {
		goto q
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ik
	if ik != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto q
bq:
	ii = 0
	lA = m.Env.PyList_Append(m, c, j)
	a = m.M
	if ii <= lA {
		goto q
	}
	in = ii
	goto br
dK:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = c
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		c2 = bL
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = lD
dM:
	*(*int32)(unsafe.Add(a, uint32(c2)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bV = c
	bW = c2
	bX = j
	bY = u
	goto az
}
func Fn4611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, h1, b, h2, bp, bq, cz, h3, h4, ab, bh, h5, h6, h7, bi, cA int32
	var ay, h8, cB, h9, cC, ia, bj, ib, ic, id, cD, cE, ie, i, cF, ig int32
	var br, ih, az, cG, cH, ii, ij, ik, cI, I, il, cJ, im, cK, in, io int32
	var s, cL, cM, cN, ip, bs, iq, aA, cO, cP, ir, is, it, cQ, J, iu int32
	var iv, bt, bu, cR, cS, cT, cU, aB, al, cV, cW, aC, cX, cY, cZ, c0 int32
	var iw, ix, bv, bw, c1, c2, c3, c4, aD, c5, am, c6, t, c7, c8, c9 int32
	var da, db, dc, an, bx, iy, iz, iA, iB, dd, de, df, dg, dh, di, iC int32
	var by, iD, aE, dj, dk, iE, iF, iG, dl, j, dm, iH, bz, iI, aF, dn int32
	var do, iJ, iK, iL, dp, K, iM, iN, bA, bB, dq, dr, ds, dt, aG, ao int32
	var du, dv, aH, dw, dx, dy, dz, iO, iP, bC, bD, dA, dB, dC, dD, dE int32
	var aI, ap, dF, u, dG, dH, dI, dJ, dK, dL, iQ, iR, iS, iT, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, iU, bE, iV, aJ, dV, dW, iW, iX, iY int32
	var dX, L, iZ, dY, i0, dZ, i1, i2, v, d0, d1, d2, i3, bF, i4, aK int32
	var d3, d4, i5, i6, i7, d5, N, i8, i9, bG, bH, d6, d7, d8, d9, aL int32
	var aq, ea, eb, aM, ec, ed, ee, ef, ja, jb, bI, bJ, eg, eh, ei, ej int32
	var aN, ek, ar, el, w, em, en, eo, ep, eq, er, bk, jc, jd, je, jf int32
	var es, et, eu, ev, ew, jg, bK, jh, aO, ex, ey, ji, jj, jk, ez, x int32
	var eA, jl, bL, jm, aP, eB, eC, jn, jo, jp, eD, O, jq, jr, bM, bN int32
	var eE, eF, eG, eH, aQ, as, eI, eJ, aR, eK, eL, eM, eN, js, jt, bO int32
	var bP, eO, eP, eQ, eR, eS, aS, bQ, eT, y, eU, eV, eW, eX, ju, jv int32
	var jw, jx, eY, eZ, e0, e1, e2, e3, e4, e5, jy, jz, Q, jA, e6, jB int32
	var e7, jC, jD, z, e8, e9, jE, jF, R, jG, jH, bR, bS, fa, fb, fc int32
	var fd, aT, fe, bT, ff, aU, fg, fh, jI, jJ, bU, bV, fi, fj, fk, fl int32
	var aV, fm, bW, fn, A, fo, fp, fq, fr, bX, jK, jL, jM, jN, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, jO, jP, S, jQ, jR, bY, bZ, fB, fC int32
	var fD, fE, aW, fF, b0, fG, at, fH, fI, b1, jS, jT, c, fJ, fK, jU int32
	var fL, fM, fN, jV, fO, jW, jX, jY, B, fP, jZ, j0, T, j1, j2, b2 int32
	var b3, fQ, fR, fS, fT, aX, fU, b4, fV, aY, fW, fX, j3, j4, b5, b6 int32
	var fY, fZ, f0, f1, aZ, b7, f2, f3, C, f4, f5, f6, f7, f8, j5, j6 int32
	var j7, j8, f9, ga, gb, gc, j9, ka, D, gd, kb, kc, U, kd, ke, b8 int32
	var b9, ge, gf, gg, gh, a0, gi, ca, gj, a1, gk, gl, kf, kg, cb, cc int32
	var gm, gn, gp, gq, gr, cd, a2, gs, E, gt, gu, gv, gw, gx, kh, ki int32
	var kj, kk, gy, gz, gA, gB, gC, gD, gE, gF, gG, kl, km, V, kn, ko int32
	var ce, cf, gH, gI, gJ, gK, gL, cg, a3, gM, au, gN, gO, kp, kq, d int32
	var gP, gQ, kr, gR, gS, ks, gT, kt, gU, ku, kv, F, gV, kw, kx, W int32
	var ky, kz, ch, ci, gW, gX, gY, gZ, a4, g0, cj, g1, a5, g2, g3, kA int32
	var kB, ck, cl, g4, g5, g6, g7, g8, cm, a6, g9, h, ha, hb, hc, hd int32
	var kC, kD, kE, kF, he, hf, ac, hg, hh, kG, kH, k, kI, kJ, X, kK int32
	var kL, cn, co, hi, hj, hk, hl, a7, hm, cp, hn, a8, ho, hp, kM, kN int32
	var cq, cr, hq, hr, hs, ht, a9, hu, cs, hv, P, hw, hx, hy, hz, ba int32
	var hA, hB, hC, hD, av, aw, ax, hE, hF, ct, cu, bl, bm, Y, Z, hG int32
	var hH, hI, bb, cv, cw, cx, ad, ae, af, ag, hJ, hK, bn, hL, hM, hN int32
	var ah, ai, aj, ak, hO, hP, bc, bd, be, bf, l, n, o, hQ, G, H int32
	var p, q, r, hR, e, f, g, hS, hT, hU, hV, hW, hX, aa, bo, hY int32
	var hZ, h0, bg int32
	var kO int64
	_, _ = h7, id
	cy = 0
	h1 = m.G0
	b = h1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	h2 = m.G1
	kO = *(*int64)(unsafe.Add(a, uint32(h2)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kO
	if l3 == cy {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto e
	}
	if bp == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 78545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 107136
	ib = m.G16
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, bj+106516, b)
	a = m.M
e:
	h0 = m.G1
	Fn4497(m, h0+78517, 202, h0+1938)
	a = m.M
	bg = 0
j:
	m.G0 = b + 64
	return bg
F:
	if i == 0 {
		goto bh
	}
	cF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[23])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	ih = *(*int32)(unsafe.Add(a, uint32(br)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ig, br, ih)
	a = m.M
	if az == 0 {
		goto bi
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		I = az
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
	I = az
G:
	il = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[25])))
	im = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if cK == 0 {
		goto bj
	}
	in = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, I, cJ)
	a = m.M
	s = in
bk:
	if s == 0 {
		bn = I
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	cN = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[23])))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[26])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bs, iq)
	a = m.M
	if aA == 0 {
		goto bl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		J = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cO + 1
	J = aA
I:
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iv = m.G32
	if iu == iv {
		goto bm
	}
	aB = J
	al = 0
	cV = b + 60
	cW = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	aC = Fn4495(m, aB, cV, cW)
	a = m.M
	if al == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aC == 0 {
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G32
	if iw == ix {
		goto bo
	}
	aD = s
	c5 = b + 60
	am = 0
	c6 = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	t = Fn4495(m, aD, c5, c6)
	a = m.M
	if am == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	an = 0
	bx = 206
	if t == an {
		G = an
		H = bx
		goto d
	}
	iy = m.G26
	if t == iy {
		goto M
	}
	iz = m.G14
	if t == iz {
		goto M
	}
	iA = m.G5
	if t != iA {
		goto bq
	}
M:
	iB = m.G26
	df = base.B2i32(t == iB)
br:
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if df == 0 {
		goto O
	}
	di = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[23])))
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[27])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aE == 0 {
		goto bs
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		j = aE
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj + 1
	j = aE
P:
	dm = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[23])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[26])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if aF == 0 {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dn {
		K = aF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dn + 1
	K = aF
Q:
	iM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iN = m.G32
	if iM == iN {
		goto bu
	}
	aG = K
	ao = 0
	du = b + 60
	dv = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	aH = Fn4495(m, aG, du, dv)
	a = m.M
	if ao == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto R
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if aH == 0 {
		bn = j
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = m.G32
	if iO == iP {
		goto bw
	}
	dE = b + 60
	aI = j
	ap = 0
	dF = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	u = Fn4495(m, aI, dE, dF)
	a = m.M
	if ap == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto T
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if u == 0 {
		goto r
	}
	iQ = m.G26
	if u == iQ {
		goto U
	}
	iR = m.G14
	if u == iR {
		goto U
	}
	iS = m.G5
	if u != iS {
		goto by
	}
U:
	iT = m.G26
	dN = base.B2i32(u == iT)
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto V
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if dN == 0 {
		goto O
	}
	dQ = 0
	dR = m.G26
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		bl = dQ
		bm = dR
		goto s
	}
	dT = m.G26
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	bl = dQ
	bm = dT
s:
	e = bl
	f = bm
	g = 0
a:
	hS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hS {
		goto W
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hT
	if hT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	if e == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if g == 0 {
		aa = f
		goto l
	}
	hW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hW {
		aa = f
		goto l
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hX
	if hX != 0 {
		aa = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aa = f
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bo == 0 {
		bg = aa
		goto j
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		bg = aa
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		bg = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bg = aa
	goto j
bA:
	ie = m.Env.PyObject_GetAttr(m, ay, cB)
	a = m.M
	i = ie
	goto F
bB:
	if ab == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
u:
	h8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[22])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if cC == 0 {
		goto bA
	}
	ia = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, ay, cB)
	a = m.M
	i = ia
	goto F
D:
	if l2 != 1 {
		goto bg
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cA {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	ay = bi
	goto u
E:
	h3 = m.G1
	h4 = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, bp, h3+78545)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h4 < 0 {
		goto bB
	}
	if l2 != 0 {
		ay = ab
		goto u
	}
	if ab != 0 {
		ay = ab
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 78545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 107136
	h5 = m.G16
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bh+106516, b+32)
	a = m.M
	goto e
bf:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cz + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	goto E
b:
	hR = m.G1
	Fn4497(m, hR+78517, r, hR+1938)
	a = m.M
	e = p
	f = 0
	g = q
	goto a
d:
	p = 0
	q = G
	r = H
	goto b
r:
	G = 0
	H = 206
	goto d
c:
	hQ = m.G1
	Fn4497(m, hQ+78517, o, hQ+1938)
	a = m.M
	e = l
	f = 0
	g = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	l = bc
	n = be
	o = bf
	goto c
h:
	hO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hO {
		l = ah
		n = aj
		o = ak
		goto c
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hP
	if hP != 0 {
		l = ah
		n = aj
		o = ak
		goto c
	}
	bc = ah
	bd = ai
	be = aj
	bf = ak
	goto g
X:
	hN = 0
	ah = hN
	ai = hL
	aj = hN
	ak = hM
	goto h
k:
	hL = bn
	hM = 206
	goto X
i:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		l = ad
		n = af
		o = ag
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK == 0 {
		bc = ad
		bd = ae
		be = af
		bf = ag
		goto g
	}
	l = ad
	n = af
	o = ag
	goto c
v:
	ad = 0
	ae = cv
	af = cw
	ag = cx
	goto i
n:
	cv = s
	cw = 0
	cx = 206
	goto v
f:
	hG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hG <= 1073741823 {
		goto bE
	}
	hH = 0
	l = hH
	n = hH
	o = Z
	goto c
bh:
	de = m.G1
	Fn4497(m, de+78517, 204, de+1938)
	a = m.M
	aa = 0
	goto l
bi:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bF
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cH, ij)
	a = m.M
	if ik == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cI = Fn4500(m, br)
	a = m.M
	if cI == 0 {
		goto r
	}
	I = cI
	goto G
bj:
	io = m.Env.PyObject_GetAttr(m, I, cJ)
	a = m.M
	s = io
	goto bk
bl:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bG
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, cP, is)
	a = m.M
	if it == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cQ = Fn4500(m, bs)
	a = m.M
	if cQ == 0 {
		goto n
	}
	J = cQ
	goto I
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cR + 1
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cS + 1
bI:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	aB = bt
	al = bu
	cV = b + 56
	cW = 2
	goto bn
bo:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1 + 1
bJ:
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c2 + 1
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aD = bv
	c5 = b + 56
	am = bw
	c6 = 2
	goto bp
bq:
	dd = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dd {
		df = dd
		goto br
	}
	Y = t
	Z = 206
	goto f
O:
	dU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[23])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[24])))
	iV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bE, iV)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dV {
		L = aJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV + 1
	L = aJ
aa:
	iZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[25])))
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if dZ == 0 {
		goto bM
	}
	i1 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, L, dY)
	a = m.M
	v = i1
bN:
	if v != 0 {
		goto bO
	}
	av = 0
	aw = L
	ax = 210
w:
	hE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hE <= 1073741823 {
		goto bP
	}
	l = av
	n = 0
	o = ax
	goto c
bs:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bQ
	}
	iE = m.G20
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, dk, iF)
	a = m.M
	if iG == 0 {
		G = an
		H = bx
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dl = Fn4500(m, by)
	a = m.M
	if dl == 0 {
		G = an
		H = bx
		goto d
	}
	j = dl
	goto P
bt:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bR
	}
	iJ = m.G20
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, do, iK)
	a = m.M
	if iL == 0 {
		bn = j
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dp = Fn4500(m, bz)
	a = m.M
	if dp == 0 {
		bn = j
		goto k
	}
	K = dp
	goto Q
bu:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq + 1
bS:
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dr + 1
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	aG = bA
	ao = bB
	du = b + 56
	dv = 2
	goto bv
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
bU:
	dB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dB + 1
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto ac
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	dE = b + 56
	aI = bC
	ap = bD
	dF = 2
	goto bx
by:
	dM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bz
	}
	Y = u
	Z = 206
	goto f
x:
	G = cu
	H = 210
	goto d
bL:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bW
	}
	iW = m.G20
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dW, iX)
	a = m.M
	if iY == 0 {
		cu = an
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dX = Fn4500(m, bE)
	a = m.M
	if dX == 0 {
		cu = an
		goto x
	}
	L = dX
	goto aa
bM:
	i2 = m.Env.PyObject_GetAttr(m, L, dY)
	a = m.M
	v = i2
	goto bN
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	d2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[23])))
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[28])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bF, i4)
	a = m.M
	if aK == 0 {
		goto bX
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		N = aK
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3 + 1
	N = aK
ae:
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i9 = m.G32
	if i8 == i9 {
		goto bY
	}
	aL = N
	aq = 0
	ea = b + 60
	eb = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	aM = Fn4495(m, aL, ea, eb)
	a = m.M
	if aq == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto af
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	if aM == 0 {
		goto z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jb = m.G32
	if ja == jb {
		goto b0
	}
	aN = v
	ek = b + 60
	ar = 0
	el = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	w = Fn4495(m, aN, ek, el)
	a = m.M
	if ar == 0 {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto A
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eo {
		goto ag
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep
	if ep != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto ah
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	bk = 0
	if w == bk {
		cu = bk
		goto x
	}
	jc = m.G26
	if w == jc {
		goto ai
	}
	jd = m.G14
	if w == jd {
		goto ai
	}
	je = m.G5
	if w != je {
		goto b2
	}
ai:
	jf = m.G26
	et = base.B2i32(w == jf)
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eu {
		goto aj
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ev
	if ev != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if et == 0 {
		goto ak
	}
	ew = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[23])))
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[27])))
	jh = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bK, jh)
	a = m.M
	if aO == 0 {
		goto b4
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ex {
		x = aO
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex + 1
	x = aO
al:
	eA = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[23])))
	bL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[28])))
	jm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jl, bL, jm)
	a = m.M
	if aP == 0 {
		goto b5
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		O = aP
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
	O = aP
am:
	jq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jr = m.G32
	if jq == jr {
		goto b6
	}
	aQ = O
	as = 0
	eI = b + 60
	eJ = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	aR = Fn4495(m, aQ, eI, eJ)
	a = m.M
	if as == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto an
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	if aR == 0 {
		goto C
	}
	js = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jt = m.G32
	if js == jt {
		goto b8
	}
	eS = b + 60
	aS = x
	bQ = 0
	eT = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	y = Fn4495(m, aS, eS, eT)
	a = m.M
	Fn4479(m, bQ)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto ao
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ap:
	if y != 0 {
		goto ca
	}
	G = 0
	H = 211
	goto d
z:
	cv = v
	cw = 0
	cx = 210
	goto v
bX:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto cb
	}
	i5 = m.G20
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, d4, i6)
	a = m.M
	if i7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	d5 = Fn4500(m, bF)
	a = m.M
	if d5 == 0 {
		goto z
	}
	N = d5
	goto ae
bY:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d6 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d6 + 1
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d7 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d7 + 1
cd:
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	aL = bG
	aq = bH
	ea = b + 56
	eb = 2
	goto bZ
b0:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eg + 1
ce:
	eh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eh {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eh + 1
cf:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	aN = bI
	ek = b + 56
	ar = bJ
	el = 2
	goto b1
b2:
	es = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= es {
		et = es
		goto b3
	}
	Y = w
	Z = 210
	goto f
ak:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[24])))
	Q = Fn4490(m, jz)
	a = m.M
	if Q == 0 {
		hD = bk
		goto as
	}
	jA = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[29])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if e7 == 0 {
		goto cg
	}
	jC = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, Q, e6)
	a = m.M
	z = jC
ch:
	if z != 0 {
		goto ci
	}
	hL = Q
	hM = 214
	goto X
at:
	G = bk
	H = 211
	goto d
b4:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cj
	}
	ji = m.G20
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, ey, jj)
	a = m.M
	if jk == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	ez = Fn4500(m, bK)
	a = m.M
	if ez == 0 {
		goto at
	}
	x = ez
	goto al
C:
	av = 0
	aw = x
	ax = 211
	goto w
b5:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto ck
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eC, jo)
	a = m.M
	if jp == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eD = Fn4500(m, bL)
	a = m.M
	if eD == 0 {
		goto C
	}
	O = eD
	goto am
b6:
	bM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eE {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eE + 1
cl:
	eF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eF {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eF + 1
cm:
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	aQ = bM
	as = bN
	eI = b + 56
	eJ = 2
	goto b7
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eO {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eO + 1
cn:
	eP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eP + 1
co:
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
	eS = b + 56
	aS = bO
	bQ = bP
	eT = 2
	goto b9
ca:
	ju = m.G26
	if y == ju {
		goto aw
	}
	jv = m.G14
	if y == jv {
		goto aw
	}
	jw = m.G5
	if y != jw {
		goto cp
	}
aw:
	jx = m.G26
	eZ = base.B2i32(y == jx)
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	if eZ == 0 {
		goto ak
	}
	e2 = 0
	e3 = m.G26
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		bl = e2
		bm = e3
		goto s
	}
	e5 = m.G26
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e = e2
	f = e5
	g = 0
	goto a
cp:
	eY = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto cq
	}
	Y = y
	Z = 211
	goto f
as:
	G = hD
	H = 214
	goto d
cg:
	jD = m.Env.PyObject_GetAttr(m, Q, e6)
	a = m.M
	z = jD
	goto ch
ci:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[28])))
	R = Fn4490(m, jF)
	a = m.M
	if R == 0 {
		goto az
	}
	jG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jH = m.G32
	if jG == jH {
		goto cr
	}
	aT = R
	fe = b + 60
	bT = 0
	ff = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	aU = Fn4495(m, aT, fe, ff)
	a = m.M
	Fn4479(m, bT)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if aU == 0 {
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jJ = m.G32
	if jI == jJ {
		goto ct
	}
	aV = z
	fm = b + 60
	bW = 0
	fn = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	A = Fn4495(m, aV, fm, fn)
	a = m.M
	Fn4479(m, bW)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	fq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fq {
		goto aC
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fr
	if fr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aC:
	bX = 0
	if A == bX {
		hD = bX
		goto as
	}
	jK = m.G26
	if A == jK {
		goto aD
	}
	jL = m.G14
	if A == jL {
		goto aD
	}
	jM = m.G5
	if A != jM {
		goto cv
	}
aD:
	jN = m.G26
	ft = base.B2i32(A == jN)
cw:
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	if ft == 0 {
		goto cx
	}
	fw = 0
	fx = m.G14
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < fy {
		bl = fw
		bm = fx
		goto s
	}
	fz = m.G14
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	e = fw
	f = fz
	g = 0
	goto a
az:
	cv = z
	cw = 0
	cx = 214
	goto v
cr:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fb {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fb + 1
cz:
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto aF
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fd
	if fd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	aT = bR
	fe = b + 56
	bT = bS
	ff = 2
	goto cs
ct:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi + 1
cA:
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
cB:
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	aV = bU
	fm = b + 56
	bW = bV
	fn = 2
	goto cu
cv:
	fs = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto cw
	}
	Y = A
	Z = 214
	goto f
cx:
	fA = 216
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[26])))
	S = Fn4490(m, jP)
	a = m.M
	if S == 0 {
		G = bX
		H = fA
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jR = m.G32
	if jQ == jR {
		goto cC
	}
	aW = S
	fF = b + 60
	b0 = 0
	fG = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	at = Fn4495(m, aW, fF, fG)
	a = m.M
	Fn4479(m, b0)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	b1 = 0
	if at == b1 {
		G = b1
		H = fA
		goto d
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[30])))
	c = Fn4607(m, at, jT)
	a = m.M
	if c != 0 {
		goto cE
	}
	Y = at
	Z = 216
	goto f
cC:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fB + 1
cF:
	fC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fC + 1
cG:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	aW = bY
	fF = b + 56
	b0 = bZ
	fG = 2
	goto cD
cE:
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	jU = m.G5
	if c != jU {
		goto cH
	}
	fL = m.G14
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = 0
	jV = m.G5
	if 1073741823 < fM {
		e = jV
		f = fL
		g = fN
		goto a
	}
	fO = m.G14
	*(*int32)(unsafe.Add(a, uint32(fO))) = fM + 1
	jW = m.G5
	e = jW
	f = fO
	g = fN
	goto a
cH:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[27])))
	B = Fn4490(m, jY)
	a = m.M
	if B == 0 {
		p = c
		q = b1
		r = 220
		goto b
	}
	fP = 220
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[26])))
	T = Fn4490(m, j0)
	a = m.M
	if T == 0 {
		ad = c
		ae = B
		af = 0
		ag = fP
		goto i
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cI
	}
	aX = T
	fU = b + 60
	b4 = 0
	fV = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	aY = Fn4495(m, aX, fU, fV)
	a = m.M
	Fn4479(m, b4)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if aY != 0 {
		goto cK
	}
	ad = c
	ae = B
	af = 0
	ag = fP
	goto i
cI:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fQ + 1
cL:
	fR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fR + 1
cM:
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	aX = b2
	fU = b + 56
	b4 = b3
	fV = 2
	goto cJ
cK:
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j4 = m.G32
	if j3 == j4 {
		goto cN
	}
	aZ = B
	b7 = 0
	f2 = b + 60
	f3 = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	C = Fn4495(m, aZ, f2, f3)
	a = m.M
	Fn4479(m, b7)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aN:
	f8 = 0
	if C != 0 {
		goto cP
	}
	p = c
	q = f8
	r = 220
	goto b
cN:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fY {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fY + 1
cQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fZ + 1
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	aZ = b5
	b7 = b6
	f2 = b + 56
	f3 = 2
	goto cO
cP:
	j5 = m.G26
	if C == j5 {
		goto aP
	}
	j6 = m.G14
	if C == j6 {
		goto aP
	}
	j7 = m.G5
	if C != j7 {
		goto cS
	}
aP:
	j8 = m.G26
	ga = base.B2i32(C == j8)
cT:
	gb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	if ga != 0 {
		goto aR
	}
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[27])))
	D = Fn4490(m, ka)
	a = m.M
	if D != 0 {
		goto cU
	}
	p = c
	q = f8
	r = 221
	goto b
cS:
	f9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= f9 {
		ga = f9
		goto cT
	}
	ah = c
	ai = C
	aj = 0
	ak = 220
	goto h
cV:
	gG = 224
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[28])))
	V = Fn4490(m, km)
	a = m.M
	if V == 0 {
		p = c
		q = gx
		r = gG
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ko = m.G32
	if kn == ko {
		goto cW
	}
	gL = b + 60
	cg = 0
	a3 = V
	gM = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	au = Fn4495(m, a3, gL, gM)
	a = m.M
	Fn4479(m, cg)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aS:
	if au != 0 {
		goto cY
	}
	p = c
	q = 0
	r = gG
	goto b
aR:
	gC = 0
	gD = m.G26
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		e = c
		f = gD
		g = gC
		goto a
	}
	gF = m.G26
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE + 1
	e = c
	f = gF
	g = gC
	goto a
cU:
	gd = 221
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[28])))
	U = Fn4490(m, kc)
	a = m.M
	if U == 0 {
		av = c
		aw = D
		ax = gd
		goto w
	}
	kd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ke = m.G32
	if kd == ke {
		goto cZ
	}
	a0 = U
	gi = b + 60
	ca = 0
	gj = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	a1 = Fn4495(m, a0, gi, gj)
	a = m.M
	Fn4479(m, ca)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	if a1 != 0 {
		goto c1
	}
	av = c
	aw = D
	ax = gd
	goto w
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ge {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ge + 1
c2:
	gf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gf {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gf + 1
c3:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	a0 = b8
	gi = b + 56
	ca = b9
	gj = 2
	goto c0
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kg = m.G32
	if kf == kg {
		goto c4
	}
	gr = b + 60
	cd = 0
	a2 = D
	gs = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	E = Fn4495(m, a2, gr, gs)
	a = m.M
	Fn4479(m, cd)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	gx = 0
	if E != 0 {
		goto c6
	}
	p = c
	q = gx
	r = 221
	goto b
c4:
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gm + 1
c7:
	gn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gn {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gn + 1
c8:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	gr = b + 56
	cd = cc
	a2 = cb
	gs = 2
	goto c5
c6:
	kh = m.G26
	if E == kh {
		goto aY
	}
	ki = m.G14
	if E == ki {
		goto aY
	}
	kj = m.G5
	if E != kj {
		goto c9
	}
aY:
	kk = m.G26
	gz = base.B2i32(E == kk)
da:
	gA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gA {
		goto aZ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gB
	if gB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aZ:
	if gz == 0 {
		goto cV
	}
	goto aR
c9:
	gy = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto da
	}
	ah = c
	ai = E
	aj = 0
	ak = 221
	goto h
cW:
	ce = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gH {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gH + 1
db:
	gI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gI {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gI + 1
dc:
	gJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	gL = b + 56
	cg = cf
	a3 = ce
	gM = 2
	goto cX
cY:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[30])))
	d = Fn4607(m, au, kq)
	a = m.M
	if d == 0 {
		ah = c
		ai = au
		aj = 0
		ak = 224
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gP {
		goto a1
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gQ
	if gQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a1:
	kr = m.G5
	if d != kr {
		goto dd
	}
	gR = m.G14
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ks = m.G5
	if 1073741823 < gS {
		e = c
		f = gR
		g = ks
		goto a
	}
	gT = m.G14
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	kt = m.G5
	e = c
	f = gT
	g = kt
	goto a
dd:
	gU = 227
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[27])))
	F = Fn4490(m, kv)
	a = m.M
	if F == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	gV = 228
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[26])))
	W = Fn4490(m, kx)
	a = m.M
	if W == 0 {
		ad = c
		ae = F
		af = d
		ag = gV
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kz = m.G32
	if ky == kz {
		goto de
	}
	a4 = W
	g0 = b + 60
	cj = 0
	g1 = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	a5 = Fn4495(m, a4, g0, g1)
	a = m.M
	Fn4479(m, cj)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a2:
	if a5 != 0 {
		goto dg
	}
	ad = c
	ae = F
	af = d
	ag = gV
	goto i
de:
	ch = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gW {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gW + 1
dh:
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
di:
	gY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gY {
		goto a3
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gZ
	if gZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	a4 = ch
	g0 = b + 56
	cj = ci
	g1 = 2
	goto df
dg:
	kA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kB = m.G32
	if kA == kB {
		goto dj
	}
	g8 = b + 60
	cm = 0
	a6 = F
	g9 = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	h = Fn4495(m, a6, g8, g9)
	a = m.M
	Fn4479(m, cm)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto a4
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	hc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	if h == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	kC = m.G26
	if h == kC {
		goto a6
	}
	kD = m.G14
	if h == kD {
		goto a6
	}
	kE = m.G5
	if h != kE {
		goto dl
	}
a6:
	kF = m.G26
	hf = base.B2i32(h == kF)
dm:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if hf != 0 {
		goto dn
	}
	if 1073741823 < ac {
		goto a7
	}
	hg = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a7:
	hh = 229
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[27])))
	k = Fn4490(m, kH)
	a = m.M
	if k == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[28])))
	X = Fn4490(m, kJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G32
	if kK == kL {
		goto do
	}
	a7 = X
	hm = b + 60
	cp = 0
	hn = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	a8 = Fn4495(m, a7, hm, hn)
	a = m.M
	Fn4479(m, cp)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ho {
		goto a9
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hp
	if hp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a9:
	if a8 == 0 {
		goto a8
	}
	kM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kN = m.G32
	if kM == kN {
		goto dq
	}
	a9 = k
	hu = b + 60
	cs = 0
	hv = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	P = Fn4495(m, a9, hu, hv)
	a = m.M
	Fn4479(m, cs)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ba:
	hy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bb:
	if P == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba <= 1073741823 {
		goto ds
	}
	e = c
	f = P
	g = d
	goto a
dj:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g4 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g4 + 1
dt:
	g5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < g5 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = g5 + 1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	g8 = b + 56
	cm = cl
	a6 = ck
	g9 = 2
	goto dk
dl:
	he = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= he {
		hf = he
		goto dm
	}
	ah = c
	ai = h
	aj = d
	ak = 227
	goto h
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if hA <= 1073741823 {
		goto dv
	}
	l = c
	n = d
	o = 230
	goto c
do:
	cn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
dw:
	hj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hj {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hj + 1
dx:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bd:
	a7 = cn
	hm = b + 56
	cp = co
	hn = 2
	goto dp
dn:
	if 1073741823 < ac {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	if ac == 1073741823 {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		e = c
		f = h
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = h
	g = d
	goto a
dq:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hq + 1
dy:
	hr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hr + 1
dz:
	hs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hs {
		goto be
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ht
	if ht != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	a9 = cq
	hu = b + 56
	cs = cr
	hv = 2
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(P))) = ba + 1
	if ba == 1073741823 {
		e = c
		f = P
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		e = c
		f = P
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = c
	f = P
	g = d
	goto a
dv:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	hC = 230
	if hB != 0 {
		l = c
		n = d
		o = hC
		goto c
	}
	bc = c
	bd = k
	be = d
	bf = hC
	goto g
bP:
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hF
	ct = 0
	if hF == ct {
		bc = av
		bd = aw
		be = ct
		bf = ax
		goto g
	}
	l = av
	n = ct
	o = ax
	goto c
bE:
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	bb = 0
	if hI == bb {
		bc = bb
		bd = Y
		be = bb
		bf = Z
		goto g
	}
	l = bb
	n = bb
	o = Z
	goto c
}
func Fn4621(m *base.Module) int32 {
	a := m.M
	var bY, b, az, c, Z, bZ, b0, b1, b2, aA, aa, b3, b4, b5, b6, aB int32
	var ab, b7, b8, b9, ca, aC, o, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aD, aE, as, co, cp, cq, aF, aG, at, cr, cs, ct int32
	var aH, d, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aI, ac, c5, c6, c7, c8, aJ, u, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, aK, P, dj, dk, dl, dm, dn int32
	var aL, ad, do, dp, dq, dr, aM, ae, ds, dt, du, dv, aN, af, dw, dx int32
	var dy, dz, aO, ag, dA, dB, dC, dD, aP, r, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, aQ, Q, dP, dQ, dR, dS, dT, aR, v, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, aS, ah, d4, d5, d6, d7, aT, s int32
	var d8, d9, ea, eb, aU, ec, ed, ee, ef, eg, eh, aV, g, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, aW, es, aX, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, aY, ai, eC, eD, eE, eF, aZ, aj, eG, eH, eI, eJ, a0 int32
	var ak, eK, eL, eM, eN, a1, al, eO, eP, eQ, eR, a2, am, eS, eT, eU int32
	var eV, a3, an, eW, eX, eY, eZ, a4, ao, e0, e1, e2, e3, a5, R, e4 int32
	var e5, e6, e7, e8, a6, G, e9, fa, fb, fc, fd, fe, a7, S, ff, fg int32
	var fh, fi, fj, a8, x, fk, fl, fm, fn, fo, fp, fq, fr, fs, a9, E int32
	var ft, fu, fv, fw, fx, fy, fz, ba, H, fA, fB, bb, fC, fD, fE, bc int32
	var T, fF, fG, fH, fI, fJ, bd, F, fK, fL, fM, fN, fO, fP, fQ, be int32
	var p, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bf, I int32
	var f4, f5, f6, f7, f8, f9, bg, y, ga, gb, gc, gd, ge, gf, gg, gh int32
	var bh, U, gi, gj, gk, gl, gm, bi, A, gn, gp, gq, gr, gs, gt, gu int32
	var gv, bj, J, gw, gx, gy, gz, gA, gB, bk, K, gC, gD, gE, gF, gG int32
	var gH, bl, w, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bm, h, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, bn, L, hd, he, hf, hg, hh, hi, bo, j, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bp int32
	var hA, hB, hC, bq, N, hD, hE, hF, hG, hH, br, B, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, bs, V, hQ, bt, hR, hS, hT, bu, ap, hU, hV, hW int32
	var hX, bv, C, hY, hZ, h0, h1, h2, h3, h4, h5, bw, e, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, au, is, it, iu, bx, l, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, iH, iI, by, iJ, iK, iL, bz, O, iM, iN, iO, iP int32
	var iQ, iR, bA, t, iS, iT, iU, iV, iW, iX, iY, bB, iZ, i0, i1, bC int32
	var q, i2, i3, i4, i5, bD, av, i6, i7, i8, i9, ja, jb, bE, W, jc int32
	var jd, je, jf, jg, bF, X, jh, ji, jj, jk, jl, bG, D, jm, jn, jo int32
	var jp, bH, jq, jr, js, bI, z, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var bJ, k, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, aw, jO int32
	var jP, jQ, jR, jS, jT, bK, i, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, bL, j4, j5, j6, bM, j7, j8, j9, ka, kb, kc, kd, bN, f, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, aq, kw, kx, ky, kz, kA, bO, Y, kB, kC, kD, kE, kF, bP, n int32
	var kG, kH, bQ, kI, kJ, kK, kL, kM, bR, kN, kO, kP, kQ, kR, bS, bT int32
	var bU, ax, bV, ay, bW, bX, ar int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ int64
	bY = m.G0
	b = bY - 672
	m.G0 = b
	az = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ar = az
		goto b
	}
	Z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kS
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	aA = Fn4660(m, b+520, b+528, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36]))) = aA
	if aA == 0 {
		goto a
	}
	aa = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b3
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kT
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[39])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	aB = Fn4660(m, b+512, b+528, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[41]))) = aB
	if aB == 0 {
		goto a
	}
	ab = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b7
	kU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kU
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	aC = Fn4660(m, b+504, b+528, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44]))) = aC
	if aC == 0 {
		goto a
	}
	o = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ck
	kV = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	aD = Fn4660(m, b+496, b+528, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = aD
	if aD == 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aE
	as = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	cq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	aF = Fn4660(m, b+488, b+528, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61]))) = aF
	if aF == aE {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aG
	at = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[33])))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[39])))
	ct = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[63])))
	aH = Fn4660(m, b+480, b+528, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[64]))) = aH
	if aH == aG {
		goto a
	}
	d = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cH
	kY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kY
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kZ
	aI = Fn4660(m, b+472, b+528, c4, c3, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c5
	k0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	aJ = Fn4660(m, b+464, b+528, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = de
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112])))
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	k1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k1
	aK = Fn4660(m, b+456, b+528, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115]))) = aK
	if aK == 0 {
		goto a
	}
	P = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dk
	k2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[119])))
	aL = Fn4660(m, b+448, b+528, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = do
	k3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k3
	dp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34])))
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	aM = Fn4660(m, b+440, b+528, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[124]))) = aM
	if aM == 0 {
		goto a
	}
	ae = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ds
	k4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k4
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	aN = Fn4660(m, b+432, b+528, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127]))) = aN
	if aN == 0 {
		goto a
	}
	af = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dw
	k5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k5
	dx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[34])))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[123])))
	aO = Fn4660(m, b+424, b+528, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[129]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dA
	k6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k6
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[33])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[34])))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[132])))
	aP = Fn4660(m, b+416, b+528, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[133]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k7
	aQ = Fn4660(m, b+408, b+528, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141]))) = aQ
	if aQ == 0 {
		goto a
	}
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dQ
	k8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k8
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	aR = Fn4660(m, b+400, b+528, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147]))) = aR
	if aR == 0 {
		goto a
	}
	v = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	k9 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	aS = Fn4660(m, b+392, b+528, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))) = aS
	if aS == 0 {
		goto a
	}
	ah = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d4
	la = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[33])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[156])))
	aT = Fn4660(m, b+384, b+528, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157]))) = aT
	if aT == 0 {
		goto a
	}
	s = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aU
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	lb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lb
	aV = Fn4660(m, b+376, b+528, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163]))) = aV
	if aV == 0 {
		goto a
	}
	g = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = er
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aW
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aW
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	aY = Fn4660(m, b+368, b+528, eB, eA, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176]))) = aY
	if aY == 0 {
		goto a
	}
	ai = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	ld = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ld
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	aZ = Fn4660(m, b+360, b+528, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[179]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eG
	le = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[181])))
	a0 = Fn4660(m, b+352, b+528, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[182]))) = a0
	if a0 == 0 {
		goto a
	}
	ak = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eK
	lf = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lf
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[184])))
	a1 = Fn4660(m, b+344, b+528, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[185]))) = a1
	if a1 == 0 {
		goto a
	}
	al = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eO
	lg = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lg
	eP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[33])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[34])))
	eR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[187])))
	a2 = Fn4660(m, b+336, b+528, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[188]))) = a2
	if a2 == 0 {
		goto a
	}
	am = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eS
	lh = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[190])))
	a3 = Fn4660(m, b+328, b+528, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[191]))) = a3
	if a3 == 0 {
		goto a
	}
	an = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eW
	li = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = li
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[34])))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[193])))
	a4 = Fn4660(m, b+320, b+528, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[194]))) = a4
	if a4 == 0 {
		goto a
	}
	ao = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e0
	lj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lj
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[33])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[34])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[196])))
	a5 = Fn4660(m, b+312, b+528, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[197]))) = a5
	if a5 == 0 {
		goto a
	}
	R = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e5
	lk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[33])))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[201])))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[202])))
	a6 = Fn4660(m, b+304, b+528, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fb
	ll = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ll
	fc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	a7 = Fn4660(m, b+296, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209]))) = a7
	if a7 == 0 {
		goto a
	}
	S = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	lm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lm
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[33])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[212])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[213])))
	a8 = Fn4660(m, b+288, b+528, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[214]))) = a8
	if a8 == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fp
	ln = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ln
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	a9 = Fn4660(m, b+280, b+528, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fw
	lo = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lo
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33])))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	ba = Fn4660(m, b+272, b+528, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fB
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	lp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lp
	fC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[33])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[233])))
	bc = Fn4660(m, b+264, b+528, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[234]))) = bc
	if bc == 0 {
		goto a
	}
	T = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fG
	lq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lq
	fH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[33])))
	fI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236])))
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[237])))
	bd = Fn4660(m, b+256, b+528, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[238]))) = bd
	if bd == 0 {
		goto a
	}
	F = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fN
	lr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lr
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242])))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[243])))
	be = Fn4660(m, b+248, b+528, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[244]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f0
	ls = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ls
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[253])))
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[254])))
	bf = Fn4660(m, b+240, b+528, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[255]))) = bf
	if bf == 0 {
		goto a
	}
	I = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	lt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[259])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[260])))
	bg = Fn4660(m, b+232, b+528, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261]))) = bg
	if bg == 0 {
		goto a
	}
	y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gd
	lu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lu
	ge = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ge
	lv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lv
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[267])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	bh = Fn4660(m, b+224, b+528, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269]))) = bh
	if bh == 0 {
		goto a
	}
	U = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gj
	lw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lw
	gk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[33])))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[271])))
	gm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[272])))
	bi = Fn4660(m, b+216, b+528, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[273]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gs
	lx = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lx
	gt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[275])))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[276])))
	bj = Fn4660(m, b+208, b+528, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[277]))) = bj
	if bj == 0 {
		goto a
	}
	J = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gy
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ly
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[281])))
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[282])))
	bk = Fn4660(m, b+200, b+528, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[283]))) = bk
	if bk == 0 {
		goto a
	}
	K = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gE
	lz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lz
	gF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	gG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[286])))
	gH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[287])))
	bl = Fn4660(m, b+192, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[288]))) = bl
	if bl == 0 {
		goto a
	}
	w = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[292])))
	lA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lA
	bm = Fn4660(m, b+184, b+528, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[294]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g5
	lB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lB
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	lC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lC
	bn = Fn4660(m, b+176, b+528, hc, hb, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309]))) = bn
	if bn == 0 {
		goto a
	}
	L = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hf
	lD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lD
	hg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[33])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311])))
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[312])))
	bo = Fn4660(m, b+168, b+528, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hz
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	lE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lE
	bq = Fn4660(m, b+160, b+528, hC, hB, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[325]))) = bq
	if bq == 0 {
		goto a
	}
	N = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hE
	lF = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	hF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	hG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[327])))
	hH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[328])))
	br = Fn4660(m, b+152, b+528, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[329]))) = br
	if br == 0 {
		goto a
	}
	B = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hM
	lH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[332])))
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[333])))
	bs = Fn4660(m, b+144, b+528, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[334]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hQ
	bt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bt
	lI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lI
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[336])))
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[337])))
	bu = Fn4660(m, b+136, b+528, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[338]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hU
	lJ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lJ
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[33])))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[340])))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[341])))
	bv = Fn4660(m, b+128, b+528, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[342]))) = bv
	if bv == 0 {
		goto a
	}
	C = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h2
	lK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[344])))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[345])))
	bw = Fn4660(m, b+120, b+528, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[346]))) = bw
	if bw == 0 {
		goto a
	}
	e = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ir
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = lL
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = au
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	lM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	bx = Fn4660(m, b+112, b+528, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359]))) = bx
	if bx == 0 {
		goto a
	}
	l = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iI
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = by
	lN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lN
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[361])))
	iL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[362])))
	bz = Fn4660(m, b+104, b+528, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[363]))) = bz
	if bz == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iO
	lO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[365])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[366])))
	bA = Fn4660(m, b+96, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[367]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iY
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bB
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[371])))
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[372])))
	lP = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lP
	bC = Fn4660(m, b+88, b+528, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[374]))) = bC
	if bC == 0 {
		goto a
	}
	q = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i5
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bD
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = av
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	i7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i8
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lQ
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	ja = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[378])))
	jb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[379])))
	bE = Fn4660(m, b+80, b+528, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[380]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jd
	lR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lR
	je = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	jf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[382])))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[383])))
	bF = Fn4660(m, b+72, b+528, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[384]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ji
	lS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	jj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[386])))
	jl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[387])))
	bG = Fn4660(m, b+64, b+528, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[388]))) = bG
	if bG == 0 {
		goto a
	}
	D = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lT
	jq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	jr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[391])))
	js = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[392])))
	bI = Fn4660(m, b+56, b+528, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[393]))) = bI
	if bI == 0 {
		goto a
	}
	z = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jy
	lU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lU
	jz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	jA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[395])))
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[396])))
	bJ = Fn4660(m, b+48, b+528, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[397]))) = bJ
	if bJ == 0 {
		goto a
	}
	k = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jN
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aw
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[406])))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[407])))
	lV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lV
	bK = Fn4660(m, b+40, b+528, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[409]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = j3
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bL
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = j6
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bM
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bL
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[415])))
	kc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[416])))
	kd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	lW = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lW
	bN = Fn4660(m, b+32, b+528, kd, kc, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[418]))) = bN
	if bN == 0 {
		goto a
	}
	f = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kv
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aq
	kw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[429])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[430])))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	lX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lX
	bO = Fn4660(m, b+24, b+528, kA, kz, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[432]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kC
	lY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lY
	kD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	kE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[435])))
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[436])))
	bP = Fn4660(m, b+16, b+528, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[437]))) = bP
	if bP == 0 {
		goto a
	}
	n = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kH
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bQ
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kM
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bQ
	kN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kO
	lZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lZ
	kP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[440])))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[441])))
	bS = Fn4660(m, b+8, b+528, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[442]))) = bS
	if bS == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		ar = 0
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	ax = 0
	if bU == ax {
		bX = ax
		goto c
	}
	ar = ax
b:
	m.G0 = b + 672
	return ar
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bX
	goto b
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		ar = az
		goto b
	}
	ay = -1
	bW = bV + ay
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		ar = ay
		goto b
	}
	bX = ay
	goto c
}
func Fn5056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k4, b, fa, k5, dR, dS, fb, k6, k7, fc, k8, fd, k9, fe, dT, la int32
	var cH, lb, lc, ld, cI, ff, fg, dU, fh, le, fi, lf, fj, I, fk, h int32
	var lg, dV, lh, bp, fl, cJ, li, lj, lk, cK, fm, fn, fo, fp, ll, lm int32
	var ln, fq, J, lo, lp, dW, dX, fr, fs, ft, fu, fv, aG, bq, fw, fx int32
	var c, fy, fz, fA, fB, dY, fC, fD, lq, lr, ls, fE, lt, fF, fG, fH int32
	var lu, fI, lv, fJ, lw, lx, aa, fK, fL, fM, fN, ly, fO, lz, fP, lA int32
	var lB, p, lC, fQ, lD, fR, dZ, lE, lF, d0, fS, lG, lH, lI, lJ, fT int32
	var fU, cL, fV, fW, fX, fY, d, lK, fZ, lL, f0, lM, lN, K, lO, f1 int32
	var lP, f2, lQ, lR, f, T, f3, f4, lS, f5, lT, f6, lU, lV, L, f7 int32
	var lW, d1, lX, br, f8, f9, lY, lZ, l4, ga, N, l5, gb, l6, gc, l7 int32
	var l8, ab, gd, cM, ge, gf, gg, d2, gh, gi, gj, gk, gl, l9, d3, ma int32
	var bs, gm, gn, mb, mc, md, gp, ac, gq, gr, gs, bt, gt, gu, d4, me int32
	var d5, bu, gv, gw, l, mf, gx, mg, d6, mh, bv, gy, gz, mi, mj, mk int32
	var gA, ad, gB, gC, gD, ml, gE, mm, gF, mn, mo, t, gG, cN, gH, mp int32
	var gI, gJ, bw, mq, mr, gK, gL, gM, gN, ae, gO, ms, bx, mt, mu, mv int32
	var mw, mx, w, gP, gQ, gR, gS, my, mz, d7, by, cO, gT, d8, gU, gV int32
	var d9, mA, mB, x, gW, gX, gY, mC, mD, mE, mF, gZ, g0, g1, g2, g3 int32
	var g4, g5, O, g6, mG, ea, mH, bz, g7, g8, mI, mJ, mK, g9, u, mL int32
	var ha, hb, hc, hd, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, U, bA int32
	var he, mW, hf, mX, hg, mY, mZ, aH, m0, m1, eb, ec, hh, hi, hj, hk int32
	var hl, bB, hm, aI, hn, q, ho, hp, hq, hr, hs, ht, hu, hv, hw, m2 int32
	var m3, hx, hy, hz, hA, cP, m4, hB, m5, ed, cQ, cR, cS, hC, bC, n int32
	var cT, af, ag, m6, m7, hD, m8, ee, hE, ef, hF, eg, hG, eh, hH, hI int32
	var m9, na, nb, hJ, hK, hL, hM, y, hN, hO, hP, P, hQ, hR, nc, ei int32
	var nd, ej, hS, hT, cU, ek, el, em, en, eo, g, ne, hU, nf, hV, ng int32
	var nh, j, hW, ni, nj, nk, nl, hX, hY, cV, hZ, ah, h0, V, bD, h1 int32
	var h2, bE, h3, ep, cW, e, h4, nm, nn, eq, bF, h5, h6, h7, h8, h9 int32
	var no, ia, np, ib, nq, ic, nr, ns, ai, cX, id, nt, nu, bG, ie, ig int32
	var ih, ii, nv, nw, z, ij, ik, il, im, nx, ny, nz, nA, in, io, ip int32
	var iq, ir, is, it, er, iu, iv, iw, nB, ix, nC, iy, nD, nE, r, nF int32
	var iz, iA, nG, iB, nH, iC, nI, nJ, aj, iD, nK, nL, iE, iF, iG, iH int32
	var iI, i, iJ, iK, nM, nN, bH, iL, iM, iN, iO, nO, nP, cY, nQ, cZ int32
	var nR, nS, c0, bI, iP, es, nT, nU, nV, Q, R, o, et, iQ, iR, nW int32
	var iS, c1, eu, W, iT, X, nX, k, iU, iV, nY, nZ, iW, iX, c2, iY int32
	var n0, iZ, ev, i0, i1, bJ, n1, n2, n3, n4, ew, i2, i3, n5, n6, n7 int32
	var c3, i4, ex, i5, i6, i7, ey, bK, bL, i8, i9, s, ja, jb, n8, ez int32
	var ak, bM, jc, n9, oa, jd, je, jf, jg, jh, v, al, ji, jj, jk, jl int32
	var ob, eA, jm, oc, od, c4, jn, oe, of, eB, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, og, jx, oh, jy, oi, oj, c5, Y, jz, ok, jA, jB, bN int32
	var jC, jD, jE, jF, jG, jH, ol, jI, jJ, om, on, oo, jK, c6, jL, aJ int32
	var aK, bO, aL, aM, aN, bP, jM, eC, eD, eE, eF, jN, jO, jP, jQ, jR int32
	var eG, eH, eI, eJ, eK, bQ, bR, bS, bT, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, c7, c8, c9, aO, j2, j3, j4, j5, Z, am, an, ao, ap int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, kv, kw, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, kx, ky, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, kz, kA, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, kB, kC, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, aq, ce, kD, kE, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, kF, kG, ar, as, at, au, av, aw, ax, ay int32
	var az, kH, kI, A, B, C, D, E, F, G, H, dK, kJ, kK, eW, dL int32
	var dM, dN, dO, eX, eY, eZ, e0, e1, kL, cp, cq, cr, cs, ct, cu, cv int32
	var cw, kM, e2, e3, e4, e5, e6, e7, e8, e9, cx, cy, cz, cA, cB, cC int32
	var cD, cE, kN, kO, aA, aB, S, aC, aD, aE, aF, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, dP, kZ, k0, dQ, k1, k2, cF, cG int32
	var op, k3 int64
	_, _, _, _, _, _, _ = ld, lk, mq, mB, n4, n7, oo
	k4 = m.G0
	b = k4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k5
	op = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	if l3 == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dR < 0 {
		goto w
	}
	if dR == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ + 25311
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ + 107136
	li = m.G16
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, cJ+106516, b+48)
	a = m.M
k:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cK == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
x:
	fo = m.G1
	Fn4659(m, fo+25284, 1577, fo+1823)
	a = m.M
	cF = 0
	cG = b
l:
	m.G0 = cG + 128
	return cF
m:
	if aD == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aB == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aE == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if dP == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+108))
	if dQ == 0 {
		cF = aA
		cG = S
		goto l
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		cF = aA
		cG = S
		goto l
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		cF = aA
		cG = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	cF = aA
	cG = S
	goto l
E:
	kN = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kN {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kO
	if kO != 0 {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	aA = cy
	aB = cz
	S = cA
	aC = cB
	aD = cC
	aE = cD
	aF = cE
	goto m
ab:
	if e2 == 0 {
		aA = e3
		aB = e4
		S = e5
		aC = e6
		aD = e7
		aE = e8
		aF = e9
		goto m
	}
	cx = e2
	cy = e3
	cz = e4
	cA = e5
	cB = e6
	cC = e7
	cD = e8
	cE = e9
	goto E
c:
	kM = m.G1
	Fn4659(m, kM+25284, cv, kM+1823)
	a = m.M
	e2 = cp
	e3 = 0
	e4 = cq
	e5 = cr
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cw
	goto ab
F:
	kL = 0
	cp = eX
	cq = eY
	cr = b
	cs = kL
	ct = eZ
	cu = e0
	cv = e1
	cw = kL
	goto c
n:
	eX = dL
	eY = dM
	eZ = dN
	e0 = 0
	e1 = dO
	goto F
ac:
	eW = 0
	dL = eW
	dM = eW
	dN = eW
	dO = 1581
	goto n
G:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lp = m.G32
	if lo == lp {
		goto bv
	}
	fv = b + 116
	aG = 0
	bq = J
	fw = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	fx = 0
	c = Fn4655(m, bq, fv, fw, fx)
	a = m.M
	if aG == fx {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	dY = 0
	if c != 0 {
		goto bx
	}
	fC = 0
	dL = fC
	dM = dY
	dN = fC
	dO = 1581
	goto n
by:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto bz
	}
	ll = m.G20
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fp, lm)
	a = m.M
	if ln == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	fq = Fn4666(m, dV)
	a = m.M
	if fq == 0 {
		goto ac
	}
	J = fq
	goto G
I:
	fk = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[445])))
	dV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[435])))
	lh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lg, dV, lh)
	a = m.M
	if bp == 0 {
		goto by
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		J = bp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	J = bp
	goto G
Z:
	if l2 != 1 {
		goto bu
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fh {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fh + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	le = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fi {
		goto bB
	}
	lf = m.G14
	*(*int32)(unsafe.Add(a, uint32(lf))) = fi + 1
bB:
	fj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fj
	I = fj
	goto I
w:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cI == 0 {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fg
	if fg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
aa:
	k6 = m.G1
	k7 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, l2, dR, k6+25311)
	a = m.M
	if k7 < 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fc != 0 {
		dT = fc
		goto bC
	}
	k8 = m.G14
	fd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fd {
		goto bD
	}
	k9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k9))) = fd + 1
bD:
	fe = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fe
	dT = fe
bC:
	if l2 != 0 {
		I = dT
		goto I
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if la != 0 {
		I = dT
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH + 25311
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH + 107136
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, cH+106516, b+80)
	a = m.M
	goto w
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fb + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aa
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fr + 1
bF:
	fs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fs + 1
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	fv = b + 112
	aG = dX
	bq = dW
	fw = 2
	goto bw
bx:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
bH:
	lq = m.G5
	lr = m.G14
	ls = m.G26
	fE = base.B2i32(I == ls) | (base.B2i32(I == lr) | base.B2i32(I == lq))
	if fE != 1 {
		goto bI
	}
	lt = m.G26
	fH = base.B2i32(I == lt)
bJ:
	if fH == 0 {
		d = c
		goto d
	}
	lu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[117])))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fJ == 0 {
		goto bK
	}
	lw = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, h, fI)
	a = m.M
	aa = lw
bL:
	if aa != 0 {
		goto bM
	}
	kJ = dY
	kK = 1583
bN:
	dL = c
	dM = kJ
	dN = c
	dO = kK
	goto n
bI:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fF <= fG {
		fH = fG
		goto bJ
	}
	eX = c
	eY = 0
	eZ = c
	e0 = fF
	e1 = 1583
	goto F
o:
	eX = c
	eY = f
	eZ = d
	e0 = 0
	e1 = dK
	goto F
a:
	cp = A
	cq = F
	cr = B
	cs = H
	ct = C
	cu = D
	cv = E
	cw = G
	goto c
p:
	if az == 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto a
J:
	kF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kF {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kG
	if kG != 0 {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
	aw = cl
	ax = cm
	ay = cn
	az = co
	goto p
q:
	if aq == 0 {
		goto K
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kD {
		goto K
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kE
	if kE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	if ca == 0 {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = cb
		ax = cc
		ay = cd
		az = ce
		goto p
	}
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	cm = cc
	cn = cd
	co = ce
	goto J
af:
	kB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kB {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = kC
	if kC != 0 {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	b5 = dy
	b6 = dz
	b7 = dA
	b8 = dB
	b9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	aq = dI
	ce = dJ
	goto q
e:
	if bm == 0 {
		b5 = bd
		b6 = be
		b7 = bf
		b8 = bg
		b9 = bh
		ca = bi
		cb = bj
		cc = bk
		cd = bl
		aq = bn
		ce = bo
		goto q
	}
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
	dE = bj
	dF = bk
	dG = bl
	dH = bm
	dI = bn
	dJ = bo
	goto af
ag:
	kz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kz {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kA
	if kA != 0 {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	bd = c
	be = b
	bf = do
	bg = dp
	bh = dq
	bi = dr
	bj = ds
	bk = dt
	bl = du
	bm = dv
	bn = dw
	bo = dx
	goto e
r:
	if bU == 0 {
		bd = c
		be = b
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b4
		goto e
	}
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
	dv = b2
	dw = b3
	dx = b4
	goto ag
s:
	kx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kx {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ky
	if ky != 0 {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bU = a2
	bV = a3
	bW = a4
	bX = a5
	bY = a6
	bZ = a7
	b0 = a8
	b1 = a9
	b2 = ba
	b3 = bb
	b4 = bc
	goto r
f:
	if aP == 0 {
		bU = aQ
		bV = aR
		bW = aS
		bX = aT
		bY = aU
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = aY
		b3 = aZ
		b4 = a0
		goto r
	}
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
	a8 = aW
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	goto s
ah:
	kv = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kv {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kw
	if kw != 0 {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aP = db
	aQ = dc
	aR = dd
	aS = de
	aT = df
	aU = dg
	aV = dh
	aW = di
	aX = dj
	aY = dk
	aZ = dl
	a0 = dm
	goto f
L:
	eV = 0
	da = eL
	db = eM
	dc = eN
	dd = eO
	de = eP
	df = eQ
	dg = eV
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eV
	goto ah
ai:
	eL = km
	eM = kn
	eN = ko
	eO = kp
	eP = kq
	eQ = kr
	eR = ks
	eS = kt
	eT = ku
	eU = 0
	goto L
aj:
	km = ke
	kn = kf
	ko = 0
	kp = kg
	kq = kh
	kr = ki
	ks = kj
	kt = kk
	ku = kl
	goto ai
ak:
	kd = 0
	ke = j7
	kf = kd
	kg = j8
	kh = j9
	ki = ka
	kj = kb
	kk = kc
	kl = kd
	goto aj
b:
	j6 = 0
	j7 = am
	j8 = an
	j9 = j6
	ka = ao
	kb = ap
	kc = j6
	goto ak
d:
	lK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[315])))
	lL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if f0 == 0 {
		goto bO
	}
	lM = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, h, fZ)
	a = m.M
	K = lM
bP:
	if K != 0 {
		goto bQ
	}
	dL = c
	dM = dY
	dN = d
	dO = 1585
	goto n
bK:
	lx = m.Env.PyObject_GetAttr(m, h, fI)
	a = m.M
	aa = lx
	goto bL
bM:
	fK = 0
	fL = Fn4941(m, c, aa)
	a = m.M
	if !(fK <= fL) {
		am = aa
		an = c
		ao = 1583
		ap = fK
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fM {
		goto al
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fN
	if fN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if fL == 0 {
		d = c
		goto d
	}
	ly = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[446])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fP == 0 {
		goto bR
	}
	lA = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	p = lA
bS:
	if p != 0 {
		goto bT
	}
	kJ = 0
	kK = 1584
	goto bN
bR:
	lB = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	p = lB
	goto bS
bT:
	lC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[447])))
	lD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lD)+64))
	if fR == 0 {
		goto bU
	}
	dZ = 1584
	lE = m.G1
	lF = m.Env.Py_EnterRecursiveCall(m, lE+14034)
	a = m.M
	if lF == 0 {
		goto bV
	}
	am = p
	an = c
	ao = dZ
	ap = 0
	goto b
am:
	fV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		d = cL
		goto d
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		d = cL
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = cL
	goto d
bU:
	fT = 0
	fU = m.Env.PyObject_Call(m, p, fQ, fT)
	a = m.M
	if fU != 0 {
		cL = fU
		goto am
	}
	am = p
	an = c
	ao = 1584
	ap = fT
	goto b
bV:
	d0 = 0
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, p, fQ, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		cL = fS
		goto am
	}
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG != 0 {
		am = p
		an = c
		ao = dZ
		ap = d0
		goto b
	}
	lH = m.G1
	lI = m.G24
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+53068)
	a = m.M
	am = p
	an = c
	ao = dZ
	ap = d0
	goto b
bO:
	lN = m.Env.PyObject_GetAttr(m, h, fZ)
	a = m.M
	K = lN
	goto bP
bQ:
	lO = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[321])))
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f2 == 0 {
		goto bW
	}
	lQ = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, K, f1)
	a = m.M
	f = lQ
bX:
	if f != 0 {
		goto bY
	}
	T = 0
	dn = K
	do = d
	dp = T
	dq = 1585
	dr = T
	ds = T
	dt = T
	du = T
	dv = T
	dw = T
	dx = T
	goto ag
bW:
	lR = m.Env.PyObject_GetAttr(m, K, f1)
	a = m.M
	f = lR
	goto bX
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	lS = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[315])))
	lT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if f6 == 0 {
		goto bZ
	}
	lU = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, h, f5)
	a = m.M
	L = lU
b0:
	if L != 0 {
		goto b1
	}
	dK = 1586
	goto o
bZ:
	lV = m.Env.PyObject_GetAttr(m, h, f5)
	a = m.M
	L = lV
	goto b0
b1:
	f7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[445])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[448])))
	lX = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d1, lX)
	a = m.M
	if br == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		N = br
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f8 + 1
	N = br
ap:
	l5 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[449])))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gc == 0 {
		goto b3
	}
	l7 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ab = l7
b4:
	gd = 1586
	if ab != 0 {
		goto b5
	}
	cM = 0
	km = L
	kn = cM
	ko = N
	kp = d
	kq = cM
	kr = gd
	ks = f
	kt = cM
	ku = cM
	goto ai
aq:
	am = L
	an = d
	ao = 1586
	ap = f
	goto b
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	lY = m.G20
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, f9, lZ)
	a = m.M
	if l4 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn4666(m, d1)
	a = m.M
	if ga == 0 {
		goto aq
	}
	N = ga
	goto ap
b3:
	l8 = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ab = l8
	goto b4
b5:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	gg = m.Env.PyObject_IsInstance(m, L, ab)
	a = m.M
	if gg == -1 {
		d2 = 0
		ke = L
		kf = ab
		kg = d
		kh = d2
		ki = gd
		kj = f
		kk = d2
		kl = d2
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto as
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto at
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	if gg != 0 {
		goto au
	}
	gl = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[445])))
	d3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[450])))
	ma = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, l9, d3, ma)
	a = m.M
	if bs == 0 {
		goto b7
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		ac = bs
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm + 1
	ac = bs
av:
	gq = m.Env.PyObject_IsInstance(m, f, ac)
	a = m.M
	if gq != -1 {
		goto b8
	}
	j4 = ac
	j5 = 1586
b9:
	Z = 0
	a1 = j4
	a2 = Z
	a3 = d
	a4 = Z
	a5 = j5
	a6 = Z
	a7 = f
	a8 = Z
	a9 = Z
	ba = Z
	bb = Z
	bc = Z
	goto s
aw:
	dK = 1587
	goto o
ca:
	bu = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bu != 0 {
		goto cb
	}
	dK = 1590
	goto o
au:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto cc
	}
	dK = 1589
	goto o
b7:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cd
	}
	mb = m.G20
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gn, mc)
	a = m.M
	if md == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	gp = Fn4666(m, d3)
	a = m.M
	if gp == 0 {
		goto aw
	}
	ac = gp
	goto av
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	if gq == 0 {
		goto ca
	}
	goto au
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = c
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gu + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = d
	d4 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d4 == 0 {
		j4 = bt
		j5 = 1589
		goto b9
	}
	me = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(me))) = bt
	d5 = 0
	cx = c
	cy = d4
	cz = f
	cA = b
	cB = d5
	cC = d
	cD = d5
	cE = d5
	goto E
cb:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = d
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		am = bu
		an = d
		ao = 1590
		ap = f
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mf))) = bu
	gx = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[445])))
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[451])))
	mh = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mg, d6, mh)
	a = m.M
	if bv == 0 {
		goto ci
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		ad = bv
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gy + 1
	ad = bv
ay:
	gB = m.Env.PyObject_IsInstance(m, f, ad)
	a = m.M
	if gB != -1 {
		goto cj
	}
	c7 = ad
	c8 = 1591
	c9 = 0
M:
	aO = 0
	a1 = c7
	a2 = aO
	a3 = d
	a4 = l
	a5 = c8
	a6 = aO
	a7 = f
	a8 = aO
	a9 = aO
	ba = aO
	bb = aO
	bc = c9
	goto s
az:
	j3 = 0
	cp = c
	cq = f
	cr = b
	cs = j3
	ct = d
	cu = l
	cv = j2
	cw = j3
	goto c
aA:
	j2 = 1591
	goto az
ci:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto ck
	}
	mi = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gz, mj)
	a = m.M
	if mk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gA = Fn4666(m, d6)
	a = m.M
	if gA == 0 {
		goto aA
	}
	ad = gA
	goto ay
cj:
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if gB == 0 {
		g = l
		goto aC
	}
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[368])))
	mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto cl
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, f, gE)
	a = m.M
	t = mn
cm:
	if t != 0 {
		goto cn
	}
	j2 = 1592
	goto az
aD:
	cx = c
	cy = l
	cz = f
	cA = b
	cB = 0
	cC = d
	cD = l
	cE = 0
	goto E
aE:
	j1 = 0
	aP = jT
	aQ = jU
	aR = d
	aS = jV
	aT = jW
	aU = j1
	aV = f
	aW = jX
	aX = jY
	aY = jZ
	aZ = j0
	a0 = j1
	goto f
g:
	Fn4616(m, bQ)
	a = m.M
	jS = 0
	jT = O
	jU = jS
	jV = l
	jW = bR
	jX = g5
	jY = jS
	jZ = bS
	j0 = bT
	goto aE
N:
	eK = 0
	bQ = eK
	bR = eJ
	bS = eK
	bT = eK
	goto g
aF:
	eJ = 1596
	goto N
aG:
	cp = c
	cq = f
	cr = b
	cs = hW
	ct = d
	cu = g
	cv = 1598
	cw = 0
	goto c
O:
	cp = c
	cq = f
	cr = b
	cs = eH
	ct = d
	cu = g
	cv = eI
	cw = e
	goto c
aH:
	eG = 0
	a1 = jN
	a2 = eG
	a3 = d
	a4 = g
	a5 = jO
	a6 = jP
	a7 = f
	a8 = e
	a9 = jQ
	ba = eG
	bb = eG
	bc = jR
	goto s
P:
	jN = eC
	jO = eD
	jP = 0
	jQ = eE
	jR = eF
	goto aH
h:
	Fn4616(m, bO)
	a = m.M
	Fn4616(m, bP)
	a = m.M
	jM = 1607
	if aJ == 0 {
		aP = o
		aQ = aK
		aR = d
		aS = g
		aT = jM
		aU = Q
		aV = f
		aW = e
		aX = i
		aY = aL
		aZ = aM
		a0 = aN
		goto f
	}
	da = aJ
	db = o
	dc = aK
	dd = d
	de = g
	df = jM
	dg = Q
	dh = f
	di = e
	dj = i
	dk = aL
	dl = aM
	dm = aN
	goto ah
t:
	jL = 0
	aJ = k
	aK = jL
	bO = W
	aL = g
	aM = jL
	aN = c6
	bP = X
	goto h
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	ol = Fn4931(m)
	a = m.M
	if ol != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jI = m.G1
	if ak != 0 {
		goto cp
	}
	jJ = 29060
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI + jJ
	om = m.G34
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jI+55638, b+32)
	a = m.M
co:
	jK = 0
	aJ = jK
	aK = jK
	bO = W
	aL = g
	aM = ak
	aN = 0
	bP = X
	goto h
aK:
	e2 = c
	e3 = jD
	e4 = f
	e5 = b
	e6 = jE
	e7 = d
	e8 = g
	e9 = e
	goto ab
i:
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jC + 1
cr:
	jD = g
	jE = bN
	goto aK
aL:
	nB = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[117])))
	nC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if iy == 0 {
		goto cs
	}
	nD = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, h, ix)
	a = m.M
	r = nD
ct:
	if r != 0 {
		goto cu
	}
	eH = eq
	eI = 1602
	goto O
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto aN
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	if iu != 0 {
		goto aL
	}
	bN = 0
	goto i
aO:
	er = 0
	jT = ip
	jU = er
	jV = iq
	jW = ir
	jX = is
	jY = it
	jZ = er
	j0 = er
	goto aE
aC:
	ne = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[422])))
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hV == 0 {
		goto cv
	}
	ng = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, h, hU)
	a = m.M
	j = ng
cw:
	hW = 0
	if j == hW {
		goto aG
	}
	ni = m.G26
	if j == ni {
		goto aP
	}
	nj = m.G14
	if j == nj {
		goto aP
	}
	nk = m.G5
	if j != nk {
		goto cx
	}
aP:
	nl = m.G26
	hZ = base.B2i32(j == nl)
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if hZ != 0 {
		goto cz
	}
	if 1073741823 < ah {
		goto aQ
	}
	h0 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD <= 1073741823 {
		goto cA
	}
	e = V
j:
	h4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	eq = 0
	bF = m.Env.PyObject_VectorcallMethod(m, nn, b+112, int32(-2147483646), eq)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	h7 = 1599
	if bF == 0 {
		eH = eq
		eI = h7
		goto O
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h8 {
		goto aS
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h9
	if h9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aS:
	no = m.G14
	if bF == no {
		goto aL
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
cB:
	np = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[453])))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ic == 0 {
		goto cC
	}
	nr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, e, ib)
	a = m.M
	ai = nr
cD:
	if ai != 0 {
		goto cE
	}
	cX = 0
	dy = c
	dz = b
	dA = d
	dB = g
	dC = 1600
	dD = cX
	dE = f
	dF = e
	dG = cX
	dH = e
	dI = cX
	dJ = cX
	goto af
cl:
	mo = m.Env.PyObject_GetAttr(m, f, gE)
	a = m.M
	t = mo
	goto cm
cn:
	gG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[454])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[455])))
	if gH < 1 {
		goto aT
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if mp != 16 {
		goto aT
	}
	gI = m.G1
	gJ = gH + -1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[455]))) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(gI+944628+gJ<<2)+uint32(_consts[456])))
	k3 = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = k3
	*(*int64)(unsafe.Add(a, uint32(bw))) = k3
	mq = m.Env.PyObject_Init(m, bw, cN)
	a = m.M
	m.Env.PyObject_GC_Track(m, bw)
	a = m.M
	ae = bw
cF:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gO + 1
cG:
	ms = m.G2
	bx = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[457])))
	mu = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[197])))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[458])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[459])))
	w = Fn4943(m, mt, ms+2574, mu, ae, mv, mw, mx)
	a = m.M
	if w == 0 {
		by = ae
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gP {
		goto aU
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gQ
	if gQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(w)+60)))
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(mz)
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	if my == d7 {
		goto cH
	}
	Fn4676(m, w)
	a = m.M
	gW = d7
cI:
	j7 = w
	j8 = d
	j9 = l
	ka = 1592
	kb = f
	kc = gW
	goto ak
cJ:
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		goto aW
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	mC = m.G26
	if x == mC {
		goto aX
	}
	mD = m.G14
	if x == mD {
		goto aX
	}
	mE = m.G5
	if x != mE {
		goto cK
	}
aX:
	mF = m.G26
	g1 = base.B2i32(x == mF)
cL:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aY:
	if g1 == 0 {
		goto cM
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g4 + 1
	goto aD
cH:
	d9 = 0
	mA = m.G5
	mB = Fn4679(m, w, mA, b+112, d9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(d9)
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x != 0 {
		goto cJ
	}
	gW = d9
	goto cI
Q:
	cO = 1592
	gT = m.G1
	Fn4659(m, gT+34765, cO, gT+1823)
	a = m.M
	d8 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gU {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gV
	if gV != 0 {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c7 = t
	c8 = cO
	c9 = d8
	goto M
aT:
	mr = *(*int32)(unsafe.Add(a, uint32(cN)+152))
	gK = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, cN, 0)
	a = m.M
	if gK != 0 {
		ae = gK
		goto cF
	}
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		by = gL
		goto Q
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	by = gN
	goto Q
cK:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto cL
	}
	ip = x
	iq = l
	ir = 1592
	is = gZ
	it = 0
	goto aO
cM:
	g5 = 0
	O = m.Env.PyList_New(m, g5)
	a = m.M
	if O == 0 {
		eJ = 1595
		goto N
	}
	g6 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[445])))
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[460])))
	mH = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mG, ea, mH)
	a = m.M
	if bz == 0 {
		goto cN
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		u = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g7 + 1
	u = bz
aZ:
	mL = m.G11
	ha = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+52))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+56))
	if hc == 0 {
		goto a0
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if hd == 0 {
		goto a0
	}
	mM = m.G33
	mN = m.G11
	mO = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, mN, mM)
	a = m.M
	U = mO
a1:
	bA = 1596
	if U != 0 {
		goto cO
	}
	he = 0
	bQ = he
	bR = bA
	bS = u
	bT = he
	goto g
cN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cP
	}
	mI = m.G20
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, g8, mJ)
	a = m.M
	if mK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	g9 = Fn4666(m, ea)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	u = g9
	goto aZ
a0:
	if hb == 0 {
		goto cQ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if mP != 0 {
		mQ = m.G33
		mR = m.G11
		mS = Fn4973(m, mR, mQ)
		a = m.M
		U = mS
		goto a1
	}
cQ:
	mT = m.G33
	mU = m.G11
	mV = Fn4974(m, mU, mT)
	a = m.M
	U = mV
	goto a1
cO:
	mW = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[368])))
	mX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hg == 0 {
		goto cR
	}
	mY = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, f, hf)
	a = m.M
	aH = mY
cS:
	if aH != 0 {
		goto cT
	}
	bQ = 0
	bR = bA
	bS = u
	bT = U
	goto g
cR:
	mZ = m.Env.PyObject_GetAttr(m, f, hf)
	a = m.M
	aH = mZ
	goto cS
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cU
	}
	hl = b + 116
	bB = u
	hm = -2147483646
	aI = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	hn = 0
	q = Fn4655(m, bB, hl, hm, hn)
	a = m.M
	if aI == hn {
		goto R
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ho {
		goto R
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hp
	if hp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a2:
	hs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hs {
		goto a3
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ht
	if ht != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a4:
	if q == 0 {
		eJ = bA
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m2 = m.G11
	if hw == m2 {
		goto cW
	}
	m3 = m.G13
	if hw != m3 {
		goto cX
	}
cW:
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if hx <= 1073741823 {
		goto cY
	}
	bC = 0
	n = q
	cT = 0
S:
	af = 0
	ag = cT
cZ:
	if bC != 0 {
		goto c0
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m7 = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if m6 != m7 {
		goto c1
	}
	if hD <= ag {
		goto u
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(m8+ag<<2)))
	hE = *(*int32)(unsafe.Add(a, uint32(ee)))
	if hE < 1073741824 {
		eg = ee
		hG = hE
		goto a5
	}
	eh = ee
a6:
	y = eh
	hN = ag + 1
c2:
	if af == 0 {
		goto T
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto T
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto c3
	}
	bQ = y
	bR = bA
	bS = n
	bT = 0
	goto g
cU:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
c4:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
c5:
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hl = b + 112
	bB = eb
	hm = 3
	aI = ec
	goto cV
U:
	Fn4616(m, el)
	a = m.M
	eo = 0
	eL = ek
	eM = O
	eN = eo
	eO = d
	eP = l
	eQ = em
	eR = f
	eS = eo
	eT = eo
	eU = en
	goto L
a8:
	if 1073741823 < ed {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	hC = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hC
	if hC != 0 {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = cQ
	n = cR
	cT = cS
	goto S
cX:
	hA = 0
	cP = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if cP != 0 {
		goto c6
	}
	ek = q
	el = hA
	em = 1596
	en = 0
	goto U
cY:
	hy = hx + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	hz = 0
	ed = hy
	cQ = hz
	cR = q
	cS = hz
	goto a8
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	if hB == 0 {
		ek = q
		el = hA
		em = 1596
		en = cP
		goto U
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(q)))
	ed = m5
	cQ = hB
	cR = cP
	cS = -1
	goto a8
c7:
	ek = P
	el = y
	em = 1595
	en = n
	goto U
u:
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a9:
	Fn4616(m, af)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	g = O
	goto aC
c0:
	hH = m.T0[bC].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hH != 0 {
		y = hH
		hN = ag
		goto c2
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto u
	}
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn4694(m, hI, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	bQ = af
	bR = bA
	bS = n
	bT = 0
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(eg))) = hG + 1
	eh = eg
	goto a6
c1:
	if hD <= ag {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n+16+ag<<2)))
	hF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hF {
		eh = ef
		goto a6
	}
	eg = ef
	hG = hF
	goto a5
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
c3:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hQ + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = y
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = y
	nc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if nc <= ei {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ei + 1
	nd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+ei<<2))) = P
	cU = 0
V:
	if cU == 0 {
		af = y
		ag = hN
		goto cZ
	}
	goto c7
db:
	ej = m.Env.PyList_Append(m, O, P)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		cU = ej
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		cU = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	cU = ej
	goto V
cv:
	nh = m.Env.PyObject_GetAttr(m, h, hU)
	a = m.M
	j = nh
	goto cw
cx:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto cy
	}
	cV = 0
	bd = c
	be = b
	bf = d
	bg = g
	bh = 1598
	bi = cV
	bj = f
	bk = hX
	bl = cV
	bm = j
	bn = cV
	bo = cV
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(cW))) = ep
	e = cW
	goto j
bb:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h3 <= 1073741823 {
		goto dc
	}
	e = bE
	goto j
cA:
	h2 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = h2
	if bD != 1073741823 {
		goto dd
	}
	e = V
	goto j
cz:
	if !(ah <= 1073741823) {
		e = j
		goto j
	}
	h1 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if ah == 1073741823 {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah == 0 {
		bE = j
		goto bb
	}
	ep = h1
	cW = j
	goto W
dd:
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		ep = h2
		cW = V
		goto W
	}
	bE = V
	goto bb
dc:
	ep = h3 + 1
	cW = bE
	goto W
cC:
	ns = m.Env.PyObject_GetAttr(m, e, ib)
	a = m.M
	ai = ns
	goto cD
cE:
	id = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[461])))
	bG = Fn4697(m, ai, nu, id)
	a = m.M
	if bG == 0 {
		ie = 0
		eL = ai
		eM = ie
		eN = ie
		eO = d
		eP = g
		eQ = 1600
		eR = f
		eS = e
		eT = id
		eU = e
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bc
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	ii = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, nw, b+112, int32(-2147483645), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto bd
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < il {
		goto be
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = im
	if im != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
be:
	if z == 0 {
		eH = 0
		eI = h7
		goto O
	}
	nx = m.G26
	if z == nx {
		goto bf
	}
	ny = m.G14
	if z == ny {
		goto bf
	}
	nz = m.G5
	if z != nz {
		goto de
	}
bf:
	nA = m.G26
	iu = base.B2i32(z == nA)
	goto aM
de:
	in = 0
	io = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if in <= io {
		iu = io
		goto aM
	}
	ip = z
	iq = g
	ir = 1599
	is = e
	it = in
	goto aO
cs:
	nE = m.Env.PyObject_GetAttr(m, h, ix)
	a = m.M
	r = nE
	goto ct
cu:
	if fE == 0 {
		goto df
	}
	nF = m.G26
	iA = base.B2i32(I == nF)
dg:
	if iA == 0 {
		i = r
		goto bg
	}
	nG = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[446])))
	nH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if iC == 0 {
		goto dh
	}
	nI = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, r, iB)
	a = m.M
	aj = nI
di:
	if aj != 0 {
		goto dj
	}
	A = c
	B = b
	C = d
	D = g
	E = 1604
	F = f
	G = e
	H = r
	goto a
df:
	iz = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= iz {
		iA = iz
		goto dg
	}
	A = c
	B = b
	C = d
	D = g
	E = 1603
	F = f
	G = e
	H = r
	goto a
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ + 1
dk:
	iK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nN, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto bh
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iM
	if iM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	if bH != 0 {
		goto dl
	}
	A = c
	B = b
	C = d
	D = g
	E = 1605
	F = f
	G = e
	H = i
	goto a
dh:
	nJ = m.Env.PyObject_GetAttr(m, r, iB)
	a = m.M
	aj = nJ
	goto di
dj:
	iD = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[447])))
	iE = Fn4697(m, aj, nL, iD)
	a = m.M
	if iE == 0 {
		eC = aj
		eD = 1604
		eE = r
		eF = iD
		goto P
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iF {
		goto bi
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iG
	if iG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bj:
	i = iE
	goto bg
dl:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bk:
	nO = m.G14
	nP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[117])))
	nQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if bH != nO {
		goto dm
	}
	if cZ == 0 {
		goto dn
	}
	nR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	c0 = nR
do:
	if c0 != 0 {
		goto dp
	}
	A = c
	B = b
	C = d
	D = g
	E = 1606
	F = f
	G = e
	H = i
	goto a
dm:
	if cZ == 0 {
		goto dq
	}
	nU = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	Q = nU
dr:
	if Q != 0 {
		goto ds
	}
	A = c
	B = b
	C = d
	D = g
	E = 1607
	F = f
	G = e
	H = i
	goto a
dn:
	nS = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	c0 = nS
	goto do
dp:
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bI == 0 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1606
		ck = c0
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = c0
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iP + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = i
	es = m.Env.PyList_New(m, int32(1))
	a = m.M
	if es == 0 {
		eC = bI
		eD = 1606
		eE = i
		eF = 0
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(nT))) = bI
	jD = es
	jE = i
	goto aK
dq:
	nV = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	Q = nV
	goto dr
ds:
	R = 0
	o = m.Env.PyList_New(m, R)
	a = m.M
	if o == R {
		aJ = R
		aK = R
		bO = R
		aL = R
		aM = R
		aN = R
		bP = R
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		iR = et
		goto du
	}
	iQ = et + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iQ
	iR = iQ
du:
	nW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= nW {
		goto dv
	}
	iS = 0
	eB = iR
	jo = iS
	jp = iS
dw:
	if 1073741823 < eB {
		goto bl
	}
	jq = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jq
	if jq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	Fn4616(m, jp)
	a = m.M
	Fn4616(m, jo)
	a = m.M
	jr = 0
	js = m.Env.PySequence_Contains(m, o, Q)
	a = m.M
	if jr <= js {
		goto dx
	}
	jN = o
	jO = 1607
	jP = Q
	jQ = i
	jR = jr
	goto aH
dv:
	c1 = 0
	eu = c1
	W = c1
	iT = c1
	X = c1
dy:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(nX+eu)))
	iU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iU {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iU + 1
dz:
	iV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nY = m.G13
	if iV == nY {
		goto dA
	}
	nZ = m.G11
	if iV != nZ {
		goto dB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iW != 2 {
		bJ = iW
		goto bm
	}
	iX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iY {
		iZ = iX
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iY + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iZ = n0
dC:
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if i0 <= 1073741823 {
		i6 = c2
		i7 = i0
		ey = ev
		goto bn
	}
	bK = c2
	bL = ev
bo:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i8 {
		v = bK
		al = bL
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 == 0 {
		jf = k
		jg = bK
		jh = bL
		goto bp
	}
	v = bK
	al = bL
v:
	if X == 0 {
		goto X
	}
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	if W == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ob <= eA {
		goto dD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eA + 1
	oc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(oc+eA<<2))) = v
dF:
	jn = iT + 1
	oe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jn < oe {
		eu = eu + 4
		W = al
		iT = jn
		X = v
		goto dy
	}
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = of
	jo = v
	jp = al
	goto dw
bp:
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	v = jg
	al = jh
	goto v
dB:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if s != 0 {
		goto dG
	}
	c6 = 0
	goto t
bn:
	*(*int32)(unsafe.Add(a, uint32(ey))) = i7 + 1
	bK = i6
	bL = ey
	goto bo
dH:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i4 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i4 + 1
dI:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741824 <= i5 {
		bK = c3
		bL = ex
		goto bo
	}
	i6 = c3
	i7 = i5
	ey = ex
	goto bn
bm:
	if bJ < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n1 = m.G1
	n2 = m.G34
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, n1+106600, b)
	a = m.M
	c6 = 0
	goto t
dA:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i1 == 2 {
		goto dH
	}
	bJ = i1
	goto bm
dJ:
	ew = 0
	if bJ < ew {
		c6 = ew
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	i2 = m.G1
	if bJ == 1 {
		goto dK
	}
	i3 = 29060
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + i3
	n5 = m.G34
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, i2+55638, b+16)
	a = m.M
	c6 = ew
	goto t
dK:
	i3 = 107136
	goto dL
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ja {
		goto bq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jb
	if jb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	n8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	ak = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ak == 0 {
		jF = 0
		goto aI
	}
	bM = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bM == 0 {
		jF = 1
		goto aI
	}
	jc = 0
	n9 = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	oa = Fn4934(m, n9, 2)
	a = m.M
	if !(jc <= oa) {
		aJ = jc
		aK = bM
		bO = W
		aL = g
		aM = ak
		aN = s
		bP = X
		goto h
	}
	jd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jd {
		v = ak
		al = bM
		goto v
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = je
	if je != 0 {
		v = ak
		al = bM
		goto v
	}
	jf = s
	jg = ak
	jh = bM
	goto bp
dD:
	od = m.Env.PyList_Append(m, o, v)
	a = m.M
	if od == 0 {
		goto dF
	}
	c4 = 0
	aJ = c4
	aK = c4
	bO = al
	aL = g
	aM = c4
	aN = c4
	bP = v
	goto h
dx:
	jt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	jv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jv {
		goto bs
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jw
	if jw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	if js != 0 {
		bN = i
		goto i
	}
	og = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[117])))
	oh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if jy == 0 {
		goto dM
	}
	oi = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, h, jx)
	a = m.M
	c5 = oi
dN:
	if c5 != 0 {
		goto dO
	}
	A = c
	B = b
	C = d
	D = g
	E = 1608
	F = f
	G = e
	H = i
	goto a
dM:
	oj = m.Env.PyObject_GetAttr(m, h, jx)
	a = m.M
	c5 = oj
	goto dN
dO:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		eC = c5
		eD = 1608
		eE = i
		eF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c5
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jz {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jz + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = i
	ok = Fn4952(m, g, Y)
	a = m.M
	if ok == -1 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1608
		ck = Y
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jA {
		bN = i
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jB
	if jB != 0 {
		bN = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bN = i
	goto i
cp:
	jJ = 107136
	goto cq
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, km, b, d, ej, ek, f, el, em, en, c7, c8, eo, c9, ep, eq int32
	var kn, ko, kp, kq, cj, er, ck, es, e, da, et, eu, ev, kr, db, ks int32
	var ba, ew, cl, kt, ku, kv, cm, ex, ey, cn, ez, eA, eB, eC, kw, kx int32
	var ky, eD, ab, eE, eF, eG, kz, eH, kA, dc, kB, bb, eI, eJ, kC, kD int32
	var kE, eK, ac, kF, kG, dd, kH, kI, co, kJ, kK, bc, aI, eL, eM, kL int32
	var de, kM, bd, eN, eO, kN, kO, kP, eP, s, kQ, kR, F, kS, kT, kU int32
	var kV, eQ, cp, kW, kX, kY, eR, I, eS, kZ, k0, k1, eT, eU, aJ, aK int32
	var eV, eW, eX, k2, k3, be, eY, eZ, e0, cq, aL, e1, e2, g, e3, J int32
	var e4, e5, k4, df, k5, bf, e6, e7, k6, k7, k8, dg, dh, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, aM, fh, fi, fj, fk, di, k9, la, lb, lc int32
	var aN, fl, cr, fm, fn, fo, fp, fq, ld, fr, h, le, dj, fs, lf, r int32
	var ft, fu, fv, lg, cs, lh, bg, fw, fx, li, lj, lk, ll, lm, ln, dk int32
	var lo, fy, fz, lp, lq, lr, ls, lt, fA, bh, dl, fB, lu, fC, lv, lw int32
	var lx, fD, fE, G, ly, lz, fF, lA, fG, lB, lC, c, lD, fH, lE, fI int32
	var lF, lG, A, bi, lH, k, dm, fJ, fK, lI, lJ, lK, lL, fL, fM, fN int32
	var lM, fO, lN, fP, lO, lP, dn, fQ, fR, fS, lQ, do, lR, bj, fT, fU int32
	var lS, lT, lU, fV, dp, dq, K, lV, lW, ct, dr, fW, fX, fY, fZ, bk int32
	var aO, f0, f1, n, f2, f3, f4, f5, f6, f7, lX, lY, f8, f9, bl, ga int32
	var lZ, gb, ds, gc, gd, bm, l4, l5, l6, l7, dt, ge, gf, gg, l8, l9 int32
	var ma, bn, gh, du, gi, dv, gj, gk, bo, bp, gl, gm, t, gn, gp, mb int32
	var dw, aP, bq, gq, mc, md, dx, gr, gs, gt, gu, gv, br, bs, dy, gw int32
	var gx, gy, gz, gA, me, gB, gC, mf, mg, mh, cu, cv, dz, dA, bt, gD int32
	var gE, gF, cw, mi, mj, gG, mk, ml, i, mm, gH, mn, bu, dB, gI, dC int32
	var gJ, gK, gL, gM, bv, gN, dD, dE, dF, mo, mp, dG, gO, mq, mr, ms int32
	var mt, dH, gP, mu, mv, bw, gQ, cx, gR, mw, mx, dI, gS, dJ, ad, gT int32
	var gU, ae, aQ, gV, gW, gX, gY, gZ, g0, cy, g1, g2, g3, g4, y, g5 int32
	var my, mz, g6, H, g7, g8, g9, ha, hb, hc, dK, hd, he, mA, dL, mB int32
	var mC, hf, mD, cz, dM, hg, dN, hh, hi, hj, dO, hk, hl, hm, aR, cA int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, dP int32
	var hC, hD, hE, hF, q, o, hG, mE, dQ, mF, bx, hH, hI, mG, mH, mI int32
	var hJ, dR, hK, by, dS, dT, L, mJ, mK, cB, dU, hL, hM, hN, hO, bz int32
	var hP, aS, hQ, l, hR, hS, hT, hU, hV, hW, mL, mM, hX, hY, bA, hZ int32
	var mN, h0, dV, h1, h2, bB, mO, mP, mQ, mR, dW, h3, h4, h5, mS, mT int32
	var mU, bC, h6, dX, h7, dY, h8, h9, bD, bE, ia, ib, u, ic, id, mV int32
	var dZ, aT, bF, ie, mW, mX, ig, ih, ii, ij, ik, il, bG, bH, B, C int32
	var D, E, mY, im, mZ, in, m0, m1, p, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, cC, io, ip, iq, na, cD, ir, is, it, z, nb, iu, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, iv, iw, nl, ix, nm, iy, nn, no, bI, iz int32
	var iA, N, O, aU, P, aV, Q, R, np, aW, iB, nq, nr, iC, j, iD int32
	var iE, ns, iF, nt, iG, nu, nv, iH, nw, iI, nx, iJ, ny, nz, iK, nA int32
	var iL, nB, iM, nC, nD, iN, nE, iO, nF, iP, nG, nH, iQ, nI, iR, nJ int32
	var iS, nK, nL, iT, iU, bJ, aX, S, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, iV, iW, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, iX, iY, iZ, i0, i1, nM, i2, i3, nN, nO, nP, cS, cT, cU, cV int32
	var cW, i4, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i5, i6, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i7 int32
	var i8, i9, d0, ja, jb, jc, jd, je, jf, jg, jh, ji, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, T, U, V, W, ef, jj int32
	var jk, eg, nQ, nR, cX, nS, nT, bX, a7, jl, jm, X, Y, Z, jn, jo int32
	var jp, jq, eh, jr, js, jt, ju, jv, jw, jx, cY, jy, jz, v, w, x int32
	var ei, jA, jB, jC, jD, jE, jF, jG, jH, jI, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, jJ, at, au, av, aa, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, cZ, jK, jL, jM, cb, cc, cd, a8, c0, c1 int32
	var c2, c3, ce, c4, cf, cg, ch, ci, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, c5, j7, j8, c6 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aG, aH int32
	_, _, _, _, _, _, _, _, _, _ = kv, ln, lt, l7, ma, mh, mR, mU, nk, nP
	a9 = 0
	km = m.G0
	b = km - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == a9 {
		aG = b
		aH = a9
		goto d
	}
	ej = 2
	if ej < l2 {
		goto bi
	}
	ek = ej
bj:
	f = m.Env.PyTuple_FromArray(m, l1+8, ek+-2)
	a = m.M
	if f != 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		aG = b
		aH = a9
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em == 0 {
		kf = b
		kg = a9
		kh = d
		goto V
	}
	aG = b
	aH = a9
d:
	m.G0 = aG + 192
	return aH
u:
	kj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kj {
		goto W
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kk
	if kk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	kl = m.G1
	Fn8862(m, kl+5372, 313, kl+1770)
	a = m.M
	aG = b
	aH = 0
	goto d
bl:
	ki = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
V:
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	aG = kf
	aH = kg
	goto d
bk:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	if l3 == en {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 <= -1 {
		goto e
	}
	if c7 == 0 {
		goto X
	}
	if uint32(l2) < 2 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eo {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eo + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ep + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c9
	eq = 0
	kn = m.G1
	ko = Fn9023(m, l3, l1+l2<<2, b+180, d, b+152, eq, c7, kn+5382, 1)
	a = m.M
	if ko < eq {
		goto bo
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = kp
	da = kq
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= et {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
bq:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
br:
	ev = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[463])))
	db = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[464])))
	ks = *(*int32)(unsafe.Add(a, uint32(db)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kr, db, ks)
	a = m.M
	if ba == 0 {
		goto bs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		ab = ba
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	ab = ba
Z:
	eE = m.Env.PyObject_IsSubclass(m, da, ab)
	a = m.M
	if eE != -1 {
		goto bt
	}
	e8 = ab
	e9 = 0
	fa = 314
bu:
	fb = 0
	fc = e8
	fd = e9
	fe = 0
	ff = fa
bv:
	fg = 0
	hn = fb
	ho = fc
	hp = fd
	hq = fe
	hr = ff
	hs = fg
	ht = fg
bw:
	hu = hn
	hv = ho
	hw = hp
	hx = hq
	hy = hr
	hz = hs
	hA = 0
	hB = ht
bx:
	dP = 0
	aX = hu
	S = hv
	aY = dP
	aZ = hw
	a0 = hx
	a1 = hy
	a2 = dP
	a3 = hz
	a4 = hA
	a5 = dP
	a6 = hB
h:
	iV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iV {
		goto aa
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iW
	if iW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cE = aX
	cF = aY
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = aZ
	cL = a0
	cM = a1
	cN = a2
	cO = a3
	cP = a5
	cQ = a4
	cR = a6
ab:
	if cN != 0 {
		af = cE
		ag = cF
		ah = cG
		ai = cH
		aj = cI
		ak = cJ
		al = cK
		am = cL
		an = cM
		ao = cN
		ap = cO
		aq = cP
		ar = cQ
		as = cR
		goto i
	}
	bK = cE
	bL = cF
	bM = cG
	bN = cH
	bO = cI
	bP = cJ
	bQ = cK
	bR = cL
	bS = cM
	bT = cO
	bU = cP
	bV = cQ
	bW = cR
v:
	if bU == 0 {
		goto by
	}
	jn = bK
	jo = bL
	jp = bW
	jq = bM
	eh = bN
	jr = bO
	js = bP
	jt = bQ
	ju = bS
	jv = bR
	jw = bT
	jx = bV
	cY = bU
bz:
	jy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jy {
		goto ac
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jz
	if jz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ac:
	at = jn
	au = jo
	av = jp
	aa = jq
	aw = eh
	ax = jr
	ay = js
	az = jt
	aA = ju
	aB = eh
	aC = jv
	aD = jw
	aE = jx
	aF = 0
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if cZ == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
w:
	jM = m.G1
	Fn8862(m, jM+5372, aA, jM+1770)
	a = m.M
	cb = at
	cc = au
	cd = av
	a8 = aa
	c0 = 0
	c1 = aw
	c2 = ax
	c3 = ay
	ce = az
	c4 = aB
	cf = aC
	cg = aD
	ch = aE
	ci = aF
bA:
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ad:
	if ce == 0 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jP {
		goto x
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jQ
	if jQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
x:
	if cb == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if cf == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
z:
	if cd == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
A:
	if cg == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if ch == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	if cc == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j5 {
		goto ae
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j6
	if j6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+152))
	if c5 == 0 {
		goto F
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < j7 {
		goto F
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = j8
	if j8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	if c6 == 0 {
		goto G
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		goto G
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ka
	if ka != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
G:
	kb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741824 <= kb {
		goto af
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kc
	if kc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
af:
	kd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kd {
		aG = a8
		aH = c0
		goto d
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ke
	if ke != 0 {
		aG = a8
		aH = c0
		goto d
	}
	kf = a8
	kg = c0
	kh = c1
	goto V
bi:
	ek = l2
	goto bj
j:
	jJ = 0
	at = b4
	au = jJ
	av = b5
	aa = b
	aw = d
	ax = f
	ay = e
	az = b6
	aA = b7
	aB = d
	aC = b8
	aD = b9
	aE = ca
	aF = jJ
	goto f
k:
	b4 = bY
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = 0
	goto j
ag:
	jI = 0
	bY = jE
	bZ = jI
	b0 = jF
	b1 = jG
	b2 = jH
	b3 = jI
	goto k
ah:
	jE = jB
	jF = jC
	jG = jD
	jH = 0
	goto ag
H:
	jA = 0
	jB = jA
	jC = jA
	jD = ei
	goto ah
ai:
	ei = 314
	goto H
bs:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto bB
	}
	kw = m.G20
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eC, kx)
	a = m.M
	if ky == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	eD = Fn8860(m, db)
	a = m.M
	if eD == 0 {
		goto ai
	}
	ab = eD
	goto Z
e:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		goto bl
	}
	goto u
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ex {
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ey
	if ey != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 5382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl + 29060
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cl+106516, b)
	a = m.M
	goto e
X:
	if l2 < 2 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < er {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = er + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < es {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = es + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	e = ck
	da = cj
	goto bp
aj:
	ei = 315
	goto H
a:
	jB = v
	jC = w
	jD = x
	goto ah
ak:
	ei = 319
	goto H
b:
	jE = X
	jF = g
	jG = Y
	jH = Z
	goto ag
J:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nR
	cX = 328
	nS = m.G16
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bX = Fn8850(m, nT, b+184, -2147483647)
	a = m.M
	if bX == eg {
		X = r
		Y = cX
		Z = eg
		goto b
	}
	a7 = 0
	Fn8895(m, bX, a7, a7, a7)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	X = r
	Y = cX
	Z = a7
	goto b
al:
	bY = h
	bZ = 0
	b0 = g
	b1 = jj
	b2 = jk
	b3 = G
	goto k
K:
	b4 = h
	b5 = k
	b6 = g
	b7 = 336
	b8 = c
	b9 = 0
	ca = ef
	goto j
c:
	b4 = h
	b5 = W
	b6 = g
	b7 = T
	b8 = c
	b9 = U
	ca = V
	goto j
L:
	at = d1
	au = d2
	av = ee
	aa = d3
	aw = d4
	ax = d5
	ay = d6
	az = d7
	aA = d9
	aB = ea
	aC = d8
	aD = eb
	aE = ed
	aF = ec
	goto f
am:
	d1 = i7
	d2 = i8
	d3 = i9
	d4 = d0
	d5 = ja
	d6 = jb
	d7 = jc
	d8 = jd
	d9 = je
	ea = d0
	eb = jf
	ec = jg
	ed = jh
	ee = ji
	goto L
i:
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i5 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i6
	if i6 != 0 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bK = af
	bL = ag
	bM = ah
	bN = ai
	bO = aj
	bP = ak
	bQ = al
	bR = am
	bS = an
	bT = ap
	bU = aq
	bV = ar
	bW = as
	goto v
n:
	i4 = 0
	af = h
	ag = i4
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = cS
	ao = cT
	ap = cU
	aq = cV
	ar = i4
	as = cW
	goto i
an:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ao
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	i0 = 342
	i1 = 0
	nM = Fn9058(m)
	a = m.M
	if nM != 0 {
		T = i0
		U = q
		V = i1
		W = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iX
	i2 = m.G1
	if aT != 0 {
		goto bE
	}
	i3 = 29060
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2 + i3
	nN = m.G34
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, i2+55638, b+80)
	a = m.M
	T = i0
	U = q
	V = i1
	W = o
	goto c
ap:
	aX = h
	S = z
	aY = B
	aZ = g
	a0 = c
	a1 = 345
	a2 = iu
	a3 = C
	a4 = D
	a5 = 0
	a6 = E
	goto h
o:
	np = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[466])))
	iB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = da
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	iC = 0
	j = m.Env.PyObject_VectorcallMethod(m, nr, b+180, int32(-2147483646), iC)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	if j != 0 {
		goto bH
	}
	d1 = h
	d2 = N
	d3 = b
	d4 = d
	d5 = f
	d6 = O
	d7 = g
	d8 = aU
	d9 = 351
	ea = P
	eb = aV
	ec = iC
	ed = Q
	ee = R
	goto L
ar:
	mY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[468])))
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if in == 0 {
		goto bI
	}
	m0 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	p = m0
bJ:
	if p != 0 {
		goto bK
	}
	i7 = h
	i8 = B
	i9 = b
	d0 = d
	ja = f
	jb = e
	jc = g
	jd = c
	je = 345
	jf = C
	jg = bi
	jh = D
	ji = E
	goto am
as:
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mK = m.G32
	if mJ == mK {
		goto bL
	}
	bz = L
	hP = -2147483647
	aS = 0
	hQ = fr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	l = Fn8850(m, bz, hQ, hP)
	a = m.M
	if aS == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	hT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hV
	if l != 0 {
		goto bN
	}
	T = 342
	U = q
	V = hV
	W = o
	goto c
N:
	b4 = h
	b5 = H
	b6 = g
	b7 = dS
	b8 = c
	b9 = i
	ca = dT
	goto j
bO:
	hK = 341
	by = 0
	if c != 0 {
		aX = h
		S = c
		aY = by
		aZ = g
		a0 = c
		a1 = hK
		a2 = by
		a3 = i
		a4 = by
		a5 = by
		a6 = H
		goto h
	}
	dS = hK
	dT = by
	goto N
l:
	hG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[463])))
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[469])))
	mF = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mE, dQ, mF)
	a = m.M
	if bx == 0 {
		goto bP
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	L = bx
	goto as
bR:
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		q = i
		o = cA
		goto l
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		q = i
		o = cA
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = i
	o = cA
	goto l
av:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = m.Env.PyDict_Size(m, d)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fq + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ld = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp != ld {
		fC = fo
		goto aw
	}
	fr = b + 184
	h = 0
bT:
	le = m.Env.PyDict_Next(m, d, b+176, b+180, b+164)
	a = m.M
	if le == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fs {
		r = dj
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fs + 1
	lf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = lf
bV:
	if h == 0 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto O
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	fv = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[463])))
	cs = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[470])))
	lh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cs, lh)
	a = m.M
	if bg == 0 {
		goto bW
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fw < 1073741824 {
		goto bX
	}
	if r != bg {
		goto P
	}
	goto J
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	if J != aM {
		goto av
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = la
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aN = Fn8850(m, lc, b+184, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	fl = 325
	if aN == di {
		v = di
		w = g
		x = fl
		goto a
	}
	cr = 0
	Fn8895(m, aN, cr, cr, cr)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	v = cr
	w = g
	x = fl
	goto a
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	kz = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[463])))
	if eE == 0 {
		goto bY
	}
	kA = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[464])))
	kB = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, eH, dc, kB)
	a = m.M
	if bb == 0 {
		goto bZ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		ac = bb
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eI + 1
	ac = bb
aB:
	kF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+64))
	if kG != 0 {
		g = ac
		goto R
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	co = 317
	kJ = m.G16
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	bc = Fn8850(m, kK, b+184, -2147483647)
	a = m.M
	if bc == dd {
		v = dd
		w = ac
		x = co
		goto a
	}
	aI = 0
	Fn8895(m, bc, aI, aI, aI)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		v = aI
		w = ac
		x = co
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eM
	if eM != 0 {
		v = aI
		w = ac
		x = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	v = aI
	w = ac
	x = co
	goto a
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 == 0 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+e3<<2+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e4 + 1
b0:
	e5 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[463])))
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[470])))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, k4, df, k5)
	a = m.M
	if bf == 0 {
		goto b1
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e6 {
		aM = bf
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6 + 1
	aM = bf
	goto Q
bY:
	kL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[473])))
	kM = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, eH, de, kM)
	a = m.M
	if bd == 0 {
		goto b2
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		s = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eN + 1
	s = bd
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if kR != 0 {
		g = s
		goto R
	}
	F = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[474])))
	kU = m.Env.PyObject_HasAttrWithError(m, e, kT)
	a = m.M
	switch kU + 1 {
	case 0:
		at = F
		au = F
		av = F
		aa = b
		aw = d
		ax = f
		ay = e
		az = s
		aA = 321
		aB = d
		aC = F
		aD = F
		aE = F
		aF = F
		goto f
	case 1:
		goto b3
	default:
		g = s
		goto R
	}
bZ:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b4
	}
	kC = m.G20
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, eJ, kD)
	a = m.M
	if kE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	eK = Fn8860(m, dc)
	a = m.M
	if eK == 0 {
		goto aj
	}
	ac = eK
	goto aB
b2:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto b5
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eO, kO)
	a = m.M
	if kP == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eP = Fn8860(m, de)
	a = m.M
	if eP == 0 {
		goto ak
	}
	s = eP
	goto aC
b3:
	kV = m.G1
	eQ = 322
	cp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if cp == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[475])))
	kX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kY = m.G33
	if kX == kY {
		I = cp
		goto b6
	}
	eR = Fn9085(m, cp, kW)
	a = m.M
	if eR == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	I = eR
b6:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	k1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eT = k1 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aJ = Fn9077(m, b+180, 3, eT, eU<<25>>31+int32(uint32(eU)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aJ == 0 {
		aK = 0
		jn = aK
		jo = aK
		jp = aK
		jq = b
		eh = d
		jr = f
		js = e
		jt = s
		ju = 322
		jv = aK
		jw = aK
		jx = aK
		cY = I
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	be = Fn8850(m, k3, b+168, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	cq = 322
	if be == e0 {
		v = eX
		w = s
		x = cq
		goto a
	}
	aL = 0
	Fn8895(m, be, aL, aL, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e1 {
		v = aL
		w = s
		x = cq
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e2
	if e2 != 0 {
		v = aL
		w = s
		x = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	v = aL
	w = s
	x = cq
	goto a
b1:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	k6 = m.G20
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, e7, k7)
	a = m.M
	if k8 != 0 {
		goto b7
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	fb = dg
	fc = J
	fd = g
	fe = dg
	ff = 324
	goto bv
aF:
	dh = Fn8860(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	if dh != 0 {
		aM = dh
		goto Q
	}
	e8 = J
	e9 = g
	fa = 324
	goto bu
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aG
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	ly = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	switch ly + 1 {
	case 0:
		at = h
		au = G
		av = G
		aa = b
		aw = d
		ax = f
		ay = e
		az = g
		aA = 329
		aB = d
		aC = G
		aD = G
		aE = G
		aF = G
		goto f
	case 1:
		goto b8
	default:
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[478])))
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto b9
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, e, fF)
	a = m.M
	c = lB
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto cb
	}
	jj = 330
	jk = 0
	goto al
aw:
	lv = m.G1
	lw = m.G6
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+49074)
	a = m.M
	X = fC
	Y = 326
	Z = 0
	goto b
cc:
	fC = r
	goto aw
P:
	lu = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp == lu {
		h = r
		goto bT
	}
	goto cc
aH:
	if 1073741823 < dl {
		goto aI
	}
	fB = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB
	if fB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if r == bh {
		goto J
	}
	goto P
bX:
	fA = fw + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	bh = bg
	dl = fA
	goto aH
bW:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aJ
	}
	li = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, fx, lj)
	a = m.M
	if lk != 0 {
		goto cd
	}
	X = r
	Y = 327
	Z = 0
	goto b
aJ:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[479])))
	ln = m.Env.PyObject_GetOptionalAttr(m, lm, cs, b+180)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dk == 0 {
		goto ce
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dk)))
	bh = dk
	dl = lo
	goto aH
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	fy = 327
	fz = 0
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp != 0 {
		X = r
		Y = fy
		Z = fz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	lq = m.G1
	lr = m.G17
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+77550, b+144)
	a = m.M
	X = r
	Y = fy
	Z = fz
	goto b
aI:
	if r == bh {
		goto J
	}
	goto P
aK:
	if gD != 0 {
		goto cf
	}
	q = 0
	o = k
	goto l
S:
	bt = 0
	aX = h
	S = n
	aY = bt
	aZ = g
	a0 = dz
	a1 = dA
	a2 = bt
	a3 = bt
	a4 = bt
	a5 = bt
	a6 = f
	goto h
p:
	bY = h
	bZ = f
	b0 = g
	b1 = cu
	b2 = cv
	b3 = 0
	goto k
aL:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cg
	}
	bk = K
	aO = 0
	f0 = -2147483647
	f1 = fr
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	n = Fn8850(m, bk, f1, f0)
	a = m.M
	if aO == 0 {
		goto T
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aM:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if n != 0 {
		goto ci
	}
	cu = 349
	cv = f6
	goto p
cj:
	dq = 0
	af = h
	ag = dq
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = 344
	ao = c
	ap = dq
	aq = fQ
	ar = dq
	as = A
	goto i
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fR + 1
ck:
	fS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[463])))
	do = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[469])))
	lR = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, do, lR)
	a = m.M
	if bj == 0 {
		goto cl
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	K = bj
	goto aL
b9:
	lC = m.Env.PyObject_GetAttr(m, e, fF)
	a = m.M
	c = lC
	goto ca
cb:
	lD = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[480])))
	lE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fI == 0 {
		goto cn
	}
	lF = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, e, fH)
	a = m.M
	A = lF
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto cp
	}
	jj = 331
	jk = c
	goto al
cn:
	lG = m.Env.PyObject_GetAttr(m, e, fH)
	a = m.M
	A = lG
	goto co
cp:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH == bi {
		goto cq
	}
	k = m.Env.PyNumber_InPlaceAdd(m, A, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto cr
	}
	dm = 0
	at = h
	au = dm
	av = A
	aa = b
	aw = d
	ax = f
	ay = e
	az = g
	aA = 333
	aB = d
	aC = c
	aD = dm
	aE = dm
	aF = bi
	goto f
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cs:
	lM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[481])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fP == 0 {
		goto ct
	}
	lO = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, e, fO)
	a = m.M
	dn = lO
cu:
	fQ = 0
	if dn == fQ {
		goto cj
	}
	B = dn
	C = 0
	D = c
	E = A
	goto ar
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lI = m.G26
	if c == lI {
		goto aO
	}
	lJ = m.G14
	if c == lJ {
		goto aO
	}
	lK = m.G5
	if c != lK {
		goto cv
	}
aO:
	lL = m.G26
	gD = base.B2i32(c == lL)
	goto aK
cv:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fL <= fM {
		gD = fM
		goto aK
	}
	bY = h
	bZ = k
	b0 = g
	b1 = 334
	b2 = c
	b3 = fL
	goto k
ct:
	lP = m.Env.PyObject_GetAttr(m, e, fO)
	a = m.M
	dn = lP
	goto cu
cl:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aP
	}
	lS = m.G20
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fU, lT)
	a = m.M
	if lU != 0 {
		goto cw
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	cu = 349
	cv = fV
	goto p
aP:
	dp = Fn8860(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	if dp != 0 {
		K = dp
		goto aL
	}
	bY = h
	bZ = f
	b0 = g
	b1 = 349
	b2 = 0
	b3 = G
	goto k
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cg:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fX {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fX + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	bk = ct
	aO = dr
	f0 = 2
	f1 = b + 180
	goto ch
ci:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lX = m.G13
	if f7 == lX {
		goto cz
	}
	lY = m.G11
	if f7 != lY {
		goto cA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f8 != 2 {
		bm = f8
		goto aR
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		gb = f9
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ga + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gb = lZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	ds = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gc <= 1073741823 {
		dv = ds
		gj = gc
		gk = bl
		goto aS
	}
	bo = ds
	bp = bl
aT:
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		br = bo
		bs = bp
		goto q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm == 0 {
		gt = bo
		gu = n
		gv = bp
		goto aU
	}
	br = bo
	bs = bp
q:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dy
	N = br
	O = e
	aU = dy
	P = d
	aV = dy
	Q = bs
	R = f
	goto o
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	gz = 349
	gA = 0
	me = Fn9058(m)
	a = m.M
	if me != 0 {
		cu = gz
		cv = gA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gw
	gB = m.G1
	if aP != 0 {
		goto cC
	}
	gC = 29060
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB + gC
	mf = m.G34
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gB+55638, b+128)
	a = m.M
	cu = gz
	cv = gA
	goto p
aU:
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
	br = gt
	bs = gv
	goto q
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	mb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aP = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP != 0 {
		goto cF
	}
	gw = 0
	goto aV
aY:
	dz = 0
	dA = 349
	goto S
cA:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cE
	}
	goto aY
aS:
	*(*int32)(unsafe.Add(a, uint32(dv))) = gj + 1
	bo = dv
	bp = gk
	goto aT
cG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gh + 1
cH:
	du = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= gi {
		bo = du
		bp = bn
		goto aT
	}
	dv = du
	gj = gi
	gk = bn
	goto aS
aR:
	if bm < 3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	l4 = m.G1
	l5 = m.G34
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+106600, b+96)
	a = m.M
	goto aY
cz:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gd == 2 {
		goto cG
	}
	bm = gd
	goto aR
cI:
	dt = 0
	ge = 349
	if bm < dt {
		dz = dt
		dA = ge
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	gf = m.G1
	if bm == 1 {
		goto cJ
	}
	gg = 29060
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf + gg
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, gf+55638, b+112)
	a = m.M
	dz = dt
	dA = ge
	goto S
cJ:
	gg = 107136
	goto cK
cF:
	bq = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bq == 0 {
		gw = 1
		goto aV
	}
	gq = 0
	mc = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	md = Fn9056(m, mc, 2)
	a = m.M
	if !(gq <= md) {
		dx = 0
		af = h
		ag = dx
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = dx
		an = 349
		ao = bq
		ap = gq
		aq = t
		ar = dx
		as = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		br = bq
		bs = aP
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		br = bq
		bs = aP
		goto q
	}
	gt = bq
	gu = t
	gv = aP
	goto aU
cC:
	gC = 107136
	goto cD
cf:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gF == -1 {
		ef = gE
		goto K
	}
	cw = m.Env.PyLong_FromSsize_t(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		ef = gE
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mj = m.G27
	if mi == mj {
		i = cw
		goto cL
	}
	gG = 0
	mk = Fn9082(m, b+172)
	a = m.M
	if mk < gG {
		ef = gG
		goto K
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = ml
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mm = m.G5
	if i == mm {
		goto aZ
	}
	if i != c {
		goto cM
	}
	y = k
g:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g5 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	g6 = 0
	H = m.Env.PyObject_VectorcallMethod(m, mz, b+180, int32(-2147483646), g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g7 {
		goto a0
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g8
	if g8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if H != 0 {
		goto cO
	}
	b4 = h
	b5 = y
	b6 = g
	b7 = 339
	b8 = c
	b9 = i
	ca = g6
	goto j
a1:
	if gR != 0 {
		goto cP
	}
	y = k
	goto g
r:
	gR = int32(uint32(cx) >> 31)
	goto a1
U:
	if bw != 0 {
		goto cQ
	}
	y = k
	goto g
cR:
	mu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = mu - mv
	goto U
a2:
	gP = 0
	if gP <= dH {
		gR = dH
		goto a1
	}
	T = 337
	U = i
	V = gP
	W = k
	goto c
aZ:
	ms = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	mt = Fn9087(m, ms)
	a = m.M
	dH = mt
	goto a2
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G27
	if gH != mn {
		goto cS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != dB {
		goto cT
	}
	bv = int32(uint32(bu) >> 3)
cU:
	if bv != 0 {
		goto cV
	}
	y = k
	goto g
cS:
	mq = m.G25
	if gH != mq {
		goto aZ
	}
	mr = Fn9086(m, i, c)
	a = m.M
	dH = mr
	goto a2
cT:
	gI = 3
	dC = bu & gI
	gJ = dB & gI
	if !(uint32(dC) <= uint32(gJ)) {
		cx = -1
		goto r
	}
	if !(uint32(gJ) <= uint32(dC)) {
		cx = 1
		goto r
	}
	gK = 3
	gL = int32(uint32(bu) >> (uint(gK) % 32))
	gM = (gL - int32(uint32(dB)>>(uint(gK)%32))) * (1 - dC)
	if gM != 0 {
		cx = gM
		goto r
	}
	bv = gL
	goto cU
cV:
	if bv == 1 {
		goto cR
	}
	gN = bv<<2 + 8
	dD = bv
	dE = c + gN
	dF = i + gN
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(dF)))
	mp = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = mo - mp
	if uint32(dD) < 2 {
		bw = dG
		goto U
	}
	gO = -4
	if dG == 0 {
		dD = dD + -1
		dE = dE + gO
		dF = dF + gO
		goto cW
	}
	bw = dG
	goto U
cQ:
	if bu&2 != 0 {
		goto cX
	}
	gQ = bw
cY:
	cx = gQ
	goto r
cX:
	gQ = 0 - bw
	goto cY
cP:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[470])))
	dI = Fn8847(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	gS = 338
	dJ = 0
	if dI == dJ {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	ad = Fn9088(m, c, i)
	a = m.M
	if ad == 0 {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	gT = 338
	gU = 0
	ae = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ae == 0 {
		hu = h
		hv = ad
		hw = g
		hx = c
		hy = gT
		hz = i
		hA = gU
		hB = k
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = dI
	aQ = m.Env.PyNumber_InPlaceMultiply(m, ae, ad)
	a = m.M
	if aQ == 0 {
		gV = 0
		aX = h
		S = ad
		aY = gV
		aZ = g
		a0 = c
		a1 = gT
		a2 = ae
		a3 = i
		a4 = gU
		a5 = gV
		a6 = k
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	cy = m.Env.PyNumber_InPlaceAdd(m, k, aQ)
	a = m.M
	if cy == 0 {
		cS = 338
		cT = aQ
		cU = i
		cV = gY
		cW = k
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g3 {
		y = cy
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g4
	if g4 != 0 {
		y = cy
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = cy
	goto g
cO:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	hb = 0
	hc = Fn9089(m, i, c)
	a = m.M
	if !(hb <= hc) {
		dS = 340
		dT = hb
		goto N
	}
	if hc == 0 {
		q = i
		o = H
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		he = dK
		goto cZ
	}
	hd = dK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	he = hd
cZ:
	mA = m.G5
	if c != mA {
		goto c0
	}
	cz = 0
	dM = he
c1:
	if 1073741823 < dM {
		goto a7
	}
	hg = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	dN = 0
	hh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hi = hh + cz
	if dN < hi {
		goto c2
	}
	hj = dN
c3:
	if cz < 0 {
		goto c4
	}
	dO = cz
c5:
	hk = hh - dO
	hl = 0
	if hl < hk {
		goto c6
	}
	hm = hl
c7:
	aR = m.Env.PyTuple_FromArray(m, f+dO<<2+16, hm)
	a = m.M
	if aR != 0 {
		goto c8
	}
	dS = 341
	dT = dN
	goto N
c0:
	dL = Fn9061(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	if dL != -1 {
		hf = dL
		goto c9
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto bO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hf = mC
c9:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = hf
	dM = mD
	goto c1
c8:
	cA = m.Env.PyNumber_InPlaceAdd(m, H, aR)
	a = m.M
	if cA != 0 {
		goto bR
	}
	hn = h
	ho = aR
	hp = g
	hq = c
	hr = 341
	hs = i
	ht = H
	goto bw
c2:
	hj = hi
	goto c3
c4:
	dO = hj
	goto c5
c6:
	hm = hk
	goto c7
bP:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto a8
	}
	mG = m.G20
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hI, mH)
	a = m.M
	if mI != 0 {
		goto da
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hJ
	T = 342
	U = q
	V = hJ
	W = o
	goto c
a8:
	dR = Fn8860(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if dR != 0 {
		L = dR
		goto as
	}
	T = 342
	U = q
	V = 0
	W = o
	goto c
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
bL:
	cB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hL {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hL + 1
db:
	hM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hM {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hM + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	hN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hN {
		goto a9
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if hO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	bz = cB
	hP = 2
	aS = dU
	hQ = b + 180
	goto bM
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mL = m.G13
	if hW == mL {
		goto dd
	}
	mM = m.G11
	if hW != mM {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hX != 2 {
		bB = hX
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		h0 = hY
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h0 = mN
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	dV = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h1 <= 1073741823 {
		dY = dV
		h8 = h1
		h9 = bA
		goto bb
	}
	bD = dV
	bE = bA
bc:
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		bG = bD
		bH = bE
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ib
	if ib == 0 {
		ij = bD
		ik = l
		il = bE
		goto bd
	}
	bG = bD
	bH = bE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	B = bG
	C = q
	D = bH
	E = o
	goto ar
bd:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	bG = ij
	bH = il
	goto s
dg:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto be
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aT = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	if aT != 0 {
		goto dh
	}
	iX = 0
	goto an
bf:
	cS = 342
	cT = l
	cU = q
	cV = 0
	cW = o
	goto n
de:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto dg
	}
	goto bf
bb:
	*(*int32)(unsafe.Add(a, uint32(dY))) = h8 + 1
	bD = dY
	bE = h9
	goto bc
di:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h6 + 1
dj:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= h7 {
		bD = dX
		bE = bC
		goto bc
	}
	dY = dX
	h8 = h7
	h9 = bC
	goto bb
ba:
	if bB < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mO = m.G1
	mP = m.G34
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+106600, b+48)
	a = m.M
	goto bf
dd:
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h2 == 2 {
		goto di
	}
	bB = h2
	goto ba
dk:
	dW = 0
	h3 = 342
	if bB < dW {
		cS = h3
		cT = l
		cU = q
		cV = dW
		cW = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	h4 = m.G1
	if bB == 1 {
		goto dl
	}
	h5 = 29060
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4 + h5
	mS = m.G34
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, h4+55638, b+64)
	a = m.M
	cS = h3
	cT = l
	cU = q
	cV = dW
	cW = o
	goto n
dl:
	h5 = 107136
	goto dm
dh:
	bF = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bF == 0 {
		iX = 1
		goto an
	}
	ie = 0
	mW = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mX = Fn9056(m, mW, 2)
	a = m.M
	if !(ie <= mX) {
		ig = 0
		aX = h
		S = bF
		aY = ig
		aZ = g
		a0 = c
		a1 = 342
		a2 = ig
		a3 = q
		a4 = ie
		a5 = u
		a6 = o
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		bG = bF
		bH = aT
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		bG = bF
		bH = aT
		goto s
	}
	ij = bF
	ik = u
	il = aT
	goto bd
bI:
	m1 = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	p = m1
	goto bJ
bK:
	m2 = m.G5
	if p == m2 {
		m3 = m.G1
		m4 = m.G16
		m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
		m.Env.PyErr_SetString(m, m5, m3+67335)
		a = m.M
		m6 = m.G5
		af = h
		ag = B
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = c
		an = 345
		ao = m6
		ap = C
		aq = 0
		ar = D
		as = E
		goto i
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G9
	if m7 != m8 {
		goto dn
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if m9 != 1 {
		goto do
	}
	z = p
m:
	nb = m.Env.PyDict_Update(m, z, d)
	a = m.M
	if -1 < nb {
		goto dp
	}
	iu = 0
	nc = m.G4
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_ExceptionMatches(m, nd)
	a = m.M
	if ne == iu {
		goto ap
	}
	nf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nh = m.G1
	ni = m.G16
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+58931, b+32)
	a = m.M
	goto ap
bg:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = it
	goto m
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iq
	na = m.G9
	cD = Fn8850(m, na, b+184, -2147483647)
	a = m.M
	if cD != 0 {
		goto dq
	}
	cE = h
	cF = B
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = g
	cL = c
	cM = 345
	cN = p
	cO = C
	cP = iq
	cQ = D
	cR = E
	goto ab
do:
	cC = m.Env.PyDict_Copy(m, p)
	a = m.M
	if cC == 0 {
		cE = h
		cF = B
		cG = b
		cH = d
		cI = f
		cJ = e
		cK = g
		cL = c
		cM = 345
		cN = p
		cO = C
		cP = 0
		cQ = D
		cR = E
		goto ab
	}
	io = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < io {
		z = cC
		goto m
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ip
	if ip == 0 {
		it = cC
		goto bg
	}
	z = cC
	goto m
dq:
	ir = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ir {
		z = cD
		goto m
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = is
	if is != 0 {
		z = cD
		goto m
	}
	it = cD
	goto bg
dp:
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	nl = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[482])))
	nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if iy == 0 {
		goto dr
	}
	nn = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, e, ix)
	a = m.M
	bI = nn
ds:
	if bI != 0 {
		goto dt
	}
	d1 = h
	d2 = B
	d3 = b
	d4 = d
	d5 = f
	d6 = e
	d7 = g
	d8 = c
	d9 = 346
	ea = z
	eb = C
	ec = bi
	ed = D
	ee = E
	goto L
dr:
	no = m.Env.PyObject_GetAttr(m, e, ix)
	a = m.M
	bI = no
	goto ds
dt:
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(iz <= 1073741823) {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	if iA != 0 {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = B
	O = bI
	aU = c
	P = z
	aV = C
	Q = D
	R = E
	goto o
bH:
	ns = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[482])))
	nt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if iG == 0 {
		goto du
	}
	nu = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, j, iF, O)
	a = m.M
	iH = nu
dv:
	if 0 <= iH {
		goto dw
	}
	bJ = 352
t:
	at = h
	au = N
	av = R
	aa = b
	aw = d
	ax = f
	ay = O
	az = g
	aA = bJ
	aB = P
	aC = aU
	aD = aV
	aE = Q
	aF = j
	goto f
du:
	nv = m.Env.PyObject_SetAttr(m, j, iF, O)
	a = m.M
	iH = nv
	goto dv
dw:
	nw = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[480])))
	nx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(nx)+76))
	if iJ == 0 {
		goto dx
	}
	ny = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, j, iI, R)
	a = m.M
	iK = ny
dy:
	if 0 <= iK {
		goto dz
	}
	bJ = 353
	goto t
dx:
	nz = m.Env.PyObject_SetAttr(m, j, iI, R)
	a = m.M
	iK = nz
	goto dy
dz:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[468])))
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+76))
	if iM == 0 {
		goto dA
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, j, iL, P)
	a = m.M
	iN = nC
dB:
	if 0 <= iN {
		goto dC
	}
	bJ = 354
	goto t
dA:
	nD = m.Env.PyObject_SetAttr(m, j, iL, P)
	a = m.M
	iN = nD
	goto dB
dC:
	nE = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[478])))
	nF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if iP == 0 {
		goto dD
	}
	nG = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, j, iO, Q)
	a = m.M
	iQ = nG
dE:
	if 0 <= iQ {
		goto dF
	}
	bJ = 355
	goto t
dD:
	nH = m.Env.PyObject_SetAttr(m, j, iO, Q)
	a = m.M
	iQ = nH
	goto dE
dF:
	nI = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[481])))
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if iS == 0 {
		goto dG
	}
	nK = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, j, iR, N)
	a = m.M
	iT = nK
dH:
	if 0 <= iT {
		goto dI
	}
	bJ = 356
	goto t
dG:
	nL = m.Env.PyObject_SetAttr(m, j, iR, N)
	a = m.M
	iT = nL
	goto dH
dI:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iU + 1
dJ:
	cb = h
	cc = N
	cd = R
	a8 = b
	c0 = j
	c1 = d
	c2 = f
	c3 = O
	ce = g
	c4 = P
	cf = aU
	cg = aV
	ch = Q
	ci = j
	goto bA
bE:
	i3 = 107136
	goto bF
by:
	i7 = bK
	i8 = bL
	i9 = bM
	d0 = bN
	ja = bO
	jb = bP
	jc = bQ
	jd = bR
	je = bS
	jf = bT
	jg = 0
	jh = bV
	ji = bW
	goto am
}
func Fn9426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, D, E, O, F, P, aR, aS, aT, aU, Q, aV, aW int32
	var aX, q, aY, aZ, a0, r, R, S, G, T, U, H, V, a1, W, a2 int32
	var a3, s, c, X, e, Y, a4, a5, a6, j, a7, Z, aa, ab, a8, a9 int32
	var ba, t, ac, ad, ae, af, ag, ah, bb, bc, bd, be, bf, f, ai, aj int32
	var ak, al, u, am, bg, bh, bi, an, bj, d, bk, bl, v, k, ao, ap int32
	var aq, ar, bm, bn, as, bo, I, bp, at, au, l, g, n, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, J, K, w, L, aE, aF, x, y, z, aG int32
	var aH, h, i, aI, o, A, aJ, aK, B, aL, aM, C, aN, aO, p int32
	var bq int64
	_, _, _, _, _, _ = a0, a6, a7, ba, bd, bi
	aP = m.G0
	b = aP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	bq = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	if l3 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 53716
	a7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	Z = j + 7696
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 1 {
		goto z
	}
	aa = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if l2 < 1 {
		goto B
	}
	ab = j + 29060
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, j+106516, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ae = m.G1
	Fn9206(m, ae+53681, 428, ae+3054)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		p = o
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		p = o
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = o
	goto c
a:
	aI = m.G1
	Fn9206(m, aI+53681, h, aI+3054)
	a = m.M
	o = 0
	A = i
	goto l
D:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ag != 0 {
		goto F
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 8974
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ah+67619, b+48)
	a = m.M
	J = 0
	K = 429
	w = e
	L = c
G:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if J == 0 {
		h = K
		i = L
		goto a
	}
	x = J
	y = K
	z = L
H:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		h = y
		i = z
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		h = y
		i = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = y
	i = z
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
I:
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if e != 0 {
		goto D
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 59317
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, Y+67619, b+32)
	a = m.M
	h = 429
	i = c
	goto a
i:
	switch l2 + -1 {
	case 0:
		U = 1
		goto o
	case 1:
		goto J
	default:
		goto w
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
j:
	aR = m.G1
	aS = Fn9357(m, l3, l1+l2<<2, b+112, b+104, l2, D, aR+53716)
	a = m.M
	if aS < 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT != 0 {
		goto K
	}
	aU = m.G14
	Q = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Q {
		goto L
	}
	aV = m.G14
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q + 1
L:
	aW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
K:
	if l2 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aX != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q + 53716
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q + 107136
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+106516, b+80)
	a = m.M
	goto e
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto j
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto k
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	if U == 0 {
		goto d
	}
	a1 = m.G14
	W = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < W {
		goto P
	}
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a2))) = W + 1
P:
	a3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto d
J:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	U = 0
	goto o
x:
	Z = j + 8377
	goto y
z:
	aa = 1
	goto A
B:
	ab = j + 107136
	goto C
p:
	h = 430
	i = f
	goto a
R:
	x = d
	y = 430
	z = f
	goto H
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bf, b+112, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		h = 429
		i = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if u == 0 {
		am = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = am + 7252
		bg = m.G17
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		bi = m.Env.PyErr_Format(m, bh, am+67619, b+64)
		a = m.M
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		d = u
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	bj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = bj
S:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G32
	if bk != bl {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bn = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[486])))
	if as == 0 {
		goto W
	}
	au = b + 112
	l = k
	g = as
	n = v
	av = 2
X:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
Y:
	ax = m.Env.PyObject_Vectorcall(m, n, au, av, g)
	a = m.M
	if l == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if ax == 0 {
		goto p
	}
	o = ax
	A = f
	goto l
W:
	J = v
	K = 430
	w = k
	L = f
	goto G
T:
	bo = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[486])))
	if at == I {
		goto R
	}
	au = b + 116
	l = I
	g = at
	n = d
	av = -2147483647
	goto X
}
func Fn10452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iQ, b, da, iR, b2, b3, db, b4, dc, iS, iT, dd, iU, de, iV, df int32
	var b5, iW, bo, iX, iY, iZ, bp, dg, dh, bq, di, b6, b7, dj, i0, dk int32
	var i1, dl, j, f, dm, br, d, aF, i2, dn, do, dp, i3, i4, i5, bs int32
	var dq, dr, ds, i6, dt, i7, du, i8, i9, aa, ja, dv, jb, dw, jc, jd int32
	var ab, je, dx, b8, bt, jf, jg, jh, dy, z, dz, dA, ji, dB, jj, dC int32
	var jk, jl, ao, jm, dD, bu, jn, jo, jp, dE, ac, dF, dG, jq, jr, dH int32
	var js, jt, dI, dJ, dK, dL, dM, A, dN, dO, aT, dP, dQ, dR, dS, dT int32
	var bv, dU, ju, jv, dV, dW, jw, jx, dX, jy, dY, jz, jA, b9, jB, jC int32
	var dZ, jD, d0, jE, h, d1, ca, jF, jG, aG, d2, d3, g, d4, d5, d6 int32
	var jH, bw, cb, d7, d8, jI, d9, ea, bx, B, C, cc, eb, jJ, i, ec int32
	var ed, jK, jL, ee, ef, by, eg, jM, eh, cd, ei, ej, aU, jN, jO, jP int32
	var jQ, ek, el, em, jR, jS, jT, bz, en, ce, eo, ep, cf, eq, aV, aW int32
	var er, es, o, et, eu, jU, cg, ap, aX, jV, jW, ev, ew, ex, ey, ez int32
	var c, e, eA, eB, eC, eD, jX, aY, jY, jZ, ch, j0, j1, j2, j3, eE int32
	var D, j4, j5, j6, j7, j8, ci, eF, eG, eH, eI, E, eJ, j9, aZ, ka int32
	var kb, cj, kc, kd, ke, kf, eK, F, kg, kh, ki, kj, kk, ck, eL, eM int32
	var eN, eO, kl, km, kn, eP, ko, eQ, kp, kq, a0, kr, ks, kt, t, eR int32
	var eS, eT, eU, ku, kv, kw, kx, G, eV, eW, ky, cl, eX, bA, kz, kA int32
	var kB, eY, p, eZ, e0, e1, kC, cm, kD, a1, e2, e3, kE, kF, kG, e4 int32
	var aq, cn, co, aH, e5, e6, kH, bB, kI, kJ, kK, e7, ad, e8, e9, kL int32
	var kM, fa, kN, kO, fb, fc, fd, fe, ff, H, fg, fh, fi, fj, fk, bC int32
	var fl, kP, kQ, cp, kR, kS, kT, kU, fm, I, kV, kW, kX, kY, kZ, cq int32
	var fn, fo, fp, fq, k0, k1, k2, fr, k3, fs, k4, k5, u, ft, fu, fv int32
	var fw, k6, k7, k8, k9, J, fx, fy, la, cr, fz, bD, lb, lc, ld, fA int32
	var q, fB, fC, fD, le, fE, fF, fG, bE, lf, lg, fH, fI, fJ, cs, lh int32
	var li, lj, lk, ll, a2, lm, ln, ct, lo, lp, lq, lr, fK, K, ls, lt int32
	var lu, lv, lw, cu, fL, fM, fN, fO, lx, ly, lz, fP, lA, fQ, lB, lC int32
	var v, fR, fS, fT, fU, lD, lE, lF, lG, L, fV, fW, lH, cv, fX, bF int32
	var lI, lJ, lK, fY, r, fZ, f0, f1, lL, cw, lM, a3, f2, f3, lN, lO int32
	var lP, f4, ar, cx, cy, aI, f5, f6, lQ, bG, lR, lS, lT, f7, ae, f8 int32
	var f9, lU, lV, ga, lW, lX, gb, gc, gd, ge, gf, N, gg, gh, gi, gj int32
	var gk, bH, gl, lY, lZ, l4, gm, l5, gn, l6, l7, as, gp, gq, gr, gs int32
	var l8, l9, ma, mb, gt, gu, mc, gv, md, gw, me, mf, w, gx, gy, gz int32
	var gA, mg, mh, mi, mj, O, gB, gC, mk, cz, gD, bI, ml, mm, mn, gE int32
	var P, gF, gG, mo, gH, cA, bJ, mp, mq, mr, gI, af, ms, mt, gJ, mu int32
	var mv, gK, gL, gM, gN, gO, Q, gP, gQ, gR, gS, gT, bK, gU, mw, mx int32
	var gV, gW, gX, my, gY, mz, gZ, mA, mB, x, g0, g1, g2, g3, mC, mD int32
	var mE, mF, k, g4, g5, g6, mG, mH, g7, g8, g9, mI, cB, bL, ha, s int32
	var hb, bM, hc, mJ, mK, hd, he, hf, hg, hh, cC, at, mL, mM, ag, hi int32
	var hj, hk, hl, mN, mO, hm, mP, mQ, hn, ho, hp, hq, hr, R, hs, ht int32
	var hu, hv, hw, bN, hx, mR, mS, hy, hz, hA, hB, hC, bO, bP, hD, hE int32
	var hF, S, T, U, V, hG, hH, a4, hI, hJ, hK, cD, cE, cF, cG, W int32
	var X, Y, cH, hL, hM, hN, cI, cJ, l, n, hO, mT, mU, cK, cL, cM int32
	var hP, hQ, mV, cN, mW, a5, hR, hS, mX, mY, mZ, hT, Z, m0, m1, cO int32
	var cP, hU, hV, hW, hX, a6, aJ, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var h7, m2, h8, h9, m3, m4, m5, cQ, bQ, bR, bS, bT, ia, ib, ic, id int32
	var ie, ig, ih, ii, y, ah, ai, aj, ak, al, am, an, ij, ik, a7, cR int32
	var cS, cT, cU, cV, cW, cX, aK, aL, aM, aN, aO, aP, aQ, aR, aS, il int32
	var im, a8, a9, ba, bb, bc, bd, be, bf, au, av, aw, ax, ay, az, aA int32
	var aB, in, io, bU, bV, bW, bX, bY, aC, aD, ip, iq, ir, is, it, cY int32
	var cZ, c0, iu, iv, iw, ix, iy, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var iz, bg, bh, aE, bi, bZ, bj, bk, bl, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, b0, iM, iN, b1, iO, iP, bm, bn int32
	var m6 int64
	_, _, _, _, _, _ = iZ, i2, i5, jQ, jT, m5
	iQ = m.G0
	b = iQ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	da = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	m6 = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m6
	if l3 == 0 {
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto t
	}
	if b2 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto bI
	default:
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 58861
	i2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bK
	}
	dn = aF + 7696
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto bM
	}
	do = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto bO
	}
	dp = aF + 29060
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	i3 = m.G16
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, aF+106516, b)
	a = m.M
g:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto u
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
u:
	ds = m.G1
	Fn10311(m, ds+58841, 420, ds+2132)
	a = m.M
	bm = b
	bn = 0
h:
	m.G0 = bm + 144
	return bn
X:
	if bk == 0 {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	if bl == 0 {
		goto w
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iC {
		goto w
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iD
	if iD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bi == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iE {
		goto x
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iF
	if iF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iG {
		goto y
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iH
	if iH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iI {
		goto z
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iJ
	if iJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		goto Y
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	if b0 == 0 {
		goto A
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iM {
		goto A
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iN
	if iN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)+116))
	if b1 == 0 {
		bm = aE
		bn = bj
		goto h
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iO {
		bm = aE
		bn = bj
		goto h
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iP
	if iP != 0 {
		bm = aE
		bn = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bm = aE
	bn = bj
	goto h
B:
	iz = m.G1
	Fn10311(m, iz+58841, c8, iz+2132)
	a = m.M
	bg = c1
	bh = c2
	aE = c3
	bi = c4
	bZ = c5
	bj = c6
	bk = c7
	bl = c9
	goto X
Z:
	iy = 0
	c1 = iy
	c2 = iy
	c3 = b
	c4 = iu
	c5 = iv
	c6 = br
	c7 = d
	c8 = iw
	c9 = ix
	goto B
C:
	iu = 0
	iv = cY
	iw = cZ
	ix = c0
	goto Z
aa:
	cY = j
	cZ = it
	c0 = 0
	goto C
bQ:
	i6 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[489])))
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if du == 0 {
		goto bR
	}
	i8 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	aa = i8
bS:
	if aa != 0 {
		goto bT
	}
	it = 424
	goto aa
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dm {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dm + 1
bU:
	br = 0
	d = m.Env.PyList_New(m, br)
	a = m.M
	if d != 0 {
		goto bQ
	}
	it = 423
	goto aa
U:
	switch l2 + -1 {
	case 0:
		b6 = 0
		goto ab
	case 1:
		goto bV
	default:
		goto bJ
	}
t:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dg {
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dh
	if dh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto g
V:
	iS = m.G1
	iT = Fn10403(m, l3, l1+l2<<2, b+120, b+112, l2, b2, iS+58861)
	a = m.M
	if iT < 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dd != 0 {
		b5 = dd
		goto bW
	}
	iU = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < de {
		goto bX
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = de + 1
bX:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	b5 = df
bW:
	if l2 != 0 {
		j = b5
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iW != 0 {
		j = b5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 58861
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 107136
	iX = m.G16
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, bo+106516, b+80)
	a = m.M
	goto t
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dc + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	goto V
bI:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < db {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = db + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	goto W
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dj {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dj + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if b6 != 0 {
		j = b6
		goto i
	}
	i0 = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < dk {
		goto b1
	}
	i1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i1))) = dk + 1
b1:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	j = dl
	goto i
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < di {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	b6 = bq
	goto ab
bK:
	dn = aF + 8377
	goto bL
bM:
	do = 1
	goto bN
bO:
	dp = aF + 107136
	goto bP
bR:
	i9 = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	aa = i9
	goto bS
bT:
	ja = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[490])))
	jb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if dw == 0 {
		goto b3
	}
	jc = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, f, dv)
	a = m.M
	ab = jc
b4:
	if ab != 0 {
		goto b5
	}
	cY = j
	cZ = 427
	c0 = aa
	goto C
b3:
	jd = m.Env.PyObject_GetAttr(m, f, dv)
	a = m.M
	ab = jd
	goto b4
b5:
	je = m.G1
	dx = 427
	b8 = 0
	bt = m.Env.PyObject_Str(m, ab)
	a = m.M
	if bt == b8 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[491])))
	jg = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	jh = m.G33
	if jg == jh {
		z = bt
		goto b6
	}
	dy = Fn10421(m, bt, jf)
	a = m.M
	if dy == 0 {
		bQ = ab
		bR = b8
		bS = j
		bT = dx
		goto j
	}
	z = dy
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	ji = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[492])))
	jj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if dC == 0 {
		goto b7
	}
	jk = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, f, dB)
	a = m.M
	ao = jk
b8:
	if ao != 0 {
		goto b9
	}
	dN = 0
	dO = 427
ca:
	aT = 0
	aK = aT
	aL = dN
	aM = aT
	aN = aT
	aO = j
	aP = dO
	aQ = z
	aR = aT
	aS = aT
D:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < il {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = im
	if im != 0 {
		a8 = aK
		a9 = aL
		ba = aM
		bb = aN
		bc = aO
		bd = aP
		be = aR
		bf = aS
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	a8 = aK
	a9 = aL
	ba = aM
	bb = aN
	bc = aO
	bd = aP
	be = aR
	bf = aS
E:
	if a9 == 0 {
		bU = a8
		bV = ba
		bW = bb
		bX = bc
		bY = bd
		aC = be
		aD = bf
		goto F
	}
	au = a8
	av = a9
	aw = ba
	ax = bb
	ay = bc
	az = bd
	aA = be
	aB = bf
k:
	in = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < in {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = io
	if io != 0 {
		bU = au
		bV = aw
		bW = ax
		bX = ay
		bY = az
		aC = aA
		aD = aB
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bU = au
	bV = aw
	bW = ax
	bX = ay
	bY = az
	aC = aA
	aD = aB
F:
	if aC == 0 {
		goto G
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ip {
		goto G
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iq
	if iq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	if aD == 0 {
		goto H
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ir {
		goto H
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = is
	if is != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	c1 = bV
	c2 = bW
	c3 = b
	c4 = bU
	c5 = bX
	c6 = br
	c7 = d
	c8 = bY
	c9 = aa
	goto B
ad:
	cX = 0
	if cV == cX {
		a8 = a7
		a9 = a7
		ba = cR
		bb = cS
		bc = cT
		bd = cU
		be = cW
		bf = cX
		goto E
	}
	aK = a7
	aL = a7
	aM = cR
	aN = cS
	aO = cT
	aP = cU
	aQ = cV
	aR = cW
	aS = cX
	goto D
e:
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	a7 = ah
	cR = ai
	cS = aj
	cT = ak
	cU = al
	cV = an
	cW = am
	goto ad
af:
	ii = 0
	y = ib
	ah = ic
	ai = id
	aj = ie
	ak = ig
	al = ih
	am = ii
	an = ii
	goto e
j:
	ia = 0
	ib = bQ
	ic = bR
	id = ia
	ie = ia
	ig = bS
	ih = bT
	goto af
b7:
	jl = m.Env.PyObject_GetAttr(m, f, dB)
	a = m.M
	ao = jl
	goto b8
ag:
	cQ = 0
	y = ao
	ah = cQ
	ai = dD
	aj = cQ
	ak = j
	al = 427
	am = cQ
	an = z
	goto e
cb:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dT <= bv {
		goto aj
	}
	if bv <= dT>>1 {
		goto aj
	}
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dU + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv + 1
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ju+bv<<2))) = A
cd:
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto ak
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	jw = m.G5
	if j != jw {
		h = j
		goto al
	}
	jx = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[493])))
	jy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dY == 0 {
		goto ce
	}
	jz = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, f, dX)
	a = m.M
	b9 = jz
cf:
	jB = m.G5
	if b9 != 0 {
		goto cg
	}
	cY = jB
	cZ = 431
	c0 = aa
	goto C
b9:
	jm = m.G1
	dD = 0
	bu = m.Env.PyObject_Str(m, ao)
	a = m.M
	if bu == dD {
		goto ag
	}
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[491])))
	jo = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jp = m.G33
	if jo == jp {
		ac = bu
		goto ch
	}
	dE = Fn10421(m, bu, jn)
	a = m.M
	if dE == 0 {
		goto ag
	}
	ac = dE
ch:
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	dH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	js = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	dJ = 25
	dK = 31
	dL = 2
	dM = 7
	A = Fn10422(m, b+120, 3, js+jt+1, dI<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dI)>>(uint(dL)%32))&dM|(dH<<(uint(dJ)%32)>>(uint(dK)%32)+int32(uint32(dH)>>(uint(dL)%32))&dM))
	a = m.M
	if A != 0 {
		goto cb
	}
	dN = ac
	dO = 427
	goto ca
aj:
	jv = m.Env.PyList_Append(m, d, A)
	a = m.M
	if jv != -1 {
		goto cd
	}
	bQ = A
	bR = 0
	bS = j
	bT = 427
	goto j
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d1 + 1
ci:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, jG, b+136, int32(-2147483647), ca)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		goto an
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if aG != 0 {
		goto cj
	}
	iu = ca
	iv = h
	iw = 432
	ix = aa
	goto Z
ce:
	jA = m.Env.PyObject_GetAttr(m, f, dX)
	a = m.M
	b9 = jA
	goto cf
cg:
	jC = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dZ {
		goto ao
	}
	jD = m.G5
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	if d0 != 0 {
		goto ao
	}
	jE = m.G5
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
ao:
	h = b9
	goto al
cj:
	g = m.Env.PySequence_List(m, aG)
	a = m.M
	if g == 0 {
		bQ = aG
		bR = 0
		bS = h
		bT = 432
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ap:
	d6 = 0
	jH = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(d6 <= jH) {
		bw = 0
		au = d6
		av = g
		aw = bw
		ax = bw
		ay = h
		az = 432
		aA = bw
		aB = bw
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		d8 = cb
		goto ck
	}
	d7 = cb + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	d8 = d7
ck:
	jI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jI {
		goto cl
	}
	d9 = 0
	cK = d9
	cL = d8
	cM = d9
cm:
	if 1073741823 < cL {
		goto aq
	}
	hP = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hP
	if hP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	hQ = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[496])))
	cN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[497])))
	mW = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mV, cN, mW)
	a = m.M
	if a5 == 0 {
		goto cn
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hR {
		Z = a5
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR + 1
	Z = a5
ar:
	m0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m1 = m.G32
	if m0 == m1 {
		goto co
	}
	a6 = Z
	aJ = 0
	hY = b + 140
	hZ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	h0 = Fn10303(m, a6, hY, hZ)
	a = m.M
	if aJ == 0 {
		goto I
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto I
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	h3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h3 {
		goto as
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h4
	if h4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
as:
	if h0 == 0 {
		goto J
	}
	bg = cK
	bh = cM
	aE = b
	bi = g
	bZ = h
	bj = h0
	bk = d
	bl = aa
	goto X
at:
	h6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h6 {
		goto au
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h7
	if h7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	m2 = Fn10423(m)
	a = m.M
	if m2 != 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h5
	h8 = m.G1
	if ap != 0 {
		goto cr
	}
	h9 = 29060
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8 + h9
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, h8+55638, b+64)
	a = m.M
cq:
	a7 = g
	cR = B
	cS = C
	cT = h
	cU = 433
	cV = ap
	cW = 0
	goto ad
cl:
	ea = b + 140
	bx = 0
	B = bx
	C = bx
	cc = bx
	eb = bx
ct:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(jJ+cc)))
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
cu:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jK = m.G13
	if ed == jK {
		goto cv
	}
	jL = m.G11
	if ed != jL {
		goto cw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ee != 2 {
		aU = ee
		goto av
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eg {
		eh = ef
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eg + 1
	jM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = jM
cx:
	cd = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ei <= 1073741823 {
		ep = by
		cf = cd
		eq = ei
		goto aw
	}
	aV = by
	aW = cd
ax:
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		c = aV
		e = aW
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = es
	if es == 0 {
		ex = aV
		ey = i
		ez = aW
		goto ay
	}
	c = aV
	e = aW
l:
	if B == 0 {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto K
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if C == 0 {
		goto L
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	jX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[498])))
	jY = m.G5
	if aY != jY {
		goto cy
	}
	jZ = m.G5
	if e != jZ {
		goto m
	}
a:
	hO = eb + 1
	mT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hO < mT {
		B = c
		C = e
		cc = cc + 4
		eb = hO
		goto ct
	}
	mU = *(*int32)(unsafe.Add(a, uint32(g)))
	cK = c
	cL = mU
	cM = e
	goto cm
ay:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	c = ex
	e = ez
	goto l
cz:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	jU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(jU)+112))
	ap = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap != 0 {
		goto cA
	}
	h5 = 0
	goto at
aA:
	ib = i
	ic = g
	id = B
	ie = C
	ig = h
	ih = 433
	goto af
cw:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto cz
	}
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = eq + 1
	aV = ep
	aW = cf
	goto ax
cB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = en + 1
cC:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741824 <= eo {
		aV = bz
		aW = ce
		goto ax
	}
	ep = bz
	cf = ce
	eq = eo
	goto aw
av:
	if aU < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jN = m.G1
	jO = m.G34
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, jN+106600, b+32)
	a = m.M
	goto aA
cv:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej == 2 {
		goto cB
	}
	aU = ej
	goto av
cD:
	ek = 0
	if aU < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	el = m.G1
	if aU == 1 {
		goto cF
	}
	em = 29060
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	jR = m.G34
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, el+55638, b+48)
	a = m.M
cE:
	y = i
	ah = g
	ai = B
	aj = C
	ak = h
	al = 433
	am = 0
	an = ek
	goto e
cF:
	em = 107136
	goto cG
cA:
	aX = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aX == 0 {
		h5 = 1
		goto at
	}
	jV = m.T0[cg].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jW = Fn10418(m, jV, 2)
	a = m.M
	if !(0 <= jW) {
		aK = g
		aL = g
		aM = B
		aN = C
		aO = h
		aP = 433
		aQ = ap
		aR = aX
		aS = o
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ev {
		c = ap
		e = aX
		goto l
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		c = ap
		e = aX
		goto l
	}
	ex = ap
	ey = o
	ez = aX
	goto ay
b:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = l
	aA = 0
	aB = n
	goto k
aB:
	if eI != 0 {
		goto a
	}
	E = 0
	eJ = m.Env.PySequence_Contains(m, h, c)
	a = m.M
	if E <= eJ {
		goto cH
	}
	l = 436
	n = E
	goto b
m:
	eE = 434
	D = m.Env.PyObject_RichCompare(m, e, aY, int32(2))
	a = m.M
	if D != 0 {
		goto cI
	}
	l = eE
	n = 0
	goto b
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j0 = m.G25
	if ch == j0 {
		goto m
	}
	j1 = m.G27
	if ch != j1 {
		goto cJ
	}
	if e == aY {
		goto a
	}
	goto m
cJ:
	j2 = m.G33
	if ch != j2 {
		goto m
	}
	if e == aY {
		goto a
	}
	j3 = m.Env.PyUnicode_Equal(m, e, aY)
	a = m.M
	eI = base.B2i32(j3 != 0)
	goto aB
cI:
	j4 = m.G26
	if D == j4 {
		goto aC
	}
	j5 = m.G14
	if D == j5 {
		goto aC
	}
	j6 = m.G5
	if D != j6 {
		goto cK
	}
aC:
	j7 = m.G26
	ci = base.B2i32(D == j7)
cL:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	eH = 0
	if ci < eH {
		l = eE
		n = eH
		goto b
	}
	eI = ci
	goto aB
cK:
	j8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	ci = j8
	goto cL
cH:
	if eJ == 0 {
		goto a
	}
	j9 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[499])))
	ka = m.G5
	if aZ != ka {
		goto cM
	}
	kb = m.G5
	if c != kb {
		goto n
	}
M:
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+87)))
	if km&1 == 0 {
		goto aE
	}
	kn = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[493])))
	ko = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eQ == 0 {
		goto cN
	}
	kp = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	t = kp
cO:
	if t != 0 {
		goto cP
	}
	l = 439
	n = E
	goto b
N:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = cI
	aA = cJ
	aB = 0
	goto k
aF:
	hN = 0
	y = hL
	ah = g
	ai = c
	aj = e
	ak = h
	al = hM
	am = hN
	an = hN
	goto e
O:
	hL = cH
	hM = 439
	goto aF
c:
	au = g
	av = g
	aw = c
	ax = e
	ay = h
	az = W
	aA = X
	aB = Y
	goto k
P:
	y = cD
	ah = g
	ai = c
	aj = e
	ak = h
	al = cE
	am = cF
	an = cG
	goto e
aG:
	y = p
	ah = g
	ai = c
	aj = e
	ak = h
	al = co
	am = 0
	an = aH
	goto e
aH:
	cD = hI
	cE = hJ
	cF = hK
	cG = 0
	goto P
f:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto a
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hG {
		goto a
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hH
	if hH != 0 {
		goto a
	}
	a4 = H
	goto f
d:
	aK = g
	aL = g
	aM = c
	aN = e
	aO = h
	aP = S
	aQ = T
	aR = U
	aS = V
	goto D
aJ:
	S = hD
	T = hE
	U = hF
	V = 0
	goto d
o:
	hD = bO
	hE = bP
	hF = 0
	goto aJ
aK:
	hB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hB {
		goto a
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hC
	if hC != 0 {
		goto a
	}
	a4 = R
	goto f
aL:
	hA = 0
	y = hz
	ah = g
	ai = c
	aj = e
	ak = h
	al = hy
	am = hA
	an = hA
	goto e
p:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[500])))
	ag = m.Env.PyObject_Format(m, at, mM)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hi {
		goto aM
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hj
	if hj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	hk = 441
	hl = 0
	if ag != 0 {
		goto cQ
	}
	S = hk
	T = q
	U = 0
	V = hl
	goto d
aN:
	ll = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[501])))
	lm = m.G5
	if a2 != lm {
		goto cR
	}
	ln = m.G5
	if c != ln {
		goto q
	}
Q:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+87)))
	if ly&16 == 0 {
		goto aO
	}
	lz = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[493])))
	lA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fQ == 0 {
		goto cS
	}
	lB = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, f, fP)
	a = m.M
	v = lB
cT:
	if v != 0 {
		goto cU
	}
	l = 443
	n = E
	goto b
r:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(k0)+87)))
	if k1&1 == 0 {
		goto aN
	}
	k2 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[493])))
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fs == 0 {
		goto cV
	}
	k4 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, f, fr)
	a = m.M
	u = k4
cW:
	if u != 0 {
		goto cX
	}
	l = 441
	n = E
	goto b
aP:
	if fq == 0 {
		goto aN
	}
	goto r
s:
	fm = 440
	I = m.Env.PyObject_RichCompare(m, c, a0, int32(2))
	a = m.M
	if I == 0 {
		l = fm
		n = E
		goto b
	}
	kV = m.G26
	if I == kV {
		goto aQ
	}
	kW = m.G14
	if I == kW {
		goto aQ
	}
	kX = m.G5
	if I != kX {
		goto cY
	}
aQ:
	kY = m.G26
	cq = base.B2i32(I == kY)
cZ:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	fp = 0
	if cq < fp {
		cI = fm
		cJ = fp
		goto N
	}
	fq = cq
	goto aP
c0:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = m.G25
	if cp == kR {
		goto s
	}
	kS = m.G27
	if cp != kS {
		goto c1
	}
	if c == a0 {
		goto r
	}
	goto s
cN:
	kt = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	t = kt
	goto cO
aE:
	kq = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[502])))
	kr = m.G5
	if a0 != kr {
		goto c0
	}
	ks = m.G5
	if c != ks {
		goto s
	}
	goto r
aS:
	if eO == 0 {
		goto aE
	}
	goto M
n:
	eK = 438
	F = m.Env.PyObject_RichCompare(m, c, aZ, int32(2))
	a = m.M
	if F == 0 {
		l = eK
		n = E
		goto b
	}
	kg = m.G26
	if F == kg {
		goto aT
	}
	kh = m.G14
	if F == kh {
		goto aT
	}
	ki = m.G5
	if F != ki {
		goto c2
	}
aT:
	kj = m.G26
	ck = base.B2i32(F == kj)
c3:
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		goto aU
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eM
	if eM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	eN = 0
	if ck < eN {
		cI = eK
		cJ = eN
		goto N
	}
	eO = ck
	goto aS
cM:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = m.G25
	if cj == kc {
		goto n
	}
	kd = m.G27
	if cj != kd {
		goto c4
	}
	if c == aZ {
		goto M
	}
	goto n
c4:
	ke = m.G33
	if cj != ke {
		goto n
	}
	if c == aZ {
		goto M
	}
	kf = m.Env.PyUnicode_Equal(m, c, aZ)
	a = m.M
	eO = base.B2i32(kf != 0)
	goto aS
c2:
	kk = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ck = kk
	goto c3
cP:
	eR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	if eT == 0 {
		goto aV
	}
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if eU == 0 {
		goto aV
	}
	ku = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, t, c)
	a = m.M
	G = ku
aW:
	if G == 0 {
		cH = t
		goto O
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aX:
	ky = m.G1
	cl = 0
	eX = 439
	bA = m.Env.PyObject_Str(m, G)
	a = m.M
	if bA == cl {
		W = eX
		X = G
		Y = cl
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[491])))
	kA = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kB = m.G33
	if kA == kB {
		p = bA
		goto c5
	}
	eY = Fn10421(m, bA, kz)
	a = m.M
	if eY == 0 {
		W = eX
		X = G
		Y = cl
		goto c
	}
	p = eY
c5:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aY
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	e1 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[496])))
	cm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[503])))
	kD = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cm, kD)
	a = m.M
	if a1 == 0 {
		goto c6
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		aq = a1
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = e2 + 1
	aq = a1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cn
	co = 439
	aH = Fn10303(m, aq, ea, -2147483647)
	a = m.M
	if aH == cn {
		cD = p
		cE = co
		cF = aq
		cG = cn
		goto P
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		goto a0
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e6
	if e6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	kH = m.G1
	bB = m.Env.PyObject_Str(m, aH)
	a = m.M
	if bB == 0 {
		goto aG
	}
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[491])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	kK = m.G33
	if kJ == kK {
		ad = bB
		goto c7
	}
	e7 = Fn10421(m, bB, kI)
	a = m.M
	if e7 == 0 {
		goto aG
	}
	ad = e7
c7:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto a1
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a1:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	fa = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	kN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	fc = 25
	fd = 31
	fe = 2
	ff = 7
	H = Fn10422(m, b+120, 3, kN+kO+1, fb<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fb)>>(uint(fe)%32))&ff|(fa<<(uint(fc)%32)>>(uint(fd)%32)+int32(uint32(fa)>>(uint(fe)%32))&ff))
	a = m.M
	if H == 0 {
		hI = p
		hJ = co
		hK = ad
		goto aH
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto a2
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fi {
		goto a3
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	if fj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a3:
	fk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fk <= bC {
		goto a4
	}
	if bC <= fk>>1 {
		goto a4
	}
	fl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fl + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	kP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kP+bC<<2))) = H
	goto aI
aV:
	if eS == 0 {
		goto c9
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	if kv != 0 {
		kw = Fn10419(m, t, c)
		a = m.M
		G = kw
		goto aW
	}
c9:
	kx = Fn10420(m, t, c)
	a = m.M
	G = kx
	goto aW
c6:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto da
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e3, kF)
	a = m.M
	if kG == 0 {
		cH = p
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	e4 = Fn10304(m, cm)
	a = m.M
	if e4 == 0 {
		cH = p
		goto O
	}
	aq = e4
	goto aZ
a4:
	kQ = m.Env.PyList_Append(m, d, H)
	a = m.M
	if kQ != -1 {
		goto aI
	}
	bO = 439
	bP = H
	goto o
c1:
	kT = m.G33
	if cp != kT {
		goto s
	}
	if c == a0 {
		goto r
	}
	kU = m.Env.PyUnicode_Equal(m, c, a0)
	a = m.M
	fq = base.B2i32(kU != 0)
	goto aP
cY:
	kZ = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cq = kZ
	goto cZ
cV:
	k5 = m.Env.PyObject_GetAttr(m, f, fr)
	a = m.M
	u = k5
	goto cW
cX:
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+52))
	fv = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fv == 0 {
		goto a5
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == 0 {
		goto a5
	}
	k6 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, u, c)
	a = m.M
	J = k6
a6:
	if J != 0 {
		goto db
	}
	bO = 441
	bP = u
	goto o
a5:
	if fu == 0 {
		goto dc
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if k7 != 0 {
		k8 = Fn10419(m, u, c)
		a = m.M
		J = k8
		goto a6
	}
dc:
	k9 = Fn10420(m, u, c)
	a = m.M
	J = k9
	goto a6
db:
	fx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	la = m.G1
	cr = 0
	fz = 441
	bD = m.Env.PyObject_Str(m, J)
	a = m.M
	if bD == cr {
		W = fz
		X = J
		Y = cr
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[491])))
	lc = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ld = m.G33
	if lc == ld {
		q = bD
		goto dd
	}
	fA = Fn10421(m, bD, lb)
	a = m.M
	if fA == 0 {
		W = fz
		X = J
		Y = cr
		goto c
	}
	q = fA
dd:
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto a8
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	le = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if le&1 == 0 {
		goto de
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		at = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
	at = e
	goto p
de:
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if fF == 0 {
		goto R
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if fG == 0 {
		goto R
	}
	bE = m.T0[fG].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bE == 0 {
		goto R
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	lg = m.G27
	if lf == lg {
		at = bE
		goto p
	}
	fH = Fn10414(m, bE)
	a = m.M
	if fH != 0 {
		at = fH
		goto p
	}
	fI = 0
	S = 441
	T = q
	U = fI
	V = fI
	goto d
R:
	fJ = 441
	cs = 0
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh != cs {
		S = fJ
		T = q
		U = cs
		V = 0
		goto d
	}
	li = m.G1
	lj = m.G16
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	m.Env.PyErr_SetString(m, lk, li+77377)
	a = m.M
	S = fJ
	T = q
	U = cs
	V = 0
	goto d
S:
	hL = cC
	hM = 443
	goto aF
a9:
	y = r
	ah = g
	ai = c
	aj = e
	ak = h
	al = cy
	am = 0
	an = aI
	goto e
ba:
	hg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hg {
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hh
	if hh != 0 {
		goto a
	}
	a4 = N
	goto f
aO:
	l4 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[504])))
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gn == 0 {
		goto df
	}
	l6 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, f, gm)
	a = m.M
	as = l6
dg:
	if as != 0 {
		goto dh
	}
	l = 444
	n = E
	goto b
bb:
	if fO == 0 {
		goto aO
	}
	goto Q
q:
	fK = 442
	K = m.Env.PyObject_RichCompare(m, c, a2, int32(2))
	a = m.M
	if K == 0 {
		l = fK
		n = E
		goto b
	}
	ls = m.G26
	if K == ls {
		goto bc
	}
	lt = m.G14
	if K == lt {
		goto bc
	}
	lu = m.G5
	if K != lu {
		goto di
	}
bc:
	lv = m.G26
	cu = base.B2i32(K == lv)
dj:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bd
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	fN = 0
	if cu < fN {
		cI = fK
		cJ = fN
		goto N
	}
	fO = cu
	goto bb
cR:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lo = m.G25
	if ct == lo {
		goto q
	}
	lp = m.G27
	if ct != lp {
		goto dk
	}
	if c == a2 {
		goto Q
	}
	goto q
dk:
	lq = m.G33
	if ct != lq {
		goto q
	}
	if c == a2 {
		goto Q
	}
	lr = m.Env.PyUnicode_Equal(m, c, a2)
	a = m.M
	fO = base.B2i32(lr != 0)
	goto bb
di:
	lw = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	cu = lw
	goto dj
cS:
	lC = m.Env.PyObject_GetAttr(m, f, fP)
	a = m.M
	v = lC
	goto cT
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+52))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	if fT == 0 {
		goto be
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto be
	}
	lD = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	L = lD
bf:
	if L == 0 {
		cC = v
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto bg
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	lH = m.G1
	cv = 0
	fX = 443
	bF = m.Env.PyObject_Str(m, L)
	a = m.M
	if bF == cv {
		W = fX
		X = L
		Y = cv
		goto c
	}
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[491])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	lK = m.G33
	if lJ == lK {
		r = bF
		goto dl
	}
	fY = Fn10421(m, bF, lI)
	a = m.M
	if fY == 0 {
		W = fX
		X = L
		Y = cv
		goto c
	}
	r = fY
dl:
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto bh
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	f1 = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[496])))
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[505])))
	lM = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, cw, lM)
	a = m.M
	if a3 == 0 {
		goto dm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f2 {
		ar = a3
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f2 + 1
	ar = a3
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	cy = 443
	aI = Fn10303(m, ar, ea, -2147483647)
	a = m.M
	if aI == cx {
		cD = r
		cE = cy
		cF = ar
		cG = cx
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f5 {
		goto bj
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f6
	if f6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	lQ = m.G1
	bG = m.Env.PyObject_Str(m, aI)
	a = m.M
	if bG == 0 {
		goto a9
	}
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[491])))
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lT = m.G33
	if lS == lT {
		ae = bG
		goto dn
	}
	f7 = Fn10421(m, bG, lR)
	a = m.M
	if f7 == 0 {
		goto a9
	}
	ae = f7
dn:
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f8 {
		goto bk
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f9
	if f9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bk:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	ga = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	lW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	gc = 25
	gd = 31
	ge = 2
	gf = 7
	N = Fn10422(m, b+120, 3, lW+lX+1, gb<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(gb)>>(uint(ge)%32))&gf|(ga<<(uint(gc)%32)>>(uint(gd)%32)+int32(uint32(ga)>>(uint(ge)%32))&gf))
	a = m.M
	if N == 0 {
		hI = r
		hJ = cy
		hK = ae
		goto aH
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto bl
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gi {
		goto bm
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gj
	if gj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bm:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gk <= bH {
		goto bn
	}
	if bH <= gk>>1 {
		goto bn
	}
	gl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gl {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gl + 1
do:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bH + 1
	lY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lY+bH<<2))) = N
	goto ba
be:
	if fS == 0 {
		goto dp
	}
	lE = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if lE != 0 {
		lF = Fn10419(m, v, c)
		a = m.M
		L = lF
		goto bf
	}
dp:
	lG = Fn10420(m, v, c)
	a = m.M
	L = lG
	goto bf
dm:
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto dq
	}
	lN = m.G20
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, f3, lO)
	a = m.M
	if lP == 0 {
		cC = r
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	f4 = Fn10304(m, cw)
	a = m.M
	if f4 == 0 {
		cC = r
		goto S
	}
	ar = f4
	goto bi
bn:
	lZ = m.Env.PyList_Append(m, d, N)
	a = m.M
	if lZ != -1 {
		goto ba
	}
	bO = 443
	bP = N
	goto o
df:
	l7 = m.Env.PyObject_GetAttr(m, f, gm)
	a = m.M
	as = l7
	goto dg
dh:
	gp = 0
	gq = m.Env.PySequence_Contains(m, as, c)
	a = m.M
	if !(gp <= gq) {
		hD = 444
		hE = as
		hF = gp
		goto aJ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto bo
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	if gq != 1 {
		goto dr
	}
	l8 = m.G26
	if e == l8 {
		goto bp
	}
	l9 = m.G14
	if e == l9 {
		goto bp
	}
	ma = m.G5
	if e != ma {
		goto ds
	}
bp:
	mb = m.G26
	gX = base.B2i32(e == mb)
dt:
	if gX == 0 {
		goto a
	}
	my = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[493])))
	mz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gZ == 0 {
		goto du
	}
	mA = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, f, gY)
	a = m.M
	x = mA
dv:
	if x != 0 {
		goto dw
	}
	l = 446
	n = 0
	goto b
dr:
	mc = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[493])))
	md = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gw == 0 {
		goto dx
	}
	me = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, f, gv)
	a = m.M
	w = me
dy:
	if w != 0 {
		goto dz
	}
	l = 448
	n = 0
	goto b
ds:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gt <= gu {
		gX = gu
		goto dt
	}
	l = 445
	n = gt
	goto b
dx:
	mf = m.Env.PyObject_GetAttr(m, f, gv)
	a = m.M
	w = mf
	goto dy
dz:
	gx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+52))
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+56))
	if gz == 0 {
		goto bq
	}
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	if gA == 0 {
		goto bq
	}
	mg = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, w, c)
	a = m.M
	O = mg
br:
	if O != 0 {
		goto dA
	}
	bO = 448
	bP = w
	goto o
bq:
	if gy == 0 {
		goto dB
	}
	mh = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	if mh != 0 {
		mi = Fn10419(m, w, c)
		a = m.M
		O = mi
		goto br
	}
dB:
	mj = Fn10420(m, w, c)
	a = m.M
	O = mj
	goto br
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gB {
		goto bs
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gC
	if gC != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	mk = m.G1
	cz = 0
	gD = 448
	bI = m.Env.PyObject_Str(m, O)
	a = m.M
	if bI == cz {
		W = gD
		X = O
		Y = cz
		goto c
	}
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[491])))
	mm = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	mn = m.G33
	if mm == mn {
		P = bI
		goto dC
	}
	gE = Fn10421(m, bI, ml)
	a = m.M
	if gE == 0 {
		W = gD
		X = O
		Y = cz
		goto c
	}
	P = gE
dC:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto bt
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bt:
	mo = m.G1
	gH = 448
	cA = 0
	bJ = m.Env.PyObject_Str(m, e)
	a = m.M
	if bJ == cA {
		goto bu
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[491])))
	mq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	mr = m.G33
	if mq == mr {
		af = bJ
		goto dD
	}
	gI = Fn10421(m, bJ, mp)
	a = m.M
	if gI == 0 {
		goto bu
	}
	af = gI
dD:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	mu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	mv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	gL = 25
	gM = 31
	gN = 2
	gO = 7
	Q = Fn10422(m, b+120, 3, mu+mv+1, gK<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gK)>>(uint(gN)%32))&gO|(gJ<<(uint(gL)%32)>>(uint(gM)%32)+int32(uint32(gJ)>>(uint(gN)%32))&gO))
	a = m.M
	if Q != 0 {
		goto dE
	}
	S = gH
	T = P
	U = af
	V = cA
	goto d
bu:
	S = gH
	T = P
	U = 0
	V = cA
	goto d
dE:
	gP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gP {
		goto bv
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gQ
	if gQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bv:
	gR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gR {
		goto bw
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gS
	if gS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bw:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gT <= bK {
		goto bx
	}
	if bK <= gT>>1 {
		goto bx
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gU {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	mw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mw+bK<<2))) = Q
dG:
	gV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gV {
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gW
	if gW != 0 {
		goto a
	}
	a4 = Q
	goto f
bx:
	mx = m.Env.PyList_Append(m, d, Q)
	a = m.M
	if mx != -1 {
		goto dG
	}
	hy = 448
	hz = Q
	goto aL
du:
	mB = m.Env.PyObject_GetAttr(m, f, gY)
	a = m.M
	x = mB
	goto dv
dw:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+52))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+56))
	if g2 == 0 {
		goto by
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if g3 == 0 {
		goto by
	}
	mC = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, x, c)
	a = m.M
	k = mC
bz:
	g4 = 0
	if k == g4 {
		hf = x
		goto bA
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g5 {
		goto bB
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	mG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mH = m.G33
	if mG != mH {
		goto dH
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if g7 <= 1073741823 {
		goto dI
	}
	s = k
T:
	hb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hb <= bM {
		goto bC
	}
	if bM <= hb>>1 {
		goto bC
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hc + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bM + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mJ+bM<<2))) = s
dK:
	hd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hd {
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = he
	if he != 0 {
		goto a
	}
	a4 = s
	goto f
by:
	if g1 == 0 {
		goto dL
	}
	mD = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if mD != 0 {
		mE = Fn10419(m, x, c)
		a = m.M
		k = mE
		goto bz
	}
dL:
	mF = Fn10420(m, x, c)
	a = m.M
	k = mF
	goto bz
bA:
	S = 446
	T = hf
	U = 0
	V = g4
	goto d
bD:
	if 1073741823 < cB {
		s = bL
		goto T
	}
	ha = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ha
	if ha != 0 {
		s = bL
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = bL
	goto T
dH:
	g9 = m.Env.PyObject_Str(m, k)
	a = m.M
	if g9 != 0 {
		goto dM
	}
	W = 446
	X = k
	Y = 0
	goto c
dI:
	g8 = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = g8
	cB = g8
	bL = k
	goto bD
dM:
	mI = *(*int32)(unsafe.Add(a, uint32(k)))
	cB = mI
	bL = g9
	goto bD
bC:
	mK = m.Env.PyList_Append(m, d, s)
	a = m.M
	if mK == -1 {
		hf = s
		goto bA
	}
	goto dK
cQ:
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	hm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	mP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	R = Fn10422(m, b+120, 3, mP+mQ+1, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hm<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hm)>>(uint(hq)%32))&hr))
	a = m.M
	if R == 0 {
		S = hk
		T = q
		U = ag
		V = hl
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto bE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bE:
	hu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hu {
		goto bF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hv
	if hv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bF:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw <= bN {
		goto bG
	}
	if bN <= hw>>1 {
		goto bG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hx + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN + 1
	mR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mR+bN<<2))) = R
	goto aK
bG:
	mS = m.Env.PyList_Append(m, d, R)
	a = m.M
	if mS != -1 {
		goto aK
	}
	hy = 441
	hz = R
	goto aL
J:
	c1 = cK
	c2 = cM
	c3 = b
	c4 = g
	c5 = h
	c6 = br
	c7 = d
	c8 = 451
	c9 = aa
	goto B
cn:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto dO
	}
	mX = m.G20
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_GivenExceptionMatches(m, hS, mY)
	a = m.M
	if mZ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	hT = Fn10304(m, cN)
	a = m.M
	if hT == 0 {
		goto J
	}
	Z = hT
	goto ar
co:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hU {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hU + 1
dP:
	hV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hV + 1
dQ:
	hW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hW {
		goto bH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hX
	if hX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	a6 = cO
	aJ = cP
	hY = b + 136
	hZ = 2
	goto cp
cr:
	h9 = 107136
	goto cs
}
