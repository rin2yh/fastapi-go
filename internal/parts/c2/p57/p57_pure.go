//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p56"
	"unsafe"
)

func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, gd, b, bW, a9, ba, bX, bb, bY, bc, bZ, bd, ge, gf, b0, gg int32
	var b1, gh, b2, ay, gi, be, gj, az, b3, bf, bg, b4, bh, b5, gk, b6 int32
	var gl, b7, ah, gm, b8, b9, gn, gp, gq, u, ai, bi, bj, ca, gr, bk int32
	var gs, aj, cb, cc, gt, gu, gv, bl, bm, cd, w, gw, gx, aA, bn, ce int32
	var cf, cg, ch, P, ak, ci, cj, ck, al, cl, cm, cn, co, cp, cq, cr int32
	var bo, cs, gy, bp, gz, am, ct, cu, gA, gB, gC, cv, v, gD, gE, aB int32
	var bq, cw, cx, cy, cz, cA, an, cB, cC, gF, gG, cD, gH, aC, cE, cF int32
	var cG, cH, cI, x, gI, cJ, cK, C, gJ, cL, cM, gK, gL, cN, c, cO int32
	var gM, cP, cQ, D, cR, cS, cT, aD, gN, E, cU, gO, aE, aF, cV, cW int32
	var cX, cY, ao, Q, cZ, c0, br, h, c1, c2, c3, c4, c5, c6, c7, bs int32
	var aG, gP, bt, F, gQ, c8, bu, c9, bv, da, gR, G, i, j, bw, gS int32
	var db, aH, bx, gT, gU, gV, dc, dd, gW, gX, r, by, gY, de, df, H int32
	var gZ, dg, dh, di, d, g0, dj, dk, I, dl, dm, dn, aI, g1, J, do int32
	var g2, aJ, bz, dp, dq, dr, ds, ap, dt, R, du, bA, k, dv, dw, dx int32
	var dy, dz, dA, dB, aK, g3, bB, K, g4, dC, bC, dD, bD, dE, g5, L int32
	var s, t, bE, dF, g6, bF, g7, aq, dG, dH, g8, g9, ha, bG, y, hb int32
	var hc, S, T, dI, dJ, bH, bI, dK, dL, N, aL, z, aM, dM, ar, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, hd, d1, he int32
	var d2, hf, aN, d3, d4, aO, d5, d6, d7, bJ, bK, bL, U, hg, d8, hh int32
	var hi, hj, d9, hk, hl, hm, hn, o, ea, eb, ec, ed, ho, hp, hq, hr int32
	var hs, bM, ee, ef, ht, bN, eg, aP, eh, ei, ej, ek, el, em, hu, hv int32
	var en, hw, hx, hy, hz, V, eo, ep, eq, er, hA, hB, bO, es, et, bP int32
	var eu, ev, ew, ex, ey, ez, hC, eA, hD, eB, hE, hF, hG, l, aQ, eC int32
	var eD, n, aR, eE, eF, aS, eG, eH, eI, W, X, Y, Z, hH, eJ, hI int32
	var hJ, hK, eK, hL, hM, hN, hO, p, eL, eM, eN, eO, hP, hQ, hR, hS int32
	var hT, bQ, eP, eQ, hU, bR, eR, aT, eS, eT, eU, eV, aU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, aV, e7, e8, e9, fa, fb, fc, fd int32
	var hV, hW, fe, hX, hY, hZ, h0, aa, ff, fg, fh, fi, fj, fk, h1, h2 int32
	var fl, fm, q, h3, h4, h5, h6, fn, fo, fp, fq, h7, bS, h8, as, fr int32
	var fs, h9, ia, ib, bT, A, ic, ft, id, fu, ie, ig, ab, fv, ih, ii int32
	var ac, ad, fw, fx, bU, bV, fy, fz, B, O, aW, aX, fA, at, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, e, f, g, aY, fO int32
	var fP, au, av, aw, aZ, fQ, fR, a0, fS, fT, fU, ae, af, ag, fV, fW int32
	var fX, fY, a1, fZ, f0, a2, f1, f2, a3, f3, f4, f5, a4, ij, ik, il int32
	var a5, f6, f7, a6, f8, f9, a7, ga, gb, gc, ax int32
	var im, in int64
	_, _, _ = gm, gq, il
	a8 = 0
	gd = m.G0
	b = gd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bW = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == a8 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto k
	}
	if a9 == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 52397
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 21106
	gm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	b8 = ah + 4536
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	if l2 < 2 {
		goto a1
	}
	b9 = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	gn = m.G13
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, ah+104387, b)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto l
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ga {
		goto m
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gb
	if gb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
m:
	gc = m.G1
	Fn225(m, gc+52384, 1337, gc+2828)
	a = m.M
	ax = 0
h:
	m.G0 = b + 112
	return ax
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 52397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 21106
	ij = m.G13
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, a4+104387, b+32)
	a = m.M
	goto k
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[2])))
	bk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bk, gs)
	a = m.M
	if aj == bj {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	w = aj
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G22
	if gw == gx {
		goto a6
	}
	P = 0
	ak = w
	ci = b + 68
	cj = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ck = 0
	al = Fn236(m, ak, ci, cj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if P == ck {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if al != 0 {
		goto a8
	}
	e = 1338
	f = cp
	g = 0
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		au = e
		av = f
		aw = g
		goto i
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	au = e
	av = f
	aw = g
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto o
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto p
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fS {
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fT
	if fT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	fU = m.G1
	Fn225(m, fU+52384, au, fU+2828)
	a = m.M
	ae = 0
	af = av
	ag = aw
ae:
	if ag == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a2 == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 == 0 {
		ax = ae
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f3 {
		ax = ae
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f4
	if f4 != 0 {
		ax = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = ae
	goto h
Y:
	switch l2 + -2 {
	case 0:
		bf = a8
		goto af
	case 1:
		goto a9
	default:
		goto aY
	}
Z:
	bd = 0
	ge = m.G1
	gf = Fn351(m, l3, l1+l2<<2, b+64, bd, b+88, l2, a9, ge+52397, bd)
	a = m.M
	if gf < bd {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		ay = b0
		goto ba
	}
	gg = m.G11
	b1 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b1 {
		goto bb
	}
	gh = m.G11
	*(*int32)(unsafe.Add(a, uint32(gh))) = b1 + 1
bb:
	b2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	ay = b2
ba:
	if 1 < uint32(l2) {
		u = ay
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gi == 0 {
		f5 = l2
		goto ac
	}
	be = l2 + 1
	if be == 2 {
		u = ay
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+88+be<<2)))
	if gj == 0 {
		f5 = be
		goto ac
	}
	u = ay
	goto e
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	goto aa
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto ab
af:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b4 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	if bf != 0 {
		u = bf
		goto e
	}
	gk = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < b6 {
		goto bh
	}
	gl = m.G11
	*(*int32)(unsafe.Add(a, uint32(gl))) = b6 + 1
bh:
	b7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	u = b7
	goto e
a9:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	bf = az
	goto af
aZ:
	b8 = ah + 5039
	goto a0
a1:
	b9 = 2
	goto a2
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ag
	}
	gt = m.G17
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cc, gu)
	a = m.M
	if gv != 0 {
		goto bj
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	e = 1338
	f = bl
	g = bl
	goto a
ag:
	bm = Fn244(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		w = bm
		goto a5
	}
	cd = 0
	e = 1338
	f = cd
	g = cd
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a6:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ce + 1
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto ah
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = bn
	ak = aA
	ci = b + 64
	cj = 3
	goto a7
a8:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	cs = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	bp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[4])))
	gz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bp, gz)
	a = m.M
	if am == bo {
		goto bm
	}
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		v = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ct + 1
	v = am
aj:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gE = m.G22
	if gD == gE {
		goto bn
	}
	cA = 0
	an = v
	cB = b + 68
	cC = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	cD = 0
	gH = Fn236(m, an, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == cD {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x != 0 {
		goto bp
	}
	au = 1339
	av = 0
	aw = cG
	goto i
j:
	fN = 0
	e = 1339
	f = fN
	g = fN
	goto a
bm:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bq
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cu, gB)
	a = m.M
	if gC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cv = Fn244(m, bp)
	a = m.M
	if cv == 0 {
		goto j
	}
	v = cv
	goto aj
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bs:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	cA = aB
	an = bq
	cB = b + 64
	cC = 3
	goto bo
bp:
	gI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[6])))
	C = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if C == 0 {
		goto bt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+136))
	if cL != 0 {
		goto bu
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		c = C
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cM + 1
	c = C
am:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	gM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[7])))
	D = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if D == cO {
		goto bv
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+136))
	if cS != 0 {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = D
	cU = cR
by:
	gO = m.G22
	if cU == gO {
		goto bz
	}
	ao = E
	Q = 0
	cZ = b + 68
	c0 = -2147483648
bA:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	h = Fn236(m, ao, cZ, c0, br)
	a = m.M
	if Q == br {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if h == c5 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	bs = b + 68
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bt = gP
bB:
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	if F == 0 {
		goto bC
	}
	gQ = m.G5
	if F != gQ {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if c8 != 0 {
		bt = c8
		goto bB
	}
	bu = 0
	G = bu
	i = bu
	j = bu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bw = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gS
	db = b + 68
	aH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[9])))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[10])))
	if bx != gT {
		goto bF
	}
	dc = 24
bG:
	dd = *(*int32)(unsafe.Add(a, uint32(aH+dc)))
	if dd == 0 {
		goto ap
	}
	gW = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, db, -2147483646, 0)
	a = m.M
	r = gW
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == by {
		n = by
		goto f
	}
	gY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[6])))
	H = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if H == 0 {
		goto bI
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gZ)+136))
	if dg != 0 {
		goto bJ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		d = H
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dh + 1
	d = H
aq:
	g0 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[7])))
	I = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if I == 0 {
		goto bK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = I
	do = dl
bN:
	g2 = m.G22
	if do == g2 {
		goto bO
	}
	ap = J
	dt = bs
	R = 0
	du = -2147483648
bP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	k = Fn236(m, ap, dt, du, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if R == bA {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	if k == dz {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bB = g3
bQ:
	K = *(*int32)(unsafe.Add(a, uint32(bB)))
	if K == 0 {
		goto bR
	}
	g4 = m.G5
	if K != g4 {
		goto bS
	}
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dC != 0 {
		bB = dC
		goto bQ
	}
	bC = 0
	L = bC
	s = bC
	t = bC
bT:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	dF = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[11])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bF, g7)
	a = m.M
	if aq == bE {
		goto bU
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	y = aq
bW:
	hb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hc = m.G22
	if hb == hc {
		goto bX
	}
	N = y
	aL = bs
	z = 0
	aM = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	dM = 0
	ar = Fn236(m, N, aL, aM, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if z == dM {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	if ar == dR {
		goto bY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	if s == dU {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	hd = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[12])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if d2 != 0 {
		goto bZ
	}
	hf = m.Env.PyObject_Call(m, d, d1, int32(0))
	a = m.M
	V = hf
av:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aw
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ep
	if ep != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if V == 0 {
		l = k
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eu {
		goto F
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	if ev != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto G
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ey {
		goto H
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	hC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[12])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hD)+64))
	if eB != 0 {
		goto b0
	}
	hE = m.Env.PyObject_Call(m, c, eA, int32(0))
	a = m.M
	aa = hE
ax:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	if aa != 0 {
		goto b1
	}
	e = 1339
	f = k
	g = h
	goto a
bu:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, C, x, cJ)
	a = m.M
	if cN == 0 {
		goto j
	}
	c = cN
	goto am
bt:
	gK = m.G4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetObject(m, gL, cK)
	a = m.M
	goto j
c:
	h3 = m.G12
	if u == h3 {
		goto az
	}
	h4 = m.G11
	if u == h4 {
		goto az
	}
	h5 = m.G5
	if u != h5 {
		goto b2
	}
az:
	h6 = m.G12
	fo = base.B2i32(u == h6)
b3:
	if fo == 0 {
		goto b4
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[2])))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[13])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bS, h8)
	a = m.M
	if as == fp {
		goto b5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	A = as
b7:
	ic = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[14])))
	id = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if fu == 0 {
		goto b8
	}
	ie = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, ai, ft)
	a = m.M
	ab = ie
b9:
	fv = 1343
	if ab == 0 {
		e = fv
		f = q
		g = h
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G22
	if ih == ii {
		goto ca
	}
	B = 0
	O = A
	aW = -2147483646
	aX = bs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fA = 0
	at = Fn236(m, O, aX, aW, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	if B == fA {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto J
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fC
	if fC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if at == fH {
		e = fv
		f = q
		g = h
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fI {
		goto aC
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fJ
	if fJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
b4:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		ae = fK
		af = q
		ag = h
		goto ae
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	ae = fM
	af = q
	ag = h
	goto ae
w:
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aD
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	e = 1339
	f = 0
	g = 0
	goto a
bv:
	h1 = m.G4
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetObject(m, h2, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto w
bw:
	aD = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, D, x, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	if aD == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	E = aD
	cU = gN
	goto by
bz:
	aE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV + 1
cb:
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto aE
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	ao = aF
	Q = aE
	cZ = b + 64
	c0 = 1
	goto bA
bD:
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
cd:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < da {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = da + 1
ce:
	gR = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = gR
	j = bv
	goto bE
ap:
	gX = m.Env.PyObject_VectorcallDict(m, aH, db, int32(-2147483646), int32(0))
	a = m.M
	r = gX
	goto bH
bF:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+85)))
	if gU&8 == 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	dc = gV
	goto bG
aF:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	q = fj
	goto c
b0:
	hV = m.G1
	hW = m.Env.Py_EnterRecursiveCall(m, hV+8445)
	a = m.M
	if hW != 0 {
		goto aG
	}
	fe = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fe != 0 {
		aa = fe
		goto ax
	}
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto aG
	}
	hY = m.G1
	hZ = m.G18
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+40250)
	a = m.M
aG:
	aa = 0
	goto ax
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
L:
	eI = m.G1
	Fn225(m, eI+52384, 1340, eI+2828)
	a = m.M
	Fn226(m, aG, b+100, b+108, b+104)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Z == 0 {
		goto M
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if eJ != 0 {
		goto cf
	}
	hI = m.Env.PyObject_Call(m, c, Z, int32(0))
	a = m.M
	p = hI
aH:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	if p == 0 {
		goto M
	}
	hP = m.G12
	if p == hP {
		goto aK
	}
	hQ = m.G11
	if p == hQ {
		goto aK
	}
	hR = m.G5
	if p != hR {
		goto cg
	}
aK:
	hS = m.G12
	bQ = base.B2i32(p == hS)
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aL
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if bQ < 0 {
		goto M
	}
	if bQ != 0 {
		goto ci
	}
	hU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn264(m, hU, W, X, Y)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
M:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = G
	if aT == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = 1339
	if i == 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		e = aU
		f = n
		g = h
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aU
	f = n
	g = h
	goto a
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		n = l
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		n = l
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD
	if eD != 0 {
		n = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	n = l
	goto f
aM:
	l = 0
	goto b
bI:
	hF = m.G4
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetObject(m, hG, df)
	a = m.M
	goto aM
bJ:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, H, r, de)
	a = m.M
	if di == 0 {
		goto aM
	}
	d = di
	goto aq
cj:
	Fn206(m, bJ)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn206(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn206(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	Fn227(m, aK, s, L, t)
	a = m.M
	goto E
y:
	bO = 0
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		l = bO
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		l = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bO
	goto b
bK:
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetObject(m, hB, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto y
bL:
	aI = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, I, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == 0 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = aI
	do = g1
	goto bN
bO:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
ck:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto aN
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	ap = aJ
	dt = b + 64
	R = bz
	du = 1
	goto bP
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dD + 1
cm:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dE + 1
cn:
	g5 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	s = bD
	t = g5
	goto bT
bZ:
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+8445)
	a = m.M
	if hv != 0 {
		goto aO
	}
	en = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, d, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if en != 0 {
		V = en
		goto av
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto aO
	}
	hx = m.G1
	hy = m.G18
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+40250)
	a = m.M
aO:
	V = 0
	goto av
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto P
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	d7 = m.G1
	Fn225(m, d7+52384, 1341, d7+2828)
	a = m.M
	Fn226(m, aK, b+104, b+108, b+100)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == 0 {
		goto Q
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	if d8 != 0 {
		goto co
	}
	hh = m.Env.PyObject_Call(m, d, U, int32(0))
	a = m.M
	o = hh
aP:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto aQ
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aR
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	if o == 0 {
		goto Q
	}
	ho = m.G12
	if o == ho {
		goto aS
	}
	hp = m.G11
	if o == hp {
		goto aS
	}
	hq = m.G5
	if o != hq {
		goto cp
	}
aS:
	hr = m.G12
	bM = base.B2i32(o == hr)
cq:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aT
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	if bM < 0 {
		goto Q
	}
	if bM != 0 {
		goto cj
	}
	ht = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn264(m, ht, bJ, bK, bL)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
Q:
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = L
	if aP == 0 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto R
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	if t == 0 {
		l = k
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		l = k
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = k
	goto b
bU:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto cr
	}
	g8 = m.G17
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dH, g9)
	a = m.M
	if ha == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	bG = Fn244(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	if bG == 0 {
		goto d
	}
	y = bG
	goto bW
bX:
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dI {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dI + 1
cs:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bH = 3
	bI = b + 64
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = T
	aL = bI
	z = S
	aM = bH
	goto z
bY:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
co:
	hi = m.G1
	hj = m.Env.Py_EnterRecursiveCall(m, hi+8445)
	a = m.M
	if hj != 0 {
		goto aU
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto aP
	}
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk != 0 {
		goto aU
	}
	hl = m.G1
	hm = m.G18
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+40250)
	a = m.M
aU:
	o = 0
	goto aP
cp:
	hs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bM = hs
	goto cq
ci:
	if W == 0 {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	if X == e0 {
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e3
	if Y == e3 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = G
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	if aV == e7 {
		goto W
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e8 {
		goto W
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e9
	if e9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if i == 0 {
		q = n
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		q = n
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd == 0 {
		fj = n
		fk = i
		goto aF
	}
	q = n
	goto c
cf:
	hJ = m.G1
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+8445)
	a = m.M
	if hK != 0 {
		goto aV
	}
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eK != 0 {
		p = eK
		goto aH
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto aV
	}
	hM = m.G1
	hN = m.G18
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+40250)
	a = m.M
aV:
	p = 0
	goto aH
cg:
	hT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bQ = hT
	goto ch
b1:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		q = k
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		q = k
		goto c
	}
	fj = k
	fk = aa
	goto aF
b2:
	fn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto b3
	}
	e = 1342
	f = q
	g = h
	goto a
b5:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	h9 = m.G17
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, fs, ia)
	a = m.M
	if ib != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
cv:
	e = 1343
	f = q
	g = h
	goto a
aW:
	bT = Fn244(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if bT != 0 {
		A = bT
		goto b7
	}
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
b8:
	ig = m.Env.PyObject_GetAttr(m, ai, ft)
	a = m.M
	ab = ig
	goto b9
ca:
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw + 1
cw:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fx + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	bU = 3
	bV = b + 64
	fy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fy {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fz
	if fz != 0 {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = ac
	O = ad
	aW = bU
	aX = bV
	goto I
}
func Fn545(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, fa, b, fb, bK, fc, fd, fe, bL, bM, Y, aw, bN, bO, bP, bQ int32
	var bR, bS, ax, ff, fg, fh, fi, ay, bT, az, bU, fj, bV, aA, fk, bW int32
	var fl, bX, bY, bZ, b0, b1, b2, b3, aB, f, C, b4, b5, aC, fm, fn int32
	var q, Z, k, fo, fp, b6, b7, fq, b8, b9, aD, D, fr, fs, aE, aa int32
	var aF, aG, ab, ac, aH, aI, ad, aJ, ft, fu, ca, cb, ae, fv, af, cc int32
	var cd, fw, ce, cf, aK, ag, cg, fx, ch, ci, aL, aM, cj, ck, cl, cm int32
	var cn, aN, r, s, fy, fz, fA, co, fB, cp, fC, cq, fD, cr, fE, cs int32
	var fF, ct, fG, fH, cu, E, cv, cw, cx, cy, fI, fJ, cz, fK, fL, aO int32
	var fM, cA, fN, fO, fP, aP, fQ, fR, fS, fT, aQ, fU, fV, cB, fW, fX int32
	var fY, fZ, f0, f1, f2, cC, f3, cD, f4, t, f5, cE, cF, cG, aR, f6 int32
	var f7, f8, l, cH, cI, f9, ga, aS, cJ, u, gb, gc, gd, cK, cL, cM int32
	var cN, ge, gf, cO, n, cP, gg, gh, gi, cQ, cR, gj, gk, cS, o, cT int32
	var gl, gm, gn, cU, cV, F, gp, gq, aT, v, cW, gr, gs, gt, cX, cY int32
	var ah, gu, gv, gw, aU, gx, gy, gz, ai, gA, gB, gC, gD, cZ, gE, gF int32
	var gG, gH, gI, c0, gJ, gK, gL, gM, G, gN, gO, aV, aW, c1, gP, gQ int32
	var gR, aX, c2, c3, aj, gS, gT, gU, H, gV, gW, gX, gY, ak, gZ, g0 int32
	var g1, g2, c4, g3, g4, g5, g6, c5, g7, g8, g9, ha, hb, I, hc, hd int32
	var aY, w, c6, he, hf, hg, c7, c8, al, hh, hi, hj, aZ, hk, hl, hm int32
	var hn, ho, am, hp, hq, hr, hs, c9, ht, hu, hv, hw, a0, hx, hy, hz int32
	var hA, hB, J, hC, hD, hE, hF, a1, e, da, hG, db, hH, hI, hJ, hK int32
	var a2, dc, dd, de, hL, hM, g, an, hN, hO, hP, hQ, df, hR, ao, dg int32
	var dh, di, hS, hT, a3, hU, hV, dj, a4, dk, dl, dm, K, hW, hX, hY int32
	var hZ, a5, dn, h0, do, h1, h2, h3, h4, a6, dp, dq, dr, h5, h6, h7 int32
	var h8, h9, ia, h, ap, ib, ic, id, ie, ds, ig, aq, dt, du, dv, ih int32
	var ii, a7, ij, ik, dw, a8, dx, dy, dz, L, il, im, in, io, a9, dA int32
	var ip, dB, iq, ir, is, it, ba, dC, dD, dE, iu, iv, iw, ix, iy, iz int32
	var bb, dF, iA, iB, dG, bc, dH, dI, dJ, N, iC, iD, iE, iF, bd, dK int32
	var iG, dL, iH, iI, iJ, iK, be, dM, dN, dO, iL, iM, iN, iO, iP, iQ int32
	var bf, dP, iR, iS, dQ, bg, dR, dS, dT, O, iT, iU, iV, iW, bh, dU int32
	var iX, dV, iY, iZ, i0, i1, bi, dW, dX, dY, i2, i3, i4, i5, i6, i7 int32
	var i, ar, i8, i9, ja, jb, dZ, jc, as, d0, d1, d2, jd, je, bj, jf int32
	var jg, d3, bk, d4, d5, d6, P, jh, ji, jj, jk, bl, d7, jl, d8, jm int32
	var jn, jo, jp, bm, d9, ea, eb, jq, jr, js, jt, Q, ju, jv, jw, jx int32
	var bn, ec, jy, ed, jz, jA, jB, jC, bo, ee, ef, eg, R, jD, jE, jF int32
	var jG, bp, eh, jH, ei, jI, jJ, jK, jL, bq, ej, ek, el, S, jM, jN int32
	var jO, jP, br, em, jQ, en, jR, jS, jT, jU, bs, eo, ep, eq, T, jV int32
	var jW, jX, jY, bt, er, jZ, es, j0, j1, j2, j3, bu, et, eu, ev, U int32
	var j4, j5, j6, j7, bv, ew, j8, j9, ex, bw, ey, ka, ez, eA, kb, kc int32
	var kd, bx, eB, eC, eD, V, ke, kf, kg, kh, by, eE, ki, eF, kj, kk int32
	var kl, km, bz, eG, eH, eI, W, kn, ko, kp, kq, bA, eJ, kr, eK, ks int32
	var kt, ku, kv, bB, eL, eM, eN, X, kw, kx, ky, kz, bC, eO, kA, eP int32
	var kB, kC, kD, kE, bD, eQ, eR, eS, bE, eT, kF, kG, kH, bF, eU, eV int32
	var p, kI, kJ, kK, bG, bH, eW, eX, c, d, eY, x, y, z, eZ, e0 int32
	var A, B, at, e1, e2, au, e3, e4, kL, e5, kM, kN, bI, e6, av, kO int32
	var e7, e8, kP, kQ, kR, kS, kT, kU, e9, bJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fj, hG, h0, ip, iG, iX, jl, jy, jH, jQ, jZ, j8, ki, kr, kA
	j = 0
	fa = m.G0
	b = fa - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	fb = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[15])))
	if bK == j {
		goto ac
	}
	if bK == l0 {
		bJ = j
		goto i
	}
	fc = m.G1
	fd = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+100504)
	a = m.M
	bJ = -1
i:
	m.G0 = b + 272
	return bJ
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL + 1
ad:
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15]))) = l0
	Y = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[16]))) = Y
	aw = 0
	if Y != 0 {
		goto ae
	}
	c = aw
	d = 1
a:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eY == 0 {
		A = c
		B = d
		goto e
	}
	x = eY
	y = c
	z = d
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		A = y
		B = z
		goto e
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	if e0 != 0 {
		A = y
		B = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = y
	B = z
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e1 {
		goto g
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e2
	if e2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto h
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
h:
	kL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[15])))
	if e5 == 0 {
		goto af
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[16])))
	if A^1|base.B2i32(kN == 0) != 0 {
		av = e5
		goto ag
	}
	bI = m.G1
	Fn557(m, bI+13966, B, bI+1090)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[15])))
	if e6 == 0 {
		goto c
	}
	av = e6
ag:
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[15]))) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e7 {
		goto c
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e8
	if e8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[15])))
	if kU != 0 {
		goto ah
	}
	e9 = -1
ai:
	bJ = e9
	goto i
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
aj:
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17]))) = bP
	if bP == 0 {
		c = aw
		d = 1
		goto a
	}
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[18]))) = bR
	if bR == 0 {
		c = aw
		d = 1
		goto a
	}
	bS = 0
	ax = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	fg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
	fh = m.Env.PyObject_SetAttrString(m, ff, ax+79008, fg)
	a = m.M
	if !(bS <= fh) {
		c = bS
		d = 1
		goto a
	}
	fi = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(fi)))
	if ay&-65536 == 51314688 {
		goto ak
	}
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ay)>>(uint(bT)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az + 13971
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az + 43003
	bU = b + 64
	fj = m.Env.PyOS_snprintf(m, bU, int32(200), az+57353, b+bT)
	a = m.M
	bV = 1
	aA = 0
	fk = m.Env.PyErr_WarnEx(m, aA, bU, bV)
	a = m.M
	if fk < aA {
		c = aA
		d = bV
		goto a
	}
ak:
	bW = 0
	fl = m.G1
	bX = m.Env.PyTuple_New(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[19]))) = bX
	if bX == 0 {
		c = bW
		d = 1
		goto a
	}
	bY = 0
	bZ = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, bZ+104795, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[20]))) = b0
	if b0 == 0 {
		c = bY
		d = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyUnicode_FromStringAndSize(m, b2+104795, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[21]))) = b3
	if b3 == 0 {
		c = b1
		d = 1
		goto a
	}
	aB = 0
	f = m.Env.PyBytes_FromStringAndSize(m, aB, int32(2587))
	a = m.M
	if f == aB {
		c = aB
		d = 1
		goto a
	}
	C = f + 16
	b4 = 0
	b5 = b4
	aC = b4
al:
	fm = m.G1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+128080+aC))))
	q = b5
	Z = fn | 65280
	k = aC + 1
am:
	if Z&1 == 0 {
		goto an
	}
	fo = m.G1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+128080+k))))
	*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(fp)
	b6 = 1
	ab = q + b6
	ac = k + b6
ao:
	if 2587 <= uint32(ab) {
		goto ap
	}
	if Z&512 == 0 {
		b5 = ab
		aC = ac
		goto al
	}
	q = ab
	Z = int32(uint32(Z) >> 1)
	k = ac
	goto am
ap:
	if ac != 1779 {
		goto aq
	}
	aH = 0
	aI = aH
	ad = aH
	aJ = aH
ar:
	ft = m.G1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+127456+ad))))
	ca = fu & 63
	cb = 0
	ae = m.Env.PyUnicode_DecodeUTF8(m, C+aI, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == cb {
		af = ae
		goto j
	}
	if uint32(aJ) < 22 {
		af = ae
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = fv
j:
	if af != 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	c = 0
	d = 1
	goto a
an:
	b7 = k + 2
	fq = m.G1
	b8 = fq + 128080 + k
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	aD = b9 & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if b9 <= -1 {
		goto at
	}
	aE = b7
	aa = D
	aF = aD
l:
	aG = aa + 3
	if aG == 0 {
		goto au
	}
	base.MemoryCopy(m, C+q, C+(q-(aF+aa))+-3, aG)
au:
	ab = aG + q
	ac = aE
	goto ao
at:
	if !(base.I32_extend8_s(D) < 0) {
		aE = b7
		aa = D & 31
		aF = D<<2&384 + aD
		goto l
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+128080+k+2))))
	aE = k + 3
	aa = fs
	aF = D<<7&16256 + aD
	goto l
