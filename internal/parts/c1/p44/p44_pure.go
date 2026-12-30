//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p43"
	"unsafe"
)

func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dD, jQ, b, jR, cr, cs, dE, ct, jS, jT, af, bH, jU, jV, jW, bI int32
	var dF, q, dG, dH, jX, cu, jY, aO, dI, bJ, jZ, j0, j1, dJ, dK, dL int32
	var j2, j3, j4, dM, L, j5, j6, cv, cw, dN, dO, dP, dQ, dR, aP, as int32
	var dS, dT, c, dU, dV, dW, dX, dY, j7, cx, j8, aQ, dZ, d0, j9, ka int32
	var kb, d1, N, kc, kd, cy, cz, d2, d3, d4, d5, d6, aR, at, d7, j int32
	var d8, d9, ea, eb, ec, ke, kf, ed, ee, bK, ef, kg, eg, cA, eh, ei int32
	var aS, kh, ki, kj, kk, cB, ej, ek, el, kl, km, kn, bL, em, cC, en int32
	var eo, cD, ep, aT, aU, eq, er, r, es, et, eu, ko, cE, ag, aV, ev int32
	var kp, kq, ew, ex, ey, ez, eA, f, d, eB, eC, kr, ks, kt, ku, eD int32
	var eE, eF, aW, l, kv, eG, kw, kx, ky, kz, aX, cF, eH, eI, kA, eJ int32
	var kB, kC, kD, kE, kF, eK, kG, eL, kH, aY, eM, kI, eN, bM, eO, eP int32
	var kJ, kK, S, kL, eQ, kM, eR, kN, kO, A, cG, eS, eT, kP, au, eU int32
	var kQ, kR, eV, T, eW, eX, eY, kS, kT, eZ, kU, kV, kW, kX, kY, kZ int32
	var cH, cI, e0, e1, e2, e3, cJ, e4, aZ, e5, a0, e6, e7, e8, e9, bN int32
	var fa, fb, fc, k0, k1, fd, bO, fe, k2, k3, k4, k5, ff, bP, fg, fh int32
	var fi, k6, cK, k7, a1, fj, fk, k8, k9, la, fl, s, lb, fm, lc, fn int32
	var cL, ld, le, cM, fo, lf, lg, lh, li, fp, fq, C, fr, fs, lj, lk int32
	var ft, bQ, fu, ll, fv, lm, ln, lo, cN, bR, fw, fx, fy, fz, fA, fB int32
	var fC, lp, lq, lr, ls, lt, lu, lv, g, fD, fE, lw, lx, ly, lz, fF int32
	var fG, cO, n, lA, fH, cP, lB, lC, lD, lE, a2, cQ, fI, fJ, lF, fK int32
	var lG, lH, lI, lJ, lK, fL, lL, fM, lM, a3, fN, lN, fO, a4, fP, fQ int32
	var fR, lO, cR, lP, a5, fS, fT, lQ, lR, lS, fU, t, lT, fV, lU, fW int32
	var cS, lV, lW, cT, fX, lX, lY, lZ, l4, fY, fZ, D, f0, f1, l5, l6 int32
	var f2, bS, f3, l7, f4, l8, l9, ma, cU, bT, f5, f6, f7, f8, f9, ga int32
	var gb, mb, mc, md, me, mf, mg, mh, cV, bU, gc, gd, mi, cW, mj, a6 int32
	var ge, gf, mk, ml, mm, gg, O, mn, mo, cX, cY, gh, gi, gj, gk, a7 int32
	var gl, av, gm, k, gn, gp, gq, gr, gs, mp, mq, gt, gu, bV, gv, mr int32
	var gw, cZ, gx, gy, a8, ms, mt, mu, mv, c0, gz, gA, gB, mw, mx, my int32
	var bW, gC, c1, gD, c2, gE, gF, a9, ba, gG, gH, u, gI, gJ, mz, c3 int32
	var ah, bb, gK, mA, mB, gL, gM, gN, gO, gP, h, e, gQ, gR, gS, gT int32
	var mC, mD, gU, bX, gV, mE, mF, mG, mH, gW, bY, gX, gY, mI, mJ, mK int32
	var mL, gZ, g0, mM, g1, mN, g2, mO, mP, P, mQ, mR, U, mS, g3, mT int32
	var g4, mU, mV, Q, g5, g6, mW, mX, c4, c5, g7, g8, g9, ha, bc, hb int32
	var c6, hc, mY, mZ, aw, hd, he, m0, hf, hg, hh, hi, hj, c7, o, m1 int32
	var hk, m2, m3, m4, m5, bd, c8, hl, hm, m6, hn, m7, m8, m9, na, nb int32
	var ho, nc, hp, nd, be, hq, hr, ne, hs, bZ, ht, hu, nf, ng, V, nh int32
	var hv, ni, hw, nj, nk, B, hx, hy, nl, ax, hz, nm, nn, c9, W, hA int32
	var hB, hC, hD, no, np, hE, nq, nr, ns, nt, nu, nv, da, db, hF, hG int32
	var hH, hI, hJ, dc, hK, bf, bg, hL, hM, hN, hO, b0, hP, hQ, hR, hS int32
	var nw, dd, nx, bh, hT, hU, ny, nz, nA, hV, R, nB, hW, nC, hX, de int32
	var nD, nE, df, hY, nF, nG, nH, nI, hZ, h0, E, h1, h2, nJ, nK, h3 int32
	var b1, h4, nL, h5, nM, nN, nO, dg, b2, h6, h7, h8, h9, ia, ib, ic int32
	var nP, nQ, nR, nS, nT, nU, nV, i, id, ie, nW, nX, nY, nZ, ig, ih int32
	var dh, ai, ii, n0, di, n1, bi, ij, ik, n2, n3, n4, il, aj, im, in int32
	var io, ip, iq, ir, is, n5, n6, X, n7, n8, dj, dk, it, iu, iv, iw int32
	var ix, bj, dl, iy, p, iz, iA, iB, n9, oa, iC, iD, b3, iE, ob, iF int32
	var dm, iG, iH, bk, oc, od, oe, of, dn, iI, iJ, iK, og, oh, oi, b4 int32
	var iL, do, iM, iN, iO, dp, bl, bm, iP, iQ, v, iR, iS, oj, dq, ak int32
	var bn, iT, ok, ol, iU, iV, iW, iX, iY, al, ay, iZ, i0, i1, i2, om int32
	var am, b5, b6, i3, i4, i5, i6, i7, on, i8, i9, oo, op, oq, dr, ds int32
	var dt, ja, b7, b8, du, dv, dw, dx, jb, dy, dz, dA, dB, w, jc, jd int32
	var je, or, jf, jg, os, ot, ou, jh, F, G, H, I, J, ji, an, bo int32
	var bp, bq, br, bs, bt, jj, jk, ao, ap, aq, jl, K, jm, jn, jo, jp int32
	var jq, jr, ov, js, jt, ow, ox, oy, ju, bu, bv, bw, bx, by, bz, dC int32
	var Y, Z, aa, ab, ac, ad, ae, jv, jw, bA, bB, bC, bD, bE, bF, b9 int32
	var ca, cb, cc, cd, ce, jx, jy, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, jz, jA, aJ, aK, aL, aM, cf, cg, ch, ci, jB, jC, cj, ck, cl int32
	var jD, x, y, z, jE, jF, jG, cm, cn, aN, jH, jI, jJ, jK, co, cp int32
	var jL, jM, ar, cq, jN, jO, jP, bG int32
	var oz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jW, j1, kk, kn, kX, lt, mf, mv, my, nt, nT, of, oi, oq, ou, oy
	dD = 0
	jQ = m.G0
	b = jQ - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dD
	jR = m.G1
	oz = *(*int64)(unsafe.Add(a, uint32(jR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oz
	if l3 == dD {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr < 0 {
		goto f
	}
	if cr == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+240))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ + 40871
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ + 99017
	jZ = m.G26
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, bJ+98397, b+224)
	a = m.M
f:
	jP = m.G1
	Fn1009(m, jP+40844, 1975, jP+2354)
	a = m.M
	bG = 0
l:
	m.G0 = b + 288
	return bG
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq == 0 {
		bG = ar
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jN {
		bG = ar
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jO
	if jO != 0 {
		bG = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bG = ar
	goto l
W:
	jL = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jL {
		ar = cp
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jM
	if jM != 0 {
		ar = cp
		goto m
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	ar = cp
	goto m
E:
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jH {
		goto X
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jI
	if jI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aN == 0 {
		goto F
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if cm == 0 {
		ar = cn
		goto m
	}
	co = cm
	cp = cn
	goto W
Y:
	cm = jF
	cn = 0
	aN = jG
	goto E
a:
	jE = m.G1
	Fn1009(m, jE+40844, y, jE+2354)
	a = m.M
	jF = x
	jG = z
	goto Y
G:
	x = q
	y = 1980
	z = 0
	goto a
n:
	jD = m.G1
	Fn1009(m, jD+40844, cl, jD+2354)
	a = m.M
	jF = cj
	jG = ck
	goto Y
Z:
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		cj = cf
		ck = cg
		cl = ch
		goto n
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		cj = cf
		ck = cg
		cl = ch
		goto n
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	cj = cf
	ck = cg
	cl = ch
	goto n
h:
	if aM == 0 {
		cj = aJ
		ck = aK
		cl = aL
		goto n
	}
	cf = aJ
	cg = aK
	ch = aL
	ci = aM
	goto Z
o:
	jz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jz {
		aJ = aE
		aK = aG
		aL = aH
		aM = aI
		goto h
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jA
	if jA != 0 {
		aJ = aE
		aK = aG
		aL = aH
		aM = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aJ = aE
	aK = aG
	aL = aH
	aM = aI
	goto h
i:
	if aA == 0 {
		aJ = az
		aK = aB
		aL = aC
		aM = aD
		goto h
	}
	aE = az
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	goto o
aa:
	jx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jx {
		az = b9
		aA = ca
		aB = cb
		aC = cc
		aD = cd
		goto i
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jy
	if jy != 0 {
		az = b9
		aA = ca
		aB = cb
		aC = cc
		aD = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	az = b9
	aA = ca
	aB = cb
	aC = cc
	aD = cd
	goto i
p:
	if bF == 0 {
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		goto i
	}
	b9 = bA
	ca = bB
	cb = bC
	cc = bD
	cd = bE
	ce = bF
	goto aa
g:
	jv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jv {
		bA = Y
		bB = Z
		bC = aa
		bD = ab
		bE = ac
		bF = ad
		goto p
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw
	if jw != 0 {
		bA = Y
		bB = Z
		bC = aa
		bD = ab
		bE = ac
		bF = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bA = Y
	bB = Z
	bC = aa
	bD = ab
	bE = ac
	bF = ad
	goto p
q:
	dC = 0
	if bz == dC {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = dC
		bF = by
		goto p
	}
	Y = bu
	Z = bv
	aa = bw
	ab = bx
	ac = dC
	ad = by
	ae = bz
	goto g
ab:
	jq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jq {
		goto ac
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jr
	if jr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	ov = Fn1263(m)
	a = m.M
	if ov != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jp
	js = m.G1
	if ag != 0 {
		goto bR
	}
	jt = 26280
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = js + jt
	ow = m.G39
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_Format(m, ox, js+49410, b+208)
	a = m.M
bQ:
	ju = 0
	bu = q
	bv = ju
	bw = 0
	bx = 1980
	by = ju
	bz = ag
	goto q
ad:
	aE = f
	aF = jm
	aG = d
	aH = jn
	aI = jo
	goto o
c:
	x = f
	y = K
	z = d
	goto a
ae:
	K = 1984
	goto c
af:
	K = 1985
	goto c
ag:
	jm = C
	jn = 1985
	jo = jl
	goto ad
ah:
	x = g
	y = 1988
	z = d
	goto a
e:
	aE = g
	aF = ao
	aG = d
	aH = ap
	aI = aq
	goto o
j:
	jj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jj {
		goto ai
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jk
	if jk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	bu = bo
	bv = bp
	bw = bq
	bx = bs
	by = bt
	bz = br
	goto q
d:
	ji = 0
	an = F
	bo = G
	bp = ji
	bq = H
	br = I
	bs = J
	bt = ji
	goto j
bT:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = m.G22
	if k0 != k1 {
		goto bU
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fd <= bO {
		goto aj
	}
	if bO <= fd>>1 {
		goto aj
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k2+bO<<2))) = d
r:
	fi = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	cK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[3])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, k6, cK, k7)
	a = m.M
	if a1 == 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		s = a1
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj + 1
	s = a1
ak:
	lb = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[4])))
	lc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lc)+64))
	if fn == 0 {
		goto bX
	}
	cL = 1985
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+12836)
	a = m.M
	if le == 0 {
		goto bY
	}
	F = s
	G = f
	H = d
	I = 0
	J = cL
	goto d
al:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[5])))
	S = Fn998(m, kK)
	a = m.M
	if S != 0 {
		goto bZ
	}
	K = 1982
	goto c
s:
	eO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eO {
		goto am
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eP
	if eP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if bM == 0 {
		goto bT
	}
	goto al
b0:
	eM = 0
	kI = m.Env.PyObject_RichCompare(m, l, eG, int32(3))
	a = m.M
	eN = Fn1191(m, kI)
	a = m.M
	if eM <= eN {
		bM = eN
		goto s
	}
	F = l
	G = f
	H = d
	I = eM
	J = 1981
	goto d
H:
	bM = 1
	goto s
k:
	if aY == 58 {
		bM = aW
		goto s
	}
	goto H
b1:
	if cF == 0 {
		goto b2
	}
	if aX&64 != 0 {
		goto b3
	}
	eK = 28
b4:
	eL = l + eK
b5:
	kH = *(*int32)(unsafe.Add(a, uint32(eL)))
	aY = kH
	goto k
b6:
	kE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(kE))))
	aY = kF
	goto k
b7:
	if cF == 0 {
		goto b8
	}
	if aX&64 != 0 {
		goto b9
	}
	eJ = 28
ca:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l+eJ))))
	aY = kB
	goto k
an:
	K = 1981
	goto c
ao:
	if eF == 0 {
		goto al
	}
	aW = 0
	l = Fn1176(m, f, aW, aW)
	a = m.M
	if l == aW {
		goto an
	}
	kv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[6])))
	if l == eG {
		bM = aW
		goto s
	}
	kw = m.G5
	if l == kw {
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ky = m.G15
	if kx != ky {
		goto b0
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kz != 1 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cF = aX & 32
	eH = int32(uint32(aX)>>2) & 7
	if eH == 1 {
		goto b7
	}
	if eH != 2 {
		goto b1
	}
	if cF == 0 {
		goto b6
	}
	if aX&64 != 0 {
		goto cb
	}
	eI = 28
cc:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l+eI))))
	aY = kA
	goto k
I:
	eE = m.G1
	Fn1009(m, eE+40844, 1979, eE+2354)
	a = m.M
	co = q
	cp = 0
	goto W
J:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cd
	}
	dR = b + 284
	aP = L
	as = 0
	dS = -2147483648
ce:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
	c = Fn1001(m, aP, dR, dS)
	a = m.M
	if as == dT {
		goto K
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	if c == 0 {
		goto I
	}
	dY = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	cx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[7])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, j7, cx, j8)
	a = m.M
	if aQ == 0 {
		goto cf
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		N = aQ
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ + 1
	N = aQ
aq:
	kc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kd = m.G32
	if kc == kd {
		goto cg
	}
	d6 = b + 284
	aR = N
	at = 0
	d7 = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = at
	j = Fn1001(m, aR, d6, d7)
	a = m.M
	if at == 0 {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto ar
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eb
	if eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ar:
	if j == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ke = m.G16
	if ec == ke {
		goto ci
	}
	kf = m.G22
	if ec != kf {
		goto cj
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ed != 2 {
		aS = ed
		goto as
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ef {
		eg = ee
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ef + 1
	kg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = kg
ck:
	cA = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if eh <= 1073741823 {
		eo = eh
		cD = cA
		ep = bK
		goto at
	}
	aT = cA
	aU = bK
au:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		f = aT
		d = aU
		goto t
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er == 0 {
		ey = j
		ez = aT
		eA = aU
		goto av
	}
	f = aT
	d = aU
t:
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	kr = m.G33
	if f == kr {
		goto ax
	}
	ks = m.G34
	if f == ks {
		goto ax
	}
	kt = m.G5
	if f != kt {
		goto cl
	}
ax:
	ku = m.G33
	eF = base.B2i32(f == ku)
	goto ao
cm:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cn
	}
	j2 = m.G8
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, dL, j3)
	a = m.M
	if j4 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dM = Fn1012(m, cu)
	a = m.M
	if dM == 0 {
		goto I
	}
	L = dM
	goto J
co:
	if af == 0 {
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dJ {
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dK
	if dK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
M:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dG + 1
cp:
	dH = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	cu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[2])))
	jY = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cu, jY)
	a = m.M
	if aO == 0 {
		goto cm
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dI {
		L = aO
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dI + 1
	L = aO
	goto J
U:
	if l2 != 1 {
		goto bP
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dF {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dF + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bI
	q = bI
	goto M
V:
	ct = 0
	jS = m.G1
	jT = Fn1155(m, l3, l1+l2<<2, b+280, ct, b+276, l2, cr, jS+40871, ct)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if jT < ct {
		goto co
	}
	if l2 != 0 {
		q = af
		goto M
	}
	if af != 0 {
		q = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH + 40871
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bH + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bH + 99017
	jU = m.G26
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, bH+98397, b+256)
	a = m.M
	goto f
bO:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dE + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cs
	goto V
cd:
	cv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dN + 1
cs:
	dO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dO {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dO + 1
ct:
	dP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ay:
	dR = b + 280
	aP = cv
	as = cw
	dS = 1
	goto ce
cf:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto cu
	}
	j9 = m.G8
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, d0, ka)
	a = m.M
	if kb == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	d1 = Fn1012(m, cx)
	a = m.M
	if d1 == 0 {
		goto G
	}
	N = d1
	goto aq
cg:
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
cv:
	d3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d3 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d3 + 1
cw:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	d6 = b + 280
	aR = cy
	at = cz
	d7 = 2
	goto ch
av:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	f = ez
	d = eA
	goto t
cx:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	ko = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ko)+112))
	ag = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ag != 0 {
		goto cy
	}
	jp = 0
	goto ab
aB:
	es = 0
	F = j
	G = q
	H = es
	I = es
	J = 1980
	goto d
cj:
	r = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if r != 0 {
		goto cx
	}
	goto aB
at:
	*(*int32)(unsafe.Add(a, uint32(cD))) = eo + 1
	aT = cD
	aU = ep
	goto au
cz:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	em = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < em {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = em + 1
cA:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	en = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= en {
		aT = cC
		aU = bL
		goto au
	}
	eo = en
	cD = cC
	ep = bL
	goto at
as:
	if aS < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	kh = m.G1
	ki = m.G39
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, kh+98481, b+176)
	a = m.M
	goto aB
ci:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ei == 2 {
		goto cz
	}
	aS = ei
	goto as
cB:
	cB = 0
	ej = 1980
	if !(cB <= aS) {
		F = j
		G = q
		H = cB
		I = 0
		J = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	ek = m.G1
	if aS == 1 {
		goto cC
	}
	el = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ek + el
	kl = m.G39
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_Format(m, km, ek+49410, b+192)
	a = m.M
	F = j
	G = q
	H = cB
	I = 0
	J = ej
	goto d
cC:
	el = 99017
	goto cD
cy:
	aV = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aV == 0 {
		jp = 1
		goto ab
	}
	ev = 0
	kp = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	kq = Fn1266(m, kp, 2)
	a = m.M
	if !(ev <= kq) {
		Y = q
		Z = r
		aa = 0
		ab = 1980
		ac = ev
		ad = aV
		ae = ag
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ew {
		f = aV
		d = ag
		goto t
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ex
	if ex != 0 {
		f = aV
		d = ag
		goto t
	}
	ey = r
	ez = aV
	eA = ag
	goto av
cl:
	eD = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eD {
		eF = eD
		goto ao
	}
	goto an
cb:
	eI = 20
	goto cc
b8:
	kC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	aY = kD
	goto k
b9:
	eJ = 20
	goto ca
b2:
	kG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eL = kG
	goto b5
b3:
	eK = 20
	goto b4
bZ:
	kL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[8])))
	kM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if eR == 0 {
		goto cE
	}
	kN = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, S, eQ)
	a = m.M
	A = kN
cF:
	if A != 0 {
		goto cG
	}
	cG = 0
	Y = f
	Z = cG
	aa = d
	ab = 1982
	ac = cG
	ad = cG
	ae = S
	goto g
cE:
	kO = m.Env.PyObject_GetAttr(m, S, eQ)
	a = m.M
	A = kO
	goto cF
cG:
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	kP = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[9])))
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = au
	eV = 0
	T = m.Env.PyObject_VectorcallMethod(m, kR, b+280, int32(-2147483646), eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto aD
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	if T == 0 {
		jm = A
		jn = 1983
		jo = eV
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kS = m.G15
	if eY == kS {
		goto cI
	}
	kT = m.G5
	if T != kT {
		eZ = m.G1
		kU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eZ + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
		kV = m.G26
		kW = *(*int32)(unsafe.Add(a, uint32(kV)))
		kX = m.Env.PyErr_Format(m, kW, eZ+26051, b)
		a = m.M
		bu = f
		bv = A
		bw = d
		bx = 1983
		by = 0
		bz = T
		goto q
	}
cI:
	kY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kZ = m.G32
	if kY == kZ {
		goto cJ
	}
	cJ = 0
	e4 = b + 284
	aZ = A
	e5 = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = T
	a0 = Fn1001(m, aZ, e4, e5)
	a = m.M
	Fn975(m, cJ)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	e8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	bN = 1982
	if a0 == 0 {
		K = bN
		goto c
	}
	fa = 0
	Fn1044(m, a0, fa, fa)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		K = bN
		goto c
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fc
	if fc != 0 {
		K = bN
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	K = bN
	goto c
cJ:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < e0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = e0 + 1
cL:
	e1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < e1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = e1 + 1
cM:
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cJ = cI
	e4 = b + 280
	aZ = cH
	e5 = 2
	goto cK
bU:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	ff = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k5, b+280, int32(-2147483646), ff)
	a = m.M
	if bP == ff {
		goto ae
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto r
aj:
	k3 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= k3 {
		goto r
	}
	goto ae
bW:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cN
	}
	k8 = m.G8
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fk, k9)
	a = m.M
	if la == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fl = Fn1012(m, cK)
	a = m.M
	if fl == 0 {
		goto af
	}
	s = fl
	goto ak
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = m.G22
	if lj != lk {
		goto cO
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ft <= bQ {
		goto aJ
	}
	if bQ <= ft>>1 {
		goto aJ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fu + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ + 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ll+bQ<<2))) = C
u:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+56))
	if fB == 0 {
		goto cQ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if fC != 0 {
		goto cR
	}
cQ:
	lp = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lp
	lq = m.G1
	lr = m.G26
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+62991, b+16)
	a = m.M
	K = 1986
	goto c
bX:
	fp = 0
	fq = m.Env.PyObject_Call(m, s, fm, fp)
	a = m.M
	if fq != 0 {
		C = fq
		goto aH
	}
	F = s
	G = f
	H = d
	I = fp
	J = 1985
	goto d
bY:
	cM = 0
	fo = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, s, fm, cM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fo != 0 {
		C = fo
		goto aH
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		F = s
		G = f
		H = d
		I = cM
		J = cL
		goto d
	}
	lg = m.G1
	lh = m.G28
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+47128)
	a = m.M
	F = s
	G = f
	H = d
	I = cM
	J = cL
	goto d
cO:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	cN = 0
	bR = m.Env.PyObject_VectorcallMethod(m, lo, b+280, int32(-2147483646), cN)
	a = m.M
	if bR == cN {
		jl = cN
		goto ag
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto u
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fx
	if fx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto u
aJ:
	fv = 0
	lm = m.Env.PyList_Append(m, c, C)
	a = m.M
	if fv <= lm {
		goto u
	}
	jl = fv
	goto ag
cR:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[12])))
	g = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, f, lv)
	a = m.M
	if g == 0 {
		K = 1986
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	lw = m.G33
	if g == lw {
		goto aM
	}
	lx = m.G34
	if g == lx {
		goto aM
	}
	ly = m.G5
	if g != ly {
		goto cS
	}
aM:
	lz = m.G33
	fG = base.B2i32(g == lz)
cT:
	if fG == 0 {
		goto aN
	}
	cO = 0
	n = Fn1176(m, g, cO, cO)
	a = m.M
	if n == cO {
		goto aO
	}
	lA = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[13])))
	if n != fH {
		goto cU
	}
cV:
	a4 = 1
v:
	fP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	if a4 == 0 {
		goto aN
	}
	fR = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[1])))
	cR = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[3])))
	lP = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lO, cR, lP)
	a = m.M
	if a5 == 0 {
		goto cW
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fS {
		t = a5
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fS + 1
	t = a5
aQ:
	lT = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[14])))
	lU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lU)+64))
	if fW == 0 {
		goto cX
	}
	cS = 1988
	lV = m.G1
	lW = m.Env.Py_EnterRecursiveCall(m, lV+12836)
	a = m.M
	if lW == 0 {
		goto cY
	}
	ao = t
	ap = cS
	aq = 0
	goto e
aR:
	F = D
	G = g
	H = d
	I = jh
	J = 1988
	goto d
aN:
	gd = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[15])))
	mj = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, cW, mj)
	a = m.M
	if a6 == 0 {
		goto cZ
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ge {
		O = a6
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge + 1
	O = a6
aS:
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mo = m.G32
	if mn == mo {
		goto c0
	}
	a7 = O
	gl = b + 284
	av = 0
	gm = -2147483647
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = av
	k = Fn1001(m, a7, gl, gm)
	a = m.M
	if av == 0 {
		goto N
	}
	gn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gn {
		goto N
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gp
	if gp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	gq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gq {
		goto aT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gr
	if gr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aT:
	if k == 0 {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mp = m.G16
	if gs == mp {
		goto c2
	}
	mq = m.G22
	if gs != mq {
		goto c3
	}
	gt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gt != 2 {
		a8 = gt
		goto aU
	}
	gu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gv {
		gw = gu
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gv + 1
	mr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gw = mr
c4:
	cZ = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gx <= 1073741823 {
		c2 = cZ
		gE = gx
		gF = bV
		goto aV
	}
	a9 = cZ
	ba = bV
aW:
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gG {
		h = a9
		e = ba
		goto w
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gH
	if gH == 0 {
		gN = a9
		gO = k
		gP = ba
		goto aX
	}
	h = a9
	e = ba
w:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gQ {
		goto aY
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gR
	if gR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		goto aZ
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aZ:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mD = m.G22
	if mC != mD {
		goto c5
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU <= bX {
		goto a0
	}
	if bX <= gU>>1 {
		goto a0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gV {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gV + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bX + 1
	mE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+bX<<2))) = e
x:
	mI = m.G33
	if h == mI {
		goto a1
	}
	mJ = m.G34
	if h == mJ {
		goto a1
	}
	mK = m.G5
	if h != mK {
		goto c7
	}
a1:
	mL = m.G33
	g0 = base.B2i32(h == mL)
c8:
	if g0 != 0 {
		goto c9
	}
	mM = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[16])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if g2 == 0 {
		goto da
	}
	mO = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	P = mO
db:
	if P != 0 {
		goto dc
	}
	w = 1993
b:
	x = h
	y = w
	z = e
	goto a
cU:
	cP = 0
	lB = m.G5
	if n == lB {
		a4 = cP
		goto v
	}
	lC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lD = m.G15
	if lC != lD {
		goto dd
	}
	lE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lE != 1 {
		a4 = cP
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cQ = a2 & 32
	fI = int32(uint32(a2)>>2) & 7
	if fI == 1 {
		goto de
	}
	if fI != 2 {
		goto df
	}
	if cQ == 0 {
		goto dg
	}
	if a2&64 != 0 {
		goto dh
	}
	fJ = 28
di:
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(n+fJ))))
	a3 = lF
y:
	if a3 == 59 {
		goto cV
	}
	a4 = cP
	goto v
aO:
	x = g
	y = 1987
	z = d
	goto a
cS:
	fF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fF < 0 {
		goto aO
	}
	fG = fF
	goto cT
dd:
	fN = 0
	lN = m.Env.PyObject_RichCompare(m, n, fH, int32(2))
	a = m.M
	fO = Fn1191(m, lN)
	a = m.M
	if fN <= fO {
		a4 = fO
		goto v
	}
	az = g
	aA = n
	aB = d
	aC = 1987
	aD = fN
	goto i
df:
	if cQ == 0 {
		goto dj
	}
	if a2&64 != 0 {
		goto dk
	}
	fL = 28
dl:
	fM = n + fL
dm:
	lM = *(*int32)(unsafe.Add(a, uint32(fM)))
	a3 = lM
	goto y
dg:
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	a3 = lK
	goto y
de:
	if cQ == 0 {
		goto dn
	}
	if a2&64 != 0 {
		goto do
	}
	fK = 28
dp:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(n+fK))))
	a3 = lG
	goto y
dh:
	fJ = 20
	goto di
dn:
	lH = *(*int32)(unsafe.Add(a, uint32(n)+28))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	a3 = lI
	goto y
do:
	fK = 20
	goto dp
dj:
	lL = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fM = lL
	goto dm
dk:
	fL = 20
	goto dl
cW:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto dq
	}
	lQ = m.G8
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_GivenExceptionMatches(m, fT, lR)
	a = m.M
	if lS == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	fU = Fn1012(m, cR)
	a = m.M
	if fU == 0 {
		goto ah
	}
	t = fU
	goto aQ
a2:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto a3
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a3:
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l6 = m.G22
	if l5 != l6 {
		goto dr
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f2 <= bS {
		goto a4
	}
	if bS <= f2>>1 {
		goto a4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f3 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l7+bS<<2))) = D