aq:
	kI = m.G1
	kJ = m.G6
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	m.Env.PyErr_SetString(m, kK, kI+56996)
	a = m.M
	bG = 0
	bH = 1
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		c = bG
		d = bH
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		c = bG
		d = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bG
	d = bH
	goto a
av:
	aK = ce
	ag = -60
aw:
	cg = m.G1
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cg+128016+ag+60))))
	ch = fx & 511
	ci = m.Env.PyBytes_FromStringAndSize(m, C+aK, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg+787092+ag+768))) = ci
	if ci != 0 {
		goto ax
	}
	aL = 0
	aM = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		c = aL
		d = aM
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		c = aL
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = aL
	d = aM
	goto a
as:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw+787092+ad+160))) = af
	ce = aI + ca
	cf = aJ + 1
	if cf != 137 {
		aI = ce
		ad = ad + 4
		aJ = cf
		goto ar
	}
	goto av
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = 160
az:
	r = 0
	s = 1
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy+787092+aN)))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		c = r
		d = s
		goto a
	}
	co = aN + 4
	if co != 768 {
		aN = co
		goto az
	}
	fB = m.G1
	cp = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[22]))) = cp
	if cp == 0 {
		c = r
		d = s
		goto a
	}
	fC = m.G1
	cq = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[23]))) = cq
	if cq == 0 {
		c = r
		d = s
		goto a
	}
	fD = m.G1
	cr = m.Env.PyLong_FromLongLong(m, int64(1048576))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[24]))) = cr
	if cr == 0 {
		c = r
		d = s
		goto a
	}
	fE = m.G1
	cs = m.Env.PyLong_FromLongLong(m, int64(134217728))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[25]))) = cs
	if cs == 0 {
		c = r
		d = s
		goto a
	}
	fF = m.G1
	ct = m.Env.PyLong_FromLongLong(m, int64(4294967296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[26]))) = ct
	if ct == 0 {
		c = r
		d = s
		goto a
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto b
	}
	fH = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cu = 1
	E = m.Env.PyTuple_Pack(m, cu, b)
	a = m.M
	if E == 0 {
		goto aA
	}
	cv = m.G1
	cw = Fn546(m, 0, cv+648800, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[27]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		cz = cw
		goto aB
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[27])))
	cz = fJ
aB:
	if cz != 0 {
		goto aD
	}
aA:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK != 0 {
		p = cu
		goto d
	}
aD:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL != 0 {
		goto b
	}
	aO = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[27])))
	cA = Fn546(m, fM, aO+648888, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[28]))) = cA
	if cA != 0 {
		goto aE
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		goto b
	}
aE:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[29])))
	if fP == 0 {
		goto aF
	}
	aP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[15])))
	fR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	fS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[31])))
	fT = m.Env.PyObject_SetAttr(m, fQ, fR, fS)
	a = m.M
	if fT < 0 {
		goto b
	}
aF:
	aQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aQ == 0 {
		goto b
	}
	fU = m.G1
	fV = m.Env.PyDict_GetItemString(m, aQ, fU+13971)
	a = m.M
	if fV != 0 {
		goto aG
	}
	cB = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[15])))
	fX = m.Env.PyDict_SetItemString(m, aQ, cB+13971, fW)
	a = m.M
	if fX < 0 {
		goto b
	}
aG:
	fY = Fn547(m)
	a = m.M
	if fY < 0 {
		goto b
	}
	fZ = Fn548(m)
	a = m.M
	if fZ < 0 {
		goto b
	}
	f0 = Fn549(m)
	a = m.M
	if f0 < 0 {
		goto b
	}
	f1 = Fn550(m)
	a = m.M
	if f1 < 0 {
		goto b
	}
	f2 = Fn551(m)
	a = m.M
	if f2 < 0 {
		goto b
	}
	cC = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	cD = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	t = Fn552(m, f4, b+64, cD)
	a = m.M
	if t != 0 {
		goto aH
	}
	c = cD
	d = 5
	goto a
ax:
	cl = ag + 4
	if cl != 0 {
		aK = aK + ch
		ag = cl
		goto aw
	}
	goto ay
d:
	c = 1
	d = p
	goto a
b:
	p = 1
	goto d
aH:
	f5 = Fn553(m, t)
	a = m.M
	if !(0 <= f5) {
		x = t
		y = 1
		z = 5
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	aR = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
	l = Fn552(m, f8, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	cH = 6
	if l == cG {
		p = cH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	cI = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[35])))
	ga = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[34])))
	aS = ga
	cJ = 1
aI:
	u = Fn554(m, l, aS)
	a = m.M
	if u == 0 {
		goto o
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[16])))
	gd = m.Env.PyDict_SetItem(m, gc, aS, u)
	a = m.M
	if gd < 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if cJ&1 != 0 {
		aS = f9
		cJ = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[37])))
	cO = 0
	n = Fn552(m, gf, cO, cO)
	a = m.M
	if n != 0 {
		goto aJ
	}
	A = 1
	B = 7
	goto e
r:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[38])))
	h = Fn561(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ap = 54
	if h == 0 {
		c = e
		d = ap
		goto a
	}
	ib = m.G12
	if h == ib {
		goto s
	}
	ic = m.G11
	if h == ic {
		goto s
	}
	id = m.G5
	if h != id {
		goto aK
	}
s:
	ie = m.G12
	aq = h
	dt = base.B2i32(h != ie)
aL:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if dt != 0 {
		goto u
	}
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[38])))
	a7 = Fn561(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	if a7 == 0 {
		c = e
		d = ap
		goto a
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[39])))
	dw = m.Env.PyObject_HasAttrWithError(m, a7, ik)
	a = m.M
	if dw == -1 {
		c = e
		d = ap
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	if dw == dz {
		goto u
	}
	L = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	im = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	io = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[41])))
	a9 = Fn560(m, L+648608, il, im, in, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	dA = 55
	if a9 == 0 {
		c = e
		d = dA
		goto a
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	dB = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[16])))
	ir = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[39])))
	is = *(*int32)(unsafe.Add(a, uint32(b)+40))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if it < 0 {
		c = e
		d = dA
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dC {
		goto w
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dD
	if dD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aM:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[37])))
	bb = Fn561(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	dF = 65
	if bb == 0 {
		c = e
		d = dF
		goto a
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[42])))
	dG = m.Env.PyObject_HasAttrWithError(m, bb, iB)
	a = m.M
	if dG == -1 {
		c = e
		d = dF
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
x:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dG == dJ {
		goto aN
	}
	N = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
	iD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	iE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	iF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	bd = Fn560(m, N+648624, iC, iD, iE, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	dK = 66
	if bd == 0 {
		c = e
		d = dK
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	dL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[16])))
	iI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[43])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iK = m.Env.PyDict_SetItem(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		c = e
		d = dK
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aO:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[37])))
	bf = Fn561(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	dP = 86
	if bf == 0 {
		c = e
		d = dP
		goto a
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[45])))
	dQ = m.Env.PyObject_HasAttrWithError(m, bf, iS)
	a = m.M
	if dQ == -1 {
		c = e
		d = dP
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	if dQ == dT {
		goto aP
	}
	O = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	iU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	iV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	iW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	bh = Fn560(m, O+648640, iT, iU, iV, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dU = 87
	if bh == 0 {
		c = e
		d = dU
		goto a
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	dV = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[16])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[46])))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i1 = m.Env.PyDict_SetItem(m, iY, iZ, i0)
	a = m.M
	if i1 < 0 {
		c = e
		d = dU
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aQ:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[48])))
	i = Fn561(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	ar = 103
	if i == 0 {
		c = e
		d = ar
		goto a
	}
	i8 = m.G12
	if i == i8 {
		goto B
	}
	i9 = m.G11
	if i == i9 {
		goto B
	}
	ja = m.G5
	if i != ja {
		goto aR
	}
B:
	jb = m.G12
	as = i
	d0 = base.B2i32(i != jb)
aS:
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d0 != 0 {
		goto D
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[48])))
	bj = Fn561(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	if bj == 0 {
		c = e
		d = ar
		goto a
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[49])))
	d3 = m.Env.PyObject_HasAttrWithError(m, bj, jg)
	a = m.M
	if d3 == -1 {
		c = e
		d = ar
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d4 {
		goto E
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d5
	if d5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	if d3 == d6 {
		goto D
	}
	P = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	ji = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	jj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	jk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	bl = Fn560(m, P+648656, jh, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	d7 = 104
	if bl == 0 {
		c = e
		d = d7
		goto a
	}
	jl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	d8 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[16])))
	jn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[50])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jp = m.Env.PyDict_SetItem(m, jm, jn, jo)
	a = m.M
	if jp < 0 {
		c = e
		d = d7
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aT:
	Q = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	jv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	jw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	bn = Fn560(m, Q+648672, ju, jv, jw, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	ec = 113
	if bn == 0 {
		c = e
		d = ec
		goto a
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	ed = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[16])))
	jA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[52])))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jC = m.Env.PyDict_SetItem(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		c = e
		d = ec
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ee = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ee {
		goto G
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef
	if ef != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	R = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	jE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	jF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	jG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	bp = Fn560(m, R+648688, jD, jE, jF, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	eh = 168
	if bp == eg {
		c = e
		d = eh
		goto a
	}
	jH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	ei = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[16])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[54])))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if jL < 0 {
		c = e
		d = eh
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ej {
		goto H
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	S = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	jN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	jO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[16])))
	jP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57])))
	br = Fn560(m, S+648704, jM, jN, jO, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	em = 179
	if br == el {
		c = e
		d = em
		goto a
	}
	jQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	en = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[16])))
	jS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[56])))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jU = m.Env.PyDict_SetItem(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		c = e
		d = em
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eq
	T = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	jW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	jX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	jY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	bt = Fn560(m, T+648720, jV, jW, jX, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	er = 190
	if bt == eq {
		c = e
		d = er
		goto a
	}
	jZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	es = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[16])))
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[58])))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j3 = m.Env.PyDict_SetItem(m, j0, j1, j2)
	a = m.M
	if j3 < 0 {
		c = e
		d = er
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
J:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	U = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	j5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	j6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	j7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	bv = Fn560(m, U+648736, j4, j5, j6, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	ew = 201
	if bv == ev {
		c = e
		d = ew
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	j9 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ex)+64)) = bw
	ey = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ey {
		ez = ex
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ey + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ez = ka
aU:
	eA = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[16])))
	kc = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[60])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, ez)
	a = m.M
	if kd < 0 {
		c = e
		d = ew
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
K:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eD
	V = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	kf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	kg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[16])))
	kh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	by = Fn560(m, V+648752, ke, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	eE = 250
	if by == eD {
		c = e
		d = eE
		goto a
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	eF = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[16])))
	kk = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[63])))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	km = m.Env.PyDict_SetItem(m, kj, kk, kl)
	a = m.M
	if km < 0 {
		c = e
		d = eE
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	W = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[65])))
	ko = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	kp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
	kq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[66])))
	bA = Fn560(m, W+648768, kn, ko, kp, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	eJ = 264
	if bA == eI {
		c = e
		d = eJ
		goto a
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	eK = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[16])))
	kt = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[65])))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if kv < 0 {
		c = e
		d = eJ
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	X = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[67])))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	ky = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	kz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[68])))
	bC = Fn560(m, X+648784, kw, kx, ky, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	eO = 284
	if bC == eN {
		c = e
		d = eO
		goto a
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	eP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[16])))
	kC = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[67])))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kE = m.Env.PyDict_SetItem(m, kB, kC, kD)
	a = m.M
	if kE < 0 {
		c = e
		d = eO
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
N:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	bE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if bE == eS {
		goto b
	}
	eT = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[16])))
	kG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[69])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, bE)
	a = m.M
	if kH < 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eU {
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eV
	if eV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	p = cH
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	cP = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[16])))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[37])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, n)
	a = m.M
	if !(0 <= gi) {
		x = n
		y = 1
		z = 7
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[70])))
	cS = 0
	o = Fn552(m, gk, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o == 0 {
		A = 1
		B = 8
		goto e
	}
	cT = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[16])))
	gm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[70])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, o)
	a = m.M
	if !(0 <= gn) {
		x = o
		y = 1
		z = 8
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn555(m, F, b+60, b+48, b+44)
	a = m.M
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[71])))
	aT = 0
	v = Fn552(m, gq, aT, aT)
	a = m.M
	if v == aT {
		goto Q
	}
	cW = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[16])))
	gs = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[71])))
	gt = m.Env.PyDict_SetItem(m, gr, gs, v)
	a = m.M
	if gt < 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	gu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn544(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	gv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn544(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	gw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn544(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
aV:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn555(m, G, b+44, b+48, b+60)
	a = m.M
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[38])))
	aV = 0
	aW = Fn552(m, gO, aV, aV)
	a = m.M
	if aW == aV {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	c1 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[16])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[38])))
	gR = m.Env.PyDict_SetItem(m, gP, gQ, aW)
	a = m.M
	if gR < 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	gS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn544(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	gT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn544(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	gU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn544(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
aW:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn555(m, I, b+60, b+48, b+44)
	a = m.M
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[48])))
	aY = 0
	w = Fn552(m, hd, aY, aY)
	a = m.M
	if w == aY {
		goto U
	}
	c6 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[16])))
	hf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[48])))
	hg = m.Env.PyDict_SetItem(m, he, hf, w)
	a = m.M
	if hg < 0 {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn544(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn544(m, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn544(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
aX:
	J = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	hD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	hE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	hF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	a1 = Fn560(m, J+648576, hC, hD, hE, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	e = 1
	da = 23
	if a1 == 0 {
		c = e
		d = da
		goto a
	}
	hG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	db = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[16])))
	hI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[72])))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if hK < 0 {
		c = e
		d = da
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[71])))
	g = Fn561(m, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	an = 42
	if g == de {
		c = e
		d = an
		goto a
	}
	hN = m.G12
	if g == hN {
		goto X
	}
	hO = m.G11
	if g == hO {
		goto X
	}
	hP = m.G5
	if g != hP {
		goto aY
	}
X:
	hQ = m.G12
	ao = g
	dg = base.B2i32(g != hQ)
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if dg != 0 {
		goto Z
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[71])))
	a3 = Fn561(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	if a3 == 0 {
		c = e
		d = an
		goto a
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[74])))
	dj = m.Env.PyObject_HasAttrWithError(m, a3, hV)
	a = m.M
	if dj == -1 {
		c = e
		d = an
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	if dj == dm {
		goto Z
	}
	K = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	hY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	hZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[76])))
	a5 = Fn560(m, K+648592, hW, hX, hY, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	dn = 43
	if a5 == 0 {
		c = e
		d = dn
		goto a
	}
	h0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	do = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[16])))
	h2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[75])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if h4 < 0 {
		c = e
		d = dn
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto r
Q:
	Fn544(m, v)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn544(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	gx = m.G3
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn556(m, F, gy)
	a = m.M
	if gz != 0 {
		goto a0
	}
	cZ = 10
a1:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn559(m, F, gE, gF, gG)
	a = m.M
	p = cZ
	goto d
a2:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn544(m, gH)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn544(m, gI)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn544(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	gK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn559(m, F, gK, gL, gM)
	a = m.M
	goto aV
a0:
	ai = m.G1
	Fn557(m, ai+13971, 10, ai+1090)
	a = m.M
	Fn558(m, F, b+56, b+52, b+40)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[71])))
	gC = m.G5
	gD = m.Env.PyDict_SetItem(m, gA, gB, gC)
	a = m.M
	if 0 <= gD {
		goto a2
	}
	cZ = 12
	goto a1
S:
	H = 0
	Fn544(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	Fn544(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	gV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn544(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	gW = m.G3
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = Fn556(m, G, gX)
	a = m.M
	if gY != 0 {
		goto a3
	}
	c4 = 14
a4:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn559(m, G, g3, g4, g5)
	a = m.M
	p = c4
	goto d
a5:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn544(m, g6)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn544(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn544(m, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn559(m, G, g9, ha, hb)
	a = m.M
	goto aW
a3:
	ak = m.G1
	Fn557(m, ak+13971, 14, ak+1090)
	a = m.M
	Fn558(m, G, b+40, b+52, b+56)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38])))
	g1 = m.G5
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if 0 <= g2 {
		goto a5
	}
	c4 = 16
	goto a4
U:
	Fn544(m, w)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	hk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn544(m, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn544(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	hm = m.G3
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn556(m, I, hn)
	a = m.M
	if ho != 0 {
		goto a6
	}
	c9 = 18
a7:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn559(m, I, ht, hu, hv)
	a = m.M
	p = c9
	goto d
a8:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn544(m, hw)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn544(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	hy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn544(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn559(m, I, hz, hA, hB)
	a = m.M
	goto aX
a6:
	am = m.G1
	Fn557(m, am+13971, 18, am+1090)
	a = m.M
	Fn558(m, I, b+56, b+52, b+40)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16])))
	hq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48])))
	hr = m.G5
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if 0 <= hs {
		goto a8
	}
	c9 = 20
	goto a7
aY:
	df = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if df < 0 {
		c = e
		d = an
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = hR
	dg = base.B2i32(df == 0)
	goto aZ
Z:
	dr = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[16])))
	h6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[75])))
	h7 = m.G5
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if 0 <= h8 {
		goto r
	}
	c = e
	d = 51
	goto a
aK:
	ds = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ds < 0 {
		c = e
		d = ap
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = ig
	dt = base.B2i32(ds == 0)
	goto aL
u:
	dE = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[16])))
	iv = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[39])))
	iw = m.G5
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if 0 <= ix {
		goto aM
	}
	c = e
	d = 62
	goto a
aN:
	dO = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[16])))
	iM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[43])))
	iN = m.G5
	iO = m.Env.PyDict_SetItem(m, iL, iM, iN)
	a = m.M
	if 0 <= iO {
		goto aO
	}
	c = e
	d = 83
	goto a
aP:
	dY = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[16])))
	i3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[46])))
	i4 = m.G5
	i5 = m.Env.PyDict_SetItem(m, i2, i3, i4)
	a = m.M
	if 0 <= i5 {
		goto aQ
	}
	c = e
	d = 100
	goto a
aR:
	dZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dZ < 0 {
		c = e
		d = ar
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = jc
	d0 = base.B2i32(dZ == 0)
	goto aS
D:
	eb = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[16])))
	jr = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[50])))
	js = m.G5
	jt = m.Env.PyDict_SetItem(m, jq, jr, js)
	a = m.M
	if 0 <= jt {
		goto aT
	}
	c = e
	d = 110
	goto a
af:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP != 0 {
		goto c
	}
	kQ = m.G1
	kR = m.G3
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	m.Env.PyErr_SetString(m, kS, kQ+13966)
	a = m.M
	goto c
ah:
	e9 = 0
	goto ai
}
func Fn2675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, cl, b, cm, Z, aa, aq, cn, co, t, Q, cp, cq, cr, R, ar int32
	var d, c, S, cs, ct, cu, as, at, cv, au, cw, av, cx, cy, u, B int32
	var aw, cz, cA, cB, ax, ay, cC, az, cD, aA, cE, cF, v, aB, cG, cH int32
	var cI, aC, aD, cJ, aE, cK, aF, cL, cM, i, aG, cN, cO, cP, cQ, aH int32
	var aI, ab, aJ, aK, cR, cS, ac, ad, aL, s, cT, aM, cU, cV, aN, cW int32
	var aO, cX, cY, h, cZ, C, c0, c1, c2, c3, aP, aQ, c4, ae, c5, c6 int32
	var c7, c8, c9, da, db, dc, aR, aS, e, aT, aU, dd, de, df, dg, aV int32
	var aW, aX, w, aY, aZ, a0, a1, af, g, a2, dh, di, dj, a3, a4, a5 int32
	var dk, ag, dl, D, a6, a7, dm, dn, do, a8, p, dp, a9, dq, ba, dr int32
	var ds, x, dt, du, ah, ai, bb, bc, bd, be, y, E, bf, bg, z, bh int32
	var bi, bj, bk, bl, bm, bn, dv, dw, dx, bo, bp, f, bq, br, bs, dy int32
	var bt, q, r, dz, aj, bu, dA, F, ak, bv, dB, A, bw, bx, by, bz int32
	var dC, dD, dE, bA, bB, dF, dG, dH, G, H, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, dI, dJ, dK, dL, bO, bP, bQ, bR, bS, al int32
	var bT, bU, am, I, dM, bV, dN, bW, dO, dP, T, bX, bY, U, bZ, b0 int32
	var b1, b2, b3, b4, an, ao, j, k, l, n, o, b5, J, K, b6, L int32
	var V, b7, b8, b9, ca, cb, cc, cd, ce, W, X, cf, N, O, cg, ch int32
	var Y, ci, cj, ck, P int32
	var dQ int64
	_, _ = cr, cu
	ap = 0
	cl = m.G0
	b = cl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	cm = m.G1
	dQ = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dQ
	if l3 == ap {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 36575
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 104795
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, S+104387, b)
	a = m.M
c:
	ck = m.G1
	Fn2460(m, ck+36539, 302, ck+2690)
	a = m.M
	P = 0
d:
	m.G0 = b + 80
	return P
v:
	if N == 0 {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		P = O
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		P = O
		goto d
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		P = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	P = O
	goto d
e:
	cf = m.G1
	Fn2460(m, cf+36539, W, cf+2690)
	a = m.M
	N = X
	O = 0
	goto v
Z:
	cv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[78])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if av == 0 {
		goto aa
	}
	cx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	u = cx
ab:
	B = 306
	if u == 0 {
		an = B
		goto i
	}
	aw = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[78])))
	cB = m.Env.PyDict_SetItem(m, c, cA, u)
	a = m.M
	if aw <= cB {
		goto ac
	}
	j = 0
	k = aw
	l = B
	n = u
	o = c
a:
	b5 = j
	J = k
	K = 0
	b6 = l
	L = n
	V = o
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	if L == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if K == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	W = b6
	X = b5
	goto e
ae:
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto Z
	}
	W = 306
	X = 0
	goto e
t:
	if l2 != 1 {
		goto Y
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	d = R
	goto m
u:
	cn = m.G1
	co = Fn2662(m, l3, l1+l2<<2, b+64, b+60, l2, Z, cn+36575)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co < 0 {
		goto ae
	}
	if l2 != 0 {
		d = t
		goto m
	}
	if t != 0 {
		d = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 36575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 104795
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, Q+104387, b+32)
	a = m.M
	goto c
X:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto u
aa:
	cy = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	u = cy
	goto ab
i:
	ao = 0
	j = ao
	k = ao
	l = an
	n = ao
	o = c
	goto a
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	cC = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[79])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aA == 0 {
		goto ah
	}
	cE = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	v = cE
ai:
	if v != 0 {
		goto aj
	}
	an = 307
	goto i
ah:
	cF = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	v = cF
	goto ai
aj:
	aB = 0
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[79])))
	cI = m.Env.PyDict_SetItem(m, c, cH, v)
	a = m.M
	if !(aB <= cI) {
		j = 0
		k = aB
		l = B
		n = v
		o = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	cJ = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[80])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aF == 0 {
		goto ak
	}
	cL = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	i = cL
al:
	aG = 0
	if i == aG {
		goto z
	}
	cN = m.G12
	if i == cN {
		goto A
	}
	cO = m.G11
	if i == cO {
		goto A
	}
	cP = m.G5
	if i != cP {
		goto am
	}
A:
	cQ = m.G12
	ab = base.B2i32(i == cQ)
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cR = m.G11
	cS = m.G12
	if ab != 0 {
		goto ao
	}
	ac = cR
ap:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		s = ad
		goto aq
	}
	aL = ad + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL
	s = aL
aq:
	if ab != 0 {
		goto ar
	}
	if 1073741823 < s {
		goto C
	}
	cT = m.G11
	aM = s + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = aM
	if aM != 0 {
		goto C
	}
	cU = m.G11
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
C:
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[80])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto as
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	h = cX
at:
	if h == 0 {
		goto z
	}
	cZ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[81])))
	c0 = m.G5
	if C != c0 {
		goto au
	}
	c1 = m.G5
	c2 = m.G12
	if h != c1 {
		goto f
	}
	e = c2
g:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dd = m.G12
	if e == dd {
		goto E
	}
	de = m.G11
	if e == de {
		goto E
	}
	df = m.G5
	if e != df {
		goto av
	}
E:
	dg = m.G12
	aX = base.B2i32(e == dg)
aw:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX != 0 {
		goto ax
	}
	if 1073741823 < w {
		goto F
	}
	aY = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		g = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	g = a1
b:
	a2 = 0
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[80])))
	dj = m.Env.PyDict_SetItem(m, c, di, g)
	a = m.M
	if a2 <= dj {
		goto ay
	}
	j = 0
	k = a2
	l = B
	n = g
	o = c
	goto a
ak:
	cM = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	i = cM
	goto al
G:
	j = aG
	k = b4
	l = 308
	n = 0
	o = c
	goto a
z:
	b4 = 0
	goto G
H:
	b3 = 0
	b5 = b3
	J = b1
	K = b2
	b6 = 308
	L = b3
	V = c
	goto ad
am:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aI < aH {
		b1 = i
		b2 = aH
		goto H
	}
	ab = aI
	goto an
ao:
	ac = cS
	goto ap
I:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = af
	goto b
f:
	aS = m.Env.PyObject_RichCompare(m, h, C, int32(2))
	a = m.M
	if aS == 0 {
		b4 = h
		goto G
	}
	e = aS
	goto g
au:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c5 = m.G23
	if ae == c5 {
		goto f
	}
	c6 = m.G24
	if ae != c6 {
		goto az
	}
	c7 = m.G12
	if h == C {
		e = c7
		goto g
	}
	goto f
ar:
	c3 = m.G12
	if 1073741823 < s {
		g = c3
		goto b
	}
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(aP))) = s + 1
	if s == 1073741823 {
		g = aP
		goto b
	}
	aQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s
	if s != 0 {
		g = aQ
		goto b
	}
	c4 = m.G12
	af = c4
	goto I
as:
	cY = m.Env.PyObject_GetAttr(m, d, aN)
	a = m.M
	h = cY
	goto at
az:
	c8 = m.G25
	if ae != c8 {
		goto f
	}
	c9 = m.G12
	if h == C {
		e = c9
		goto g
	}
	da = m.G11
	db = m.G12
	dc = m.Env.PyUnicode_Equal(m, h, C)
	a = m.M
	if dc != 0 {
		goto aA
	}
	aR = da
aB:
	e = aR
	goto g
aA:
	aR = db
	goto aB
av:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aW < aV {
		b1 = aV
		b2 = e
		goto H
	}
	aX = aW
	goto aw
ax:
	if 1073741823 < w {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		g = e
		goto b
	}
	af = e
	goto I
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a5 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[82])))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ag, dl)
	a = m.M
	if D == 0 {
		goto aC
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		p = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	p = D
K:
	dp = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[84])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if ba == 0 {
		goto aD
	}
	dr = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	x = dr
aE:
	if x == 0 {
		bZ = p
		goto aF
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	du = m.G22
	if dt == du {
		goto aG
	}
	y = 0
	E = p
	bf = b + 68
	bg = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = Fn2447(m, E, bf, bg)
	a = m.M
	if y == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto L
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	if z != 0 {
		goto aI
	}
	bZ = 0
aF:
	b0 = 0
	j = b0
	k = bZ
	l = 309
	n = b0
	o = c
	goto a
N:
	an = 309
	goto i
aC:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aJ
	}
	dm = m.G17
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, a7, dn)
	a = m.M
	if do == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	a8 = Fn2463(m, ag)
	a = m.M
	if a8 == 0 {
		goto N
	}
	p = a8
	goto K
aD:
	ds = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	x = ds
	goto aE
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	y = ai
	E = ah
	bf = b + 64
	bg = 2
	goto aH
aI:
	bn = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[84])))
	dx = m.Env.PyDict_SetItem(m, c, dw, z)
	a = m.M
	if !(bn <= dx) {
		j = 0
		k = bn
		l = B
		n = z
		o = c
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto P
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		W = 311
		X = c
		goto e
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = m.Env.PyDict_Size(m, c)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
aM:
	dy = m.Env.PyDict_Size(m, c)
	a = m.M
	if br != dy {
		bA = 0
		bB = bq
		goto aN
	}
	bt = 0
	q = bt
	r = bt
aO:
	dz = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if dz == 0 {
		goto aP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		F = aj
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
	dA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = dA
aQ:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		A = ak
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = dB
aR:
	if q == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	dC = m.G5
	if A == dC {
		goto aS
	}
	dD = m.Env.PyDict_SetItem(m, f, F, A)
	a = m.M
	if dD != 0 {
		G = F
		H = A
		goto aT
	}
aS:
	dE = m.Env.PyDict_Size(m, c)
	a = m.M
	if br == dE {
		q = F
		r = A
		goto aO
	}
	bA = F
	bB = A
aN:
	dF = m.G1
	dG = m.G6
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+38454)
	a = m.M
	G = bA
	H = bB
aT:
	if G == 0 {
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	bE = 311
	bF = 0
	if H != 0 {
		goto aU
	}
Q:
	j = c
	k = bF
	l = bE
	n = c
	o = f
	goto a
R:
	if bR == 0 {
		goto aV
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS < 1073741824 {
		bU = bS
		am = f
		goto S
	}
	I = f
T:
	dM = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[85])))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bW == 0 {
		goto aW
	}
	dO = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, d, bV)
	a = m.M
	T = dO
aX:
	bX = 312
	bY = 0
	if T != 0 {
		goto aY
	}
	j = f
	k = bY
	l = bX
	n = 0
	o = I
	goto a
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	j = c
	k = bF
	l = bE
	n = c
	o = f
	goto a
aP:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto U
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if q == 0 {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto r
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	dI = m.G12
	if f == dI {
		goto W
	}
	dJ = m.G11
	if f == dJ {
		goto W
	}
	dK = m.G5
	if f != dK {
		goto aZ
	}
W:
	dL = m.G12
	bR = base.B2i32(f == dL)
	goto R
aZ:
	bO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bO {
		bR = bO
		goto R
	}
	W = 312
	X = f
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(am))) = bU + 1
	I = am
	goto T
aV:
	al = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		I = al
		goto T
	}
	bU = bT
	am = al
	goto S
aW:
	dP = m.Env.PyObject_GetAttr(m, d, bV)
	a = m.M
	T = dP
	goto aX
aY:
	U = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if U == 0 {
		j = f
		k = bY
		l = bX
		n = T
		o = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = I
	N = f
	O = U
	goto v
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hT, b, dj, hU, bv, dk, bM, dl, bN, dm, hV, hW, bO, dn, bP, do int32
	var bw, hX, hY, hZ, h0, h1, dp, bQ, bR, dq, h2, dr, ds, bS, am, an int32
	var h3, h4, h5, h6, dt, du, bx, bT, dv, h7, dw, dx, aI, h8, h9, dy int32
	var dz, dA, dB, dC, o, dD, by, ia, ib, ic, id, L, bU, bV, dE, dF int32
	var ie, dG, ig, v, aJ, c, aK, dH, dI, d, dJ, ih, bW, ii, aL, dK int32
	var dL, ij, ik, il, dM, N, dN, ao, im, in, io, dO, dP, dQ, ip, bX int32
	var iq, aM, dR, dS, ir, is, it, dT, O, dU, iu, iv, iw, dV, dW, dX int32
	var ix, bY, iy, aN, dY, dZ, iz, iA, iB, d0, P, d1, iC, iD, iE, d2 int32
	var d3, d4, iF, bZ, iG, aO, d5, d6, iH, iI, iJ, d7, Q, d8, iK, iL int32
	var iM, d9, ea, eb, iN, b0, iO, aP, ec, ed, iP, iQ, iR, ee, R, ef int32
	var iS, iT, iU, eg, eh, ei, iV, b1, iW, aQ, ej, ek, iX, iY, iZ, el int32
	var S, em, i0, i1, i2, en, eo, r, ep, eq, er, i3, i4, i5, es, et int32
	var i6, i7, i8, eu, ev, i9, ja, jb, ew, aR, jc, jd, je, jf, p, aS int32
	var jg, jh, A, ji, ex, jj, ey, jk, jl, e, b2, ez, eA, eB, bz, jm int32
	var jn, B, jo, eC, jp, eD, jq, jr, w, T, eE, eF, js, aT, aU, jt int32
	var ju, b3, b4, eG, eH, eI, eJ, b5, eK, aV, eL, f, eM, eN, eO, eP int32
	var b6, ap, jv, jw, C, jx, eQ, jy, eR, jz, jA, g, b7, b8, b9, ca int32
	var cb, eS, eT, eU, jB, jC, D, jD, eV, jE, eW, jF, jG, s, aq, eX int32
	var eY, jH, jI, E, jJ, eZ, jK, e0, jL, jM, x, cc, e1, e2, jN, jO int32
	var cd, ce, e3, e4, e5, e6, e7, aW, cf, e8, aX, e9, fa, fb, jP, jQ int32
	var cg, ch, fc, fd, fe, ff, ci, fg, fh, aY, jR, F, fi, fj, fk, fl int32
	var bA, jS, jT, G, jU, fm, jV, fn, jW, jX, y, aZ, fo, fp, jY, jZ int32
	var cj, ck, fq, fr, fs, ft, cl, a0, fu, fv, j0, ar, fw, fx, j1, j2 int32
	var cm, cn, fy, fz, fA, fB, bB, as, fC, fD, j3, U, fE, n, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, bC, fN, fO, fP, fQ, co, fR, j4, j5, H int32
	var fS, j6, fT, j7, fU, j8, j9, z, cp, fV, fW, ka, kb, cq, cr, fX int32
	var fY, fZ, f0, f1, at, f2, bD, kc, f3, kd, V, f4, t, f5, f6, f7 int32
	var f8, f9, ga, gb, cs, ct, cu, cv, cw, cx, cy, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, cz, bE, u, cA, cB, a1, ke, kf, kg, kh, cC int32
	var W, ki, gm, kj, kk, kl, gn, gp, km, kn, cD, cE, gq, gr, gs, gt int32
	var a2, X, gu, gv, ko, Y, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, I, cF, cG, gL, gM, gN, gO, gP, cH, cI, cJ int32
	var cK, cL, cM, gQ, gR, cN, a3, a4, a5, a6, a7, a8, gS, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, gT, gU, au, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var cW, g3, g4, g5, g6, g7, g8, g9, h, i, j, k, l, a9, cX, ba int32
	var bF, cY, cZ, c0, c1, c2, c3, c4, ha, hb, hc, hd, q, av, aw, ax int32
	var ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, he, hf, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, hg, hh, bo, Z, aa, ab, bp, bG, ac int32
	var ad, ae, af, ag, ah, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, di, bq, br, bs, hB, hC, ai, aj int32
	var ak, hD, hE, hF, hG, al, K, hH, hI, bH, hJ, hK, bI, hL, hM, bt int32
	var bJ, kp, kq, kr, bK, hN, hO, bL, hP, hQ, hR, bu int32
	var ks, hS int64
	_, _, _ = hZ, h8, kr
	hT = m.G0
	b = hT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dj = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hU
	ks = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ks
	if l3 == 0 {
		goto F
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto e
	}
	if bv == 0 {
		goto F
	}
	dk = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto G
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 63913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw + 21106
	hX = m.G13
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_Format(m, hY, bw+104387, b)
	a = m.M
f:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bL == 0 {
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hP {
		goto k
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hQ
	if hQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
k:
	hR = m.G1
	Fn2460(m, hR+63862, 638, hR+2690)
	a = m.M
	bu = 0
g:
	m.G0 = b + 96
	return bu
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bK == 0 {
		goto f
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hN {
		goto f
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hO
	if hO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 63913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 21106
	kp = m.G13
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, bJ+104387, b+32)
	a = m.M
	goto e
a3:
	bt = am + 2
	goto c
a4:
	bt = am + 3
	goto c
h:
	du = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[88])))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[89])))
	if dv < 1 {
		goto H
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if h7 != 16 {
		goto H
	}
	dw = m.G1
	dx = dv + -1
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[89]))) = dx
	aI = *(*int32)(unsafe.Add(a, uint32(dw+805924+dx<<2)+uint32(_consts[90])))
	hS = 0
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = hS
	*(*int64)(unsafe.Add(a, uint32(aI))) = hS
	h8 = m.Env.PyObject_Init(m, aI, bx)
	a = m.M
	m.Env.PyObject_GC_Track(m, aI)
	a = m.M
	o = aI
a5:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bT
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dD {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dD + 1
a6:
	by = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[93])))
	id = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[94])))
	L = Fn2439(m, ic, b+64, 2, id, 1)
	a = m.M
	if L != 0 {
		goto a7
	}
	bU = o
	bV = 639
I:
	dE = m.G1
	Fn2460(m, dE+63862, bV, dE+2690)
	a = m.M
	al = bU
	K = 0
i:
	hH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hH {
		goto J
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hI
	if hI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == 0 {
		goto l
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hJ {
		goto l
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hK
	if hK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
l:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI == 0 {
		bu = K
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hL {
		bu = K
		goto g
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hM
	if hM != 0 {
		bu = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bu = K
	goto g
K:
	dp = (2 - l2) & 3
	if dp == 0 {
		bS = l2
		goto a8
	}
	bQ = l2
	bR = b + 56 + l2<<2
	dq = dp
a9:
	h2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if h2 == 0 {
		bt = bQ
		goto c
	}
	dr = bQ + 1
	ds = dq + -1
	if ds != 0 {
		bQ = dr
		bR = bR + 4
		dq = ds
		goto a9
	}
	bS = dr
a8:
	if uint32(l2+1) < 3 {
		goto h
	}
	am = bS
	an = b + 56 + bS<<2
ba:
	h3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if h3 == 0 {
		bt = am
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if h4 != 0 {
		goto bb
	}
	bt = am + 1
	goto c
a0:
	h0 = m.G1
	h1 = Fn2662(m, l3, dk, b+64, b+56, l2, bv, h0+63913)
	a = m.M
	if h1 < 0 {
		goto e
	}
	goto K
F:
	if l2 != 2 {
		goto a2
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dn + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < do {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = do + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	goto h
G:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dm {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dm + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	hV = m.G1
	hW = Fn2662(m, l3, dk, b+64, b+56, l2, bv, hV+63913)
	a = m.M
	if hW < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto K
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dl {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dl + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	goto G
bb:
	h5 = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if h5 == 0 {
		goto a3
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if h6 == 0 {
		goto a4
	}
	dt = am + 4
	if dt != 2 {
		am = dt
		an = an + 16
		goto ba
	}
	goto h
a7:
	dF = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[92])))
	dG = 0
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[91])))
	v = Fn2440(m, L, ig)
	a = m.M
	if v == dG {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	if aJ == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	c = Fn2440(m, L, ie)
	a = m.M
	if c == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
	if aK == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	dH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dH {
		goto M
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dI
	if dI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bg
	}
	cF = 0
	cG = 642
N:
	gL = m.G1
	Fn2460(m, gL+63862, cG, gL+2690)
	a = m.M
	bq = cF
	br = 0
	bs = c
O:
	hB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hB {
		ai = bq
		aj = br
		ak = bs
		goto o
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hC
	if hC != 0 {
		ai = bq
		aj = br
		ak = bs
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ai = bq
	aj = br
	ak = bs
o:
	if ak == 0 {
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hD {
		goto p
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hE
	if hE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	if ai == 0 {
		al = o
		K = aj
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hF {
		al = o
		K = aj
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hG
	if hG != 0 {
		al = o
		K = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	al = o
	K = aj
	goto i
H:
	h9 = *(*int32)(unsafe.Add(a, uint32(bx)+152))
	dy = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, bx, 0)
	a = m.M
	if dy != 0 {
		o = dy
		goto a5
	}
	dz = 638
	dA = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < dB {
		bU = dA
		bV = dz
		goto I
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB + 1
	bU = dC
	bV = dz
	goto I
j:
	if ac == 0 {
		goto q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hi {
		goto q
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hj
	if hj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if Z == 0 {
		goto r
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto r
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if af == 0 {
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hm {
		goto s
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hn
	if hn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	if ad == 0 {
		goto t
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ho {
		goto t
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hp
	if hp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hq {
		goto u
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hr
	if hr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hs {
		goto v
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ht
	if ht != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto w
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hw {
		goto x
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hx
	if hx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ah == 0 {
		goto y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hy {
		goto y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hz
	if hz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	hA = m.G1
	Fn2460(m, hA+63862, bG, hA+2690)
	a = m.M
	di = 0
	if v == di {
		ai = bo
		aj = di
		ak = bp
		goto o
	}
	bq = bo
	br = di
	bs = bp
	goto O
z:
	hg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hg {
		bo = bb
		Z = bc
		aa = bd
		ab = be
		bp = bf
		bG = bg
		ac = bi
		ad = bj
		ae = bk
		af = bl
		ag = bm
		ah = bn
		goto j
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hh
	if hh != 0 {
		bo = bb
		Z = bc
		aa = bd
		ab = be
		bp = bf
		bG = bg
		ac = bi
		ad = bj
		ae = bk
		af = bl
		ag = bm
		ah = bn
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bo = bb
	Z = bc
	aa = bd
	ab = be
	bp = bf
	bG = bg
	ac = bi
	ad = bj
	ae = bk
	af = bl
	ag = bm
	ah = bn
	goto j
P:
	if db == 0 {
		bo = c5
		Z = c6
		aa = c7
		ab = c8
		bp = c9
		bG = da
		ac = dc
		ad = dd
		ae = de
		af = df
		ag = dg
		ah = dh
		goto j
	}
	bb = c5
	bc = c6
	bd = c7
	be = c8
	bf = c9
	bg = da
	bh = db
	bi = dc
	bj = dd
	bk = de
	bl = df
	bm = dg
	bn = dh
	goto z
b:
	he = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < he {
		goto Q
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hf
	if hf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	c5 = av
	c6 = aw
	c7 = aH
	c8 = aE
	c9 = ax
	da = ay
	db = az
	dc = aA
	dd = aB
	de = aF
	df = aC
	dg = aG
	dh = aD
	goto P
R:
	ha = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ha {
		goto S
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hb
	if hb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
S:
	if ba == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	q = 0
	if c0 == q {
		c5 = cX
		c6 = q
		c7 = q
		c8 = q
		c9 = cY
		da = cZ
		db = c1
		dc = c2
		dd = c3
		de = q
		df = c4
		dg = q
		dh = q
		goto P
	}
	av = cX
	aw = q
	ax = cY
	ay = cZ
	J = c0
	az = c1
	aA = c2
	aB = c3
	aC = c4
	aD = q
	aE = q
	aF = q
	aG = q
	aH = q
	goto b
a:
	a9 = 0
	cX = h
	ba = i
	bF = j
	cY = k
	cZ = l
	c0 = a9
	c1 = a9
	c2 = a9
	c3 = a9
	c4 = a9
	goto R
L:
	g9 = 0
	h = dG
	i = g9
	j = L
	k = g9
	l = 639
	goto a
T:
	g8 = 0
	h = g8
	i = g8
	j = d
	k = c
	l = 642
	goto a
U:
	g7 = 0
	h = g7
	i = g7
	j = d
	k = c
	l = 643
	goto a
V:
	g6 = 0
	h = g6
	i = g6
	j = d
	k = c
	l = 644
	goto a
W:
	g5 = 0
	h = g5
	i = g5
	j = d
	k = c
	l = 645
	goto a
X:
	g4 = 0
	h = g4
	i = g4
	j = d
	k = c
	l = 646
	goto a
Y:
	g3 = 0
	h = g3
	i = g3
	j = d
	k = c
	l = 647
	goto a
B:
	h = cW
	i = 0
	j = r
	k = c
	l = eq
	goto a
Z:
	g2 = 0
	bb = p
	bc = g2
	bd = gV
	be = gW
	bf = c
	bg = eB
	bh = e
	bi = g2
	bj = gX
	bk = gY
	bl = gZ
	bm = g0
	bn = g1
	goto z
aa:
	au = 0
	gV = au
	gW = au
	gX = gU
	gY = au
	gZ = au
	g0 = au
	g1 = au
	goto Z
C:
	gT = 0
	av = p
	aw = cO
	ax = c
	ay = cP
	J = f
	az = e
	aA = cQ
	aB = cR
	aC = cS
	aD = cT
	aE = gT
	aF = cU
	aG = cV
	aH = gT
	goto b
d:
	gS = 0
	cO = a3
	cP = a4
	cQ = a5
	cR = a6
	cS = a7
	cT = a8
	cU = gS
	cV = gS
	goto C
ab:
	cN = 0
	a3 = gR
	a4 = 662
	a5 = cN
	a6 = g
	a7 = cN
	a8 = cN
	goto d
D:
	gQ = 0
	cO = cH
	cP = cI
	cQ = cJ
	cR = cK
	cS = cL
	cT = gQ
	cU = cM
	cV = gQ
	goto C
ac:
	cH = gO
	cI = 662
	cJ = gP
	cK = g
	cL = 0
	cM = s
	goto D
ad:
	gN = 0
	a3 = gM
	a4 = 663
	a5 = F
	a6 = g
	a7 = gN
	a8 = gN
	goto d
bg:
	dJ = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[82])))
	bW = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[95])))
	ii = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, ih, bW, ii)
	a = m.M
	if aL == 0 {
		goto bh
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dK {
		N = aL
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dK + 1
	N = aL
ae:
	dN = 0
	ao = 642
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[96])))
	io = m.Env.PyDict_SetItem(m, d, N, in)
	a = m.M
	if io < dN {
		h = dN
		i = N
		j = d
		k = c
		l = ao
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	dQ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[82])))
	bX = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[97])))
	iq = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bX, iq)
	a = m.M
	if aM == 0 {
		goto bi
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dR {
		O = aM
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dR + 1
	O = aM
ag:
	dU = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[98])))
	iw = m.Env.PyDict_SetItem(m, d, O, iv)
	a = m.M
	if iw < dU {
		h = dU
		i = O
		j = d
		k = c
		l = ao
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ah:
	dX = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[82])))
	bY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[99])))
	iy = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ix, bY, iy)
	a = m.M
	if aN == 0 {
		goto bj
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		P = aN
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dY + 1
	P = aN
ai:
	d1 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[100])))
	iE = m.Env.PyDict_SetItem(m, d, P, iD)
	a = m.M
	if iE < d1 {
		h = d1
		i = P
		j = d
		k = c
		l = ao
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto aj
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	d4 = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[82])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[101])))
	iG = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, iF, bZ, iG)
	a = m.M
	if aO == 0 {
		goto bk
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		Q = aO
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5 + 1
	Q = aO
ak:
	d8 = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[102])))
	iM = m.Env.PyDict_SetItem(m, d, Q, iL)
	a = m.M
	if iM < d8 {
		h = d8
		i = Q
		j = d
		k = c
		l = ao
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d9 {
		goto al
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea
	if ea != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	eb = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[82])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[103])))
	iO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iN, b0, iO)
	a = m.M
	if aP == 0 {
		goto bl
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		R = aP
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
	R = aP
am:
	ef = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[104])))
	iU = m.Env.PyDict_SetItem(m, d, R, iT)
	a = m.M
	if iU < ef {
		h = ef
		i = R
		j = d
		k = c
		l = ao
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	ei = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[82])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[105])))
	iW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iV, b1, iW)
	a = m.M
	if aQ == 0 {
		goto bm
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		S = aQ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ej + 1
	S = aQ
ao:
	em = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[106])))
	i2 = m.Env.PyDict_SetItem(m, d, S, i1)
	a = m.M
	if i2 < em {
		h = em
		i = S
		j = d
		k = c
		l = ao
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto bn
	}
	cF = 0
	cG = 650
	goto N
bh:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bo
	}
	ij = m.G17
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, dL, ik)
	a = m.M
	if il == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dM = Fn2463(m, bW)
	a = m.M
	if dM == 0 {
		goto T
	}
	N = dM
	goto ae
bi:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bp
	}
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, dS, is)
	a = m.M
	if it == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	dT = Fn2463(m, bX)
	a = m.M
	if dT == 0 {
		goto U
	}
	O = dT
	goto ag
bj:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bq
	}
	iz = m.G17
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, dZ, iA)
	a = m.M
	if iB == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	d0 = Fn2463(m, bY)
	a = m.M
	if d0 == 0 {
		goto V
	}
	P = d0
	goto ai
bk:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto br
	}
	iH = m.G17
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, d6, iI)
	a = m.M
	if iJ == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	d7 = Fn2463(m, bZ)
	a = m.M
	if d7 == 0 {
		goto W
	}
	Q = d7
	goto ak
bl:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bs
	}
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, ed, iQ)
	a = m.M
	if iR == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ee = Fn2463(m, b0)
	a = m.M
	if ee == 0 {
		goto X
	}
	R = ee
	goto am
bm:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto bt
	}
	iX = m.G17
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_GivenExceptionMatches(m, ek, iY)
	a = m.M
	if iZ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	el = Fn2463(m, b1)
	a = m.M
	if el == 0 {
		goto Y
	}
	S = el
	goto ao
bn:
	ep = 0
	eq = 650
	er = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[107])))
	i4 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[108])))
	i5 = m.Env.PyDict_SetItem(m, r, i3, i4)
	a = m.M
	if i5 < ep {
		cW = ep
		goto B
	}
	es = 0
	et = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[109])))
	i7 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[110])))
	i8 = m.Env.PyDict_SetItem(m, r, i6, i7)
	a = m.M
	if i8 < es {
		cW = es
		goto B
	}
	eu = 0
	ev = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[111])))
	ja = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[112])))
	jb = m.Env.PyDict_SetItem(m, r, i9, ja)
	a = m.M
	if jb < eu {
		cW = eu
		goto B
	}
	ew = 0
	aR = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[113])))
	jd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[114])))
	je = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82])))
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[115])))
	p = Fn2448(m, aR+682240, ew, jc, o, jd, je, jf)
	a = m.M
	if p == 0 {
		h = 0
		i = ew
		j = r
		k = c
		l = eq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS + 1
	if aS == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[116])))
	A = Fn2441(m, jh)
	a = m.M
	if A == 0 {
		goto aq
	}
	ji = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[117])))
	jj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if ey == 0 {
		goto bu
	}
	jk = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, A, ex)
	a = m.M
	e = jk
bv:
	if e != 0 {
		goto bw
	}
	b2 = 0
	b7 = b2
	b8 = 659
	b9 = A
	ca = b2
	cb = b2
ar:
	eS = 0
	cs = b7
	ct = b8
	cu = b9
	cv = ca
	cw = cb
	cx = eS
	cy = eS
as:
	gc = 0
	gd = cs
	ge = ct
	gf = cu
	gg = cv
	gh = cw
	gi = cx
	gj = cy
	gk = gc
	gl = gc
bx:
	cz = 0
	av = p
	aw = gd
	ax = c
	ay = ge
	J = gf
	az = gg
	aA = gh
	aB = cz
	aC = gi
	aD = gj
	aE = cz
	aF = gk
	aG = gl
	aH = cz
	goto b
aq:
	cF = p
	cG = 659
	goto N
bu:
	jl = m.Env.PyObject_GetAttr(m, A, ex)
	a = m.M
	e = jl
	goto bv
by:
	bE = 667
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto bz
	}
	cA = 0
	a3 = cA
	a4 = bE
	a5 = cA
	a6 = t
	a7 = n
	a8 = cA
	goto d
bA:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[116])))
	D = Fn2441(m, jC)
	a = m.M
	if D == 0 {
		gR = ap
		goto ab
	}
	jD = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[118])))
	jE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eW == 0 {
		goto bB
	}
	jF = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, D, eV)
	a = m.M
	s = jF
bC:
	if s != 0 {
		goto bD
	}
	aq = 0
	av = p
	aw = ap
	ax = c
	ay = 662
	J = f
	az = e
	aA = aq
	aB = g
	aC = aq
	aD = aq
	aE = D
	aF = aq
	aG = aq
	aH = aq
	goto b
bw:
	ez = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ez {
		goto au
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eA
	if eA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	eB = 660
	bz = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[116])))
	B = Fn2441(m, jn)
	a = m.M
	if B == bz {
		gU = bz
		goto aa
	}
	jo = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[119])))
	jp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eD == 0 {
		goto bE
	}
	jq = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, B, eC)
	a = m.M
	w = jq
bF:
	if w != 0 {
		goto bG
	}
	T = 0
	bb = p
	bc = B
	bd = T
	be = T
	bf = c
	bg = eB
	bh = e
	bi = T
	bj = bz
	bk = T
	bl = T
	bm = T
	bn = T
	goto z
bE:
	jr = m.Env.PyObject_GetAttr(m, B, eC)
	a = m.M
	w = jr
	goto bF
bG:
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eE {
		goto av
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eF
	if eF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	js = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = Fn2444(m, v, js)
	a = m.M
	if aT == 0 {
		aU = 0
		gV = aU
		gW = aU
		gX = bz
		gY = aU
		gZ = w
		g0 = aU
		g1 = aU
		goto Z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ju = m.G22
	if jt == ju {
		goto bH
	}
	b5 = 0
	eK = b + 68
	aV = w
	eL = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	f = Fn2447(m, aV, eK, eL)
	a = m.M
	Fn2410(m, b5)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto aw
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aw:
	eO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eO {
		goto ax
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eP
	if eP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	if f != 0 {
		goto bJ
	}
	gU = 0
	goto aa
bH:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eG {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eG + 1
bK:
	eH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eH {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eH + 1
bL:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto ay
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	b5 = b4
	eK = b + 64
	aV = b3
	eL = 2
	goto bI
bJ:
	b6 = 661
	ap = 0
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[116])))
	C = Fn2441(m, jw)
	a = m.M
	if C == 0 {
		b7 = ap
		b8 = b6
		b9 = f
		ca = e
		cb = 0
		goto ar
	}
	jx = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[120])))
	jy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if eR == 0 {
		goto bM
	}
	jz = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, C, eQ)
	a = m.M
	g = jz
bN:
	if g != 0 {
		goto bA
	}
	b7 = ap
	b8 = b6
	b9 = f
	ca = e
	cb = C
	goto ar
bM:
	jA = m.Env.PyObject_GetAttr(m, C, eQ)
	a = m.M
	g = jA
	goto bN
bB:
	jG = m.Env.PyObject_GetAttr(m, D, eV)
	a = m.M
	s = jG
	goto bC
bD:
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[116])))
	E = Fn2441(m, jI)
	a = m.M
	if E == 0 {
		gO = ap
		gP = 0
		goto ac
	}
	jJ = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[121])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if e0 == 0 {
		goto bO
	}
	jL = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, E, eZ)
	a = m.M
	x = jL
bP:
	if x != 0 {
		goto bQ
	}
	cc = 0
	cO = ap
	cP = 662
	cQ = cc
	cR = g
	cS = cc
	cT = cc
	cU = s
	cV = E
	goto C
bO:
	jM = m.Env.PyObject_GetAttr(m, E, eZ)
	a = m.M
	x = jM
	goto bP
bQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e1 {
		goto aA
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e2
	if e2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	jN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jO = m.G22
	if jN == jO {
		goto bR
	}
	e7 = b + 68
	aW = x
	cf = 0
	e8 = -2147483648
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	aX = Fn2447(m, aW, e7, e8)
	a = m.M
	Fn2410(m, cf)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	if aX != 0 {
		goto bT
	}
	fb = 0
	gO = fb
	gP = fb
	goto ac
bR:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < e3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = e3 + 1
bU:
	e4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < e4 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = e4 + 1
bV:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aC
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	e7 = b + 64
	aW = cd
	cf = ce
	e8 = 1
	goto bS
bT:
	jP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jQ = m.G22
	if jP == jQ {
		goto bW
	}
	ci = 0
	fg = b + 68
	fh = -2147483646
	aY = s
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	jR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	F = Fn2447(m, aY, fg, fh)
	a = m.M
	Fn2410(m, ci)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fi {
		goto aD
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fj
	if fj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fk {
		goto aE
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fl
	if fl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	bA = 0
	if F == bA {
		gR = bA
		goto ab
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[116])))
	G = Fn2441(m, jT)
	a = m.M
	if G == 0 {
		gM = bA
		goto ad
	}
	jU = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[122])))
	jV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if fn == 0 {
		goto bY
	}
	jW = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, G, fm)
	a = m.M
	y = jW
bZ:
	if y != 0 {
		goto b0
	}
	aZ = 0
	av = p
	aw = bA
	ax = c
	ay = 663
	J = f
	az = e
	aA = F
	aB = g
	aC = aZ
	aD = aZ
	aE = aZ
	aF = aZ
	aG = aZ
	aH = G
	goto b