z:
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f7 {
		goto a5
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f8
	if f8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a5:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if ga == 0 {
		goto dt
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb != 0 {
		goto du
	}
dt:
	mb = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mb
	mc = m.G1
	md = m.G26
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_Format(m, me, mc+62991, b+160)
	a = m.M
dv:
	x = g
	y = 1989
	z = d
	goto a
cX:
	fY = 0
	fZ = m.Env.PyObject_Call(m, t, fV, fY)
	a = m.M
	if fZ != 0 {
		D = fZ
		goto a2
	}
	ao = t
	ap = 1988
	aq = fY
	goto e
cY:
	cT = 0
	fX = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, t, fV, cT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fX != 0 {
		D = fX
		goto a2
	}
	lX = m.Env.PyErr_Occurred(m)
	a = m.M
	if lX != 0 {
		ao = t
		ap = cS
		aq = cT
		goto e
	}
	lY = m.G1
	lZ = m.G28
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	m.Env.PyErr_SetString(m, l4, lY+47128)
	a = m.M
	ao = t
	ap = cS
	aq = cT
	goto e
dr:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	cU = 0
	bT = m.Env.PyObject_VectorcallMethod(m, ma, b+280, int32(-2147483646), cU)
	a = m.M
	if bT == cU {
		jh = cU
		goto aR
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f5 {
		goto z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f6
	if f6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto z
a4:
	f4 = 0
	l8 = m.Env.PyList_Append(m, c, D)
	a = m.M
	if f4 <= l8 {
		goto z
	}
	jh = f4
	goto aR
dw:
	bU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bU != 0 {
		goto dx
	}
	F = cV
	G = g
	H = d
	I = 0
	J = 1989
	goto d
du:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[12])))
	cV = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, g, mh)
	a = m.M
	if cV != 0 {
		goto dw
	}
	goto dv
dx:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = c
	cm = g
	cn = bU
	aN = d
	goto E
O:
	x = g
	y = 1990
	z = d
	goto a
cZ:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto dz
	}
	mk = m.G8
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gf, ml)
	a = m.M
	if mm == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gg = Fn1012(m, cW)
	a = m.M
	if gg == 0 {
		goto O
	}
	O = gg
	goto aS
c0:
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gh {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gh + 1
dA:
	gi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gi {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gi + 1
dB:
	gj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gj {
		goto a6
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gk
	if gk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a6:
	a7 = cX
	gl = b + 280
	av = cY
	gm = 2
	goto c1
a7:
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jd {
		goto a8
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	if je != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a8:
	or = Fn1263(m)
	a = m.M
	if or != 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jc
	jf = m.G1
	if ah != 0 {
		goto dD
	}
	jg = 26280
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jf + jg
	os = m.G39
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jf+49410, b+144)
	a = m.M
dC:
	bu = g
	bv = 0
	bw = d
	bx = 1990
	by = 0
	bz = ah
	goto q
aX:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	h = gN
	e = gP
	goto w
dF:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	mz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(mz)+112))
	ah = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ah != 0 {
		goto dG
	}
	jc = 0
	goto a7
ba:
	ao = k
	ap = 1990
	aq = 0
	goto e
c3:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto dF
	}
	goto ba
aV:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gE + 1
	a9 = c2
	ba = gF
	goto aW
dH:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gC + 1
dI:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gD {
		a9 = c1
		ba = bW
		goto aW
	}
	c2 = c1
	gE = gD
	gF = bW
	goto aV
aU:
	if a8 < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ms = m.G1
	mt = m.G39
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_Format(m, mu, ms+98481, b+112)
	a = m.M
	goto ba
c2:
	gy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gy == 2 {
		goto dH
	}
	a8 = gy
	goto aU
dJ:
	c0 = 0
	gz = 1990
	if a8 < c0 {
		ao = k
		ap = gz
		aq = c0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	gA = m.G1
	if a8 == 1 {
		goto dK
	}
	gB = 26280
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gA + gB
	mw = m.G39
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_Format(m, mx, gA+49410, b+128)
	a = m.M
	ao = k
	ap = gz
	aq = c0
	goto e
dK:
	gB = 99017
	goto dL
dG:
	bb = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bb == 0 {
		jc = 1
		goto a7
	}
	gK = 0
	mA = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mB = Fn1266(m, mA, 2)
	a = m.M
	if !(gK <= mB) {
		an = bb
		bo = g
		bp = gK
		bq = d
		br = ah
		bs = 1990
		bt = u
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		h = bb
		e = ah
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		h = bb
		e = ah
		goto w
	}
	gN = bb
	gO = u
	gP = ah
	goto aX
bb:
	w = 1991
	goto b
c5:
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	gW = 0
	bY = m.Env.PyObject_VectorcallMethod(m, mH, b+280, int32(-2147483646), gW)
	a = m.M
	if bY == gW {
		goto bb
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gX {
		goto x
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gY
	if gY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto x
a0:
	mF = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= mF {
		goto x
	}
	goto bb
c7:
	gZ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto c8
	}
	w = 1992
	goto b
bc:
	aE = h
	aF = P
	aG = e
	aH = 1993
	aI = 0
	goto o
P:
	Y = h
	Z = dy
	aa = e
	ab = dz
	ac = dA
	ad = 0
	ae = dB
	goto g
bd:
	w = 1998
	goto b
Q:
	jb = 0
	an = du
	bo = dv
	bp = jb
	bq = e
	br = jb
	bs = dw
	bt = dx
	goto j
A:
	hS = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	dd = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[3])))
	nx = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nw, dd, nx)
	a = m.M
	if bh == 0 {
		goto dM
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hT {
		R = bh
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hT + 1
	R = bh
be:
	nB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[14])))
	nC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nC)+64))
	if hX == 0 {
		goto dN
	}
	de = 1998
	nD = m.G1
	nE = m.Env.Py_EnterRecursiveCall(m, nD+12836)
	a = m.M
	if nE == 0 {
		goto dO
	}
	b7 = de
	b8 = 0
R:
	du = R
	dv = h
	dw = b7
	dx = b8
	goto Q
c9:
	c7 = 0
	o = Fn1176(m, h, c7, c7)
	a = m.M
	if o != 0 {
		goto dP
	}
	w = 1995
	goto b
da:
	mP = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	P = mP
	goto db
dc:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[5])))
	U = Fn998(m, mR)
	a = m.M
	if U == 0 {
		goto bc
	}
	mS = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[17])))
	mT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if g4 == 0 {
		goto dQ
	}
	mU = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, U, g3)
	a = m.M
	Q = mU
dR:
	if Q != 0 {
		goto dS
	}
	b9 = h
	ca = P
	cb = e
	cc = 1993
	cd = 0
	ce = U
	goto aa
dQ:
	mV = m.Env.PyObject_GetAttr(m, U, g3)
	a = m.M
	Q = mV
	goto dR
dS:
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto bf
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	mW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mX = m.G32
	if mW == mX {
		goto dT
	}
	bc = Q
	hb = b + 284
	c6 = 0
	hc = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c6
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mZ
	aw = Fn1001(m, bc, hb, hc)
	a = m.M
	Fn975(m, c6)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bg:
	if aw == 0 {
		goto bc
	}
	m0 = Fn1254(m, P, aw)
	a = m.M
	if m0 != -1 {
		goto dV
	}
	hf = 0
	an = aw
	bo = h
	bp = P
	bq = e
	br = hf
	bs = 1993
	bt = hf
	goto j
dT:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < g7 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = g7 + 1
dW:
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g8 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = g8 + 1
dX:
	g9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g9 {
		goto bh
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ha
	if ha != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	bc = c4
	hb = b + 280
	c6 = c5
	hc = 2
	goto dU
dV:
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto bi
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bi:
	hi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto A
dP:
	m1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[13])))
	if o == hk {
		bZ = c7
		goto S
	}
	m2 = m.G5
	if o != m2 {
		goto dY
	}
	bZ = 1
S:
	ht = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bj:
	if bZ == 0 {
		goto A
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[5])))
	V = Fn998(m, ng)
	a = m.M
	if V != 0 {
		goto dZ
	}
	w = 1996
	goto b
dY:
	m3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m4 = m.G15
	if m3 != m4 {
		goto d0
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if m5 != 1 {
		goto d1
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c8 = bd & 32
	hl = int32(uint32(bd)>>2) & 7
	if hl == 1 {
		goto d2
	}
	if hl != 2 {
		goto d3
	}
	if c8 == 0 {
		goto d4
	}
	if bd&64 != 0 {
		goto d5
	}
	hm = 28
d6:
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+hm))))
	be = m6
B:
	if be == 59 {
		hq = 2
		goto d7
	}
d1:
	hq = 3
d7:
	bZ = base.B2i32(3 == hq)
	goto S
d0:
	hr = 0
	ne = m.Env.PyObject_RichCompare(m, o, hk, int32(3))
	a = m.M
	hs = Fn1191(m, ne)
	a = m.M
	if hr <= hs {
		bZ = hs
		goto S
	}
	du = o
	dv = h
	dw = 1995
	dx = hr
	goto Q
d3:
	if c8 == 0 {
		goto d8
	}
	if bd&64 != 0 {
		goto d9
	}
	ho = 28
ea:
	hp = o + ho
eb:
	nd = *(*int32)(unsafe.Add(a, uint32(hp)))
	be = nd
	goto B
d4:
	na = *(*int32)(unsafe.Add(a, uint32(o)+28))
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(na))))
	be = nb
	goto B
d2:
	if c8 == 0 {
		goto ec
	}
	if bd&64 != 0 {
		goto ed
	}
	hn = 28
ee:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+hn))))
	be = m7
	goto B
d5:
	hm = 20
	goto d6
ec:
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(m8))))
	be = m9
	goto B
ed:
	hn = 20
	goto ee
d8:
	nc = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hp = nc
	goto eb
d9:
	ho = 20
	goto ea
dZ:
	nh = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[8])))
	ni = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hw == 0 {
		goto ef
	}
	nj = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, V, hv)
	a = m.M
	B = nj
eg:
	if B != 0 {
		goto eh
	}
	cf = h
	cg = e
	ch = 1996
	ci = V
	goto Z
ef:
	nk = m.Env.PyObject_GetAttr(m, V, hv)
	a = m.M
	B = nk
	goto eg
eh:
	hx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hx {
		goto bk
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hy
	if hy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	nl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[19])))
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
	c9 = 0
	W = m.Env.PyObject_VectorcallMethod(m, nn, b+280, int32(-2147483646), c9)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hA {
		goto bl
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hB
	if hB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bl:
	hC = 1997
	if W == 0 {
		dy = c9
		dz = hC
		dA = 0
		dB = B
		goto P
	}
	hD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	no = m.G15
	if hD == no {
		goto ej
	}
	np = m.G5
	if W != np {
		hE = m.G1
		nq = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = nq
		nr = m.G26
		ns = *(*int32)(unsafe.Add(a, uint32(nr)))
		nt = m.Env.PyErr_Format(m, ns, hE+26051, b+96)
		a = m.M
		dy = c9
		dz = hC
		dA = W
		dB = B
		goto P
	}
ej:
	nu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nv = m.G32
	if nu == nv {
		goto ek
	}
	hJ = b + 284
	dc = 0
	hK = -2147483647
	bf = B
el:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = W
	bg = Fn1001(m, bf, hJ, hK)
	a = m.M
	Fn975(m, dc)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hL {
		goto bm
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hM
	if hM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bm:
	hN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hN {
		goto bn
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hO
	if hO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bn:
	b0 = 1996
	if bg == 0 {
		w = b0
		goto b
	}
	hP = 0
	Fn1044(m, bg, hP, hP)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hQ {
		w = b0
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hR
	if hR != 0 {
		w = b0
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	w = b0
	goto b
ek:
	da = *(*int32)(unsafe.Add(a, uint32(B)+8))
	db = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
em:
	hG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hG {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hG + 1
en:
	hH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hH {
		goto bo
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	if hI != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	hJ = b + 280
	dc = db
	hK = 2
	bf = da
	goto el
dM:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto eo
	}
	ny = m.G8
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, hU, nz)
	a = m.M
	if nA == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eo:
	hV = Fn1012(m, dd)
	a = m.M
	if hV == 0 {
		goto bd
	}
	R = hV
	goto be
bp:
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto bq
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bq:
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nK = m.G22
	if nJ != nK {
		goto ep
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h3 <= b1 {
		goto br
	}
	if b1 <= h3>>1 {
		goto br
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h4 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h4 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1 + 1
	nL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nL+b1<<2))) = E
C:
	h8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h8 {
		goto bs
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h9
	if h9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bs:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	if ib == 0 {
		goto er
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic != 0 {
		goto es
	}
er:
	nP = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nP
	nQ = m.G1
	nR = m.G26
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+62991, b+32)
	a = m.M
	w = 1999
	goto b
dN:
	hZ = 0
	h0 = m.Env.PyObject_Call(m, R, hW, hZ)
	a = m.M
	if h0 != 0 {
		E = h0
		goto bp
	}
	b7 = 1998
	b8 = hZ
	goto R
dO:
	df = 0
	hY = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, R, hW, df)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		E = hY
		goto bp
	}
	nF = m.Env.PyErr_Occurred(m)
	a = m.M
	if nF != 0 {
		b7 = de
		b8 = df
		goto R
	}
	nG = m.G1
	nH = m.G28
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+47128)
	a = m.M
	b7 = de
	b8 = df
	goto R
bt:
	dy = 0
	dz = 1998
	dA = ja
	dB = E
	goto P
ep:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	dg = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, nO, b+280, int32(-2147483646), dg)
	a = m.M
	if b2 == dg {
		ja = dg
		goto bt
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h6 {
		goto C
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h7
	if h7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto C
br:
	h5 = 0
	nM = m.Env.PyList_Append(m, c, E)
	a = m.M
	if h5 <= nM {
		goto C
	}
	ja = h5
	goto bt
es:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[12])))
	i = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, nV)
	a = m.M
	if i == 0 {
		w = 1999
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < id {
		goto bu
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ie
	if ie != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	nW = m.G33
	if i == nW {
		goto bv
	}
	nX = m.G34
	if i == nX {
		goto bv
	}
	nY = m.G5
	if i != nY {
		goto et
	}
bv:
	nZ = m.G33
	ih = base.B2i32(i == nZ)
eu:
	if ih != 0 {
		goto ev
	}
	am = i
	b5 = e
bw:
	b6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b6 != 0 {
		goto ew
	}
	x = am
	y = 2003
	z = b5
	goto a
bx:
	x = i
	y = 2000
	z = e
	goto a
et:
	ig = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ig < 0 {
		goto bx
	}
	ih = ig
	goto eu
by:
	dt = 0
	Y = i
	Z = dt
	aa = e
	ab = 2000
	ac = dt
	ad = dt
	ae = ai
	goto g
T:
	du = p
	dv = i
	dw = dr
	dx = ds
	goto Q
bz:
	i6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i6 {
		goto bA
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i7
	if i7 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bA:
	on = Fn1263(m)
	a = m.M
	if on != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i5
	i8 = m.G1
	if ak != 0 {
		goto ey
	}
	i9 = 26280
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i8 + i9
	oo = m.G39
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, i8+49410, b+80)
	a = m.M
ex:
	aJ = i
	aK = e
	aL = 2001
	aM = ak
	goto h
eA:
	x = ay
	y = 2002
	z = al
	goto a
ev:
	dh = 0
	ai = Fn1176(m, i, dh, dh)
	a = m.M
	if ai == dh {
		goto bx
	}
	ii = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	di = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[20])))
	n1 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, n0, di, n1)
	a = m.M
	if bi == 0 {
		goto eB
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		aj = bi
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
	aj = bi
bB:
	im = 0
	in = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if im <= in {
		goto eC
	}
	an = aj
	bo = i
	bp = 0
	bq = e
	br = ai
	bs = 2000
	bt = im
	goto j
eB:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto eD
	}
	n2 = m.G8
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_GivenExceptionMatches(m, ik, n3)
	a = m.M
	if n4 == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	il = Fn1012(m, di)
	a = m.M
	if il == 0 {
		goto by
	}
	aj = il
	goto bB
eC:
	io = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < io {
		goto bC
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ip
	if ip != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	iq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iq {
		goto bD
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ir
	if ir != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	if in != 1 {
		am = i
		b5 = e
		goto bw
	}
	is = 2001
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[21])))
	X = Fn998(m, n6)
	a = m.M
	if X == 0 {
		x = i
		y = is
		z = e
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n8 = m.G32
	if n7 == n8 {
		goto eE
	}
	ix = b + 284
	bj = X
	dl = 0
	iy = -2147483647
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dl
	p = Fn1001(m, bj, ix, iy)
	a = m.M
	Fn975(m, dl)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iz {
		goto bE
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iA
	if iA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	if p != 0 {
		goto eG
	}
	x = i
	y = is
	z = e
	goto a
eE:
	dj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < it {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = it + 1
eH:
	iu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iu {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iu + 1
eI:
	iv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iv {
		goto bF
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iw
	if iw != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	ix = b + 280
	bj = dj
	dl = dk
	iy = 2
	goto eF
eG:
	iB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n9 = m.G16
	if iB == n9 {
		goto eJ
	}
	oa = m.G22
	if iB != oa {
		goto eK
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iC != 2 {
		bk = iC
		goto bG
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iE {
		iF = iD
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iE + 1
	ob = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iF = ob
eL:
	dm = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if iG <= 1073741823 {
		iN = iG
		iO = b3
		dp = dm
		goto bH
	}
	bl = b3
	bm = dm
bI:
	iP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iP {
		al = bl
		ay = bm
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iQ
	if iQ == 0 {
		iW = p
		iX = bl
		iY = bm
		goto bJ
	}
	al = bl
	ay = bm
D:
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iZ {
		goto bK
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0
	if i0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bK:
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i1 {
		goto bL
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i2
	if i2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bL:
	om = Fn1254(m, c, al)
	a = m.M
	if om == -1 {
		goto eA
	}
	am = ay
	b5 = al
	goto bw
bJ:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	al = iX
	ay = iY
	goto D
eM:
	iR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bM:
	oj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	ak = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ak != 0 {
		goto eN
	}
	i5 = 0
	goto bz
bN:
	dr = 2001
	ds = 0
	goto T
eK:
	v = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if v != 0 {
		goto eM
	}
	goto bN
bH:
	*(*int32)(unsafe.Add(a, uint32(dp))) = iN + 1
	bl = iO
	bm = dp
	goto bI
eO:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iL {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = iL + 1
eP:
	do = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= iM {
		bl = b4
		bm = do
		goto bI
	}
	iN = iM
	iO = b4
	dp = do
	goto bH
bG:
	if bk < 3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	oc = m.G1
	od = m.G39
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+98481, b+48)
	a = m.M
	goto bN
eJ:
	iH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iH == 2 {
		goto eO
	}
	bk = iH
	goto bG
eQ:
	dn = 0
	iI = 2001
	if bk < dn {
		dr = iI
		ds = dn
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	iJ = m.G1
	if bk == 1 {
		goto eR
	}
	iK = 26280
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iJ + iK
	og = m.G39
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, iJ+49410, b+64)
	a = m.M
	dr = iI
	ds = dn
	goto T
eR:
	iK = 99017
	goto eS
eN:
	bn = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn == 0 {
		i5 = 1
		goto bz
	}
	iT = 0
	ok = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ol = Fn1266(m, ok, 2)
	a = m.M
	if !(iT <= ol) {
		Y = i
		Z = v
		aa = e
		ab = 2001
		ac = ak
		ad = iT
		ae = bn
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iU {
		al = ak
		ay = bn
		goto D
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iV
	if iV != 0 {
		al = ak
		ay = bn
		goto D
	}
	iW = v
	iX = ak
	iY = bn
	goto bJ
ew:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i3 + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = c
	i4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i4 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i4 + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = am
	cm = am
	cn = b6
	aN = b5
	goto E
ey:
	i9 = 99017
	goto ez
dD:
	jg = 99017
	goto dE
bR:
	jt = 99017
	goto bS
}
func Fn1379(m *base.Module, l0 int32) int32 {
	a := m.M
	var dh, j8, b, di, dj, j9, b5, ka, aN, dk, dl, kb, kc, kd, dm, b6 int32
	var ab, ke, kf, br, b7, dn, do, dp, dq, aO, at, dr, ds, dt, c, du int32
	var dv, dw, dx, dy, b8, aP, kg, kh, ki, kj, dz, dA, dB, kk, dC, kl int32
	var dD, km, kn, q, aQ, am, dE, ko, b9, kp, aR, dF, dG, kq, kr, ks int32
	var dH, O, kt, dI, ku, dJ, kv, kw, F, dK, dL, kx, ky, bs, ca, dM int32
	var dN, dO, dP, dQ, au, aS, dR, kz, kA, G, dS, dT, dU, dV, cb, kB int32
	var kC, dW, bt, dX, kD, dY, kE, kF, kG, cc, bu, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, aT, ac, kH, cd, an, kI, d7, ce, d8, cf, d9, kJ, ao int32
	var r, s, ea, eb, kK, cg, kL, aU, ec, ed, kM, kN, kO, ch, ci, cj int32
	var ad, kP, kQ, bv, bw, ee, ef, eg, eh, aV, ei, av, ej, j, ek, el int32
	var bx, em, en, eo, kR, kS, ep, eq, by, er, kT, es, bz, et, eu, aW int32
	var kU, kV, kW, kX, ck, ev, ew, kY, kZ, k0, cl, aX, ex, aY, ey, cm int32
	var cn, ez, eA, eB, t, eC, eD, co, k1, cp, ae, aZ, eE, eF, eG, eH int32
	var k2, eI, eJ, k3, k4, k5, k6, k7, eK, eL, k, af, eM, eN, k8, k9 int32
	var eO, bA, eP, la, eQ, lb, lc, ld, cq, bB, eR, eS, le, eT, lf, eU int32
	var lg, lh, z, bC, eV, cr, li, lj, A, eW, cs, eX, eY, eZ, e0, e1 int32
	var lk, ll, ap, e2, ct, e3, e4, e5, cu, lm, e6, ln, e7, lo, lp, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, a0, a1, cv, B, C int32
	var bD, fk, fl, fm, fn, bE, fo, fp, fq, fr, ag, cw, fs, aw, ft, ax int32
	var fu, P, g, fv, lq, cx, lr, a2, fw, fx, ls, lt, lu, fy, Q, lv int32
	var fz, lw, fA, lx, ly, h, fB, fC, fD, lz, lA, lB, lC, fE, lD, fF int32
	var cy, fG, cz, cA, fH, fI, cB, fJ, lE, a3, fK, cC, cD, fL, lF, fM int32
	var cE, ay, lG, lH, lI, bF, cF, fN, cG, fO, lJ, fP, cH, fQ, lK, fR int32
	var a4, cI, lL, bG, fS, fT, lM, lN, bH, fU, fV, fW, fX, fY, fZ, ah int32
	var cJ, f0, lO, f1, lP, lQ, i, f2, lR, cK, lS, a5, f3, f4, lT, lU int32
	var lV, f5, R, lW, f6, lX, f7, lY, lZ, D, f8, f9, l1, az, ga, l2 int32
	var l3, cL, ai, gb, gc, gd, ge, l4, l5, gf, l6, l7, l8, l9, ma, mb int32
	var cM, cN, gg, gh, gi, gj, gk, aA, a6, gl, H, gm, gn, gp, gq, gr int32
	var gs, mc, md, gt, bI, gu, me, gv, mf, mg, mh, gw, bJ, gx, gy, gz int32
	var gA, gB, gC, gD, bK, gE, gF, gG, bL, gH, gI, gJ, bM, gK, gL, gM int32
	var bN, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, I, n, mi, mj int32
	var mk, ml, gY, gZ, cO, g0, d, o, mm, mn, mo, mp, g1, g2, g3, mq int32
	var g4, mr, g5, ms, mt, cP, a7, aq, g6, g7, mu, cQ, mv, a8, g8, g9 int32
	var mw, mx, my, ha, S, mz, hb, mA, hc, mB, mC, T, hd, he, hf, mD int32
	var mE, bO, cR, hg, hh, hi, hj, hk, a9, hl, hm, mF, mG, mH, bP, hn int32
	var ho, hp, hq, U, J, mI, mJ, hr, bQ, hs, mK, ht, mL, mM, mN, cS int32
	var bR, hu, hv, hw, hx, hy, hz, aB, aC, bS, hA, mO, cT, mP, ba, hB int32
	var hC, mQ, mR, mS, hD, cU, bb, bT, hE, hF, hG, hH, hI, hJ, hK, mT int32
	var cV, mU, bc, hL, hM, mV, mW, mX, hN, K, cW, cX, cY, hO, mY, mZ int32
	var m0, bU, cZ, hP, hQ, hR, hS, hT, hU, bd, hV, m1, m2, m3, bV, hW int32
	var hX, c0, hY, hZ, h0, h1, c1, V, m4, m5, h2, bW, h3, m6, h4, m7 int32
	var m8, m9, h5, bX, h6, h7, h8, h9, ia, ib, ic, id, ie, na, nb, nc int32
	var nd, ne, ig, nf, ng, c2, ih, ii, ij, nh, c3, ni, be, ik, il, nj int32
	var nk, nl, im, c4, in, io, aj, nm, nn, bY, c5, ip, iq, ir, is, it int32
	var bf, aD, iu, l, iv, iw, ix, iy, bg, ak, iz, no, np, iA, iB, bh int32
	var iC, nq, iD, c6, iE, iF, bi, nr, ns, nt, nu, c7, iG, iH, nv, nw int32
	var nx, bj, iI, c8, iJ, iK, iL, c9, bk, bl, iM, u, iN, iO, da, ny int32
	var db, aE, bm, iP, iQ, iR, dc, nz, iS, iT, nA, nB, nC, iU, nD, nE int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, p, bn, W, i5, i6, i7 int32
	var i8, i9, nF, nG, ja, bZ, jb, nH, jc, nI, nJ, nK, jd, b0, je, jf int32
	var jg, jh, dd, e, f, ji, jj, jk, jl, jm, jn, de, jo, df, dg, jp int32
	var jq, jr, js, jt, aF, aG, aH, aI, aJ, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b1, jC, jD, jE, jF, jG, jH, ar, as, jI, jJ, jK, jL, jM, jN int32
	var L, v, w, E, x, N, X, y, b2, jO, jP, jQ, jR, b3, jS, jT int32
	var jU, jV, b4, jW, jX, jY, jZ, j0, j1, j2, nL, aK, aL, bo, bp, aM int32
	var j3, Y, Z, aa, j4, j5, al, bq, j6, j7 int32
	_, _, _, _, _, _, _, _, _ = kX, k0, k5, lN, l9, ne, nu, nx, nC
	dh = 0
	j8 = m.G0
	b = j8 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bA:
	dj = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[22])))
	ka = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b5, ka)
	a = m.M
	if aN == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	ab = aN
bD:
	ke = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kf = m.G32
	if ke == kf {
		goto bE
	}
	aO = ab
	at = 0
	dr = -2147483648
	ds = b + 124
bF:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	c = Fn1001(m, aO, ds, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	if at == dt {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	if c != 0 {
		goto bG
	}
	b8 = dy
al:
	aP = 0
	L = l0
	v = aP
	w = b8
	E = aP
	x = aP
	N = aP
	X = 2794
	y = aP
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b2 == 0 {
		goto v
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jO {
		goto v
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jP
	if jP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto w
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b3 == 0 {
		goto x
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jS {
		goto x
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jT
	if jT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	if v == 0 {
		goto y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jU {
		goto y
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jV
	if jV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b4 == 0 {
		goto z
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jW {
		goto z
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jX
	if jX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	if y == 0 {
		goto A
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jY {
		goto A
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jZ
	if jZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if w == 0 {
		goto B
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j0 {
		goto B
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j1
	if j1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	j2 = m.G1
	Fn1009(m, j2+39904, X, j2+2354)
	a = m.M
	if E != 0 {
		goto bH
	}
	Y = L
	Z = 0
	aa = N
g:
	if aa == 0 {
		al = Y
		bq = Z
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j4 {
		al = Y
		bq = Z
		goto l
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = j5
	if j5 != 0 {
		al = Y
		bq = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	al = Y
	bq = Z
l:
	if al == 0 {
		goto C
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j6 {
		goto C
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j7
	if j7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	m.G0 = b + 144
	return bq
m:
	if 1073741823 < bo {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	j3 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = j3
	if j3 != 0 {
		Y = aK
		Z = aL
		aa = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kg = m.G33
	if l0 == kg {
		goto am
	}
	kh = m.G34
	if l0 == kh {
		goto am
	}
	ki = m.G5
	if l0 != ki {
		goto bI
	}
am:
	kj = m.G33
	dB = base.B2i32(l0 == kj)
bJ:
	if dB != 0 {
		goto bK
	}
	kk = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[16])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dD == 0 {
		goto bL
	}
	km = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	q = km
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	aQ = 0
	am = 2796
	if q == aQ {
		ar = aQ
		as = am
		goto d
	}
	dE = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[1])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[5])))
	kp = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ko, b9, kp)
	a = m.M
	if aR == 0 {
		goto bN
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dF {
		O = aR
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dF + 1
	O = aR
an:
	kt = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[23])))
	ku = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if dJ == 0 {
		goto bO
	}
	kv = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, O, dI)
	a = m.M
	F = kv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	if F != 0 {
		goto bQ
	}
	jJ = O
	jK = aQ
	jL = am
	jM = 0
bR:
	jN = 0
	L = l0
	v = jJ
	w = jK
	E = c
	x = jN
	N = jN
	X = jL
	y = jM
	goto b
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ao
	}
	kb = m.G8
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dl, kc)
	a = m.M
	if kd != 0 {
		goto bS
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	b8 = dm
	goto al
ao:
	b6 = Fn1012(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	if b6 != 0 {
		ab = b6
		goto bD
	}
	b8 = 0
	goto al
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bE:
	br = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dn + 1
bT:
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	aO = br
	at = b7
	dr = 1
	ds = b + 120
	goto bF
d:
	jI = 0
	jJ = jI
	jK = ar
	jL = as
	jM = jI
	goto bR
bI:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bJ
	}
	ar = dz
	as = 2795
	goto d
bK:
	aT = b + 124
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cd = kH
bV:
	an = *(*int32)(unsafe.Add(a, uint32(cd)))
	if an == 0 {
		goto bW
	}
	kI = m.G5
	if an != kI {
		goto bX
	}
bW:
	d7 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d7 != 0 {
		cd = d7
		goto bV
	}
	ce = 0
	ao = ce
	r = ce
	s = ce
bY:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ea
	eb = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	cg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[24])))
	kL = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cg, kL)
	a = m.M
	if aU == ea {
		goto bZ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ec {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	ad = aU
b1:
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kQ = m.G32
	if kP == kQ {
		goto b2
	}
	aV = ad
	ei = -2147483647
	av = 0
	ej = aT
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	j = Fn1001(m, aV, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	if av == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	if j == 0 {
		cl = bx
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G16
	if eo == kR {
		goto b4
	}
	kS = m.G22
	if eo != kS {
		goto b5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ep != 2 {
		aW = ep
		goto ar
	}
	eq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < er {
		es = eq
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = er + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	es = kT
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = et + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz
	cm = by
	cn = bz
as:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	k = cm
	af = cn
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eM {
		goto au
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eN
	if eN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k9 = m.G22
	if k8 != k9 {
		goto b8
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eO <= bA {
		goto av
	}
	if bA <= eO>>1 {
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eP + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bA<<2))) = k
n:
	le = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[25])))
	lf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eU == 0 {
		goto ca
	}
	lg = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, k, eT)
	a = m.M
	z = lg
cb:
	bC = 2806
	if z != 0 {
		goto cc
	}
	a0 = 0
	a1 = bC
o:
	cv = 0
	ju = cv
	jv = a0
	jw = cv
	jx = k
	jy = a1
	jz = cv
	jA = af
cd:
	jB = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = ao
	if b1 == 0 {
		goto G
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jC {
		goto G
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jD
	if jD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jE {
		goto H
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jF
	if jF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto I
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	L = jA
	v = ju
	w = jv
	E = c
	x = jw
	N = jx
	X = jy
	y = jz
	goto b
bL:
	kn = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	q = kn
	goto bM
bN:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ce
	}
	kq = m.G8
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, dG, kr)
	a = m.M
	if ks == 0 {
		ar = aQ
		as = am
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	dH = Fn1012(m, b9)
	a = m.M
	if dH == 0 {
		ar = aQ
		as = am
		goto d
	}
	O = dH
	goto an
bO:
	kw = m.Env.PyObject_GetAttr(m, O, dI)
	a = m.M
	F = kw
	goto bP
bQ:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		goto aw
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	kx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ky = m.G32
	if kx == ky {
		goto cf
	}
	dQ = b + 124
	au = 0
	aS = F
	dR = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kA
	G = Fn1001(m, aS, dQ, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if au == 0 {
		goto J
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto ax
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ax:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cb
	if G == cb {
		ar = cb
		as = am
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kC = m.G22
	if kB != kC {
		goto ch
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dW <= bt {
		goto ay
	}
	if bt <= dW>>1 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bt + 1
	kD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(kD+bt<<2))) = G
p:
	d1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 <= 1073741823 {
		goto cj
	}
	al = l0
	bq = c
	goto l
cf:
	bs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dM {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dM + 1
ck:
	dN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dN + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	dQ = b + 120
	au = ca
	aS = bs
	dR = 2
	goto cg
ch:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	cc = 0
	bu = m.Env.PyObject_VectorcallMethod(m, kG, b+120, int32(-2147483646), cc)
	a = m.M
	if bu == cc {
		ar = cc
		as = am
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dZ {
		goto p
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0
	if d0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto p
ay:
	dY = 0
	kE = m.Env.PyList_Append(m, q, G)
	a = m.M
	if kE < dY {
		ar = dY
		as = am
		goto d
	}
	goto p
cj:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	aK = l0
	aL = c
	bo = d6
	bp = c
	aM = 0
	goto m
bX:
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = d8 + 1
cm:
	cf = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cn:
	kJ = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ao = an
	r = cf
	s = kJ
	goto bY
f:
	ju = aF
	jv = aG
	jw = aH
	jx = 0
	jy = aI
	jz = aJ
	jA = l0
	goto cd
aC:
	aF = jq
	aG = jr
	aH = 0
	aI = js
	aJ = jt
	goto f
K:
	jp = 0
	jq = jp
	jr = df
	js = dg
	jt = jp
	goto aC
aD:
	df = 0
	dg = 2801
	goto K
L:
	jo = 0
	aF = jo
	aG = de
	aH = i
	aI = 2802
	aJ = jo
	goto f
e:
	mi = m.G33
	if n == mi {
		goto aE
	}
	mj = m.G34
	if n == mj {
		goto aE
	}
	mk = m.G5
	if n != mk {
		goto co
	}
aE:
	ml = m.G33
	g0 = base.B2i32(n == ml)
cp:
	if g0 == 0 {
		goto cq
	}
	d = n
	o = I
h:
	mm = m.G33
	if d == mm {
		goto aF
	}
	mn = m.G34
	if d == mn {
		goto aF
	}
	mo = m.G5
	if d != mo {
		goto cr
	}
aF:
	mp = m.G33
	g3 = base.B2i32(d == mp)
cs:
	if g3 == 0 {
		goto ct
	}
	mq = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[16])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if g5 == 0 {
		goto cu
	}
	ms = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	cP = ms
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	a7 = 0
	aq = 2810
	if cP == a7 {
		e = a7
		f = aq
		goto a
	}
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g6
	g7 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	cQ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[5])))
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cQ, mv)
	a = m.M
	if a8 == g6 {
		goto cw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g8 {
		S = a8
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = g8 + 1
	S = a8
aG:
	mz = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[17])))
	mA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if hc == 0 {
		goto cx
	}
	mB = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	T = mB
cy:
	if T != 0 {
		goto cz
	}
	hd = 0
	L = d
	v = S
	w = a7
	E = c
	x = hd
	N = o
	X = aq
	y = hd
	goto b
aH:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	I = gW
	n = gX
	goto e
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD == 0 {
		goto M
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fk {
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fl
	if fl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	if B == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bE == 0 {
		goto O
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fo {
		goto O
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fp
	if fp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
O:
	if C == 0 {
		goto P
	}
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		goto P
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	if ag != 0 {
		goto cA
	}
	fs = 0
	P = fs
	g = fs
Q:
	fv = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	cx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[5])))
	lr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, cx, lr)
	a = m.M
	if a2 == 0 {
		goto cB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		Q = a2
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fw + 1
	Q = a2
aI:
	lv = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[8])))
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fA == 0 {
		goto cC
	}
	lx = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, Q, fz)
	a = m.M
	h = lx
cD:
	if h != 0 {
		goto cE
	}
	fB = 0
	jq = Q
	jr = fB
	js = 2801
	jt = fB
	goto aC
bZ:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto aJ
	}
	kM = m.G8
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, ed, kN)
	a = m.M
	if kO != 0 {
		goto cF
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
	B = ch
	C = ch
	goto c
aJ:
	ci = Fn1012(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = 0
	if ci == cj {
		B = cj
		C = cj
		goto c
	}
	ad = ci
	goto b1
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b2:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ee {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ee + 1
cG:
	ef = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ef {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ef + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	aV = bw
	ei = 2
	av = bv
	ej = b + 120
	goto b3
b5:
	eB = 0
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if t == eB {
		B = eB
		C = bx
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = co
	k1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(k1)+112))
	ae = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ae == co {
		eE = co
		goto cI
	}
	aZ = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		goto cJ
	}
	eE = 1
cI:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	eH = 0
	k2 = Fn1263(m)
	a = m.M
	if k2 != 0 {
		B = eH
		C = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eI = m.G1
	if ae != 0 {
		goto cK
	}
	eJ = 26280
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI + eJ
	k3 = m.G39
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, eI+49410, b+112)
	a = m.M
	B = eH
	C = ae
	goto c
cM:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ex + 1
cN:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ey = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ey {
		cm = aX
		cn = aY
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey + 1
	cm = aX
	cn = aY
	goto as
E:
	B = 0
	C = cl
	goto c
ar:
	if aW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	kU = m.G1
	kV = m.G39
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+98481, b+80)
	a = m.M
	B = 0
	C = bx
	goto c
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eu == 2 {
		goto cM
	}
	aW = eu
	goto ar
cO:
	ck = 0
	if aW < ck {
		cl = ck
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	ev = m.G1
	if aW == 1 {
		goto cP
	}
	ew = 26280
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ev + ew
	kY = m.G39
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, ev+49410, b+96)
	a = m.M
	cl = ck
	goto E
cP:
	ew = 99017
	goto cQ
cJ:
	k6 = m.T0[cp].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k7 = Fn1266(m, k6, 2)
	a = m.M
	if 0 <= k7 {
		goto cR
	}
	B = t
	C = ae
	goto c
cK:
	eJ = 99017
	goto cL
cR:
	eK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eK {
		k = ae
		af = aZ
		goto F
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eL
	if eL != 0 {
		k = ae
		af = aZ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = ae
	af = aZ
	goto F
aN:
	a0 = fj
	a1 = 2805
	goto o
b8:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	cq = 0
	bB = m.Env.PyObject_VectorcallMethod(m, ld, b+120, int32(-2147483646), cq)
	a = m.M
	if bB == cq {
		fj = cq
		goto aN
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto n
av:
	eQ = 0
	lb = m.Env.PyList_Append(m, c, k)
	a = m.M
	if eQ <= lb {
		goto n
	}
	fj = eQ
	goto aN
ca:
	lh = m.Env.PyObject_GetAttr(m, k, eT)
	a = m.M
	z = lh
	goto cb
cc:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eV + 1
cS:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	A = m.Env.PyObject_VectorcallMethod(m, lj, b+120, int32(-2147483647), cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eW {
		goto R
	}
	cs = eW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		eY = cs
		goto cT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
cT:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if A == 0 {
		a0 = cr
		a1 = bC
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e0 + 1
cU:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	ap = m.Env.PyObject_VectorcallMethod(m, ll, b+120, int32(-2147483647), e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if e2 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
S:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if ap == cu {
		a0 = cu
		a1 = bC
		goto o
	}
	lm = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[29])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if e7 == 0 {
		goto cW
	}
	lo = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, c, e6, ap)
	a = m.M
	e8 = lo
cX:
	e9 = 0
	if e8 < e9 {
		a0 = e9
		a1 = bC
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aO:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	if r == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	if s == 0 {
		I = k
		n = af
		goto e
	}
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		I = k
		n = af
		goto e
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi == 0 {
		gW = k
		gX = af
		goto aH
	}
	I = k
	n = af
	goto e
cV:
	ct = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e4 = ct
cZ:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto S
cY:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3
	goto cZ
cW:
	lp = m.Env.PyObject_SetAttr(m, c, e6, ap)
	a = m.M
	e8 = lp
	goto cX
cA:
	aw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
c0:
	ax = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax == 0 {
		P = 0
		g = aw
		goto Q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fu {
		P = ax
		g = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fu + 1
	P = ax
	g = aw
	goto Q
cB:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c1
	}
	ls = m.G8
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fx, lt)
	a = m.M
	if lu == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fy = Fn1012(m, cx)
	a = m.M
	if fy == 0 {
		goto aD
	}
	Q = fy
	goto aI
cC:
	ly = m.Env.PyObject_GetAttr(m, Q, fz)
	a = m.M
	h = ly
	goto cD
cE:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	if g == h {
		bG = 1
		goto V
	}
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto W
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if lB&64 == 0 {
		goto W
	}
	lC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lC)+84))
	if -1 < fE {
		goto aQ
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lD&64 == 0 {
		goto aQ
	}
	fF = 1
	if g == h {
		a3 = fF
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto c2
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fG {
		goto c3
	}
	fK = 0
c4:
	bG = fK
V:
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	if ag == 0 {
		goto aS
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if lM == P {
		goto aS
	}
	lN = m.Env.PyException_SetTraceback(m, ag, P)
	a = m.M
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = ag
	if bH == 0 {
		goto X
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fU {
		goto X
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV
	if fV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		goto Y
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fX
	if fX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if P == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	if bG != 0 {
		goto c5
	}
	df = ah
	dg = 2800
	goto K
W:
	lL = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bG = lL
	goto V
aQ:
	if fE&67108864 == 0 {
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
aT:
	bG = cI
	goto V
i:
	fK = a3
	goto c4
c2:
	cB = g
c7:
	if cB == 0 {
		goto c8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fJ != h {
		cB = fJ
		goto c7
	}
	a3 = fF
	goto i
c3:
	cz = cy + 16
	cA = fG + -1
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	fI = base.B2i32(fH == h)
	if fH == h {
		a3 = fI
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	a3 = fI
	goto i
c8:
	lE = m.G30
	a3 = base.B2i32(h == lE)
	goto i
c6:
	cD = h + 16
	fL = cC
da:
	lF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g == lF {
		goto db
	}
	fM = fL + -1
	if fM != 0 {
		cD = cD + 4
		fL = fM
		goto da
	}
	cE = 0
dc:
	ay = *(*int32)(unsafe.Add(a, uint32(h+16+cE<<2)))
	lG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+84))
	if -1 < lH {
		goto j
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lI&64 == 0 {
		goto j
	}
	bF = 1
	if g == ay {
		a4 = bF
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cF == 0 {
		goto dd
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if fN < 1 {
		goto j
	}
	cG = cF + 16
	fO = fN
de:
	lJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if lJ == ay {
		a4 = bF
		goto k
	}
	fP = fO + -1
	if fP == 0 {
		goto j
	}
	cG = cG + 4
	fO = fP
	goto de
db:
	cI = 1
	goto aT
k:
	cI = a4
	goto aT
df:
	a4 = 0
	goto k
j:
	fR = cE + 1
	if fR != cC {
		cE = fR
		goto dc
	}
	goto df
dd:
	cH = g
dg:
	if cH == 0 {
		goto dh
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if fQ != ay {
		cH = fQ
		goto dg
	}
	a4 = bF
	goto k
dh:
	lK = m.G30
	if ay == lK {
		a4 = bF
		goto k
	}
	goto j
c5:
	cJ = m.G1
	Fn1009(m, cJ+39904, 2800, cJ+2354)
	a = m.M
	Fn1169(m, ac, b+140, b+132, b+136)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[16])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if f1 == 0 {
		goto di
	}
	lP = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	i = lP
dj:
	if i != 0 {
		goto dk
	}
	df = ah
	dg = 2802
	goto K
di:
	lQ = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	i = lQ
	goto dj
dk:
	f2 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[5])))
	lS = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cK, lS)
	a = m.M
	if a5 == 0 {
		goto dl
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f3 {
		R = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f3 + 1
	R = a5
aU:
	lW = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[17])))
	lX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if f7 == 0 {
		goto dm
	}
	lY = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, R, f6)
	a = m.M
	D = lY
dn:
	if D != 0 {
		goto do
	}
	aF = 0
	aG = ah
	aH = i
	aI = 2802
	aJ = R
	goto f
dl:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dp
	}
	lT = m.G8
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, f4, lU)
	a = m.M
	if lV == 0 {
		de = ah
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	f5 = Fn1012(m, cK)
	a = m.M
	if f5 == 0 {
		de = ah
		goto L
	}
	R = f5
	goto aU
dm:
	lZ = m.Env.PyObject_GetAttr(m, R, f6)
	a = m.M
	D = lZ
	goto dn
do:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f8 {
		goto aV
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f9
	if f9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	l1 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[30])))
	ga = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ga {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ga + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	cL = 0
	ai = m.Env.PyObject_VectorcallMethod(m, l3, b+120, int32(-2147483646), cL)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	gd = 2803
	if ai == 0 {
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = 0
		goto f
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	l4 = m.G15
	if ge == l4 {
		goto dr
	}
	l5 = m.G5
	if ai != l5 {
		gf = m.G1
		l6 = *(*int32)(unsafe.Add(a, uint32(ge)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
		l7 = m.G26
		l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
		l9 = m.Env.PyErr_Format(m, l8, gf+26051, b+64)
		a = m.M
		aF = cL
		aG = D
		aH = i
		aI = gd
		aJ = ai
		goto f
	}
dr:
	ma = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mb = m.G32
	if ma == mb {
		goto ds
	}
	gk = -2147483647
	aA = 0
	a6 = D
	gl = aT
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	H = Fn1001(m, a6, gl, gk)
	a = m.M
	if aA == 0 {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto aY
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	if H != 0 {
		goto du
	}
	de = 0
	goto L
ds:
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gg {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg + 1
dv:
	gh = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gh + 1
dw:
	gi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	gk = 2
	aA = cN
	a6 = cM
	gl = b + 120
	goto dt
du:
	mc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	md = m.G22
	if mc != md {
		goto dx
	}
	gt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gt <= bI {
		goto a0
	}
	if bI <= gt>>1 {
		goto a0
	}
	gu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gu {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gu + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bI + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(me+bI<<2))) = H
q:
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gC {
		goto a2
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gD
	if gD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto ab
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gE {
		goto ab
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	if gF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gG
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == gG {
		goto ac
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ac:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gJ
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM == gJ {
		goto ad
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gK {
		goto ad
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gL
	if gL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ad:
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = ao
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gN
	if bN == gN {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ae:
	if r == 0 {
		goto af
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gQ {
		goto af
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gR
	if gR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
af:
	gS = 0
	if s != 0 {
		goto dz
	}
	I = gS
	n = l0
	goto e
dA:
	gy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gy {
		goto q
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gz
	if gz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto q
a3:
	aF = H
	aG = gx
	aH = i
	aI = 2802
	aJ = 0
	goto f
dx:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	gw = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, mh, b+120, int32(-2147483646), gw)
	a = m.M
	if bJ != 0 {
		goto dA
	}
	gx = gw
	goto a3
a0:
	gv = 0
	mf = m.Env.PyList_Append(m, i, H)
	a = m.M
	if mf < gv {
		gx = gv
		goto a3
	}
	goto q
dz:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(gT <= 1073741823) {
		I = gS
		n = l0
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	gV = 0
	if gU != 0 {
		I = gV
		n = l0
		goto e
	}
	gW = gV
	gX = l0
	goto aH
co:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if gY <= gZ {
		g0 = gZ
		goto cp
	}
	cO = 0
	L = n
	v = cO
	w = gY
	E = c
	x = cO
	N = I
	X = 2807
	y = cO
	goto b
cq:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if jm <= 1073741823 {
		goto dB
	}
	Y = n
	Z = c
	aa = I
	goto g
a4:
	jl = 0
	L = d
	v = jl
	w = ji
	E = c
	x = jl
	N = o
	X = jj
	y = jk
	goto b
a:
	ji = e
	jj = f
	jk = 0
	goto a4
dC:
	e = bT
	f = 2813
	goto a
cr:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto cs
	}
	e = g1
	f = 2809
	goto a
a5:
	goto dC
a6:
	nm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nn = m.G32
	if nm == nn {
		goto dD
	}
	it = -2147483647
	bf = aj
	aD = 0
	iu = aT
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	l = Fn1001(m, bf, iu, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	if aD == 0 {
		goto ag
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iv {
		goto ag
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iw
	if iw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto a7
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	ak = 2816
	if l == bg {
		e = bg
		f = ak
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	no = m.G16
	if iz == no {
		goto dF
	}
	np = m.G22
	if iz != np {
		goto dG
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iA != 2 {
		bi = iA
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		iD = iB
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC + 1
	nq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iD = nq
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	c6 = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(c6)))
	if iE <= 1073741823 {
		iK = bh
		iL = iE
		c9 = c6
		goto a9
	}
	bk = bh
	bl = c6
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(l)))
	if iM <= 1073741823 {
		goto dI
	}
	p = bk
	bn = b + 136
	W = bl
r:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = i5
	if o == i5 {
		goto ah
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto ah
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i8 {
		goto bb
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i9
	if i9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G22
	if nF != nG {
		goto dJ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ja <= bZ {
		goto bc
	}
	if bZ <= ja>>1 {
		goto bc
	}
	jb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bZ + 1
	nH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nH+bZ<<2))) = p
dL:
	d = W
	o = p
	goto h
ct:
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in <= 1073741823 {
		goto dM
	}
	Y = d
	Z = c
	aa = o
	goto g
cu:
	mt = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	cP = mt
	goto cv
cw:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dN
	}
	mw = m.G8
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, g9, mx)
	a = m.M
	if my == 0 {
		e = a7
		f = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	ha = Fn1012(m, cQ)
	a = m.M
	if ha == 0 {
		e = a7
		f = aq
		goto a
	}
	S = ha
	goto aG
cx:
	mC = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	T = mC
	goto cy
cz:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mE = m.G32
	if mD == mE {
		goto dO
	}
	hk = 0
	a9 = T
	hl = -2147483647
	hm = aT
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hk
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mG
	mH = Fn1001(m, a9, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mH
	bP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bP == 0 {
		goto ai
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto ai
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hp {
		goto be
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hq
	if hq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
be:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U != 0 {
		goto dQ
	}
	e = 0
	f = aq
	goto a
dO:
	bO = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hg {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg + 1
dR:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
dS:
	hi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	hk = bO
	a9 = cR
	hl = 2
	hm = b + 120
	goto dP
dQ:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mJ = m.G22
	if mI != mJ {
		goto dT
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hr <= bQ {
		goto bg
	}
	if bQ <= hr>>1 {
		goto bg
	}
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hs + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bQ + 1
	mK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(mK+bQ<<2))) = U
s:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto bh
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto bi
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bi:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = Fn1176(m, d, aB, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	bS = 2812
	if aC == aB {
		e = aB
		f = bS
		goto a
	}
	hA = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	cT = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[32])))
	mP = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mO, cT, mP)
	a = m.M
	if ba == 0 {
		goto dV
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hB {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hB + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	bb = ba
dX:
	bT = 0
	hE = m.Env.PySequence_Contains(m, bb, aC)
	a = m.M
	if hE < bT {
		e = bT
		f = bS
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hH {
		goto bk
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hI
	if hI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if hE != 1 {
		goto dY
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hJ
	hK = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[1])))
	cV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[3])))
	mU = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, mT, cV, mU)
	a = m.M
	if bc == hJ {
		goto dZ
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		K = bc
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hL + 1
	K = bc
bl:
	cW = 0
	cX = Fn1176(m, d, cW, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = 2813
	if cX != 0 {
		goto d0
	}
	hO = 0
	L = d
	v = hO
	w = cW
	E = c
	x = K
	N = o
	X = cY
	y = hO
	goto b
dT:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cS = 0
	bR = m.Env.PyObject_VectorcallMethod(m, mN, b+120, int32(-2147483646), cS)
	a = m.M
	if bR == cS {
		e = cS
		f = aq
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hu {
		goto s
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hv
	if hv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto s
bg:
	ht = 0
	mL = m.Env.PyList_Append(m, J, U)
	a = m.M
	if mL < ht {
		e = ht
		f = aq
		goto a
	}
	goto s
dV:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto bm
	}
	mQ = m.G8
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_GivenExceptionMatches(m, hC, mR)
	a = m.M
	if mS != 0 {
		goto d1
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hD
	e = hD
	f = bS
	goto a
bm:
	cU = Fn1012(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	if cU == 0 {
		e = aB
		f = bS
		goto a
	}
	bb = cU
	goto dX
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dY:
	ij = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[33])))
	ni = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, nh, c3, ni)
	a = m.M
	if be == 0 {
		goto d2
	}
	ik = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ik {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ik + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	aj = be
	goto a6
dZ:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto d4
	}
	mV = m.G8
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, hM, mW)
	a = m.M
	if mX == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	hN = Fn1012(m, cV)
	a = m.M
	if hN == 0 {
		goto a5
	}
	K = hN
	goto bl
d0:
	mY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mZ = m.G32
	if mY == mZ {
		goto d5
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hT = m0
	hU = -2147483646
	bd = K
	hV = aT
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = m2
	m3 = Fn1001(m, bd, hV, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = m3
	bV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bV == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hW {
		goto aj
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hX
	if hX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hY = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hY {
		goto bn
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hZ
	if hZ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		goto bo
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = h1
	if h1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	c1 = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == c1 {
		e = c1
		f = cY
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m5 = m.G22
	if m4 != m5 {
		goto d7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h2 <= bW {
		goto bp
	}
	if bW <= h2>>1 {
		goto bp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h3 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW + 1
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(m6+bW<<2))) = V
t:
	h9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h9 {
		goto bq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ia
	if ia != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+56))
	if id == ib {
		goto d9
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if ie != 0 {
		goto ea
	}
d9:
	na = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = na
	nb = m.G1
	nc = m.G26
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, nb+62991, b)
	a = m.M
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ig
	e = ig
	f = 2814
	goto a
d5:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP + 1
eb:
	hQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hQ + 1
ec:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto br
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
br:
	hT = bU
	hU = 3
	bd = cZ
	hV = b + 120
	goto d6
ed:
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h7 {
		goto t
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h8
	if h8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto t
bs:
	ji = 0
	jj = cY
	jk = h6
	goto a4
d7:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	h5 = 0
	bX = m.Env.PyObject_VectorcallMethod(m, m9, b+120, int32(-2147483646), h5)
	a = m.M
	if bX != 0 {
		goto ed
	}
	h6 = h5
	goto bs
bp:
	h4 = 0
	m7 = m.Env.PyList_Append(m, c, V)
	a = m.M
	if m7 < h4 {
		h6 = h4
		goto bs
	}
	goto t
ea:
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[12])))
	c2 = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, d, ng)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	if c2 == 0 {
		e = c1
		f = 2814
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bt
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d = c2
	goto h
d2:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto bu
	}
	nj = m.G8
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, il, nk)
	a = m.M
	if nl != 0 {
		goto ee
	}
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = im
	e = im
	f = 2816
	goto a
bu:
	c4 = Fn1012(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c4
	if c4 != 0 {
		aj = c4
		goto a6
	}
	e = bT
	f = 2816
	goto a
ee:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dM:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	aK = d
	aL = c
	bo = io
	bp = c
	aM = o
	goto m
dD:
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ip {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ip + 1
ef:
	iq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	ir = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ir {
		goto bv
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = is
	if is != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	it = 2
	bf = bY
	aD = c5
	iu = b + 120
	goto dE
bw:
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	p = i2
	bn = i3
	W = i4
	goto r
dI:
	iZ = iM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iZ
	i0 = b + 136
	if iZ != 0 {
		p = bk
		bn = i0
		W = bl
		goto r
	}
	i1 = l
	i2 = bk
	i3 = i0
	i4 = bl
	goto bw
dG:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	if u == 0 {
		e = bg
		f = ak
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iN {
		goto bx
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iO
	if iO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bx:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = da
	ny = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	aE = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	if aE == da {
		iP = da
		goto eh
	}
	bm = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bm != 0 {
		goto ei
	}
	iP = 1
eh:
	iQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iQ {
		goto by
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iR
	if iR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
by:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	nz = Fn1263(m)
	a = m.M
	if nz != 0 {
		e = dc
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iP
	iS = m.G1
	if aE != 0 {
		goto ej
	}
	iT = 26280
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iS + iT
	nA = m.G39
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, iS+49410, b+48)
	a = m.M
	e = dc
	f = ak
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(c9))) = iL + 1
	bk = iK
	bl = c9
	goto ba
el:
	bj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bj
	iI = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iI {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iI + 1
em:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= iJ {
		bk = bj
		bl = c8
		goto ba
	}
	iK = bj
	iL = iJ
	c9 = c8
	goto a9
a8:
	if bi < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	nr = m.G1
	ns = m.G39
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+98481, b+16)
	a = m.M
	e = bg
	f = ak
	goto a
dF:
	iF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iF == 2 {
		goto el
	}
	bi = iF
	goto a8
en:
	c7 = 0
	if bi < c7 {
		e = c7
		f = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	iG = m.G1
	if bi == 1 {
		goto eo
	}
	iH = 26280
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG + iH
	nv = m.G39
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, iG+49410, b+32)
	a = m.M
	e = c7
	f = ak
	goto a
eo:
	iH = 99017
	goto ep
ei:
	iU = 0
	nD = m.T0[db].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nE = Fn1266(m, nD, 2)
	a = m.M
	if iU <= nE {
		goto eq
	}
	iV = 0
	L = d
	v = iV
	w = iU
	E = c
	x = bm
	N = o
	X = ak
	y = iV
	goto b
ej:
	iT = 99017
	goto ek
eq:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(iW <= 1073741823) {
		p = aE
		bn = b + 132
		W = bm
		goto r
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	iY = b + 132
	if iX == 0 {
		i1 = u
		i2 = aE
		i3 = iY
		i4 = bm
		goto bw
	}
	p = aE
	bn = iY
	W = bm
	goto r
bz:
	dd = 0
	L = W
	v = dd
	w = jg
	E = c
	x = dd
	N = p
	X = jh
	y = dd
	goto b
dJ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	jd = 0
	b0 = m.Env.PyObject_VectorcallMethod(m, nK, b+120, int32(-2147483646), jd)
	a = m.M
	if b0 != 0 {
		goto er
	}
	jg = jd
	jh = 2817
	goto bz
bc:
	jc = 0
	nI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if jc <= nI {
		d = W
		o = p
		goto h
	}
	jg = jc
	jh = 2817
	goto bz
er:
	je = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < je {
		d = W
		o = p
		goto h
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jf
	if jf != 0 {
		d = W
		o = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto dL
dB:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	aK = n
	aL = c
	bo = jn
	bp = c
	aM = I
	goto m
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = L
	aL = 0
	bo = nL
	bp = E
	aM = N
	goto m
}
func Fn2665(m *base.Module, l0 int32) int32 {
	a := m.M
	var bD, d, bE, ac, bF, bG, bH, ad, ae, A, H, af, ag, ah, ai, aj int32
	var ak, I, bI, bJ, bK, bL, J, al, K, am, bM, an, L, bN, ao, bO int32
	var ap, aq, ar, as, N, at, au, O, B, P, Q, av, bP, aw, ax, C int32
	var bQ, D, bR, ay, az, aA, E, aB, o, p, bS, aC, bT, aD, bU, aE int32
	var R, bV, bW, bX, aF, u, bY, aG, S, bZ, aH, b0, aI, b1, aJ, v int32
	var aK, aL, aM, aN, b2, b3, T, b4, b5, b6, aO, aP, aQ, b7, b8, b9 int32
	var ca, U, cb, cc, cd, ce, V, cf, cg, aR, ch, ci, cj, ck, cl, cm int32
	var cn, co, k, cp, W, cq, cr, cs, q, aS, aT, ct, cu, cv, aU, aV int32
	var F, cw, cx, r, aW, cy, cz, cA, aX, aY, aZ, cB, cC, l, a0, cD int32
	var a1, s, cE, cF, cG, a2, a3, a4, a5, w, cH, cI, cJ, cK, n, cL int32
	var a6, a7, cM, cN, cO, a8, a9, x, cP, cQ, cR, cS, h, cT, cU, X int32
	var ba, bb, bc, cV, cW, cX, bd, be, y, cY, cZ, c0, c1, i, c2, c3 int32
	var Y, bf, bg, bh, c4, c5, c6, bi, bj, z, c7, c8, c9, da, j, db int32
	var dc, Z, bk, bl, bm, dd, de, df, bn, bo, t, bp, bq, dg, dh, di int32
	var br, bs, g, e, f, bt, bu, bv, bw, bx, b, c, dj, by, dk, dl int32
	var aa, bz, G, dm, bA, bB, dn, do, dp, dq, dr, ds, bC, ab int32
	_, _, _, _, _ = bM, cL, cT, c2, db
	bD = m.G0
	d = bD - 256
	m.G0 = d
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[35])))
	if ac == 0 {
		goto q
	}
	if ac != l0 {
		goto r
	}
	ab = 0
e:
	m.G0 = d + 256
	return ab
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ad {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + 1
s:
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35]))) = l0
	A = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36]))) = A
	H = 0
	if A != 0 {
		goto t
	}
	b = H
	c = 1
a:
	dj = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[35])))
	if by == 0 {
		goto u
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[36])))
	if b^1|base.B2i32(dl == 0) != 0 {
		G = by
		goto v
	}
	aa = m.G1
	Fn2678(m, aa+16659, c, aa+1379)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	if bz == 0 {
		goto c
	}
	G = bz
v:
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[35]))) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
c:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[35])))
	if ds != 0 {
		goto w
	}
	bC = -1
x:
	ab = bC
	goto e
r:
	bF = m.G1
	bG = m.G6
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+92331)
	a = m.M
	ab = -1
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
y:
	ag = m.G1
	ah = m.Env.PyImport_AddModuleRef(m, ag+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37]))) = ah
	if ah == 0 {
		b = H
		c = 1
		goto a
	}
	ai = m.G1
	aj = m.Env.PyImport_AddModuleRef(m, ai+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[38]))) = aj
	if aj == 0 {
		b = H
		c = 1
		goto a
	}
	ak = 0
	I = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	bK = m.Env.PyObject_SetAttrString(m, bI, I+79331, bJ)
	a = m.M
	if !(ak <= bK) {
		b = ak
		c = 1
		goto a
	}
	bL = m.G7
	J = *(*int32)(unsafe.Add(a, uint32(bL)))
	if J&-65536 == 51314688 {
		goto z
	}
	al = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(J) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(J)>>(uint(al)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 16664
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K + 50919
	am = d + 48
	bM = m.Env.PyOS_snprintf(m, am, int32(200), K+70480, d+al)
	a = m.M
	an = 1
	L = 0
	bN = m.Env.PyErr_WarnEx(m, L, am, an)
	a = m.M
	if bN < L {
		b = L
		c = an
		goto a
	}
z:
	ao = 0
	bO = m.G1
	ap = m.Env.PyTuple_New(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39]))) = ap
	if ap == 0 {
		b = ao
		c = 1
		goto a
	}
	aq = 0
	ar = m.G1
	as = m.Env.PyBytes_FromStringAndSize(m, ar+99017, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40]))) = as
	if as == 0 {
		b = aq
		c = 1
		goto a
	}
	N = 0
	at = m.G1
	au = m.Env.PyUnicode_FromStringAndSize(m, at+99017, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41]))) = au
	if au == N {
		b = N
		c = 1
		goto a
	}
	O = 0
	B = O
	P = O
	Q = O
A:
	av = m.G1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av+227856+B))))
	aw = bP & 31
	ax = 0
	C = m.Env.PyUnicode_DecodeUTF8(m, av+228112+P, aw, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	if C == ax {
		D = C
		goto f
	}
	if uint32(Q) < 10 {
		D = C
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+48))
	D = bQ