bW:
	cg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fc {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fc + 1
b1:
	fd = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fd {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fd + 1
b2:
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto aF
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	ci = ch
	fg = b + 64
	fh = 3
	aY = cg
	goto bX
bY:
	jX = m.Env.PyObject_GetAttr(m, G, fm)
	a = m.M
	y = jX
	goto bZ
b0:
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto aG
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fp
	if fp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	jY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jZ = m.G22
	if jY == jZ {
		goto b3
	}
	cl = 0
	a0 = y
	fu = b + 68
	fv = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j0
	ar = Fn2447(m, a0, fu, fv)
	a = m.M
	Fn2410(m, cl)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto aH
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aH:
	if ar != 0 {
		goto b5
	}
	gM = 0
	goto ad
b3:
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fq {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fq + 1
b6:
	fr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fr {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fr + 1
b7:
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		goto aI
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	cl = ck
	a0 = cj
	fu = b + 64
	fv = 2
	goto b4
b5:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j2 = m.G22
	if j1 == j2 {
		goto b8
	}
	bB = 0
	as = g
	fC = b + 68
	fD = -2147483648
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	j3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[123])))
	if U == 0 {
		fN = bB
		fO = F
		fP = as
		fQ = ar
		goto ca
	}
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fE + 1
cb:
	n = m.Env.PyObject_Vectorcall(m, as, fC, fD, U)
	a = m.M
	Fn2410(m, bB)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	fH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fH {
		goto aK
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fI
	if fI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aK:
	fJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fJ {
		goto aL
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fK
	if fK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aL:
	fL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fL {
		goto aM
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fM
	if fM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	if n != 0 {
		goto cc
	}
	bC = 0
	fN = bC
	fO = bC
	fP = bC
	fQ = bC
ca:
	cH = fN
	cI = b6
	cJ = fO
	cK = fP
	cL = 0
	cM = fQ
	goto D
b8:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fy {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fy + 1
cd:
	fz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fz {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fz + 1
ce:
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	bB = cn
	as = cm
	fC = b + 64
	fD = 1
	goto b9
cc:
	co = 665
	fR = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[116])))
	H = Fn2441(m, j5)
	a = m.M
	if H == 0 {
		fS = 0
		cs = fR
		ct = co
		cu = f
		cv = e
		cw = fS
		cx = n
		cy = fS
		goto as
	}
	j6 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[124])))
	j7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if fU == 0 {
		goto cf
	}
	j8 = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, H, fT)
	a = m.M
	z = j8
cg:
	if z != 0 {
		goto ch
	}
	cp = 0
	gd = fR
	ge = co
	gf = f
	gg = e
	gh = cp
	gi = n
	gj = cp
	gk = H
	gl = cp
	goto bx
cf:
	j9 = m.Env.PyObject_GetAttr(m, H, fT)
	a = m.M
	z = j9
	goto cg
ch:
	fV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fV {
		goto aO
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aO:
	ka = *(*int32)(unsafe.Add(a, uint32(z)+4))
	kb = m.G22
	if ka == kb {
		goto ci
	}
	f1 = b + 64 | 4
	at = z
	f2 = -2147483647
	bD = 0
cj:
	kc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	f3 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kd
	V = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[126])))
	if V == 0 {
		ga = at
		gb = bD
		goto ck
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f4 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = f4 + 1
cl:
	t = m.Env.PyObject_Vectorcall(m, at, f1, f2, V)
	a = m.M
	Fn2410(m, bD)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f5 {
		goto aP
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f6
	if f6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		goto aQ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aQ:
	if t != 0 {
		goto by
	}
	f9 = 0
	ga = f9
	gb = f9
ck:
	cs = 0
	ct = co
	cu = f
	cv = e
	cw = ga
	cx = n
	cy = gb
	goto as
ci:
	cq = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fX {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fX + 1
cm:
	fY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fY {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fY + 1
cn:
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto aR
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	f1 = b + 64
	at = cq
	f2 = 2
	bD = cr
	goto cj
bz:
	cB = 0
	a1 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	kf = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[114])))
	kg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[82])))
	kh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[128])))
	cC = Fn2448(m, a1+682256, cB, ke, o, kf, kg, kh)
	a = m.M
	if cC == 0 {
		a3 = cB
		a4 = bE
		a5 = u
		a6 = t
		a7 = n
		a8 = 0
		goto d
	}
	W = m.Env.PyList_New(m, int32(1))
	a = m.M
	if W == 0 {
		cH = cB
		cI = bE
		cJ = u
		cK = t
		cL = n
		cM = cC
		goto D
	}
	ki = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(ki))) = cC
	gm = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[129])))
	kl = m.Env.PyDict_SetItem(m, u, kk, W)
	a = m.M
	if kl < gm {
		a3 = gm
		a4 = bE
		a5 = u
		a6 = t
		a7 = n
		a8 = W
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gn {
		goto aS
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gp
	if gp != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	km = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kn = m.G22
	if km == kn {
		goto co
	}
	a2 = 0
	X = e
	gu = b + 64 | 4
	gv = -2147483648
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	ko = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[130])))
	if Y == 0 {
		goto cq
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gw {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gw + 1
cr:
	gx = m.Env.PyObject_Vectorcall(m, X, gu, gv, Y)
	a = m.M
	Fn2410(m, a2)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gy {
		goto aT
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gz
	if gz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aT:
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gA {
		goto aU
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gB
	if gB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aU:
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		goto aV
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	gE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	gG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aX:
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto aY
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	if gJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aY:
	if gx == 0 {
		goto aq
	}
	bq = p
	br = gx
	bs = c
	goto O
co:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gq {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gq + 1
cs:
	gr = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gr {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gr + 1
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gs {
		goto aZ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gt
	if gt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aZ:
	a2 = cE
	X = cD
	gu = b + 64
	gv = 1
	goto cp
cq:
	gK = 659
	I = 0
	if a2 == I {
		av = p
		aw = I
		ax = c
		ay = gK
		J = f
		az = X
		aA = u
		aB = t
		aC = n
		aD = I
		aE = I
		aF = I
		aG = I
		aH = I
		goto b
	}
	cX = p
	ba = I
	bF = a2
	cY = c
	cZ = gK
	c0 = f
	c1 = X
	c2 = u
	c3 = t
	c4 = n
	goto R
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i6, c, bO, dX, i7, i8, i9, dY, dZ, i, d0, d1, d2, E, bP, cD int32
	var ja, jb, n, d3, cE, d4, d5, d6, jc, d7, jd, d8, je, jf, x, d9 int32
	var ea, eb, jg, jh, bo, bQ, ec, cF, ed, ee, ef, eg, eh, ei, ji, cG int32
	var jj, bp, ej, ek, jk, jl, jm, el, I, jn, jo, jp, em, en, al, bR int32
	var cH, cI, eo, ep, jq, bq, eq, aO, f, b, y, o, br, s, aP, F int32
	var ag, am, jr, js, jt, cJ, j, er, es, et, ju, eu, jv, ev, jw, jx int32
	var z, ew, ex, ey, jy, jz, k, ez, cK, eA, eB, eC, eD, eE, eF, an int32
	var jA, cL, ao, jB, eG, cM, eH, cN, eI, jC, ap, t, r, eJ, eK, jD int32
	var jE, d, eL, eM, eN, eO, jF, jG, eP, jH, jI, e, eQ, eR, eS, jJ int32
	var jK, jL, jM, jN, cO, eT, jO, jP, jQ, jR, jS, jT, jU, jV, eU, eV int32
	var jW, eW, J, jX, jY, jZ, j0, j1, eX, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, eY, eZ, ke, e0, kf, e1, kg, cP, kh, bs, e2 int32
	var e3, ki, kj, kk, e4, kl, km, kn, ko, u, e5, kp, cQ, kq, bt, e6 int32
	var e7, kr, ks, kt, e8, aQ, ku, kv, cR, cS, e9, fa, fb, fc, bu, fd int32
	var fe, aR, kw, kx, ff, bS, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, cT, fu, fv, aS, fw, fx, l, g, h, bv, ky, aq int32
	var ah, kz, fy, kA, kB, kC, kD, kE, cU, fz, cV, fA, kF, fB, cW, fC int32
	var kG, kH, cX, kI, bT, fD, bU, fE, fF, fG, bV, fH, fI, fJ, fK, fL int32
	var fM, fN, bW, fO, fP, fQ, fR, fS, fT, fU, cY, fV, fW, bw, bx, K int32
	var L, bX, fX, fY, kJ, fZ, kK, f0, kL, kM, v, f1, f2, f3, kN, kO int32
	var f4, f5, bY, kP, f6, A, cZ, f7, f8, N, kQ, kR, f9, aT, kS, c0 int32
	var ga, c1, gb, c2, gc, kT, c3, c4, gd, ge, kU, kV, kW, gf, gg, kX int32
	var kY, ar, gh, gi, gj, kZ, bZ, k0, by, gk, gl, k1, k2, k3, k4, k5 int32
	var k6, gm, gn, gp, k7, k8, k9, la, lb, as, gq, gr, gs, gt, lc, ld int32
	var B, O, c5, G, C, ai, p, P, Q, R, S, gu, b0, gv, gw, gx int32
	var le, c6, lf, bz, gy, gz, lg, lh, li, gA, H, at, lj, gB, lk, gC int32
	var c7, c8, ll, lm, gD, ln, lo, lp, lq, gE, w, gF, gG, gH, gI, gJ int32
	var gK, lr, aU, ls, c9, lt, gL, lu, da, lv, lw, lx, ly, lz, lA, lB int32
	var lC, bA, lD, gM, gN, lE, lF, lG, lH, gO, gP, lI, gQ, D, au, db int32
	var gR, gS, lJ, gT, lK, gU, lL, lM, gV, gW, gX, gY, gZ, g0, dc, b1 int32
	var b2, g1, g2, bB, bC, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, dd, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, ht, hu int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, aV, aJ, hJ, hK, lN int32
	var lO, hL, lP, de, lQ, bD, hM, hN, lR, lS, lT, hO, bE, hP, hQ, q int32
	var hR, lU, df, lV, bF, hS, hT, hU, lW, lX, lY, dg, lZ, dh, bG, hV int32
	var l3, hW, l4, hX, l5, l6, hY, hZ, h0, l7, h1, aj, ak, l8, l9, di int32
	var h2, ma, b3, dj, h3, mb, b4, h4, h5, h6, h7, mc, aK, h8, h9, ia int32
	var aW, ib, aX, md, me, mf, aL, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, aY, ci, cj, ic, id, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, ie, ig, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, bH, a7, a8, a9, ba, bb, ih, bc, bd, be, bI, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var dz, iC, iD, iE, iF, iG, iH, mg, dA, dB, dC, dD, dE, dF, dG, cz int32
	var dH, dI, dJ, dK, dL, dM, cA, iI, dN, dO, bf, dP, dQ, dR, bg, dS int32
	var dT, dU, dV, dW, bh, iJ, iK, iL, iM, iN, iO, cB, cC, iP, bJ, bK int32
	var bL, bM, bN, bi, bj, bk, bl, bm, bn, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, aM, aN int32
	_, _, _ = ka, k6, lb
	i6 = m.G0
	c = i6 - 48
	m.G0 = c
	if l2 == 0 {
		goto Z
	}
	bO = 0
	dX = m.Env.PyDict_Size(m, l2)
	a = m.M
	if dX < bO {
		aM = c
		aN = bO
		goto c
	}
	if dX == 0 {
		goto Z
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if i8&4 != 0 {
		goto a6
	}
	i9 = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if i9 == 0 {
		aM = c
		aN = bO
		goto c
	}
a6:
	dY = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if dY == 0 {
		aM = c
		aN = bO
		goto c
	}
	i = dY
a7:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d0 + 1
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	d2 = 0
	switch d1 + 1 {
	case 0:
		cB = 761
		cC = d2
		goto p
	default:
	case 2:
		goto a9
	}
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR != 0 {
		goto ba
	}
	cB = 776
	cC = 0
p:
	iP = m.G1
	Fn5078(m, iP+13922, cB, iP+1639)
	a = m.M
	bJ = 0
	bK = l1
	bL = c
	bM = d2
	bN = i
	bi = cC
	bj = bJ
	bk = bJ
	bl = bJ
	bm = bJ
	bn = bJ
aa:
	if bi == 0 {
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iQ {
		goto q
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iR
	if iR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
q:
	if bj == 0 {
		goto r
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iS {
		goto r
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iT
	if iT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	if bk == 0 {
		goto s
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iU {
		goto s
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iV
	if iV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iW {
		goto t
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iX
	if iX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bm == 0 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iY {
		goto u
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iZ
	if iZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	if bn == 0 {
		goto v
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < i0 {
		goto v
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = i1
	if i1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	i2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < i2 {
		goto ab
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = i3
	if i3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ab:
	i4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i4 {
		aM = bL
		aN = bM
		goto c
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = i5
	if i5 != 0 {
		aM = bL
		aN = bM
		goto c
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	aM = bL
	aN = bM
c:
	m.G0 = aM + 48
	return aN
Z:
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ != 0 {
		i = dZ
		goto a7
	}
	aM = c
	aN = 0
	goto c
w:
	if bh == 0 {
		goto x
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iJ {
		goto x
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iK
	if iK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	if bf == 0 {
		goto y
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iL {
		goto y
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iM
	if iM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
y:
	if bg == 0 {
		goto z
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iN {
		goto z
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iO
	if iO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	bK = dN
	bL = dO
	bM = dR
	bN = dP
	bi = dQ
	bj = dS
	bk = dT
	bl = dU
	bm = dV
	bn = dW
	goto aa
A:
	if 1073741823 < cA {
		goto ac
	}
	iI = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI
	if iI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ac:
	dN = dA
	dO = dC
	bf = dE
	dP = dF
	dQ = dG
	dR = dD
	bg = dH
	dS = dI
	dT = dJ
	dU = dM
	dV = dL
	dW = dK
	bh = dB
	goto w
ad:
	mg = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = iw
	dB = ix
	dC = iy
	dD = 0
	dE = iz
	dF = iA
	dG = iB
	cz = dz
	dH = iC
	dI = iD
	dJ = iE
	dK = iF
	dL = iG
	dM = iH
	cA = mg
	goto A
ae:
	iu = m.G1
	Fn5078(m, iu+13922, il, iu+1639)
	a = m.M
	iv = 0
	iw = ii
	ix = ij
	iy = ik
	iz = iv
	iA = im
	iB = in
	dz = io
	iC = iv
	iD = ip
	iE = iq
	iF = ir
	iG = is
	iH = it
	goto ad
d:
	bI = 0
	ii = l1
	ij = bc
	ik = c
	il = bd
	im = i
	in = be
	io = n
	ip = bI
	iq = bI
	ir = bI
	is = bI
	it = bI
	goto ae
af:
	bc = 0
	bd = 766
	be = bo
	goto d
ag:
	bc = aJ
	bd = 768
	be = bo
	goto d
f:
	ih = m.G1
	Fn5078(m, ih+13922, bH, ih+1639)
	a = m.M
	if a5 == 0 {
		goto bb
	}
	iw = aZ
	ix = a0
	iy = a1
	iz = a2
	iA = a3
	iB = a4
	dz = a5
	iC = a6
	iD = a7
	iE = a8
	iF = bb
	iG = ba
	iH = a9
	goto ad
ah:
	ie = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ie {
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		a3 = co
		a4 = cp
		a5 = cq
		a6 = cr
		bH = cs
		a7 = ct
		a8 = cu
		a9 = cv
		ba = cw
		bb = cx
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ig
	if ig != 0 {
		aZ = ck
		a0 = cl
		a1 = cm
		a2 = cn
		a3 = co
		a4 = cp
		a5 = cq
		a6 = cr
		bH = cs
		a7 = ct
		a8 = cu
		a9 = cv
		ba = cw
		bb = cx
		goto f
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	aZ = ck
	a0 = cl
	a1 = cm
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	a6 = cr
	bH = cs
	a7 = ct
	a8 = cu
	a9 = cv
	ba = cw
	bb = cx
	goto f
ai:
	if dy == 0 {
		aZ = dk
		a0 = dl
		a1 = dm
		a2 = dn
		a3 = do
		a4 = dp
		a5 = dq
		a6 = dr
		bH = ds
		a7 = dt
		a8 = du
		a9 = dv
		ba = dw
		bb = dx
		goto f
	}
	ck = dk
	cl = dl
	cm = dm
	cn = dn
	co = do
	cp = dp
	cq = dq
	cr = dr
	cs = ds
	ct = dt
	cu = du
	cv = dv
	cw = dw
	cx = dx
	cy = dy
	goto ah
k:
	ic = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ic {
		goto aj
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = id
	if id != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	dk = b5
	dl = ci
	dm = b6
	dn = b7
	do = b8
	dp = b9
	dq = ca
	dr = cb
	ds = cc
	dt = cd
	du = ce
	dv = cf
	dw = cg
	dx = ch
	dy = cj
	goto ai
ak:
	hJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hJ {
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hK
	if hK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[131])))
	if aJ == lO {
		goto bc
	}
	q = aJ
B:
	hR = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[132])))
	df = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[133])))
	lV = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, lU, df, lV)
	a = m.M
	if bF == 0 {
		goto bd
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hS < 1073741824 {
		goto be
	}
	if q != bF {
		goto C
	}
D:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h0
	l7 = m.Env.PyDict_Size(m, i)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h1 + 1
bf:
	aj = 0
	ak = h0
bg:
	l8 = m.Env.PyDict_Size(m, i)
	a = m.M
	if l7 != l8 {
		goto bh
	}
	l9 = m.Env.PyDict_Next(m, i, c+40, c+28, c+44)
	a = m.M
	if l9 == 0 {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h2 {
		b3 = di
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h2 + 1
	ma = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b3 = ma
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	h3 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h3 {
		b4 = dj
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h3 + 1
	mb = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b4 = mb
bk:
	if aj == 0 {
		goto E
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h5
	if h5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if ak == 0 {
		goto F
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h6 {
		goto F
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h7
	if h7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	mc = m.Env.PyObject_SetAttr(m, n, b3, b4)
	a = m.M
	if mc != -1 {
		aj = b3
		ak = b4
		goto bg
	}
	aK = 0
	b5 = l1
	b6 = c
	b7 = b3
	b8 = i
	b9 = aK
	ca = n
	cb = b4
	cc = 773
	cd = aK
	ce = aK
	cf = aK
	cg = aK
	ch = aK
	aY = i
	ci = q
	cj = aK
	goto k
b:
	aV = 0
	if ae != 0 {
		b5 = T
		b6 = U
		b7 = aV
		b8 = V
		b9 = W
		ca = X
		cb = aV
		cc = Y
		cd = Z
		ce = aa
		cf = ab
		cg = ac
		ch = ad
		aY = ae
		ci = aV
		cj = af
		goto k
	}
	dk = T
	dl = aV
	dm = U
	dn = aV
	do = V
	dp = W
	dq = X
	dr = aV
	ds = Y
	dt = Z
	du = aa
	dv = ab
	dw = ac
	dx = ad
	dy = af
	goto ai
am:
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	T = hv
	U = hw
	V = hy
	W = hz
	X = hA
	Y = hB
	Z = hC
	aa = hD
	ab = hE
	ac = hF
	ad = hG
	ae = hH
	af = hI
	goto b
g:
	ht = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ht {
		T = av
		U = aw
		V = ay
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		goto b
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hu
	if hu != 0 {
		T = av
		U = aw
		V = ay
		W = az
		X = aA
		Y = aB
		Z = aC
		aa = aD
		ab = aE
		ac = aF
		ad = aG
		ae = aH
		af = aI
		goto b
	}
	hv = av
	hw = aw
	hx = ax
	hy = ay
	hz = az
	hA = aA
	hB = aB
	hC = aC
	hD = aD
	hE = aE
	hF = aF
	hG = aG
	hH = aH
	hI = aI
	goto am
an:
	av = hg
	aw = hh
	ax = hi
	ay = hj
	az = hk
	aA = hl
	aB = hm
	aC = hn
	aD = ho
	aE = hp
	aF = hq
	aG = hr
	aH = hs
	aI = 0
	goto g
a9:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bP + 1
	if bP == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bP + 2
ao:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cD
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	n = m.Env.PyObject_VectorcallMethod(m, jb, c+28, int32(-2147483647), cD)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto G
	}
	cE = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cE
	if cE != 0 {
		d5 = cE
		goto bl
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto G
	}
	d5 = d4
bl:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	if d6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	if n == 0 {
		cB = 763
		cC = cD
		goto p
	}
	jc = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[135])))
	jd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if d8 == 0 {
		goto bm
	}
	je = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, n, d7)
	a = m.M
	x = je
bn:
	d9 = 764
	if x != 0 {
		goto bo
	}
	ea = 0
	bc = ea
	bd = d9
	be = ea
	goto d
bm:
	jf = m.Env.PyObject_GetAttr(m, n, d7)
	a = m.M
	x = jf
	goto bn
bo:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eb + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	bo = 0
	bQ = m.Env.PyObject_VectorcallMethod(m, jh, c+28, int32(-2147483646), bo)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ec {
		goto H
	}
	cF = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cF
	if cF != 0 {
		ee = cF
		goto bq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed
bq:
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bQ == 0 {
		bc = 0
		bd = d9
		be = bo
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eg {
		goto ap
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eh
	if eh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ap:
	ei = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[132])))
	cG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[133])))
	jj = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cG, jj)
	a = m.M
	if bp == 0 {
		goto br
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ej {
		I = bp
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej + 1
	I = bp
aq:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[137])))
	jp = m.Env.PyDict_Pop(m, i, jo, c+28)
	a = m.M
	if jp != 0 {
		goto bs
	}
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = em + 1
bt:
	aJ = I
	goto ak
br:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto bu
	}
	jk = m.G17
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, ek, jl)
	a = m.M
	if jm == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	el = Fn5081(m, cG)
	a = m.M
	if el == 0 {
		goto af
	}
	I = el
	goto aq
bs:
	en = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if en != 0 {
		aJ = en
		goto ak
	}
	al = 0
	hg = l1
	hh = c
	hi = I
	hj = i
	hk = al
	hl = n
	hm = 766
	hn = al
	ho = al
	hp = al
	hq = al
	hr = al
	hs = al
	goto an
ba:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		cB = 777
		cC = bR
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cI {
		ep = cI
		goto bv
	}
	eo = cI + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eo
	ep = eo
bv:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= jq {
		goto bw
	}
	bq = 0
	B = l1
	O = c
	c5 = ep
	G = i
	C = bR
	ai = bq
	p = cH
	P = bq
	Q = bq
	R = bq
	S = bq
bx:
	if 1073741823 < c5 {
		goto ar
	}
	gu = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gu
	if gu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	b0 = Fn5210(m, C, G)
	a = m.M
	if b0 != 0 {
		goto by
	}
	g1 = 813
bz:
	g2 = 0
	aZ = B
	a0 = 0
	a1 = O
	a2 = g2
	a3 = G
	a4 = C
	a5 = ai
	a6 = g2
	bH = g1
	a7 = p
	a8 = P
	a9 = S
	ba = R
	bb = Q
	goto f
as:
	dd = 0
	b5 = g3
	b6 = g4
	b7 = dd
	b8 = g5
	b9 = g6
	ca = g7
	cb = dd
	cc = g8
	cd = g9
	ce = ha
	cf = hb
	cg = hc
	ch = hd
	aY = he
	ci = dd
	cj = hf
	goto k
at:
	g3 = f
	g4 = b
	g5 = y
	g6 = o
	g7 = j
	g8 = 779
	g9 = s
	ha = aP
	hb = am
	hc = ag
	hd = F
	he = f
	hf = ew
	goto as
h:
	av = f
	aw = b
	ax = A
	ay = y
	az = o
	aA = j
	aB = bB
	aC = s
	aD = k
	aE = L
	aF = K
	aG = ar
	aH = f
	aI = bC
	goto g
bw:
	eq = c + 32
	aO = 0
	f = l1
	b = c
	y = i
	o = bR
	br = aO
	s = cH
	aP = aO
	F = aO
	ag = aO
	am = aO
	jr = eq
	js = l1 + 16
	jt = eq
	cJ = aO
bA:
	j = *(*int32)(unsafe.Add(a, uint32(js+cJ<<2)))
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = er + 1
bB:
	if br == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
I:
	ju = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[135])))
	jv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if ev == 0 {
		goto bC
	}
	jw = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, j, eu)
	a = m.M
	z = jw
bD:
	ew = 0
	if z == ew {
		goto at
	}
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ex {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ex + 1
bE:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	k = m.Env.PyObject_VectorcallMethod(m, jz, b+28, int32(-2147483647), ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto J
	}
	cK = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		eB = cK
		goto bF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA
bF:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if k == 0 {
		goto at
	}
	if aP == 0 {
		goto K
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto K
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	eF = cJ + 1
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cL = jA
bG:
	ao = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ao == 0 {
		goto bH
	}
	jB = m.G5
	if ao != jB {
		goto bI
	}
bH:
	eG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if eG != 0 {
		cL = eG
		goto bG
	}
	cM = 0
	ap = cM
	t = cM
	r = cM
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ + 1
bK:
	eK = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = m.Env.PyObject_VectorcallMethod(m, jE, b+28, int32(-2147483646), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eL {
		goto au
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	if eM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if d != 0 {
		goto bL
	}
	l = 782
	g = am
	h = ag
a:
	bv = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ky = m.G51
	if bv == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ky)))
	if aq != ah {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	bU = bv
bN:
	fE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fE {
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fF
	if fF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
L:
	fG = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ap
	if bV == 0 {
		goto M
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fH {
		goto M
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fI
	if fI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fJ {
		goto N
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fK
	if fK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if t == 0 {
		bw = g
		bx = h
		goto i
	}
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		bw = g
		bx = h
		goto i
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM == 0 {
		fV = g
		fW = h
		goto av
	}
	K = h
	L = g
aw:
	bX = Fn5210(m, o, k)
	a = m.M
	if bX != 0 {
		goto bO
	}
	f2 = 807
bP:
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = f2
	Z = s
	aa = k
	ab = L
	ac = K
	ad = F
	ae = f
	af = 0
	goto b
bQ:
	bB = 811
	bC = gt
	goto h
bC:
	jx = m.Env.PyObject_GetAttr(m, j, eu)
	a = m.M
	z = jx
	goto bD
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eH {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eH + 1
bR:
	cN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eI {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eI + 1
bS:
	jC = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	t = jC
	r = cN
	goto bJ
i:
	K = bx
	L = bw
	goto aw
av:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bw = fV
	bx = fW
	goto i
bL:
	if am == 0 {
		goto O
	}
	eN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
O:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[139])))
	eP = m.Env.PyDict_GetItemWithError(m, o, jG)
	a = m.M
	if eP != 0 {
		e = eP
		goto ax
	}
	jH = m.G5
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		e = jH
		goto ax
	}
	l = 783
	g = d
	h = ag
	goto a
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ + 1
bT:
	if ag == 0 {
		goto P
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eR {
		goto P
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eS
	if eS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	jJ = m.G5
	if e != jJ {
		goto bU
	}
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[139])))
	jM = m.Env.PyDict_SetItem(m, o, jL, d)
	a = m.M
	jN = m.G5
	if !(0 <= jM) {
		l = 786
		g = d
		h = jN
		goto a
	}
bU:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+87)))
	if jO&32 == 0 {
		goto bV
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+87)))
	if jP&32 == 0 {
		e0 = cO
		goto ay
	}
	jQ = m.G5
	if e != jQ {
		goto bW
	}
	jR = m.G1
	jS = m.G13
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	m.Env.PyErr_SetString(m, jT, jR+49899)
	a = m.M
	jU = m.G5
	l = 790
	g = d
	h = jU
	goto a
m:
	fw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fw {
		l = aS
		g = d
		h = e
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fx
	if fx != 0 {
		l = aS
		g = d
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = aS
	g = d
	h = e
	goto a
az:
	cT = 798
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		l = cT
		g = d
		h = e
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		l = cT
		g = d
		h = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = cT
	g = d
	h = e
	goto a
e:
	if r == 0 {
		goto Q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto Q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if ap == 0 {
		goto R
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto R
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	if t == 0 {
		bw = d
		bx = e
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		bw = d
		bx = e
		goto i
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		K = e
		L = d
		goto aw
	}
	fV = d
	fW = e
	goto av
S:
	e5 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[132])))
	cQ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[141])))
	kq = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cQ, kq)
	a = m.M
	if bt == 0 {
		goto bX
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e6 {
		aQ = bt
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = e6 + 1
	aQ = bt
aA:
	ku = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kv = m.G22
	if ku == kv {
		goto bY
	}
	bu = u
	fd = jr
	fe = -2147483646
	aR = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kx
	ff = 0
	bS = Fn5063(m, bu, fd, fe, ff)
	a = m.M
	if aR == ff {
		goto T
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fg {
		goto T
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fh
	if fh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
T:
	fi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fi {
		goto aB
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fj
	if fj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aB:
	fk = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fk {
		goto aC
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fl
	if fl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aC:
	if bS != 0 {
		goto b0
	}
	l = 794
	g = d
	h = e
	goto a
bV:
	kl = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if kl == 0 {
		goto e
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[139])))
	ko = m.Env.PyDict_SetItem(m, o, kn, d)
	a = m.M
	if 0 <= ko {
		goto e
	}
	l = 802
	g = d
	h = e
	goto a
ay:
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+64))
	if kf == 0 {
		goto e
	}
	e1 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[132])))
	cP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[143])))
	kh = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cP, kh)
	a = m.M
	if bs == 0 {
		goto b1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e2 {
		u = bs
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e2 + 1
	u = bs
	goto S
bW:
	jV = m.G10
	if eT != jV {
		goto b2
	}
	eU = m.Env.PyDict_Copy(m, e)
	a = m.M
	if eU != 0 {
		J = eU
		goto aD
	}
	l = 790
	g = d
	h = e
	goto a
aD:
	jX = m.G5
	if d != jX {
		goto b3
	}
	jY = m.G1
	jZ = m.G13
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+49899)
	a = m.M
	aS = 791
	goto m
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eV
	jW = m.G10
	eW = Fn5063(m, jW, jt, -2147483647, eV)
	a = m.M
	if eW != 0 {
		J = eW
		goto aD
	}
	l = 789
	g = d
	h = e
	goto a
b3:
	j1 = m.Env.PyDict_Update(m, J, d)
	a = m.M
	if -1 < j1 {
		goto b4
	}
	eX = 791
	j2 = m.G4
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_ExceptionMatches(m, j3)
	a = m.M
	if j4 == 0 {
		aS = eX
		goto m
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j6
	j7 = m.G1
	j8 = m.G13
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+43708, b+16)
	a = m.M
	aS = eX
	goto m
b4:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[139])))
	kd = m.Env.PyDict_SetItem(m, o, kc, J)
	a = m.M
	if !(0 <= kd) {
		aS = 789
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e0 = ke
	goto ay
b1:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aF
	}
	ki = m.G17
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, e3, kj)
	a = m.M
	if kk != 0 {
		goto b5
	}
	l = 794
	g = d
	h = e
	goto a