f:
	if D != 0 {
		goto B
	}
	b = 0
	c = 1
	goto a
C:
	aA = m.G1
	E = aA + 228112 + ay
	aB = m.Env.PyBytes_FromStringAndSize(m, E, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42]))) = aB
	o = 0
	p = 1
	if aB == o {
		b = o
		c = p
		goto a
	}
	bS = m.G1
	aC = m.Env.PyBytes_FromStringAndSize(m, E+2, int32(133))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43]))) = aC
	if aC == 0 {
		b = o
		c = p
		goto a
	}
	bT = m.G1
	aD = m.Env.PyBytes_FromStringAndSize(m, E+135, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[44]))) = aD
	if aD == 0 {
		b = o
		c = p
		goto a
	}
	bU = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, E+140, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45]))) = aE
	if aE == 0 {
		b = o
		c = p
		goto a
	}
	R = 148
D:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+899780+R)))
	bX = m.Env.PyObject_Hash(m, bW)
	a = m.M
	if bX == -1 {
		b = o
		c = p
		goto a
	}
	aF = R + 4
	if aF != 408 {
		R = aF
		goto D
	}
	u = 0
	bY = m.G1
	aG = m.Env.PyLong_FromLong(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[46]))) = aG
	if aG == u {
		b = u
		c = p
		goto a
	}
	S = 1
	bZ = m.G1
	aH = m.Env.PyLong_FromLong(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47]))) = aH
	if aH == 0 {
		b = u
		c = S
		goto a
	}
	b0 = m.G1
	aI = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[48]))) = aI
	if aI == 0 {
		b = u
		c = S
		goto a
	}
	b1 = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	aJ = 1
	v = m.Env.PyTuple_Pack(m, aJ, d)
	a = m.M
	if v == 0 {
		goto E
	}
	aK = m.G1
	aL = Fn2666(m, 0, aK+725696, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[49]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		T = aL
		goto F
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[49])))
	T = b3
F:
	if T != 0 {
		aO = T
		goto g
	}
E:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto H
	}
	b = 1
	c = aJ
	goto a
B:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR+899780+B+148))) = D
	ay = P + aw
	az = Q + 1
	if az != 61 {
		B = B + 4
		P = ay
		Q = az
		goto A
	}
	goto C
g:
	aP = m.G1
	aQ = Fn2666(m, aO, aP+725784, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[50]))) = aQ
	if aQ != 0 {
		goto I
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto b
	}
I:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		goto b
	}
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[51])))
	if ca == 0 {
		goto J
	}
	U = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[52])))
	cd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	ce = m.Env.PyObject_SetAttr(m, cb, cc, cd)
	a = m.M
	if ce < 0 {
		goto b
	}
J:
	V = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if V == 0 {
		goto b
	}
	cf = m.G1
	cg = m.Env.PyDict_GetItemString(m, V, cf+16664)
	a = m.M
	if cg != 0 {
		goto K
	}
	aR = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	ci = m.Env.PyDict_SetItemString(m, V, aR+16664, ch)
	a = m.M
	if ci < 0 {
		goto b
	}
K:
	cj = Fn2667(m)
	a = m.M
	if cj < 0 {
		goto b
	}
	ck = Fn2668(m)
	a = m.M
	if ck < 0 {
		goto b
	}
	cl = Fn2669(m)
	a = m.M
	if cl < 0 {
		goto b
	}
	cm = Fn2670(m)
	a = m.M
	if cm < 0 {
		goto b
	}
	cn = Fn2671(m)
	a = m.M
	if cn < 0 {
		goto b
	}
	co = Fn2672(m)
	a = m.M
	if co < 0 {
		goto b
	}
	k = 1
	cp = Fn2673(m)
	a = m.M
	if 0 <= cp {
		goto L
	}
	b = k
	c = 1
	goto a
H:
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
	aO = b6
	goto g
b:
	bx = 1
	b = bx
	c = bx
	goto a
L:
	W = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cs
	q = Fn2674(m, d+48, 3)
	a = m.M
	if q == 0 {
		b = k
		c = 7
		goto a
	}
	aS = 0
	aT = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[36])))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[57])))
	cv = m.Env.PyDict_SetItem(m, ct, cu, q)
	a = m.M
	if aS <= cv {
		goto M
	}
	g = q
	e = 7
	f = aS
d:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		b = k
		c = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		b = k
		c = e
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		b = k
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	c = e
	goto a
M:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	F = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	r = Fn2675(m, cx, F, F)
	a = m.M
	if r == 0 {
		b = k
		c = 14
		goto a
	}
	aW = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[36])))
	cz = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[58])))
	cA = m.Env.PyDict_SetItem(m, cy, cz, r)
	a = m.M
	if !(0 <= cA) {
		g = r
		e = 14
		f = F
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[60])))
	l = Fn2675(m, cC, d+48, 1)
	a = m.M
	if l == 0 {
		b = 1
		c = 15
		goto a
	}
	a0 = 15
	cD = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[59])))
	s = Fn2676(m, l, a1)
	a = m.M
	if s == 0 {
		g = l
		e = a0
		f = F
		goto d
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[36])))
	cG = m.Env.PyDict_SetItem(m, cF, a1, s)
	a = m.M
	if !(0 <= cG) {
		g = l
		e = a0
		f = s
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	w = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	n = Fn2677(m, w+725632, cH, cI, cJ, cK)
	a = m.M
	if n == 0 {
		b = 1
		c = 19
		goto a
	}
	cL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	a6 = 0
	a7 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[36])))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	cO = m.Env.PyDict_SetItem(m, cM, cN, n)
	a = m.M
	if !(a6 <= cO) {
		g = n
		e = 19
		f = a6
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	x = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[54])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	h = Fn2677(m, x+725648, cP, cQ, cR, cS)
	a = m.M
	if h == 0 {
		b = 1
		c = 32
		goto a
	}
	cT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	cU = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = X
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
N:
	bb = 0
	bc = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[36])))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[54])))
	cX = m.Env.PyDict_SetItem(m, cV, cW, h)
	a = m.M
	if !(bb <= cX) {
		g = h
		e = 32
		f = bb
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	y = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	i = Fn2677(m, y+725664, cY, cZ, c0, c1)
	a = m.M
	if i == 0 {
		b = 1
		c = 43
		goto a
	}
	c2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i)
	a = m.M
	c3 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = Y
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
O:
	bg = 0
	bh = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	c6 = m.Env.PyDict_SetItem(m, c4, c5, i)
	a = m.M
	if !(bg <= c6) {
		g = i
		e = 43
		f = bg
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	z = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	da = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	j = Fn2677(m, z+725680, c7, c8, c9, da)
	a = m.M
	if j == 0 {
		b = 1
		c = 56
		goto a
	}
	db = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	dc = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
P:
	bl = 0
	bm = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[36])))
	de = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[67])))
	df = m.Env.PyDict_SetItem(m, dd, de, j)
	a = m.M
	if !(bl <= df) {
		g = j
		e = 56
		f = bl
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto b
	}
	bp = 0
	bq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[36])))
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[70])))
	di = m.Env.PyDict_SetItem(m, dg, dh, t)
	a = m.M
	if !(bp <= di) {
		g = t
		e = 1
		f = bp
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
u:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn != 0 {
		goto c
	}
	do = m.G1
	dp = m.G3
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+16659)
	a = m.M
	goto c
w:
	bC = 0
	goto x
}
func Fn4989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fG, lK, b, fH, co, fI, dB, fJ, dC, fK, dD, fL, lL, lM, dE, fM int32
	var dF, fN, dG, fO, cp, lN, lO, lP, lQ, lR, fP, fQ, dH, dI, lS, dJ int32
	var dK, bh, bi, lT, lU, lV, lW, fR, lX, lY, r, fS, fT, lZ, l4, bj int32
	var bK, fU, fV, dL, dM, fW, fX, aL, aj, cq, cr, fY, s, fZ, f0, f1 int32
	var f2, f3, f4, l5, l6, dN, c, f5, f6, f7, bL, f8, l7, l8, A, f9 int32
	var ga, gb, gc, gd, ge, bk, aa, gf, l9, ma, j, gg, gh, gi, gj, dO int32
	var ab, n, ak, gk, gl, mb, dP, mc, bM, gm, gn, md, me, mf, gp, ac int32
	var mg, mh, cs, dQ, gq, gr, gs, gt, bN, gu, gv, gw, gx, B, ct, gy int32
	var gz, gA, gB, gC, gD, mi, mj, gE, gF, gG, gH, cu, bO, mk, gI, cv int32
	var t, dR, gJ, gK, dS, cw, g, f, e, l, ml, mm, gL, bl, mn, dT int32
	var gM, dU, gN, gO, dV, mo, dW, dX, gP, gQ, mp, mq, mr, cx, gR, gS int32
	var ms, gT, gU, dY, mt, mu, al, mv, mw, bP, bQ, gV, gW, dZ, d0, gX int32
	var gY, aM, bR, cy, cz, gZ, d, g0, g1, g2, g3, am, g4, mx, my, g5 int32
	var mz, mA, mB, an, d1, cA, mC, g6, mD, mE, mF, g7, mG, mH, ao, g8 int32
	var g9, cB, mI, mJ, aN, aO, mK, bm, ha, hb, hc, d2, hd, he, aP, hf int32
	var mL, hg, mM, ap, hh, hi, hj, d3, bn, hk, hl, mN, hm, hn, ho, hp int32
	var hq, mO, mP, mQ, hr, hs, ht, bo, hu, mR, mS, mT, hv, hw, hx, mU int32
	var mV, hy, hz, cC, mW, hA, i, d4, d5, d6, aQ, bS, mX, mY, hB, bT int32
	var mZ, d7, hC, d8, hD, hE, d9, ea, hF, hG, m0, m1, m2, eb, hH, hI int32
	var hJ, k, aR, ec, hK, m3, h, hL, hM, bU, hN, hO, m4, m5, hP, m6 int32
	var m7, m8, ed, hQ, cD, bp, cE, m9, hR, hS, hT, hU, hV, ee, bq, hW int32
	var hX, na, nb, v, hY, hZ, h0, h1, ef, h2, cF, h3, br, h4, nc, nd int32
	var h5, h6, cG, ne, h7, w, eg, aS, nf, ng, h8, bs, nh, eh, h9, ei int32
	var ia, ib, ej, ni, ek, el, ic, id, nj, nk, nl, ie, ig, nm, ih, bV int32
	var nn, cH, no, ii, ij, ik, il, np, im, in, io, ip, ad, iq, ir, em int32
	var V, aT, is, nq, nr, ns, nt, it, iu, bW, nu, en, nv, eo, iv, iw int32
	var cI, ix, iy, iz, ep, cJ, cK, iA, iB, iC, eq, er, es, et, eu, ev int32
	var ew, iD, iE, iF, ex, ey, ez, eA, eB, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, eC, eD, eE, eF, eG, eH, eI, eJ, iG, eK, p, iH, iI, nw int32
	var iJ, nx, iK, ny, nz, ae, cL, nA, iL, nB, iM, nC, nD, q, iN, iO int32
	var iP, iQ, iR, iS, iT, nE, eL, nF, bX, iU, iV, nG, nH, nI, iW, a3 int32
	var iX, iY, iZ, nJ, i0, nK, i1, nL, nM, a4, eM, bY, i2, i3, i4, nN int32
	var eN, nO, bZ, i5, i6, nP, nQ, nR, i7, af, nS, nT, eO, eP, i8, i9 int32
	var ja, jb, b0, jc, bt, jd, je, nU, jf, jg, jh, ji, jj, o, jk, jl int32
	var jm, b1, jn, jo, nV, eQ, nW, b2, jp, jq, nX, nY, nZ, jr, ag, n0 int32
	var n1, eR, eS, js, jt, ju, jv, b3, jw, bu, jx, jy, n2, jz, jA, jB int32
	var jC, eT, ah, jD, n3, n4, eU, jE, jF, jG, cM, n5, jH, n6, W, eV int32
	var eW, jI, eX, x, y, n7, n8, jJ, b4, n9, eY, jK, eZ, jL, e0, jM int32
	var cN, e1, jN, oa, ob, oc, jO, jP, jQ, jR, jS, jT, ai, jU, jV, jW int32
	var od, oe, jX, jY, cO, bv, cP, e2, jZ, j0, j1, e3, j2, j3, j4, of int32
	var bw, bx, e4, u, j5, og, oh, j6, j7, cQ, j8, oi, j9, e5, ka, kb int32
	var b5, oj, ok, ol, om, e6, kc, kd, on, oo, op, cR, ke, e7, kf, kg int32
	var e8, kh, e9, fa, ki, kj, z, kk, kl, fb, oq, fc, a5, b6, km, kn int32
	var ko, or, kp, kq, os, ot, ou, ov, ow, kr, ks, X, by, kt, ku, kv int32
	var kw, b7, ox, fd, kx, oy, oz, fe, cS, ky, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, kz, kA, c1, a6, c2, c3, kB, kC, kD, b8, ff, kE, kF, kG int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, kH, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var kI, kJ, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, fq, fr, fs int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, C, D, E int32
	var F, G, H, I, J, K, L, N, O, P, kX, kY, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, kZ, bg, k0, Y, k1, k2, Q, aq int32
	var R, Z, ar, as, at, S, T, au, av, aw, ax, ay, az, aA, dg, k3 int32
	var k4, dh, k5, k6, k7, k8, k9, la, lb, lc, ld, ft, fu, fv, fw, di int32
	var fx, fy, fz, fA, fB, fC, fD, oA, dj, fE, dk, dl, dm, fF, dn, do int32
	var dp, dq, dr, ds, dt, le, aB, U, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt int32
	var lu, lv, lw, du, lx, ly, dv, lz, lA, dw, lB, lC, cl, dx, oB, oC int32
	var oD, dy, lD, lE, dz, lF, lG, dA, lH, lI, lJ, cm, cn int32
	var oE, oF int64
	_, _, _, _, _, _ = lP, mF, om, op, ou, oD
	fG = 0
	lK = m.G0
	b = lK - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	fH = m.G1
	oE = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(fH)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oF
	if l3 == fG {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto j
	}
	if co == 0 {
		goto aq
	}
	fI = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp + 72000
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp + 26280
	lN = m.G26
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, cp+98397, b+64)
	a = m.M
k:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dz == 0 {
		goto x
	}
	lF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lF {
		goto x
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lG
	if lG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
x:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dA == 0 {
		goto y
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lH {
		goto y
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lI
	if lI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
y:
	lJ = m.G1
	Fn4607(m, lJ+71973, 1376, lJ+1913)
	a = m.M
	cm = b
	cn = 0
l:
	m.G0 = cm + 176
	return cn
j:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dy == 0 {
		goto k
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < lD {
		goto k
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lE
	if lE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx + 72000
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx + 26280
	oB = m.G26
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = m.Env.PyErr_Format(m, oC, dx+98397, b+96)
	a = m.M
	goto j
bI:
	cl = bi + 2
	goto e
bJ:
	cl = bi + 3
	goto e
bK:
	cl = l2 + dI
	goto e
m:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fT {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fT + 1
bL:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l4 = m.G32
	if lZ == l4 {
		goto bM
	}
	aL = r
	aj = fS
	cq = b + 132
	cr = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	fY = 0
	s = Fn4603(m, aL, cq, cr, fY)
	a = m.M
	if aj == fY {
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fZ {
		goto A
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f0
	if f0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	f1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	if s != 0 {
		goto bN
	}
	k1 = 1379
	k2 = f3
bO:
	Q = 0
	aq = Q
	R = Q
	Z = b
	ar = Q
	as = Q
	at = k1
	S = k2
	T = Q
	au = s
	av = Q
	aw = Q
	ax = Q
	ay = Q
	az = Q
	aA = Q
b:
	dg = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if dg == 0 {
		goto B
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k3 {
		goto B
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k4
	if k4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(Z)+164))
	if dh == 0 {
		goto C
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k5 {
		goto C
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k6
	if k6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
C:
	if R == 0 {
		goto D
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < k7 {
		goto D
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = k8
	if k8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	if T == 0 {
		goto E
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k9 {
		goto E
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = la
	if la != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	if S == 0 {
		goto F
	}
	lb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lb {
		goto F
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lc
	if lc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	ld = m.G1
	Fn4607(m, ld+71973, at, ld+1913)
	a = m.M
	ft = aq
	fu = Z
	fv = ar
	fw = as
	di = au
	fx = av
	fy = aw
	fz = ax
	fA = ay
	fB = az
	fC = 0
	fD = aA
bP:
	if di == 0 {
		aB = ft
		U = fu
		aC = fv
		aD = fw
		aE = fx
		aF = fy
		aG = fz
		aH = fA
		aI = fB
		aJ = fC
		aK = fD
		goto n
	}
	oA = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = ft
	fE = oA
	dk = fu
	dl = fv
	dm = fw
	fF = di
	dn = fx
	do = fy
	dp = fz
	dq = fA
	dr = fB
	ds = fC
	dt = fD
bQ:
	if 1073741823 < fE {
		aB = dj
		U = dk
		aC = dl
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dq
		aI = dr
		aJ = ds
		aK = dt
		goto n
	}
	le = fE + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = le
	if le != 0 {
		aB = dj
		U = dk
		aC = dl
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dq
		aI = dr
		aJ = ds
		aK = dt
		goto n
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	aB = dj
	U = dk
	aC = dl
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dq
	aI = dr
	aJ = ds
	aK = dt
n:
	if aE == 0 {
		goto G
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lf {
		goto G
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lg
	if lg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if aF == 0 {
		goto H
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lh {
		goto H
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = li
	if li != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lj {
		goto I
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lk
	if lk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ll {
		goto J
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lm
	if lm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aB == 0 {
		goto K
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ln {
		goto K
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lo
	if lo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
K:
	if aC == 0 {
		goto L
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lp {
		goto L
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lq
	if lq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lr {
		goto M
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ls
	if ls != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	if aG == 0 {
		goto N
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lt {
		goto N
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lu
	if lu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	if aK == 0 {
		goto O
	}
	lv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lv {
		goto O
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lw
	if lw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	du = *(*int32)(unsafe.Add(a, uint32(U)+144))
	if du == 0 {
		goto P
	}
	lx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lx {
		goto P
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ly
	if ly != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
P:
	dv = *(*int32)(unsafe.Add(a, uint32(U)+148))
	if dv == 0 {
		goto Q
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lz {
		goto Q
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lA
	if lA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
Q:
	dw = *(*int32)(unsafe.Add(a, uint32(U)+152))
	if dw == 0 {
		cm = U
		cn = aJ
		goto l
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lB {
		cm = U
		cn = aJ
		goto l
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lC
	if lC != 0 {
		cm = U
		cn = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	cm = U
	cn = aJ
	goto l
au:
	fP = 3
	fQ = l2 & fP
	if fQ == fP {
		dK = l2
		goto bR
	}
	dH = b + 144 + l2<<2
	dI = 0
bS:
	lS = *(*int32)(unsafe.Add(a, uint32(dH)))
	if lS == 0 {
		goto bK
	}
	dJ = dI + 1
	if fQ^dJ != 3 {
		dH = dH + 4
		dI = dJ
		goto bS
	}
	dK = l2 + dJ
bR:
	if uint32(l2) < 3 {
		goto m
	}
	bh = b + 144 + dK<<2
	bi = dK
bT:
	lT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if lT == 0 {
		cl = bi
		goto e
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if lU != 0 {
		goto bU
	}
	cl = bi + 1
	goto e
bF:
	lQ = m.G1
	lR = Fn4873(m, l3, fI, b+128, b+144, l2, co, lQ+72000)
	a = m.M
	if lR < 0 {
		goto j
	}
	goto au
aq:
	if l2 != 3 {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	fM = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fM {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = fM + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = fN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < fO {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = fO + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dG
	goto m
ar:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	fL = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fL {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = fL + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dD
	lL = m.G1
	lM = Fn4873(m, l3, fI, b+128, b+144, l2, co, lL+72000)
	a = m.M
	if lM < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto au
as:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fK {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fK + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dC
	goto ar
bG:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fJ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fJ + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dB
	goto as
bU:
	lV = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	if lV == 0 {
		goto bI
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	if lW == 0 {
		goto bJ
	}
	fR = bi + 4
	if fR != 3 {
		bh = bh + 16
		bi = fR
		goto bT
	}
	goto m
bM:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fU {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fU + 1
b1:
	fV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fV {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fV + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	dL = 2
	dM = b + 128
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		aL = bj
		aj = bK
		cq = dM
		cr = dL
		goto z
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		aL = bj
		aj = bK
		cq = dM
		cr = dL
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aL = bj
	aj = bK
	cq = dM
	cr = dL
	goto z
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	f4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = f4 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dN = 0
	c = m.Env.PyObject_VectorcallMethod(m, l6, b+128, int32(-2147483646), dN)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto av
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c == 0 {
		k1 = 1380
		k2 = dN
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
b4:
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		k0 = dN
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	f8 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	A = m.Env.PyObject_VectorcallMethod(m, l8, b+128, int32(-2147483645), int32(0))
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		goto aw
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gb {
		goto ax
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gc
	if gc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ax:
	if A != 0 {
		goto b6
	}
	k0 = 0
b5:
	Y = 0
	aq = Y
	R = Y
	Z = b
	ar = Y
	as = Y
	at = 1381
	S = k0
	T = Y
	au = s
	av = c
	aw = Y
	ax = Y
	ay = Y
	az = Y
	aA = Y
	goto b
b6:
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gd {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gd + 1
b7:
	ge = 0
	bk = m.Env.PyList_New(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	if bk != 0 {
		goto b8
	}
	aa = 0
	C = aa
	D = aa
	E = aa
	F = aa
	G = 1382
	H = ge
	I = aa
	J = c
	K = aa
	L = aa
	N = aa
	O = aa
	P = c
a:
	kX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kX {
		c4 = C
		c5 = D
		c6 = E
		c7 = F
		c8 = G
		c9 = H
		da = I
		db = K
		dc = L
		dd = N
		de = O
		df = P
		goto R
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kY
	if kY != 0 {
		c4 = C
		c5 = D
		c6 = E
		c7 = F
		c8 = G
		c9 = H
		da = I
		db = K
		dc = L
		dd = N
		de = O
		df = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	c4 = C
	c5 = D
	c6 = E
	c7 = F
	c8 = G
	c9 = H
	da = I
	db = K
	dc = L
	dd = N
	de = O
	df = P
R:
	aq = c4
	R = c5
	Z = b
	ar = c6
	as = c7
	at = c8
	S = c9
	T = da
	au = s
	av = df
	aw = A
	ax = dc
	ay = dd
	az = de
	aA = db
	goto b
ay:
	bg = 0
	aq = bg
	R = bg
	Z = b
	ar = bg
	as = bg
	at = 1384
	S = kZ
	T = bg
	au = s
	av = c
	aw = A
	ax = bg
	ay = n
	az = j
	aA = bg
	goto b
az:
	kZ = 0
	goto ay
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	gf = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ma, b+128, int32(-2147483645), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto aA
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gh
	if gh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto aB
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aB:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	if j == 0 {
		ab = 0
		aq = ab
		R = ab
		Z = b
		ar = ab
		as = ab
		at = 1382
		S = dO
		T = ab
		au = s
		av = c
		aw = A
		ax = ab
		ay = ab
		az = ab
		aA = ab
		goto b
	}
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ak = 0
		aq = ak
		R = ak
		Z = b
		ar = ak
		as = ak
		at = 1383
		S = dO
		T = ak
		au = s
		av = c
		aw = A
		ax = ak
		ay = ak
		az = j
		aA = ak
		goto b
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gk
	gl = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[77])))
	dP = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[78])))
	mc = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, mb, dP, mc)
	a = m.M
	if bM == gk {
		goto b9
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gm {
		ac = bM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gm + 1
	ac = bM
aC:
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mh = m.G32
	if mg == mh {
		goto ca
	}
	bN = ac
	gu = b + 132
	gv = 0
	gw = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gv
	gx = 0
	B = Fn4603(m, bN, gu, gw, gx)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ct == gx {
		goto S
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gy {
		goto S
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gz
	if gz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gB {
		goto aD
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gC
	if gC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aD:
	if B == 0 {
		kZ = gA
		goto ay
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mi = m.G22
	if gD == mi {
		goto cc
	}
	mj = m.G16
	if gD != mj {
		goto cd
	}
cc:
	gE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gE + 1
ce:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gF
	t = B
	dR = gF
cf:
	gJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gJ {
		goto aE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gK
	if gK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	dS = b + 132
	cw = 0
	g = cw
	f = cw
	e = cw
	l = cw
f:
	if dR != 0 {
		goto cg
	}
	ml = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mm = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ml != mm {
		goto ch
	}
	if gL <= bl {
		goto o
	}
	mn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(mn+bl<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gM < 1073741824 {
		gO = gM
		dV = dT
		goto aF
	}
	dW = bl
	dX = dT
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW + 1
	p = dX
ci:
	if g == 0 {
		goto T
	}
	iH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iH {
		goto T
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iI
	if iI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	nw = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[79])))
	nx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if iK == 0 {
		goto cj
	}
	ny = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, p, iJ)
	a = m.M
	ae = ny
ck:
	if ae != 0 {
		goto cl
	}
	cL = 0
	kQ = cL
	kR = f
	kS = e
	kT = 1385
	kU = cL
	kV = cL
	kW = cL
cm:
	C = p
	D = kQ
	E = kR
	F = kS
	G = kT
	H = kU
	I = kV
	J = t
	K = kW
	L = l
	N = n
	O = j
	P = c
	goto a
b9:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cn
	}
	md = m.G8
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, gn, me)
	a = m.M
	if mf == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	gp = Fn4614(m, dP)
	a = m.M
	if gp == 0 {
		goto az
	}
	ac = gp
	goto aC
ca:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gq {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gq + 1
co:
	gr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gr {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gr + 1
cp:
	gs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gs {
		goto aH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gt
	if gt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	bN = dQ
	gu = b + 128
	gv = cs
	gw = 2
	goto cb
aI:
	kQ = kK
	kR = q
	kS = kL
	kT = kM
	kU = kN
	kV = kO
	kW = kP
	goto cm
U:
	fs = 0
	kK = fs
	kL = e
	kM = fq
	kN = fr
	kO = fs
	kP = fs
	goto aI
aJ:
	fq = 1388
	fr = 0
	goto U
g:
	if bG == 0 {
		c4 = bz
		c5 = bA
		c6 = bB
		c7 = bC
		c8 = bD
		c9 = bE
		da = bF
		db = bH
		dc = bI
		dd = n
		de = j
		df = bJ
		goto R
	}
	C = bz
	D = bA
	E = bB
	F = bC
	G = bD
	H = bE
	I = bF
	J = bG
	K = bH
	L = bI
	N = n
	O = j
	P = bJ
	goto a
V:
	kI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kI {
		bz = b9
		bA = cb
		bB = cc
		bC = cd
		bD = ce
		bE = cf
		bF = cg
		bG = ch
		bH = ci
		bI = cj
		bJ = ck
		goto g
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kJ
	if kJ != 0 {
		bz = b9
		bA = cb
		bB = cc
		bC = cd
		bD = ce
		bE = cf
		bF = cg
		bG = ch
		bH = ci
		bI = cj
		bJ = ck
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bz = b9
	bA = cb
	bB = cc
	bC = cd
	bD = ce
	bE = cf
	bF = cg
	bG = ch
	bH = ci
	bI = cj
	bJ = ck
	goto g
W:
	kH = 0
	b9 = fg
	ca = fh
	cb = fi
	cc = fj
	cd = fk
	ce = fl
	cf = kH
	cg = kH
	ch = fm
	ci = fn
	cj = fo
	ck = fp
	goto V
c:
	fg = a7
	fh = a8
	fi = 0
	fj = a9
	fk = ba
	fl = bb
	fm = bc
	fn = bd
	fo = be
	fp = bf
	goto W
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	gG = 1384
	gH = 0
	cu = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if cu == 0 {
		bO = 0
		a7 = gH
		a8 = B
		a9 = bO
		ba = bO
		bb = gG
		bc = bO
		bd = bO
		be = bO
		bf = c
		goto c
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(mk)+112))
	if gI != 0 {
		t = cu
		dR = gI
		goto cf
	}
	cv = 0
	a7 = gH
	a8 = B
	a9 = cv
	ba = cv
	bb = gG
	bc = cu
	bd = cv
	be = cv
	bf = c
	goto c
aK:
	a7 = p
	a8 = kE
	a9 = q
	ba = e
	bb = kF
	bc = t
	bd = kG
	be = l
	bf = c
	goto c
X:
	fq = 1389
	fr = 0
	goto U
h:
	ff = 0
	kK = ff
	kL = o
	kM = 1391
	kN = b8
	kO = ff
	kP = ff
	goto aI
p:
	kB = 0
	if a6 == kB {
		goto Y
	}
	kC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kC {
		goto Y
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kD
	if kD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
Y:
	b9 = p
	ca = W
	cb = c1
	cc = q
	cd = o
	ce = 1391
	cf = c2
	cg = c3
	ch = t
	ci = kB
	cj = l
	ck = c
	goto V
aL:
	kz = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kz {
		c1 = cW
		a6 = cY
		c2 = cZ
		c3 = c0
		goto p
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kA
	if kA != 0 {
		c1 = cW
		a6 = cY
		c2 = cZ
		c3 = c0
		goto p
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	c1 = cW
	a6 = cY
	c2 = cZ
	c3 = c0
	goto p
Z:
	if x == 0 {
		c1 = cT
		a6 = y
		c2 = cU
		c3 = cV
		goto p
	}
	cW = cT
	cX = x
	cY = y
	cZ = cU
	c0 = cV
	goto aL
q:
	ky = 0
	cT = ky
	cU = cS
	cV = ky
	goto Z
aM:
	cS = 0
	goto q
aN:
	fe = 0
	cW = fe
	cX = by
	cY = X
	cZ = fe
	c0 = fe
	goto aL
o:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aO
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	ms = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ms != 0 {
		goto cq
	}
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if gT <= 1073741823 {
		goto cr
	}
	aB = g
	U = b
	aC = f
	aD = e
	aE = c
	aF = A
	aG = l
	aH = n
	aI = j
	aJ = s
	aK = 0
	goto n
cg:
	gP = m.T0[dR].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if gP != 0 {
		p = gP
		goto ci
	}
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto o
	}
	mp = m.G37
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn4642(m, gQ, mq)
	a = m.M
	if mr != 0 {
		goto cs
	}
	cx = 0
	C = g
	D = cx
	E = f
	F = e
	G = 1384
	H = cx
	I = cx
	J = t
	K = cx
	L = l
	N = n
	O = j
	P = c
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(dV))) = gO + 1
	mo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dW = mo
	dX = dV
	goto aG
ch:
	if gL <= bl {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t+16+bl<<2)))
	gN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gN {
		dW = bl
		dX = dU
		goto aG
	}
	gO = gN
	dV = dU
	goto aF
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cq:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dY
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[80])))
	al = Fn4602(m, mu)
	a = m.M
	if al == dY {
		iG = dY
		goto ct
	}
	mv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	mw = m.G32
	if mv == mw {
		goto cu
	}
	aM = al
	bR = 0
	cy = -2147483647
	cz = dS
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	gZ = 0
	d = Fn4603(m, aM, cz, cy, gZ)
	a = m.M
	Fn4564(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g0 {
		goto aP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g1
	if g1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aP:
	if d != 0 {
		goto cv
	}
	iG = 0
ct:
	eK = 0
	aq = g
	R = eK
	Z = b
	ar = f
	as = e
	at = 1403
	S = iG
	T = eK
	au = s
	av = c
	aw = A
	ax = l
	ay = n
	az = j
	aA = eK
	goto b
cr:
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	dj = g
	fE = gU
	dk = b
	dl = f
	dm = e
	fF = s
	dn = c
	do = A
	dp = l
	dq = n
	dr = j
	ds = s
	dt = 0
	goto bQ
cu:
	bP = *(*int32)(unsafe.Add(a, uint32(al)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gV + 1
cw:
	gW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gW + 1
cx:
	dZ = 2
	d0 = b + 128
	gX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gX {
		aM = bP
		bR = bQ
		cy = dZ
		cz = d0
		goto aa
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gY
	if gY != 0 {
		aM = bP
		bR = bQ
		cy = dZ
		cz = d0
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aM = bP
	bR = bQ
	cy = dZ
	cz = d0
	goto aa
cv:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto aQ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g3
	if g3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am != 0 {
		goto cy
	}
	ev = 0
	ew = 1404
aR:
	iD = ev
	iE = ew
	iF = 0
cz:
	ex = iD
	ey = 0
	ez = iE
	eA = iF
aS:
	Fn4564(m, ey)
	a = m.M
	eB = 0
	aU = ex
	aV = eB
	aW = ez
	aX = 0
	aY = eB
	aZ = am
	a0 = eB
	a1 = l
	a2 = eA
d:
	Fn4564(m, a2)
	a = m.M
	eC = aU
	eD = aV
	eE = aW
	eF = aX
	eG = aY
	eH = aZ
	eI = a0
	eJ = a1
cA:
	if eC == 0 {
		bz = g
		bA = eD
		bB = f
		bC = e
		bD = eE
		bE = eF
		bF = eG
		bG = eH
		bH = eI
		bI = eJ
		bJ = d
		goto g
	}
	b9 = g
	ca = eC
	cb = eD
	cc = f
	cd = e
	ce = eE
	cf = eF
	cg = eG
	ch = eH
	ci = eI
	cj = eJ
	ck = d
	goto V
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mx = m.G23
	my = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[74])))
	if g4 == mx {
		goto cB
	}
	mz = m.G18
	if g4 != mz {
		goto cC
	}
cB:
	mA = Fn4940(m, d, g5)
	a = m.M
	an = mA
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	d1 = 0
	cA = 1406
	if an == d1 {
		ev = d1
		ew = cA
		goto aR
	}
	mC = m.G5
	if an != mC {
		goto cE
	}
	g6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6 + 19215
	mD = m.G4
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, g6+98657, b+48)
	a = m.M
	ev = d1
	ew = cA
	goto aR
cC:
	mB = m.Env.PyObject_GetItem(m, d, g5)
	a = m.M
	an = mB
	goto cD
cE:
	g7 = 0
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[81])))
	ao = Fn4906(m, an, g7, mH, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ao
	if ao == 0 {
		iD = 0
		iE = cA
		iF = g7
		goto cz
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g8 {
		goto aT
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g9
	if g9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aT:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	mI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aN = cB
	aO = cB
cF:
	mK = Fn4904(m, ao, mJ, b+168, b+164, b+172, mI)
	a = m.M
	switch mK + 1 {
	case 0:
		ex = ao
		ey = aN
		ez = cA
		eA = aO
		goto aS
	case 1:
		goto cG
	default:
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aN == 0 {
		goto ab
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ha {
		goto ab
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hb
	if hb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ab:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hc
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aO == hc {
		goto ac
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hd {
		goto ac
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = he
	if he != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ac:
	aP = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP == 0 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hf {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hf + 1
cH:
	mL = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(mL))) = bm
	hg = m.Env.PyDict_GetItemWithError(m, n, bm)
	a = m.M
	if hg != 0 {
		ap = hg
		goto cI
	}
	mM = m.Env.PyErr_Occurred(m)
	a = m.M
	if mM != 0 {
		goto cJ
	}
	ap = aP
cI:
	hh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hh {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hh + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	hi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	d3 = 0
	bn = Fn4912(m, ap, d3, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	if bn == d3 {
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto aV
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mN = m.Env.PyDict_SetItem(m, am, bn, d2)
	a = m.M
	if mN != 0 {
		goto r
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hm {
		goto aW
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hn
	if hn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aN = bm
	aO = d2
	goto cF
r:
	ex = ao
	ey = bm
	ez = 1405
	eA = d2
	goto aS
ad:
	eu = 0
	C = g
	D = eu
	E = f
	F = e
	G = er
	H = es
	I = eu
	J = et
	K = eu
	L = l
	N = n
	O = j
	P = d
	goto a
aX:
	eq = 0
	aq = g
	R = eq
	Z = b
	ar = f
	as = e
	at = iB
	S = iC
	T = eq
	au = s
	av = d
	aw = A
	ax = l
	ay = n
	az = j
	aA = eq
	goto b
aY:
	d5 = l
	d6 = 0
aZ:
	aQ = d5
	bS = d6
a0:
	if d4 != 0 {
		goto cL
	}
	mX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mY = m.G22
	hB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if mX != mY {
		goto cM
	}
	if hB <= bT {
		goto s
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(mZ+bT<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(d7)))
	if hC < 1073741824 {
		hE = hC
		d9 = d7
		goto a1
	}
	ea = d7
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT + 1
	k = ea
cN:
	Fn4564(m, bS)
	a = m.M
	aR = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aR != 0 {
		goto cO
	}
	ec = 0
	C = g
	D = ec
	E = f
	F = e
	G = 1410
	H = ec
	I = ec
	J = i
	K = k
	L = aQ
	N = n
	O = j
	P = d
	goto a
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	goto r
cG:
	ho = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ho {
		goto a3
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hp
	if hp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a3:
	Fn4564(m, aN)
	a = m.M
	Fn4564(m, aO)
	a = m.M
	hq = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[74])))
	mQ = m.Env.PyObject_SetItem(m, d, mP, am)
	a = m.M
	if !(hq <= mQ) {
		er = 1404
		es = hq
		et = am
		goto ad
	}
	hr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hr {
		goto a4
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hs
	if hs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a4:
	ht = 0
	bo = m.Env.PyList_New(m, ht)
	a = m.M
	if bo == 0 {
		iB = 1408
		iC = ht
		goto aX
	}
	hu = 0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[76])))
	mT = m.Env.PyObject_SetItem(m, d, mS, bo)
	a = m.M
	if !(hu <= mT) {
		er = 1408
		es = hu
		et = bo
		goto ad
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hv {
		goto a5
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hw
	if hw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mU = m.G22
	if hx == mU {
		goto cP
	}
	mV = m.G16
	if hx != mV {
		goto cQ
	}
cP:
	hy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hy {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hy + 1
cR:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hz
	i = j
	d4 = hz
	goto aY
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	cC = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if cC == 0 {
		iB = 1409
		iC = 0
		goto aX
	}
	mW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mW)+112))
	if hA != 0 {
		i = cC
		d4 = hA
		goto aY
	}
	er = 1409
	es = 0
	et = cC
	goto ad
t:
	iA = 0
	C = g
	D = iA
	E = f
	F = e
	G = cJ
	H = cK
	I = iA
	J = i
	K = k
	L = h
	N = n
	O = j
	P = d
	goto a
a6:
	ep = 0
	aU = v
	aV = ep
	aW = br
	aX = ep
	aY = ep
	aZ = i
	a0 = k
	a1 = h
	a2 = cF
	goto d
a7:
	iz = 0
	aU = v
	aV = iz
	aW = br
	aX = iz
	aY = ix
	aZ = i
	a0 = k
	a1 = h
	a2 = iy
	goto d
cS:
	aU = v
	aV = V
	aW = br
	aX = em
	aY = w
	aZ = i
	a0 = k
	a1 = h
	a2 = ad
	goto d
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hV {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hV + 1
cU:
	ee = 0
	bq = m.Env.PyList_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	hW = 1414
	if bq == ee {
		cJ = hW
		cK = ee
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	hX = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	v = m.Env.PyObject_VectorcallMethod(m, nb, b+128, int32(-2147483645), int32(0))
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hY {
		goto a8
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hZ
	if hZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h0 {
		goto a9
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h1
	if h1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a9:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ef
	if v == ef {
		cJ = hW
		cK = ef
		goto t
	}
	h2 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	if h2 != 0 {
		goto cV
	}
	a7 = g
	a8 = v
	a9 = f
	ba = e
	bb = 1415
	bc = i
	bd = k
	be = h
	bf = d
	goto c
cW:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	d5 = h
	d6 = k
	goto aZ
s:
	hH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hH {
		goto ba
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hI
	if hI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ba:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hJ + 1
cX:
	ft = g
	fu = b
	fv = f
	fw = e
	di = s
	fx = d
	fy = A
	fz = aQ
	fA = n
	fB = j
	fC = d
	fD = bS
	goto bP
cL:
	hF = m.T0[d4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if hF != 0 {
		k = hF
		goto cN
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto s
	}
	m0 = m.G37
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = Fn4642(m, hG, m1)
	a = m.M
	if m2 != 0 {
		goto cY
	}
	eb = 0
	C = g
	D = eb
	E = f
	F = e
	G = 1409
	H = eb
	I = eb
	J = i
	K = bS
	L = aQ
	N = n
	O = j
	P = d
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(d9))) = hE + 1
	ea = d9
	goto a2
cM:
	if hB <= bT {
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i+16+bT<<2)))
	hD = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hD {
		ea = d8
		goto a2
	}
	hE = hD
	d9 = d8
	goto a1
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
cO:
	hK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hK {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hK + 1
cZ:
	m3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(m3))) = k
	h = Fn4988(m, n, k, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if h == 0 {
		fg = g
		fh = aR
		fi = 0
		fj = f
		fk = e
		fl = 1410
		fm = i
		fn = k
		fo = aQ
		fp = d
		goto W
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hL {
		goto bb
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hM
	if hM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	Fn4564(m, aQ)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	hN = m.Env.PyObject_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	switch hN + 1 {
	case 0:
		C = g
		D = bU
		E = f
		F = e
		G = 1411
		H = bU
		I = bU
		J = i
		K = k
		L = h
		N = n
		O = j
		P = d
		goto a
	default:
		goto cT
	case 2:
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m4 = m.G23
	m5 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[76])))
	if hO == m4 {
		goto c0
	}
	m6 = m.G18
	if hO != m6 {
		goto c1
	}
c0:
	m7 = Fn4940(m, d, hP)
	a = m.M
	ed = m7
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	hQ = 1412
	if ed == 0 {
		cJ = hQ
		cK = bU
		goto t
	}
	cD = 0
	bp = Fn4912(m, h, cD, cD)
	a = m.M
	if bp == cD {
		cJ = hQ
		cK = cD
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	m9 = Fn4930(m, cE, bp)
	a = m.M
	if m9 != -1 {
		goto c3
	}
	a7 = g
	a8 = bp
	a9 = f
	ba = e
	bb = 1412
	bc = i
	bd = k
	be = h
	bf = d
	goto c
c1:
	m8 = m.Env.PyObject_GetItem(m, d, hP)
	a = m.M
	ed = m8
	goto c2
c3:
	hR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hR {
		goto bc
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hS
	if hS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hT {
		aQ = h
		bS = k
		goto a0
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hU
	if hU != 0 {
		aQ = h
		bS = k
		goto a0
	}
	goto cW
cV:
	cF = 0
	h3 = m.Env.PyList_New(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h3
	br = 1415
	if h3 == cF {
		goto a6
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nc = m.G22
	if h4 == nc {
		goto c4
	}
	nd = m.G16
	if h4 != nd {
		goto c5
	}
c4:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h5 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h5 + 1
c6:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h6
	w = h
	eg = h6
c7:
	aS = 0
c8:
	if eg != 0 {
		goto c9
	}
	nf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ng = m.G22
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if nf != ng {
		goto da
	}
	if h8 <= bs {
		goto u
	}
	nh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(nh+bs<<2)))
	h9 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if h9 < 1073741824 {
		ib = h9
		ej = eh
		goto bd
	}
	ek = bs
	el = eh
be:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ek + 1
	ad = el
db:
	if aS == 0 {
		goto ae
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iq {
		goto ae
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ir
	if ir != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	em = 0
	V = m.Env.PyDict_New(m)
	a = m.M
	if V != 0 {
		goto dc
	}
	aU = v
	aV = 0
	aW = br
	aX = em
	aY = w
	aZ = i
	a0 = k
	a1 = h
	a2 = ad
	goto d
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	cG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if cG == 0 {
		goto a6
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(ne)+112))
	if h7 == 0 {
		ix = cG
		iy = cF
		goto a7
	}
	w = cG
	eg = h7
	goto c7
u:
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bf:
	Fn4564(m, aS)
	a = m.M
	nm = m.G1
	ih = 0
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[84])))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	no = m.Env.PyDict_SetItem(m, bV, nn, cH)
	a = m.M
	if ih <= no {
		goto dd
	}
	ii = 0
	eC = v
	eD = ii
	eE = 1415
	eF = ih
	eG = ii
	eH = i
	eI = k
	eJ = h
	goto cA
c9:
	ic = m.T0[eg].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ic != 0 {
		ad = ic
		goto db
	}
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto u
	}
	nj = m.G37
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = Fn4642(m, id, nk)
	a = m.M
	if nl == 0 {
		ix = w
		iy = aS
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
bd:
	*(*int32)(unsafe.Add(a, uint32(ej))) = ib + 1
	ni = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ek = ni
	el = ej
	goto be
da:
	if h8 <= bs {
		goto u
	}
	ei = *(*int32)(unsafe.Add(a, uint32(w+16+bs<<2)))
	ia = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ia {
		ek = bs
		el = ei
		goto be
	}
	ib = ia
	ej = ei
	goto bd
dd:
	ij = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ij {
		goto bg
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ik
	if ik != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bg:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = il
	np = Fn4930(m, v, bV)
	a = m.M
	if np == -1 {
		fg = g
		fh = v
		fi = il
		fj = f
		fk = e
		fl = 1414
		fm = i
		fn = k
		fo = h
		fp = d
		goto W
	}
	im = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < im {
		goto bh
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = in
	if in != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bh:
	io = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < io {
		goto bi
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ip
	if ip != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d5 = h
	d6 = k
	goto aZ
dc:
	aT = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aT == 0 {
		aU = v
		aV = V
		aW = br
		aX = em
		aY = w
		aZ = i
		a0 = k
		a1 = h
		a2 = ad
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < is {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = is + 1
de:
	nq = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ad
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[76])))
	nt = m.Env.PyDict_SetItem(m, V, ns, aT)
	a = m.M
	if !(0 <= nt) {
		aU = v
		aV = V
		aW = br
		aX = aT
		aY = w
		aZ = i
		a0 = k
		a1 = h
		a2 = ad
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bj:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nu = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if nu <= en {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = en + 1
	nv = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(nv+en<<2))) = V
	cI = 0
af:
	if cI == 0 {
		aS = ad
		goto c8
	}
	goto cS
df:
	eo = m.Env.PyList_Append(m, bW, V)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iv {
		cI = eo
		goto af
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iw
	if iw != 0 {
		cI = eo
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cI = eo
	goto af
cj:
	nz = m.Env.PyObject_GetAttr(m, p, iJ)
	a = m.M
	ae = nz
	goto ck
cl:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[85])))
	nB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if iM == 0 {
		goto dg
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, ae, iL)
	a = m.M
	q = nC
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	iN = 0
	if q != 0 {
		goto di
	}
	a7 = p
	a8 = ae
	a9 = f
	ba = e
	bb = 1385
	bc = t
	bd = iN
	be = l
	bf = c
	goto c
dg:
	nD = m.Env.PyObject_GetAttr(m, ae, iL)
	a = m.M
	q = nD
	goto dh
di:
	iO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iO {
		goto bk
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iP
	if iP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	if f == 0 {
		goto ag
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iQ {
		goto ag
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iR
	if iR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iS
	iT = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[77])))
	eL = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[86])))
	nF = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, nE, eL, nF)
	a = m.M
	if bX == iS {
		goto dj
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iU {
		a3 = bX
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = iU + 1
	a3 = bX
bl:
	iX = m.Env.PyObject_IsInstance(m, q, a3)
	a = m.M
	if iX != -1 {
		goto dk
	}
	kE = a3
	kF = 1388
	kG = iN
	goto aK
dj:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto dl
	}
	nG = m.G8
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, iV, nH)
	a = m.M
	if nI == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	iW = Fn4614(m, eL)
	a = m.M
	if iW == 0 {
		goto aJ
	}
	a3 = iW
	goto bl
dk:
	iY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iY {
		goto bm
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iZ
	if iZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bm:
	if iX == 0 {
		goto dm
	}
	nJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[87])))
	nK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if i1 == 0 {
		goto dn
	}
	nL = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, q, i0)
	a = m.M
	a4 = nL
do:
	if a4 != 0 {
		goto dp
	}
	fq = 1387
	fr = 0
	goto U
v:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	if e == jk {
		goto ah
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jl {
		goto ah
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jm
	if jm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	b1 = 0
	jn = m.Env.PyList_New(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jn
	if jn == b1 {
		b8 = b1
		goto h
	}
	jo = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[77])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[88])))
	nW = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, nV, eQ, nW)
	a = m.M
	if b2 == 0 {
		goto dq
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jp {
		ag = b2
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = jp + 1
	ag = b2
bn:
	n0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	n1 = m.G32
	if n0 == n1 {
		goto dr
	}
	b3 = ag
	jw = -2147483647
	bu = 0
	jx = dS
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	jy = 0
	n2 = Fn4603(m, b3, jx, jw, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n2
	if bu == jy {
		goto ai
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jz {
		goto ai
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jA
	if jA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ai:
	jB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bo:
	eT = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ah == eT {
		b8 = eT
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	n3 = m.G22
	if jD == n3 {
		goto dt
	}
	n4 = m.G16
	if jD != n4 {
		goto du
	}
dt:
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eU {
		jF = eU
		goto dv
	}
	jE = eU + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jE
	jF = jE
dv:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jG
	W = ah
	eV = jF
	eW = jG
dw:
	if 1073741823 < eV {
		goto bp
	}
	jI = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jI
	if jI != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	x = eX
	y = eX
bq:
	if eW != 0 {
		goto dx
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	n8 = m.G22
	jJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if n7 != n8 {
		goto dy
	}
	if jJ <= b4 {
		goto w
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(n9+b4<<2)))
	jK = *(*int32)(unsafe.Add(a, uint32(eY)))
	if jK < 1073741824 {
		e0 = eY
		jM = jK
		goto br
	}
	cN = eY
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4 + 1
	u = cN
dz:
	j5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	og = m.G16
	if j5 == og {
		goto dA
	}
	oh = m.G22
	if j5 != oh {
		goto dB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if j6 != 2 {
		b5 = j6
		goto bt
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j8 {
		j9 = j7
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j8 + 1
	oi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j9 = oi
dC:
	e5 = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(e5)))
	if ka <= 1073741823 {
		kg = cQ
		e8 = e5
		kh = ka
		goto bu
	}
	e9 = cQ
	fa = e5
bv:
	ki = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ki {
		goto bw
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kj
	if kj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	X = e9
	by = fa
aj:
	if y == 0 {
		goto ak
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kt {
		goto ak
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ku
	if ku != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	if x == 0 {
		goto al
	}
	kv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kv {
		goto al
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kw
	if kw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ox = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if ox <= fd {
		goto dD
	}
	kx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kx {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = kx + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = fd + 1
	oy = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, uint32(oy+fd<<2))) = X
	x = by
	y = X
	goto bq
dm:
	i4 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[77])))
	eN = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[89])))
	nO = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, nN, eN, nO)
	a = m.M
	if bZ == 0 {
		goto dF
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < i5 {
		af = bZ
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = i5 + 1
	af = bZ
bx:
	nS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nT = m.G32
	if nS == nT {
		goto dG
	}
	b0 = af
	jc = -2147483647
	bt = 0
	jd = dS
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	je = 0
	nU = Fn4603(m, b0, jd, jc, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nU
	if bt == je {
		goto am
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jf {
		goto am
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jg
	if jg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
am:
	jh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jh {
		goto by
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ji
	if ji != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
by:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if jj == 0 {
		goto X
	}
	o = jj
	goto v
dn:
	nM = m.Env.PyObject_GetAttr(m, q, i0)
	a = m.M
	a4 = nM
	goto do
dp:
	eM = 0
	bY = Fn4912(m, a4, eM, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bY
	if bY == 0 {
		kE = a4
		kF = 1387
		kG = eM
		goto aK
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i2 {
		o = bY
		goto v
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i3
	if i3 != 0 {
		o = bY
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	o = bY
	goto v
dF:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto dI
	}
	nP = m.G8
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_GivenExceptionMatches(m, i6, nQ)
	a = m.M
	if nR == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	i7 = Fn4614(m, eN)
	a = m.M
	if i7 == 0 {
		goto X
	}
	af = i7
	goto bx
dG:
	eO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i8 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i8 + 1
dJ:
	i9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < i9 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i9 + 1
dK:
	ja = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ja {
		goto bz
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jb
	if jb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bz:
	b0 = eO
	jc = 2
	bt = eP
	jd = b + 128
	goto dH
dq:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto dL
	}
	nX = m.G8
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, jq, nY)
	a = m.M
	if nZ == 0 {
		b8 = b1
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	jr = Fn4614(m, eQ)
	a = m.M
	if jr == 0 {
		b8 = b1
		goto h
	}
	ag = jr
	goto bn
dr:
	eR = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	js = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < js {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = js + 1
dM:
	jt = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jt {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jt + 1
dN:
	ju = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ju {
		goto bA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jv
	if jv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bA:
	b3 = eR
	jw = 2
	bu = eS
	jx = b + 128
	goto ds
du:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	cM = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	if cM == 0 {
		b8 = eT
		goto h
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(n5)+112))
	if jH == 0 {
		a7 = p
		a8 = cM
		a9 = q
		ba = o
		bb = 1391
		bc = t
		bd = 0
		be = l
		bf = c
		goto c
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	W = cM
	eV = n6
	eW = jH
	goto dw
w:
	jO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jO {
		goto bB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jP
	if jP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bB:
	if x == 0 {
		goto an
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jQ {
		goto an
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jR
	if jR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	if y == 0 {
		goto ao
	}
	jS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jS {
		goto ao
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jT
	if jT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if l == 0 {
		goto ap
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jU {
		goto ap
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jV
	if jV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	od = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(od)+87)))
	if oe&16 == jW {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	jX = 0
	jY = m.Env.PySequence_Contains(m, A, o)
	a = m.M
	if jX <= jY {
		goto dO
	}
	bw = 1394
	bx = jX
i:
	e4 = 0
	bz = p
	bA = e4
	bB = q
	bC = o
	bD = bw
	bE = e4
	bF = e4
	bG = t
	bH = bx
	bI = ai
	bJ = c
	goto g
dx:
	e1 = m.T0[eW].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e1
	if e1 != 0 {
		u = e1
		goto dz
	}
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto w
	}
	oa = m.G37
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = Fn4642(m, jN, ob)
	a = m.M
	if oc == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
br:
	*(*int32)(unsafe.Add(a, uint32(e0))) = jM + 1
	cN = e0
	goto bs
dy:
	if jJ <= b4 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(W+16+b4<<2)))
	jL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jL {
		cN = eZ
		goto bs
	}
	e0 = eZ
	jM = jL
	goto br
dO:
	if jY != 1 {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	cO = 0
	bv = Fn4912(m, ai, cO, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	cP = 1396
	if bv == cO {
		bw = cP
		bx = cO
		goto i
	}
	e2 = 0
	jZ = Fn4960(m, bv, o)
	a = m.M
	if jZ < e2 {
		bw = cP
		bx = e2
		goto i
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < j0 {
		goto bC
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = j1
	if j1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if jZ != 0 {
		goto dP
	}
	e3 = m.Env.PyObject_Size(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e3
	if e3 == -1 {
		bw = cP
		bx = e2
		goto i
	}
	if e3 < 2 {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	j2 = 0
	j3 = m.Env.PySequence_Contains(m, j, o)
	a = m.M
	if j3 < j2 {
		bw = cP
		bx = j2
		goto i
	}
	if j3 != 1 {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
dP:
	j4 = 0
	of = m.Env.PyDict_SetItem(m, n, o, ai)
	a = m.M
	if j4 <= of {
		g = p
		f = q
		e = o
		l = ai
		goto f
	}
	bw = 1399
	bx = j4
	goto i
dB:
	z = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if z == 0 {
		goto aM
	}
	kk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kk {
		goto bD
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kl
	if kl != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bD:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	oq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(oq)+112))
	a5 = m.T0[fc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a5 == fb {
		km = fb
		goto dQ
	}
	b6 = m.T0[fc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b6 != 0 {
		goto dR
	}
	km = 1
dQ:
	kn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kn {
		goto bE
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ko
	if ko != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	or = Fn4878(m)
	a = m.M
	if or != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = km
	kp = m.G1
	if a5 != 0 {
		goto dT
	}
	kq = 26280
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kp + kq
	os = m.G39
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, kp+49410, b+32)
	a = m.M
dS:
	cT = a5
	cU = 0
	cV = 0
	goto Z
bu:
	*(*int32)(unsafe.Add(a, uint32(e8))) = kh + 1
	e9 = kg
	fa = e8
	goto bv
dV:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ke {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ke + 1
dW:
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	kf = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741824 <= kf {
		e9 = cR
		fa = e7
		goto bv
	}
	kg = cR
	e8 = e7
	kh = kf
	goto bu
bt:
	if b5 < 3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oj = m.G1
	ok = m.G39
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, oj+98481, b)
	a = m.M
	cS = 0
	goto q
dA:
	kb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if kb == 2 {
		goto dV
	}
	b5 = kb
	goto bt
dX:
	e6 = 0
	if b5 < e6 {
		cS = e6
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	kc = m.G1
	if b5 == 1 {
		goto dY
	}
	kd = 26280
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kc + kd
	on = m.G39
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, kc+49410, b+16)
	a = m.M
	cS = e6
	goto q
dY:
	kd = 99017
	goto dZ
dR:
	ov = m.T0[fc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ow = Fn4881(m, ov, 2)
	a = m.M
	if 0 <= ow {
		goto d0
	}
	cT = a5
	cU = z
	cV = b6
	goto Z
dT:
	kq = 99017
	goto dU
d0:
	kr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kr {
		X = a5
		by = b6
		goto aj
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ks
	if ks != 0 {
		X = a5
		by = b6
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	X = a5
	by = b6
	goto aj
dD:
	oz = m.Env.PyList_Append(m, b7, X)
	a = m.M
	if oz == 0 {
		x = by
		y = X
		goto bq
	}
	goto aN
	goto aN
}
func Fn6110(m *base.Module, l0 int32) int32 {
	a := m.M
	var jc, b, jd, dd, je, jf, jg, de, df, b4, cs, dg, dh, di, dj, dk int32
	var dl, ct, jh, ji, jj, jk, cu, dm, cv, dn, jl, do, cw, jm, dp, jn int32
	var dq, dr, ds, dt, du, dv, dw, cx, ah, bj, dx, dy, cy, jo, jp, aZ int32
	var b5, aP, jq, jr, dz, dA, js, dB, dC, cz, bk, jt, ju, cA, b6, cB int32
	var cC, b7, b8, cD, b9, cE, cF, jv, jw, dD, dE, ca, jx, cb, dF, dG int32
	var jy, dH, dI, jz, a0, dJ, jA, dK, jB, dL, jC, dM, jD, dN, jE, dO int32
	var dP, dQ, cG, jF, jG, jH, dR, jI, dS, bl, dT, dU, dV, dW, jJ, jK int32
	var dX, jL, jM, cH, jN, dY, dZ, d0, d1, d2, jO, jP, jQ, cI, jR, jS int32
	var jT, jU, cJ, jV, jW, d3, jX, jY, jZ, j0, j1, j2, j3, j4, j5, d4 int32
	var j6, d5, j7, aQ, d6, j8, d7, a1, d8, j9, ka, kb, d9, ea, eb, ec int32
	var ed, kc, cK, kd, aR, ee, ke, ef, a2, eg, kf, kg, kh, eh, ei, ej int32
	var ek, cL, ki, kj, kk, av, el, em, cc, en, a3, eo, kl, km, kn, ep int32
	var eq, a4, er, ko, kp, kq, es, et, eu, ev, ew, kr, ex, ks, aS, ey int32
	var kt, ez, a5, eA, ku, kv, kw, eB, eC, eD, eE, eF, kx, eG, ky, aT int32
	var eH, kz, eI, a6, eJ, kA, kB, kC, eK, eL, eM, eN, eO, kD, eP, kE int32
	var aU, eQ, kF, eR, a7, eS, kG, kH, kI, eT, eU, eV, eW, eX, kJ, cM int32
	var kK, aV, eY, kL, eZ, a8, e0, kM, kN, kO, e1, e2, e3, e4, kP, kQ int32
	var a9, cN, e5, S, e6, e7, e8, A, cd, e9, fa, W, ce, fb, ba, fc int32
	var fd, kR, k, cO, fe, kS, kT, ff, fg, aw, fh, fi, kU, kV, kW, kX int32
	var kY, kZ, fj, k0, k1, fk, fl, fm, fn, an, fo, fp, k2, k3, k4, fq int32
	var fr, k5, k6, k7, fs, ft, k8, k9, la, fu, fv, lb, lc, ld, fw, fx int32
	var le, lf, lg, cP, bm, lh, li, lj, lk, ax, ll, bn, lm, ln, lo, fy int32
	var lp, lq, fz, fA, fB, fC, aF, fD, fE, lr, ls, lt, cQ, bo, lu, lv int32
	var lw, lx, ay, ly, bp, lz, lA, lB, fF, lC, lD, fG, fH, fI, fJ, az int32
	var fK, fL, lE, lF, lG, fM, fN, lH, lI, lJ, cR, bq, lK, lL, lM, lN int32
	var aA, lO, br, lP, lQ, lR, fO, lS, lT, fP, fQ, fR, fS, lU, lV, aW int32
	var lW, fT, fU, lX, lY, lZ, fV, fW, fX, fY, fZ, f0, f1, f2, l1, l2 int32
	var bb, T, cf, f3, f4, f5, cg, j, ch, f6, f7, f8, o, cS, cT, f9 int32
	var l3, l4, g, ga, l5, l6, gb, gc, gd, y, ao, B, ge, l7, l8, l9 int32
	var ma, gf, mb, mc, md, me, cU, mf, mg, mh, mi, X, gg, gh, mj, mk int32
	var ml, gi, gj, mm, mn, mo, gk, gl, mp, mq, mr, gm, gn, ms, mt, mu int32
	var cV, bs, mv, mw, mx, my, ap, mz, mA, gp, gq, gr, gs, gt, gu, mB int32
	var mC, mD, gv, mE, mF, gw, gx, gy, gz, bt, aq, gA, gB, mG, mH, mI int32
	var cW, gC, mJ, mK, mL, bu, mM, mN, mO, mP, aB, mQ, bv, mR, mS, mT int32
	var gD, mU, mV, gE, gF, gG, gH, mW, mX, aG, gI, mY, gJ, gK, gL, gM int32
	var mZ, m0, m1, gN, gO, gP, gQ, gR, gS, gT, gU, m2, m3, bc, U, cX int32
	var gV, gW, gX, ci, h, cY, gY, gZ, l, cZ, c0, g0, m4, m5, c, g1 int32
	var m6, m7, g2, g3, g4, w, C, g5, aC, m8, m9, na, nb, g6, nc, nd int32
	var ne, nf, c1, ng, nh, ni, nj, Y, g7, g8, nk, nl, nm, g9, ha, nn int32
	var no, np, hb, hc, nq, nr, ns, hd, he, nt, nu, nv, bw, nw, nx, ny int32
	var nz, ar, nA, nB, hf, hg, hh, hi, hj, hk, nC, nD, nE, hl, nF, nG int32
	var hm, hn, ho, hp, as, hq, c2, hr, nH, nI, nJ, hs, nK, nL, nM, bx int32
	var nN, nO, nP, nQ, aD, nR, by, nS, nT, nU, ht, nV, nW, hu, hv, hw int32
	var nX, nY, aH, nZ, hx, hy, hz, n0, n1, n2, hA, hB, hC, hD, hE, hF int32
	var hG, hH, n3, n4, bd, V, hI, hJ, hK, hL, cj, i, hM, hN, hO, n int32
	var hP, c3, hQ, n5, n6, d, n7, n8, hR, hS, x, D, ck, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, Z, bz, hT, ol, om, on, hU int32
	var oo, op, oq, hV, or, os, ot, hW, ou, ov, ow, bA, hX, ox, oy, oz int32
	var oA, at, oB, oC, hY, hZ, h0, h1, h2, h3, oD, oE, oF, h4, oG, oH int32
	var h5, h6, h7, h8, au, h9, c4, ia, oI, oJ, oK, c5, ib, oL, oM, oN int32
	var bB, oO, oP, oQ, oR, aE, oS, bC, oT, oU, oV, ic, oW, oX, id, ie int32
	var ig, ih, oY, oZ, aI, o0, ii, ij, ik, il, o1, o2, o3, im, in, io int32
	var ip, iq, ir, is, it, be, iu, iv, o4, o5, o6, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, c6, iG, bf, bD, bE, bF, bG, bH, iH, bg, bh int32
	var bi, iI, aJ, aK, aL, aM, cl, aN, aO, iJ, iK, iL, cm, p, q, r int32
	var s, t, u, v, E, z, F, G, H, I, J, K, iM, iN, aa, ab int32
	var ac, ad, ae, af, ag, iO, iP, bI, bJ, bK, bL, bM, bN, L, N, O int32
	var P, Q, R, iQ, iR, bO, bP, bQ, bR, bS, ai, aj, ak, al, am, iS int32
	var iT, bT, bU, bV, bW, bX, bY, bZ, b0, iU, iV, b1, b2, b3, cn, co int32
	var cp, iW, iX, aX, aY, cq, iY, iZ, i0, c7, c8, i1, i2, o7, o8, o9 int32
	var c9, da, i3, i4, i5, i6, e, f, pa, i7, pb, pc, db, i8, cr, pd int32
	var i9, ja, pe, pf, pg, ph, pi, pj, jb, dc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jl, ll, ly, lO, lW, mz, mA, mQ, mY, nA, nB, nR, nZ, oB, oC, oS
	_ = o0
	jc = m.G0
	b = jc - 256
	m.G0 = b
	jd = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[90])))
	if dd == 0 {
		goto aZ
	}
	if dd != l0 {
		goto a0
	}
	dc = 0
C:
	m.G0 = b + 256
	return dc
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < de {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = de + 1
a1:
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[90]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[91]))) = b4
	cs = 0
	if b4 != 0 {
		goto a2
	}
	e = cs
	f = 1
a:
	pa = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[90])))
	if i7 == 0 {
		goto a3
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[91])))
	if e^1|base.B2i32(pc == 0) != 0 {
		cr = i7
		goto a4
	}
	db = m.G1
	Fn6128(m, db+4022, f, db+889)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[90])))
	if i8 == 0 {
		goto h
	}
	cr = i8
a4:
	pd = m.G1
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[90]))) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i9 {
		goto h
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ja
	if ja != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
h:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[90])))
	if pj != 0 {
		goto a5
	}
	jb = -1
a6:
	dc = jb
	goto C
a0:
	je = m.G1
	jf = m.G6
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	m.Env.PyErr_SetString(m, jg, je+90935)
	a = m.M
	dc = -1
	goto C
a2:
	dg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dg + 1
a7:
	dh = m.G1
	di = m.Env.PyImport_AddModuleRef(m, dh+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[92]))) = di
	if di == 0 {
		e = cs
		f = 1
		goto a
	}
	dj = m.G1
	dk = m.Env.PyImport_AddModuleRef(m, dj+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[93]))) = dk
	if dk == 0 {
		e = cs
		f = 1
		goto a
	}
	dl = 0
	ct = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[90])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[92])))
	jj = m.Env.PyObject_SetAttrString(m, jh, ct+79331, ji)
	a = m.M
	if !(dl <= jj) {
		e = dl
		f = 1
		goto a
	}
	jk = m.G7
	cu = *(*int32)(unsafe.Add(a, uint32(jk)))
	if cu&-65536 == 51314688 {
		goto a8
	}
	dm = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cu) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cu)>>(uint(dm)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cv + 4027
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cv + 50919
	dn = b + 48
	jl = m.Env.PyOS_snprintf(m, dn, int32(200), cv+70480, b+dm)
	a = m.M
	do = 1
	cw = 0
	jm = m.Env.PyErr_WarnEx(m, cw, dn, do)
	a = m.M
	if jm < cw {
		e = cw
		f = do
		goto a
	}
a8:
	dp = 0
	jn = m.G1
	dq = m.Env.PyTuple_New(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[94]))) = dq
	if dq == 0 {
		e = dp
		f = 1
		goto a
	}
	dr = 0
	ds = m.G1
	dt = m.Env.PyBytes_FromStringAndSize(m, ds+99017, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[95]))) = dt
	if dt == 0 {
		e = dr
		f = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyUnicode_FromStringAndSize(m, dv+99017, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[96]))) = dw
	if dw == 0 {
		e = du
		f = 1
		goto a
	}
	cx = 0
	ah = m.Env.PyBytes_FromStringAndSize(m, cx, int32(6421))
	a = m.M
	if ah == cx {
		e = cx
		f = 1
		goto a
	}
	bj = ah + 16
	dx = 0
	dy = dx
	cy = dx
a9:
	jo = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(jo+354320+cy))))
	aZ = dy
	b5 = jp | 65280
	aP = cy + 1
ba:
	if b5&1 == 0 {
		goto bb
	}
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+354320+aP))))
	*(*uint8)(unsafe.Add(a, uint32(bj+aZ))) = uint8(jr)
	dz = 1
	b7 = aZ + dz
	b8 = aP + dz
bc:
	if 6421 <= uint32(b7) {
		goto bd
	}
	if b5&512 == 0 {
		dy = b7
		cy = b8
		goto a9
	}
	aZ = b7
	b5 = int32(uint32(b5) >> 1)
	aP = b8
	goto ba
bd:
	if b8 != 2202 {
		goto be
	}
	cD = 0
	b9 = cD
	cE = cD
	cF = cD
bf:
	jv = m.G1
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jv+353904+b9))))
	dD = jw & 1023
	dE = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bj+cE, dD, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	if ca == dE {
		cb = ca
		goto D
	}
	if uint32(cF) < 21 {
		cb = ca
		goto D
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cb = jx
D:
	if cb != 0 {
		goto bg
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	e = 0
	f = 1
	goto a
bb:
	dA = aP + 2
	js = m.G1
	dB = js + 354320 + aP
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB))))
	cz = dC & 255
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dB+1))))
	if dC <= -1 {
		goto bh
	}
	cA = dA
	b6 = bk
	cB = cz
E:
	cC = b6 + 3
	if cC == 0 {
		goto bi
	}
	base.MemoryCopy(m, bj+aZ, bj+(aZ-(cB+b6))+-3, cC)
bi:
	b7 = cC + aZ
	b8 = cA
	goto bc
bh:
	if !(base.I32_extend8_s(bk) < 0) {
		cA = dA
		b6 = bk & 31
		cB = bk<<2&384 + cz
		goto E
	}
	jt = m.G1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(jt+354320+aP+2))))
	cA = aP + 3
	b6 = ju
	cB = bk<<7&16256 + cz
	goto E
F:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	e = i5
	f = i6
	goto a
be:
	o7 = m.G1
	o8 = m.G6
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	m.Env.PyErr_SetString(m, o9, o7+69012)
	a = m.M
	c9 = 1
	da = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i3 {
		e = da
		f = c9
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i4
	if i4 != 0 {
		e = da
		f = c9
		goto a
	}
	i5 = da
	i6 = c9
	goto F
bj:
	jz = m.G1
	a0 = bj + dH
	dJ = m.Env.PyBytes_FromStringAndSize(m, a0, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[97]))) = dJ
	if dJ == 0 {
		goto k
	}
	jA = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, a0+63, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[98]))) = dK
	if dK == 0 {
		goto k
	}
	jB = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, a0+127, int32(66))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[99]))) = dL
	if dL == 0 {
		goto k
	}
	jC = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, a0+193, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[100]))) = dM
	if dM == 0 {
		goto k
	}
	jD = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, a0+234, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[101]))) = dN
	if dN == 0 {
		goto k
	}
	jE = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, a0+266, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[102]))) = dO
	if dO == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		goto G
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	if dQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	cG = 156
bk:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF+930100+cG)))
	jH = m.Env.PyObject_Hash(m, jG)
	a = m.M
	if jH == -1 {
		goto t
	}
	dR = cG + 4
	if dR != 592 {
		cG = dR
		goto bk
	}
	jI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = jI
	dS = 1
	bl = m.Env.PyTuple_Pack(m, dS, b)
	a = m.M
	if bl == 0 {
		goto bl
	}
	dT = m.G1
	dU = Fn6111(m, 0, dT+782080, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[103]))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dV {
		dX = dU
		goto bm
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dW
	if dW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bn:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[103])))
	dX = jK