aF:
	e4 = Fn5081(m, cP)
	a = m.M
	if e4 != 0 {
		u = e4
		goto S
	}
	l = 794
	g = d
	h = e
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bX:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto b6
	}
	kr = m.G17
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, e7, ks)
	a = m.M
	if kt == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	e8 = Fn5081(m, cQ)
	a = m.M
	if e8 == 0 {
		goto az
	}
	aQ = e8
	goto aA
bY:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < e9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = e9 + 1
b7:
	fa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fa {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fa + 1
b8:
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	bu = cR
	fd = b + 28
	fe = 3
	aR = cS
	goto bZ
b0:
	fm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fm {
		goto e
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fn
	if fn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
l:
	fN = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = ap
	if bW == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
U:
	if r == 0 {
		goto V
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fQ {
		goto V
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fR
	if fR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	fS = 0
	if t != 0 {
		goto b9
	}
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = l
	Z = s
	aa = k
	ab = g
	ac = h
	ad = F
	ae = f
	af = fS
	goto b
bM:
	kz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kz)+84))
	if fy&67108864 == 0 {
		goto ca
	}
	kA = Fn5230(m, aq, ah)
	a = m.M
	cX = kA
aH:
	if cX == 0 {
		goto l
	}
	kI = *(*int32)(unsafe.Add(a, uint32(an)+88))
	bT = kI
aI:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = fD
	if bT == fD {
		goto L
	}
	bU = bT
	goto bN
ca:
	kB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+84))
	if -1 < kC {
		goto n
	}
	if -1 < fy {
		goto n
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if kD&1073741824 == 0 {
		goto n
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if kE&64 == 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cU == 0 {
		goto cb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if fz < 1 {
		goto l
	}
	cV = cU + 16
	fA = fz
cc:
	kF = *(*int32)(unsafe.Add(a, uint32(cV)))
	if kF == ah {
		bT = bv
		goto aI
	}
	fB = fA + -1
	if fB == 0 {
		goto l
	}
	cV = cV + 4
	fA = fB
	goto cc
n:
	kH = m.Env.PyErr_GivenExceptionMatches(m, aq, ah)
	a = m.M
	cX = kH
	goto aH
cb:
	cW = aq
cd:
	if cW == 0 {
		goto ce
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if fC != ah {
		cW = fC
		goto cd
	}
	bT = bv
	goto aI
ce:
	kG = m.G19
	cX = base.B2i32(ah == kG)
	goto aH
b9:
	fT = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(fT <= 1073741823) {
		T = f
		U = b
		V = y
		W = o
		X = j
		Y = l
		Z = s
		aa = k
		ab = g
		ac = h
		ad = F
		ae = f
		af = fS
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fU
	cY = 0
	if fU == cY {
		hv = f
		hw = b
		hx = t
		hy = y
		hz = o
		hA = j
		hB = l
		hC = s
		hD = k
		hE = g
		hF = h
		hG = F
		hH = f
		hI = cY
		goto am
	}
	T = f
	U = b
	V = y
	W = o
	X = j
	Y = l
	Z = s
	aa = k
	ab = g
	ac = h
	ad = F
	ae = f
	af = cY
	goto b
cf:
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kN = m.G37
	if f3 == kN {
		goto cg
	}
	kO = m.G32
	if f3 != kO {
		goto ch
	}
cg:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
ci:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	A = v
	cZ = f5
cj:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f7 {
		goto aJ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f8
	if f8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	N = F
aK:
	if cZ != 0 {
		goto ck
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kR = m.G37
	f9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if kQ != kR {
		goto cl
	}
	if f9 <= aT {
		goto o
	}
	kS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(kS+aT<<2)))
	ga = *(*int32)(unsafe.Add(a, uint32(c0)))
	if ga < 1073741824 {
		c2 = c0
		gc = ga
		goto aL
	}
	c3 = aT
	c4 = c0
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c3 + 1
	ar = c4
cm:
	if N == 0 {
		goto W
	}
	gh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gh {
		goto W
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gi
	if gi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	gj = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[132])))
	bZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[144])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, bZ, k0)
	a = m.M
	if by == 0 {
		goto cn
	}
	gk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gk {
		as = by
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gk + 1
	as = by
aN:
	gq = m.Env.PyObject_IsInstance(m, ar, as)
	a = m.M
	if gq != -1 {
		goto co
	}
	bB = 810
	bC = as
	goto h
bO:
	fX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	kJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[145])))
	kK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if f0 == 0 {
		goto cp
	}
	kL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, j, fZ)
	a = m.M
	v = kL
cq:
	f1 = 809
	if v != 0 {
		goto cf
	}
	f2 = f1
	goto bP
cp:
	kM = m.Env.PyObject_GetAttr(m, j, fZ)
	a = m.M
	v = kM
	goto cq
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	bY = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bY == 0 {
		T = f
		U = b
		V = y
		W = o
		X = j
		Y = f1
		Z = s
		aa = k
		ab = L
		ac = K
		ad = F
		ae = f
		af = v
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(kP)+112))
	if f6 != 0 {
		A = bY
		cZ = f6
		goto cj
	}
	av = f
	aw = b
	ax = bY
	ay = y
	az = o
	aA = j
	aB = 809
	aC = s
	aD = k
	aE = L
	aF = K
	aG = F
	aH = f
	aI = v
	goto g
o:
	gf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gf {
		goto aP
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gg
	if gg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eF < kX {
		br = j
		aP = k
		F = N
		ag = K
		am = L
		cJ = eF
		goto bA
	}
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	B = f
	O = b
	c5 = kY
	G = y
	C = o
	ai = j
	p = s
	P = k
	Q = N
	R = K
	S = L
	goto bx
ck:
	gd = m.T0[cZ].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if gd != 0 {
		ar = gd
		goto cm
	}
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto o
	}
	kU = m.G27
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn5101(m, ge, kV)
	a = m.M
	if kW != 0 {
		goto cr
	}
	av = f
	aw = b
	ax = A
	ay = y
	az = o
	aA = j
	aB = 809
	aC = s
	aD = k
	aE = L
	aF = K
	aG = N
	aH = f
	aI = 0
	goto g
aL:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gc + 1
	kT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = kT
	c4 = c2
	goto aM
cl:
	if f9 <= aT {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(A+16+aT<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gb {
		c3 = aT
		c4 = c1
		goto aM
	}
	c2 = c1
	gc = gb
	goto aL
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
cn:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto aQ
	}
	k1 = m.G17
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gl, k2)
	a = m.M
	if k3 != 0 {
		goto cs
	}
	bB = 810
	bC = 0
	goto h
aQ:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[146])))
	k6 = m.Env.PyObject_GetOptionalAttr(m, k5, bZ, b+28)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if gm != 0 {
		as = gm
		goto aN
	}
	gn = 0
	gp = 810
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		bB = gp
		bC = gn
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	k8 = m.G1
	k9 = m.G14
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+56908, b)
	a = m.M
	bB = gp
	bC = gn
	goto h
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
co:
	gr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	if gq != 0 {
		N = ar
		goto aK
	}
	gt = 0
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ld = m.Env.PyDict_SetItem(m, s, lc, ar)
	a = m.M
	if gt <= ld {
		N = ar
		goto aK
	}
	goto bQ
by:
	gv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aS:
	gx = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[132])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[144])))
	lf = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, le, c6, lf)
	a = m.M
	if bz == 0 {
		goto ct
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gy {
		H = bz
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gy + 1
	H = bz
aT:
	at = m.Env.PyDict_Copy(m, C)
	a = m.M
	if at != 0 {
		goto cu
	}
	g3 = B
	g4 = O
	g5 = G
	g6 = C
	g7 = ai
	g8 = 814
	g9 = p
	ha = P
	hb = S
	hc = R
	hd = Q
	he = H
	hf = 0
	goto as
aU:
	g1 = 814
	goto bz
ct:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cv
	}
	lg = m.G17
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, gz, lh)
	a = m.M
	if li == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	gA = Fn5081(m, c6)
	a = m.M
	if gA == 0 {
		goto aU
	}
	H = gA
	goto aT
cu:
	lj = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[147])))
	lk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lk)+64))
	if gC == 0 {
		goto cw
	}
	c7 = 0
	c8 = 814
	ll = m.G1
	lm = m.Env.Py_EnterRecursiveCall(m, ll+8445)
	a = m.M
	if lm != 0 {
		b1 = c8
		b2 = c7
		goto X
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, H, gB, at)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		w = gD
		goto aV
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		b1 = c8
		b2 = c7
		goto X
	}
	lo = m.G1
	lp = m.G18
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+40250)
	a = m.M
	b1 = c8
	b2 = c7
X:
	av = B
	aw = O
	ax = at
	ay = G
	az = C
	aA = ai
	aB = b1
	aC = p
	aD = P
	aE = S
	aF = R
	aG = Q
	aH = H
	aI = b2
	goto g
aV:
	gF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	if ai == 0 {
		goto Y
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto Y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	lr = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[148])))
	if aU == 0 {
		goto aY
	}
	ls = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[149])))
	if c9 == 4 {
		goto cx
	}
	switch c9 + -128 {
	case 0:
		goto cy
	case 1:
		goto aY
	case 2:
		goto cz
	default:
	}
	switch c9 + -1 {
	case 0:
		goto cA
	default:
	case 2:
		goto cB
	}
aY:
	lC = m.G0
	bA = lC - 16
	m.G0 = bA
	lD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[150])))
	if gM != 0 {
		gO = gM
		goto cC
	}
	gN = 0
	lE = m.G1
	lF = Fn5216(m, lE+834608)
	a = m.M
	if lF < gN {
		gQ = gN
		goto cD
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[150])))
	gO = lH
cC:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = p
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = gP
	lI = Fn5063(m, gO, bA+12, -2147483647, gP)
	a = m.M
	gQ = lI
cD:
	m.G0 = bA + 16
	D = gQ
j:
	if D != 0 {
		goto cE
	}
	ii = B
	ij = 0
	ik = O
	il = 815
	im = G
	in = C
	io = w
	ip = p
	iq = P
	ir = Q
	is = R
	it = S
	goto ae
cw:
	gE = m.Env.PyObject_Call(m, H, gB, at)
	a = m.M
	if gE != 0 {
		w = gE
		goto aV
	}
	b1 = 814
	b2 = 0
	goto X
cA:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[147])))
	lB = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, lA)
	a = m.M
	D = lB
	goto j
cB:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[147])))
	ly = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, p, lx, 0)
	a = m.M
	D = ly
	goto j
cz:
	da = 0
	lv = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, da, da, da)
	a = m.M
	D = lv
	goto j
cy:
	gL = 0
	lu = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, p, gL, gL)
	a = m.M
	D = lu
	goto j
cx:
	lt = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	D = lt
	goto j
cE:
	au = m.Env.PySequence_List(m, D)
	a = m.M
	if au == 0 {
		db = 0
		ck = B
		cl = db
		cm = O
		cn = db
		co = G
		cp = C
		cq = w
		cr = db
		cs = 815
		ct = p
		cu = P
		cv = S
		cw = R
		cx = Q
		cy = D
		goto ah
	}
	gR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gR {
		goto aZ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gS
	if gS != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aZ:
	lJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[145])))
	lK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if gU == 0 {
		goto cF
	}
	lL = m.T0[gU].(func(*base.Module, int32, int32, int32) int32)(m, w, gT, au)
	a = m.M
	gV = lL
cG:
	gW = 0
	if gW <= gV {
		goto cH
	}
	hg = B
	hh = O
	hi = au
	hj = G
	hk = C
	hl = w
	hm = 815
	hn = p
	ho = P
	hp = S
	hq = R
	hr = Q
	hs = gW
	goto an
cF:
	lM = m.Env.PyObject_SetAttr(m, w, gT, au)
	a = m.M
	gV = lM
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gX {
		goto a0
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gY
	if gY != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a0:
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(gZ <= 1073741823) {
		bK = B
		bL = O
		bM = w
		bN = G
		bi = C
		bj = p
		bk = P
		bl = S
		bm = R
		bn = Q
		goto aa
	}
	g0 = gZ + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	dc = 0
	dA = B
	dB = dc
	dC = O
	dD = w
	dE = dc
	dF = G
	dG = C
	cz = w
	dH = dc
	dI = p
	dJ = P
	dK = Q
	dL = R
	dM = S
	cA = g0
	goto A
bc:
	hL = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[132])))
	de = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[133])))
	lQ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, lP, de, lQ)
	a = m.M
	if bD == 0 {
		goto cI
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		bE = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hM + 1
	bE = bD
a1:
	hP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hP {
		q = bE
		goto B
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hQ
	if hQ != 0 {
		q = bE
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	q = bE
	goto B
cI:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto cJ
	}
	lR = m.G17
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, hN, lS)
	a = m.M
	if lT == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	hO = Fn5081(m, de)
	a = m.M
	if hO == 0 {
		goto ag
	}
	bE = hO
	goto a1
a2:
	bc = q
	bd = 769
	be = bo
	goto d
C:
	l3 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[137])))
	l4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(l4)+76))
	if hX == 0 {
		goto cK
	}
	l5 = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, n, hW, q)
	a = m.M
	hY = l5
cL:
	hZ = 0
	if hZ <= hY {
		goto D
	}
	bc = q
	bd = 770
	be = hZ
	goto d
a3:
	if 1073741823 < dh {
		goto a4
	}
	hV = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hV
	if hV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	if q == bG {
		goto D
	}
	goto C
bd:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto cM
	}
	lW = m.G17
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, hU, lX)
	a = m.M
	if lY == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	dg = Fn5081(m, df)
	a = m.M
	if dg == 0 {
		goto a2
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = lZ
	bG = dg
	goto a3
be:
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hT
	dh = hT
	bG = bF
	goto a3
a4:
	if q == bG {
		goto D
	}
	goto C
cK:
	l6 = m.Env.PyObject_SetAttr(m, n, hW, q)
	a = m.M
	hY = l6
	goto cL
bh:
	md = m.G1
	me = m.G6
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	m.Env.PyErr_SetString(m, mf, md+38454)
	a = m.M
	aL = 0
	b5 = l1
	b6 = c
	b7 = aj
	b8 = i
	b9 = aL
	ca = n
	cb = ak
	cc = 772
	cd = aL
	ce = aL
	cf = aL
	cg = aL
	ch = aL
	aY = i
	ci = q
	cj = aL
	goto k
bi:
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h8 {
		goto a5
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h9
	if h9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	ia = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ia <= 1073741823) {
		aW = 0
		dN = l1
		dO = c
		bf = aj
		dP = i
		dQ = aW
		dR = n
		bg = ak
		dS = aW
		dT = aW
		dU = aW
		dV = aW
		dW = aW
		bh = q
		goto w
	}
	ib = ia + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ib
	aX = 0
	dA = l1
	dB = q
	dC = c
	dD = n
	dE = aj
	dF = i
	dG = aX
	cz = n
	dH = ak
	dI = aX
	dJ = aX
	dK = aX
	dL = aX
	dM = aX
	cA = ib
	goto A
bb:
	dN = aZ
	dO = a1
	bf = a2
	dP = a3
	dQ = a4
	dR = 0
	bg = a6
	dS = a7
	dT = a8
	dU = a9
	dV = ba
	dW = bb
	bh = a0
	goto w
}
func Fn6213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, fS, b, bX, fT, a8, fU, aq, bY, bZ, fV, fW, fX, b0, a9, N int32
	var fY, b1, fZ, b2, f0, f1, y, b3, b4, b5, f2, f3, ba, bb, b6, b7 int32
	var b8, b9, U, ar, ca, cb, f4, f5, f6, cc, cd, ce, cf, cg, c, ch int32
	var f7, bc, f8, as, ci, cj, f9, ga, gb, ck, bd, z, gc, gd, ge, gf int32
	var cl, cm, cn, co, cp, at, gg, be, cq, cr, gh, au, gi, gj, bf, gk int32
	var gl, gm, gn, cs, A, gp, gq, gr, gs, gt, bg, ct, cu, cv, cw, gu int32
	var cx, gv, gw, gx, gy, av, bh, cy, cz, gz, cA, gA, gB, gC, gD, gE int32
	var cB, gF, cC, gG, aw, cD, gH, cE, gI, cF, cG, gJ, cH, gK, V, bi int32
	var gL, gM, gN, gO, bj, cI, B, gP, gQ, gR, gS, gT, bk, cJ, cK, cL int32
	var ax, cM, cN, gU, gV, W, cO, cP, cQ, gW, X, cR, cS, gX, gY, gZ int32
	var cT, cU, bl, cV, g0, g1, g2, g3, ay, g4, g5, C, g6, g7, Y, cW int32
	var g8, g9, bm, bn, cX, cY, cZ, c0, c1, c2, Z, aJ, ha, I, c3, l int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, hb, hc, de, df, dg, dh int32
	var aK, di, dj, hd, dk, he, bo, aL, aM, aN, dl, aO, e, az, dm, n int32
	var s, hf, hg, dn, hh, bp, do, bq, dp, dq, br, aP, bs, dr, hi, hj int32
	var hk, ds, dt, du, hl, hm, hn, ho, d, aA, dv, dw, dx, hp, dy, hq int32
	var dz, hr, hs, O, bt, dA, ht, bu, hu, aB, dB, dC, hv, hw, hx, dD int32
	var bv, aC, bw, dE, dF, dG, dH, dI, hy, hz, dJ, hA, dK, hB, aQ, hC int32
	var P, dL, dM, hD, hE, aa, dN, dO, dP, dQ, dR, dS, dT, dU, dV, aD int32
	var dW, dX, hF, hG, Q, dY, dZ, d0, hH, hI, ab, hJ, d1, hK, d2, hL int32
	var hM, R, hN, d3, d4, d5, d6, d7, d8, aR, hO, hP, hQ, aE, hR, hS int32
	var d9, hT, ea, hU, hV, hW, hX, hY, eb, k, ec, bx, hZ, h0, J, aS int32
	var h1, ed, h2, ee, h3, h4, f, aF, ef, eg, h5, eh, h6, ei, h7, h8 int32
	var D, by, h9, ej, ia, ek, ib, ic, g, el, em, bz, id, en, eo, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, aT, ep, bA, bB, bC, bD int32
	var bE, eq, iq, aU, bF, er, j, ir, es, is, et, it, iu, h, bG, iv int32
	var eu, ev, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, aV, bH, iH int32
	var bI, aW, ew, o, iI, aX, iJ, iK, iL, ex, K, ey, iM, iN, ez, iO int32
	var iP, iQ, eA, bJ, bK, bL, bM, eB, ac, eC, eD, eE, eF, eG, eH, eI int32
	var iR, iS, bN, bO, eJ, eK, eL, eM, eN, ad, eO, aY, eP, iT, S, eQ int32
	var aZ, eR, eS, eT, eU, eV, eW, bP, eX, eY, eZ, bQ, e0, e1, e2, e3 int32
	var iU, bR, iV, iW, iX, iY, iZ, aG, i0, i1, L, i2, e4, i3, e5, i4 int32
	var i5, t, e6, e7, e8, i6, i7, a0, a1, e9, fa, fb, fc, fd, aH, bS int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, ae, af, ag, ah int32
	var ai, aj, ak, a2, al, fq, fr, i8, i9, ja, jb, jc, jd, am, fs, je int32
	var jf, jg, u, v, w, x, a3, E, jh, ji, jj, ft, jk, jl, jm, jn int32
	var jo, jp, jq, fu, jr, js, jt, ju, fv, aI, fw, fx, fy, fz, fA, fB int32
	var jv, bT, fC, fD, fE, jw, jx, fF, p, q, r, a4, fG, fH, F, G int32
	var H, a5, fI, fJ, a6, fK, fL, fM, bU, bV, bW, an, ao, ap, fN, fO int32
	var a7, T, fP, fQ, fR int32
	i = 0
	fS = m.G0
	b = fS - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[151])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[152])))
	fU = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fT, a8, fU)
	a = m.M
	if aq == i {
		goto aM
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	N = aq
aO:
	fY = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[153])))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if b2 == 0 {
		goto aP
	}
	f0 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, N, b1)
	a = m.M
	y = f0
aQ:
	if y == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	f2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f3 = m.G22
	if f2 == f3 {
		goto aR
	}
	U = b5
	ar = y
	ca = -2147483647
	cb = b + 52
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f5
	f6 = Fn6194(m, ar, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f6
	if U == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	cg = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c != 0 {
		goto aT
	}
	F = 0
	G = 28
	H = cg
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fI {
		goto p
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fJ
	if fJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	fM = m.G1
	Fn6174(m, fM+14637, G, fM+1945)
	a = m.M
	bU = 0
	bV = F
	bW = H
aU:
	if bV == 0 {
		a7 = bU
		T = bW
		goto r
	}
	an = bU
	ao = bV
	ap = bW
s:
	fN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fN {
		a7 = an
		T = ap
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fO
	if fO != 0 {
		a7 = an
		T = ap
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	a7 = an
	T = ap
r:
	if T == 0 {
		goto t
	}
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto t
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fQ
	if fQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	m.G0 = b + 96
	return a7
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a4 == 0 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fG {
		goto u
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fH
	if fH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	F = p
	G = r
	H = q
	goto c
y:
	fF = 0
	p = fF
	q = fF
	r = 28
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE + 1
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[155])))
	an = jx
	ao = c
	ap = at
	goto s
C:
	jv = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[155])))
	fC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741824 <= fC {
		an = bT
		ao = c
		ap = at
		goto s
	}
	fD = bT
	fE = fC
	goto B
d:
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto D
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	p = fx
	q = fy
	r = fz
	goto a
aM:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto F
	}
	fV = m.G17
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, bZ, fW)
	a = m.M
	if fX != 0 {
		goto aV
	}
	b0 = 0
	fw = b + 88
	fx = b0
	fy = b0
	fz = 28
	goto E
F:
	a9 = Fn6175(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	if a9 == 0 {
		goto y
	}
	N = a9
	goto aO
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aP:
	f1 = m.Env.PyObject_GetAttr(m, N, b1)
	a = m.M
	y = f1
	goto aQ
aR:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b6 + 1
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b7 + 1
aX:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	U = bb
	ar = ba
	ca = 2
	cb = b + 48
	goto aS
aT:
	ch = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[151])))
	bc = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[156])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bc, f8)
	a = m.M
	if as == 0 {
		goto aY
	}
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ci + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	z = as
a0:
	gc = m.G12
	if z == gc {
		goto H
	}
	gd = m.G11
	if z == gd {
		goto H
	}
	ge = m.G5
	if z != ge {
		goto a1
	}
H:
	gf = m.G12
	cn = base.B2i32(z == gf)
a2:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto I
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	if cn == at {
		goto a3
	}
	gg = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[155])))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= cq {
		an = be
		ao = c
		ap = at
		goto s
	}
	fD = be
	fE = cq
	goto B
aY:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto J
	}
	f9 = m.G17
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cj, ga)
	a = m.M
	if gb != 0 {
		goto a4
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	F = c
	G = 30
	H = ck
	goto c
J:
	bd = Fn6175(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	if bd != 0 {
		z = bd
		goto a0
	}
	F = c
	G = 30
	H = cg
	goto c
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
a1:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if cl <= cm {
		cn = cm
		goto a2
	}
	p = c
	q = cl
	r = 30
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	gh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[157])))
	gi = m.G5
	if au != gi {
		goto a6
	}
	gj = m.G5
	if c != gj {
		goto f
	}
	goto d
K:
	if cw != 0 {
		goto d
	}
	gu = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[158])))
	if c == cx {
		goto d
	}
	gv = m.G5
	if c == gv {
		goto a7
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G25
	if gw != gx {
		goto a8
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gy != 1 {
		goto L
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = av & 32
	cy = int32(uint32(av)>>2) & 7
	if cy == 1 {
		goto a9
	}
	if cy != 2 {
		goto ba
	}
	if bh == 0 {
		goto bb
	}
	if av&64 != 0 {
		goto bc
	}
	cz = 28
bd:
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(c+cz))))
	aw = gz
g:
	if aw == 49 {
		goto d
	}
L:
	gI = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[159])))
	cG = m.G5
	if cF == cG {
		bj = cG
		goto v
	}
	V = cF
be:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G23
	if bi == gL {
		goto M
	}
	gM = m.G24
	if bi != gM {
		goto bf
	}
	if c != V {
		bj = V
		goto v
	}
	ax = 1
h:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto N
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if ax != 0 {
		goto C
	}
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[160])))
	W = Fn6172(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	if W != 0 {
		goto bg
	}
	F = c
	G = 35
	H = 0
	goto c
f:
	cs = 33
	A = m.Env.PyObject_RichCompare(m, c, au, int32(2))
	a = m.M
	if A != 0 {
		goto bh
	}
	p = c
	q = 0
	r = cs
	goto a
a6:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = m.G23
	if bf == gk {
		goto f
	}
	gl = m.G24
	if bf != gl {
		goto bi
	}
	if c == au {
		goto d
	}
	goto f
bi:
	gm = m.G25
	if bf != gm {
		goto f
	}
	if c == au {
		goto d
	}
	gn = m.Env.PyUnicode_Equal(m, c, au)
	a = m.M
	cw = base.B2i32(gn != 0)
	goto K
bh:
	gp = m.G12
	if A == gp {
		goto O
	}
	gq = m.G11
	if A == gq {
		goto O
	}
	gr = m.G5
	if A != gr {
		goto bj
	}
O:
	gs = m.G12
	bg = base.B2i32(A == gs)
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cv = 0
	if bg < cv {
		p = c
		q = cv
		r = cs
		goto a
	}
	cw = bg
	goto K
bj:
	gt = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bg = gt
	goto bk
v:
	cI = 33
	B = m.Env.PyObject_RichCompare(m, c, bj, int32(2))
	a = m.M
	if B != 0 {
		goto bl
	}
	p = c
	q = 0
	r = cI
	goto a
a7:
	gJ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[159])))
	gK = m.G5
	if cH != gK {
		V = cH
		goto be
	}
	ax = 1
	goto h
a8:
	cD = 0
	gH = m.Env.PyObject_RichCompare(m, c, cx, int32(2))
	a = m.M
	cE = Fn6214(m, gH)
	a = m.M
	if cD <= cE {
		goto bm
	}
	p = c
	q = cD
	r = 33
	goto a
ba:
	if bh == 0 {
		goto bn
	}
	if av&64 != 0 {
		goto bo
	}
	cB = 28
bp:
	cC = c + cB
bq:
	gG = *(*int32)(unsafe.Add(a, uint32(cC)))
	aw = gG
	goto g
bb:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(gD))))
	aw = gE
	goto g
a9:
	if bh == 0 {
		goto br
	}
	if av&64 != 0 {
		goto bs
	}
	cA = 28
bt:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(c+cA))))
	aw = gA
	goto g
bc:
	cz = 20
	goto bd
br:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	aw = gC
	goto g
bs:
	cA = 20
	goto bt
bn:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cC = gF
	goto bq
bo:
	cB = 20
	goto bp
bm:
	if cE != 0 {
		goto d
	}
	goto L
M:
	bj = V
	goto v
bf:
	gN = m.G25
	if bi != gN {
		goto M
	}
	if c == V {
		ax = 1
		goto h
	}
	gO = m.Env.PyUnicode_Equal(m, c, V)
	a = m.M
	ax = base.B2i32(gO != 0)
	goto h
bl:
	gP = m.G12
	if B == gP {
		goto Q
	}
	gQ = m.G11
	if B == gQ {
		goto Q
	}
	gR = m.G5
	if B != gR {
		goto bu
	}
Q:
	gS = m.G12
	bk = base.B2i32(B == gS)
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cL = 0
	if bk < cL {
		p = c
		q = cL
		r = cI
		goto a
	}
	ax = bk
	goto h
bu:
	gT = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bk = gT
	goto bv
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	gW = m.G5
	if W != gW {
		aG = cQ
		goto T
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		goto bw
	}
	F = c
	G = 36
	H = 0
	goto c
b:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	jh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6164(m, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn6164(m, w)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6164(m, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	Fn6164(m, x)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6164(m, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	Fn6222(m, a3, b+24, b+28, b+32)
	a = m.M
	Fn6218(m, a3, b+72, b+76, b+80)
	a = m.M
	ft = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[151])))
	jl = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[156])))
	jm = m.G11
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6221(m, a3, jo, jp, jq)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if -1 < jn {
		goto bx
	}
	Fn6164(m, fu)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6164(m, jr)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6164(m, js)
	a = m.M
	fv = 54
by:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	fw = b + 32
	fx = c
	fy = u
	fz = fv
	goto E
U:
	je = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6221(m, aD, je, jf, jg)
	a = m.M
	u = d
	v = fs
	w = e
	x = 0
	goto b
e:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	Fn6164(m, ak)
	a = m.M
	Fn6164(m, af)
	a = m.M
	Fn6164(m, ag)
	a = m.M
	Fn6164(m, ae)
	a = m.M
	Fn6164(m, aj)
	a = m.M
	Fn6164(m, ai)
	a = m.M
	Fn6222(m, a2, b+32, b+28, b+24)
	a = m.M
	Fn6218(m, a2, b+44, b+40, b+36)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fq {
		goto V
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fr
	if fr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6221(m, a2, i8, i9, ja)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6223(m, a2, jb, jc, jd)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	fs = ah
	goto U
W:
	fp = 0
	ae = fp
	af = fl
	ag = f
	ah = fm
	ai = fn
	aj = fo
	ak = fp
	goto e
X:
	fk = 0
	fl = fj
	fm = 49
	fn = fk
	fo = fk
	goto W
Y:
	fl = j
	fm = 50
	fn = 0
	fo = o
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[160])))
	L = Fn6172(m, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	if L != 0 {
		goto bz
	}
	p = c
	q = aG
	r = 56
	goto a
bw:
	cR = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[151])))
	gY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[160])))
	gZ = m.Env.PyDict_SetItem(m, gX, gY, X)
	a = m.M
	if !(cR <= gZ) {
		p = c
		q = cR
		r = 36
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	cV = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[151])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[156])))
	g2 = m.G12
	g3 = m.Env.PyDict_SetItem(m, g0, g1, g2)
	a = m.M
	if !(bl <= g3) {
		F = c
		G = 38
		H = bl
		goto c
	}
	ay = 40
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[161])))
	C = Fn6172(m, g5)
	a = m.M
	if C != 0 {
		goto bA
	}
	di = 0
bB:
	dj = 0
	u = dj
	v = ay
	w = dj
	x = di
	goto b
i:
	fR = 16
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	n = dm
	s = aO
j:
	if az != 0 {
		goto bC
	}
	hf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hg = m.G37
	dn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hf != hg {
		goto bD
	}
	if dn <= s {
		goto k
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(hh+s<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	if do < 1073741824 {
		dq = do
		br = bp
		goto aa
	}
	aP = bp
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	d = aP
	aA = s + 1
bE:
	if n == 0 {
		goto w
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto w
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	hp = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[162])))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dz == dx {
		goto bF
	}
	hr = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, d, dy)
	a = m.M
	O = hr
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	bt = 0
	if O == bt {
		aQ = bt
		goto l
	}
	dA = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[151])))
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
	hu = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ht, bu, hu)
	a = m.M
	if aB == 0 {
		goto bH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = aB
bJ:
	bw = 0
	dE = m.Env.PySequence_Contains(m, aC, O)
	a = m.M
	if dE < bw {
		aQ = bw
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dF {
		goto ac
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dG
	if dG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if dE == 1 {
		n = d
		s = aA
		goto j
	}
	hy = m.G5
	if c == hy {
		goto ae
	}
	hz = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[163])))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dK == 0 {
		goto bK
	}
	hB = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	P = hB
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	if P != 0 {
		goto bM
	}
	u = d
	v = 43
	w = e
	x = bw
	goto b
af:
	if 1073741823 < bo {
		aO = aL
		e = aM
		az = aN
		goto i
	}
	dl = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dl
	if dl != 0 {
		aO = aL
		e = aM
		az = aN
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aO = aL
	e = aM
	az = aN
	goto i
bN:
	hd = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hd)+112))
	if dk != 0 {
		goto bO
	}
	u = 0
	v = ay
	w = aK
	x = dh
	goto b
bA:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[164])))
	Y = Fn6172(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if Y == 0 {
		cW = 0
		u = cW
		v = ay
		w = C
		x = cW
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g9 = m.G22
	if g8 == g9 {
		goto bP
	}
	c1 = b + 52
	c2 = -2147483648
	Z = C
	aJ = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	ha = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	if I == 0 {
		db = Z
		dc = aJ
		goto bR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c3 + 1
bS:
	l = m.Env.PyObject_Vectorcall(m, Z, c1, c2, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	Fn6164(m, aJ)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	if l != 0 {
		goto bT
	}
	da = 0
	db = da
	dc = da
bR:
	u = 0
	v = ay
	w = db
	x = dc
	goto b
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cX {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cX + 1
bU:
	cY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cY {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cY + 1
bV:
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	c1 = b + 48
	c2 = 1
	Z = bm
	aJ = bn
	goto bQ
bT:
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hb = m.G37
	if dd == hb {
		goto bW
	}
	hc = m.G32
	if dd != hc {
		goto bX
	}
bW:
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if de <= 1073741823 {
		goto bY
	}
	aO = 0
	e = l
	az = 0
	goto i
bX:
	dh = 0
	aK = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aK != 0 {
		goto bN
	}
	di = dh
	goto bB
bY:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = df
	dg = 0
	bo = df
	aL = dg
	aM = l
	aN = dg
	goto af
bO:
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	bo = he
	aL = -1
	aM = aK
	aN = dk
	goto af
k:
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	du = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[151])))
	hm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[156])))
	hn = m.G11
	ho = m.Env.PyDict_SetItem(m, hl, hm, hn)
	a = m.M
	if 0 <= ho {
		aG = n
		goto T
	}
	p = c
	q = n
	r = 54
	goto a
bC:
	bs = m.T0[az].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs != 0 {
		d = bs
		aA = s
		goto bE
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto k
	}
	hi = m.G27
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn6215(m, dr, hj)
	a = m.M
	if hk != 0 {
		goto bZ
	}
	u = n
	v = ay
	w = e
	x = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(br))) = dq + 1
	aP = br
	goto ab
bD:
	if dn <= s {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e+fR+s<<2)))
	dp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dp {
		aP = bq
		goto ab
	}
	dq = dp
	br = bq
	goto aa
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bF:
	hs = m.Env.PyObject_GetAttr(m, d, dy)
	a = m.M
	O = hs
	goto bG
ae:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6216(m, aD, b+80, b+76, b+72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dW + 1
b0:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dX
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, hG, b+12, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto al
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	if Q == d0 {
		goto m
	}
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[160])))
	ab = Fn6172(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if ab == 0 {
		goto m
	}
	hJ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[162])))
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if d2 == 0 {
		goto b1
	}
	hL = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, d, d1)
	a = m.M
	R = hL
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	if R == 0 {
		goto m
	}
	hN = m.Env.PyObject_SetItem(m, ab, R, Q)
	a = m.M
	if hN < 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	hO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6164(m, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	hP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6164(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6164(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	n = d
	s = aA
	goto j
bK:
	hC = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	P = hC
	goto bL
l:
	u = d
	v = 41
	w = e
	x = aQ
	goto b
bH:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ap
	}
	hv = m.G17
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_GivenExceptionMatches(m, dC, hw)
	a = m.M
	if hx != 0 {
		goto b3
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	aQ = dD
	goto l
ap:
	bv = Fn6175(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	if bv == 0 {
		aQ = bt
		goto l
	}
	aC = bv
	goto bJ
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bM:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
b4:
	dM = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, hE, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dP
	if aa == 0 {
		u = d
		v = 43
		w = e
		x = dP
		goto b
	}
	dQ = 0
	dR = m.Env.PySequence_Contains(m, aa, P)
	a = m.M
	if !(dQ <= dR) {
		u = d
		v = 43
		w = e
		x = dQ
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		goto ar
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto as
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if dR == 1 {
		n = d
		s = aA
		goto j
	}
	goto ae
m:
	Fn6164(m, Q)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	hR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6164(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	hS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6164(m, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	if d9 == aE {
		ea = aE
		goto b5
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = hT
b5:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.G3
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = Fn6217(m, ea, hX, hV)
	a = m.M
	if hY != 0 {
		goto b6
	}
	fs = 46
	goto U
b1:
	hM = m.Env.PyObject_GetAttr(m, d, d1)
	a = m.M
	R = hM
	goto b2
b6:
	eb = m.G1
	Fn6174(m, eb+14637, 46, eb+1945)
	a = m.M
	Fn6218(m, aD, b+92, b+88, b+84)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
b7:
	bx = 48
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[169])))
	J = Fn6172(m, h0)
	a = m.M
	if J != 0 {
		goto b8
	}
	aS = 0
	bA = aS
	bB = aS
	bC = bx
	bD = aS
	bE = aS
at:
	eq = 0
	ae = bA
	af = eq
	ag = bB
	ah = bC
	ai = bD
	aj = bE
	ak = eq
	goto e
n:
	ir = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[163])))
	is = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if et == 0 {
		goto b9
	}
	it = m.T0[et].(func(*base.Module, int32, int32) int32)(m, d, es)
	a = m.M
	h = it
ca:
	if h == 0 {
		fj = j
		goto X
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iv = m.G25
	if bG != iv {
		goto cb
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu <= 1073741823 {
		goto cc
	}
	o = h
x:
	iI = m.G1
	aX = m.Env.PyObject_Repr(m, k)
	a = m.M
	if aX == 0 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[170])))
	iK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	iL = m.G25
	if iK == iL {
		K = aX
		goto cd
	}
	ex = Fn6219(m, aX, iJ)
	a = m.M
	if ex == 0 {
		goto Y
	}
	K = ex
cd:
	ey = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	ez = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	iO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bJ = 25
	bK = 31
	bL = 2
	bM = 7
	eB = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ac = Fn6220(m, b+48, iO+iP+iQ+75, eA<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(eA)>>(uint(bL)%32))&bM|(ez<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(ez)>>(uint(bL)%32))&bM)|(eB<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(eB)>>(uint(bL)%32))&bM))
	a = m.M
	if ac != 0 {
		goto ce
	}
	eC = 0
	ae = K
	af = j
	ag = f
	ah = 49
	ai = eC
	aj = o
	ak = eC
	goto e
au:
	if 1073741823 < bF {
		j = aU
		goto n
	}
	er = bF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		j = aU
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = aU
	goto n
cf:
	iq = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = aT
	bF = iq
	goto au
b8:
	h1 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[173])))
	h2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if ee == 0 {
		goto cg
	}
	h3 = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, J, ed)
	a = m.M
	f = h3
ch:
	if f != 0 {
		goto ci
	}
	aF = 0
	ae = aF
	af = J
	ag = aF
	ah = bx
	ai = aF
	aj = aF
	ak = aF
	goto e
cg:
	h4 = m.Env.PyObject_GetAttr(m, J, ed)
	a = m.M
	f = h4
	goto ch
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	h5 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[174])))
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ei == 0 {
		goto cj
	}
	h7 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, k, eh)
	a = m.M
	D = h7
ck:
	if D != 0 {
		goto cl
	}
	by = 0
	bA = by
	bB = f
	bC = 49
	bD = by
	bE = by
	goto at
cj:
	h8 = m.Env.PyObject_GetAttr(m, k, eh)
	a = m.M
	D = h8
	goto ck
cl:
	h9 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[175])))
	ia = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if ek == 0 {
		goto cm
	}
	ib = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, D, ej)
	a = m.M
	g = ib
cn:
	if g == 0 {
		fj = D
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	id = m.G25
	if bz != id {
		goto co
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if en <= 1073741823 {
		goto cp
	}
	j = g
	goto n
cm:
	ic = m.Env.PyObject_GetAttr(m, D, ej)
	a = m.M
	g = ic
	goto cn
co:
	ie = m.G24
	if bz != ie {
		goto cq
	}
	ig = m.G24
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aT = ii
ax:
	if aT != 0 {
		goto cf
	}
	ep = 0
	bA = g
	bB = f
	bC = 49
	bD = ep
	bE = ep
	goto at
cp:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	aU = g
	bF = eo
	goto au
cq:
	ij = m.G23
	if bz == ij {
		ik = m.G23
		il = *(*int32)(unsafe.Add(a, uint32(ik)+44))
		im = m.T0[il].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aT = im
		goto ax
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[170])))
	ip = m.Env.PyObject_Format(m, g, io)
	a = m.M
	aT = ip
	goto ax
b9:
	iu = m.Env.PyObject_GetAttr(m, d, es)
	a = m.M
	h = iu
	goto ca
ay:
	if 1073741823 < bI {
		o = aW
		goto x
	}
	ew = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ew
	if ew != 0 {
		o = aW
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = aW
	goto x
cb:
	iw = m.G24
	if bG != iw {
		goto cr
	}
	ix = m.G24
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+44))
	iz = m.T0[iy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aV = iz
az:
	if aV != 0 {
		goto cs
	}
	bH = 0
	ae = h
	af = j
	ag = f
	ah = 49
	ai = bH
	aj = bH
	ak = bH
	goto e
cc:
	ev = eu + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	bI = ev
	aW = h
	goto ay
cr:
	iA = m.G23
	if bG == iA {
		iB = m.G23
		iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
		iD = m.T0[iC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aV = iD
		goto az
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[170])))
	iG = m.Env.PyObject_Format(m, h, iF)
	a = m.M
	aV = iG
	goto az
cs:
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = iH
	aW = aV
	goto ay
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eD {
		goto aA
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	iR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iS = m.G22
	if iR == iS {
		goto ct
	}
	eN = -2147483647
	ad = f
	eO = b + fR
	aY = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	eP = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iT
	S = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[177])))
	if S == 0 {
		eX = ad
		eY = ac
		eZ = aY
		goto cv
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ + 1
cw:
	aZ = m.Env.PyObject_Vectorcall(m, ad, eO, eN, S)
	a = m.M
	Fn6164(m, aY)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aF:
	if aZ != 0 {
		goto cx
	}
	bP = 0
	eX = bP
	eY = bP
	eZ = bP
cv:
	bQ = 0
	ae = bQ
	af = bQ
	ag = eX
	ah = bx
	ai = eY
	aj = bQ
	ak = eZ
	goto e
ct:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eJ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eJ + 1
cy:
	eK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eK {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eK + 1
cz:
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eL {
		goto aG
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eM
	if eM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	eN = 2
	ad = bN
	eO = b + 12
	aY = bO
	goto cu
cx:
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto aH
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aH:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn6164(m, iU)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	iV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6164(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	iW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6164(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	iX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6221(m, aD, iX, iY, iZ)
	a = m.M
	n = d
	s = aA
	goto j
bz:
	i2 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[178])))
	i3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if e5 == 0 {
		goto cA
	}
	i4 = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, L, e4)
	a = m.M
	t = i4
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	e6 = 56
	if t == 0 {
		F = c
		G = e6
		H = aG
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i7 = m.G22
	if i6 == i7 {
		goto cC
	}
	fd = b + 16
	aH = t
	bS = 0
	fe = -2147483648
cD:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	fg = Fn6194(m, aH, fd, fe)
	a = m.M
	Fn6164(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ff
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if fg != 0 {
		bU = fg
		bV = c
		bW = aG
		goto aU
	}
	F = c
	G = e6
	H = aG
	goto c
cA:
	i5 = m.Env.PyObject_GetAttr(m, L, e4)
	a = m.M
	t = i5
	goto cB
cC:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e9 + 1
cE:
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fa + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	fb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fb {
		goto aL
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fc
	if fc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fd = b + 12
	aH = a1
	bS = a0
	fe = 1
	goto cD
bx:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6223(m, a3, fu, jt, ju)
	a = m.M
	fv = v
	goto by
}
func Fn7218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, gt, b, bJ, bK, bL, cD, bM, cE, bN, cF, bO, cG, bP, cH, gu int32
	var gv, cI, gw, cJ, gx, cK, af, gy, bQ, gz, bR, gA, bS, gB, a0, cL int32
	var bT, bU, cM, bV, cN, bW, cO, bX, cP, gC, cQ, gD, cR, ar, gE, cS int32
	var cT, gF, gG, gH, L, cU, gI, gJ, c, f, gK, bY, gL, as, cV, cW int32
	var gM, gN, gO, cX, bZ, cY, y, gP, gQ, a1, b0, cZ, c0, c1, c2, at int32
	var c3, ag, c4, gR, gS, i, c5, c6, c7, c8, c9, gT, b1, gU, au, da int32
	var db, gV, gW, gX, dc, p, gY, gZ, b2, b3, dd, de, df, dg, av, ah int32
	var dh, di, g0, g1, g2, dj, dk, dl, dm, l, aw, g3, dn, g4, do, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, dp, hh, ax, dq, hi int32
	var hj, dr, hk, b4, b5, ay, hl, d, b6, ds, q, az, hm, hn, dt, ho int32
	var hp, hq, hr, b7, hs, ht, du, hu, r, hv, hw, hx, hy, hz, a2, dv int32
	var dw, hA, dx, hB, dy, hC, hD, a3, b8, dz, dA, dB, dC, aA, a4, b9 int32
	var hE, hF, hG, dD, hH, ca, hI, hJ, dE, hK, s, hL, hM, hN, hO, hP int32
	var a5, dF, dG, hQ, dH, hR, hS, hT, hU, hV, hW, dI, hX, dJ, hY, hZ int32
	var h0, h1, h2, dK, h3, dL, h4, h5, h6, h7, h8, t, h9, ia, ib, ic int32
	var id, a6, dM, dN, cb, cc, z, dO, ie, ig, ih, A, ii, aB, ai, aj int32
	var dP, ij, aC, ik, il, cd, im, in, io, dQ, u, ip, iq, ir, is, it int32
	var ce, dR, dS, dT, iu, aD, dU, dV, dW, iv, iw, ix, cf, a7, dX, iy int32
	var iz, dY, dZ, d0, iA, iB, iC, iD, iE, iF, d1, d2, d3, d4, iG, j int32
	var d5, iH, iI, d6, iJ, aE, cg, d7, d8, d9, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, ak, N, ea, eb, ec, ed, iS, aF, iT, iU, ch, iV, iW, iX int32
	var iY, ee, v, iZ, i0, i1, i2, i3, ci, ef, eg, eh, ei, ej, i4, cj int32
	var i5, aG, ek, el, i6, i7, i8, em, O, al, en, eo, ep, eq, i9, ck int32
	var ja, aH, er, es, jb, jc, jd, et, P, a8, eu, ev, ew, ex, ey, ez int32
	var je, jf, a9, eA, eB, cl, g, eC, jg, cm, jh, aI, eD, eE, ji, jj int32
	var jk, cn, co, eF, B, jl, jm, ba, cp, eG, eH, eI, eJ, eK, am, aJ int32
	var eL, e, eM, eN, eO, eP, bb, aK, eQ, jn, jo, eR, eS, aL, eT, jp int32
	var cq, bc, eU, jq, eV, cr, eW, eX, aM, jr, js, jt, ju, cs, eY, eZ int32
	var jv, jw, jx, aN, e0, bd, e1, ct, e2, e3, cu, e4, e5, aO, aP, aQ int32
	var e6, e7, h, e8, e9, jy, be, aR, jz, fa, jA, an, jB, aS, jC, jD int32
	var fb, fc, fd, fe, ff, fg, Q, R, S, fh, fi, jE, cv, jF, aT, fj int32
	var fk, jG, jH, jI, fl, w, jJ, jK, cw, cx, fm, fn, fo, fp, fq, ao int32
	var aU, fr, fs, ft, fu, fv, fw, fx, cy, cz, bf, fy, fz, jL, jM, jN int32
	var jO, jP, C, fA, T, U, V, cA, fB, fC, D, E, bg, aV, W, bh int32
	var bi, bj, bk, ap, bl, fD, fE, fF, fG, bm, fH, fI, X, n, F, o int32
	var x, G, H, I, J, Y, K, bn, fJ, fK, fL, fM, fN, fO, fP, cB int32
	var bo, bp, bq, br, bs, bt, bu, bv, fQ, fR, Z, k, aa, ab, ac, ad int32
	var ae, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bw, f2, f3, bx, f4 int32
	var f5, by, f6, f7, bz, f8, f9, bA, ga, gb, bB, bC, jQ, jR, jS, bD int32
	var gc, gd, bE, ge, gf, bF, gg, gh, bG, gi, gj, bH, gk, gl, gm, aW int32
	var aX int32
	var gn, jT, jU, jV, jW, jX, gp, gq, gr, gs int64
	var jY, jZ, j0, j1, j2, aq, cC, j3, j4, aY, aZ, j5 float64
	_, _, _, _, _, _ = gE, gH, ju, jx, jP, jS
	bI = 0
	gn = 0
	gt = m.G0
	b = gt - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gn
	bJ = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jV
	if l3 == bI {
		goto ac
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto w
	}
	if bK == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 39849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 21106
	gE = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aZ
	}
	cS = ar + 4536
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	if l2 < 4 {
		goto a1
	}
	cT = 5
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	gF = m.G13
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, ar+104387, b)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bE == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
x:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
y:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bG == 0 {
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gi {
		goto z
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gj
	if gj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
z:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bH == 0 {
		goto A
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gk {
		goto A
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gl
	if gl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
A:
	gm = m.G1
	Fn7028(m, gm+39831, 321, gm+1830)
	a = m.M
	aW = 0
	aX = b
l:
	m.G0 = aX + 176
	return aW
w:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bD == 0 {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC + 39849
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC + 21106
	jQ = m.G13
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bC+104387, b+80)
	a = m.M
	goto w
d:
	cU = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[182])))
	bY = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[183])))
	gL = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bY, gL)
	a = m.M
	if as == 0 {
		goto a3
	}
	cV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	y = as
a5:
	gP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gQ = m.G22
	if gP == gQ {
		goto a6
	}
	at = y
	c3 = b + 116
	ag = 0
	c4 = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gS
	i = Fn7021(m, at, c3, c4)
	a = m.M
	if ag == 0 {
		goto B
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if i != 0 {
		goto a8
	}
	fH = 0
	fI = 325
a9:
	X = 0
	n = X
	F = X
	o = fH
	x = b
	G = X
	H = X
	I = X
	J = X
	Y = fI
	K = X
f:
	bn = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if bn == 0 {
		goto C
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fJ {
		goto C
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fK
	if fK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto D
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if o == 0 {
		goto E
	}
	fN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fN {
		goto E
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	fP = m.G1
	Fn7028(m, fP+39831, Y, fP+1830)
	a = m.M
	cB = 0
	if F == cB {
		Z = cB
		k = x
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto F
	}
	bo = cB
	bp = F
	bq = x
	br = G
	bs = H
	bt = I
	bu = J
	bv = K
ba:
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		Z = bo
		k = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		Z = bo
		k = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Z = bo
	k = bq
	aa = br
	ab = bs
	ac = bt
	ad = bu
	ae = bv
F:
	if ad == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fU {
		goto H
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fV
	if fV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if ae == 0 {
		goto I
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto I
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	if aa == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if bw == 0 {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f2 {
		goto L
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f3
	if f3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
L:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if bx == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(k)+152))
	if by == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
N:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if bz == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
O:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if bA == 0 {
		aW = Z
		aX = k
		goto l
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ga {
		aW = Z
		aX = k
		goto l
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb
	if gb != 0 {
		aW = Z
		aX = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aW = Z
	aX = k
	goto l
ac:
	switch l2 + -4 {
	case 0:
		bT = bI
		goto aj
	case 1:
		goto bb
	default:
		goto aY
	}
ad:
	gu = m.G1
	gv = Fn7161(m, l3, l1+l2<<2, b+112, b+144, l2, bK, gu+39849)
	a = m.M
	if gv < 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cI != 0 {
		af = cI
		goto bc
	}
	gw = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cJ {
		goto bd
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = cJ + 1
bd:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	af = cK
bc:
	if 3 < uint32(l2) {
		L = af
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if gy != 0 {
		goto be
	}
	bB = l2
	goto m
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bP
	goto ad
af:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cG {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cG + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bO
	goto ae
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cF + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	goto af
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cE {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cE + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	goto ag
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	goto ah
be:
	bQ = l2 + 1
	if bQ == 4 {
		L = af
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b+144+bQ<<2)))
	if gz == 0 {
		bB = bQ
		goto m
	}
	bR = l2 + 2
	if bR == 4 {
		L = af
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b+144+bR<<2)))
	if gA == 0 {
		bB = bR
		goto m
	}
	bS = l2 + 3
	if bS == 4 {
		L = af
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b+144+bS<<2)))
	if gB == 0 {
		bB = bS
		goto m
	}
	L = af
	goto d
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cN {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cN + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cP + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bX
	if bT != 0 {
		L = bT
		goto d
	}
	gC = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < cQ {
		goto bo
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = cQ + 1
bo:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	L = cR
	goto d
bb:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	bT = a0
	goto aj
aZ:
	cS = ar + 5039
	goto a0
a1:
	cT = 4
	goto a2
a3:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto ak
	}
	gM = m.G17
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cW, gN)
	a = m.M
	if gO != 0 {
		goto bq
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	cY = cX
br:
	fH = cY
	fI = 325
	goto a9
ak:
	bZ = Fn7031(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bZ
	if bZ != 0 {
		y = bZ
		goto a5
	}
	cY = 0
	goto br
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cZ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cZ + 1
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c0 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	at = a1
	c3 = b + 112
	ag = b0
	c4 = 3
	goto a7
a8:
	c9 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[182])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[183])))
	gU = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gT, b1, gU)
	a = m.M
	if au == 0 {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		p = au
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = da + 1
	p = au
am:
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gZ = m.G22
	if gY == gZ {
		goto bv
	}
	av = p
	ah = 0
	dh = b + 116
	di = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g1
	g2 = Fn7021(m, av, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g2
	if ah == 0 {
		goto P
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
an:
	l = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if l == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g3 = m.G23
	if aw != g3 {
		goto bx
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		d = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dn + 1
	d = f
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		q = b6
		goto by
	}
	ds = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	q = ds
by:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G23
	if az != hm {
		goto bz
	}
	hn = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	ho = m.G23
	if dt != ho {
		goto bA
	}
	hp = m.G5
	j3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j4 = *(*float64)(unsafe.Add(a, uint32(hp)+8))
	if base.F64_ne(j3, j4) != 0 {
		goto a
	}
	aB = q
n:
	ai = aB
	aj = c
o:
	if 1073741823 < ai {
		goto ao
	}
	dP = ai + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dP
	if dP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
bB:
	iv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iw = m.G24
	ix = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[185])))
	if iv != iw {
		goto bC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7&1 == 0 {
		goto bD
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		dY = cf
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dX + 1
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[185])))
	dY = iz
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	aE = d
	cg = a7
	d7 = dY
bF:
	if cg&-8 != 8 {
		goto bG
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cg&3 != 0 {
		goto bH
	}
	d9 = d8
bI:
	iK = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(d9), float64(360)))
	a = m.M
	ak = aE
	N = iK
S:
	if N == 0 {
		goto ap
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		g = N
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed == 0 {
		cl = N
		goto T
	}
	g = N
g:
	eC = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[182])))
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[186])))
	jh = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cm, jh)
	a = m.M
	if aI == 0 {
		goto bJ
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eD + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	B = aI
bL:
	jl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jm = m.G22
	if jl == jm {
		goto bM
	}
	eK = b + 112 | 4
	am = 0
	aJ = B
	eL = -2147483645
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	e = Fn7021(m, aJ, eK, eL)
	a = m.M
	if am == 0 {
		goto U
	}
	eM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ar:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bb
	aK = 336
	if e != 0 {
		goto bO
	}
	T = 0
	U = bb
	V = aK
h:
	cA = 0
	n = T
	F = i
	o = U
	x = b
	G = cA
	H = g
	I = cA
	J = l
	Y = V
	K = cA
	goto f
p:
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	if W == 0 {
		goto V
	}
	fF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fF {
		goto V
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fG
	if fG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	bm = 0
	n = bm
	F = bl
	o = bh
	x = b
	G = bm
	H = bi
	I = bm
	J = bj
	Y = bk
	K = bm
	goto f
Q:
	aV = 0
	W = aV
	bh = aV
	bi = aV
	bj = aV
	bk = 325
	ap = i
	bl = aV
	goto p
bu:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bP
	}
	gV = m.G17
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, db, gW)
	a = m.M
	if gX == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dc = Fn7031(m, b1)
	a = m.M
	if dc == 0 {
		goto Q
	}
	p = dc
	goto am