bm:
	if dX != 0 {
		goto H
	}
bl:
	jL = m.Env.PyErr_Occurred(m)
	a = m.M
	if jL == 0 {
		goto H
	}
	e = dS
	f = 1
	goto a
bg:
	jy = m.G1
	*(*int32)(unsafe.Add(a, uint32(jy+930100+b9+156))) = cb
	dH = cE + dD
	dI = cF + 1
	if dI != 103 {
		b9 = b9 + 4
		cE = dH
		cF = dI
		goto bf
	}
	goto bj
k:
	c7 = 1
	c8 = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i1 {
		e = c8
		f = c7
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i2
	if i2 == 0 {
		i5 = c8
		i6 = c7
		goto F
	}
	e = c8
	f = c7
	goto a
H:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		goto e
	}
	cH = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[103])))
	dY = 0
	dZ = Fn6111(m, jN, cH+782168, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[104]))) = dZ
	if dZ == dY {
		goto bo
	}
	d0 = m.G1
	d1 = 0
	d2 = Fn6111(m, d1, d0+782188, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[105]))) = d2
	if d2 != 0 {
		goto bp
	}
bo:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		goto e
	}
bp:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[106])))
	if jQ == 0 {
		goto bq
	}
	cI = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[90])))
	jS = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[107])))
	jT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[108])))
	jU = m.Env.PyObject_SetAttr(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		goto e
	}
bq:
	cJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cJ == 0 {
		goto e
	}
	jV = m.G1
	jW = m.Env.PyDict_GetItemString(m, cJ, jV+4027)
	a = m.M
	if jW != 0 {
		goto br
	}
	d3 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[90])))
	jY = m.Env.PyDict_SetItemString(m, cJ, d3+4027, jX)
	a = m.M
	if jY < 0 {
		goto e
	}
br:
	jZ = Fn6112(m)
	a = m.M
	if jZ < 0 {
		goto e
	}
	j0 = Fn6113(m)
	a = m.M
	if j0 < 0 {
		goto e
	}
	j1 = Fn6114(m)
	a = m.M
	if j1 < 0 {
		goto e
	}
	j2 = Fn6115(m)
	a = m.M
	if j2 < 0 {
		goto e
	}
	j3 = Fn6116(m)
	a = m.M
	if j3 < 0 {
		goto e
	}
	j4 = Fn6117(m)
	a = m.M
	if j4 < 0 {
		goto e
	}
	j5 = Fn6118(m)
	a = m.M
	if j5 < 0 {
		goto e
	}
	d4 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	d5 = 1
	j7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[110])))
	aQ = Fn6119(m, j7, b+48, d5)
	a = m.M
	if aQ != 0 {
		goto bs
	}
	e = d5
	f = 1
	goto a
e:
	i0 = 1
	e = i0
	f = i0
	goto a
bs:
	d6 = 1
	j8 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[109])))
	a1 = Fn6120(m, aQ, d7)
	a = m.M
	if a1 == 0 {
		aN = aQ
		aO = d6
		goto i
	}
	d8 = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[91])))
	kb = m.Env.PyDict_SetItem(m, ka, d7, a1)
	a = m.M
	if kb < d8 {
		aJ = aQ
		aK = d6
		aL = d8
		aM = a1
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d9 {
		goto I
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ea
	if ea != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
I:
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	ed = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kc
	cK = 1
	kd = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[112])))
	aR = Fn6119(m, kd, b+48, cK)
	a = m.M
	if aR != 0 {
		goto bt
	}
	e = cK
	f = 3
	goto a
n:
	cq = 1
	if aY == 0 {
		e = cq
		f = aX
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		e = cq
		f = aX
		goto a
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		e = cq
		f = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	e = cq
	f = aX
	goto a
K:
	iW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iW {
		aX = cn
		aY = co
		goto n
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iX
	if iX != 0 {
		aX = cn
		aY = co
		goto n
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aX = cn
	aY = co
	goto n
o:
	if b3 == 0 {
		aX = b1
		aY = b2
		goto n
	}
	cn = b1
	co = b2
	cp = b3
	goto K
u:
	iU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iU {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iV
	if iV != 0 {
		b1 = bX
		b2 = bY
		b3 = bZ
		goto o
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	b1 = bX
	b2 = bY
	b3 = bZ
	goto o
p:
	if bW == 0 {
		b1 = bT
		b2 = bU
		b3 = bV
		goto o
	}
	bX = bT
	bY = bU
	bZ = bV
	b0 = bW
	goto u
g:
	iS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iS {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iT
	if iT != 0 {
		bT = ai
		bU = aj
		bV = ak
		bW = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bT = ai
	bU = aj
	bV = ak
	bW = am
	goto p
q:
	if bR == 0 {
		bT = bO
		bU = bP
		bV = bQ
		bW = bS
		goto p
	}
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	am = bS
	goto g
d:
	iQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iQ {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iR
	if iR != 0 {
		bO = N
		bP = O
		bQ = P
		bR = Q
		bS = R
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bO = N
	bP = O
	bQ = P
	bR = Q
	bS = R
	goto q
r:
	if bI == 0 {
		bO = bJ
		bP = bK
		bQ = bL
		bR = bM
		bS = bN
		goto q
	}
	L = bI
	N = bJ
	O = bK
	P = bL
	Q = bM
	R = bN
	goto d
f:
	iO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iO {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iP
	if iP != 0 {
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = af
		bN = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bI = aa
	bJ = ab
	bK = ac
	bL = ad
	bM = af
	bN = ag
	goto r
c:
	iM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iM {
		goto L
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iN
	if iN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if I == 0 {
		bI = E
		bJ = F
		bK = G
		bL = H
		bM = J
		bN = K
		goto r
	}
	aa = E
	ab = F
	ac = G
	ad = H
	ae = I
	af = J
	ag = K
	goto f
b:
	E = p
	z = q
	F = r
	G = s
	H = t
	I = 0
	J = u
	K = v
	goto c
M:
	cm = 0
	p = cm
	q = iJ
	r = iK
	s = iL
	t = cm
	u = cm
	v = cm
	goto b
i:
	iJ = aN
	iK = aO
	iL = 0
	goto M
j:
	cl = 0
	E = cl
	z = aJ
	F = aK
	G = aL
	H = cl
	I = aM
	J = cl
	K = cl
	goto c
bt:
	ee = 3
	ke = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[111])))
	a2 = Fn6120(m, aR, ef)
	a = m.M
	if a2 == 0 {
		aN = aR
		aO = ee
		goto i
	}
	eg = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[91])))
	kh = m.Env.PyDict_SetItem(m, kg, ef, a2)
	a = m.M
	if kh < eg {
		aJ = aR
		aK = ee
		aL = eg
		aM = a2
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eh {
		goto N
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ei
	if ei != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
N:
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto O
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
O:
	cL = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[115])))
	av = Fn6119(m, kk, b+48, 2)
	a = m.M
	if av == 0 {
		e = cK
		f = 4
		goto a
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[114])))
	cc = 4
	en = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[113])))
	a3 = Fn6120(m, av, en)
	a = m.M
	if a3 == 0 {
		aN = av
		aO = cc
		goto i
	}
	eo = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[91])))
	kn = m.Env.PyDict_SetItem(m, km, en, a3)
	a = m.M
	if kn < eo {
		aJ = av
		aK = cc
		aL = eo
		aM = a3
		goto j
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ep {
		goto P
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eq
	if eq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = Fn6120(m, av, em)
	a = m.M
	if a4 == 0 {
		aN = av
		aO = cc
		goto i
	}
	er = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[91])))
	kq = m.Env.PyDict_SetItem(m, kp, em, a4)
	a = m.M
	if kq < er {
		aJ = av
		aK = cc
		aL = er
		aM = a4
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto Q
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = et
	if et != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Q:
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto R
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	ew = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kr
	ex = 1
	ks = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[117])))
	aS = Fn6119(m, ks, b+48, ex)
	a = m.M
	if aS == 0 {
		e = ex
		f = 5
		goto a
	}
	ey = 5
	kt = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[116])))
	a5 = Fn6120(m, aS, ez)
	a = m.M
	if a5 == 0 {
		aN = aS
		aO = ey
		goto i
	}
	eA = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[91])))
	kw = m.Env.PyDict_SetItem(m, kv, ez, a5)
	a = m.M
	if kw < eA {
		aJ = aS
		aK = ey
		aL = eA
		aM = a5
		goto j
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
T:
	eF = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	eG = 1
	ky = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[119])))
	aT = Fn6119(m, ky, b+48, eG)
	a = m.M
	if aT == 0 {
		e = eG
		f = 6
		goto a
	}
	eH = 6
	kz = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[118])))
	a6 = Fn6120(m, aT, eI)
	a = m.M
	if a6 == 0 {
		aN = aT
		aO = eH
		goto i
	}
	eJ = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[91])))
	kC = m.Env.PyDict_SetItem(m, kB, eI, a6)
	a = m.M
	if kC < eJ {
		aJ = aT
		aK = eH
		aL = eJ
		aM = a6
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
U:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	eO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	eP = 1
	kE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[121])))
	aU = Fn6119(m, kE, b+48, eP)
	a = m.M
	if aU == 0 {
		e = eP
		f = 7
		goto a
	}
	eQ = 7
	kF = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[120])))
	a7 = Fn6120(m, aU, eR)
	a = m.M
	if a7 == 0 {
		aN = aU
		aO = eQ
		goto i
	}
	eS = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[91])))
	kI = m.Env.PyDict_SetItem(m, kH, eR, a7)
	a = m.M
	if kI < eS {
		aJ = aU
		aK = eQ
		aL = eS
		aM = a7
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
X:
	eX = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	cM = 1
	kK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[123])))
	aV = Fn6119(m, kK, b+48, cM)
	a = m.M
	if aV == 0 {
		e = cM
		f = 8
		goto a
	}
	eY = 8
	kL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[122])))
	a8 = Fn6120(m, aV, eZ)
	a = m.M
	if a8 == 0 {
		aN = aV
		aO = eY
		goto i
	}
	e0 = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[91])))
	kO = m.Env.PyDict_SetItem(m, kN, eZ, a8)
	a = m.M
	if kO < e0 {
		aJ = aV
		aK = eY
		aL = e0
		aM = a8
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		goto Y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e2
	if e2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Z:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[116])))
	a9 = Fn6121(m, kQ)
	a = m.M
	if a9 == 0 {
		e = cM
		f = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	cN = 0
	e5 = 11
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == cN {
		iJ = a9
		iK = e5
		iL = cN
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e8 + 1
bu:
	A = Fn6122(m, S)
	a = m.M
	if A == 0 {
		cd = 0
		E = cd
		z = S
		F = e5
		G = cN
		H = cd
		I = S
		J = cd
		K = cd
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	W = Fn6123(m, A)
	a = m.M
	if W == 0 {
		ce = 0
		aa = A
		ab = 11
		ac = ce
		ad = ce
		ae = S
		af = ce
		ag = ce
		goto f
	}
	fb = 0
	ba = 11
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[124])))
	kR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[125])))
	k = Fn6124(m, W, A, fd, fd, kR, fb)
	a = m.M
	if k == 0 {
		cO = 0
		E = A
		z = W
		F = ba
		G = fb
		H = cO
		I = S
		J = cO
		K = cO
		goto c
	}
	if A == S {
		goto bv
	}
	fe = 0
	kS = m.G1
	kT = m.Env.PyDict_SetItemString(m, k, kS+79663, S)
	a = m.M
	if kT < fe {
		bg = ba
		bh = fe
		bi = S
		goto l
	}
bv:
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		goto ad
	}
	fh = 0
	fi = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[126])))
	kV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[113])))
	kW = m.Env.PyDict_SetItem(m, aw, kU, kV)
	a = m.M
	if kW < fh {
		bg = ba
		bh = fh
		bi = aw
		goto l
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kY = m.G23
	kZ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[127])))
	if kX != kY {
		goto bw
	}
	k0 = m.Env.PyDict_SetItem(m, k, fj, aw)
	a = m.M
	fk = k0