bv:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dd {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dd + 1
bQ:
	de = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < de {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = de + 1
bR:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	av = b2
	ah = b3
	dh = b + 112
	di = 3
	goto bw
bx:
	g4 = m.G24
	if aw != g4 {
		goto bS
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(do) {
		goto bT
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = base.F64_convert_i32_s(g5 * (1 - do&3))
au:
	hh = m.Env.PyFloat_FromDouble(m, cC)
	a = m.M
	ax = hh
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ax
	dq = 327
	if ax != 0 {
		goto bV
	}
	b4 = 0
	b5 = dq
av:
	ay = 0
	n = ay
	F = i
	o = b4
	x = b
	G = ay
	H = ay
	I = ay
	J = l
	Y = b5
	K = ay
	goto f
bW:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d = hl
	goto R
j:
	if base.F64_ne(aq, float64(-1)) != 0 {
		cC = aq
		goto au
	}
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		cC = float64(-1)
		goto au
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	b4 = dp
	b5 = 327
	goto av
bT:
	j2 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	aq = j2
	goto j
bS:
	g6 = m.G25
	if aw != g6 {
		goto bX
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g7&64 == 0 {
		goto bY
	}
	g8 = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+112)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jY = Fn7213(m, f, g8, g9)
	a = m.M
	aq = jY
	goto j
bX:
	ha = m.G39
	if aw != ha {
		goto bZ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j0 = Fn7213(m, f, f+16, hb)
	a = m.M
	aq = j0
	goto j
bY:
	jZ = Fn7214(m, f)
	a = m.M
	aq = jZ
	goto j
bZ:
	hc = m.G40
	if aw == hc {
		hd = *(*int32)(unsafe.Add(a, uint32(f)+20))
		he = *(*int32)(unsafe.Add(a, uint32(f)+8))
		j1 = Fn7213(m, f, hd, he)
		a = m.M
		aq = j1
		goto j
	}
	hf = m.Env.PyNumber_Float(m, f)
	a = m.M
	ax = hf
	goto bU
bV:
	hi = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hj = m.G23
	if hi == hj {
		d = ax
		goto R
	}
	dr = 0
	hk = Fn7219(m, b+172)
	a = m.M
	if dr <= hk {
		goto bW
	}
	b4 = dr
	b5 = dq
	goto av
b:
	bg = 0
	n = bg
	F = i
	o = D
	x = b
	G = bg
	H = d
	I = bg
	J = l
	Y = E
	K = bg
	goto f
W:
	D = 0
	E = 328
	goto b
aw:
	D = 0
	E = fC
	goto b
ap:
	D = 0
	E = 329
	goto b
q:
	D = 0
	E = 331
	goto b
ax:
	W = en
	bh = 0
	bi = d
	bj = l
	bk = 331
	ap = fB
	bl = i
	goto p
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = cl
	goto g
b0:
	iS = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[187])))
	iT = m.G5
	if aF != iT {
		goto b1
	}
	iU = m.G5
	if c != iU {
		goto r
	}
X:
	ej = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[182])))
	cj = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[188])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cj, i5)
	a = m.M
	if aG == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ek {
		O = aG
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ek + 1
	O = aG
ay:
	al = m.Env.PyNumber_Remainder(m, d, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	en = 0
	if al == en {
		fB = O
		goto ax
	}
	eo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eo {
		goto az
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ep
	if ep != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	eq = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[182])))
	ck = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[188])))
	ja = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, i9, ck, ja)
	a = m.M
	if aH == 0 {
		goto b3
	}
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < er {
		P = aH
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = er + 1
	P = aH
aA:
	a8 = m.Env.PyNumber_TrueDivide(m, al, P)
	a = m.M
	if a8 == 0 {
		fB = P
		goto ax
	}
	eu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		g = a8
		goto g
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez == 0 {
		cl = a8
		goto T
	}
	g = a8
	goto g
a:
	ij = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[189])))
	ik = m.G5
	if aC != ik {
		goto b4
	}
	il = m.G5
	if c != il {
		goto s
	}
	aD = 1
t:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto aD
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	if aD == dW {
		goto b0
	}
	goto bB
c:
	if A == 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = ii
	goto n
b5:
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+12))
	A = base.B2i32(ig-ih == 0)
	goto c
e:
	dO = 0
	if dO <= z {
		A = z
		goto c
	}
	D = dO
	E = 328
	goto b
Y:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	z = cc
	goto e
i:
	h8 = m.G5
	t = m.Env.PyObject_RichCompare(m, c, h8, int32(2))
	a = m.M
	if t == 0 {
		goto W
	}
	h9 = m.G12
	if t == h9 {
		goto aE
	}
	ia = m.G11
	if t == ia {
		goto aE
	}
	ib = m.G5
	if t != ib {
		goto b6
	}
aE:
	ic = m.G12
	a6 = base.B2i32(t == ic)
b7:
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		z = a6
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		z = a6
		goto e
	}
	cb = t
	cc = a6
	goto Y
bz:
	hA = m.G24
	if az != hA {
		goto b8
	}
	dx = m.G5
	if c == dx {
		ai = q
		aj = dx
		goto o
	}
	hB = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = m.G24
	if dy != hC {
		goto b9
	}
	hD = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if a3 != b8 {
		goto ca
	}
	aA = int32(uint32(a3) >> 3)
cb:
	if aA == 0 {
		aB = q
		goto n
	}
	if aA == 1 {
		goto b5
	}
	a4 = aA<<2 + 8
	b9 = aA
cc:
	hE = m.G5
	hF = *(*int32)(unsafe.Add(a, uint32(c+a4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hE+a4)))
	dD = hF - hG
	if uint32(b9) < 2 {
		goto cd
	}
	if dD == 0 {
		a4 = a4 + -4
		b9 = b9 + -1
		goto cc
	}
cd:
	A = base.B2i32(dD == 0)
	goto c
bA:
	hq = m.G24
	if dt != hq {
		goto i
	}
	hr = m.G5
	aY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(hr)+8))
	if 15 < uint32(b7) {
		goto ce
	}
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	if base.F64_ne(aY, base.F64_convert_i32_s(ht*(1-b7&3))) != 0 {
		goto a
	}
	aB = q
	goto n
ce:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aY)<<1) {
		goto a
	}
	du = b7 & 3
	if base.F64_ge(aY, float64(0)) == 0 {
		goto cf
	}
	if 1 < uint32(du) {
		goto a
	}
	if base.F64_lt(aY, float64(1.073741824e+09)) != 0 {
		goto a
	}
cg:
	hu = m.G5
	r = m.Env.PyObject_RichCompare(m, c, hu, int32(2))
	a = m.M
	if r == 0 {
		goto W
	}
	hv = m.G12
	if r == hv {
		goto aF
	}
	hw = m.G11
	if r == hw {
		goto aF
	}
	hx = m.G5
	if r != hx {
		goto ch
	}
aF:
	hy = m.G12
	a2 = base.B2i32(r == hy)
ci:
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		z = a2
		goto e
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw == 0 {
		cb = r
		cc = a2
		goto Y
	}
	z = a2
	goto e
cf:
	if du == 0 {
		goto a
	}
	if base.F64_gt(aY, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cg
ch:
	hz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	a2 = hz
	goto ci
b8:
	hQ = m.G25
	if az != hQ {
		goto cj
	}
	dH = m.G5
	if c == dH {
		ai = q
		aj = dH
		goto o
	}
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	hT = m.G25
	if hS != hT {
		goto i
	}
	hU = m.G5
	hV = m.Env.PyUnicode_Equal(m, c, hU)
	a = m.M
	A = base.B2i32(hV != 0)
	goto c
b9:
	hH = m.G23
	if dy != hH {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hI = m.G5
	aZ = *(*float64)(unsafe.Add(a, uint32(hI)+8))
	if 15 < uint32(ca) {
		goto ck
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(aZ, base.F64_convert_i32_s(hJ*(1-ca&3))) != 0 {
		aB = q
		goto n
	}
	goto a
ca:
	dz = 3
	dA = a3 & dz
	if dA != b8&dz {
		goto a
	}
	dB = 3
	dC = int32(uint32(a3) >> (uint(dB) % 32))
	if base.B2i32(dC-int32(uint32(b8)>>(uint(dB)%32)) != 0)&base.B2i32(dA != 1) != 0 {
		goto a
	}
	aA = dC
	goto cb
ck:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aZ)<<1) {
		goto a
	}
	dE = ca & 3
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto cl
	}
	if 1 < uint32(dE) {
		goto a
	}
	if base.F64_lt(aZ, float64(1.073741824e+09)) != 0 {
		goto a
	}
cm:
	hK = m.G5
	s = m.Env.PyObject_RichCompare(m, c, hK, int32(2))
	a = m.M
	if s == 0 {
		goto W
	}
	hL = m.G12
	if s == hL {
		goto aG
	}
	hM = m.G11
	if s == hM {
		goto aG
	}
	hN = m.G5
	if s != hN {
		goto cn
	}
aG:
	hO = m.G12
	a5 = base.B2i32(s == hO)
co:
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dF {
		z = a5
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dG
	if dG == 0 {
		cb = s
		cc = a5
		goto Y
	}
	z = a5
	goto e
cl:
	if dE == 0 {
		goto a
	}
	if base.F64_gt(aZ, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cm
cn:
	hP = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	a5 = hP
	goto co
cj:
	hW = m.G39
	if az != hW {
		goto cp
	}
	dI = m.G5
	if c == dI {
		ai = q
		aj = dI
		goto o
	}
	hX = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(hX)+4))
	hY = m.G39
	if dJ != hY {
		goto cq
	}
	hZ = Fn7220(m, c)
	a = m.M
	A = hZ
	goto c
cp:
	h2 = m.G40
	if az != h2 {
		goto i
	}
	dK = m.G5
	if c == dK {
		ai = q
		aj = dK
		goto o
	}
	h3 = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	h4 = m.G40
	if dL != h4 {
		goto cr
	}
	h5 = Fn7222(m, c)
	a = m.M
	A = h5
	goto c
cq:
	h0 = m.G40
	if dJ != h0 {
		goto i
	}
	h1 = Fn7221(m, c)
	a = m.M
	A = h1
	goto c
cr:
	h6 = m.G39
	if dL != h6 {
		goto i
	}
	h7 = Fn7223(m, c)
	a = m.M
	A = h7
	goto c
b6:
	id = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a6 = id
	goto b7
cs:
	iu = m.Env.PyUnicode_Equal(m, c, aC)
	a = m.M
	aD = base.B2i32(iu != 0)
	goto t
s:
	dQ = 328
	u = m.Env.PyObject_RichCompare(m, c, aC, int32(2))
	a = m.M
	if u == 0 {
		fC = dQ
		goto aw
	}
	ip = m.G12
	if u == ip {
		goto aH
	}
	iq = m.G11
	if u == iq {
		goto aH
	}
	ir = m.G5
	if u != ir {
		goto ct
	}
aH:
	is = m.G12
	ce = base.B2i32(u == is)
cu:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto aI
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	dT = 0
	if dT <= ce {
		aD = ce
		goto t
	}
	D = dT
	E = dQ
	goto b
b4:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = m.G23
	if cd == im {
		goto s
	}
	in = m.G24
	if cd != in {
		goto cv
	}
	if c != aC {
		goto s
	}
	aD = 1
	goto t
cv:
	io = m.G25
	if cd != io {
		goto s
	}
	if c != aC {
		goto cs
	}
	aD = 1
	goto t
ct:
	it = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ce = it
	goto cu
cw:
	iP = m.G23
	if d5 != iP {
		goto cx
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	iQ = m.Env.PyFloat_FromDouble(m, base.F64_div(j5, float64(360)))
	a = m.M
	ak = j
	N = iQ
	goto S
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	if j == 0 {
		goto ap
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iH = m.G24
	iI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[185])))
	if d5 != iH {
		goto cw
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = j
	cg = iJ
	d7 = d6
	goto bF
cy:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dZ != 0 {
		goto cz
	}
	d2 = d1
cA:
	d3 = 360
	d4 = base.I32_rem_s(d2, d3)
	iG = m.Env.PyLong_FromLong(m, d4>>31&d3+d4)
	a = m.M
	j = iG
	goto u
bC:
	iF = m.Env.PyNumber_Remainder(m, d, cf)
	a = m.M
	j = iF
	goto u
bD:
	dZ = a7 & 2
	d0 = int32(uint32(a7) >> 3)
	if d0 == 1 {
		goto cy
	}
	if d0 != 2 {
		goto cB
	}
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	gp = jW<<30 | jX
	if dZ != 0 {
		goto cC
	}
	gq = gp
cD:
	gr = 360
	gs = base.I64_rem_s(gq, gr)
	iA = m.Env.PyLong_FromLongLong(m, gs>>63&gr+gs)
	a = m.M
	j = iA
	goto u
cB:
	iB = m.G24
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+48))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	iE = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, d, cf)
	a = m.M
	j = iE
	goto u
cC:
	gq = 0 - gp
	goto cD
cz:
	d2 = 0 - d1
	goto cA
bG:
	iL = m.G24
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+48))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+120))
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, aE, d7)
	a = m.M
	ak = aE
	N = iO
	goto S
bH:
	d9 = 0 - d8
	goto bI
cx:
	iR = m.Env.PyNumber_TrueDivide(m, j, d6)
	a = m.M
	ak = j
	N = iR
	goto S
cE:
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[190])))
	a9 = Fn7224(m, d, jf, 1)
	a = m.M
	if a9 != 0 {
		goto cF
	}
	D = 0
	E = 334
	goto b
aJ:
	if ei == 0 {
		goto cE
	}
	goto X
r:
	ee = 330
	v = m.Env.PyObject_RichCompare(m, c, aF, int32(2))
	a = m.M
	if v == 0 {
		fC = ee
		goto aw
	}
	iZ = m.G12
	if v == iZ {
		goto aK
	}
	i0 = m.G11
	if v == i0 {
		goto aK
	}
	i1 = m.G5
	if v != i1 {
		goto cG
	}
aK:
	i2 = m.G12
	ci = base.B2i32(v == i2)
cH:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto aL
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	eh = 0
	if ci < eh {
		D = eh
		E = ee
		goto b
	}
	ei = ci
	goto aJ
b1:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = m.G23
	if ch == iV {
		goto r
	}
	iW = m.G24
	if ch != iW {
		goto cI
	}
	if c == aF {
		goto X
	}
	goto r
cI:
	iX = m.G25
	if ch != iX {
		goto r
	}
	if c == aF {
		goto X
	}
	iY = m.Env.PyUnicode_Equal(m, c, aF)
	a = m.M
	ei = base.B2i32(iY != 0)
	goto aJ
cG:
	i3 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ci = i3
	goto cH
b2:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cJ
	}
	i6 = m.G17
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, el, i7)
	a = m.M
	if i8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	em = Fn7031(m, cj)
	a = m.M
	if em == 0 {
		goto q
	}
	O = em
	goto ay
b3:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cK
	}
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, es, jc)
	a = m.M
	if jd == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	et = Fn7031(m, ck)
	a = m.M
	if et == 0 {
		goto q
	}
	P = et
	goto aA
cF:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		g = a9
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		g = a9
		goto g
	}
	cl = a9
	goto T
bJ:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aM
	}
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eE, jj)
	a = m.M
	if jk != 0 {
		goto cL
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cn
	T = cn
	U = cn
	V = 336
	goto h
aM:
	co = Fn7031(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	if co != 0 {
		B = co
		goto bL
	}
	eF = 0
	T = eF
	U = eF
	V = 336
	goto h
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
bM:
	ba = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eG + 1
cM:
	eH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eH {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eH + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aN:
	eK = b + 112
	am = cp
	aJ = ba
	eL = 4
	goto bN
bO:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jn = m.G32
	if eQ == jn {
		goto cO
	}
	jo = m.G37
	if eQ != jo {
		goto cP
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eR != 3 {
		aM = eR
		goto aO
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		cq = eS
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT + 1
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cq = jp
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	bc = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		eV = cq
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eU + 1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eV = jq
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(cr)))
	if eW <= 1073741823 {
		e3 = eW
		cu = cr
		e4 = aL
		e5 = bc
		goto aP
	}
	aO = cr
	aP = aL
	aQ = bc
aQ:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		Q = aO
		R = aP
		S = aQ
		goto v
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 == 0 {
		fd = e
		fe = aO
		ff = aP
		fg = aQ
		goto aR
	}
	Q = aO
	R = aP
	S = aQ
v:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fh
	fi = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[182])))
	cv = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[191])))
	jF = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cv, jF)
	a = m.M
	if aT == fh {
		goto cS
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fj {
		w = aT
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fj + 1
	w = aT
aS:
	jJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jK = m.G22
	if jJ == jK {
		goto cT
	}
	fq = b + 112 | 4
	ao = 0
	aU = w
	fr = -2147483644
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	fs = Fn7021(m, aU, fq, fr)
	a = m.M
	if ao == 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ft {
		goto Z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fu
	if fu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	fv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fv {
		goto aT
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fw
	if fw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	if fs == 0 {
		goto aa
	}
	bo = fs
	bp = i
	bq = b
	br = S
	bs = g
	bt = Q
	bu = l
	bv = R
	goto ba
ab:
	fy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fy {
		goto aU
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fz
	if fz != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	jL = Fn7038(m)
	a = m.M
	if jL != 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	jM = m.G1
	jN = m.G26
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, jM+41674, b+64)
	a = m.M
cV:
	C = 0
	fA = 336
	if bf == C {
		n = C
		F = i
		o = C
		x = b
		G = C
		H = g
		I = C
		J = l
		Y = fA
		K = C
		goto f
	}
	W = C
	bh = C
	bi = g
	bj = l
	bk = fA
	ap = bf
	bl = i
	goto p
aR:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	Q = fe
	R = ff
	S = fg
	goto v
cP:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h == 0 {
		T = e
		U = bb
		V = aK
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aV
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	jy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(jy)+112))
	aR = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	jz = m.G1
	if aR != 0 {
		goto cW
	}
	fa = 0
	cy = jz + 21106
	cz = fa
	bf = fa
	goto ab
aP:
	*(*int32)(unsafe.Add(a, uint32(cu))) = e3 + 1
	aO = cu
	aP = e4
	aQ = e5
	goto aQ
cX:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e0 + 1
cY:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e1 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = e1 + 1
cZ:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+24))
	e2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741824 <= e2 {
		aO = ct
		aP = aN
		aQ = bd
		goto aQ
	}
	e3 = e2
	cu = ct
	e4 = aN
	e5 = bd
	goto aP
aO:
	if aM < 4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	jr = m.G1
	js = m.G26
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, jr+104471, b+32)
	a = m.M
	T = e
	U = bb
	V = aK
	goto h
cO:
	eX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eX == 3 {
		goto cX
	}
	aM = eX
	goto aO
c0:
	cs = 0
	if aM < cs {
		T = e
		U = cs
		V = aK
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	eY = m.G1
	if aM == 1 {
		goto c1
	}
	eZ = 21106
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eY + eZ
	jv = m.G26
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, eY+41674, b+48)
	a = m.M
	T = e
	U = cs
	V = aK
	goto h
c1:
	eZ = 104795
	goto c2
cW:
	jA = m.G1
	an = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if an == 0 {
		cy = jA + 104795
		cz = 1
		bf = 0
		goto ab
	}
	jB = m.G1
	aS = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS == 0 {
		cy = jB + 21106
		cz = 2
		bf = an
		goto ab
	}
	jC = m.T0[be].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	jD = Fn7185(m, jC, 3)
	a = m.M
	if !(0 <= jD) {
		W = aS
		bh = h
		bi = g
		bj = l
		bk = 336
		ap = an
		bl = i
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		Q = aS
		R = aR
		S = an
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		Q = aS
		R = aR
		S = an
		goto v
	}
	fd = h
	fe = aS
	ff = aR
	fg = an
	goto aR
aa:
	fx = 0
	n = fx
	F = i
	o = fx
	x = b
	G = S
	H = g
	I = Q
	J = l
	Y = 337
	K = R
	goto f
cS:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto c3
	}
	jG = m.G17
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, fk, jH)
	a = m.M
	if jI == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fl = Fn7031(m, cv)
	a = m.M
	if fl == 0 {
		goto aa
	}
	w = fl
	goto aS
cT:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fm {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fm + 1
c4:
	fn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fn {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fn + 1
c5:
	fo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fo {
		goto aW
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fp
	if fp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	fq = b + 112
	ao = cx
	aU = cw
	fr = 5
	goto cU
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, iH, b, dt, du, b5, b6, dv, b7, dw, b8, dx, b9, iI, iJ, dy int32
	var bx, dz, ca, dA, iK, dB, iL, dC, cb, iM, by, iN, iO, iP, bz, dD int32
	var dE, bA, dF, dG, bB, dH, cc, cd, ce, dI, bC, dJ, cf, iQ, dK, iR int32
	var dL, J, bD, n, v, dM, ah, iS, dN, dO, dP, iT, iU, iV, bE, dQ int32
	var dR, bF, dS, dT, dU, dV, iW, cg, iX, aN, dW, dX, iY, iZ, i0, dY int32
	var A, i1, dZ, i2, d0, i3, i4, B, ai, d1, d2, i5, i6, ch, ci, d3 int32
	var d4, d5, d6, d7, aj, d8, aO, d9, t, ea, eb, ec, ed, ee, i7, i8 int32
	var ef, eg, eh, ei, ej, bG, ak, i9, ek, cj, ja, ck, bH, bI, bJ, el int32
	var e, bK, aP, em, bL, i, g, h, c, C, jb, jc, en, jd, cl, eo int32
	var cm, ep, cn, eq, co, er, es, je, jf, jg, aQ, et, eu, ev, jh, cp int32
	var ji, aR, ew, ex, jj, jk, jl, ey, D, jm, jn, aS, aT, ez, eA, cq int32
	var cr, eB, eC, ab, K, bM, bN, eD, u, eE, eF, eG, eH, cs, eI, jo int32
	var ct, jp, aU, eJ, eK, jq, jr, js, eL, w, jt, eM, ju, eN, jv, jw int32
	var ac, aV, p, eO, cu, jx, jy, jz, jA, eP, jB, eQ, jC, jD, ad, eR int32
	var jE, jF, jG, eS, eT, cv, jH, jI, jJ, L, eU, jK, jL, jM, jN, eV int32
	var jO, jP, jQ, eW, eX, eY, jR, jS, jT, cw, cx, eZ, e0, e1, e2, aW int32
	var cy, e3, e4, q, e5, e6, e7, e8, e9, fa, jU, fb, jV, fc, jW, fd int32
	var jX, jY, j, jZ, j0, j1, j2, fe, ff, fg, ae, fh, j3, cz, fi, j4 int32
	var j5, r, j6, fj, j7, fk, j8, j9, fl, fm, fn, fo, fp, fq, cA, cB int32
	var cC, bO, bP, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, d int32
	var bQ, fD, fE, fF, ka, cD, kb, aX, fG, fH, kc, kd, ke, fI, k, fJ int32
	var fK, kf, fL, kg, fM, fN, kh, fO, ki, fP, kj, kk, N, kl, aY, fQ int32
	var km, cE, kn, aZ, fR, fS, ko, kp, kq, kr, ks, fT, E, kt, fU, ku int32
	var fV, kv, kw, al, kx, fW, fX, fY, fZ, f0, f1, ky, bR, kz, f2, kA int32
	var kB, a0, kC, f3, kD, f4, f5, kE, f6, kF, kG, O, kH, f7, kI, cF int32
	var kJ, a1, f8, f9, kK, kL, kM, kN, kO, ga, F, kP, gb, kQ, gc, kR int32
	var kS, am, kT, gd, ge, gf, gg, gh, gi, kU, gj, kV, gk, kW, kX, a2 int32
	var kY, kZ, gl, gm, gn, gp, k0, cG, k1, a3, gq, gr, k2, k3, k4, k5 int32
	var k6, gs, a4, gt, k7, gu, gv, cH, cI, cJ, l, f, gw, k8, cK, k9 int32
	var a5, gx, gy, la, lb, lc, gz, af, gA, gB, gC, gD, gE, gF, ld, gG int32
	var le, gH, lf, lg, lh, li, gI, gJ, gK, lj, cL, lk, a6, gL, gM, ll int32
	var lm, ln, gN, s, o, lo, lp, lq, lr, ls, lt, lu, gO, lv, gP, lw int32
	var lx, z, gQ, ly, lz, lA, lB, lC, cM, lD, lE, lF, lG, lH, lI, gR int32
	var gS, gT, lJ, gU, lK, gV, cN, lL, lM, gW, lN, lO, lP, lQ, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, x, lR, g5, lS, g6, lT, lU, bS, G, g7 int32
	var g8, lV, g9, lW, ha, lX, lY, ag, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, lZ, hk, hl, hm, hn, cO, cP, cQ, cR, cS, bT, ho, hp, hq, cT int32
	var hr, hs, ht, hu, hv, hw, cU, cV, hx, hy, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, bU, bV, bW, bX, bY, bZ, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, P, Q, H, R, S, T, U, V, W, hI, hJ, I int32
	var c7, c8, a7, c9, da, db, dc, dd, de, df, dg, dh, hK, hL, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, b0, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, an, ao, ap, aq, ar, as, at, au, av, aw, ax, hY, hZ, bk int32
	var bl, X, bm, bn, bo, Y, bp, bq, br, bs, Z, h0, h1, h2, h3, h4 int32
	var h5, h6, b1, h7, h8, h9, ia, ib, ic, ay, az, aA, aB, aC, aD, aE int32
	var id, ie, ig, ih, ii, ij, ik, il, im, aF, aG, aH, aI, aJ, aK, bt int32
	var aL, aM, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var aa, y, b2, iB, iC, b3, iD, iE, b4, iF, iG, bu, bv int32
	var l4, l5 int64
	_, _, _ = iP, iS, iV
	bw = 0
	iH = m.G0
	b = iH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dt = m.G1
	l4 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l5
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bw {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b5 < 0 {
		goto m
	}
	if b5 == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 11522
	iS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bb
	}
	dN = ah + 4536
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	if l2 < 1 {
		goto bd
	}
	dO = 3
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	if l2 < 1 {
		goto bf
	}
	dP = ah + 21106
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	iT = m.G13
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, ah+104387, b)
	a = m.M
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bF == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
o:
	dU = m.G1
	Fn7346(m, dU+11498, 383, dU+1454)
	a = m.M
	bu = 0
	bv = b
g:
	m.G0 = bv + 96
	return bu
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if b2 == 0 {
		goto p
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iB {
		goto p
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iC
	if iC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if b3 == 0 {
		goto q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iD {
		goto q
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iE
	if iE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if b4 == 0 {
		bu = aa
		bv = y
		goto g
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iF {
		bu = aa
		bv = y
		goto g
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iG
	if iG != 0 {
		bu = aa
		bv = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bu = aa
	bv = y
	goto g
bh:
	dV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[194])))
	cg = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[195])))
	iX = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cg, iX)
	a = m.M
	if aN == 0 {
		goto bi
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		A = aN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW + 1
	A = aN
W:
	i1 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[196])))
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if d0 == 0 {
		goto bj
	}
	i3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, A, dZ)
	a = m.M
	B = i3
bk:
	if B != 0 {
		goto bl
	}
	ai = 0
	cW = A
	cX = ai
	cY = ai
	cZ = ai
	c0 = 389
	c1 = ai
	c2 = ai
	c3 = ai
X:
	c4 = 0
	b0 = cW
	hM = cX
	hN = c4
	hO = cY
	hP = cZ
	hQ = c4
	hR = c0
	hS = c1
	hT = c2
	hU = c3
	hV = c4