bx:
	fl = 0
	if fk < fl {
		bg = ba
		bh = fl
		bi = aw
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fm {
		goto ae
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fn
	if fn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an != 0 {
		goto by
	}
	bD = A
	bE = W
	bF = 14
	bG = 0
	bH = k
s:
	iH = 0
	p = bD
	q = bE
	r = bF
	s = bG
	t = iH
	u = bH
	v = iH
	goto b
l:
	iI = 0
	E = A
	z = W
	F = bg
	G = bh
	H = iI
	I = bi
	J = k
	K = iI
	goto c
ad:
	bD = A
	bE = W
	bF = ba
	bG = 0
	bH = k
	goto s
bw:
	k1 = m.Env.PyObject_SetItem(m, k, fj, aw)
	a = m.M
	fk = k1
	goto bx
by:
	fo = 0
	fp = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[128])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[114])))
	k4 = m.Env.PyDict_SetItem(m, an, k2, k3)
	a = m.M
	if k4 < fo {
		bf = fo
		goto m
	}
	fq = 0
	fr = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[129])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[130])))
	k7 = m.Env.PyDict_SetItem(m, an, k5, k6)
	a = m.M
	if k7 < fq {
		bf = fq
		goto m
	}
	fs = 0
	ft = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[131])))
	k9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[132])))
	la = m.Env.PyDict_SetItem(m, an, k8, k9)
	a = m.M
	if la < fs {
		bf = fs
		goto m
	}
	fu = 0
	fv = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[133])))
	lc = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[132])))
	ld = m.Env.PyDict_SetItem(m, an, lb, lc)
	a = m.M
	if ld < fu {
		bf = fu
		goto m
	}
	fw = 0
	fx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[134])))
	lf = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[135])))
	lg = m.Env.PyDict_SetItem(m, an, le, lf)
	a = m.M
	if lg < fw {
		bf = fw
		goto m
	}
	cP = 0
	bm = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[136])))
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[125])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[91])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[137])))
	ax = Fn6125(m, bm+781936, cP, lh, li, lj, lk)
	a = m.M
	if ax == cP {
		bf = cP
		goto m
	}
	ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = an
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
	if bn == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	lm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ln = m.G23
	lo = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[138])))
	if lm != ln {
		goto bz
	}
	lp = m.Env.PyDict_SetItem(m, k, fy, ax)
	a = m.M
	fz = lp
bA:
	fA = 0
	if fA <= fz {
		goto bB
	}
	p = A
	q = W
	r = 14
	s = fA
	t = 0
	u = k
	v = ax
	goto b
m:
	bg = 14
	bh = bf
	bi = an
	goto l
bz:
	lq = m.Env.PyObject_SetItem(m, k, fy, ax)
	a = m.M
	fz = lq
	goto bA
bB:
	fB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fB {
		goto af
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fC
	if fC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		bD = A
		bE = W
		bF = 31
		bG = 0
		bH = k
		goto s
	}
	fD = 0
	fE = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[139])))
	ls = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[118])))
	lt = m.Env.PyDict_SetItem(m, aF, lr, ls)
	a = m.M
	if lt < fD {
		iG = fD
		goto ag
	}
	cQ = 0
	bo = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[140])))
	lv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[125])))
	lw = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[91])))
	lx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[141])))
	ay = Fn6125(m, bo+781952, cQ, lu, lv, lw, lx)
	a = m.M
	if ay == cQ {
		iG = cQ
		goto ag
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = aF
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
	if bp == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	lz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lA = m.G23
	lB = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[142])))
	if lz != lA {
		goto bC
	}
	lC = m.Env.PyDict_SetItem(m, k, fF, ay)
	a = m.M
	fG = lC
bD:
	fH = 0
	if fH <= fG {
		goto bE
	}
	bg = 31
	bh = fH
	bi = ay
	goto l
ag:
	p = A
	q = W
	r = 31
	s = iG
	t = 0
	u = k
	v = aF
	goto b
bC:
	lD = m.Env.PyObject_SetItem(m, k, fF, ay)
	a = m.M
	fG = lD
	goto bD
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fI {
		goto ah
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fJ
	if fJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ah:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		bD = A
		bE = W
		bF = 47
		bG = 0
		bH = k
		goto s
	}
	fK = 0
	fL = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[143])))
	lF = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[132])))
	lG = m.Env.PyDict_SetItem(m, az, lE, lF)
	a = m.M
	if lG < fK {
		c6 = fK
		goto x
	}
	fM = 0
	fN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[139])))
	lI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[132])))
	lJ = m.Env.PyDict_SetItem(m, az, lH, lI)
	a = m.M
	if lJ < fM {
		c6 = fM
		goto x
	}
	cR = 0
	bq = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[144])))
	lL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[125])))
	lM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[91])))
	lN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[145])))
	aA = Fn6125(m, bq+781968, cR, lK, lL, lM, lN)
	a = m.M
	if aA == cR {
		c6 = cR
		goto x
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = az
	br = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < br {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br + 1
	if br == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = br
	if br != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	lP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lQ = m.G23
	lR = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[146])))
	if lP != lQ {
		goto bF
	}
	lS = m.Env.PyDict_SetItem(m, k, fO, aA)
	a = m.M
	fP = lS
bG:
	fQ = 0
	if fQ <= fP {
		goto bH
	}
	p = A
	q = W
	r = 47
	s = fQ
	t = 0
	u = k
	v = aA
	goto b
x:
	bg = 47
	bh = c6
	bi = az
	goto l
bF:
	lT = m.Env.PyObject_SetItem(m, k, fO, aA)
	a = m.M
	fP = lT
	goto bG
bH:
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[124])))
	aW = Fn6126(m, W, lV, A, k)
	a = m.M
	if aW == 0 {
		goto ad
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	fT = 0
	fU = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[91])))
	lY = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[124])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aW)
	a = m.M
	if lZ < fT {
		iA = A
		iB = W
		iC = ba
		iD = fT
		iE = k
		iF = aW
		goto aj
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto ak
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	fZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fZ {
		goto am
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f0
	if f0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto an
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[124])))
	bb = Fn6121(m, l2)
	a = m.M
	if bb != 0 {
		goto bI
	}
	e = 1
	f = 55
	goto a
aj:
	p = iA
	q = iB
	r = iC
	s = iD
	t = 0
	u = iE
	v = iF
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		cf = 0
		L = bb
		N = 55
		O = cf
		P = cf
		Q = cf
		R = cf
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	f5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f5 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f5 + 1
bJ:
	cg = 55
	j = Fn6122(m, T)
	a = m.M
	if j == 0 {
		ch = 0
		p = T
		q = T
		r = cg
		s = ch
		t = ch
		u = ch
		v = ch
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	f8 = 0
	o = Fn6123(m, j)
	a = m.M
	if o == 0 {
		cS = 0
		p = cS
		q = T
		r = cg
		s = f8
		t = cS
		u = j
		v = cS
		goto b
	}
	cT = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[147])))
	l3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[125])))
	l4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[148])))
	g = Fn6124(m, o, j, f9, f9, l3, l4)
	a = m.M
	if g == 0 {
		bD = o
		bE = T
		bF = cg
		bG = f8
		bH = j
		goto s
	}
	if j == T {
		goto bK
	}
	ga = 0
	l5 = m.G1
	l6 = m.Env.PyDict_SetItemString(m, g, l5+79663, T)
	a = m.M
	if l6 < ga {
		iA = o
		iB = T
		iC = cg
		iD = ga
		iE = j
		iF = g
		goto aj
	}
bK:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto aq
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	gd = 0
	y = m.Env.PyList_New(m, gd)
	a = m.M
	if y == 0 {
		L = o
		N = 55
		O = gd
		P = 0
		Q = j
		R = g
		goto d
	}
	ao = 87
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		iy = ao
		goto ar
	}
	ge = 0
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[133])))
	l9 = m.G5
	ma = m.Env.PyDict_SetItem(m, B, l8, l9)
	a = m.M
	if ge <= ma {
		goto bL
	}
	E = o
	z = y
	F = ao
	G = ge
	H = 0
	I = B
	J = j
	K = g
	goto c
ar:
	iz = 0
	p = o
	q = y
	r = iy
	s = iz
	t = iz
	u = j
	v = g
	goto b
bL:
	gf = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[131])))
	md = m.G5
	me = m.Env.PyDict_SetItem(m, B, mc, md)
	a = m.M
	if !(gf <= me) {
		E = o
		z = y
		F = ao
		G = gf
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	cU = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[134])))
	mh = m.G33
	mi = m.Env.PyDict_SetItem(m, B, mg, mh)
	a = m.M
	if !(cU <= mi) {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		E = o
		z = y
		F = ao
		G = cU
		H = 0
		I = B
		J = j
		K = g
		goto c
	}
	gg = 0
	gh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[129])))
	mk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[149])))
	ml = m.Env.PyDict_SetItem(m, X, mj, mk)
	a = m.M
	if ml < gg {
		E = o
		z = y
		F = ao
		G = gg
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gi = 0
	gj = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[133])))
	mn = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[150])))
	mo = m.Env.PyDict_SetItem(m, X, mm, mn)
	a = m.M
	if mo < gi {
		E = o
		z = y
		F = ao
		G = gi
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gk = 0
	gl = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[131])))
	mq = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[151])))
	mr = m.Env.PyDict_SetItem(m, X, mp, mq)
	a = m.M
	if mr < gk {
		E = o
		z = y
		F = ao
		G = gk
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	gm = 0
	gn = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[134])))
	mt = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[152])))
	mu = m.Env.PyDict_SetItem(m, X, ms, mt)
	a = m.M
	if mu < gm {
		E = o
		z = y
		F = ao
		G = gm
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	cV = 0
	bs = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[153])))
	mw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[125])))
	mx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[91])))
	my = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[154])))
	ap = Fn6125(m, bs+781984, cV, mv, mw, mx, my)
	a = m.M
	if ap == cV {
		E = o
		z = y
		F = ao
		G = cV
		H = X
		I = B
		J = j
		K = g
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	mA = m.Env.PyList_Append(m, y, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = B
	gp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = X
	gq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gq + 1
bN:
	gr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gr {
		goto as
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gs
	if gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
at:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mC = m.G23
	mD = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[138])))
	if mB != mC {
		goto bO
	}
	mE = m.Env.PyDict_SetItem(m, g, gv, ap)
	a = m.M
	gw = mE
bP:
	gx = 0
	if gx <= gw {
		goto bQ
	}
	p = o
	q = y
	r = ao
	s = ap
	t = gx
	u = j
	v = g
	goto b
bO:
	mF = m.Env.PyObject_SetItem(m, g, gv, ap)
	a = m.M
	gw = mF
	goto bP
bQ:
	gy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gy {
		goto au
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gz
	if gz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	bt = 142
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		iy = bt
		goto ar
	}
	gA = 0
	gB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[155])))
	mH = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[120])))
	mI = m.Env.PyDict_SetItem(m, aq, mG, mH)
	a = m.M
	if mI < gA {
		p = o
		q = y
		r = bt
		s = aq
		t = gA
		u = j
		v = g
		goto b
	}
	cW = 0
	gC = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[139])))
	mK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[132])))
	mL = m.Env.PyDict_SetItem(m, aq, mJ, mK)
	a = m.M
	if mL < cW {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	bu = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[156])))
	mN = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[125])))
	mO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[91])))
	mP = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[157])))
	aB = Fn6125(m, bu+782000, 8, mM, mN, mO, mP)
	a = m.M
	if aB == 0 {
		p = o
		q = y
		r = bt
		s = aq
		t = cW
		u = j
		v = g
		goto b
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aq
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
	if bv == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G23
	mT = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[158])))
	if mR != mS {
		goto bR
	}
	mU = m.Env.PyDict_SetItem(m, g, gD, aB)
	a = m.M
	gE = mU
bS:
	gF = 0
	if gF <= gE {
		goto bT
	}
	p = o
	q = y
	r = bt
	s = gF
	t = aB
	u = j
	v = g
	goto b
bR:
	mV = m.Env.PyObject_SetItem(m, g, gD, aB)
	a = m.M
	gE = mV
	goto bS
bT:
	gG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[147])))
	aG = Fn6126(m, o, mX, j, g)
	a = m.M
	if aG == 0 {
		gI = 0
		p = o
		q = y
		r = 55
		s = gI
		t = gI
		u = j
		v = g
		goto b
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	Fn6127(m, y, aG)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gJ {
		goto aw
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gK
	if gK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	gL = 0
	gM = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[91])))
	m0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[147])))
	m1 = m.Env.PyDict_SetItem(m, mZ, m0, aG)
	a = m.M
	if !(gL <= m1) {
		L = o
		N = 55
		O = gL
		P = aG
		Q = j
		R = g
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ax:
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		goto ay
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto az
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gT {
		goto aA
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gU
	if gU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[124])))
	bc = Fn6121(m, m3)
	a = m.M
	if bc == 0 {
		e = 1
		f = 147
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		cX = 0
		ai = 147
		aj = cX
		ak = cX
		al = bc
		am = cX
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gV {
		goto aB
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gW
	if gW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aB:
	gX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gX + 1
bU:
	ci = 147
	h = Fn6122(m, U)
	a = m.M
	if h == 0 {
		cY = 0
		L = U
		N = ci
		O = cY
		P = cY
		Q = U
		R = cY
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	l = Fn6123(m, h)
	a = m.M
	if l == 0 {
		cZ = 0
		L = U
		N = ci
		O = cZ
		P = cZ
		Q = cZ
		R = h
		goto d
	}
	c0 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[159])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[125])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[160])))
	c = Fn6124(m, l, h, g0, g0, m4, m5)
	a = m.M
	if c == 0 {
		g1 = 0
		L = U
		N = ci
		O = g1
		P = g1
		Q = l
		R = h
		goto d
	}
	if h == U {
		goto bV
	}
	m6 = m.G1
	m7 = m.Env.PyDict_SetItemString(m, c, m6+79663, U)
	a = m.M
	if !(0 <= m7) {
		L = U
		N = ci
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
bV:
	g2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g2 {
		goto aD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g3
	if g3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	g4 = 0
	w = m.Env.PyList_New(m, g4)
	a = m.M
	if w == 0 {
		ai = 147
		aj = g4
		ak = c
		al = l
		am = h
		goto g
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		L = w
		N = 179
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	g5 = 0
	aC = 179
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[133])))
	na = m.G5
	nb = m.Env.PyDict_SetItem(m, C, m9, na)
	a = m.M
	if nb < g5 {
		p = w
		q = C
		r = aC
		s = g5
		t = c
		u = l
		v = h
		goto b
	}
	g6 = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[131])))
	ne = m.G5
	nf = m.Env.PyDict_SetItem(m, C, nd, ne)
	a = m.M
	if nf < g6 {
		p = w
		q = C
		r = aC
		s = g6
		t = c
		u = l
		v = h
		goto b
	}
	c1 = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[134])))
	ni = m.G33
	nj = m.Env.PyDict_SetItem(m, C, nh, ni)
	a = m.M
	if nj < c1 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		p = w
		q = C
		r = aC
		s = c1
		t = c
		u = l
		v = h
		goto b
	}
	g7 = 0
	g8 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[129])))
	nl = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[161])))
	nm = m.Env.PyDict_SetItem(m, Y, nk, nl)
	a = m.M
	if !(g7 <= nm) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g7
		J = l
		K = h
		goto c
	}
	g9 = 0
	ha = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[133])))
	no = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[150])))
	np = m.Env.PyDict_SetItem(m, Y, nn, no)
	a = m.M
	if !(g9 <= np) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = g9
		J = l
		K = h
		goto c
	}
	hb = 0
	hc = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[131])))
	nr = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[151])))
	ns = m.Env.PyDict_SetItem(m, Y, nq, nr)
	a = m.M
	if !(hb <= ns) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hb
		J = l
		K = h
		goto c
	}
	hd = 0
	he = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[134])))
	nu = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[162])))
	nv = m.Env.PyDict_SetItem(m, Y, nt, nu)
	a = m.M
	if !(hd <= nv) {
		E = w
		z = C
		F = aC
		G = Y
		H = c
		I = hd
		J = l
		K = h
		goto c
	}
	bw = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[163])))
	nx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[125])))
	ny = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[91])))
	nz = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[164])))
	ar = Fn6125(m, bw+782016, 0, nw, nx, ny, nz)
	a = m.M
	if ar == 0 {
		p = w
		q = C
		r = aC
		s = Y
		t = c
		u = l
		v = h
		goto b
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nB = m.Env.PyList_Append(m, w, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = C
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hf + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = Y
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hg + 1
bX:
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hh {
		goto aE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hi
	if hi != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hj {
		goto aF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hk
	if hk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	nC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nD = m.G23
	nE = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[138])))
	if nC != nD {
		goto bY
	}
	nF = m.Env.PyDict_SetItem(m, c, hl, ar)
	a = m.M
	hm = nF
bZ:
	hn = 0
	if hn <= hm {
		goto b0
	}
	aa = w
	ab = 179
	ac = hn
	ad = c
	ae = ar
	af = l
	ag = h
	goto f
bY:
	nG = m.Env.PyObject_SetItem(m, c, hl, ar)
	a = m.M
	hm = nG
	goto bZ
b0:
	ho = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ho {
		goto aG
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp
	if hp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		L = w
		N = 230
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	hq = 0
	c2 = 230
	hr = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[155])))
	nI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[120])))
	nJ = m.Env.PyDict_SetItem(m, as, nH, nI)
	a = m.M
	if nJ < hq {
		aa = w
		ab = c2
		ac = hq
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	hs = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[139])))
	nL = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[132])))
	nM = m.Env.PyDict_SetItem(m, as, nK, nL)
	a = m.M
	if !(0 <= nM) {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	bx = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[165])))
	nO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[125])))
	nP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[91])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[166])))
	aD = Fn6125(m, bx+782032, 8, nN, nO, nP, nQ)
	a = m.M
	if aD == 0 {
		aa = w
		ab = c2
		ac = 0
		ad = c
		ae = as
		af = l
		ag = h
		goto f
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = as
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < by {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by + 1
	if by == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	nS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nT = m.G23
	nU = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[158])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, c, ht, aD)
	a = m.M
	hu = nV
b2:
	if 0 <= hu {
		goto b3
	}
	L = w
	N = 230
	O = aD
	P = c
	Q = l
	R = h
	goto d
b1:
	nW = m.Env.PyObject_SetItem(m, c, ht, aD)
	a = m.M
	hu = nW
	goto b2
b3:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[159])))
	aH = Fn6126(m, l, nY, h, c)
	a = m.M
	if aH == 0 {
		L = w
		N = 147
		O = 0
		P = c
		Q = l
		R = h
		goto d
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn6127(m, w, aH)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	hz = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[91])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[159])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, aH)
	a = m.M
	if !(0 <= n2) {
		ai = 147
		aj = aH
		ak = c
		al = l
		am = h
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto aK
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hD
	if hD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	hE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hE {
		goto aL
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hF
	if hF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	hG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hG {
		goto aM
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hH
	if hH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[124])))
	bd = Fn6121(m, n4)
	a = m.M
	if bd == 0 {
		e = 1
		f = 235
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		hI = 0
		bX = 235
		bY = hI
		bZ = hI
		b0 = bd
		goto u
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
b4:
	cj = 235
	i = Fn6122(m, V)
	a = m.M
	if i == 0 {
		hM = 0
		ai = cj
		aj = hM
		ak = hM
		al = V
		am = V
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	n = Fn6123(m, i)
	a = m.M
	if n == 0 {
		hP = 0
		ai = cj
		aj = hP
		ak = i
		al = V
		am = hP
		goto g
	}
	c3 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[167])))
	n5 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[125])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[168])))
	d = Fn6124(m, n, i, hQ, hQ, n5, n6)
	a = m.M
	if d == 0 {
		ai = cj
		aj = 0
		ak = i
		al = V
		am = n
		goto g
	}
	if i == V {
		goto b5
	}
	n7 = m.G1
	n8 = m.Env.PyDict_SetItemString(m, d, n7+79663, V)
	a = m.M
	if n8 < 0 {
		ai = cj
		aj = d
		ak = i
		al = V
		am = n
		goto g
	}
b5:
	hR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	x = m.Env.PyList_New(m, int32(0))
	a = m.M
	if x == 0 {
		bX = 235
		bY = d
		bZ = i
		b0 = n
		goto u
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ai = 267
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	ck = 267
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[133])))
	ob = m.G5
	oc = m.Env.PyDict_SetItem(m, D, oa, ob)
	a = m.M
	if oc < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[131])))
	of = m.G5
	og = m.Env.PyDict_SetItem(m, D, oe, of)
	a = m.M
	if og < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[134])))
	oj = m.G33
	ok = m.Env.PyDict_SetItem(m, D, oi, oj)
	a = m.M
	if ok < 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		L = D
		N = ck
		O = d
		P = i
		Q = x
		R = n
		goto d
	}
	bz = 267
	hT = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[129])))
	om = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[169])))
	on = m.Env.PyDict_SetItem(m, Z, ol, om)
	a = m.M
	if on < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hU = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[133])))
	op = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[150])))
	oq = m.Env.PyDict_SetItem(m, Z, oo, op)
	a = m.M
	if oq < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hV = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[131])))
	os = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[151])))
	ot = m.Env.PyDict_SetItem(m, Z, or, os)
	a = m.M
	if ot < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	hW = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[134])))
	ov = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[170])))
	ow = m.Env.PyDict_SetItem(m, Z, ou, ov)
	a = m.M
	if ow < 0 {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	bA = m.G1
	hX = 0
	ox = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[171])))
	oy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[125])))
	oz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[91])))
	oA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[172])))
	at = Fn6125(m, bA+782048, hX, ox, oy, oz, oA)
	a = m.M
	if at == hX {
		aa = D
		ab = bz
		ac = d
		ad = i
		ae = Z
		af = x
		ag = n
		goto f
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	oC = m.Env.PyList_Append(m, x, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = D
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hY + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = Z
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hZ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hZ + 1
b7:
	h0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h0 {
		goto aQ
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h1
	if h1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto aR
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h3
	if h3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	oD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oE = m.G23
	oF = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[138])))
	if oD != oE {
		goto b8
	}
	oG = m.Env.PyDict_SetItem(m, d, h4, at)
	a = m.M
	h5 = oG
b9:
	h6 = 0
	if h6 <= h5 {
		goto ca
	}
	p = h6
	q = at
	r = 267
	s = d
	t = i
	u = x
	v = n
	goto b
b8:
	oH = m.Env.PyObject_SetItem(m, d, h4, at)
	a = m.M
	h5 = oH
	goto b9
ca:
	h7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		ai = 318
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	h9 = 0
	c4 = 318
	ia = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[155])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[120])))
	oK = m.Env.PyDict_SetItem(m, au, oI, oJ)
	a = m.M
	if oK < h9 {
		p = h9
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	c5 = 0
	ib = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[139])))
	oM = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[132])))
	oN = m.Env.PyDict_SetItem(m, au, oL, oM)
	a = m.M
	if oN < c5 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	bB = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[173])))
	oP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[125])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[91])))
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[174])))
	aE = Fn6125(m, bB+782064, 8, oO, oP, oQ, oR)
	a = m.M
	if aE == 0 {
		p = c5
		q = au
		r = c4
		s = d
		t = i
		u = x
		v = n
		goto b
	}
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = au
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC + 1
	if bC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	oT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oU = m.G23
	oV = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[158])))
	if oT != oU {
		goto cb
	}
	oW = m.Env.PyDict_SetItem(m, d, ic, aE)
	a = m.M
	id = oW
cc:
	ie = 0
	if ie <= id {
		goto cd
	}
	aa = ie
	ab = 318
	ac = d
	ad = i
	ae = aE
	af = x
	ag = n
	goto f
cb:
	oX = m.Env.PyObject_SetItem(m, d, ic, aE)
	a = m.M
	id = oX
	goto cc
cd:
	ig = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ig {
		goto aT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ih
	if ih != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aT:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[167])))
	aI = Fn6126(m, n, oZ, i, d)
	a = m.M
	if aI == 0 {
		ai = 235
		aj = d
		ak = i
		al = x
		am = n
		goto g
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Fn6127(m, x, aI)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ii {
		goto aU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ij
	if ij != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	ik = 0
	il = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[91])))
	o2 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[167])))
	o3 = m.Env.PyDict_SetItem(m, o1, o2, aI)
	a = m.M
	if !(ik <= o3) {
		aa = ik
		ab = 235
		ac = d
		ad = i
		ae = aI
		af = 0
		ag = n
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	io = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < io {
		goto aW
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iq {
		goto aX
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	is = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < is {
		goto aY
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = it
	if it != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto e
	}
	iu = 0
	iv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[91])))
	o5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[175])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, be)
	a = m.M
	if !(iu <= o6) {
		cn = 1
		co = iu
		cp = be
		goto K
	}
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto h
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto h
a3:
	pe = m.Env.PyErr_Occurred(m)
	a = m.M
	if pe != 0 {
		goto h
	}
	pf = m.G1
	pg = m.G3
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	m.Env.PyErr_SetString(m, ph, pf+4022)
	a = m.M
	goto h
a5:
	jb = 0
	goto a6
}
func Fn11802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, iV, b, c, ar, iW, iX, iY, iZ, k, dz, b6, i0, i1, b7, b8 int32
	var b9, Z, dA, i2, dB, i3, as, dC, dD, ca, i4, i5, i6, a5, dE, i7 int32
	var i8, at, a6, dF, dG, dH, dI, a7, dJ, i9, ja, au, a8, dK, dL, dM int32
	var dN, cb, dO, jb, cc, jc, av, dP, dQ, jd, je, jf, dR, x, jg, jh int32
	var cd, ce, dS, dT, dU, dV, aw, dW, dX, dY, ji, f, a9, dZ, d0, d1 int32
	var d2, O, ba, d3, jj, jk, d4, d5, cf, d6, jl, d7, cg, d8, d9, ax int32
	var jm, jn, jo, jp, ch, ea, eb, jq, jr, js, bb, ec, ci, ed, ay, ee int32
	var l, ef, eg, cj, jt, ck, P, eh, ei, ej, ek, cl, ju, el, em, jv int32
	var jw, jx, en, jy, jz, eo, ep, eq, er, es, et, eu, ev, ew, az, g int32
	var ex, n, jA, jB, jC, jD, ey, ez, eA, eB, jE, cm, eC, jF, jG, Q int32
	var jH, cn, jI, eD, bc, co, jJ, jK, jL, eE, eF, jM, jN, aa, bd, eG int32
	var eH, eI, eJ, eK, eL, eM, jO, jP, jQ, jR, eN, eO, eP, eQ, jS, cp int32
	var eR, jT, jU, aA, cq, jV, eS, be, cr, jW, jX, jY, eT, eU, jZ, j0 int32
	var ab, cs, eV, eW, ct, eX, eY, cu, j1, j2, aB, bf, eZ, e0, e1, e2 int32
	var bg, e3, j3, j4, aC, bh, e4, e5, e6, e7, bi, e8, j5, j6, aD, bj int32
	var e9, fa, fb, fc, fd, fe, ff, j7, u, fg, aE, A, B, C, D, j8 int32
	var cv, fh, j9, cw, cx, fi, ka, kb, E, F, fj, fk, fl, fm, fn, fo int32
	var cy, kc, bk, cz, kd, ke, kf, fp, fq, kg, kh, aF, bl, fr, fs, cA int32
	var ft, fu, fv, fw, ki, cB, kj, aG, fx, fy, kk, kl, km, cC, cD, fz int32
	var fA, bm, kn, ko, fB, kp, kq, kr, aH, bn, ks, kt, cE, aI, fC, fD int32
	var cF, cG, cH, fE, fF, bo, aJ, bp, ku, kv, kw, aK, fG, fH, fI, cI int32
	var fJ, fK, cJ, fL, fM, cK, kx, ky, aL, kz, fN, fO, bq, fP, kA, kB int32
	var aM, kC, fQ, fR, br, fS, kD, kE, aN, kF, fT, fU, fV, fW, bs, R int32
	var bt, bu, S, aO, fX, fY, fZ, kG, bv, aP, bw, f0, kH, kI, aQ, kJ int32
	var f1, f2, G, H, kK, kL, I, kM, kN, cL, aR, f3, f4, cM, cN, f5 int32
	var f6, bx, T, by, kO, h, kP, f7, f8, f9, kQ, kR, ga, gb, cO, gc int32
	var kS, gd, cP, ge, gf, aS, kT, kU, kV, kW, cQ, gg, gh, kX, kY, kZ int32
	var bz, gi, cR, gj, cS, gk, gl, o, gm, gn, cT, k0, cU, U, gp, gq int32
	var gr, gs, gt, k1, gu, gv, k2, k3, k4, k5, k6, gw, gx, gy, i, gz int32
	var gA, q, gB, gC, k7, k8, k9, la, gD, gE, gF, gG, bA, lb, lc, ld int32
	var gH, gI, le, cV, gJ, lf, lg, V, lh, gK, li, lj, aT, lk, gL, gM int32
	var gN, gO, ll, lm, ln, lo, gP, gQ, gR, gS, lp, cW, gT, lq, lr, aU int32
	var gU, ls, lt, aV, cX, gV, gW, cY, gX, gY, cZ, lu, lv, aW, lw, gZ int32
	var g0, lx, ly, g1, c0, c1, g2, g3, g4, W, X, c2, c3, c4, c5, c6 int32
	var c7, bB, lz, lA, bC, g5, g6, g7, g8, lB, lC, bD, g9, ha, hb, hc int32
	var lD, lE, bE, hd, he, lF, c8, lG, lH, lI, lJ, lK, c9, da, db, dc int32
	var hf, hg, hh, ac, ad, bF, bG, bH, bI, bJ, bK, bL, lL, lM, lN, J int32
	var lO, lP, dd, ae, hi, hj, de, df, hk, hl, bM, bN, Y, lQ, d, bO int32
	var hm, hn, ho, hp, bP, K, hq, lR, lS, hr, hs, bQ, ht, lT, hu, dg int32
	var hv, hw, aX, lU, lV, lW, lX, dh, hx, hy, lY, lZ, l2, aY, hz, di int32
	var hA, aZ, hB, hC, p, hD, hE, l3, dj, af, hF, hG, l4, l5, hH, hI int32
	var hJ, hK, e, hL, hM, j, hN, hO, l6, l7, l8, l9, hP, hQ, hR, hS int32
	var ma, dk, hT, mb, mc, L, md, dl, me, bR, dm, mf, mg, mh, hU, hV int32
	var mi, mj, a0, bS, hW, hX, hY, hZ, dn, h0, h1, mk, ml, mm, mn, h2 int32
	var h3, h4, h5, mo, do, h6, mp, mq, a1, dp, mr, bT, dq, ms, mt, mu int32
	var h7, h8, mv, mw, a2, dr, h9, ia, ds, ib, ic, id, mx, my, bU, bV int32
	var ie, ig, ih, ii, ij, mz, ik, mA, il, im, in, io, mB, mC, mD, ip int32
	var iq, bW, bX, bY, bZ, b0, b1, ir, is, it, dt, mE, iu, iv, mF, mG int32
	var mH, r, s, t, iw, ix, a3, a4, du, v, w, dv, dw, dx, b2, y int32
	var ag, ah, ai, z, aj, ak, al, b3, iy, iz, b4, iA, iB, iC, iD, b5 int32
	var iE, iF, iG, iH, iI, dy, am, an, ao, ap, aq, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU int32
	_, _, _, _, _, _, _, _, _ = jp, js, jx, kW, kZ, k4, lX, l2, mH
	N = 0
	iV = m.G0
	b = iV - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	c = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	if c != 0 {
		goto bs
	}
	b8 = N
	b9 = 1950
T:
	Z = 0
	y = b8
	ag = b9
	ah = Z
	ai = Z
	z = Z
	aj = Z
	ak = Z
	al = Z
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b3 == 0 {
		goto i
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iy {
		goto i
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iz
	if iz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b4 == 0 {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iA {
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iB
	if iB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iC {
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iD
	if iD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b5 == 0 {
		goto l
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iE {
		goto l
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iF
	if iF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iG {
		goto m
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iH
	if iH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	iI = m.G1
	Fn11639(m, iI+63229, ag, iI+3007)
	a = m.M
	dy = 0
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
U:
	if c == 0 {
		goto n
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto n
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iK
	if iK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iL {
		goto o
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iM
	if iM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if aq == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iT {
		goto s
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iU
	if iU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	m.G0 = b + 192
	return dy
bt:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		dB = b7
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dB = i2
bu:
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = c
	i3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = i3 + 6397
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	as = Fn11643(m, k, b+144|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	if as != 0 {
		goto bv
	}
	v = b6
	w = 1955
b:
	dv = v
	dw = w
	dx = 0
V:
	b2 = 0
	y = dv
	ag = dw
	ah = k
	ai = b2
	z = dx
	aj = b2
	ak = b2
	al = b2
	goto d
bs:
	ar = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[176])))
	iX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[177])))
	iY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[179])))
	k = Fn11635(m, ar+869784, iW, iX, iY, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	dz = 1951
	if k == 0 {
		b8 = N
		b9 = dz
		goto T
	}
	b6 = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[180])))
	b7 = m.Env.PyObject_CallObject(m, i1, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = b7
	if b7 != 0 {
		goto bt
	}
	b8 = b6
	b9 = dz
	goto T
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[181])))
	i6 = m.Env.PyDict_DelItem(m, c, i5)
	a = m.M
	if !(ca <= i6) {
		v = ca
		w = 1956
		goto b
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	dE = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[183])))
	at = Fn11643(m, i8, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a6 == a5 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if at == 0 {
		v = a5
		w = 1958
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto X
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	dJ = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[183])))
	au = Fn11643(m, ja, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = au
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a8 == a7 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dK {
		goto u
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dL
	if dL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if au == 0 {
		v = a7
		w = 1959
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto Y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	dO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[178])))
	cc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[185])))
	jc = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jb, cc, jc)
	a = m.M
	if av == cb {
		goto bw
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		x = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dP + 1
	x = av
Z:
	jg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jh = m.G32
	if jg == jh {
		goto bx
	}
	aw = x
	dW = b + 148
	dX = -2147483648
by:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	ji = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ji
	f = Fn11643(m, aw, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 == dY {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dZ {
		goto v
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d0
	if d0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto aa
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	O = 1960
	ba = 0
	if f == ba {
		v = ba
		w = O
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jj = m.G16
	if d3 == jj {
		goto bz
	}
	jk = m.G22
	if d3 != jk {
		goto bA
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d4 != 2 {
		ax = d4
		goto ab
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d6 {
		d7 = d5
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d6 + 1
	jl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d7 = jl
bB:
	cg = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = d8 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	ay = cf
ac:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee <= 1073741823 {
		goto bD
	}
	az = b + 184
	g = ay
f:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = ex
	n = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	jA = m.G33
	if g == jA {
		goto ad
	}
	jB = m.G34
	if g == jB {
		goto ad
	}
	jC = m.G5
	if g != jC {
		goto bE
	}
ad:
	jD = m.G33
	eA = base.B2i32(g == jD)
bF:
	if eA == 0 {
		goto bG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		Q = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eB + 1
	Q = g
w:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	cn = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jI
	eD = b + 148
	bc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[183])))
	co = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[187])))
	if co != jJ {
		goto bH
	}
	eE = 24
bI:
	eF = *(*int32)(unsafe.Add(a, uint32(bc+eE)))
	if eF == 0 {
		goto ae
	}
	jM = m.T0[eF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, eD, -2147483646, 0)
	a = m.M
	aa = jM
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	bd = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bd == 0 {
		goto x
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eG {
		goto x
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eH
	if eH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if aa == 0 {
		ix = eI
		goto ag
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ah
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jO = m.G33
	if n == jO {
		goto ai
	}
	jP = m.G34
	if n == jP {
		goto ai
	}
	jQ = m.G5
	if n != jQ {
		goto bK
	}
ai:
	jR = m.G33
	eP = base.B2i32(n == jR)
bL:
	if eP == 0 {
		goto bM
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		aA = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ + 1
	aA = n
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	cq = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jV
	eS = b + 148
	be = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[183])))
	cr = *(*int32)(unsafe.Add(a, uint32(be)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[187])))
	if cr != jW {
		goto bN
	}
	eT = 24
bO:
	eU = *(*int32)(unsafe.Add(a, uint32(be+eT)))
	if eU == 0 {
		goto aj
	}
	jZ = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, be, eS, -2147483646, 0)
	a = m.M
	ab = jZ
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	cs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ak:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	if ab == ct {
		iw = ct
		goto al
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[183])))
	aB = Fn11643(m, j2, b+148, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aB
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf == cu {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aB != 0 {
		goto bQ
	}
	a3 = cu
	a4 = 1963
g:
	du = 0
	y = a3
	ag = a4
	ah = k
	ai = g
	z = du
	aj = du
	ak = du
	al = n
	goto d
an:
	v = 0
	w = 1960
	goto b
bw:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bR
	}
	jd = m.G8
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dQ, je)
	a = m.M
	if jf == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dR = Fn11659(m, cc)
	a = m.M
	if dR == 0 {
		goto an
	}
	x = dR
	goto Z
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dS + 1
bS:
	dT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dT + 1
bT:
	dU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	aw = ce
	dW = b + 144
	dX = 1
	goto by
ap:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	az = eu
	g = ev
	goto f
bD:
	es = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = b + 184
	if es != 0 {
		az = et
		g = ay
		goto f
	}
	eu = et
	ev = ay
	ew = f
	goto ap
bA:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	if l == 0 {
		v = ba
		w = O
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	jt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(jt)+112))
	P = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if P == cj {
		ei = cj
		goto bU
	}
	eh = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eh
	if eh != 0 {
		goto bV
	}
	ei = 1
bU:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cl
	ju = Fn11646(m)
	a = m.M
	if ju != 0 {
		eo = cl
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	el = m.G1
	if P != 0 {
		goto bW
	}
	em = 26280
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el + em
	jv = m.G39
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, el+49410, b+128)
	a = m.M
	dv = P
	dw = O
	dx = cl
	goto V
bY:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ec + 1
bZ:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	ed = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ed {
		ay = bb
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ed + 1
	ay = bb
	goto ac
ab:
	if ax < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	jm = m.G1
	jn = m.G39
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, jm+98481, b+96)
	a = m.M
	v = ba
	w = O
	goto b
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 == 2 {
		goto bY
	}
	ax = d9
	goto ab
b0:
	ch = 0
	if ax < ch {
		v = ch
		w = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ea = m.G1
	if ax == 1 {
		goto b1
	}
	eb = 26280
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea + eb
	jq = m.G39
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, ea+49410, b+112)
	a = m.M
	v = ch
	w = O
	goto b
b1:
	eb = 99017
	goto b2
b3:
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if ep <= 1073741823 {
		goto b4
	}
	az = b + 176
	g = P
	goto f
as:
	dv = P
	dw = O
	dx = eo
	goto V
bV:
	en = 0
	jy = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jz = Fn11647(m, jy, 2)
	a = m.M
	if en <= jz {
		goto b3
	}
	eo = en
	goto as
bW:
	em = 99017
	goto bX
b4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eq
	er = b + 176
	if eq == 0 {
		eu = er
		ev = P
		ew = l
		goto ap
	}
	az = er
	g = P
	goto f
ag:
	a3 = ix
	a4 = 1961
	goto g
bE:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez < ey {
		ix = ey
		goto ag
	}
	eA = ez
	goto bF
bG:
	jE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[189])))
	eC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eC {
		Q = cm
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eC + 1
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[189])))
	Q = jG
	goto w
ae:
	jN = m.Env.PyObject_VectorcallDict(m, bc, eD, int32(-2147483646), int32(0))
	a = m.M
	aa = jN
	goto bJ
bH:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(co)+85)))
	if jK&8 == 0 {
		goto ae
	}
	jL = *(*int32)(unsafe.Add(a, uint32(co)+28))
	eE = jL
	goto bI
al:
	a3 = iw
	a4 = 1962
	goto g
bK:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eO < eN {
		iw = eN
		goto al
	}
	eP = eO
	goto bL
bM:
	jS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[189])))
	eR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eR {
		aA = cp
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eR + 1
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[189])))
	aA = jU
	goto y
aj:
	j0 = m.Env.PyObject_VectorcallDict(m, be, eS, int32(-2147483646), int32(0))
	a = m.M
	ab = j0
	goto bP
bN:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+85)))
	if jX&8 == 0 {
		goto aj
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	eT = jY
	goto bO
bQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e1 {
		goto at
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e2
	if e2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	e3 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[183])))
	aC = Fn11643(m, j4, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	bh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bh == bg {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aC == 0 {
		a3 = bg
		a4 = 1965
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	e8 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[183])))
	aD = Fn11643(m, j6, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == bi {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aD == 0 {
		a3 = bi
		a4 = 1966
		goto g
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fb {
		goto av
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fc
	if fc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fd
	fe = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ff + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	j7 = m.Env.PyDict_Size(m, c)
	a = m.M
	if fe == j7 {
		goto b6
	}
	il = fd
	im = 0
	in = n
	io = g
b7:
	mB = m.G1
	mC = m.G6
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	m.Env.PyErr_SetString(m, mD, mB+43941)
	a = m.M
	bW = 0
	bX = 1967
	bY = il
	bZ = im
	b0 = in
	b1 = io
C:
	y = bW
	ag = bX
	ah = k
	ai = b1
	z = 0
	aj = bY
	ak = bZ
	al = b0
	goto d
a:
	y = r
	ag = s
	ah = k
	ai = D
	z = t
	aj = E
	ak = F
	al = C
	goto d
aw:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < is {
		goto ax
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = it
	if it != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	dt = 0
	mE = Fn11646(m)
	a = m.M
	if mE == dt {
		goto b8
	}
	r = dt
	s = K
	t = 0
	goto a
ay:
	bW = iq
	bX = 1970
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
az:
	bW = ip
	bX = 1971
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
b6:
	u = b + 148
	fg = 0
	aE = c
	A = fg
	B = fg
	C = n
	D = g
b9:
	j8 = m.Env.PyDict_Next(m, aE, b+172, b+144, b+188)
	a = m.M
	if j8 == 0 {
		goto ca
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fh = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fh {
		cw = cv
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fh + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cw = j9
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fi = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fi {
		E = cx
		F = cw
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fi + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+180))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E = kb
	F = ka
cc:
	if B == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	if A == fl {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fo
	cy = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kc
	bk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[183])))
	cz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[187])))
	if cz != kd {
		goto cd
	}
	fp = 24
ce:
	fq = *(*int32)(unsafe.Add(a, uint32(bk+fp)))
	if fq == 0 {
		goto aA
	}
	kg = m.T0[fq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bk, u, -2147483646, 0)
	a = m.M
	aF = kg
cf:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bl == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
F:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	if aF != 0 {
		goto cg
	}
	r = cA
	s = 1968
	t = 0
	goto a
ch:
	il = E
	im = F
	in = j
	io = e
	goto b7
aB:
	lO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lP = m.G32
	if lO == lP {
		goto ci
	}
	bM = -2147483647
	bN = u
	Y = J
G:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lQ
	d = Fn11643(m, Y, bN, bM)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bO == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ho {
		goto aC
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hp
	if hp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	K = 1969
	if d != 0 {
		goto cj
	}
	r = 0
	s = K
	t = bP
	goto a
ca:
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fz {
		goto aD
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA
	if fA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn11636(m, bm, b+164, b+160, b+156)
	a = m.M
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[192])))
	fB = Fn11642(m, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fB
	if fB != 0 {
		goto ck
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	c5 = 0
	c6 = kp
aE:
	Fn11623(m, c5)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c7
	Fn11623(m, c6)
	a = m.M
	bB = m.G1
	Fn11639(m, bB+63229, 1975, bB+3007)
	a = m.M
	Fn11640(m, bm, b+184, b+176, b+180)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	lz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[183])))
	bC = Fn11643(m, lA, b+148, -2147483647)
	a = m.M
	if bC != 0 {
		goto cl
	}
	ac = c7
	ad = 1977
e:
	bF = ac
	bG = ad
	bH = D
	bI = 0
	bJ = A
	bK = B
	bL = C
I:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn11641(m, bm, lL, lM, lN)
	a = m.M
	y = bF
	ag = bG
	ah = k
	ai = bH
	z = bI
	aj = bJ
	ak = bK
	al = bL
	goto d
aA:
	kh = m.Env.PyObject_VectorcallDict(m, bk, u, int32(-2147483646), int32(0))
	a = m.M
	aF = kh
	goto cf
cd:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+85)))
	if ke&8 == 0 {
		goto aA
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	fp = kf
	goto ce
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aF
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fv
	fw = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[178])))
	cB = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[194])))
	kj = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cB, kj)
	a = m.M
	if aG == fv {
		goto cm
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fx + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	J = aG
	goto aB
cm:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto aG
	}
	kk = m.G8
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, fy, kl)
	a = m.M
	if km != 0 {
		goto co
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	r = cC
	s = 1969
	t = cC
	goto a
aG:
	cD = Fn11659(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	if cD != 0 {
		J = cD
		goto aB
	}
	r = cA
	s = 1969
	t = 0
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	hf = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		dy = hf
		am = k
		an = c9
		ao = da
		ap = db
		aq = dc
		goto U
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = hg + 1
	dy = hh
	am = k
	an = c9
	ao = da
	ap = db
	aq = dc
	goto U
ck:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[181])))
	aH = Fn11642(m, kr)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aH == 0 {
		c5 = bn
		c6 = 0
		goto aE
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kt = m.G32
	if ks == kt {
		goto cp
	}
	bo = -2147483646
	aJ = 0
	bp = u
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	kw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aK = Fn11643(m, kw, bp, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn11623(m, aJ)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
	cI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aJ:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	if aK == cJ {
		c5 = fI
		c6 = cJ
		goto aE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aK:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[183])))
	aL = Fn11643(m, ky, b+148, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	kz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	if aL != 0 {
		goto cq
	}
	ac = cK
	ad = 1981
	goto e
cp:
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC + 1
cr:
	fD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fD + 1
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	cG = 3
	cH = b + 144
	fE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fE {
		bo = cG
		aJ = aI
		bp = cH
		goto J
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fF
	if fF != 0 {
		bo = cG
		aJ = aI
		bp = cH
		goto J
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	bo = cG
	aJ = aI
	bp = cH
	goto J
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fN {
		goto aL
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO
	if fO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	fP = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[183])))
	aM = Fn11643(m, kB, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	kC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	if aM == 0 {
		ac = bq
		ad = 1982
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fQ {
		goto aM
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fR
	if fR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aM:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	fS = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[183])))
	aN = Fn11643(m, kE, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	kF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	if aN == 0 {
		ac = br
		ad = 1983
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fV = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	bs = b + 148
	R = D
	bt = A
	bu = B
	S = C
	aO = c
	fX = fV
cu:
	fY = 0
	fZ = 1
	kG = Fn11804(m, aO, fX, b+168, b+180, b+176, fZ)
	a = m.M
	switch kG + fZ {
	case 0:
		bF = fY
		bG = 1984
		bH = R
		bI = fY
		bJ = bt
		bK = bu
		bL = S
		goto I
	case 1:
		goto cv
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, bu)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	bw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn11623(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	f0 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[183])))
	aQ = Fn11643(m, kI, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aQ != 0 {
		goto cw
	}
	W = aP
	X = 1985
c:
	c2 = W
	c3 = X
	c4 = 0
aO:
	bF = c2
	bG = c3
	bH = R
	bI = c4
	bJ = bw
	bK = bv
	bL = S
	goto I
aP:
	bF = g2
	bG = g3
	bH = i
	bI = g4
	bJ = bw
	bK = bv
	bL = q
	goto I
K:
	g2 = c0
	g3 = c1
	g4 = 0
	goto aP
cx:
	c0 = g1
	c1 = 1988
	goto K
aQ:
	if gH == 0 {
		goto cy
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gI {
		V = i
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gI + 1
	V = i
L:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lh
	gK = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	aT = Fn11643(m, lj, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	lk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aR:
	if aT != 0 {
		goto cz
	}
	c0 = G
	c1 = 1987
	goto K
cv:
	gF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gF {
		goto aS
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gG
	if gG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aS:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	lb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn11623(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
	lc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn11623(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	ld = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn11623(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bA
	c9 = R
	da = bt
	db = bu
	dc = S
	goto aH
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aT:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	H = 1986
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[194])))
	I = Fn11642(m, kL)
	a = m.M
	if I == G {
		W = G
		X = H
		goto c
	}
	kM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kN = m.G32
	if kM == kN {
		goto cA
	}
	bx = -2147483647
	T = I
	by = u
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	kO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kO
	h = Fn11643(m, T, by, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	kP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	if h == 0 {
		W = G
		X = H
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kQ = m.G16
	if f9 == kQ {
		goto cB
	}
	kR = m.G22
	if f9 != kR {
		goto cC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ga != 2 {
		aS = ga
		goto aV
	}
	gb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gc {
		gd = gb
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gc + 1
	kS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gd = kS
cD:
	cP = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ge {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ge + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	cS = cO
aW:
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = cS
N:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto aY
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		goto aZ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	k7 = m.G33
	if i == k7 {
		goto a0
	}
	k8 = m.G34
	if i == k8 {
		goto a0
	}
	k9 = m.G5
	if i != k9 {
		goto cF
	}
a0:
	la = m.G33
	gH = base.B2i32(i == la)
	goto aQ
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cL
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = f3 + 1
cG:
	f4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4 + 1
cH:
	cM = 2
	cN = b + 144
	f5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f5 {
		bx = cM
		T = aR
		by = cN
		goto M
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f6
	if f6 != 0 {
		bx = cM
		T = aR
		by = cN
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bx = cM
	T = aR
	by = cN
	goto M
cC:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		W = G
		X = H
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cT
	k0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(k0)+112))
	U = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if U == cT {
		gq = cT
		goto cI
	}
	gp = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gp
	if gp != 0 {
		goto cJ
	}
	gq = 1
cI:
	gr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gr {
		goto a2
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gs
	if gs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	gt = 0
	k1 = Fn11646(m)
	a = m.M
	if k1 != 0 {
		gw = gt
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gq
	gu = m.G1
	if U != 0 {
		goto cK
	}
	gv = 26280
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu + gv
	k2 = m.G39
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gu+49410, b+32)
	a = m.M
	c2 = U
	c3 = H
	c4 = gt
	goto aO
cM:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gi {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi + 1
cN:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	gj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gj {
		cS = bz
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gj + 1
	cS = bz
	goto aW
aV:
	if aS < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kT = m.G1
	kU = m.G39
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, kT+98481, b)
	a = m.M
	W = G
	X = H
	goto c
cB:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gf == 2 {
		goto cM
	}
	aS = gf
	goto aV
cO:
	cQ = 0
	if aS < cQ {
		W = cQ
		X = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	gg = m.G1
	if aS == 1 {
		goto cP
	}
	gh = 26280
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg + gh
	kX = m.G39
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, gg+49410, b+16)
	a = m.M
	W = cQ
	X = H
	goto c
cP:
	gh = 99017
	goto cQ
cR:
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gx {
		i = U
		goto N
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gy
	if gy != 0 {
		i = U
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = U
	goto N
a3:
	c2 = U
	c3 = H
	c4 = gw
	goto aO
cJ:
	k5 = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	k6 = Fn11647(m, k5, 2)
	a = m.M
	if 0 <= k6 {
		goto cR
	}
	gw = o
	goto a3
cK:
	gv = 99017
	goto cL
cF:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gD <= gE {
		gH = gE
		goto aQ
	}
	g2 = 0
	g3 = 1987
	g4 = gD
	goto aP
cy:
	le = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[189])))
	gJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gJ {
		V = cV
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gJ + 1
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[189])))
	V = lg
	goto L
cz:
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gN {
		goto a4
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gO
	if gO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	ll = m.G33
	if q == ll {
		goto a5
	}
	lm = m.G34
	if q == lm {
		goto a5
	}
	ln = m.G5
	if q != ln {
		goto cS
	}
a5:
	lo = m.G33
	gR = base.B2i32(q == lo)
cT:
	if gR == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		aU = q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gS + 1
	aU = q
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	gU = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[183])))
	aV = Fn11643(m, lt, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	cX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gV = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gV {
		goto a6
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gW
	if gW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a6:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	if aV == cY {
		g1 = cY
		goto a7
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gX {
		goto a8
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gY
	if gY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a8:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[183])))
	aW = Fn11643(m, lv, bs, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	lw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	if aW != 0 {
		goto cV
	}
	c0 = cZ
	c1 = 1989
	goto K
a7:
	goto cx
cS:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gQ < gP {
		g1 = gP
		goto a7
	}
	gR = gQ
	goto cT
cU:
	lp = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[189])))
	gT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gT {
		aU = cW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gT + 1
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[189])))
	aU = lr
	goto O
cV:
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gZ {
		goto a9
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g0
	if g0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+184))
	R = i
	bt = bw
	bu = bv
	S = q
	aO = ly
	fX = lx
	goto cu
cl:
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ba:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[183])))
	bD = Fn11643(m, lC, b+148, -2147483647)
	a = m.M
	if bD == 0 {
		ac = g7
		ad = 1978
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g9 {
		goto bb
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ha
	if ha != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bb:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hb
	hc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[183])))
	bE = Fn11643(m, lE, b+148, -2147483647)
	a = m.M
	if bE == 0 {
		ac = hb
		ad = 1979
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hd {
		goto bc
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = he
	if he != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bc:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn11623(m, lF)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c8
	lG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn11623(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c8
	lH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn11623(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	lI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn11641(m, bm, lI, lJ, lK)
	a = m.M
	c9 = D
	da = A
	db = B
	dc = C
	goto aH
ci:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	ae = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hi {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hi + 1
cW:
	hj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hj {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	de = 2
	df = b + 144
	hk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hk {
		bM = de
		bN = df
		Y = ae
		goto G
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hl
	if hl != 0 {
		bM = de
		bN = df
		Y = ae
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bM = de
	bN = df
	Y = ae
	goto G
cj:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = m.G16
	if hq == lR {
		goto cY
	}
	lS = m.G22
	if hq != lS {
		goto cZ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hr != 2 {
		aX = hr
		goto bd
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ht {
		hu = hs
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht + 1
	lT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hu = lT
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bQ
	dg = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hv + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dg
	aZ = bQ
be:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		e = aZ
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hC
	if hC == 0 {
		hJ = d
		hK = aZ
		goto bf
	}
	e = aZ
h:
	hL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hL {
		goto bg
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hM
	if hM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hN {
		goto bh
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hO
	if hO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	l6 = m.G33
	if e == l6 {
		goto bi
	}
	l7 = m.G34
	if e == l7 {
		goto bi
	}
	l8 = m.G5
	if e != l8 {
		goto c2
	}
bi:
	l9 = m.G33
	hR = base.B2i32(e == l9)
c3:
	if hR == 0 {
		goto c4
	}
	hS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hS {
		L = e
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hS + 1
	L = e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	md = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	dl = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
	bR = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[183])))
	dm = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[187])))
	if dm != mf {
		goto c5
	}
	hU = 24
c6:
	hV = *(*int32)(unsafe.Add(a, uint32(bR+hU)))
	if hV == 0 {
		goto bj
	}
	mi = m.T0[hV].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, u, -2147483646, 0)
	a = m.M
	a0 = mi
c7:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bS == 0 {
		goto Q
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hW {
		goto Q
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hX
	if hX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hY {
		goto bk
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hZ
	if hZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bk:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	if a0 == dn {
		iq = dn
		goto ay
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h0 {
		goto bl
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h1
	if h1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mk = m.G33
	if j == mk {
		goto bm
	}
	ml = m.G34
	if j == ml {
		goto bm
	}
	mm = m.G5
	if j != mm {
		goto c8
	}
bm:
	mn = m.G33
	h4 = base.B2i32(j == mn)
c9:
	if h4 == 0 {
		goto da
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h5 {
		a1 = j
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h5 + 1
	a1 = j
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	dp = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mr
	bT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[183])))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[187])))
	if dq != ms {
		goto db
	}
	h7 = 24
dc:
	h8 = *(*int32)(unsafe.Add(a, uint32(bT+h7)))
	if h8 == 0 {
		goto bn
	}
	mv = m.T0[h8].(func(*base.Module, int32, int32, int32, int32) int32)(m, bT, u, -2147483646, 0)
	a = m.M
	a2 = mv
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	h9 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < h9 {
		goto bo
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = ia
	if ia != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bo:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ds
	if a2 == ds {
		ip = ds
		goto az
	}
	ib = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ib {
		goto bp
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ic
	if ic != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[183])))
	bU = Fn11643(m, my, u, -2147483648)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == id {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ih
	if bU != 0 {
		goto de
	}
	bW = ih
	bX = 1972
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
bf:
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
	e = hK
	goto h
cZ:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p == 0 {
		r = d
		s = K
		t = bP
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hD {
		goto bq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	if hE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	l3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	af = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	if af != 0 {
		goto df
	}
	ir = 0
	goto aw
dg:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	hz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hz {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hz + 1
dh:
	di = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	hA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hA {
		aZ = aY
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hA + 1
	aZ = aY
	goto be
bd:
	if aX < 3 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lU = m.G1
	lV = m.G39
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, lU+98481, b+48)
	a = m.M
	r = d
	s = K
	t = bP
	goto a
cY:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw == 2 {
		goto dg
	}
	aX = hw
	goto bd
di:
	dh = 0
	if aX < dh {
		r = d
		s = K
		t = dh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	hx = m.G1
	if aX == 1 {
		goto dj
	}
	hy = 26280
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx + hy
	lY = m.G39
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = m.Env.PyErr_Format(m, lZ, hx+49410, b+64)
	a = m.M
	r = d
	s = K
	t = dh
	goto a
dj:
	hy = 99017
	goto dk
df:
	hF = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	if hF == 0 {
		ir = 1
		goto aw
	}
	hG = 0
	l4 = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	l5 = Fn11647(m, l4, 2)
	a = m.M
	if !(hG <= l5) {
		r = hG
		s = K
		t = p
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		e = af
		goto h
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		e = af
		goto h
	}
	hJ = p
	hK = af
	goto bf
c2:
	hP = 0
	hQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hQ < hP {
		iq = hP
		goto ay
	}
	hR = hQ
	goto c3
c4:
	ma = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[189])))
	hT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hT {
		L = dk
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hT + 1
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[189])))
	L = mc
	goto P
bj:
	mj = m.Env.PyObject_VectorcallDict(m, bR, u, int32(-2147483646), int32(0))
	a = m.M
	a0 = mj
	goto c7
c5:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+85)))
	if mg&8 == 0 {
		goto bj
	}
	mh = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	hU = mh
	goto c6
c8:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if h3 < h2 {
		ip = h2
		goto az
	}
	h4 = h3
	goto c9
da:
	mo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[189])))
	h6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h6 {
		a1 = do
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h6 + 1
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[189])))
	a1 = mq
	goto R
bn:
	mw = m.Env.PyObject_VectorcallDict(m, bT, u, int32(-2147483646), int32(0))
	a = m.M
	a2 = mw
	goto dd
db:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+85)))
	if mt&8 == 0 {
		goto bn
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dq)+28))
	h7 = mu
	goto dc
de:
	ii = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ii {
		goto br
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ij
	if ij != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
br:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mA = m.Env.PyDict_Size(m, ik)
	a = m.M
	if mz == mA {
		aE = ik
		A = E
		B = F
		C = j
		D = e
		goto b9
	}
	goto ch
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ir
	iu = m.G1
	if af != 0 {
		goto dl
	}
	iv = 26280
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu + iv
	mF = m.G39
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, iu+49410, b+80)
	a = m.M
	r = dt
	s = K
	t = 0
	goto a
dl:
	iv = 99017
	goto dm
}