bm:
	hW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hW {
		goto Y
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hX
	if hX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
Y:
	a8 = hM
	a9 = hN
	ba = hO
	bb = hS
	bc = hP
	bd = hQ
	be = hR
	bf = hT
	bg = hU
	bh = 0
	bi = hV
r:
	if bg == 0 {
		bk = a8
		bl = b
		X = a9
		bm = ba
		bn = bb
		bo = bc
		Y = bd
		bp = v
		bq = be
		br = bf
		bs = bh
		Z = bi
		goto h
	}
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
s:
	hY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hY {
		bk = an
		bl = b
		X = ao
		bm = ap
		bn = aq
		bo = ar
		Y = as
		bp = v
		bq = at
		br = au
		bs = aw
		Z = ax
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hZ
	if hZ != 0 {
		bk = an
		bl = b
		X = ao
		bm = ap
		bn = aq
		bo = ar
		Y = as
		bp = v
		bq = at
		br = au
		bs = aw
		Z = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bk = an
	bl = b
	X = ao
	bm = ap
	bn = aq
	bo = ar
	Y = as
	bp = v
	bq = at
	br = au
	bs = aw
	Z = ax
h:
	if X == 0 {
		goto t
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h0 {
		goto t
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h1
	if h1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto u
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h4 {
		goto v
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h5
	if h5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	h6 = m.G1
	Fn7346(m, h6+11498, bq, h6+1454)
	a = m.M
	ie = bk
	ig = bl
	ih = bm
	ii = bn
	ij = bo
	ik = bp
	il = br
	im = bs
bn:
	aF = ie
	aG = 0
	aH = ig
	aI = ih
	aJ = ii
	aK = ij
	bt = ik
	aL = il
	aM = im
Z:
	in = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < in {
		goto aa
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = io
	if io != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aa:
	if aF == 0 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ip {
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iq
	if iq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ir {
		goto x
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = is
	if is != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aI == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aL == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aM == 0 {
		aa = aG
		y = aH
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		aa = aG
		y = aH
		goto e
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		aa = aG
		y = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aa = aG
	y = aH
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bh
	}
	dM = m.G1
	Fn7346(m, dM+11498, 388, dM+1454)
	a = m.M
	aa = 0
	y = b
	goto e
S:
	switch l2 + -1 {
	case 0:
		cc = bw
		cd = 0
		goto ab
	case 1:
		dG = bw
		goto ac
	case 2:
		goto bo
	default:
		goto ba
	}
m:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dD {
		goto f
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dE
	if dE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
T:
	b9 = 0
	iI = m.G1
	iJ = Fn7464(m, l3, l1+l2<<2, b+64, b9, b+80, l2, b5, iI+11522, b9)
	a = m.M
	if iJ < b9 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dy != 0 {
		ca = dy
		goto bp
	}
	bx = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dz {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dz + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	ca = bx
bp:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dA != 0 {
		cb = dA
		goto br
	}
	iK = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < dB {
		goto bs
	}
	iL = m.G5
	*(*int32)(unsafe.Add(a, uint32(iL))) = dB + 1
bs:
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	cb = dC
br:
	if l2 != 0 {
		J = cb
		bD = ca
		goto i
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if iM != 0 {
		J = cb
		bD = ca
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 11522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 104795
	iN = m.G13
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, by+104387, b+32)
	a = m.M
	goto m
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dx + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	goto T
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dw {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dw + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	goto U
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	goto V
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dI {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dI + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	if cd != 0 {
		cf = cd
		goto bx
	}
	bC = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dJ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	cf = bC
bx:
	if cc != 0 {
		J = cc
		bD = cf
		goto i
	}
	iQ = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < dK {
		goto bz
	}
	iR = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR))) = dK + 1
bz:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	J = dL
	bD = cf
	goto i
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dH + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	cc = dG
	cd = bB
	goto ab
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dF + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	dG = bA
	goto ac
bb:
	dN = ah + 5039
	goto bc
bd:
	dO = 1
	goto be
bf:
	dP = ah + 104795
	goto bg
d:
	id = m.G1
	Fn7346(m, id+11498, az, id+1454)
	a = m.M
	ie = ay
	ig = b
	ih = aA
	ii = aB
	ij = aC
	ik = v
	il = aD
	im = aE
	goto bn
ad:
	ic = 0
	ay = h7
	az = h8
	aA = h9
	aB = ia
	aC = ib
	aD = ic
	aE = ic
	goto d
B:
	b1 = 0
	h7 = b1
	h8 = 389
	h9 = b1
	ia = b1
	ib = b1
	goto ad
bi:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bC
	}
	iY = m.G17
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, dX, iZ)
	a = m.M
	if i0 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dY = Fn7352(m, cg)
	a = m.M
	if dY == 0 {
		goto B
	}
	A = dY
	goto W
bj:
	i4 = m.Env.PyObject_GetAttr(m, A, dZ)
	a = m.M
	B = i4
	goto bk
ae:
	bj = 0
	an = d
	ao = bj
	ap = g
	aq = h
	ar = c
	as = bj
	at = 390
	au = bj
	av = e
	aw = bj
	ax = bj
	goto s
bD:
	a8 = dj
	a9 = dk
	ba = dl
	bb = dq
	bc = dm
	bd = do
	be = dp
	bf = dn
	bg = dr
	bh = 0
	bi = ds
	goto r
af:
	if di == 0 {
		goto bD
	}
	b0 = di
	hM = dj
	hN = dk
	hO = dl
	hP = dm
	hQ = do
	hR = dp
	hS = dq
	hT = dn
	hU = dr
	hV = ds
	goto bm
C:
	hK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hK {
		goto ag
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hL
	if hL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	di = c7
	dj = c8
	dk = dg
	dl = c9
	dm = da
	dn = dd
	do = df
	dp = db
	dq = dc
	dr = de
	ds = dh
	goto af
a:
	hI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hI {
		goto ah
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hJ
	if hJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	I = 0
	if R == I {
		di = P
		dj = Q
		dk = I
		dl = S
		dm = T
		dn = I
		do = I
		dp = U
		dq = V
		dr = W
		ds = I
		goto af
	}
	c7 = P
	c8 = Q
	a7 = R
	c9 = S
	da = T
	db = U
	dc = V
	dd = I
	de = W
	df = I
	dg = I
	dh = I
	goto C
ai:
	hH = 0
	P = hH
	Q = hA
	H = hB
	R = hH
	S = hC
	T = hD
	U = hE
	V = hF
	W = hG
	goto a
aj:
	hA = d
	hB = N
	hC = hz
	hD = c
	hE = 394
	hF = k
	hG = e
	goto ai
j:
	bZ = 0
	a8 = d
	a9 = bZ
	ba = bU
	bb = bV
	bc = bW
	bd = bZ
	be = bX
	bf = bY
	bg = e
	bh = bZ
	bi = bZ
	goto r
D:
	bU = c5
	bV = k
	bW = c
	bX = c6
	bY = 0
	goto j
bl:
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto ak
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i6 = m.G22
	if i5 == i6 {
		goto bE
	}
	d7 = -2147483647
	aj = 0
	d8 = b + 68
	aO = B
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	d9 = 0
	t = Fn7343(m, aO, d8, d7, d9)
	a = m.M
	if aj == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto al
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	if t == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i7 = m.G37
	if ee == i7 {
		goto bG
	}
	i8 = m.G32
	if ee != i8 {
		goto bH
	}
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if ef <= 1073741823 {
		goto bI
	}
	e = t
	bK = 0
	aP = 0
F:
	em = b + 68
	bL = 0
	i = bL
	g = bL
	h = bL
	c = bL
	C = bK
G:
	if aP != 0 {
		goto bJ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jc = m.G37
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jb != jc {
		goto bK
	}
	if en <= C {
		goto k
	}
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jd+C<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eo < 1073741824 {
		cn = cl
		eq = eo
		goto am
	}
	co = cl
an:
	d = co
	bQ = C + 1
bL:
	if i == 0 {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	fF = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[194])))
	cD = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[197])))
	kb = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cD, kb)
	a = m.M
	if aX == 0 {
		goto bM
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fG {
		k = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fG + 1
	k = aX
ao:
	if h == 0 {
		goto I
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	kf = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < fL {
		goto bN
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = fL + 1
bN:
	if g == 0 {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto J
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	kh = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[198])))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fP == 0 {
		goto bO
	}
	kj = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, d, fO)
	a = m.M
	N = kj
bP:
	kl = m.G5
	if N != 0 {
		goto bQ
	}
	aY = 0
	an = d
	ao = aY
	ap = kl
	aq = k
	ar = c
	as = aY
	at = 394
	au = aY
	av = e
	aw = aY
	ax = aY
	goto s
bE:
	ch = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < d3 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = d3 + 1
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d4 + 1
bS:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto ap
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	d7 = 2
	aj = ci
	d8 = b + 64
	aO = ch
	goto bF
aq:
	if 1073741823 < ck {
		e = bH
		bK = bI
		aP = bJ
		goto F
	}
	el = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		e = bH
		bK = bI
		aP = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = bH
	bK = bI
	aP = bJ
	goto F
bH:
	ei = 389
	ej = 0
	bG = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bG != 0 {
		goto bT
	}
	ak = 0
	P = ak
	Q = ej
	H = t
	R = ak
	S = ak
	T = ak
	U = ei
	V = ak
	W = ak
	goto a
bI:
	eg = ef + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	eh = 0
	ck = eg
	bH = t
	bI = eh
	bJ = eh
	goto aq
bT:
	i9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(i9)+112))
	if ek == 0 {
		cj = 0
		hA = ej
		hB = t
		hC = cj
		hD = cj
		hE = ei
		hF = cj
		hG = bG
		goto ai
	}
	ja = *(*int32)(unsafe.Add(a, uint32(t)))
	ck = ja
	bH = bG
	bI = -1
	bJ = ek
	goto aq
ar:
	cW = O
	cX = d
	cY = hy
	cZ = c
	c0 = 396
	c1 = k
	c2 = 0
	c3 = e
	goto X
as:
	c5 = hx
	c6 = 399
	goto D
K:
	bU = l
	bV = f
	bW = cU
	bX = cV
	bY = 0
	goto j
at:
	cU = c
	cV = 401
	goto K
au:
	c7 = hr
	c8 = d
	a7 = hs
	c9 = l
	da = c
	db = ht
	dc = f
	dd = 0
	de = e
	df = hu
	dg = hv
	dh = hw
	goto C
av:
	cT = 0
	hr = cT
	hs = hp
	ht = hq
	hu = cT
	hv = cT
	hw = 0
	goto au
aw:
	cU = c
	cV = 405
	goto K
ax:
	P = 0
	Q = d
	H = o
	R = s
	S = l
	T = c
	U = 405
	V = f
	W = e
	goto a
l:
	ho = 0
	hr = o
	hs = s
	ht = bT
	hu = ho
	hv = ho
	hw = gQ
	goto au
ay:
	bT = 405
	goto l
L:
	P = cO
	Q = d
	H = cP
	R = cQ
	S = l
	T = cR
	U = cS
	V = f
	W = e
	goto a
bU:
	hj = 0
	lZ = m.Env.PyDict_SetItem(m, v, ag, G)
	a = m.M
	if hj <= lZ {
		goto bV
	}
	cO = G
	cP = ag
	cQ = hj
	cR = x
	cS = 407
	goto L
az:
	cW = hb
	cX = hc
	cY = hd
	cZ = hf
	c0 = hg
	c1 = he
	c2 = hh
	c3 = hi
	goto X
k:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	ev = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[194])))
	cp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[199])))
	ji = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jh, cp, ji)
	a = m.M
	if aR == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		D = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew + 1
	D = aR
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jn = m.G22
	if jm == jn {
		goto bX
	}
	ab = D
	K = 0
	bM = -2147483647
	bN = em
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	eD = 0
	u = Fn7343(m, ab, bN, bM, eD)
	a = m.M
	if K == eD {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto aC
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	cs = 0
	if u != 0 {
		goto bY
	}
	ay = i
	az = 409
	aA = g
	aB = h
	aC = c
	aD = 0
	aE = cs
	goto d
bJ:
	er = m.T0[aP].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if er != 0 {
		d = er
		bQ = C
		goto bL
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto k
	}
	je = m.G27
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn7374(m, es, jf)
	a = m.M
	if jg != 0 {
		goto bZ
	}
	aQ = 0
	an = i
	ao = aQ
	ap = g
	aq = h
	ar = c
	as = aQ
	at = 389
	au = aQ
	av = e
	aw = aQ
	ax = aQ
	goto s
am:
	*(*int32)(unsafe.Add(a, uint32(cn))) = eq + 1
	co = cn
	goto an
bK:
	if en <= C {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ep {
		co = cm
		goto an
	}
	cn = cm
	eq = ep
	goto am
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aD:
	h7 = i
	h8 = 409
	h9 = g
	ia = h
	ib = c
	goto ad
bW:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto b0
	}
	jj = m.G17
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, ex, jk)
	a = m.M
	if jl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ey = Fn7352(m, cp)
	a = m.M
	if ey == 0 {
		goto aD
	}
	D = ey
	goto aB
bX:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez + 1
b1:
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
b2:
	cq = 2
	cr = b + 64
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eB {
		ab = aS
		K = aT
		bM = cq
		bN = cr
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eC
	if eC != 0 {
		ab = aS
		K = aT
		bM = cq
		bN = cr
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ab = aS
	K = aT
	bM = cq
	bN = cr
	goto M
bY:
	eI = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[194])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[200])))
	jp = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jo, ct, jp)
	a = m.M
	if aU == 0 {
		goto b3
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eJ {
		w = aU
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eJ + 1
	w = aU
aE:
	jt = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[201])))
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eN == 0 {
		goto b4
	}
	jv = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, n, eM)
	a = m.M
	ac = jv
b5:
	if ac != 0 {
		goto b6
	}
	hb = w
	hc = i
	hd = g
	he = h
	hf = c
	hg = 411
	hh = u
	hi = 0
	goto az
b3:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto aF
	}
	jq = m.G17
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eK, jr)
	a = m.M
	if js != 0 {
		goto b7
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = cs
	goto d
aF:
	eL = Fn7352(m, ct)
	a = m.M
	if eL != 0 {
		w = eL
		goto aE
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = cs
	goto d
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b4:
	jw = m.Env.PyObject_GetAttr(m, n, eM)
	a = m.M
	ac = jw
	goto b5
b6:
	aV = 412
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto b8
	}
	eO = 0
	fr = aV
	fs = eO
	ft = eO
b9:
	fu = fr
	fv = fs
	fw = 0
	fx = ft
ca:
	fy = fu
	fz = 0
	fA = fv
	fB = fw
	fC = fx
cb:
	c7 = w
	c8 = i
	a7 = ac
	c9 = g
	da = c
	db = fy
	dc = h
	dd = u
	de = fz
	df = fA
	dg = fB
	dh = fC
	goto C
b8:
	cu = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[202])))
	jz = m.Env.PyDict_SetItem(m, p, jy, bD)
	a = m.M
	if jz < cu {
		bO = aV
		bP = cu
		goto O
	}
	jA = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[203])))
	jB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eQ == 0 {
		goto cc
	}
	jC = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, n, eP)
	a = m.M
	ad = jC
cd:
	if ad != 0 {
		goto ce
	}
	bO = 413
	bP = cu
O:
	fr = bO
	fs = p
	ft = bP
	goto b9
cc:
	jD = m.Env.PyObject_GetAttr(m, n, eP)
	a = m.M
	ad = jD
	goto cd
ce:
	eR = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[203])))
	jG = m.Env.PyDict_SetItem(m, p, jF, ad)
	a = m.M
	if eR <= jG {
		goto cf
	}
	cA = aV
	cB = eR
	cC = ad
aG:
	fy = cA
	fz = cB
	fA = p
	fB = 0
	fC = cC
	goto cb
cf:
	eS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	cv = 0
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[204])))
	jJ = m.Env.PyDict_SetItem(m, p, jI, u)
	a = m.M
	if jJ < cv {
		bO = aV
		bP = cv
		goto O
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		bO = 415
		bP = cv
		goto O
	}
	eU = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[205])))
	jM = m.G11
	jN = m.Env.PyDict_SetItem(m, L, jL, jM)
	a = m.M
	if !(eU <= jN) {
		cA = 415
		cB = eU
		cC = L
		goto aG
	}
	eV = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[206])))
	jQ = m.Env.PyDict_SetItem(m, p, jP, L)
	a = m.M
	if !(eV <= jQ) {
		cA = aV
		cB = eV
		cC = L
		goto aG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eY = 0
	jR = Fn7507(m, p, v)
	a = m.M
	if !(eY <= jR) {
		fu = 416
		fv = 0
		fw = p
		fx = eY
		goto ca
	}
	jS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jT = m.G22
	if jS == jT {
		goto cg
	}
	aW = w
	cy = 0
	e3 = -2147483647
	e4 = em
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	q = Fn7343(m, aW, e4, e3, p)
	a = m.M
	Fn7317(m, cy)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		goto aK
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	e9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	if q != 0 {
		goto ci
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = 0
	goto d
cg:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eZ {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eZ + 1
cj:
	e0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e0 + 1
ck:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto aM
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	aW = cw
	cy = cx
	e3 = 2
	e4 = b + 64
	goto ch
ci:
	jU = m.G5
	if J == jU {
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fb {
		r = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fb + 1
	r = J
b:
	j6 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[207])))
	j7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(j7)+76))
	if fk == 0 {
		goto cm
	}
	j8 = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, q, fj, r)
	a = m.M
	fl = j8
cn:
	fm = 0
	if fm <= fl {
		goto co
	}
	fn = 0
	a8 = i
	a9 = fn
	ba = g
	bb = h
	bc = c
	bd = fm
	be = 418
	bf = u
	bg = r
	bh = q
	bi = fn
	goto r
cl:
	jV = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[207])))
	jW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fd == 0 {
		goto cp
	}
	jX = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, n, fc)
	a = m.M
	j = jX
cq:
	if j != 0 {
		goto cr
	}
	ay = i
	az = 418
	aA = g
	aB = h
	aC = c
	aD = u
	aE = q
	goto d
cp:
	jY = m.Env.PyObject_GetAttr(m, n, fc)
	a = m.M
	j = jY
	goto cq
cr:
	jZ = m.G12
	if j == jZ {
		goto aN
	}
	j0 = m.G11
	if j == j0 {
		goto aN
	}
	j1 = m.G5
	if j != j1 {
		goto cs
	}
aN:
	j2 = m.G12
	fg = base.B2i32(j == j2)
ct:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if fg != 0 {
		goto cu
	}
	if 1073741823 < ae {
		goto aO
	}
	fh = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	j3 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[208])))
	fi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fi {
		r = cz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fi + 1
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[208])))
	r = j5
	goto b
cs:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ct
	}
	bk = i
	bl = b
	X = j
	bm = g
	bn = h
	bo = c
	Y = 0
	bp = v
	bq = 418
	br = u
	bs = q
	Z = fe
	goto h
cu:
	if 1073741823 < ae {
		r = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	if ae == 1073741823 {
		r = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		r = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = j
	goto b
cm:
	j9 = m.Env.PyObject_SetAttr(m, q, fj, r)
	a = m.M
	fl = j9
	goto cn
co:
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(fq <= 1073741823) {
		aF = i
		aG = q
		aH = b
		aI = g
		aJ = h
		aK = c
		bt = v
		aL = u
		aM = q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fq + 1
	aF = i
	aG = q
	aH = b
	aI = g
	aJ = h
	aK = c
	bt = v
	aL = u
	aM = q
	goto Z
bM:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cv
	}
	kc = m.G17
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, fH, kd)
	a = m.M
	if ke == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fI = Fn7352(m, cD)
	a = m.M
	if fI == 0 {
		goto ae
	}
	k = fI
	goto ao
bO:
	kk = m.Env.PyObject_GetAttr(m, d, fO)
	a = m.M
	N = kk
	goto bP
bQ:
	fQ = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[194])))
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[195])))
	kn = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, km, cE, kn)
	a = m.M
	if aZ == 0 {
		goto cw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		E = aZ
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR + 1
	E = aZ
aQ:
	kt = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[209])))
	ku = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if fV == 0 {
		goto cx
	}
	kv = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, E, fU)
	a = m.M
	al = kv
cy:
	kx = m.G5
	if al != 0 {
		goto cz
	}
	P = 0
	Q = d
	H = N
	R = E
	S = kx
	T = c
	U = 394
	V = k
	W = e
	goto a
cw:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto cA
	}
	ko = m.G17
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.G5
	kr = m.Env.PyErr_GivenExceptionMatches(m, fS, kp)
	a = m.M
	if kr == 0 {
		hz = kq
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	ks = m.G5
	fT = Fn7352(m, cE)
	a = m.M
	if fT == 0 {
		hz = ks
		goto aj
	}
	E = fT
	goto aQ
cx:
	kw = m.Env.PyObject_GetAttr(m, E, fU)
	a = m.M
	al = kw
	goto cy
cz:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto aS
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fZ
	if fZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	f0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f0 {
		goto aT
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f1
	if f1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	ky = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if N == al {
		goto cB
	}
	kz = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[198])))
	if bR == 0 {
		goto cC
	}
	kA = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, f2)
	a = m.M
	a0 = kA
cD:
	kC = m.G5
	if a0 != 0 {
		goto cE
	}
	c5 = kC
	c6 = 395
	goto D
c:
	gw = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[194])))
	cK = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[210])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cK, k9)
	a = m.M
	if a5 == 0 {
		goto cF
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gx {
		af = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gx + 1
	af = a5
aU:
	gA = m.Env.PyObject_IsInstance(m, f, af)
	a = m.M
	if gA != -1 {
		goto cG
	}
	hp = af
	hq = 401
	goto av
P:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	l = cI
	f = cJ
	goto c
cB:
	kE = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[211])))
	if bR == 0 {
		goto cH
	}
	kF = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	O = kF
cI:
	kH = m.G5
	if O != 0 {
		goto cJ
	}
	c5 = kH
	c6 = 396
	goto D
cC:
	kB = m.Env.PyObject_GetAttr(m, d, f2)
	a = m.M
	a0 = kB
	goto cD
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(k)))
	kD = m.G5
	if 1073741823 < f3 {
		l = kD
		f = a0
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f4
	f5 = m.G5
	if f4 == 0 {
		cH = k
		cI = f5
		cJ = a0
		goto P
	}
	l = f5
	f = a0
	goto c
cH:
	kG = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	O = kG
	goto cI
cJ:
	f7 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[194])))
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[195])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cF, kJ)
	a = m.M
	if a1 == 0 {
		goto cK
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		F = a1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f8 + 1
	F = a1
aV:
	kP = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[209])))
	kQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gc == 0 {
		goto cL
	}
	kR = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, F, gb)
	a = m.M
	am = kR
cM:
	kT = m.G5
	if am != 0 {
		goto cN
	}
	P = O
	Q = d
	H = F
	R = 0
	S = kT
	T = c
	U = 396
	V = k
	W = e
	goto a
cK:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cO
	}
	kK = m.G17
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.G5
	kN = m.Env.PyErr_GivenExceptionMatches(m, f9, kL)
	a = m.M
	if kN == 0 {
		hy = kM
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	kO = m.G5
	ga = Fn7352(m, cF)
	a = m.M
	if ga == 0 {
		hy = kO
		goto ar
	}
	F = ga
	goto aV
cL:
	kS = m.Env.PyObject_GetAttr(m, F, gb)
	a = m.M
	am = kS
	goto cM
cN:
	gd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gd {
		goto aW
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ge
	if ge != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gg
	if gg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gh {
		goto aY
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gi
	if gi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	if O == am {
		goto cP
	}
	kU = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[211])))
	kV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if gk == 0 {
		goto cQ
	}
	kW = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, d, gj)
	a = m.M
	a2 = kW
cR:
	kY = m.G5
	if a2 != 0 {
		goto cS
	}
	bU = kY
	bV = k
	bW = c
	bX = 397
	bY = 0
	goto j
cP:
	gp = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[194])))
	cG = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[212])))
	k1 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k0, cG, k1)
	a = m.M
	if a3 == 0 {
		goto cT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gq {
		a4 = a3
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gq + 1
	a4 = a3
aZ:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	k7 = m.G5
	if 1073741823 < gt {
		l = k7
		f = a4
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	gv = m.G5
	if gu != 0 {
		l = gv
		f = a4
		goto c
	}
	cH = k
	cI = gv
	cJ = a4
	goto P
cQ:
	kX = m.Env.PyObject_GetAttr(m, d, gj)
	a = m.M
	a2 = kX
	goto cR
cS:
	kZ = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if !(gl <= 1073741823) {
		l = a2
		f = k
		goto c
	}
	gm = m.G5
	gn = gl + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	if gn == 0 {
		cH = gm
		cI = a2
		cJ = k
		goto P
	}
	l = a2
	f = k
	goto c
cT:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto cU
	}
	k2 = m.G17
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.G5
	k5 = m.Env.PyErr_GivenExceptionMatches(m, gr, k3)
	a = m.M
	if k5 == 0 {
		hx = k4
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	k6 = m.G5
	gs = Fn7352(m, cG)
	a = m.M
	if gs == 0 {
		hx = k6
		goto as
	}
	a4 = gs
	goto aZ
cF:
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy == 0 {
		goto cV
	}
	la = m.G17
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, gy, lb)
	a = m.M
	if lc == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	gz = Fn7352(m, cK)
	a = m.M
	if gz == 0 {
		goto at
	}
	af = gz
	goto aU
cG:
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gB {
		goto a0
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gC
	if gC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a0:
	if gA == 0 {
		goto cW
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gD {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gD + 1
cX:
	if c == 0 {
		goto Q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto Q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	ld = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[213])))
	le = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if gH == 0 {
		goto cY
	}
	lf = m.G12
	lg = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, n, gG, lf)
	a = m.M
	gI = lg
cZ:
	gJ = 0
	if gJ <= gI {
		x = f
		goto a1
	}
	bU = l
	bV = f
	bW = f
	bX = 403
	bY = gJ
	goto j
a1:
	lR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[214])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if g6 == 0 {
		goto c0
	}
	lT = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, d, g5)
	a = m.M
	bS = lT
c1:
	if bS != 0 {
		goto c2
	}
	cU = x
	cV = 407
	goto K
cW:
	gK = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[194])))
	cL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[215])))
	lk = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lj, cL, lk)
	a = m.M
	if a6 == 0 {
		goto c3
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gL {
		s = a6
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gL + 1
	s = a6
a2:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto c4
	}
	hp = s
	hq = 405
	goto av
cY:
	lh = m.G12
	li = m.Env.PyObject_SetAttr(m, n, gG, lh)
	a = m.M
	gI = li
	goto cZ
c3:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c5
	}
	ll = m.G17
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, gM, lm)
	a = m.M
	if ln == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gN = Fn7352(m, cL)
	a = m.M
	if gN == 0 {
		goto aw
	}
	s = gN
	goto a2
c4:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[198])))
	lq = m.Env.PyDict_SetItem(m, o, lp, f)
	a = m.M
	if lq < 0 {
		goto ax
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[211])))
	lt = m.Env.PyDict_SetItem(m, o, ls, l)
	a = m.M
	if lt < 0 {
		goto ax
	}
	lu = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[216])))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gP == 0 {
		goto c6
	}
	lw = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, d, gO)
	a = m.M
	z = lw
c7:
	gQ = 0
	if z == gQ {
		goto ay
	}
	ly = m.G5
	if z != ly {
		goto c8
	}
	lz = m.G1
	lA = m.G13
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	m.Env.PyErr_SetString(m, lB, lz+49899)
	a = m.M
	lC = m.G5
	cO = o
	cP = lC
	cQ = s
	cR = c
	cS = 405
	goto L
c6:
	lx = m.Env.PyObject_GetAttr(m, d, gO)
	a = m.M
	z = lx
	goto c7
c8:
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	lE = m.G38
	if cM == lE {
		goto a3
	}
	if lD&536870912 != 0 {
		goto a3
	}
	lF = m.G38
	lG = m.Env.PyType_IsSubtype(m, cM, lF)
	a = m.M
	if lG == 0 {
		goto c9
	}
a3:
	lH = Fn7508(m, o, z)
	a = m.M
	gR = lH
da:
	if 0 <= gR {
		goto db
	}
	cO = o
	cP = z
	cQ = s
	cR = c
	cS = 405
	goto L
c9:
	lI = Fn7509(m, o, z)
	a = m.M
	gR = lI
	goto da
db:
	gS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gS {
		goto a4
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	lJ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[217])))
	lK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lK)+64))
	if gV == 0 {
		goto dc
	}
	cN = 405
	lL = m.G1
	lM = m.Env.Py_EnterRecursiveCall(m, lL+8445)
	a = m.M
	if lM != 0 {
		bT = cN
		goto l
	}
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, s, gU, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gW != 0 {
		gY = gW
		goto a5
	}
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN != 0 {
		bT = cN
		goto l
	}
	lO = m.G1
	lP = m.G18
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	m.Env.PyErr_SetString(m, lQ, lO+40250)
	a = m.M
	bT = cN
	goto l
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto a7
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g2
	if g2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	if c == 0 {
		goto R
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto R
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	x = gY
	goto a1
dc:
	gX = m.Env.PyObject_Call(m, s, gU, o)
	a = m.M
	if gX == 0 {
		goto ay
	}
	gY = gX
	goto a5
c0:
	lU = m.Env.PyObject_GetAttr(m, d, g5)
	a = m.M
	bS = lU
	goto c1
c2:
	G = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if G == 0 {
		g7 = 0
		P = g7
		Q = d
		H = bS
		R = g7
		S = l
		T = x
		U = 407
		V = f
		W = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bS
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = g8 + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = x
	lV = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[218])))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if ha == 0 {
		goto de
	}
	lX = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, d, g9)
	a = m.M
	ag = lX
df:
	if ag != 0 {
		goto bU
	}
	hb = G
	hc = d
	hd = l
	he = f
	hf = x
	hg = 407
	hh = 0
	hi = e
	goto az
de:
	lY = m.Env.PyObject_GetAttr(m, d, g9)
	a = m.M
	ag = lY
	goto df
bV:
	hk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a8:
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hm {
		i = d
		g = l
		h = f
		c = x
		C = bQ
		goto G
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hn
	if hn != 0 {
		i = d
		g = l
		h = f
		c = x
		C = bQ
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = d
	g = l
	h = f
	c = x
	C = bQ
	goto G
}
